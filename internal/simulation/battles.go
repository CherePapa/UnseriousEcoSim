package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Многодневные битвы (0.11): полки сходятся на гексе и бьются раунд за
// раундом. Ширина фронта зависит от местности, часть полков стоит в резерве
// и входит в бой по мере выбывания передних. Стороны выбирают тактику
// (Строй / Натиск / Обход / Окоп / Гусиный клич), тактики образуют
// «камень-ножницы-бумагу», а рельеф, река, город и мораль решают исход.
const (
	BattleMaxDays          = 7
	BattleFrontageOpen     = 4
	BattleFrontageRough    = 3
	BattleFrontageMount    = 2
	BattleCasualtyFactor   = 0.05
	BattleGooseMoraleGain  = 15.0
	BattleGooseMoraleShake = 10.0

	BattleTacticLine     = "line"     // Строй
	BattleTacticAssault  = "assault"  // Натиск
	BattleTacticFlank    = "flank"    // Обход
	BattleTacticEntrench = "entrench" // Окоп
	BattleTacticGoose    = "goose"    // Гусиный клич
)

// BattleTacticDef — описание боевой тактики.
type BattleTacticDef struct {
	ID          string
	Title       string
	Description string
	Effect      string
}

var battleTacticDefs = []BattleTacticDef{
	{
		ID: BattleTacticLine, Title: "Строй",
		Description: "Полки стоят ровно, знамёна по линейке, барабанщик сбивается с шага, но держит ритм. Надёжно и без выкрутасов.",
		Effect:      "Без бонусов и штрафов — универсальная тактика на любой рельеф",
	},
	{
		ID: BattleTacticAssault, Title: "Натиск",
		Description: "Вперёд, на штыки и на принцип! Генералы обещают, что так будет быстрее, а лекари уже готовят носилки.",
		Effect:      "+22% урона, но +12% собственных потерь; бьёт «Обход», уступает «Окопу»",
	},
	{
		ID: BattleTacticFlank, Title: "Обход",
		Description: "Полки уходят в обход через огороды и овраги, чтобы ударить в тыл. В горах и лесу обходчики теряются и находят только малинник.",
		Effect:      "+35% урона по морали; бьёт «Окоп», уступает «Натиску»; в лесу, холмах и горах слабее",
	},
	{
		ID: BattleTacticEntrench, Title: "Окоп",
		Description: "Лопата — лучший друг пехоты. Полки зарываются в землю, выставляют рогатки и вспоминают, как хорошо было на кухне.",
		Effect:      "−26% получаемого урона, но −18% своего урона; бьёт «Натиск», уступает «Обходу»",
	},
	{
		ID: BattleTacticGoose, Title: "Гусиный клич",
		Description: "Боевой гусь (или трофейный, или при Воеводе) издаёт клич, от которого у чужих полков немеют барабанные перепонки, а у своих просыпается совесть.",
		Effect:      "Один раз за битву: +15 морали своим полкам, −10 морали чужим; +2 смеха",
	},
}

// BattleTactics возвращает копию каталога тактик.
func BattleTactics() []BattleTacticDef {
	return append([]BattleTacticDef(nil), battleTacticDefs...)
}

// LookupBattleTactic ищет тактику по ID.
func LookupBattleTactic(id string) (BattleTacticDef, bool) {
	for _, def := range battleTacticDefs {
		if def.ID == id {
			return def, true
		}
	}
	return BattleTacticDef{}, false
}

// BattleTacticTitle — название тактики для интерфейса.
func BattleTacticTitle(id string) string {
	if def, ok := LookupBattleTactic(id); ok {
		return def.Title
	}
	return "Строй"
}

