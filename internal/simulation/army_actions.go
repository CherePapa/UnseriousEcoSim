package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Действия с полками (0.11): пополнение в своём городе/столице, объединение
// и разделение полков на одном гексе.
const ArmyMinSplit = 100

// ReinforceOffer — условия пополнения полка до штатной численности.
type ReinforceOffer struct {
	Missing  int
	Treasury float64
	Tools    float64
	Iron     float64
	Wheat    float64 // 0.36: провиант на пополнение (0 в тестах без Soften)
	Reason   string
}

// ArmyReinforceOffer рассчитывает, сколько людей и ресурсов нужно на пополнение.
func (e *Engine) ArmyReinforceOffer(countryID, armyID string) ReinforceOffer {
	c := e.Countries[countryID]
	army := e.LookupArmy(armyID)
	if c == nil || army == nil || army.Owner != countryID {
		return ReinforceOffer{Reason: "полк не найден"}
	}
	if army.Moving {
		return ReinforceOffer{Reason: "полк в пути — сначала дождитесь привала"}
	}
	if e.BattleAt(army.Q, army.R) != nil {
		return ReinforceOffer{Reason: "нельзя пополнять полк прямо посреди битвы"}
	}
	tile := e.World.TileAt(army.Q, army.R)
	if tile == nil || tile.Owner != countryID {
		return ReinforceOffer{Reason: "пополнять полк можно только на своей земле"}
	}
	isCapital := c.HasCapital && c.CapitalQ == army.Q && c.CapitalR == army.R
	if tile.City <= 0 && !isCapital {
		return ReinforceOffer{Reason: "нужен свой город или столица"}
	}
	missing := int(math.Round(army.MaxStrength - army.Strength))
	if missing < 1 {
		return ReinforceOffer{Reason: "полк уже полностью укомплектован"}
	}
	remaining := e.ArmyLimit(countryID) - int(math.Round(e.TotalArmyStrength(countryID)))
	if remaining < 1 {
		return ReinforceOffer{Reason: "лимит армии исчерпан — сначала расширьте население или эпоху"}
	}
	if missing > remaining {
		missing = remaining
	}
	popAvail := c.Population - 1
	if tile.Population-1 < popAvail {
		popAvail = tile.Population - 1
	}
	if popAvail < 1 {
		return ReinforceOffer{Reason: "мало населения для набора пополнения"}
	}
	if missing > popAvail {
		missing = popAvail
	}
	if e.Soften && c.ArmyUnsupplied > 0 {
		return ReinforceOffer{Reason: "полки не снабжены — сначала наладьте снабжение"}
	}
	treasury := math.Ceil(0.05 * float64(missing))
	if treasury < 1 {
		treasury = 1
	}
	tools := math.Ceil(0.01 * float64(missing))
	iron := math.Ceil(0.004 * float64(missing))
	wheat := 0.0
	if e.Soften {
		wheat = math.Ceil(ArmyReinforceWheatPerSoldier * float64(missing))
		if wheat < 1 {
			wheat = 1
		}
	}
	offer := ReinforceOffer{Missing: missing, Treasury: treasury, Tools: tools, Iron: iron, Wheat: wheat}
	switch {
	case c.Treasury+1e-9 < treasury:
		offer.Reason = fmt.Sprintf("нужно %.0f казны на пополнение", treasury)
	case resourceQuantity(c, "tools")+1e-9 < tools:
		offer.Reason = fmt.Sprintf("нужно %.0f инструментов на пополнение", tools)
	case resourceQuantity(c, "iron")+1e-9 < iron:
		offer.Reason = fmt.Sprintf("нужно %.0f железа на пополнение", iron)
	case e.Soften && resourceQuantity(c, "wheat")+1e-9 < wheat:
		offer.Reason = fmt.Sprintf("нужно %.0f пшеницы на пополнение", wheat)
	}
	return offer
}

// ReinforceArmy пополняет полк в своём городе или столице.
func (e *Engine) ReinforceArmy(countryID, armyID string) error {
	c := e.Countries[countryID]
	army := e.LookupArmy(armyID)
	if c == nil || army == nil || army.Owner != countryID {
		return errors.New("полк не найден")
	}
	offer := e.ArmyReinforceOffer(countryID, armyID)
	if offer.Reason != "" {
		return errors.New(offer.Reason)
	}
	tile := e.World.TileAt(army.Q, army.R)
	c.Treasury -= offer.Treasury
	spendResource(c, "tools", offer.Tools)
	spendResource(c, "iron", offer.Iron)
	if offer.Wheat > 0 {
		spendResource(c, "wheat", offer.Wheat)
	}
	c.Population -= offer.Missing
	if c.Population < 1 {
		c.Population = 1
	}
	if tile != nil {
		tile.Population -= offer.Missing
		if tile.Population < 1 {
			tile.Population = 1
		}
	}
	army.Strength += float64(offer.Missing)
	if army.Strength > army.MaxStrength {
		army.Strength = army.MaxStrength
	}
	army.Morale = clampMorale(army.Morale + 8)
	e.addCountryChronicle(c, fmt.Sprintf("Полк «%s» пополнен на %d чел. в городе (%d; %d): новобранцы уже умеют маршировать в ногу хотя бы в одну сторону",
		army.Name, offer.Missing, army.Q, army.R))
	return nil
}

