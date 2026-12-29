package simulation

import (
	"fmt"
	"sort"
	"strings"
)

// AIInterval — как часто (в тиках) ИИ-страны принимают решения.
const AIInterval = 10

// aiBuildPriority — какие постройки и в каком количестве стремится иметь ИИ.
var aiBuildPriority = []struct {
	ID    string
	Limit int
}{
	{"logging", 2},
	{"farm", 3},
	{"mine", 2},
	{"ranch", 2},
	{"coal_mine", 1},
	{"quarry", 1},
	{"fishery", 1},
	{"salt_pans", 1},
	{"weaver", 1},
	{"toolsmith", 1},
	{"brewery", 1},
	{"pottery_works", 1},
	{"winery", 1},
	{"paper_mill", 1},
	{"glassworks", 1},
	{"tailor", 1},
	{"apothecary", 1},
	{"oil_derrick", 1},
	{"powder_mill", 1},
	{"steel_mill", 1},
	{"machine_works", 1},
	{"port", 1},
}

// Параметры «бережливости» ИИ, чтобы он не тратил последние ресурсы.
const (
	aiWheatReserve = 50.0 // пшеница, которую ИИ не отдаёт за подарки
	aiIronReserve  = 10.0 // железо, которое ИИ оставляет при выкупе земель
	aiWarAdvantage = 1.8  // воюет, только если ополчение сильнее в 1.8 раза
)

// processAI запускает ходы ИИ-стран (всех, кроме страны игрока).
// Если PlayerCountry пуст — ИИ выключен.
func (e *Engine) processAI() {
	if e.PlayerCountry == "" {
		return
	}
	if e.Time <= 0 || e.Time%AIInterval != 0 {
		return
	}
	for _, id := range e.CountryIDs() {
		if id == e.PlayerCountry {
			continue
		}
		e.runAI(id)
	}
}

// runAI — одно решение ИИ-страны за ход: наука, стройка, племена.
func (e *Engine) runAI(countryID string) {
	country, ok := e.Countries[countryID]
	if !ok {
		return
	}
	// 0.19: на спокойных и обычных нравах ИИ иногда «задумывается» и пропускает
	// ход; на высокой сложности действует каждый ход.
	if !e.aiActsNow(countryID) {
		return
	}
	e.aiResearch(country)
	e.aiBuild(country)
	if e.Soften {
		e.aiSupplyMarket(country)
	}
	// Племена: в старых тестах без Soften — раз в 30 дней (каждый третий ход
	// ИИ), в живой партии — по профилю сложности (0.19): новичку дают освоиться.
	if e.aiTribesDue(country) {
		e.aiTribes(country)
	}
	e.aiEstates(country)
	e.aiLaws(country)
	e.aiDiplomacy(country)
	e.aiMilitary(country)
	e.aiTradeRoutes(country)
	e.aiTaxes(country)
	e.aiFestivals(country)
	e.aiWonders(country)
	e.aiBank(country)
	e.aiCourt(country)
	e.aiExpeditions(country)
	e.aiVassals(country)
	e.aiCities(country)
}

