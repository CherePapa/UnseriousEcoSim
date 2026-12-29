package main

import (
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate07Flow проверяет обновление 0.7: двор и должности, тайную
// канцелярию и экспедиции через Wails-бэкенд.
func TestAppUpdate07Flow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	playerID := st.Countries[0].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	engine := app.game.Engine
	p := engine.Countries[playerID]

	// Двор: 4 должности, 6 кандидатов, назначение и отставка.
	sv := app.GetStates()
	if len(sv.Court.Slots) != 4 || len(sv.Court.Candidates) != 6 || sv.Court.Total != 4 || sv.Court.Filled != 0 {
		t.Fatalf("court view wrong: %+v", sv.Court)
	}
	candidate := sv.Court.Candidates[0]
	if res := app.AppointCourtier("chancellor", candidate.ID); !res.OK {
		t.Fatalf("AppointCourtier: %+v", res)
	}
	sv = app.GetStates()
	if sv.Court.Filled != 1 || sv.Court.Salary <= 0 || sv.Court.Slots[0].Courtier == nil {
		t.Errorf("court after appointment wrong: %+v", sv.Court)
	}
	if mv := app.GetMarket(); mv.ExpenseCourt <= 0 {
		t.Errorf("budget must include court salary, got expenseCourt=%v", mv.ExpenseCourt)
	}
	if res := app.AppointCourtier("chancellor", sv.Court.Candidates[0].ID); res.OK {
		t.Error("occupied slot must reject appointment")
	}
	if res := app.DismissCourtier("chancellor"); !res.OK {
		t.Fatalf("DismissCourtier: %+v", res)
	}
	if sv = app.GetStates(); sv.Court.Filled != 0 {
		t.Errorf("court after dismissal filled = %d, want 0", sv.Court.Filled)
	}

	// Тайная канцелярия: цели, миссии, кулдаун.
	dv := app.GetDiplomacy()
	if len(dv.Espionage.Targets) != 21 || dv.Espionage.Cooldown != 0 {
		t.Fatalf("espionage view wrong: targets=%d cooldown=%d", len(dv.Espionage.Targets), dv.Espionage.Cooldown)
	}
	target := dv.Espionage.Targets[0]
	if len(target.Missions) != 6 {
		t.Errorf("missions = %d, want 6", len(target.Missions))
	}
	p.Treasury = 2000
	if res := app.RunEspionage(target.ID, "incite_unrest"); !res.OK || res.Message == "" {
		t.Fatalf("RunEspionage: %+v", res)
	}
	if p.SpyCooldown != simulation.EspionageCooldownDays {
		t.Errorf("spy cooldown = %d, want %d", p.SpyCooldown, simulation.EspionageCooldownDays)
	}
	if res := app.RunEspionage(target.ID, "spread_rumor"); res.OK {
		t.Error("second espionage during cooldown must fail")
	}

	// Экспедиции: каталог, старт, запрет второй, прогресс в Альманахе.
	al := app.GetAlmanac()
	if len(al.Expeditions) != 6 || al.RelicsTotal != 6 || al.RelicsCollected != 0 {
		t.Fatalf("expedition catalog wrong: %+v", al.Expeditions)
	}
	p.Era = simulation.EraBronze
	p.Treasury = 2000
	p.Resources["wood"] = &simulation.Resource{Name: "Дерево", Price: 15, Quantity: 100}
	p.Resources["tools"] = &simulation.Resource{Name: "Инструменты", Price: 90, Quantity: 100}
	if res := app.StartExpedition("spice_isles"); !res.OK {
		t.Fatalf("StartExpedition: %+v", res)
	}
	al = app.GetAlmanac()
	if al.Expedition == nil || al.Expedition.ID != "spice_isles" || al.Expedition.DaysLeft != 60 {
		t.Errorf("expedition order missing in almanac: %+v", al.Expedition)
	}
	if res := app.StartExpedition("cactus_country"); res.OK {
		t.Error("second expedition while one is active must fail")
	}
}

