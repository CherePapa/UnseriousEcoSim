package simulation

import (
	"errors"
	"fmt"
	"math/rand"
	"sync"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Параметры сословий и смены власти.
const (
	GovernmentChangeCost     = 400.0 // стоимость смены формы правления
	GovernmentChangeCooldown = 60    // дней до следующей смены правления
	estateWantLoyalty        = 12.0  // вклад одной хотелки в целевую лояльность
	estateLoyaltyAdjustRate  = 0.05  // скорость подтягивания лояльности к цели за тик
	moodHighThreshold        = 65.0  // народное довольство: порог бонуса
	moodLowThreshold         = 35.0  // народное довольство: порог штрафа
	moodBonus                = 0.05  // +5% к производству и науке при высоком довольстве
	moodPenalty              = 0.10  // -10% к производству, науке и ополчению при низком
)

// EstateState — состояние сословия в конкретной стране.
type EstateState struct {
	ID      string  `json:"id"`
	Share   float64 `json:"share"` // доля населения страны (0..1)
	Loyalty float64 `json:"loyalty"`
}

// EstateWantStatus — результат проверки одной «хотелки» сословия.
type EstateWantStatus struct {
	Description string
	Met         bool
}

var (
	estatesOnce sync.Once
	estatesData gamedata.EstatesData
	estatesErr  error
)

func mustEstatesData() gamedata.EstatesData {
	estatesOnce.Do(func() {
		estatesData, estatesErr = gamedata.LoadEstates()
	})
	if estatesErr != nil {
		panic(fmt.Sprintf("simulation: invalid embedded estates data: %v", estatesErr))
	}
	return estatesData
}

// Estates возвращает копию списка сословий.
func Estates() []gamedata.Estate {
	list := mustEstatesData().Estates
	return append([]gamedata.Estate(nil), list...)
}

// Privileges возвращает копию списка привилегий.
func Privileges() []gamedata.Privilege {
	list := mustEstatesData().Privileges
	return append([]gamedata.Privilege(nil), list...)
}

// electiveMonarchyDef — «Выборная монархия» (0.13). Она доступна для смены
// правления, но не входит в случайную жеребьёвку стартовых правительств:
// так генерация мира остаётся прежней и детерминированной.
var electiveMonarchyDef = gamedata.Government{
	ID:          "elective_monarchy",
	Name:        "Выборная монархия",
	Description: "Короля выбирает Совет знати — из наследников, родни или заморских принцев. Корона не по рождению, а по итогам голосования и банкета.",
	Weight:      1,
	Modifiers:   gamedata.Modifiers{TradeMult: 0.05, ResearchMult: 0.05, ArmyMult: 0.05},
	EstateBias: map[string]float64{
		"nobility": 14, "clergy": 4, "burghers": 4, "peasants": -2, "workers": -2, "capitalists": 2,
	},
}

// Governments возвращает копию списка форм правления (включая выборную монархию).
func Governments() []gamedata.Government {
	list := mustEstatesData().Governments
	out := make([]gamedata.Government, 0, len(list)+1)
	out = append(out, list...)
	out = append(out, electiveMonarchyDef)
	return out
}

// LookupEstate ищет сословие по ID.
func LookupEstate(id string) (gamedata.Estate, bool) {
	for _, est := range mustEstatesData().Estates {
		if est.ID == id {
			return est, true
		}
	}
	return gamedata.Estate{}, false
}

// LookupPrivilege ищет привилегию по ID.
func LookupPrivilege(id string) (gamedata.Privilege, bool) {
	for _, p := range mustEstatesData().Privileges {
		if p.ID == id {
			return p, true
		}
	}
	return gamedata.Privilege{}, false
}

// LookupGovernment ищет форму правления по ID.
func LookupGovernment(id string) (gamedata.Government, bool) {
	if id == electiveMonarchyDef.ID {
		return electiveMonarchyDef, true
	}
	for _, gov := range mustEstatesData().Governments {
		if gov.ID == id {
			return gov, true
		}
	}
	return gamedata.Government{}, false
}

// PrivilegeAllowed сообщает, совместима ли привилегия с формой правления.
func PrivilegeAllowed(p gamedata.Privilege, governmentID string) bool {
	if len(p.AllowedGovernments) == 0 {
		return true
	}
	return containsString(p.AllowedGovernments, governmentID)
}

func clampLoyalty(value, lo, hi float64) float64 {
	if value < lo {
		return lo
	}
	if value > hi {
		return hi
	}
	return value
}

// randomGovernment выбирает случайную форму правления по весам.
func randomGovernment(rng *rand.Rand) string {
	govs := mustEstatesData().Governments
	total := 0
	for _, gov := range govs {
		total += gov.Weight
	}
	n := rng.Intn(total)
	for _, gov := range govs {
		if n < gov.Weight {
			return gov.ID
		}
		n -= gov.Weight
	}
	return govs[len(govs)-1].ID
}

// initialEstateStates — стартовые сословия страны по данным.
func initialEstateStates() []*EstateState {
	data := mustEstatesData()
	states := make([]*EstateState, 0, len(data.Estates))
	for _, est := range data.Estates {
		states = append(states, &EstateState{ID: est.ID, Share: est.BaseShare, Loyalty: est.LoyaltyStart})
	}
	return states
}

func normalizeShares(c *Country) {
	sum := 0.0
	for _, st := range c.Estates {
		if st.Share < 0 {
			st.Share = 0
		}
		sum += st.Share
	}
	if sum <= 0 || len(c.Estates) == 0 {
		return
	}
	for _, st := range c.Estates {
		st.Share /= sum
	}
}

// initEstates создаёт сословия стране, у которой их ещё нет.
func (e *Engine) initEstates(c *Country) {
	if c == nil || len(c.Estates) > 0 {
		return
	}
	c.Estates = initialEstateStates()
	normalizeShares(c)
}

func (e *Engine) estateState(c *Country, estateID string) *EstateState {
	if c == nil {
		return nil
	}
	for _, st := range c.Estates {
		if st.ID == estateID {
			return st
		}
	}
	return nil
}

// EstateLoyalty возвращает лояльность сословия (50, если сословия нет).
func (e *Engine) EstateLoyalty(c *Country, estateID string) float64 {
	if st := e.estateState(c, estateID); st != nil {
		return st.Loyalty
	}
	return 50
}

// EstatePopulation — сколько жителей страны принадлежит сословию.
func EstatePopulation(c *Country, estateID string) int {
	if c == nil {
		return 0
	}
	for _, st := range c.Estates {
		if st.ID == estateID {
			return int(float64(c.Population)*st.Share + 0.5)
		}
	}
	return 0
}

// PublicMood — народное довольство: средневзвешенная по населению лояльность.
func (e *Engine) PublicMood(c *Country) float64 {
	if c == nil || len(c.Estates) == 0 {
		return 50
	}
	weighted, total := 0.0, 0.0
	for _, st := range c.Estates {
		if st.Share > 0 {
			weighted += st.Loyalty * st.Share
			total += st.Share
		}
	}
	if total <= 0 {
		return 50
	}
	return weighted / total
}

// EstateWants возвращает список хотелок сословия и их выполнение.
func (e *Engine) EstateWants(c *Country, estateID string) []EstateWantStatus {
	est, ok := LookupEstate(estateID)
	if !ok {
		return nil
	}
	result := make([]EstateWantStatus, 0, len(est.Wants))
	for _, want := range est.Wants {
		if !e.estateWantActive(c, want) {
			continue
		}
		// 0.36: в живой партии старые «хотелки по запасу» заменены товарными
		// корзинами сословий (needs.go) — не считаем их дважды.
		if e.Soften && want.Resource != "" {
			continue
		}
		result = append(result, EstateWantStatus{
			Description: want.Description,
			Met:         e.estateWantMet(c, want),
		})
	}
	if e.Soften {
		result = append(result, e.estateBasketStatuses(c, estateID)...)
	}
	return result
}

// estateWantActive: хотелка появляется только с указанной эпохи и/или после
// изучения технологии — предпочтения людей меняются по мере развития.
func (e *Engine) estateWantActive(c *Country, want gamedata.EstateWant) bool {
	if c == nil {
		return false
	}
	if want.MinEra != "" {
		if era, ok := ParseEra(want.MinEra); ok && c.Era < era {
			return false
		}
	}
	if want.RequiresTech != "" && !containsString(c.Techs, want.RequiresTech) {
		return false
	}
	return true
}

func (e *Engine) estateWantMet(c *Country, want gamedata.EstateWant) bool {
	if c == nil {
		return false
	}
	if len(want.Government) > 0 && !containsString(want.Government, c.Government) {
		return false
	}
	if want.Privilege != "" && !containsString(c.Privileges, want.Privilege) {
		return false
	}
	if want.Resource != "" && resourceQuantity(c, want.Resource)+1e-9 < want.Amount {
		return false
	}
	if want.Tech != "" && !containsString(c.Techs, want.Tech) {
		return false
	}
	if want.Building != "" && e.countBuildings(c.ID, want.Building) == 0 {
		return false
	}
	if want.Law != "" && !containsString(c.Laws, want.Law) {
		return false
	}
	return true
}

// estateLoyaltyTarget — цель, к которой стремится лояльность сословия:
// 50 + предпочтения формы правления + эффект привилегий ± вклад хотелок.
func (e *Engine) estateLoyaltyTarget(c *Country, estateID string) float64 {
	target := 50.0
	if gov, ok := LookupGovernment(c.Government); ok {
		target += gov.EstateBias[estateID]
	}
	for _, privilegeID := range c.Privileges {
		if p, ok := LookupPrivilege(privilegeID); ok {
			target += p.Loyalty[estateID]
		}
	}
	for _, lawID := range c.Laws {
		if law, ok := LookupLaw(lawID); ok {
			target += law.Loyalty[estateID]
		}
	}
	if est, ok := LookupEstate(estateID); ok {
		for _, want := range est.Wants {
			if !e.estateWantActive(c, want) {
				continue
			}
			if e.Soften && want.Resource != "" {
				continue
			}
			if e.estateWantMet(c, want) {
				target += estateWantLoyalty
			} else {
				target -= estateWantLoyalty
			}
		}
	}
	if e.Soften {
		target += e.estateBasketLoyalty(c, estateID)
	}
	// Духовник при дворе успокаивает сословия.
	target += e.CourtEstateLoyaltyBonus(c)
	return clampLoyalty(target, 5, 95)
}

// industrialBuildings — постройки, которые переводят крестьян в рабочие и предпринимателей.
var industrialBuildings = map[string]bool{
	"weaver": true, "toolsmith": true, "steel_mill": true, "machine_works": true,
}

// processEstates обновляет доли сословий, лояльность и перезарядку смены власти.
func (e *Engine) processEstates(c *Country) {
	e.initEstates(c)
	if c.GovernmentCooldown > 0 {
		c.GovernmentCooldown--
	}

	// Индустриализация: доля крестьян перетекает в рабочих и предпринимателей.
	if e.World != nil {
		industrial := 0
		for _, tile := range e.World.TilesByOwner(c.ID) {
			for _, id := range tile.Buildings {
				if industrialBuildings[id] {
					industrial++
				}
			}
		}
		if industrial > 0 {
			peasants := e.estateState(c, "peasants")
			workers := e.estateState(c, "workers")
			capitalists := e.estateState(c, "capitalists")
			if peasants != nil && workers != nil && capitalists != nil && peasants.Share > 0.2 {
				step := 0.0005 * float64(industrial)
				if peasants.Share-step < 0.2 {
					step = peasants.Share - 0.2
				}
				if step > 0 {
					peasants.Share -= step
					workers.Share += step * 0.6
					capitalists.Share += step * 0.4
					normalizeShares(c)
				}
			}
		}
	}

	// Социальный лифт: люди перетекают из менее привлекательных сословий
	// в более привлекательные (сытость, города, мастерские, привилегии).
	c.EstateShiftAcc += e.processEstateMigration(c)
	e.estateMigrationChronicle(c)

	// Миграция недовольных: при лояльности ниже 12 часть сословия бежит к соседям.
	if e.World != nil {
		neighbours := e.neighboursOf(c.ID)
		if len(neighbours) > 0 {
			for _, st := range c.Estates {
				if st.Loyalty >= 12 || st.Share <= 0.06 {
					continue
				}
				if e.randIntn(100) >= 10 {
					continue
				}
				moved := 0.004
				if moved > st.Share-0.05 {
					moved = st.Share - 0.05
				}
				if moved <= 0 {
					continue
				}
				st.Share -= moved
				restShare := 1 - st.Share
				if restShare > 0 {
					for _, other := range c.Estates {
						if other != st {
							other.Share += moved * other.Share / restShare
						}
					}
				}
				normalizeShares(c)

				fleeing := int(float64(c.Population)*moved + 0.5)
				if fleeing < 1 {
					fleeing = 1
				}
				targetID := neighbours[e.randIntn(len(neighbours))]
				target, ok := e.Countries[targetID]
				if !ok {
					continue
				}
				c.Population -= fleeing
				if c.Population < 1 {
					c.Population = 1
				}
				e.removePopulationFromTiles(c, fleeing)
				target.Population += fleeing
				e.addPopulationToTiles(target, fleeing)
				if hosted := e.estateState(target, st.ID); hosted != nil {
					hosted.Loyalty = clampLoyalty(hosted.Loyalty+2, 0, 100)
				}
				estateName := st.ID
				if def, ok := LookupEstate(st.ID); ok {
					estateName = def.Name
				}
				e.addPlayersChronicle(fmt.Sprintf("%s из страны %s бегут в %s (%d чел.)", estateName, c.Name, target.Name, fleeing), c.ID, target.ID)
				break
			}
		}
	}

	for _, st := range c.Estates {
		target := e.estateLoyaltyTarget(c, st.ID)
		st.Loyalty += (target - st.Loyalty) * estateLoyaltyAdjustRate
		st.Loyalty = clampLoyalty(st.Loyalty, 0, 100)
	}
}

func (e *Engine) applyLoyaltyShift(c *Country, shifts map[string]float64, sign float64) {
	for _, st := range c.Estates {
		if delta, ok := shifts[st.ID]; ok && delta != 0 {
			st.Loyalty = clampLoyalty(st.Loyalty+sign*delta, 0, 100)
		}
	}
}

// GrantPrivilege выдаёт сословию привилегию (если она совместима с правлением).
func (e *Engine) GrantPrivilege(countryID, privilegeID string) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	priv, ok := LookupPrivilege(privilegeID)
	if !ok {
		return fmt.Errorf("unknown privilege %q", privilegeID)
	}
	if containsString(country.Privileges, privilegeID) {
		return errors.New("привилегия уже действует")
	}
	if !PrivilegeAllowed(priv, country.Government) {
		name := country.Government
		if gov, ok := LookupGovernment(country.Government); ok {
			name = gov.Name
		}
		return fmt.Errorf("привилегия несовместима с формой правления «%s»", name)
	}
	e.initEstates(country)
	country.Privileges = append(country.Privileges, privilegeID)
	e.applyLoyaltyShift(country, priv.Loyalty, 1)
	e.addCountryChronicle(country, fmt.Sprintf("В стране %s выдана привилегия «%s»", country.Name, priv.Name))
	return nil
}

