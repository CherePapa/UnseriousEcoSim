package simulation

import (
	"math"
	"testing"
)

func setRes(c *Country, key string, qty float64) {
	if c.Resources == nil {
		c.Resources = map[string]*Resource{}
	}
	res, ok := c.Resources[key]
	if !ok {
		addResource(c, key, 0)
		res = c.Resources[key]
	}
	res.Quantity = qty
}

func TestLawsCatalogAndEstateWants(t *testing.T) {
	laws := Laws()
	if len(laws) < 10 {
		t.Fatalf("expected at least 10 laws, got %d", len(laws))
	}
	seen := map[string]bool{}
	groups := map[string]int{}
	for _, law := range laws {
		if seen[law.ID] {
			t.Errorf("duplicate law id %q", law.ID)
		}
		seen[law.ID] = true
		groups[law.Group]++
		if law.Days < 1 || law.Name == "" || law.Description == "" {
			t.Errorf("invalid law: %+v", law)
		}
		for estate := range law.Loyalty {
			if _, ok := LookupEstate(estate); !ok {
				t.Errorf("law %s: unknown estate %q", law.ID, estate)
			}
		}
		if law.RequiresTech != "" {
			if _, ok := LookupTech(law.RequiresTech); !ok {
				t.Errorf("law %s: unknown tech %q", law.ID, law.RequiresTech)
			}
		}
	}
	if len(groups) < 5 {
		t.Errorf("expected laws in several groups, got %v", groups)
	}
	for _, est := range Estates() {
		for _, want := range est.Wants {
			if want.Law != "" {
				if _, ok := LookupLaw(want.Law); !ok {
					t.Errorf("estate %s: want references unknown law %q", est.ID, want.Law)
				}
			}
		}
	}
}

func TestEnactRepealLaw(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Era = EraStone
	c.Techs = nil
	c.Laws = nil
	c.EnactingLaw = ""
	c.LawCooldown = 0
	c.Treasury = 1000

	freeTrade, _ := LookupLaw("law_free_trade")
	if err := e.EnactLaw(id, "law_free_trade"); err != nil {
		t.Fatalf("EnactLaw: %v", err)
	}
	if c.Treasury != 1000-freeTrade.Cost {
		t.Errorf("treasury after enact start = %v, want %v", c.Treasury, 1000-freeTrade.Cost)
	}
	if c.EnactingLaw != "law_free_trade" || c.LawDaysLeft != freeTrade.Days {
		t.Errorf("enacting state = %q/%d", c.EnactingLaw, c.LawDaysLeft)
	}
	if err := e.EnactLaw(id, "law_war_tax"); err == nil {
		t.Error("expected error: another reform is in progress")
	}
	// Закон ещё не действует, пока идёт срок.
	if got := e.CountryModifiers(c).TradeMult; math.Abs(got) > 1e-9 {
		t.Errorf("trade mult before completion = %v, want 0", got)
	}

	for i := 0; i < freeTrade.Days; i++ {
		e.processLaws(c)
	}
	if !containsString(c.Laws, "law_free_trade") || c.EnactingLaw != "" || c.LawDaysLeft != 0 {
		t.Fatalf("law was not enacted: %+v", c)
	}
	if c.LawCooldown <= 0 {
		t.Error("cooldown must be set after completion")
	}
	if got := e.CountryModifiers(c).TradeMult; math.Abs(got-0.12) > 1e-9 {
		t.Errorf("trade mult after law = %v, want 0.12", got)
	}

	// Законы одной группы взаимоисключающие.
	c.LawCooldown = 0
	if err := e.EnactLaw(id, "law_protectionism"); err == nil {
		t.Error("expected group conflict error")
	}
	// Эпоха и технология.
	if err := e.EnactLaw(id, "law_universal_education"); err == nil {
		t.Error("expected era/tech lock for universal education")
	}
	c.Era = EraBronze
	if err := e.EnactLaw(id, "law_public_schools"); err == nil {
		t.Error("expected tech lock: writing is not learned")
	}

	// Отмена закона возвращает модификатор и ставит перезарядку.
	if err := e.RepealLaw(id, "law_free_trade"); err != nil {
		t.Fatalf("RepealLaw: %v", err)
	}
	if containsString(c.Laws, "law_free_trade") {
		t.Error("law must be removed after repeal")
	}
	if got := e.CountryModifiers(c).TradeMult; math.Abs(got) > 1e-9 {
		t.Errorf("trade mult after repeal = %v, want 0", got)
	}
	if c.LawCooldown <= 0 {
		t.Error("repeal must set cooldown")
	}
	if err := e.EnactLaw(id, "law_war_tax"); err == nil {
		t.Error("expected cooldown error")
	}
	if err := e.RepealLaw(id, "law_free_trade"); err == nil {
		t.Error("expected error: law is not active")
	}
}

