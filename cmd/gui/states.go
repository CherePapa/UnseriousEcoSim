package gui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/gamedata"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// estateView — снимок состояния сословия для отрисовки карточки.
type estateView struct {
	ID          string
	Name        string
	Description string
	Population  int
	Share       float64
	Loyalty     float64
	Wants       []simulation.EstateWantStatus
}

// showStatesDialog открывает окно «Сословия и власть» с вкладками:
// Власть, Сословия, Привилегии, Двор.
func (gui *GUIApp) showStatesDialog() {
	if gui.selectedCountry == "" {
		return
	}

	status := "Выдавайте привилегии и меняйте форму правления — сословия ответят лояльностью."
	statusText := newText("", 12, colAccent, false)
	var tabs *tabView
	var rebuild func()
	rebuild = func() {
		statusText.Text = truncateText(status, 118)
		statusText.Refresh()
		if tabs != nil {
			tabs.Rebuild()
		}
	}
	tabs = newTabView([]tabSpec{
		{Title: "Власть", Build: func() []fyne.CanvasObject { return gui.statePowerRows(&status, rebuild) }},
		{Title: "Сословия", Build: func() []fyne.CanvasObject { return gui.stateEstateRows() }},
		{Title: "Привилегии", Build: func() []fyne.CanvasObject { return gui.statePrivilegeRows(&status, rebuild) }},
		{Title: "Двор", Build: func() []fyne.CanvasObject { return gui.stateCourtRows() }},
	})
	content := container.NewBorder(container.NewPadded(statusText), nil, nil, nil, tabs.Canvas())
	dlg := dialog.NewCustom("Сословия и власть", "Закрыть", content, gui.window)
	dlg.Resize(fyne.NewSize(920, 720))
	rebuild()
	dlg.Show()
}

// statePowerRows — вкладка «Власть»: форма правления, правитель, смена власти.
func (gui *GUIApp) statePowerRows(status *string, rebuild func()) []fyne.CanvasObject {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return nil
	}
	treasury := country.Treasury
	govID := country.Government
	cooldown := country.GovernmentCooldown
	var ruler *simulation.Ruler
	if country.Ruler != nil {
		copied := *country.Ruler
		ruler = &copied
	}
	gui.mu.RUnlock()

	rows := make([]fyne.CanvasObject, 0, 20)
	rows = append(rows, newText("ФОРМА ПРАВЛЕНИЯ", 11, colPrimary, true))
	currentGov, hasGov := simulation.LookupGovernment(govID)
	if hasGov {
		rows = append(rows,
			newText(currentGov.Name, 22, colText, true),
			wrappedLabel(currentGov.Description),
			gap(6),
			detailBlock("ЧТО ДАЁТ ФОРМА ПРАВЛЕНИЯ", modifierEffectLines(currentGov.Modifiers)),
		)
		if len(currentGov.EstateBias) > 0 {
			var bias []string
			seen := map[string]bool{}
			for _, est := range simulation.Estates() {
				if value, ok := currentGov.EstateBias[est.ID]; ok && value != 0 {
					seen[est.ID] = true
					bias = append(bias, fmt.Sprintf("%s %+g", est.Name, value))
				}
			}
			for id, value := range currentGov.EstateBias {
				if !seen[id] && value != 0 {
					bias = append(bias, fmt.Sprintf("%s %+g", id, value))
				}
			}
			rows = append(rows, gap(6), detailBlock("НАСТРОЕНИЕ СОСЛОВИЙ", []string{strings.Join(bias, " · ")}))
		}
	} else {
		rows = append(rows, newText("Не установлена", 22, colText, true))
	}
	rows = append(rows, gap(8))
	if ruler != nil {
		rows = append(rows, newText("Правитель: "+simulation.RulerTitle(ruler), 14, colText, true))
		if quirk, ok := simulation.LookupQuirk(ruler.Quirk); ok && quirk.Description != "" {
			rows = append(rows, wrappedLabel(quirk.Description))
		}
		rows = append(rows, newText(fmt.Sprintf("Осталось править: %d дн.", ruler.TicksLeft), 12, colMuted, false))
	}
	rows = append(rows, gap(8))
	if cooldown > 0 {
		rows = append(rows, newText(fmt.Sprintf("Смена правления будет доступна через %d дн.", cooldown), 12, colAccent, false))
	} else {
		rows = append(rows, newText(fmt.Sprintf("Смена правления: %d казны · перезарядка %d дн.",
			int(simulation.GovernmentChangeCost), simulation.GovernmentChangeCooldown), 12, colMuted, false))
	}

	govButtons := make([]fyne.CanvasObject, 0, len(simulation.Governments()))
	for _, gov := range simulation.Governments() {
		if gov.ID == govID {
			continue
		}
		g := gov
		btn := widget.NewButton("→ "+g.Name, func() { gui.confirmGovernmentChange(g, status, rebuild) })
		if cooldown > 0 || treasury+1e-9 < simulation.GovernmentChangeCost {
			btn.Disable()
		} else {
			btn.Importance = widget.HighImportance
		}
		govButtons = append(govButtons, container.NewGridWrap(fyne.NewSize(200, 38), btn))
	}
	if len(govButtons) > 0 {
		rows = append(rows, gap(8), container.NewGridWithColumns(4, govButtons...))
	}
	return rows
}

