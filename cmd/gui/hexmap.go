package gui

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/gamedata"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

var (
	selectedStrokeColor = colAccent
	tileStrokeColor     = color.NRGBA{R: 0x0b, G: 0x10, B: 0x17, A: 0xff}
	fallbackCountryFill = color.NRGBA{R: 0x70, G: 0x7c, B: 0x8c, A: 0xff}
	tileTextColor       = color.NRGBA{R: 0x0c, G: 0x12, B: 0x1a, A: 0xff}
	tileTextLight       = color.NRGBA{R: 0xf7, G: 0xfa, B: 0xfc, A: 0xff}
	tribeTint           = color.NRGBA{R: 0x8f, G: 0x63, B: 0xd9, A: 0xff}
)

const (
	mapWidth  = float32(600)
	mapHeight = float32(530)
)

// startGameWithCountry начинает новую игру: свежий движок с новым миром.
func (gui *GUIApp) startGameWithCountry() {
	gui.stopGameTicks()

	// Мир уже сгенерирован на экране выбора страны; остальными управляет ИИ.
	gui.mu.Lock()
	gui.game.Engine.PlayerCountry = gui.selectedCountry
	gui.mu.Unlock()

	gui.selectedTile = nil
	gui.selectedArmyID = ""
	gui.mapMarkers = nil
	gui.hexFeedback = ""
	gui.playing = false
	gui.gameOver = false
	gui.dilemmaOpen = false
	gui.dilemmaSnoozeDay = 0
	gui.ideaOpen = false
	gui.ideaSnoozeDay = 0
	gui.allyCallOpen = false
	gui.lastAutosaveDay = 0
	gui.mapMode = mapModeCountries
	gui.mapZoom = 1
	gui.mapPanX, gui.mapPanY = 0, 0
	gui.mapDragMoved = false
	gui.continueAfterVictory = false

	gui.window.SetContent(gui.buildGameScreen())
	gui.refreshDynamic()
	gui.updateHexInfo()
	if gui.showTips {
		gui.showToast("Совет: F1 — справка и горячие клавиши; 3 — древо наук; 4 — рынок и склад")
	}
}

// buildGameScreen собирает игровой экран один раз. Дальше меняются только
// тексты виджетов через refreshDynamic, а не всё дерево целиком.
func (gui *GUIApp) buildGameScreen() fyne.CanvasObject {
	// Карта занимает почти всю свободную область окна (при маленьком окне — 600×530).
	gui.mapW, gui.mapH = 600, 530
	if size := gui.window.Canvas().Size(); size.Width > 480 && size.Height > 360 {
		gui.mapW, gui.mapH = computeMapSize(size.Width, size.Height)
	}

	gui.mu.RLock()
	engine := gui.game.Engine
	days := engine.Time
	era := simulation.EraStone
	countryColor := fallbackCountryFill
	if country, ok := engine.Countries[gui.selectedCountry]; ok {
		era = country.Era
		countryColor = parseHexColor(country.Color, fallbackCountryFill)
	}
	gui.mu.RUnlock()

	// ---------- Шапка ----------
	badge := container.NewStack(
		container.NewGridWrap(fyne.NewSize(42, 42), canvas.NewCircle(countryColor)),
		container.NewCenter(newText(firstLetter(gui.selectedCountryName), 18, colBackground, true)),
	)
	countryTitle := widget.NewLabelWithStyle(gui.selectedCountryName, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	gui.countryStatsLabel = widget.NewLabel("")
	countryBlock := container.NewHBox(
		badge,
		gapW(4),
		container.NewVBox(countryTitle, gui.countryStatsLabel),
	)

	gui.dateLabel = widget.NewLabelWithStyle(formatDate(days), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	gui.speedLabel = newText(speedBalls(gui.speed), 12, colMuted, false)
	minusBtn := widget.NewButton("−", func() { gui.changeSpeed(-1) })
	plusBtn := widget.NewButton("+", func() { gui.changeSpeed(+1) })
	speedRow := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(34, 30), minusBtn),
		container.NewCenter(gui.speedLabel),
		container.NewGridWrap(fyne.NewSize(34, 30), plusBtn),
	)
	dateBlock := container.NewVBox(gui.dateLabel, speedRow)

	gui.eraLabel = widget.NewLabelWithStyle(era.String(), fyne.TextAlignTrailing, fyne.TextStyle{Bold: true})
	gui.researchText = "Наука не выбрана"
	gui.eraProgress = widget.NewProgressBar()
	gui.eraProgress.Min = 0
	gui.eraProgress.Max = 1
	gui.eraProgress.TextFormatter = func() string { return gui.researchText }
	eraBlock := container.NewVBox(
		container.NewHBox(layout.NewSpacer(), gui.eraLabel),
		container.NewGridWrap(fyne.NewSize(178, 18), gui.eraProgress),
	)

	statesBtn := widget.NewButton("Сословия", func() { gui.showStatesDialog() })
	chronicleBtn := widget.NewButton("Хроника", func() { gui.showChronicleDialog() })
	lawsBtn := widget.NewButton("Законы", func() { gui.showLawsDialog() })
	scienceBtn := widget.NewButton("Наука", func() { gui.showScienceDialog() })
	marketBtn := widget.NewButton("Рынок", func() { gui.showMarketDialog() })
	diplomacyBtn := widget.NewButton("Дипломатия", func() { gui.showDiplomacyDialog() })
	saveBtn := widget.NewButton("Сохранить", func() { gui.saveGame() })
	helpBtn := widget.NewButton("?", func() { gui.showHelpDialog() })

	gui.playPauseBtn = widget.NewButton(gui.playPauseText(), gui.togglePlay)
	gui.playPauseBtn.Importance = widget.HighImportance

	headerContent := container.NewHBox(
		countryBlock,
		layout.NewSpacer(),
		dateBlock,
		gapW(8),
		eraBlock,
		gapW(6),
		container.NewGridWrap(fyne.NewSize(86, 40), statesBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(78, 40), chronicleBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(72, 40), lawsBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(68, 40), scienceBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(66, 40), marketBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(96, 40), diplomacyBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(86, 40), saveBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(36, 40), helpBtn),
		gapW(2),
		container.NewGridWrap(fyne.NewSize(46, 44), gui.playPauseBtn),
	)
	header := newPanel(headerContent)

	// ---------- Карта ----------
	if gui.mapMode == "" {
		gui.mapMode = mapModeCountries
	}
	if gui.mapZoom <= 0 {
		gui.mapZoom = 1
	}
	gui.hexMapBox = container.NewWithoutLayout()
	gui.hexMapBox.Resize(fyne.NewSize(gui.mapW, gui.mapH))
	gui.rebuildHexMap()
	mapArea := container.NewGridWrap(fyne.NewSize(gui.mapW, gui.mapH), gui.hexMapBox)

	mapModeSelect := widget.NewSelect(mapModes, func(value string) {
		gui.mapMode = value
		gui.updateMapLegend()
		gui.rebuildHexMap()
	})
	mapModeSelect.Selected = gui.mapMode
	zoomOutBtn := widget.NewButton("−", func() { gui.zoomMap(-1) })
	zoomInBtn := widget.NewButton("+", func() { gui.zoomMap(+1) })
	resetViewBtn := widget.NewButton("Сброс", func() { gui.resetMapView() })
	gui.mapZoomLabel = newText(formatMapZoom(gui.mapZoom), 11, colMuted, true)
	mapHeader := container.NewHBox(
		newText("КАРТА МИРА", 11, colMuted, true),
		layout.NewSpacer(),
		newText("Карта:", 11, colMuted, false),
		container.NewGridWrap(fyne.NewSize(136, 30), mapModeSelect),
		gapW(6),
		container.NewGridWrap(fyne.NewSize(32, 30), zoomOutBtn),
		container.NewCenter(gui.mapZoomLabel),
		container.NewGridWrap(fyne.NewSize(32, 30), zoomInBtn),
		gapW(4),
		container.NewGridWrap(fyne.NewSize(68, 30), resetViewBtn),
	)

	gui.mapLegendText = newText(mapLegendForMode(gui.mapMode), 11, colMuted, false)
	legendRow := container.NewHBox(
		layout.NewSpacer(),
		gui.mapLegendText,
		layout.NewSpacer(),
	)

	mapPanel := newPanel(container.NewVBox(
		mapHeader,
		container.NewCenter(mapArea),
		container.NewCenter(legendRow),
	))

	// ---------- Правая колонка: провинция (склад и торговля — в окне «Рынок») ----------
	gui.provinceContentBox = container.NewVBox()

	// Кнопки действий с племенем (показываются, только когда выбран гекс с племенем).
	gui.hexFeedback = ""
	gui.hexGiftBtn = widget.NewButton("Подарок", func() {
		gui.runTribeAction((*simulation.Engine).GiftTribe, "Подарок принят: отношение выросло")
	})
	gui.hexTradeBtn = widget.NewButton("Торговый договор", func() {
		gui.runTribeAction((*simulation.Engine).SignTrade, "Торговый договор заключён")
	})
	gui.hexBuyoutBtn = widget.NewButton("Выкуп земель", func() {
		gui.runTribeAction((*simulation.Engine).BuyoutTribe, "Земли выкуплены: гекс стал вашим")
	})
	gui.hexAnnexBtn = widget.NewButton("Присоединить", func() {
		gui.runTribeAction((*simulation.Engine).JoinTribe, "Племя добровольно присоединилось!")
	})
	gui.hexAnnexBtn.Importance = widget.HighImportance
	gui.hexAttackBtn = widget.NewButton("Атаковать", func() { gui.confirmAttack() })
	gui.hexAttackBtn.Importance = widget.DangerImportance

	// Кнопки постройки и дороги (показываются, когда выбран свой гекс).
	gui.hexBuildBtn = widget.NewButton("Построить...", func() { gui.showBuildDialog() })
	gui.hexBuildBtn.Importance = widget.HighImportance
	gui.hexBuildWrap = container.NewGridWrap(fyne.NewSize(146, 34), gui.hexBuildBtn)
	gui.hexRoadBtn = widget.NewButton("Дорога", func() { gui.runRoadAction() })
	gui.hexRoadBtn.Importance = widget.MediumImportance
	gui.hexRoadWrap = container.NewGridWrap(fyne.NewSize(176, 34), gui.hexRoadBtn)

	gui.hexActionBox = container.NewGridWithColumns(2)
	gui.hexActionObjects = []fyne.CanvasObject{
		container.NewGridWrap(fyne.NewSize(160, 34), gui.hexGiftBtn),
		container.NewGridWrap(fyne.NewSize(160, 34), gui.hexTradeBtn),
		container.NewGridWrap(fyne.NewSize(160, 34), gui.hexBuyoutBtn),
		container.NewGridWrap(fyne.NewSize(160, 34), gui.hexAnnexBtn),
		container.NewGridWrap(fyne.NewSize(160, 34), gui.hexAttackBtn),
	}
	gui.hexFeedbackLabel = widget.NewLabel("")

	// Панель провинции: прокручиваемое содержимое и закреплённые внизу действия.
	provinceScroll := container.NewVScroll(gui.provinceContentBox)
	provinceTop := container.NewVBox(newText("ПРОВИНЦИЯ", 11, colMuted, true), gap(2))
	provinceBottom := container.NewVBox(gap(4), gui.hexActionBox, gui.hexFeedbackLabel)
	provincePanel := newPanel(container.NewBorder(provinceTop, provinceBottom, nil, nil, provinceScroll))

	// Вся правая колонка отдана панели провинции; склад переехал в «Рынок».
	sideWrap := container.NewGridWrap(fyne.NewSize(376, 708), provincePanel)

	// Нижняя строка состояния: последнее сообщение слева, подсказка по клавишам справа.
	gui.statusLabel = widget.NewLabel("")
	gui.statusLabel.Truncation = fyne.TextTruncateEllipsis
	gui.updateStatusBar()
	statusHint := newText(statusHintText, 11, colMuted, false)
	statusRow := container.NewBorder(nil, nil, nil, container.NewCenter(statusHint), gui.statusLabel)
	statusBar := newStyledPanel(statusRow, colSurface, colBorder, 8)

	body := container.NewBorder(
		container.NewPadded(header),
		container.NewPadded(statusBar),
		nil,
		container.NewPadded(sideWrap),
		container.NewPadded(mapPanel),
	)
	return container.NewStack(canvas.NewRectangle(colBackground), body)
}