// aiMilitary: ИИ нанимает полки в мире и в войну, а также ведёт их на врага
// или на защиту своих гексов.
func (e *Engine) aiMilitary(c *Country) {
	if e.World == nil {
		return
	}
	atWar := len(e.enemyCountries(c.ID)) > 0
	unsupplied := e.Soften && c.ArmyUnsupplied > 0
	// Наём полка (не тратим последнюю казну). В мирное время ИИ держит долю
	// лимита по профилю сложности (0.19): на спокойных меньше, на высокой — больше.
	if offer := e.ArmyRecruitOffer(c.ID); !unsupplied && offer.Reason == "" && c.Treasury >= offer.Treasury+20 {
		target := float64(e.ArmyLimit(c.ID)) * e.aiProfile().MilitaryTarget
		if atWar {
			target = float64(e.ArmyLimit(c.ID))
		}
		if e.TotalArmyStrength(c.ID) < target {
			_ = e.RaiseArmy(c.ID)
		}
	}
	if !atWar {
		return
	}
	armies := e.CountryArmies(c.ID)
	if len(armies) == 0 {
		return
	}

	// Оборона: вражеский полк стоит на нашей земле.
	if target := e.enemyOnOwnTerritoryTile(c.ID); target != nil {
		for _, army := range armies {
			if army.Moving {
				continue
			}
			if e.OrderArmyMarch(c.ID, army.ID, target.Q, target.R) == nil {
				return
			}
		}
	}

	// Наступление: ведём свободные полки к столице или пограничным гексам врага.
	// 0.37: голодные полки в наступление не идут (оборона выше осталась).
	if unsupplied {
		// В обороне голодный полк всё равно стоит насмерть — но наступать нечем.
		if e.Soften {
			return
		}
	}
	for _, enemyID := range e.enemyCountries(c.ID) {
		enemy := e.Countries[enemyID]
		if enemy == nil {
			continue
		}
		// 0.18: на спокойных и обычных нравах ИИ не отбирает у игрока последние
		// два гекса — война заканчивается перемирием, а не полным разгромом.
		if e.Soften && enemyID == e.PlayerCountry {
			agg := e.Rules.Normalized().Aggression
			if agg != AggressionAggressive && agg != AggressionRuthless && len(e.World.TilesByOwner(enemyID)) <= 2 {
				continue
			}
		}
		var targets []*Tile
		if cap := e.CapitalTile(enemy); cap != nil {
			targets = append(targets, cap)
		}
		for _, tile := range e.World.TilesByOwner(enemyID) {
			if len(targets) >= 3 {
				break
			}
			if tile.Terrain == TerrainSea {
				continue
			}
			dup := false
			for _, existing := range targets {
				if existing == tile {
					dup = true
					break
				}
			}
			if !dup {
				targets = append(targets, tile)
			}
		}
		for _, target := range targets {
			for _, army := range armies {
				if army.Moving {
					continue
				}
				if e.OrderArmyMarch(c.ID, army.ID, target.Q, target.R) == nil {
					return
				}
			}
		}
	}
}

// enemyOnOwnTerritoryTile ищет свой гекс, на котором стоит вражеский полк.
func (e *Engine) enemyOnOwnTerritoryTile(countryID string) *Tile {
	if e.World == nil {
		return nil
	}
	for _, tile := range e.World.TilesByOwner(countryID) {
		for _, a := range e.Armies {
			if a != nil && a.Strength > 0 && a.Q == tile.Q && a.R == tile.R &&
				a.Owner != "" && a.Owner != countryID && e.IsAtWar(countryID, a.Owner) {
				return tile
			}
		}
	}
	return nil
}

// aiLaws: ИИ принимает доступный закон, если казна позволяет и он не злит
// сословия сильнее, чем радует.
func (e *Engine) aiLaws(c *Country) {
	if c.EnactingLaw != "" || c.LawCooldown > 0 {
		return
	}
	for _, law := range Laws() {
		if lawActive(c, law.ID) || !LawAvailable(law, c.Era) {
			continue
		}
		if law.RequiresTech != "" && !containsString(c.Techs, law.RequiresTech) {
			continue
		}
		if _, conflict := e.lawGroupConflict(c, law); conflict {
			continue
		}
		if c.Treasury < law.Cost+150 {
			continue
		}
		score := 0.0
		for _, delta := range law.Loyalty {
			score += delta
		}
		if score < 0 {
			continue
		}
		if e.PlayerCountry != "" && !e.CouncilVoteFor(c, law.ID).Passes {
			continue
		}
		if err := e.EnactLaw(c.ID, law.ID); err == nil {
			return
		}
	}
}

