package storage

import (
	"reflect"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesResearchQueue39 (0.39): очередь исследований сохраняется
// в сейве и восстанавливается после загрузки.
func TestSaveLoadPreservesResearchQueue39(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 6)
	pid := engine.CountryIDs()[0]
	c := engine.Countries[pid]
	want := []string{"pottery", "dog_taming", "clan_order"}
	c.Research = "fire"
	c.ResearchQueue = append([]string(nil), want...)
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	got := loaded.Countries[pid]
	if got == nil {
		t.Fatalf("country %s missing after load", pid)
	}
	if !reflect.DeepEqual(got.ResearchQueue, want) {
		t.Errorf("research queue after load = %v, want %v", got.ResearchQueue, want)
	}
	if got.Research != "fire" {
		t.Errorf("research after load = %q, want fire", got.Research)
	}
}
