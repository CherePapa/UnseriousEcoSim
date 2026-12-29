package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesIndustrialAge: «Пар и сталь» (0.30) переживает
// сохранение и загрузку: стадия, путь, предприятия, стройка и рабочий вопрос.
func TestSaveLoadPreservesIndustrialAge(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	ids := engine.CountryIDs()
	engine.PlayerCountry = ids[0]
	engine.EnsureDynasties()
	engine.EnsureStoneAges()
	engine.EnsureBronzeAges()
	engine.EnsureAntiquityAges()
	engine.EnsureMedievalAges()
	engine.EnsureEarlyModernAges()
	engine.EnsureIndustrialAges()
	player := engine.Countries[engine.PlayerCountry]
	player.Era = simulation.EraIndustrial
	engine.EnsureIndustrialAge(player)
	player.IndustrialStage = 2
	player.IndustrialPoints = 123
	player.IndustrialPath = "railways"
	player.IndustrialEnterprises = []string{"steel_mill", "rail_depot", "telegraph"}
	player.IndustrialRailway = &simulation.IndustrialRailway{DaysLeft: 5, Success: 77}
	player.IndustrialRailways = 3
	player.LaborMovement = 42.5
	player.LaborStance = "partnership"
	engine.Time = 87

	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	lp := loaded.Countries[engine.PlayerCountry]
	if lp == nil {
		t.Fatal("player country lost on load")
	}
	if !lp.IndustrialReady || lp.IndustrialStage != 2 || lp.IndustrialPoints != 123 || lp.IndustrialPath != "railways" {
		t.Errorf("industrial core lost: ready=%v stage=%d points=%d path=%q", lp.IndustrialReady, lp.IndustrialStage, lp.IndustrialPoints, lp.IndustrialPath)
	}
	if len(lp.IndustrialEnterprises) != 3 || lp.IndustrialEnterprises[0] != "steel_mill" || lp.IndustrialEnterprises[2] != "telegraph" {
		t.Errorf("industrial enterprises lost: %v", lp.IndustrialEnterprises)
	}
	if lp.IndustrialRailway == nil || lp.IndustrialRailway.DaysLeft != 5 || lp.IndustrialRailway.Success != 77 {
		t.Errorf("active railway lost: %+v", lp.IndustrialRailway)
	}
	if lp.IndustrialRailways != 3 || lp.LaborMovement != 42.5 || lp.LaborStance != "partnership" {
		t.Errorf("railways/labor lost: railways=%d labor=%v stance=%q", lp.IndustrialRailways, lp.LaborMovement, lp.LaborStance)
	}
}

// TestLoadMigratesLegacy31Save: сейв 31.0 без полей Индустриальной эры
// загружается, а EnsureIndustrialAges включает слой детерминированно.
func TestLoadMigratesLegacy31Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	ids := engine.CountryIDs()
	engine.PlayerCountry = ids[0]
	engine.EnsureDynasties()
	engine.EnsureEarlyModernAges()
	engine.EnsureIndustrialAges()
	player := engine.Countries[engine.PlayerCountry]
	player.Era = simulation.EraIndustrial
	ai := engine.Countries[ids[1]]
	ai.Era = simulation.EraIndustrial
	engine.EnsureIndustrialAge(ai)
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
	obj["version"] = "31.0"
	countries, _ := obj["countries"].(map[string]any)
	industrialKeys := []string{
		"industrial_ready", "industrial_stage", "industrial_points", "industrial_path",
		"industrial_enterprises", "industrial_railway", "industrial_railways",
		"labor_movement", "labor_stance",
	}
	for _, rawCountry := range countries {
		if cm, ok := rawCountry.(map[string]any); ok {
			for _, key := range industrialKeys {
				delete(cm, key)
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy31.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 31.0: %v", err)
	}
	lp := loaded.Countries[loaded.PlayerCountry]
	if lp == nil || lp.Era != simulation.EraIndustrial {
		t.Fatalf("legacy player not restored: %+v", lp)
	}
	if lp.IndustrialReady || lp.IndustrialStage != 0 || lp.IndustrialPath != "" {
		t.Errorf("legacy save must not invent industrial progress: ready=%v stage=%d path=%q", lp.IndustrialReady, lp.IndustrialStage, lp.IndustrialPath)
	}
	loaded.EnsureIndustrialAges()
	loaded.EnsureIndustrialAge(lp)
	if !lp.IndustrialReady || lp.IndustrialPath != "" {
		t.Errorf("player layer not enabled neutrally: ready=%v path=%q", lp.IndustrialReady, lp.IndustrialPath)
	}
	lai := loaded.Countries[ids[1]]
	if !lai.IndustrialReady || lai.IndustrialPath == "" {
		t.Errorf("AI layer/path not restored on migration: ready=%v path=%q", lai.IndustrialReady, lai.IndustrialPath)
	}
	if !IsLoadableVersion("31.0") || !IsLoadableVersion("32.0") || IsLoadableVersion("11.0") {
		t.Errorf("version loadability wrong: 31.0=%v 32.0=%v 11.0=%v", IsLoadableVersion("31.0"), IsLoadableVersion("32.0"), IsLoadableVersion("11.0"))
	}
}
