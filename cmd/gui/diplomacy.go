package gui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// diplomacyRow — снимок отношений игрока с другой страной.
type diplomacyRow struct {
	ID       string
	Name     string
	Color    string
	Relation int
	AtWar    bool
	Ally     bool
	Partner  bool
	Truce    int
	Borders  bool
	WarScore int // >0 — перевес игрока, <0 — перевес противника
	WarDays  int
	GDP      float64
	Army     float64
}

// showDiplomacyDialog открывает окно «Дипломатия» с вкладками-фильтрами:
// Все, Соседи, Союзники, Торговля, Войны.
func (gui *GUIApp) showDiplomacyDialog() {
	if gui.selectedCountry == "" {
		return
	}
	status := "Отношения растут от подарков и общих интересов. Воевать можно только с соседями; союзникам нужна верность, а гусям — уважение."
	statusText := newText("", 12, colAccent, false)
	var tabs *tabView
	var dlg *dialog.CustomDialog
	var rebuild func()
	rebuild = func() {
		statusText.Text = truncateText(status, 118)
		statusText.Refresh()
		if tabs != nil {
			tabs.Rebuild()
		}
	}
	pickArmy := func(id string) {
		if dlg != nil {
			dlg.Hide()
		}
		gui.selectArmy(id)
		rebuild()
	}
	makeBuild := func(filter string) func() []fyne.CanvasObject {
		return func() []fyne.CanvasObject {
			return gui.diplomacyTabRows(&status, rebuild, filter)
		}
	}
	tabs = newTabView([]tabSpec{
		{Title: "Все", Build: makeBuild("all")},
		{Title: "Соседи", Build: makeBuild("borders")},
		{Title: "Союзники", Build: makeBuild("allies")},
		{Title: "Торговля", Build: makeBuild("trade")},
		{Title: "Войны", Build: makeBuild("wars")},
		{Title: "Войска", Build: func() []fyne.CanvasObject { return gui.armiesTabRows(&status, rebuild, pickArmy) }},
	})
	content := container.NewBorder(container.NewPadded(statusText), nil, nil, nil, tabs.Canvas())
	dlg = dialog.NewCustom("Дипломатия", "Закрыть", content, gui.window)
	dlg.Resize(fyne.NewSize(980, 730))
	rebuild()
	dlg.Show()
}

