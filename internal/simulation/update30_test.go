package simulation

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"
)

// «Пар и сталь» (0.30): Индустриальная эра — стадии, путь развития,
// предприятия, железные дороги, рабочее движение, законы и чудеса.

func newIndustrialEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	e.EnsureAntiquityAges()
	e.EnsureMedievalAges()
	e.EnsureEarlyModernAges()
	e.EnsureIndustrialAges()
	e.EnsurePowers()
	c := e.Countries[e.PlayerCountry]
	c.Era = EraIndustrial
	e.EnsureIndustrialAge(c)
	return e, e.PlayerCountry, c
}

func industrialGrant(c *Country) {
	c.Treasury = 5000
	c.LaughPoints = 200
	for _, good := range []string{
		"wheat", "wood", "tools", "wool", "pottery", "stone", "iron", "paper", "glass",
		"gunpowder", "cloth", "tea", "salt", "wine", "coal", "steel", "oil", "machinery", "medicine",
	} {
		addResource(c, good, 800)
	}
}

func estateLoyalty(e *Engine, c *Country, id string) float64 {
	st := e.estateState(c, id)
	if st == nil {
		return -1
	}
	return st.Loyalty
}

func TestIndustrialInitPathStageAndCatalog(t *testing.T) {
	e, pid, c := newIndustrialEngine(t)
	if !c.IndustrialReady || c.Era != EraIndustrial || c.IndustrialStage != 0 {
		t.Fatalf("industrial layer not initialized: ready=%v era=%v stage=%d", c.IndustrialReady, c.Era, c.IndustrialStage)
	}
	if c.IndustrialPath != "" {
		t.Errorf("player must choose industrial path themselves, got %q", c.IndustrialPath)
	}
	if IndustrialStageTitle(0) == "" || IndustrialStageTitle(1) == "" || IndustrialStageTitle(2) == "" || IndustrialStageTitle(3) != "Всемирная мастерская" {
		t.Errorf("industrial stage titles wrong: %q %q %q %q", IndustrialStageTitle(0), IndustrialStageTitle(1), IndustrialStageTitle(2), IndustrialStageTitle(3))
	}
	// ИИ в Индустриальную эру получает путь автоматически.
	var aiID string
	for _, id := range e.CountryIDs() {
		if id != pid {
			aiID = id
			break
		}
	}
	ai := e.Countries[aiID]
	ai.Era = EraIndustrial
	e.EnsureIndustrialAge(ai)
	if ai.IndustrialPath == "" {
		t.Error("AI country in Industrial era must get a development path automatically")
	}
	if len(IndustrialPaths()) != 4 || len(IndustrialEnterprises()) != 8 || len(IndustrialLaborStances()) != 3 {
		t.Errorf("industrial catalog sizes wrong: paths=%d enterprises=%d stances=%d",
			len(IndustrialPaths()), len(IndustrialEnterprises()), len(IndustrialLaborStances()))
	}
	// Новые технологии, законы, чудеса и достижения на месте.
	for _, id := range []string{
		"assembly_line", "railway_engineering", "mass_production", "electrification",
		"telegraph_network", "heavy_industry", "chemical_industry", "corporations",
	} {
		tech, ok := LookupTech(id)
		if !ok {
			t.Errorf("industrial tech %q missing", id)
			continue
		}
		// Цепочка технологий должна восходить к «Паровому двигателю».
		chain := tech.Requires
		rooted := false
		for _, req := range chain {
			if req == "steam_engine" {
				rooted = true
			} else if prev, ok := LookupTech(req); ok && containsString(prev.Requires, "steam_engine") {
				rooted = true
			}
		}
		if tech.Era != "industrial" || tech.Cost <= 0 || !rooted {
			t.Errorf("industrial tech %q wrong: era=%q cost=%v requires=%v", id, tech.Era, tech.Cost, tech.Requires)
		}
	}
	for _, id := range []string{"law_factory_act", "law_free_enterprise", "law_tariff_wall", "law_labor_code"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("industrial law %q missing", id)
			continue
		}
		if law.Group != "industrial_laws" || law.MinEra != "industrial" {
			t.Errorf("industrial law %q wrong group/era: %q %q", id, law.Group, law.MinEra)
		}
	}
	for _, id := range []string{"steel_giant", "world_exhibition"} {
		w, ok := LookupWonder(id)
		if !ok || w.MinEra != EraIndustrial {
			t.Errorf("industrial wonder %q missing or wrong era: %+v", id, w)
		}
	}
	wantAch := map[string]bool{
		"industrial_first": true, "industrial_path": true, "industrial_labor": true, "industrial_ent_4": true,
		"industrial_ent_8": true, "industrial_late": true, "industrial_railways": true, "industrial_wonder": true,
	}
	for _, a := range AchievementsCatalog() {
		delete(wantAch, a.ID)
	}
	if len(wantAch) > 0 {
		t.Errorf("industrial achievements missing: %v", wantAch)
	}

	// Первый выбор пути бесплатный, смена — 80 казны и 10 смеха (из них 5 возвращается за выбор).
	c.Treasury, c.LaughPoints = 500, 100
	base := e.CountryModifiers(c)
	if err := e.ChooseIndustrialPath(pid, "railways"); err != nil {
		t.Fatalf("ChooseIndustrialPath first: %v", err)
	}
	if c.IndustrialPath != "railways" || IndustrialPathTitle(c.IndustrialPath) != "Железнодорожная империя" {
		t.Errorf("path not applied: %q", c.IndustrialPath)
	}
	if c.Treasury != 500 {
		t.Errorf("first path choice must be free, treasury=%v", c.Treasury)
	}
	afterRail := e.CountryModifiers(c)
	if math.Abs((afterRail.TradeMult-base.TradeMult)-0.04) > 1e-9 || math.Abs((afterRail.Production["coal"]-base.Production["coal"])-0.06) > 1e-9 {
		t.Errorf("railways path mods wrong: trade=%v coal=%v", afterRail.TradeMult-base.TradeMult, afterRail.Production["coal"]-base.Production["coal"])
	}
	if err := e.ChooseIndustrialPath(pid, "railways"); err == nil {
		t.Error("same path must fail")
	}
	if err := e.ChooseIndustrialPath(pid, "nope"); err == nil {
		t.Error("unknown path must fail")
	}
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseIndustrialPath(pid, "capitalism"); err != nil {
		t.Fatalf("ChooseIndustrialPath change: %v", err)
	}
	if c.Treasury != treasuryBefore-IndustrialPathChangeCost {
		t.Errorf("path change treasury = %v, want %v", c.Treasury, treasuryBefore-IndustrialPathChangeCost)
	}
	if c.LaughPoints != laughBefore-IndustrialPathChangeLaugh+5 {
		t.Errorf("path change laugh = %v, want %v", c.LaughPoints, laughBefore-IndustrialPathChangeLaugh+5)
	}
	afterCap := e.CountryModifiers(c)
	if math.Abs((afterCap.TradeMult-base.TradeMult)-0.05) > 1e-9 || math.Abs((afterCap.Production["steel"]-base.Production["steel"])-0.04) > 1e-9 {
		t.Errorf("capitalism path mods wrong: trade=%v steel=%v", afterCap.TradeMult-base.TradeMult, afterCap.Production["steel"]-base.Production["steel"])
	}

	// До Индустриальной эры путь и стадии недоступны.
	plain := newTestEngine(t)
	p := plain.Countries[firstID(plain)]
	p.Era = EraEarlyModern
	plain.EnsureIndustrialAge(p)
	if p.IndustrialStage != 0 || plain.IndustrialProgress(p) != 0 {
		t.Errorf("pre-industrial country must have zero industrial progress: stage=%d progress=%d", p.IndustrialStage, plain.IndustrialProgress(p))
	}
	if err := plain.ChooseIndustrialPath(p.ID, "railways"); err == nil {
		t.Error("industrial path must fail before industrial era")
	}
	if err := plain.AdvanceIndustrialStage(p.ID); err == nil {
		t.Error("industrial advance must fail before industrial era")
	}
	if err := plain.CommissionEnterprise(p.ID, "steel_mill"); err == nil {
		t.Error("industrial enterprise must fail before industrial era")
	}
	if err := plain.StartIndustrialRailway(p.ID); err == nil {
		t.Error("railway must fail before industrial era")
	}
	if err := plain.ChooseIndustrialLaborStance(p.ID, "partnership"); err == nil {
		t.Error("labor stance must fail before industrial era")
	}
}