// stateEstateRows — вкладка «Сословия»: лояльность и хотелки без привилегий.
func (gui *GUIApp) stateEstateRows() []fyne.CanvasObject {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return nil
	}
	views := make([]estateView, 0, len(simulation.Estates()))
	for _, est := range simulation.Estates() {
		view := estateView{
			ID:          est.ID,
			Name:        est.Name,
			Description: est.Description,
			Wants:       engine.EstateWants(country, est.ID),
		}
		if pop := simulation.EstatePopulation(country, est.ID); pop > 0 {
			view.Population = pop
		}
		for _, st := range country.Estates {
			if st.ID == est.ID {
				view.Share = st.Share
				view.Loyalty = st.Loyalty
				break
			}
		}
		views = append(views, view)
	}
	gui.mu.RUnlock()

	rows := make([]fyne.CanvasObject, 0, 32)
	rows = append(rows, newText("СОСЛОВИЯ · хотелки меняются с эпохами, законами и технологиями", 11, colPrimary, true), gap(6))
	for _, view := range views {
		rows = append(rows, estateCard(view), gap(8))
	}
	return rows
}

// statePrivilegeRows — вкладка «Привилегии»: выдача и отзыв по сословиям.
func (gui *GUIApp) statePrivilegeRows(status *string, rebuild func()) []fyne.CanvasObject {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return nil
	}
	privileges := append([]string(nil), country.Privileges...)
	govID := country.Government
	gui.mu.RUnlock()

	_ = engine
	rows := make([]fyne.CanvasObject, 0, 48)
	rows = append(rows, newText("ПРИВИЛЕГИИ · доступность зависит от формы правления", 11, colPrimary, true), gap(6))
	for _, est := range simulation.Estates() {
		hasAny := false
		var cards []fyne.CanvasObject
		for _, privilege := range simulation.Privileges() {
			if privilege.Estate != est.ID {
				continue
			}
			if !hasAny {
				hasAny = true
				rows = append(rows, newText(est.Name, 14, colAccent, true), gap(4))
			}
			p := privilege
			granted := hasString(privileges, p.ID)
			allowed := simulation.PrivilegeAllowed(p, govID)
			btnLabel := "Дать"
			enabled := allowed
			if granted {
				btnLabel = "Отозвать"
				enabled = true
			}
			btn := widget.NewButton(btnLabel, func() {
				gui.mu.Lock()
				var err error
				if granted {
					err = gui.game.Engine.RevokePrivilege(gui.selectedCountry, p.ID)
				} else {
					err = gui.game.Engine.GrantPrivilege(gui.selectedCountry, p.ID)
				}
				gui.mu.Unlock()
				if err != nil {
					*status = "! " + err.Error()
				} else if granted {
					*status = "✓ Отозвана привилегия: " + p.Name
				} else {
					*status = "✓ Выдана привилегия: " + p.Name
				}
				gui.refreshDynamic()
				if rebuild != nil {
					rebuild()
				}
			})
			if enabled {
				if granted {
					btn.Importance = widget.MediumImportance
				} else {
					btn.Importance = widget.HighImportance
				}
			} else {
				btn.Disable()
			}
			effects := modifierEffectLines(p.Modifiers)
			if len(effects) == 1 && effects[0] == "Нет постоянных бонусов" {
				effects = nil
			}
			if loy := loyaltyChangesText(p.Loyalty); loy != "" {
				effects = append(effects, "Лояльность: "+loy)
			}
			if !allowed && !granted {
				effects = append(effects, "Недоступно при этой форме правления")
			}
			left := container.NewVBox(
				newText(truncateText(p.Name, 40), 14, colText, true),
				wrappedLabel(p.Description),
			)
			if len(effects) > 0 {
				left.Add(detailBlock("ЭФФЕКТ", effects))
			}
			row := container.NewBorder(nil, nil, nil,
				container.NewCenter(container.NewGridWrap(fyne.NewSize(120, 34), btn)), left)
			cards = append(cards, newStyledPanel(row, colBackground, colBorder, 8), gap(5))
		}
		if hasAny {
			rows = append(rows, cards...)
			rows = append(rows, gap(8))
		}
	}
	return rows
}

