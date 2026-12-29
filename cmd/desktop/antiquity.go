package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Мрамор и форум» (0.16): представления Античности ----------

type AntiquitySummaryView struct {
	Ready           bool   `json:"ready,omitempty"`
	InAntiquity     bool   `json:"inAntiquity,omitempty"`
	Stage           int    `json:"stage"`
	StageTitle      string `json:"stageTitle,omitempty"`
	Progress        int    `json:"progress"`
	NextThreshold   int    `json:"nextThreshold,omitempty"`
	NextStageTitle  string `json:"nextStageTitle,omitempty"`
	MedievalBlocked bool   `json:"medievalBlocked,omitempty"`
	MedievalReason  string `json:"medievalReason,omitempty"`
	SchoolID        string `json:"schoolId,omitempty"`
	SchoolTitle     string `json:"schoolTitle,omitempty"`
	Monuments       int    `json:"monuments"`
	MonumentsTotal  int    `json:"monumentsTotal"`
	Triumphs        int    `json:"triumphs"`
	EmbassyTitle    string `json:"embassyTitle,omitempty"`
	EmbassyDays     int    `json:"embassyDays,omitempty"`
	EmbassySuccess  int    `json:"embassySuccess,omitempty"`
	EmbassiesDone   int    `json:"embassiesDone"`
}

type AntiquityStageView struct {
	Index     int    `json:"index"`
	Title     string `json:"title"`
	Threshold int    `json:"threshold"`
	Reached   bool   `json:"reached"`
	Current   bool   `json:"current"`
}

type AntiquitySchoolView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Motto        string  `json:"motto"`
	Mods         string  `json:"mods"`
	EmbassyBonus int     `json:"embassyBonus"`
	LaughPerTick float64 `json:"laughPerTick"`
	Selected     bool    `json:"selected"`
	CanChoose    bool    `json:"canChoose"`
	CostTreasury float64 `json:"costTreasury"`
	CostLaugh    float64 `json:"costLaugh"`
	Reason       string  `json:"reason,omitempty"`
}

type AntiquityMonumentView struct {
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

type AntiquityActiveEmbassyView struct {
	TargetID   string `json:"targetId"`
	TargetName string `json:"targetName"`
	DaysLeft   int    `json:"daysLeft"`
	Success    int    `json:"success"`
}

type AntiquityEmbassyTargetView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Relation int    `json:"relation"`
	Ally     bool   `json:"ally"`
	Trade    bool   `json:"trade"`
	Success  int    `json:"success"`
	CanSend  bool   `json:"canSend"`
	Reason   string `json:"reason,omitempty"`
}

type AntiquityAgeView struct {
	InAntiquity    bool                 `json:"inAntiquity"`
	Era            string               `json:"era"`
	Stage          int                  `json:"stage"`
	StageTitle     string               `json:"stageTitle"`
	Progress       int                  `json:"progress"`
	NextThreshold  int                  `json:"nextThreshold"`
	NextStageTitle string               `json:"nextStageTitle,omitempty"`
	Stages         []AntiquityStageView `json:"stages"`

	MedievalBlocked bool    `json:"medievalBlocked"`
	MedievalReason  string  `json:"medievalReason,omitempty"`
	MedievalCost    float64 `json:"medievalCost"`
	HasMedieval     bool    `json:"hasMedieval"`

	SchoolID          string                `json:"schoolId,omitempty"`
	SchoolTitle       string                `json:"schoolTitle,omitempty"`
	SchoolDesc        string                `json:"schoolDesc,omitempty"`
	SchoolMotto       string                `json:"schoolMotto,omitempty"`
	SchoolChangeCost  float64               `json:"schoolChangeCost"`
	SchoolChangeLaugh float64               `json:"schoolChangeLaugh"`
	Schools           []AntiquitySchoolView `json:"schools"`

	MonumentsBuilt int                     `json:"monumentsBuilt"`
	Monuments      []AntiquityMonumentView `json:"monuments"`

	Triumphs        int    `json:"triumphs"`
	TriumphCooldown int    `json:"triumphCooldown"`
	CanTriumph      bool   `json:"canTriumph"`
	TriumphReason   string `json:"triumphReason,omitempty"`
	TriumphCostText string `json:"triumphCostText"`

	ActiveEmbassy   *AntiquityActiveEmbassyView  `json:"activeEmbassy,omitempty"`
	EmbassyDays     int                          `json:"embassyDays"`
	EmbassyCostText string                       `json:"embassyCostText"`
	Targets         []AntiquityEmbassyTargetView `json:"targets"`
	EmbassiesDone   int                          `json:"embassiesDone"`
	EmbassiesFailed int                          `json:"embassiesFailed"`

	Treasury float64 `json:"treasury"`
}