func (gui *GUIApp) diplomacyTabRows(status *string, rebuild func(), filter string) []fyne.CanvasObject {
	playerID := gui.selectedCountry
	gui.mu.RLock()
	engine := gui.game.Engine
	player := engine.Countries[playerID]
	if player == nil {
		gui.mu.RUnlock()
		return nil
	}
	treasury := player.Treasury
	rows := make([]diplomacyRow, 0, len(engine.Countries))
	for _, id := range engine.CountryIDs() {
		if id == playerID {
			continue
		}
		other := engine.Countries[id]
		if other == nil {
			continue
		}
		row := diplomacyRow{
			ID:       id,
			Name:     other.Name,
			Color:    other.Color,
			Relation: engine.RelationBetween(playerID, id),
			AtWar:    engine.IsAtWar(playerID, id),
			Ally:     engine.IsAlly(playerID, id),
			Partner:  engine.IsTradePartner(playerID, id),
			Truce:    engine.TruceLeft(playerID, id),
			Borders:  engine.CountriesBorderWith(playerID, id),
			GDP:      other.GDP,
			Army:     engine.TotalArmyStrength(id),
		}
		if row.AtWar {
			for _, w := range engine.Wars {
				if (w.Attacker == playerID && w.Defender == id) || (w.Attacker == id && w.Defender == playerID) {
					if w.Attacker == playerID {
						row.WarScore = w.Score
					} else {
						row.WarScore = -w.Score
					}
					row.WarDays = engine.Time - w.StartedAt
					break
				}
			}
		}
		rows = append(rows, row)
	}
	gui.mu.RUnlock()

	filtered := make([]diplomacyRow, 0, len(rows))
	for _, row := range rows {
		keep := true
		switch filter {
		case "borders":
			keep = row.Borders
		case "allies":
			keep = row.Ally
		case "trade":
			keep = row.Partner
		case "wars":
			keep = row.AtWar
		}
		if keep {
			filtered = append(filtered, row)
		}
	}

	out := make([]fyne.CanvasObject, 0, 16+len(filtered)*2)
	out = append(out,
		newText("МЕЖДУНАРОДНОЕ ПОЛОЖЕНИЕ", 11, colPrimary, true),
		newText(fmt.Sprintf("Казна: %s · Подарок: %d казны (+%d к отношению) · Порог торговли: %d · союза: %d",
			formatNumber(int(treasury)), int(simulation.CountryGiftCost), simulation.CountryGiftRelationGain,
			simulation.TradeAgreementMinRelation, simulation.AllianceMinRelation), 12, colMuted, false),
		gap(4),
	)

	// Текущие войны отдельной строкой.
	var wars []string
	for _, row := range rows {
		if !row.AtWar {
			continue
		}
		lead := "равный бой"
		switch {
		case row.WarScore >= 10:
			lead = fmt.Sprintf("перевес ваш (+%d)", row.WarScore)
		case row.WarScore <= -10:
			lead = fmt.Sprintf("перевес у противника (%d)", row.WarScore)
		}
		wars = append(wars, fmt.Sprintf("Война со страной «%s»: %s, идёт %d дн.", row.Name, lead, row.WarDays))
	}
	if len(wars) > 0 {
		out = append(out, newText("ИДУЩИЕ ВОЙНЫ", 11, colDanger, true))
		for _, line := range wars {
			out = append(out, newText(truncateText(line, 120), 12, colAccent, false))
		}
		out = append(out, gap(6))
	}

	if len(filtered) == 0 {
		switch filter {
		case "allies":
			out = append(out, newText("Союзников пока нет: поднимите отношение до 60 и предложите союз.", 13, colMuted, false))
		case "trade":
			out = append(out, newText("Торговых договоров пока нет: нужно отношение ≥ 35.", 13, colMuted, false))
		case "wars":
			out = append(out, newText("Сейчас страна ни с кем не воюет.", 13, colMuted, false))
		default:
			out = append(out, newText("Подходящих стран нет.", 13, colMuted, false))
		}
		return out
	}

	for _, row := range filtered {
		r := row
		statusBits := []string{fmt.Sprintf("Отношение: %+d", r.Relation)}
		switch {
		case r.AtWar:
			statusBits = append(statusBits, "ВОЙНА")
		case r.Ally:
			statusBits = append(statusBits, "СОЮЗ")
		case r.Partner:
			statusBits = append(statusBits, "ТОРГОВЛЯ")
		}
		if r.Truce > 0 && !r.AtWar {
			statusBits = append(statusBits, fmt.Sprintf("перемирие %d дн.", r.Truce))
		}
		if r.Borders {
			statusBits = append(statusBits, "общая граница")
		}
		info := strings.Join(statusBits, " · ")

		action := func(fn func() error, okMsg string) {
			gui.mu.Lock()
			err := fn()
			gui.mu.Unlock()
			if err != nil {
				*status = "! " + err.Error()
			} else {
				*status = "✓ " + okMsg
			}
			gui.refreshDynamic()
			if rebuild != nil {
				rebuild()
			}
		}

		buttons := make([]fyne.CanvasObject, 0, 4)
		addBtn := func(label string, high bool, enabled bool, fn func()) {
			btn := widget.NewButton(label, fn)
			if enabled {
				if high {
					btn.Importance = widget.HighImportance
				}
			} else {
				btn.Disable()
			}
			buttons = append(buttons, container.NewGridWrap(fyne.NewSize(108, 32), btn))
		}

		if r.AtWar {
			addBtn("Мир...", true, true, func() {
				gui.showPeaceDialog(playerID, r.ID, r.Name, status, rebuild)
			})
		} else {
			giftEnabled := treasury+1e-9 >= simulation.CountryGiftCost && r.Relation < simulation.CountryRelationMax
			addBtn("Подарок", false, giftEnabled, func() {
				action(func() error { return gui.game.Engine.SendGiftToCountry(playerID, r.ID) }, "Дары отправлены стране «"+r.Name+"»")
			})
			if !r.Partner {
				tradeEnabled := r.Relation >= simulation.TradeAgreementMinRelation
				addBtn("Торговля", false, tradeEnabled, func() {
					action(func() error { return gui.game.Engine.ProposeTrade(playerID, r.ID) }, "Торговый договор со страной «"+r.Name+"» заключён")
				})
			}
			if r.Ally {
				addBtn("Расторгнуть", false, true, func() {
					action(func() error { return gui.game.Engine.BreakAlliance(playerID, r.ID) }, "Союз со страной «"+r.Name+"» расторгнут")
				})
			} else {
				allyEnabled := r.Relation >= simulation.AllianceMinRelation
				addBtn("Союз", false, allyEnabled, func() {
					action(func() error { return gui.game.Engine.ProposeAlliance(playerID, r.ID) }, "Союз со страной «"+r.Name+"» заключён")
				})
				warEnabled := r.Borders && r.Truce == 0
				addBtn("Война", false, warEnabled, func() {
					gui.confirmDeclareWar(r, status, rebuild)
				})
			}
		}

		swatch := canvas.NewCircle(parseHexColor(r.Color, fallbackCountryFill))
		nameRow := container.NewHBox(
			container.NewCenter(container.NewGridWrap(fyne.NewSize(12, 12), swatch)),
			gapW(4),
			newText(r.Name, 15, colText, true),
		)
		left := container.NewVBox(
			nameRow,
			newText(truncateText(info, 95), 11, colMuted, false),
			newText(fmt.Sprintf("Доход: %s · войска: %s чел.", formatNumber(int(r.GDP)), formatNumber(int(r.Army+0.5))), 11, colMuted, false),
		)
		var right fyne.CanvasObject
		if len(buttons) == 0 {
			right = layout.NewSpacer()
		} else {
			right = container.NewHBox(buttons...)
		}
		rowBox := container.NewBorder(nil, nil, nil, right, left)
		out = append(out, newStyledPanel(rowBox, colBackground, colBorder, 10), gap(5))
	}
	return out
}