func (gui *GUIApp) changeSpeed(delta int) {
	gui.speed += delta
	if gui.speed < minSpeed {
		gui.speed = minSpeed
	}
	if gui.speed > maxSpeed {
		gui.speed = maxSpeed
	}
	if gui.speedLabel != nil {
		gui.speedLabel.Text = speedBalls(gui.speed)
		gui.speedLabel.Refresh()
	}
	gui.applySpeedChange()
}

// tribeTintStrength — насколько сильно подкрашивать гекс цветом племени
// в зависимости от его населения (0.08 для малых, ~0.6 для огромных).
func tribeTintStrength(pop int) float64 {
	if pop <= 500 {
		return 0.08
	}
	k := 0.08 + 0.5*math.Log10(float64(pop)/500)/math.Log10(400)
	if k > 0.62 {
		k = 0.62
	}
	return k
}

// formatAttitude — словесная оценка отношения племени к игроку.
func formatAttitude(value int) string {
	word := "нейтральное"
	switch {
	case value >= 40:
		word = "дружелюбное"
	case value >= 15:
		word = "тёплое"
	case value <= -40:
		word = "враждебное"
	case value <= -15:
		word = "настороженное"
	}
	return fmt.Sprintf("%d (%s)", value, word)
}

func terrainFillColor(t simulation.Terrain) color.NRGBA {
	switch t {
	case simulation.TerrainPlains:
		return color.NRGBA{R: 0x6f, G: 0xae, B: 0x4a, A: 0xff}
	case simulation.TerrainForest:
		return color.NRGBA{R: 0x2f, G: 0x7d, B: 0x4f, A: 0xff}
	case simulation.TerrainPasture:
		return color.NRGBA{R: 0x9b, G: 0xbf, B: 0x53, A: 0xff}
	case simulation.TerrainHills:
		return color.NRGBA{R: 0xa9, G: 0x83, B: 0x4f, A: 0xff}
	case simulation.TerrainMountains:
		return color.NRGBA{R: 0x8b, G: 0x8f, B: 0x99, A: 0xff}
	case simulation.TerrainSea:
		return color.NRGBA{R: 0x2b, G: 0x6c, B: 0xb8, A: 0xff}
	}
	return neutralTileColorFallback
}

var neutralTileColorFallback = color.NRGBA{R: 0x55, G: 0x62, B: 0x72, A: 0xff}

func parseHexColor(s string, fallback color.NRGBA) color.NRGBA {
	if len(s) != 7 || s[0] != '#' {
		return fallback
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return fallback
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}

// mixColors смешивает цвета: k=0 — a, k=1 — b.
func mixColors(a, b color.NRGBA, k float64) color.NRGBA {
	mix := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-k) + float64(y)*k)
	}
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 255}
}

// contrastTextColor выбирает цвет текста по яркости фона гекса.
func contrastTextColor(fill color.NRGBA) color.NRGBA {
	luminance := 0.299*float64(fill.R) + 0.587*float64(fill.G) + 0.114*float64(fill.B)
	if luminance < 115 {
		return tileTextLight
	}
	return tileTextColor
}

