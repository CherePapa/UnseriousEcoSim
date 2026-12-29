package simulation

import "testing"

func TestWinnerRequiresVictoryTech(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	// Делаем первую страну бесспорным лидером по ВВП, но без технологий.
	for _, id := range ids {
		e.Countries[id].GDP = 100000
	}
	e.Countries[ids[0]].GDP = 500000
	if got := e.Winner(); got != "" {
		t.Fatalf("no winner expected without victory tech, got %q", got)
	}
	e.Countries[ids[0]].Techs = append(e.Countries[ids[0]].Techs, VictoryTech)
	if got := e.Winner(); got != ids[0] {
		t.Errorf("Winner() = %q, want %q", got, ids[0])
	}
}

func TestWinnerNeedsHighestGDP(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	for _, id := range ids {
		e.Countries[id].GDP = 100000
	}
	e.Countries[ids[0]].GDP = 500000
	// Технология победы есть у второй страны, но она не лидер по ВВП.
	e.Countries[ids[1]].GDP = 400000
	e.Countries[ids[1]].Techs = append(e.Countries[ids[1]].Techs, VictoryTech)
	if got := e.Winner(); got != "" {
		t.Errorf("not the GDP leader must not win, got %q", got)
	}

	// Стоит лидеру изучить технологию — он побеждает.
	e.Countries[ids[0]].Techs = append(e.Countries[ids[0]].Techs, VictoryTech)
	if got := e.Winner(); got != ids[0] {
		t.Errorf("Winner() = %q, want %q", got, ids[0])
	}
}

func TestWinnerNoTie(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	for _, id := range ids {
		e.Countries[id].GDP = 100000
	}
	first, second := ids[0], ids[1]
	e.Countries[first].GDP = 500000
	e.Countries[second].GDP = 500000
	e.Countries[first].Techs = append(e.Countries[first].Techs, VictoryTech)
	e.Countries[second].Techs = append(e.Countries[second].Techs, VictoryTech)
	if got := e.Winner(); got != "" {
		t.Errorf("tie in GDP must not produce a winner, got %q", got)
	}

	// Стоит второй стране чуть вырваться вперёд — она и побеждает.
	e.Countries[second].GDP = 500001
	if got := e.Winner(); got != second {
		t.Errorf("Winner() = %q, want %q", got, second)
	}
}

func TestLaughVictoryIsPlayersWhenPlayerChosen(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	e.PlayerCountry = ids[0]
	for _, id := range ids {
		c := e.Countries[id]
		c.Techs = nil
		c.GDP = 100000
		c.LaughPoints = 0
	}
	// ИИ пересмеял игрока — партия не заканчивается.
	e.Countries[ids[1]].LaughPoints = LaughVictoryThreshold + 250
	if got := e.Winner(); got != "" {
		t.Fatalf("AI must not win by laugh when a player is chosen, got %q", got)
	}
	// Игрок набрал порог — победа его.
	e.Countries[ids[0]].LaughPoints = LaughVictoryThreshold
	if got := e.Winner(); got != ids[0] {
		t.Errorf("Winner() = %q, want player %q", got, ids[0])
	}
}

func TestAIEraGate(t *testing.T) {
	if got := eraAnchorTechGate(EraStone); got != 3 {
		t.Errorf("stone gate = %d, want 3", got)
	}
	if eraAnchorTechGate(EraEarlyModern) <= eraAnchorTechGate(EraMedieval) {
		t.Error("era gate must grow with era rank")
	}
	e, _, aiID := isolateAI(t)
	ai := e.Countries[aiID]
	ai.Techs = []string{"fire", "stone_tools"}
	ai.Research = ""
	e.aiResearch(ai)
	if got := ai.Research; got == "bronze_working" {
		t.Errorf("AI must not rush era tech with only %d techs (research=%q)", len(ai.Techs), got)
	}
}

func TestEventsCatalogSane(t *testing.T) {
	seen := map[string]bool{}
	for _, event := range Events {
		if event.Name == "" {
			t.Error("event without a name")
		}
		if seen[event.Name] {
			t.Errorf("duplicate event name %q", event.Name)
		}
		seen[event.Name] = true
		if event.Chance <= 0 || event.Chance > 100 {
			t.Errorf("event %q: chance %d out of range", event.Name, event.Chance)
		}
		if event.Trigger == nil || event.Effect == nil {
			t.Errorf("event %q: trigger and effect are required", event.Name)
		}
	}
	if len(Events) < 8 {
		t.Errorf("expected at least 8 events, got %d", len(Events))
	}
}

func TestTechCatalogCounts(t *testing.T) {
	regular, mutated := 0, 0
	for _, tech := range Technologies() {
		if len(tech.RequiresMutations) > 0 {
			mutated++
		} else {
			regular++
		}
	}
	if regular < 200 || regular > 290 {
		t.Errorf("regular techs = %d, want 200..290", regular)
	}
	if mutated < 140 || mutated > 160 {
		t.Errorf("mutated techs = %d, want about 150", mutated)
	}
	if n := len(Mutations()); n < 40 || n > 60 {
		t.Errorf("mutations = %d, want about 50", n)
	}
}
