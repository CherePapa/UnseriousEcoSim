package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate30IndustrialFlow проверяет «Пар и сталь» через Wails-бэкенд:
// окно, действия, сводку состояния, сохранение и загрузку.
func TestAppUpdate30IndustrialFlow(t *testing.T) {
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

	// До Индустриальной эры окно открывается, но действия недоступны.
	pre := app.GetIndustrialAge()
	if pre.InIndustrial || pre.Stage != 0 {
		t.Fatalf("new game must not be industrial yet: %+v", pre)
	}
	if len(pre.Paths) != 4 || len(pre.Enterprises) != 8 || len(pre.LaborStances) != 3 {
		t.Errorf("industrial catalog view wrong before era: paths=%d enterprises=%d stances=%d", len(pre.Paths), len(pre.Enterprises), len(pre.LaborStances))
	}
	for _, p := range pre.Paths {
		if p.CanChoose {
			t.Errorf("path %q must not be chooseable before industrial era", p.ID)
		}
	}
	if res := app.IndustrialAction("choose_path", "", "railways"); res.OK {
		t.Error("choose_path before industrial era must fail")
	}
	if res := app.IndustrialAction("no_such_action", "", ""); res.OK {
		t.Error("unknown industrial action must fail")
	}

	// Переносим страну в Индустриальную эру и выдаём ресурсы.
	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	player.Era = simulation.EraIndustrial
	player.Techs = append(player.Techs,
		"fire", "stone_tools", "pottery", "bronze_working", "writing", "ancient_civilization",
		"bloomery", "wheel", "rhetoric", "feudal_order", "printing_press", "steam_engine")
	player.Treasury = 5000
	player.LaughPoints = 200
	give := func(good string, qty float64) {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = qty
	}
	for _, good := range []string{"wheat", "wood", "tools", "stone", "iron", "coal", "steel", "glass", "paper", "cloth"} {
		give(good, 800)
	}
	e.EnsureIndustrialAges()
	e.EnsureIndustrialAge(player)
	app.mu.Unlock()

	st = app.GetState()
	if !st.Industrial.Ready || !st.Industrial.InIndustrial || st.Industrial.StageTitle == "" {
		t.Fatalf("state industrial summary missing: %+v", st.Industrial)
	}
	view := app.GetIndustrialAge()
	if !view.InIndustrial || view.StageTitle == "" || len(view.Paths) != 4 || len(view.Enterprises) != 8 || len(view.LaborStances) != 3 {
		t.Fatalf("industrial view wrong: in=%v stage=%q paths=%d enterprises=%d stances=%d", view.InIndustrial, view.StageTitle, len(view.Paths), len(view.Enterprises), len(view.LaborStances))
	}
	if !view.CanRailway || view.RailwaySuccess != 55 || view.RailwayDays != simulation.IndustrialRailwayDays {
		t.Errorf("railway defaults wrong: can=%v (%s) success=%d days=%d", view.CanRailway, view.RailwayReason, view.RailwaySuccess, view.RailwayDays)
	}
	hasPathChoice := false
	for _, p := range view.Paths {
		if p.ID == "railways" && p.CanChoose {
			hasPathChoice = true
		}
	}
	if !hasPathChoice {
		t.Errorf("railways path should be chooseable: %+v", view.Paths)
	}

	if res := app.IndustrialAction("choose_path", "", "railways"); !res.OK {
		t.Fatalf("choose_path: %+v", res)
	}
	view = app.GetIndustrialAge()
	if view.PathID != "railways" || view.PathTitle != "Железнодорожная империя" || view.RailwaySuccess != 70 {
		t.Errorf("path not reflected: id=%q title=%q success=%d", view.PathID, view.PathTitle, view.RailwaySuccess)
	}
	if res := app.IndustrialAction("commission_enterprise", "", "steel_mill"); !res.OK {
		t.Fatalf("commission_enterprise: %+v", res)
	}
	if res := app.IndustrialAction("commission_enterprise", "", "steel_mill"); res.OK {
		t.Error("same enterprise must not be built twice")
	}
	if res := app.IndustrialAction("choose_labor", "", "soviets"); res.OK {
		t.Error("soviets at zero labor movement must fail")
	}
	if res := app.IndustrialAction("choose_labor", "", "partnership"); !res.OK {
		t.Fatalf("choose_labor partnership: %+v", res)
	}
	if res := app.IndustrialAction("start_railway", "", ""); !res.OK {
		t.Fatalf("start_railway: %+v", res)
	}
	if res := app.IndustrialAction("start_railway", "", ""); res.OK {
		t.Error("second railway while one is active must fail")
	}
	view = app.GetIndustrialAge()
	if view.EnterprisesBuilt != 1 || view.LaborStanceID != "partnership" || view.LaborStanceTitle != "Социальное партнёрство" {
		t.Errorf("enterprise/labor state wrong: built=%d stance=%q (%q)", view.EnterprisesBuilt, view.LaborStanceID, view.LaborStanceTitle)
	}
	// Шанс успеха = 55 + 15 (путь «Железнодорожная империя») + 1 (построенное предприятие) = 71.
	if view.ActiveRailway == nil || view.ActiveRailway.DaysLeft != simulation.IndustrialRailwayDays || view.ActiveRailway.Success != 71 {
		t.Errorf("active railway not shown: %+v", view.ActiveRailway)
	}
	if view.RailwayCostText == "" || view.Enterprises[0].CostText == "" {
		t.Errorf("cost texts missing: railway=%q enterprise=%q", view.RailwayCostText, view.Enterprises[0].CostText)
	}
	st = app.GetState()
	if st.Industrial.PathID != "railways" || st.Industrial.Enterprises != 1 || st.Industrial.LaborStanceID != "partnership" || st.Industrial.RailwayDays <= 0 {
		t.Errorf("state industrial summary wrong: %+v", st.Industrial)
	}

	// Сохранение и загрузка.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	app.mu.Lock()
	player.IndustrialPath = ""
	player.IndustrialEnterprises = nil
	player.IndustrialRailway = nil
	player.LaborStance = ""
	player.LaborMovement = 0
	player.IndustrialPoints = 0
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetIndustrialAge()
	if view.PathID != "railways" || view.EnterprisesBuilt != 1 || view.ActiveRailway == nil || view.LaborStanceID != "partnership" {
		t.Errorf("industrial state not restored: path=%q built=%d railway=%+v stance=%q",
			view.PathID, view.EnterprisesBuilt, view.ActiveRailway, view.LaborStanceID)
	}
	if st := app.GetState(); !st.Industrial.InIndustrial || st.Industrial.PathID != "railways" || st.Industrial.Enterprises != 1 {
		t.Errorf("state industrial summary not restored: %+v", st.Industrial)
	}

	// Добровольное повышение стадии: +очки → ровно одна ступень за действие,
	// без молчаливых перескоков; каждое действие доступно, пока есть очки.
	app.mu.Lock()
	player = app.game.Engine.Countries[pid]
	player.IndustrialPoints += 400
	app.mu.Unlock()
	if res := app.IndustrialAction("advance_stage", "", ""); !res.OK {
		t.Fatalf("advance_stage 1: %+v", res)
	}
	view = app.GetIndustrialAge()
	if view.Stage != 1 || view.StageTitle != "Фабричный век" || view.NextThreshold != 75 || view.NextStageTitle != "Стальные дороги" {
		t.Errorf("stage 1 view wrong: stage=%d %q next=%q threshold=%d", view.Stage, view.StageTitle, view.NextStageTitle, view.NextThreshold)
	}
	if res := app.IndustrialAction("advance_stage", "", ""); !res.OK {
		t.Fatalf("advance_stage 2: %+v", res)
	}
	view = app.GetIndustrialAge()
	if view.Stage != 2 || view.StageTitle != "Стальные дороги" || view.NextThreshold != 120 || view.NextStageTitle != "Всемирная мастерская" {
		t.Errorf("stage 2 view wrong: stage=%d %q next=%q threshold=%d", view.Stage, view.StageTitle, view.NextStageTitle, view.NextThreshold)
	}
	if res := app.IndustrialAction("advance_stage", "", ""); !res.OK {
		t.Fatalf("advance_stage 3: %+v", res)
	}
	view = app.GetIndustrialAge()
	if view.Stage != 3 || view.StageTitle != "Всемирная мастерская" || view.NextStageTitle != "" || view.NextThreshold != 0 {
		t.Errorf("final stage view wrong: stage=%d %q next=%q threshold=%d", view.Stage, view.StageTitle, view.NextStageTitle, view.NextThreshold)
	}
	if res := app.IndustrialAction("advance_stage", "", ""); res.OK {
		t.Error("advance_stage beyond final stage must fail")
	}
}
