package main

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate27PowerFlow проверяет «Власть и смуту» через Wails-бэкенд.
func TestAppUpdate27PowerFlow(t *testing.T) {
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
	st = app.GetState()
	if !st.Power.Ready || st.Power.CorruptionTitle == "" || st.Power.TurmoilTitle == "" {
		t.Fatalf("state power summary missing: %+v", st.Power)
	}
	view := app.GetPower()
	if !view.Ready || len(view.Actions) != 4 || view.PowerLawsTotal != 4 {
		t.Fatalf("power view wrong: ready=%v actions=%d laws=%d", view.Ready, len(view.Actions), view.PowerLawsTotal)
	}
	if view.Turmoil < 0 || view.Turmoil > 100 || view.Corruption < 0 || view.Corruption > 100 {
		t.Errorf("power values out of range: corruption=%v turmoil=%v", view.Corruption, view.Turmoil)
	}
	if view.TaxPenaltyPct <= 0 {
		t.Errorf("tax penalty at positive corruption must be > 0, got %d (corruption %v)", view.TaxPenaltyPct, view.Corruption)
	}

	// Создаём условия для всех действий власти.
	app.mu.Lock()
	player := app.game.Engine.Countries[pid]
	player.Treasury = 500
	if player.Resources["wheat"] == nil {
		player.Resources["wheat"] = &simulation.Resource{Name: "Пшеница", Price: 1}
	}
	player.Resources["wheat"].Quantity = 500
	player.Corruption = 40
	player.Turmoil = 60
	for _, est := range player.Estates {
		est.Loyalty = 50
	}
	if player.Ruler != nil {
		player.Ruler.Legitimacy = 50
	}
	app.mu.Unlock()

	view = app.GetPower()
	for _, act := range view.Actions {
		if !act.CanDo {
			t.Errorf("action %s should be available: %s", act.ID, act.Reason)
		}
		if act.Title == "" || act.Description == "" || act.CostText == "" {
			t.Errorf("action %s missing view fields: %+v", act.ID, act)
		}
	}
	if res := app.PowerAction("purge"); !res.OK {
		t.Fatalf("purge: %+v", res)
	}
	view = app.GetPower()
	if view.Corruption >= 40 || view.Turmoil >= 60 {
		t.Errorf("purge must lower corruption and turmoil: corruption=%v turmoil=%v", view.Corruption, view.Turmoil)
	}
	for _, act := range view.Actions {
		if act.ID == "purge" && (act.CanDo || act.CooldownLeft <= 0 || act.Reason == "") {
			t.Errorf("purge must be on cooldown: %+v", act)
		}
	}
	if res := app.PowerAction("suppress"); !res.OK {
		t.Fatalf("suppress: %+v", res)
	}
	if res := app.PowerAction("amnesty"); !res.OK {
		t.Fatalf("amnesty: %+v", res)
	}
	if res := app.PowerAction("speech"); !res.OK {
		t.Fatalf("speech: %+v", res)
	}
	if res := app.PowerAction("no_such_action"); res.OK {
		t.Error("unknown power action must fail")
	}
	view = app.GetPower()
	if view.Turmoil >= 30 {
		t.Errorf("after four actions turmoil should drop markedly, got %v", view.Turmoil)
	}
	for _, act := range view.Actions {
		if act.CanDo {
			t.Errorf("action %s must be on cooldown after use: %+v", act.ID, act)
		}
	}
	st = app.GetState()
	if st.Power.Turmoil >= 60 || st.Power.Corruption >= 40 {
		t.Errorf("state power summary not updated: %+v", st.Power)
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
	saved := view
	if res := app.BackToStart(); !res.OK {
		t.Fatalf("BackToStart: %+v", res)
	}
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetPower()
	if math.Abs(view.Corruption-saved.Corruption) > 1e-6 || math.Abs(view.Turmoil-saved.Turmoil) > 1e-6 {
		t.Errorf("power state not restored: corruption %v (want %v), turmoil %v (want %v)", view.Corruption, saved.Corruption, view.Turmoil, saved.Turmoil)
	}
	if view.Actions[0].CooldownLeft != saved.Actions[0].CooldownLeft || view.Actions[0].CooldownLeft <= 0 {
		t.Errorf("cooldown not restored: got %+v, want cooldown %d", view.Actions[0], saved.Actions[0].CooldownLeft)
	}
	st = app.GetState()
	if !st.Power.Ready || math.Abs(st.Power.Turmoil-saved.Turmoil) > 1e-6 {
		t.Errorf("state power summary not restored: %+v", st.Power)
	}
}