func TestLawTreasuryIncomeAndLoyalty(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Estates = initialEstateStates()
	c.Treasury = 500
	c.Laws = []string{"law_war_tax"}
	before := c.Treasury
	e.processLaws(c)
	if c.Treasury < before+2.5-1e-9 {
		t.Errorf("war tax income: treasury %v, want at least %v", c.Treasury, before+2.5)
	}
	law, _ := LookupLaw("law_war_tax")
	targetWith := e.estateLoyaltyTarget(c, "nobility")
	c.Laws = nil
	targetWithout := e.estateLoyaltyTarget(c, "nobility")
	if math.Abs((targetWith-targetWithout)-law.Loyalty["nobility"]) > 1e-9 {
		t.Errorf("law loyalty bias = %v, want %v", targetWith-targetWithout, law.Loyalty["nobility"])
	}
	// Описание закона содержит эффекты.
	desc := DescribeLawEffects(law)
	if desc == "" || !containsSubstring(desc, "Казна") || !containsSubstring(desc, "Лояльность") {
		t.Errorf("DescribeLawEffects = %q", desc)
	}
}

func containsSubstring(s, sub string) bool {
	return len(s) >= len(sub) && (len(sub) == 0 || indexSubstring(s, sub) >= 0)
}

func indexSubstring(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestAIEnactsLaws(t *testing.T) {
	e, _, aiID := isolateAI(t)
	ai := e.Countries[aiID]
	ai.EnactingLaw = ""
	ai.LawCooldown = 0
	ai.Laws = nil
	ai.Era = EraBronze
	ai.Treasury = 1000
	e.aiLaws(ai)
	if ai.EnactingLaw == "" {
		t.Error("AI did not start any law")
	}
}

// adjacentPair находит две соседние страны; при необходимости даёт второй
// стране второй гекс, чтобы было что отвоёвывать.
func adjacentPair(t *testing.T, e *Engine) (string, string) {
	t.Helper()
	ids := e.CountryIDs()
	for _, a := range ids {
		for _, b := range ids {
			if a == b || !e.countriesBorderWith(a, b) {
				continue
			}
			return a, b
		}
	}
	t.Fatal("no adjacent pair of countries found")
	return "", ""
}

func ensureTwoTiles(t *testing.T, e *Engine, countryID string) {
	t.Helper()
	if len(e.World.TilesByOwner(countryID)) >= 2 {
		return
	}
	owned := e.World.TilesByOwner(countryID)
	if len(owned) == 0 {
		t.Fatalf("country %s has no tiles", countryID)
	}
	base := owned[0]
	for _, d := range axialDirections {
		tile := e.World.TileAt(base.Q+d[0], base.R+d[1])
		if tile != nil && tile.Owner == "" && tile.Tribe != nil && tile.Terrain != TerrainSea {
			tile.Tribe = nil
			tile.Owner = countryID
			tile.Population = 100
			e.World.InvalidateIndex()
			e.relocateCapital(e.Countries[countryID])
			return
		}
	}
	t.Fatalf("could not add a second tile to %s", countryID)
}

func TestCountryDiplomacyActions(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ca.Treasury, cb.Treasury = 1000, 1000
	ca.Allies, ca.TradePartners, ca.Truces, ca.Relations = nil, nil, nil, nil
	cb.Allies, cb.TradePartners, cb.Truces, cb.Relations = nil, nil, nil, nil
	e.Wars = nil

	if err := e.SendGiftToCountry(a, b); err != nil {
		t.Fatalf("SendGiftToCountry: %v", err)
	}
	if ca.Treasury != 1000-CountryGiftCost {
		t.Errorf("gift cost: treasury %v", ca.Treasury)
	}
	if e.RelationBetween(a, b) != 10 || e.RelationBetween(b, a) != 10 {
		t.Errorf("relations after gift: %d/%d", e.RelationBetween(a, b), e.RelationBetween(b, a))
	}
	if err := e.SendGiftToCountry(a, a); err == nil {
		t.Error("gift to self must fail")
	}
	if err := e.ProposeTrade(a, b); err == nil {
		t.Error("trade must require relation >= 35")
	}
	e.ChangeRelations(a, b, TradeAgreementMinRelation-10)
	if err := e.ProposeTrade(a, b); err != nil {
		t.Fatalf("ProposeTrade: %v", err)
	}
	if !e.IsTradePartner(a, b) || !e.IsTradePartner(b, a) {
		t.Error("trade partnership must be mutual")
	}
	if err := e.ProposeTrade(a, b); err == nil {
		t.Error("duplicate trade must fail")
	}
	if got := e.CountryModifiers(ca).TradeMult; math.Abs(got-0.05) > 1e-9 {
		t.Errorf("trade partner modifier = %v, want 0.05", got)
	}

	if err := e.ProposeAlliance(a, b); err == nil {
		t.Error("alliance must require relation >= 60")
	}
	e.ChangeRelations(a, b, 30)
	if err := e.ProposeAlliance(a, b); err != nil {
		t.Fatalf("ProposeAlliance: %v", err)
	}
	if !e.IsAlly(a, b) || !e.IsAlly(b, a) {
		t.Error("alliance must be mutual")
	}
	mods := e.CountryModifiers(ca)
	if math.Abs(mods.ArmyMult-0.05) > 1e-9 || math.Abs(mods.ResearchMult-0.05) > 1e-9 {
		t.Errorf("ally modifiers = army %v, research %v", mods.ArmyMult, mods.ResearchMult)
	}
	if err := e.DeclareWar(a, b); err == nil {
		t.Error("cannot declare war on an ally")
	}
	if err := e.BreakAlliance(a, b); err != nil {
		t.Fatalf("BreakAlliance: %v", err)
	}
	if e.IsAlly(a, b) {
		t.Error("alliance must be broken")
	}

	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	if !e.IsAtWar(a, b) || !e.IsAtWar(b, a) {
		t.Error("war must be mutual")
	}
	if e.IsTradePartner(a, b) {
		t.Error("war must break trade partnership")
	}
	if e.RelationBetween(a, b) > -50 {
		t.Errorf("relations after declaration = %d, want <= -50", e.RelationBetween(a, b))
	}
	if err := e.DeclareWar(a, b); err == nil {
		t.Error("duplicate war must fail")
	}
	if err := e.MakePeace(a, b); err != nil {
		t.Fatalf("MakePeace: %v", err)
	}
	if e.IsAtWar(a, b) {
		t.Error("war must end after peace")
	}
	if e.TruceLeft(a, b) != TruceDays || e.TruceLeft(b, a) != TruceDays {
		t.Errorf("truce left = %d/%d, want %d", e.TruceLeft(a, b), e.TruceLeft(b, a), TruceDays)
	}
	if err := e.DeclareWar(a, b); err == nil {
		t.Error("war during truce must fail")
	}
	if len(e.WorldNews) == 0 {
		t.Error("diplomatic events must feed world news")
	}
}

func TestWarExpiresAndPeace(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	ca.Allies, ca.TradePartners, ca.Truces, ca.Relations = nil, nil, nil, nil
	cb.Allies, cb.TradePartners, cb.Truces, cb.Relations = nil, nil, nil, nil
	e.Wars = nil

	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	// Без приказов полкам война сама по себе гексы не захватывает.
	tilesBefore := len(e.World.TilesByOwner(b))
	e.Time++
	e.processWars()
	e.processArmies()
	if len(e.World.TilesByOwner(b)) != tilesBefore {
		t.Error("tiles must not be captured without armies")
	}
	if err := e.MakePeace(a, b); err != nil {
		t.Fatalf("MakePeace: %v", err)
	}
	if e.IsAtWar(a, b) {
		t.Error("peace must end the war")
	}

	// Война сама заканчивается по истечении срока.
	e.Time = 1000
	e.Wars = []*WarState{{Attacker: a, Defender: b, StartedAt: 990, EndsAt: 1000}}
	e.processWars()
	if e.IsAtWar(a, b) {
		t.Error("expired war must end automatically")
	}
}

func TestDeclareWarNeedsBorder(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	var farA, farB string
	for _, a := range ids {
		for _, b := range ids {
			if a != b && !e.countriesBorderWith(a, b) {
				farA, farB = a, b
				break
			}
		}
		if farA != "" {
			break
		}
	}
	if farA == "" {
		t.Skip("all countries border each other")
	}
	if err := e.DeclareWar(farA, farB); err == nil {
		t.Error("war on a non-neighbour must fail")
	}
}

func TestNewErasAndNationalIdeas(t *testing.T) {
	if len(AllEras) != 6 {
		t.Fatalf("expected 6 eras, got %d", len(AllEras))
	}
	for _, era := range AllEras {
		if parsed, ok := ParseEra(era.Key()); !ok || parsed != era {
			t.Errorf("era %v round-trip failed", era)
		}
		if era.String() == "" {
			t.Errorf("era %d has no title", era)
		}
	}
	for techID, wantEra := range map[string]string{
		"bronze_working":       "bronze",
		"ancient_civilization": "antiquity",
		"feudal_order":         "medieval",
		"printing_press":       "early_modern",
		"steam_engine":         "industrial",
	} {
		tech, ok := LookupTech(techID)
		if !ok {
			t.Errorf("tech %q not found", techID)
			continue
		}
		if tech.SetsEra != wantEra {
			t.Errorf("tech %s sets_era = %q, want %q", techID, tech.SetsEra, wantEra)
		}
	}
	for _, era := range AllEras {
		if era == EraStone {
			continue
		}
		if len(IdeasForEra(era)) < 2 {
			t.Errorf("era %s has no national ideas", era)
		}
	}

	e := newTestEngine(t)
	id := firstID(e)
	e.PlayerCountry = id
	c := e.Countries[id]
	neutralResearchSetup(c)
	c.Era = EraBronze
	c.PendingIdea = ""
	c.Ideas = nil
	tech, _ := LookupTech("ancient_civilization")
	c.Techs = []string{"bronze_working", "writing", "bloomery"}
	if err := e.SetResearch(id, "ancient_civilization"); err != nil {
		t.Fatalf("SetResearch: %v", err)
	}
	c.ResearchPoints = tech.Cost - 1
	e.Tick()
	if c.Era != EraAntiquity {
		t.Fatalf("era = %v, want antiquity", c.Era)
	}
	if c.PendingIdea != "antiquity" {
		t.Fatalf("pending idea = %q, want antiquity", c.PendingIdea)
	}
	options := e.PendingIdeaOptions(id)
	if len(options) != 3 {
		t.Fatalf("antiquity ideas = %d, want 3", len(options))
	}
	if err := e.ChooseIdea(id, 99); err == nil {
		t.Error("invalid idea index must fail")
	}
	laughBefore := c.LaughPoints
	if err := e.ChooseIdea(id, 0); err != nil {
		t.Fatalf("ChooseIdea: %v", err)
	}
	if c.PendingIdea != "" || !containsString(c.Ideas, options[0].ID) {
		t.Errorf("idea not applied: pending=%q ideas=%v", c.PendingIdea, c.Ideas)
	}
	if c.LaughPoints < laughBefore+5 {
		t.Errorf("choosing idea must give laugh points, got %v -> %v", laughBefore, c.LaughPoints)
	}

	// ИИ выбирает идею сам.
	e2, _, aiID := isolateAI(t)
	ai := e2.Countries[aiID]
	ai.Era = EraBronze
	ai.PendingIdea = ""
	ai.Ideas = nil
	ai.Research = "ancient_civilization"
	ai.ResearchPoints = tech.Cost
	ai.Techs = []string{"bronze_working", "writing", "bloomery"}
	e2.processResearch(ai)
	if ai.PendingIdea != "antiquity" {
		t.Fatalf("AI pending idea = %q", ai.PendingIdea)
	}
	e2.processPendingIdeas(ai)
	if ai.PendingIdea != "" || len(ai.Ideas) != 1 {
		t.Errorf("AI must choose an idea automatically: pending=%q ideas=%v", ai.PendingIdea, ai.Ideas)
	}

	// Идея даёт модификатор.
	c2 := secondCountry(e)
	neutralModifiers(c2)
	c2.Ideas = []string{"antiquity_philosophy"}
	if got := e.CountryModifiers(c2).ResearchMult; math.Abs(got-0.12) > 1e-9 {
		t.Errorf("idea research modifier = %v, want 0.12", got)
	}
}

func TestLogisticsCapitalAndRoads(t *testing.T) {
	e := newTestEngine(t)
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if !c.HasCapital || e.CapitalTile(c) == nil {
			t.Errorf("%s: capital was not initialized", id)
		}
	}
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Era = EraStone
	capital := e.CapitalTile(c)
	if capital == nil {
		t.Fatal("no capital tile")
	}
	if got := e.logisticsMultiplier(c, capital); math.Abs(got-1) > 1e-9 {
		t.Errorf("capital multiplier = %v, want 1", got)
	}
	if got := LogisticsReach(c); got != 2 {
		t.Errorf("stone reach = %d, want 2", got)
	}

	// Дальний гекс: штраф к доходу.
	var far *Tile
	for _, tile := range e.World.Tiles {
		if tile.Owner == "" && tile.Tribe != nil && tile.Terrain != TerrainSea &&
			axialDistance(tile.Q, tile.R, capital.Q, capital.R) > LogisticsReach(c)+2 {
			far = tile
			break
		}
	}
	if far == nil {
		t.Fatal("no far tile found")
	}
	far.Tribe = nil
	far.Owner = id
	far.Population = 100
	e.World.InvalidateIndex()
	dist := e.LogisticsDistance(c, far)
	wantMult := 1 - float64(dist-LogisticsReach(c))*logisticsDistancePenalty
	if wantMult < logisticsMinMultiplier {
		wantMult = logisticsMinMultiplier
	}
	if got := e.logisticsMultiplier(c, far); math.Abs(got-wantMult) > 1e-9 {
		t.Errorf("far multiplier = %v, want %v (dist %d)", got, wantMult, dist)
	}

	// Дорога: списывает ресурсы, сокращает расстояние и добавляет 10%.
	setRes(c, "wood", RoadWoodCost)
	setRes(c, "stone", RoadStoneCost)
	if err := e.BuildRoad(id, far.Q, far.R); err != nil {
		t.Fatalf("BuildRoad: %v", err)
	}
	if !far.Road {
		t.Error("road flag not set")
	}
	if resourceQuantity(c, "wood") != 0 || resourceQuantity(c, "stone") != 0 {
		t.Errorf("road cost not deducted: wood=%v stone=%v", resourceQuantity(c, "wood"), resourceQuantity(c, "stone"))
	}
	if err := e.BuildRoad(id, far.Q, far.R); err == nil {
		t.Error("second road on the same tile must fail")
	}
	newDist := e.LogisticsDistance(c, far)
	if newDist != maxInt(0, dist-roadDistanceDiscount) {
		t.Errorf("road distance = %d, want %d", newDist, maxInt(0, dist-roadDistanceDiscount))
	}
	wantRoadMult := 1.0
	if newDist > LogisticsReach(c) {
		wantRoadMult -= float64(newDist-LogisticsReach(c)) * logisticsDistancePenalty
	}
	if wantRoadMult < logisticsMinMultiplier {
		wantRoadMult = logisticsMinMultiplier
	}
	wantRoadMult += roadYieldBonus
	if got := e.logisticsMultiplier(c, far); math.Abs(got-wantRoadMult) > 1e-9 {
		t.Errorf("road multiplier = %v, want %v", got, wantRoadMult)
	}
	if err := e.BuildRoad(id, far.Q, far.R); err == nil {
		t.Error("expected error for already built road")
	}

	// Перенос столицы.
	var other *Tile
	for _, tile := range e.World.TilesByOwner(id) {
		if tile.Q != c.CapitalQ || tile.R != c.CapitalR {
			other = tile
			break
		}
	}
	if other == nil {
		t.Fatal("no second owned tile for capital move")
	}
	capitalQ, capitalR := c.CapitalQ, c.CapitalR
	c.Treasury = MoveCapitalCost + 10
	if err := e.SetCapital(id, other.Q, other.R); err != nil {
		t.Fatalf("SetCapital: %v", err)
	}
	if c.CapitalQ != other.Q || c.CapitalR != other.R || c.Treasury != 10 {
		t.Errorf("capital not moved: (%d;%d) treasury %v", c.CapitalQ, c.CapitalR, c.Treasury)
	}
	if err := e.SetCapital(id, other.Q, other.R); err == nil {
		t.Error("same capital must fail")
	}
	c.Treasury = 0
	if err := e.SetCapital(id, capitalQ, capitalR); err == nil {
		t.Error("capital move without treasury must fail")
	}
	// Потеря столицы: переносится автоматически.
	capitalTile := e.CapitalTile(c)
	capitalTile.Owner = ""
	e.World.InvalidateIndex()
	e.relocateCapital(c)
	if e.CapitalTile(c) == nil {
		t.Error("capital must be relocated after losing the capital tile")
	}

	// Порт только на берегу.
	var landlocked, coastal *Tile
	for _, tile := range e.World.TilesByOwner(id) {
		if e.World.IsCoastal(tile) {
			coastal = tile
		} else {
			landlocked = tile
		}
	}
	setRes(c, "wood", 1000)
	setRes(c, "iron", 1000)
	c.Construction = nil
	if landlocked != nil {
		if err := e.QueueBuilding(id, landlocked.Q, landlocked.R, "port"); err == nil {
			t.Error("port must not be buildable inland")
		}
	}
	if coastal == nil {
		// Найдём прибрежный гекс и отдадим его стране.
		for _, tile := range e.World.Tiles {
			if tile.Owner == "" && tile.Tribe != nil && e.World.IsCoastal(tile) {
				tile.Tribe = nil
				tile.Owner = id
				e.World.InvalidateIndex()
				coastal = tile
				break
			}
		}
	}
	if coastal != nil {
		coastal.Buildings = nil
		c.Construction = nil
		c.Era = EraBronze
		if err := e.QueueBuilding(id, coastal.Q, coastal.R, "port"); err != nil {
			t.Errorf("QueueBuilding port on coast: %v", err)
		}
	}
}

