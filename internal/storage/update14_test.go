package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesStoneAge: «Первый огонь» (0.14) переживает сохранение
// и загрузку: стадия, тотем, шаман, охота, трофеи, рисунки и родство.
func TestSaveLoadPreservesStoneAge(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureDynasties()
	engine.EnsureStoneAges()
	c := engine.Countries[engine.PlayerCountry]
	c.StoneStage = 2
	c.StonePoints = 77
	c.StoneTotem = "bear"
	c.StoneShaman = &simulation.StoneShaman{Name: "Тестовый Шаман", Trait: "stargazer"}
	c.StoneRitualCooldown = 7
	c.StoneHunt = &simulation.StoneHunt{ID: "mammoth", Title: "Великая охота на мамонта", DaysLeft: 4, Success: 77}
	c.StoneHuntHelp = 12
	c.StoneHuntHelpBy = "племя «Тест»"
	c.StoneTrophies = []string{"bison_skull", "mammoth_tusk"}
	c.StoneMurals = []string{"goose_river", "first_fire"}
	c.StoneRitualsDone = 3
	c.StoneHuntsDone = 2
	c.StoneHuntsFailed = 1
	c.StoneArtistsSent = 2
	c.StoneKinTribes = 1
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	lc := loaded.Countries[engine.PlayerCountry]
	if lc == nil || !lc.StoneReady {
		t.Fatal("stone state lost on load")
	}
	if lc.StoneStage != 2 || lc.StonePoints != 77 || lc.StoneTotem != "bear" {
		t.Errorf("stone stage/points/totem lost: %d/%d/%q", lc.StoneStage, lc.StonePoints, lc.StoneTotem)
	}
	if lc.StoneShaman == nil || lc.StoneShaman.Name != "Тестовый Шаман" || lc.StoneShaman.Trait != "stargazer" {
		t.Errorf("shaman lost: %+v", lc.StoneShaman)
	}
	if lc.StoneHunt == nil || lc.StoneHunt.ID != "mammoth" || lc.StoneHunt.DaysLeft != 4 || lc.StoneHunt.Success != 77 {
		t.Errorf("active hunt lost: %+v", lc.StoneHunt)
	}
	if lc.StoneHuntHelp != 12 || lc.StoneHuntHelpBy != "племя «Тест»" || lc.StoneRitualCooldown != 7 {
		t.Errorf("stone helpers lost: help=%d by=%q cooldown=%d", lc.StoneHuntHelp, lc.StoneHuntHelpBy, lc.StoneRitualCooldown)
	}
	if len(lc.StoneTrophies) != 2 || len(lc.StoneMurals) != 2 || lc.StoneRitualsDone != 3 ||
		lc.StoneHuntsDone != 2 || lc.StoneHuntsFailed != 1 || lc.StoneArtistsSent != 2 || lc.StoneKinTribes != 1 {
		t.Errorf("stone counters lost: trophies=%v murals=%v rituals=%d hunts=%d/%d artists=%d kin=%d",
			lc.StoneTrophies, lc.StoneMurals, lc.StoneRitualsDone, lc.StoneHuntsDone, lc.StoneHuntsFailed, lc.StoneArtistsSent, lc.StoneKinTribes)
	}
}

// TestLoadMigratesLegacy21Save: сейв 21.0 без каменных полей загружается,
// а слой Каменного века оживает детерминированно.
func TestLoadMigratesLegacy21Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureDynasties()
	for i := 0; i < 10; i++ {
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
	obj["version"] = "21.0"
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if c, ok := v.(map[string]any); ok {
				for _, key := range []string{
					"stone_ready", "stone_stage", "stone_points", "stone_totem", "stone_shaman",
					"stone_ritual_cooldown", "stone_hunt", "stone_hunt_help", "stone_hunt_help_by",
					"stone_trophies", "stone_murals", "stone_rituals_done", "stone_hunts_done",
					"stone_hunts_failed", "stone_artists_sent", "stone_kin_tribes",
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
	const legacyName = "ecosim_legacy21.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 21.0: %v", err)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.StoneReady {
		t.Fatalf("legacy 21.0 should not have stone layer before EnsureStoneAges: ready=%v", c != nil && c.StoneReady)
	}
	ids := loaded.CountryIDs()
	loaded.EnsureStoneAges()
	if !c.StoneReady || c.StoneShaman == nil || c.StoneShaman.Name == "" {
		t.Errorf("stone layer did not initialize on legacy save: ready=%v shaman=%+v", c.StoneReady, c.StoneShaman)
	}
	if c.Era != simulation.EraStone || c.StoneStage < 0 || c.StoneStage > 3 {
		t.Errorf("legacy stone stage wrong: era=%v stage=%d", c.Era, c.StoneStage)
	}
	for _, id := range ids {
		if id == loaded.PlayerCountry {
			continue
		}
		other := loaded.Countries[id]
		if other != nil && other.Era == simulation.EraStone && other.StoneTotem == "" {
			t.Errorf("AI country %s must get a totem on legacy save", id)
			break
		}
	}
}
