package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesAntiquity: «Мрамор и форум» (0.16) переживает
// сохранение и загрузку.
func TestSaveLoadPreservesAntiquity(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureDynasties()
	engine.EnsureStoneAges()
	engine.EnsureBronzeAges()
	engine.EnsureAntiquityAges()
	c := engine.Countries[engine.PlayerCountry]
	c.Era = simulation.EraAntiquity
	engine.EnsureAntiquityAge(c)
	c.AntiquityStage = 2
	c.AntiquityPoints = 73
	c.AntiquitySchool = "cynics"
	c.AntiquityMonuments = []string{"goose_statue", "forum", "aqueduct"}
	c.AntiquityTriumphCooldown = 9
	c.AntiquityTriumphs = 2
	c.AntiquityEmbassy = &simulation.AntiquityEmbassy{TargetID: engine.CountryIDs()[1], TargetName: "Сосед", DaysLeft: 5, Success: 66}
	c.AntiquityEmbassiesDone = 3
	c.AntiquityEmbassiesFailed = 1
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	lc := loaded.Countries[engine.PlayerCountry]
	if lc == nil || !lc.AntiquityReady {
		t.Fatal("antiquity state lost on load")
	}
	if lc.AntiquityStage != 2 || lc.AntiquityPoints != 73 || lc.AntiquitySchool != "cynics" {
		t.Errorf("antiquity stage/points/school lost: %d/%d/%q", lc.AntiquityStage, lc.AntiquityPoints, lc.AntiquitySchool)
	}
	if len(lc.AntiquityMonuments) != 3 || lc.AntiquityTriumphs != 2 || lc.AntiquityTriumphCooldown != 9 {
		t.Errorf("antiquity monuments/triumphs lost: %v triumphs=%d cd=%d", lc.AntiquityMonuments, lc.AntiquityTriumphs, lc.AntiquityTriumphCooldown)
	}
	if lc.AntiquityEmbassy == nil || lc.AntiquityEmbassy.TargetID != engine.CountryIDs()[1] || lc.AntiquityEmbassy.DaysLeft != 5 || lc.AntiquityEmbassy.Success != 66 {
		t.Errorf("antiquity embassy lost: %+v", lc.AntiquityEmbassy)
	}
	if lc.AntiquityEmbassiesDone != 3 || lc.AntiquityEmbassiesFailed != 1 {
		t.Errorf("antiquity embassy counters lost: %d/%d", lc.AntiquityEmbassiesDone, lc.AntiquityEmbassiesFailed)
	}
}

// TestLoadMigratesLegacy23Save: сейв 23.0 без античных полей загружается,
// а слой Античности оживает детерминированно.
func TestLoadMigratesLegacy23Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureDynasties()
	for i := 0; i < 5; i++ {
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
	obj["version"] = "23.0"
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if c, ok := v.(map[string]any); ok {
				for _, key := range []string{
					"antiquity_ready", "antiquity_stage", "antiquity_points", "antiquity_school",
					"antiquity_monuments", "antiquity_triumph_cooldown", "antiquity_triumphs",
					"antiquity_embassy", "antiquity_embassies_done", "antiquity_embassies_failed",
				} {
					delete(c, key)
				}
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy23.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 23.0: %v", err)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.AntiquityReady {
		t.Fatalf("legacy 23.0 should not have antiquity layer before EnsureAntiquityAges")
	}
	loaded.EnsureAntiquityAges()
	if !c.AntiquityReady {
		t.Error("antiquity layer did not initialize on legacy save")
	}
	if c.Era > simulation.EraAntiquity && c.AntiquityStage != 3 {
		t.Errorf("post-antiquity legacy save must have stage 3, got %d", c.AntiquityStage)
	}
}