// Battle — активная многодневная битва на гексе.
type Battle struct {
	ID         string `json:"id"`
	Q          int    `json:"q"`
	R          int    `json:"r"`
	AttackerID string `json:"attacker_id"`
	DefenderID string `json:"defender_id"`
	StartedAt  int    `json:"started_at"`
	Days       int    `json:"days"`
	Round      int    `json:"round"`
	MaxDays    int    `json:"max_days"`

	AttackerTactic     string   `json:"attacker_tactic,omitempty"`
	DefenderTactic     string   `json:"defender_tactic,omitempty"`
	AttackerGooseUsed  bool     `json:"attacker_goose_used,omitempty"`
	DefenderGooseUsed  bool     `json:"defender_goose_used,omitempty"`
	AttackerLosses     int      `json:"attacker_losses,omitempty"`
	DefenderLosses     int      `json:"defender_losses,omitempty"`
	StartAttackerPower float64  `json:"start_attacker_power,omitempty"`
	StartDefenderPower float64  `json:"start_defender_power,omitempty"`
	StartAttackerSize  float64  `json:"start_attacker_size,omitempty"`
	StartDefenderSize  float64  `json:"start_defender_size,omitempty"`
	Log                []string `json:"log,omitempty"`
}

type battleTacticMods struct {
	dealt  float64
	taken  float64
	morale float64
}

// BattleGooseAvailable — доступен ли «Гусиный клич» стране.
func (e *Engine) BattleGooseAvailable(c *Country) bool {
	if c == nil {
		return false
	}
	if c.GooseDays > 0 {
		return true
	}
	return e.CourtierInSlot(c, CourtSlotMarshal) != nil
}

func battleTacticModifiers(tactic, enemy string, tile *Tile) battleTacticMods {
	mods := battleTacticMods{dealt: 1, taken: 1, morale: 1}
	switch tactic {
	case BattleTacticAssault:
		mods.dealt, mods.taken, mods.morale = 1.22, 1.12, 1.05
	case BattleTacticEntrench:
		mods.dealt, mods.taken, mods.morale = 0.82, 0.74, 1.0
	case BattleTacticFlank:
		mods.dealt, mods.taken, mods.morale = 0.95, 1.0, 1.35
		if tile != nil && (tile.Terrain == TerrainMountains || tile.Terrain == TerrainForest || tile.Terrain == TerrainHills) {
			mods.dealt *= 0.8
			mods.morale *= 0.7
		}
	}
	// Камень-ножницы-бумага: Натиск → Обход → Окоп → Натиск.
	switch {
	case tactic == BattleTacticAssault && enemy == BattleTacticFlank:
		mods.dealt *= 1.15
	case tactic == BattleTacticFlank && enemy == BattleTacticAssault:
		mods.dealt *= 0.86
		mods.morale *= 0.9
	case tactic == BattleTacticFlank && enemy == BattleTacticEntrench:
		mods.dealt *= 1.12
		mods.morale *= 1.15
	case tactic == BattleTacticEntrench && enemy == BattleTacticFlank:
		mods.taken *= 1.12
	case tactic == BattleTacticEntrench && enemy == BattleTacticAssault:
		mods.taken *= 0.82
	case tactic == BattleTacticAssault && enemy == BattleTacticEntrench:
		mods.dealt *= 0.9
	}
	return mods
}

// BattleAt возвращает активную битву на гексе (или nil).
func (e *Engine) BattleAt(q, r int) *Battle {
	if e == nil {
		return nil
	}
	for _, b := range e.Battles {
		if b != nil && b.Q == q && b.R == r {
			return b
		}
	}
	return nil
}

// BattleByID ищет битву по ID.
func (e *Engine) BattleByID(id string) *Battle {
	if e == nil || id == "" {
		return nil
	}
	for _, b := range e.Battles {
		if b != nil && b.ID == id {
			return b
		}
	}
	return nil
}

// BattlesForCountry возвращает активные битвы с участием страны.
func (e *Engine) BattlesForCountry(countryID string) []*Battle {
	var out []*Battle
	for _, b := range e.Battles {
		if b != nil && (b.AttackerID == countryID || b.DefenderID == countryID) {
			out = append(out, b)
		}
	}
	return out
}

