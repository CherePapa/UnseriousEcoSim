package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesLastEvents (0.18): память советника о недавних событиях
// переживает сохранение и загрузку, а старый сейв без неё открывается.
func TestSaveLoadPreservesLastEvents(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	player := engine.Countries[engine.PlayerCountry]
	player.LastEvents = map[string]int{"Нефтяной пожар": 12, "Ревизор с проверкой": 33}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	lc := loaded.Countries[engine.PlayerCountry]
	if lc == nil || lc.LastEvents["Нефтяной пожар"] != 12 || lc.LastEvents["Ревизор с проверкой"] != 33 {
		t.Errorf("last events lost on load: %+v", lc.LastEvents)
	}

	// Сейв без поля last_events (24.0 до 0.18) загружается как раньше.
	raw, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read save: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if countries, ok := obj["countries"].(map[string]any); ok {
		for _, v := range countries {
			if c, ok := v.(map[string]any); ok {
				delete(c, "last_events")
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy24_noevents.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	legacy, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy: %v", err)
	}
	if c := legacy.Countries[legacy.PlayerCountry]; c == nil {
		t.Fatal("legacy save lost player country")
	}
}
