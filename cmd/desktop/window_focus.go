package main

import (
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// SetWindowFocus (0.34) — «умное» поведение окна: пока игра активна, она
// держится поверх остальных окон; как только игрок переключается на другое
// приложение, игра уходит на задний план. Фронтенд вызывает метод по
// событиям focus/blur окна.
func (a *App) SetWindowFocus(active bool) CommandResult {
	a.mu.Lock()
	ctx := a.ctx
	if a.windowTopmost == active {
		a.mu.Unlock()
		return CommandResult{OK: true}
	}
	a.windowTopmost = active
	a.mu.Unlock()
	if ctx != nil {
		runtime.WindowSetAlwaysOnTop(ctx, active)
	}
	return CommandResult{OK: true}
}

// QuitApp (0.34) корректно закрывает приложение по кнопке «Выход»:
// window.close() из WebView2 без открытия окна скриптом не срабатывает,
// поэтому выходим через Wails runtime.
func (a *App) QuitApp() CommandResult {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		runtime.Quit(ctx)
	}
	return CommandResult{OK: true}
}
