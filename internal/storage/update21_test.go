package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesTribeProgress (0.21): поручения племён, клятвы и
// счётчики «Племён и союзов» переживают сохранение и загрузку, а старый сейв
// без этих полей открывается как раньше.
func TestSaveLoadPreservesTribeProgress(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	player := engine.Countries[engine.PlayerCountry]
	var tile *simulation.Tile
	for _, tl := range engine.World.Tiles {
		if tl != nil && tl.Tribe != nil {
			tile = tl
			break
		}
	}
	if tile == nil {
		t.Fatal("no tribe tiles")
	}
	tr := tile.Tribe
	tr.QuestDone = map[string]int{player.ID: 2}
	tr.Pledged = []string{player.ID}
	player.TribeQuestsDone = 2
	player.TribePledges = 1
	player.TribeGreatPledges = 1
	player.TribeWins = 4
	player.TribeGifts = []string{"clay_masters", "bone_carvers"}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	lc := loaded.Countries[engine.PlayerCountry]
	if lc == nil {
		t.Fatal("player country lost")
	}
	if lc.TribeQuestsDone != 2 || lc.TribePledges != 1 || lc.TribeGreatPledges != 1 || lc.TribeWins != 4 {
		t.Errorf("country tribe counters lost: %+v", lc)
	}
	if len(lc.TribeGifts) != 2 {
		t.Errorf("tribe gifts lost: %v", lc.TribeGifts)
	}
	loadedTile := loaded.World.TileAt(tile.Q, tile.R)
	if loadedTile == nil || loadedTile.Tribe == nil {
		t.Fatal("tribe tile lost")
	}
	if loadedTile.Tribe.QuestDone[player.ID] != 2 || len(loadedTile.Tribe.Pledged) != 1 || loadedTile.Tribe.Pledged[0] != player.ID {
		t.Errorf("tribe progress lost: quests=%v pledged=%v", loadedTile.Tribe.QuestDone, loadedTile.Tribe.Pledged)
	}

	// Сейв без новых полей (24.0 до 0.21) загружается без ошибок.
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
				delete(c, "tribe_quests_done")
				delete(c, "tribe_pledges")
				delete(c, "tribe_great_pledges")
				delete(c, "tribe_wins")
			}
		}
	}
	if tiles, ok := obj["world"].(map[string]any); ok {
		if list, ok := tiles["tiles"].([]any); ok {
			for _, v := range list {
				tileObj, ok := v.(map[string]any)
				if !ok {
					continue
				}
				if trObj, ok := tileObj["tribe"].(map[string]any); ok {
					delete(trObj, "quest_done")
					delete(trObj, "pledged")
				}
			}
		}
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy24_notribe.json"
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
