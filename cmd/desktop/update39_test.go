package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func update39Game(t *testing.T) (*App, *simulation.Engine, *simulation.Country, string) {
	t.Helper()
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	pid := st.Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[pid]
	app.mu.Unlock()
	if e == nil || c == nil {
		t.Fatal("game state missing")
	}
	return app, e, c, pid
}

// TestAppUpdate39MarketForecastAndSupplyLayer: прогноз запаса «на сколько дней
// хватит» в рынке и слой снабжения в данных карты.
func TestAppUpdate39MarketForecastAndSupplyLayer(t *testing.T) {
	app, _, _, pid := update39Game(t)
	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	if player.Resources == nil {
		player.Resources = map[string]*simulation.Resource{}
	}
	player.Resources["cloth"] = &simulation.Resource{Name: "Ткань", Quantity: 12}
	player.StockDelta = map[string]float64{"cloth": -3}
	app.mu.Unlock()

	mv := app.GetMarket()
	var cloth *GoodCard
	for i := range mv.Goods {
		if mv.Goods[i].ID == "cloth" {
			cloth = &mv.Goods[i]
			break
		}
	}
	if cloth == nil {
		t.Fatal("cloth card missing in market")
	}
	if cloth.StockTrend != "fall" || math.Abs(cloth.DaysLeft-4) > 0.11 {
		t.Errorf("cloth forecast = trend %q days %v, want fall and 4", cloth.StockTrend, cloth.DaysLeft)
	}

	w := app.GetWorld()
	capFound := false
	for _, tl := range w.Tiles {
		if tl.Owner == pid && tl.Capital {
			capFound = true
			if !tl.SupplyOK || tl.SupplyReach <= 0 || tl.SupplyDist != 0 {
				t.Errorf("capital supply = ok:%v dist:%d reach:%d, want ok, 0, >0", tl.SupplyOK, tl.SupplyDist, tl.SupplyReach)
			}
		}
		if tl.Terrain == "sea" && (tl.SupplyOK || tl.SupplyReach != 0) {
			t.Errorf("sea tile must not be in supply layer: %+v", tl)
		}
	}
	if !capFound {
		t.Fatal("player capital tile not found in world")
	}
}

// TestAppUpdate39DecisionHints: «цена решения» перед наймом полка и хлебными
// раздачами — сколько ткани/зерна останется и на сколько дней хватит полкам.
func TestAppUpdate39DecisionHints(t *testing.T) {
	app, e, _, pid := update39Game(t)
	app.mu.Lock()
	player := e.Countries[pid]
	player.Era = simulation.EraBronze
	player.Treasury = 500
	if player.Resources == nil {
		player.Resources = map[string]*simulation.Resource{}
	}
	for good, qty := range map[string]float64{"cloth": 50, "wheat": 100, "tools": 100, "iron": 100} {
		player.Resources[good] = &simulation.Resource{Name: good, Quantity: qty}
	}
	if len(e.CountryArmies(pid)) == 0 {
		e.CreateStartingArmies()
	}
	capTile := e.CapitalTile(player)
	if capTile == nil {
		app.mu.Unlock()
		t.Fatal("capital tile missing")
	}
	capTile.City = 1
	capTile.CityLoyaltyInit = true
	capTile.CityLoyalty = 12
	app.mu.Unlock()

	dip := app.GetDiplomacy()
	offer := dip.Army.Offer
	if offer.Cloth <= 0 {
		t.Fatalf("recruit offer cloth = %v, want > 0", offer.Cloth)
	}
	if math.Abs(offer.ClothNow-50) > 0.11 {
		t.Errorf("cloth now = %v, want 50", offer.ClothNow)
	}
	if math.Abs(offer.ClothAfter-(50-offer.Cloth)) > 0.11 {
		t.Errorf("cloth after = %v, want %v", offer.ClothAfter, 50-offer.Cloth)
	}
	if offer.ClothDaysAfter <= 0 || offer.ClothDaysNow < offer.ClothDaysAfter {
		t.Errorf("cloth days now/after = %v/%v, want after > 0 and now >= after", offer.ClothDaysNow, offer.ClothDaysAfter)
	}

	pv := app.GetPower()
	if len(pv.Cities) == 0 {
		t.Fatal("power cities missing")
	}
	city := pv.Cities[0]
	if math.Abs(city.DoleWheatAfter-85) > 0.11 {
		t.Errorf("dole wheat after = %v, want 85", city.DoleWheatAfter)
	}
	if city.DoleWheatDaysAfter <= 0 || city.DoleWheatDaysNow <= city.DoleWheatDaysAfter {
		t.Errorf("dole wheat days now/after = %v/%v, want after > 0 and now > after", city.DoleWheatDaysNow, city.DoleWheatDaysAfter)
	}
}

