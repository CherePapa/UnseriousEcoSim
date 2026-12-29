package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate13DynastyFlow проверяет «Корону и кровь» через Wails-бэкенд:
// старт партии с династиями, окно «Династия», действия двора, унию,
// войну за наследство, сохранение и загрузку.
func TestAppUpdate13DynastyFlow(t *testing.T) {
	saveDir := t.TempDir()
	app := NewApp(saveDir, 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	if st.Screen != "select" || len(st.Countries) == 0 {
		t.Fatalf("select screen wrong: %s countries=%d", st.Screen, len(st.Countries))
	}
	pid := st.Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "game" || st.Dynasty.Dynasty == "" || st.Dynasty.Legitimacy < 1 {
		t.Fatalf("state dynasty summary missing: %+v", st.Dynasty)
	}
	dv := app.GetDynasty()
	if len(dv.Heirs) == 0 || len(dv.Upbringings) != 5 || dv.RulerName == "" {
		t.Fatalf("dynasty view wrong: heirs=%d up=%d ruler=%q", len(dv.Heirs), len(dv.Upbringings), dv.RulerName)
	}
	if dv.AdultAge != simulation.HeirAdultAge || dv.PlotTrigger != simulation.PlotTrigger {
		t.Errorf("dynasty view constants wrong: %+v", dv)
	}

	// Готовим ресурсы и наследника.
	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	player.Treasury = 3000
	player.Ruler.Legitimacy = 50
	heirID := player.Heirs[0].ID
	app.mu.Unlock()

	if res := app.DynastyAction("educate", heirID, "sage"); !res.OK {
		t.Fatalf("educate: %+v", res)
	}
	if res := app.DynastyAction("designate", heirID, ""); !res.OK {
		t.Fatalf("designate: %+v", res)
	}
	if res := app.DynastyAction("marry_noble", heirID, ""); !res.OK {
		t.Fatalf("marry_noble: %+v", res)
	}
	legBefore := 0
	app.mu.Lock()
	legBefore = player.Ruler.LegitimacyValue()
	app.mu.Unlock()
	if res := app.DynastyAction("coronation", "", ""); !res.OK {
		t.Fatalf("coronation: %+v", res)
	}
	dv = app.GetDynasty()
	if dv.Heirs[0].Upbringing != "sage" || !dv.Heirs[0].Married || dv.Heirs[0].QuirkTitle == "" {
		t.Errorf("heir changes not reflected in view: %+v", dv.Heirs[0])
	}
	if dv.Legitimacy != legBefore+simulation.CoronationLegitimacyGain {
		t.Errorf("legitimacy after coronation = %d, want %d", dv.Legitimacy, legBefore+simulation.CoronationLegitimacyGain)
	}
	if dv.CanCoronation || dv.CoronationCooldown == 0 {
		t.Errorf("coronation cooldown not reflected: %+v", dv)
	}
	if res := app.DynastyAction("no_such_action", "", ""); res.OK {
		t.Error("unknown dynasty action must fail")
	}
	if res := app.DynastyAction("expose", "nope", ""); res.OK {
		t.Error("unknown pretender must fail")
	}

	// Личная уния с другой державой и мирное присоединение.
	ids := e.CountryIDs()
	otherID := ""
	for _, id := range ids {
		if id != pid {
			otherID = id
			break
		}
	}
	app.mu.Lock()
	other := e.Countries[otherID]
	app.mu.Unlock()
	if otherID == "" || other == nil {
		t.Fatal("no second country for union test")
	}
	app.mu.Lock()
	player = e.Countries[pid]
	other = e.Countries[otherID]
	player.Treasury = 3000
	player.DynastyPrestige = 80
	other.DynastyPrestige = 50
	e.ChangeRelations(pid, otherID, 100)
	if !containsStr(player.RoyalTies, otherID) {
		player.RoyalTies = append(player.RoyalTies, otherID)
	}
	if !containsStr(other.RoyalTies, pid) {
		other.RoyalTies = append(other.RoyalTies, pid)
	}
	for _, h := range player.Heirs {
		h.Age = 20
	}
	for _, h := range other.Heirs {
		h.Age = 20
	}
	app.mu.Unlock()
	if res := app.DynastyAction("offer_union", otherID, ""); !res.OK {
		t.Fatalf("offer_union: %+v (diplomacy row: %+v)", res, app.GetDiplomacy().Countries[0])
	}
	dv = app.GetDynasty()
	if len(dv.Unions) != 1 || !dv.Unions[0].IsSenior || dv.Unions[0].OtherID != otherID {
		t.Fatalf("union not shown in dynasty view: %+v", dv.Unions)
	}
	diplo := app.GetDiplomacy()
	foundRow := false
	for _, row := range diplo.Countries {
		if row.ID != otherID {
			continue
		}
		foundRow = true
		if !row.InUnion || !row.UnionSenior {
			t.Errorf("diplomacy row must show union: %+v", row)
		}
	}
	if !foundRow {
		t.Error("union partner row missing in diplomacy view")
	}
	// Сохранение и загрузка сохраняют династию и унию.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	app.mu.Lock()
	e.Countries[pid].Ruler.Legitimacy = 11
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	dv = app.GetDynasty()
	if dv.Legitimacy != legBefore+simulation.CoronationLegitimacyGain || len(dv.Unions) != 1 || len(dv.Heirs) == 0 {
		t.Errorf("dynasty state not restored after load: legitimacy=%d unions=%d heirs=%d", dv.Legitimacy, len(dv.Unions), len(dv.Heirs))
	}
	// Интеграция унии и присоединение через действие.
	app.mu.Lock()
	app.game.Engine.Unions[0].Integration = simulation.UnionIntegrationDays
	app.mu.Unlock()
	if res := app.DynastyAction("annex_union", otherID, ""); !res.OK {
		t.Fatalf("annex_union: %+v", res)
	}
	app.mu.Lock()
	_, stillThere := app.game.Engine.Countries[otherID]
	app.mu.Unlock()
	if stillThere {
		t.Error("junior country must be annexed")
	}
	if len(app.GetDynasty().Unions) != 0 {
		t.Error("union must be removed after annexation")
	}

	// Война за наследство через действие игрока.
	var dID string
	app.mu.Lock()
	ids = app.game.Engine.CountryIDs()
	for _, id := range ids {
		if id != pid {
			dID = id
			break
		}
	}
	pl, dd := app.game.Engine.Countries[pid], app.game.Engine.Countries[dID]
	pl.Treasury = 2000
	for _, h := range pl.Heirs {
		h.Age = 20
	}
	if !containsStr(pl.RoyalTies, dID) {
		pl.RoyalTies = append(pl.RoyalTies, dID)
	}
	if !containsStr(dd.RoyalTies, pid) {
		dd.RoyalTies = append(dd.RoyalTies, pid)
	}
	for _, h := range dd.Heirs {
		h.Age = 10
		h.AgeDays = 0
	}
	dd.Regency = &simulation.RegencyState{RegentName: "Тестовый Регент", DaysLeft: 30, Loyalty: 70, UsurpRisk: 10}
	dd.Ruler.Legitimacy = 50
	app.mu.Unlock()
	if res := app.DynastyAction("press_claim", dID, ""); !res.OK {
		t.Fatalf("press_claim: %+v", res)
	}
	dv = app.GetDynasty()
	if len(dv.Claims) != 1 || dv.Claims[0].Direction != "our" || dv.Claims[0].OtherID != dID {
		t.Errorf("throne claim not shown in dynasty view: %+v", dv.Claims)
	}
}
