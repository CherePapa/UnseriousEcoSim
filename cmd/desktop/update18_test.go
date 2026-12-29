package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func advisorTipIDs(tips []AdvisorTipView) map[string]bool {
	ids := map[string]bool{}
	for _, tip := range tips {
		ids[tip.ID] = true
	}
	return ids
}

// TestAppUpdate18AssistSettingsAndPresets: автовыбор науки, пресеты сложности
// и приветственное окно работают через Wails-бэкенд и переживают перезапуск.
func TestAppUpdate18AssistSettingsAndPresets(t *testing.T) {
	saveDir := t.TempDir()
	app := NewApp(saveDir, 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")

	st := app.GetState()
	if !st.Settings.AutoResearch {
		t.Fatal("auto research must be on by default")
	}

	// Старый settings.json без autoResearch получает включённый автовыбор.
	if err := os.WriteFile(app.settingsPath, []byte(`{"autosaveDays":60,"showTips":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	app.loadSettings()
	if !app.autoResearch {
		t.Error("old settings without autoResearch must enable the advisor")
	}
	// Явное «выключено» сохраняется.
	if err := os.WriteFile(app.settingsPath, []byte(`{"autosaveDays":120,"showTips":true,"autoResearch":false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	app.loadSettings()
	if app.autoResearch {
		t.Error("explicit autoResearch=false must be respected")
	}
	if res := app.SetAutoResearch(true); !res.OK {
		t.Fatalf("SetAutoResearch: %+v", res)
	}
	raw, err := os.ReadFile(app.settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !strings.Contains(string(raw), `"autoResearch": true`) {
		t.Errorf("autoResearch not persisted: %s", raw)
	}

	// Экран выбора страны меняет нравы после генерации мира — StartGame
	// обязан применить их к свежей партии.
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	if res := app.UpdateSettings(120, true, true, simulation.AggressionPeaceful, 50, 50, 150); !res.OK {
		t.Fatalf("UpdateSettings: %+v", res)
	}
	calm, _ := simulation.PresetWorldRules("calm")
	st = app.GetState()
	pid := st.Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	e := app.game.Engine
	if e.Rules != calm {
		t.Errorf("start rules = %+v, want calm preset %+v", e.Rules, calm)
	}
	if !e.Soften || !e.PlayerAssist {
		t.Errorf("live game must enable Soften and PlayerAssist: soften=%v assist=%v", e.Soften, e.PlayerAssist)
	}
	st = app.GetState()
	if !st.Welcome {
		t.Error("welcome modal must be shown on a fresh game when tips are on")
	}
	if !advisorTipIDs(st.Advisor)["first_science"] {
		t.Errorf("new game advisor must suggest science first: %+v", st.Advisor)
	}

	if res := app.DismissWelcome(); !res.OK {
		t.Fatalf("DismissWelcome: %+v", res)
	}
	if app.GetState().Welcome {
		t.Error("welcome modal must close after DismissWelcome")
	}

	// Советник сам выбирает науку, и подсказка «начните с науки» исчезает.
	app.game.Tick()
	st = app.GetState()
	if st.Research.Name == "" || st.Research.ID == "" {
		t.Fatalf("advisor did not pick research: %+v", st.Research)
	}
	if advisorTipIDs(st.Advisor)["first_science"] {
		t.Errorf("first_science tip must disappear once research is active: %+v", st.Advisor)
	}

	// Сохранение, выключение автовыбора и загрузка: настройка применяется к партии.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	if res := app.SetAutoResearch(false); !res.OK {
		t.Fatalf("SetAutoResearch(false): %+v", res)
	}
	if app.game.Engine.PlayerAssist || app.GetState().Settings.AutoResearch {
		t.Error("SetAutoResearch(false) must disable assist immediately")
	}
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	if app.game.Engine.PlayerAssist {
		t.Error("loaded game must respect disabled auto research")
	}
	if app.game.Engine.Rules != calm {
		t.Errorf("loaded save must keep its rules: %+v", app.game.Engine.Rules)
	}
	if app.GetState().Welcome {
		t.Error("loading a save must not show the fresh-game welcome")
	}
	if res := app.SetAutoResearch(true); !res.OK {
		t.Fatalf("SetAutoResearch(true): %+v", res)
	}
	if !app.game.Engine.PlayerAssist {
		t.Error("SetAutoResearch(true) must enable assist in the running game")
	}

	// UpdateSettings не сбрасывает autoResearch; перезапуск приложения его видит.
	reloaded := NewApp(saveDir, 42, "")
	reloaded.settingsPath = app.settingsPath
	reloaded.loadSettings()
	if !reloaded.autoResearch {
		t.Error("autoResearch=true must persist across restarts")
	}
}

// TestAppUpdate18PresetDoesNotOverwriteSettings: выбор сложности на экране
// выбора страны не пишет в settings.json (глобальные настройки сохраняются
// только кнопкой «Сохранить настройки»), но применяется к новой партии.
func TestAppUpdate18PresetDoesNotOverwriteSettings(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	if res := app.ApplyNewGamePreset("calm"); !res.OK {
		t.Fatalf("ApplyNewGamePreset: %+v", res)
	}
	calm, _ := simulation.PresetWorldRules("calm")
	if app.game.Engine.Rules != calm || app.defaultRules != calm {
		t.Errorf("preset not applied: engine=%+v default=%+v want=%+v", app.game.Engine.Rules, app.defaultRules, calm)
	}
	if _, err := os.Stat(app.settingsPath); !os.IsNotExist(err) {
		t.Errorf("preset must not write settings.json (err=%v)", err)
	}
	pid := app.GetState().Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	if app.game.Engine.Rules != calm {
		t.Errorf("StartGame lost preset rules: %+v", app.game.Engine.Rules)
	}
	if res := app.ApplyNewGamePreset("nonsense"); res.OK {
		t.Error("unknown preset must be rejected")
	}
}

// TestAppUpdate18AdvisorCoversProblems: советник показывает войну, претендентов,
// бунт сословий и голод, а его советы ведут в нужные окна.
func TestAppUpdate18AdvisorCoversProblems(t *testing.T) {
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
	if len(st.Advisor) == 0 || len(st.Advisor) > 3 {
		t.Fatalf("advisor tips count = %d, want 1..3", len(st.Advisor))
	}
	for _, tip := range st.Advisor {
		if tip.Title == "" || tip.Text == "" || tip.Severity == "" {
			t.Errorf("incomplete advisor tip: %+v", tip)
		}
	}

	app.mu.Lock()
	e := app.game.Engine
	p := e.Countries[pid]
	p.Techs = append(p.Techs, "fire", "bronze_working")
	p.Research = "stone_tools"
	p.StoneStage = 3
	p.Treasury = 30 // 0.37: мало казны — нет совета «Стройка простаивает» и нет «Казна почти пуста»
	p.Pretenders = append(p.Pretenders, &simulation.Pretender{ID: "test-p1", Name: "Иван", Origin: "bastard", Claim: 40, Plot: 10, Support: 20})
	for _, est := range p.Estates {
		if est.ID == "burghers" {
			est.Loyalty = 12
		} else {
			est.Loyalty = 80
		}
	}
	otherID := ""
	for _, id := range e.CountryIDs() {
		if id != pid {
			otherID = id
			break
		}
	}
	e.Wars = append(e.Wars, &simulation.WarState{Attacker: otherID, Defender: pid, StartedAt: e.Time, EndsAt: e.Time + simulation.WarMaxDays, Score: 25})
	app.mu.Unlock()

	st = app.GetState()
	ids := advisorTipIDs(st.Advisor)
	for _, want := range []string{"war_losing", "pretenders", "unrest"} {
		if !ids[want] {
			t.Errorf("advisor must include %q, got %+v", want, st.Advisor)
		}
	}
	windows := map[string]string{}
	for _, tip := range st.Advisor {
		if tip.Window == "" || tip.Action == "" {
			t.Errorf("tip %q must lead to a window: %+v", tip.ID, tip)
		}
		windows[tip.ID] = tip.Window
	}
	if windows["war_losing"] != "diplomacy" || windows["pretenders"] != "dynasty" || windows["unrest"] != "states" {
		t.Errorf("advisor windows wrong: %+v", windows)
	}

	// Убираем войну/претендентов/бунт и оставляем пустой хлеб — выходит совет о еде.
	app.mu.Lock()
	e.Wars = nil
	p.Pretenders = nil
	for _, est := range p.Estates {
		est.Loyalty = 80
	}
	if p.Resources["wheat"] == nil {
		p.Resources["wheat"] = &simulation.Resource{Name: "Пшеница"}
	}
	p.Resources["wheat"].Quantity = 0
	app.mu.Unlock()
	st = app.GetState()
	food := advisorTipIDs(st.Advisor)["food"]
	if !food {
		t.Errorf("advisor must warn about empty wheat: %+v", st.Advisor)
	}
	for _, tip := range st.Advisor {
		if tip.ID == "food" && (tip.Severity != "danger" && tip.Severity != "warn" || tip.Window != "market") {
			t.Errorf("food tip wrong: %+v", tip)
		}
	}
}