// TestAppCouncilAndBankFlow проверяет обновление 0.6: Совет сословий,
// голосование по реформам и банк/кредиты через Wails-бэкенд.
// TestAppCourtAndCouncilPetitionsFlow проверяет, что вкладка «Двор» не
// падает на пустых списках (срезы не null), и что петиции сословий
// выносятся на Совет, исполняются и отклоняются через Wails-команды.
func TestAppCourtAndCouncilPetitionsFlow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	playerID := st.Countries[0].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	sv := app.GetStates()
	if sv.GreatPeople == nil || sv.Crises == nil || sv.Memes == nil {
		t.Errorf("court slices must be non-nil for JSON: greatPeople=%v crises=%v memes=%v", sv.GreatPeople, sv.Crises, sv.Memes)
	}
	if sv.Council.Petitions == nil {
		t.Error("council petitions slice must be non-nil")
	}
	e := app.game.Engine
	p := e.Countries[playerID]
	p.Treasury = 3000
	if p.Resources == nil {
		p.Resources = map[string]*simulation.Resource{}
	}
	for _, key := range []string{"wood", "stone", "tools", "paper", "wheat", "iron"} {
		p.Resources[key] = &simulation.Resource{Name: key, Quantity: 500}
	}
	for _, est := range p.Estates {
		if est != nil {
			est.Loyalty = 90
		}
	}
	sv = app.GetStates()
	if len(sv.Council.Petitions) != simulation.CouncilProposalSlots {
		t.Fatalf("petitions = %d, want %d: %+v", len(sv.Council.Petitions), simulation.CouncilProposalSlots, sv.Council.Petitions)
	}
	for _, prop := range sv.Council.Petitions {
		if prop.ID == "" || prop.Title == "" || prop.Description == "" || prop.Effect == "" || prop.EstateName == "" || prop.KindTitle == "" {
			t.Errorf("incomplete petition view: %+v", prop)
		}
		if !prop.CanVote {
			t.Errorf("petition must be affordable/votable in test setup: %+v", prop)
		}
	}
	first := sv.Council.Petitions[0]
	if res := app.VoteCouncilProposal(first.ID); !res.OK {
		t.Fatalf("VoteCouncilProposal: %+v", res)
	}
	sv = app.GetStates()
	if p.CouncilPetitions != 1 {
		t.Errorf("CouncilPetitions = %d, want 1", p.CouncilPetitions)
	}
	if len(sv.Council.Petitions) != simulation.CouncilProposalSlots {
		t.Errorf("council must refill petitions after vote, got %d", len(sv.Council.Petitions))
	}
	for _, prop := range sv.Council.Petitions {
		if prop.ID == first.ID {
			t.Errorf("executed petition %q must be removed", first.ID)
		}
	}
	second := sv.Council.Petitions[0]
	if res := app.DismissCouncilProposal(second.ID); !res.OK {
		t.Fatalf("DismissCouncilProposal: %+v", res)
	}
	sv = app.GetStates()
	for _, prop := range sv.Council.Petitions {
		if prop.ID == second.ID {
			t.Errorf("dismissed petition %q must be removed", second.ID)
		}
	}
	if len(sv.Council.Petitions) != simulation.CouncilProposalSlots {
		t.Errorf("council must refill after dismissal, got %d", len(sv.Council.Petitions))
	}
	if res := app.VoteCouncilProposal("missing-id"); res.OK {
		t.Error("voting for unknown petition must fail")
	}
}

