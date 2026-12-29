package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate16AntiquityFlow проверяет «Мрамор и форум» через Wails-бэкенд.
func TestAppUpdate16AntiquityFlow(t *testing.T) {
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
	player.Era = simulation.EraAntiquity
	player.Techs = append(player.Techs,
		"fire", "stone_tools", "pottery", "bronze_working", "writing", "ancient_civilization",
		"bloomery", "wheel", "rhetoric")
	player.Treasury = 5000
	for _, good := range []string{"wheat", "wood", "tools", "wool", "pottery", "stone", "iron", "paper"} {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = 500
	}
	e.EnsureAntiquityAge(player)
	app.mu.Unlock()

	st = app.GetState()
	if !st.Antiquity.Ready || !st.Antiquity.InAntiquity || st.Antiquity.StageTitle == "" {
		t.Fatalf("state antiquity summary missing: %+v", st.Antiquity)
	}
	view := app.GetAntiquityAge()
	if !view.InAntiquity || len(view.Schools) != 4 || len(view.Monuments) != 8 || len(view.Targets) == 0 {
		t.Fatalf("antiquity view wrong: schools=%d monuments=%d targets=%d", len(view.Schools), len(view.Monuments), len(view.Targets))
	}
	if !view.MedievalBlocked || view.MedievalReason == "" {
		t.Errorf("medieval must be blocked at stage 0")
	}

	if res := app.AntiquityAction("choose_school", "", "cynics"); !res.OK {
		t.Fatalf("choose_school: %+v", res)
	}
	view = app.GetAntiquityAge()
	if view.SchoolID != "cynics" || view.SchoolTitle != "Киники" {
		t.Errorf("school not reflected: %q %q", view.SchoolID, view.SchoolTitle)
	}
	if res := app.AntiquityAction("commission_monument", "", "goose_statue"); !res.OK {
		t.Fatalf("commission_monument: %+v", res)
	}
	if res := app.AntiquityAction("hold_triumph", "", ""); !res.OK {
		t.Fatalf("hold_triumph: %+v", res)
	}
	view = app.GetAntiquityAge()
	if view.MonumentsBuilt != 1 || view.Triumphs != 1 || view.TriumphCooldown <= 0 {
		t.Errorf("monument/triumph state wrong: built=%d triumphs=%d cd=%d", view.MonumentsBuilt, view.Triumphs, view.TriumphCooldown)
	}
	targetID := view.Targets[0].ID
	if res := app.AntiquityAction("send_embassy", targetID, ""); !res.OK {
		t.Fatalf("send_embassy: %+v (target %s)", res, targetID)
	}
	view = app.GetAntiquityAge()
	if view.ActiveEmbassy == nil || view.ActiveEmbassy.TargetID != targetID || view.ActiveEmbassy.DaysLeft <= 0 {
		t.Errorf("active embassy not shown: %+v", view.ActiveEmbassy)
	}
	if res := app.AntiquityAction("no_such_action", "", ""); res.OK {
		t.Error("unknown antiquity action must fail")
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
	e.Countries[pid].AntiquitySchool = ""
	e.Countries[pid].AntiquityMonuments = nil
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetAntiquityAge()
	if view.SchoolID != "cynics" || view.MonumentsBuilt != 1 || view.Triumphs != 1 || view.ActiveEmbassy == nil {
		t.Errorf("antiquity state not restored: school=%q monuments=%d triumphs=%d embassy=%+v",
			view.SchoolID, view.MonumentsBuilt, view.Triumphs, view.ActiveEmbassy)
	}
	if st := app.GetState(); !st.Antiquity.InAntiquity || st.Antiquity.SchoolID != "cynics" {
		t.Errorf("state antiquity summary not restored: %+v", st.Antiquity)
	}
}