// stateCourtRows — вкладка «Двор»: правитель, великие люди, веяния, дары, кризисы, идеи и законы.
func (gui *GUIApp) stateCourtRows() []fyne.CanvasObject {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return nil
	}
	var ruler *simulation.Ruler
	if country.Ruler != nil {
		copied := *country.Ruler
		ruler = &copied
	}
	memeLines := make([]string, 0)
	for _, meme := range engine.ActiveMemes(gui.selectedCountry) {
		if def, ok := simulation.LookupMeme(meme.ID); ok {
			memeLines = append(memeLines, fmt.Sprintf("«%s» — ещё %d дн. %s", def.Title, meme.Remaining, def.Description))
		}
	}
	giftLines := make([]string, 0)
	for _, giftID := range country.TribeGifts {
		if gift, ok := simulation.LookupTribeGift(giftID); ok {
			giftLines = append(giftLines, fmt.Sprintf("«%s» — %s", gift.Title, gift.Description))
		}
	}
	greatLines := make([]string, 0, len(country.GreatPeople))
	for _, gp := range country.GreatPeople {
		if gp == nil {
			continue
		}
		greatLines = append(greatLines, fmt.Sprintf("%s %s — %s (ещё %d дн.)", gp.Role, gp.Name, gp.Description, gp.TicksLeft))
	}
	crisisLines := make([]string, 0, len(country.Crises))
	for _, state := range country.Crises {
		line := fmt.Sprintf("«%s» — шаг %d", state.ID, state.Step+1)
		for _, def := range simulation.CrisesCatalog() {
			if def.ID == state.ID {
				line = fmt.Sprintf("«%s» — шаг %d из %d: %s", def.Title, state.Step+1, len(def.Steps), def.Description)
				break
			}
		}
		crisisLines = append(crisisLines, line)
	}
	ideaLines := make([]string, 0, len(country.Ideas))
	for _, id := range country.Ideas {
		if idea, ok := simulation.LookupIdea(id); ok {
			ideaLines = append(ideaLines, fmt.Sprintf("«%s» — %s", idea.Name, idea.Description))
		}
	}
	lawLines := make([]string, 0, len(country.Laws)+1)
	for _, id := range country.Laws {
		if law, ok := simulation.LookupLaw(id); ok {
			lawLines = append(lawLines, fmt.Sprintf("«%s» — %s", law.Name, simulation.DescribeLawEffects(law)))
		}
	}
	if country.EnactingLaw != "" {
		if law, ok := simulation.LookupLaw(country.EnactingLaw); ok {
			lawLines = append(lawLines, fmt.Sprintf("Принимается «%s» — осталось %d дн.", law.Name, country.LawDaysLeft))
		}
	}
	gui.mu.RUnlock()

	rows := make([]fyne.CanvasObject, 0, 32)
	if ruler != nil {
		rows = append(rows, newText("ПРАВИТЕЛЬ", 11, colPrimary, true),
			newText(simulation.RulerTitle(ruler), 17, colText, true))
		if quirk, ok := simulation.LookupQuirk(ruler.Quirk); ok {
			if quirk.Description != "" {
				rows = append(rows, wrappedLabel(quirk.Description))
			}
			effects := modifierEffectLines(quirk.Modifiers)
			if len(effects) == 1 && effects[0] == "Нет постоянных бонусов" {
				effects = []string{fmt.Sprintf("Смех: +%g в день", quirk.LaughPerTick)}
			} else if quirk.LaughPerTick > 0 {
				effects = append(effects, fmt.Sprintf("Смех: +%g в день", quirk.LaughPerTick))
			}
			rows = append(rows, gap(4), detailBlock("ПРИЧУДА ПРАВИТЕЛЯ", effects))
		}
		rows = append(rows, newText(fmt.Sprintf("Осталось править: %d дн.", ruler.TicksLeft), 12, colMuted, false), gap(10))
	}

	rows = append(rows, newText("ВЕЛИКИЕ ЛЮДИ", 11, colPrimary, true))
	if len(greatLines) == 0 {
		rows = append(rows, newText("Пока никого — великие люди появляются с бронзового века.", 12, colMuted, false))
	} else {
		for _, line := range greatLines {
			rows = append(rows, wrappedLabel("• "+line))
		}
	}
	rows = append(rows, gap(10))

	rows = append(rows, newText("ВЕЯНИЯ ВРЕМЕНИ", 11, colPrimary, true))
	if len(memeLines) == 0 {
		rows = append(rows, newText("Сейчас никаких веяний нет.", 12, colMuted, false))
	} else {
		for _, line := range memeLines {
			rows = append(rows, wrappedLabel("• "+line))
		}
	}
	rows = append(rows, gap(10))

	rows = append(rows, newText("ДАРЫ ПЛЕМЁН", 11, colPrimary, true))
	if len(giftLines) == 0 {
		rows = append(rows, newText("Пока ни одного дара — присоединяйте племена и торгуйте с ними.", 12, colMuted, false))
	} else {
		for _, line := range giftLines {
			rows = append(rows, wrappedLabel("• "+line))
		}
	}
	rows = append(rows, gap(10))

	if len(crisisLines) > 0 {
		rows = append(rows, newText("АКТИВНЫЕ КРИЗИСЫ", 11, colDanger, true))
		for _, line := range crisisLines {
			rows = append(rows, newText(truncateText(line, 115), 12, colAccent, false))
		}
		rows = append(rows, gap(10))
	}

	rows = append(rows, newText("НАЦИОНАЛЬНЫЕ ИДЕИ", 11, colPrimary, true))
	if len(ideaLines) == 0 {
		rows = append(rows, newText("Пока не выбрано — идея даётся при смене эпохи.", 12, colMuted, false))
	} else {
		for _, line := range ideaLines {
			rows = append(rows, wrappedLabel("• "+line))
		}
	}
	rows = append(rows, gap(10))

	rows = append(rows, newText("ЗАКОНЫ", 11, colPrimary, true))
	if len(lawLines) == 0 {
		rows = append(rows, newText("Пока ни одного закона — откройте окно «Законы» (клавиша 5).", 12, colMuted, false))
	} else {
		for _, line := range lawLines {
			rows = append(rows, wrappedLabel("• "+line))
		}
	}
	return rows
}