// TestAppUpdate09Flow проверяет обновление 0.9 через Wails-команды:
// имена и благоустройство городов, выбор устава и городские здания сословий.
func TestAppUpdate09Flow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	playerID := st.Countries[0].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	e := app.game.Engine
	p := e.Countries[playerID]
	var tile *simulation.Tile
	for _, tl := range e.World.TilesByOwner(playerID) {
		if tl.Terrain != simulation.TerrainSea {
			tile = tl
			break
		}
	}
	if tile == nil {
		t.Fatal("player has no land tile")
	}
	tile.City = 2
	tile.Population = 3000
	tile.CityName = ""
	tile.CityProsperity = 0
	tile.CitySpecialty = ""
	tile.CityBuildings = nil
	tile.CityBuilding = ""
	tile.CityBuildingDays = 0
	p.Treasury = 2000
	if p.Resources == nil {
		p.Resources = map[string]*simulation.Resource{}
	}
	for _, key := range []string{"wood", "stone", "tools", "paper", "wheat", "clothes", "fish", "tea", "beer"} {
		p.Resources[key] = &simulation.Resource{Name: key, Quantity: 500}
	}
	q, r := tile.Q, tile.R
	if res := app.SelectTile(q, r); !res.OK {
		t.Fatalf("SelectTile: %+v", res)
	}
	sel := app.GetState().Selected
	if sel == nil || sel.City != 2 {
		t.Fatalf("selected city view missing: %+v", sel)
	}
	if sel.CityName == "" {
		t.Error("city view must show a city name")
	}
	if sel.CityProsperity != simulation.CityProsperityDefault {
		t.Errorf("city prosperity = %d, want %d", sel.CityProsperity, simulation.CityProsperityDefault)
	}
	if len(sel.CitySpecialtyOptions) != 4 {
		t.Errorf("specialty options = %d, want 4", len(sel.CitySpecialtyOptions))
	}
	if len(sel.CityBuildOptions) != 8 {
		t.Errorf("city build options = %d, want 8", len(sel.CityBuildOptions))
	}
	for _, opt := range sel.CityBuildOptions {
		if opt.ID == "noble_assembly" && !opt.CanBuild {
			t.Errorf("noble_assembly must be buildable: %s", opt.Reason)
		}
	}

	// Игрок вручную выбирает устав города.
	if res := app.ChooseCitySpecialty(q, r, simulation.CitySpecTrade); !res.OK {
		t.Fatalf("ChooseCitySpecialty: %+v", res)
	}
	sel = app.GetState().Selected
	if sel == nil || sel.CitySpecialty != simulation.CitySpecTrade || sel.CitySpecialtyTitle == "" {
		t.Errorf("specialty not reflected in view: %+v", sel)
	}
	if res := app.ChooseCitySpecialty(q, r, simulation.CitySpecCraft); res.OK {
		t.Error("second specialty choice must be rejected")
	}

	// Городское здание сословия: списание, стройка, завершение.
	beforeTreasury := p.Treasury
	if res := app.StartCityBuilding(q, r, "noble_assembly"); !res.OK {
		t.Fatalf("StartCityBuilding: %+v", res)
	}
	if diff := beforeTreasury - p.Treasury; diff < 120-1e-6 || diff > 120+1e-6 {
		t.Errorf("city building treasury cost = %v, want 120", diff)
	}
	sel = app.GetState().Selected
	if sel == nil || sel.CityBuildingActive == "" || sel.CityBuildingDays != 12 {
		t.Errorf("active city building view wrong: %+v", sel)
	}
	if res := app.StartCityBuilding(q, r, "parish_school"); res.OK {
		t.Error("second simultaneous city building must be rejected")
	}
	tile.CityBuildingDays = 1
	app.game.Tick()
	sel = app.GetState().Selected
	if sel == nil || len(sel.CityBuildings) != 1 || sel.CityBuildings[0].ID != "noble_assembly" || sel.CityBuildingActive != "" {
		t.Errorf("city building not completed in view: %+v", sel)
	}
	unlocked := false
	for _, id := range p.Achievements {
		if id == "city_lord" {
			unlocked = true
		}
	}
	if !unlocked {
		t.Errorf("city_lord achievement must unlock, got %v", p.Achievements)
	}
	for _, opt := range sel.CityBuildOptions {
		if opt.ID == "noble_assembly" && !opt.Built {
			t.Error("built city option must be marked built")
		}
	}
	if res := app.StartCityBuilding(q, r, "parish_school"); !res.OK {
		t.Fatalf("second city building: %+v", res)
	}
	tile.CityBuildingDays = 1
	app.game.Tick()
	if sel = app.GetState().Selected; sel == nil || len(sel.CityBuildings) != 2 {
		t.Errorf("second city building not built: %+v", sel)
	}

	// Карта тоже знает имя, устав и благоустройство города.
	found := false
	for _, wt := range app.GetWorld().Tiles {
		if wt.Q == q && wt.R == r {
			found = true
			if wt.CityName == "" || wt.CitySpecialty == "" || wt.CityProsperity <= 0 {
				t.Errorf("world tile city fields wrong: %+v", wt)
			}
		}
	}
	if !found {
		t.Error("player city tile not found in world view")
	}
}

