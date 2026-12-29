package gui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// engineCountryName возвращает имя страны по ID (для подписей дани и чата).
func engineCountryName(engine *simulation.Engine, id string) string {
	if c := engine.Countries[id]; c != nil {
		return c.Name
	}
	return id
}

// armyRow — снимок полка игрока для вкладки «Войска».
type armyRow struct {
	ID        string
	Name      string
	Display   string
	Wins      int
	Strength  float64
	Max       float64
	Morale    float64
	Q, R      int
	TileOwner string
	OnOwn     bool
	Moving    bool
	DaysLeft  int
	DestQ     int
	DestR     int
	HasDest   bool
	InBattle  bool
	Occupying bool
	Selected  bool
}

// armiesTabRows собирает вкладку «Войска» окна «Дипломатия»: сводка, найм
// полка в столице, список полков с приказами.
func (gui *GUIApp) armiesTabRows(status *string, rebuild func(), onPick func(string)) []fyne.CanvasObject {
	playerID := gui.selectedCountry
	gui.mu.RLock()
	engine := gui.game.Engine
	player := engine.Countries[playerID]
	if player == nil {
		gui.mu.RUnlock()
		return nil
	}
	treasury := player.Treasury
	total := engine.TotalArmyStrength(playerID)
	limit := engine.ArmyLimit(playerID)
	offer := engine.ArmyRecruitOffer(playerID)
	upkeep := total * simulation.ArmyUpkeepPerSoldier
	weariness := player.WarWeariness
	aggression := player.Aggression
	gooseDays := player.GooseDays
	var chatNames []string
	for _, id := range engine.ChatMembers(playerID) {
		if other := engine.Countries[id]; other != nil {
			chatNames = append(chatNames, other.Name)
		}
	}
	incoming, outgoing := engine.CountryTributes(playerID)
	var tributeLines []string
	for _, tr := range incoming {
		tributeLines = append(tributeLines, fmt.Sprintf("Вам платят дань: %s — %.1f казны/день (ещё %d дн.)", engineCountryName(engine, tr.From), tr.Daily, tr.DaysLeft))
	}
	for _, tr := range outgoing {
		tributeLines = append(tributeLines, fmt.Sprintf("Вы платите дань: %s — %.1f казны/день (ещё %d дн.)", engineCountryName(engine, tr.To), tr.Daily, tr.DaysLeft))
	}

	armies := engine.CountryArmies(playerID)
	rows := make([]armyRow, 0, len(armies))
	for _, a := range armies {
		row := armyRow{
			ID:       a.ID,
			Name:     a.Name,
			Display:  simulation.ArmyTitle(a),
			Wins:     a.Wins,
			Strength: a.Strength,
			Max:      a.MaxStrength,
			Morale:   a.Morale,
			Q:        a.Q,
			R:        a.R,
			OnOwn:    true,
			Moving:   a.Moving,
			DaysLeft: a.MoveDaysLeft,
			Selected: gui.selectedArmyID == a.ID,
		}
		if tile := engine.World.TileAt(a.Q, a.R); tile != nil {
			row.OnOwn = tile.Owner == playerID
			if owner := engine.Countries[tile.Owner]; owner != nil {
				row.TileOwner = owner.Name
			} else {
				row.TileOwner = "ничья земля"
			}
			row.Occupying = tile.Occupier == playerID && tile.Owner != playerID
		}
		if a.Moving && len(a.Path) > 0 {
			dest := a.Path[len(a.Path)-1]
			row.HasDest = true
			row.DestQ, row.DestR = dest.Q, dest.R
		}
		for _, other := range engine.Armies {
			if other != nil && other.Strength >= 1 && other.Owner != playerID &&
				other.Q == a.Q && other.R == a.R && engine.IsAtWar(playerID, other.Owner) {
				row.InBattle = true
				break
			}
		}
		rows = append(rows, row)
	}
	gui.mu.RUnlock()

	out := make([]fyne.CanvasObject, 0, 24+len(rows)*2)
	out = append(out,
		newText("АРМИЯ И ВОЙСКА", 11, colPrimary, true),
		newText(fmt.Sprintf("Полков: %d · солдат: %s из %s (лимит 6%% населения с поправкой на эпоху) · содержание: %.1f казны/день",
			len(rows), formatNumber(int(total+0.5)), formatNumber(limit), upkeep), 12, colMuted, false),
		newText(fmt.Sprintf("Казна: %s · в мире полк стоит 25 казны, 5 инструментов и 2 железа; без денег на содержание падает мораль и бегут солдаты.",
			formatNumber(int(treasury))), 12, colMuted, false),
	)
	wearColor := colPrimary
	if weariness >= 40 {
		wearColor = colAccent
	}
	if weariness >= 80 {
		wearColor = colDanger
	}
	out = append(out, newText(fmt.Sprintf("Бурчание на кухнях: %d/100 — %s", weariness, simulation.KitchenMoodLabel(weariness)), 12, wearColor, false))
	if gooseDays > 0 {
		out = append(out, newText(fmt.Sprintf("Трофейный гусь: ещё %d дн. (+1 смех/день, +5%% к силе полков). Гусь чувствует себя важной птицей", gooseDays), 12, colAccent, false))
	}
	if len(chatNames) > 0 {
		out = append(out, newText(truncateText("Соседский чат против вас: "+strings.Join(chatNames, ", ")+" (99+ сообщений)", 118), 12, colDanger, false))
		out = append(out, newText("Подарок участнику чата может выбить его из сходки: «Я тут ни при чём»", 11, colMuted, false))
	} else if aggression > 0 {
		out = append(out, newText(fmt.Sprintf("Наглость: %d/100 — соседи пока только косятся", aggression), 12, colMuted, false))
	}
	for _, line := range tributeLines {
		out = append(out, newText(truncateText(line, 118), 12, colAccent, false))
	}
	out = append(out, gap(6))

	// ---------- Наём полка в столице ----------
	recruitLines := []fyne.CanvasObject{
		newText(fmt.Sprintf("Новый полк формируется в столице: %d чел., %d казны, %d инструментов, %d железа.",
			int(simulation.ArmySize), int(simulation.ArmyRecruitTreasury), int(simulation.ArmyRecruitTools), int(simulation.ArmyRecruitIron)), 12, colMuted, false),
	}
	if offer.Reason == "" {
		recruitLines = append(recruitLines, newText(fmt.Sprintf("Следующий полк: %d чел. · казна %d · инструменты %d · железо %d",
			offer.Size, int(offer.Treasury), int(offer.Tools), int(offer.Iron)), 12, colAccent, false))
	} else {
		recruitLines = append(recruitLines, newText("Наём сейчас недоступен: "+offer.Reason, 12, colDanger, false))
	}
	recruitBtn := widget.NewButton("Создать полк", func() {
		gui.runArmyAction(status, rebuild,
			func(e *simulation.Engine) error { return e.RaiseArmy(playerID) },
			"Новый полк сформирован в столице")
	})
	recruitBtn.Importance = widget.HighImportance
	if offer.Reason != "" {
		recruitBtn.Disable()
	}
	recruitLines = append(recruitLines, container.NewGridWrap(fyne.NewSize(190, 34), recruitBtn))
	out = append(out, infoBlock("НАЁМ ПОЛКА", recruitLines...), gap(6))

	if len(rows) == 0 {
		out = append(out, newText("Полков нет. Наберите первый полк в столице — он сразу появится на карте.", 13, colMuted, false))
		return out
	}

	for _, row := range rows {
		r := row
		statusText := "Стоит на своей земле"
		statusColor := colPrimary
		switch {
		case r.InBattle:
			statusText = "⚔ Бой на гексе"
			statusColor = colDanger
		case r.Moving && r.HasDest:
			statusText = fmt.Sprintf("В пути: осталось %d дн. до (%d; %d)", r.DaysLeft, r.DestQ, r.DestR)
			statusColor = colAccent
		case r.Occupying:
			statusText = "Оккупирует вражеский гекс"
			statusColor = colAccent
		case !r.OnOwn:
			statusText = "Стоит на чужой земле"
			statusColor = colAccent
		}

		position := fmt.Sprintf("Гекс (%d; %d) · %s", r.Q, r.R, r.TileOwner)

		pickBtn := widget.NewButton("Выбрать", func() { onPick(r.ID) })
		if r.Selected {
			pickBtn.SetText("Выбран")
			pickBtn.Disable()
		} else {
			pickBtn.Importance = widget.HighImportance
		}
		homeBtn := widget.NewButton("Домой", func() {
			gui.runArmyAction(status, rebuild,
				func(e *simulation.Engine) error { return e.OrderArmyHome(playerID, r.ID) },
				"Полк «"+r.Name+"» идёт домой")
		})
		disbandBtn := widget.NewButton("Распустить", func() {
			if gui.selectedArmyID == r.ID {
				gui.selectedArmyID = ""
			}
			gui.runArmyAction(status, rebuild,
				func(e *simulation.Engine) error { return e.DisbandArmy(playerID, r.ID) },
				"Полк «"+r.Name+"» распущен: половина солдат вернулась в население")
		})
		disbandBtn.Importance = widget.DangerImportance
		right := container.NewHBox(
			container.NewGridWrap(fyne.NewSize(96, 32), pickBtn),
			container.NewGridWrap(fyne.NewSize(84, 32), homeBtn),
			container.NewGridWrap(fyne.NewSize(104, 32), disbandBtn),
		)

		nameRow := container.NewHBox(newText(r.Display, 15, colText, true))
		if r.Wins > 0 {
			nameRow.Add(gapW(6))
			nameRow.Add(newText(fmt.Sprintf("· побед: %d", r.Wins), 11, colMuted, false))
		}
		if r.Selected {
			nameRow.Add(gapW(6))
			nameRow.Add(newText("· выбран на карте", 11, colAccent, true))
		}
		left := container.NewVBox(
			nameRow,
			newText(fmt.Sprintf("Бойцов: %d / %d · мораль: %d/100",
				int(r.Strength+0.5), int(r.Max+0.5), int(r.Morale+0.5)), 12, colText, false),
			newText(truncateText(position, 52), 11, colMuted, false),
			newText(statusText, 12, statusColor, false),
		)
		rowBox := container.NewBorder(nil, nil, nil, right, left)
		out = append(out, newStyledPanel(rowBox, colBackground, colBorder, 10), gap(5))
	}

	out = append(out, gap(4),
		newText("Как воевать: нажмите «Выбрать», затем кликните гекс на карте.", 12, colMuted, false),
		newText("Свои гексы и земля врага проходимы; море, чужая мирная земля и племена — нет.", 12, colMuted, false),
		newText("На вражеском гексе без защитников полк начинает оккупацию и закрепляет его за 2–4 дня.", 12, colMuted, false),
		newText("Esc на карте снимает выбор полка.", 12, colMuted, false),
	)
	return out
}

