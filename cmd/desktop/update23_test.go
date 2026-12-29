package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func findGodPower(powers []GodPowerView, id string) *GodPowerView {
	for i := range powers {
		if powers[i].ID == id {
			return &powers[i]
		}
	}
	return nil
}

// TestAppUpdate23GodModeFlow: отдельный режим бога через Wails-бэкенд —
// запуск, выбор цели, чудо, кулдаун, сохранение/загрузка и возврат в обычную игру.
func TestAppUpdate23GodModeFlow(t *testing.T) {
	saveDir := t.TempDir()
	app := NewApp(saveDir, 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")

	deities := app.GetGodDeities()
	if len(deities) != 7 {
		t.Fatalf("deities = %d, want 7", len(deities))
	}

	if res := app.StartGodMode("great_goose"); !res.OK {
		t.Fatalf("StartGodMode: %+v", res)
	}
	st := app.GetState()
	if st.Screen != "god" || st.PlayerID != "" {
		t.Fatalf("god screen state wrong: screen=%q player=%q", st.Screen, st.PlayerID)
	}
	if st.God == nil || !st.God.Active || st.God.Deity != "great_goose" || st.God.RankTitle == "" {
		t.Fatalf("god view missing: %+v", st.God)
	}
	if len(st.God.Powers) != 19 {
		t.Errorf("powers = %d, want 19", len(st.God.Powers))
	}
	if len(st.God.Commandments) != 9 {
		t.Errorf("commandments = %d, want 9", len(st.God.Commandments))
	}
	if len(st.God.CountriesList) != 22 || st.God.Countries != 22 {
		t.Errorf("god countries = %d/%d, want 22", len(st.God.CountriesList), st.God.Countries)
	}
	if st.WorldSig == "" {
		t.Error("god state must include world signature")
	}

	// Цель — столица первой страны.
	targetCountry := st.God.CountriesList[0]
	if res := app.SelectTile(targetCountry.CapitalQ, targetCountry.CapitalR); !res.OK {
		t.Fatalf("SelectTile: %+v", res)
	}
	st = app.GetState()
	if st.God.Target == nil || !st.God.Target.IsCountry || st.God.Target.CountryID != targetCountry.ID || st.God.Target.Title != targetCountry.Name {
		t.Fatalf("god target wrong: %+v", st.God.Target)
	}
	harvest := findGodPower(st.God.Powers, "harvest")
	if harvest == nil || !harvest.CanCast || harvest.Cost != 19 {
		t.Fatalf("harvest power wrong: %+v", harvest)
	}

	faithBefore := st.God.Faith
	pietyBefore := targetCountry.Piety
	if res := app.GodAction("harvest"); !res.OK {
		t.Fatalf("GodAction harvest: %+v", res)
	}
	st = app.GetState()
	if st.God.MiraclesCast != 1 || len(st.God.History) != 1 {
		t.Errorf("god action not recorded: miracles=%d history=%d", st.God.MiraclesCast, len(st.God.History))
	}
	harvest = findGodPower(st.God.Powers, "harvest")
	if harvest == nil || harvest.CanCast || harvest.CooldownLeft != 20 {
		t.Errorf("harvest must go on cooldown: %+v", harvest)
	}
	if !strings.Contains(harvest.Reason, "восстанавливается") {
		t.Errorf("cooldown reason = %q", harvest.Reason)
	}
	for _, c := range st.God.CountriesList {
		if c.ID == targetCountry.ID && c.Piety <= pietyBefore {
			t.Errorf("harvest must raise piety: %v -> %v", pietyBefore, c.Piety)
		}
	}
	if st.God.Faith == faithBefore && st.God.FaithEarned <= 0 {
		t.Errorf("faith accounting wrong: %v -> %v", faithBefore, st.God.Faith)
	}
	if res := app.GodAction("harvest"); res.OK {
		t.Error("second harvest during cooldown must fail")
	}
	if res := app.GodAction("nonsense"); res.OK {
		t.Error("unknown god power must fail")
	}

	// Без выбранной цели чудеса стран недоступны.
	if res := app.ClearTile(); !res.OK {
		t.Fatalf("ClearTile: %+v", res)
	}
	if res := app.GodAction("inspiration"); res.OK {
		t.Error("country power without target must fail")
	}

	// Пауза/запуск мира в режиме бога.
	if res := app.TogglePlay(); !res.OK {
		t.Fatalf("TogglePlay in god mode: %+v", res)
	}
	if !app.GetState().Playing {
		t.Error("god mode must start ticking")
	}
	if res := app.TogglePlay(); !res.OK {
		t.Fatalf("TogglePlay stop: %+v", res)
	}
	if app.GetState().Playing {
		t.Error("god mode must stop ticking")
	}

	// Сохранение и загрузка режима бога.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame in god mode: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	if !metas[len(metas)-1].GodMode {
		t.Errorf("save meta must be marked as god mode: %+v", metas[len(metas)-1])
	}
	if res := app.BackToStart(); !res.OK {
		t.Fatalf("BackToStart: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "start" {
		t.Fatalf("screen after BackToStart = %q", st.Screen)
	}
	var godSave *SaveMetaView
	for i := range st.Saves {
		if st.Saves[i].FileName == saveName {
			godSave = &st.Saves[i]
		}
	}
	if godSave == nil || !godSave.God || godSave.Country != "Мир богов" {
		t.Errorf("god save not shown in start saves: %+v", godSave)
	}
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame god save: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "god" || st.God == nil || !st.God.Active || st.God.Deity != "great_goose" || st.God.MiraclesCast != 1 {
		t.Fatalf("loaded god state wrong: screen=%q god=%+v", st.Screen, st.God)
	}

	// Финал: выставляем состояние и закрываем финальное окно.
	app.mu.Lock()
	app.game.Engine.Divine.Ending = "golden_age"
	app.mu.Unlock()
	st = app.GetState()
	if st.God.Ending != "golden_age" || st.God.EndingTitle == "" || st.God.EndingText == "" {
		t.Errorf("ending info missing: %+v", st.God)
	}
	if res := app.DismissDivineEnding(); !res.OK {
		t.Fatalf("DismissDivineEnding: %+v", res)
	}
	if app.GetState().God.Ending != "" {
		t.Error("ending must be dismissed")
	}

	// Возврат к обычной игре: режим бога не протекает в страну игрока.
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld after god: %+v", res)
	}
	st = app.GetState()
	if len(st.Countries) != 22 {
		t.Fatalf("countries after NewWorld = %d", len(st.Countries))
	}
	if res := app.StartGame(st.Countries[0].ID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "game" || st.God != nil {
		t.Errorf("normal game must not have god view: screen=%q god=%+v", st.Screen, st.God)
	}
	if app.game.Engine.GodMode || app.game.Engine.Divine != nil {
		t.Error("normal game must not keep god mode")
	}
}

// TestAppUpdate23GodModeNormalizesDeity: неизвестное божество превращается
// в Великого Гуся, а число государств из настроек применяется к миру бога.
func TestAppUpdate23GodModeNormalizesDeity(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.SetCountryCount(10); !res.OK {
		t.Fatalf("SetCountryCount: %+v", res)
	}
	if res := app.StartGodMode("nonsense"); !res.OK {
		t.Fatalf("StartGodMode: %+v", res)
	}
	st := app.GetState()
	if st.God == nil || st.God.Deity != "great_goose" {
		t.Errorf("deity not normalized: %+v", st.God)
	}
	if len(st.God.CountriesList) != 10 || len(app.game.Engine.Countries) != 10 {
		t.Errorf("god world must use country count 10: list=%d engine=%d", len(st.God.CountriesList), len(app.game.Engine.Countries))
	}
}
