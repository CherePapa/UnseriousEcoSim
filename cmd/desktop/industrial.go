package main

import (
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Пар и сталь» (0.30): представления Индустриальной эры ----------

type IndustrialSummaryView struct {
	Ready            bool    `json:"ready,omitempty"`
	InIndustrial     bool    `json:"inIndustrial,omitempty"`
	Stage            int     `json:"stage"`
	StageTitle       string  `json:"stageTitle,omitempty"`
	Progress         int     `json:"progress"`
	NextThreshold    int     `json:"nextThreshold,omitempty"`
	NextStageTitle   string  `json:"nextStageTitle,omitempty"`
	PathID           string  `json:"pathId,omitempty"`
	PathTitle        string  `json:"pathTitle,omitempty"`
	Enterprises      int     `json:"enterprises"`
	EnterprisesTotal int     `json:"enterprisesTotal"`
	Railways         int     `json:"railways"`
	RailwayDays      int     `json:"railwayDays,omitempty"`
	RailwaySuccess   int     `json:"railwaySuccess,omitempty"`
	LaborMovement    float64 `json:"laborMovement,omitempty"`
	LaborTitle       string  `json:"laborTitle,omitempty"`
	LaborStanceID    string  `json:"laborStanceId,omitempty"`
	LaborStanceTitle string  `json:"laborStanceTitle,omitempty"`
	StrikeRisk       bool    `json:"strikeRisk,omitempty"`
}

type IndustrialStageView struct {
	Index     int    `json:"index"`
	Title     string `json:"title"`
	Threshold int    `json:"threshold"`
	Reached   bool   `json:"reached"`
	Current   bool   `json:"current"`
}

type IndustrialPathView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Motto        string  `json:"motto"`
	Mods         string  `json:"mods"`
	RailwayBonus int     `json:"railwayBonus"`
	LaughPerTick float64 `json:"laughPerTick"`
	Selected     bool    `json:"selected"`
	CanChoose    bool    `json:"canChoose"`
	CostTreasury float64 `json:"costTreasury"`
	CostLaugh    float64 `json:"costLaugh"`
	Reason       string  `json:"reason,omitempty"`
}

type IndustrialEnterpriseView struct {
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

type IndustrialRailwayView struct {
	DaysLeft int `json:"daysLeft"`
	Success  int `json:"success"`
}

type IndustrialLaborStanceView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Motto        string  `json:"motto"`
	Mods         string  `json:"mods"`
	LaughPerTick float64 `json:"laughPerTick"`
	Selected     bool    `json:"selected"`
	CanChoose    bool    `json:"canChoose"`
	CostTreasury float64 `json:"costTreasury"`
	CostLaugh    float64 `json:"costLaugh"`
	Reason       string  `json:"reason,omitempty"`
}

type IndustrialAgeView struct {
	InIndustrial   bool                  `json:"inIndustrial"`
	Era            string                `json:"era"`
	Stage          int                   `json:"stage"`
	StageTitle     string                `json:"stageTitle"`
	Progress       int                   `json:"progress"`
	NextThreshold  int                   `json:"nextThreshold"`
	NextStageTitle string                `json:"nextStageTitle,omitempty"`
	Stages         []IndustrialStageView `json:"stages"`

	PathID          string               `json:"pathId,omitempty"`
	PathTitle       string               `json:"pathTitle,omitempty"`
	PathDesc        string               `json:"pathDesc,omitempty"`
	PathMotto       string               `json:"pathMotto,omitempty"`
	PathChangeCost  float64              `json:"pathChangeCost"`
	PathChangeLaugh float64              `json:"pathChangeLaugh"`
	Paths           []IndustrialPathView `json:"paths"`

	EnterprisesBuilt int                        `json:"enterprisesBuilt"`
	Enterprises      []IndustrialEnterpriseView `json:"enterprises"`
	Railways         int                        `json:"railways"`
	RailwayCost      float64                    `json:"railwayCost"`
	RailwayCostText  string                     `json:"railwayCostText"`
	RailwayDays      int                        `json:"railwayDays"`
	RailwaySuccess   int                        `json:"railwaySuccess"`
	CanRailway       bool                       `json:"canRailway"`
	RailwayReason    string                     `json:"railwayReason,omitempty"`
	ActiveRailway    *IndustrialRailwayView     `json:"activeRailway,omitempty"`

	LaborMovement    float64                     `json:"laborMovement"`
	LaborTitle       string                      `json:"laborTitle"`
	LaborStrikeAt    float64                     `json:"laborStrikeAt"`
	LaborStanceID    string                      `json:"laborStanceId,omitempty"`
	LaborStanceTitle string                      `json:"laborStanceTitle,omitempty"`
	LaborChangeCost  float64                     `json:"laborChangeCost"`
	LaborChangeLaugh float64                     `json:"laborChangeLaugh"`
	LaborStances     []IndustrialLaborStanceView `json:"laborStances"`

	Treasury float64 `json:"treasury"`
}