func (e *Engine) removeBattle(b *Battle) {
	if e == nil || b == nil {
		return
	}
	kept := e.Battles[:0]
	for _, cur := range e.Battles {
		if cur != nil && cur.ID != b.ID {
			kept = append(kept, cur)
		}
	}
	e.Battles = kept
}

func (e *Engine) battleFrontage(tile *Tile, defenderID string) int {
	base := BattleFrontageOpen
	if tile != nil {
		switch tile.Terrain {
		case TerrainMountains:
			base = BattleFrontageMount
		case TerrainForest, TerrainHills:
			base = BattleFrontageRough
		}
		if tile.City > 0 && tile.Owner == defenderID {
			base++
		}
	}
	if base < 1 {
		base = 1
	}
	return base
}

func (e *Engine) battleArmyPower(a *Army, defending bool, tile *Tile) float64 {
	if a == nil || a.Strength <= 0 {
		return 0
	}
	c := e.Countries[a.Owner]
	if c == nil {
		return 0
	}
	power := a.Strength * (0.55 + 0.45*a.Morale/100)
	power *= 1 + e.CountryModifiers(c).ArmyMult
	power *= eraArmyMultiplier(c.Era)
	// 0.36: полк без снабжения дерётся вполсилы.
	if e.Soften && c.ArmyUnsupplied > 0 {
		power *= ArmyUnsuppliedPowerMult
	}
	if c.GooseDays > 0 {
		power *= 1.05
	}
	if a.Wins > 0 {
		w := a.Wins
		if w > 5 {
			w = 5
		}
		power *= 1 + 0.03*float64(w) // ветераны бьются лучше
	}
	if defending && tile != nil {
		power *= tile.Terrain.DefenseBonus()
		if tile.City > 0 {
			power *= 1 + 0.08*float64(tile.City)
		}
	}
	return power
}

func (e *Engine) battleArmiesPower(armies []*Army, defending bool, tile *Tile) float64 {
	total := 0.0
	for _, a := range armies {
		total += e.battleArmyPower(a, defending, tile)
	}
	return total
}

func sortBattleArmies(armies []*Army) {
	sort.SliceStable(armies, func(i, j int) bool {
		if armies[i].Strength != armies[j].Strength {
			return armies[i].Strength > armies[j].Strength
		}
		return armies[i].ID < armies[j].ID
	})
}

// BattleSideArmies возвращает полки стороны, разбитые на фронт и резерв.
func (e *Engine) BattleSideArmies(b *Battle, countryID string) (front []*Army, reserve []*Army) {
	if e == nil || b == nil || e.World == nil {
		return nil, nil
	}
	tile := e.World.TileAt(b.Q, b.R)
	armies := e.armiesOnTile(countryID, b.Q, b.R)
	sortBattleArmies(armies)
	width := e.battleFrontage(tile, b.DefenderID)
	if width > len(armies) {
		width = len(armies)
	}
	if width < 0 {
		width = 0
	}
	return armies[:width], armies[width:]
}

// BattleFrontage — ширина фронта в этой битве (сколько полков бьётся одновременно).
func (e *Engine) BattleFrontage(b *Battle) int {
	if e == nil || b == nil || e.World == nil {
		return BattleFrontageOpen
	}
	return e.battleFrontage(e.World.TileAt(b.Q, b.R), b.DefenderID)
}

// BattleSidePower — суммарная боевая мощь стороны с учётом местности.
func (e *Engine) BattleSidePower(b *Battle, countryID string) float64 {
	if e == nil || b == nil || e.World == nil {
		return 0
	}
	tile := e.World.TileAt(b.Q, b.R)
	armies := e.armiesOnTile(countryID, b.Q, b.R)
	return e.battleArmiesPower(armies, countryID == b.DefenderID, tile)
}