// RevokePrivilege отзывает ранее выданную привилегию.
func (e *Engine) RevokePrivilege(countryID, privilegeID string) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	priv, ok := LookupPrivilege(privilegeID)
	if !ok {
		return fmt.Errorf("unknown privilege %q", privilegeID)
	}
	if !containsString(country.Privileges, privilegeID) {
		return errors.New("привилегия не выдана")
	}
	kept := country.Privileges[:0]
	for _, id := range country.Privileges {
		if id != privilegeID {
			kept = append(kept, id)
		}
	}
	country.Privileges = kept
	e.applyLoyaltyShift(country, priv.Loyalty, -1)
	e.addCountryChronicle(country, fmt.Sprintf("В стране %s отозвана привилегия «%s»", country.Name, priv.Name))
	return nil
}

// ChangeGovernment меняет форму правления: стоит казну, имеет перезарядку,
// сдвигает лояльность сословий и отзывает несовместимые привилегии.
func (e *Engine) ChangeGovernment(countryID, governmentID string) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	gov, ok := LookupGovernment(governmentID)
	if !ok {
		return fmt.Errorf("unknown government %q", governmentID)
	}
	if country.Government == governmentID {
		return errors.New("такая форма правления уже установлена")
	}
	if country.GovernmentCooldown > 0 {
		return fmt.Errorf("смена правления будет доступна через %d дн.", country.GovernmentCooldown)
	}
	if country.Treasury+1e-9 < GovernmentChangeCost {
		return fmt.Errorf("не хватает казны: нужно %d", int(GovernmentChangeCost))
	}
	e.initEstates(country)

	oldGov, _ := LookupGovernment(country.Government)
	country.Treasury -= GovernmentChangeCost
	country.Government = governmentID
	country.GovernmentCooldown = GovernmentChangeCooldown

	// Сословия, которым новая власть нравится больше, радуются, и наоборот.
	for _, st := range country.Estates {
		oldBias := oldGov.EstateBias[st.ID]
		newBias := gov.EstateBias[st.ID]
		delta := (newBias - oldBias) * 0.5
		if delta > 15 {
			delta = 15
		}
		if delta < -15 {
			delta = -15
		}
		st.Loyalty = clampLoyalty(st.Loyalty+delta, 0, 100)
	}

	// Привилегии, несовместимые с новой формой правления, отзываются.
	kept := country.Privileges[:0]
	for _, privilegeID := range country.Privileges {
		if p, ok := LookupPrivilege(privilegeID); ok && PrivilegeAllowed(p, governmentID) {
			kept = append(kept, privilegeID)
		}
	}
	country.Privileges = kept
	country.Ruler = newRuler(e.ensureRng(), governmentID)
	if country.DynastyReady {
		// 0.13: при смене правления старая династия уступает место новой,
		// а наследники и регентство формируются заново.
		e.SyncDynastyAfterRuleChange(country, false)
	}
	e.addCountryChronicle(country, fmt.Sprintf("В стране %s установлена форма правления «%s»; у власти %s", country.Name, gov.Name, RulerTitle(country.Ruler)))
	if governmentID == "republic" {
		e.StartMeme(country.ID, "republic_fever")
	}
	return nil
}
