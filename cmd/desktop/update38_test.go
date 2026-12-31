package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

func god38DesktopFreeTile(e *simulation.Engine) *simulation.Tile {
	for _, tl := range e.World.Tiles {
		if tl != nil && tl.Terrain != simulation.TerrainSea && tl.Owner == "" {
			return tl
		}
	}
	return nil
}

// TestAppUpdate38GodFlow проверяет «Бога во плоти» (0.38) через Wails-бэкенд:
// аватар, заветы, Небесный суд, творение, наречение и отображение в GodView/мире.
func TestAppUpdate38GodFlow(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")

	scenarios := app.GetGodScenarios()
	foundScenario := false
	for _, s := range scenarios {
		if s.ID == "second_coming" {
			foundScenario = true
			if s.Title == "" || s.Goal == "" || s.DeadlineDays <= 0 {
				t.Errorf("second_coming view incomplete: %+v", s)
			}
		}
	}
	if !foundScenario {
		t.Error("second_coming scenario missing in GetGodScenarios")
	}

	if res := app.StartGodModeWithOptions("great_goose", false, "second_coming"); !res.OK {
		t.Fatalf("StartGodModeWithOptions: %+v", res)
	}
	st := app.GetState()
	g := st.God
	if g == nil {
		t.Fatal("god view missing")
	}
	if g.Avatar == nil || g.Avatar.Active || g.Avatar.Cost != 60 {
		t.Errorf("initial avatar view wrong: %+v", g.Avatar)
	}
	if g.CovenantSlots != 2 || g.PeoplesMax != 3 || g.HolyMax != 12 {
		t.Errorf("0.38 limits wrong: slots=%d peoples=%d holy=%d", g.CovenantSlots, g.PeoplesMax, g.HolyMax)
	}
	if g.CovenantReward == "" || g.CovenantFailure == "" {
		t.Errorf("covenant texts missing: reward=%q failure=%q", g.CovenantReward, g.CovenantFailure)
	}
	if g.SoulsPerDay <= 0 || len(g.Prodigies) != 3 {
		t.Errorf("court view wrong: soulsPerDay=%v prodigies=%d", g.SoulsPerDay, len(g.Prodigies))
	}
	creationPowers := 0
	for _, p := range g.Powers {
		if p.Category == "creation" {
			creationPowers++
			if p.CategoryTitle != "Творение" {
				t.Errorf("creation power %s category title = %q", p.ID, p.CategoryTitle)
			}
		}
	}
	if creationPowers != 2 {
		t.Errorf("creation powers = %d, want 2", creationPowers)
	}

	// Цель — страна A. На ранге «Искра» сошествие закрыто.
	countries := g.CountriesList
	if len(countries) < 3 {
		t.Fatalf("need at least 3 countries, got %d", len(countries))
	}
	var cA, cB, cC GodCountryView
	for _, c := range countries {
		if c.ID == countries[0].ID {
			cA = c
		} else if c.ID == countries[1].ID {
			cB = c
		} else if c.ID == countries[2].ID {
			cC = c
		}
	}
	if res := app.SelectTile(cA.CapitalQ, cA.CapitalR); !res.OK {
		t.Fatalf("SelectTile A: %+v", res)
	}
	g = app.GetState().God
	if g.Target == nil || g.Target.CountryID != cA.ID {
		t.Fatalf("target A not selected: %+v", g.Target)
	}
	if g.AvatarDescendCan || !strings.Contains(g.AvatarDescendReason, "Дух") {
		t.Errorf("descend at rank 0 must be locked by rank: can=%v reason=%q", g.AvatarDescendCan, g.AvatarDescendReason)
	}
	if res := app.GodDescendAvatar(cA.ID); res.OK {
		t.Error("GodDescendAvatar at rank 0 must fail")
	}

	// Даём ранг «Дух» и веру, делаем благочестие стран достаточным для заветов.
	app.mu.Lock()
	e := app.game.Engine
	e.Divine.FaithEarned = 600
	e.Divine.Faith = 2000
	for _, id := range e.CountryIDs() {
		e.Divine.Piety[id] = 50
	}
	app.mu.Unlock()

	g = app.GetState().God
	if !g.AvatarDescendCan {
		t.Fatalf("descend must be available at rank 1: %q", g.AvatarDescendReason)
	}
	// Скидка аватара видна в карточке силы «Хлеб насущный».
	var harvestBefore GodPowerView
	for _, p := range g.Powers {
		if p.ID == "harvest" {
			harvestBefore = p
		}
	}
	if harvestBefore.Cost >= harvestBefore.BaseCost {
		t.Errorf("avatar discount not applied to harvest: cost=%v base=%v", harvestBefore.Cost, harvestBefore.BaseCost)
	}

	if res := app.GodDescendAvatar(cA.ID); !res.OK {
		t.Fatalf("GodDescendAvatar: %+v", res)
	}
	g = app.GetState().God
	if g.Avatar == nil || !g.Avatar.Active || g.Avatar.CountryID != cA.ID || g.Avatar.Q != cA.CapitalQ || g.Avatar.R != cA.CapitalR {
		t.Fatalf("avatar view after descent wrong: %+v", g.Avatar)
	}
	if g.Target == nil || g.AvatarMoveCan {
		t.Errorf("move to same country must be locked: %+v target=%+v", g.AvatarMoveReason, g.Target)
	}
	hostRows := 0
	for _, c := range g.CountriesList {
		if c.AvatarHost {
			hostRows++
			if c.ID != cA.ID {
				t.Errorf("avatarHost on wrong country %s", c.ID)
			}
		}
	}
	if hostRows != 1 {
		t.Errorf("avatarHost rows = %d, want 1", hostRows)
	}

	// Направляем аватара в страну B.
	if res := app.SelectTile(cB.CapitalQ, cB.CapitalR); !res.OK {
		t.Fatalf("SelectTile B: %+v", res)
	}
	g = app.GetState().God
	if !g.AvatarMoveCan {
		t.Fatalf("move to B must be available: %q", g.AvatarMoveReason)
	}
	if res := app.GodMoveAvatar(cB.ID); !res.OK {
		t.Fatalf("GodMoveAvatar: %+v", res)
	}
	g = app.GetState().God
	if g.Avatar.CountryID != cB.ID || g.Avatar.Visited != 2 {
		t.Errorf("avatar after move: %+v", g.Avatar)
	}
	if res := app.GodMoveAvatar(cA.ID); res.OK {
		t.Error("immediate second move must fail by cooldown")
	}
	if res := app.GodAscendAvatar(); !res.OK {
		t.Fatalf("GodAscendAvatar: %+v", res)
	}
	g = app.GetState().God
	if g.Avatar.Active || g.Avatar.Cooldown != simulation.DivineAvatarAscendCooldown {
		t.Errorf("avatar after ascend: %+v", g.Avatar)
	}
	if res := app.GodDescendAvatar(cA.ID); res.OK {
		t.Error("descent during cooldown must fail")
	}

	// Заветы: цель — страна C.
	if res := app.SelectTile(cC.CapitalQ, cC.CapitalR); !res.OK {
		t.Fatalf("SelectTile C: %+v", res)
	}
	g = app.GetState().God
	if len(g.CovenantOffers) == 0 {
		t.Fatal("no covenant offers for selected country")
	}
	var pickKind string
	for _, off := range g.CovenantOffers {
		if off.CanSeal {
			pickKind = off.Kind
			break
		}
	}
	if pickKind == "" {
		t.Fatalf("no sealable covenant offer: %+v", g.CovenantOffers)
	}
	if res := app.GodSealCovenant(cC.ID, pickKind); !res.OK {
		t.Fatalf("GodSealCovenant: %+v", res)
	}
	g = app.GetState().God
	if len(g.Covenants) != 1 || g.Covenants[0].CountryID != cC.ID || g.Covenants[0].Kind != pickKind || g.CovenantsSealed != 1 {
		t.Errorf("covenant view after seal wrong: %+v sealed=%d", g.Covenants, g.CovenantsSealed)
	}
	rowCovenant := ""
	for _, c := range g.CountriesList {
		if c.ID == cC.ID {
			rowCovenant = c.Covenant
		}
	}
	if rowCovenant != simulation.DivineCovenantTitle(pickKind) {
		t.Errorf("country row covenant = %q, want %q", rowCovenant, simulation.DivineCovenantTitle(pickKind))
	}
	for _, off := range g.CovenantOffers {
		if off.CanSeal {
			t.Errorf("offers after sealing must be locked for the same country: %+v", off)
		}
	}
	if res := app.GodSealCovenant(cC.ID, pickKind); res.OK {
		t.Error("second covenant for same country must fail")
	}

	// Небесный суд: души и великие люди.
	app.mu.Lock()
	app.game.Engine.Divine.Souls = 100
	app.mu.Unlock()
	g = app.GetState().God
	if g.Souls < 100 {
		t.Errorf("souls view = %v, want >= 100", g.Souls)
	}
	for _, pr := range g.Prodigies {
		if pr.ID == "sage" && (!pr.CanSend || pr.EffectText == "" || pr.Cost != 20) {
			t.Errorf("sage prodigy view wrong: %+v", pr)
		}
	}
	if res := app.GodSendProdigy("sage", cC.ID); !res.OK {
		t.Fatalf("GodSendProdigy: %+v", res)
	}
	g = app.GetState().God
	if g.ProdigiesSent != 1 || g.Souls >= 100 {
		t.Errorf("court state after prodigy: sent=%d souls=%v", g.ProdigiesSent, g.Souls)
	}
	for _, pr := range g.Prodigies {
		if pr.ID == "sage" && (pr.CanSend || pr.CooldownLeft == 0) {
			t.Errorf("sage must be on cooldown after sending: %+v", pr)
		}
	}
	if res := app.GodSendProdigy("sage", cC.ID); res.OK {
		t.Error("second sage on cooldown must fail")
	}

	// Наречение: новое имя видно в GodView, цели и на карте мира.
	oldName := cC.Name
	newName := "Гусяндия Великая"
	if res := app.GodRenameCountry(cC.ID, newName); !res.OK {
		t.Fatalf("GodRenameCountry: %+v", res)
	}
	g = app.GetState().God
	if g.Target == nil || g.Target.Title != newName {
		t.Errorf("target title after rename = %+v, want %q", g.Target, newName)
	}
	renamed := false
	for _, c := range g.CountriesList {
		if c.ID == cC.ID && c.Name == newName {
			renamed = true
		}
	}
	if !renamed {
		t.Errorf("renamed country %s not found in list", newName)
	}
	w := app.GetWorld()
	if wc, ok := w.Countries[cC.ID]; !ok || wc.Name != newName {
		t.Errorf("world map country name = %+v (ok=%v), want %q", wc, ok, newName)
	}
	if res := app.GodRenameCountry(cC.ID, "Другое имя"); res.OK {
		t.Error("rename cooldown must block the second rename")
	}
	if res := app.GodRenameCountry(cC.ID, oldName); res.OK {
		t.Error("old name rename must be blocked by cooldown too")
	}

	// Творение: новый народ на ничейной земле.
	app.mu.Lock()
	e = app.game.Engine
	e.Divine.FaithEarned = 2000
	e.Divine.Faith = 5000
	e.Divine.Cooldowns = map[string]int{}
	free := god38DesktopFreeTile(e)
	countBefore := len(e.Countries)
	app.mu.Unlock()
	if free == nil {
		t.Fatal("no free land tile in seed")
	}
	if res := app.SelectTile(free.Q, free.R); !res.OK {
		t.Fatalf("SelectTile free land: %+v", res)
	}
	g = app.GetState().God
	canCreate := false
	for _, p := range g.Powers {
		if p.ID == "create_people" && p.CanCast {
			canCreate = true
		}
	}
	if !canCreate {
		t.Fatalf("create_people must be castable on free land; target=%+v", g.Target)
	}
	if res := app.GodAction("create_people"); !res.OK {
		t.Fatalf("GodAction create_people: %+v", res)
	}
	g = app.GetState().God
	if g.PeoplesCreated != 1 || g.Countries != countBefore+1 {
		t.Errorf("after create_people: peoples=%d countries=%d (want 1 and %d)", g.PeoplesCreated, g.Countries, countBefore+1)
	}
	w = app.GetWorld()
	if wt := god38WorldTile(w, free.Q, free.R); wt == nil || wt.Owner == "" || wt.City <= 0 || wt.CityName == "" {
		t.Errorf("new people tile in world view wrong: %+v", wt)
	}
	if _, ok := w.Countries[free.Owner]; !ok {
		t.Errorf("new people %q missing in world countries", free.Owner)
	}

	// Освящение земли: DivineHoly виден в мире, счётчик растёт.
	if res := app.SelectTile(cA.CapitalQ, cA.CapitalR); !res.OK {
		t.Fatalf("SelectTile A for consecrate: %+v", res)
	}
	g = app.GetState().God
	canConsecrate := false
	for _, p := range g.Powers {
		if p.ID == "consecrate" && p.CanCast {
			canConsecrate = true
		}
	}
	if !canConsecrate {
		t.Fatalf("consecrate must be castable on A's capital")
	}
	if res := app.GodAction("consecrate"); !res.OK {
		t.Fatalf("GodAction consecrate: %+v", res)
	}
	g = app.GetState().God
	if g.LandConsecrated != 1 {
		t.Errorf("LandConsecrated = %d, want 1", g.LandConsecrated)
	}
	w = app.GetWorld()
	if wt := god38WorldTile(w, cA.CapitalQ, cA.CapitalR); wt == nil || !wt.DivineHoly {
		t.Errorf("world tile must be marked divineHoly: %+v", wt)
	}
	// Вкладка «Народы»: у столицы A святынь стало больше (чудо/святыня/святая земля).
	foundHoly := false
	for _, c := range g.CountriesList {
		if c.ID == cA.ID && c.HolySites > 0 {
			foundHoly = true
		}
	}
	if !foundHoly {
		t.Errorf("country row must reflect holy site count: %+v", g.CountriesList)
	}
}

