package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesProvidence: «Знамения небес» (0.29) переживают
// сохранение и загрузку вместе с историей и ожидающим окном игрока.
func TestSaveLoadPreservesProvidence(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureProvidence()
	engine.Time = 35
	p := engine.Providence
	p.LastActDay = 30
	p.Acts = 3
	p.Blessings = 1
	p.Curses = 1
	p.WorldActs = 1
	act := simulation.ProvidenceAct{
		Day: 30, EventID: "manna", Title: "Манна небесная", Kind: "blessing",
		TargetID: engine.PlayerCountry, TargetName: "Родная страна",
		Text: "Небеса щедро осыпали страну зерном.", Effects: "пшеница +60, смех +4",
		Flavor: "«Хлеб наш насущный»", ForPlayer: true,
	}
	p.History = []simulation.ProvidenceAct{act}
	p.Pending = &act
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.Providence == nil || !loaded.Providence.Enabled {
		t.Fatalf("providence lost on load: %+v", loaded.Providence)
	}
	lp := loaded.Providence
	if lp.LastActDay != 30 || lp.Acts != 3 || lp.Blessings != 1 || lp.Curses != 1 || lp.WorldActs != 1 {
		t.Errorf("providence counters lost: %+v", lp)
	}
	if len(lp.History) != 1 || lp.History[0].EventID != "manna" || lp.History[0].Effects != "пшеница +60, смех +4" || !lp.History[0].ForPlayer {
		t.Errorf("providence history lost: %+v", lp.History)
	}
	if lp.Pending == nil || lp.Pending.Title != "Манна небесная" || lp.Pending.TargetName != "Родная страна" || lp.Pending.Flavor == "" {
		t.Errorf("providence pending lost: %+v", lp.Pending)
	}
	loaded.AcknowledgeProvidence()
	if loaded.Providence.Pending != nil {
		t.Error("pending must clear after acknowledge")
	}
}

// TestLoadMigratesLegacy30Save: сейв 30.0 без Провидения загружается,
// а EnsureProvidence включает нейтрального бога детерминированно.
func TestLoadMigratesLegacy30Save(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngine(2026)
	engine.PlayerCountry = engine.CountryIDs()[0]
	engine.EnsureProvidence()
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
		t.Fatalf("unmarshal: %v", err)
	}
	obj["version"] = "30.0"
	delete(obj, "providence")
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy30.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 30.0: %v", err)
	}
	if loaded.Providence != nil {
		t.Errorf("legacy 30.0 must not have providence before EnsureProvidence: %+v", loaded.Providence)
	}
	loaded.EnsureProvidence()
	if loaded.Providence == nil || !loaded.Providence.Enabled {
		t.Fatal("EnsureProvidence must enable providence on legacy save")
	}
	// Наследие не ломает детерминизм: 40 дней тикают без паники.
	for i := 0; i < 40; i++ {
		loaded.Tick()
	}
	if loaded.Providence.Acts == 0 {
		t.Error("legacy save with providence should eventually receive a sign")
	}
}

// TestGodSaveKeepsNoProvidence: в режиме бога нейтральное Провидение не пишется.
func TestGodSaveKeepsNoProvidence(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodMode("great_goose")
	engine.EnsureProvidence()
	if engine.Providence != nil {
		t.Fatalf("god mode must not enable providence")
	}
	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if loaded.Providence != nil {
		t.Errorf("loaded god save must not have providence: %+v", loaded.Providence)
	}
}
