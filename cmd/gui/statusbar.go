package gui

import (
	"time"

	"fyne.io/fyne/v2"
)

const statusHintText = "F1 — справка · Пробел — пауза · 1–6 — окна"

// showToast показывает сообщение в нижней строке состояния на несколько секунд.
// Вызывается только из UI-потока.
func (gui *GUIApp) showToast(msg string) {
	if gui.statusLabel == nil || msg == "" {
		return
	}
	gui.statusText = msg
	gui.statusLabel.SetText(msg)
	token := msg
	time.AfterFunc(8*time.Second, func() {
		fyne.Do(func() {
			if gui.statusText == token {
				gui.statusText = ""
				gui.updateStatusBar()
			}
		})
	})
}

// updateStatusBar возвращает строке состояния подсказку, если сообщений нет.
func (gui *GUIApp) updateStatusBar() {
	if gui.statusLabel == nil {
		return
	}
	if gui.statusText != "" {
		gui.statusLabel.SetText(gui.statusText)
		return
	}
	if gui.selectedArmyID != "" {
		gui.statusLabel.SetText("Полк выбран: кликните гекс на карте, чтобы отдать приказ · Esc — отмена выбора")
		return
	}
	gui.statusLabel.SetText("Выберите гекс на карте, чтобы управлять провинцией")
}
