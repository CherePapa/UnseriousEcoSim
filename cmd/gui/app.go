package gui

import (
	"fmt"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/simulation"
	"github.com/CherePapa/EcoSim/internal/storage"
)

const (
	minSpeed = 1
	maxSpeed = 5
)

func (gui *GUIApp) showCountrySelectPage() {
	gui.clearGameScreenRefs()

	// Каждый новый выбор страны — новый случайный мир (или тот же при -seed).
	gui.selectedCountry = ""
	gui.selectedCountryName = ""
	gui.mu.Lock()
	engine := gui.game.NewEngine()
	gui.mu.Unlock()

	ids := engine.CountryIDs()
	countries := make([]*simulation.Country, 0, len(ids))
	for _, id := range ids {
		countries = append(countries, engine.Countries[id])
	}

	var cardRects []*canvas.Rectangle
	var playBtn *widget.Button

	selectCountry := func(country *simulation.Country, rect *canvas.Rectangle) {
		gui.selectedCountry = country.ID
		gui.selectedCountryName = country.Name
		for _, r := range cardRects {
			r.FillColor = colSurface
			r.StrokeColor = colBorder
			r.StrokeWidth = 1
			r.Refresh()
		}
		rect.FillColor = colSurfaceHi
		rect.StrokeColor = colAccent
		rect.StrokeWidth = 2
		rect.Refresh()
		if playBtn != nil {
			playBtn.Enable()
		}
	}

	cards := make([]fyne.CanvasObject, 0, len(countries))
	for _, country := range countries {
		rect := canvas.NewRectangle(colSurface)
		rect.CornerRadius = 16
		rect.StrokeColor = colBorder
		rect.StrokeWidth = 1

		// Прозрачная кнопка поверх карточки ловит клик по всей её площади.
		overlay := widget.NewButton("", func(c *simulation.Country, r *canvas.Rectangle) func() {
			return func() { selectCountry(c, r) }
		}(country, rect))
		overlay.Importance = widget.LowImportance

		card := container.NewStack(
			rect,
			container.NewPadded(countryCardContent(country)),
			overlay,
		)
		cardRects = append(cardRects, rect)
		cards = append(cards, container.NewGridWrap(fyne.NewSize(356, 318), card))
	}

	title := newText("Выберите страну", 32, colText, true)
	subtitle := newText("Мир сгенерирован случайно: 22 державы, остальными управляет ИИ", 14, colMuted, false)

	backBtn := widget.NewButtonWithIcon("Назад", theme.NavigateBackIcon(), func() {
		gui.showStartPage()
	})
	playBtn = widget.NewButtonWithIcon("Играть", theme.MediaPlayIcon(), func() {
		if gui.selectedCountry == "" {
			return
		}
		gui.startGameWithCountry()
	})
	playBtn.Importance = widget.HighImportance
	playBtn.Disable()

	nav := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(160, 44), backBtn),
		gapW(12),
		container.NewGridWrap(fyne.NewSize(220, 44), playBtn),
	)

	// 22 страны не помещаются в ряд — прокручиваемая сетка по 3 в строку.
	grid := container.NewGridWithColumns(3, cards...)
	countryList := container.NewGridWrap(fyne.NewSize(1092, 480), container.NewVScroll(grid))

	content := container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(container.NewVBox(
			container.NewCenter(title),
			container.NewCenter(subtitle),
			gap(14),
			container.NewCenter(countryList),
			gap(14),
			container.NewCenter(nav),
		)),
		layout.NewSpacer(),
	)

	gui.window.SetContent(container.NewStack(
		canvas.NewRectangle(colBackground),
		container.NewPadded(content),
	))
}

// countryCardContent — содержимое карточки страны на экране выбора.
func countryCardContent(country *simulation.Country) fyne.CanvasObject {
	badgeColor := parseHexColor(country.Color, fallbackCountryFill)
	swatch := canvas.NewCircle(badgeColor)
	badge := container.NewStack(
		container.NewGridWrap(fyne.NewSize(48, 48), swatch),
		container.NewCenter(newText(firstLetter(country.Name), 20, colBackground, true)),
	)

	name := newText(country.Name, 22, colText, true)
	code := country.ID
	if country.Archetype != "" {
		code += " · " + country.Archetype
	}
	codeText := newText(code, 11, colMuted, true)
	header := container.NewHBox(badge, gapW(4), container.NewVBox(layout.NewSpacer(), name, codeText, layout.NewSpacer()))

	statRow := func(label, value string) fyne.CanvasObject {
		return container.NewHBox(
			newText(label, 13, colMuted, false),
			layout.NewSpacer(),
			newText(value, 13, colText, true),
		)
	}

	rows := []fyne.CanvasObject{
		header,
		gap(10),
		statRow("Население", formatNumber(country.Population)),
		statRow("Доход", formatNumber(int(country.GDP))),
		gap(6),
		newText("СТАРТОВЫЙ СКЛАД", 11, colPrimary, true),
	}

	keys := make([]string, 0, len(country.Resources))
	for key := range country.Resources {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		res := country.Resources[key]
		rows = append(rows, statRow(res.Name, formatNumber(int(res.Quantity))))
	}

	return container.NewVBox(rows...)
}

