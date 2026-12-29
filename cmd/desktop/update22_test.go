package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate22CountryCountSetting: число государств нового мира задаётся
// в настройках, сохраняется между запусками и применяется в NewWorld.
func TestAppUpdate22CountryCountSetting(t *testing.T) {
	saveDir := t.TempDir()
	app := NewApp(saveDir, 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")

	st := app.GetState()
	if st.Settings.CountryCount != simulation.DefaultCountryCount {
		t.Fatalf("default country count = %d, want %d", st.Settings.CountryCount, simulation.DefaultCountryCount)
	}

	// Старый settings.json без countryCount получает 22 государства.
	if err := os.WriteFile(app.settingsPath, []byte(`{"autosaveDays":120,"showTips":true,"autoResearch":true}`), 0o644); err != nil {
		t.Fatal(err)
	}
	app.loadSettings()
	if app.countryCount != simulation.DefaultCountryCount {
		t.Errorf("old settings without countryCount: got %d, want %d", app.countryCount, simulation.DefaultCountryCount)
	}

	if res := app.SetCountryCount(10); !res.OK {
		t.Fatalf("SetCountryCount(10): %+v", res)
	}
	if got := app.GetState().Settings.CountryCount; got != 10 {
		t.Errorf("state countryCount = %d, want 10", got)
	}
	raw, err := os.ReadFile(app.settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if !containsBytes(raw, `"countryCount": 10`) {
		t.Errorf("countryCount not persisted: %s", raw)
	}

	// Новый мир рождается с выбранным числом государств.
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "select" || len(st.Countries) != 10 {
		t.Fatalf("NewWorld with 10 countries: screen=%q cards=%d", st.Screen, len(st.Countries))
	}
	pid := st.Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	if got := len(app.game.Engine.Countries); got != 10 {
		t.Errorf("engine countries = %d, want 10", got)
	}
	if r := app.game.Engine.World.Radius; r != 9 {
		t.Errorf("radius for 10 countries = %d, want 9", r)
	}

	// Неизвестное значение нормализуется в 22.
	if res := app.SetCountryCount(7); !res.OK {
		t.Fatalf("SetCountryCount(7): %+v", res)
	}
	if got := app.GetState().Settings.CountryCount; got != simulation.DefaultCountryCount {
		t.Errorf("invalid count must fall back to 22, got %d", got)
	}
	if res := app.SetCountryCount(30); !res.OK {
		t.Fatalf("SetCountryCount(30): %+v", res)
	}
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld 30: %+v", res)
	}
	if got := len(app.GetState().Countries); got != 30 {
		t.Errorf("countries in 30-state world = %d", got)
	}

	// Перезапуск приложения видит сохранённое число государств (30).
	app.SetCountryCount(26)
	reloaded := NewApp(saveDir, 42, "")
	reloaded.settingsPath = app.settingsPath
	reloaded.loadSettings()
	if reloaded.countryCount != 26 {
		t.Errorf("persisted countryCount = %d, want 26", reloaded.countryCount)
	}
}

func containsBytes(raw []byte, sub string) bool {
	return len(raw) >= len(sub) && (string(raw) == sub || indexString(string(raw), sub) >= 0)
}

func indexString(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