// lighten подмешивает белый цвет: k=0 — исходный, k=1 — белый.
func lighten(c color.NRGBA, k float64) color.NRGBA {
	mix := func(ch uint8) uint8 {
		return uint8(float64(ch) + (255-float64(ch))*k)
	}
	return color.NRGBA{R: mix(c.R), G: mix(c.G), B: mix(c.B), A: 255}
}

// hexLines рисует контур шестиугольника (6 отрезков).
func hexLines(x, y, size, width float32, stroke color.Color) []fyne.CanvasObject {
	points := make([]fyne.Position, 7)
	for i := 0; i < 7; i++ {
		angle := math.Pi/3*float64(i) + math.Pi/6
		points[i] = fyne.NewPos(
			x+size*float32(math.Cos(angle)),
			y+size*float32(math.Sin(angle)),
		)
	}
	lines := make([]fyne.CanvasObject, 0, 6)
	for i := 0; i < 6; i++ {
		line := canvas.NewLine(stroke)
		line.StrokeWidth = width
		line.Position1 = points[i]
		line.Position2 = points[i+1]
		lines = append(lines, line)
	}
	return lines
}

// infoBlock — отдельная плашка панели провинции.
func infoBlock(title string, rows ...fyne.CanvasObject) fyne.CanvasObject {
	content := make([]fyne.CanvasObject, 0, len(rows)+1)
	content = append(content, newText(title, 10, colPrimary, true))
	content = append(content, rows...)
	return newStyledPanel(container.NewVBox(content...), colBackground, colBorder, 8)
}

func loyaltyColor(v float64) color.Color {
	switch {
	case v >= 65:
		return colPrimary
	case v <= 35:
		return colDanger
	default:
		return colAccent
	}
}

func ownerRow(col color.Color, name string) fyne.CanvasObject {
	sw := canvas.NewCircle(col)
	return container.NewHBox(
		container.NewCenter(container.NewGridWrap(fyne.NewSize(11, 11), sw)),
		gapW(4),
		newText(name, 14, colText, true),
	)
}

func textOrSkip(show bool, text string, size float32, col color.Color) []fyne.CanvasObject {
	if !show || text == "" {
		return nil
	}
	return []fyne.CanvasObject{newText(text, size, col, false)}
}

// provinceOverviewRows — мини-обзор державы, когда гекс не выбран.
func (gui *GUIApp) provinceOverviewRows() []fyne.CanvasObject {
	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return []fyne.CanvasObject{newText("Выберите страну", 13, colMuted, false)}
	}
	name := country.Name
	archetype := country.Archetype
	colorHex := country.Color
	rulerLine := simulation.RulerTitle(country.Ruler)
	govName := country.Government
	if gov, ok := simulation.LookupGovernment(govName); ok {
		govName = gov.Name
	}
	mood := engine.PublicMood(country)
	type estateLine struct {
		text  string
		color color.Color
	}
	estateLines := make([]estateLine, 0, len(country.Estates))
	for _, st := range country.Estates {
		estName := st.ID
		if est, ok := simulation.LookupEstate(st.ID); ok {
			estName = est.Name
		}
		estateLines = append(estateLines, estateLine{
			text:  fmt.Sprintf("%s · %d/100 %s (%d%%)", estName, int(st.Loyalty+0.5), loyaltyBar(st.Loyalty), int(st.Share*100+0.5)),
			color: loyaltyColor(st.Loyalty),
		})
	}
	wars := make([]string, 0)
	for _, w := range engine.Wars {
		enemyID := ""
		score := w.Score
		switch {
		case w.Attacker == country.ID:
			enemyID = w.Defender
		case w.Defender == country.ID:
			enemyID = w.Attacker
			score = -w.Score
		default:
			continue
		}
		enemyName := enemyID
		if other := engine.Countries[enemyID]; other != nil {
			enemyName = other.Name
		}
		lead := "равный бой"
		if score >= 10 {
			lead = fmt.Sprintf("перевес ваш (+%d)", score)
		} else if score <= -10 {
			lead = fmt.Sprintf("перевес у противника (%d)", score)
		}
		wars = append(wars, fmt.Sprintf("Война со страной «%s»: %s", enemyName, lead))
	}
	crises := make([]string, 0)
	for _, state := range country.Crises {
		title := state.ID
		steps := 0
		for _, def := range simulation.CrisesCatalog() {
			if def.ID == state.ID {
				title = def.Title
				steps = len(def.Steps)
				break
			}
		}
		crises = append(crises, fmt.Sprintf("«%s» — шаг %d из %d", title, state.Step+1, steps))
	}
	armyTotal := engine.TotalArmyStrength(country.ID)
	armyLimit := engine.ArmyLimit(country.ID)
	armyRegiments := len(engine.CountryArmies(country.ID))
	weariness := country.WarWeariness
	aggression := country.Aggression
	gooseDays := country.GooseDays
	var chatNames []string
	for _, id := range engine.ChatMembers(country.ID) {
		if other := engine.Countries[id]; other != nil {
			chatNames = append(chatNames, other.Name)
		}
	}
	incoming, outgoing := engine.CountryTributes(country.ID)
	var tributeLines []string
	for _, tr := range incoming {
		tributeLines = append(tributeLines, fmt.Sprintf("Вам платят дань: %s — %.1f казны/день (ещё %d дн.)", engineCountryName(engine, tr.From), tr.Daily, tr.DaysLeft))
	}
	for _, tr := range outgoing {
		tributeLines = append(tributeLines, fmt.Sprintf("Вы платите дань: %s — %.1f казны/день (ещё %d дн.)", engineCountryName(engine, tr.To), tr.Daily, tr.DaysLeft))
	}
	headlines := engine.Newspaper(country)
	gui.mu.RUnlock()

	rows := make([]fyne.CanvasObject, 0, 36)
	rows = append(rows, ownerRow(parseHexColor(colorHex, fallbackCountryFill), name))
	meta := "Правление: " + govName
	if archetype != "" {
		meta = "Шаблон: " + archetype + " · " + meta
	}
	rows = append(rows, newText(truncateText(meta, 46), 11, colMuted, false), gap(6))
	rows = append(rows, infoBlock("ПРАВИТЕЛЬ", newText(truncateText(rulerLine, 44), 13, colText, true)), gap(6))

	moodColor := loyaltyColor(mood)
	moodNote := "нейтральное"
	if mood >= 65 {
		moodNote = "+5% к производству и науке"
	} else if mood <= 35 {
		moodNote = "−10% к производству, науке и войску"
	}
	rows = append(rows, infoBlock("НАРОДНОЕ ДОВОЛЬСТВО",
		newText(fmt.Sprintf("%d/100 %s", int(mood+0.5), loyaltyBar(mood)), 14, moodColor, true),
		newText(truncateText(moodNote, 46), 11, colMuted, false),
	), gap(6))

	wearColor := color.Color(colPrimary)
	if weariness >= 40 {
		wearColor = colAccent
	}
	if weariness >= 80 {
		wearColor = colDanger
	}
	armyRows := []fyne.CanvasObject{
		newText(fmt.Sprintf("Полков: %d · солдат: %s / %s", armyRegiments, formatNumber(int(armyTotal+0.5)), formatNumber(armyLimit)), 13, colText, true),
		newText(fmt.Sprintf("Содержание: %.1f казны/день", armyTotal*simulation.ArmyUpkeepPerSoldier), 11, colMuted, false),
		newText(fmt.Sprintf("Бурчание на кухнях: %d/100 — %s", weariness, simulation.KitchenMoodLabel(weariness)), 11, wearColor, false),
	}
	if gooseDays > 0 {
		armyRows = append(armyRows, newText(fmt.Sprintf("Трофейный гусь: ещё %d дн. (+5%% к силе полков, +1 смех/день)", gooseDays), 11, colAccent, false))
	}
	if len(chatNames) > 0 {
		armyRows = append(armyRows, newText(truncateText("Соседский чат против вас: "+strings.Join(chatNames, ", ")+" (99+ сообщений)", 46), 11, colDanger, false))
	}
	for _, line := range tributeLines {
		armyRows = append(armyRows, newText(truncateText(line, 46), 11, colAccent, false))
	}
	if len(chatNames) == 0 && aggression > 0 {
		armyRows = append(armyRows, newText(fmt.Sprintf("Наглость: %d/100", aggression), 11, colMuted, false))
	}
	armyRows = append(armyRows, newText("Наём и приказы — «Дипломатия» (6) → «Войска»", 11, colAccent, false))
	rows = append(rows, infoBlock("ВОЙСКА", armyRows...), gap(6))

	estateRows := make([]fyne.CanvasObject, 0, len(estateLines)+1)
	if len(estateLines) == 0 {
		estateRows = append(estateRows, newText("Сословий нет", 12, colMuted, false))
	}
	for _, line := range estateLines {
		estateRows = append(estateRows, newText(truncateText(line.text, 48), 11, line.color, false))
	}
	rows = append(rows, infoBlock("СОСЛОВИЯ", estateRows...), gap(6))

	conflictRows := make([]fyne.CanvasObject, 0, 5)
	if len(wars) == 0 && len(crises) == 0 {
		conflictRows = append(conflictRows, newText("Мир и спокойствие — войн и кризисов нет.", 12, colMuted, false))
	}
	for _, line := range wars {
		conflictRows = append(conflictRows, newText(truncateText(line, 48), 12, colAccent, false))
	}
	for _, line := range crises {
		conflictRows = append(conflictRows, newText(truncateText(line, 48), 12, colDanger, false))
	}
	rows = append(rows, infoBlock("ВОЙНЫ И КРИЗИСЫ", conflictRows...), gap(6))

	newsRows := make([]fyne.CanvasObject, 0, 4)
	limit := len(headlines)
	if limit > 3 {
		limit = 3
	}
	if limit == 0 {
		newsRows = append(newsRows, newText("Новостей пока нет.", 12, colMuted, false))
	}
	for _, h := range headlines[:limit] {
		newsRows = append(newsRows, wrappedLabel("• "+h))
	}
	rows = append(rows, infoBlock("ВЕСТНИК ДЕРЖАВЫ", newsRows...), gap(8))
	rows = append(rows, newText("Кликните по гексу на карте, чтобы увидеть подробности.", 12, colMuted, false))
	rows = append(rows, newText("Склад и торговля — в окне «Рынок» (клавиша 4).", 12, colMuted, false))
	return rows
}

