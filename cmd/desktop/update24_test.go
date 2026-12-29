package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate24MedievalFlow проверяет «Крест, замок и чуму» через Wails-бэкенд.
func TestAppUpdate24MedievalFlow(t *testing.T) {
	saveDir := t.TempDir()
	app := NewApp(saveDir, 42, "")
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
	player := e.Countries[pid]
	player.Era = simulation.EraMedieval
	player.Techs = append(player.Techs,
		"fire", "stone_tools", "pottery", "bronze_working", "writing", "ancient_civilization",
		"bloomery", "wheel", "rhetoric", "feudal_order")
	player.Treasury = 5000
	player.LaughPoints = 200
	for _, good := range []string{"wheat", "wood", "tools", "wool", "pottery", "stone", "iron", "paper"} {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = 800
	}
	e.EnsureMedievalAges()
	e.EnsureMedievalAge(player)
	app.mu.Unlock()

	st = app.GetState()
	if !st.Medieval.Ready || !st.Medieval.InMedieval || st.Medieval.StageTitle == "" {
		t.Fatalf("state medieval summary missing: %+v", st.Medieval)
	}
	view := app.GetMedievalAge()
	if !view.InMedieval || len(view.Paths) != 4 || len(view.Keeps) != 8 || len(view.Targets) == 0 {
		t.Fatalf("medieval view wrong: paths=%d keeps=%d targets=%d", len(view.Paths), len(view.Keeps), len(view.Targets))
	}
	if !view.EarlyModernBlocked || view.EarlyModernReason == "" {
		t.Errorf("early modern must be blocked at stage 0")
	}
	if view.CanQuarantine {
		t.Error("quarantine must be unavailable without plague")
	}

	if res := app.MedievalAction("choose_path", "", "guilds"); !res.OK {
		t.Fatalf("choose_path: %+v", res)
	}
	view = app.GetMedievalAge()
	if view.PathID != "guilds" || view.PathTitle != "Гильдейский союз" {
		t.Errorf("path not reflected: %q %q", view.PathID, view.PathTitle)
	}
	if res := app.MedievalAction("commission_keep", "", "goose_castle"); !res.OK {
		t.Fatalf("commission_keep: %+v", res)
	}
	view = app.GetMedievalAge()
	if view.KeepsBuilt != 1 {
		t.Errorf("keeps built = %d, want 1", view.KeepsBuilt)
	}
	if !view.CanTournament {
		t.Fatalf("tournament must be available in test setup: %s", view.TournamentReason)
	}
	if res := app.MedievalAction("hold_tournament", "", ""); !res.OK {
		t.Fatalf("hold_tournament: %+v", res)
	}
	view = app.GetMedievalAge()
	if view.Tournaments != 1 || view.TournamentCd <= 0 {
		t.Errorf("tournament state wrong: tournaments=%d cd=%d", view.Tournaments, view.TournamentCd)
	}
	targetID := view.Targets[0].ID
	if res := app.MedievalAction("start_fair", targetID, ""); !res.OK {
		t.Fatalf("start_fair: %+v (target %s)", res, targetID)
	}
	view = app.GetMedievalAge()
	if view.ActiveFair == nil || view.ActiveFair.TargetID != targetID || view.ActiveFair.DaysLeft <= 0 {
		t.Errorf("active fair not shown: %+v", view.ActiveFair)
	}
	if res := app.MedievalAction("quarantine", "", ""); res.OK {
		t.Error("quarantine before plague must fail")
	}
	if res := app.MedievalAction("no_such_action", "", ""); res.OK {
		t.Error("unknown medieval action must fail")
	}

	// Чума и карантин через действие окна: доводим страну до позднего Средневековья.
	app.mu.Lock()
	player.MedievalStage = 2
	player.MedievalPoints = 400
	app.game.Tick()
	app.mu.Unlock()
	view = app.GetMedievalAge()
	if !view.PlagueActive || view.Stage != 3 || view.StageTitle != "Позднее Средневековье" {
		t.Fatalf("plague must start at late medieval: active=%v stage=%d %q", view.PlagueActive, view.Stage, view.StageTitle)
	}
	if !view.CanQuarantine {
		t.Fatalf("quarantine must be available during plague: %s", view.QuarantineReason)
	}
	if res := app.MedievalAction("quarantine", "", ""); !res.OK {
		t.Fatalf("quarantine: %+v", res)
	}
	view = app.GetMedievalAge()
	if !view.PlagueQuarantined || view.PlagueQuarantine <= 0 {
		t.Errorf("quarantine not applied: %+v", view.PlagueQuarantine)
	}
	if st := app.GetState(); !st.Medieval.PlagueActive || !st.Medieval.PlagueQuarantined {
		t.Errorf("state plague summary wrong: %+v", st.Medieval)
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
	e.Countries[pid].MedievalPath = ""
	e.Countries[pid].MedievalKeeps = nil
	e.Countries[pid].PlagueActive = false
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetMedievalAge()
	if view.PathID != "guilds" || view.KeepsBuilt != 1 || view.Tournaments != 1 || view.ActiveFair == nil || !view.PlagueActive || !view.PlagueQuarantined {
		t.Errorf("medieval state not restored: path=%q keeps=%d tournaments=%d fair=%+v plague=%v/%v",
			view.PathID, view.KeepsBuilt, view.Tournaments, view.ActiveFair, view.PlagueActive, view.PlagueQuarantined)
	}
	if st := app.GetState(); !st.Medieval.InMedieval || st.Medieval.PathID != "guilds" || st.Medieval.Keeps != 1 {
		t.Errorf("state medieval summary not restored: %+v", st.Medieval)
	}
}
