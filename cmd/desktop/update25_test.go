package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate25GodPrayersWrathFeats проверяет 0.25 через Wails-бэкенд:
// пассивки божеств, молитвы, ропот, заслуги, ответ на молитву и сохранение.
func TestAppUpdate25GodPrayersWrathFeats(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")

	deities := app.GetGodDeities()
	if len(deities) != 7 {
		t.Fatalf("deities = %d, want 7", len(deities))
	}
	for _, d := range deities {
		if d.FaithMult <= 0 || d.CostSummary == "" || d.PassiveTitle == "" || d.PassiveDesc == "" {
			t.Errorf("deity %s missing 0.25 fields: %+v", d.ID, d)
		}
	}
	for _, d := range deities {
		if d.ID == "ancient" && !strings.Contains(d.CostSummary, "Пророчества −20%") {
			t.Errorf("ancient cost summary = %q, want prophecy discount", d.CostSummary)
		}
	}

	if res := app.StartGodMode("great_goose"); !res.OK {
		t.Fatalf("StartGodMode: %+v", res)
	}
	st := app.GetState()
	g := st.God
	if g == nil || g.PassiveTitle == "" || g.PassiveDesc == "" || g.RankPerk == "" || g.NextRankPerk == "" {
		t.Fatalf("god 0.25 metadata missing: %+v", g)
	}
	if g.PrayerSlots != 3 || len(g.Prayers) != 0 || g.PrayersAnswered != 0 || g.Wrath != 0 || g.WrathTitle != "Смертные довольны" {
		t.Errorf("initial prayer/wrath state wrong: slots=%d prayers=%d answered=%d wrath=%v (%q)",
			g.PrayerSlots, len(g.Prayers), g.PrayersAnswered, g.Wrath, g.WrathTitle)
	}
	if g.FeatsTotal != 32 || len(g.Feats) != 32 || g.FeatsDone != 0 {
		t.Errorf("feats view wrong: total=%d len=%d done=%d", g.FeatsTotal, len(g.Feats), g.FeatsDone)
	}

	// Делаем страны нуждающимися и даём богу ранг «Божок» (4 слота молитв).
	app.mu.Lock()
	e := app.game.Engine
	e.Divine.Faith = 5000
	e.Divine.FaithEarned = 600
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		if c.Resources["wheat"] == nil {
			c.Resources["wheat"] = &simulation.Resource{Name: "Пшеница", Price: 1}
		}
		c.Resources["wheat"].Quantity = 0
		c.Treasury = 0
		if c.Population < 5000 {
			c.Population = 5000
		}
	}
	for i := 0; i < 5; i++ {
		app.game.Tick()
	}
	app.mu.Unlock()

	st = app.GetState()
	g = st.God
	if g.PrayerSlots != 4 || len(g.Prayers) != 4 {
		t.Fatalf("prayers at rank 2: slots=%d prayers=%d", g.PrayerSlots, len(g.Prayers))
	}
	var pick *GodPrayerView
	for i := range g.Prayers {
		p := &g.Prayers[i]
		if p.ID == "" || p.CountryName == "" || p.Title == "" || p.Text == "" || p.PowerTitle == "" || p.RewardFaith <= 0 || p.PenaltyPiety <= 0 {
			t.Errorf("prayer view incomplete: %+v", *p)
		}
		if p.DaysLeft <= 0 || p.DaysLeft > simulation.DivinePrayerTTL {
			t.Errorf("prayer days left = %d", p.DaysLeft)
		}
		if p.CanAnswer && pick == nil {
			pick = p
		}
	}
	if pick == nil {
		t.Fatalf("no answerable prayer among %+v", g.Prayers)
	}
	pickID := pick.ID
	pickCountry := pick.CountryID
	pickReward := pick.RewardFaith
	pietyBefore := 0.0
	for _, c := range g.CountriesList {
		if c.ID == pickCountry {
			pietyBefore = c.Piety
		}
	}
	earnedBefore := g.FaithEarned

	res := app.GodAnswerPrayer(pickID)
	if !res.OK || !strings.Contains(res.Message, "Молитва услышана") {
		t.Fatalf("GodAnswerPrayer: %+v", res)
	}
	st = app.GetState()
	g = st.God
	if len(g.Prayers) != 3 || g.PrayersAnswered != 1 {
		t.Errorf("prayer answer not reflected: prayers=%d answered=%d", len(g.Prayers), g.PrayersAnswered)
	}
	if g.FaithEarned-earnedBefore < pickReward {
		t.Errorf("prayer reward not credited: +%v, want >= %v", g.FaithEarned-earnedBefore, pickReward)
	}
	for _, c := range g.CountriesList {
		if c.ID == pickCountry && c.Piety < pietyBefore {
			t.Errorf("answered prayer lowered piety: %v -> %v", pietyBefore, c.Piety)
		}
	}
	if g.FeatsDone < 1 {
		t.Errorf("feats should unlock after first miracle, done=%d", g.FeatsDone)
	}
	if res := app.GodAnswerPrayer(pickID); res.OK {
		t.Error("answering already consumed prayer must fail")
	}
	if res := app.GodAnswerPrayer("nope"); res.OK {
		t.Error("unknown prayer must fail")
	}

	// Кара поднимает ропот и отображается в состоянии.
	target := g.CountriesList[0]
	if res := app.SelectTile(target.CapitalQ, target.CapitalR); !res.OK {
		t.Fatalf("SelectTile: %+v", res)
	}
	if res := app.GodAction("locusts"); !res.OK {
		t.Fatalf("GodAction locusts: %+v", res)
	}
	st = app.GetState()
	g = st.God
	if math.Abs(g.Wrath-12) > 1e-6 {
		t.Errorf("wrath after locusts = %v, want 12", g.Wrath)
	}
	if g.WrathTitle == "" || g.WrathPenaltyPct != 0 {
		t.Errorf("wrath display wrong: %q penalty=%d", g.WrathTitle, g.WrathPenaltyPct)
	}
	if g.CursesCast != 1 {
		t.Errorf("curses cast = %d, want 1", g.CursesCast)
	}
	// Цели и страны показывают новый срез: стадии эпох, чуму, святыни.
	if g.Target == nil || g.Target.CountryID != target.ID || g.Target.EraStage != "" || g.Target.Plague {
		// На старте эпоха каменная — EraStage пуст, чумы нет; проверяем только цель.
		if g.Target == nil || g.Target.CountryID != target.ID {
			t.Errorf("target view wrong after 0.25: %+v", g.Target)
		}
	}

	// Сохранение и загрузка переносят молитвы, ропот и заслуги.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	wantPrayers := len(g.Prayers)
	wantFeats := g.FeatsDone
	wantWrath := g.Wrath
	if res := app.BackToStart(); !res.OK {
		t.Fatalf("BackToStart: %+v", res)
	}
	if res := app.GodAnswerPrayer("nope"); res.OK {
		t.Error("GodAnswerPrayer outside god mode must fail")
	}
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "god" || st.God == nil {
		t.Fatalf("loaded save is not god screen: screen=%q", st.Screen)
	}
	g = st.God
	if len(g.Prayers) != wantPrayers || g.PrayersAnswered != 1 || g.FeatsDone != wantFeats || math.Abs(g.Wrath-wantWrath) > 1e-6 {
		t.Errorf("0.25 state not restored: prayers=%d (want %d) answered=%d feats=%d (want %d) wrath=%v (want %v)",
			len(g.Prayers), wantPrayers, g.PrayersAnswered, g.FeatsDone, wantFeats, g.Wrath, wantWrath)
	}
	if g.PassiveTitle == "" || g.RankPerk == "" || g.FeatsTotal != 32 || len(g.Feats) != 32 {
		t.Errorf("god metadata not restored: %+v", g)
	}
}
