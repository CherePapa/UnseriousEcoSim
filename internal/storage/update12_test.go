package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesWorldRules: «нравы мира» (0.12) переживают
// сохранение и загрузку, в том числе в автосохранении.
func TestSaveLoadPreservesWorldRules(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	want := simulation.WorldRules{
		Aggression:   simulation.AggressionRuthless,
		EventRate:    150,
		DilemmaRate:  250,
		ResearchRate: 75,
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.Rules = want
	for i := 0; i < 5; i++ {
		engine.Tick()
	}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.Rules != want {
		t.Errorf("rules after load = %+v, want %+v", loaded.Rules, want)
	}

	if err := store.SaveGameNamed(engine, "ecosim_autosave.json"); err != nil {
		t.Fatalf("SaveGameNamed: %v", err)
	}
	auto, err := store.LoadGame("ecosim_autosave.json")
	if err != nil {
		t.Fatalf("LoadGame autosave: %v", err)
	}
	if auto.Rules != want {
		t.Errorf("autosave rules = %+v, want %+v", auto.Rules, want)
	}
}

// TestLoadMigratesLegacy19Save: сейв 19.0 без нравов мира получает обычные.
func TestLoadMigratesLegacy19Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	for i := 0; i < 20; i++ {
		engine.Tick()
	}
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
		t.Fatalf("unmarshal save: %v", err)
	}
	obj["version"] = "19.0"
	delete(obj, "rules")
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy19.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}

	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 19.0: %v", err)
	}
	if loaded.Rules != simulation.DefaultWorldRules() {
		t.Errorf("legacy 19.0 rules = %+v, want defaults %+v", loaded.Rules, simulation.DefaultWorldRules())
	}
	if loaded.Time != engine.Time || loaded.PlayerCountry != engine.PlayerCountry {
		t.Errorf("legacy 19.0 load lost state: time=%d player=%q", loaded.Time, loaded.PlayerCountry)
	}
	infos, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	found := false
	for _, m := range infos {
		if m.FileName == legacyName {
			found = true
			if !m.Valid || !m.Legacy || m.Version != "19.0" {
				t.Errorf("legacy 19.0 meta wrong: %+v", m)
			}
		}
	}
	if !found {
		t.Fatal("legacy 19.0 save not listed")
	}
}
