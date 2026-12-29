package gui

import "fyne.io/fyne/v2"

// handleKey обрабатывает горячие клавиши игрового экрана:
// пробел — пауза, 1..6 — окна, F5 — сохранить, +/− — скорость.
func (gui *GUIApp) handleKey(key *fyne.KeyEvent) {
	if key.Name == fyne.KeyF1 {
		gui.showHelpDialog()
		return
	}
	if key.Name == fyne.KeyEscape && gui.selectedArmyID != "" {
		gui.clearArmySelection("Выбор полка снят")
		return
	}
	if gui.selectedCountry == "" {
		return
	}
	if gui.dateLabel == nil || gui.gameOver {
		if key.Name == fyne.KeyF5 && !gui.gameOver {
			gui.saveGame()
		}
		return
	}
	switch key.Name {
	case fyne.KeySpace:
		gui.togglePlay()
	case fyne.KeyF5:
		gui.saveGame()
	case fyne.Key1:
		gui.showStatesDialog()
	case fyne.Key2:
		gui.showChronicleDialog()
	case fyne.Key3:
		gui.showScienceDialog()
	case fyne.Key4:
		gui.showMarketDialog()
	case fyne.Key5:
		gui.showLawsDialog()
	case fyne.Key6:
		gui.showDiplomacyDialog()
	case fyne.KeyPlus, fyne.KeyEqual:
		gui.changeSpeed(+1)
	case fyne.KeyMinus:
		gui.changeSpeed(-1)
	}
}
