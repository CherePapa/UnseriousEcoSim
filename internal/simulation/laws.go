package simulation

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

const (
	// LawRepealCost — стоимость отмены уже принятого закона.
	LawRepealCost = 50.0
	// LawDefaultCooldown — перерыв между реформами, если в данных не указано иное.
	LawDefaultCooldown = 8
)

var (
	lawsOnce sync.Once
	lawsData gamedata.LawsData
	lawsErr  error
)

func mustLawsData() gamedata.LawsData {
	lawsOnce.Do(func() {
		lawsData, lawsErr = gamedata.LoadLaws()
	})
	if lawsErr != nil {
		panic(fmt.Sprintf("simulation: invalid embedded laws data: %v", lawsErr))
	}
	return lawsData
}

// Laws возвращает копию каталога законов в порядке из данных.
func Laws() []gamedata.Law {
	list := mustLawsData().Laws
	return append([]gamedata.Law(nil), list...)
}

// LookupLaw ищет закон по ID.
func LookupLaw(id string) (gamedata.Law, bool) {
	for _, law := range mustLawsData().Laws {
		if law.ID == id {
			return law, true
		}
	}
	return gamedata.Law{}, false
}

// LawAvailable проверяет, доступен ли закон в данной эпохе.
func LawAvailable(law gamedata.Law, era Era) bool {
	if law.MinEra == "" {
		return true
	}
	minEra, ok := ParseEra(law.MinEra)
	return ok && era >= minEra
}

// LawRequiresTech — технология, без которой закон принять нельзя ("" — не нужна).
func LawRequiresTech(law gamedata.Law) string {
	return law.RequiresTech
}

// lawActive сообщает, принят ли уже закон.
func lawActive(c *Country, lawID string) bool {
	return c != nil && containsString(c.Laws, lawID)
}

// lawGroupConflict ищет уже принятый закон той же группы.
func (e *Engine) lawGroupConflict(c *Country, law gamedata.Law) (gamedata.Law, bool) {
	for _, id := range c.Laws {
		other, ok := LookupLaw(id)
		if ok && other.Group == law.Group && other.ID != law.ID {
			return other, true
		}
	}
	return gamedata.Law{}, false
}

// EnactLaw начинает принятие закона: списывает казну и запускает отсчёт дней.
func (e *Engine) EnactLaw(countryID, lawID string) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	law, ok := LookupLaw(lawID)
	if !ok {
		return fmt.Errorf("unknown law %q", lawID)
	}
	if lawActive(country, lawID) {
		return errors.New("закон уже действует")
	}
	if country.EnactingLaw != "" {
		name := country.EnactingLaw
		if current, ok := LookupLaw(country.EnactingLaw); ok {
			name = current.Name
		}
		return fmt.Errorf("сначала завершите реформу «%s»", name)
	}
	if country.LawCooldown > 0 {
		return fmt.Errorf("реформы будут доступны через %d дн.", country.LawCooldown)
	}
	if conflict, found := e.lawGroupConflict(country, law); found {
		return fmt.Errorf("противоречит закону «%s»: сначала отмените его", conflict.Name)
	}
	if !LawAvailable(law, country.Era) {
		minEra, _ := ParseEra(law.MinEra)
		return fmt.Errorf("закон откроется в эпоху «%s»", minEra.String())
	}
	if law.RequiresTech != "" && !containsString(country.Techs, law.RequiresTech) {
		name := law.RequiresTech
		if tech, ok := LookupTech(law.RequiresTech); ok {
			name = tech.Name
		}
		return fmt.Errorf("нужна технология «%s»", name)
	}
	if country.Treasury+1e-9 < law.Cost {
		return fmt.Errorf("не хватает казны: нужно %d", int(law.Cost+0.5))
	}
	// В живой партии реформу сначала рассматривает Совет сословий: если он
	// против, закон не запускается и казна не тратится. В тестах движка без
	// игрока (PlayerCountry == "") голосование пропускается.
	voted := false
	vote := CouncilVote{}
	if e.PlayerCountry != "" {
		voted = true
		vote = e.CouncilVoteFor(country, lawID)
		if !vote.Passes {
			e.addCountryChronicle(country, fmt.Sprintf("Совет сословий отклонил реформу «%s»: за %d, против %d из %d", law.Name, vote.YesSeats, vote.NoSeats, vote.Seats))
			return fmt.Errorf("Совет сословий отклонил реформу «%s» (за %d, против %d из %d) — поднимите лояльность сословий, смягчите налоги или устройте праздник",
				law.Name, vote.YesSeats, vote.NoSeats, vote.Seats)
		}
	}
	country.Treasury -= law.Cost
	country.EnactingLaw = law.ID
	country.LawDaysLeft = law.Days
	if voted {
		country.CouncilApproved++
		e.addCountryChronicle(country, fmt.Sprintf("Совет сословий одобрил реформу «%s»: за %d, против %d из %d", law.Name, vote.YesSeats, vote.NoSeats, vote.Seats))
	}
	e.addCountryChronicle(country, fmt.Sprintf("В стране %s начата реформа «%s» (%d дн.)", country.Name, law.Name, law.Days))
	return nil
}

