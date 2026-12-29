package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSaveLoadPreservesDivine25: молитвы, ропот, заслуги и счётчики 0.25
// переживают сохранение и загрузку режима бога.
func TestSaveLoadPreservesDivine25(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodMode("chaos")
	d := engine.Divine
	ids := engine.CountryIDs()
	d.Faith = 512.5
	d.FaithEarned = 900.5
	d.MiraclesCast = 7
	d.CursesCast = 3
	d.WarsEnded = 2
	d.Cooldowns["harvest"] = 9
	d.Piety[ids[0]] = 61.5
	d.UsedPowers["harvest"] = true
	d.PowerCasts["harvest"] = 4
	d.PowerCasts["locusts"] = 2
	d.CommandmentsDone = []string{"first_light"}
	d.Wrath = 42.5
	d.WrathPeak = 77
	d.PrayersAnswered = 5
	d.PrayersIgnored = 2
	d.FeatsDone = []string{"first_miracle", "heard_prayers"}
	d.PlaguesHealed = 2
	d.EndingsSeen = []string{"golden_age"}
	d.LastPrayerDay = 40
	d.Prayers = []simulation.DivinePrayer{
		{
			ID: "prayer-40-0", CountryID: ids[0], CountryName: "Тестовая страна",
			Need: "harvest", PowerID: "harvest", Title: "Хлеба насущного!",
			Text: "В стране не хватает хлеба.", Flavor: "«Пошли нам хлеба».",
			Q: 1, R: 2, CreatedDay: 40, ExpiresDay: 70, RewardFaith: 15, PenaltyPiety: 4,
		},
		{
			ID: "prayer-40-1", CountryID: ids[1], CountryName: "Соседняя страна",
			TargetCountryID: ids[2], TargetName: "Враг",
			Need: "vengeance", PowerID: "eclipse", Title: "Покарай врага!",
			Text: "Страна просит покарать врага.", Q: 3, R: 4,
			CreatedDay: 40, ExpiresDay: 70, RewardFaith: 18, PenaltyPiety: 4,
		},
	}
	engine.Time = 45

	name, err := store.SaveGame(engine)
	if err != nil {
		t.Fatalf("SaveGame: %v", err)
	}
	loaded, err := store.LoadGame(name)
	if err != nil {
		t.Fatalf("LoadGame: %v", err)
	}
	if !loaded.GodMode || loaded.Divine == nil {
		t.Fatalf("god mode or divine state lost on load")
	}
	ld := loaded.Divine
	if ld.Wrath != 42.5 || ld.WrathPeak != 77 || ld.PrayersAnswered != 5 || ld.PrayersIgnored != 2 || ld.PlaguesHealed != 2 {
		t.Errorf("wrath/prayer/plague counters lost: wrath=%v peak=%d answered=%d ignored=%d healed=%d",
			ld.Wrath, ld.WrathPeak, ld.PrayersAnswered, ld.PrayersIgnored, ld.PlaguesHealed)
	}
	if ld.LastPrayerDay != 40 || len(ld.Prayers) != 2 {
		t.Fatalf("prayers lost: lastDay=%d len=%d", ld.LastPrayerDay, len(ld.Prayers))
	}
	p0, p1 := ld.Prayers[0], ld.Prayers[1]
	if p0.ID != "prayer-40-0" || p0.CountryID != ids[0] || p0.PowerID != "harvest" || p0.Title != "Хлеба насущного!" ||
		p0.Q != 1 || p0.R != 2 || p0.CreatedDay != 40 || p0.ExpiresDay != 70 || p0.RewardFaith != 15 || p0.PenaltyPiety != 4 {
		t.Errorf("prayer 0 lost fields: %+v", p0)
	}
	if p1.TargetCountryID != ids[2] || p1.TargetName != "Враг" || p1.Need != "vengeance" || p1.PowerID != "eclipse" || p1.Q != 3 || p1.R != 4 {
		t.Errorf("prayer 1 lost fields: %+v", p1)
	}
	if len(ld.FeatsDone) != 2 || ld.FeatsDone[0] != "first_miracle" || ld.FeatsDone[1] != "heard_prayers" {
		t.Errorf("feats lost: %v", ld.FeatsDone)
	}
	if len(ld.EndingsSeen) != 1 || ld.EndingsSeen[0] != "golden_age" {
		t.Errorf("endings seen lost: %v", ld.EndingsSeen)
	}
	if ld.PowerCasts["harvest"] != 4 || ld.PowerCasts["locusts"] != 2 {
		t.Errorf("power casts lost: %v", ld.PowerCasts)
	}
	// Загруженный мир с молитвами продолжает жить без паники.
	loaded.Tick()
	if loaded.Divine == nil || loaded.Divine.Wrath >= 42.5 {
		t.Errorf("wrath must decay on tick after load, got %v", loaded.Divine.Wrath)
	}
}

// TestLoadMigratesLegacy26GodSave: сейв режима бога 26.0 без полей 0.25
// загружается, а EnsureDivine дополняет его пустыми картами.
func TestLoadMigratesLegacy26GodSave(t *testing.T) {
	dir := t.TempDir()
	store, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	engine := simulation.NewEngineWithCountries(2026, 10)
	engine.EnableGodMode("great_goose")
	engine.Divine.Faith = 123
	engine.Divine.FaithEarned = 456
	engine.Time = 9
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
	obj["version"] = "26.0"
	if div, ok := obj["divine"].(map[string]any); ok {
		for _, key := range []string{
			"prayers", "last_prayer_day", "prayers_answered", "prayers_ignored",
			"wrath", "wrath_peak", "feats_done", "plagues_healed", "endings_seen", "power_casts",
		} {
			delete(div, key)
		}
	} else {
		t.Fatalf("divine object missing in god save")
	}
	legacyRaw, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	const legacyName = "ecosim_legacy26_god.json"
	if err := os.WriteFile(filepath.Join(dir, legacyName), legacyRaw, 0o644); err != nil {
		t.Fatalf("write legacy: %v", err)
	}
	loaded, err := store.LoadGame(legacyName)
	if err != nil {
		t.Fatalf("LoadGame legacy 26.0: %v", err)
	}
	if !loaded.GodMode || loaded.Divine == nil {
		t.Fatalf("legacy god save lost god mode: god=%v divine=%v", loaded.GodMode, loaded.Divine)
	}
	d := loaded.Divine
	if d.Deity != "great_goose" || d.Faith != 123 || d.FaithEarned != 456 {
		t.Errorf("legacy divine fields lost: %+v", d)
	}
	if d.Wrath != 0 || d.WrathPeak != 0 || len(d.Prayers) != 0 || len(d.FeatsDone) != 0 || d.PowerCasts == nil {
		t.Errorf("legacy divine defaults wrong: wrath=%v peak=%d prayers=%d feats=%v casts=%v",
			d.Wrath, d.WrathPeak, len(d.Prayers), d.FeatsDone, d.PowerCasts)
	}
	if loaded.PlayerCountry != simulation.GodCountryID {
		t.Errorf("legacy god save player country = %q", loaded.PlayerCountry)
	}
	// После загрузки старый сейв продолжает тикать и получает новые молитвы.
	for i := 0; i < 6; i++ {
		loaded.Tick()
	}
	if loaded.Divine.Wrath < 0 || loaded.Divine.Wrath > 100 {
		t.Errorf("wrath out of range after ticking legacy save: %v", loaded.Divine.Wrath)
	}
}
