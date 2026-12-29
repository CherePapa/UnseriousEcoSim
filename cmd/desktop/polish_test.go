package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func quietPolishApp(t *testing.T) (*App, State, string) {
	t.Helper()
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
	// Убираем случайные события, чтобы проверять именно механику помощи.
	app.mu.Lock()
	app.game.Engine.EventsByEra = map[simulation.Era][]simulation.RandomEvent{}
	app.mu.Unlock()
	return app, app.GetState(), pid
}

// TestAutoResearchIsOnlyStarterHelp: в живой партии «Гусиный советник» делает
// только три стартовые подсказки и не ведёт пассивного игрока к научной победе.
func TestAutoResearchIsOnlyStarterHelp(t *testing.T) {
	app, _, pid := quietPolishApp(t)
	if !app.autoResearch || !app.game.Engine.PlayerAssist {
		t.Fatal("auto research must be on by default for a new game")
	}
	for i := 0; i < 240; i++ {
		app.game.Tick()
	}
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[pid]
	picks := c.AutoResearchPicks
	research := c.Research
	techs := len(c.Techs)
	manual := c.PlayerResearchManual
	app.mu.Unlock()
	if picks != simulation.AutoResearchMaxPicks {
		t.Errorf("auto research picks = %d, want %d", picks, simulation.AutoResearchMaxPicks)
	}
	if research != "" {
		t.Errorf("auto research must stop after %d picks, still researching %q", simulation.AutoResearchMaxPicks, research)
	}
	if techs != simulation.AutoResearchMaxPicks {
		t.Errorf("passive player learned %d techs in 240 days, want exactly %d starter techs", techs, simulation.AutoResearchMaxPicks)
	}
	if manual {
		t.Error("passive player must not be marked as manual researcher")
	}
	st := app.GetState()
	if !advisorTipIDs(st.Advisor)["science_idle"] {
		t.Errorf("advisor must prompt manual science after starter help ends: %+v", st.Advisor)
	}
	if st.GameOver != nil {
		t.Errorf("passive player must not win the game automatically: %+v", st.GameOver)
	}
	if sv := app.GetScience(); sv.TechCount > simulation.AutoResearchMaxPicks {
		t.Errorf("science victory impossible passively, tech count = %d", sv.TechCount)
	}
}

// TestManualResearchStopsAutoAssist: первый ручной выбор темы останавливает
// автоподсказки, а повторное включение автовыбора даёт ещё три подсказки.
func TestManualResearchStopsAutoAssist(t *testing.T) {
	app, _, pid := quietPolishApp(t)
	sv := app.GetScience()
	var pick *TechNode
	for i := range sv.Anchors {
		if sv.Anchors[i].State == "available" {
			pick = &sv.Anchors[i]
			break
		}
	}
	if pick == nil {
		t.Fatal("no available anchor tech")
	}
	if res := app.SetResearch(pick.ID); !res.OK {
		t.Fatalf("SetResearch: %+v", res)
	}
	// Даём технологии изучиться (событий нет, поэтому хватит 120 дней).
	for i := 0; i < 120; i++ {
		app.game.Tick()
	}
	app.mu.Lock()
	c := app.game.Engine.Countries[pid]
	manual := c.PlayerResearchManual
	picksAfterFirst := c.AutoResearchPicks
	techsBefore := len(c.Techs)
	researchAfterManual := c.Research
	app.mu.Unlock()
	if !manual {
		t.Error("manual SetResearch in live game must set PlayerResearchManual")
	}
	if picksAfterFirst != 0 {
		t.Errorf("manual pick must not count as auto pick: %d", picksAfterFirst)
	}
	if techsBefore != 1 || researchAfterManual != "" {
		t.Fatalf("after manual tech: techs=%d research=%q, want 1 and empty", techsBefore, researchAfterManual)
	}
	// Автопомощь не должна подхватывать исследование после ручного выбора.
	for i := 0; i < 30; i++ {
		app.game.Tick()
	}
	app.mu.Lock()
	if c.Research != "" || len(c.Techs) != 1 || c.AutoResearchPicks != 0 {
		t.Errorf("auto assist must stay off after manual choice: research=%q techs=%d picks=%d", c.Research, len(c.Techs), c.AutoResearchPicks)
	}
	app.mu.Unlock()
	st := app.GetState()
	if !advisorTipIDs(st.Advisor)["science_idle"] {
		t.Errorf("advisor must prompt science when research is manually idle: %+v", st.Advisor)
	}
	// Явно включаем автовыбор заново: советник снова помогает, но снова только 3 раза.
	if res := app.SetAutoResearch(false); !res.OK {
		t.Fatalf("SetAutoResearch(false): %+v", res)
	}
	if res := app.SetAutoResearch(true); !res.OK {
		t.Fatalf("SetAutoResearch(true): %+v", res)
	}
	app.game.Tick()
	app.mu.Lock()
	if c.PlayerResearchManual || c.AutoResearchPicks != 1 || c.Research == "" {
		t.Errorf("re-enabled auto research must give starter picks again: manual=%v picks=%d research=%q", c.PlayerResearchManual, c.AutoResearchPicks, c.Research)
	}
	app.mu.Unlock()
}

