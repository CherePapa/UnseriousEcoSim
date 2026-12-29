package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Крест, замок и чума» (0.24): представления Средневековья ----------

type MedievalSummaryView struct {
	Ready              bool    `json:"ready,omitempty"`
	InMedieval         bool    `json:"inMedieval,omitempty"`
	Stage              int     `json:"stage"`
	StageTitle         string  `json:"stageTitle,omitempty"`
	Progress           int     `json:"progress"`
	NextThreshold      int     `json:"nextThreshold,omitempty"`
	NextStageTitle     string  `json:"nextStageTitle,omitempty"`
	EarlyModernBlocked bool    `json:"earlyModernBlocked,omitempty"`
	EarlyModernReason  string  `json:"earlyModernReason,omitempty"`
	PathID             string  `json:"pathId,omitempty"`
	PathTitle          string  `json:"pathTitle,omitempty"`
	Keeps              int     `json:"keeps"`
	KeepsTotal         int     `json:"keepsTotal"`
	Tournaments        int     `json:"tournaments"`
	FairTitle          string  `json:"fairTitle,omitempty"`
	FairDays           int     `json:"fairDays,omitempty"`
	FairSuccess        int     `json:"fairSuccess,omitempty"`
	FairsDone          int     `json:"fairsDone"`
	PlagueActive       bool    `json:"plagueActive,omitempty"`
	PlagueDays         int     `json:"plagueDays,omitempty"`
	PlagueSurvived     int     `json:"plagueSurvived,omitempty"`
	PlagueDeaths       int     `json:"plagueDeaths,omitempty"`
	PlagueQuarantine   int     `json:"plagueQuarantine,omitempty"`
	PlagueQuarantined  bool    `json:"plagueQuarantined,omitempty"`
	PlagueRate         float64 `json:"plagueRate,omitempty"`
}

type MedievalStageView struct {
	Index     int    `json:"index"`
	Title     string `json:"title"`
	Threshold int    `json:"threshold"`
	Reached   bool   `json:"reached"`
	Current   bool   `json:"current"`
}

type MedievalPathView struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Motto           string  `json:"motto"`
	Mods            string  `json:"mods"`
	TournamentBonus int     `json:"tournamentBonus"`
	FairBonus       int     `json:"fairBonus"`
	LaughPerTick    float64 `json:"laughPerTick"`
	Selected        bool    `json:"selected"`
	CanChoose       bool    `json:"canChoose"`
	CostTreasury    float64 `json:"costTreasury"`
	CostLaugh       float64 `json:"costLaugh"`
	Reason          string  `json:"reason,omitempty"`
}