func (a *App) antiquitySummaryLocked(player *simulation.Country) AntiquitySummaryView {
	if player == nil || !player.AntiquityReady {
		return AntiquitySummaryView{}
	}
	e := a.game.Engine
	sum := AntiquitySummaryView{
		Ready:          true,
		InAntiquity:    player.Era == simulation.EraAntiquity,
		Stage:          player.AntiquityStage,
		StageTitle:     simulation.AntiquityStageTitle(player.AntiquityStage),
		Progress:       e.AntiquityProgress(player),
		SchoolID:       player.AntiquitySchool,
		SchoolTitle:    simulation.AntiquitySchoolTitle(player.AntiquitySchool),
		Monuments:      len(player.AntiquityMonuments),
		MonumentsTotal: len(simulation.AntiquityMonuments()),
		Triumphs:       player.AntiquityTriumphs,
		EmbassiesDone:  player.AntiquityEmbassiesDone,
	}
	if player.Era == simulation.EraAntiquity && player.AntiquityStage < 3 {
		sum.NextThreshold = simulation.AntiquityNextThreshold(player)
		sum.NextStageTitle = simulation.AntiquityStageTitle(player.AntiquityStage + 1)
		sum.MedievalBlocked = true
		sum.MedievalReason = fmt.Sprintf("Средневековье откроется на стадии «%s»: очки античности %d/%d", simulation.AntiquityStageTitle(3), sum.Progress, simulation.AntiquityStageThreshold(3))
	}
	if player.AntiquityEmbassy != nil {
		sum.EmbassyTitle = player.AntiquityEmbassy.TargetName
		sum.EmbassyDays = player.AntiquityEmbassy.DaysLeft
		sum.EmbassySuccess = player.AntiquityEmbassy.Success
	}
	return sum
}

