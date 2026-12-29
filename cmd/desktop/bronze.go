package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Бронза и клинопись» (0.15): представления Бронзового века ----------

type BronzeSummaryView struct {
	Ready            bool   `json:"ready,omitempty"`
	InBronzeAge      bool   `json:"inBronzeAge,omitempty"`
	Stage            int    `json:"stage"`
	StageTitle       string `json:"stageTitle,omitempty"`
	Progress         int    `json:"progress"`
	NextThreshold    int    `json:"nextThreshold,omitempty"`
	NextStageTitle   string `json:"nextStageTitle,omitempty"`
	AntiquityBlocked bool   `json:"antiquityBlocked,omitempty"`
	AntiquityReason  string `json:"antiquityReason,omitempty"`
	ScribeName       string `json:"scribeName,omitempty"`
	ScribeTrait      string `json:"scribeTrait,omitempty"`
	Tablets          int    `json:"tablets"`
	TabletsTotal     int    `json:"tabletsTotal"`
	Chariots         int    `json:"chariots"`
	ChariotCap       int    `json:"chariotCap"`
	CaravanTitle     string `json:"caravanTitle,omitempty"`
	CaravanDays      int    `json:"caravanDays,omitempty"`
	CaravanSuccess   int    `json:"caravanSuccess,omitempty"`
	CaravansDone     int    `json:"caravansDone"`
}

type BronzeStageView struct {
	Index     int    `json:"index"`
	Title     string `json:"title"`
	Threshold int    `json:"threshold"`
	Reached   bool   `json:"reached"`
	Current   bool   `json:"current"`
}

type BronzeScribeView struct {
	Name       string `json:"name"`
	Trait      string `json:"trait"`
	TraitTitle string `json:"traitTitle"`
	TraitDesc  string `json:"traitDesc"`
}

type BronzeTabletView struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Motto       string  `json:"motto"`
	CostText    string  `json:"costText"`
	Mods        string  `json:"mods"`
	Laugh       float64 `json:"laugh"`
	Legitimacy  int     `json:"legitimacy,omitempty"`
	Prestige    int     `json:"prestige,omitempty"`
	Inscribed   bool    `json:"inscribed"`
	CanInscribe bool    `json:"canInscribe"`
	Reason      string  `json:"reason,omitempty"`
}

type BronzeActiveCaravanView struct {
	TargetID   string  `json:"targetId"`
	TargetName string  `json:"targetName"`
	DaysLeft   int     `json:"daysLeft"`
	Success    int     `json:"success"`
	Profit     float64 `json:"profit"`
}

type BronzeCaravanTargetView struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Relation int     `json:"relation"`
	Trade    bool    `json:"trade"`
	GDP      float64 `json:"gdp"`
	Success  int     `json:"success"`
	Profit   float64 `json:"profit"`
	CanSend  bool    `json:"canSend"`
	Reason   string  `json:"reason,omitempty"`
}

type BronzeAgeView struct {
	InBronzeAge    bool              `json:"inBronzeAge"`
	Era            string            `json:"era"`
	Stage          int               `json:"stage"`
	StageTitle     string            `json:"stageTitle"`
	Progress       int               `json:"progress"`
	NextThreshold  int               `json:"nextThreshold"`
	NextStageTitle string            `json:"nextStageTitle,omitempty"`
	Stages         []BronzeStageView `json:"stages"`

	AntiquityBlocked bool    `json:"antiquityBlocked"`
	AntiquityReason  string  `json:"antiquityReason,omitempty"`
	AntiquityCost    float64 `json:"antiquityCost"`
	HasAntiquity     bool    `json:"hasAntiquity"`

	Scribe           *BronzeScribeView  `json:"scribe,omitempty"`
	Tablets          []BronzeTabletView `json:"tablets"`
	TabletsInscribed int                `json:"tabletsInscribed"`

	Chariots           int    `json:"chariots"`
	ChariotCap         int    `json:"chariotCap"`
	ChariotCostText    string `json:"chariotCostText"`
	CanBuildChariot    bool   `json:"canBuildChariot"`
	BuildChariotReason string `json:"buildChariotReason,omitempty"`
	ChariotCooldown    int    `json:"chariotCooldown"`
	CanParade          bool   `json:"canParade"`
	ParadeReason       string `json:"paradeReason,omitempty"`
	ParadeCostText     string `json:"paradeCostText"`
	Parades            int    `json:"parades"`

	ActiveCaravan   *BronzeActiveCaravanView  `json:"activeCaravan,omitempty"`
	CaravanDays     int                       `json:"caravanDays"`
	CaravanCostText string                    `json:"caravanCostText"`
	Targets         []BronzeCaravanTargetView `json:"targets"`
	CaravansDone    int                       `json:"caravansDone"`
	CaravansFailed  int                       `json:"caravansFailed"`

	Treasury float64 `json:"treasury"`
}

