package gui

import (
	"fmt"
	"image/color"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/core"
	"github.com/CherePapa/EcoSim/internal/discordrpc"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// DefaultDiscordClientID — ID приложения Discord «Unserious EcoSim» для
// Rich Presence (не секрет: клиентский ID виден в статусе игры).
const DefaultDiscordClientID = "1585384495022997810"

// GUIApp — состояние графического интерфейса.
type GUIApp struct {
	game   *core.GameCore
	window fyne.Window

	// Поля ниже меняются ТОЛЬКО в UI-потоке (колбэки кнопок, refreshDynamic).
	playing             bool
	gameOver            bool
	dilemmaOpen         bool
	dilemmaWasPlaying   bool
	dilemmaSnoozeDay    int // до какого дня не напоминать о дилемме
	ideaOpen            bool
	ideaWasPlaying      bool
	ideaSnoozeDay       int // до какого дня не напоминать о национальной идее
	allyCallOpen        bool
	allyCallWasPlaying  bool
	lastAutosaveDay     int
	speed               int
	selectedCountry     string
	selectedCountryName string
	selectedTile        *simulation.Tile
	// Выбранный полк для приказа по клику на гекс (Esc снимает выбор).
	selectedArmyID string
	mapMarkers     []armyMapMarker

	// Динамические виджеты игрового экрана. nil, когда экран не открыт.
	dateLabel          *widget.Label
	speedLabel         *canvas.Text
	eraLabel           *widget.Label
	eraProgress        *widget.ProgressBar
	researchText       string // подпись прогресс-бара (текущее исследование)
	playPauseBtn       *widget.Button
	countryStatsLabel  *widget.Label
	provinceContentBox *fyne.Container
	hexMapBox          *fyne.Container

	// Действия с племенем в панели провинции.
	hexActionBox     *fyne.Container
	hexActionObjects []fyne.CanvasObject
	hexGiftBtn       *widget.Button
	hexTradeBtn      *widget.Button
	hexBuyoutBtn     *widget.Button
	hexAnnexBtn      *widget.Button
	hexAttackBtn     *widget.Button
	hexFeedbackLabel *widget.Label
	hexFeedback      string
	hexBuildBtn      *widget.Button
	hexBuildWrap     fyne.CanvasObject
	hexRoadBtn       *widget.Button
	hexRoadWrap      fyne.CanvasObject
	mapSig           uint64 // отпечаток мира для перерисовки карты

	// Погодные пятна поверх карты.
	weatherRain    *canvas.Circle
	weatherDrought *canvas.Circle

	// Размер области карты (подбирается под окно при старте партии).
	mapW, mapH float32
	// Режим карты, масштаб и сдвиг (перетаскивание мышью).
	mapMode       string
	mapZoom       float64
	mapPanX       float32
	mapPanY       float32
	mapZoomLabel  *canvas.Text
	mapLegendText *canvas.Text
	mapDragMoved  bool

	// Настройки и справка.
	autosaveDays         int
	showTips             bool
	continueAfterVictory bool

	// Discord Rich Presence (интеграция без бота: статус «играет в …»).
	discordClientID string
	presence        *discordrpc.Client
	presenceText    string

	// Нижняя строка состояния с последним сообщением и подсказкой.
	statusLabel       *widget.Label
	statusText        string
	lastToastFeedback string

	// mu защищает движок: горутина тикера пишет под Lock,
	// UI-поток читает под RLock.
	mu sync.RWMutex

	// Каналы управления тикером. Создаются/закрываются только из UI-потока,
	// горутина тикера получает их копии как аргументы.
	stopChan      chan struct{}
	tickerCmdChan chan time.Duration
	updateUI      chan struct{}
}

func NewGUIApp(game *core.GameCore) *GUIApp {
	return &GUIApp{
		game:            game,
		speed:           minSpeed,
		discordClientID: DefaultDiscordClientID,
		updateUI:        make(chan struct{}, 1),
	}
}

// SetDiscordClientID включает/выключает Discord Rich Presence (пустая строка — выкл.).
func (gui *GUIApp) SetDiscordClientID(id string) {
	gui.discordClientID = strings.TrimSpace(id)
}

// updatePresence отправляет статус в Discord; повторные одинаковые статусы не шлются.
func (gui *GUIApp) updatePresence(details, state string) {
	if gui.presence == nil {
		return
	}
	key := details + "\x00" + state
	if key == gui.presenceText {
		return
	}
	gui.presenceText = key
	gui.presence.Set(discordrpc.Activity{Details: details, State: state})
}

func (gui *GUIApp) stopPresence() {
	if gui.presence != nil {
		gui.presence.Close()
		gui.presence = nil
	}
}

func (gui *GUIApp) Run() {
	myApp := app.NewWithID("com.InsulinBoy.ecosim")
	myApp.Settings().SetTheme(ecoTheme{})
	prefs := myApp.Preferences()
	gui.autosaveDays = prefs.IntWithFallback("autosave_days", 120)
	if gui.autosaveDays < 0 {
		gui.autosaveDays = 120
	}
	gui.showTips = prefs.BoolWithFallback("show_tips", true)

	gui.window = myApp.NewWindow("Unserious EcoSim — симулятор смешной цивилизации")
	gui.window.Resize(fyne.NewSize(1600, 900))
	gui.window.SetOnClosed(func() { gui.stopGameTicks(); gui.stopPresence() })
	gui.window.Canvas().SetOnTypedKey(gui.handleKey)

	// Rich Presence: подключаемся к локальному Discord в фоне (бот не нужен).
	if gui.discordClientID != "" {
		gui.presence = discordrpc.New(gui.discordClientID)
		go gui.presence.Run()
	}
	go gui.uiLoop()

	gui.showStartPage()
	gui.window.ShowAndRun()
	gui.stopPresence()
}

// uiLoop получает сигналы "состояние игры изменилось" и обновляет
// динамические виджеты в UI-потоке (пересборка всего экрана не нужна).
func (gui *GUIApp) uiLoop() {
	for range gui.updateUI {
		fyne.Do(func() { gui.refreshDynamic() })
	}
}

// notifyUI просит UI-поток обновить динамические виджеты.
// Отправка неблокирующая: если обновление уже запрошено, повтор не нужен.
func (gui *GUIApp) notifyUI() {
	select {
	case gui.updateUI <- struct{}{}:
	default:
	}
}

// refreshDynamic обновляет тексты на игровом экране. Вызывается в UI-потоке.
func (gui *GUIApp) refreshDynamic() {
	if gui.dateLabel == nil {
		return
	}

	// Снимок состояния под RLock: тикер в это время может тикать.
	gui.mu.RLock()
	engine := gui.game.Engine
	days := engine.Time
	era := simulation.EraStone
	stats := ""
	researchText := "Наука не выбрана"
	researchProgress := 0.0
	pendingDilemma := ""
	pendingIdea := ""
	allyCall := false
	presenceDetails, presenceState := "", ""
	armyAlive := gui.selectedArmyID == ""
	if !armyAlive {
		if a := engine.LookupArmy(gui.selectedArmyID); a != nil && a.Owner == gui.selectedCountry && a.Strength >= 1 {
			armyAlive = true
		}
	}
	if country, ok := engine.Countries[gui.selectedCountry]; ok {
		era = country.Era
		pendingDilemma = country.PendingDilemma
		pendingIdea = country.PendingIdea
		allyCall = country.PendingCall != nil
		stats = fmt.Sprintf("Люди: %s · Доход: %s · Казна: %s · Смех: %d",
			formatNumber(country.Population), formatNumber(int(country.GDP)),
			formatNumber(int(country.Treasury)), int(country.LaughPoints))
		warCount := 0
		for _, w := range engine.Wars {
			if w.Attacker == country.ID || w.Defender == country.ID {
				warCount++
			}
		}
		// Короткие пометки, чтобы шапка не расползалась при войнах и кризисах.
		if warCount > 0 {
			stats += fmt.Sprintf(" · ⚔%d", warCount)
		}
		if len(country.Crises) > 0 {
			stats += fmt.Sprintf(" · ⚠%d", len(country.Crises))
		}
		// Статус для Discord Rich Presence.
		presenceDetails = fmt.Sprintf("Страна «%s» · %s", country.Name, era.String())
		warBit := ""
		if warCount > 0 {
			warBit = fmt.Sprintf(" · войн: %d", warCount)
		}
		presenceState = fmt.Sprintf("День %d · смех: %d%s", days, int(country.LaughPoints), warBit)
		if country.Research != "" {
			if tech, ok := simulation.LookupTech(country.Research); ok && tech.Cost > 0 {
				progress := country.ResearchPoints / tech.Cost
				if progress > 1 {
					progress = 1
				}
				researchProgress = progress
				researchText = fmt.Sprintf("%s · %d%%", tech.Name, int(progress*100+0.5))
			}
		}
	}
	winnerID, victoryKind := engine.Victory()
	sig := worldSignature(engine)
	gui.mu.RUnlock()

	// Полк погиб или распущен — снимаем выбор.
	if !armyAlive {
		gui.selectedArmyID = ""
	}

	// Победа одного из пяти видов (после «Продолжить игру» не мешаем играть).
	if winnerID != "" && !gui.continueAfterVictory {
		gui.updatePresence("Партия завершена", "Считаем смех и подводим итоги")
		if !gui.gameOver {
			gui.showGameOverScreen(winnerID, victoryKind)
		}
		return
	}
	if presenceDetails != "" {
		gui.updatePresence(presenceDetails, presenceState)
	}

	// Мир изменился (ИИ присоединил племя, прошла война) — перерисовываем карту.
	if sig != gui.mapSig {
		gui.rebuildHexMap()
	}
	gui.updateWeatherOverlay()

	gui.dateLabel.SetText(formatDate(days))
	gui.eraLabel.SetText(era.String())
	gui.researchText = researchText
	gui.eraProgress.SetValue(researchProgress)
	gui.speedLabel.Text = speedBalls(gui.speed)
	gui.speedLabel.Refresh()
	gui.countryStatsLabel.SetText(stats)
	gui.updateHexInfo()

	// Любое новое сообщение действий (hexFeedback) показываем в строке состояния.
	if gui.hexFeedback != "" && gui.hexFeedback != gui.lastToastFeedback {
		gui.lastToastFeedback = gui.hexFeedback
		gui.showToast(gui.hexFeedback)
	}

	// Автосохранение с выбранным в настройках интервалом (0 — выключено).
	if gui.autosaveDays > 0 && days > 0 && days%gui.autosaveDays == 0 && gui.lastAutosaveDay != days && !gui.gameOver {
		gui.lastAutosaveDay = days
		gui.mu.Lock()
		err := gui.game.Storage.SaveGameNamed(gui.game.Engine, "ecosim_autosave.json")
		gui.mu.Unlock()
		if err == nil {
			gui.showToast("Автосохранение: " + formatDate(days))
		}
	}

	// Смена эпохи: игрок выбирает национальную идею (игра на паузе).
	if pendingIdea != "" && !gui.ideaOpen && (gui.ideaSnoozeDay == 0 || days >= gui.ideaSnoozeDay) {
		gui.showIdeaDialog(pendingIdea)
		return
	}

	// Союзник просит вступиться — выбор с паузой.
	if allyCall && !gui.allyCallOpen {
		gui.showAllyCallDialog()
		return
	}

	// Дилемма ждёт решения игрока — открываем окно выбора и ставим игру на паузу.
	if pendingDilemma != "" && !gui.dilemmaOpen && (gui.dilemmaSnoozeDay == 0 || days >= gui.dilemmaSnoozeDay) {
		gui.showDilemmaDialog(pendingDilemma)
	}
}

// showAllyCallDialog — союзник просит вступиться: «Вступиться!» или «Прислать гуся мира».
func (gui *GUIApp) showAllyCallDialog() {
	gui.mu.RLock()
	engine := gui.game.Engine
	player := engine.Countries[gui.selectedCountry]
	var call *simulation.AllyCallState
	if player != nil {
		call = player.PendingCall
	}
	defName, attName := "", ""
	if call != nil {
		if def := engine.Countries[call.Defender]; def != nil {
			defName = def.Name
		}
		if att := engine.Countries[call.Attacker]; att != nil {
			attName = att.Name
		}
	}
	gui.mu.RUnlock()
	if call == nil {
		gui.allyCallOpen = false
		return
	}

	gui.allyCallOpen = true
	gui.allyCallWasPlaying = gui.playing
	gui.pauseForDialog()

	var dlg *dialog.CustomDialog
	resolved := false
	finish := func(join bool) {
		gui.mu.Lock()
		err := gui.game.Engine.ResolveAllyCall(gui.selectedCountry, join)
		gui.mu.Unlock()
		if err != nil {
			gui.hexFeedback = "! " + err.Error()
		} else if join {
			gui.hexFeedback = "✓ Вступаемся за " + defName + "! Война объявлена стране «" + attName + "»"
		} else {
			gui.hexFeedback = "✓ Союзнику отправлен гусь мира. Дипломатический вес гуся оценён экспертами как достаточный"
		}
		resolved = true
		gui.allyCallOpen = false
		if dlg != nil {
			dlg.Hide()
		}
		gui.resumeAfterDialog()
		gui.refreshDynamic()
	}

	title := newText("Союзник просит помощи", 20, colAccent, true)
	body := widget.NewLabel("Страна «" + attName + "» напала на вашего союзника — страну «" + defName + "».\n" +
		"Вступиться — значит объявить войну стране «" + attName + "» и прийти на помощь союзнику.\n" +
		"Гусь мира — вежливый отказ: союз расторгается, союзник получит +2 смеха, а вы — репутацию человека с гусем.")
	body.Wrapping = fyne.TextWrapWord
	joinBtn := widget.NewButton("Вступиться!", func() { finish(true) })
	joinBtn.Importance = widget.HighImportance
	gooseBtn := widget.NewButton("Прислать гуся мира", func() { finish(false) })
	box := container.NewVBox(
		title, gap(4), body, gap(10),
		container.NewGridWrap(fyne.NewSize(560, 38), joinBtn),
		container.NewGridWrap(fyne.NewSize(560, 38), gooseBtn),
	)
	dlg = dialog.NewCustom("Союзник просит помощи", "Прислать гуся мира", container.NewPadded(box), gui.window)
	dlg.Resize(fyne.NewSize(620, 360))
	dlg.SetOnClosed(func() {
		if resolved {
			return
		}
		finish(false)
	})
	dlg.Show()
}

// clearGameScreenRefs забывает виджеты игрового экрана при уходе с него.
func (gui *GUIApp) clearGameScreenRefs() {
	gui.dateLabel = nil
	gui.speedLabel = nil
	gui.eraLabel = nil
	gui.eraProgress = nil
	gui.researchText = ""
	gui.gameOver = false
	gui.dilemmaOpen = false
	gui.dilemmaSnoozeDay = 0
	gui.ideaOpen = false
	gui.ideaSnoozeDay = 0
	gui.allyCallOpen = false
	gui.lastAutosaveDay = 0
	gui.statusLabel = nil
	gui.statusText = ""
	gui.lastToastFeedback = ""
	gui.mapZoomLabel = nil
	gui.mapLegendText = nil
	gui.weatherRain = nil
	gui.weatherDrought = nil
	gui.playPauseBtn = nil
	gui.countryStatsLabel = nil
	gui.provinceContentBox = nil
	gui.hexMapBox = nil
	gui.hexActionBox = nil
	gui.hexActionObjects = nil
	gui.hexGiftBtn = nil
	gui.hexTradeBtn = nil
	gui.hexBuyoutBtn = nil
	gui.hexAnnexBtn = nil
	gui.hexAttackBtn = nil
	gui.hexFeedbackLabel = nil
	gui.hexFeedback = ""
	gui.hexBuildBtn = nil
	gui.hexBuildWrap = nil
	gui.hexRoadBtn = nil
	gui.hexRoadWrap = nil
	gui.selectedArmyID = ""
	gui.mapMarkers = nil
}

func (gui *GUIApp) showStartPage() {
	gui.clearGameScreenRefs()
	gui.updatePresence("В главном меню", "Скоро начнётся серьёзное хихи")

	bg := canvas.NewRectangle(colBackground)

	// Декоративная «дымка» из двух больших полупрозрачных кругов.
	glow1 := canvas.NewCircle(color.NRGBA{R: 0x3f, G: 0xb6, B: 0xa8, A: 0x14})
	glow1.Resize(fyne.NewSize(520, 520))
	glow1.Move(fyne.NewPos(-160, -180))
	glow2 := canvas.NewCircle(color.NRGBA{R: 0xe8, G: 0xb2, B: 0x4a, A: 0x10})
	glow2.Resize(fyne.NewSize(460, 460))
	glow2.Move(fyne.NewPos(1240, 520))
	decor := container.NewWithoutLayout(glow1, glow2)

	kicker := newText("СЕРЬЁЗНАЯ ЭКОНОМИКА · НЕСЕРЬЁЗНЫЕ ГУСИ", 13, colPrimary, true)
	title := newText("UNSERIOUS ECOSIM", 62, colText, true)
	title.Alignment = fyne.TextAlignCenter
	subtitle := newText("Веди страну сквозь эпохи: ресурсы, стройка, абсурдная наука и большая политика", 16, colMuted, false)
	subtitle.Alignment = fyne.TextAlignCenter

	playBtn := widget.NewButtonWithIcon("Начать игру", theme.MediaPlayIcon(), func() {
		gui.showCountrySelectPage()
	})
	playBtn.Importance = widget.HighImportance
	loadBtn := widget.NewButtonWithIcon("Загрузить игру", theme.FolderOpenIcon(), func() {
		gui.showLoadPage()
	})
	settingsBtn := widget.NewButtonWithIcon("Настройки", theme.SettingsIcon(), func() {
		gui.showSettingsPage()
	})
	helpBtn := widget.NewButtonWithIcon("Справка", theme.HelpIcon(), func() {
		gui.showHelpDialog()
	})
	quitBtn := widget.NewButtonWithIcon("Выход", theme.LogoutIcon(), func() {
		fyne.CurrentApp().Quit()
	})

	buttons := container.NewVBox(
		container.NewGridWrap(fyne.NewSize(320, 46), playBtn),
		container.NewGridWrap(fyne.NewSize(320, 46), loadBtn),
		container.NewGridWrap(fyne.NewSize(320, 46), settingsBtn),
		container.NewGridWrap(fyne.NewSize(320, 46), helpBtn),
		container.NewGridWrap(fyne.NewSize(320, 46), quitBtn),
	)

	content := container.NewVBox(
		container.NewCenter(kicker),
		gap(2),
		container.NewCenter(title),
		gap(4),
		container.NewCenter(subtitle),
		gap(30),
		container.NewCenter(buttons),
	)

	footer := newText("v0.38.0 · Unserious EcoSim · Discord Rich Presence", 11, colMuted, false)
	footer.Alignment = fyne.TextAlignCenter

	gui.window.SetContent(container.NewStack(
		bg,
		decor,
		container.NewBorder(
			nil,
			container.NewPadded(container.NewCenter(footer)),
			nil,
			nil,
			container.NewPadded(container.NewVBox(layout.NewSpacer(), content, layout.NewSpacer())),
		),
	))
}