func TestCitiesGrowthAndTax(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	owned := e.World.TilesByOwner(id)
	if len(owned) == 0 {
		t.Fatal("no owned tiles")
	}
	tile := owned[0]
	for _, other := range owned[1:] {
		other.Population = 100
		other.City = 0
	}
	tile.Buildings = nil
	tile.Population = cityLevel1Pop
	tile.City = 0
	c.Era = EraStone
	c.Treasury = 100
	e.processCities(c)
	if tile.City != 1 {
		t.Fatalf("city level = %d, want 1", tile.City)
	}
	if got := c.Treasury - 100; math.Abs(got-cityTaxPerLevel) > 1e-9 {
		t.Errorf("city tax = %v, want %v", got, cityTaxPerLevel)
	}
	if c.LaughPoints < 2 {
		t.Errorf("city growth must give laugh points, got %v", c.LaughPoints)
	}

	// В каменном веке город не растёт выше 1 уровня.
	tile.Population = cityLevel3Pop
	e.processCities(c)
	if tile.City != 1 {
		t.Errorf("stone-age city level = %d, want 1", tile.City)
	}
	c.Era = EraIndustrial
	e.processCities(c)
	if tile.City != 3 {
		t.Errorf("industrial city level = %d, want 3", tile.City)
	}
	// Горожане едят рыбу и пьют чай, если они есть.
	setRes(c, "fish", 10)
	setRes(c, "tea", 10)
	fishBefore := resourceQuantity(c, "fish")
	e.processCities(c)
	if resourceQuantity(c, "fish") >= fishBefore {
		t.Errorf("city population must consume fish: %v -> %v", fishBefore, resourceQuantity(c, "fish"))
	}
}