func god38WorldTile(w WorldMap, q, r int) *WorldTile {
	for i := range w.Tiles {
		if w.Tiles[i].Q == q && w.Tiles[i].R == r {
			return &w.Tiles[i]
		}
	}
	return nil
}

// TestAppUpdate38WorldSigTracksRebelsAndHoly: маркеры бунтов, верности и святой
// земли должны менять WorldSig, иначе карта не перерисуется до переписи/релоада.
func TestAppUpdate38WorldSigTracksRebelsAndHoly(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	if res := app.StartGame(st.Countries[0].ID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	sig := func() string { return app.GetState().WorldSig }

	base := sig()
	app.mu.Lock()
	app.game.Engine.World.Tiles[0].CityRebelStage = 1
	app.mu.Unlock()
	sRebel := sig()
	if sRebel == base {
		t.Error("WorldSig must change when a city enters rebel stage")
	}

	app.mu.Lock()
	app.game.Engine.World.Tiles[0].CityRebelStage = 0
	app.game.Engine.World.Tiles[0].CityLoyalty = 17.5
	app.game.Engine.World.Tiles[0].CityLoyaltyInit = true
	app.mu.Unlock()
	beforeHoly := sig()
	if beforeHoly == base {
		t.Error("WorldSig must change when city loyalty changes")
	}

	app.mu.Lock()
	app.game.Engine.World.Tiles[0].DivineHoly = true
	app.mu.Unlock()
	if got := sig(); got == beforeHoly {
		t.Error("WorldSig must change when a tile becomes holy")
	}
}

// TestAppUpdate38CultTitleRespectsReligion: ярлык культа в окне бога реагирует
// на «Свою церковь» (HeresyStance=lead) и высокую ересь.
func TestAppUpdate38CultTitleRespectsReligion(t *testing.T) {
	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.StartGodModeWithOptions("great_goose", false, "sandbox"); !res.OK {
		t.Fatalf("StartGodModeWithOptions: %+v", res)
	}
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[e.CountryIDs()[0]]
	if e.Divine.Piety == nil {
		e.Divine.Piety = map[string]float64{}
	}
	e.Divine.Piety[c.ID] = 60
	app.mu.Unlock()
	if got := godCultTitle(app.game.Engine, c, 60, 0); got != "Храм «Великий Гусь»" {
		t.Errorf("baseline cult title = %q, want Храм «Великий Гусь»", got)
	}
	c.HeresyStance = "lead"
	if got := godCultTitle(app.game.Engine, c, 60, 0); got != "Своя церковь" {
		t.Errorf("lead stance cult title = %q, want Своя церковь", got)
	}
	c.HeresyStance = ""
	c.Heresy = 60
	if got := godCultTitle(app.game.Engine, c, 60, 0); got != "Расколотая вера" {
		t.Errorf("high heresy cult title = %q, want Расколотая вера", got)
	}
	c.HeresyStance = "suppress"
	if got := godCultTitle(app.game.Engine, c, 60, 0); got != "Храм «Великий Гусь»" {
		t.Errorf("suppressed heresy cult title = %q, want Храм «Великий Гусь»", got)
	}
}