func (e *Engine) aiBattleTactic(c *Country, defending bool, tile *Tile, own, enemy []*Army) string {
	if c == nil {
		return BattleTacticLine
	}
	ownPower := e.battleArmiesPower(own, defending, tile)
	enemyPower := e.battleArmiesPower(enemy, !defending, tile)
	ratio := ownPower / math.Max(enemyPower, 1)
	arch := strings.ToLower(c.Archetype)
	aggressive := c.Government == "military_junta" ||
		(c.Ruler != nil && (c.Ruler.Quirk == "warrior" || c.Ruler.Quirk == "tyrant")) ||
		strings.Contains(arch, "кочев") || strings.Contains(arch, "воин")
	rough := tile != nil && (tile.Terrain == TerrainMountains || tile.Terrain == TerrainForest || tile.Terrain == TerrainHills)
	// «Гусиный клич» — когда прижало, но есть чем кликнуть.
	if ratio < 0.55 && !defending && e.BattleGooseAvailable(c) && e.randIntn(100) < 40 {
		return BattleTacticGoose
	}
	switch {
	case ratio < 0.75:
		return BattleTacticEntrench
	case ratio > 1.25 && aggressive:
		return BattleTacticAssault
	case ratio > 1.15 && !defending:
		return BattleTacticAssault
	case defending && ratio < 0.95:
		return BattleTacticEntrench
	case !defending && !rough && aggressive:
		return BattleTacticFlank
	case !defending && !rough && e.randIntn(100) < 30:
		return BattleTacticFlank
	case defending && ratio > 1.1 && aggressive:
		return BattleTacticAssault
	default:
		if e.randIntn(100) < 20 {
			if defending {
				return BattleTacticEntrench
			}
			if !rough {
				return BattleTacticFlank
			}
		}
		return BattleTacticLine
	}
}

// applyBattleGoose применяет эффект «Гусиного клича» одной из сторон.
func (e *Engine) applyBattleGoose(b *Battle, side string) bool {
	if b == nil {
		return false
	}
	var countryID, enemyID string
	var used *bool
	if side == "attacker" {
		countryID, enemyID, used = b.AttackerID, b.DefenderID, &b.AttackerGooseUsed
	} else {
		countryID, enemyID, used = b.DefenderID, b.AttackerID, &b.DefenderGooseUsed
	}
	c := e.Countries[countryID]
	if c == nil || *used || !e.BattleGooseAvailable(c) {
		return false
	}
	*used = true
	c.GooseShouts++
	c.LaughPoints += 2
	for _, a := range e.armiesOnTile(countryID, b.Q, b.R) {
		a.Morale = clampMorale(a.Morale + BattleGooseMoraleGain)
	}
	for _, a := range e.armiesOnTile(enemyID, b.Q, b.R) {
		a.Morale = clampMorale(a.Morale - BattleGooseMoraleShake)
	}
	text := fmt.Sprintf("Гусиный клич страны %s сотряс гекс (%d; %d): свои полки приободрились, чужие вздрогнули и вспомнили, что забыли покормить гуся", c.Name, b.Q, b.R)
	appendBattleLog(b, text)
	if countryID == e.PlayerCountry || enemyID == e.PlayerCountry {
		e.addChronicle(text)
	}
	return true
}

func (e *Engine) setBattleTacticRaw(b *Battle, side, tactic string) {
	if b == nil {
		return
	}
	if side == "attacker" {
		b.AttackerTactic = tactic
	} else {
		b.DefenderTactic = tactic
	}
}

// SetBattleTactic устанавливает тактику стороны в битве (можно менять в любой
// момент, пока битва идёт).
func (e *Engine) SetBattleTactic(countryID, battleID, tactic string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	b := e.BattleByID(battleID)
	if b == nil {
		return errors.New("битва уже завершена")
	}
	side := ""
	if b.AttackerID == countryID {
		side = "attacker"
	} else if b.DefenderID == countryID {
		side = "defender"
	} else {
		return errors.New("ваша страна не участвует в этой битве")
	}
	if _, ok := LookupBattleTactic(tactic); !ok {
		return fmt.Errorf("unknown battle tactic %q", tactic)
	}
	if tactic == BattleTacticGoose {
		used := b.AttackerGooseUsed
		if side == "defender" {
			used = b.DefenderGooseUsed
		}
		if used {
			return errors.New("гусиный клич уже звучал в этой битве")
		}
		if !e.BattleGooseAvailable(c) {
			return errors.New("для гусиного клича нужен трофейный гусь или Воевода при дворе")
		}
		if !e.applyBattleGoose(b, side) {
			return errors.New("гусиный клич сорвался: гусь не в настроении")
		}
		e.setBattleTacticRaw(b, side, BattleTacticGoose)
		return nil
	}
	cur := b.AttackerTactic
	if side == "defender" {
		cur = b.DefenderTactic
	}
	if cur != tactic {
		e.setBattleTacticRaw(b, side, tactic)
		line := fmt.Sprintf("Страна %s выбрала тактику «%s» в битве за гекс (%d; %d)", c.Name, BattleTacticTitle(tactic), b.Q, b.R)
		if countryID == e.PlayerCountry {
			appendBattleLog(b, line)
		}
	}
	return nil
}