// aiDiplomacy: ИИ улучшает отношения подарками, заключает торговые договоры
// и союзы, а на слабых соседей при удобном случае нападает.
func (e *Engine) aiDiplomacy(c *Country) {
	if e.World == nil {
		return
	}
	ids := e.CountryIDs()
	neighbours := map[string]bool{}
	for _, id := range e.neighboursOf(c.ID) {
		neighbours[id] = true
	}

	rules := e.Rules.Normalized()

	// Мир, если война затянулась или ИИ проигрывает. Во время мировой войны
	// (0.32) сепаратный мир запрещён: державы воюют до мирной конференции.
	if e.Arena == nil || !e.Arena.Enabled || !e.Arena.WorldWarActive {
		for _, w := range append([]*WarState(nil), e.Wars...) {
			if w.Attacker != c.ID && w.Defender != c.ID {
				continue
			}
			// 0.18: «Гусиное милосердие». ИИ-агрессор на спокойных и обычных нравах
			// не добивает страну игрока: если он уже побеждает, а война идёт десятый
			// день (или у игрока осталось два гекса), агрессор соглашается на статус-кво.
			if e.Soften && w.Attacker == c.ID && w.Defender == e.PlayerCountry && e.PlayerCountry != "" &&
				rules.Aggression != AggressionAggressive && rules.Aggression != AggressionRuthless {
				playerTiles := 0
				if e.World != nil {
					playerTiles = len(e.World.TilesByOwner(e.PlayerCountry))
				}
				winning := w.Score >= 15
				if winning && (e.Time-w.StartedAt >= 10 || playerTiles <= 2) {
					if playerTiles <= 2 || e.randIntn(100) < 35 {
						e.makePeaceInternal(w)
						return
					}
				}
			}
			losing := (w.Attacker == c.ID && w.Score <= -20) || (w.Defender == c.ID && w.Score >= 20)
			// Народ устал: при бурчании 80+ ИИ подписывает «челобитную» о мире.
			if c.WarWeariness >= 80 || (losing && e.randIntn(100) < 25) || (e.Time-w.StartedAt >= 60 && e.randIntn(100) < 12) {
				e.makePeaceInternal(w)
				return
			}
		}
	}

	// Союз и торговля с теми, с кем хорошие отношения.
	for _, otherID := range ids {
		if otherID == c.ID {
			continue
		}
		if e.IsAtWar(c.ID, otherID) {
			continue
		}
		rel := e.RelationBetween(c.ID, otherID)
		if rel >= AllianceMinRelation && !e.IsAlly(c.ID, otherID) && e.randIntn(100) < 15 {
			if e.ProposeAlliance(c.ID, otherID) == nil {
				return
			}
		}
		if rel >= TradeAgreementMinRelation && !e.IsTradePartner(c.ID, otherID) && e.randIntn(100) < 20 {
			if e.ProposeTrade(c.ID, otherID) == nil {
				return
			}
		}
	}

	// Подарок соседу с натянутыми отношениями, если казна позволяет.
	if c.Treasury > 450 && e.Time%30 == 0 {
		bestID, bestRel := "", 101
		for _, otherID := range ids {
			if otherID == c.ID || !neighbours[otherID] || e.IsAtWar(c.ID, otherID) {
				continue
			}
			rel := e.RelationBetween(c.ID, otherID)
			if rel < 40 && rel < bestRel {
				bestID, bestRel = otherID, rel
			}
		}
		if bestID != "" && e.SendGiftToCountry(c.ID, bestID) == nil {
			return
		}
	}

	// Война: только против заметно более слабого соседа и без активных войн.
	// Нравы мира (0.12) задают шанс, нужное превосходство и допустимую теплоту
	// отношений; при обычных нравах это прежние 8%, 2.0x и «отношения ≤ 0».
	// 0.38: страна с активным «Заветом мира» не начинает новых войн.
	if e.divineCovenantBlocksWar(c.ID) {
		return
	}
	if len(e.enemyCountries(c.ID)) > 0 || e.randIntn(100) >= rules.aiWarChance() {
		return
	}
	var targetID string
	var targetPower float64
	myPower := e.TotalArmyStrength(c.ID)
	ratio := rules.aiWarRatio()
	relLimit := rules.aiWarRelationLimit()
	for _, otherID := range ids {
		if otherID == c.ID || !neighbours[otherID] {
			continue
		}
		if e.IsAlly(c.ID, otherID) || e.IsAtWar(c.ID, otherID) || e.TruceLeft(c.ID, otherID) > 0 {
			continue
		}
		// 0.18: пощада для игрока — на спокойных нравах ИИ не нападает первым,
		// на обычных не трогает первые 60 дней и не устраивает собачью свалку.
		if otherID == e.PlayerCountry && !e.aiMayDeclareWarOnPlayer(rules) {
			continue
		}
		if e.RelationBetween(c.ID, otherID) > relLimit {
			continue
		}
		other := e.Countries[otherID]
		if other == nil || len(e.World.TilesByOwner(otherID)) <= 1 {
			continue
		}
		power := e.TotalArmyStrength(otherID)
		if power > 0 && myPower >= power*ratio && (targetID == "" || power < targetPower) {
			targetID, targetPower = otherID, power
		}
	}
	if targetID != "" {
		_ = e.DeclareWar(c.ID, targetID)
	}
}