// TestAppUpdate08Flow проверяет обновление 0.8 через Wails-команды:
// династические браки, вассалитет, аннексию и Великий конгресс.
func TestAppUpdate08Flow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	playerID := st.Countries[0].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	e := app.game.Engine
	p := e.Countries[playerID]
	p.Treasury = 1000
	overview := app.GetState().Overview
	if overview == nil {
		t.Fatal("overview is nil")
	}
	if overview.Vassals != 0 || overview.RoyalTies != 0 {
		t.Errorf("new game must start without vassals/royal ties: %+v", overview)
	}

	// Выбираем мирного соседа без сюзерена и вассалов.
	var target *DiploRow
	for _, row := range app.GetDiplomacy().Countries {
		if row.AtWar || row.IsVassal || row.IsOverlord || !row.Borders {
			continue
		}
		other := e.Countries[row.ID]
		if other == nil || other.Overlord != "" || e.IsAtWar(playerID, row.ID) {
			continue
		}
		copyRow := row
		target = &copyRow
		break
	}
	if target == nil {
		t.Fatal("no suitable target country")
	}

	// Династический брак.
	e.ChangeRelations(playerID, target.ID, 100)
	if res := app.DiplomacyAction("marriage", target.ID); !res.OK {
		t.Fatalf("marriage failed: %+v", res)
	}
	dv := app.GetDiplomacy()
	var married *DiploRow
	for i := range dv.Countries {
		if dv.Countries[i].ID == target.ID {
			married = &dv.Countries[i]
		}
	}
	if married == nil || !married.RoyalTie || married.CanMarry {
		t.Errorf("marriage row wrong: %+v", married)
	}
	if dv.MarriageCooldown != simulation.MarriageCooldownDays {
		t.Errorf("marriage cooldown = %d, want %d", dv.MarriageCooldown, simulation.MarriageCooldownDays)
	}
	if overview = app.GetState().Overview; overview == nil || overview.RoyalTies != 1 {
		t.Errorf("overview royalTies wrong: %+v", overview)
	}

	// Вассалитет: игрок заметно сильнее и отношения хорошие.
	p.GDP = 3_000_000
	e.Countries[target.ID].GDP = 50_000
	e.ChangeRelations(playerID, target.ID, 100)
	dv = app.GetDiplomacy()
	var vassalizable *DiploRow
	for i := range dv.Countries {
		if dv.Countries[i].ID == target.ID {
			vassalizable = &dv.Countries[i]
		}
	}
	if vassalizable == nil || !vassalizable.CanVassal {
		t.Fatalf("target must be vassalizable: %+v", vassalizable)
	}
	if res := app.DiplomacyAction("vassal", target.ID); !res.OK {
		t.Fatalf("vassal failed: %+v", res)
	}
	dv = app.GetDiplomacy()
	if len(dv.Vassals) != 1 || dv.Vassals[0] != target.Name {
		t.Errorf("diplomacy vassals = %v, want [%s]", dv.Vassals, target.Name)
	}
	var vassalRow *DiploRow
	for i := range dv.Countries {
		if dv.Countries[i].ID == target.ID {
			vassalRow = &dv.Countries[i]
		}
	}
	if vassalRow == nil || !vassalRow.IsVassal || vassalRow.CanAnnex || vassalRow.CanWar || vassalRow.CanAlly || vassalRow.VassalTribute <= 0 {
		t.Errorf("vassal row wrong: %+v", vassalRow)
	}
	if overview = app.GetState().Overview; overview == nil || overview.Vassals != 1 {
		t.Errorf("overview vassals wrong: %+v", overview)
	}
	// Освобождение и повторная присяга.
	if res := app.DiplomacyAction("release_vassal", target.ID); !res.OK {
		t.Fatalf("release_vassal failed: %+v", res)
	}
	if res := app.DiplomacyAction("vassal", target.ID); !res.OK {
		t.Fatalf("second vassal failed: %+v", res)
	}
	// После интеграции вассала можно присоединить.
	vassal := e.Countries[target.ID]
	vassal.VassalIntegration = simulation.VassalIntegrationDays
	dv = app.GetDiplomacy()
	canAnnex := false
	for _, row := range dv.Countries {
		if row.ID == target.ID {
			canAnnex = row.IsVassal && row.CanAnnex
		}
	}
	if !canAnnex {
		t.Fatal("integrated vassal must be annexable")
	}
	if res := app.DiplomacyAction("annex_vassal", target.ID); !res.OK {
		t.Fatalf("annex_vassal failed: %+v", res)
	}
	if e.Countries[target.ID] != nil || p.AnnexedVassals != 1 {
		t.Errorf("annex state wrong: exists=%v annexed=%d", e.Countries[target.ID] != nil, p.AnnexedVassals)
	}
	if overview = app.GetState().Overview; overview == nil || overview.Vassals != 0 {
		t.Errorf("vassals after annex = %+v", overview)
	}

	// Великий конгресс: открытие, голос, агитация, итоги.
	e.Time = 100
	e.CongressNext = 100
	app.game.Tick()
	dv = app.GetDiplomacy()
	if !dv.Congress.Active || dv.Congress.Number != 1 || dv.Congress.TopicTitle == "" || dv.Congress.DaysLeft != simulation.CongressSessionDays {
		t.Fatalf("congress view after opening: %+v", dv.Congress)
	}
	if dv.Congress.LobbyCost != simulation.CongressLobbyCost || dv.Congress.MaxLobby != simulation.CongressMaxLobby {
		t.Errorf("congress constants wrong in view: %+v", dv.Congress)
	}
	if overview = app.GetState().Overview; overview == nil || !overview.CongressActive || overview.CongressTitle == "" || overview.CongressDays <= 0 {
		t.Errorf("overview congress wrong: %+v", overview)
	}
	p.Treasury = 500
	if res := app.VoteCongress(1); !res.OK {
		t.Fatalf("VoteCongress: %+v", res)
	}
	if dv = app.GetDiplomacy(); !dv.Congress.PlayerVoted || dv.Congress.PlayerVote != 1 {
		t.Errorf("vote not reflected: %+v", dv.Congress)
	}
	if res := app.VoteCongress(1); res.OK {
		t.Error("repeating the same vote must be rejected")
	}
	if res := app.VoteCongress(-1); !res.OK {
		t.Fatalf("change vote to against: %+v", res)
	}
	if res := app.VoteCongress(1); !res.OK {
		t.Fatalf("change vote back to for: %+v", res)
	}
	if p.CongressVotes != 1 {
		t.Errorf("changing vote must not inflate CongressVotes: %d", p.CongressVotes)
	}
	if res := app.LobbyCongress(); !res.OK {
		t.Fatalf("LobbyCongress: %+v", res)
	}
	if dv = app.GetDiplomacy(); !dv.Congress.CanLobby || dv.Congress.Lobby != 1 {
		t.Errorf("lobby view wrong: %+v", dv.Congress)
	}
	if res := app.LobbyCongress(); !res.OK {
		t.Fatalf("second LobbyCongress: %+v", res)
	}
	if res := app.LobbyCongress(); res.OK {
		t.Error("third lobby in one session must fail")
	}
	e.Congress.DaysLeft = 1
	app.game.Tick()
	dv = app.GetDiplomacy()
	if dv.Congress.Active {
		t.Error("congress must resolve after session ends")
	}
	if len(dv.Congress.History) != 1 || !strings.Contains(dv.Congress.History[0], "Великий конгресс №1") {
		t.Errorf("congress history = %v", dv.Congress.History)
	}
	if overview = app.GetState().Overview; overview == nil || overview.CongressActive {
		t.Errorf("overview congress must be inactive after resolution: %+v", overview)
	}
}