// RetreatFromBattle отводит все полки страны с поля боя; битва достаётся врагу.
func (e *Engine) RetreatFromBattle(countryID, battleID string) error {
	b := e.BattleByID(battleID)
	if b == nil {
		return errors.New("битва уже завершена")
	}
	enemyID := ""
	if b.AttackerID == countryID {
		enemyID = b.DefenderID
	} else if b.DefenderID == countryID {
		enemyID = b.AttackerID
	} else {
		return errors.New("ваша страна не участвует в этой битве")
	}
	armies := e.armiesOnTile(countryID, b.Q, b.R)
	if len(armies) == 0 {
		return errors.New("на поле боя нет ваших полков")
	}
	for _, a := range armies {
		if !e.retreatArmy(a, b.Q, b.R) {
			a.Strength = 0
		}
	}
	appendBattleLog(b, fmt.Sprintf("Страна %s отвела полки с гекса (%d; %d): генералы называют это «плановым перестроением»", countryNameOr(e, countryID), b.Q, b.R))
	e.finishBattle(b, enemyID)
	return nil
}

func appendBattleLog(b *Battle, line string) {
	if b == nil {
		return
	}
	b.Log = append(b.Log, line)
	if len(b.Log) > 24 {
		b.Log = append([]string(nil), b.Log[len(b.Log)-24:]...)
	}
}

func (e *Engine) startBattle(tile *Tile, attackers, defenders []*Army, attID, defID string) *Battle {
	e.BattleSeq++
	b := &Battle{
		ID: fmt.Sprintf("battle-%d", e.BattleSeq), Q: tile.Q, R: tile.R,
		AttackerID: attID, DefenderID: defID, StartedAt: e.Time,
		MaxDays: BattleMaxDays, AttackerTactic: BattleTacticLine, DefenderTactic: BattleTacticLine,
	}
	if c := e.Countries[attID]; c != nil && attID != e.PlayerCountry {
		b.AttackerTactic = e.aiBattleTactic(c, false, tile, attackers, defenders)
	}
	if c := e.Countries[defID]; c != nil && defID != e.PlayerCountry {
		b.DefenderTactic = e.aiBattleTactic(c, true, tile, defenders, attackers)
	}
	b.StartAttackerPower = e.sideBattlePower(attackers, false, tile)
	b.StartDefenderPower = e.sideBattlePower(defenders, true, tile)
	for _, a := range attackers {
		b.StartAttackerSize += a.Strength
	}
	for _, a := range defenders {
		b.StartDefenderSize += a.Strength
	}
	text := fmt.Sprintf("Битва за гекс (%d; %d): %s пошла на %s. Тактики: «%s» против «%s»",
		tile.Q, tile.R, countryNameOr(e, attID), countryNameOr(e, defID),
		BattleTacticTitle(b.AttackerTactic), BattleTacticTitle(b.DefenderTactic))
	appendBattleLog(b, text)
	e.Battles = append(e.Battles, b)
	if attID == e.PlayerCountry || defID == e.PlayerCountry {
		e.addChronicle(text)
	}
	return b
}

type battleFrontDamage struct {
	actualLoss int
	routed     []*Army
}