func bronzeGoodsCostText(treasury float64, goods map[string]float64) string {
	parts := make([]string, 0, len(goods)+1)
	if treasury > 0 {
		parts = append(parts, fmt.Sprintf("%.0f казны", treasury))
	}
	keys := make([]string, 0, len(goods))
	for k := range goods {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %g", simulation.ResourceTitle(k), goods[k]))
	}
	return strings.Join(parts, " · ")
}

func (a *App) bronzeSummaryLocked(player *simulation.Country) BronzeSummaryView {
	if player == nil || !player.BronzeReady {
		return BronzeSummaryView{}
	}
	e := a.game.Engine
	sum := BronzeSummaryView{
		Ready:        true,
		InBronzeAge:  player.Era == simulation.EraBronze,
		Stage:        player.BronzeStage,
		StageTitle:   simulation.BronzeStageTitle(player.BronzeStage),
		Progress:     e.BronzeProgress(player),
		Tablets:      len(player.BronzeTablets),
		TabletsTotal: len(simulation.BronzeTablets()),
		Chariots:     player.BronzeChariots,
		ChariotCap:   simulation.MaxBronzeChariots(player),
		CaravansDone: player.BronzeCaravansDone,
	}
	if player.Era == simulation.EraBronze && player.BronzeStage < 3 {
		sum.NextThreshold = simulation.BronzeNextThreshold(player)
		sum.NextStageTitle = simulation.BronzeStageTitle(player.BronzeStage + 1)
		sum.AntiquityBlocked = true
		sum.AntiquityReason = fmt.Sprintf("Античность откроется на стадии «%s»: очки бронзы %d/%d", simulation.BronzeStageTitle(3), sum.Progress, simulation.BronzeStageThreshold(3))
	}
	if player.BronzeScribe != nil {
		sum.ScribeName = player.BronzeScribe.Name
		sum.ScribeTrait = simulation.BronzeScribeTraitTitle(player.BronzeScribe.Trait)
	}
	if player.BronzeCaravan != nil {
		sum.CaravanTitle = player.BronzeCaravan.TargetName
		sum.CaravanDays = player.BronzeCaravan.DaysLeft
		sum.CaravanSuccess = player.BronzeCaravan.Success
	}
	return sum
}

