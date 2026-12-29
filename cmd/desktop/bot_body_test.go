package main

import (
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// 0.37: общее «тело» ботов-игроков (ветеран, ученик). Как обычный игрок,
// тело держит стройку на всех своих гексах и всех свободных площадках
// (подсказки наставника/советника не читает — только карточки построек),
// при нехватке пайка сначала строит мастерские снабжения, а при бунте или
// восстании города пробует потушить его доступными действиями.

type botBuildCandidate struct {
	Q, R int
	Card BuildingCard
}

// botBuildCandidates возвращает доступные постройки на свои гексы (0.37):
// движок сам перебирает гексы и карточки (QuickBuildCandidates) — сначала
// мастерские снабжения при голодных полках, затем угольную копь под
// «Доменные лёгкие», затем первые доступные базовые постройки и улучшения.
// firstOnly — только первый вариант (для ежедневного решения сети).
func botBuildCandidates(app *App, pid string, capQ, capR int, reserve float64, firstOnly bool) []botBuildCandidate {
	maxPerTile := 4
	if firstOnly {
		maxPerTile = 1
	}
	app.mu.Lock()
	var sugg []simulation.BuildSuggestion
	if app.game != nil && app.game.Engine != nil {
		sugg = app.game.Engine.QuickBuildCandidates(pid, reserve, firstOnly, maxPerTile)
	}
	app.mu.Unlock()
	if len(sugg) == 0 {
		return nil
	}
	out := make([]botBuildCandidate, 0, len(sugg))
	for _, s := range sugg {
		out = append(out, botBuildCandidate{
			Q: s.Q, R: s.R,
			Card: BuildingCard{ID: s.BuildingID, Name: s.Name, Upgrade: s.Upgrade, CanQueue: true},
		})
	}
	return out
}

// botQueueCandidate ставит выбранную карточку в очередь.
func botQueueCandidate(app *App, cand botBuildCandidate) CommandResult {
	if cand.Card.Upgrade {
		return app.QueueUpgrade(cand.Q, cand.R, cand.Card.ID)
	}
	return app.QueueBuilding(cand.Q, cand.R, cand.Card.ID)
}

// botFillSites занимает все свободные площадки страны разными доступными
// постройками (как обычный игрок, который «строит домики»). Возвращает
// названия поставленных построек.
func botFillSites(app *App, pid string, capQ, capR int, reserve float64, skipID string) []string {
	var built []string
	used := map[string]bool{}
	if skipID != "" {
		used[skipID] = true
	}
	for pass := 0; pass < 12; pass++ {
		cands := botBuildCandidates(app, pid, capQ, capR, reserve, false)
		if len(cands) == 0 {
			break
		}
		placed := false
		for _, cand := range cands {
			if used[cand.Card.ID] {
				continue
			}
			res := botQueueCandidate(app, cand)
			if res.OK {
				used[cand.Card.ID] = true
				built = append(built, fmt.Sprintf("«%s» на (%d; %d)", cand.Card.Name, cand.Q, cand.R))
				placed = true
				break
			}
		}
		if !placed {
			break
		}
	}
	return built
}

// botSupplyReflex: если полки голодают, бот покупает немного недостающего
// пайка на рынке (как игрок, у которого есть казна).
func botSupplyReflex(app *App) []string {
	dip := app.GetDiplomacy()
	if !dip.Army.Unsupplied {
		return nil
	}
	st := app.GetState()
	if st.Stats.Treasury < 180 {
		return nil
	}
	var out []string
	for _, l := range dip.Army.SupplyLines {
		if l.OK {
			continue
		}
		if l.Have > l.Amount*2.5 {
			continue
		}
		qty := math.Ceil(l.Amount*12 - l.Have)
		if qty < 1 {
			qty = 1
		}
		res := app.Buy(l.Good, qty)
		if res.OK {
			out = append(out, fmt.Sprintf("рынок: %s ×%.0f", l.Name, qty))
			break
		}
	}
	return out
}

// botCityReflex тушит бунты и восстания в городах доступными действиями:
// хлебные раздачи, осада (если полк рядом), суд, уступки. Возвращает
// описания сработавших действий.
func botCityReflex(app *App) []string {
	var out []string
	for pass := 0; pass < 5; pass++ {
		pv := app.GetPower()
		if !pv.Ready {
			break
		}
		acted := false
		for _, c := range pv.Cities {
			if c.RebelStage == 0 && c.Loyalty >= 32 {
				continue
			}
			kind, label := "", ""
			switch {
			case c.CanDole && (c.RebelStage > 0 || c.Loyalty < 45):
				kind, label = "dole", "хлебные раздачи"
			case c.RebelStage >= 2 && c.CanSiege:
				kind, label = "siege", "осада"
			case c.RebelStage > 0 && c.CanTrial:
				kind, label = "trial", "суд над зачинщиками"
			case c.CanConcession:
				kind, label = "concession", "уступки городу"
			case c.CanSiege:
				kind, label = "siege", "осада"
			}
			if kind == "" {
				continue
			}
			res := app.PowerCityAction(kind, c.Q, c.R)
			if res.OK {
				out = append(out, fmt.Sprintf("%s (%d; %d): %s", c.Name, c.Q, c.R, label))
				acted = true
				break
			}
		}
		if !acted {
			break
		}
	}
	return out
}

// botBodyReflexes — ежедневные бытовые рефлексы тела: закупка пайка на рынке
// при голодных полках и тушение городских бунтов/восстаний.
func botBodyReflexes(app *App) []string {
	// Быстрый фильтр: если полки сыты и города спокойны, тяжёлые запросы
	// интерфейса не нужны.
	needSupply, needCity := false, false
	app.mu.Lock()
	if app.game != nil && app.game.Engine != nil && app.game.Engine.World != nil {
		if c := app.game.Engine.Countries[app.playerID]; c != nil {
			needSupply = c.ArmyUnsupplied > 0
			for _, tile := range app.game.Engine.World.TilesByOwner(c.ID) {
				if tile != nil && tile.City > 0 && (tile.CityRebelStage > 0 || (tile.CityLoyaltyInit && tile.CityLoyalty < 32)) {
					needCity = true
					break
				}
			}
		}
	}
	app.mu.Unlock()
	if !needSupply && !needCity {
		return nil
	}
	var out []string
	if needSupply {
		for _, m := range botSupplyReflex(app) {
			out = append(out, "рынок — "+m)
		}
	}
	if needCity {
		for _, m := range botCityReflex(app) {
			out = append(out, "город — "+m)
		}
	}
	return out
}
