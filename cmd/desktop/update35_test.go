package main

import (
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestNewbieSelfCourseChoice (0.35): новичок выбирает курс державы сам, без
// внешней переменной — по своей карточке страны; разные страны приходят к
// разным победам (смех, наука, дипломатия), а не к одной и той же.
func TestNewbieSelfCourseChoice(t *testing.T) {
	cases := map[string]string{
		"Земледельцы": simulation.VictoryLaugh,
		"Кочевники":   simulation.VictoryLaugh,
		"Лесорубы":    simulation.VictoryLaugh,
		"Торговцы":    simulation.VictoryDiplomacy,
		"Мореходы":    simulation.VictoryDiplomacy,
		"Мастера":     simulation.VictoryScience,
		"Рудокопы":    simulation.VictoryScience,
	}
	seen := map[string]int{}
	for archetype, want := range cases {
		pick := newbiePickCourse(CountryCard{Archetype: archetype})
		if pick.Key != want {
			t.Errorf("%s: course = %q, want %q", archetype, pick.Key, want)
		}
		if pick.Title != simulation.PlayerGoalTitle(pick.Key) {
			t.Errorf("%s: title = %q, want %q", archetype, pick.Title, simulation.PlayerGoalTitle(pick.Key))
		}
		if pick.Reason == "" {
			t.Errorf("%s: course choice must explain itself", archetype)
		}
		if simulation.NormalizePlayerGoal(pick.Key) == "" {
			t.Errorf("%s: unknown course %q", archetype, pick.Key)
		}
		seen[pick.Key]++
	}
	if len(seen) < 3 {
		t.Fatalf("newbie must see different self-chosen courses across countries, got %v", seen)
	}
}

func goalTargetByTitle(goals []GoalView, title string) float64 {
	for _, g := range goals {
		if g.Title == title {
			return g.Target
		}
	}
	return 0
}

// TestAppUpdate35PlayerGoalCourse (0.35): выбор курса державы через Wails-
// бэкенд меняет цели и завершает задачу наставника «Выберите курс державы».
func TestAppUpdate35PlayerGoalCourse(t *testing.T) {
	app, st, _ := quietPolishApp(t)
	if st.Mentor.Total != 9 {
		t.Fatalf("mentor total = %d, want 9", st.Mentor.Total)
	}
	course := findMentorTask(st.Mentor.Tasks, "choose_goal")
	if course == nil || course.Done || course.Window != "chronicle" || course.Payload["tab"] != "goals" {
		t.Fatalf("choose_goal task wrong: %+v", course)
	}
	if res := app.SetPlayerGoal("bogus"); res.OK {
		t.Fatalf("unknown course must be rejected")
	}
	if res := app.SetPlayerGoal("laugh"); !res.OK {
		t.Fatalf("SetPlayerGoal(laugh): %+v", res)
	}
	st = app.GetState()
	if done := findMentorTask(st.Mentor.Tasks, "choose_goal"); done == nil || !done.Done {
		t.Errorf("choose_goal must be done after selecting a course")
	}
	cv := app.GetChronicle()
	if cv.PlayerGoal != "laugh" {
		t.Errorf("chronicle playerGoal = %q, want laugh", cv.PlayerGoal)
	}
	if got := goalTargetByTitle(cv.Goals, "Цивилизация юмористов"); got != simulation.LaughCourseThreshold {
		t.Errorf("laugh course goal target = %.0f, want %.0f", got, simulation.LaughCourseThreshold)
	}
	// 0.35: победа открывается только в Индустриальной эре — в начале партии
	// цели не выполнены и показывают это в примечании.
	for _, g := range cv.Goals {
		if g.Done {
			t.Errorf("goal %q must not be done in Stone age (era gate)", g.Title)
		}
		if g.Note != "победа откроется в Индустриальной эре" {
			t.Errorf("goal %q note = %q, want era gate note", g.Title, g.Note)
		}
	}

	if res := app.SetPlayerGoal("diplomacy"); !res.OK {
		t.Fatalf("SetPlayerGoal(diplomacy): %+v", res)
	}
	cv = app.GetChronicle()
	if cv.PlayerGoal != "diplomacy" {
		t.Errorf("chronicle playerGoal = %q, want diplomacy", cv.PlayerGoal)
	}
	if got := goalTargetByTitle(cv.Goals, "Дипломатическая победа"); got != simulation.DiplomacyCoursePartners {
		t.Errorf("diplomacy course goal target = %.0f, want %d", got, simulation.DiplomacyCoursePartners)
	}
	if res := app.SetPlayerGoal("science"); !res.OK {
		t.Fatalf("SetPlayerGoal(science): %+v", res)
	}
	cv = app.GetChronicle()
	if got := goalTargetByTitle(cv.Goals, "Научная гегемония"); got != simulation.ScienceCourseIndustrialTechs {
		t.Errorf("science course goal target = %.0f, want %d", got, simulation.ScienceCourseIndustrialTechs)
	}

	if res := app.SetPlayerGoal("any"); !res.OK {
		t.Fatalf("SetPlayerGoal(any): %+v", res)
	}
	cv = app.GetChronicle()
	if cv.PlayerGoal != "" {
		t.Errorf("reset course playerGoal = %q, want empty", cv.PlayerGoal)
	}
	if got := goalTargetByTitle(cv.Goals, "Цивилизация юмористов"); got != simulation.LaughVictoryThreshold {
		t.Errorf("free course laugh target = %.0f, want %.0f", got, simulation.LaughVictoryThreshold)
	}
	if got := goalTargetByTitle(cv.Goals, "Дипломатическая победа"); got != simulation.DiplomaticVictoryPartners {
		t.Errorf("free course diplomacy target = %.0f, want %d", got, simulation.DiplomaticVictoryPartners)
	}
	if got := goalTargetByTitle(cv.Goals, "Научная гегемония"); got != simulation.ScienceVictoryIndustrialTechs {
		t.Errorf("free course science target = %.0f, want %d", got, simulation.ScienceVictoryIndustrialTechs)
	}
}
