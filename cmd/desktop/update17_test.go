package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate17PartialSettingsDefaults: полировка 0.17 — если в старом или
// частичном settings.json нет полей, применяются разумные значения по умолчанию,
// а явные «выключено» (0 дней, советы off, Discord off) сохраняются.
func TestAppUpdate17PartialSettingsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	app := NewApp(dir, 42, "")
	app.settingsPath = path

	if err := os.WriteFile(path, []byte(`{"autosaveDays":60}`), 0o644); err != nil {
		t.Fatal(err)
	}
	app.loadSettings()
	if app.autosaveDays != 60 || !app.showTips || app.discordOff {
		t.Errorf("partial settings: autosave=%d tips=%v discordOff=%v, want 60/true/false", app.autosaveDays, app.showTips, app.discordOff)
	}
	if app.defaultRules != simulation.DefaultWorldRules() {
		t.Errorf("missing world rules must default to normal: %+v", app.defaultRules)
	}

	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	app.autosaveDays, app.showTips = 0, false
	app.loadSettings()
	if app.autosaveDays != 120 || !app.showTips {
		t.Errorf("empty settings must restore defaults: autosave=%d tips=%v", app.autosaveDays, app.showTips)
	}
	if app.defaultRules != simulation.DefaultWorldRules() || app.discordOff {
		t.Errorf("empty settings rules/discord wrong: %+v discordOff=%v", app.defaultRules, app.discordOff)
	}

	if err := os.WriteFile(path, []byte(`{"autosaveDays":0,"showTips":false,"discordOff":true,"aggression":"aggressive","eventRate":150,"dilemmaRate":50,"researchRate":200}`), 0o644); err != nil {
		t.Fatal(err)
	}
	app.loadSettings()
	if app.autosaveDays != 0 || app.showTips || !app.discordOff {
		t.Errorf("explicit off values must persist: autosave=%d tips=%v discordOff=%v", app.autosaveDays, app.showTips, app.discordOff)
	}
	want := simulation.WorldRules{Aggression: simulation.AggressionAggressive, EventRate: 150, DilemmaRate: 50, ResearchRate: 200}
	if app.defaultRules != want {
		t.Errorf("settings rules = %+v, want %+v", app.defaultRules, want)
	}
}
