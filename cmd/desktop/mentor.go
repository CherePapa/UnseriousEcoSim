package main

import "github.com/CherePapa/EcoSim/internal/simulation"

// MentorTaskView — задача «Наставника» (0.34) для интерфейса.
type MentorTaskView struct {
	ID      string         `json:"id"`
	Title   string         `json:"title"`
	Text    string         `json:"text"`
	Action  string         `json:"action,omitempty"`
	Window  string         `json:"window,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
	Reward  float64        `json:"reward,omitempty"`
	Done    bool           `json:"done"`
	Claimed bool           `json:"claimed"`
}

// MentorView — сводка первых шагов для шапки/обзора.
type MentorView struct {
	Tasks     []MentorTaskView `json:"tasks"`
	Done      int              `json:"done"`
	Total     int              `json:"total"`
	Graduated bool             `json:"graduated,omitempty"`
}

// mentorViewLocked собирает задачи наставника и привязывает к ним окна,
// которые откроет кнопка «Сделать».
func (a *App) mentorViewLocked(player *simulation.Country) MentorView {
	e := a.game.Engine
	if e == nil || player == nil {
		return MentorView{}
	}
	tasks := e.MentorTasks(player)
	mv := MentorView{Tasks: make([]MentorTaskView, 0, len(tasks)), Total: len(tasks), Graduated: player.MentorGraduated}
	for _, t := range tasks {
		v := MentorTaskView{ID: t.ID, Title: t.Title, Text: t.Description, Reward: t.Reward, Done: t.Done, Claimed: t.Claimed}
		switch t.ID {
		case "choose_goal":
			v.Window, v.Action = "chronicle", "Открыть цели"
			v.Payload = map[string]any{"tab": "goals"}
		case "first_science", "bronze":
			v.Window, v.Action = "science", "Открыть науку"
		case "sawmill", "farm", "toolsmith":
			v.Window, v.Action = "build", "К постройкам"
			v.Payload = map[string]any{"q": player.CapitalQ, "r": player.CapitalR}
		case "regiment":
			v.Window, v.Action = "diplomacy", "К войскам"
			v.Payload = map[string]any{"tab": "army"}
		case "first_law":
			v.Window, v.Action = "laws", "Открыть законы"
		case "totem":
			v.Window, v.Action = "stoneage", "Первый огонь"
		}
		if t.Done {
			mv.Done++
		}
		mv.Tasks = append(mv.Tasks, v)
	}
	return mv
}