// showLoadPage показывает список сохранений с метаданными и удалением.
func (gui *GUIApp) showLoadPage() {
	gui.clearGameScreenRefs()

	metas, err := gui.game.Storage.ListSaveInfos()
	rows := make([]fyne.CanvasObject, 0, len(metas)+2)
	if err != nil {
		rows = append(rows, newText("Не удалось прочитать сохранения: "+err.Error(), 13, colDanger, false))
	} else if len(metas) == 0 {
		rows = append(rows, newText("Сохранений пока нет — начните новую игру и нажмите «Сохранить».", 14, colMuted, false))
	}
	for _, meta := range metas {
		m := meta
		title := m.FileName
		if strings.EqualFold(m.FileName, "ecosim_autosave.json") {
			title = "Автосохранение"
		}
		if !m.SavedAt.IsZero() {
			title = m.SavedAt.Local().Format("02.01.2006 · 15:04") + "  ·  " + title
		}
		subtitle := "не удалось прочитать данные сохранения"
		if m.Valid {
			countryName := m.PlayerName
			if countryName == "" {
				countryName = m.PlayerCountry
			}
			if countryName == "" {
				countryName = "—"
			}
			eraTitle := m.Era
			if era, ok := simulation.ParseEra(m.Era); ok {
				eraTitle = era.String()
			}
			subtitle = fmt.Sprintf("%s · %s · день %d · Доход %s", countryName, eraTitle, m.Time, formatNumber(int(m.GDP)))
		} else if m.Version != "" {
			subtitle = fmt.Sprintf("несовместимый формат сохранения (версия %s)", m.Version)
		}

		loadBtn := widget.NewButton("Загрузить", func() { gui.loadGame(m.FileName) })
		loadBtn.Importance = widget.HighImportance
		deleteBtn := widget.NewButton("Удалить", func() {
			gui.confirmDeleteSave(m)
		})
		deleteBtn.Importance = widget.DangerImportance
		label := container.NewVBox(
			newText(truncateText(title, 52), 14, colText, true),
			newText(truncateText(subtitle, 64), 11, colMuted, false),
		)
		buttons := container.NewHBox(
			container.NewGridWrap(fyne.NewSize(116, 36), loadBtn),
			gapW(6),
			container.NewGridWrap(fyne.NewSize(108, 36), deleteBtn),
		)
		row := newStyledPanel(
			container.NewBorder(nil, nil, nil, container.NewCenter(buttons), label),
			colSurface, colBorder, 10,
		)
		rows = append(rows, container.NewGridWrap(fyne.NewSize(660, 70), row), gap(6))
	}

	list := container.NewGridWrap(fyne.NewSize(690, 390), container.NewVScroll(container.NewVBox(rows...)))
	backBtn := widget.NewButtonWithIcon("Назад", theme.NavigateBackIcon(), func() { gui.showStartPage() })

	content := container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(newText("Загрузить игру", 32, colText, true)),
		gap(6),
		container.NewCenter(newText("Выберите сохранение — показаны страна, эпоха, день и доход", 14, colMuted, false)),
		gap(18),
		container.NewCenter(list),
		gap(18),
		container.NewCenter(container.NewGridWrap(fyne.NewSize(180, 42), backBtn)),
		layout.NewSpacer(),
	)

	gui.window.SetContent(container.NewStack(
		canvas.NewRectangle(colBackground),
		container.NewPadded(content),
	))
}

func (gui *GUIApp) confirmDeleteSave(meta storage.SaveMeta) {
	title := meta.FileName
	if strings.EqualFold(meta.FileName, "ecosim_autosave.json") {
		title = "автосохранение"
	}
	confirm := dialog.NewConfirm(
		"Удалить сохранение?",
		"Удалить «"+title+"»? Это действие нельзя отменить.",
		func(ok bool) {
			if !ok {
				return
			}
			if err := gui.game.Storage.DeleteSave(meta.FileName); err != nil {
				dialog.ShowError(fmt.Errorf("не удалось удалить сохранение: %w", err), gui.window)
				return
			}
			gui.showLoadPage()
		},
		gui.window,
	)
	confirm.SetConfirmText("Удалить")
	confirm.SetConfirmImportance(widget.DangerImportance)
	confirm.Show()
}