func TestGreatPeopleLifecycle(t *testing.T) {
	if len(GreatPeopleCatalog()) < 9 {
		t.Fatalf("expected 9 great people, got %d", len(GreatPeopleCatalog()))
	}
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.GreatPeople = nil
	c.LaughPoints = 0
	c.Era = EraBronze
	e.Time = 1

	def, ok := LookupGreatPersonDef("gp_eureka")
	if !ok {
		t.Fatal("gp_eureka not found")
	}
	c.GreatPeople = []*GreatPerson{{DefID: def.ID, Name: def.Name, Role: def.Role, Description: def.Description, TicksLeft: 2}}
	mods := e.CountryModifiers(c)
	if math.Abs(mods.ResearchMult-def.Modifiers.ResearchMult) > 1e-9 ||
		math.Abs(mods.Production["tools"]-0.05) > 1e-9 {
		t.Errorf("great person modifiers not applied: %+v", mods)
	}
	e.processGreatPeople(c)
	if len(c.GreatPeople) != 1 || c.GreatPeople[0].TicksLeft != 1 {
		t.Errorf("ticks left after tick = %+v", c.GreatPeople)
	}
	if c.LaughPoints <= 0 {
		t.Error("great person must give laugh points per tick")
	}
	e.processGreatPeople(c)
	if len(c.GreatPeople) != 0 {
		t.Errorf("great person must leave after term, got %+v", c.GreatPeople)
	}

	// Появление: рано или поздно при 25% раз в 20 дней кто-то приходит.
	e.Time = 0
	for attempt := 0; attempt < 200 && len(c.GreatPeople) == 0; attempt++ {
		e.Time += 20
		e.processGreatPeople(c)
	}
	if len(c.GreatPeople) == 0 {
		t.Fatal("great person never appeared")
	}

	// Самодур может выжить гения.
	c.Ruler = &Ruler{Name: "Злыдень", Quirk: "tyrant", TicksLeft: 1000}
	c.GreatPeople = []*GreatPerson{{DefID: "gp_eureka", Name: def.Name, Role: def.Role, TicksLeft: 100}}
	e.Time = 30
	left := false
	for i := 0; i < 50; i++ {
		e.processGreatPeople(c)
		if len(c.GreatPeople) == 0 {
			left = true
			break
		}
	}
	if !left {
		t.Error("tyrant ruler never drove the great person away")
	}
}

