package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesGodMode (0.23): режим бога и DivineState переживают
// сохранение/загрузку, а метаданные сейва помечают его как «Мир богов».
func TestSaveLoadPreservesGodMode(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodMode("thunderer")
	d := engine.Divine
	d.Faith = 321.5
	d.FaithEarned = 777
	d.MiraclesCast = 4
	d.CursesCast = 2
	d.WarsEnded = 1
	d.Cooldowns["harvest"] = 7
	ids := engine.CountryIDs()
	d.Piety[ids[0]] = 88.5
	d.UsedPowers["harvest"] = true
	d.CommandmentsDone = []string{"first_light"}
	d.History = []simulation.DivineAct{{Day: 5, PowerID: "harvest", Title: "Хлеб насущный", Text: "Тестовое деяние"}}
	engine.Time = 12

	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	metas, err := store.ListSaveInfos()
	if err != nil {
		t.Fatalf("ListSaveInfos: %v", err)
	}
	found := false
	for _, m := range metas {
		if m.FileName == name {
			found = true
			if !m.GodMode || m.PlayerName != "Мир богов" || m.Era != "Режим бога" || !m.Valid || m.Version != CurrentVersion {
				t.Errorf("god save meta wrong: %+v", m)
			}
		}
	}
	if !found {
		t.Fatalf("save %q not in ListSaveInfos", name)
	}

	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if !loaded.GodMode || loaded.PlayerCountry != simulation.GodCountryID {
		t.Fatalf("god mode lost on load: god=%v player=%q", loaded.GodMode, loaded.PlayerCountry)
	}
	if loaded.Divine == nil {
		t.Fatal("divine state lost on load")
	}
	ld := loaded.Divine
	if ld.Deity != "thunderer" || ld.Faith != 321.5 || ld.FaithEarned != 777 || ld.MiraclesCast != 4 || ld.CursesCast != 2 || ld.WarsEnded != 1 {
		t.Errorf("divine fields lost: %+v", ld)
	}
	if ld.Cooldowns["harvest"] != 7 || !ld.UsedPowers["harvest"] || len(ld.CommandmentsDone) != 1 || ld.CommandmentsDone[0] != "first_light" {
		t.Errorf("divine maps/slices lost: %+v", ld)
	}
	if len(ld.History) != 1 || ld.History[0].PowerID != "harvest" || ld.History[0].Text != "Тестовое деяние" {
		t.Errorf("divine history lost: %+v", ld.History)
	}
	if ld.Piety[ids[0]] != 88.5 {
		t.Errorf("piety lost: %v", ld.Piety[ids[0]])
	}
	if len(loaded.Countries) != 10 {
		t.Errorf("countries lost: %d", len(loaded.Countries))
	}
	if winner, _ := loaded.Victory(); winner != "" {
		t.Errorf("loaded god mode must not trigger victory: %q", winner)
	}

	// Нормальный сейв не помечается режимом бога.
	normal := simulation.NewEngine(77)
	normal.PlayerCountry = normal.CountryIDs()[0]
	normalName, err := store.SaveGame(normal)
	if err != nil {
		t.Fatalf("SaveGame normal: %v", err)
	}
	normalLoaded, err := store.LoadGame(normalName)
	if err != nil {
		t.Fatalf("LoadGame normal: %v", err)
	}
	if normalLoaded.GodMode || normalLoaded.Divine != nil || normalLoaded.PlayerCountry == simulation.GodCountryID {
		t.Errorf("normal save must not become god mode: god=%v divine=%v player=%q", normalLoaded.GodMode, normalLoaded.Divine, normalLoaded.PlayerCountry)
	}

	// Старый сейв 24.0 без god_mode/divine (как обычная партия) загружается.
	raw, err := os.ReadFile(filepath.Join(dir, normalName))
	if err != nil {
		t.Fatalf("read normal save: %v", err)
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	obj["version"] = "24.0"
	delete(obj, "god_mode")
	delete(obj, "divine")
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy24_nogod.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	legacy, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 24.0: %v", err)
	}
	if legacy.GodMode || legacy.Divine != nil {
		t.Errorf("legacy 24.0 save must load as normal game: god=%v divine=%v", legacy.GodMode, legacy.Divine)
	}
	if legacy.PlayerCountry == "" || legacy.PlayerCountry == simulation.GodCountryID {
		t.Errorf("legacy 24.0 player country wrong: %q", legacy.PlayerCountry)
	}
}
