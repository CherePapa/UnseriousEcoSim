package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func giveDeskTestResource(c *simulation.Country, key string, amount float64) {
	if c.Resources == nil {
		c.Resources = map[string]*simulation.Resource{}
	}
	if res, ok := c.Resources[key]; ok && res != nil {
		res.Quantity = amount
		return
	}
	c.Resources[key] = &simulation.Resource{Name: key, Price: 1, Quantity: amount}
}

// TestAppUpdate21TribesWindow: окно «Племена и союзы» (F4) отдаёт сводку,
// фильтры, карточки с поручениями, а действие quest выполняет поручение.
func TestAppUpdate21TribesWindow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	pid := st.Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	st = app.GetState()
	if st.Tribes.Total == 0 || st.Tribes.Border == 0 {
		t.Fatalf("tribes summary empty: %+v", st.Tribes)
	}
	if st.Tribes.GiftsTotal != len(simulation.TribeGifts()) {
		t.Errorf("giftsTotal = %d, want %d", st.Tribes.GiftsTotal, len(simulation.TribeGifts()))
	}

	border := app.GetTribes("border")
	if border.Filter != "border" || len(border.Items) == 0 {
		t.Fatalf("border tribes empty: %+v", border)
	}
	if border.Summary.Total != st.Tribes.Total || border.Summary.Border != st.Tribes.Border {
		t.Errorf("summary mismatch: %+v vs %+v", border.Summary, st.Tribes)
	}
	for _, it := range border.Items {
		if !it.Border || it.Name == "" || it.TribePower <= 0 || it.ArmyStrength <= 0 || it.QuestsMax != simulation.TribeQuestMaxTier {
			t.Errorf("bad border card: %+v", it)
		}
	}
	if got := app.GetTribes("nonsense").Filter; got != "border" {
		t.Errorf("unknown filter must fall back to border, got %q", got)
	}

	all := app.GetTribes("all")
	if len(all.Items) == 0 {
		t.Fatal("all tribes empty")
	}
	great := app.GetTribes("great")
	for _, it := range great.Items {
		if !it.Great {
			t.Errorf("great filter returned non-great tribe: %+v", it)
		}
	}

	// Делаем страну сильной и богатой, чтобы любое поручение было по плечу.
	app.mu.Lock()
	e := app.game.Engine
	p := e.Countries[pid]
	p.StoneStage = 1
	p.Population = 60000
	for _, key := range []string{"wheat", "pottery", "tools", "wool", "iron"} {
		giveDeskTestResource(p, key, 100000)
	}
	app.mu.Unlock()

	quests := app.GetTribes("quests")
	if len(quests.Items) == 0 {
		t.Fatal("quests filter empty for a rich strong country")
	}
	var target *TribeCardView
	for i := range quests.Items {
		it := &quests.Items[i]
		if it.Quest == nil {
			t.Errorf("quests filter item without quest: %+v", it)
			continue
		}
		if it.Quest.CanComplete {
			target = it
			break
		}
	}
	if target == nil {
		t.Fatalf("no completable quest found: %+v", quests.Items[0])
	}
	tierBefore := target.QuestTier
	res := app.TribeAction("quest", target.Q, target.R)
	if !res.OK {
		t.Fatalf("TribeAction quest failed: %+v", res)
	}
	st = app.GetState()
	if st.Tribes.QuestsDone < 1 {
		t.Errorf("summary QuestsDone = %d after quest", st.Tribes.QuestsDone)
	}
	again := app.GetTribes("all")
	var updated *TribeCardView
	for i := range again.Items {
		if again.Items[i].ID == target.ID {
			updated = &again.Items[i]
			break
		}
	}
	if updated == nil || updated.QuestTier != tierBefore+1 {
		t.Errorf("quest tier not advanced: %+v", updated)
	}
	if res := app.TribeAction("quest", 999, 999); res.OK {
		t.Error("quest on missing tile must fail")
	}
	if len(simulation.AchievementsCatalog()) != 143 {
		t.Errorf("achievements catalog = %d, want 135", len(simulation.AchievementsCatalog()))
	}
	if len(simulation.TribeGifts()) != 12 {
		t.Errorf("tribe gifts = %d, want 12", len(simulation.TribeGifts()))
	}
}
