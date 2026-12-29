package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate28God20Flow проверяет «Пантеон» (режим бога 2.0) через Wails-бэкенд.
func TestAppUpdate28God20Flow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")

	scenarios := app.GetGodScenarios()
	if len(scenarios) != 6 {
		t.Fatalf("scenarios = %d, want 6", len(scenarios))
	}
	scenarioIDs := map[string]bool{}
	for _, s := range scenarios {
		if s.ID == "" || s.Title == "" || s.Description == "" || s.Goal == "" {
			t.Errorf("scenario view incomplete: %+v", s)
		}
		scenarioIDs[s.ID] = true
	}
	for _, want := range []string{"sandbox", "golden_path", "doomsday", "rivalry", "chosen"} {
		if !scenarioIDs[want] {
			t.Errorf("scenario %q missing", want)
		}
	}
	deities := app.GetGodDeities()
	if len(deities) != 7 {
		t.Fatalf("deities = %d, want 7", len(deities))
	}
	for _, id := range []string{"sun", "sea", "death"} {
		found := false
		for _, d := range deities {
			if d.ID == id {
				found = true
				if d.PassiveTitle == "" || d.PassiveDesc == "" || d.FaithMult <= 0 || d.CostSummary == "" {
					t.Errorf("deity %s missing 0.28 fields: %+v", id, d)
				}
			}
		}
		if !found {
			t.Errorf("deity %q missing", id)
		}
	}

	if res := app.StartGodModeWithOptions("sea", true, "rivalry"); !res.OK {
		t.Fatalf("StartGodModeWithOptions: %+v", res)
	}
	st := app.GetState()
	g := st.God
	if g == nil || g.Deity != "sea" {
		t.Fatalf("god view missing after start: %+v", g)
	}
	if g.RivalDeity == "" || g.RivalDeity == "sea" || g.RivalTitle == "" || g.RivalStatus == "" {
		t.Errorf("rival view incomplete: %+v", g)
	}
	if math.Abs(g.RivalFavor-simulation.DivineRivalStartFavor) > 1e-6 {
		t.Errorf("rival favor = %v, want %v", g.RivalFavor, simulation.DivineRivalStartFavor)
	}
	if !g.ChosenPeopleEnabled || g.ChosenCountryID != "" || g.ChosenCountryName != "" {
		t.Errorf("chosen people initial state wrong: enabled=%v id=%q name=%q", g.ChosenPeopleEnabled, g.ChosenCountryID, g.ChosenCountryName)
	}
	if g.Scenario != "rivalry" || g.ScenarioTitle == "" || g.ScenarioGoal == "" || g.ScenarioGoalMax != 2 {
		t.Errorf("scenario view wrong: %+v", g)
	}
	if len(g.Powers) != 19 {
		t.Errorf("powers = %d, want 19", len(g.Powers))
	}
	if g.FeatsTotal != 32 {
		t.Errorf("feats total = %d, want 32", g.FeatsTotal)
	}

	// Избранный народ: выбираем страну через цель на карте.
	country := g.CountriesList[0]
	if res := app.SelectTile(country.CapitalQ, country.CapitalR); !res.OK {
		t.Fatalf("SelectTile: %+v", res)
	}
	st = app.GetState()
	if st.God.Target == nil || !st.God.Target.IsCountry {
		t.Fatalf("target country missing: %+v", st.God.Target)
	}
	if st.God.Target.Cult == "" {
		t.Error("target must show cult title")
	}
	if res := app.GodChoosePeople(country.ID); !res.OK {
		t.Fatalf("GodChoosePeople: %+v", res)
	}
	st = app.GetState()
	g = st.God
	if g.ChosenCountryID != country.ID || g.ChosenCountryName != country.Name {
		t.Errorf("chosen country not reflected: %q %q", g.ChosenCountryID, g.ChosenCountryName)
	}
	if g.Target == nil || !g.Target.Chosen {
		t.Errorf("target must be marked chosen: %+v", g.Target)
	}
	chosenCount := 0
	for _, c := range g.CountriesList {
		if c.Chosen {
			chosenCount++
			if c.Cult == "" {
				t.Errorf("chosen country missing cult title: %+v", c)
			}
		}
	}
	if chosenCount != 1 {
		t.Errorf("chosen countries = %d, want 1", chosenCount)
	}
	if res := app.GodChoosePeople(country.ID); res.OK {
		t.Error("second GodChoosePeople must fail")
	}

	// Божественный диспут: сначала закрыт по рангу, затем снижает влияние соперника.
	if res := app.GodAction("dispute"); res.OK {
		t.Error("dispute at rank 0 must fail")
	}
	app.mu.Lock()
	app.game.Engine.Divine.FaithEarned = 600 // ранг «Божок»
	app.game.Engine.Divine.Faith = 1000
	app.game.Engine.Divine.RivalFavor = 40
	app.mu.Unlock()
	if res := app.GodAction("dispute"); !res.OK || !strings.Contains(strings.ToLower(res.Message), "диспут") {
		t.Fatalf("GodAction dispute: %+v", res)
	}
	st = app.GetState()
	g = st.God
	if math.Abs(g.RivalFavor-15) > 1e-6 || g.RivalPenaltyPct <= 0 {
		t.Errorf("dispute not reflected: favor=%v penalty=%d%%", g.RivalFavor, g.RivalPenaltyPct)
	}
	disputeFeat := false
	for _, f := range g.Feats {
		if f.ID == "dispute_first" && f.Done {
			disputeFeat = true
		}
	}
	if !disputeFeat {
		t.Error("dispute_first feat must unlock after dispute")
	}

	// Сохранение и загрузка переносят пантеон, избранный народ и сценарий.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	if res := app.BackToStart(); !res.OK {
		t.Fatalf("BackToStart: %+v", res)
	}
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	st = app.GetState()
	g = st.God
	if g == nil || g.Deity != "sea" || g.RivalDeity == "" || math.Abs(g.RivalFavor-15) > 1e-6 {
		t.Errorf("rival not restored: %+v", g)
	}
	if !g.ChosenPeopleEnabled || g.ChosenCountryID != country.ID {
		t.Errorf("chosen people not restored: %+v", g)
	}
	if g.Scenario != "rivalry" || g.ScenarioTitle == "" {
		t.Errorf("scenario not restored: %q %q", g.Scenario, g.ScenarioTitle)
	}

	// Просроченный сценарий: к 301-му дню поражение, окно закрывается.
	app.mu.Lock()
	app.game.Engine.Time = 301
	app.game.Tick()
	app.mu.Unlock()
	st = app.GetState()
	g = st.God
	if g.ScenarioResult != "lost" || g.ScenarioResultTitle == "" || g.ScenarioResultText == "" || g.ScenarioResultDismissed {
		t.Fatalf("expired scenario state wrong: result=%q title=%q text=%q dismissed=%v", g.ScenarioResult, g.ScenarioResultTitle, g.ScenarioResultText, g.ScenarioResultDismissed)
	}
	if res := app.GodDismissScenario(); !res.OK {
		t.Fatalf("GodDismissScenario: %+v", res)
	}
	if st := app.GetState(); !st.God.ScenarioResultDismissed {
		t.Error("scenario result must be marked dismissed")
	}
}
