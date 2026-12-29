package simulation

import (
	"errors"
	"fmt"
	"sort"
)

// Параметры дипломатии между странами.
const (
	CountryRelationMin = -100
	CountryRelationMax = 100

	AllianceMinRelation       = 60
	TradeAgreementMinRelation = 35
	CountryGiftCost           = 80.0
	CountryGiftRelationGain   = 10

	TruceDays   = 120
	WarMaxDays  = 120
	WarMaxScore = 90
)

// WarState — война между двумя странами.
type WarState struct {
	Attacker  string `json:"attacker"`
	Defender  string `json:"defender"`
	StartedAt int    `json:"started_at"`
	EndsAt    int    `json:"ends_at"`
	Score     int    `json:"score"` // >0 — перевес нападающего, <0 — защитника
}

// ---------- Отношения, союзы и торговые договоры ----------

func (e *Engine) ensureRelationMaps(a, b *Country) {
	if a.Relations == nil {
		a.Relations = make(map[string]int)
	}
	if b.Relations == nil {
		b.Relations = make(map[string]int)
	}
}

// RelationBetween возвращает отношение страны a к стране b (-100..100).
func (e *Engine) RelationBetween(a, b string) int {
	country := e.Countries[a]
	if country == nil || country.Relations == nil {
		return 0
	}
	return country.Relations[b]
}

func (e *Engine) setRelation(a, b string, value int) {
	ca, cb := e.Countries[a], e.Countries[b]
	if ca == nil || cb == nil || a == b {
		return
	}
	if value < CountryRelationMin {
		value = CountryRelationMin
	}
	if value > CountryRelationMax {
		value = CountryRelationMax
	}
	e.ensureRelationMaps(ca, cb)
	ca.Relations[b] = value
	cb.Relations[a] = value
}

// ChangeRelations сдвигает взаимное отношение двух стран.
func (e *Engine) ChangeRelations(a, b string, delta int) {
	if a == b {
		return
	}
	e.setRelation(a, b, e.RelationBetween(a, b)+delta)
}

// IsAlly сообщает, состоят ли страны в союзе.
func (e *Engine) IsAlly(a, b string) bool {
	c := e.Countries[a]
	return c != nil && containsString(c.Allies, b)
}

// IsTradePartner сообщает, есть ли торговый договор между странами.
func (e *Engine) IsTradePartner(a, b string) bool {
	c := e.Countries[a]
	return c != nil && containsString(c.TradePartners, b)
}

// IsAtWar сообщает, воюют ли страны друг с другом.
func (e *Engine) IsAtWar(a, b string) bool {
	return e.warBetween(a, b) != nil
}

func (e *Engine) warBetween(a, b string) *WarState {
	for _, w := range e.Wars {
		if (w.Attacker == a && w.Defender == b) || (w.Attacker == b && w.Defender == a) {
			return w
		}
	}
	return nil
}

// TruceLeft — сколько дней перемирия осталось между странами.
func (e *Engine) TruceLeft(a, b string) int {
	c := e.Countries[a]
	if c == nil || c.Truces == nil {
		return 0
	}
	return c.Truces[b]
}

func removeString(list []string, value string) []string {
	kept := list[:0]
	for _, item := range list {
		if item != value {
			kept = append(kept, item)
		}
	}
	return kept
}

func (e *Engine) removeTradePartner(a, b string) {
	if ca, cb := e.Countries[a], e.Countries[b]; ca != nil && cb != nil {
		ca.TradePartners = removeString(ca.TradePartners, b)
		cb.TradePartners = removeString(cb.TradePartners, a)
	}
}

func (e *Engine) removeAlly(a, b string) {
	if ca, cb := e.Countries[a], e.Countries[b]; ca != nil && cb != nil {
		ca.Allies = removeString(ca.Allies, b)
		cb.Allies = removeString(cb.Allies, a)
	}
}

// diplomaticPartnersCount — число уникальных союзников и торговых партнёров.
func (e *Engine) diplomaticPartnersCount(c *Country) int {
	if c == nil {
		return 0
	}
	seen := map[string]bool{}
	for _, id := range c.Allies {
		if _, ok := e.Countries[id]; ok && id != c.ID {
			seen[id] = true
		}
	}
	for _, id := range c.TradePartners {
		if _, ok := e.Countries[id]; ok && id != c.ID {
			seen[id] = true
		}
	}
	return len(seen)
}