// aiMayDeclareWarOnPlayer (0.18) — можно ли ИИ объявить войну стране игрока:
// учитывает льготный период, лимит одновременных войн и спокойные нравы.
func (e *Engine) aiMayDeclareWarOnPlayer(rules WorldRules) bool {
	if !e.Soften {
		return true
	}
	if e.PlayerCountry == "" || !rules.aiAttacksPlayerAt(e.Time) {
		return false
	}
	if limit := rules.aiPlayerWarLimit(); limit > 0 {
		n := 0
		for _, w := range e.Wars {
			if w.Attacker == e.PlayerCountry || w.Defender == e.PlayerCountry {
				n++
			}
		}
		if n >= limit {
			return false
		}
	}
	return true
}

// aiEstates: если сословие недовольно, ИИ выдаёт ему подходящую привилегию.
func (e *Engine) aiEstates(c *Country) {
	if len(c.Estates) == 0 {
		return
	}
	for _, st := range c.Estates {
		if st.Loyalty >= 40 {
			continue
		}
		for _, privilege := range Privileges() {
			if privilege.Estate != st.ID {
				continue
			}
			if containsString(c.Privileges, privilege.ID) {
				continue
			}
			if !PrivilegeAllowed(privilege, c.Government) {
				continue
			}
			if err := e.GrantPrivilege(c.ID, privilege.ID); err == nil {
				return
			}
		}
	}
}

// eraAnchorTechGate — сколько всего технологий должна знать страна, чтобы ИИ
// взялся за технологию смены эпохи. Без этого ИИ-страны бегут по цепочке вех
// и вступают в индустриальную эру уже к 150-му дню, обрывая партию.
func eraAnchorTechGate(era Era) int {
	return 3 + 11*era.Rank()
}

func countryHash(id string) uint32 {
	h := uint32(2166136261)
	for i := 0; i < len(id); i++ {
		h ^= uint32(id[i])
		h *= 16777619
	}
	return h
}

// countryStagger — детерминированная «индивидуальность» страны (0..12):
// сдвигает порог эпохи, чтобы державы вступали в новые эры вразнобой.
func countryStagger(id string) int {
	return int(countryHash(id) % 13)
}

// aiPrefersAnchors — «книжные» страны сначала берут опорные вехи, а
// «ремесленные» — сначала любимые ветки (вехи — когда те дешевле).
func aiPrefersAnchors(id string) bool {
	return (countryHash(id)>>8)&1 == 0
}

// eraGateFor — персональный порог технологий для смены эпохи у страны.
func eraGateFor(c *Country) int {
	if c == nil {
		return 0
	}
	return eraAnchorTechGate(c.Era) + countryStagger(c.ID)
}

// techBranch вытаскивает ветку из ID технологии вида b_<ветка>_<номер>.
func techBranch(techID string) string {
	if !strings.HasPrefix(techID, "b_") {
		return ""
	}
	rest := techID[2:]
	if idx := strings.LastIndex(rest, "_"); idx > 0 {
		return rest[:idx]
	}
	return rest
}

// archetypeBranches — любимые ветки исследований по архетипу страны: купцы
// тянутся к торговле, рудокопы — к рудникам, кочевники — к военному делу.
func archetypeBranches(archetype string) []string {
	switch {
	case strings.Contains(archetype, "Земледел"):
		return []string{"farming", "cattle"}
	case strings.Contains(archetype, "Рудокоп"):
		return []string{"mining", "metallurgy"}
	case strings.Contains(archetype, "Лесоруб"):
		return []string{"forestry", "construction"}
	case strings.Contains(archetype, "Торгов"):
		return []string{"trade", "state"}
	case strings.Contains(archetype, "Кочевник"):
		return []string{"military", "cattle"}
	case strings.Contains(archetype, "Мастер"):
		return []string{"tools", "textile", "construction"}
	case strings.Contains(archetype, "Мореход"):
		return []string{"navigation", "trade"}
	}
	return nil
}

