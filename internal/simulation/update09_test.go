package simulation

import (
	"math"
	"strings"
	"testing"
)

func estateLoyaltyForTest(c *Country, id string) float64 {
	for _, est := range c.Estates {
		if est != nil && est.ID == id {
			return est.Loyalty
		}
	}
	return -1
}

func TestCityIdentityProsperityAndNames(t *testing.T) {
	e := newTestEngine(t)
	actor := firstCountry(e)
	tile := e.World.TilesByOwner(actor.ID)[0]
	tile.City = 0
	tile.CityName = ""
	tile.CityProsperity = 0
	tile.CitySpecialty = ""
	tile.CityBuildings = nil
	tile.CityBuilding = ""
	tile.Population = 3000
	tile.Unrest = 0
	e.EnsureCityNames()
	if tile.CityName != "" {
		t.Errorf("non-city tile must not get a city name: %q", tile.CityName)
	}
	e.processCities(actor)
	if tile.City != 1 {
		t.Fatalf("city level = %d, want 1", tile.City)
	}
	if tile.CityName == "" {
		t.Fatal("grown city must get a name")
	}
	if tile.CityProsperity != CityProsperityDefault {
		t.Errorf("new city prosperity = %d, want %d", tile.CityProsperity, CityProsperityDefault)
	}
	name := CityNameFor(actor, tile)
	tile.CityName = ""
	if got := CityNameFor(actor, tile); got != name {
		t.Errorf("city name must be deterministic: %q != %q", got, name)
	}
	// Старые сейвы: город без имени и благоустройства получает их при загрузке.
	tile.CityName = ""
	tile.CityProsperity = 0
	e.EnsureCityNames()
	if tile.CityName != name || tile.CityProsperity != CityProsperityDefault {
		t.Errorf("EnsureCityNames did not restore old city: name=%q prosperity=%d", tile.CityName, tile.CityProsperity)
	}

	// Благоустройство в живой партии тянется к доступности радостей горожан.
	e.PlayerCountry = actor.ID
	tile.CityProsperity = 50
	for _, key := range []string{"fish", "tea", "beer", "clothes"} {
		addResource(actor, key, 1000)
	}
	tile.Unrest = 0
	e.processCities(actor)
	if tile.CityProsperity <= 50 {
		t.Errorf("prosperity must grow with goods available: %d", tile.CityProsperity)
	}
	for _, key := range []string{"fish", "tea", "beer", "clothes"} {
		if res := actor.Resources[key]; res != nil {
			res.Quantity = 0
		}
	}
	tile.Unrest = 100
	for i := 0; i < 60; i++ {
		e.processCities(actor)
	}
	if tile.CityProsperity != CityProsperityMin {
		t.Errorf("unhappy city prosperity = %d, want min %d", tile.CityProsperity, CityProsperityMin)
	}
}