func TestIndustrialEnterprisesWondersAndAchievements(t *testing.T) {
	e, pid, c := newIndustrialEngine(t)
	industrialGrant(c)

	// Цена предприятия и скидка «Конвейера».
	steelDef, ok := LookupIndustrialEnterprise("steel_mill")
	if !ok {
		t.Fatal("steel_mill enterprise missing")
	}
	if cost, _ := IndustrialEnterpriseCost(c, steelDef); cost != 120 {
		t.Errorf("steel_mill base cost = %v, want 120", cost)
	}
	c.Techs = append(c.Techs, "assembly_line")
	if cost, _ := IndustrialEnterpriseCost(c, steelDef); cost != 102 {
		t.Errorf("steel_mill cost with assembly_line = %v, want 102", cost)
	}
	baseWithTech := e.CountryModifiers(c)

	workersBefore := estateLoyalty(e, c, "workers")
	capsBefore := estateLoyalty(e, c, "capitalists")
	prestigeBefore := c.DynastyPrestige
	legitBefore := c.Ruler.Legitimacy
	stoneBefore := resourceQuantity(c, "stone")
	ironBefore := resourceQuantity(c, "iron")
	coalBefore := resourceQuantity(c, "coal")
	if err := e.CommissionEnterprise(pid, "steel_mill"); err != nil {
		t.Fatalf("CommissionEnterprise: %v", err)
	}
	if c.Treasury != 5000-102 {
		t.Errorf("treasury after enterprise = %v, want 4898", c.Treasury)
	}
	if resourceQuantity(c, "stone") != stoneBefore-30 || resourceQuantity(c, "iron") != ironBefore-30 || resourceQuantity(c, "coal") != coalBefore-20 {
		t.Errorf("enterprise goods not spent: stone=%v iron=%v coal=%v", resourceQuantity(c, "stone"), resourceQuantity(c, "iron"), resourceQuantity(c, "coal"))
	}
	if len(c.IndustrialEnterprises) != 1 || c.IndustrialEnterprises[0] != "steel_mill" {
		t.Errorf("enterprise not recorded: %v", c.IndustrialEnterprises)
	}
	if c.IndustrialPoints != IndustrialEnterprisePoints {
		t.Errorf("industrial points = %d, want %d", c.IndustrialPoints, IndustrialEnterprisePoints)
	}
	if c.LaughPoints != 207 {
		t.Errorf("laugh after steel_mill = %v, want 207", c.LaughPoints)
	}
	if workersBefore >= 0 && estateLoyalty(e, c, "workers") != workersBefore+2 {
		t.Errorf("workers loyalty = %v, want %v", estateLoyalty(e, c, "workers"), workersBefore+2)
	}
	if capsBefore >= 0 && estateLoyalty(e, c, "capitalists") != capsBefore+1 {
		t.Errorf("capitalists loyalty = %v, want %v", estateLoyalty(e, c, "capitalists"), capsBefore+1)
	}
	if c.DynastyPrestige != prestigeBefore+1 || c.Ruler.Legitimacy != legitBefore {
		t.Errorf("prestige/legitimacy wrong: prestige %d->%d, legit %d->%d", prestigeBefore, c.DynastyPrestige, legitBefore, c.Ruler.Legitimacy)
	}
	after := e.CountryModifiers(c)
	if math.Abs((after.Production["steel"]-baseWithTech.Production["steel"])-0.06) > 1e-9 || math.Abs((after.ArmyMult-baseWithTech.ArmyMult)-0.02) > 1e-9 {
		t.Errorf("enterprise modifiers not applied: steel=%v army=%v", after.Production["steel"]-baseWithTech.Production["steel"], after.ArmyMult-baseWithTech.ArmyMult)
	}
	if err := e.CommissionEnterprise(pid, "steel_mill"); err == nil {
		t.Error("same enterprise must not be built twice")
	}
	if err := e.CommissionEnterprise(pid, "no_such"); err == nil {
		t.Error("unknown enterprise must fail")
	}

	// Бедной стране предприятие не по карману.
	poor := e.Countries[aiCountryID(e, pid)]
	poor.Era = EraIndustrial
	e.EnsureIndustrialAge(poor)
	poor.Treasury = 10
	if err := e.CanCommissionEnterprise(poor, "steel_mill"); err == nil {
		t.Error("enterprise must be unavailable without treasury")
	}

	// Нехватка ресурсов не списывает казну.
	c2 := e.Countries[aiCountryID(e, pid)]
	c2.Era = EraIndustrial
	e.EnsureIndustrialAge(c2)
	industrialGrant(c2)
	c2.Resources["stone"].Quantity = 5
	treasury := c2.Treasury
	if err := e.CommissionEnterprise(c2.ID, "central_bank"); err == nil {
		t.Error("enterprise must fail without stone")
	}
	if c2.Treasury != treasury {
		t.Errorf("failed enterprise must not spend treasury: %v -> %v", treasury, c2.Treasury)
	}

	// Чудо «Стальной гигант» доступно только в Индустриальную эру и требует город 2+.
	var tile *Tile
	for _, tl := range e.World.TilesByOwner(pid) {
		if tl != nil && tl.Terrain != TerrainSea {
			tile = tl
			break
		}
	}
	if tile == nil {
		t.Fatal("player has no land tile for wonder test")
	}
	tile.City = 1
	c.Treasury = 5000
	for _, good := range []string{"steel", "iron", "tools", "coal"} {
		addResource(c, good, 500)
	}
	if err := e.CanStartWonder(pid, tile.Q, tile.R, "steel_giant"); err == nil {
		t.Error("steel_giant must require city level 2")
	}
	tile.City = 2
	if err := e.StartWonder(pid, tile.Q, tile.R, "steel_giant"); err != nil {
		t.Fatalf("StartWonder steel_giant: %v", err)
	}
	if c.WonderOrder == nil || c.WonderOrder.Wonder != "steel_giant" || c.WonderOrder.DaysLeft != 55 {
		t.Errorf("wonder order wrong: %+v", c.WonderOrder)
	}
	// Доводим стройку до конца.
	for c.WonderOrder != nil {
		e.Time++
		e.processWonders(c)
	}
	if tile.Wonder != "steel_giant" {
		t.Errorf("wonder not completed on tile: %q", tile.Wonder)
	}
	// Достижения.
	ach := map[string]AchievementDef{}
	for _, a := range AchievementsCatalog() {
		ach[a.ID] = a
	}
	if !ach["industrial_wonder"].Check(e, c) {
		t.Error("industrial_wonder achievement must unlock after wonder built")
	}
	if ach["industrial_ent_4"].Check(e, c) {
		// у нас пока 1 предприятие — достижение не должно открываться
		t.Error("industrial_ent_4 must not unlock with 1 enterprise")
	}
	for i := 0; i < 3; i++ {
		c.IndustrialEnterprises = append(c.IndustrialEnterprises, fmt.Sprintf("dummy_%d", i))
	}
	if !ach["industrial_ent_4"].Check(e, c) {
		t.Error("industrial_ent_4 must unlock with 4 enterprises")
	}
	if ach["industrial_ent_8"].Check(e, c) {
		t.Error("industrial_ent_8 must not unlock with 4 enterprises")
	}
	c.IndustrialEnterprises = append(c.IndustrialEnterprises, "d1", "d2", "d3", "d4")
	if !ach["industrial_ent_8"].Check(e, c) {
		t.Error("industrial_ent_8 must unlock with 8 enterprises")
	}
}

