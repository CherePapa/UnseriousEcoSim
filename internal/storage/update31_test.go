package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesAnxiety: «Век тревог» (0.31) сохраняется и загружается
// вместе с циклом, тревожностью, спором, пактом и счётчиками.
func TestSaveLoadPreservesAnxiety(t *testing.T) {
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
	engine.EnsureAnxiety()
	player := engine.Countries[engine.PlayerCountry]
	player.Era = simulation.EraIndustrial
	engine.EnsureIndustrialAge(player)
	engine.Time = 105
	engine.Anxiety.CyclePhase = "panic"
	engine.Anxiety.Confidence = 23.5
	engine.Anxiety.CycleDaysLeft = 7
	engine.Anxiety.CycleDays = 4
	engine.Anxiety.LastCycleDay = 101
	engine.Anxiety.Cycles = 5
	engine.Anxiety.Booms = 2
	engine.Anxiety.Panics = 1
	engine.Anxiety.ConfidenceHistory = []float64{50, 42.5, 23.5}
	player.SocialAnxiety = 67.5
	player.Sanitation = 31.5
	player.LaborMovement = 66
	player.AnxietyCooldowns = map[string]int{"campaign": 9, "calm_market": 3}
	player.LaborDispute = &simulation.LaborDispute{
		ID: "dispute-C01-100", Demand: "hours", Title: "Сокращение рабочего дня",
		Text: "Рабочие требуют сократить смену", Flavor: "Восемь часов — работе",
		Severity: 2, DaysLeft: 4, StartedDay: 100,
	}
	player.LaborDisputesStarted = 2
	player.LaborDisputesResolved = 1
	player.LaborConcessions = 1
	player.MovementPact = "reformers"
	player.MovementPactCooldown = 12
	player.BoomsSeen = 2
	player.PanicsSeen = 1

	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.Anxiety == nil || !loaded.Anxiety.Enabled {
		t.Fatalf("anxiety state lost on load: %+v", loaded.Anxiety)
	}
	a := loaded.Anxiety
	if a.CyclePhase != "panic" || a.Confidence != 23.5 || a.CycleDaysLeft != 7 || a.CycleDays != 4 || a.LastCycleDay != 101 || a.Cycles != 5 || a.Booms != 2 || a.Panics != 1 {
		t.Errorf("anxiety cycle lost: %+v", a)
	}
	if len(a.ConfidenceHistory) != 3 || a.ConfidenceHistory[2] != 23.5 {
		t.Errorf("confidence history lost: %v", a.ConfidenceHistory)
	}
	lp := loaded.Countries[engine.PlayerCountry]
	if lp == nil {
		t.Fatal("player lost on load")
	}
	if !lp.AnxietyReady || lp.SocialAnxiety != 67.5 || lp.Sanitation != 31.5 || lp.MovementPact != "reformers" || lp.MovementPactCooldown != 12 {
		t.Errorf("anxiety country fields lost: %+v", lp)
	}
	if lp.AnxietyCooldowns["campaign"] != 9 || lp.AnxietyCooldowns["calm_market"] != 3 {
		t.Errorf("anxiety cooldowns lost: %v", lp.AnxietyCooldowns)
	}
	if lp.LaborDispute == nil || lp.LaborDispute.ID != "dispute-C01-100" || lp.LaborDispute.Demand != "hours" || lp.LaborDispute.Severity != 2 || lp.LaborDispute.DaysLeft != 4 {
		t.Errorf("labor dispute lost: %+v", lp.LaborDispute)
	}
	if lp.LaborDisputesStarted != 2 || lp.LaborDisputesResolved != 1 || lp.LaborConcessions != 1 || lp.BoomsSeen != 2 || lp.PanicsSeen != 1 {
		t.Errorf("anxiety counters lost: started=%d resolved=%d concessions=%d booms=%d panics=%d", lp.LaborDisputesStarted, lp.LaborDisputesResolved, lp.LaborConcessions, lp.BoomsSeen, lp.PanicsSeen)
	}
}

// TestLoadMigratesLegacy32Save: сейв 32.0 без полей «Века тревог» загружается,
// а EnsureAnxiety включает слой детерминированно.
func TestLoadMigratesLegacy32Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureDynasties()
	engine.EnsureEarlyModernAges()
	engine.EnsureIndustrialAges()
	engine.EnsureAnxiety()
	player := engine.Countries[engine.PlayerCountry]
	player.Era = simulation.EraIndustrial
	engine.EnsureIndustrialAge(player)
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
	obj["version"] = "32.0"
	delete(obj, "anxiety")
	countries, _ := obj["countries"].(map[string]any)
	anxietyKeys := []string{
		"anxiety_ready", "social_anxiety", "sanitation", "anxiety_cooldowns", "labor_dispute",
		"labor_dispute_next_day", "labor_disputes_started", "labor_disputes_resolved",
		"labor_strikes_total", "labor_concessions", "movement_pact", "movement_pact_cooldown",
		"booms_seen", "panics_seen",
	}
	for _, rawCountry := range countries {
		if cm, ok := rawCountry.(map[string]any); ok {
			for _, key := range anxietyKeys {
				delete(cm, key)
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy32.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 32.0: %v", err)
	}
	if loaded.Anxiety != nil {
		t.Errorf("legacy 32.0 save must not contain anxiety before Ensure: %+v", loaded.Anxiety)
	}
	loaded.EnsureAnxiety()
	if loaded.Anxiety == nil || !loaded.Anxiety.Enabled || loaded.Anxiety.CyclePhase == "" {
		t.Fatalf("EnsureAnxiety failed on legacy save: %+v", loaded.Anxiety)
	}
	lp := loaded.Countries[loaded.PlayerCountry]
	if !lp.AnxietyReady || lp.Sanitation <= 0 || lp.AnxietyCooldowns == nil {
		t.Errorf("player anxiety layer not initialized on migration: %+v", lp)
	}
	if !IsLoadableVersion("32.0") || !IsLoadableVersion("33.0") || IsLoadableVersion("11.0") {
		t.Errorf("version loadability wrong: 32.0=%v 33.0=%v 11.0=%v", IsLoadableVersion("32.0"), IsLoadableVersion("33.0"), IsLoadableVersion("11.0"))
	}
}