func (a *App) antiquityAgeViewLocked(player *simulation.Country) AntiquityAgeView {
	e := a.game.Engine
	e.EnsureAntiquityAge(player)
	view := AntiquityAgeView{
		InAntiquity:       player.Era == simulation.EraAntiquity,
		Era:               player.Era.String(),
		Stage:             player.AntiquityStage,
		StageTitle:        simulation.AntiquityStageTitle(player.AntiquityStage),
		Progress:          e.AntiquityProgress(player),
		NextThreshold:     simulation.AntiquityNextThreshold(player),
		SchoolID:          player.AntiquitySchool,
		SchoolChangeCost:  simulation.AntiquitySchoolChangeCost,
		SchoolChangeLaugh: simulation.AntiquitySchoolChangeLaugh,
		MonumentsBuilt:    len(player.AntiquityMonuments),
		Triumphs:          player.AntiquityTriumphs,
		TriumphCooldown:   player.AntiquityTriumphCooldown,
		EmbassyDays:       simulation.AntiquityEmbassyBaseDays,
		EmbassiesDone:     player.AntiquityEmbassiesDone,
		EmbassiesFailed:   player.AntiquityEmbassiesFailed,
		Treasury:          player.Treasury,
		Stages:            []AntiquityStageView{},
		Schools:           []AntiquitySchoolView{},
		Monuments:         []AntiquityMonumentView{},
		Targets:           []AntiquityEmbassyTargetView{},
	}
	if hasAntiquityTechView(player, "republican_law") {
		view.EmbassyDays -= 2
	}
	if view.InAntiquity && view.Stage < 3 {
		view.NextStageTitle = simulation.AntiquityStageTitle(view.Stage + 1)
		view.MedievalBlocked = true
		view.MedievalReason = fmt.Sprintf("Средневековье откроется на стадии «%s»: очки античности %d/%d", simulation.AntiquityStageTitle(3), view.Progress, simulation.AntiquityStageThreshold(3))
	}
	for _, tech := range simulation.Technologies() {
		if tech.ID == "feudal_order" {
			view.MedievalCost = tech.Cost
			break
		}
	}
	view.HasMedieval = containsStr(player.Techs, "feudal_order")
	for i := 0; i < simulation.AntiquityStagesCount; i++ {
		view.Stages = append(view.Stages, AntiquityStageView{
			Index: i, Title: simulation.AntiquityStageTitle(i), Threshold: simulation.AntiquityStageThreshold(i),
			Reached: player.AntiquityStage >= i || player.Era > simulation.EraAntiquity,
			Current: player.AntiquityStage == i && player.Era == simulation.EraAntiquity,
		})
	}
	if school, ok := simulation.LookupAntiquitySchool(player.AntiquitySchool); ok {
		view.SchoolTitle = school.Title
		view.SchoolDesc = school.Description
		view.SchoolMotto = school.Motto
	}
	for _, s := range simulation.AntiquitySchools() {
		sv := AntiquitySchoolView{
			ID: s.ID, Title: s.Title, Description: s.Description, Motto: s.Motto,
			Mods: simulation.DescribeModifiers(s.Mods), EmbassyBonus: s.EmbassyBonus,
			LaughPerTick: s.LaughPerTick, Selected: player.AntiquitySchool == s.ID,
			CostTreasury: simulation.AntiquitySchoolChangeCost, CostLaugh: simulation.AntiquitySchoolChangeLaugh,
		}
		if err := e.CanChooseAntiquitySchool(player, s.ID); err == nil {
			sv.CanChoose = true
		} else {
			sv.Reason = err.Error()
		}
		view.Schools = append(view.Schools, sv)
	}
	for _, def := range simulation.AntiquityMonuments() {
		treasury, goods := simulation.AntiquityMonumentCost(player, def)
		mv := AntiquityMonumentView{
			ID: def.ID, Title: def.Title, Description: def.Description, Motto: def.Motto,
			CostText: bronzeGoodsCostText(treasury, goods),
			Mods:     simulation.DescribeModifiers(def.Mods),
			Laugh:    def.Laugh, Legitimacy: def.Legitimacy, Prestige: def.Prestige,
			Built: containsStr(player.AntiquityMonuments, def.ID),
		}
		if err := e.CanCommissionMonument(player, def.ID); err == nil {
			mv.CanCommission = true
		} else {
			mv.Reason = err.Error()
		}
		view.Monuments = append(view.Monuments, mv)
	}
	view.TriumphCostText = bronzeGoodsCostText(simulation.AntiquityTriumphCost, map[string]float64{"wheat": 10})
	if err := e.CanHoldTriumph(player); err == nil {
		view.CanTriumph = true
	} else {
		view.TriumphReason = err.Error()
	}
	view.EmbassyCostText = bronzeGoodsCostText(simulation.AntiquityEmbassyCost, map[string]float64{"wheat": 10})
	if player.AntiquityEmbassy != nil {
		view.ActiveEmbassy = &AntiquityActiveEmbassyView{
			TargetID: player.AntiquityEmbassy.TargetID, TargetName: player.AntiquityEmbassy.TargetName,
			DaysLeft: player.AntiquityEmbassy.DaysLeft, Success: player.AntiquityEmbassy.Success,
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
		tv := AntiquityEmbassyTargetView{
			ID: other.ID, Name: other.Name, Relation: e.RelationBetween(player.ID, id),
			Ally: e.IsAlly(player.ID, id), Trade: e.IsTradePartner(player.ID, id),
			Success: simulation.AntiquityEmbassySuccess(e, player, other),
		}
		if err := e.CanSendAntiquityEmbassy(player, other); err == nil {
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
	return view
}

func hasAntiquityTechView(c *simulation.Country, techID string) bool {
	return c != nil && containsStr(c.Techs, techID)
}

// GetAntiquityAge возвращает данные окна «Мрамор и форум».
func (a *App) GetAntiquityAge() AntiquityAgeView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return AntiquityAgeView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return AntiquityAgeView{}
	}
	return a.antiquityAgeViewLocked(player)
}

// AntiquityAction выполняет действие из окна «Мрамор и форум».
func (a *App) AntiquityAction(kind, target, choice string) CommandResult {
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
	case "choose_school":
		err = e.ChooseAntiquitySchool(pid, choice)
		okMsg = "Философская школа избрана"
	case "commission_monument":
		err = e.CommissionMonument(pid, choice)
		okMsg = "Мраморный шедевр создан"
	case "hold_triumph":
		err = e.HoldTriumph(pid)
		okMsg = "Триумф прошёл с блеском"
	case "send_embassy":
		err = e.StartAntiquityEmbassy(pid, target)
		okMsg = "Великое посольство отправилось в путь"
	case "advance_stage":
		err = e.AdvanceAntiquityStage(pid)
		okMsg = "Стадия Античности выросла"
	default:
		err = fmt.Errorf("неизвестное действие Античности: %s", kind)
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