// runArmyAction выполняет приказ полку и обновляет строку статуса, карту и вкладку.
func (gui *GUIApp) runArmyAction(status *string, rebuild func(), fn func(*simulation.Engine) error, okMsg string) {
	gui.mu.Lock()
	err := fn(gui.game.Engine)
	gui.mu.Unlock()
	if err != nil {
		*status = "! " + err.Error()
	} else {
		*status = "✓ " + okMsg
	}
	gui.refreshDynamic()
	gui.rebuildHexMap()
	if rebuild != nil {
		rebuild()
	}
}

// selectArmy выбирает полк игрока для приказа по клику на карте.
func (gui *GUIApp) selectArmy(id string) {
	gui.mu.RLock()
	army := gui.game.Engine.LookupArmy(id)
	name := "Полк"
	if army != nil {
		name = "Полк «" + army.Name + "»"
	}
	gui.mu.RUnlock()
	gui.selectedArmyID = id
	gui.rebuildHexMap()
	gui.updateHexInfo()
	gui.updateStatusBar()
	gui.showToast(name + " выбран: кликните гекс на карте, чтобы отдать приказ · Esc — отмена")
}

// clearArmySelection снимает выбор полка (Esc или повторный клик по маркеру).
func (gui *GUIApp) clearArmySelection(msg string) {
	if gui.selectedArmyID == "" {
		return
	}
	gui.selectedArmyID = ""
	gui.rebuildHexMap()
	gui.updateHexInfo()
	gui.updateStatusBar()
	if msg != "" {
		gui.showToast(msg)
	}
}

// orderSelectedArmy отдаёт выбранному полку приказ идти на гекс (q; r).
func (gui *GUIApp) orderSelectedArmy(q, r int) {
	if gui.selectedArmyID == "" {
		return
	}
	gui.mu.Lock()
	engine := gui.game.Engine
	army := engine.LookupArmy(gui.selectedArmyID)
	name := ""
	if army != nil {
		name = army.Name
	}
	err := engine.OrderArmyMarch(gui.selectedCountry, gui.selectedArmyID, q, r)
	var tile *simulation.Tile
	if err == nil && engine.World != nil {
		tile = engine.World.TileAt(q, r)
	}
	gui.mu.Unlock()
	if err != nil {
		gui.showToast("! " + err.Error())
		return
	}
	gui.selectedArmyID = ""
	if tile != nil {
		gui.selectedTile = tile
	}
	gui.hexFeedback = ""
	gui.rebuildHexMap()
	gui.updateHexInfo()
	gui.updateStatusBar()
	gui.showToast(fmt.Sprintf("Полк «%s» получил приказ идти на гекс (%d; %d)", name, q, r))
}