// updateHexInfo обновляет панель выбранной провинции. Вызывается в UI-потоке.
func (gui *GUIApp) updateHexInfo() {
	if gui.provinceContentBox == nil {
		return
	}
	if gui.selectedTile == nil {
		gui.provinceContentBox.Objects = gui.provinceOverviewRows()
		gui.provinceContentBox.Refresh()
		gui.updateHexActions(nil)
		if gui.hexActionBox != nil {
			gui.hexActionBox.Objects = nil
			gui.hexActionBox.Refresh()
		}
		gui.hexFeedbackLabel.SetText(gui.hexFeedback)
		return
	}

	tile := gui.selectedTile

	// Копируем всё нужное из-под RLock, чтобы не гоняться с тикером.
	gui.mu.RLock()
	engine := gui.game.Engine
	country, hasCountry := engine.Countries[tile.Owner]
	player := engine.Countries[gui.selectedCountry]
	tribe := tile.Tribe
	featureTitle, featureDesc := "", ""
	if tile.Feature != "" {
		if f, ok := simulation.LookupFeature(tile.Feature); ok {
			featureTitle, featureDesc = f.Title, f.Description
		}
	}
	weather := engine.TileWeather(tile.Q, tile.R)
	coastal := engine.World != nil && engine.World.IsCoastal(tile)
	isOwned := tile.Owner == gui.selectedCountry
	woodQty, stoneQty, wheatQty, treasuryQty := 0.0, 0.0, 0.0, 0.0
	if player != nil {
		if res, ok := player.Resources["wood"]; ok {
			woodQty = res.Quantity
		}
		if res, ok := player.Resources["stone"]; ok {
			stoneQty = res.Quantity
		}
		if res, ok := player.Resources["wheat"]; ok {
			wheatQty = res.Quantity
		}
		treasuryQty = player.Treasury
	}
	var (
		tribeName, traitTitle, traitDesc string
		tribePop, attitude               int
		trading                          bool
		armyStrength, tribePower         float64
	)
	if tribe != nil {
		tribeName = tribe.Name
		tribePop = tribe.Population
		traitTitle = simulation.TribeTraitTitle(tribe.Trait)
		traitDesc = simulation.TribeTraitDescription(tribe.Trait)
		attitude = tribe.Attitude[gui.selectedCountry]
		trading = tribe.Trade[gui.selectedCountry]
		armyStrength = engine.ArmyStrength(gui.selectedCountry)
		tribePower = gui.game.Engine.TribePowerFor(gui.selectedCountry, tribe, tile.Terrain)
	}
	logMult := 1.0
	logDist, logReach := 0, 0
	hasCapital := false
	if hasCountry {
		hasCapital = country.HasCapital && country.CapitalQ == tile.Q && country.CapitalR == tile.R
		logMult = engine.LogisticsMultiplier(country, tile)
		logDist = engine.LogisticsDistance(country, tile)
		logReach = simulation.LogisticsReach(country)
	}
	buildings := append([]string(nil), tile.Buildings...)
	var orders []string
	if hasCountry {
		for _, order := range country.Construction {
			if order.TileQ == tile.Q && order.TileR == tile.R {
				name := order.Building
				if bld, ok := simulation.LookupBuilding(order.Building); ok {
					name = bld.Name
				}
				orders = append(orders, fmt.Sprintf("%s (%d дн.)", name, order.DaysLeft))
			}
		}
	}
	landmark := tile.Landmark
	city := tile.City
	isRoad := tile.Road
	terrain := tile.Terrain
	terrainTitle := terrain.Title()
	tilePop := tile.Population
	ownerName := "Нейтральная территория"
	ownerSwatch := color.Color(colMuted)
	if hasCountry {
		ownerName = country.Name
		ownerSwatch = parseHexColor(country.Color, fallbackCountryFill)
	}
	yieldCopy := make(map[string]float64, len(tile.Yield))
	for key, value := range tile.Yield {
		yieldCopy[key] = value
	}
	occupierName := ""
	if tile.Occupier != "" {
		occupierName = tile.Occupier
		if occ := engine.Countries[tile.Occupier]; occ != nil {
			occupierName = occ.Name
		}
	}
	occProgress, occNeed := tile.Occupation, tile.OccupationNeed
	unrest := tile.Unrest
	formerOwnerName := ""
	if tile.FormerOwner != "" {
		formerOwnerName = tile.FormerOwner
		if former := engine.Countries[tile.FormerOwner]; former != nil {
			formerOwnerName = former.Name
		}
	}
	type tileArmyInfo struct {
		name, ownerName  string
		strength, morale float64
		moving, isPlayer bool
	}
	var tileArmies []tileArmyInfo
	for _, a := range engine.Armies {
		if a == nil || a.Strength < 1 || a.Q != tile.Q || a.R != tile.R {
			continue
		}
		info := tileArmyInfo{name: a.Name, strength: a.Strength, morale: a.Morale, moving: a.Moving, isPlayer: a.Owner == gui.selectedCountry}
		if owner := engine.Countries[a.Owner]; owner != nil {
			info.ownerName = owner.Name
		} else {
			info.ownerName = "—"
		}
		tileArmies = append(tileArmies, info)
	}
	gui.mu.RUnlock()

	setContent := func(rows []fyne.CanvasObject) {
		gui.provinceContentBox.Objects = rows
		gui.provinceContentBox.Refresh()
	}

	// Море: ничьи воды, здесь нельзя строить и воевать.
	if terrain == simulation.TerrainSea {
		lines := []fyne.CanvasObject{
			ownerRow(color.NRGBA{R: 0x46, G: 0x8f, B: 0xd8, A: 0xff}, "Море"),
			gap(4),
			infoBlock("МОРЕ",
				wrappedLabel("Ничейные воды: страны и племена здесь не живут."),
				wrappedLabel("На прибрежном гексе можно построить порт — он ловит рыбу и даёт +3% к торговле за уровень."),
			),
		}
		if weather != "" {
			lines = append(lines, gap(6), infoBlock("ПОГОДА", newText(weather, 12, colAccent, false)))
		}
		lines = append(lines, gap(6), newText("Кликните по гексу суши, чтобы управлять провинцией.", 12, colMuted, false))
		setContent(lines)
		gui.updateHexActions(nil)
		if gui.hexActionBox != nil {
			gui.hexActionBox.Objects = nil
			gui.hexActionBox.Refresh()
		}
		gui.hexFeedbackLabel.SetText(gui.hexFeedback)
		return
	}

	// Гекс с племенем.
	if tribe != nil {
		rows := []fyne.CanvasObject{
			ownerRow(tribeTint, tribeName),
			newText("Население: "+formatNumber(tribePop), 12, colMuted, false),
			gap(6),
			infoBlock("ХАРАКТЕР ПЛЕМЕНИ",
				newText(traitTitle, 14, colText, true),
				wrappedLabel(traitDesc),
			),
			gap(6),
			infoBlock("ОТНОШЕНИЯ И ТОРГОВЛЯ",
				newText("Отношение к вам: "+formatAttitude(attitude), 12, colText, false),
				newText(func() string {
					if trading {
						return "Торговля: " + formatYieldList(yieldCopy) + " в день"
					}
					return "Торговля: нет"
				}(), 12, colMuted, false),
				newText(func() string {
					if attitude >= simulation.JoinMinAttitude {
						return "Племя готово присоединиться!"
					}
					return fmt.Sprintf("Присоединить: отношение ≥ %d", simulation.JoinMinAttitude)
				}(), 12, colAccent, false),
				newText(fmt.Sprintf("Выкуп: договор + отношение ≥ %d", simulation.BuyoutMinAttitude), 12, colMuted, false),
			),
			gap(6),
			infoBlock("СИЛЫ",
				newText(fmt.Sprintf("Ополчение: %d · сила племени: %d",
					int(math.Round(armyStrength)), int(math.Round(tribePower))), 12, colText, false),
				wrappedLabel(simulation.WarAssessment(armyStrength, tribePower)),
			),
			gap(6),
		}
		envRows := []fyne.CanvasObject{newText("Местность: "+terrainTitle, 12, colMuted, false)}
		if featureTitle != "" {
			envRows = append(envRows, wrappedLabel("Чудо природы: «"+featureTitle+"» — "+featureDesc))
		}
		if coastal {
			envRows = append(envRows, newText("Берег моря: после присоединения здесь можно построить порт", 12, colMuted, false))
		}
		if weather != "" {
			envRows = append(envRows, newText("Погода: "+weather, 12, colAccent, false))
		}
		rows = append(rows, infoBlock("МЕСТНОСТЬ", envRows...))
		setContent(rows)
		gui.updateHexActions(tribe)
		gui.hexFeedbackLabel.SetText(gui.hexFeedback)
		return
	}

	// Гекс страны или нейтральная земля.
	title := terrainTitle
	if featureTitle != "" {
		title += " · " + featureTitle
	}
	rows := []fyne.CanvasObject{newText(truncateText(title, 42), 19, colText, true)}
	if featureDesc != "" {
		rows = append(rows, wrappedLabel(featureDesc))
	}
	rows = append(rows, gap(6))

	// Местность и владелец.
	ownerLines := []fyne.CanvasObject{
		ownerRow(ownerSwatch, ownerName),
		newText("Население: "+formatNumber(tilePop), 12, colMuted, false),
		newText("Местность: "+terrainTitle, 12, colMuted, false),
	}
	if coastal {
		ownerLines = append(ownerLines, newText("Берег моря: можно построить порт", 12, colMuted, false))
	}
	if weather != "" {
		ownerLines = append(ownerLines, newText("Погода: "+weather, 12, colAccent, false))
	}
	if landmark != "" {
		ownerLines = append(ownerLines, newText("Памятное место: «"+landmark+"» (+10% дохода)", 12, colAccent, false))
	}
	rows = append(rows, infoBlock("МЕСТНОСТЬ И ВЛАДЕЛЕЦ", ownerLines...), gap(6))

	// Войска на гексе и оккупация.
	if occupierName != "" || len(tileArmies) > 0 {
		warLines := make([]fyne.CanvasObject, 0, len(tileArmies)+4)
		if occupierName != "" {
			warLines = append(warLines,
				newText("Оккупирован страной «"+occupierName+"»", 12, colDanger, true),
				newText(fmt.Sprintf("Закрепление: %d из %d дн. (идёт, пока полк оккупанта стоит на гексе)", occProgress, occNeed), 12, colAccent, false),
			)
			if isOwned {
				warLines = append(warLines, wrappedLabel("Вражеская оккупация: гекс не приносит вам дохода. Введите на него свой полк без боя — оккупация снимется сразу."))
			} else {
				warLines = append(warLines, wrappedLabel("Закреплённый гекс станет вашим; незакреплённую оккупацию снимет полк владельца."))
			}
		}
		for _, info := range tileArmies {
			line := fmt.Sprintf("• %s (%s): %d чел., мораль %d", info.name, info.ownerName, int(info.strength+0.5), int(info.morale+0.5))
			if info.moving {
				line += " · в пути"
			}
			if info.isPlayer {
				warLines = append(warLines, newText(truncateText(line, 52), 12, colPrimary, false))
			} else {
				warLines = append(warLines, newText(truncateText(line, 52), 12, colDanger, false))
			}
		}
		rows = append(rows, infoBlock("ВОЙСКА И ОККУПАЦИЯ", warLines...), gap(6))
	}

	// Обида закреплённого гекса: события, штраф к доходу и ярмарка с шашлыком.
	if unrest > 0 {
		unrestColor := color.Color(colAccent)
		if unrest >= 70 {
			unrestColor = colDanger
		}
		loss := int(float64(unrest) / 2)
		unrestLines := []fyne.CanvasObject{
			newText(fmt.Sprintf("Обида гекса: %d/100", unrest), 13, unrestColor, true),
			wrappedLabel(simulation.UnrestMood(unrest)),
			newText(fmt.Sprintf("Доход гекса: −%d%% (работают спустя рукава)", loss), 12, colMuted, false),
		}
		if formerOwnerName != "" {
			unrestLines = append(unrestLines, newText("Помнит прежнего владельца: «"+formerOwnerName+"»", 11, colMuted, false))
		}
		unrestLines = append(unrestLines, wrappedLabel("Гарнизон на гексе успокаивает его на 2 в день. При обиде 100 без гарнизона гекс вернётся прежнему владельцу."))
		if isOwned {
			q, r := tile.Q, tile.R
			unrestLines = append(unrestLines, newText(fmt.Sprintf("Ярмарка: %d казны + %d пшеницы, обида −%d, +2 смеха",
				int(simulation.FairTreasuryCost), int(simulation.FairWheatCost), simulation.FairUnrestRelief), 11, colMuted, false))
			fairBtn := widget.NewButton("Ярмарка с шашлыком", func() {
				gui.mu.Lock()
				err := gui.game.Engine.HoldFair(gui.selectedCountry, q, r)
				gui.mu.Unlock()
				if err != nil {
					gui.hexFeedback = "! " + err.Error()
				} else {
					gui.hexFeedback = "✓ Шашлык всё уладил: староста обещал подумать до пятницы"
				}
				gui.updateHexInfo()
				gui.refreshDynamic()
			})
			fairBtn.Importance = widget.HighImportance
			if treasuryQty+1e-9 < simulation.FairTreasuryCost || wheatQty+1e-9 < simulation.FairWheatCost {
				fairBtn.Disable()
			}
			unrestLines = append(unrestLines, container.NewGridWrap(fyne.NewSize(240, 34), fairBtn))
		}
		rows = append(rows, infoBlock("ОБИДА ГЕКСА", unrestLines...), gap(6))
	}

	// Город, столица, логистика и дорога.
	var cityLines []fyne.CanvasObject
	if city > 0 {
		cityLines = append(cityLines, newText(
			fmt.Sprintf("Город: %s (уровень %d, +%g казны/день)", simulation.CityLevelTitle(city), city, 0.25*float64(city)),
			12, colPrimary, true))
	} else {
		cityLines = append(cityLines, newText("Города нет — население гекса меньше 2000.", 12, colMuted, false))
	}
	if hasCapital {
		cityLines = append(cityLines, newText("Столица страны", 12, colAccent, true))
	}
	if hasCountry {
		cityLines = append(cityLines, newText(
			fmt.Sprintf("Логистика: %d%% (путь %d, радиус снабжения %d)", int(logMult*100+0.5), logDist, logReach),
			12, colText, false))
	}
	if isRoad {
		cityLines = append(cityLines, newText("Дорога проложена: +10% к доходу, путь короче на 2", 12, colPrimary, false))
	} else if isOwned {
		cityLines = append(cityLines, newText(fmt.Sprintf("Дороги нет (стоит %d дерева и %d камня)", int(simulation.RoadWoodCost), int(simulation.RoadStoneCost)), 12, colMuted, false))
	}
	rows = append(rows, infoBlock("ГОРОД И ЛОГИСТИКА", cityLines...), gap(6))

	// Здания и стройка.
	buildingLines := make([]fyne.CanvasObject, 0, len(buildings)+3)
	if len(buildings) == 0 {
		buildingLines = append(buildingLines, newText("Зданий пока нет.", 12, colMuted, false))
	}
	for _, id := range buildings {
		name := id
		level := 0
		if bld, ok := simulation.LookupBuilding(id); ok {
			name = bld.Name
			level = bld.Level
		}
		line := "• " + name
		if level >= 2 {
			line += fmt.Sprintf(" (уровень %d)", level)
		}
		buildingLines = append(buildingLines, newText(line, 12, colText, false))
	}
	if len(orders) > 0 {
		buildingLines = append(buildingLines, gap(2), wrappedLabel("Стройка: "+strings.Join(orders, ", ")))
		q, r := tile.Q, tile.R
		cancelBtn := widget.NewButton("Отменить стройку на гексе", func() {
			gui.mu.Lock()
			err := gui.game.Engine.CancelConstructionAt(gui.selectedCountry, q, r)
			gui.mu.Unlock()
			if err != nil {
				gui.hexFeedback = "! " + err.Error()
			} else {
				gui.hexFeedback = "✓ Стройка на гексе отменена"
			}
			gui.updateHexInfo()
			gui.refreshDynamic()
		})
		cancelBtn.Importance = widget.MediumImportance
		buildingLines = append(buildingLines, container.NewGridWrap(fyne.NewSize(240, 32), cancelBtn))
	}
	rows = append(rows, infoBlock("ЗДАНИЯ И СТРОЙКА", buildingLines...), gap(6))

	// Доход в день.
	keys := make([]string, 0, len(yieldCopy))
	for key := range yieldCopy {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	yieldLines := make([]fyne.CanvasObject, 0, len(keys)+1)
	if len(keys) == 0 {
		yieldLines = append(yieldLines, newText("Нет дохода.", 12, colMuted, false))
	}
	for _, key := range keys {
		yieldLines = append(yieldLines, newText(fmt.Sprintf("• %s: +%g", simulation.ResourceTitle(key), yieldCopy[key]), 12, colText, false))
	}
	rows = append(rows, infoBlock("ДОХОД В ДЕНЬ", yieldLines...))
	setContent(rows)

	// На своём гексе показываем кнопки «Построить...» и «Дорога».
	gui.updateHexActions(nil)
	if gui.hexActionBox != nil {
		if isOwned {
			if gui.hexRoadBtn != nil {
				if isRoad {
					gui.hexRoadBtn.SetText("Дорога проложена")
					gui.hexRoadBtn.Disable()
				} else {
					gui.hexRoadBtn.SetText(fmt.Sprintf("Дорога (%dд/%dк)", int(simulation.RoadWoodCost), int(simulation.RoadStoneCost)))
					if woodQty+1e-9 >= simulation.RoadWoodCost && stoneQty+1e-9 >= simulation.RoadStoneCost {
						gui.hexRoadBtn.Enable()
					} else {
						gui.hexRoadBtn.Disable()
					}
				}
			}
			objects := []fyne.CanvasObject{gui.hexBuildWrap}
			if gui.hexRoadWrap != nil {
				objects = append(objects, gui.hexRoadWrap)
			}
			gui.hexActionBox.Objects = objects
		} else {
			gui.hexActionBox.Objects = nil
		}
		gui.hexActionBox.Refresh()
	}
	gui.hexFeedbackLabel.SetText(gui.hexFeedback)
}

// runRoadAction прокладывает дорогу на выбранном своём гексе.
func (gui *GUIApp) runRoadAction() {
	tile := gui.selectedTile
	if tile == nil {
		return
	}
	gui.mu.Lock()
	err := gui.game.Engine.BuildRoad(gui.selectedCountry, tile.Q, tile.R)
	gui.mu.Unlock()
	if err != nil {
		gui.hexFeedback = "! " + err.Error()
	} else {
		gui.hexFeedback = fmt.Sprintf("✓ Проложена дорога на гексе (%d; %d)", tile.Q, tile.R)
	}
	gui.rebuildHexMap()
	gui.updateHexInfo()
	gui.refreshDynamic()
}

var buildingCategories = []struct {
	ID    string
	Title string
}{
	{"extract", "ДОБЫЧА, СЕЛЬСКОЕ ХОЗЯЙСТВО И ПОРТ"},
	{"process", "ПЕРЕРАБОТКА И РЕМЁСЛА"},
	{"industry", "ТЯЖЁЛАЯ ПРОМЫШЛЕННОСТЬ"},
}

func buildingCategory(id string) string {
	switch id {
	case "logging", "farm", "ranch", "mine", "coal_mine", "quarry", "fishery", "salt_pans", "oil_derrick", "port":
		return "extract"
	case "steel_mill", "machine_works":
		return "industry"
	default:
		return "process"
	}
}

// showBuildDialog открывает список построек для выбранного своего гекса:
// очередь строительства с отменой, поиск, фильтр доступности и подсветка
// нехватающих ресурсов.
func (gui *GUIApp) showBuildDialog() {
	tile := gui.selectedTile
	if tile == nil || tile.Owner != gui.selectedCountry {
		return
	}

	query := ""
	filter := "Все"
	statusText := newText("", 12, colAccent, false)
	rowsBox := container.NewVBox()
	queueBox := container.NewVBox()
	var rebuild func()

	rebuild = func() {
		gui.mu.RLock()
		engine := gui.game.Engine
		era := simulation.EraStone
		stock := map[string]float64{}
		var orders []simulation.ConstructionOrder
		if country, ok := engine.Countries[gui.selectedCountry]; ok {
			era = country.Era
			for key, res := range country.Resources {
				stock[key] = res.Quantity
			}
			orders = append(orders, country.Construction...)
		}
		existing := append([]string(nil), tile.Buildings...)
		coastal := engine.World != nil && engine.World.IsCoastal(tile)
		gui.mu.RUnlock()

		// ----- Очередь строительства -----
		queueRows := make([]fyne.CanvasObject, 0, len(orders)+1)
		if len(orders) == 0 {
			queueRows = append(queueRows, newText("Очередь строительства пуста.", 12, colMuted, false))
		}
		shownOrders := len(orders)
		if shownOrders > 4 {
			shownOrders = 4
		}
		for i := 0; i < shownOrders; i++ {
			order := orders[i]
			idx := i
			name := order.Building
			if bld, ok := simulation.LookupBuilding(order.Building); ok {
				name = bld.Name
			}
			btn := widget.NewButton("Отменить", func() {
				gui.mu.Lock()
				err := gui.game.Engine.CancelConstruction(gui.selectedCountry, idx)
				gui.mu.Unlock()
				if err != nil {
					statusText.Text = "! " + err.Error()
				} else {
					statusText.Text = "✓ Заказ отменён: " + name
				}
				statusText.Refresh()
				gui.hexFeedback = statusText.Text
				gui.updateHexInfo()
				gui.refreshDynamic()
				if rebuild != nil {
					rebuild()
				}
			})
			btn.Importance = widget.MediumImportance
			left := newText(fmt.Sprintf("%d. %s · (%d; %d) · осталось %d дн.", i+1, name, order.TileQ, order.TileR, order.DaysLeft), 12, colText, false)
			row := container.NewBorder(nil, nil, nil, container.NewGridWrap(fyne.NewSize(104, 30), btn), left)
			queueRows = append(queueRows, row)
		}
		if len(orders) > shownOrders {
			queueRows = append(queueRows, newText(fmt.Sprintf("… и ещё %d заказов в очереди.", len(orders)-shownOrders), 11, colMuted, false))
		}
		queueBox.Objects = queueRows
		queueBox.Refresh()

		affordable := func(cost map[string]float64) bool {
			for key, amount := range cost {
				if stock[key]+1e-9 < amount {
					return false
				}
			}
			return true
		}
		q := strings.ToLower(strings.TrimSpace(query))
		matchesQuery := func(parts ...string) bool {
			if q == "" {
				return true
			}
			hay := strings.ToLower(strings.Join(parts, " "))
			return strings.Contains(hay, q)
		}
		filterOK := func(available bool) bool {
			switch filter {
			case "Доступные сейчас":
				return available
			case "Откроются позже":
				return !available
			default:
				return true
			}
		}
		countOnTile := func(baseID string) int {
			n := 0
			for _, id := range existing {
				if id == baseID || strings.HasPrefix(id, baseID+"_ii") || strings.HasPrefix(id, baseID+"_iii") {
					n++
				}
			}
			return n
		}

		makeRow := func(bld gamedata.Building, btnLabel, extra string, enabled bool, action func() error) fyne.CanvasObject {
			btn := widget.NewButton(btnLabel, func() {
				gui.mu.Lock()
				err := action()
				gui.mu.Unlock()
				if err != nil {
					statusText.Text = "! " + err.Error()
				} else {
					statusText.Text = "✓ " + btnLabel + ": " + bld.Name
				}
				statusText.Refresh()
				gui.hexFeedback = statusText.Text
				gui.updateTileAfterBuild()
				if rebuild != nil {
					rebuild()
				}
			})
			if enabled {
				btn.Importance = widget.HighImportance
			} else {
				btn.Disable()
			}

			lines := []fyne.CanvasObject{
				newText(bld.Name, 15, colText, true),
			}
			if extra != "" {
				lines = append(lines, newText(truncateText(extra, 92), 11, colAccent, false))
			}
			lines = append(lines, newText(truncateText(bld.Description, 92), 12, colMuted, false))

			costColor := color.Color(colMuted)
			if !affordable(bld.Cost) {
				costColor = colDanger
			}
			lines = append(lines, newText(truncateText("Стоимость: "+formatGoodsMap(bld.Cost)+fmt.Sprintf(" · %d дн.", bld.BuildDays), 92), 12, costColor, false))

			if len(bld.Cost) > 0 {
				costKeys := make([]string, 0, len(bld.Cost))
				for key := range bld.Cost {
					costKeys = append(costKeys, key)
				}
				sort.Strings(costKeys)
				parts := make([]string, 0, len(costKeys))
				short := false
				for _, key := range costKeys {
					have := int(stock[key])
					need := int(bld.Cost[key] + 0.5)
					if float64(have)+1e-9 < bld.Cost[key] {
						short = true
					}
					parts = append(parts, fmt.Sprintf("%s: %d / %d", simulation.ResourceTitle(key), have, need))
				}
				stockColor := color.Color(colMuted)
				if short {
					stockColor = colDanger
				}
				lines = append(lines, newText(truncateText("На складе (есть / нужно): "+strings.Join(parts, " · "), 92), 11, stockColor, false))
			}
			if len(bld.Inputs) > 0 {
				lines = append(lines, newText(truncateText("Потребляет: "+formatGoodsMap(bld.Inputs)+" → "+formatGoodsMap(bld.Outputs)+" в день", 92), 11, colMuted, false))
			} else {
				lines = append(lines, newText(truncateText("Производит: "+formatGoodsMap(bld.Outputs)+" в день", 92), 11, colMuted, false))
			}
			row := container.NewBorder(
				nil, nil, nil,
				container.NewCenter(container.NewGridWrap(fyne.NewSize(132, 36), btn)),
				container.NewVBox(lines...),
			)
			return newStyledPanel(row, colBackground, colBorder, 8)
		}

		rows := make([]fyne.CanvasObject, 0, 64)

		// Улучшения уже построенных зданий.
		upgradeRows := make([]fyne.CanvasObject, 0)
		for _, id := range existing {
			current, ok := simulation.LookupBuilding(id)
			if !ok || current.UpgradeTo == "" {
				continue
			}
			next, ok := simulation.LookupBuilding(current.UpgradeTo)
			if !ok {
				continue
			}
			available := simulation.BuildingAvailable(next, era)
			if !filterOK(available) || !matchesQuery(current.Name, next.Name, next.Description) {
				continue
			}
			extra := fmt.Sprintf("Улучшение: %s → %s", current.Name, next.Name)
			if !available {
				extra += " · откроется в эпоху: " + simulation.BuildingMinEra(next).String()
			}
			upgradeRows = append(upgradeRows, makeRow(next, "Улучшить", extra, available && affordable(next.Cost), func() error {
				return gui.game.Engine.QueueUpgrade(gui.selectedCountry, tile.Q, tile.R, next.ID)
			}), gap(6))
		}
		if len(upgradeRows) > 0 {
			rows = append(rows, newText("УЛУЧШЕНИЯ НА ЭТОМ ГЕКСЕ", 11, colPrimary, true), gap(4))
			rows = append(rows, upgradeRows...)
			rows = append(rows, gap(8))
		}

		// Новые базовые постройки по отраслям.
		baseByCategory := map[string][]gamedata.Building{}
		for _, b := range simulation.Buildings() {
			if b.Level > 1 {
				continue
			}
			available := simulation.BuildingAvailable(b, era)
			if !filterOK(available) || !matchesQuery(b.Name, b.Description) {
				continue
			}
			baseByCategory[buildingCategory(b.ID)] = append(baseByCategory[buildingCategory(b.ID)], b)
		}
		for _, cat := range buildingCategories {
			buildings := baseByCategory[cat.ID]
			if len(buildings) == 0 {
				continue
			}
			rows = append(rows, newText(cat.Title, 11, colPrimary, true), gap(4))
			for _, building := range buildings {
				bld := building
				available := simulation.BuildingAvailable(bld, era)
				extra := ""
				enabled := available && affordable(bld.Cost)
				if cnt := countOnTile(bld.ID); cnt > 0 {
					extra = fmt.Sprintf("На гексе уже есть: %d", cnt)
				}
				if !available {
					extra = "Откроется в эпоху: " + simulation.BuildingMinEra(bld).String()
				}
				if bld.ID == "port" && !coastal {
					extra = "Только на берегу моря (нужен прибрежный гекс)"
					enabled = false
				}
				rows = append(rows, makeRow(bld, "Построить", extra, enabled, func() error {
					return gui.game.Engine.QueueBuilding(gui.selectedCountry, tile.Q, tile.R, bld.ID)
				}), gap(6))
			}
			rows = append(rows, gap(6))
		}
		if len(rows) == 0 {
			rows = append(rows, newText("По этим условиям построек нет — измените поиск или фильтр.", 13, colMuted, false))
		}
		rowsBox.Objects = rows
		rowsBox.Refresh()
	}

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Поиск постройки...")
	searchEntry.OnChanged = func(value string) {
		query = value
		if rebuild != nil {
			rebuild()
		}
	}
	filterSelect := widget.NewSelect([]string{"Все", "Доступные сейчас", "Откроются позже"}, func(value string) {
		filter = value
		if rebuild != nil {
			rebuild()
		}
	})
	filterSelect.Selected = filter

	queuePanel := newStyledPanel(container.NewVBox(
		newText("ОЧЕРЕДЬ СТРОИТЕЛЬСТВА", 10, colPrimary, true),
		queueBox,
	), colSurface, colBorder, 8)
	controls := container.NewHBox(
		newText("Поиск:", 12, colMuted, false),
		container.NewGridWrap(fyne.NewSize(240, 36), searchEntry),
		gapW(8),
		newText("Показать:", 12, colMuted, false),
		container.NewGridWrap(fyne.NewSize(190, 36), filterSelect),
	)
	top := container.NewVBox(statusText, gap(4), queuePanel, gap(4), controls, gap(2))
	content := container.NewBorder(top, nil, nil, nil, container.NewVScroll(rowsBox))
	title := fmt.Sprintf("Постройки на гексе (%d; %d)", tile.Q, tile.R)
	dlg := dialog.NewCustom(title, "Закрыть", content, gui.window)
	dlg.Resize(fyne.NewSize(800, 740))
	rebuild()
	dlg.Show()
}

// updateTileAfterBuild обновляет панель провинции и карту после заказа/отмены.
func (gui *GUIApp) updateTileAfterBuild() {
	gui.updateHexInfo()
	gui.rebuildHexMap()
	gui.refreshDynamic()
}

func formatGoodsMap(values map[string]float64) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s %g", simulation.ResourceTitle(key), values[key]))
	}
	return strings.Join(parts, ", ")
}