func TestAppCouncilAndBankFlow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	playerID := st.Countries[0].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	engine := app.game.Engine
	p := engine.Countries[playerID]
	p.Treasury = 1000

	sv := app.GetStates()
	if sv.Council.Seats != 100 || sv.Council.YesThreshold != 50 || len(sv.Council.Estates) != 6 {
		t.Fatalf("council view wrong: %+v", sv.Council)
	}
	laws := app.GetLaws()
	if len(laws.Laws) != 56 {
		t.Errorf("laws = %d, want 56", len(laws.Laws))
	}
	foundFree, foundCharter, foundBank := false, false, false
	for _, l := range laws.Laws {
		switch l.ID {
		case "law_free_trade":
			foundFree = true
			if l.CouncilPasses || l.CouncilNote == "" {
				t.Errorf("free trade forecast wrong: %+v", l)
			}
		case "law_council_charter":
			foundCharter = true
			if !l.CouncilPasses {
				t.Errorf("council charter must pass forecast: %+v", l)
			}
		case "law_bank_charter":
			foundBank = true
		}
	}
	if !foundFree || !foundCharter || !foundBank {
		t.Errorf("new laws missing: free=%v charter=%v bank=%v", foundFree, foundCharter, foundBank)
	}
	// Пока совет против — реформа не запускается и казна цела.
	if res := app.EnactLaw("law_free_trade"); res.OK || res.Message == "" {
		t.Errorf("council must reject free trade: %+v", res)
	}
	if p.EnactingLaw != "" || p.CouncilApproved != 0 || p.Treasury != 1000 {
		t.Errorf("rejected reform changed state: enacting=%q approved=%d treasury=%v", p.EnactingLaw, p.CouncilApproved, p.Treasury)
	}
	// Довольные сословия и льготные налоги — и совет пропускает реформу.
	for _, est := range p.Estates {
		est.Loyalty = 80
	}
	p.TaxRate = "low"
	if res := app.EnactLaw("law_free_trade"); !res.OK {
		t.Fatalf("EnactLaw approved: %+v", res)
	}
	if p.EnactingLaw != "law_free_trade" || p.CouncilApproved != 1 {
		t.Errorf("approved reform state wrong: enacting=%q approved=%d", p.EnactingLaw, p.CouncilApproved)
	}

	// Банк: предложения, взятие, проценты, частичное и полное погашение.
	mv := app.GetMarket()
	if mv.Bank.TermDays != 240 || len(mv.Bank.Offers) != 4 || mv.Bank.DailyRatePct <= 0 {
		t.Fatalf("bank view wrong: %+v", mv.Bank)
	}
	p.Treasury = 100
	if res := app.TakeLoan(500); !res.OK {
		t.Fatalf("TakeLoan: %+v", res)
	}
	mv = app.GetMarket()
	if mv.Bank.Loan == nil || mv.Bank.Loan.Principal != 500 || mv.Bank.Loan.DaysLeft != 240 {
		t.Fatalf("loan missing in market view: %+v", mv.Bank.Loan)
	}
	if mv.ExpenseLoan <= 0 {
		t.Errorf("budget must include loan interest, got expenseLoan=%v", mv.ExpenseLoan)
	}
	if res := app.TakeLoan(200); res.OK {
		t.Error("second loan must fail while first is active")
	}
	if res := app.RepayLoan(200); !res.OK {
		t.Fatalf("RepayLoan partial: %+v", res)
	}
	if p.Loan == nil || p.Loan.Principal != 300 {
		t.Errorf("after partial repay loan = %+v", p.Loan)
	}
	if res := app.RepayLoan(300); !res.OK {
		t.Fatalf("RepayLoan full: %+v", res)
	}
	if p.Loan != nil || p.LoansRepaid != 1 {
		t.Errorf("loan must be closed: %+v repaid=%d", p.Loan, p.LoansRepaid)
	}

	// Регрессия 0.6.1: закон с невыполненным требованием технологии не должен
	// выглядеть доступным (раньше карточка падала ошибкой при нажатии).
	p.Era = simulation.EraBronze
	for _, l := range app.GetLaws().Laws {
		if l.ID == "law_public_schools" {
			if l.Available {
				t.Error("law_public_schools must be unavailable without Writing")
			}
			if !strings.Contains(l.Reason, "технология") {
				t.Errorf("law_public_schools reason = %q, want missing technology hint", l.Reason)
			}
		}
	}
}