func TestIndustrialRailways(t *testing.T) {
	e, pid, c := newIndustrialEngine(t)
	industrialGrant(c)
	if err := e.ChooseIndustrialPath(pid, "railways"); err != nil {
		t.Fatalf("choose railways path: %v", err)
	}
	if got := IndustrialRailwaySuccess(e, c); got != 70 {
		t.Errorf("railway success with railways path = %d, want 70", got)
	}
	c.Techs = append(c.Techs, "railway_engineering")
	if got := IndustrialRailwaySuccess(e, c); got != 80 {
		t.Errorf("railway success with railway_engineering = %d, want 80", got)
	}
	modsBefore := e.CountryModifiers(c)
	treasuryBefore := c.Treasury
	woodBefore, ironBefore, toolsBefore := resourceQuantity(c, "wood"), resourceQuantity(c, "iron"), resourceQuantity(c, "tools")
	if err := e.StartIndustrialRailway(pid); err != nil {
		t.Fatalf("StartIndustrialRailway: %v", err)
	}
	if c.IndustrialRailway == nil || c.IndustrialRailway.DaysLeft != 12 || c.IndustrialRailway.Success != 80 {
		t.Fatalf("railway project wrong: %+v", c.IndustrialRailway)
	}
	if c.Treasury != treasuryBefore-45 {
		t.Errorf("railway treasury = %v, want %v", c.Treasury, treasuryBefore-45)
	}
	if resourceQuantity(c, "wood") != woodBefore-20 || resourceQuantity(c, "iron") != ironBefore-15 || resourceQuantity(c, "tools") != toolsBefore-15 {
		t.Errorf("railway goods not spent: wood=%v iron=%v tools=%v", resourceQuantity(c, "wood"), resourceQuantity(c, "iron"), resourceQuantity(c, "tools"))
	}
	if err := e.StartIndustrialRailway(pid); err == nil {
		t.Error("second railway must fail while first is in progress")
	}

	// Ищем день успеха и день провала детерминированно.
	successDay, failDay := 0, 0
	for day := 1; day <= 500 && (successDay == 0 || failDay == 0); day++ {
		roll := int(stableHash(c.ID, "industrial-railway", fmt.Sprintf("%d", day)) % 100)
		if roll < 80 && successDay == 0 {
			successDay = day
		}
		if roll >= 80 && failDay == 0 {
			failDay = day
		}
	}
	if successDay == 0 || failDay == 0 {
		t.Fatalf("failed to find railway success/fail days: %d %d", successDay, failDay)
	}

	// Успех: дорога, очки, казна, смех, престиж.
	c.IndustrialRailway.DaysLeft = 1
	e.Time = successDay
	pointsBefore, laughBefore, prestigeBefore := c.IndustrialPoints, c.LaughPoints, c.DynastyPrestige
	e.processIndustrialAge(c)
	if c.IndustrialRailway != nil {
		t.Error("railway project must finish")
	}
	if c.IndustrialRailways != 1 {
		t.Errorf("railways = %d, want 1", c.IndustrialRailways)
	}
	if c.IndustrialPoints < pointsBefore+IndustrialRailwayPoints {
		t.Errorf("points after railway = %d, want >= %d", c.IndustrialPoints, pointsBefore+IndustrialRailwayPoints)
	}
	if c.LaughPoints < laughBefore+6 {
		t.Errorf("laugh after railway = %v, want >= %v", c.LaughPoints, laughBefore+6)
	}
	if c.Treasury < 5000-45+220-1 {
		t.Errorf("treasury after successful railway = %v, want ~5175", c.Treasury)
	}
	if prestigeBefore < 100 && c.DynastyPrestige != prestigeBefore+2 {
		t.Errorf("prestige after railway = %d, want %d", c.DynastyPrestige, prestigeBefore+2)
	}
	modsAfterRail := e.CountryModifiers(c)
	if math.Abs((modsAfterRail.TradeMult-modsBefore.TradeMult)-0.015) > 1e-9 {
		t.Errorf("railway trade bonus = %v, want +0.015", modsAfterRail.TradeMult-modsBefore.TradeMult)
	}

	// Провал: +2 очка и +1 смеха, дороги не прибавляется.
	if err := e.StartIndustrialRailway(pid); err != nil {
		t.Fatalf("StartIndustrialRailway second: %v", err)
	}
	c.IndustrialRailway.DaysLeft = 1
	e.Time = failDay
	pointsBefore, laughBefore = c.IndustrialPoints, c.LaughPoints
	e.processIndustrialAge(c)
	if c.IndustrialRailway != nil {
		t.Error("failed railway project must finish")
	}
	if c.IndustrialRailways != 1 {
		t.Errorf("failed railway must not add road, got %d", c.IndustrialRailways)
	}
	if c.IndustrialPoints != pointsBefore+2 {
		t.Errorf("points after failed railway = %d, want %d", c.IndustrialPoints, pointsBefore+2)
	}
	if c.LaughPoints < laughBefore+1 {
		t.Errorf("laugh after failed railway = %v, want >= %v", c.LaughPoints, laughBefore+1)
	}

	// Без ресурсов стройка не начинается.
	if err := e.StartIndustrialRailway(pid); err != nil {
		t.Fatalf("StartIndustrialRailway third: %v", err)
	}
	c.IndustrialRailway = nil
	c.Resources["wood"].Quantity = 5
	if err := e.CanStartIndustrialRailway(c); err == nil {
		t.Error("railway without wood must fail")
	}
}