// updateHexActions показывает/прячет кнопки действий с племенем и
// включает только доступные действия.
func (gui *GUIApp) updateHexActions(tribe *simulation.Tribe) {
	if gui.hexActionBox == nil {
		return
	}
	if tribe == nil {
		if len(gui.hexActionBox.Objects) > 0 {
			gui.hexActionBox.Objects = nil
			gui.hexActionBox.Refresh()
		}
		return
	}
	if len(gui.hexActionBox.Objects) == 0 {
		gui.hexActionBox.Objects = gui.hexActionObjects
		gui.hexActionBox.Refresh()
	}

	gui.mu.RLock()
	attitude := tribe.Attitude[gui.selectedCountry]
	trading := tribe.Trade[gui.selectedCountry]
	giftCost := simulation.GiftCost(tribe)
	gui.mu.RUnlock()

	gui.hexGiftBtn.SetText(fmt.Sprintf("Подарок · %d пш.", int(giftCost)))
	setEnabled := func(btn *widget.Button, on bool) {
		if on {
			btn.Enable()
		} else {
			btn.Disable()
		}
	}
	setEnabled(gui.hexGiftBtn, attitude < simulation.MaxAttitude)

	if trading {
		gui.hexTradeBtn.SetText("Торговля идёт")
		gui.hexTradeBtn.Disable()
	} else {
		gui.hexTradeBtn.SetText("Торговый договор")
		setEnabled(gui.hexTradeBtn, attitude >= simulation.TradeMinAttitude)
	}

	setEnabled(gui.hexBuyoutBtn, trading && attitude >= simulation.BuyoutMinAttitude)
	setEnabled(gui.hexAnnexBtn, attitude >= simulation.JoinMinAttitude)
}