// aiResearch выбирает технологию для изучения. У стран два стиля:
// «книжные» сначала берут опорные вехи, «ремесленные» — сначала любимые
// ветки архетипа (а вехи, когда те дешевле). Смену эпохи ИИ берёт только
// накопив достаточно знаний (eraGateFor), поэтому державы развиваются
// вразнобой, а не хором.
func (e *Engine) aiResearch(c *Country) {
	if c.Research != "" {
		return
	}
	profile := e.aiProfile()
	// 0.19: на спокойных и обычных нравах ИИ иногда берёт случайную доступную
	// технологию вместо оптимальной — «ошибается» и тратит время на ерунду.
	if e.Soften && profile.TechMistakeChance > 0 {
		h := stableHash(c.ID, "ai-tech-mistake", fmt.Sprintf("%d", len(c.Techs)), fmt.Sprintf("%d", e.Time/10))
		if int(h%100) < profile.TechMistakeChance {
			if e.aiPickRandomTech(c) {
				return
			}
		}
	}
	gate := eraGateFor(c)
	if e.Soften && profile.EraGateDiscount > 0 {
		// На высокой сложности ИИ раньше берётся за вехи смены эпох.
		gate -= profile.EraGateDiscount
		if gate < 0 {
			gate = 0
		}
	}
	// На высокой сложности ИИ выбирает технологии как собранный игрок:
	// веху эпохи, когда она доступна, иначе — самую дешёвую полезную ветку.
	if e.Soften && profile.ExpandSmart {
		if e.aiPickSmartTech(c, gate) {
			return
		}
	}
	techs := Technologies()
	prefs := archetypeBranches(c.Archetype)
	ok := func(i int) bool {
		tech := techs[i]
		if containsString(c.Techs, tech.ID) || !TechRequirementsMet(c, tech) {
			return false
		}
		if tech.SetsEra != "" && len(c.Techs) < gate {
			return false
		}
		return true
	}
	pickAnchor := func() bool {
		for i := range techs {
			if techBranch(techs[i].ID) != "" || !ok(i) {
				continue
			}
			if err := e.SetResearch(c.ID, techs[i].ID); err == nil {
				return true
			}
		}
		return false
	}
	pickPreferred := func(compareWithAnchor bool) bool {
		branchIdx := -1
		for _, br := range prefs {
			for i := range techs {
				if techBranch(techs[i].ID) == br && ok(i) {
					branchIdx = i
					break
				}
			}
			if branchIdx >= 0 {
				break
			}
		}
		if branchIdx < 0 {
			return false
		}
		if compareWithAnchor {
			// Доступная веха не дороже любимой ветки — берём веху.
			for i := range techs {
				if techBranch(techs[i].ID) == "" && ok(i) && techs[i].Cost <= techs[branchIdx].Cost {
					if err := e.SetResearch(c.ID, techs[i].ID); err == nil {
						return true
					}
				}
			}
		}
		return e.SetResearch(c.ID, techs[branchIdx].ID) == nil
	}
	if aiPrefersAnchors(c.ID) {
		if pickAnchor() {
			return
		}
		if pickPreferred(false) {
			return
		}
	} else {
		if pickPreferred(true) {
			return
		}
		if pickAnchor() {
			return
		}
	}
	// Любая доступная не-веха, затем любая веха, затем (совсем край) любая.
	for i := range techs {
		if techBranch(techs[i].ID) != "" && ok(i) {
			if err := e.SetResearch(c.ID, techs[i].ID); err == nil {
				return
			}
		}
	}
	if pickAnchor() {
		return
	}
	for i := range techs {
		if containsString(c.Techs, techs[i].ID) || !TechRequirementsMet(c, techs[i]) {
			continue
		}
		if err := e.SetResearch(c.ID, techs[i].ID); err == nil {
			return
		}
	}
}

func canAfford(c *Country, cost map[string]float64) bool {
	for key, amount := range cost {
		if resourceQuantity(c, key)+1e-9 < amount {
			return false
		}
	}
	return true
}