func TestIndustrialLaborAndStrikes(t *testing.T) {
	e, pid, c := newIndustrialEngine(t)
	industrialGrant(c)
	base := e.CountryModifiers(c)

	if err := e.ChooseIndustrialLaborStance(pid, "nope"); err == nil {
		t.Error("unknown labor stance must fail")
	}
	if err := e.ChooseIndustrialLaborStance(pid, "soviets"); err == nil {
		t.Error("soviets must require labor movement >= 30")
	}
	workers0, caps0 := estateLoyalty(e, c, "workers"), estateLoyalty(e, c, "capitalists")
	if err := e.ChooseIndustrialLaborStance(pid, "partnership"); err != nil {
		t.Fatalf("choose partnership: %v", err)
	}
	if c.LaborStance != "partnership" || IndustrialLaborStanceTitle(c.LaborStance) != "Социальное партнёрство" {
		t.Errorf("partnership not selected: %q", c.LaborStance)
	}
	if workers0 >= 0 && estateLoyalty(e, c, "workers") != workers0+3 {
		t.Errorf("workers after partnership = %v, want %v", estateLoyalty(e, c, "workers"), workers0+3)
	}
	if caps0 >= 0 && estateLoyalty(e, c, "capitalists") != caps0+1 {
		t.Errorf("capitalists after partnership = %v, want %v", estateLoyalty(e, c, "capitalists"), caps0+1)
	}
	afterPartnership := e.CountryModifiers(c)
	if math.Abs((afterPartnership.ResearchMult-base.ResearchMult)-0.03) > 1e-9 || math.Abs((afterPartnership.TradeMult-base.TradeMult)-0.02) > 1e-9 {
		t.Errorf("partnership mods wrong: research=%v trade=%v", afterPartnership.ResearchMult-base.ResearchMult, afterPartnership.TradeMult-base.TradeMult)
	}
	if err := e.ChooseIndustrialLaborStance(pid, "partnership"); err == nil {
		t.Error("same labor stance must fail")
	}

	// Смена на «Потогонную систему» отменяет сдвиг партнёрства и применяет свой.
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseIndustrialLaborStance(pid, "sweatshop"); err != nil {
		t.Fatalf("switch to sweatshop: %v", err)
	}
	if c.Treasury != treasuryBefore-IndustrialLaborCost {
		t.Errorf("labor stance change treasury = %v, want %v", c.Treasury, treasuryBefore-IndustrialLaborCost)
	}
	if c.LaughPoints != laughBefore-IndustrialLaborLaugh+5 {
		t.Errorf("labor stance change laugh = %v, want %v", c.LaughPoints, laughBefore-IndustrialLaborLaugh+5)
	}
	if workers0 >= 0 && estateLoyalty(e, c, "workers") != workers0-3 {
		t.Errorf("workers after sweatshop = %v, want %v (partnership shift must be reverted)", estateLoyalty(e, c, "workers"), workers0-3)
	}
	if caps0 >= 0 && estateLoyalty(e, c, "capitalists") != caps0 {
		t.Errorf("capitalists after sweatshop = %v, want %v (partnership shift must be reverted)", estateLoyalty(e, c, "capitalists"), caps0)
	}
	afterSweatshop := e.CountryModifiers(c)
	if math.Abs((afterSweatshop.Production["tools"]-base.Production["tools"])-0.05) > 1e-9 || math.Abs(afterSweatshop.ResearchMult-base.ResearchMult) > 1e-9 {
		t.Errorf("sweatshop mods wrong: tools=%v research=%v", afterSweatshop.Production["tools"]-base.Production["tools"], afterSweatshop.ResearchMult-base.ResearchMult)
	}

	// Смена на «Рабочий контроль» при движении 40+: движение падает до 8, легитимность −4.
	c.LaborMovement = 40
	legitBefore := c.Ruler.Legitimacy
	pointsBefore := c.IndustrialPoints
	if err := e.ChooseIndustrialLaborStance(pid, "soviets"); err != nil {
		t.Fatalf("choose soviets: %v", err)
	}
	if c.LaborStance != "soviets" || c.LaborMovement != 8 {
		t.Errorf("soviets state wrong: stance=%q labor=%v", c.LaborStance, c.LaborMovement)
	}
	if c.Ruler.Legitimacy != clampRange(legitBefore-4, 1, LegitimacyMax) {
		t.Errorf("legitimacy after soviets = %d, want %d", c.Ruler.Legitimacy, clampRange(legitBefore-4, 1, LegitimacyMax))
	}
	if c.IndustrialPoints != pointsBefore+4+10 {
		t.Errorf("points after soviets = %d, want %d", c.IndustrialPoints, pointsBefore+14)
	}
	if workers0 >= 0 && estateLoyalty(e, c, "workers") != workers0+4 {
		t.Errorf("workers after soviets = %v, want %v", estateLoyalty(e, c, "workers"), workers0+4)
	}

	// Рост рабочего движения: партнёрство/контроль замедляют, потогонка ускоряет.
	for _, tc := range []struct {
		stance string
		growth float64
	}{
		{"", 0.015},
		{"partnership", 0.015 * 0.5},
		{"soviets", 0.015 * 0.5},
		{"sweatshop", 0.015 * 1.3},
	} {
		c.LaborMovement = 20
		c.LaborStance = tc.stance
		c.IndustrialPath = ""
		c.Laws = nil
		e.Time = 7 // не кратно 30 — стачки не будет
		e.processIndustrialAge(c)
		if math.Abs(c.LaborMovement-(20+tc.growth)) > 1e-9 {
			t.Errorf("labor growth for stance %q = %v, want %v", tc.stance, c.LaborMovement-20, tc.growth)
		}
	}

	// Стачка при 60+ без партнёрства/контроля каждые 30 дней.
	c.LaborStance = ""
	c.LaborMovement = 70
	c.Treasury = 1000
	c.LaughPoints = 50
	workersBefore := estateLoyalty(e, c, "workers")
	e.Time = 30
	e.processIndustrialAge(c)
	if math.Abs(c.Treasury-950) > 1e-6 {
		t.Errorf("strike treasury = %v, want 950", c.Treasury)
	}
	if workersBefore >= 0 && estateLoyalty(e, c, "workers") != workersBefore-2 {
		t.Errorf("strike workers = %v, want %v", estateLoyalty(e, c, "workers"), workersBefore-2)
	}
	if c.LaughPoints < 53 {
		t.Errorf("strike must add +3 laugh, got %v", c.LaughPoints)
	}
	// При партнёрстве стачки нет.
	c.LaborStance = "partnership"
	c.LaborMovement = 70
	c.Treasury = 1000
	c.LaughPoints = 50
	e.Time = 30
	e.processIndustrialAge(c)
	if math.Abs(c.Treasury-1000) > 1e-6 {
		t.Errorf("partnership must prevent strikes, treasury=%v", c.Treasury)
	}
}

