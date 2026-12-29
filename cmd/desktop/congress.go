package main

import (
	"math"
	"sort"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- Великий конгресс (0.8) ----------

type CongressResolutionView struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Effect   string `json:"effect"`
	DaysLeft int    `json:"daysLeft"`
}

type CongressView struct {
	Active            bool                     `json:"active"`
	Number            int                      `json:"number"`
	TopicID           string                   `json:"topicId,omitempty"`
	TopicTitle        string                   `json:"topicTitle,omitempty"`
	TopicDescription  string                   `json:"topicDescription,omitempty"`
	TopicEffect       string                   `json:"topicEffect,omitempty"`
	DaysLeft          int                      `json:"daysLeft"`
	PlayerVote        int                      `json:"playerVote"`
	PlayerVoted       bool                     `json:"playerVoted"`
	Lobby             int                      `json:"lobby"`
	MaxLobby          int                      `json:"maxLobby"`
	LobbyCost         float64                  `json:"lobbyCost"`
	CanLobby          bool                     `json:"canLobby"`
	LobbyReason       string                   `json:"lobbyReason,omitempty"`
	AIFor             float64                  `json:"aiFor"`
	AIAgainst         float64                  `json:"aiAgainst"`
	PlayerWeight      float64                  `json:"playerWeight"`
	ForecastFor       float64                  `json:"forecastFor"`
	ForecastAgainst   float64                  `json:"forecastAgainst"`
	ForecastPasses    bool                     `json:"forecastPasses"`
	NextIn            int                      `json:"nextIn"`
	ActiveResolutions []CongressResolutionView `json:"activeResolutions"`
	History           []string                 `json:"history"`
	Hint              string                   `json:"hint"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func (a *App) congressView(player *simulation.Country) CongressView {
	e := a.game.Engine
	cv := CongressView{
		MaxLobby:  simulation.CongressMaxLobby,
		LobbyCost: simulation.CongressLobbyCost,
		History:   append([]string(nil), e.CongressHistory...),
		Hint:      "Раз в 240 дней собирается Великий конгресс. Голоса взвешены по доходу, армии и союзам; нужно строго больше «за», чем «против». Игрок может голосовать и до двух раз агитировать в кулуарах (чай и печенье делегатам). Принятые резолюции действуют на весь мир.",
	}
	if e.Congress != nil {
		st := e.Congress
		cv.Active = true
		cv.Number = st.Number
		cv.TopicID = st.Topic
		cv.DaysLeft = st.DaysLeft
		cv.PlayerVote = st.PlayerVote
		cv.PlayerVoted = st.PlayerVoted
		cv.Lobby = st.Lobby
		if def, ok := simulation.LookupCongressTopic(st.Topic); ok {
			cv.TopicTitle, cv.TopicDescription, cv.TopicEffect = def.Title, def.Description, def.Effect
		}
		aiFor, aiAgainst := e.CongressTally(st.Topic)
		cv.AIFor, cv.AIAgainst = round1(aiFor), round1(aiAgainst)
		w := e.CongressWeight(player)
		cv.PlayerWeight = round1(w)
		bonus := w * 0.35 * float64(st.Lobby)
		ff, fa := aiFor, aiAgainst
		switch {
		case st.PlayerVote > 0:
			ff += w + bonus
		case st.PlayerVote < 0:
			fa += w + bonus
		case st.Lobby > 0:
			ff += bonus
		}
		cv.ForecastFor, cv.ForecastAgainst = round1(ff), round1(fa)
		cv.ForecastPasses = ff > fa
		if st.Lobby < simulation.CongressMaxLobby && player.Treasury+1e-9 >= simulation.CongressLobbyCost {
			cv.CanLobby = true
		} else if st.Lobby >= simulation.CongressMaxLobby {
			cv.LobbyReason = "делегаты уже объелись печеньем"
		} else {
			cv.LobbyReason = "не хватает казны на чай и печенье"
		}
	} else {
		if e.CongressNext > e.Time {
			cv.NextIn = e.CongressNext - e.Time
		} else {
			cv.NextIn = 0
		}
	}
	// Действующие резолюции — в стабильном порядке по ID.
	keys := make([]string, 0, len(e.CongressResolutions))
	for id := range e.CongressResolutions {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	for _, id := range keys {
		days := e.CongressResolutions[id]
		if days <= 0 {
			continue
		}
		rv := CongressResolutionView{ID: id, DaysLeft: days}
		if def, ok := simulation.LookupCongressTopic(id); ok {
			rv.Title, rv.Effect = def.Title, def.Effect
		} else {
			rv.Title = id
		}
		cv.ActiveResolutions = append(cv.ActiveResolutions, rv)
	}
	return cv
}
