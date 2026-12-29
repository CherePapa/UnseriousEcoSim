package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Вассалы (0.8): слабая страна может присягнуть сильному соседу, платить
// дань, вступать в его войны и со временем быть интегрированной. Сюзерен
// защищает вассала; слишком плохие отношения или слабость ведут к восстанию.
const (
	VassalIntegrationDays = 60
	VassalTributeBase     = 0.4
	VassalTributeGDP      = 0.0000015
	VassalTributeMax      = 6.0
	VassalMinRelation     = 25
)

// VassalTributeDaily — сколько казны вассал платит сюзерену в день.
// Формула одна для начисления и для подсказок интерфейса.
func VassalTributeDaily(gdp float64) float64 {
	if gdp < 0 {
		gdp = 0
	}
	t := VassalTributeBase + gdp*VassalTributeGDP
	if t > VassalTributeMax {
		t = VassalTributeMax
	}
	return t
}

// IsVassalOf сообщает, является ли countryID вассалом overlordID.
func (e *Engine) IsVassalOf(countryID, overlordID string) bool {
	c := e.Countries[countryID]
	return c != nil && c.Overlord == overlordID && overlordID != ""
}

// countryPower — грубая сила страны для проверки, кто кому может присягнуть.
func (e *Engine) countryPower(c *Country) float64 {
	if c == nil {
		return 0
	}
	return c.GDP + e.TotalArmyStrength(c.ID)*400
}

// vassalsOf возвращает вассалов страны в стабильном порядке.
func (e *Engine) vassalsOf(overlordID string) []*Country {
	var list []*Country
	for _, id := range e.CountryIDs() {
		if c := e.Countries[id]; c != nil && c.Overlord == overlordID {
			list = append(list, c)
		}
	}
	return list
}

// CanOfferVassalage проверяет, можно ли предложить стране вассалитет.
func (e *Engine) CanOfferVassalage(actorID, targetID string) error {
	actor := e.Countries[actorID]
	if actor == nil {
		return fmt.Errorf("unknown country %q", actorID)
	}
	target := e.Countries[targetID]
	if target == nil {
		return fmt.Errorf("unknown country %q", targetID)
	}
	if actorID == targetID {
		return errors.New("страна не может быть вассалом сама у себя")
	}
	if actor.Overlord != "" {
		return errors.New("вассал не может заводить собственных вассалов")
	}
	if target.Overlord != "" {
		return errors.New("у страны уже есть сюзерен")
	}
	if e.UnionOf(actorID) != nil || e.UnionOf(targetID) != nil {
		return errors.New("страны в личной унии не присягают: у них уже общая корона")
	}
	if e.IsAtWar(actorID, targetID) {
		return errors.New("сначала заключите мир, потом говорите о присяге")
	}

	if len(e.vassalsOf(targetID)) > 0 {
		return errors.New("у страны есть собственные вассалы — сначала пусть отпустит их")
	}
	if e.RelationBetween(actorID, targetID) < VassalMinRelation {
		return fmt.Errorf("отношения должны быть не ниже %d", VassalMinRelation)
	}
	if e.countryPower(actor) < e.countryPower(target)*1.35 {
		return errors.New("сюзерен должен быть заметно сильнее: нужен перевес хотя бы 1.35× по доходу и войску")
	}
	return nil
}