// TestAppUpdate05Flow проверяет «Век абсурда»: Альманах, праздники,
// изобретения и великие стройки через Wails-бэкенд.
func TestAppUpdate05Flow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	playerID := st.Countries[0].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	al := app.GetAlmanac()
	if len(al.Festivals) != 6 || len(al.Wonders) != 22 || len(al.Inventions) != 24 || al.AchievementsTotal != 143 {
		t.Fatalf("almanac catalog sizes wrong: festivals=%d wonders=%d inventions=%d achievements=%d",
			len(al.Festivals), len(al.Wonders), len(al.Inventions), al.AchievementsTotal)
	}
	engine := app.game.Engine
	p := engine.Countries[playerID]
	p.Treasury = 5000
	for _, key := range []string{"wood", "stone", "wheat", "salt"} {
		p.Resources[key] = &simulation.Resource{Name: simulation.ResourceTitle(key), Price: 10, Quantity: 500}
	}
	if res := app.StartFestival("laugh_fair"); !res.OK {
		t.Fatalf("StartFestival: %+v", res)
	}
	al = app.GetAlmanac()
	if al.FestivalTitle != "Ярмарка смеха" || al.FestivalDays != 20 {
		t.Errorf("festival state in almanac wrong: title=%q days=%d", al.FestivalTitle, al.FestivalDays)
	}
	p.KnownInventions = []string{"stone_ipod"}
	if res := app.ResolveInvention("stone_ipod", true); !res.OK {
		t.Fatalf("ResolveInvention: %+v", res)
	}
	if len(p.Inventions) != 1 || p.Inventions[0] != "stone_ipod" {
		t.Errorf("invention not implemented: %v", p.Inventions)
	}
	if res := app.ResolveInvention("stone_ipod", false); res.OK {
		t.Error("resolving an already implemented invention must fail")
	}
	p.Era = simulation.EraBronze
	capTile := engine.CapitalTile(p)
	if capTile == nil {
		t.Fatal("no capital tile")
	}
	capTile.City = 1
	if res := app.StartWonder(capTile.Q, capTile.R, "wooden_pyramid"); !res.OK {
		t.Fatalf("StartWonder: %+v", res)
	}
	bv := app.GetBuild(capTile.Q, capTile.R)
	if bv.WonderOrder == nil || bv.WonderOrder.Wonder != "wooden_pyramid" {
		t.Errorf("wonder order missing in build view: %+v", bv.WonderOrder)
	}
	foundWonder := false
	for _, w := range bv.Wonders {
		if w.ID == "wooden_pyramid" {
			foundWonder = true
			if w.CanBuild {
				t.Error("wonder under construction must not be buildable again")
			}
		}
	}
	if !foundWonder {
		t.Error("wonders missing in build view")
	}
	if res := app.StartWonder(capTile.Q, capTile.R, "clay_colossus"); res.OK {
		t.Error("second wonder while one is under construction must fail")
	}
	// Сохранение и загрузка сохраняют состояние 0.5.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	app.BackToStart()
	saves := app.GetState().Saves
	if len(saves) == 0 {
		t.Fatal("no saves after SaveGame")
	}
	if res := app.LoadGame(saves[0].FileName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	loaded := app.game.Engine.Countries[playerID]
	if loaded == nil || loaded.Festival != "laugh_fair" || loaded.WonderOrder == nil || len(loaded.Inventions) != 1 {
		t.Errorf("0.5 state lost after save/load: %+v", loaded)
	}
}