// aiBuild заполняет все свободные площадки страны (0.36: 1 + номер эпохи;
// без Soften — одну). Сначала — самое нужное для снабжения polков (0.37),
// затем нейросетевой советник и обычные правила: приоритетный список,
// гибкая стройка под дорогой товар и улучшения. Одна ошибка/нехватка не
// останавливает остальные площадки.
func (e *Engine) aiBuild(c *Country) {
	if c == nil || e.World == nil {
		return
	}
	sites := 1
	if e.Soften {
		sites = e.ConstructionSites(c)
	}
	for step := 0; step < sites+1; step++ {
		if len(c.Construction) >= sites {
			return
		}
		if !e.aiBuildOne(c) {
			return
		}
	}
}

// aiBuildOne ставит один заказ (или улучшение), если есть свободная площадка.
func (e *Engine) aiBuildOne(c *Country) bool {
	if e.Soften && c.ArmyUnsupplied > 0 && e.aiBuildSupply(c) {
		return true
	}
	if aiNNEnabled && e.aiNNBuild(c) {
		return true
	}
	for _, want := range aiBuildPriority {
		if e.countBuildings(c.ID, want.ID) >= want.Limit {
			continue
		}
		building, ok := LookupBuilding(want.ID)
		if !ok || !BuildingAvailable(building, c.Era) {
			continue
		}
		if !canAfford(c, building.Cost) {
			continue
		}
		tile := e.bestBuildTile(c.ID)
		if want.ID == "port" {
			tile = e.bestCoastalBuildTile(c.ID)
		}
		if tile == nil {
			continue
		}
		if err := e.QueueBuilding(c.ID, tile.Q, tile.R, want.ID); err == nil {
			e.aiNoteDecision(c, want.ID)
			return true
		}
	}
	// Гибкий выбор под рынок: если товар дорог, ИИ строит под него (если есть
	// свободное место на гексе). Если и это не вышло — улучшает существующее.
	if e.aiAdaptiveBuild(c) {
		return true
	}
	return e.aiUpgradeFirst(c)
}

// aiBuildSupply — 0.37: при нехватке пайка ИИ сначала строит мастерские
// снабжения (ферма, ткацкая, инструментов, пороховая, сталелитейный завод).
func (e *Engine) aiBuildSupply(c *Country) bool {
	for _, line := range e.ArmySupplyLines(c) {
		if line.OK {
			continue
		}
		needID := ""
		switch line.Good {
		case "wheat":
			needID = "farm"
		case "cloth":
			needID = "weaver"
		case "tools":
			needID = "toolsmith"
		case "gunpowder":
			needID = "powder_mill"
		case "steel":
			needID = "steel_mill"
		}
		if needID == "" {
			continue
		}
		building, ok := LookupBuilding(needID)
		if !ok || !BuildingAvailable(building, c.Era) || !canAfford(c, building.Cost) {
			continue
		}
		tile := e.bestBuildTile(c.ID)
		if tile == nil {
			continue
		}
		if err := e.QueueBuilding(c.ID, tile.Q, tile.R, needID); err == nil {
			e.aiNoteDecision(c, needID)
			return true
		}
	}
	return false
}

// aiSupplyMarket — 0.37: если полки голодают, ИИ докупает недостающий паёк
// на рынке, пока казна не опустеет ниже разумного запаса.
func (e *Engine) aiSupplyMarket(c *Country) {
	if c == nil || c.ArmyUnsupplied <= 0 || c.Treasury < 140 {
		return
	}
	for _, line := range e.ArmySupplyLines(c) {
		if line.OK {
			continue
		}
		qty := line.Amount*12 - line.Have
		if qty < 1 {
			qty = 1
		}
		price := e.PriceOf(line.Good)
		if price > 0 && qty*price*1.1 > c.Treasury-60 {
			qty = (c.Treasury - 60) / (price * 1.1)
		}
		if qty < 1 {
			continue
		}
		if _, err := e.BuyGood(c.ID, line.Good, qty); err == nil {
			return
		}
	}
}

