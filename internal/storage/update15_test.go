package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesBronzeAge: «Бронза и клинопись» (0.15) переживает
// сохранение и загрузку: стадия, писец, таблички, колесницы и караван.
func TestSaveLoadPreservesBronzeAge(t *testing.T) {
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
	c := engine.Countries[engine.PlayerCountry]
	c.Era = simulation.EraBronze
	engine.EnsureBronzeAge(c)
	c.BronzeStage = 2
	c.BronzePoints = 71
	c.BronzeScribe = &simulation.BronzeScribe{Name: "Тестовый Писец", Trait: "envoy"}
	c.BronzeTablets = []string{"measures", "kings", "goose_hymn"}
	c.BronzeChariots = 3
	c.BronzeChariotCooldown = 11
	c.BronzeCaravan = &simulation.BronzeCaravan{TargetID: engine.CountryIDs()[1], TargetName: "Сосед", DaysLeft: 4, Success: 77, Profit: 88.5}
	c.BronzeCaravansDone = 2
	c.BronzeCaravansFailed = 1
	c.BronzeParades = 2
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	lc := loaded.Countries[engine.PlayerCountry]
	if lc == nil || !lc.BronzeReady {
		t.Fatal("bronze state lost on load")
	}
	if lc.BronzeStage != 2 || lc.BronzePoints != 71 {
		t.Errorf("bronze stage/points lost: %d/%d", lc.BronzeStage, lc.BronzePoints)
	}
	if lc.BronzeScribe == nil || lc.BronzeScribe.Name != "Тестовый Писец" || lc.BronzeScribe.Trait != "envoy" {
		t.Errorf("scribe lost: %+v", lc.BronzeScribe)
	}
	if len(lc.BronzeTablets) != 3 || lc.BronzeChariots != 3 || lc.BronzeChariotCooldown != 11 {
		t.Errorf("tablets/chariots lost: %v chariots=%d cd=%d", lc.BronzeTablets, lc.BronzeChariots, lc.BronzeChariotCooldown)
	}
	if lc.BronzeCaravan == nil || lc.BronzeCaravan.TargetID != engine.CountryIDs()[1] || lc.BronzeCaravan.DaysLeft != 4 ||
		lc.BronzeCaravan.Success != 77 || lc.BronzeCaravan.Profit != 88.5 {
		t.Errorf("caravan lost: %+v", lc.BronzeCaravan)
	}
	if lc.BronzeCaravansDone != 2 || lc.BronzeCaravansFailed != 1 || lc.BronzeParades != 2 {
		t.Errorf("bronze counters lost: done=%d failed=%d parades=%d", lc.BronzeCaravansDone, lc.BronzeCaravansFailed, lc.BronzeParades)
	}
}

// TestLoadMigratesLegacy22Save: сейв 22.0 без бронзовых полей загружается,
// а слой Бронзового века оживает детерминированно.
func TestLoadMigratesLegacy22Save(t *testing.T) {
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
	obj["version"] = "22.0"
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if c, ok := v.(map[string]any); ok {
				for _, key := range []string{
					"bronze_ready", "bronze_stage", "bronze_points", "bronze_scribe", "bronze_tablets",
					"bronze_chariots", "bronze_chariot_cooldown", "bronze_caravan", "bronze_caravans_done",
					"bronze_caravans_failed", "bronze_parades",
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
	const legacyName = "ecosim_legacy22.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 22.0: %v", err)
	}
	c := loaded.Countries[loaded.PlayerCountry]
	if c == nil || c.BronzeReady {
		t.Fatalf("legacy 22.0 should not have bronze layer before EnsureBronzeAges: ready=%v", c != nil && c.BronzeReady)
	}
	loaded.EnsureBronzeAges()
	if !c.BronzeReady {
		t.Errorf("bronze layer did not initialize on legacy save")
	}
	if c.Era == simulation.EraBronze && c.BronzeScribe == nil {
		t.Errorf("scribe missing for bronze-era legacy save")
	}
	if c.Era > simulation.EraBronze && c.BronzeStage != 3 {
		t.Errorf("post-bronze legacy save must have stage 3, got %d", c.BronzeStage)
	}
}