// TestAppHeadlessMarketFlow проверяет бэкенд Wails без запуска окна:
// старт игры, живой рынок, автоторговля, торговый путь, сохранение и загрузка.
func TestAppHeadlessMarketFlow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	st := app.GetState()
	if st.Screen != "start" {
		t.Fatalf("initial screen = %q, want start", st.Screen)
	}
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "select" || len(st.Countries) != 22 {
		t.Fatalf("select screen: screen=%q countries=%d", st.Screen, len(st.Countries))
	}
	playerID := st.Countries[0].ID
	partnerID := st.Countries[1].ID
	if res := app.StartGame(playerID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	st = app.GetState()
	if st.Screen != "game" || st.PlayerID != playerID || st.WorldSig == "" {
		t.Fatalf("game screen state: %+v", st)
	}
	world := app.GetWorld()
	if len(world.Tiles) == 0 || len(world.Countries) != 22 {
		t.Fatalf("world payload: tiles=%d countries=%d", len(world.Tiles), len(world.Countries))
	}

	mv := app.GetMarket()
	if len(mv.Goods) != 22 {
		t.Fatalf("market goods = %d, want 22", len(mv.Goods))
	}
	for _, g := range mv.Goods {
		if g.Target <= 0 {
			t.Errorf("%s: target stock must be positive: %v", g.ID, g.Target)
		}
		if !g.Auto {
			t.Errorf("%s: auto trade must be on by default", g.ID)
		}
	}
	if mv.RouteCap != 2 || mv.RouteUsed != 0 {
		t.Errorf("route cap=%d used=%d, want 2/0", mv.RouteCap, mv.RouteUsed)
	}
	if len(mv.TaxOptions) != 4 || mv.TaxRate != "normal" {
		t.Errorf("tax options=%d rate=%q, want 4/normal", len(mv.TaxOptions), mv.TaxRate)
	}
	if mv.IncomePoll <= 0 || mv.AdminCost <= 0 {
		t.Errorf("budget breakdown looks wrong: poll=%v admin=%v", mv.IncomePoll, mv.AdminCost)
	}
	// Стройка в живой игре показывает места и плату подрядчикам из казны.
	capital := world.Countries[playerID]
	bv := app.GetBuild(capital.CapitalQ, capital.CapitalR)
	if bv.SlotsMax <= 0 || bv.SlotsUsed > bv.SlotsMax {
		t.Errorf("build slots look wrong: used=%d max=%d", bv.SlotsUsed, bv.SlotsMax)
	}
	hasTreasuryCost := false
	for _, c := range bv.Cards {
		if c.TreasuryCost > 0 {
			hasTreasuryCost = true
			break
		}
	}
	if !hasTreasuryCost {
		t.Error("build cards must show treasury cost in live game")
	}

	// Налоговая ставка: переключается и уходит на корейм.
	if res := app.SetTaxRate("high"); !res.OK {
		t.Fatalf("SetTaxRate: %+v", res)
	}
	if mv = app.GetMarket(); mv.TaxRate != "high" || mv.TaxCooldown != 30 {
		t.Errorf("tax rate not applied: rate=%q cooldown=%d", mv.TaxRate, mv.TaxCooldown)
	}
	if res := app.SetTaxRate("low"); res.OK {
		t.Error("second tax change during cooldown must fail")
	}

	// Автоторговля переключается и сохраняется в снимке рынка.
	if res := app.SetAutoTrade("wheat", false); !res.OK {
		t.Fatalf("SetAutoTrade: %+v", res)
	}
	mv = app.GetMarket()
	for _, g := range mv.Goods {
		if g.ID == "wheat" && g.Auto {
			t.Error("wheat auto trade must be off after SetAutoTrade(false)")
		}
	}
	if res := app.SetAutoTrade("wheat", true); !res.OK {
		t.Fatalf("SetAutoTrade on: %+v", res)
	}

	// Торговый путь: нужен торговый договор.
	engine := app.game.Engine
	if res := app.CreateTradeRoute(partnerID, "wheat"); res.OK {
		t.Fatal("route without trade agreement must fail")
	}
	engine.ChangeRelations(playerID, partnerID, 80)
	if err := engine.ProposeTrade(playerID, partnerID); err != nil {
		t.Fatalf("ProposeTrade: %v", err)
	}
	engine.Countries[playerID].Resources["wheat"].Quantity = 4000
	engine.Countries[partnerID].Resources["wheat"].Quantity = 0
	engine.Countries[partnerID].Treasury = 3000
	if res := app.CreateTradeRoute(partnerID, "wheat"); !res.OK {
		t.Fatalf("CreateTradeRoute: %+v", res)
	}
	mv = app.GetMarket()
	if len(mv.Routes) != 1 {
		t.Fatalf("routes = %+v, want 1", mv.Routes)
	}
	r := mv.Routes[0]
	if r.FromID != playerID || r.ToID != partnerID || !r.Exporting || !r.CanCancel {
		t.Errorf("unexpected route view: %+v", r)
	}
	if mv.RouteUsed != 1 {
		t.Errorf("routeUsed = %d, want 1", mv.RouteUsed)
	}
	foundPartner := false
	for _, p := range mv.Partners {
		if p.ID == partnerID {
			foundPartner = true
		}
	}
	if !foundPartner {
		t.Errorf("trade partner %s missing in market view: %+v", partnerID, mv.Partners)
	}

	// Несколько тиков движка без окна: рынок живёт, путь работает.
	for i := 0; i < 12; i++ {
		engine.Tick()
	}
	mv = app.GetMarket()
	if mv.TradeValue <= 0 {
		t.Errorf("market trade value must be positive after ticks: %+v", mv)
	}
	if len(mv.Deals) == 0 {
		t.Error("deals feed must not be empty after ticks")
	}
	if mv.RouteVolume <= 0 {
		t.Errorf("route must move goods: %+v", mv.Routes)
	}
	if len(mv.Routes) == 0 || mv.Routes[0].Days == 0 {
		t.Errorf("route must have worked: %+v", mv.Routes)
	}
	// Демография: за 12 дней недельная перепись прошла, население выросло,
	// а обзор и окно сословий показывают прирост и «социальный лифт».
	if p := engine.Countries[playerID]; p.PopGrowthLast <= 0 {
		t.Errorf("population census must add people: growth=%d", p.PopGrowthLast)
	}
	if ov := app.GetState().Overview; ov == nil || ov.PopGrowth <= 0 || ov.PopGrowthLast <= 0 {
		t.Errorf("overview must show demography: %+v", ov)
	}
	if sv := app.GetStates(); sv.Population <= 0 || sv.PopGrowth <= 0 {
		t.Errorf("states view must show population growth: pop=%d growth=%v", sv.Population, sv.PopGrowth)
	}

	// Сохранение и загрузка через headless-бэкенд.
	// 0.37: автоскупка — общий тумблер на все товары.
	app.SetAutoTradeAll(false)
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	if res := app.BackToStart(); !res.OK {
		t.Fatal("BackToStart failed")
	}
	st = app.GetState()
	if st.Screen != "start" {
		t.Fatalf("screen after BackToStart = %q", st.Screen)
	}
	if len(st.Saves) == 0 {
		t.Fatal("save not listed")
	}
	saveName := st.Saves[0].FileName
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	mv = app.GetMarket()
	if mv.AutoAll {
		t.Error("auto-buy global setting must survive save/load")
	}
	for _, g := range mv.Goods {
		if g.Auto {
			t.Errorf("good %s must stay off after global auto-buy toggle off", g.ID)
			break
		}
	}
	if len(mv.Routes) == 0 {
		t.Errorf("trade route must survive save/load: %+v", mv.Routes)
	}

	// Закрытие пути.
	routeID := mv.Routes[0].ID
	if res := app.CancelTradeRoute(routeID); !res.OK {
		t.Fatalf("CancelTradeRoute: %+v", res)
	}
	if mv = app.GetMarket(); len(mv.Routes) != 0 {
		t.Errorf("route was not cancelled: %+v", mv.Routes)
	}
}
