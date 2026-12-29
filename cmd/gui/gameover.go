package gui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// showGameOverScreen показывает экран победы или поражения с итогами партии.
func (gui *GUIApp) showGameOverScreen(winnerID, victoryKind string) {
	gui.stopGameTicks()

	gui.mu.RLock()
	engine := gui.game.Engine
	playerID := gui.selectedCountry
	player := engine.Countries[playerID]
	winner := engine.Countries[winnerID]
	win := winnerID == playerID
	days := engine.Time
	eraTitle := simulation.EraStone.String()

	population, gdp, treasury := 0, 0.0, 0.0
	var techs, mutations []string
	laws, ideas, achievements := 0, 0, 0
	tiles := 0
	if player != nil {
		eraTitle = player.Era.String()
		population = player.Population
		gdp = player.GDP
		treasury = player.Treasury
		techs = append([]string(nil), player.Techs...)
		mutations = append([]string(nil), player.Mutations...)
		laws = len(player.Laws)
		ideas = len(player.Ideas)
		achievements = len(player.Achievements)
	}
	if engine.World != nil {
		tiles = len(engine.World.TilesByOwner(playerID))
	}
	winnerName := winnerID
	if winner != nil {
		winnerName = winner.Name
	}
	mutationNames := make([]string, 0, len(mutations))
	for _, id := range mutations {
		name := id
		if mutation, ok := simulation.LookupMutation(id); ok {
			name = mutation.Name
		}
		mutationNames = append(mutationNames, name)
	}
	gui.mu.RUnlock()

	gui.clearGameScreenRefs()
	gui.gameOver = true

	titleText := "ПОРАЖЕНИЕ"
	titleColor := colDanger
	var subtitle string
	switch victoryKind {
	case simulation.VictoryLaugh:
		if win {
			subtitle = fmt.Sprintf("Ваша страна набрала %d очков смеха и стала Цивилизацией юмористов!", int(simulation.LaughVictoryThreshold))
		} else {
			subtitle = fmt.Sprintf("Страна «%s» набрала %d очков смеха и первой стала Цивилизацией юмористов.", winnerName, int(simulation.LaughVictoryThreshold))
		}
	case simulation.VictoryScience:
		if win {
			subtitle = fmt.Sprintf("Ваша страна первой изучила %d технологий и достигла научной гегемонии!", simulation.ScienceVictoryTechs)
		} else {
			subtitle = fmt.Sprintf("Страна «%s» первой изучила %d технологий и достигла научной гегемонии.", winnerName, simulation.ScienceVictoryTechs)
		}
	case simulation.VictoryDiplomacy:
		if win {
			subtitle = "Ваша страна объединила мир союзами и торговыми договорами и победила дипломатически!"
		} else {
			subtitle = fmt.Sprintf("Страна «%s» добилась дипломатической победы: союзы, торговля и мир со всеми.", winnerName)
		}
	case simulation.VictoryMilitary:
		if win {
			subtitle = "Ваша страна подмяла под себя большую часть мира и установила военную гегемонию!"
		} else {
			subtitle = fmt.Sprintf("Страна «%s» захватила большую часть земель мира и установила военную гегемонию.", winnerName)
		}
	default:
		subtitle = fmt.Sprintf("Страна «%s» первой вступила в индустриальную эру и вырвалась в экономические лидеры.", winnerName)
		if win {
			subtitle = "Ваша страна первой вступила в индустриальную эру и стала экономическим лидером мира!"
		}
	}
	if win {
		titleText = "ПОБЕДА!"
		titleColor = colAccent
	}

	statRow := func(label, value string) fyne.CanvasObject {
		return container.NewHBox(
			newText(label, 14, colMuted, false),
			layout.NewSpacer(),
			newText(value, 14, colText, true),
		)
	}

	stats := container.NewVBox(
		statRow("Дней прошло", formatNumber(days)),
		statRow("Эпоха", eraTitle),
		statRow("Гексов под контролем", formatNumber(tiles)),
		statRow("Население", formatNumber(population)),
		statRow("Доход", formatNumber(int(gdp))),
		statRow("Казна", formatNumber(int(treasury))),
		statRow("Изучено технологий", fmt.Sprintf("%d из %d", len(techs), len(simulation.Technologies()))),
		statRow("Принято законов", fmt.Sprintf("%d", laws)),
		statRow("Национальных идей", fmt.Sprintf("%d", ideas)),
		statRow("Достижений", fmt.Sprintf("%d из %d", achievements, len(simulation.AchievementsCatalog()))),
	)
	if len(mutationNames) > 0 {
		stats.Add(statRow("Мутации", strings.Join(mutationNames, ", ")))
	}
	statsPanel := newPanel(stats)

	continueBtn := widget.NewButtonWithIcon("Продолжить игру", theme.MediaSkipNextIcon(), func() {
		gui.continueAfterVictory = true
		gui.gameOver = false
		gui.window.SetContent(gui.buildGameScreen())
		gui.refreshDynamic()
		gui.updateHexInfo()
		gui.showToast("Партия продолжена — победа засчитана, можно играть дальше")
	})
	continueBtn.Importance = widget.HighImportance
	newGameBtn := widget.NewButtonWithIcon("Новая игра", theme.MediaPlayIcon(), func() {
		gui.showCountrySelectPage()
	})
	menuBtn := widget.NewButton("В главное меню", func() {
		gui.showStartPage()
	})
	nav := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(190, 44), continueBtn),
		gapW(8),
		container.NewGridWrap(fyne.NewSize(170, 44), newGameBtn),
		gapW(8),
		container.NewGridWrap(fyne.NewSize(180, 44), menuBtn),
	)

	content := container.NewVBox(
		container.NewCenter(newText(titleText, 56, titleColor, true)),
		gap(6),
		container.NewCenter(newText(subtitle, 15, colMuted, false)),
		gap(20),
		container.NewCenter(container.NewGridWrap(fyne.NewSize(580, 330), statsPanel)),
		gap(20),
		container.NewCenter(nav),
	)

	gui.window.SetContent(container.NewStack(
		canvas.NewRectangle(colBackground),
		container.NewPadded(container.NewVBox(layout.NewSpacer(), content, layout.NewSpacer())),
	))
}