// aiAdaptiveBuild ищет доступную по средствам постройку под самый дорогой
// относительно базовой цены товар и ставит её на гекс со свободным местом.
func (e *Engine) aiAdaptiveBuild(c *Country) bool {
	if e.World == nil || c == nil {
		return false
	}
	type cand struct {
		b     string
		score float64
	}
	var cands []cand
	for _, b := range Buildings() {
		if b.Level > 1 || !BuildingAvailable(b, c.Era) || b.ID == "port" || !canAfford(c, b.Cost) {
			continue
		}
		best := 0.0
		for key, amount := range b.Outputs {
			base := ResourcePrice(key)
			if base <= 0 || amount <= 0 {
				continue
			}
			if ratio := e.PriceOf(key) / base; ratio*amount > best {
				best = ratio * amount
			}
		}
		if best >= 1.3 {
			cands = append(cands, cand{b: b.ID, score: best})
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].b < cands[j].b
	})
	for _, cd := range cands {
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if tile.Terrain == TerrainSea {
				continue
			}
			if e.TileSlotUsage(c, tile) >= BuildingSlots(tile, c.Era) {
				continue
			}
			has := false
			for _, id := range tile.Buildings {
				if id == cd.b {
					has = true
					break
				}
			}
			if has {
				continue
			}
			if err := e.QueueBuilding(c.ID, tile.Q, tile.R, cd.b); err == nil {
				e.aiNoteDecision(c, cd.b)
				return true
			}
		}
	}
	return false
}

// aiUpgradeFirst улучшает первую подходящую постройку (если хватает
// ресурсов и эпохи); возвращает true, если улучшение поставлено в очередь.
func (e *Engine) aiUpgradeFirst(c *Country) bool {
	if e.World == nil || c == nil {
		return false
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		for _, id := range tile.Buildings {
			current, ok := LookupBuilding(id)
			if !ok || current.UpgradeTo == "" {
				continue
			}
			next, ok := LookupBuilding(current.UpgradeTo)
			if !ok || !BuildingAvailable(next, c.Era) || !canAfford(c, next.Cost) {
				continue
			}
			if err := e.QueueUpgrade(c.ID, tile.Q, tile.R, next.ID); err == nil {
				e.aiNoteDecision(c, aiNNUpgradeLabel)
				return true
			}
		}
	}
	return false
}

// bestBuildTile — свой гекс со свободным местом под застройку и наименьшим
// числом построек (первый по порядку карты).
func (e *Engine) bestBuildTile(countryID string) *Tile {
	if e.World == nil {
		return nil
	}
	c := e.Countries[countryID]
	if c == nil {
		return nil
	}
	var best *Tile
	for _, tile := range e.World.TilesByOwner(countryID) {
		if e.TileSlotUsage(c, tile) >= BuildingSlots(tile, c.Era) {
			continue
		}
		if best == nil || len(tile.Buildings) < len(best.Buildings) {
			best = tile
		}
	}
	return best
}

// bestCoastalBuildTile — свой прибрежный гекс со свободным местом под порт.
func (e *Engine) bestCoastalBuildTile(countryID string) *Tile {
	if e.World == nil {
		return nil
	}
	c := e.Countries[countryID]
	if c == nil {
		return nil
	}
	var best *Tile
	for _, tile := range e.World.TilesByOwner(countryID) {
		if !e.World.IsCoastal(tile) || tileHasBuilding(tile, "port") {
			continue
		}
		if e.TileSlotUsage(c, tile) >= BuildingSlots(tile, c.Era) {
			continue
		}
		if best == nil || len(tile.Buildings) < len(best.Buildings) {
			best = tile
		}
	}
	return best
}

func tileHasBuilding(tile *Tile, baseID string) bool {
	if tile == nil {
		return false
	}
	for _, id := range tile.Buildings {
		if id == baseID || len(id) > len(baseID) && id[:len(baseID)] == baseID && id[len(baseID)] == '_' {
			return true
		}
	}
	return false
}