// showPeaceDialog — «Мировая на троих»: выбор условий мира с забавными исходами.
func (gui *GUIApp) showPeaceDialog(playerID, otherID, otherName string, status *string, rebuild func()) {
	gui.mu.RLock()
	engine := gui.game.Engine
	opts := engine.PeaceOptions(playerID, otherID)
	me, other := engine.Countries[playerID], engine.Countries[otherID]
	myWear, oppWear := 0, 0
	if me != nil {
		myWear = me.WarWeariness
	}
	if other != nil {
		oppWear = other.WarWeariness
	}
	lead := engine.WarScoreFor(playerID, otherID)
	gui.mu.RUnlock()
	if len(opts) == 0 {
		return
	}

	header := widget.NewLabel(fmt.Sprintf("Перевес: %+d · Бурчание на кухнях: у вас %d/100 (%s), у противника %d/100 (%s).",
		lead, myWear, simulation.KitchenMoodLabel(myWear), oppWear, simulation.KitchenMoodLabel(oppWear)))
	header.Wrapping = fyne.TextWrapWord
	result := widget.NewLabel("Чем больше перевес и бурчание противника, тем больше вариантов он примет.")
	result.Wrapping = fyne.TextWrapWord

	var dlg *dialog.CustomDialog
	box := container.NewVBox(
		newText("Мировая на троих со страной «"+otherName+"»", 20, colAccent, true),
		gap(4), header, gap(4), result, gap(8),
	)
	for _, o := range opts {
		opt := o
		title := newText(opt.Title, 15, colText, true)
		desc := widget.NewLabel(opt.Description)
		desc.Wrapping = fyne.TextWrapWord
		btn := widget.NewButton("Предложить", func() {
			gui.mu.Lock()
			res, err := gui.game.Engine.ProposePeace(playerID, otherID, opt.Term)
			gui.mu.Unlock()
			if err != nil {
				*status = "! " + err.Error()
				result.SetText("! " + err.Error())
				return
			}
			if !res.Accepted {
				*status = "× " + res.Message
				result.SetText("× " + res.Message)
				if rebuild != nil {
					rebuild()
				}
				return
			}
			*status = "✓ " + res.Message
			if rebuild != nil {
				rebuild()
			}
			gui.hexFeedback = "✓ " + res.Message
			gui.refreshDynamic()
			gui.rebuildHexMap()
			if dlg != nil {
				dlg.Hide()
			}
			gui.showToast("✓ " + res.Message)
		})
		line := container.NewVBox(title, desc)
		if !opt.Available {
			btn.Disable()
			line.Add(newText(opt.Reason, 11, colDanger, false))
		}
		line.Add(container.NewGridWrap(fyne.NewSize(170, 32), btn))
		box.Add(newStyledPanel(line, colBackground, colBorder, 8))
		box.Add(gap(4))
	}
	content := container.NewVScroll(box)
	dlg = dialog.NewCustom("Мировая на троих", "Закрыть", content, gui.window)
	dlg.Resize(fyne.NewSize(780, 660))
	dlg.Show()
}

func (gui *GUIApp) confirmDeclareWar(r diplomacyRow, status *string, rebuild func()) {
	confirm := dialog.NewConfirm(
		"Объявить войну?",
		fmt.Sprintf("Напасть на страну «%s»? Война разорвёт торговый договор и испортит отношения. Полки смогут занимать вражеские гексы и закреплять их за собой — нанимайте и ведите войска во вкладке «Войска».", r.Name),
		func(ok bool) {
			if !ok {
				return
			}
			gui.mu.Lock()
			err := gui.game.Engine.DeclareWar(gui.selectedCountry, r.ID)
			gui.mu.Unlock()
			if err != nil {
				*status = "! " + err.Error()
			} else {
				*status = "⚔ Война объявлена стране «" + r.Name + "»"
			}
			gui.refreshDynamic()
			if rebuild != nil {
				rebuild()
			}
		},
		gui.window,
	)
	confirm.SetConfirmText("Начать войну")
	confirm.SetConfirmImportance(widget.DangerImportance)
	confirm.Show()
}
