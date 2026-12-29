package storage

import (
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesDivine38: аватар, заветы, творение, души и лжепророк
// (0.38 «Бог во плоти») переживают сохранение и загрузку.
func TestSaveLoadPreservesDivine38(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodModeWithOptions("great_goose", false, "second_coming")
	d := engine.Divine
	d.Faith = 1234
	d.FaithEarned = 900
	ids := engine.CountryIDs()
	engine.Time = 50
	d.Piety[ids[1]] = 50
	if _, err := engine.DescendAvatar(ids[0]); err != nil {
		t.Fatalf("DescendAvatar: %v", err)
	}
	if _, err := engine.SealDivineCovenant(ids[1], engine.DivineCovenantOffers(ids[1])[0].Kind); err != nil {
		t.Fatalf("SealDivineCovenant: %v", err)
	}
	d.Souls = 42.5
	d.SoulsEarned = 77.25
	d.ProdigiesSent = 2
	d.PeoplesCreated = 1
	d.LandConsecrated = 3
	d.RenamesDone = 1
	d.AvatarMiracles = 4
	d.AvatarMartyrdom = 1
	d.AvatarPersecutions = 2
	d.CovenantsFulfilled = 1
	d.CovenantsBroken = 1
	d.RivalChampionName = "Фома Лжесвет"
	d.RivalChampionCountryID = ids[2]
	d.RivalChampionDaysLeft = 33
	d.RivalChampionCooldown = 12
	d.RivalChampionsExposed = 2
	// Освящённая земля и аватар на карте.
	if tile := engine.CapitalTile(engine.Countries[ids[0]]); tile != nil {
		tile.DivineHoly = true
	}
	covKind := d.Covenants[0].Kind
	covCountry := d.Covenants[0].CountryID
	avatarHost := d.AvatarCountryID
	avatarQ, avatarR := d.AvatarTileQ, d.AvatarTileR
	avatarVisitedMax := d.AvatarVisitedMax

	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if !loaded.GodMode || loaded.Divine == nil {
		t.Fatal("god mode lost on load")
	}
	ld := loaded.Divine
	if !ld.AvatarActive || ld.AvatarCountryID != avatarHost || ld.AvatarTileQ != avatarQ || ld.AvatarTileR != avatarR || ld.AvatarVisitedMax != avatarVisitedMax {
		t.Errorf("avatar lost: active=%v host=%q tile=(%d;%d) max=%d", ld.AvatarActive, ld.AvatarCountryID, ld.AvatarTileQ, ld.AvatarTileR, ld.AvatarVisitedMax)
	}
	if ld.AvatarArrivedDay != 50 || ld.AvatarLastMoveDay != 50 || ld.AvatarDescents != 1 || len(ld.AvatarVisited) == 0 {
		t.Errorf("avatar counters lost: arrived=%d lastMove=%d descents=%d visited=%v", ld.AvatarArrivedDay, ld.AvatarLastMoveDay, ld.AvatarDescents, ld.AvatarVisited)
	}
	if len(ld.Covenants) != 1 || ld.Covenants[0].Kind != covKind || ld.Covenants[0].CountryID != covCountry || ld.Covenants[0].EndsDay != 110 {
		t.Errorf("covenants lost: %+v", ld.Covenants)
	}
	if ld.Souls != 42.5 || ld.SoulsEarned != 77.25 || ld.ProdigiesSent != 2 {
		t.Errorf("souls lost: souls=%v earned=%v prodigies=%d", ld.Souls, ld.SoulsEarned, ld.ProdigiesSent)
	}
	if ld.PeoplesCreated != 1 || ld.LandConsecrated != 3 || ld.RenamesDone != 1 {
		t.Errorf("creation counters lost: peoples=%d holy=%d renames=%d", ld.PeoplesCreated, ld.LandConsecrated, ld.RenamesDone)
	}
	if ld.AvatarMiracles != 4 || ld.AvatarMartyrdom != 1 || ld.AvatarPersecutions != 2 || ld.CovenantsFulfilled != 1 || ld.CovenantsBroken != 1 {
		t.Errorf("0.38 counters lost: %+v", ld)
	}
	if ld.RivalChampionName != "Фома Лжесвет" || ld.RivalChampionCountryID != ids[2] || ld.RivalChampionDaysLeft != 33 || ld.RivalChampionCooldown != 12 || ld.RivalChampionsExposed != 2 {
		t.Errorf("rival champion lost: name=%q country=%q days=%d cooldown=%d exposed=%d", ld.RivalChampionName, ld.RivalChampionCountryID, ld.RivalChampionDaysLeft, ld.RivalChampionCooldown, ld.RivalChampionsExposed)
	}
	if tile := loaded.CapitalTile(loaded.Countries[ids[0]]); tile == nil || !tile.DivineHoly {
		t.Errorf("divine holy tile lost: %+v", tile)
	}
	if loaded.Divine.Scenario != "second_coming" {
		t.Errorf("scenario lost: %q", loaded.Divine.Scenario)
	}
}

// TestLoadLegacyGodSaveWithout38Fields: сейв режима бога без полей 0.38
// открывается, а новые сущности просто пусты.
func TestLoadLegacyGodSaveWithout38Fields(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodMode("great_goose")
	engine.Divine.Faith = 321
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if !loaded.GodMode || loaded.Divine == nil {
		t.Fatal("god mode lost on load")
	}
	ld := loaded.Divine
	if ld.AvatarActive || ld.AvatarCountryID != "" || len(ld.Covenants) != 0 || ld.Souls != 0 || ld.RivalChampionCountryID != "" {
		t.Errorf("legacy save must have empty 0.38 state: %+v", ld)
	}
	if ld.AvatarTileQ != 0 || ld.AvatarTileR != 0 || ld.AvatarDescents != 0 || ld.PeoplesCreated != 0 || ld.ProdigiesSent != 0 {
		t.Errorf("legacy save counters not zero: %+v", ld)
	}
	if got := loaded.DivineAvatarInfo(); got.Active {
		t.Errorf("avatar must be inactive after legacy load: %+v", got)
	}
}