// OfferVassalage принимает присягу: цель становится вассалом актора.
func (e *Engine) OfferVassalage(actorID, targetID string) error {
	if err := e.CanOfferVassalage(actorID, targetID); err != nil {
		return err
	}
	actor, target := e.Countries[actorID], e.Countries[targetID]
	target.Overlord = actorID
	target.VassalIntegration = 0
	e.setRelation(actorID, targetID, maxInt(e.RelationBetween(actorID, targetID), 60))
	actor.LaughPoints += 3
	text := fmt.Sprintf("Страна %s присягнула на верность стране %s: вассал обещал платить дань, слать полки и присылать гуся к каждому празднику", target.Name, actor.Name)
	e.addPlayersChronicle(text, actorID, targetID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// BreakVassalage расторгает вассалитет (добровольно или из-за бунта).
func (e *Engine) BreakVassalage(overlordID, vassalID string) error {
	vassal := e.Countries[vassalID]
	if vassal == nil || vassal.Overlord != overlordID {
		return errors.New("эта страна не является вашим вассалом")
	}
	vassal.Overlord = ""
	vassal.VassalIntegration = 0
	text := fmt.Sprintf("Страна %s больше не вассал страны %s: договор о присяге торжественно порван (и склеен скотчем для истории)", vassal.Name, countryNameOr(e, overlordID))
	e.addPlayersChronicle(text, overlordID, vassalID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// StartVassalIntegration? Интеграция идёт сама при лояльных отношениях; см.
// processVassals. AnnexVassal присоединяет вассала после полной интеграции.
func (e *Engine) CanAnnexVassal(overlordID, vassalID string) error {
	vassal := e.Countries[vassalID]
	if vassal == nil || vassal.Overlord != overlordID {
		return errors.New("эта страна не является вашим вассалом")
	}
	if vassalID == e.PlayerCountry {
		return errors.New("нельзя присоединить страну игрока")
	}
	if vassal.VassalIntegration < VassalIntegrationDays {
		return fmt.Errorf("интеграция ещё не завершена: %d из %d дн.", vassal.VassalIntegration, VassalIntegrationDays)
	}
	return nil
}

// AnnexVassal полностью присоединяет интегрированного вассала к сюзерену.
func (e *Engine) AnnexVassal(overlordID, vassalID string) error {
	if err := e.CanAnnexVassal(overlordID, vassalID); err != nil {
		return err
	}
	overlord := e.Countries[overlordID]
	vassal := e.Countries[vassalID]
	// Переносим земли, население, казну, ресурсы и полки.
	for _, tile := range e.World.TilesByOwner(vassal.ID) {
		tile.Owner = overlord.ID
		tile.Occupier = ""
		tile.Occupation = 0
		tile.OccupationNeed = 0
		tile.FormerOwner = ""
		tile.Unrest += 15
		if tile.Unrest > UnrestMax {
			tile.Unrest = UnrestMax
		}
		tile.UnrestStage = 0
	}
	overlord.Population += vassal.Population
	overlord.Treasury += vassal.Treasury
	overlord.LaughPoints += 8
	overlord.AnnexedVassals++
	for key, res := range vassal.Resources {
		if res != nil && res.Quantity > 0 {
			addResource(overlord, key, res.Quantity)
		}
	}
	for _, army := range e.Armies {
		if army != nil && army.Owner == vassal.ID {
			army.Owner = overlord.ID
		}
	}
	// Чистим ссылки на исчезнувшую страну.
	for _, id := range e.CountryIDs() {
		if id == vassalID {
			continue
		}
		c := e.Countries[id]
		if c == nil {
			continue
		}
		c.Allies = removeString(c.Allies, vassalID)
		c.TradePartners = removeString(c.TradePartners, vassalID)
		c.RoyalTies = removeString(c.RoyalTies, vassalID)
		delete(c.Relations, vassalID)
		delete(c.Truces, vassalID)
	}
	keptWars := e.Wars[:0]
	for _, w := range e.Wars {
		if w == nil || w.Attacker == vassalID || w.Defender == vassalID {
			continue
		}
		keptWars = append(keptWars, w)
	}
	e.Wars = keptWars
	keptTributes := e.Tributes[:0]
	for _, tr := range e.Tributes {
		if tr == nil || tr.From == vassalID || tr.To == vassalID {
			continue
		}
		keptTributes = append(keptTributes, tr)
	}
	e.Tributes = keptTributes
	keptRoutes := e.TradeRoutes[:0]
	for _, r := range e.TradeRoutes {
		if r == nil || r.From == vassalID || r.To == vassalID {
			continue
		}
		keptRoutes = append(keptRoutes, r)
	}
	e.TradeRoutes = keptRoutes
	e.removeUnionWith(vassalID)
	e.removeClaimsWith(vassalID)
	delete(e.Countries, vassalID)
	e.World.InvalidateIndex()
	e.EnsureCapitals()
	text := fmt.Sprintf("Страна %s окончательно вошла в состав страны %s: вассальная присяга заменена на общий герб, а бывшие послы получили почётные грамоты", vassal.Name, overlord.Name)
	e.addPlayersChronicle(text, overlordID, vassalID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// processVassals начисляет дань, двигает интеграцию и зовёт вассала на войну.
func (e *Engine) processVassals(c *Country) {
	if c == nil || c.Overlord == "" {
		return
	}
	overlord := e.Countries[c.Overlord]
	if overlord == nil {
		c.Overlord = ""
		c.VassalIntegration = 0
		return
	}
	// Бунт: слишком плохие отношения или война с сюзереном.
	if e.IsAtWar(c.ID, overlord.ID) || e.RelationBetween(c.ID, overlord.ID) < -20 {
		old := c.Overlord
		c.Overlord = ""
		c.VassalIntegration = 0
		text := fmt.Sprintf("Вассал страны %s — страна %s — восстал и объявил о независимости", countryNameOr(e, old), c.Name)
		e.addPlayersChronicle(text, c.ID, old)
		e.addWorldNews("Жёлтая газета: " + text)
		return
	}
	// Дань сюзерену. Отрицательная казна (долги, события) не должна
	// превращать дань в обратный подарок от сюзерена вассалу.
	tribute := VassalTributeDaily(c.GDP)
	paid := math.Min(c.Treasury, tribute)
	if paid > 0 {
		c.Treasury -= paid
		overlord.Treasury += paid
	}
	// Интеграция идёт при нормальных отношениях.
	if e.RelationBetween(c.ID, overlord.ID) >= 40 && c.VassalIntegration < VassalIntegrationDays {
		c.VassalIntegration++
		if c.VassalIntegration == VassalIntegrationDays {
			text := fmt.Sprintf("Страна %s полностью интегрирована в состав страны %s — теперь можно оформить присоединение", c.Name, overlord.Name)
			e.addPlayersChronicle(text, c.ID, overlord.ID)
		}
	}
	// Вассал вступает в войны сюзерена.
	wars := append([]*WarState(nil), e.Wars...)
	for _, w := range wars {
		if w == nil {
			continue
		}
		enemyID := ""
		if w.Attacker == overlord.ID {
			enemyID = w.Defender
		} else if w.Defender == overlord.ID {
			enemyID = w.Attacker
		}
		if enemyID == "" || enemyID == c.ID {
			continue
		}
		if other := e.Countries[enemyID]; other == nil || other.Overlord == overlord.ID {
			continue
		}
		if !e.IsAtWar(c.ID, enemyID) {
			_ = e.declareWarInternal(c.ID, enemyID, false)
		}
	}
}

func countryNameOr(e *Engine, id string) string {
	if c := e.Countries[id]; c != nil {
		return c.Name
	}
	return id
}

// aiVassals — ИИ изредка принимает присягу слабых соседей и присоединяет
// интегрированных вассалов. Игрока в вассалы ИИ не берёт.
func (e *Engine) aiVassals(c *Country) {
	if c == nil || c.ID == e.PlayerCountry || e.PlayerCountry == "" {
		return
	}
	for _, v := range e.vassalsOf(c.ID) {
		if v.ID != e.PlayerCountry && v.VassalIntegration >= VassalIntegrationDays {
			if e.AnnexVassal(c.ID, v.ID) == nil {
				return
			}
		}
	}
	// Даём игроку время присмотреться к слабым соседям: ИИ начинает
	// принимать присягу не раньше 360-го дня и делает это не спеша.
	if c.Overlord != "" || e.Time < 360 {
		return
	}
	if (e.Time/AIInterval+countryStagger(c.ID))%36 != 0 {
		return
	}
	for _, nid := range e.neighboursOf(c.ID) {
		if nid == e.PlayerCountry {
			continue
		}
		if e.CanOfferVassalage(c.ID, nid) == nil {
			if e.OfferVassalage(c.ID, nid) == nil {
				return
			}
		}
	}
}
