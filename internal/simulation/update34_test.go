package simulation

import (
	"strings"
	"testing"
)

func completeAllMentorTasks(t *testing.T, e *Engine, c *Country) {
	t.Helper()
	e.ChoosePlayerGoal(c.ID, VictoryLaugh)
	c.Research = "fire"
	tile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	if tile == nil {
		t.Fatal("capital tile missing")
	}
	for _, b := range []string{"logging", "farm", "toolsmith"} {
		found := false
		for _, have := range tile.Buildings {
			if have == b {
				found = true
				break
			}
		}
		if !found {
			tile.Buildings = append(tile.Buildings, b)
		}
	}
	e.addArmy(c.ID, "1-й полк", c.CapitalQ, c.CapitalR, 100, 100)
	c.ArmyCounter++
	c.Laws = append(c.Laws, "test_law")
	c.Techs = append(c.Techs, "bronze_working")
	c.StoneTotem = "goose"
}

// TestMentorTasksAndRewards (0.34): восемь первых задач, награды только в
// живой партии игрока, без повторов, с бонусом за все задачи.
func TestMentorTasksAndRewards(t *testing.T) {
	defs := MentorTaskDefs()
	if len(defs) != 9 {
		t.Fatalf("mentor tasks = %d, want 9", len(defs))
	}
	seen := map[string]bool{}
	for _, d := range defs {
		if d.ID == "" || d.Title == "" || d.Description == "" {
			t.Errorf("incomplete mentor task def: %+v", d)
		}
		if seen[d.ID] {
			t.Errorf("duplicate mentor task id %q", d.ID)
		}
		seen[d.ID] = true
	}

	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.Soften = true
	e.MentorEnabled = true
	c := e.Countries[e.PlayerCountry]
	if c == nil {
		t.Fatal("player country missing")
	}
	tasks := e.MentorTasks(c)
	if len(tasks) != 9 {
		t.Fatalf("tasks = %d, want 9", len(tasks))
	}
	if tasks[0].ID != "first_science" || tasks[0].Done {
		t.Fatalf("first task must be undone first_science: %+v", tasks[0])
	}

	completeAllMentorTasks(t, e, c)
	done, total := e.MentorProgress(c)
	if done != 9 || total != 9 {
		t.Fatalf("progress = %d/%d, want 9/9", done, total)
	}
	before := c.LaughPoints
	chronicleBefore := len(e.Chronicle)
	e.processMentor(c)
	wantGain := 9*MentorTaskReward + MentorGraduateBonus
	if got := c.LaughPoints - before; got != wantGain {
		t.Errorf("laugh gain = %.0f, want %.0f", got, wantGain)
	}
	if len(c.MentorClaimed) != 9 || !c.MentorGraduated {
		t.Errorf("claimed=%d graduated=%v, want 9 and true", len(c.MentorClaimed), c.MentorGraduated)
	}
	foundGraduate := false
	for _, entry := range e.Chronicle[chronicleBefore:] {
		if strings.Contains(entry.Text, "Наставник") {
			if strings.Contains(entry.Text, "первые шаги пройдены") {
				foundGraduate = true
			}
		}
	}
	if !foundGraduate {
		t.Errorf("graduation must be written to chronicle")
	}

	// Повторный тик не должен начислять награды снова.
	laughAfter := c.LaughPoints
	e.processMentor(c)
	if c.LaughPoints != laughAfter {
		t.Errorf("repeated processMentor changed laugh: %.0f -> %.0f", laughAfter, c.LaughPoints)
	}
}

// TestMentorNotInOldTestsOrGodMode: без MentorEnabled (точные тесты движка) и
// в режиме бога награды не начисляются.
func TestMentorNotInOldTestsOrGodMode(t *testing.T) {
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	c := e.Countries[e.PlayerCountry]
	c.Research = "fire"
	before := c.LaughPoints
	// MentorEnabled по умолчанию false — старые тесты не затронуты.
	e.Soften = true
	e.processMentor(c)
	if c.LaughPoints != before || len(c.MentorClaimed) != 0 {
		t.Errorf("mentor must be disabled without MentorEnabled: laugh %.0f, claimed %v", c.LaughPoints, c.MentorClaimed)
	}
	// В режиме бога наставник тоже молчит.
	e.MentorEnabled = true
	e.GodMode = true
	e.processMentor(c)
	if c.LaughPoints != before || len(c.MentorClaimed) != 0 {
		t.Errorf("mentor must be disabled in god mode: laugh %.0f, claimed %v", c.LaughPoints, c.MentorClaimed)
	}
}

// TestMentorInitStateForLoadedSaves: загрузка сейва тихо помечает уже
// выполненные задачи полученными и не выдаёт награды за них.
func TestMentorInitStateForLoadedSaves(t *testing.T) {
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.Soften = true
	e.MentorEnabled = true
	c := e.Countries[e.PlayerCountry]
	c.Research = "fire"
	tile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	tile.Buildings = append(tile.Buildings, "logging")
	before := c.LaughPoints
	e.InitMentorState(c)
	if len(c.MentorClaimed) != 2 {
		t.Fatalf("claimed after InitMentorState = %v, want 2 tasks", c.MentorClaimed)
	}
	if c.LaughPoints != before {
		t.Errorf("InitMentorState must not grant laugh: %.0f -> %.0f", before, c.LaughPoints)
	}
	e.processMentor(c)
	if c.LaughPoints != before {
		t.Errorf("processMentor must not reward silently initialized tasks: %.0f -> %.0f", before, c.LaughPoints)
	}
	if done, _ := e.MentorProgress(c); done != 2 {
		t.Errorf("done = %d, want 2", done)
	}
}