type MedievalKeepView struct {
	ID            string  `json:"id"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	Motto         string  `json:"motto"`
	CostText      string  `json:"costText"`
	Mods          string  `json:"mods"`
	Laugh         float64 `json:"laugh"`
	Legitimacy    int     `json:"legitimacy,omitempty"`
	Prestige      int     `json:"prestige,omitempty"`
	Built         bool    `json:"built"`
	CanCommission bool    `json:"canCommission"`
	Reason        string  `json:"reason,omitempty"`
}

type MedievalActiveFairView struct {
	TargetID   string `json:"targetId"`
	TargetName string `json:"targetName"`
	DaysLeft   int    `json:"daysLeft"`
	Success    int    `json:"success"`
}

type MedievalFairTargetView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Relation int    `json:"relation"`
	Ally     bool   `json:"ally"`
	Trade    bool   `json:"trade"`
	Success  int    `json:"success"`
	CanSend  bool   `json:"canSend"`
	Reason   string `json:"reason,omitempty"`
}

type MedievalAgeView struct {
	InMedieval     bool                `json:"inMedieval"`
	Era            string              `json:"era"`
	Stage          int                 `json:"stage"`
	StageTitle     string              `json:"stageTitle"`
	Progress       int                 `json:"progress"`
	NextThreshold  int                 `json:"nextThreshold"`
	NextStageTitle string              `json:"nextStageTitle,omitempty"`
	Stages         []MedievalStageView `json:"stages"`

	EarlyModernBlocked bool    `json:"earlyModernBlocked"`
	EarlyModernReason  string  `json:"earlyModernReason,omitempty"`
	EarlyModernCost    float64 `json:"earlyModernCost"`
	HasEarlyModern     bool    `json:"hasEarlyModern"`

	PathID          string             `json:"pathId,omitempty"`
	PathTitle       string             `json:"pathTitle,omitempty"`
	PathDesc        string             `json:"pathDesc,omitempty"`
	PathMotto       string             `json:"pathMotto,omitempty"`
	PathChangeCost  float64            `json:"pathChangeCost"`
	PathChangeLaugh float64            `json:"pathChangeLaugh"`
	Paths           []MedievalPathView `json:"paths"`

	KeepsBuilt int                `json:"keepsBuilt"`
	Keeps      []MedievalKeepView `json:"keeps"`

	Tournaments      int    `json:"tournaments"`
	TournamentCd     int    `json:"tournamentCooldown"`
	CanTournament    bool   `json:"canTournament"`
	TournamentReason string `json:"tournamentReason,omitempty"`
	TournamentCost   string `json:"tournamentCostText"`

	ActiveFair   *MedievalActiveFairView  `json:"activeFair,omitempty"`
	FairDays     int                      `json:"fairDays"`
	FairCostText string                   `json:"fairCostText"`
	Targets      []MedievalFairTargetView `json:"targets"`
	FairsDone    int                      `json:"fairsDone"`
	FairsFailed  int                      `json:"fairsFailed"`

	PlagueActive      bool    `json:"plagueActive"`
	PlagueDays        int     `json:"plagueDays"`
	PlagueDuration    int     `json:"plagueDuration"`
	PlagueDeaths      int     `json:"plagueDeaths"`
	PlagueSurvived    int     `json:"plagueSurvived"`
	PlagueSeen        bool    `json:"plagueSeen"`
	PlagueQuarantine  int     `json:"plagueQuarantine"`
	PlagueQuarantined bool    `json:"plagueQuarantined"`
	PlagueRate        float64 `json:"plagueRate"`
	CanQuarantine     bool    `json:"canQuarantine"`
	QuarantineReason  string  `json:"quarantineReason,omitempty"`
	QuarantineCost    float64 `json:"quarantineCost"`
	QuarantineDays    int     `json:"quarantineDays"`
	HasLazaret        bool    `json:"hasLazaret"`

	Treasury float64 `json:"treasury"`
}

func (a *App) medievalSummaryLocked(player *simulation.Country) MedievalSummaryView {
	if player == nil || !player.MedievalReady {
		return MedievalSummaryView{}
	}
	e := a.game.Engine
	sum := MedievalSummaryView{
		Ready:             true,
		InMedieval:        player.Era == simulation.EraMedieval,
		Stage:             player.MedievalStage,
		StageTitle:        simulation.MedievalStageTitle(player.MedievalStage),
		Progress:          e.MedievalProgress(player),
		PathID:            player.MedievalPath,
		PathTitle:         simulation.MedievalPathTitle(player.MedievalPath),
		Keeps:             len(player.MedievalKeeps),
		KeepsTotal:        len(simulation.MedievalKeeps()),
		Tournaments:       player.MedievalTournaments,
		FairsDone:         player.MedievalFairsDone,
		PlagueActive:      player.PlagueActive,
		PlagueDays:        player.PlagueDays,
		PlagueSurvived:    player.PlagueSurvived,
		PlagueDeaths:      player.PlagueDeaths,
		PlagueQuarantine:  player.PlagueQuarantine,
		PlagueQuarantined: player.PlagueQuarantined,
	}
	if player.PlagueActive {
		sum.PlagueRate = e.PlagueDeathRate(player)
	}
	if player.Era == simulation.EraMedieval && player.MedievalStage < 3 {
		sum.NextThreshold = simulation.MedievalNextThreshold(player)
		sum.NextStageTitle = simulation.MedievalStageTitle(player.MedievalStage + 1)
		sum.EarlyModernBlocked = true
		sum.EarlyModernReason = fmt.Sprintf("Раннее Новое время откроется на стадии «%s»: очки Средневековья %d/%d", simulation.MedievalStageTitle(3), sum.Progress, simulation.MedievalStageThreshold(3))
	}
	if player.MedievalFair != nil {
		sum.FairTitle = player.MedievalFair.TargetName
		sum.FairDays = player.MedievalFair.DaysLeft
		sum.FairSuccess = player.MedievalFair.Success
	}
	return sum
}

func (a *App) medievalAgeViewLocked(player *simulation.Country) MedievalAgeView {
	e := a.game.Engine
	e.EnsureMedievalAge(player)
	view := MedievalAgeView{
		InMedieval:       player.Era == simulation.EraMedieval,
		Era:              player.Era.String(),
		Stage:            player.MedievalStage,
		StageTitle:       simulation.MedievalStageTitle(player.MedievalStage),
		Progress:         e.MedievalProgress(player),
		NextThreshold:    simulation.MedievalNextThreshold(player),
		PathID:           player.MedievalPath,
		PathChangeCost:   simulation.MedievalPathChangeCost,
		PathChangeLaugh:  simulation.MedievalPathChangeLaugh,
		KeepsBuilt:       len(player.MedievalKeeps),
		Tournaments:      player.MedievalTournaments,
		TournamentCd:     player.MedievalTournamentCooldown,
		FairDays:         simulation.MedievalFairBaseDays,
		FairsDone:        player.MedievalFairsDone,
		FairsFailed:      player.MedievalFairsFailed,
		PlagueActive:     player.PlagueActive,
		PlagueDays:       player.PlagueDays,
		PlagueDuration:   simulation.MedievalPlagueDays,
		PlagueDeaths:     player.PlagueDeaths,
		PlagueSurvived:   player.PlagueSurvived,
		PlagueSeen:       player.PlagueSeen,
		PlagueQuarantine: player.PlagueQuarantine,
		QuarantineCost:   simulation.MedievalQuarantineCost,
		QuarantineDays:   simulation.MedievalQuarantineDays,
		HasLazaret:       containsStr(player.MedievalKeeps, "plague_lazaret"),
		Treasury:         player.Treasury,
		Stages:           []MedievalStageView{},
		Paths:            []MedievalPathView{},
		Keeps:            []MedievalKeepView{},
		Targets:          []MedievalFairTargetView{},
	}
	view.PlagueQuarantined = player.PlagueQuarantined
	if player.PlagueActive {
		view.PlagueRate = e.PlagueDeathRate(player)
	}
	if hasMedievalTechView(player, "guild_charter") {
		view.FairDays -= 2
	}
	if view.InMedieval && view.Stage < 3 {
		view.NextStageTitle = simulation.MedievalStageTitle(view.Stage + 1)
		view.EarlyModernBlocked = true
		view.EarlyModernReason = fmt.Sprintf("Раннее Новое время откроется на стадии «%s»: очки Средневековья %d/%d", simulation.MedievalStageTitle(3), view.Progress, simulation.MedievalStageThreshold(3))
	}
	for _, tech := range simulation.Technologies() {
		if tech.ID == "printing_press" {
			view.EarlyModernCost = tech.Cost
			break
		}
	}
	view.HasEarlyModern = containsStr(player.Techs, "printing_press")
	for i := 0; i < simulation.MedievalStagesCount; i++ {
		view.Stages = append(view.Stages, MedievalStageView{
			Index: i, Title: simulation.MedievalStageTitle(i), Threshold: simulation.MedievalStageThreshold(i),
			Reached: player.MedievalStage >= i || player.Era > simulation.EraMedieval,
			Current: player.MedievalStage == i && player.Era == simulation.EraMedieval,
		})
	}
	if path, ok := simulation.LookupMedievalPath(player.MedievalPath); ok {
		view.PathTitle = path.Title
		view.PathDesc = path.Description
		view.PathMotto = path.Motto
	}
	for _, p := range simulation.MedievalPaths() {
		pv := MedievalPathView{
			ID: p.ID, Title: p.Title, Description: p.Description, Motto: p.Motto,
			Mods: simulation.DescribeModifiers(p.Mods), TournamentBonus: p.TournamentBonus,
			FairBonus: p.FairBonus, LaughPerTick: p.LaughPerTick, Selected: player.MedievalPath == p.ID,
			CostTreasury: simulation.MedievalPathChangeCost, CostLaugh: simulation.MedievalPathChangeLaugh,
		}
		if err := e.CanChooseMedievalPath(player, p.ID); err == nil {
			pv.CanChoose = true
		} else {
			pv.Reason = err.Error()
		}
		view.Paths = append(view.Paths, pv)
	}
	for _, def := range simulation.MedievalKeeps() {
		treasury, goods := simulation.MedievalKeepCost(player, def)
		kv := MedievalKeepView{
			ID: def.ID, Title: def.Title, Description: def.Description, Motto: def.Motto,
			CostText: bronzeGoodsCostText(treasury, goods),
			Mods:     simulation.DescribeModifiers(def.Mods),
			Laugh:    def.Laugh, Legitimacy: def.Legitimacy, Prestige: def.Prestige,
			Built: containsStr(player.MedievalKeeps, def.ID),
		}
		if err := e.CanCommissionKeep(player, def.ID); err == nil {
			kv.CanCommission = true
		} else {
			kv.Reason = err.Error()
		}
		view.Keeps = append(view.Keeps, kv)
	}
	view.TournamentCost = bronzeGoodsCostText(simulation.MedievalTournamentCost, map[string]float64{"wheat": 10})
	if err := e.CanHoldTournament(player); err == nil {
		view.CanTournament = true
	} else {
		view.TournamentReason = err.Error()
	}
	view.FairCostText = bronzeGoodsCostText(simulation.MedievalFairCost, map[string]float64{"wheat": 10})
	if player.MedievalFair != nil {
		view.ActiveFair = &MedievalActiveFairView{
			TargetID: player.MedievalFair.TargetID, TargetName: player.MedievalFair.TargetName,
			DaysLeft: player.MedievalFair.DaysLeft, Success: player.MedievalFair.Success,
		}
	}
	for _, id := range e.CountryIDs() {
		if id == player.ID {
			continue
		}
		other := e.Countries[id]
		if other == nil || e.IsAtWar(player.ID, id) {
			continue
		}
		tv := MedievalFairTargetView{
			ID: other.ID, Name: other.Name, Relation: e.RelationBetween(player.ID, id),
			Ally: e.IsAlly(player.ID, id), Trade: e.IsTradePartner(player.ID, id),
			Success: simulation.MedievalFairSuccess(e, player, other),
		}
		if err := e.CanStartMedievalFair(player, other); err == nil {
			tv.CanSend = true
		} else {
			tv.Reason = err.Error()
		}
		view.Targets = append(view.Targets, tv)
	}
	sort.SliceStable(view.Targets, func(i, j int) bool {
		si := view.Targets[i].Relation + view.Targets[i].Success
		sj := view.Targets[j].Relation + view.Targets[j].Success
		if view.Targets[i].Ally != view.Targets[j].Ally {
			return view.Targets[i].Ally
		}
		if view.Targets[i].Trade != view.Targets[j].Trade {
			return view.Targets[i].Trade
		}
		if si != sj {
			return si > sj
		}
		return view.Targets[i].ID < view.Targets[j].ID
	})
	if len(view.Targets) > 12 {
		view.Targets = view.Targets[:12]
	}
	if err := e.CanDeclareQuarantine(player); err == nil {
		view.CanQuarantine = true
	} else {
		view.QuarantineReason = err.Error()
	}
	return view
}

func hasMedievalTechView(c *simulation.Country, techID string) bool {
	return c != nil && containsStr(c.Techs, techID)
}

// GetMedievalAge возвращает данные окна «Крест, замок и чума».
func (a *App) GetMedievalAge() MedievalAgeView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return MedievalAgeView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return MedievalAgeView{}
	}
	return a.medievalAgeViewLocked(player)
}

// MedievalAction выполняет действие из окна «Крест, замок и чума».
func (a *App) MedievalAction(kind, target, choice string) CommandResult {
	a.mu.Lock()
	if a.screen != "game" {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Нет активной игры"}
	}
	e := a.game.Engine
	pid := a.playerID
	if e.Countries[pid] == nil {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Страна игрока не найдена"}
	}
	kind = strings.TrimSpace(kind)
	var err error
	okMsg := "Готово"
	switch kind {
	case "choose_path":
		err = e.ChooseMedievalPath(pid, choice)
		okMsg = "Путь короны избран"
	case "commission_keep":
		err = e.CommissionKeep(pid, choice)
		okMsg = "Твердыня возведена"
	case "hold_tournament":
		err = e.HoldTournament(pid)
		okMsg = "Турнир прошёл с блеском"
	case "start_fair":
		err = e.StartMedievalFair(pid, target)
		okMsg = "Великая ярмарка отправилась в путь"
	case "quarantine":
		err = e.DeclareQuarantine(pid)
		okMsg = "Карантин введён"
	case "advance_stage":
		err = e.AdvanceMedievalStage(pid)
		okMsg = "Стадия Средневековья выросла"
	default:
		err = fmt.Errorf("неизвестное действие Средневековья: %s", kind)
	}
	if err != nil {
		res := a.resultLocked(err, "")
		st := a.stateLocked()
		a.mu.Unlock()
		a.emitState(st)
		return res
	}
	a.worldSeq++
	res := a.resultLocked(nil, okMsg)
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}