// confirmGovernmentChange спрашивает подтверждение и меняет форму правления.
func (gui *GUIApp) confirmGovernmentChange(gov gamedata.Government, status *string, rebuild func()) {
	confirm := dialog.NewConfirm(
		"Сменить форму правления?",
		fmt.Sprintf("Установить «%s»? Стоимость — %d казны, перезарядка %d дн. Недовольные сословия потеряют лояльность, а несовместимые привилегии будут отозваны.",
			gov.Name, int(simulation.GovernmentChangeCost), simulation.GovernmentChangeCooldown),
		func(ok bool) {
			if !ok {
				return
			}
			gui.mu.Lock()
			err := gui.game.Engine.ChangeGovernment(gui.selectedCountry, gov.ID)
			gui.mu.Unlock()
			if err != nil {
				*status = "! " + err.Error()
			} else {
				*status = "✓ Установлена форма правления: " + gov.Name
			}
			gui.refreshDynamic()
			if rebuild != nil {
				rebuild()
			}
		},
		gui.window,
	)
	confirm.SetConfirmText("Сменить")
	confirm.SetConfirmImportance(widget.HighImportance)
	confirm.Show()
}

// estateCard строит карточку сословия: лояльность, описание и хотелки.
func estateCard(view estateView) fyne.CanvasObject {
	loyaltyColor := colAccent
	switch {
	case view.Loyalty >= 65:
		loyaltyColor = colPrimary
	case view.Loyalty <= 35:
		loyaltyColor = colDanger
	}

	title := fmt.Sprintf("%s · %s чел. (%d%%)", view.Name, formatNumber(view.Population), int(view.Share*100+0.5))
	content := []fyne.CanvasObject{
		newText(title, 16, colText, true),
		newText(fmt.Sprintf("Лояльность: %d/100  %s", int(view.Loyalty+0.5), loyaltyBar(view.Loyalty)), 13, loyaltyColor, true),
		wrappedLabel(view.Description),
		gap(2),
	}
	var met, unmet int
	for _, want := range view.Wants {
		if want.Met {
			met++
			content = append(content, newText("✓ "+want.Description, 12, colPrimary, false))
		} else {
			unmet++
			content = append(content, newText("✗ "+want.Description, 12, colDanger, false))
		}
	}
	content = append(content, gap(2), newText(fmt.Sprintf("Хотелки: выполнено %d из %d · каждая даёт ±12 к целевой лояльности", met, met+unmet), 11, colMuted, false))
	return newStyledPanel(container.NewVBox(content...), colBackground, colBorder, 10)
}

// loyaltyBar рисует шкалу лояльности из 10 делений.
func loyaltyBar(loyalty float64) string {
	filled := int(loyalty/10 + 0.5)
	if filled < 0 {
		filled = 0
	}
	if filled > 10 {
		filled = 10
	}
	return strings.Repeat("●", filled) + strings.Repeat("○", 10-filled)
}

// loyaltyChangesText — «Дворянство +15, Крестьянство -8».
func loyaltyChangesText(shifts map[string]float64) string {
	if len(shifts) == 0 {
		return ""
	}
	var parts []string
	seen := map[string]bool{}
	for _, est := range simulation.Estates() {
		if value, ok := shifts[est.ID]; ok && value != 0 {
			seen[est.ID] = true
			parts = append(parts, fmt.Sprintf("%s %+g", est.Name, value))
		}
	}
	for id, value := range shifts {
		if !seen[id] && value != 0 {
			parts = append(parts, fmt.Sprintf("%s %+g", id, value))
		}
	}
	return strings.Join(parts, ", ")
}