// countryContext проверяет две разные существующие страны.
func (e *Engine) countryPair(a, b string) (*Country, *Country, error) {
	ca, ok := e.Countries[a]
	if !ok {
		return nil, nil, fmt.Errorf("unknown country %q", a)
	}
	cb, ok := e.Countries[b]
	if !ok {
		return nil, nil, fmt.Errorf("unknown country %q", b)
	}
	if a == b {
		return nil, nil, errors.New("нельзя выбрать собственную страну")
	}
	return ca, cb, nil
}

// SendGiftToCountry отправляет подарок другой стране: отношение +10 за 80 казны.
func (e *Engine) SendGiftToCountry(fromID, toID string) error {
	from, _, err := e.countryPair(fromID, toID)
	if err != nil {
		return err
	}
	if e.RelationBetween(fromID, toID) >= CountryRelationMax {
		return errors.New("отношения и так отличные")
	}
	if from.Treasury+1e-9 < CountryGiftCost {
		return fmt.Errorf("не хватает казны: нужно %d", int(CountryGiftCost))
	}
	wasChatMember := e.isChatMember(fromID, toID)
	from.Treasury -= CountryGiftCost
	e.ChangeRelations(fromID, toID, CountryGiftRelationGain)
	from.LaughPoints += 1
	e.addPlayersChronicle(fmt.Sprintf("Страна %s отправила дары стране %s", from.Name, e.Countries[toID].Name), fromID, toID)
	e.chatLeftAfterGift(fromID, toID, wasChatMember)
	return nil
}

// ProposeTrade заключает торговый договор (нужно отношение ≥ 35 и не война).
func (e *Engine) ProposeTrade(fromID, toID string) error {
	from, to, err := e.countryPair(fromID, toID)
	if err != nil {
		return err
	}
	if e.IsTradePartner(fromID, toID) {
		return errors.New("торговый договор уже заключён")
	}
	if e.IsAtWar(fromID, toID) {
		return errors.New("во время войны о торговле не может быть речи")
	}
	if rel := e.RelationBetween(fromID, toID); rel < TradeAgreementMinRelation {
		return fmt.Errorf("нужно отношение ≥ %d (сейчас %d)", TradeAgreementMinRelation, rel)
	}
	from.TradePartners = append(from.TradePartners, toID)
	to.TradePartners = append(to.TradePartners, fromID)
	e.addPlayersChronicle(fmt.Sprintf("Страны %s и %s заключили торговый договор", from.Name, to.Name), fromID, toID)
	e.addWorldNews(fmt.Sprintf("Торговый договор: %s и %s", from.Name, to.Name))
	return nil
}

// ProposeAlliance заключает союз (нужно отношение ≥ 60 и не война).
func (e *Engine) ProposeAlliance(fromID, toID string) error {
	if e.IsVassalOf(fromID, toID) || e.IsVassalOf(toID, fromID) {
		return errors.New("сюзерен и вассал уже связаны присягой — союз тут лишний")
	}
	from, to, err := e.countryPair(fromID, toID)
	if err != nil {
		return err
	}
	if e.IsAlly(fromID, toID) {
		return errors.New("страны уже союзники")
	}
	if e.IsAtWar(fromID, toID) {
		return errors.New("нельзя заключить союз с врагом")
	}
	if rel := e.RelationBetween(fromID, toID); rel < AllianceMinRelation {
		return fmt.Errorf("нужно отношение ≥ %d (сейчас %d)", AllianceMinRelation, rel)
	}
	from.Allies = append(from.Allies, toID)
	to.Allies = append(to.Allies, fromID)
	e.addPlayersChronicle(fmt.Sprintf("Страны %s и %s заключили союз", from.Name, to.Name), fromID, toID)
	e.addWorldNews(fmt.Sprintf("Союз: %s и %s", from.Name, to.Name))
	return nil
}

// BreakAlliance расторгает союз; отношения падают на 20.
func (e *Engine) BreakAlliance(fromID, toID string) error {
	from, _, err := e.countryPair(fromID, toID)
	if err != nil {
		return err
	}
	if !e.IsAlly(fromID, toID) {
		return errors.New("страны не союзники")
	}
	e.removeAlly(fromID, toID)
	e.ChangeRelations(fromID, toID, -20)
	e.addPlayersChronicle(fmt.Sprintf("Страна %s расторгла союз со страной %s", from.Name, e.Countries[toID].Name), fromID, toID)
	return nil
}

