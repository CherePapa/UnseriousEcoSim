package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestAppUpdate29ProvidenceFlow проверяет нейтральное Провидение в основной игре
// через Wails-бэкенд: знамение приходит игроку, ждёт подтверждения, сохраняется.
func TestAppUpdate29ProvidenceFlow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	pid := st.Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	st = app.GetState()
	if st.Providence == nil || !st.Providence.Enabled {
		t.Fatalf("providence view missing after StartGame: %+v", st.Providence)
	}
	if st.Providence.MoodTitle == "" || st.Providence.Mood <= 0 || st.Providence.Mood >= 100 {
		t.Errorf("providence mood view wrong: %+v", st.Providence)
	}
	if st.Providence.Pending != nil {
		t.Errorf("no pending sign expected at start: %+v", st.Providence.Pending)
	}

	// Провидение нейтрально: цели выбираются среди всех стран, а игрок/мир
	// получают окно. Крутим знамения, пока не выпадет событие для игрока.
	app.mu.Lock()
	e := app.game.Engine
	e.Time = 10
	var sign *ProvidenceActView
	for i := 0; i < 400; i++ {
		act := e.ResolveProvidenceAct()
		if act == nil {
			t.Fatalf("ResolveProvidenceAct returned nil at try %d", i)
		}
		if act.ForPlayer {
			break
		}
		e.Time++
	}
	app.mu.Unlock()

	st = app.GetState()
	if st.Providence == nil || st.Providence.Pending == nil {
		t.Fatalf("player/world sign must set pending: %+v", st.Providence)
	}
	sign = st.Providence.Pending
	if sign.Title == "" || sign.Text == "" || sign.Effects == "" || sign.TargetName == "" || sign.Day == 0 {
		t.Errorf("pending sign incomplete: %+v", sign)
	}
	if sign.Kind != "blessing" && sign.Kind != "curse" && sign.Kind != "world" {
		t.Errorf("pending sign kind = %q", sign.Kind)
	}
	if len(st.Providence.History) == 0 {
		t.Error("providence history must not be empty")
	}
	if st.Providence.Acts != st.Providence.Blessings+st.Providence.Curses+st.Providence.WorldActs {
		t.Errorf("providence counters mismatch: %+v", st.Providence)
	}

	// Пока знамение не принято, мир не запускается.
	if res := app.TogglePlay(); !res.OK {
		t.Fatalf("TogglePlay while pending: %+v", res)
	}
	st = app.GetState()
	if st.Playing {
		t.Error("game must not start while a sign awaits acknowledgement")
	}
	if !strings.Contains(st.Toast.Text, "знамение") {
		t.Errorf("toast should mention sign: %q", st.Toast.Text)
	}

	// Сохранение/загрузка переносят ожидающее знамение.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	if res := app.BackToStart(); !res.OK {
		t.Fatalf("BackToStart: %+v", res)
	}
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	st = app.GetState()
	if st.Providence == nil || st.Providence.Pending == nil || st.Providence.Pending.Title != sign.Title {
		t.Fatalf("pending sign not restored: %+v", st.Providence)
	}

	// Принимаем волю небес — мир снова можно запускать.
	if res := app.AcknowledgeProvidence(); !res.OK {
		t.Fatalf("AcknowledgeProvidence: %+v", res)
	}
	st = app.GetState()
	if st.Providence.Pending != nil {
		t.Error("pending sign must clear after acknowledgement")
	}
	if res := app.TogglePlay(); !res.OK {
		t.Fatalf("TogglePlay after acknowledge: %+v", res)
	}
	if !app.GetState().Playing {
		t.Error("game must start after acknowledging the sign")
	}
	app.TogglePlay()

	// В режиме бога нейтрального Провидения нет.
	if res := app.BackToStart(); !res.OK {
		t.Fatalf("BackToStart: %+v", res)
	}
	if res := app.StartGodMode("great_goose"); !res.OK {
		t.Fatalf("StartGodMode: %+v", res)
	}
	st = app.GetState()
	if st.Providence != nil {
		t.Errorf("god mode must not expose neutral providence: %+v", st.Providence)
	}
}
