package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesEarlyModern: «Порох и типографии» (0.26) переживает
// сохранение и загрузку вместе с институтами, займом, экспедицией и ересью.
func TestSaveLoadPreservesEarlyModern(t *testing.T) {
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
	engine.EnsureEarlyModernAges()
	c := engine.Countries[engine.PlayerCountry]
	c.Era = simulation.EraEarlyModern
	engine.EnsureEarlyModernAge(c)
	c.EarlyModernStage = 2
	c.EarlyModernPoints = 77
	c.EarlyModernPath = "scientific"
	c.EarlyModernInstitutions = []string{"observatory", "academy", "printing_house"}
	c.EarlyModernLoanCooldown = 14
	c.EarlyModernLoans = 3
	c.EarlyModernExpedition = &simulation.EarlyModernExpedition{DaysLeft: 6, Success: 72}
	c.EarlyModernExpeditionsDone = 4
	c.EarlyModernExpeditionsFailed = 1
	c.Heresy = 44.5
	c.HeresyStance = "tolerate"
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
	if lc == nil || !lc.EarlyModernReady {
		t.Fatal("early modern state lost on load")
	}
	if lc.EarlyModernStage != 2 || lc.EarlyModernPoints != 77 || lc.EarlyModernPath != "scientific" {
		t.Errorf("early modern stage/points/path lost: %d/%d/%q", lc.EarlyModernStage, lc.EarlyModernPoints, lc.EarlyModernPath)
	}
	if len(lc.EarlyModernInstitutions) != 3 || lc.EarlyModernLoans != 3 || lc.EarlyModernLoanCooldown != 14 {
		t.Errorf("institutions/loans lost: %v loans=%d cd=%d", lc.EarlyModernInstitutions, lc.EarlyModernLoans, lc.EarlyModernLoanCooldown)
	}
	if lc.EarlyModernExpedition == nil || lc.EarlyModernExpedition.DaysLeft != 6 || lc.EarlyModernExpedition.Success != 72 {
		t.Errorf("expedition lost: %+v", lc.EarlyModernExpedition)
	}
	if lc.EarlyModernExpeditionsDone != 4 || lc.EarlyModernExpeditionsFailed != 1 {
		t.Errorf("expedition counters lost: %d/%d", lc.EarlyModernExpeditionsDone, lc.EarlyModernExpeditionsFailed)
	}
	if lc.Heresy != 44.5 || lc.HeresyStance != "tolerate" {
		t.Errorf("heresy lost: %v %q", lc.Heresy, lc.HeresyStance)
	}
}

// TestLoadMigratesLegacy27Save: сейв 27.0 без полей Раннего Нового времени
// загружается, а слой оживает детерминированно.
func TestLoadMigratesLegacy27Save(t *testing.T) {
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
	c := engine.Countries[engine.PlayerCountry]
	c.Era = simulation.EraIndustrial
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
	obj["version"] = "27.0"
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if cobj, ok := v.(map[string]any); ok {
				for _, key := range []string{
					"early_modern_ready", "early_modern_stage", "early_modern_points", "early_modern_path",
					"early_modern_institutions", "early_modern_loan_cooldown", "early_modern_loans",
					"early_modern_expedition", "early_modern_expeditions_done", "early_modern_expeditions_failed",
					"heresy", "heresy_stance",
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
	const legacyName = "ecosim_legacy27.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 27.0: %v", err)
	}
	lc := loaded.Countries[loaded.PlayerCountry]
	if lc == nil || lc.EarlyModernReady {
		t.Fatalf("legacy 27.0 should not have early modern layer before EnsureEarlyModernAges")
	}
	loaded.EnsureEarlyModernAges()
	if !lc.EarlyModernReady {
		t.Error("early modern layer did not initialize on legacy save")
	}
	if lc.EarlyModernStage != 3 {
		t.Errorf("post-early-modern legacy save must have stage 3, got %d", lc.EarlyModernStage)
	}
	if lc.EarlyModernExpedition != nil {
		t.Errorf("post-early-modern legacy save must not have active expedition: %+v", lc.EarlyModernExpedition)
	}
}