func TestCitySpecialtiesAndModifiers(t *testing.T) {
	e := newTestEngine(t)
	actor := firstCountry(e)
	tiles := e.World.TilesByOwner(actor.ID)
	tile := tiles[0]
	e.PlayerCountry = "" // точные налоги без живой миграции благоустройства
	for _, tl := range e.World.Tiles {
		tl.City = 0
		tl.CitySpecialty = ""
		tl.CityBuildings = nil
		tl.CityBuilding = ""
		tl.Population = 500
	}
	tile.Owner = actor.ID
	tile.City = 1
	tile.Population = 3000
	tile.CityProsperity = CityProsperityDefault
	e.World.InvalidateIndex()

	if err := e.CanChooseCitySpecialty(actor.ID, tile.Q, tile.R, "unknown"); err == nil {
		t.Error("unknown specialty must fail")
	}
	tile.City = 0
	if err := e.CanChooseCitySpecialty(actor.ID, tile.Q, tile.R, CitySpecTrade); err == nil {
		t.Error("specialty requires a city")
	}
	tile.City = 1
	// Базовый налог без устава.
	actor.Treasury = 0
	e.processCities(actor)
	baseTax := actor.Treasury
	if err := e.ChooseCitySpecialty(actor.ID, tile.Q, tile.R, CitySpecTrade); err != nil {
		t.Fatalf("ChooseCitySpecialty: %v", err)
	}
	if tile.CitySpecialty != CitySpecTrade {
		t.Errorf("specialty = %q, want trade", tile.CitySpecialty)
	}
	if err := e.CanChooseCitySpecialty(actor.ID, tile.Q, tile.R, CitySpecCraft); err == nil {
		t.Error("second specialty choice must fail")
	}
	tile.CityProsperity = CityProsperityDefault
	actor.Treasury = 0
	e.processCities(actor)
	// ×1.25 к городскому налогу плюс +2% к торговле (1.25 * 1.27 / 1.25 = 1.27).
	if math.Abs(actor.Treasury/baseTax-1.27) > 1e-9 {
		t.Errorf("trade specialty tax ratio = %v, want 1.27 (base=%v got=%v)", actor.Treasury/baseTax, baseTax, actor.Treasury)
	}
	// Чужой город выбрать нельзя.
	if err := e.CanChooseCitySpecialty(secondID(e), tile.Q, tile.R, CitySpecCraft); err == nil || !strings.Contains(err.Error(), "не ваш") {
		t.Errorf("foreign city specialty must fail with owner reason, got %v", err)
	}
	// Здание дворянского собрания поднимает налог города на 10%.
	tile.CitySpecialty = ""
	tile.CityProsperity = CityProsperityDefault
	actor.Treasury = 0
	e.processCities(actor)
	baseTax = actor.Treasury
	tile.CityBuildings = []string{"noble_assembly"}
	actor.Treasury = 0
	e.processCities(actor)
	if math.Abs(actor.Treasury/baseTax-1.10) > 1e-9 {
		t.Errorf("noble assembly tax ratio = %v, want 1.10", actor.Treasury/baseTax)
	}
	tile.CityBuildings = nil

	// Модификаторы уставов.
	neutralModifiers(actor)
	for _, tl := range e.World.Tiles {
		tl.City = 0
		tl.CitySpecialty = ""
		tl.CityBuildings = nil
	}
	base := e.CountryModifiers(actor)
	tile.City = 1
	tile.CitySpecialty = CitySpecCraft
	mods := e.CountryModifiers(actor)
	if math.Abs(mods.Production["tools"]-base.Production["tools"]-0.03) > 1e-9 ||
		math.Abs(mods.Production["clothes"]-base.Production["clothes"]-0.03) > 1e-9 ||
		math.Abs(mods.Production["beer"]-base.Production["beer"]-0.03) > 1e-9 {
		t.Errorf("craft specialty modifiers wrong: base=%+v now=%+v", base.Production, mods.Production)
	}
	tile.CitySpecialty = CitySpecUniversity
	mods = e.CountryModifiers(actor)
	if math.Abs(mods.ResearchMult-base.ResearchMult-0.03) > 1e-9 {
		t.Errorf("university specialty research diff = %v, want 0.03", mods.ResearchMult-base.ResearchMult)
	}
	tile.CitySpecialty = CitySpecTrade
	mods = e.CountryModifiers(actor)
	if math.Abs(mods.TradeMult-base.TradeMult-0.02) > 1e-9 {
		t.Errorf("trade specialty trade diff = %v, want 0.02", mods.TradeMult-base.TradeMult)
	}
	// Ярмарочный город даёт смех.
	tile.CitySpecialty = CitySpecFair
	tile.Population = 3000
	actor.LaughPoints = 0
	e.processCities(actor)
	if actor.LaughPoints < 0.2-1e-9 {
		t.Errorf("fair city must give laugh: %v", actor.LaughPoints)
	}
	// Бонусы уставов ограничены тремя городами.
	neutralModifiers(actor)
	for _, tl := range e.World.Tiles {
		tl.City = 0
		tl.CitySpecialty = ""
		tl.CityBuildings = nil
	}
	base = e.CountryModifiers(actor)
	for i := 0; i < 4; i++ {
		tl := e.World.Tiles[i]
		tl.Owner = actor.ID
		tl.City = 1
		tl.CitySpecialty = CitySpecCraft
	}
	e.World.InvalidateIndex()
	mods = e.CountryModifiers(actor)
	if math.Abs(mods.Production["tools"]-base.Production["tools"]-0.09) > 1e-9 {
		t.Errorf("craft specialty cap failed: diff=%v, want 0.09", mods.Production["tools"]-base.Production["tools"])
	}
}