// CountriesBorderWith сообщает, имеют ли страны общую границу.
func (e *Engine) CountriesBorderWith(a, b string) bool {
	return e.countriesBorderWith(a, b)
}

// countriesBorderWith сообщает, имеют ли страны общую границу.
// BorderCountries возвращает соседей страны по границе в стабильном порядке
// (0.18: используется «Гусиным советником» и интерфейсом).
func (e *Engine) BorderCountries(countryID string) []string {
	if e.World == nil || e.Countries[countryID] == nil {
		return nil
	}
	var ids []string
	for _, id := range e.CountryIDs() {
		if id == countryID {
			continue
		}
		if e.countriesBorderWith(countryID, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (e *Engine) countriesBorderWith(a, b string) bool {
	if e.World == nil {
		return false
	}
	owned := make(map[[2]int]bool)
	for _, tile := range e.World.TilesByOwner(b) {
		owned[[2]int{tile.Q, tile.R}] = true
	}
	for _, tile := range e.World.TilesByOwner(a) {
		for _, d := range axialDirections {
			if owned[[2]int{tile.Q + d[0], tile.R + d[1]}] {
				return true
			}
		}
	}
	return false
}

// DeclareWar объявляет войну соседней стране, поднимает наглость нападающего
// и призывает союзников защитника вступиться.
func (e *Engine) DeclareWar(attackerID, defenderID string) error {
	if err := e.declareWarInternal(attackerID, defenderID, true); err != nil {
		return err
	}
	e.callAlliesToWar(attackerID, defenderID)
	return nil
}

// declareWarInternal добавляет войну; aggressive управляет ростом «наглости»
// (оборонный призыв союзника или выход соседского чата наглость не растят).
func (e *Engine) declareWarInternal(attackerID, defenderID string, aggressive bool) error {
	attacker, defender, err := e.countryPair(attackerID, defenderID)
	if err != nil {
		return err
	}
	if e.IsAtWar(attackerID, defenderID) {
		return errors.New("страны уже воюют")
	}
	if aggressive && e.IsAlly(attackerID, defenderID) {
		return errors.New("нельзя напасть на союзника: сначала расторгните союз")
	}
	if attacker.Overlord == defenderID || defender.Overlord == attackerID {
		return errors.New("сюзерен и вассал не воюют друг с другом: сначала расторгните присягу")
	}
	if e.InUnion(attackerID, defenderID) {
		return errors.New("страны связаны личной унией: общая корона не воюет сама с собой")
	}
	if left := e.TruceLeft(attackerID, defenderID); left > 0 {
		return fmt.Errorf("действует перемирие: ещё %d дн.", left)
	}
	if e.World == nil {
		return errors.New("world is not generated")
	}
	// Оборонный призыв союзника или выход соседского чата не требуют общей
	// границы: союзник может прийти на помощь издалека.
	if aggressive && !e.countriesBorderWith(attackerID, defenderID) {
		return errors.New("война возможна только с соседней страной")
	}
	// Война разрывает торговый договор.
	e.removeTradePartner(attackerID, defenderID)
	if rel := e.RelationBetween(attackerID, defenderID); rel > -50 {
		e.setRelation(attackerID, defenderID, -50)
	}
	w := &WarState{
		Attacker:  attackerID,
		Defender:  defenderID,
		StartedAt: e.Time,
		EndsAt:    e.Time + WarMaxDays,
	}
	e.Wars = append(e.Wars, w)
	if aggressive {
		attacker.Aggression = clampAggression(attacker.Aggression + 5)
	}
	e.addPlayersChronicle(fmt.Sprintf("Страна %s объявила войну стране %s", attacker.Name, defender.Name), attackerID, defenderID)
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: война! %s напала на %s", attacker.Name, defender.Name))
	return nil
}

// MakePeace заключает мир между воюющими странами.
func (e *Engine) MakePeace(countryID, otherID string) error {
	if _, _, err := e.countryPair(countryID, otherID); err != nil {
		return err
	}
	w := e.warBetween(countryID, otherID)
	if w == nil {
		return errors.New("страны не воюют")
	}
	e.makePeaceInternal(w)
	return nil
}

func (e *Engine) makePeaceInternal(w *WarState) {
	if w == nil {
		return
	}
	kept := e.Wars[:0]
	for _, current := range e.Wars {
		if current != w {
			kept = append(kept, current)
		}
	}
	e.Wars = kept
	att, def := e.Countries[w.Attacker], e.Countries[w.Defender]
	if att == nil || def == nil {
		return
	}
	if att.Truces == nil {
		att.Truces = make(map[string]int)
	}
	if def.Truces == nil {
		def.Truces = make(map[string]int)
	}
	att.Truces[w.Defender] = TruceDays
	def.Truces[w.Attacker] = TruceDays
	e.ChangeRelations(w.Attacker, w.Defender, 20)
	// Мир успокаивает кухни.
	for _, c := range []*Country{att, def} {
		c.WarWeariness = clampWeariness(c.WarWeariness - 20)
		for c.KitchenStage > 0 && c.WarWeariness < 20*c.KitchenStage {
			c.KitchenStage--
		}
	}
	// Незакреплённые оккупации между бывшими врагами снимаются, войска идут домой.
	if e.World != nil {
		for _, tile := range e.World.Tiles {
			if tile.Occupier == "" {
				continue
			}
			if (tile.Owner == w.Attacker && tile.Occupier == w.Defender) ||
				(tile.Owner == w.Defender && tile.Occupier == w.Attacker) {
				e.clearOccupation(tile)
			}
		}
	}
	e.peaceReturnArmies(w.Attacker, w.Defender)
	e.addPlayersChronicle(fmt.Sprintf("Страны %s и %s заключили мир (перемирие %d дн.)", att.Name, def.Name, TruceDays), w.Attacker, w.Defender)
	e.addWorldNews(fmt.Sprintf("Мир: %s и %s прекратили войну", att.Name, def.Name))
}

// peaceReturnArmies останавливает походы и отводит полки обеих стран с чужой земли.
func (e *Engine) peaceReturnArmies(aID, bID string) {
	if e.World == nil {
		return
	}
	for _, a := range e.Armies {
		if a == nil || (a.Owner != aID && a.Owner != bID) {
			continue
		}
		tile := e.World.TileAt(a.Q, a.R)
		if tile != nil && tile.Owner != a.Owner {
			e.retreatArmyFrom(a, -99999, -99999, false)
		} else {
			a.Moving = false
			a.Path = nil
			a.MoveDaysLeft = 0
		}
	}
}

// processWars завершает войны, срок которых истёк. Бои и захваты гексов
// теперь ведут полки на карте (см. armies.go).
func (e *Engine) processWars() {
	if len(e.Wars) == 0 {
		return
	}
	active := append([]*WarState(nil), e.Wars...)
	for _, w := range active {
		if e.warBetween(w.Attacker, w.Defender) != w {
			continue
		}
		att, def := e.Countries[w.Attacker], e.Countries[w.Defender]
		if att == nil || def == nil || e.Time >= w.EndsAt {
			e.makePeaceInternal(w)
		}
	}
}

// processCountryDiplomacy: перемирия, торговый доход и медленное примирение.
func (e *Engine) processCountryDiplomacy(c *Country) {
	if c == nil {
		return
	}
	for other, left := range c.Truces {
		if left <= 1 {
			delete(c.Truces, other)
		} else {
			c.Truces[other] = left - 1
		}
	}

	ids := e.CountryIDs()
	// Отношения медленно возвращаются к нейтральным (раз в 30 дней, по паре).
	if e.Time > 0 && e.Time%30 == 0 {
		for _, otherID := range ids {
			if otherID == c.ID || otherID < c.ID {
				continue
			}
			if e.IsAlly(c.ID, otherID) {
				continue
			}
			rel := e.RelationBetween(c.ID, otherID)
			switch {
			case rel > 0:
				e.setRelation(c.ID, otherID, rel-1)
			case rel < 0:
				e.setRelation(c.ID, otherID, rel+1)
			}
		}
	}

	// Торговые партнёры приносят небольшую прибыль.
	if len(c.TradePartners) > 0 {
		partners := append([]string(nil), c.TradePartners...)
		sort.Strings(partners)
		for _, partnerID := range partners {
			partner := e.Countries[partnerID]
			if partner == nil || e.IsAtWar(c.ID, partnerID) {
				continue
			}
			// Прибыль скромная: это бонус к торговле, а не печатный станок.
			c.Treasury += 0.15 + 0.000003*(c.GDP+partner.GDP)
		}
	}
}
