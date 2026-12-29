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

// showLawsDialog открывает окно «Законы» с вкладками «Действующие» и
// «Реформы» (доступные законы с фильтром по группе).
func (gui *GUIApp) showLawsDialog() {
	if gui.selectedCountry == "" {
		return
	}
	status := "Законы дают постоянные бонусы и меняют лояльность сословий. В одной группе может действовать только один закон."
	statusText := newText("", 12, colAccent, false)
	group := "Все группы"
	var tabs *tabView
	var rebuild func()
	rebuild = func() {
		statusText.Text = truncateText(status, 118)
		statusText.Refresh()
		if tabs != nil {
			tabs.Rebuild()
		}
	}

	groupOptions := []string{"Все группы", "Торговля", "Наука и образование", "Армия", "Вера", "Социальная политика", "Экономика", "Государство"}
	groupSelect := widget.NewSelect(groupOptions, func(value string) {
		group = value
		if rebuild != nil {
			rebuild()
		}
	})
	groupSelect.Selected = group
	controls := container.NewHBox(
		newText("Группа законов:", 12, colMuted, false),
		container.NewGridWrap(fyne.NewSize(230, 36), groupSelect),
	)

	tabs = newTabView([]tabSpec{
		{Title: "Действующие", Build: func() []fyne.CanvasObject { return gui.lawActiveRows(&status, rebuild) }},
		{Title: "Реформы", Build: func() []fyne.CanvasObject { return gui.lawAvailableRows(&status, rebuild, group) }},
	})
	top := container.NewVBox(container.NewPadded(statusText), controls)
	content := container.NewBorder(top, nil, nil, nil, tabs.Canvas())
	dlg := dialog.NewCustom("Законы", "Закрыть", content, gui.window)
	dlg.Resize(fyne.NewSize(920, 720))
	rebuild()
	dlg.Show()
}

func (gui *GUIApp) lawHeaderRows(treasury float64, era simulation.Era, enactingID string, daysLeft, cooldown int) []fyne.CanvasObject {
	rows := []fyne.CanvasObject{
		newText("ЗАКОНЫ И РЕФОРМЫ", 11, colPrimary, true),
		newText(fmt.Sprintf("Казна: %s · Эпоха: %s", formatNumber(int(treasury)), era.String()), 13, colText, true),
	}
	if enactingID != "" {
		if law, ok := simulation.LookupLaw(enactingID); ok {
			rows = append(rows, newText(fmt.Sprintf("Принимается: «%s» — осталось %d дн.", law.Name, daysLeft), 14, colAccent, true))
		}
	}
	if cooldown > 0 {
		rows = append(rows, newText(fmt.Sprintf("Следующая реформа будет доступна через %d дн.", cooldown), 12, colMuted, false))
	}
	rows = append(rows, gap(6))
	return rows
}

func (gui *GUIApp) lawActiveRows(status *string, rebuild func()) []fyne.CanvasObject {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return nil
	}
	treasury := country.Treasury
	era := country.Era
	enactingID := country.EnactingLaw
	daysLeft := country.LawDaysLeft
	cooldown := country.LawCooldown
	active := append([]string(nil), country.Laws...)
	gui.mu.RUnlock()

	rows := gui.lawHeaderRows(treasury, era, enactingID, daysLeft, cooldown)
	rows = append(rows, newText("ДЕЙСТВУЮЩИЕ ЗАКОНЫ", 11, colPrimary, true))
	if len(active) == 0 {
		rows = append(rows, newText("Пока ни одного закона не принято — откройте вкладку «Реформы».", 12, colMuted, false))
	}
	for _, id := range active {
		law, ok := simulation.LookupLaw(id)
		if !ok {
			continue
		}
		l := law
		canRepeal := enactingID == "" && treasury+1e-9 >= simulation.LawRepealCost
		btn := widget.NewButton(fmt.Sprintf("Отменить (%d)", int(simulation.LawRepealCost)), func() {
			gui.mu.Lock()
			err := gui.game.Engine.RepealLaw(gui.selectedCountry, l.ID)
			gui.mu.Unlock()
			if err != nil {
				*status = "! " + err.Error()
			} else {
				*status = "✓ Закон отменён: " + l.Name
			}
			gui.refreshDynamic()
			if rebuild != nil {
				rebuild()
			}
		})
		if canRepeal {
			btn.Importance = widget.MediumImportance
		} else {
			btn.Disable()
		}
		rows = append(rows, lawCard(l, "Действует", btn, true), gap(6))
	}
	return rows
}