func TestCrisesLifecycle(t *testing.T) {
	if len(CrisesCatalog()) < 5 {
		t.Fatalf("expected at least 5 crises, got %d", len(CrisesCatalog()))
	}
	for _, def := range CrisesCatalog() {
		if def.ID == "" || def.Title == "" || len(def.Steps) < 3 || def.Interval < 1 {
			t.Errorf("invalid crisis: %+v", def)
		}
	}
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Estates = initialEstateStates()
	c.Population = 10000
	c.Crises = nil
	c.CrisesSurvived = 0
	e.Time = 0
	if !e.startCrisis(c, "epidemic", 10) {
		t.Fatal("startCrisis failed")
	}
	if e.startCrisis(c, "epidemic", 10) {
		t.Error("duplicate crisis must be rejected")
	}
	if e.startCrisis(c, "nope", 10) {
		t.Error("unknown crisis must be rejected")
	}
	if len(e.ActiveCrises(id)) != 1 {
		t.Fatalf("active crises = %d, want 1", len(e.ActiveCrises(id)))
	}
	def, _ := lookupCrisisDef("epidemic")
	beforePop := c.Population
	for step := 0; step < len(def.Steps); step++ {
		if len(c.Crises) != 1 {
			t.Fatalf("crisis ended early at step %d", step)
		}
		e.Time = c.Crises[0].Due
		e.processCrises(c)
	}
	if len(c.Crises) != 0 {
		t.Errorf("crisis must end after last step, got %+v", c.Crises)
	}
	if c.CrisesSurvived != 1 {
		t.Errorf("crises survived = %d, want 1", c.CrisesSurvived)
	}
	if c.Population >= beforePop {
		t.Errorf("epidemic must reduce population: %d -> %d", beforePop, c.Population)
	}

	// Династический кризис меняет правителя.
	c.Ruler = &Ruler{Name: "Старый", Quirk: "none", TicksLeft: 1000}
	c.Crises = nil
	e.startCrisis(c, "dynastic_crisis", 1)
	dyn, _ := lookupCrisisDef("dynastic_crisis")
	for step := 0; step < len(dyn.Steps); step++ {
		e.Time = c.Crises[0].Due
		e.processCrises(c)
	}
	if c.Ruler == nil || c.Ruler.Name == "Старый" {
		t.Errorf("dynastic crisis must replace the ruler, got %+v", c.Ruler)
	}
	// Все остальные кризисы тоже корректно завершаются.
	for _, def := range CrisesCatalog() {
		c.Crises = nil
		e.startCrisis(c, def.ID, 1)
		for i := 0; i < 20 && len(c.Crises) > 0; i++ {
			e.Time = c.Crises[0].Due
			e.processCrises(c)
		}
		if len(c.Crises) != 0 {
			t.Errorf("crisis %s did not finish", def.ID)
		}
	}
}