// TestAppUpdate39AdvisorTopAndDeadlines: советник сортирует угрозы по важности
// и сроку, а совет о тающем товаре показывает дедлайн.
func TestAppUpdate39AdvisorTopAndDeadlines(t *testing.T) {
	tips := []AdvisorTipView{
		{ID: "info", Severity: "info"},
		{ID: "warn5", Severity: "warn", DeadlineDays: 5},
		{ID: "danger0", Severity: "danger"},
		{ID: "danger2", Severity: "danger", DeadlineDays: 2},
		{ID: "warn0", Severity: "warn"},
	}
	sortAdvisorTips(tips)
	want := []string{"danger2", "danger0", "warn5", "warn0", "info"}
	for i, id := range want {
		if tips[i].ID != id {
			t.Fatalf("sorted tips[%d] = %q, want %q (all: %+v)", i, tips[i].ID, id, tips)
		}
	}

	app, e, _, pid := update39Game(t)
	app.mu.Lock()
	player := e.Countries[pid]
	if len(e.CountryArmies(pid)) == 0 {
		e.CreateStartingArmies()
	}
	if player.Resources == nil {
		player.Resources = map[string]*simulation.Resource{}
	}
	player.Resources["cloth"] = &simulation.Resource{Name: "Ткань", Quantity: 3}
	player.StockDelta = map[string]float64{"cloth": -1}
	player.ArmyUnsupplied = 1
	app.mu.Unlock()

	st := app.GetState()
	if len(st.Advisor) == 0 {
		t.Fatal("advisor tips missing")
	}
	rank := func(sev string) int {
		switch sev {
		case "danger":
			return 0
		case "warn":
			return 1
		default:
			return 2
		}
	}
	for i := 1; i < len(st.Advisor); i++ {
		if rank(st.Advisor[i-1].Severity) > rank(st.Advisor[i].Severity) {
			t.Errorf("advisor not sorted by severity: %q before %q", st.Advisor[i-1].Severity, st.Advisor[i].Severity)
		}
	}
	foundSupply, foundGoods := false, false
	for _, tip := range st.Advisor {
		if tip.ID == "army_supply" {
			foundSupply = true
			if tip.DeadlineDays != simulation.ArmyUnsuppliedDesertAfter-1 {
				t.Errorf("army_supply deadline = %d, want %d", tip.DeadlineDays, simulation.ArmyUnsuppliedDesertAfter-1)
			}
		}
		if tip.ID == "goods_low" {
			foundGoods = true
			if tip.DeadlineDays != 3 || tip.Window != "market" {
				t.Errorf("goods_low tip = %+v, want deadline 3 and market window", tip)
			}
		}
	}
	if !foundSupply || !foundGoods {
		t.Errorf("advisor tips missing: supply=%v goods=%v (tips: %+v)", foundSupply, foundGoods, st.Advisor)
	}
}