// loadGame загружает сохранение и открывает игровой экран.
func (gui *GUIApp) loadGame(name string) {
	gui.stopGameTicks()

	gui.mu.Lock()
	engine, err := gui.game.Storage.LoadGame(name)
	if err == nil {
		gui.game.Engine = engine
	}
	gui.mu.Unlock()
	if err != nil {
		dialog.ShowError(fmt.Errorf("не удалось загрузить сохранение: %w", err), gui.window)
		return
	}

	// Страна игрока сохранена в сейве; для старых сейвов без неё берём первую.
	playerID := engine.PlayerCountry
	country, ok := engine.Countries[playerID]
	if !ok {
		ids := engine.CountryIDs()
		if len(ids) > 0 {
			playerID = ids[0]
			country = engine.Countries[playerID]
		}
	}
	if country != nil {
		gui.selectedCountry = country.ID
		gui.selectedCountryName = country.Name
	}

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
	gui.lastAutosaveDay = engine.Time
	gui.mapMode = mapModeCountries
	gui.mapZoom = 1
	gui.mapPanX, gui.mapPanY = 0, 0
	gui.mapDragMoved = false
	gui.continueAfterVictory = false

	gui.window.SetContent(gui.buildGameScreen())
	gui.refreshDynamic()
	gui.updateHexInfo()
}

// saveGame сохраняет текущую игру и показывает имя файла.
func (gui *GUIApp) saveGame() {
	gui.mu.Lock()
	name, err := gui.game.Save()
	gui.mu.Unlock()
	if err != nil {
		dialog.ShowError(fmt.Errorf("не удалось сохранить игру: %w", err), gui.window)
		return
	}
	dialog.ShowInformation("Сохранение", "Игра сохранена:\n"+name, gui.window)
}

func (gui *GUIApp) showSettingsPage() {
	gui.clearGameScreenRefs()

	sizes := []string{"1024 x 768", "1280 x 800", "1366 x 768", "1600 x 900", "1920 x 1080"}
	sizeMap := map[string]fyne.Size{
		"1024 x 768":  fyne.NewSize(1024, 768),
		"1280 x 800":  fyne.NewSize(1280, 800),
		"1366 x 768":  fyne.NewSize(1366, 768),
		"1600 x 900":  fyne.NewSize(1600, 900),
		"1920 x 1080": fyne.NewSize(1920, 1080),
	}
	selectSize := widget.NewSelect(sizes, func(selected string) {
		if size, ok := sizeMap[selected]; ok {
			gui.window.Resize(size)
		}
	})
	selectSize.PlaceHolder = "Выберите размер окна"

	// Автосохранение.
	autosaveLabels := []string{"Каждые 60 дней", "Каждые 120 дней", "Каждые 300 дней", "Выключено"}
	autosaveValues := map[string]int{
		"Каждые 60 дней":  60,
		"Каждые 120 дней": 120,
		"Каждые 300 дней": 300,
		"Выключено":       0,
	}
	currentAutosave := "Каждые 120 дней"
	if gui.autosaveDays == 0 {
		currentAutosave = "Выключено"
	} else if gui.autosaveDays == 60 {
		currentAutosave = "Каждые 60 дней"
	} else if gui.autosaveDays == 300 {
		currentAutosave = "Каждые 300 дней"
	}
	selectAutosave := widget.NewSelect(autosaveLabels, func(selected string) {
		days := autosaveValues[selected]
		gui.autosaveDays = days
		fyne.CurrentApp().Preferences().SetInt("autosave_days", days)
		if days > 0 {
			gui.lastAutosaveDay = 0
		}
	})
	selectAutosave.Selected = currentAutosave

	tipsCheck := widget.NewCheck("Показывать подсказку при старте игры", func(checked bool) {
		gui.showTips = checked
		fyne.CurrentApp().Preferences().SetBool("show_tips", checked)
	})
	tipsCheck.Checked = gui.showTips

	backBtn := widget.NewButtonWithIcon("Назад", theme.NavigateBackIcon(), func() {
		gui.showStartPage()
	})
	helpBtn := widget.NewButton("Справка и управление (F1)", func() { gui.showHelpDialog() })

	panel := newPanel(container.NewVBox(
		newText("РАЗМЕР ОКНА", 11, colPrimary, true),
		gap(4),
		selectSize,
		gap(12),
		newText("АВТОСОХРАНЕНИЕ", 11, colPrimary, true),
		gap(4),
		selectAutosave,
		gap(10),
		newText("ПОДСКАЗКИ", 11, colPrimary, true),
		gap(4),
		tipsCheck,
		gap(14),
		container.NewHBox(
			container.NewGridWrap(fyne.NewSize(180, 42), backBtn),
			gapW(10),
			container.NewGridWrap(fyne.NewSize(250, 42), helpBtn),
		),
	))

	content := container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(container.NewVBox(
			container.NewCenter(newText("Настройки", 32, colText, true)),
			gap(20),
			container.NewGridWrap(fyne.NewSize(480, 400), panel),
		)),
		layout.NewSpacer(),
	)

	gui.window.SetContent(container.NewStack(
		canvas.NewRectangle(colBackground),
		container.NewPadded(content),
	))
}