func industrialStrikeRisk(c *simulation.Country) bool {
	if c == nil {
		return false
	}
	return c.LaborMovement >= simulation.IndustrialLaborStrikeAt && c.LaborStance != "partnership" && c.LaborStance != "soviets"
}

func (a *App) industrialSummaryLocked(player *simulation.Country) IndustrialSummaryView {
	if player == nil || !player.IndustrialReady {
		return IndustrialSummaryView{}
	}
	e := a.game.Engine
	sum := IndustrialSummaryView{
		Ready:            true,
		InIndustrial:     player.Era == simulation.EraIndustrial,
		Stage:            player.IndustrialStage,
		StageTitle:       simulation.IndustrialStageTitle(player.IndustrialStage),
		Progress:         e.IndustrialProgress(player),
		PathID:           player.IndustrialPath,
		PathTitle:        simulation.IndustrialPathTitle(player.IndustrialPath),
		Enterprises:      len(player.IndustrialEnterprises),
		EnterprisesTotal: len(simulation.IndustrialEnterprises()),
		Railways:         player.IndustrialRailways,
		LaborMovement:    round1(player.LaborMovement),
		LaborTitle:       simulation.LaborMovementTitle(player.LaborMovement),
		LaborStanceID:    player.LaborStance,
		LaborStanceTitle: simulation.IndustrialLaborStanceTitle(player.LaborStance),
		StrikeRisk:       industrialStrikeRisk(player),
	}
	if player.IndustrialRailway != nil {
		sum.RailwayDays = player.IndustrialRailway.DaysLeft
		sum.RailwaySuccess = player.IndustrialRailway.Success
	}
	if sum.InIndustrial && player.IndustrialStage < 3 {
		sum.NextThreshold = simulation.IndustrialNextThreshold(player)
		sum.NextStageTitle = simulation.IndustrialStageTitle(player.IndustrialStage + 1)
	}
	return sum
}

