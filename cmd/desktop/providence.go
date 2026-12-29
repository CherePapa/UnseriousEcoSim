package main

import "github.com/CherePapa/EcoSim/internal/simulation"

// ---------- «Знамения небес» (0.29): нейтральное Провидение в основной игре ----------

type ProvidenceActView struct {
	Day        int    `json:"day"`
	EventID    string `json:"eventId,omitempty"`
	Title      string `json:"title"`
	Kind       string `json:"kind"`
	TargetID   string `json:"targetId,omitempty"`
	TargetName string `json:"targetName,omitempty"`
	Text       string `json:"text"`
	Effects    string `json:"effects,omitempty"`
	Flavor     string `json:"flavor,omitempty"`
	ForPlayer  bool   `json:"forPlayer,omitempty"`
}

type ProvidenceView struct {
	Enabled   bool                `json:"enabled"`
	Mood      float64             `json:"mood"`
	MoodTitle string              `json:"moodTitle,omitempty"`
	Acts      int                 `json:"acts"`
	Blessings int                 `json:"blessings"`
	Curses    int                 `json:"curses"`
	WorldActs int                 `json:"worldActs"`
	Pending   *ProvidenceActView  `json:"pending,omitempty"`
	History   []ProvidenceActView `json:"history,omitempty"`
}

func providenceActView(a simulation.ProvidenceAct) ProvidenceActView {
	return ProvidenceActView{
		Day: a.Day, EventID: a.EventID, Title: a.Title, Kind: a.Kind,
		TargetID: a.TargetID, TargetName: a.TargetName,
		Text: a.Text, Effects: a.Effects, Flavor: a.Flavor, ForPlayer: a.ForPlayer,
	}
}

func (a *App) providenceViewLocked() *ProvidenceView {
	e := a.game.Engine
	if e == nil || e.Providence == nil || !e.Providence.Enabled || e.GodMode {
		return nil
	}
	p := e.Providence
	mood := p.Mood
	if mood == 0 {
		mood = simulation.ProvidenceStartMood
	}
	v := &ProvidenceView{
		Enabled: true, Mood: round1(mood), MoodTitle: simulation.ProvidenceMoodTitle(mood),
		Acts: p.Acts, Blessings: p.Blessings, Curses: p.Curses, WorldActs: p.WorldActs,
		History: []ProvidenceActView{},
	}
	if p.Pending != nil {
		pv := providenceActView(*p.Pending)
		v.Pending = &pv
	}
	start := 0
	if len(p.History) > 12 {
		start = len(p.History) - 12
	}
	for _, h := range p.History[start:] {
		v.History = append(v.History, providenceActView(h))
	}
	return v
}

// AcknowledgeProvidence закрывает окно знамения небес у игрока.
func (a *App) AcknowledgeProvidence() CommandResult {
	a.mu.Lock()
	if a.game != nil && a.game.Engine != nil && a.game.Engine.Providence != nil {
		a.game.Engine.AcknowledgeProvidence()
	}
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}