func TestIndustrialProgressStagesAndAI(t *testing.T) {
	e, pid, c := newIndustrialEngine(t)
	industrialGrant(c)
	if err := e.ChooseIndustrialPath(pid, "railways"); err != nil {
		t.Fatalf("choose path: %v", err)
	}
	if err := e.ChooseIndustrialLaborStance(pid, "partnership"); err != nil {
		t.Fatalf("choose labor: %v", err)
	}
	c.IndustrialEnterprises = []string{"steel_mill", "rail_depot"}
	c.IndustrialRailways = 1
	c.Laws = append(c.Laws, "law_labor_code")
	e.TradeRoutes = append(e.TradeRoutes,
		&TradeRoute{ID: "r1", Owner: pid, From: pid, To: "other", Good: "wheat"},
		&TradeRoute{ID: "r2", Owner: pid, From: pid, To: "other", Good: "iron"},
		&TradeRoute{ID: "r3", Owner: pid, From: "other", To: pid, Good: "coal"},
		&TradeRoute{ID: "r4", Owner: pid, From: "other", To: pid, Good: "tools"},
		&TradeRoute{ID: "r5", Owner: pid, From: "other", To: pid, Good: "tea"},
	)
	// 5 (путь) + 5 (стойкость) + 16 (2 предприятия) + 3 (дорога) + 16 (4 торговых пути) + 4 (закон) = 49.
	// Выбор пути и стойкости уже начислил 8 очков в IndustrialPoints — обнуляем для чистой проверки формулы.
	c.IndustrialPoints = 0
	if got := e.IndustrialProgress(c); got != 49 {
		t.Errorf("industrial progress = %d, want 49", got)
	}
	// Старые технологии Индустриальной эры (b_*_14/15, «Сталеварение») не дают
	// очков слоя, а новая «Конвейер» — даёт +5.
	c.Techs = append(c.Techs, "b_farming_14", "steel")
	if got := e.IndustrialProgress(c); got != 49 {
		t.Errorf("old industrial techs must not add layer points: progress = %d, want 49", got)
	}
	c.Techs = append(c.Techs, "assembly_line")
	if got := e.IndustrialProgress(c); got != 54 {
		t.Errorf("layer tech must add +5: progress = %d, want 54", got)
	}
	c.Techs = nil
	if got := IndustrialNextThreshold(c); got != 30 {
		t.Errorf("next threshold at stage 0 = %d, want 30", got)
	}
	// EnsureIndustrialAge не перескакивает стадии молча — только ежедневный
	// тик или явное действие повышают их с наградой и записью в летопись.
	c.IndustrialPoints = 400
	chronicleBefore := len(e.Chronicle)
	e.EnsureIndustrialAge(c)
	if c.IndustrialStage != 0 {
		t.Fatalf("EnsureIndustrialAge must not skip stages silently: stage=%d", c.IndustrialStage)
	}
	if len(e.Chronicle) != chronicleBefore {
		t.Errorf("EnsureIndustrialAge must not add chronicle entries: %d -> %d", chronicleBefore, len(e.Chronicle))
	}
	// Стадия 1: «Фабричный век» и +1% к науке.
	base := e.CountryModifiers(c)
	legitBefore := c.Ruler.Legitimacy
	if err := e.AdvanceIndustrialStage(pid); err != nil {
		t.Fatalf("AdvanceIndustrialStage: %v", err)
	}
	if c.IndustrialStage != 1 || IndustrialStageTitle(c.IndustrialStage) != "Фабричный век" {
		t.Errorf("stage after advance = %d (%q), want 1", c.IndustrialStage, IndustrialStageTitle(c.IndustrialStage))
	}
	if c.Ruler.Legitimacy != clampRange(legitBefore+2, 1, LegitimacyMax) {
		t.Errorf("legitimacy after stage advance = %d, want %d", c.Ruler.Legitimacy, clampRange(legitBefore+2, 1, LegitimacyMax))
	}
	after1 := e.CountryModifiers(c)
	if math.Abs((after1.ResearchMult-base.ResearchMult)-0.01) > 1e-9 {
		t.Errorf("stage 1 research bonus = %v, want +0.01", after1.ResearchMult-base.ResearchMult)
	}
	if got := IndustrialNextThreshold(c); got != 75 {
		t.Errorf("next threshold at stage 1 = %d, want 75", got)
	}

	// Стадия 2: «Стальные дороги», +2% науки и +1% торговли.
	if err := e.AdvanceIndustrialStage(pid); err != nil {
		t.Fatalf("AdvanceIndustrialStage 2: %v", err)
	}
	if c.IndustrialStage != 2 || IndustrialStageTitle(c.IndustrialStage) != "Стальные дороги" {
		t.Errorf("stage 2 wrong: %d %q", c.IndustrialStage, IndustrialStageTitle(c.IndustrialStage))
	}
	after2 := e.CountryModifiers(c)
	if math.Abs((after2.ResearchMult-base.ResearchMult)-0.02) > 1e-9 || math.Abs((after2.TradeMult-base.TradeMult)-0.01) > 1e-9 {
		t.Errorf("stage 2 mods wrong: research=%v trade=%v", after2.ResearchMult-base.ResearchMult, after2.TradeMult-base.TradeMult)
	}

	// Стадия 3: «Всемирная мастерская», +3% науки, +3% торговли, +2% армии; дальше нельзя.
	if err := e.AdvanceIndustrialStage(pid); err != nil {
		t.Fatalf("AdvanceIndustrialStage 3: %v", err)
	}
	if c.IndustrialStage != 3 || IndustrialStageTitle(c.IndustrialStage) != "Всемирная мастерская" {
		t.Errorf("stage 3 wrong: %d %q", c.IndustrialStage, IndustrialStageTitle(c.IndustrialStage))
	}
	after3 := e.CountryModifiers(c)
	if math.Abs((after3.ResearchMult-base.ResearchMult)-0.03) > 1e-9 ||
		math.Abs((after3.TradeMult-base.TradeMult)-0.03) > 1e-9 ||
		math.Abs((after3.ArmyMult-base.ArmyMult)-0.02) > 1e-9 {
		t.Errorf("stage 3 mods wrong: research=%v trade=%v army=%v", after3.ResearchMult-base.ResearchMult, after3.TradeMult-base.TradeMult, after3.ArmyMult-base.ArmyMult)
	}
	if got := IndustrialNextThreshold(c); got != 0 {
		t.Errorf("next threshold at stage 3 = %d, want 0", got)
	}
	if err := e.AdvanceIndustrialStage(pid); err == nil {
		t.Error("advance beyond stage 3 must fail")
	}

	// Автоматический рост стадии в processIndustrialAge (по одной за тик) и достижения.
	c2 := e.Countries[aiCountryID(e, pid)]
	c2.Era = EraIndustrial
	e.EnsureIndustrialAge(c2)
	industrialGrant(c2)
	c2.IndustrialPath = ""
	c2.Era = EraEarlyModern
	e.EnsureIndustrialAge(c2)
	c2.Era = EraIndustrial
	c2.IndustrialPoints = 400
	c2.IndustrialEnterprises = nil
	for i := 0; i < 6; i++ {
		e.Time++
		e.processIndustrialAge(c2)
	}
	if c2.IndustrialStage != 3 {
		t.Errorf("auto stage growth reached %d, want 3", c2.IndustrialStage)
	}
	ach := map[string]AchievementDef{}
	for _, a := range AchievementsCatalog() {
		ach[a.ID] = a
	}
	if !ach["industrial_first"].Check(e, c2) || !ach["industrial_late"].Check(e, c2) {
		t.Error("stage achievements must unlock for stage 3 country")
	}

	// ИИ сам выбирает стойкость, строит предприятия и начинает железную дорогу.
	c3 := e.Countries[aiCountryID(e, c2.ID)]
	c3.Era = EraEarlyModern
	e.EnsureIndustrialAge(c3)
	c3.Era = EraIndustrial
	e.EnsureIndustrialAge(c3)
	industrialGrant(c3)
	c3.LaborMovement = 26
	for day := 1; day <= 60; day++ {
		e.Time = day
		e.processIndustrialAge(c3)
	}
	if c3.LaborStance == "" {
		t.Error("AI must choose a labor stance")
	}
	if len(c3.IndustrialEnterprises) == 0 {
		t.Error("AI must commission at least one enterprise in 60 days")
	}
	if c3.IndustrialRailways == 0 && c3.IndustrialRailway == nil {
		t.Error("AI must start at least one railway in 60 days")
	}
}