func (a *App) industrialAgeViewLocked(player *simulation.Country) IndustrialAgeView {
	e := a.game.Engine
	e.EnsureIndustrialAge(player)
	view := IndustrialAgeView{
		InIndustrial:     player.Era == simulation.EraIndustrial,
		Era:              player.Era.String(),
		Stage:            player.IndustrialStage,
		StageTitle:       simulation.IndustrialStageTitle(player.IndustrialStage),
		Progress:         e.IndustrialProgress(player),
		NextThreshold:    simulation.IndustrialNextThreshold(player),
		PathID:           player.IndustrialPath,
		PathChangeCost:   simulation.IndustrialPathChangeCost,
		PathChangeLaugh:  simulation.IndustrialPathChangeLaugh,
		EnterprisesBuilt: len(player.IndustrialEnterprises),
		Railways:         player.IndustrialRailways,
		RailwayCost:      simulation.IndustrialRailwayCost,
		RailwayDays:      simulation.IndustrialRailwayDays,
		LaborMovement:    round1(player.LaborMovement),
		LaborTitle:       simulation.LaborMovementTitle(player.LaborMovement),
		LaborStrikeAt:    simulation.IndustrialLaborStrikeAt,
		LaborStanceID:    player.LaborStance,
		LaborChangeCost:  simulation.IndustrialLaborCost,
		LaborChangeLaugh: simulation.IndustrialLaborLaugh,
		Treasury:         player.Treasury,
		Stages:           []IndustrialStageView{},
		Paths:            []IndustrialPathView{},
		Enterprises:      []IndustrialEnterpriseView{},
		LaborStances:     []IndustrialLaborStanceView{},
	}
	if view.InIndustrial && view.Stage < 3 {
		view.NextStageTitle = simulation.IndustrialStageTitle(view.Stage + 1)
	}
	for i := 0; i < simulation.IndustrialStagesCount; i++ {
		view.Stages = append(view.Stages, IndustrialStageView{
			Index: i, Title: simulation.IndustrialStageTitle(i), Threshold: simulation.IndustrialStageThreshold(i),
			Reached: player.IndustrialStage >= i,
			Current: player.IndustrialStage == i && player.Era == simulation.EraIndustrial,
		})
	}
	if path, ok := simulation.LookupIndustrialPath(player.IndustrialPath); ok {
		view.PathTitle = path.Title
		view.PathDesc = path.Description
		view.PathMotto = path.Motto
	}
	for _, p := range simulation.IndustrialPaths() {
		pv := IndustrialPathView{
			ID: p.ID, Title: p.Title, Description: p.Description, Motto: p.Motto,
			Mods: simulation.DescribeModifiers(p.Mods), RailwayBonus: p.RailwayBonus,
			LaughPerTick: p.LaughPerTick,
			Selected:     player.IndustrialPath == p.ID,
			CostTreasury: simulation.IndustrialPathChangeCost, CostLaugh: simulation.IndustrialPathChangeLaugh,
		}
		if err := e.CanChooseIndustrialPath(player, p.ID); err == nil {
			pv.CanChoose = true
		} else {
			pv.Reason = err.Error()
		}
		view.Paths = append(view.Paths, pv)
	}
	for _, def := range simulation.IndustrialEnterprises() {
		treasury, goods := simulation.IndustrialEnterpriseCost(player, def)
		iv := IndustrialEnterpriseView{
			ID: def.ID, Title: def.Title, Description: def.Description, Motto: def.Motto,
			CostText: bronzeGoodsCostText(treasury, goods),
			Mods:     simulation.DescribeModifiers(def.Mods),
			Laugh:    def.Laugh, Legitimacy: def.Legitimacy, Prestige: def.Prestige,
			Built: containsStr(player.IndustrialEnterprises, def.ID),
		}
		if err := e.CanCommissionEnterprise(player, def.ID); err == nil {
			iv.CanCommission = true
		} else {
			iv.Reason = err.Error()
		}
		view.Enterprises = append(view.Enterprises, iv)
	}
	view.RailwayCostText = bronzeGoodsCostText(simulation.IndustrialRailwayCost, map[string]float64{"wood": 20, "iron": 15, "tools": 15})
	view.RailwaySuccess = simulation.IndustrialRailwaySuccess(e, player)
	if err := e.CanStartIndustrialRailway(player); err == nil {
		view.CanRailway = true
	} else {
		view.RailwayReason = err.Error()
	}
	if player.IndustrialRailway != nil {
		view.ActiveRailway = &IndustrialRailwayView{
			DaysLeft: player.IndustrialRailway.DaysLeft, Success: player.IndustrialRailway.Success,
		}
	}
	if s, ok := simulation.LookupIndustrialLaborStance(player.LaborStance); ok {
		view.LaborStanceTitle = s.Title
	}
	for _, s := range simulation.IndustrialLaborStances() {
		sv := IndustrialLaborStanceView{
			ID: s.ID, Title: s.Title, Description: s.Description, Motto: s.Motto,
			Mods: simulation.DescribeModifiers(s.Mods), LaughPerTick: s.LaughPerTick,
			Selected:     player.LaborStance == s.ID,
			CostTreasury: simulation.IndustrialLaborCost, CostLaugh: simulation.IndustrialLaborLaugh,
		}
		if err := e.CanChooseIndustrialLaborStance(player, s.ID); err == nil {
			sv.CanChoose = true
		} else {
			sv.Reason = err.Error()
		}
		view.LaborStances = append(view.LaborStances, sv)
	}
	return view
}

// GetIndustrialAge возвращает данные окна «Пар и сталь».
func (a *App) GetIndustrialAge() IndustrialAgeView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return IndustrialAgeView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return IndustrialAgeView{}
	}
	return a.industrialAgeViewLocked(player)
}

// IndustrialAction выполняет действие из окна «Пар и сталь».
func (a *App) IndustrialAction(kind, target, choice string) CommandResult {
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
		err = e.ChooseIndustrialPath(pid, choice)
		okMsg = "Путь развития избран"
	case "commission_enterprise":
		err = e.CommissionEnterprise(pid, choice)
		okMsg = "Предприятие построено"
	case "start_railway":
		err = e.StartIndustrialRailway(pid)
		okMsg = "Железнодорожная стройка началась"
	case "choose_labor":
		err = e.ChooseIndustrialLaborStance(pid, choice)
		okMsg = "Стойкость к рабочему движению избрана"
	case "advance_stage":
		err = e.AdvanceIndustrialStage(pid)
		okMsg = "Стадия Индустриальной эры выросла"
	default:
		err = fmt.Errorf("неизвестное действие Индустриальной эры: %s", kind)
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