func (e *Engine) battleAtTileForMerge(army *Army) *Battle {
	if army == nil {
		return nil
	}
	return e.BattleAt(army.Q, army.R)
}

// MergeArmies объединяет все стоящие на гексе полки страны в один (keepID).
func (e *Engine) MergeArmies(countryID, keepID string) error {
	keep := e.LookupArmy(keepID)
	if keep == nil || keep.Owner != countryID {
		return errors.New("полк не найден")
	}
	if keep.Moving {
		return errors.New("нельзя объединять полки в пути")
	}
	if e.battleAtTileForMerge(keep) != nil {
		return errors.New("нельзя объединять полки прямо посреди битвы")
	}
	var others []*Army
	for _, a := range e.Armies {
		if a == nil || a == keep || a.Owner != countryID || a.Q != keep.Q || a.R != keep.R || a.Strength <= 0 {
			continue
		}
		if a.Moving {
			continue
		}
		others = append(others, a)
	}
	if len(others) == 0 {
		return errors.New("на гексе нет других полков для объединения")
	}
	totalStrength := keep.Strength
	totalMax := keep.MaxStrength
	moraleWeighted := keep.Morale * keep.Strength
	for _, a := range others {
		totalStrength += a.Strength
		totalMax += a.MaxStrength
		if a.Wins > keep.Wins {
			keep.Wins = a.Wins
		}
		moraleWeighted += a.Morale * a.Strength
	}
	// Убираем влитые полки.
	merged := map[string]bool{}
	for _, a := range others {
		merged[a.ID] = true
	}
	kept := e.Armies[:0]
	for _, a := range e.Armies {
		if a != nil && !merged[a.ID] {
			kept = append(kept, a)
		}
	}
	e.Armies = kept
	keep.Strength = totalStrength
	keep.MaxStrength = totalMax
	if totalStrength > 0 {
		keep.Morale = clampMorale(moraleWeighted / totalStrength)
	}
	if c := e.Countries[countryID]; c != nil {
		e.addCountryChronicle(c, fmt.Sprintf("Полки объединены под знаменем «%s»: теперь в нём %d чел. и одна общая очередь за кашей",
			keep.Name, int(math.Round(keep.Strength))))
	}
	return nil
}

// SplitArmy делит полк пополам: половина остаётся под старым знаменем, вторая
// получает новое. Нужно, чтобы прикрыть два направления сразу.
func (e *Engine) SplitArmy(countryID, armyID string) error {
	c := e.Countries[countryID]
	army := e.LookupArmy(armyID)
	if c == nil || army == nil || army.Owner != countryID {
		return errors.New("полк не найден")
	}
	if army.Moving {
		return errors.New("нельзя делить полк в пути")
	}
	if e.BattleAt(army.Q, army.R) != nil {
		return errors.New("нельзя делить полк прямо посреди битвы")
	}
	if army.Strength < ArmyMinSplit {
		return fmt.Errorf("для разделения нужно хотя бы %d солдат", ArmyMinSplit)
	}
	newStrength := math.Floor(army.Strength / 2)
	newMax := math.Floor(army.MaxStrength / 2)
	if newStrength < 50 {
		return errors.New("в отряде останется слишком мало людей")
	}
	army.Strength -= newStrength
	army.MaxStrength -= newMax
	if army.MaxStrength < army.Strength {
		army.MaxStrength = army.Strength
	}
	c.ArmyCounter++
	name := fmt.Sprintf("%d-й полк", c.ArmyCounter)
	created := e.addArmy(c.ID, name, army.Q, army.R, newStrength, army.Morale)
	created.MaxStrength = newMax
	if created.MaxStrength < created.Strength {
		created.MaxStrength = created.Strength
	}
	e.addCountryChronicle(c, fmt.Sprintf("Полк «%s» разделён: %s уходит отдельным отрядом (%d чел.)",
		army.Name, name, int(math.Round(created.Strength))))
	return nil
}
