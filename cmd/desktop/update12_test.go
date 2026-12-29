package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate12SettingsFlow: настройки 0.12 (агрессивность ИИ, частота
// событий и дилемм, скорость науки, Discord RPC) сохраняются, применяются к
// новому миру и к текущей партии, а загруженный сейв хранит свои нравы.
func TestAppUpdate12SettingsFlow(t *testing.T) {
	saveDir := t.TempDir()
	app := NewApp(saveDir, 42, "")
	// Не трогаем настоящий settings.json пользователя.
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")

	st := app.GetState()
	if s := st.Settings; s.Aggression != simulation.AggressionNormal || s.EventRate != 100 ||
		s.DilemmaRate != 100 || s.ResearchRate != 100 || !s.DiscordRPC || s.AutosaveDays != 120 || !s.ShowTips {
		t.Fatalf("default settings view wrong: %+v", s)
	}

	// Меняем настройки в меню: они становятся значениями по умолчанию.
	if res := app.UpdateSettings(300, false, true, simulation.AggressionAggressive, 150, 50, 200); !res.OK {
		t.Fatalf("UpdateSettings: %+v", res)
	}
	st = app.GetState()
	if s := st.Settings; s.Aggression != simulation.AggressionAggressive || s.EventRate != 150 ||
		s.DilemmaRate != 50 || s.ResearchRate != 200 || !s.DiscordRPC || s.AutosaveDays != 300 || s.ShowTips {
		t.Errorf("settings view after update wrong: %+v", s)
	}
	// Настройки переживают перезапуск приложения.
	reloaded := NewApp(saveDir, 42, "")
	reloaded.settingsPath = app.settingsPath
	reloaded.loadSettings()
	if got := reloaded.defaultRules; got.Aggression != simulation.AggressionAggressive || got.EventRate != 150 ||
		got.DilemmaRate != 50 || got.ResearchRate != 200 {
		t.Errorf("persisted rules wrong: %+v", got)
	}
	if reloaded.autosaveDays != 300 || reloaded.showTips || reloaded.discordOff {
		t.Errorf("persisted general settings wrong: autosave=%d tips=%v discordOff=%v",
			reloaded.autosaveDays, reloaded.showTips, reloaded.discordOff)
	}

	// Новый мир рождается с выбранными нравами.
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	worldRules := app.game.Engine.Rules
	if worldRules.Aggression != simulation.AggressionAggressive || worldRules.EventRate != 150 ||
		worldRules.DilemmaRate != 50 || worldRules.ResearchRate != 200 {
		t.Errorf("new world rules = %+v, want aggressive/150/50/200", worldRules)
	}
	st = app.GetState()
	if st.Screen != "select" || len(st.Countries) == 0 {
		t.Fatalf("NewWorld must open country selection: %+v", st.Screen)
	}
	playerID := st.Countries[0].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}

	// В игре настройки меняют нравы текущей партии и сохраняются в сейв.
	if res := app.UpdateSettings(60, true, false, simulation.AggressionRuthless, 250, 150, 75); !res.OK {
		t.Fatalf("UpdateSettings in game: %+v", res)
	}
	want := simulation.WorldRules{
		Aggression: simulation.AggressionRuthless, EventRate: 250, DilemmaRate: 150, ResearchRate: 75,
	}
	if app.game.Engine.Rules != want {
		t.Errorf("engine rules after in-game update = %+v, want %+v", app.game.Engine.Rules, want)
	}
	st = app.GetState()
	if s := st.Settings; s.Aggression != want.Aggression || s.EventRate != 250 ||
		s.DilemmaRate != 150 || s.ResearchRate != 75 || s.DiscordRPC || s.AutosaveDays != 60 || !s.ShowTips {
		t.Errorf("in-game settings view wrong: %+v", s)
	}
	if app.discordOff != true {
		t.Error("Discord RPC must be marked disabled")
	}

	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName

	// Меняем глобальные настройки обратно и загружаем сейв: у партии свои нравы.
	if res := app.UpdateSettings(120, true, true, simulation.AggressionPeaceful, 50, 100, 100); !res.OK {
		t.Fatalf("UpdateSettings back: %+v", res)
	}
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	if app.game.Engine.Rules != want {
		t.Errorf("loaded save lost its rules: %+v, want %+v", app.game.Engine.Rules, want)
	}
	if got := app.GetState().Settings; got.Aggression != simulation.AggressionRuthless || got.EventRate != 250 ||
		got.DilemmaRate != 150 || got.ResearchRate != 75 {
		t.Errorf("in-game settings after load = %+v, want save rules", got)
	}

	// Некорректные значения мягко заменяются обычными.
	if res := app.UpdateSettings(999, true, true, "неизвестно", 1, 9999, 0); !res.OK {
		t.Fatalf("UpdateSettings invalid: %+v", res)
	}
	if app.autosaveDays != 120 || app.defaultRules != simulation.DefaultWorldRules() {
		t.Errorf("invalid settings must fall back to defaults: autosave=%d rules=%+v", app.autosaveDays, app.defaultRules)
	}
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	if app.game.Engine.Rules != simulation.DefaultWorldRules() {
		t.Errorf("new world after invalid settings = %+v, want defaults", app.game.Engine.Rules)
	}
}