func (e *Engine) damageBattleSide(front, reserve []*Army, soldierLoss, moraleLoss float64) battleFrontDamage {
	res := battleFrontDamage{}
	raw := 0.0
	for _, a := range front {
		if a != nil && a.Strength > 0 {
			raw += a.Strength
		}
	}
	if raw <= 0 {
		return res
	}
	for _, a := range front {
		if a == nil || a.Strength <= 0 {
			continue
		}
		share := soldierLoss * (a.Strength / raw)
		if share > a.Strength {
			share = a.Strength
		}
		before := a.Strength
		a.Strength -= share
		res.actualLoss += int(before - a.Strength + 0.5)
		a.Morale = clampMorale(a.Morale - moraleLoss)
		if a.Strength < 1 || a.Morale <= 0 {
			res.routed = append(res.routed, a)
		}
	}
	for _, a := range reserve {
		if a != nil && a.Strength > 0 {
			a.Morale = clampMorale(a.Morale - moraleLoss*0.2)
			if a.Morale <= 0 {
				res.routed = append(res.routed, a)
			}
		}
	}
	return res
}

func (e *Engine) advanceBattle(b *Battle) {
	tile := e.World.TileAt(b.Q, b.R)
	if tile == nil {
		e.removeBattle(b)
		return
	}
	attackers := e.armiesOnTile(b.AttackerID, b.Q, b.R)
	defenders := e.armiesOnTile(b.DefenderID, b.Q, b.R)
	if len(attackers) == 0 && len(defenders) == 0 {
		e.removeBattle(b)
		return
	}
	if len(attackers) == 0 {
		e.finishBattle(b, b.DefenderID)
		return
	}
	if len(defenders) == 0 {
		e.finishBattle(b, b.AttackerID)
		return
	}
	b.Days++
	b.Round++

	// ИИ пересматривает тактику каждый день; игрок меняет её сам в любой момент.
	if b.AttackerID != e.PlayerCountry {
		if c := e.Countries[b.AttackerID]; c != nil {
			b.AttackerTactic = e.aiBattleTactic(c, false, tile, attackers, defenders)
		}
	}
	if b.DefenderID != e.PlayerCountry {
		if c := e.Countries[b.DefenderID]; c != nil {
			b.DefenderTactic = e.aiBattleTactic(c, true, tile, defenders, attackers)
		}
	}
	if b.AttackerTactic == BattleTacticGoose && !e.applyBattleGoose(b, "attacker") {
		b.AttackerTactic = BattleTacticLine
	}
	if b.DefenderTactic == BattleTacticGoose && !e.applyBattleGoose(b, "defender") {
		b.DefenderTactic = BattleTacticLine
	}

	frontage := e.battleFrontage(tile, b.DefenderID)
	sortBattleArmies(attackers)
	sortBattleArmies(defenders)
	aw := frontage
	if aw > len(attackers) {
		aw = len(attackers)
	}
	dw := frontage
	if dw > len(defenders) {
		dw = len(defenders)
	}
	attFront, attReserve := attackers[:aw], attackers[aw:]
	defFront, defReserve := defenders[:dw], defenders[dw:]

	attMods := battleTacticModifiers(b.AttackerTactic, b.DefenderTactic, tile)
	defMods := battleTacticModifiers(b.DefenderTactic, b.AttackerTactic, tile)
	attPower := e.battleArmiesPower(attFront, false, tile) * attMods.dealt
	defPower := e.battleArmiesPower(defFront, true, tile) * defMods.dealt
	// Переправа через реку и тяжёлый рельеф мешают атакующим.
	if tile.HasRiver() {
		attPower *= 0.92
	}
	if tile.Terrain == TerrainMountains || tile.Terrain == TerrainForest {
		attPower *= 0.94
	}
	attScore := attPower * (0.9 + 0.2*e.randFloat64())
	defScore := defPower * (0.9 + 0.2*e.randFloat64())
	if attScore <= 0 && defScore <= 0 {
		e.finishBattle(b, b.DefenderID)
		return
	}

	// Урон: солдаты и мораль.
	attLoss := defScore * BattleCasualtyFactor
	defLoss := attScore * BattleCasualtyFactor
	ratioA := clampFloat(defScore/math.Max(attScore, 1e-9), 0, 2.5)
	ratioD := clampFloat(attScore/math.Max(defScore, 1e-9), 0, 2.5)
	attMoraleLoss := (5 + 9*ratioA) * defMods.morale
	defMoraleLoss := (5 + 9*ratioD) * attMods.morale

	attDmg := e.damageBattleSide(attFront, attReserve, attLoss, attMoraleLoss)
	defDmg := e.damageBattleSide(defFront, defReserve, defLoss, defMoraleLoss)
	b.AttackerLosses += attDmg.actualLoss
	b.DefenderLosses += defDmg.actualLoss

	// Разбитые и бегущие полки уходят с гекса (или гибнут в окружении).
	handleRout := func(list []*Army) {
		for _, a := range list {
			if a == nil || a.Strength <= 0 {
				continue
			}
			if e.retreatArmy(a, b.Q, b.R) {
				line := fmt.Sprintf("Полк «%s» страны %s не выдержал и отступил с гекса (%d; %d)", a.Name, countryNameOr(e, a.Owner), b.Q, b.R)
				appendBattleLog(b, line)
				if a.Owner == e.PlayerCountry {
					e.addChronicle(line)
				}
			} else {
				a.Strength = 0
				line := fmt.Sprintf("Полк «%s» страны %s окружён и уничтожен в битве за (%d; %d)", a.Name, countryNameOr(e, a.Owner), b.Q, b.R)
				appendBattleLog(b, line)
				if a.Owner == e.PlayerCountry {
					e.addChronicle(line)
				}
			}
		}
	}
	handleRout(attDmg.routed)
	handleRout(defDmg.routed)

	summary := fmt.Sprintf("День %d: %s теряет %d чел., %s — %d чел. (тактики: «%s» против «%s»)",
		b.Days, countryNameOr(e, b.AttackerID), attDmg.actualLoss, countryNameOr(e, b.DefenderID), defDmg.actualLoss,
		BattleTacticTitle(b.AttackerTactic), BattleTacticTitle(b.DefenderTactic))
	appendBattleLog(b, summary)
	if b.AttackerID == e.PlayerCountry || b.DefenderID == e.PlayerCountry {
		e.addChronicle(summary)
	}

	attackers = e.armiesOnTile(b.AttackerID, b.Q, b.R)
	defenders = e.armiesOnTile(b.DefenderID, b.Q, b.R)
	if len(attackers) == 0 && len(defenders) == 0 {
		e.removeBattle(b)
		return
	}
	if len(attackers) == 0 {
		e.finishBattle(b, b.DefenderID)
		return
	}
	if len(defenders) == 0 {
		e.finishBattle(b, b.AttackerID)
		return
	}
	if b.Days >= b.MaxDays {
		attRemain := e.battleArmiesPower(attackers, false, tile)
		defRemain := e.battleArmiesPower(defenders, true, tile)
		winner := b.DefenderID
		if attRemain > defRemain*1.05 {
			winner = b.AttackerID
		}
		line := fmt.Sprintf("Битва за гекс (%d; %d) угасла сама собой на %d-й день: полки устали, обозы опустели, а поле осталось за страной %s", b.Q, b.R, b.Days, countryNameOr(e, winner))
		appendBattleLog(b, line)
		e.finishBattle(b, winner)
	}
}

