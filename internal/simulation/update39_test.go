package simulation

import (
	"strings"
	"testing"
)

// TestResearchQueueLifecycle (0.39): очередь исследований — постановка,
// автозапуск следующей технологии после изучения текущей, проверка требований
// с учётом очереди и удаление из очереди.
func TestResearchQueueLifecycle(t *testing.T) {
	e := newTestEngine(t)
	e.Soften = true
	pid := e.CountryIDs()[0]
	e.PlayerCountry = pid
	c := e.Countries[pid]
	if c == nil {
		t.Fatal("player country missing")
	}

	if err := e.SetResearch(pid, "fire"); err != nil {
		t.Fatalf("SetResearch(fire): %v", err)
	}
	// pottery требует fire — fire уже исследуется, значит очередь разрешена.
	if err := e.QueueResearch(pid, "pottery"); err != nil {
		t.Fatalf("QueueResearch(pottery): %v", err)
	}
	if err := e.QueueResearch(pid, "dog_taming"); err != nil {
		t.Fatalf("QueueResearch(dog_taming): %v", err)
	}
	if len(c.ResearchQueue) != 2 || c.ResearchQueue[0] != "pottery" || c.ResearchQueue[1] != "dog_taming" {
		t.Fatalf("queue = %v, want [pottery dog_taming]", c.ResearchQueue)
	}
	if c.Research != "fire" {
		t.Fatalf("current research = %q, want fire", c.Research)
	}
	// Дубли и текущая технология запрещены.
	if err := e.QueueResearch(pid, "pottery"); err == nil || !strings.Contains(err.Error(), "уже в очереди") {
		t.Errorf("duplicate queue error = %v, want уже в очереди", err)
	}
	if err := e.QueueResearch(pid, "fire"); err == nil || !strings.Contains(err.Error(), "уже исследуется") {
		t.Errorf("current queue error = %v, want уже исследуется", err)
	}
	// Технология с незапланированным требованием не ставится в очередь.
	if err := e.QueueResearch(pid, "clan_order"); err == nil || !strings.Contains(err.Error(), "сначала изучите") {
		t.Errorf("unmet requirement error = %v, want сначала изучите", err)
	}

	// Завершаем fire — сразу стартует pottery.
	c.ResearchPoints = 1e9
	e.processResearch(c)
	if !containsString(c.Techs, "fire") {
		t.Fatalf("fire not learned: %v", c.Techs)
	}
	if c.Research != "pottery" || c.ResearchPoints != 0 {
		t.Fatalf("after fire: research=%q points=%v, want pottery and 0", c.Research, c.ResearchPoints)
	}
	if len(c.ResearchQueue) != 1 || c.ResearchQueue[0] != "dog_taming" {
		t.Fatalf("queue after fire = %v, want [dog_taming]", c.ResearchQueue)
	}

	// Завершаем pottery — стартует dog_taming, очередь пустеет.
	c.ResearchPoints = 1e9
	e.processResearch(c)
	if c.Research != "dog_taming" || len(c.ResearchQueue) != 0 {
		t.Fatalf("after pottery: research=%q queue=%v, want dog_taming and empty", c.Research, c.ResearchQueue)
	}
	// Завершаем последнюю — наука простаивает.
	c.ResearchPoints = 1e9
	e.processResearch(c)
	if c.Research != "" || len(c.ResearchQueue) != 0 {
		t.Fatalf("after dog_taming: research=%q queue=%v, want idle", c.Research, c.ResearchQueue)
	}
	if !c.PlayerResearchManual {
		t.Error("manual research flag must be set after QueueResearch")
	}

	// Удаление из очереди.
	if err := e.SetResearch(pid, "stone_tools"); err != nil {
		t.Fatalf("SetResearch(stone_tools): %v", err)
	}
	if err := e.QueueResearch(pid, "totem_lore"); err != nil {
		t.Fatalf("QueueResearch(totem_lore): %v", err)
	}
	if err := e.QueueResearch(pid, "clan_order"); err != nil {
		t.Fatalf("QueueResearch(clan_order): %v", err)
	}
	if err := e.UnqueueResearch(pid, "totem_lore"); err != nil {
		t.Fatalf("UnqueueResearch(totem_lore): %v", err)
	}
	if len(c.ResearchQueue) != 1 || c.ResearchQueue[0] != "clan_order" {
		t.Fatalf("queue after unqueue = %v, want [clan_order]", c.ResearchQueue)
	}
	if err := e.UnqueueResearch(pid, "totem_lore"); err == nil || !strings.Contains(err.Error(), "нет в очереди") {
		t.Errorf("missing unqueue error = %v, want нет в очереди", err)
	}

	// Наука простаивает — постановка в очередь сразу запускает технологию.
	e2 := newTestEngine(t)
	pid2 := e2.CountryIDs()[0]
	e2.PlayerCountry = pid2
	c2 := e2.Countries[pid2]
	c2.Research = ""
	c2.ResearchPoints = 0
	if err := e2.QueueResearch(pid2, "fire"); err != nil {
		t.Fatalf("QueueResearch idle: %v", err)
	}
	if c2.Research != "fire" || len(c2.ResearchQueue) != 0 {
		t.Errorf("idle queue: research=%q queue=%v, want fire started immediately", c2.Research, c2.ResearchQueue)
	}

	// Лимит очереди.
	e3 := newTestEngine(t)
	pid3 := e3.CountryIDs()[0]
	c3 := e3.Countries[pid3]
	c3.Research = "fire"
	c3.ResearchQueue = make([]string, ResearchQueueMax)
	for i := range c3.ResearchQueue {
		c3.ResearchQueue[i] = "dummy"
	}
	if err := e3.QueueResearch(pid3, "pottery"); err == nil || !strings.Contains(err.Error(), "заполнена") {
		t.Errorf("queue cap error = %v, want заполнена", err)
	}
}

