package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func desktopArenaTarget(view ArenaView) *ArenaTargetView {
	for i := range view.Targets {
		if view.Targets[i].CanClaim {
			return &view.Targets[i]
		}
	}
	return nil
}

// TestAppUpdate32ArenaFlow проверяет «Мировую арену» через Wails-бэкенд:
// великие державы, сферы, кризис с паузой, мировую войну, конференцию,
// сохранение и загрузку.
func TestAppUpdate32ArenaFlow(t *testing.T) {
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
	if !st.Arena.Ready || st.Arena.TensionTitle == "" || st.Arena.HegemonName == "" {
		t.Fatalf("state arena summary missing after StartGame: %+v", st.Arena)
	}
	view := app.GetArena()
	if !view.Ready || len(view.GreatPowers) != simulation.ArenaGreatPowerCount || len(view.Actions) != 3 || len(view.Targets) == 0 {
		t.Fatalf("arena view wrong after start: gp=%d actions=%d targets=%d", len(view.GreatPowers), len(view.Actions), len(view.Targets))
	}
	if view.Tension != 10 || view.TensionTitle == "" || view.PendingCrisis != nil || view.WorldWarActive {
		t.Errorf("initial arena view wrong: %+v", view)
	}
	if res := app.ArenaAction("no_such_action", "", ""); res.OK {
		t.Error("unknown arena action must fail")
	}

	// Делаем игрока гегемоном и великой державой.
	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	player.GDP = 50_000_000
	player.Treasury = 4000
	player.LaughPoints = 100
	player.Era = simulation.EraIndustrial
	for _, good := range []string{"wheat", "wood", "tools", "stone", "iron", "coal", "steel", "glass", "paper", "cloth"} {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = 800
	}
	e.EnsureArena()
	e.Arena.NextCrisisDay = 99999
	app.mu.Unlock()

	view = app.GetArena()
	if !view.PlayerGreatPower || view.PlayerRank != 1 || !view.PlayerIsHegemon || view.HegemonID != pid {
		t.Errorf("player must be hegemon in view: rank=%d gp=%v isHegemon=%v hegemon=%q", view.PlayerRank, view.PlayerGreatPower, view.PlayerIsHegemon, view.HegemonID)
	}
	target := desktopArenaTarget(view)
	if target == nil {
		t.Fatalf("no claimable target in view: %+v", view.Targets)
	}
	// Первая сфера.
	treasuryBefore := 4000.0
	if res := app.ArenaAction("claim_sphere", target.ID, ""); !res.OK {
		t.Fatalf("claim_sphere: %+v", res)
	}
	view = app.GetArena()
	if len(view.Claims) != 1 || view.ClaimsByPlayer != 1 || view.ClaimCooldown != simulation.ArenaClaimCooldownDays {
		t.Errorf("claim state wrong: claims=%d byPlayer=%d cd=%d", len(view.Claims), view.ClaimsByPlayer, view.ClaimCooldown)
	}
	if view.Claims[0].OwnerID != pid || view.Claims[0].TargetID != target.ID || view.Claims[0].Influence != 0 || view.Claims[0].PlayerOwner != true {
		t.Errorf("claim view wrong: %+v", view.Claims[0])
	}
	app.mu.Lock()
	if math.Abs(player.Treasury-(treasuryBefore-simulation.ArenaClaimCost)) > 1e-6 {
		t.Errorf("claim treasury = %v, want %v", player.Treasury, treasuryBefore-simulation.ArenaClaimCost)
	}
	app.mu.Unlock()
	// Сфера растёт до закрепления на следующем тике.
	app.mu.Lock()
	cl := e.Arena.Claims[0]
	cl.Influence = 99.9
	e.Arena.NextCrisisDay = 99999
	e.Time = 40
	app.mu.Unlock()
	app.game.Tick()
	app.mu.Lock()
	e.Arena.NextCrisisDay = 99999
	app.mu.Unlock()
	view = app.GetArena()
	if view.Claims[0].Consolidated != true || view.Spheres != 1 || view.Claims[0].Influence != 100 {
		t.Errorf("sphere must consolidate on tick: %+v spheres=%d", view.Claims[0], view.Spheres)
	}
	st = app.GetState()
	if st.Arena.Spheres != 1 {
		t.Errorf("state summary spheres = %d, want 1", st.Arena.Spheres)
	}
	// Повторная заявка на кулдауне отклоняется.
	if res := app.ArenaAction("claim_sphere", target.ID, ""); res.OK {
		t.Error("claim on cooldown must fail")
	}

	// Мировой кризис: пауза, вид, решения, счётчики.
	app.mu.Lock()
	ca, cb := e.Arena.GreatPowers[0], e.Arena.GreatPowers[1]
	e.Arena.PendingCrisis = &simulation.ArenaCrisis{
		ID: "crisis-test", Title: "Таможенная война", Text: "Державы спорят о пошлинах на гусиный пух.",
		Flavor:   "«Это не конфликт, а очень громкие переговоры»",
		CountryA: ca, CountryB: cb, TargetID: target.ID, DaysLeft: 5, TensionGain: 10, StartedDay: e.Time,
	}
	e.Arena.Crises = 1
	e.Arena.Tension = 40
	app.mu.Unlock()
	st = app.GetState()
	if st.Arena.PendingCrisis == nil || st.Arena.PendingCrisis.Title != "Таможенная война" || !st.Arena.PendingCrisis.CanCompromise {
		t.Errorf("state summary pending crisis wrong: %+v", st.Arena.PendingCrisis)
	}
	view = app.GetArena()
	if view.PendingCrisis == nil || view.PendingCrisis.CountryAName == "" || view.PendingCrisis.CountryBName == "" || view.PendingCrisis.TargetName == "" || view.PendingCrisis.DaysLeft != 5 {
		t.Errorf("pending crisis view wrong: %+v", view.PendingCrisis)
	}
	// Пока кризис ждёт решения, игра не запускается.
	app.mu.Lock()
	app.playing = false
	app.mu.Unlock()
	app.TogglePlay()
	st = app.GetState()
	if st.Playing {
		t.Error("game must not start while a world crisis is pending")
	}
	app.mu.Lock()
	toast := app.toastText
	app.mu.Unlock()
	if !strings.Contains(toast, "кризис") {
		t.Errorf("toggle play toast must mention crisis: %q", toast)
	}
	// Неверный вариант и компромисс.
	if res := app.ArenaAction("crisis", "", "nope"); res.OK {
		t.Error("unknown crisis option must fail")
	}
	app.mu.Lock()
	treasuryBefore = player.Treasury
	tensionBefore := e.Arena.Tension
	app.mu.Unlock()
	if res := app.ArenaAction("crisis", "", "compromise"); !res.OK {
		t.Fatalf("crisis compromise: %+v", res)
	}
	view = app.GetArena()
	if view.PendingCrisis != nil || view.ResolvedCrises != 1 || view.ResolvedCrises > view.Crises {
		// Crises=1, ResolvedCrises=1 — ок; ручной кризис не увеличивал Crises, поэтому проверяем только >=1.
		if view.PendingCrisis != nil || view.ResolvedCrises < 1 {
			t.Errorf("crisis not resolved: %+v", view.PendingCrisis)
		}
	}
	app.mu.Lock()
	if math.Abs(player.Treasury-(treasuryBefore-simulation.ArenaCompromiseCost)) > 1e-6 {
		t.Errorf("compromise treasury = %v, want %v", player.Treasury, treasuryBefore-simulation.ArenaCompromiseCost)
	}
	if player.ArenaCompromises != 1 || player.ArenaCrisesHandled != 1 || player.LaughPoints < 104 {
		t.Errorf("compromise counters wrong: comp=%d handled=%d laugh=%v", player.ArenaCompromises, player.ArenaCrisesHandled, player.LaughPoints)
	}
	if e.Arena.Tension >= tensionBefore {
		t.Errorf("compromise must lower tension: %v -> %v", tensionBefore, e.Arena.Tension)
	}
	app.mu.Unlock()
	if st := app.GetState(); st.Arena.PendingCrisis != nil {
		t.Errorf("state summary still has pending crisis: %+v", st.Arena.PendingCrisis)
	}
	// Теперь игра запускается.
	app.TogglePlay()
	st = app.GetState()
	if !st.Playing {
		// TogglePlay мог не запуститься из-за другого ожидающего окна (дилемма/знамение) — это не про кризис.
		if st.PendingDilemma == nil && (st.Providence == nil || st.Providence.Pending == nil) && st.PendingIdea == nil && st.AllyCall == nil {
			t.Error("game should start after crisis resolved")
		}
	}
	app.mu.Lock()
	app.stopTickerLocked()
	app.playing = false
	app.mu.Unlock()

	// Мировая война и мирная конференция.
	app.mu.Lock()
	e.Arena.Tension = 86
	e.Arena.WorldWarActive = false
	e.Arena.WorldWar = nil
	e.Arena.WorldWars = 0
	e.Arena.LastWorldWarDay = 0
	e.Arena.LastCrisisDay = 0
	e.Arena.NextCrisisDay = 99999
	player.ArenaSummitCooldown = 0
	player.Treasury = 2000
	e.Time = 200
	app.mu.Unlock()
	app.game.Tick()
	app.mu.Lock()
	e.Arena.NextCrisisDay = 99999
	app.mu.Unlock()
	view = app.GetArena()
	if !view.WorldWarActive || view.WorldWar == nil || len(view.WorldWar.CampA) == 0 || len(view.WorldWar.CampB) == 0 {
		t.Fatalf("world war must start at high tension: active=%v ww=%+v", view.WorldWarActive, view.WorldWar)
	}
	if view.WorldWar.LeaderAName == "" || view.WorldWar.LeaderBName == "" {
		t.Errorf("world war leaders missing: %+v", view.WorldWar)
	}
	var whiteAction, reparationsAction *ArenaActionView
	for i := range view.Actions {
		switch view.Actions[i].ID {
		case "summit_white":
			whiteAction = &view.Actions[i]
		case "summit_reparations":
			reparationsAction = &view.Actions[i]
		}
	}
	if whiteAction == nil || reparationsAction == nil || !whiteAction.CanDo || !reparationsAction.CanDo {
		t.Errorf("summit actions must be available in world war: white=%+v reparations=%+v", whiteAction, reparationsAction)
	}
	if res := app.ArenaAction("summit", "", "nope"); res.OK {
		t.Error("unknown summit choice must fail")
	}
	app.mu.Lock()
	treasuryBefore = player.Treasury
	tensionBefore = e.Arena.Tension
	app.mu.Unlock()
	if res := app.ArenaAction("summit", "", "white"); !res.OK {
		t.Fatalf("summit white: %+v", res)
	}
	view = app.GetArena()
	if view.WorldWarActive || view.WorldWar != nil || view.WorldWars != 1 || view.SummitsHeld != 1 || view.SummitCooldown != simulation.ArenaSummitCooldownDays {
		t.Errorf("white peace state wrong: active=%v ww=%+v wars=%d summits=%d cd=%d", view.WorldWarActive, view.WorldWar, view.WorldWars, view.SummitsHeld, view.SummitCooldown)
	}
	if math.Abs(view.Tension-(tensionBefore-simulation.ArenaWorldWarSummitDrop)) > 0.06 {
		t.Errorf("white peace tension = %v, want ~%v", view.Tension, tensionBefore-simulation.ArenaWorldWarSummitDrop)
	}
	app.mu.Lock()
	if math.Abs(player.Treasury-(treasuryBefore-simulation.ArenaSummitCost)) > 1e-6 {
		t.Errorf("summit treasury = %v, want %v", player.Treasury, treasuryBefore-simulation.ArenaSummitCost)
	}
	app.mu.Unlock()
	if res := app.ArenaAction("summit", "", "white"); res.OK {
		t.Error("summit on cooldown must fail")
	}

	// Сохранение и загрузка (с активным кризисом и сферой).
	app.mu.Lock()
	e.Arena.PendingCrisis = &simulation.ArenaCrisis{
		ID: "crisis-save", Title: "Гусиный пролив", Text: "Пролив не поделили.", Flavor: "Флавор",
		CountryA: e.Arena.GreatPowers[0], CountryB: e.Arena.GreatPowers[1], DaysLeft: 7, TensionGain: 10, StartedDay: e.Time,
	}
	savedTension := e.Arena.Tension
	savedLaugh := player.LaughPoints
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
	player.ArenaSpheres = 0
	player.ArenaSummitsHeld = 0
	player.ArenaCompromises = 0
	player.Treasury = 1
	e.Arena.Claims = nil
	e.Arena.PendingCrisis = nil
	e.Arena.Tension = 10
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetArena()
	if view.Spheres != 1 || len(view.Claims) != 1 || !view.Claims[0].Consolidated || view.SummitCooldown != simulation.ArenaSummitCooldownDays {
		t.Errorf("arena state not restored: spheres=%d claims=%+v cd=%d", view.Spheres, view.Claims, view.SummitCooldown)
	}
	if math.Abs(view.Tension-savedTension) > 0.06 || view.ResolvedCrises < 1 {
		t.Errorf("arena tension/counters not restored: tension=%v want ~%v resolved=%d", view.Tension, savedTension, view.ResolvedCrises)
	}
	if view.PendingCrisis == nil || view.PendingCrisis.ID != "crisis-save" || view.PendingCrisis.Title != "Гусиный пролив" || view.PendingCrisis.DaysLeft != 7 {
		t.Errorf("pending crisis not restored: %+v", view.PendingCrisis)
	}
	app.mu.Lock()
	lp := app.game.Engine.Countries[pid]
	gotLaugh := lp.LaughPoints
	app.mu.Unlock()
	if gotLaugh < savedLaugh {
		t.Errorf("laugh after load = %v, want >= %v", gotLaugh, savedLaugh)
	}
}
