package main

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func desktopEstateLoyalty(c *simulation.Country, id string) float64 {
	if c == nil {
		return -1
	}
	for _, st := range c.Estates {
		if st.ID == id {
			return st.Loyalty
		}
	}
	return -1
}

// TestAppUpdate31AnxietyFlow проверяет «Век тревог» через Wails-бэкенд:
// окно, трудовой спор, пакт, биржу, городские работы, сохранение и загрузку.
func TestAppUpdate31AnxietyFlow(t *testing.T) {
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
	if !st.Anxiety.Ready || st.Anxiety.CyclePhase == "" || st.Anxiety.Confidence <= 0 {
		t.Fatalf("state anxiety summary missing after StartGame: %+v", st.Anxiety)
	}
	view := app.GetAnxiety()
	if !view.Ready || view.CyclePhase != "recovery" || view.Confidence != 52 || len(view.Movements) != 4 || len(view.Actions) != 5 {
		t.Fatalf("anxiety view wrong after start: phase=%q conf=%v movements=%d actions=%d", view.CyclePhase, view.Confidence, len(view.Movements), len(view.Actions))
	}
	if view.Dispute != nil {
		t.Errorf("new game must not start with a labor dispute: %+v", view.Dispute)
	}
	if res := app.AnxietyAction("no_such_action", "", ""); res.OK {
		t.Error("unknown anxiety action must fail")
	}
	if res := app.AnxietyAction("choose_pact", "", "workers"); res.OK {
		t.Error("pact before Early Modern must fail")
	}

	// Индустриальная страна с ресурсами и высоким рабочим движением.
	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	player.Era = simulation.EraIndustrial
	player.Techs = append(player.Techs,
		"fire", "stone_tools", "pottery", "bronze_working", "writing", "ancient_civilization",
		"bloomery", "wheel", "rhetoric", "feudal_order", "printing_press", "steam_engine")
	player.Treasury = 3000
	player.LaughPoints = 300
	for _, good := range []string{"wheat", "wood", "tools", "stone", "iron", "coal", "steel", "glass", "paper", "cloth"} {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = 800
	}
	e.EnsureIndustrialAge(player)
	player.LaborStance = ""
	player.LaborMovement = 68
	player.LaborDisputeNextDay = 0
	player.SocialAnxiety = 50
	player.Sanitation = 45
	e.Time = 100
	e.Tick()
	app.mu.Unlock()

	view = app.GetAnxiety()
	if view.Dispute == nil {
		t.Fatal("tick must start a labor dispute at high labor movement")
	}
	if view.Dispute.DaysLeft != simulation.LaborDisputeDays || view.Dispute.Severity < 1 || view.Dispute.Title == "" {
		t.Errorf("dispute view wrong: %+v", view.Dispute)
	}
	if view.Dispute.NegotiateCost <= 0 || view.Dispute.ConcedeCost <= view.Dispute.NegotiateCost || view.Dispute.SuppressCost != simulation.LaborDisputeSuppressCost {
		t.Errorf("dispute costs wrong: %+v", view.Dispute)
	}
	if !view.Dispute.CanNegotiate || !view.Dispute.CanConcede || !view.Dispute.CanSuppress {
		t.Errorf("dispute actions should be available with full treasury: %+v", view.Dispute)
	}
	st = app.GetState()
	if st.Anxiety.Dispute == nil || st.Anxiety.Dispute.Title != view.Dispute.Title {
		t.Errorf("state summary missing dispute: %+v", st.Anxiety)
	}

	// Переговоры по спору.
	workersBefore := 0.0
	app.mu.Lock()
	workersBefore = desktopEstateLoyalty(player, "workers")
	treasuryBefore := player.Treasury
	app.mu.Unlock()
	if res := app.AnxietyAction("dispute_negotiate", "", ""); !res.OK {
		t.Fatalf("dispute_negotiate: %+v", res)
	}
	view = app.GetAnxiety()
	if view.Dispute != nil {
		t.Errorf("dispute must end after negotiate: %+v", view.Dispute)
	}
	app.mu.Lock()
	if player.LaborDisputesResolved != 1 || player.LaborConcessions != 1 || player.LaborDisputeNextDay != e.Time+simulation.LaborDisputeCooldownDays {
		t.Errorf("dispute counters wrong: resolved=%d concessions=%d next=%d time=%d", player.LaborDisputesResolved, player.LaborConcessions, player.LaborDisputeNextDay, e.Time)
	}
	if player.Treasury >= treasuryBefore {
		t.Errorf("negotiate must cost treasury: %v -> %v", treasuryBefore, player.Treasury)
	}
	if got := desktopEstateLoyalty(player, "workers"); got <= workersBefore {
		t.Errorf("negotiate must raise workers loyalty: %v -> %v", workersBefore, got)
	}
	app.mu.Unlock()
	if res := app.AnxietyAction("dispute_negotiate", "", ""); res.OK {
		t.Error("dispute action without dispute must fail")
	}

	// Пакт с движением (первый бесплатно), смена на кулдауне недоступна.
	view = app.GetAnxiety()
	for _, m := range view.Movements {
		if m.ID == "workers" && (!m.CanChoose || m.Effects == "") {
			t.Errorf("workers pact should be available: %+v", m)
		}
	}
	if res := app.AnxietyAction("choose_pact", "", "workers"); !res.OK {
		t.Fatalf("choose_pact workers: %+v", res)
	}
	view = app.GetAnxiety()
	if view.PactID != "workers" || view.PactTitle == "" || view.PactCooldown != simulation.AnxietyPactCooldownDays || view.PactDesc == "" {
		t.Errorf("pact view wrong: id=%q title=%q cd=%d", view.PactID, view.PactTitle, view.PactCooldown)
	}
	if res := app.AnxietyAction("choose_pact", "", "workers"); res.OK {
		t.Error("same pact must fail")
	}
	if res := app.AnxietyAction("choose_pact", "", "reformers"); res.OK {
		t.Error("pact change during cooldown must fail")
	}
	st = app.GetState()
	if st.Anxiety.PactID != "workers" || st.Anxiety.PactTitle == "" {
		t.Errorf("state summary pact missing: %+v", st.Anxiety)
	}

	// Кампания спокойствия и биржевые действия.
	app.mu.Lock()
	player.SocialAnxiety = 50
	player.AnxietyCooldowns = map[string]int{}
	e.Anxiety.Confidence = 45
	e.Anxiety.CyclePhase = "recession"
	app.mu.Unlock()
	view = app.GetAnxiety()
	campaignOK, calmOK, bailoutOK := false, false, false
	for _, a := range view.Actions {
		switch a.ID {
		case "campaign":
			campaignOK = a.CanDo
		case "calm_market":
			calmOK = a.CanDo
		case "bailout_banks":
			bailoutOK = a.CanDo
		}
	}
	if !campaignOK || !calmOK || !bailoutOK {
		t.Errorf("actions should be available: campaign=%v calm=%v bailout=%v", campaignOK, calmOK, bailoutOK)
	}
	app.mu.Lock()
	anxietyBefore := player.SocialAnxiety
	app.mu.Unlock()
	if res := app.AnxietyAction("campaign", "", ""); !res.OK {
		t.Fatalf("campaign: %+v", res)
	}
	view = app.GetAnxiety()
	if view.Anxiety >= anxietyBefore || view.Actions[0].CooldownLeft == 0 {
		t.Errorf("campaign effects missing: anxiety %v -> %v cd=%d", anxietyBefore, view.Anxiety, view.Actions[0].CooldownLeft)
	}
	if res := app.AnxietyAction("calm_market", "", ""); !res.OK {
		t.Fatalf("calm_market: %+v", res)
	}
	view = app.GetAnxiety()
	if view.Confidence < 55 {
		t.Errorf("calm_market must raise confidence: %v", view.Confidence)
	}
	if res := app.AnxietyAction("bailout_banks", "", ""); !res.OK {
		t.Fatalf("bailout_banks: %+v", res)
	}
	view = app.GetAnxiety()
	if view.Confidence < 70 {
		t.Errorf("bailout must raise confidence: %v", view.Confidence)
	}
	if res := app.AnxietyAction("bailout_banks", "", ""); res.OK {
		t.Error("bailout during cooldown must fail")
	}

	// Городские работы.
	app.mu.Lock()
	player.Sanitation = 40
	player.AnxietyCooldowns = map[string]int{}
	stoneBefore := player.Resources["stone"].Quantity
	treasuryBefore = player.Treasury
	app.mu.Unlock()
	view = app.GetAnxiety()
	for _, a := range view.Actions {
		if (a.ID == "works_small" || a.ID == "works_big") && !a.CanDo {
			t.Errorf("%s should be available: %s", a.ID, a.Reason)
		}
	}
	if res := app.AnxietyAction("works_small", "", ""); !res.OK {
		t.Fatalf("works_small: %+v", res)
	}
	if res := app.AnxietyAction("works_big", "", ""); !res.OK {
		t.Fatalf("works_big: %+v", res)
	}
	app.mu.Lock()
	if player.Sanitation < 40+simulation.AnxietyWorksSmallGain+simulation.AnxietyWorksBigGain-1e-6 {
		t.Errorf("sanitation after works = %v, want >= %v", player.Sanitation, 40+simulation.AnxietyWorksSmallGain+simulation.AnxietyWorksBigGain)
	}
	if player.Resources["stone"].Quantity != stoneBefore-simulation.AnxietyWorksBigStone {
		t.Errorf("stone after works_big = %v, want %v", player.Resources["stone"].Quantity, stoneBefore-simulation.AnxietyWorksBigStone)
	}
	wantTreasury := treasuryBefore - simulation.AnxietyWorksSmallCost - simulation.AnxietyWorksBigCost
	if math.Abs(player.Treasury-wantTreasury) > 1e-6 {
		t.Errorf("works must cost treasury: %v -> %v, want %v", treasuryBefore, player.Treasury, wantTreasury)
	}
	app.mu.Unlock()

	// Сохранение и загрузка с активным спором.
	app.mu.Lock()
	player.LaborDispute = &simulation.LaborDispute{
		ID: "dispute-save-1", Demand: "wages", Title: "Прибавка к жалованью",
		Text: "Рабочие требуют прибавки", Flavor: "Хлеба и зрелищ", Severity: 1, DaysLeft: 5, StartedDay: e.Time,
	}
	e.Anxiety.Confidence = 33
	e.Anxiety.CyclePhase = "panic"
	app.mu.Unlock()
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	app.mu.Lock()
	player.MovementPact = ""
	player.AnxietyCooldowns = map[string]int{}
	player.LaborDispute = nil
	player.SocialAnxiety = 0
	player.Sanitation = 100
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetAnxiety()
	if view.PactID != "workers" || view.CyclePhase != "panic" || view.Confidence != 33 {
		t.Errorf("anxiety state not restored: pact=%q phase=%q conf=%v", view.PactID, view.CyclePhase, view.Confidence)
	}
	if view.Dispute == nil || view.Dispute.ID != "dispute-save-1" || view.Dispute.DaysLeft != 5 {
		t.Errorf("labor dispute not restored: %+v", view.Dispute)
	}
	if view.Anxiety <= 0 || view.Sanitation >= 100 {
		t.Errorf("country anxiety/sanitation not restored: anxiety=%v sanitation=%v", view.Anxiety, view.Sanitation)
	}
	if res := app.AnxietyAction("dispute_concede", "", ""); !res.OK {
		t.Fatalf("dispute_concede after load: %+v", res)
	}
	view = app.GetAnxiety()
	if view.Dispute != nil {
		t.Errorf("dispute must clear after concede: %+v", view.Dispute)
	}
}
