package main

import (
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate26EarlyModernFlow проверяет «Порох и типографии» через Wails-бэкенд.
func TestAppUpdate26EarlyModernFlow(t *testing.T) {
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

	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	player.Era = simulation.EraEarlyModern
	player.Techs = append(player.Techs,
		"fire", "stone_tools", "pottery", "bronze_working", "writing", "ancient_civilization",
		"bloomery", "wheel", "rhetoric", "feudal_order", "printing_press")
	player.Treasury = 5000
	player.LaughPoints = 200
	for _, good := range []string{"wheat", "wood", "tools", "wool", "pottery", "stone", "iron", "paper", "glass", "gunpowder", "cloth", "tea", "salt", "wine"} {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = 800
	}
	e.EnsureEarlyModernAges()
	e.EnsureEarlyModernAge(player)
	app.mu.Unlock()

	st = app.GetState()
	if !st.EarlyModern.Ready || !st.EarlyModern.InEarlyModern || st.EarlyModern.StageTitle == "" {
		t.Fatalf("state early modern summary missing: %+v", st.EarlyModern)
	}
	view := app.GetEarlyModernAge()
	if !view.InEarlyModern || len(view.Paths) != 4 || len(view.Institutions) != 8 || len(view.HeresyStances) != 3 {
		t.Fatalf("early modern view wrong: paths=%d institutions=%d stances=%d", len(view.Paths), len(view.Institutions), len(view.HeresyStances))
	}
	if !view.IndustrialBlocked || view.IndustrialReason == "" {
		t.Errorf("industrial era must be blocked at stage 0")
	}
	if !view.CanLoan || !view.CanExpedition {
		t.Errorf("loan/expedition should be available: loan=%v (%s) exp=%v (%s)", view.CanLoan, view.LoanReason, view.CanExpedition, view.ExpeditionReason)
	}

	if res := app.EarlyModernAction("choose_path", "", "mercantilism"); !res.OK {
		t.Fatalf("choose_path: %+v", res)
	}
	view = app.GetEarlyModernAge()
	if view.PathID != "mercantilism" || view.PathTitle != "Меркантилизм" {
		t.Errorf("path not reflected: %q %q", view.PathID, view.PathTitle)
	}
	if res := app.EarlyModernAction("commission_institution", "", "observatory"); !res.OK {
		t.Fatalf("commission_institution: %+v", res)
	}
	if res := app.EarlyModernAction("take_loan", "", ""); !res.OK {
		t.Fatalf("take_loan: %+v", res)
	}
	if res := app.EarlyModernAction("start_expedition", "", ""); !res.OK {
		t.Fatalf("start_expedition: %+v", res)
	}
	if res := app.EarlyModernAction("choose_heresy", "", "tolerate"); !res.OK {
		t.Fatalf("choose_heresy: %+v", res)
	}
	view = app.GetEarlyModernAge()
	if view.InstitutionsBuilt != 1 || view.Loans != 1 || view.LoanCooldown <= 0 {
		t.Errorf("institution/loan state wrong: inst=%d loans=%d cd=%d", view.InstitutionsBuilt, view.Loans, view.LoanCooldown)
	}
	if view.ActiveExpedition == nil || view.ActiveExpedition.DaysLeft <= 0 || view.ActiveExpedition.Success <= 0 {
		t.Errorf("active expedition not shown: %+v", view.ActiveExpedition)
	}
	if view.HeresyStanceID != "tolerate" || view.HeresyStanceTitle != "Веротерпимость" {
		t.Errorf("heresy stance wrong: %q %q", view.HeresyStanceID, view.HeresyStanceTitle)
	}

	// «Своя церковь» требует ереси 30+; при ереси 50 — доступна.
	if res := app.EarlyModernAction("choose_heresy", "", "lead"); res.OK {
		t.Error("lead stance at low heresy must fail")
	}
	app.mu.Lock()
	player.Heresy = 50
	app.mu.Unlock()
	if res := app.EarlyModernAction("choose_heresy", "", "lead"); !res.OK {
		t.Fatalf("choose_heresy lead: %+v", res)
	}
	view = app.GetEarlyModernAge()
	if view.HeresyStanceID != "lead" || view.Heresy > 9 {
		t.Errorf("lead stance state wrong: %q heresy=%v", view.HeresyStanceID, view.Heresy)
	}
	if res := app.EarlyModernAction("no_such_action", "", ""); res.OK {
		t.Error("unknown early modern action must fail")
	}

	// Сохранение и загрузка.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	app.mu.Lock()
	player.EarlyModernPath = ""
	player.EarlyModernInstitutions = nil
	player.EarlyModernExpedition = nil
	player.HeresyStance = ""
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetEarlyModernAge()
	if view.PathID != "mercantilism" || view.InstitutionsBuilt != 1 || view.Loans != 1 || view.ActiveExpedition == nil || view.HeresyStanceID != "lead" {
		t.Errorf("early modern state not restored: path=%q inst=%d loans=%d exp=%+v stance=%q",
			view.PathID, view.InstitutionsBuilt, view.Loans, view.ActiveExpedition, view.HeresyStanceID)
	}
	if st := app.GetState(); !st.EarlyModern.InEarlyModern || st.EarlyModern.PathID != "mercantilism" || st.EarlyModern.Institutions != 1 {
		t.Errorf("state early modern summary not restored: %+v", st.EarlyModern)
	}

	// Доводим страну до «Просвещённого века»: гейт Индустриальной эры открывается.
	app.mu.Lock()
	player = app.game.Engine.Countries[pid]
	player.EarlyModernStage = 2
	player.EarlyModernPoints = 400
	app.game.Tick()
	app.mu.Unlock()
	view = app.GetEarlyModernAge()
	if view.Stage != 3 || view.StageTitle != "Просвещённый век" || view.IndustrialBlocked || view.NextStageTitle != "" {
		t.Errorf("late stage state wrong: stage=%d %q blocked=%v next=%q", view.Stage, view.StageTitle, view.IndustrialBlocked, view.NextStageTitle)
	}
}