// adjacentTribeTiles — гексы с племенами-соседями страны (в порядке карты).
func (e *Engine) adjacentTribeTiles(countryID string) []*Tile {
	if e.World == nil {
		return nil
	}
	neighborOfOwned := make(map[[2]int]bool)
	for _, tile := range e.World.TilesByOwner(countryID) {
		for _, d := range axialDirections {
			neighborOfOwned[[2]int{tile.Q + d[0], tile.R + d[1]}] = true
		}
	}
	var result []*Tile
	for _, tile := range e.World.Tiles {
		if tile.Tribe != nil && neighborOfOwned[[2]int{tile.Q, tile.R}] {
			result = append(result, tile)
		}
	}
	return result
}

// aiTribes — отношения с соседними племенами: присоединение, война, торговля,
// выкуп, подарки. За ход ИИ делает не больше одного действия с племенами.
func (e *Engine) aiTribes(c *Country) {
	// 0.37: голодные полки не идут в поход на племена (ополчение тоже ослаблено).
	if e.Soften && c != nil && c.ArmyUnsupplied > 0 {
		return
	}
	adjacent := e.adjacentTribeTiles(c.ID)
	if len(adjacent) == 0 {
		return
	}
	// 0.19: на спокойных и обычных нравах ИИ иногда упускает удобный момент.
	if e.aiTribesMistake(c) {
		return
	}

	// 1. Племя уже готово присоединиться — присоединяем.
	for _, tile := range adjacent {
		if attitudeTo(tile.Tribe, c.ID) >= JoinMinAttitude {
			if err := e.JoinTribe(c.ID, tile.Q, tile.R); err == nil {
				return
			}
		}
	}

	profile := e.aiProfile()
	warRatio := aiWarAdvantage
	if e.Soften {
		warRatio = profile.TribeWarRatio
	}

	// 1.5. Умный ИИ (высокая сложность) сам ищет самое слабое племя, которое
	// может одолеть, а не ждёт, пока первое по списку окажется по зубам.
	if e.Soften && profile.ExpandSmart {
		army := e.ArmyStrength(c.ID)
		var best *Tile
		bestPower := 0.0
		for _, tile := range adjacent {
			if tile.Tribe == nil || attitudeTo(tile.Tribe, c.ID) >= BuyoutMinAttitude {
				continue
			}
			power := e.TribePowerFor(c.ID, tile.Tribe, tile.Terrain)
			if army >= power*warRatio && (best == nil || power < bestPower) {
				best, bestPower = tile, power
			}
		}
		if best != nil {
			if _, err := e.AttackTribe(c.ID, best.Q, best.R); err == nil {
				return
			}
		}
	}

	// 2. Цель — соседнее племя с самым высоким отношением (первое при равенстве).
	var target *Tile
	for _, tile := range adjacent {
		if target == nil || attitudeTo(tile.Tribe, c.ID) > attitudeTo(target.Tribe, c.ID) {
			target = tile
		}
	}
	if target == nil {
		return
	}

	tribe := target.Tribe
	attitude := attitudeTo(tribe, c.ID)
	trading := tribe.Trade[c.ID]

	// 3. Война: только если племя заметно слабее и отношения не дружеские.
	army := e.ArmyStrength(c.ID)
	tribePower := e.TribePowerFor(c.ID, tribe, target.Terrain)
	if attitude < BuyoutMinAttitude && army >= tribePower*warRatio {
		if _, err := e.AttackTribe(c.ID, target.Q, target.R); err == nil {
			return
		}
	}

	// 4. Торговый договор.
	if attitude >= TradeMinAttitude && !trading {
		if err := e.SignTrade(c.ID, target.Q, target.R); err == nil {
			return
		}
	}

	// 5. Выкуп земель, если торговля идёт и отношение достаточно.
	if trading && attitude >= BuyoutMinAttitude {
		wheatCost, ironCost := BuyoutCost(tribe)
		if resourceQuantity(c, "wheat") >= wheatCost+aiWheatReserve &&
			resourceQuantity(c, "iron") >= ironCost+aiIronReserve {
			if err := e.BuyoutTribe(c.ID, target.Q, target.R); err == nil {
				return
			}
		}
	}

	// 6. Подарок, если есть свободная пшеница.
	if attitude < JoinMinAttitude && resourceQuantity(c, "wheat") >= GiftCost(tribe)+aiWheatReserve {
		_ = e.GiftTribe(c.ID, target.Q, target.R)
	}
}