func TestAlternativeVictoriesAndGoals(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	first, second := ids[0], ids[1]
	reset := func() {
		for _, id := range ids {
			c := e.Countries[id]
			c.GDP = 100000
			c.Techs = nil
			c.LaughPoints = 0
			c.Allies = nil
			c.TradePartners = nil
			c.Truces = nil
			c.Relations = nil
		}
		e.Wars = nil
	}
	reset()

	// Научная победа.
	e.Countries[first].Techs = make([]string, ScienceVictoryTechs)
	if got, kind := e.Victory(); got != first || kind != VictoryScience {
		t.Errorf("science victory = (%q, %q), want (%q, %q)", got, kind, first, VictoryScience)
	}
	e.Countries[second].Techs = make([]string, ScienceVictoryTechs)
	if got, _ := e.Victory(); got != "" {
		t.Errorf("tie in science must not win, got %q", got)
	}

	// Дипломатическая победа.
	reset()
	var partners []string
	for _, id := range ids {
		if id != first && len(partners) < DiplomaticVictoryPartners {
			partners = append(partners, id)
		}
	}
	e.Countries[first].Allies = append([]string(nil), partners...)
	if len(partners) < DiplomaticVictoryPartners {
		t.Fatalf("not enough countries for diplomatic test: %d", len(partners))
	}
	if got, kind := e.Victory(); got != first || kind != VictoryDiplomacy {
		t.Errorf("diplomatic victory = (%q, %q), want (%q, %q)", got, kind, first, VictoryDiplomacy)
	}
	e.Wars = []*WarState{{Attacker: first, Defender: second, StartedAt: e.Time, EndsAt: e.Time + 10}}
	if got, _ := e.Victory(); got != "" {
		t.Errorf("country at war must not win diplomatically, got %q", got)
	}

	// Военная победа.
	reset()
	totalLand := 0
	for _, tile := range e.World.Tiles {
		if tile.Terrain != TerrainSea {
			totalLand++
		}
	}
	need := int(math.Ceil(float64(totalLand) * MilitaryVictoryShare))
	count := 0
	for _, tile := range e.World.TilesByOwner(first) {
		if tile.Terrain != TerrainSea {
			count++
		}
	}
	for _, tile := range e.World.Tiles {
		if count >= need {
			break
		}
		if tile.Owner == "" && tile.Tribe != nil && tile.Terrain != TerrainSea {
			tile.Tribe = nil
			tile.Owner = first
			count++
		}
	}
	e.World.InvalidateIndex()
	if len(e.World.TilesByOwner(first)) < need {
		t.Fatalf("could not assign enough tiles: %d < %d", len(e.World.TilesByOwner(first)), need)
	}
	if got, kind := e.Victory(); got != first || kind != VictoryMilitary {
		t.Errorf("military victory = (%q, %q), want (%q, %q)", got, kind, first, VictoryMilitary)
	}

	// Прогресс по целям.
	reset()
	e.Countries[first].LaughPoints = 123
	e.Countries[first].Techs = []string{"fire", "stone_tools"}
	goals := e.VictoryGoals(first)
	if len(goals) != 5 {
		t.Fatalf("victory goals = %d, want 5", len(goals))
	}
	byKey := map[string]VictoryGoal{}
	for _, goal := range goals {
		byKey[goal.Key] = goal
		if goal.Title == "" || goal.Target <= 0 {
			t.Errorf("invalid goal: %+v", goal)
		}
	}
	if g := byKey[VictoryLaugh]; g.Current != 123 || g.Target != LaughVictoryThreshold || g.Done {
		t.Errorf("laugh goal = %+v", g)
	}
	if g := byKey[VictoryScience]; g.Current != 2 || g.Done {
		t.Errorf("science goal = %+v", g)
	}
	if g := byKey[VictoryDiplomacy]; g.Current != 0 || g.Done {
		t.Errorf("diplomacy goal = %+v", g)
	}
	if g := byKey[VictoryIndustrial]; g.Done {
		t.Errorf("industrial goal must not be done: %+v", g)
	}
}

