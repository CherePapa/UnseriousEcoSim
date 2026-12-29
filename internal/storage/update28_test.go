package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesDivine28: соперник, избранный народ и сценарий (0.28)
// переживают сохранение и загрузку.
func TestSaveLoadPreservesDivine28(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodModeWithOptions("sea", true, "rivalry")
	d := engine.Divine
	ids := engine.CountryIDs()
	if err := engine.ChooseChosenPeople(ids[0]); err != nil {
		t.Fatalf("ChooseChosenPeople: %v", err)
	}
	d.RivalFavor = 33.5
	d.RivalLastActDay = 40
	d.ScenarioResult = "lost"
	d.ScenarioEndDay = 301
	d.ScenarioDismissed = true
	d.Faith = 777.5
	engine.Time = 305
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	if len(metas) == 0 || metas[0].Version != CurrentVersion || !metas[0].GodMode {
		t.Errorf("god save meta wrong: %+v (current %s)", metas, CurrentVersion)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if !loaded.GodMode || loaded.Divine == nil {
		t.Fatalf("god mode/divine lost on load")
	}
	ld := loaded.Divine
	if ld.Deity != "sea" || ld.RivalDeity == "" || ld.RivalDeity == "sea" {
		t.Errorf("deity/rival lost: deity=%q rival=%q", ld.Deity, ld.RivalDeity)
	}
	if ld.RivalFavor != 33.5 || ld.RivalLastActDay != 40 {
		t.Errorf("rival state lost: favor=%v lastAct=%d", ld.RivalFavor, ld.RivalLastActDay)
	}
	if !ld.ChosenPeopleEnabled || ld.ChosenCountryID != ids[0] {
		t.Errorf("chosen people lost: enabled=%v id=%q", ld.ChosenPeopleEnabled, ld.ChosenCountryID)
	}
	if ld.Scenario != "rivalry" || ld.ScenarioResult != "lost" || ld.ScenarioEndDay != 301 || !ld.ScenarioDismissed {
		t.Errorf("scenario lost: scenario=%q result=%q day=%d dismissed=%v", ld.Scenario, ld.ScenarioResult, ld.ScenarioEndDay, ld.ScenarioDismissed)
	}
	if ld.Faith != 777.5 {
		t.Errorf("faith lost: %v", ld.Faith)
	}
}

// TestLoadMigratesLegacy29GodSave: сейв режима бога 29.0 без полей 0.28
// загружается, а EnsureDivine подставляет соперника и песочницу.
func TestLoadMigratesLegacy29GodSave(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodMode("great_goose")
	engine.Divine.Faith = 321
	engine.Time = 9
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read save: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	obj["version"] = "29.0"
	div, ok := obj["divine"].(map[string]any)
	if !ok {
		t.Fatalf("divine object missing in god save")
	}
	for _, key := range []string{
		"rival_deity", "rival_favor", "rival_last_act_day", "chosen_people_enabled",
		"chosen_country_id", "scenario", "scenario_result", "scenario_end_day", "scenario_dismissed",
	} {
		delete(div, key)
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy29_god.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 29.0: %v", err)
	}
	if !loaded.GodMode || loaded.Divine == nil {
		t.Fatalf("legacy god save lost god mode")
	}
	d := loaded.Divine
	if d.RivalDeity == "" || d.RivalDeity == d.Deity {
		t.Errorf("legacy save must get a rival deity, got %q (deity %q)", d.RivalDeity, d.Deity)
	}
	if d.Scenario != "sandbox" {
		t.Errorf("legacy save scenario = %q, want sandbox", d.Scenario)
	}
	if d.ChosenPeopleEnabled || d.ChosenCountryID != "" || d.ScenarioResult != "" {
		t.Errorf("legacy save new fields must default empty: chosen=%v/%q result=%q", d.ChosenPeopleEnabled, d.ChosenCountryID, d.ScenarioResult)
	}
	if d.Faith != 321 {
		t.Errorf("legacy faith lost: %v", d.Faith)
	}
}