// TestDiplomacyVictorySmallMapTarget (0.39): на малой карте цель
// дипломатической победы ограничена числом соседей — победа достижима.
// Точные проверки без Soften сохраняют прежние 12/14.
func TestDiplomacyVictorySmallMapTarget(t *testing.T) {
	targetOf := func(countries int, goal string, soften bool) int {
		e := NewEngineWithCountries(2026, countries)
		e.Soften = soften
		e.PlayerCountry = e.CountryIDs()[0]
		e.PlayerGoal = goal
		for _, g := range e.VictoryGoals(e.PlayerCountry) {
			if g.Key == VictoryDiplomacy {
				return int(g.Target)
			}
		}
		return 0
	}
	if got := targetOf(6, VictoryDiplomacy, true); got != 5 {
		t.Errorf("6-country course diplomacy target = %d, want 5 (all neighbours)", got)
	}
	if got := targetOf(6, "", true); got != 5 {
		t.Errorf("6-country free diplomacy target = %d, want 5", got)
	}
	if got := targetOf(10, VictoryDiplomacy, true); got != 9 {
		t.Errorf("10-country course diplomacy target = %d, want 9", got)
	}
	if got := targetOf(22, VictoryDiplomacy, true); got != DiplomacyCoursePartners {
		t.Errorf("22-country course diplomacy target = %d, want %d", got, DiplomacyCoursePartners)
	}
	if got := targetOf(22, "", true); got != DiplomaticVictoryPartners {
		t.Errorf("22-country free diplomacy target = %d, want %d", got, DiplomaticVictoryPartners)
	}
	// Без Soften — прежнее точное поведение.
	if got := targetOf(6, VictoryDiplomacy, false); got != DiplomacyCoursePartners {
		t.Errorf("6-country exact (no Soften) target = %d, want %d", got, DiplomacyCoursePartners)
	}

	// Победа реально срабатывает, когда в союзе все соседи.
	e := NewEngineWithCountries(2026, 6)
	e.Soften = true
	pid := e.CountryIDs()[0]
	e.PlayerCountry = pid
	e.PlayerGoal = VictoryDiplomacy
	c := e.Countries[pid]
	c.Era = EraIndustrial
	c.Allies = nil
	for _, id := range e.CountryIDs() {
		if id != pid {
			c.Allies = append(c.Allies, id)
		}
	}
	if winner, kind := e.Victory(); winner != pid || kind != VictoryDiplomacy {
		t.Errorf("small-map diplomacy victory = (%q, %q), want (%q, %q)", winner, kind, pid, VictoryDiplomacy)
	}
}
