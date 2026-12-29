package main

import (
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Порох и типографии» (0.26): представления Раннего Нового времени ----------

type EarlyModernSummaryView struct {
	Ready             bool    `json:"ready,omitempty"`
	InEarlyModern     bool    `json:"inEarlyModern,omitempty"`
	Stage             int     `json:"stage"`
	StageTitle        string  `json:"stageTitle,omitempty"`
	Progress          int     `json:"progress"`
	NextThreshold     int     `json:"nextThreshold,omitempty"`
	NextStageTitle    string  `json:"nextStageTitle,omitempty"`
	IndustrialBlocked bool    `json:"industrialBlocked,omitempty"`
	IndustrialReason  string  `json:"industrialReason,omitempty"`
	PathID            string  `json:"pathId,omitempty"`
	PathTitle         string  `json:"pathTitle,omitempty"`
	Institutions      int     `json:"institutions"`
	InstitutionsTotal int     `json:"institutionsTotal"`
	Loans             int     `json:"loans"`
	ExpeditionDays    int     `json:"expeditionDays,omitempty"`
	ExpeditionSuccess int     `json:"expeditionSuccess,omitempty"`
	ExpeditionsDone   int     `json:"expeditionsDone"`
	Heresy            float64 `json:"heresy,omitempty"`
	HeresyStanceID    string  `json:"heresyStanceId,omitempty"`
	HeresyStanceTitle string  `json:"heresyStanceTitle,omitempty"`
	HeresyUnrest      bool    `json:"heresyUnrest,omitempty"`
}

type EarlyModernStageView struct {
	Index     int    `json:"index"`
	Title     string `json:"title"`
	Threshold int    `json:"threshold"`
	Reached   bool   `json:"reached"`
	Current   bool   `json:"current"`
}

type EarlyModernPathView struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Motto           string  `json:"motto"`
	Mods            string  `json:"mods"`
	LoanBonus       float64 `json:"loanBonus"`
	ExpeditionBonus int     `json:"expeditionBonus"`
	LaughPerTick    float64 `json:"laughPerTick"`
	Selected        bool    `json:"selected"`
	CanChoose       bool    `json:"canChoose"`
	CostTreasury    float64 `json:"costTreasury"`
	CostLaugh       float64 `json:"costLaugh"`
	Reason          string  `json:"reason,omitempty"`
}

