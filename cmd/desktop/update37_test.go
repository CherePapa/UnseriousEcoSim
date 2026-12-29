package main

import (
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate37PowerWindow (0.37): окно «Города и власть» отдаёт города с
// верностью, доступными действиями и «Смутным временем», а PowerCityAction
// проводит хлебные раздачи через Wails-биндинг.
func TestAppUpdate37PowerWindow(t *testing.T) {
	app, st, _ := quietPolishApp(t)
	pid := st.PlayerID
	if pid == "" {
		pid = st.Countries[0].ID
	}
	// Делаем столицу городом с низкой верностью и даём казну и пшеницу.
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[pid]
	tile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	if tile == nil {
		app.mu.Unlock()
		t.Fatal("capital tile missing")
	}
	tile.City = 1
	tile.Population = 5000
	tile.CityProsperity = 40
	tile.CityLoyaltyInit = true
	tile.CityLoyalty = 15
	tile.CityRebelStage = 0
	tile.CityRiotPressure = 0
	c.Treasury = 300
	if res := c.Resources["wheat"]; res != nil {
		res.Quantity = 100
	}
	e.EnsurePower(c)
	q, r := tile.Q, tile.R
	app.mu.Unlock()

	pv := app.GetPower()
	if !pv.Ready || len(pv.Cities) == 0 {
		t.Fatalf("power view must list cities: ready=%v cities=%d", pv.Ready, len(pv.Cities))
	}
	var capCity *CityPowerView
	for i := range pv.Cities {
		if pv.Cities[i].Q == q && pv.Cities[i].R == r {
			capCity = &pv.Cities[i]
			break
		}
	}
	if capCity == nil {
		t.Fatalf("capital city (%d; %d) not found in power view", q, r)
	}
	if capCity.LoyaltyTitle == "" || capCity.Loyalty <= 0 || capCity.LoyaltyTarget <= 0 {
		t.Errorf("city loyalty view incomplete: %+v", capCity)
	}
	if !capCity.CanDole {
		t.Fatalf("low-loyalty city should allow bread dole: %s", capCity.DoleReason)
	}
	if capCity.CanSiege {
		t.Errorf("peaceful city must not allow siege: %s", capCity.SiegeReason)
	}

	res := app.PowerCityAction("dole", q, r)
	if !res.OK {
		t.Fatalf("PowerCityAction(dole): %+v", res)
	}
	pv = app.GetPower()
	var after *CityPowerView
	for i := range pv.Cities {
		if pv.Cities[i].Q == q && pv.Cities[i].R == r {
			after = &pv.Cities[i]
			break
		}
	}
	if after == nil || after.Loyalty <= capCity.Loyalty {
		t.Errorf("loyalty after dole = %+v, want higher than %.1f", after, capCity.Loyalty)
	}
	if res := app.PowerCityAction("bogus", q, r); res.OK {
		t.Errorf("unknown city action must fail")
	}
	if res := app.PowerCityAction("dole", 999, 999); res.OK {
		t.Errorf("dole on missing tile must fail")
	}

	// BuildView показывает занятые площадки страны (0.37).
	app.SelectTile(q, r)
	bv := app.GetBuild(q, r)
	if bv.Sites <= 0 || bv.SitesUsed < 0 || bv.SitesUsed > bv.Sites {
		t.Errorf("build view sites = %d / %d, want 0 ≤ used ≤ sites", bv.SitesUsed, bv.Sites)
	}

	// Названия действий и законов 0.37 на месте.
	if got := simulation.CityActionTitle("dole"); got != "Хлебные раздачи" {
		t.Errorf("CityActionTitle(dole) = %q", got)
	}
	if got := simulation.CityLoyaltyTitle(10, 1); got != "Бунт" {
		t.Errorf("CityLoyaltyTitle(10, riot) = %q, want Бунт", got)
	}
}

// TestAppUpdate37BuildCenter (0.37): когда столица забита, окно построек
// показывает другие свои гексы со свободными местами, а обзор — площадки,
// свободные места и кнопку «Строить».
func TestAppUpdate37BuildCenter(t *testing.T) {
	app, st, _ := quietPolishApp(t)
	pid := st.PlayerID
	if pid == "" {
		pid = st.Countries[0].ID
	}
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[pid]
	capTile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	if capTile == nil {
		app.mu.Unlock()
		t.Fatal("capital tile missing")
	}
	capTile.City = 1
	capTile.Population = 4000
	capTile.CityProsperity = 50
	maxSlots := simulation.BuildingSlots(capTile, c.Era)
	capTile.Buildings = nil
	n := 0
	for _, b := range simulation.Buildings() {
		if b.Level != 1 {
			continue
		}
		capTile.Buildings = append(capTile.Buildings, b.ID)
		n++
		if n >= maxSlots {
			break
		}
	}
	app.mu.Unlock()

	app.SelectTile(capTile.Q, capTile.R)
	bv := app.GetBuild(capTile.Q, capTile.R)
	if bv.SlotsUsed < bv.SlotsMax {
		t.Fatalf("capital slots used = %d / %d, want full", bv.SlotsUsed, bv.SlotsMax)
	}
	if len(bv.OtherTiles) == 0 {
		t.Fatalf("other tiles with free slots must be listed when capital is full")
	}
	for _, tl := range bv.OtherTiles {
		if tl.FreeSlots <= 0 || (tl.Q == capTile.Q && tl.R == capTile.R) {
			t.Errorf("bad other tile link: %+v", tl)
		}
	}

	app.mu.Lock()
	ov := app.overviewLocked(c)
	app.mu.Unlock()
	if ov.BuildSites <= 0 || ov.BuildFreeSlots <= 0 || ov.BuildBestTitle == "" {
		t.Errorf("overview build center incomplete: sites=%d free=%d best=%q", ov.BuildSites, ov.BuildFreeSlots, ov.BuildBestTitle)
	}
}

// TestAppUpdate37AdvisorAndSummary (0.37): советник предупреждает о городе на
// грани бунта, сводка обзора показывает Смутное время/мятежи/мин. верность,
// а окно «Города и власть» ставит мятежный город первым.
func TestAppUpdate37AdvisorAndSummary(t *testing.T) {
	app, st, _ := quietPolishApp(t)
	pid := st.PlayerID
	if pid == "" {
		pid = st.Countries[0].ID
	}
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[pid]
	var land []*simulation.Tile
	for _, tl := range e.World.TilesByOwner(pid) {
		if tl != nil && tl.Terrain != simulation.TerrainSea {
			land = append(land, tl)
		}
	}
	if len(land) < 2 {
		app.mu.Unlock()
		t.Skip("need at least two land tiles")
	}
	for i, tl := range land[:2] {
		tl.City = 1
		tl.Population = 3000 + i*500
		tl.CityProsperity = 50
		tl.CityLoyaltyInit = true
		tl.CityLoyalty = 25
		if i == 1 {
			tl.CityLoyalty = 70
		}
		tl.CityRebelStage = 0
	}
	land[1].CityRebelStage = 1 // бунтующий город — должен быть первым в списке
	c.OverthrowDays = 90       // Смутное время — должно попасть в сводку обзора
	c.Techs = append(c.Techs, "fire", "bronze_working")
	c.Research = "stone_tools"
	c.StoneStage = 3
	c.Treasury = 30 // нет денег на стройку — совет «Стройка простаивает» не мешает
	app.advisorShownDay = map[string]int{}
	app.mu.Unlock()

	state := app.GetState()
	ids := advisorTipIDs(state.Advisor)
	if !ids["city_unrest"] {
		t.Errorf("advisor must warn about a city on the brink of riot, got %+v", state.Advisor)
	}
	ps := state.Power
	if ps.OverthrowDays != 90 {
		t.Errorf("power summary OverthrowDays = %d, want 90", ps.OverthrowDays)
	}
	if ps.CityRiots < 1 {
		t.Errorf("power summary CityRiots = %d, want >= 1", ps.CityRiots)
	}
	if ps.Cities < 2 || ps.CityLoyaltyMin != 25 {
		t.Errorf("power summary cities = %d minLoyalty = %.1f, want >=2 and 25", ps.Cities, ps.CityLoyaltyMin)
	}
	pv := app.GetPower()
	if len(pv.Cities) < 2 || pv.Cities[0].RebelStage < 1 {
		t.Errorf("PowerView must list the rebellious city first, got %+v", pv.Cities)
	}
	// Совет «на грани бунта» ведёт в окно «Города и власть» на вкладку городов.
	var found bool
	for _, tip := range state.Advisor {
		if tip.ID == "city_unrest" {
			found = true
			if tip.Window != "power" || tip.Payload["tab"] != "cities" {
				t.Errorf("city_unrest tip payload = %+v window=%q", tip.Payload, tip.Window)
			}
		}
	}
	if !found {
		t.Errorf("city_unrest tip missing after check")
	}
}
