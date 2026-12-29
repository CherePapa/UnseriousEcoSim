package main

import (
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// 0.37: «новичок, думающий обо всём и сразу» — простые действия в окнах эпох
// (те же кнопки, что у игрока) и разумная закупка недостающего для найма.

// newbieEraStep делает 1–2 простых действия текущей эпохи: таблички, колесницы,
// караваны, школы, шедевры, трибуны, твердыни, институты, предприятия и т.д.
// Возвращает человекочитаемые описания совершённых действий.
func newbieEraStep(app *App, pid string, day int) []string {
	app.mu.Lock()
	defer app.mu.Unlock()
	e := app.game.Engine
	c := e.Countries[pid]
	if e == nil || c == nil || e.World == nil {
		return nil
	}
	var acts []string
	limit := 2
	try := func(desc string, err error) bool {
		if err == nil && limit > 0 {
			acts = append(acts, desc)
			limit--
			return true
		}
		return false
	}
	target := ""
	for _, id := range e.CountryIDs() {
		if id != pid && !e.IsAtWar(pid, id) {
			target = id
			break
		}
	}
	targetCountry := e.Countries[target]

	switch c.Era {
	case simulation.EraBronze:
		if c.BronzeStage < 3 && limit > 0 {
			if err := e.AdvanceBronzeStage(pid); err == nil {
				acts = append(acts, "стадия Бронзы выросла: «"+simulation.BronzeStageTitle(c.BronzeStage)+"»")
				limit--
			}
		}
		if limit > 0 {
			for _, def := range simulation.BronzeTablets() {
				if e.CanInscribeTablet(c, def.ID) == nil {
					if try("клинописная табличка «"+def.Title+"»", e.InscribeTablet(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 && e.CanBuildChariot(c) == nil {
			try("колесница", e.BuildChariot(pid))
		}
		if limit > 0 && day%30 == 0 && e.CanChariotParade(c) == nil {
			try("смотр колесниц", e.ChariotParade(pid))
		}
		if limit > 0 && c.BronzeCaravan == nil && targetCountry != nil && e.CanSendBronzeCaravan(c, targetCountry) == nil {
			try("караван в «"+targetCountry.Name+"»", e.StartBronzeCaravan(pid, target))
		}
	case simulation.EraAntiquity:
		if c.AntiquityStage < 3 && limit > 0 {
			if err := e.AdvanceAntiquityStage(pid); err == nil {
				acts = append(acts, "стадия Античности выросла: «"+simulation.AntiquityStageTitle(c.AntiquityStage)+"»")
				limit--
			}
		}
		if limit > 0 {
			for _, def := range simulation.AntiquitySchools() {
				if e.CanChooseAntiquitySchool(c, def.ID) == nil {
					if try("философская школа «"+def.Title+"»", e.ChooseAntiquitySchool(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 {
			for _, def := range simulation.AntiquityMonuments() {
				if e.CanCommissionMonument(c, def.ID) == nil {
					if try("мраморный шедевр «"+def.Title+"»", e.CommissionMonument(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 && e.CanHoldTriumph(c) == nil {
			try("триумф", e.HoldTriumph(pid))
		}
		if limit > 0 && c.AntiquityEmbassy == nil && targetCountry != nil && e.CanSendAntiquityEmbassy(c, targetCountry) == nil {
			try("великое посольство в «"+targetCountry.Name+"»", e.StartAntiquityEmbassy(pid, target))
		}
	case simulation.EraMedieval:
		if c.MedievalStage < 3 && limit > 0 {
			if err := e.AdvanceMedievalStage(pid); err == nil {
				acts = append(acts, "стадия Средневековья выросла: «"+simulation.MedievalStageTitle(c.MedievalStage)+"»")
				limit--
			}
		}
		if c.MedievalPath == "" && limit > 0 {
			for _, def := range simulation.MedievalPaths() {
				if e.CanChooseMedievalPath(c, def.ID) == nil {
					if try("путь короны «"+def.Title+"»", e.ChooseMedievalPath(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 {
			for _, def := range simulation.MedievalKeeps() {
				if e.CanCommissionKeep(c, def.ID) == nil {
					if try("твердыня «"+def.Title+"»", e.CommissionKeep(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 && e.CanHoldTournament(c) == nil {
			try("королевский турнир", e.HoldTournament(pid))
		}
		if limit > 0 && c.MedievalFair == nil && targetCountry != nil && e.CanStartMedievalFair(c, targetCountry) == nil {
			try("великая ярмарка в «"+targetCountry.Name+"»", e.StartMedievalFair(pid, target))
		}
	case simulation.EraEarlyModern:
		if c.EarlyModernStage < 3 && limit > 0 {
			if err := e.AdvanceEarlyModernStage(pid); err == nil {
				acts = append(acts, "стадия Нового времени выросла: «"+simulation.EarlyModernStageTitle(c.EarlyModernStage)+"»")
				limit--
			}
		}
		if c.EarlyModernPath == "" && limit > 0 {
			for _, def := range simulation.EarlyModernPaths() {
				if e.CanChooseEarlyModernPath(c, def.ID) == nil {
					if try("путь развития «"+def.Title+"»", e.ChooseEarlyModernPath(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 {
			for _, def := range simulation.EarlyModernInstitutions() {
				if e.CanCommissionInstitution(c, def.ID) == nil {
					if try("институт «"+def.Title+"»", e.CommissionInstitution(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 && c.EarlyModernExpedition == nil && e.CanStartEarlyModernExpedition(c) == nil {
			try("колониальная экспедиция", e.StartEarlyModernExpedition(pid))
		}
		if limit > 0 && c.HeresyStance == "" {
			for _, def := range simulation.HeresyStances() {
				if e.CanChooseHeresyStance(c, def.ID) == nil {
					if try("отношение к ереси «"+def.Title+"»", e.ChooseHeresyStance(pid, def.ID)) {
						break
					}
				}
			}
		}
	case simulation.EraIndustrial:
		if c.IndustrialStage < 3 && limit > 0 {
			if err := e.AdvanceIndustrialStage(pid); err == nil {
				acts = append(acts, "стадия Индустрии выросла: «"+simulation.IndustrialStageTitle(c.IndustrialStage)+"»")
				limit--
			}
		}
		if c.IndustrialPath == "" && limit > 0 {
			for _, def := range simulation.IndustrialPaths() {
				if e.CanChooseIndustrialPath(c, def.ID) == nil {
					if try("путь развития «"+def.Title+"»", e.ChooseIndustrialPath(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 {
			for _, def := range simulation.IndustrialEnterprises() {
				if e.CanCommissionEnterprise(c, def.ID) == nil {
					if try("предприятие «"+def.Title+"»", e.CommissionEnterprise(pid, def.ID)) {
						break
					}
				}
			}
		}
		if limit > 0 && e.CanStartIndustrialRailway(c) == nil {
			try("железная дорога", e.StartIndustrialRailway(pid))
		}
		if limit > 0 && c.LaborStance == "" {
			for _, def := range simulation.IndustrialLaborStances() {
				if e.CanChooseIndustrialLaborStance(c, def.ID) == nil {
					if try("рабочая стойкость «"+def.Title+"»", e.ChooseIndustrialLaborStance(pid, def.ID)) {
						break
					}
				}
			}
		}
	}
	return acts
}

// newbieTryArmy пробует нанять полк; если не хватает тканей, инструментов или
// железа — покупает недостающее на Рынке (если хватает казны) и пробует снова.
// Возвращает: нанят ли полк, сколько ресурсов куплено и сообщения для дневника.
func newbieTryArmy(app *App) (raised bool, bought int, logs []string) {
	dip := app.GetDiplomacy()
	if dip.Army.CanRaise {
		if res := app.RaiseArmy(); res.OK {
			return true, 0, []string{fmt.Sprintf("нанял полк: %d чел. (казна %.0f, инструменты %.0f, железо %.0f, ткани %.0f). %s",
				dip.Army.Offer.Size, dip.Army.Offer.Treasury, dip.Army.Offer.Tools, dip.Army.Offer.Iron, dip.Army.Offer.Cloth, res.Message)}
		}
		return false, 0, nil
	}
	reason := dip.Army.Offer.Reason
	if reason == "" {
		return false, 0, nil
	}
	// Не хватает конкретного ресурса — покупаем на Рынке, если казна позволяет.
	type need struct {
		good string
		name string
		need float64
		have float64
	}
	st := app.GetState()
	needs := []need{
		{"cloth", "Ткани", dip.Army.Offer.Cloth, resourceQuantityView(app, app.playerID, "cloth")},
		{"tools", "Инструменты", dip.Army.Offer.Tools, resourceQuantityView(app, app.playerID, "tools")},
		{"iron", "Железо", dip.Army.Offer.Iron, resourceQuantityView(app, app.playerID, "iron")},
	}
	_ = st
	for _, n := range needs {
		miss := n.need - n.have
		if miss <= 0 || n.need <= 0 {
			continue
		}
		mv := app.GetMarket()
		var card *GoodCard
		for i := range mv.Goods {
			if mv.Goods[i].ID == n.good {
				card = &mv.Goods[i]
				break
			}
		}
		if card == nil || !card.CanBuy {
			continue
		}
		qty := math.Ceil(miss)
		cost := qty * card.Price
		if mv.Treasury < cost*1.15+20 {
			continue
		}
		if res := app.Buy(n.good, qty); res.OK {
			bought++
			logs = append(logs, fmt.Sprintf("открыл «Рынок» (4) и купил %s ×%.0f на %.0f казны (полк не мог наняться: %s)", n.name, qty, cost, reason))
		}
	}
	dip2 := app.GetDiplomacy()
	if dip2.Army.CanRaise {
		if res := app.RaiseArmy(); res.OK {
			logs = append(logs, fmt.Sprintf("вернулся в «Дипломатию → Войска» и нанял полк: %d чел. (казна %.0f, инструменты %.0f, железо %.0f, ткани %.0f). %s",
				dip2.Army.Offer.Size, dip2.Army.Offer.Treasury, dip2.Army.Offer.Tools, dip2.Army.Offer.Iron, dip2.Army.Offer.Cloth, res.Message))
			return true, bought, logs
		}
	}
	return false, bought, logs
}
