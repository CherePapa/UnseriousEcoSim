package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesMedieval: «Крест, замок и чума» (0.24) переживает
// сохранение и загрузку вместе с чумой, ярмаркой и твердынями.
func TestSaveLoadPreservesMedieval(t *testing.T) {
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
	engine.EnsureMedievalAges()
	c := engine.Countries[engine.PlayerCountry]
	c.Era = simulation.EraMedieval
	engine.EnsureMedievalAge(c)
	c.MedievalStage = 3
	c.MedievalPoints = 87
	c.MedievalPath = "monks"
	c.MedievalKeeps = []string{"goose_castle", "plague_lazaret", "university"}
	c.MedievalTournamentCooldown = 11
	c.MedievalTournaments = 3
	c.MedievalFair = &simulation.MedievalFair{TargetID: engine.CountryIDs()[1], TargetName: "Сосед", DaysLeft: 4, Success: 71}
	c.MedievalFairsDone = 5
	c.MedievalFairsFailed = 2
	c.PlagueActive = true
	c.PlagueDays = 17
	c.PlagueQuarantine = 6
	c.PlagueQuarantined = true
	c.PlagueSeen = false
	c.PlagueDeaths = 1234
	c.PlagueSurvived = 0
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
	if lc == nil || !lc.MedievalReady {
		t.Fatal("medieval state lost on load")
	}
	if lc.MedievalStage != 3 || lc.MedievalPoints != 87 || lc.MedievalPath != "monks" {
		t.Errorf("medieval stage/points/path lost: %d/%d/%q", lc.MedievalStage, lc.MedievalPoints, lc.MedievalPath)
	}
	if len(lc.MedievalKeeps) != 3 || lc.MedievalTournaments != 3 || lc.MedievalTournamentCooldown != 11 {
		t.Errorf("medieval keeps/tournaments lost: %v tournaments=%d cd=%d", lc.MedievalKeeps, lc.MedievalTournaments, lc.MedievalTournamentCooldown)
	}
	if lc.MedievalFair == nil || lc.MedievalFair.TargetID != engine.CountryIDs()[1] || lc.MedievalFair.DaysLeft != 4 || lc.MedievalFair.Success != 71 {
		t.Errorf("medieval fair lost: %+v", lc.MedievalFair)
	}
	if lc.MedievalFairsDone != 5 || lc.MedievalFairsFailed != 2 {
		t.Errorf("medieval fair counters lost: %d/%d", lc.MedievalFairsDone, lc.MedievalFairsFailed)
	}
	if !lc.PlagueActive || lc.PlagueDays != 17 || lc.PlagueQuarantine != 6 || !lc.PlagueQuarantined || lc.PlagueDeaths != 1234 {
		t.Errorf("plague state lost: active=%v days=%d quarantine=%d used=%v deaths=%d",
			lc.PlagueActive, lc.PlagueDays, lc.PlagueQuarantine, lc.PlagueQuarantined, lc.PlagueDeaths)
	}
}

// TestLoadMigratesLegacy25Save: сейв 25.0 без средневековых полей загружается,
// а слой Средневековья оживает детерминированно.
func TestLoadMigratesLegacy25Save(t *testing.T) {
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
	// Одна страна уже в Раннем Новом времени — при миграции она должна
	// получить позднюю стадию Средневековья и не подхватить чуму.
	c := engine.Countries[engine.PlayerCountry]
	c.Era = simulation.EraEarlyModern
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
	obj["version"] = "25.0"
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if cobj, ok := v.(map[string]any); ok {
				for _, key := range []string{
					"medieval_ready", "medieval_stage", "medieval_points", "medieval_path",
					"medieval_keeps", "medieval_tournament_cooldown", "medieval_tournaments",
					"medieval_fair", "medieval_fairs_done", "medieval_fairs_failed",
					"plague_active", "plague_days", "plague_quarantine", "plague_quarantined",
					"plague_seen", "plague_deaths", "plague_survived",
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
	const legacyName = "ecosim_legacy25.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 25.0: %v", err)
	}
	lc := loaded.Countries[loaded.PlayerCountry]
	if lc == nil || lc.MedievalReady {
		t.Fatalf("legacy 25.0 should not have medieval layer before EnsureMedievalAges")
	}
	loaded.EnsureMedievalAges()
	if !lc.MedievalReady {
		t.Error("medieval layer did not initialize on legacy save")
	}
	if lc.MedievalStage != 3 {
		t.Errorf("post-medieval legacy save must have stage 3, got %d", lc.MedievalStage)
	}
	if lc.PlagueActive || !lc.PlagueSeen {
		t.Errorf("post-medieval legacy save must not get the plague: active=%v seen=%v", lc.PlagueActive, lc.PlagueSeen)
	}
}