func (a *App) bronzeAgeViewLocked(player *simulation.Country) BronzeAgeView {
	e := a.game.Engine
	e.EnsureBronzeAge(player)
	view := BronzeAgeView{
		InBronzeAge:      player.Era == simulation.EraBronze,
		Era:              player.Era.String(),
		Stage:            player.BronzeStage,
		StageTitle:       simulation.BronzeStageTitle(player.BronzeStage),
		Progress:         e.BronzeProgress(player),
		NextThreshold:    simulation.BronzeNextThreshold(player),
		TabletsInscribed: len(player.BronzeTablets),
		Chariots:         player.BronzeChariots,
		ChariotCap:       simulation.MaxBronzeChariots(player),
		ChariotCooldown:  player.BronzeChariotCooldown,
		Parades:          player.BronzeParades,
		CaravanDays:      simulation.BronzeCaravanBaseDays,
		CaravansDone:     player.BronzeCaravansDone,
		CaravansFailed:   player.BronzeCaravansFailed,
		Treasury:         player.Treasury,
		Stages:           []BronzeStageView{},
		Tablets:          []BronzeTabletView{},
		Targets:          []BronzeCaravanTargetView{},
	}
	if hasBronzeTechView(player, "star_calendar") {
		view.CaravanDays -= 2
	}
	if view.InBronzeAge && view.Stage < 3 {
		view.NextStageTitle = simulation.BronzeStageTitle(view.Stage + 1)
		view.AntiquityBlocked = true
		view.AntiquityReason = fmt.Sprintf("Античность откроется на стадии «%s»: очки бронзы %d/%d", simulation.BronzeStageTitle(3), view.Progress, simulation.BronzeStageThreshold(3))
	}
	for _, tech := range simulation.Technologies() {
		if tech.ID == "ancient_civilization" {
			view.AntiquityCost = tech.Cost
			break
		}
	}
	view.HasAntiquity = containsStr(player.Techs, "ancient_civilization")
	for i := 0; i < simulation.BronzeStagesCount; i++ {
		view.Stages = append(view.Stages, BronzeStageView{
			Index: i, Title: simulation.BronzeStageTitle(i), Threshold: simulation.BronzeStageThreshold(i),
			Reached: player.BronzeStage >= i || player.Era > simulation.EraBronze,
			Current: player.BronzeStage == i && player.Era == simulation.EraBronze,
		})
	}
	if player.BronzeScribe != nil {
		view.Scribe = &BronzeScribeView{
			Name: player.BronzeScribe.Name, Trait: player.BronzeScribe.Trait,
			TraitTitle: simulation.BronzeScribeTraitTitle(player.BronzeScribe.Trait),
			TraitDesc:  simulation.BronzeScribeTraitDesc(player.BronzeScribe.Trait),
		}
	}
	for _, def := range simulation.BronzeTablets() {
		treasury, goods := simulation.BronzeTabletCost(player, def)
		tv := BronzeTabletView{
			ID: def.ID, Title: def.Title, Description: def.Description, Motto: def.Motto,
			CostText: bronzeGoodsCostText(treasury, goods),
			Mods:     simulation.DescribeModifiers(def.Mods),
			Laugh:    def.Laugh, Legitimacy: def.Legitimacy, Prestige: def.Prestige,
			Inscribed: containsStr(player.BronzeTablets, def.ID),
		}
		if err := e.CanInscribeTablet(player, def.ID); err == nil {
			tv.CanInscribe = true
		} else {
			tv.Reason = err.Error()
		}
		view.Tablets = append(view.Tablets, tv)
	}
	view.ChariotCostText = bronzeGoodsCostText(simulation.BronzeChariotCostTreasury, map[string]float64{"wood": 15, "tools": 5, "wool": 5})
	if err := e.CanBuildChariot(player); err == nil {
		view.CanBuildChariot = true
	} else {
		view.BuildChariotReason = err.Error()
	}
	view.ParadeCostText = bronzeGoodsCostText(simulation.BronzeParadeCostTreasury, map[string]float64{"wheat": 10})
	if err := e.CanChariotParade(player); err == nil {
		view.CanParade = true
	} else {
		view.ParadeReason = err.Error()
	}
	view.CaravanCostText = bronzeGoodsCostText(simulation.BronzeCaravanCostTreasury, map[string]float64{"wheat": 10, "wood": 5})
	if player.BronzeCaravan != nil {
		view.ActiveCaravan = &BronzeActiveCaravanView{
			TargetID: player.BronzeCaravan.TargetID, TargetName: player.BronzeCaravan.TargetName,
			DaysLeft: player.BronzeCaravan.DaysLeft, Success: player.BronzeCaravan.Success, Profit: player.BronzeCaravan.Profit,
		}
	}
	// Цели для караванов: до 12 стран, отсортированных по выгоде и отношению.
	for _, id := range e.CountryIDs() {
		if id == player.ID {
			continue
		}
		other := e.Countries[id]
		if other == nil || e.IsAtWar(player.ID, id) {
			continue
		}
		tv := BronzeCaravanTargetView{
			ID: other.ID, Name: other.Name, Relation: e.RelationBetween(player.ID, id),
			Trade:   e.IsTradePartner(player.ID, id),
			GDP:     other.GDP,
			Success: simulation.BronzeCaravanSuccess(e, player, other),
			Profit:  simulation.BronzeCaravanProfit(e, player, other),
		}
		if err := e.CanSendBronzeCaravan(player, other); err == nil {
			tv.CanSend = true
		} else {
			tv.Reason = err.Error()
		}
		view.Targets = append(view.Targets, tv)
	}
	sort.SliceStable(view.Targets, func(i, j int) bool {
		si := view.Targets[i].Relation + view.Targets[i].Success
		sj := view.Targets[j].Relation + view.Targets[j].Success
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

func hasBronzeTechView(c *simulation.Country, techID string) bool {
	return c != nil && containsStr(c.Techs, techID)
}

// GetBronzeAge возвращает данные окна «Бронза и клинопись».
func (a *App) GetBronzeAge() BronzeAgeView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return BronzeAgeView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return BronzeAgeView{}
	}
	return a.bronzeAgeViewLocked(player)
}

// BronzeAction выполняет действие из окна «Бронза и клинопись».
func (a *App) BronzeAction(kind, target, choice string) CommandResult {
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
	case "inscribe_tablet":
		err = e.InscribeTablet(pid, choice)
		okMsg = "Клинописная табличка вписана"
	case "build_chariot":
		err = e.BuildChariot(pid)
		okMsg = "Колесница построена"
	case "chariot_parade":
		err = e.ChariotParade(pid)
		okMsg = "Смотр колесниц прошёл с блеском"
	case "send_caravan":
		err = e.StartBronzeCaravan(pid, target)
		okMsg = "Караван отправился в путь"
	case "advance_stage":
		err = e.AdvanceBronzeStage(pid)
		okMsg = "Стадия Бронзового века выросла"
	default:
		err = fmt.Errorf("неизвестное действие Бронзового века: %s", kind)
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
