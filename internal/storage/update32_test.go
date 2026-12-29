package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesArena: «Мировая арена» (0.32) сохраняется и загружается
// вместе с великими державами, сферами, кризисом, мировой войной и счётчиками.
func TestSaveLoadPreservesArena(t *testing.T) {
	if CurrentVersion != "34.0" {
		t.Fatalf("CurrentVersion = %q, want 34.0", CurrentVersion)
	}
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
	engine.EnsureArena()
	player := engine.Countries[engine.PlayerCountry]
	player.Era = simulation.EraIndustrial
	engine.EnsureIndustrialAge(player)
	engine.Time = 320
	a := engine.Arena
	a.Tension = 73.5
	a.NextCrisisDay = 350
	a.LastCrisisDay = 300
	a.CrisisSeq = 3
	a.Crises = 3
	a.ResolvedCrises = 2
	a.CrisisHistory = []string{"День 100: «Гусиный пролив» — компромисс", "День 300: «Спор за рынки» — твёрдая позиция"}
	a.WorldWars = 1
	a.WorldWarActive = true
	a.WorldWar = &simulation.WorldWarState{StartedAt: 310, LeaderA: ids[0], LeaderB: ids[1], CampA: []string{ids[0], ids[2]}, CampB: []string{ids[1], ids[3]}}
	a.LastWorldWarDay = 310
	a.Summits = 2
	a.LastSummitDay = 280
	a.TensionHistory = []float64{20, 45.5, 73.5}
	a.Claims = []*simulation.ImperialClaim{
		{OwnerID: ids[0], TargetID: ids[5], Since: 250, Influence: 46.5},
		{OwnerID: ids[0], TargetID: ids[6], Since: 260, Influence: 100, Consolidated: true, ConsolidatedDay: 300},
	}
	a.PendingCrisis = &simulation.ArenaCrisis{
		ID: "crisis-3", Title: "Таможенная война", Text: "Текст кризиса", Flavor: "Флавор",
		CountryA: ids[0], CountryB: ids[1], TargetID: ids[5],
		DaysLeft: 6, TensionGain: 10, StartedDay: 315,
	}
	player.ArenaReady = true
	player.ArenaSpheres = 1
	player.ArenaCrisesHandled = 2
	player.ArenaHardline = 1
	player.ArenaCompromises = 1
	player.ArenaSummitsHeld = 2
	player.ArenaClaimsMade = 2
	player.ArenaClaimCooldown = 7
	player.ArenaSummitCooldown = 11

	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	la := loaded.Arena
	if la == nil || !la.Enabled {
		t.Fatalf("arena lost on load: %+v", la)
	}
	if la.Tension != 73.5 || la.NextCrisisDay != 350 || la.CrisisSeq != 3 || la.Crises != 3 || la.ResolvedCrises != 2 || la.WorldWars != 1 || !la.WorldWarActive || la.Summits != 2 {
		t.Errorf("arena core lost: %+v", la)
	}
	if len(la.GreatPowers) != simulation.ArenaGreatPowerCount || la.Hegemon == "" {
		t.Errorf("great powers lost: %+v / %q", la.GreatPowers, la.Hegemon)
	}
	if len(la.Claims) != 2 || la.Claims[0].TargetID != ids[5] || la.Claims[0].Influence != 46.5 || !la.Claims[1].Consolidated || la.Claims[1].ConsolidatedDay != 300 {
		t.Errorf("claims lost: %+v", la.Claims)
	}
	if la.WorldWar == nil || la.WorldWar.LeaderA != ids[0] || la.WorldWar.LeaderB != ids[1] || len(la.WorldWar.CampA) != 2 || len(la.WorldWar.CampB) != 2 {
		t.Errorf("world war lost: %+v", la.WorldWar)
	}
	if la.PendingCrisis == nil || la.PendingCrisis.ID != "crisis-3" || la.PendingCrisis.Title != "Таможенная война" || la.PendingCrisis.DaysLeft != 6 || la.PendingCrisis.TargetID != ids[5] {
		t.Errorf("pending crisis lost: %+v", la.PendingCrisis)
	}
	if len(la.CrisisHistory) != 2 || len(la.TensionHistory) != 3 || la.TensionHistory[2] != 73.5 {
		t.Errorf("arena history lost: %v / %v", la.CrisisHistory, la.TensionHistory)
	}
	lp := loaded.Countries[engine.PlayerCountry]
	if lp == nil || !lp.ArenaReady || lp.ArenaSpheres != 1 || lp.ArenaCrisesHandled != 2 || lp.ArenaHardline != 1 || lp.ArenaCompromises != 1 || lp.ArenaSummitsHeld != 2 || lp.ArenaClaimsMade != 2 || lp.ArenaClaimCooldown != 7 || lp.ArenaSummitCooldown != 11 {
		t.Errorf("arena country counters lost: %+v", lp)
	}
}

// TestLoadMigratesLegacy33Save: сейв 33.0 без полей «Мировой арены» загружается,
// а EnsureArena включает слой детерминированно.
func TestLoadMigratesLegacy33Save(t *testing.T) {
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
	engine.EnsureArena()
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
	obj["version"] = "33.0"
	delete(obj, "arena")
	countries, _ := obj["countries"].(map[string]any)
	arenaKeys := []string{
		"arena_ready", "arena_crises_handled", "arena_hardline", "arena_compromises",
		"arena_summits_held", "arena_spheres", "arena_claims_made", "arena_claim_cooldown",
		"arena_summit_cooldown",
	}
	for _, rawCountry := range countries {
		if cm, ok := rawCountry.(map[string]any); ok {
			for _, key := range arenaKeys {
				delete(cm, key)
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy33.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 33.0: %v", err)
	}
	if loaded.Arena != nil {
		t.Errorf("legacy 33.0 save must not contain arena before Ensure: %+v", loaded.Arena)
	}
	loaded.EnsureArena()
	if loaded.Arena == nil || !loaded.Arena.Enabled || loaded.Arena.Tension <= 0 || len(loaded.Arena.GreatPowers) != simulation.ArenaGreatPowerCount {
		t.Fatalf("EnsureArena failed on legacy save: %+v", loaded.Arena)
	}
	lp := loaded.Countries[loaded.PlayerCountry]
	if !lp.ArenaReady {
		t.Error("player arena layer not initialized on migration")
	}
	if !IsLoadableVersion("33.0") || !IsLoadableVersion("34.0") || IsLoadableVersion("11.0") {
		t.Errorf("version loadability wrong: 33.0=%v 34.0=%v 11.0=%v", IsLoadableVersion("33.0"), IsLoadableVersion("34.0"), IsLoadableVersion("11.0"))
	}
}
