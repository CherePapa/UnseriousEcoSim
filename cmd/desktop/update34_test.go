package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func findMentorTask(tasks []MentorTaskView, id string) *MentorTaskView {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

// TestAppUpdate34MentorAndScienceHint (0.34): «Наставник» отдаёт 8 задач с
// кнопками, а простаивающая наука показывает рекомендацию в один клик.
func TestAppUpdate34MentorAndScienceHint(t *testing.T) {
	app, st, pid := quietPolishApp(t)
	if st.Mentor.Total != 9 || len(st.Mentor.Tasks) != 9 {
		t.Fatalf("mentor = %d/%d, want 9 tasks", st.Mentor.Done, st.Mentor.Total)
	}
	first := findMentorTask(st.Mentor.Tasks, "first_science")
	if first == nil || first.Done || first.Window != "science" || first.Action == "" || first.Reward <= 0 {
		t.Fatalf("first_science task wrong: %+v", first)
	}
	sawmill := findMentorTask(st.Mentor.Tasks, "sawmill")
	if sawmill == nil || sawmill.Window != "build" || sawmill.Payload == nil {
		t.Fatalf("sawmill task must open capital build window: %+v", sawmill)
	}
	regiment := findMentorTask(st.Mentor.Tasks, "regiment")
	if regiment == nil || regiment.Window != "diplomacy" || regiment.Payload["tab"] != "army" {
		t.Fatalf("regiment task must open diplomacy army tab: %+v", regiment)
	}

	if !st.Research.Idle || st.Research.HintID == "" || st.Research.HintName == "" {
		t.Fatalf("idle research must expose recommendation: %+v", st.Research)
	}
	sv := app.GetScience()
	if sv.Recommended == nil || sv.Recommended.ID != st.Research.HintID {
		t.Fatalf("science recommended = %+v, want id %q", sv.Recommended, st.Research.HintID)
	}
	if res := app.SetResearch(sv.Recommended.ID); !res.OK {
		t.Fatalf("SetResearch recommended: %+v", res)
	}
	st = app.GetState()
	if st.Research.Idle || st.Research.ID == "" {
		t.Errorf("research must become active after one-click pick: %+v", st.Research)
	}
	if done := findMentorTask(st.Mentor.Tasks, "first_science"); done == nil || !done.Done {
		t.Errorf("first_science must be done after choosing a tech")
	}
	app.game.Tick()
	st = app.GetState()
	done := findMentorTask(st.Mentor.Tasks, "first_science")
	if done == nil || !done.Done || !done.Claimed {
		t.Errorf("first_science must be rewarded after tick: %+v", done)
	}
	_ = pid
}

// TestAppUpdate34ActionableHints: подсказки «как получить» в постройках,
// при заполненных местах и при нехватке инструментов для найма полка.
func TestAppUpdate34ActionableHints(t *testing.T) {
	app, _, pid := quietPolishApp(t)
	app.mu.Lock()
	c := app.game.Engine.Countries[pid]
	q, r := c.CapitalQ, c.CapitalR
	if c.Resources == nil {
		c.Resources = map[string]*simulation.Resource{}
	}
	for _, key := range []string{"wood", "stone", "tools"} {
		if c.Resources[key] == nil {
			c.Resources[key] = &simulation.Resource{Name: key, Price: 10}
		}
	}
	c.Resources["wood"].Quantity = 4
	c.Resources["stone"].Quantity = 2
	c.Resources["tools"].Quantity = 0
	c.Treasury = 600
	app.mu.Unlock()

	bv := app.GetBuild(q, r)
	var logging, farm *BuildingCard
	for i := range bv.Cards {
		switch bv.Cards[i].ID {
		case "logging":
			logging = &bv.Cards[i]
		case "farm":
			farm = &bv.Cards[i]
		}
	}
	if logging == nil || !logging.Recommended {
		t.Fatalf("logging must be marked as mentor recommendation: %+v", logging)
	}
	if farm == nil {
		t.Fatal("farm card missing")
	}
	if !strings.Contains(farm.Reason, "Дерево") || !strings.Contains(farm.Hint, "Лесопилка") {
		t.Errorf("farm must name missing wood and where to get it: reason=%q hint=%q", farm.Reason, farm.Hint)
	}
	if len(bv.Cards) > 0 && !bv.Cards[0].Recommended {
		t.Errorf("recommended building cards must be sorted first, got %q", bv.Cards[0].ID)
	}

	// Заполняем места под застройку и проверяем объяснение, как открыть новые.
	app.mu.Lock()
	tile := app.game.Engine.World.TileAt(q, r)
	used := app.game.Engine.TileSlotUsage(c, tile)
	slots := simulation.BuildingSlots(tile, c.Era)
	for _, b := range simulation.Buildings() {
		if used >= slots {
			break
		}
		if b.Level > 1 {
			continue
		}
		present := false
		for _, have := range tile.Buildings {
			if have == b.ID {
				present = true
				break
			}
		}
		if present {
			continue
		}
		tile.Buildings = append(tile.Buildings, b.ID)
		used++
	}
	app.mu.Unlock()
	bv = app.GetBuild(q, r)
	if bv.SlotsHint == "" {
		t.Fatalf("slots hint must be present when slots are full (%d/%d)", bv.SlotsUsed, bv.SlotsMax)
	}
	if !strings.Contains(bv.SlotsHint, "жителей") && !strings.Contains(bv.SlotsHint, "эпоху") {
		t.Errorf("slots hint must explain how to unlock more slots: %q", bv.SlotsHint)
	}

	dip := app.GetDiplomacy()
	if dip.Army.CapitalQ != q || dip.Army.CapitalR != r {
		t.Errorf("army panel capital coords = (%d;%d), want (%d;%d)", dip.Army.CapitalQ, dip.Army.CapitalR, q, r)
	}
	if dip.Army.CanRaise {
		t.Fatalf("recruiting must be unavailable with zero tools: %+v", dip.Army.Offer)
	}
	if dip.Army.ToolsHint == "" || !strings.Contains(dip.Army.ToolsHint, "Мастерская инструментов") || !strings.Contains(dip.Army.ToolsHint, "Рынок") {
		t.Errorf("tools hint missing or incomplete: reason=%q hint=%q", dip.Army.Offer.Reason, dip.Army.ToolsHint)
	}
}

// TestAppUpdate34RecommendedLawAndTotem: новичку рекомендуются первый закон
// (доступный и проходной в Совете) и первый тотем.
func TestAppUpdate34RecommendedLawAndTotem(t *testing.T) {
	app, _, _ := quietPolishApp(t)
	lv := app.GetLaws()
	if lv.ActiveCount != 0 || lv.Enacting != "" {
		t.Fatalf("fresh game must have no active laws: active=%d enacting=%q", lv.ActiveCount, lv.Enacting)
	}
	if lv.RecommendedID == "" {
		t.Fatalf("fresh game must recommend a first law: %+v", lv.Laws)
	}
	found := false
	for _, l := range lv.Laws {
		if l.ID == lv.RecommendedID {
			found = l.Recommended && l.Available && l.CouncilPasses && !l.Active && !l.Enacting
		}
	}
	if !found {
		t.Errorf("recommended law %q must be available, passing and marked recommended", lv.RecommendedID)
	}
	sa := app.GetStoneAge()
	totemRec := 0
	for _, tm := range sa.Totems {
		if tm.Recommended {
			totemRec++
			if tm.ID != "great_goose" || !tm.CanChoose {
				t.Errorf("recommended totem must be chooseable great_goose: %+v", tm)
			}
		}
	}
	if totemRec != 1 {
		t.Errorf("exactly one totem must be recommended before choosing, got %d", totemRec)
	}
}

// TestAppUpdate34WindowFocusNoopWithoutWails: переключение «поверх окон»
// безопасно без Wails-контекста (например, в тестах) и меняет флаг окна.
func TestAppUpdate34WindowFocusNoopWithoutWails(t *testing.T) {
	app, _, _ := quietPolishApp(t)
	if res := app.SetWindowFocus(true); !res.OK {
		t.Fatalf("SetWindowFocus(true): %+v", res)
	}
	if !app.windowTopmost {
		t.Errorf("windowTopmost must be true after focus")
	}
	if res := app.SetWindowFocus(false); !res.OK {
		t.Fatalf("SetWindowFocus(false): %+v", res)
	}
	if app.windowTopmost {
		t.Errorf("windowTopmost must be false after blur")
	}
	if res := app.QuitApp(); !res.OK {
		t.Errorf("QuitApp without Wails context must be a safe no-op: %+v", res)
	}
}

// TestAppUpdate34LanguagePersists: язык по умолчанию русский, SetLanguage
// переключает его, сохраняет в settings.json и отражает в состоянии.
func TestAppUpdate34LanguagePersists(t *testing.T) {
	app, _, _ := quietPolishApp(t)
	// Старый settings.json без поля language должен давать русский по умолчанию.
	app.mu.Lock()
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(app.settingsPath, []byte(`{"autosaveDays":120,"showTips":true,"autoResearch":true}`), 0o644); err != nil {
		t.Fatalf("write old settings: %v", err)
	}
	app.loadSettings()
	app.mu.Unlock()
	st := app.GetState()
	if st.Settings.Language != "ru" {
		t.Fatalf("default language = %q, want ru", st.Settings.Language)
	}
	if res := app.SetLanguage("en"); !res.OK {
		t.Fatalf("SetLanguage(en): %+v", res)
	}
	st = app.GetState()
	if st.Settings.Language != "en" {
		t.Fatalf("state language = %q, want en", st.Settings.Language)
	}
	raw, err := os.ReadFile(app.settingsPath)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	var saved map[string]any
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("parse settings: %v", err)
	}
	if saved["language"] != "en" {
		t.Errorf("settings.json language = %v, want en", saved["language"])
	}
	if res := app.SetLanguage("fr"); res.OK {
		t.Errorf("unsupported language must be rejected")
	}
	if res := app.SetLanguage("ru"); !res.OK {
		t.Fatalf("SetLanguage(ru): %+v", res)
	}
	if st := app.GetState(); st.Settings.Language != "ru" {
		t.Errorf("state language after switch back = %q, want ru", st.Settings.Language)
	}
}