func (e *Engine) finishBattle(b *Battle, winnerID string) {
	if b == nil {
		return
	}
	e.removeBattle(b)
	if winnerID != b.AttackerID && winnerID != b.DefenderID {
		return
	}
	loserID := b.DefenderID
	if winnerID == b.DefenderID {
		loserID = b.AttackerID
	}
	winner, loser := e.Countries[winnerID], e.Countries[loserID]
	tile := e.World.TileAt(b.Q, b.R)

	// Проигравшие отступают (или гибнут в окружении).
	for _, a := range e.armiesOnTile(loserID, b.Q, b.R) {
		if a == nil {
			continue
		}
		if !e.retreatArmy(a, b.Q, b.R) {
			a.Strength = 0
		}
	}
	survivors := e.armiesOnTile(winnerID, b.Q, b.R)
	e.awardBattleWins(survivors)

	if winner != nil {
		winner.BattlesWon++
		winner.LaughPoints += 2
		startWinSize, startLoseSize := b.StartAttackerSize, b.StartDefenderSize
		startWinPower, startLosePower := b.StartAttackerPower, b.StartDefenderPower
		if winnerID == b.DefenderID {
			startWinSize, startLoseSize = startLoseSize, startWinSize
			startWinPower, startLosePower = startLosePower, startWinPower
		}
		remaining := 0.0
		for _, a := range survivors {
			if a != nil {
				remaining += a.Strength
			}
		}
		if startWinSize > 0 && remaining < startWinSize*0.5 {
			winner.PyrrhicWins++
		}
		if startWinPower > 0 && startLosePower > startWinPower*1.25 {
			winner.OutnumberedWins++
		}
	}
	if w := e.warBetween(b.AttackerID, b.DefenderID); w != nil {
		if winnerID == b.AttackerID {
			w.Score += ArmyBattleWinScore
		} else {
			w.Score -= ArmyBattleWinScore
		}
		if w.Score > WarMaxScore {
			w.Score = WarMaxScore
		}
		if w.Score < -WarMaxScore {
			w.Score = -WarMaxScore
		}
	}
	text := fmt.Sprintf("Бой за гекс (%d; %d): %s против %s — победа %s (дней: %d, потери: %d против %d)",
		b.Q, b.R, countryNameOr(e, b.AttackerID), countryNameOr(e, b.DefenderID), countryNameOr(e, winnerID),
		b.Days, b.AttackerLosses, b.DefenderLosses)
	appendBattleLog(b, text)
	if winnerID == e.PlayerCountry || loserID == e.PlayerCountry {
		e.addChronicle(text)
		e.addWorldNews("Жёлтая газета: " + text)
	}
	_ = tile
	_ = loser
}