// TestBuildReasonNamesMissingResource: причина недоступности постройки называет
// конкретный ресурс и количества, а не общее «не хватает ресурсов».
func TestBuildReasonNamesMissingResource(t *testing.T) {
	app, st, pid := quietPolishApp(t)
	app.mu.Lock()
	c := app.game.Engine.Countries[pid]
	q, r := c.CapitalQ, c.CapitalR
	if c.Resources == nil {
		c.Resources = map[string]*simulation.Resource{}
	}
	if c.Resources["wood"] == nil {
		c.Resources["wood"] = &simulation.Resource{Name: "Дерево", Price: 15}
	}
	if c.Resources["stone"] == nil {
		c.Resources["stone"] = &simulation.Resource{Name: "Камень", Price: 12}
	}
	c.Resources["wood"].Quantity = 4
	c.Resources["stone"].Quantity = 2
	app.mu.Unlock()
	_ = st
	bv := app.GetBuild(q, r)
	var farm *BuildingCard
	for i := range bv.Cards {
		if bv.Cards[i].ID == "farm" {
			farm = &bv.Cards[i]
			break
		}
	}
	if farm == nil {
		t.Fatalf("farm card missing in build view: %+v", bv.Cards)
	}
	if farm.CanQueue {
		t.Fatal("farm must be unavailable with 4 wood")
	}
	for _, want := range []string{"Дерево", "есть 4", "нужно 15"} {
		if !strings.Contains(farm.Reason, want) {
			t.Errorf("farm reason %q must contain %q", farm.Reason, want)
		}
	}
	if strings.Contains(farm.Reason, "не хватает ресурсов на складе") {
		t.Errorf("farm reason must not be generic: %q", farm.Reason)
	}
}

// TestSawmillThenFarmNoLongerSoftlocksWood: после Лесопилки город больше не
// съедает весь запас дерева, и новичок может накопить 15 дерева на Ферму.
func TestSawmillThenFarmNoLongerSoftlocksWood(t *testing.T) {
	app, _, pid := quietPolishApp(t)
	app.mu.Lock()
	c := app.game.Engine.Countries[pid]
	q, r := c.CapitalQ, c.CapitalR
	if c.Resources == nil {
		c.Resources = map[string]*simulation.Resource{}
	}
	if c.Resources["wood"] == nil {
		c.Resources["wood"] = &simulation.Resource{Name: "Дерево", Price: 15}
	}
	woodStart := c.Resources["wood"].Quantity
	app.mu.Unlock()
	bv := app.GetBuild(q, r)
	var sawmill *BuildingCard
	for i := range bv.Cards {
		if bv.Cards[i].ID == "logging" && bv.Cards[i].CanQueue {
			sawmill = &bv.Cards[i]
			break
		}
	}
	if sawmill == nil {
		t.Fatalf("logging must be available on day 0: %+v", bv.Cards)
	}
	if res := app.QueueBuilding(q, r, "logging"); !res.OK {
		t.Fatalf("QueueBuilding logging: %+v", res)
	}
	for i := 0; i < 30; i++ {
		app.game.Tick()
	}
	app.mu.Lock()
	woodAfter := c.Resources["wood"].Quantity
	app.mu.Unlock()
	if woodAfter < 15 {
		t.Fatalf("wood after sawmill and 30 days = %.1f (started %.0f), want >= 15 so Farm is buildable", woodAfter, woodStart)
	}
	bv = app.GetBuild(q, r)
	farmOK := false
	for _, card := range bv.Cards {
		if card.ID == "farm" && card.CanQueue {
			farmOK = true
		}
	}
	if !farmOK {
		t.Errorf("farm must be buildable after sawmill accumulates wood (wood=%.1f): %+v", woodAfter, bv.Cards)
	}
}

// TestAdvisorSpacingStopsDailySpam: повторяющиеся советы показываются с паузой,
// а не каждый день (при этом первый показ остаётся).
func TestAdvisorSpacingStopsDailySpam(t *testing.T) {
	app, _, pid := quietPolishApp(t)
	app.mu.Lock()
	e := app.game.Engine
	p := e.Countries[pid]
	p.Pretenders = append(p.Pretenders, &simulation.Pretender{ID: "test-p1", Name: "Иван", Origin: "bastard", Claim: 40, Plot: 10, Support: 20})
	// 0.37: советы сортируются по важности, поэтому убираем более приоритетные
	// (наука, стройка, каменный век), чтобы проверить именно паузу претендентов.
	p.Techs = append(p.Techs, "bronze_working")
	p.Research = "stone_tools"
	p.StoneStage = 3
	p.Treasury = 0
	app.advisorShownDay = map[string]int{} // начинаем проверку с чистого листа
	e.Time = 10
	app.mu.Unlock()
	if !advisorTipIDs(app.GetState().Advisor)["pretenders"] {
		t.Fatalf("pretenders tip must appear on first check: %+v", app.GetState().Advisor)
	}
	app.mu.Lock()
	e.Time = 11
	app.mu.Unlock()
	if advisorTipIDs(app.GetState().Advisor)["pretenders"] {
		t.Errorf("pretenders tip must not repeat on the next day: %+v", app.GetState().Advisor)
	}
	app.mu.Lock()
	e.Time = 38 // 10 + 28 (новая пауза претендентов в 0.37)
	app.mu.Unlock()
	if !advisorTipIDs(app.GetState().Advisor)["pretenders"] {
		t.Errorf("pretenders reminder must return after cooldown: %+v", app.GetState().Advisor)
	}
}