// RepealLaw отменяет уже принятый закон за небольшую плату.
func (e *Engine) RepealLaw(countryID, lawID string) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	law, ok := LookupLaw(lawID)
	if !ok {
		return fmt.Errorf("unknown law %q", lawID)
	}
	if !lawActive(country, lawID) {
		return errors.New("закон не принят")
	}
	if country.EnactingLaw != "" {
		return errors.New("сначала завершите текущую реформу")
	}
	if country.Treasury+1e-9 < LawRepealCost {
		return fmt.Errorf("не хватает казны на отмену: нужно %d", int(LawRepealCost))
	}
	country.Treasury -= LawRepealCost
	kept := country.Laws[:0]
	for _, id := range country.Laws {
		if id != lawID {
			kept = append(kept, id)
		}
	}
	country.Laws = kept
	e.applyLoyaltyShift(country, law.Loyalty, -1)
	cooldown := law.Cooldown
	if cooldown <= 0 {
		cooldown = LawDefaultCooldown
	}
	country.LawCooldown = cooldown
	e.addCountryChronicle(country, fmt.Sprintf("В стране %s отменён закон «%s»", country.Name, law.Name))
	return nil
}

// processLaws продвигает текущую реформу, перезарядку и начисляет доход
// от законов (например, военного налога).
func (e *Engine) processLaws(c *Country) {
	if c.LawCooldown > 0 {
		c.LawCooldown--
	}
	if c.EnactingLaw != "" {
		c.LawDaysLeft--
		if c.LawDaysLeft <= 0 {
			law, ok := LookupLaw(c.EnactingLaw)
			c.EnactingLaw = ""
			c.LawDaysLeft = 0
			if ok {
				if !lawActive(c, law.ID) {
					c.Laws = append(c.Laws, law.ID)
					e.applyLoyaltyShift(c, law.Loyalty, 1)
					e.addCountryChronicle(c, fmt.Sprintf("В стране %s принят закон «%s»", c.Name, law.Name))
				}
				cooldown := law.Cooldown
				if cooldown <= 0 {
					cooldown = LawDefaultCooldown
				}
				c.LawCooldown = cooldown
			}
		}
	}
	for _, lawID := range c.Laws {
		if law, ok := LookupLaw(lawID); ok && law.TreasuryPerTick > 0 {
			c.Treasury += law.TreasuryPerTick
		}
	}
}

// 0.35: «законы должны ощущаться». В живой партии (PlayerCountry != "")
// эффекты законов усилены: наука и торговля ×1.7, армия ×1.6 (военные
// законы на военном курсе — ещё ×1.5), производство ×1.7. В точных тестах
// движка без игрока возвращаются исходные значения laws.json.
const (
	LawLiveResearchMult   = 1.7
	LawLiveTradeMult      = 1.7
	LawLiveArmyMult       = 1.6
	LawLiveProductionMult = 1.7
	LawCourseArmyExtra    = 1.5
)

// LawModifiersFor возвращает модификаторы закона с учётом живого баланса 0.35.
func (e *Engine) LawModifiersFor(c *Country, law gamedata.Law) gamedata.Modifiers {
	m := law.Modifiers
	if e == nil || e.PlayerCountry == "" {
		return m
	}
	out := gamedata.Modifiers{}
	if len(m.Production) > 0 {
		out.Production = make(map[string]float64, len(m.Production))
		for k, v := range m.Production {
			out.Production[k] = v * LawLiveProductionMult
		}
	}
	out.ResearchMult = m.ResearchMult * LawLiveResearchMult
	out.TradeMult = m.TradeMult * LawLiveTradeMult
	out.ArmyMult = m.ArmyMult * LawLiveArmyMult
	if c != nil && e.courseFor(c.ID) == VictoryMilitary && law.Group == "army" {
		out.ArmyMult *= LawCourseArmyExtra
	}
	return out
}

// LawEffectsFor — текст эффектов закона для интерфейса с учётом живого баланса.
func (e *Engine) LawEffectsFor(c *Country, law gamedata.Law) string {
	return describeLawEffectsWith(e.LawModifiersFor(c, law), law)
}

// DescribeLawEffects — человекочитаемое описание закона для интерфейса.
func DescribeLawEffects(law gamedata.Law) string {
	return describeLawEffectsWith(law.Modifiers, law)
}

func describeLawEffectsWith(mods gamedata.Modifiers, law gamedata.Law) string {
	var parts []string
	if desc := DescribeModifiers(mods); desc != "" {
		parts = append(parts, desc)
	}
	if law.TreasuryPerTick > 0 {
		parts = append(parts, fmt.Sprintf("Казна +%g в день", law.TreasuryPerTick))
	}
	var loyaltyParts []string
	// Стабильный порядок: сначала сословия из данных.
	seen := map[string]bool{}
	for _, est := range mustEstatesData().Estates {
		if delta, ok := law.Loyalty[est.ID]; ok && delta != 0 {
			seen[est.ID] = true
			loyaltyParts = append(loyaltyParts, fmt.Sprintf("%s %+g", est.Name, delta))
		}
	}
	for id, delta := range law.Loyalty {
		if seen[id] || delta == 0 {
			continue
		}
		loyaltyParts = append(loyaltyParts, fmt.Sprintf("%s %+g", id, delta))
	}
	if len(loyaltyParts) > 0 {
		parts = append(parts, "Лояльность: "+strings.Join(loyaltyParts, ", "))
	}
	return strings.Join(parts, " · ")
}
