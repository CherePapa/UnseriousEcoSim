package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesPower: «Власть и смута» (0.27) переживает сохранение и загрузку.
func TestSaveLoadPreservesPower(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureDynasties()
	engine.EnsurePowers()
	c := engine.Countries[engine.PlayerCountry]
	c.Corruption = 47.5
	c.Turmoil = 63.25
	c.TurmoilStage = simulation.TurmoilStageFor(c.Turmoil)
	c.Revolutions = 1
	c.LastRevolutionDay = 123
	c.PowerCooldowns = map[string]int{"purge": 9, "speech": 4}
	c.PowerActionsDone = map[string]int{"purge": 2, "suppress": 1, "speech": 3}
	engine.Time = 130
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	if len(metas) == 0 || metas[0].Version != CurrentVersion {
		t.Errorf("save meta version wrong: %+v (current %s)", metas, CurrentVersion)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	lc := loaded.Countries[engine.PlayerCountry]
	if lc == nil || !lc.PowerReady {
		t.Fatal("power state lost on load")
	}
	if lc.Corruption != 47.5 || lc.Turmoil != 63.25 || lc.TurmoilStage != 2 {
		t.Errorf("corruption/turmoil lost: %v %v stage=%d", lc.Corruption, lc.Turmoil, lc.TurmoilStage)
	}
	if lc.Revolutions != 1 || lc.LastRevolutionDay != 123 {
		t.Errorf("revolutions lost: %d day=%d", lc.Revolutions, lc.LastRevolutionDay)
	}
	if lc.PowerCooldowns["purge"] != 9 || lc.PowerCooldowns["speech"] != 4 {
		t.Errorf("power cooldowns lost: %v", lc.PowerCooldowns)
	}
	if lc.PowerActionsDone["purge"] != 2 || lc.PowerActionsDone["suppress"] != 1 || lc.PowerActionsDone["speech"] != 3 {
		t.Errorf("power actions lost: %v", lc.PowerActionsDone)
	}
}

// TestLoadMigratesLegacy28Save: сейв 28.0 без полей «Власти и смуты» загружается,
// а слой оживает детерминированно.
func TestLoadMigratesLegacy28Save(t *testing.T) {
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
	obj["version"] = "28.0"
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if cobj, ok := v.(map[string]any); ok {
				for _, key := range []string{
					"power_ready", "corruption", "turmoil", "turmoil_stage", "revolutions",
					"last_revolution_day", "power_cooldowns", "power_actions_done",
				} {
					delete(cobj, key)
				}
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy28.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 28.0: %v", err)
	}
	lc := loaded.Countries[loaded.PlayerCountry]
	if lc == nil || lc.PowerReady {
		t.Fatalf("legacy 28.0 should not have power layer before EnsurePowers")
	}
	loaded.EnsurePowers()
	if !lc.PowerReady {
		t.Error("power layer did not initialize on legacy save")
	}
	if lc.Corruption < 10 || lc.Corruption >= 20 || lc.Turmoil < 5 || lc.Turmoil >= 13 {
		t.Errorf("legacy power init out of range: corruption=%v turmoil=%v", lc.Corruption, lc.Turmoil)
	}
	if lc.PowerCooldowns == nil || lc.PowerActionsDone == nil {
		t.Errorf("legacy power maps not initialized: %v %v", lc.PowerCooldowns, lc.PowerActionsDone)
	}
}