func TestIndustrialDeterminismAndGodMode(t *testing.T) {
	run := func() []byte {
		e, pid, c := newIndustrialEngine(t)
		industrialGrant(c)
		if err := e.ChooseIndustrialPath(pid, "state_industry"); err != nil {
			t.Fatalf("choose path: %v", err)
		}
		if err := e.CommissionEnterprise(pid, "steel_mill"); err != nil {
			t.Fatalf("commission: %v", err)
		}
		if err := e.StartIndustrialRailway(pid); err != nil {
			t.Fatalf("railway: %v", err)
		}
		if err := e.ChooseIndustrialLaborStance(pid, "partnership"); err != nil {
			t.Fatalf("labor: %v", err)
		}
		for day := 1; day <= 40; day++ {
			e.Time = day
			e.processIndustrialAge(c)
		}
		data, err := json.Marshal(c)
		if err != nil {
			t.Fatalf("marshal country: %v", err)
		}
		return data
	}
	a, b := run(), run()
	if string(a) != string(b) {
		t.Errorf("industrial layer must be deterministic:\n%s\n%s", a, b)
	}

	// В режиме бога слой Индустриальной эры тоже оживает, но без страны игрока.
	ge := newTestEngine(t)
	ge.EnableGodMode("great_goose")
	industrialCount := 0
	for _, id := range ge.CountryIDs() {
		cc := ge.Countries[id]
		if cc == nil || !cc.IndustrialReady {
			t.Fatalf("god mode country %s missing industrial layer", id)
		}
		cc.Era = EraIndustrial
		ge.EnsureIndustrialAge(cc)
		if cc.IndustrialPath != "" {
			industrialCount++
		}
	}
	if industrialCount == 0 {
		t.Error("god mode countries must receive AI industrial paths")
	}
}

func aiCountryID(e *Engine, exclude string) string {
	for _, id := range e.CountryIDs() {
		if id != exclude && id != e.PlayerCountry {
			return id
		}
	}
	return ""
}