func TestCancelConstruction(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Treasury = 1000
	setRes(c, "wood", 1000)
	setRes(c, "iron", 1000)
	tile := ownedTile(e, id)
	tile.Buildings = nil
	c.Construction = nil
	if err := e.QueueBuilding(id, tile.Q, tile.R, "farm"); err != nil {
		t.Fatalf("QueueBuilding farm: %v", err)
	}
	if err := e.QueueBuilding(id, tile.Q, tile.R, "logging"); err != nil {
		t.Fatalf("QueueBuilding logging: %v", err)
	}
	if len(c.Construction) != 2 {
		t.Fatalf("queue len = %d, want 2", len(c.Construction))
	}
	if err := e.CancelConstruction(id, 0); err != nil {
		t.Fatalf("CancelConstruction: %v", err)
	}
	if len(c.Construction) != 1 || c.Construction[0].Building != "logging" {
		t.Fatalf("unexpected queue after cancel: %+v", c.Construction)
	}
	if err := e.CancelConstruction(id, 5); err == nil {
		t.Error("expected error for invalid index")
	}
	if err := e.CancelConstructionAt(id, tile.Q, tile.R); err != nil {
		t.Fatalf("CancelConstructionAt: %v", err)
	}
	if len(c.Construction) != 0 {
		t.Errorf("queue must be empty, got %+v", c.Construction)
	}
	if err := e.CancelConstructionAt(id, tile.Q, tile.R); err == nil {
		t.Error("expected error when there is nothing to cancel on tile")
	}
}