// processBattles двигает активные битвы и заводит новые при встрече врагов.
func (e *Engine) processBattles() {
	if e.World == nil {
		return
	}
	for _, b := range append([]*Battle(nil), e.Battles...) {
		if b != nil && e.BattleByID(b.ID) != nil {
			e.advanceBattle(b)
		}
	}
	for _, tile := range e.World.Tiles {
		if tile.Terrain == TerrainSea || e.BattleAt(tile.Q, tile.R) != nil {
			continue
		}
		byOwner := map[string][]*Army{}
		ownerIDs := make([]string, 0, 2)
		for _, a := range e.Armies {
			if a == nil || a.Strength <= 0 || a.Q != tile.Q || a.R != tile.R {
				continue
			}
			if _, ok := byOwner[a.Owner]; !ok {
				ownerIDs = append(ownerIDs, a.Owner)
			}
			byOwner[a.Owner] = append(byOwner[a.Owner], a)
		}
		if len(ownerIDs) < 2 {
			continue
		}
		sort.Strings(ownerIDs)
		attID, defID := "", ""
		if tile.Owner != "" && len(byOwner[tile.Owner]) > 0 {
			defID = tile.Owner
			for _, id := range ownerIDs {
				if id != defID && e.IsAtWar(id, defID) {
					attID = id
					break
				}
			}
		} else {
			for i := 0; i < len(ownerIDs) && attID == ""; i++ {
				for j := i + 1; j < len(ownerIDs); j++ {
					if e.IsAtWar(ownerIDs[i], ownerIDs[j]) {
						attID, defID = ownerIDs[i], ownerIDs[j]
						break
					}
				}
			}
		}
		if attID == "" || defID == "" {
			continue
		}
		e.startBattle(tile, byOwner[attID], byOwner[defID], attID, defID)
	}
}
