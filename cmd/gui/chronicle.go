package gui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// showChronicleDialog: прозвище и очки смеха сверху, ниже — вкладки
// «Вестник», «Цели», «Достижения», «Мировые вести» и «Летопись».
func (gui *GUIApp) showChronicleDialog() {
	if gui.selectedCountry == "" {
		return
	}

	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return
	}
	nickname := engine.Nickname(country)
	laugh := country.LaughPoints
	headlines := engine.Newspaper(country)
	entries := engine.ChronicleEntries()
	goals := engine.VictoryGoals(gui.selectedCountry)
	achievements := append([]string(nil), country.Achievements...)
	news := engine.WorldNewsEntries()
	gdpHistory := append([]float64(nil), country.GDPHistory...)
	popHistory := append([]int(nil), country.PopHistory...)
	gui.mu.RUnlock()

	catalog := simulation.AchievementsCatalog()
	unlockedSet := make(map[string]bool, len(achievements))
	for _, id := range achievements {
		unlockedSet[id] = true
	}

	tabs := newTabView([]tabSpec{
		{
			Title: "Вестник",
			Build: func() []fyne.CanvasObject {
				rows := make([]fyne.CanvasObject, 0, len(headlines)+8)
				rows = append(rows, newText("ВЕСТНИК ДЕРЖАВЫ", 11, colPrimary, true))
				if len(headlines) == 0 {
					rows = append(rows, newText("—", 12, colMuted, false))
				}
				for _, headline := range headlines {
					rows = append(rows, wrappedLabel("• "+headline))
				}
				rows = append(rows, gap(10), newText("ДИНАМИКА", 11, colPrimary, true))
				if len(gdpHistory) >= 2 {
					rows = append(rows, newText("Доход: "+sparklineFloat(gdpHistory), 14, colPrimary, false))
				} else {
					rows = append(rows, newText("Доход: график появится через 60 дней игры.", 12, colMuted, false))
				}
				if len(popHistory) >= 2 {
					rows = append(rows, newText("Население: "+sparklineInt(popHistory), 14, colPrimary, false))
				} else {
					rows = append(rows, newText("Население: график появится через 60 дней игры.", 12, colMuted, false))
				}
				return rows
			},
		},
		{
			Title: "Цели",
			Build: func() []fyne.CanvasObject {
				rows := make([]fyne.CanvasObject, 0, 10)
				rows = append(rows, newText("ЦЕЛИ ДЕРЖАВЫ", 11, colPrimary, true))
				for _, goal := range goals {
					mark := "○"
					color := colMuted
					if goal.Done {
						mark = "✓"
						color = colPrimary
					}
					line := fmt.Sprintf("%s %s: %s / %s %s", mark, goal.Title,
						formatGoalNumber(goal.Key, goal.Current), formatGoalNumber(goal.Key, goal.Target), goal.Unit)
					if goal.Note != "" {
						line += " · " + goal.Note
					}
					rows = append(rows, wrappedLabel(line))
					_ = color
				}
				rows = append(rows, gap(8), wrappedLabel("Победа присуждается по первой выполненной цели: смех, наука, дипломатия, военная гегемония или индустриальное лидерство."))
				return rows
			},
		},
		{
			Title: fmt.Sprintf("Достижения (%d/%d)", len(achievements), len(catalog)),
			Build: func() []fyne.CanvasObject {
				rows := make([]fyne.CanvasObject, 0, len(catalog)+2)
				rows = append(rows, newText(fmt.Sprintf("ДОСТИЖЕНИЯ (%d / %d)", len(achievements), len(catalog)), 11, colPrimary, true))
				for _, def := range catalog {
					if unlockedSet[def.ID] {
						rows = append(rows, newText("✓ "+def.Title+" — "+truncateText(def.Description, 80)+fmt.Sprintf(" (+%g смеха)", def.Laugh), 12, colAccent, false))
					} else {
						rows = append(rows, newText("○ "+def.Title+" — "+truncateText(def.Description, 80), 12, colMuted, false))
					}
				}
				return rows
			},
		},
		{
			Title: "Мировые вести",
			Build: func() []fyne.CanvasObject {
				rows := make([]fyne.CanvasObject, 0, len(news)+2)
				rows = append(rows, newText("МИРОВЫЕ ВЕСТИ", 11, colPrimary, true))
				if len(news) == 0 {
					rows = append(rows, newText("В мире пока тихо.", 12, colMuted, false))
					return rows
				}
				for i := len(news) - 1; i >= 0; i-- {
					item := news[i]
					rows = append(rows, wrappedLabel(fmt.Sprintf("%s · %s", formatDate(item.Time), item.Text)))
				}
				return rows
			},
		},
		{
			Title: "Летопись",
			Build: func() []fyne.CanvasObject {
				rows := make([]fyne.CanvasObject, 0, 84)
				rows = append(rows, newText("ЛЕТОПИСЬ", 11, colPrimary, true))
				if len(entries) == 0 {
					rows = append(rows, newText("Летопись пока пуста.", 12, colMuted, false))
					return rows
				}
				start := 0
				if len(entries) > 120 {
					start = len(entries) - 120
				}
				for i := len(entries) - 1; i >= start; i-- {
					entry := entries[i]
					rows = append(rows, wrappedLabel(fmt.Sprintf("%s · %s", formatDate(entry.Time), entry.Text)))
				}
				return rows
			},
		},
	})

	top := container.NewVBox(
		newText(nickname, 24, colAccent, true),
		newText(fmt.Sprintf("Очки смеха: %d / %d", int(laugh), int(simulation.LaughVictoryThreshold)), 13, colText, true),
	)
	content := container.NewBorder(container.NewPadded(top), nil, nil, nil, tabs.Canvas())
	dlg := dialog.NewCustom("Хроника", "Закрыть", content, gui.window)
	dlg.Resize(fyne.NewSize(880, 700))
	dlg.Show()
}