// runTribeAction выполняет действие с выбранным племенем и показывает результат.
func (gui *GUIApp) runTribeAction(action func(*simulation.Engine, string, int, int) error, successMsg string) {
	tile := gui.selectedTile
	if tile == nil {
		return
	}

	gui.mu.Lock()
	err := action(gui.game.Engine, gui.selectedCountry, tile.Q, tile.R)
	annexed := err == nil && tile.Owner != "" && tile.Tribe == nil
	gui.mu.Unlock()

	if err != nil {
		gui.hexFeedback = "! " + err.Error()
	} else {
		gui.hexFeedback = "✓ " + successMsg
	}
	if annexed {
		gui.rebuildHexMap()
	}
	gui.updateHexInfo()
	gui.refreshDynamic()
}

// confirmAttack спрашивает подтверждение и запускает нападение на племя.
func (gui *GUIApp) confirmAttack() {
	tile := gui.selectedTile
	if tile == nil || tile.Tribe == nil {
		return
	}
	gui.mu.RLock()
	tribeName := tile.Tribe.Name
	gui.mu.RUnlock()

	confirm := dialog.NewConfirm(
		"Начать войну?",
		fmt.Sprintf("Напасть на племя «%s»? Погибнут люди с обеих сторон, а при поражении племя станет враждебным.", tribeName),
		func(confirmed bool) {
			if confirmed {
				gui.attackSelectedTribe()
			}
		},
		gui.window,
	)
	confirm.SetConfirmText("Атаковать")
	confirm.SetConfirmImportance(widget.DangerImportance)
	confirm.Show()
}