func (gui *GUIApp) lawAvailableRows(status *string, rebuild func(), group string) []fyne.CanvasObject {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return nil
	}
	treasury := country.Treasury
	era := country.Era
	enactingID := country.EnactingLaw
	daysLeft := country.LawDaysLeft
	cooldown := country.LawCooldown
	active := append([]string(nil), country.Laws...)
	techs := append([]string(nil), country.Techs...)
	gui.mu.RUnlock()

	rows := gui.lawHeaderRows(treasury, era, enactingID, daysLeft, cooldown)
	rows = append(rows, newText("ДОСТУПНЫЕ РЕФОРМЫ"+(func() string {
		if group != "" && group != "Все группы" {
			return " · " + group
		}
		return ""
	}()), 11, colPrimary, true))
	activeByID := map[string]bool{}
	for _, id := range active {
		activeByID[id] = true
	}
	shown := 0
	for _, law := range simulation.Laws() {
		if group != "" && group != "Все группы" && lawGroupTitle(law.Group) != group {
			continue
		}
		if activeByID[law.ID] {
			continue
		}
		shown++
		l := law
		reason := ""
		switch {
		case enactingID != "":
			reason = "сначала завершите текущую реформу"
		case cooldown > 0:
			reason = fmt.Sprintf("перезарядка %d дн.", cooldown)
		case !simulation.LawAvailable(l, era):
			if minEra, ok := simulation.ParseEra(l.MinEra); ok {
				reason = "эпоха: " + minEra.String()
			} else {
				reason = "недоступно в эту эпоху"
			}
		case l.RequiresTech != "" && !hasString(techs, l.RequiresTech):
			name := l.RequiresTech
			if tech, ok := simulation.LookupTech(l.RequiresTech); ok {
				name = tech.Name
			}
			reason = "нужна технология «" + name + "»"
		case treasury+1e-9 < l.Cost:
			reason = fmt.Sprintf("нужно %d казны", int(l.Cost+0.5))
		default:
			for _, activeID := range active {
				if other, ok := simulation.LookupLaw(activeID); ok && other.Group == l.Group && other.ID != l.ID {
					reason = "сначала отмените «" + other.Name + "»"
					break
				}
			}
		}
		btnLabel := fmt.Sprintf("Принять (%d)", int(l.Cost+0.5))
		btn := widget.NewButton(btnLabel, func() {
			gui.mu.Lock()
			err := gui.game.Engine.EnactLaw(gui.selectedCountry, l.ID)
			gui.mu.Unlock()
			if err != nil {
				*status = "! " + err.Error()
			} else {
				*status = fmt.Sprintf("✓ Начата реформа «%s» (%d дн.)", l.Name, l.Days)
			}
			gui.refreshDynamic()
			if rebuild != nil {
				rebuild()
			}
		})
		if reason == "" {
			btn.Importance = widget.HighImportance
		} else {
			btn.Disable()
		}
		extra := fmt.Sprintf("%d дн.", l.Days)
		if reason != "" {
			extra += " · " + reason
		}
		rows = append(rows, lawCard(l, extra, btn, true), gap(6))
	}
	if shown == 0 {
		rows = append(rows, newText("В этой группе нет доступных реформ.", 12, colMuted, false))
	}
	return rows
}

func lawCard(law gamedata.Law, extra string, btn *widget.Button, showDesc bool) fyne.CanvasObject {
	lines := []fyne.CanvasObject{
		newText(law.Name, 15, colText, true),
		newText(truncateText(strings.TrimSpace(fmt.Sprintf("Группа: %s · %s", lawGroupTitle(law.Group), extra)), 100), 11, colMuted, false),
	}
	if showDesc {
		lines = append(lines, newText(truncateText(law.Description, 110), 12, colText, false))
	}
	effects := simulation.DescribeLawEffects(law)
	if effects != "" {
		lines = append(lines, newText(truncateText(effects, 110), 11, colPrimary, false))
	}
	row := container.NewBorder(nil, nil, nil,
		container.NewCenter(container.NewGridWrap(fyne.NewSize(150, 34), btn)),
		container.NewVBox(lines...),
	)
	return newStyledPanel(row, colBackground, colBorder, 10)
}

// lawGroupTitle — русское название группы законов.
func lawGroupTitle(group string) string {
	switch group {
	case "trade":
		return "Торговля"
	case "science":
		return "Наука и образование"
	case "army":
		return "Армия"
	case "faith":
		return "Вера"
	case "social":
		return "Социальная политика"
	case "economy":
		return "Экономика"
	case "state":
		return "Государство"
	default:
		return group
	}
}