func TestCityEstateBuildingsLifecycle(t *testing.T) {
	e := newTestEngine(t)
	actorID := firstID(e)
	actor := e.Countries[actorID]
	e.PlayerCountry = actorID
	tile := e.World.TilesByOwner(actorID)[0]
	tile.City = 1
	tile.Population = 3000
	tile.CityProsperity = CityProsperityDefault
	tile.CityBuildings = nil
	tile.CityBuilding = ""
	tile.CitySpecialty = CitySpecTrade
	for _, tl := range e.World.Tiles {
		if tl != tile {
			tl.City = 0
			tl.Population = 500
			tl.CitySpecialty = ""
			tl.CityBuildings = nil
		}
	}
	e.World.InvalidateIndex()
	actor.Treasury = 5000
	for _, key := range []string{"wood", "stone", "tools", "paper", "wheat", "clothes", "fish", "tea", "beer"} {
		addResource(actor, key, 500)
	}
	if len(CityBuildingCatalog()) != 8 || len(CitySpecialtyCatalog()) != 4 {
		t.Fatalf("catalogs: buildings=%d specialties=%d, want 8/4", len(CityBuildingCatalog()), len(CitySpecialtyCatalog()))
	}
	// Ошибки доступа.
	if err := e.CanStartCityBuilding(secondID(e), tile.Q, tile.R, "noble_assembly"); err == nil || !strings.Contains(err.Error(), "своём") {
		t.Errorf("foreign city building must fail with owner reason, got %v", err)
	}
	if err := e.CanStartCityBuilding(actorID, tile.Q, tile.R, "unknown"); err == nil {
		t.Error("unknown city building must fail")
	}
	tile.City = 0
	if err := e.CanStartCityBuilding(actorID, tile.Q, tile.R, "noble_assembly"); err == nil {
		t.Error("city building without a city must fail")
	}
	tile.City = 1
	saveTreasury := actor.Treasury
	actor.Treasury = 10
	if err := e.CanStartCityBuilding(actorID, tile.Q, tile.R, "noble_assembly"); err == nil || !strings.Contains(err.Error(), "казны") {
		t.Errorf("poor treasury must fail with treasury reason, got %v", err)
	}
	actor.Treasury = saveTreasury

	baseMods := e.CountryModifiers(actor)
	baseTax := 0.0
	{
		e.PlayerCountry = ""
		tile.CitySpecialty = ""
		tile.CityProsperity = CityProsperityDefault
		actor.Treasury = 0
		e.processCities(actor)
		baseTax = actor.Treasury
		e.PlayerCountry = actorID
		tile.CitySpecialty = CitySpecTrade
		actor.Treasury = saveTreasury
	}
	for _, def := range CityBuildingCatalog() {
		loyaltyBefore := estateLoyaltyForTest(actor, def.Estate)
		treasuryBefore := actor.Treasury
		laughBefore := actor.LaughPoints
		if err := e.StartCityBuilding(actorID, tile.Q, tile.R, def.ID); err != nil {
			t.Fatalf("StartCityBuilding %s: %v", def.ID, err)
		}
		if math.Abs(actor.Treasury-(treasuryBefore-def.CostTreasury)) > 1e-6 {
			t.Errorf("%s cost treasury: got %.1f, want %.1f", def.ID, actor.Treasury, treasuryBefore-def.CostTreasury)
		}
		if tile.CityBuilding != def.ID || tile.CityBuildingDays != def.Days {
			t.Errorf("%s active state wrong: %q/%d", def.ID, tile.CityBuilding, tile.CityBuildingDays)
		}
		if err := e.CanStartCityBuilding(actorID, tile.Q, tile.R, "parish_school"); err == nil {
			t.Errorf("second simultaneous city building must fail while building %s", def.ID)
		}
		tile.CityBuildingDays = 1
		e.processCityBuildings(actor)
		if tile.CityBuilding != "" || !hasCityBuilding(tile, def.ID) {
			t.Errorf("%s did not complete: active=%q built=%v", def.ID, tile.CityBuilding, tile.CityBuildings)
		}
		if actor.LaughPoints < laughBefore+def.Laugh-1e-9 {
			t.Errorf("%s completion laugh: before=%v after=%v (+%v)", def.ID, laughBefore, actor.LaughPoints, def.Laugh)
		}
		if loyaltyBefore >= 0 {
			if after := estateLoyaltyForTest(actor, def.Estate); after <= loyaltyBefore {
				t.Errorf("%s must raise %s loyalty: %v -> %v", def.ID, def.Estate, loyaltyBefore, after)
			}
		}
		if err := e.CanStartCityBuilding(actorID, tile.Q, tile.R, def.ID); err == nil || !strings.Contains(err.Error(), "уже есть") {
			t.Errorf("duplicate %s in one city must fail with built reason, got %v", def.ID, err)
		}
	}
	// Постоянные бонусы от зданий сословий.
	mods := e.CountryModifiers(actor)
	if math.Abs(mods.ResearchMult-baseMods.ResearchMult-0.03) > 1e-9 {
		t.Errorf("parish school research diff = %v, want 0.03", mods.ResearchMult-baseMods.ResearchMult)
	}
	if math.Abs(mods.TradeMult-baseMods.TradeMult-0.06) > 1e-9 {
		t.Errorf("merchant guild + factory office trade diff = %v, want 0.06", mods.TradeMult-baseMods.TradeMult)
	}
	if math.Abs(mods.Production["wheat"]-baseMods.Production["wheat"]-0.05) > 1e-9 {
		t.Errorf("peasant market wheat diff = %v, want 0.05", mods.Production["wheat"]-baseMods.Production["wheat"])
	}
	if math.Abs(mods.Production["tools"]-baseMods.Production["tools"]-0.08) > 1e-9 {
		t.Errorf("craft sloboda + factory office tools diff = %v, want 0.08", mods.Production["tools"]-baseMods.Production["tools"])
	}
	// Налог с дворянским собранием и уставом.
	tile.CitySpecialty = ""
	tile.CityBuildings = []string{"noble_assembly"}
	e.PlayerCountry = ""
	tile.CityProsperity = CityProsperityDefault
	actor.Treasury = 0
	e.processCities(actor)
	if math.Abs(actor.Treasury/baseTax-1.10) > 1e-9 {
		t.Errorf("noble assembly tax ratio = %v, want 1.10", actor.Treasury/baseTax)
	}
	e.PlayerCountry = actorID
	tile.CityBuildings = []string{"noble_assembly", "parish_school", "merchant_guild", "peasant_market", "craft_sloboda", "factory_office"}
	// Достижения: градоначальник, все сословия в городе, город-сад.
	actor.Achievements = nil
	tile.City = 1
	e.processAchievements(actor)
	for _, ach := range []string{"city_lord", "all_estates_city"} {
		if !containsString(actor.Achievements, ach) {
			t.Errorf("achievement %q must unlock, got %v", ach, actor.Achievements)
		}
	}
	if containsString(actor.Achievements, "city_garden") {
		t.Error("city_garden must require city level 3")
	}
	tile.City = 3
	actor.Achievements = nil
	e.processAchievements(actor)
	if !containsString(actor.Achievements, "city_garden") {
		t.Errorf("city_garden must unlock at level 3 with three buildings, got %v", actor.Achievements)
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
	if len(dilemmaDefs) < 76 || len(Events) < 34 {
		t.Errorf("content counts: dilemmas=%d events=%d, want >=76/34", len(dilemmaDefs), len(Events))
	}
}

func TestAICitiesGatedByPlayer(t *testing.T) {
	e := newTestEngine(t)
	other := secondCountry(e)
	tile := e.World.TilesByOwner(other.ID)[0]
	tile.City = 1
	tile.CitySpecialty = ""
	tile.CityBuildings = nil
	tile.CityBuilding = ""
	e.PlayerCountry = ""
	e.aiCities(other)
	if tile.CitySpecialty != "" {
		t.Error("aiCities must stay passive without a live player game")
	}
	e.PlayerCountry = firstID(e)
	other.Treasury = 1000
	addResource(other, "wood", 100)
	addResource(other, "stone", 100)
	e.aiCities(other)
	if tile.CitySpecialty == "" {
		t.Error("AI must choose a city specialty in a live game")
	}
}