// attackSelectedTribe выполняет нападение на выбранное племя и показывает итог.
func (gui *GUIApp) attackSelectedTribe() {
	tile := gui.selectedTile
	if tile == nil || tile.Tribe == nil {
		return
	}

	gui.mu.Lock()
	result, err := gui.game.Engine.AttackTribe(gui.selectedCountry, tile.Q, tile.R)
	gui.mu.Unlock()

	if err != nil {
		gui.hexFeedback = "! " + err.Error()
		gui.updateHexInfo()
		return
	}
	if result.Victory {
		gui.hexFeedback = "✓ Победа! Гекс присоединён"
		gui.rebuildHexMap()
	} else {
		gui.hexFeedback = "! Поражение"
	}
	gui.updateHexInfo()
	gui.refreshDynamic()
	dialog.ShowInformation("Исход битвы", warResultText(result), gui.window)
}

func warResultText(r simulation.WarResult) string {
	header := fmt.Sprintf("Ваши силы: %d · силы племени: %d\nПотери страны: %s\nПогибло в племени: %s",
		int(math.Round(r.ArmyStrength)), int(math.Round(r.TribeStrength)),
		formatNumber(r.CountryLosses), formatNumber(r.TribeLosses))
	if r.Victory {
		text := "Победа!\n" + header + "\nВ страну вошло: " + formatNumber(r.Joined) + " жителей"
		if len(r.Loot) > 0 {
			text += "\nТрофеи: " + formatGoodsMap(r.Loot)
		}
		return text
	}
	return "Поражение.\n" + header + "\nПлемя стало враждебным."
}

// formatYieldList — список доходов гекса строкой: «Уголь +1, Железо +1».
func formatYieldList(yield map[string]float64) string {
	keys := make([]string, 0, len(yield))
	for key := range yield {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return "ничего"
	}
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s +%g", simulation.ResourceTitle(key), yield[key]))
	}
	return strings.Join(parts, ", ")
}

// formatDate переводит номер дня симуляции в дату (12 месяцев по 30 дней).
func formatDate(days int) string {
	year := 1000 + days/360
	month := (days/30)%12 + 1
	day := days%30 + 1
	months := []string{
		"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря",
	}
	return fmt.Sprintf("%d %s %d г", day, months[month-1], year)
}