// TestAppUpdate39ResearchQueueAndAlmanacSearch: очередь исследований через
// Wails-команды и единый поиск Альманаха.
func TestAppUpdate39ResearchQueueAndAlmanacSearch(t *testing.T) {
	app, _, _, _ := update39Game(t)
	if res := app.SetResearch("fire"); !res.OK {
		t.Fatalf("SetResearch: %+v", res)
	}
	if res := app.QueueResearch("pottery"); !res.OK {
		t.Fatalf("QueueResearch: %+v", res)
	}
	if res := app.QueueResearch("pottery"); res.OK {
		t.Error("duplicate QueueResearch must fail")
	}
	sv := app.GetScience()
	if len(sv.Queue) != 1 || sv.Queue[0] != "pottery" {
		t.Errorf("science queue = %v, want [pottery]", sv.Queue)
	}
	var queuedNode *TechNode
	for i := range sv.Anchors {
		if sv.Anchors[i].ID == "pottery" {
			queuedNode = &sv.Anchors[i]
		}
	}
	for i := range sv.Branches {
		for j := range sv.Branches[i].Stages {
			if sv.Branches[i].Stages[j].ID == "pottery" {
				queuedNode = &sv.Branches[i].Stages[j]
			}
		}
	}
	if queuedNode == nil || !queuedNode.Queued {
		t.Errorf("pottery node must be marked queued: %+v", queuedNode)
	}
	st := app.GetState()
	if st.Research.QueueLen != 1 || st.Research.NextName == "" {
		t.Errorf("state research queue = len %d next %q, want 1 and name", st.Research.QueueLen, st.Research.NextName)
	}
	if res := app.UnqueueResearch("pottery"); !res.OK {
		t.Fatalf("UnqueueResearch: %+v", res)
	}
	if got := app.GetScience().Queue; len(got) != 0 {
		t.Errorf("science queue after unqueue = %v, want empty", got)
	}

	alm := app.GetAlmanac()
	if len(alm.SearchIndex) < 500 {
		t.Errorf("almanac search index = %d items, want >= 500", len(alm.SearchIndex))
	}
	kinds := map[string]bool{}
	foundFire := false
	for _, it := range alm.SearchIndex {
		kinds[it.Kind] = true
		if it.Kind == "tech" && it.ID == "fire" && it.Title != "" {
			foundFire = true
		}
	}
	for _, k := range []string{"tech", "building", "law", "wonder", "invention"} {
		if !kinds[k] {
			t.Errorf("almanac search index missing kind %q", k)
		}
	}
	if !foundFire {
		t.Error("almanac search index missing technology fire")
	}
}

// TestAppUpdate39AutoPause: авто-пауза срабатывает на новую угрозу один раз,
// не повторяется, пока угроза держится, и снова срабатывает после её снятия.
func TestAppUpdate39AutoPause(t *testing.T) {
	app, e, _, pid := update39Game(t)
	app.mu.Lock()
	player := e.Countries[pid]
	if len(e.CountryArmies(pid)) == 0 {
		e.CreateStartingArmies()
	}
	app.seedAutoPauseLocked()
	if reason := app.detectAutoPauseLocked(); reason != "" {
		t.Fatalf("fresh game auto-pause reason = %q, want empty", reason)
	}
	player.ArmyUnsupplied = 1
	reason := app.detectAutoPauseLocked()
	if !strings.Contains(reason, "снабжения") {
		t.Errorf("auto-pause reason = %q, want mention of снабжение", reason)
	}
	if again := app.detectAutoPauseLocked(); again != "" {
		t.Errorf("same threat must not pause again, got %q", again)
	}
	player.ArmyUnsupplied = 0
	_ = app.detectAutoPauseLocked()
	player.ArmyUnsupplied = 1
	if again := app.detectAutoPauseLocked(); again == "" {
		t.Error("threat after recovery must pause again")
	}
	player.ArmyUnsupplied = 0
	app.mu.Unlock()

	if !app.GetState().Settings.AutoPause {
		t.Error("autoPause must be enabled by default")
	}
	if res := app.SetAutoPause(false); !res.OK {
		t.Fatalf("SetAutoPause(false): %+v", res)
	}
	if app.GetState().Settings.AutoPause {
		t.Error("autoPause must be disabled after SetAutoPause(false)")
	}
	raw, err := os.ReadFile(app.settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !strings.Contains(string(raw), `"autoPause": false`) {
		t.Errorf("settings.json missing autoPause=false: %s", string(raw))
	}
	// Старый settings.json без поля autoPause включает авто-паузу по умолчанию.
	reloaded := NewApp(t.TempDir(), 42, "")
	reloaded.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(reloaded.settingsPath, []byte(`{"autosaveDays":120,"showTips":true,"autoResearch":true}`), 0o644); err != nil {
		t.Fatalf("write settings: %v", err)
	}
	reloaded.loadSettings()
	if !reloaded.autoPause {
		t.Error("old settings without autoPause must default to enabled")
	}
}