func TestPriceHistoryAndStockDeltas(t *testing.T) {
	e := newTestEngine(t)
	for i := 0; i < 12; i++ {
		e.Tick()
	}
	hist := e.PriceHistoryFor("wheat")
	if len(hist) < 2 {
		t.Fatalf("price history points = %d, want >= 2", len(hist))
	}
	c := firstCountry(e)
	if len(c.StockDelta) == 0 || len(c.LastStock) == 0 {
		t.Errorf("stock deltas were not recorded: delta=%v last=%v", c.StockDelta, c.LastStock)
	}
}

func TestAchievements(t *testing.T) {
	if len(AchievementsCatalog()) < 10 {
		t.Fatalf("expected at least 10 achievements, got %d", len(AchievementsCatalog()))
	}
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Achievements = nil
	c.Techs = nil
	c.LaughPoints = 0
	c.TribeGifts = nil

	c.Techs = []string{"fire"}
	e.processAchievements(c)
	if !containsString(c.Achievements, "first_knowledge") {
		t.Error("first_knowledge achievement not unlocked")
	}
	laugh := c.LaughPoints
	if laugh < 2 {
		t.Errorf("achievement must give laugh, got %v", laugh)
	}
	e.processAchievements(c)
	if len(c.Achievements) != 1 || c.LaughPoints != laugh {
		t.Errorf("achievements must not duplicate: %v laugh=%v", c.Achievements, c.LaughPoints)
	}

	c.LaughPoints = 100
	e.processAchievements(c)
	if !containsString(c.Achievements, "joker") {
		t.Error("joker achievement not unlocked at 100 laugh")
	}
	for _, gift := range TribeGifts() {
		c.TribeGifts = append(c.TribeGifts, gift.ID)
	}
	e.processAchievements(c)
	if !containsString(c.Achievements, "collector") {
		t.Error("collector achievement not unlocked with all gifts")
	}
	if _, ok := LookupAchievement("builder"); !ok {
		t.Error("builder achievement not found")
	}
}