func formatGoalNumber(key string, value float64) string {
	if key == simulation.VictoryIndustrial {
		return formatNumber(int(value))
	}
	if value == float64(int64(value)) {
		return formatNumber(int(value))
	}
	return fmt.Sprintf("%.1f", value)
}

// sparklineFloat рисует мини-график из блоков Unicode.
func sparklineFloat(values []float64) string {
	if len(values) == 0 {
		return ""
	}
	minV, maxV := values[0], values[0]
	for _, v := range values {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	blocks := []rune("▁▂▃▄▅▆▇█")
	var b strings.Builder
	for _, v := range values {
		idx := 0
		if maxV > minV {
			idx = int((v - minV) / (maxV - minV) * float64(len(blocks)-1))
		}
		if idx < 0 {
			idx = 0
		}
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		b.WriteRune(blocks[idx])
	}
	return b.String()
}

func sparklineInt(values []int) string {
	floats := make([]float64, len(values))
	for i, v := range values {
		floats[i] = float64(v)
	}
	return sparklineFloat(floats)
}

// showDilemmaDialog показывает событие с выбором. Игра ставится на паузу;
// «Решить позже» откладывает напоминание на 15 дней.
func (gui *GUIApp) showDilemmaDialog(id string) {
	info, ok := simulation.LookupDilemma(id)
	if !ok {
		return
	}
	gui.dilemmaOpen = true
	gui.dilemmaWasPlaying = gui.playing
	gui.pauseForDialog()

	var dlg *dialog.CustomDialog
	resolved := false

	title := newText(info.Title, 20, colAccent, true)
	body := widget.NewLabel(info.Text)
	body.Wrapping = fyne.TextWrapWord
	box := container.NewVBox(title, gap(4), body, gap(10))

	for i, optionText := range info.Options {
		idx := i
		text := optionText
		btn := widget.NewButton(text, func() {
			gui.mu.Lock()
			err := gui.game.Engine.ResolveDilemma(gui.selectedCountry, idx)
			gui.mu.Unlock()
			if err != nil {
				gui.hexFeedback = "! " + err.Error()
			} else {
				gui.hexFeedback = "✓ Решение принято: " + text
			}
			resolved = true
			gui.dilemmaOpen = false
			if dlg != nil {
				dlg.Hide()
			}
			gui.resumeAfterDialog()
			gui.refreshDynamic()
		})
		btn.Importance = widget.HighImportance
		box.Add(container.NewGridWrap(fyne.NewSize(640, 38), btn))
	}

	content := container.NewPadded(box)
	dlg = dialog.NewCustom("Требуется решение", "Решить позже", content, gui.window)
	dlg.Resize(fyne.NewSize(700, 380))
	dlg.SetOnClosed(func() {
		if resolved {
			return
		}
		// Отложили: напомним через 15 дней.
		gui.mu.RLock()
		day := gui.game.Engine.Time
		gui.mu.RUnlock()
		gui.dilemmaOpen = false
		gui.dilemmaSnoozeDay = day + 15
		gui.resumeAfterDialog()
	})
	dlg.Show()
}

// showIdeaDialog показывает выбор национальной идеи при смене эпохи.
func (gui *GUIApp) showIdeaDialog(eraKey string) {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return
	}
	era := country.Era
	options := engine.PendingIdeaOptions(gui.selectedCountry)
	gui.mu.RUnlock()
	if len(options) == 0 {
		return
	}
	if parsed, ok := simulation.ParseEra(eraKey); ok {
		era = parsed
	}

	gui.ideaOpen = true
	gui.ideaWasPlaying = gui.playing
	gui.pauseForDialog()

	var dlg *dialog.CustomDialog
	resolved := false

	title := newText("Веха развития: "+era.String(), 22, colAccent, true)
	hint := widget.NewLabel("Страна вступила в новую эпоху. Выберите национальную идею — она останется с вами навсегда и даст постоянные бонусы.")
	hint.Wrapping = fyne.TextWrapWord
	box := container.NewVBox(title, gap(4), hint, gap(10))

	for i, option := range options {
		idx := i
		idea := option
		btn := widget.NewButton("Выбрать: "+idea.Name, func() {
			gui.mu.Lock()
			err := gui.game.Engine.ChooseIdea(gui.selectedCountry, idx)
			gui.mu.Unlock()
			if err != nil {
				gui.hexFeedback = "! " + err.Error()
			} else {
				gui.hexFeedback = "✓ Национальная идея: " + idea.Name
			}
			resolved = true
			gui.ideaOpen = false
			if dlg != nil {
				dlg.Hide()
			}
			gui.resumeAfterIdeaDialog()
			gui.refreshDynamic()
		})
		btn.Importance = widget.HighImportance
		desc := newText(truncateText(idea.Description, 110), 12, colMuted, false)
		effects := newText(truncateText(simulation.DescribeModifiers(idea.Modifiers), 110), 12, colPrimary, false)
		card := container.NewVBox(btn, desc, effects)
		box.Add(newStyledPanel(card, colBackground, colBorder, 10))
		box.Add(gap(6))
	}

	dlg = dialog.NewCustom("Национальная идея", "Решить позже", container.NewPadded(box), gui.window)
	dlg.Resize(fyne.NewSize(700, 480))
	dlg.SetOnClosed(func() {
		if resolved {
			return
		}
		gui.mu.RLock()
		day := gui.game.Engine.Time
		gui.mu.RUnlock()
		gui.ideaOpen = false
		gui.ideaSnoozeDay = day + 15
		gui.resumeAfterIdeaDialog()
	})
	dlg.Show()
}

func (gui *GUIApp) pauseForDialog() {
	if gui.playing {
		gui.stopGameTicks()
		if gui.playPauseBtn != nil {
			gui.playPauseBtn.SetText(gui.playPauseText())
		}
	}
}

func (gui *GUIApp) resumeAfterDialog() {
	if gui.dilemmaWasPlaying {
		gui.dilemmaWasPlaying = false
		gui.startGameTicks()
		if gui.playPauseBtn != nil {
			gui.playPauseBtn.SetText(gui.playPauseText())
		}
	}
}

func (gui *GUIApp) resumeAfterIdeaDialog() {
	if gui.ideaWasPlaying {
		gui.ideaWasPlaying = false
		gui.startGameTicks()
		if gui.playPauseBtn != nil {
			gui.playPauseBtn.SetText(gui.playPauseText())
		}
	}
}
