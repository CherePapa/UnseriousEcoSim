package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate15BronzeFlow проверяет «Бронзу и клинопись» через Wails-бэкенд:
// окно «Бронза и клинопись», таблички, колесницы, смотр, караван,
// сохранение и загрузку.
func TestAppUpdate15BronzeFlow(t *testing.T) {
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

	// Переводим партию в Бронзовый век и готовим ресурсы.
	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	player.Era = simulation.EraBronze
	player.Techs = append(player.Techs, "fire", "stone_tools", "pottery", "bronze_working", "writing", "wheel")
	player.Treasury = 5000
	for _, good := range []string{"wheat", "wood", "tools", "wool", "pottery", "stone", "iron"} {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = 500
	}
	e.EnsureBronzeAge(player)
	app.mu.Unlock()

	st = app.GetState()
	if !st.Bronze.Ready || !st.Bronze.InBronzeAge || st.Bronze.StageTitle == "" || st.Bronze.ScribeName == "" {
		t.Fatalf("state bronze summary missing: %+v", st.Bronze)
	}
	view := app.GetBronzeAge()
	if !view.InBronzeAge || view.Scribe == nil || len(view.Tablets) != 8 || len(view.Targets) == 0 {
		t.Fatalf("bronze view wrong: inBronze=%v scribe=%+v tablets=%d targets=%d", view.InBronzeAge, view.Scribe, len(view.Tablets), len(view.Targets))
	}
	if !view.AntiquityBlocked || view.AntiquityReason == "" {
		t.Errorf("antiquity must be blocked at stage 0")
	}

	if res := app.BronzeAction("inscribe_tablet", "", "measures"); !res.OK {
		t.Fatalf("inscribe_tablet: %+v", res)
	}
	view = app.GetBronzeAge()
	if view.TabletsInscribed != 1 || !view.Tablets[0].Inscribed {
		t.Errorf("tablet not inscribed: %d %+v", view.TabletsInscribed, view.Tablets[0])
	}
	if res := app.BronzeAction("build_chariot", "", ""); !res.OK {
		t.Fatalf("build_chariot: %+v", res)
	}
	if res := app.BronzeAction("chariot_parade", "", ""); !res.OK {
		t.Fatalf("chariot_parade: %+v", res)
	}
	view = app.GetBronzeAge()
	if view.Chariots != 1 || view.Parades != 1 || view.ChariotCooldown <= 0 {
		t.Errorf("chariot/parade state wrong: %+v", view)
	}
	targetID := view.Targets[0].ID
	if res := app.BronzeAction("send_caravan", targetID, ""); !res.OK {
		t.Fatalf("send_caravan: %+v (target %s)", res, targetID)
	}
	view = app.GetBronzeAge()
	if view.ActiveCaravan == nil || view.ActiveCaravan.TargetID != targetID || view.ActiveCaravan.DaysLeft <= 0 {
		t.Errorf("active caravan not shown: %+v", view.ActiveCaravan)
	}
	if res := app.BronzeAction("no_such_action", "", ""); res.OK {
		t.Error("unknown bronze action must fail")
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
	e.Countries[pid].BronzeTablets = nil
	e.Countries[pid].BronzeChariots = 0
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetBronzeAge()
	if view.TabletsInscribed != 1 || view.Chariots != 1 || view.Parades != 1 || view.ActiveCaravan == nil {
		t.Errorf("bronze state not restored: tablets=%d chariots=%d parades=%d caravan=%+v",
			view.TabletsInscribed, view.Chariots, view.Parades, view.ActiveCaravan)
	}
	if st := app.GetState(); !st.Bronze.InBronzeAge || st.Bronze.Tablets != 1 {
		t.Errorf("state bronze summary not restored: %+v", st.Bronze)
	}
}