type EarlyModernInstitutionView struct {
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

type HeresyStanceView struct {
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

type EarlyModernExpeditionView struct {
	DaysLeft int `json:"daysLeft"`
	Success  int `json:"success"`
}

type EarlyModernAgeView struct {
	InEarlyModern  bool                   `json:"inEarlyModern"`
	Era            string                 `json:"era"`
	Stage          int                    `json:"stage"`
	StageTitle     string                 `json:"stageTitle"`
	Progress       int                    `json:"progress"`
	NextThreshold  int                    `json:"nextThreshold"`
	NextStageTitle string                 `json:"nextStageTitle,omitempty"`
	Stages         []EarlyModernStageView `json:"stages"`

	IndustrialBlocked bool    `json:"industrialBlocked"`
	IndustrialReason  string  `json:"industrialReason,omitempty"`
	IndustrialCost    float64 `json:"industrialCost"`
	HasIndustrial     bool    `json:"hasIndustrial"`

	PathID          string                `json:"pathId,omitempty"`
	PathTitle       string                `json:"pathTitle,omitempty"`
	PathDesc        string                `json:"pathDesc,omitempty"`
	PathMotto       string                `json:"pathMotto,omitempty"`
	PathChangeCost  float64               `json:"pathChangeCost"`
	PathChangeLaugh float64               `json:"pathChangeLaugh"`
	Paths           []EarlyModernPathView `json:"paths"`

	InstitutionsBuilt int                          `json:"institutionsBuilt"`
	Institutions      []EarlyModernInstitutionView `json:"institutions"`

	Loans        int     `json:"loans"`
	LoanCooldown int     `json:"loanCooldown"`
	LoanAmount   float64 `json:"loanAmount"`
	LoanCdDays   int     `json:"loanCooldownDays"`
	CanLoan      bool    `json:"canLoan"`
	LoanReason   string  `json:"loanReason,omitempty"`
	LoanLoyalty  string  `json:"loanLoyalty"`

	ActiveExpedition   *EarlyModernExpeditionView `json:"activeExpedition,omitempty"`
	ExpeditionDays     int                        `json:"expeditionDays"`
	ExpeditionCostText string                     `json:"expeditionCostText"`
	ExpeditionSuccess  int                        `json:"expeditionSuccess"`
	CanExpedition      bool                       `json:"canExpedition"`
	ExpeditionReason   string                     `json:"expeditionReason,omitempty"`
	ExpeditionsDone    int                        `json:"expeditionsDone"`
	ExpeditionsFailed  int                        `json:"expeditionsFailed"`

	Heresy            float64            `json:"heresy"`
	HeresyUnrest      bool               `json:"heresyUnrest"`
	HeresyStanceID    string             `json:"heresyStanceId,omitempty"`
	HeresyStanceTitle string             `json:"heresyStanceTitle,omitempty"`
	HeresyChangeCost  float64            `json:"heresyChangeCost"`
	HeresyChangeLaugh float64            `json:"heresyChangeLaugh"`
	HeresyStances     []HeresyStanceView `json:"heresyStances"`

	Treasury float64 `json:"treasury"`
}

func (a *App) earlyModernSummaryLocked(player *simulation.Country) EarlyModernSummaryView {
	if player == nil || !player.EarlyModernReady {
		return EarlyModernSummaryView{}
	}
	e := a.game.Engine
	sum := EarlyModernSummaryView{
		Ready:             true,
		InEarlyModern:     player.Era == simulation.EraEarlyModern,
		Stage:             player.EarlyModernStage,
		StageTitle:        simulation.EarlyModernStageTitle(player.EarlyModernStage),
		Progress:          e.EarlyModernProgress(player),
		PathID:            player.EarlyModernPath,
		PathTitle:         simulation.EarlyModernPathTitle(player.EarlyModernPath),
		Institutions:      len(player.EarlyModernInstitutions),
		InstitutionsTotal: len(simulation.EarlyModernInstitutions()),
		Loans:             player.EarlyModernLoans,
		ExpeditionsDone:   player.EarlyModernExpeditionsDone,
		Heresy:            round1(player.Heresy),
		HeresyStanceID:    player.HeresyStance,
		HeresyStanceTitle: simulation.HeresyStanceTitle(player.HeresyStance),
		HeresyUnrest:      player.Heresy >= simulation.EarlyModernHeresyUnrestAt && player.HeresyStance != "tolerate" && player.HeresyStance != "lead",
	}
	if player.EarlyModernExpedition != nil {
		sum.ExpeditionDays = player.EarlyModernExpedition.DaysLeft
		sum.ExpeditionSuccess = player.EarlyModernExpedition.Success
	}
	if player.Era == simulation.EraEarlyModern && player.EarlyModernStage < 3 {
		sum.NextThreshold = simulation.EarlyModernNextThreshold(player)
		sum.NextStageTitle = simulation.EarlyModernStageTitle(player.EarlyModernStage + 1)
		sum.IndustrialBlocked = true
		sum.IndustrialReason = fmt.Sprintf("Индустриальная эра откроется на стадии «%s»: очки Раннего Нового времени %d/%d", simulation.EarlyModernStageTitle(3), sum.Progress, simulation.EarlyModernStageThreshold(3))
	}
	return sum
}

func (a *App) earlyModernAgeViewLocked(player *simulation.Country) EarlyModernAgeView {
	e := a.game.Engine
	e.EnsureEarlyModernAge(player)
	view := EarlyModernAgeView{
		InEarlyModern:     player.Era == simulation.EraEarlyModern,
		Era:               player.Era.String(),
		Stage:             player.EarlyModernStage,
		StageTitle:        simulation.EarlyModernStageTitle(player.EarlyModernStage),
		Progress:          e.EarlyModernProgress(player),
		NextThreshold:     simulation.EarlyModernNextThreshold(player),
		PathID:            player.EarlyModernPath,
		PathChangeCost:    simulation.EarlyModernPathChangeCost,
		PathChangeLaugh:   simulation.EarlyModernPathChangeLaugh,
		InstitutionsBuilt: len(player.EarlyModernInstitutions),
		Loans:             player.EarlyModernLoans,
		LoanCooldown:      player.EarlyModernLoanCooldown,
		LoanAmount:        simulation.EarlyModernLoanBase,
		LoanCdDays:        simulation.EarlyModernLoanCooldownDays,
		LoanLoyalty:       "горожане −3, крестьяне −2",
		ExpeditionDays:    simulation.EarlyModernExpeditionDays,
		ExpeditionsDone:   player.EarlyModernExpeditionsDone,
		ExpeditionsFailed: player.EarlyModernExpeditionsFailed,
		Heresy:            round1(player.Heresy),
		HeresyStanceID:    player.HeresyStance,
		HeresyChangeCost:  simulation.EarlyModernHeresyCost,
		HeresyChangeLaugh: simulation.EarlyModernHeresyLaugh,
		Treasury:          player.Treasury,
		Stages:            []EarlyModernStageView{},
		Paths:             []EarlyModernPathView{},
		Institutions:      []EarlyModernInstitutionView{},
		HeresyStances:     []HeresyStanceView{},
	}
	if player.EarlyModernPath == "absolutism" {
		view.LoanAmount += simulation.EarlyModernLoanAbsolutism
	}
	if hasEarlyModernTechView(player, "cartography") {
		view.ExpeditionDays -= 2
	}
	view.HeresyUnrest = player.Heresy >= simulation.EarlyModernHeresyUnrestAt && player.HeresyStance != "tolerate" && player.HeresyStance != "lead"
	view.ExpeditionSuccess = simulation.EarlyModernExpeditionSuccess(e, player)
	if view.InEarlyModern && view.Stage < 3 {
		view.NextStageTitle = simulation.EarlyModernStageTitle(view.Stage + 1)
		view.IndustrialBlocked = true
		view.IndustrialReason = fmt.Sprintf("Индустриальная эра откроется на стадии «%s»: очки Раннего Нового времени %d/%d", simulation.EarlyModernStageTitle(3), view.Progress, simulation.EarlyModernStageThreshold(3))
	}
	for _, tech := range simulation.Technologies() {
		if tech.ID == "steam_engine" {
			view.IndustrialCost = tech.Cost
			break
		}
	}
	view.HasIndustrial = containsStr(player.Techs, "steam_engine")
	for i := 0; i < simulation.EarlyModernStagesCount; i++ {
		view.Stages = append(view.Stages, EarlyModernStageView{
			Index: i, Title: simulation.EarlyModernStageTitle(i), Threshold: simulation.EarlyModernStageThreshold(i),
			Reached: player.EarlyModernStage >= i || player.Era > simulation.EraEarlyModern,
			Current: player.EarlyModernStage == i && player.Era == simulation.EraEarlyModern,
		})
	}
	if path, ok := simulation.LookupEarlyModernPath(player.EarlyModernPath); ok {
		view.PathTitle = path.Title
		view.PathDesc = path.Description
		view.PathMotto = path.Motto
	}
	for _, p := range simulation.EarlyModernPaths() {
		pv := EarlyModernPathView{
			ID: p.ID, Title: p.Title, Description: p.Description, Motto: p.Motto,
			Mods: simulation.DescribeModifiers(p.Mods), LoanBonus: p.LoanBonus,
			ExpeditionBonus: p.ExpeditionBonus, LaughPerTick: p.LaughPerTick,
			Selected:     player.EarlyModernPath == p.ID,
			CostTreasury: simulation.EarlyModernPathChangeCost, CostLaugh: simulation.EarlyModernPathChangeLaugh,
		}
		if err := e.CanChooseEarlyModernPath(player, p.ID); err == nil {
			pv.CanChoose = true
		} else {
			pv.Reason = err.Error()
		}
		view.Paths = append(view.Paths, pv)
	}
	for _, def := range simulation.EarlyModernInstitutions() {
		treasury, goods := simulation.EarlyModernInstitutionCost(player, def)
		iv := EarlyModernInstitutionView{
			ID: def.ID, Title: def.Title, Description: def.Description, Motto: def.Motto,
			CostText: bronzeGoodsCostText(treasury, goods),
			Mods:     simulation.DescribeModifiers(def.Mods),
			Laugh:    def.Laugh, Legitimacy: def.Legitimacy, Prestige: def.Prestige,
			Built: containsStr(player.EarlyModernInstitutions, def.ID),
		}
		if err := e.CanCommissionInstitution(player, def.ID); err == nil {
			iv.CanCommission = true
		} else {
			iv.Reason = err.Error()
		}
		view.Institutions = append(view.Institutions, iv)
	}
	if err := e.CanTakeRoyalLoan(player); err == nil {
		view.CanLoan = true
	} else {
		view.LoanReason = err.Error()
	}
	view.ExpeditionCostText = bronzeGoodsCostText(simulation.EarlyModernExpeditionCost, map[string]float64{"tools": 15, "wood": 10})
	if err := e.CanStartEarlyModernExpedition(player); err == nil {
		view.CanExpedition = true
	} else {
		view.ExpeditionReason = err.Error()
	}
	if player.EarlyModernExpedition != nil {
		view.ActiveExpedition = &EarlyModernExpeditionView{
			DaysLeft: player.EarlyModernExpedition.DaysLeft, Success: player.EarlyModernExpedition.Success,
		}
	}
	if s, ok := simulation.LookupHeresyStance(player.HeresyStance); ok {
		view.HeresyStanceTitle = s.Title
	}
	for _, s := range simulation.HeresyStances() {
		sv := HeresyStanceView{
			ID: s.ID, Title: s.Title, Description: s.Description, Motto: s.Motto,
			Mods: simulation.DescribeModifiers(s.Mods), LaughPerTick: s.LaughPerTick,
			Selected:     player.HeresyStance == s.ID,
			CostTreasury: simulation.EarlyModernHeresyCost, CostLaugh: simulation.EarlyModernHeresyLaugh,
		}
		if err := e.CanChooseHeresyStance(player, s.ID); err == nil {
			sv.CanChoose = true
		} else {
			sv.Reason = err.Error()
		}
		view.HeresyStances = append(view.HeresyStances, sv)
	}
	return view
}

func hasEarlyModernTechView(c *simulation.Country, techID string) bool {
	return c != nil && containsStr(c.Techs, techID)
}

// GetEarlyModernAge возвращает данные окна «Порох и типографии».
func (a *App) GetEarlyModernAge() EarlyModernAgeView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return EarlyModernAgeView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return EarlyModernAgeView{}
	}
	return a.earlyModernAgeViewLocked(player)
}

// EarlyModernAction выполняет действие из окна «Порох и типографии».
func (a *App) EarlyModernAction(kind, target, choice string) CommandResult {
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
		err = e.ChooseEarlyModernPath(pid, choice)
		okMsg = "Путь развития избран"
	case "commission_institution":
		err = e.CommissionInstitution(pid, choice)
		okMsg = "Институт учреждён"
	case "take_loan":
		err = e.TakeRoyalLoan(pid)
		okMsg = "Королевский заём получен"
	case "start_expedition":
		err = e.StartEarlyModernExpedition(pid)
		okMsg = "Колониальная экспедиция отправилась в путь"
	case "choose_heresy":
		err = e.ChooseHeresyStance(pid, choice)
		okMsg = "Стойкость к ереси избрана"
	case "advance_stage":
		err = e.AdvanceEarlyModernStage(pid)
		okMsg = "Стадия Раннего Нового времени выросла"
	default:
		err = fmt.Errorf("неизвестное действие Раннего Нового времени: %s", kind)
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
