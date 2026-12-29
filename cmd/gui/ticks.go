package gui

import (
	"time"

	"fyne.io/fyne/v2/widget"
)

func (gui *GUIApp) playPauseText() string {
	if gui.playing {
		return "||"
	}
	return "▶"
}

// togglePlay — обработчик кнопки "Играть/Пауза". Вызывается в UI-потоке.
func (gui *GUIApp) togglePlay() {
	if gui.playing {
		gui.stopGameTicks()
	} else {
		gui.startGameTicks()
	}
	if gui.playPauseBtn != nil {
		gui.playPauseBtn.SetText(gui.playPauseText())
		gui.playPauseBtn.Importance = widget.HighImportance
		gui.playPauseBtn.Refresh()
	}
}

// startGameTicks запускает горутину тикера. Вызывается в UI-потоке.
func (gui *GUIApp) startGameTicks() {
	if gui.playing {
		return
	}
	gui.playing = true

	// Каналы передаются в горутину как аргументы, чтобы она не читала
	// поля структуры, которые UI-поток может менять.
	stop := make(chan struct{})
	cmd := make(chan time.Duration, 1)
	gui.stopChan = stop
	gui.tickerCmdChan = cmd
	go gui.runTicker(stop, cmd, gui.tickDuration())
}

func (gui *GUIApp) runTicker(stop <-chan struct{}, cmd <-chan time.Duration, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			gui.mu.Lock()
			gui.game.Tick()
			gui.mu.Unlock()
			gui.notifyUI()
		case newInterval := <-cmd:
			ticker.Reset(newInterval)
		case <-stop:
			return
		}
	}
}

func (gui *GUIApp) tickDuration() time.Duration {
	switch gui.speed {
	case 1:
		return time.Second
	case 2:
		return 500 * time.Millisecond
	case 3:
		return 250 * time.Millisecond
	case 4:
		return 125 * time.Millisecond
	case 5:
		return 60 * time.Millisecond
	default:
		return time.Second
	}
}

// stopGameTicks останавливает тикер. Вызывается в UI-потоке.
func (gui *GUIApp) stopGameTicks() {
	gui.playing = false
	if gui.stopChan != nil {
		close(gui.stopChan)
		gui.stopChan = nil
	}
	gui.tickerCmdChan = nil
}

// applySpeedChange сообщает тикеру новый интервал. Неблокирующая отправка:
// если тикер ещё не забрал предыдущую команду, заменяем её на актуальную.
func (gui *GUIApp) applySpeedChange() {
	if !gui.playing || gui.tickerCmdChan == nil {
		return
	}
	select {
	case <-gui.tickerCmdChan:
	default:
	}
	select {
	case gui.tickerCmdChan <- gui.tickDuration():
	default:
	}
}
