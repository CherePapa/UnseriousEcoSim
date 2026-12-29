package simulation

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

// «Мировая арена» (0.32): великие державы, сферы влияния, кризисы, мировые
// войны, мирные конференции, законы и достижения.

func newArenaEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	e.EnsureAntiquityAges()
	e.EnsureMedievalAges()
	e.EnsureEarlyModernAges()
	e.EnsureIndustrialAges()
	e.EnsurePowers()
	e.EnsureAnxiety()
	e.EnsureArena()
	c := e.Countries[e.PlayerCountry]
	c.Era = EraIndustrial
	e.EnsureIndustrialAge(c)
	return e, e.PlayerCountry, c
}

func makeArenaHegemon(t *testing.T, e *Engine, c *Country) {
	t.Helper()
	c.GDP = 50_000_000
	e.updateGreatPowers()
	if !e.IsGreatPower(c.ID) || e.Arena.Hegemon != c.ID {
		t.Fatalf("player must become hegemon: gp=%v hegemon=%q rank=%d", e.Arena.GreatPowers, e.Arena.Hegemon, e.GreatPowerRank(c.ID))
	}
}

func arenaNonGreatTarget(e *Engine, pid string, skip map[string]bool) string {
	for _, id := range e.CountryIDs() {
		if id == pid || e.IsGreatPower(id) || skip[id] {
			continue
		}
		if c := e.Countries[id]; c != nil {
			return id
		}
	}
	return ""
}

func TestArenaEnsureGreatPowersAndCatalog(t *testing.T) {
	e, pid, c := newArenaEngine(t)
	if e.Arena == nil || !e.Arena.Enabled {
		t.Fatal("EnsureArena must enable the layer")
	}
	if e.Arena.Tension != 10 || e.Arena.NextCrisisDay != e.Time+40 {
		t.Errorf("initial arena state wrong: tension=%v next=%d", e.Arena.Tension, e.Arena.NextCrisisDay)
	}
	if len(e.Arena.GreatPowers) != ArenaGreatPowerCount || len(e.GreatPowers()) != ArenaGreatPowerCount {
		t.Errorf("great powers = %d/%d, want %d", len(e.Arena.GreatPowers), len(e.GreatPowers()), ArenaGreatPowerCount)
	}
	if e.Arena.Hegemon == "" || e.Arena.Hegemon != e.Arena.GreatPowers[0] || !e.IsGreatPower(e.Arena.Hegemon) {
		t.Errorf("hegemon wrong: %q gp=%v", e.Arena.Hegemon, e.Arena.GreatPowers)
	}
	for _, id := range e.CountryIDs() {
		if !e.Countries[id].ArenaReady {
			t.Fatalf("country %s missing arena layer", id)
		}
	}
	// Рейтинг согласован с очками силы и детерминирован.
	rank1 := e.GreatPowerRank(e.Arena.Hegemon)
	if rank1 != 1 {
		t.Errorf("hegemon rank = %d, want 1", rank1)
	}
	if e.GreatPowerRank("nope") != 0 {
		t.Error("unknown country rank must be 0")
	}
	// Идемпотентность.
	e.Arena.Tension = 44
	c.GDP = 50_000_000
	e.EnsureArena()
	if e.Arena.Tension != 44 {
		t.Errorf("EnsureArena must not reset tension: %v", e.Arena.Tension)
	}
	if !e.IsGreatPower(pid) || e.Arena.Hegemon != pid || e.GreatPowerRank(pid) != 1 {
		t.Errorf("player with huge GDP must be hegemon: rank=%d gp=%v", e.GreatPowerRank(pid), e.Arena.GreatPowers)
	}

	// Каталог 0.32.
	for _, id := range []string{"law_naval_act", "law_imperial_tariff", "law_arbitration", "law_general_staff"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("arena law %q missing", id)
			continue
		}
		if law.Group != "arena_laws" || law.MinEra != "industrial" {
			t.Errorf("arena law %q wrong group/era: %q %q", id, law.Group, law.MinEra)
		}
	}
	if len(Laws()) != 56 {
		t.Errorf("laws = %d, want 56", len(Laws()))
	}
	wantAch := map[string]bool{
		"arena_great_power": true, "arena_first_sphere": true, "arena_three_spheres": true, "arena_hardline": true,
		"arena_compromise": true, "arena_summit": true, "arena_worldwar": true, "arena_hegemon": true,
	}
	for _, a := range AchievementsCatalog() {
		delete(wantAch, a.ID)
	}
	if len(wantAch) > 0 {
		t.Errorf("arena achievements missing: %v", wantAch)
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
	if len(WonderCatalog()) != 22 || len(Technologies()) != 437 {
		t.Errorf("other catalogs changed: wonders=%d techs=%d", len(WonderCatalog()), len(Technologies()))
	}
}

func TestArenaSphereClaimsAndModifiers(t *testing.T) {
	e, pid, c := newArenaEngine(t)
	industrialGrant(c)
	// До вхождения в великие державы сферы недоступны.
	targetID := arenaNonGreatTarget(e, pid, nil)
	if targetID == "" {
		t.Fatal("no non-great target found")
	}
	if err := e.ClaimSphere(pid, targetID); err == nil || !strings.Contains(err.Error(), "великим державам") {
		t.Errorf("claim by non-great power must fail, got %v", err)
	}
	makeArenaHegemon(t, e, c)
	if err := e.CanClaimSphere(c, pid); err == nil {
		t.Error("claim on self must fail")
	}
	gpOther := ""
	for _, id := range e.Arena.GreatPowers {
		if id != pid {
			gpOther = id
			break
		}
	}
	if err := e.CanClaimSphere(c, gpOther); err == nil {
		t.Error("claim on a great power must fail")
	}
	if err := e.CanClaimSphere(c, "nope"); err == nil {
		t.Error("claim on unknown country must fail")
	}
	// Игрок-цель не выбирается ИИ, но игрок-владелец может выбрать любого не-великого.
	if err := e.CanClaimSphere(c, pid); err == nil {
		t.Error("self claim must fail")
	}

	relBefore := e.RelationBetween(pid, targetID)
	prestigeBefore, laughBefore := c.DynastyPrestige, c.LaughPoints
	target := e.Countries[targetID]
	target.LaborMovement = 0
	modsBefore := e.CountryModifiers(c)
	// Tension 10 <= 20 даёт +1% торговли — запомним базу до заявки.
	if err := e.ClaimSphere(pid, targetID); err != nil {
		t.Fatalf("ClaimSphere: %v", err)
	}
	if len(e.Arena.Claims) != 1 {
		t.Fatalf("claims = %d, want 1", len(e.Arena.Claims))
	}
	cl := e.Arena.Claims[0]
	if cl.OwnerID != pid || cl.TargetID != targetID || cl.Influence != 0 || cl.Consolidated || cl.Since != e.Time {
		t.Errorf("claim fields wrong: %+v", cl)
	}
	if c.Treasury != 5000-ArenaClaimCost {
		t.Errorf("claim treasury = %v, want %v", c.Treasury, 5000-ArenaClaimCost)
	}
	if c.ArenaClaimCooldown != ArenaClaimCooldownDays || c.ArenaClaimsMade != 1 {
		t.Errorf("claim counters wrong: cooldown=%d made=%d", c.ArenaClaimCooldown, c.ArenaClaimsMade)
	}
	if e.RelationBetween(pid, targetID) != clampRange(relBefore-10, CountryRelationMin, CountryRelationMax) {
		t.Errorf("claim relations = %d, want %d", e.RelationBetween(pid, targetID), clampRange(relBefore-10, CountryRelationMin, CountryRelationMax))
	}
	if c.DynastyPrestige != clampRange(prestigeBefore+3, 0, DynastyPrestigeMax) {
		t.Errorf("claim prestige = %d, want %d", c.DynastyPrestige, clampRange(prestigeBefore+3, 0, DynastyPrestigeMax))
	}
	if c.LaughPoints != laughBefore+3 {
		t.Errorf("claim laugh = %v, want %v", c.LaughPoints, laughBefore+3)
	}
	if math.Abs(e.Arena.Tension-12) > 1e-9 {
		t.Errorf("claim tension = %v, want 12", e.Arena.Tension)
	}
	if target.PowerReady && target.Turmoil <= 0 {
		t.Errorf("claim must disturb target turmoil: %v", target.Turmoil)
	}
	if err := e.ClaimSphere(pid, targetID); err == nil {
		t.Error("duplicate claim must fail")
	}
	// Кулдаун.
	other := arenaNonGreatTarget(e, pid, map[string]bool{targetID: true})
	if other == "" {
		t.Fatal("second non-great target not found")
	}
	if err := e.ClaimSphere(pid, other); err == nil || !strings.Contains(err.Error(), "через") {
		t.Errorf("claim during cooldown must fail, got %v", err)
	}
	c.ArenaClaimCooldown = 0
	if err := e.ClaimSphere(pid, other); err != nil {
		t.Fatalf("second claim: %v", err)
	}
	c.ArenaClaimCooldown = 0
	third := arenaNonGreatTarget(e, pid, map[string]bool{targetID: true, other: true})
	if third == "" {
		t.Fatal("third non-great target not found")
	}
	if err := e.ClaimSphere(pid, third); err != nil {
		t.Fatalf("third claim: %v", err)
	}
	c.ArenaClaimCooldown = 0
	fourth := arenaNonGreatTarget(e, pid, map[string]bool{targetID: true, other: true, third: true})
	if fourth != "" {
		if err := e.ClaimSphere(pid, fourth); err == nil || !strings.Contains(err.Error(), "больше не положено") {
			t.Errorf("fourth claim must fail by limit, got %v", err)
		}
	}

	// Доводим первую сферу до закрепления.
	cl = e.findClaim(pid, targetID)
	cl.Influence = 99.8
	target.Treasury = 1000
	target.LaborMovement = 0
	c.LaughPoints = 100
	prestigeBefore = c.DynastyPrestige
	ownerTreasuryBefore := c.Treasury
	e.Arena.NextCrisisDay = 99999
	e.Arena.Tension = 10
	e.Time = 50
	e.processArena()
	if !cl.Consolidated || cl.Influence != 100 || cl.ConsolidatedDay != 50 {
		t.Errorf("sphere not consolidated: %+v", cl)
	}
	if c.ArenaSpheres != 1 {
		t.Errorf("ArenaSpheres = %d, want 1", c.ArenaSpheres)
	}
	// Контрибуция 15% от 1000 = 150, но не больше 80.
	if math.Abs(target.Treasury-920) > 1e-6 || math.Abs(c.Treasury-(ownerTreasuryBefore+80)) > 1e-6 {
		t.Errorf("tribute wrong: target=%v owner=%v (was %v)", target.Treasury, c.Treasury, ownerTreasuryBefore)
	}
	if c.LaughPoints != 106 {
		t.Errorf("consolidation laugh = %v, want 106", c.LaughPoints)
	}
	if c.DynastyPrestige != clampRange(prestigeBefore+4, 0, DynastyPrestigeMax) {
		t.Errorf("consolidation prestige = %d, want %d", c.DynastyPrestige, clampRange(prestigeBefore+4, 0, DynastyPrestigeMax))
	}
	// Бонус сферы: торговля +3%, наука +1%; напряжение осталось <=20, так что +1% торговли на месте.
	modsAfter := e.CountryModifiers(c)
	if math.Abs((modsAfter.TradeMult-modsBefore.TradeMult)-0.03) > 1e-9 || math.Abs((modsAfter.ResearchMult-modsBefore.ResearchMult)-0.01) > 1e-9 {
		t.Errorf("sphere modifiers wrong: trade delta=%v research delta=%v", modsAfter.TradeMult-modsBefore.TradeMult, modsAfter.ResearchMult-modsBefore.ResearchMult)
	}
	// Закреплённая сфера больше не растёт и не консолидируется повторно.
	ownerTreasuryBefore = c.Treasury
	cl.Influence = 100
	e.processArena()
	if c.ArenaSpheres != 1 || c.Treasury != ownerTreasuryBefore {
		t.Errorf("consolidated sphere must not trigger twice: spheres=%d treasury=%v want %v", c.ArenaSpheres, c.Treasury, ownerTreasuryBefore)
	}

	// ИИ-великая держава сама заводит сферу и не трогает страну игрока.
	var aiGP *Country
	for _, id := range e.Arena.GreatPowers {
		if id != pid && e.Countries[id] != nil {
			aiGP = e.Countries[id]
			break
		}
	}
	if aiGP == nil {
		t.Fatal("no AI great power")
	}
	aiGP.Treasury = 5000
	aiGP.LaughPoints = 0
	aiGP.ArenaClaimCooldown = 0
	aiGP.ArenaSpheres = 0
	e.Arena.Claims = filterClaimsOwner(e.Arena.Claims, aiGP.ID)
	e.aiClaimSphere(aiGP)
	foundAI := false
	for _, cl := range e.Arena.Claims {
		if cl.OwnerID == aiGP.ID {
			foundAI = true
			if cl.TargetID == pid {
				t.Error("AI must never claim sphere in player's country")
			}
			if e.IsGreatPower(cl.TargetID) {
				t.Error("AI claimed a great power")
			}
		}
	}
	if !foundAI {
		t.Error("AI great power must claim at least one sphere")
	}
	if aiGP.LaughPoints != 3 {
		t.Errorf("AI claim must add +3 laugh: %v", aiGP.LaughPoints)
	}
}

func filterClaimsOwner(claims []*ImperialClaim, ownerID string) []*ImperialClaim {
	out := make([]*ImperialClaim, 0, len(claims))
	for _, cl := range claims {
		if cl != nil && cl.OwnerID != ownerID {
			out = append(out, cl)
		}
	}
	return out
}

func TestArenaCrises(t *testing.T) {
	e, pid, c := newArenaEngine(t)
	industrialGrant(c)
	makeArenaHegemon(t, e, c)
	e.Arena.NextCrisisDay = 100
	e.Arena.Tension = 20
	e.Time = 100
	newsBefore := len(e.WorldNews)
	e.processArena()
	if e.Arena.PendingCrisis == nil {
		t.Fatal("crisis must spawn on schedule")
	}
	cr := e.Arena.PendingCrisis
	if cr.ID == "" || cr.Title == "" || cr.Text == "" || cr.Flavor == "" || cr.DaysLeft != ArenaCrisisDays || cr.StartedDay != 100 {
		t.Errorf("crisis fields wrong: %+v", cr)
	}
	if cr.CountryA == "" || cr.CountryB == "" || cr.CountryA == cr.CountryB || !e.IsGreatPower(cr.CountryA) || !e.IsGreatPower(cr.CountryB) {
		t.Errorf("crisis great powers wrong: A=%q B=%q", cr.CountryA, cr.CountryB)
	}
	if e.Arena.Crises != 1 || e.Arena.CrisisSeq != 1 || e.Arena.LastCrisisDay != 100 || e.Arena.NextCrisisDay <= 100 {
		t.Errorf("crisis scheduling wrong: %+v", e.Arena)
	}
	if len(e.WorldNews) <= newsBefore || !strings.Contains(e.WorldNews[len(e.WorldNews)-1].Text, "мировой кризис") {
		t.Error("crisis must add world news")
	}
	// Первый тик после появления уменьшает срок; кризис ждёт решения.
	c.Treasury = 100
	prestigeBefore, laughBefore := c.DynastyPrestige, c.LaughPoints
	relBefore := e.RelationBetween(cr.CountryA, cr.CountryB)
	tensionBefore := e.Arena.Tension
	if err := e.ArenaCrisisAction(pid, "nope"); err == nil {
		t.Error("unknown crisis option must fail")
	}
	if err := e.ArenaCrisisAction(pid, "compromise"); err != nil {
		t.Fatalf("compromise: %v", err)
	}
	if e.Arena.PendingCrisis != nil {
		t.Error("pending crisis must clear")
	}
	if e.Arena.ResolvedCrises != 1 || c.ArenaCrisesHandled != 1 || c.ArenaCompromises != 1 || c.ArenaHardline != 0 {
		t.Errorf("crisis counters wrong: arena=%d handled=%d comp=%d hard=%d", e.Arena.ResolvedCrises, c.ArenaCrisesHandled, c.ArenaCompromises, c.ArenaHardline)
	}
	if c.Treasury != 100-ArenaCompromiseCost {
		t.Errorf("compromise treasury = %v, want %v", c.Treasury, 100-ArenaCompromiseCost)
	}
	if c.LaughPoints != laughBefore+4 {
		t.Errorf("compromise laugh = %v, want %v", c.LaughPoints, laughBefore+4)
	}
	if c.DynastyPrestige != clampRange(prestigeBefore+1, 0, DynastyPrestigeMax) {
		t.Errorf("compromise prestige = %d, want %d", c.DynastyPrestige, clampRange(prestigeBefore+1, 0, DynastyPrestigeMax))
	}
	if e.Arena.Tension > tensionBefore-1 {
		t.Errorf("compromise must lower tension: %v -> %v", tensionBefore, e.Arena.Tension)
	}
	if e.RelationBetween(cr.CountryA, cr.CountryB) != clampRange(relBefore+12, CountryRelationMin, CountryRelationMax) {
		t.Errorf("compromise relations = %d, want %d", e.RelationBetween(cr.CountryA, cr.CountryB), clampRange(relBefore+12, CountryRelationMin, CountryRelationMax))
	}
	if len(e.Arena.CrisisHistory) != 1 || !strings.Contains(e.Arena.CrisisHistory[0], "компромисс") {
		t.Errorf("crisis history wrong: %v", e.Arena.CrisisHistory)
	}
	if err := e.ArenaCrisisAction(pid, "yield"); err == nil {
		t.Error("crisis action without pending crisis must fail")
	}

	// Уступка: без казны, напряжение вниз, легитимность и смех.
	e.Arena.PendingCrisis = &ArenaCrisis{ID: "c2", Title: "Тестовый кризис", Text: "Текст", TensionGain: 10, DaysLeft: 5}
	e.Arena.Tension = 40
	e.Arena.NextCrisisDay = 99999
	c.Treasury = 0
	if err := e.ArenaCrisisAction(pid, "compromise"); err == nil {
		t.Error("compromise without treasury must fail")
	}
	legitBefore := c.Ruler.Legitimacy
	laughBefore = c.LaughPoints
	if err := e.ArenaCrisisAction(pid, "yield"); err != nil {
		t.Fatalf("yield: %v", err)
	}
	if e.Arena.PendingCrisis != nil || math.Abs(e.Arena.Tension-(40-ArenaCrisisYieldDrop)) > 1e-9 || e.Arena.ResolvedCrises != 2 {
		t.Errorf("yield effects wrong: pending=%v tension=%v resolved=%d", e.Arena.PendingCrisis, e.Arena.Tension, e.Arena.ResolvedCrises)
	}
	if c.LaughPoints != laughBefore+2 || c.Ruler.Legitimacy != clampRange(legitBefore-2, 1, LegitimacyMax) {
		t.Errorf("yield rewards wrong: laugh %v->%v legit %d->%d", laughBefore, c.LaughPoints, legitBefore, c.Ruler.Legitimacy)
	}
	if c.ArenaCompromises != 1 || c.ArenaHardline != 0 {
		t.Errorf("yield must not count as compromise/hardline: %d/%d", c.ArenaCompromises, c.ArenaHardline)
	}

	// Твёрдая позиция: напряжение вверх, престиж и смех, отношения вниз.
	e.Arena.PendingCrisis = &ArenaCrisis{ID: "c3", Title: "Тестовый кризис 2", Text: "Текст", CountryA: cr.CountryA, CountryB: cr.CountryB, TensionGain: 11, DaysLeft: 5}
	e.Arena.Tension = 30
	relBefore = e.RelationBetween(cr.CountryA, cr.CountryB)
	prestigeBefore, laughBefore = c.DynastyPrestige, c.LaughPoints
	c.Treasury = 0
	if err := e.ArenaCrisisAction(pid, "defy"); err != nil {
		t.Fatalf("defy: %v", err)
	}
	if e.Arena.PendingCrisis != nil || math.Abs(e.Arena.Tension-(30+11)) > 1e-9 {
		t.Errorf("defy tension wrong: %v (pending=%v)", e.Arena.Tension, e.Arena.PendingCrisis)
	}
	if c.ArenaHardline != 1 || c.ArenaCrisesHandled != 3 || e.Arena.ResolvedCrises != 3 {
		t.Errorf("defy counters wrong: hard=%d handled=%d resolved=%d", c.ArenaHardline, c.ArenaCrisesHandled, e.Arena.ResolvedCrises)
	}
	if c.LaughPoints != laughBefore+5 || c.DynastyPrestige != clampRange(prestigeBefore+5, 0, DynastyPrestigeMax) {
		t.Errorf("defy rewards wrong: laugh %v->%v prestige %d->%d", laughBefore, c.LaughPoints, prestigeBefore, c.DynastyPrestige)
	}
	if e.RelationBetween(cr.CountryA, cr.CountryB) != clampRange(relBefore-20, CountryRelationMin, CountryRelationMax) {
		t.Errorf("defy relations = %d, want %d", e.RelationBetween(cr.CountryA, cr.CountryB), clampRange(relBefore-20, CountryRelationMin, CountryRelationMax))
	}
	if !strings.Contains(e.Arena.CrisisHistory[len(e.Arena.CrisisHistory)-1], "твёрдая позиция") {
		t.Errorf("hardline history missing: %v", e.Arena.CrisisHistory)
	}

	// Просрочка: кризис разрешается уступкой сам.
	e.Arena.NextCrisisDay = 99999
	e.Arena.Tension = 40
	e.Arena.PendingCrisis = &ArenaCrisis{ID: "c4", Title: "Забытый кризис", Text: "Текст", DaysLeft: 1, TensionGain: 10}
	e.Time = 200
	e.processArena()
	if e.Arena.PendingCrisis != nil {
		t.Error("expired crisis must resolve automatically")
	}
	if e.Arena.ResolvedCrises != 4 || e.Arena.Tension >= 30 || e.Arena.Tension < 24 {
		t.Errorf("expired crisis resolution wrong: resolved=%d tension=%v", e.Arena.ResolvedCrises, e.Arena.Tension)
	}

	// В режиме бога кризис разрешается сразу, без ожидания игрока.
	ge := newTestEngine(t)
	ge.EnableGodMode("great_goose")
	if ge.Arena == nil || !ge.Arena.Enabled {
		t.Fatal("god mode must have arena layer")
	}
	ge.Arena.NextCrisisDay = 10
	ge.Arena.Tension = 30
	ge.Time = 10
	ge.processArena()
	if ge.Arena.Crises != 1 || ge.Arena.ResolvedCrises != 1 || ge.Arena.PendingCrisis != nil {
		t.Errorf("god mode crisis must resolve immediately: crises=%d resolved=%d pending=%v", ge.Arena.Crises, ge.Arena.ResolvedCrises, ge.Arena.PendingCrisis)
	}
}

func TestArenaWorldWarSummitsAndAchievements(t *testing.T) {
	e, pid, c := newArenaEngine(t)
	industrialGrant(c)
	c.Treasury = 2000
	c.LaughPoints = 100
	makeArenaHegemon(t, e, c)

	// Модификаторы напряжения: 75+ — минус к торговле и науке, 20− — плюс к торговле.
	e.Arena.Tension = 50
	mid := e.CountryModifiers(c)
	e.Arena.Tension = 80
	high := e.CountryModifiers(c)
	if math.Abs((high.TradeMult-mid.TradeMult)+0.02) > 1e-9 || math.Abs((high.ResearchMult-mid.ResearchMult)+0.02) > 1e-9 {
		t.Errorf("high tension modifiers wrong: trade %v research %v", high.TradeMult-mid.TradeMult, high.ResearchMult-mid.ResearchMult)
	}
	e.Arena.Tension = 10
	low := e.CountryModifiers(c)
	if math.Abs((low.TradeMult-mid.TradeMult)-0.01) > 1e-9 {
		t.Errorf("low tension trade bonus wrong: %v", low.TradeMult-mid.TradeMult)
	}

	// Мировая война.
	e.Arena.NextCrisisDay = 99999
	e.Arena.Tension = 86
	e.Arena.LastWorldWarDay = 0
	e.Arena.WorldWars = 0
	e.Arena.WorldWarActive = false
	e.Time = 200
	e.processArena()
	if !e.Arena.WorldWarActive || e.Arena.WorldWar == nil {
		t.Fatalf("tension 86 must trigger world war: %+v", e.Arena)
	}
	ww := e.Arena.WorldWar
	if e.Arena.WorldWars != 1 || ww.StartedAt != 200 || ww.LeaderA != e.Arena.Hegemon || ww.LeaderB == "" || ww.LeaderA == ww.LeaderB {
		t.Errorf("world war state wrong: %+v (hegemon=%q)", ww, e.Arena.Hegemon)
	}
	if len(ww.CampA) < 1 || len(ww.CampB) < 1 || len(ww.CampA)+len(ww.CampB) != len(e.CountryIDs()) {
		t.Errorf("camps wrong: A=%v B=%v countries=%d", ww.CampA, ww.CampB, len(e.CountryIDs()))
	}
	if !containsString(ww.CampA, ww.LeaderA) || !containsString(ww.CampB, ww.LeaderB) {
		t.Errorf("leaders must be in their camps: %+v", ww)
	}
	if !e.IsAtWar(ww.LeaderA, ww.LeaderB) {
		t.Error("world war leaders must be at war")
	}
	warsBefore := 0
	for _, x := range ww.CampA {
		for _, y := range ww.CampB {
			if e.IsAtWar(x, y) {
				warsBefore++
			}
		}
	}
	if warsBefore < 2 {
		t.Errorf("world war must create several wars, got %d", warsBefore)
	}
	if e.Arena.Tension < 90 {
		t.Errorf("world war tension = %v, want >= 90", e.Arena.Tension)
	}
	if !strings.Contains(e.WorldNews[len(e.WorldNews)-1].Text, "МИРОВАЯ ВОЙНА") {
		t.Errorf("world war news missing: %+v", e.WorldNews[len(e.WorldNews)-1])
	}
	// Во время мировой войны контрибуции доступны, белый мир — тоже.
	if err := e.CanConveneSummit(c, "white"); err != nil {
		t.Errorf("white summit during world war should be available: %v", err)
	}
	if err := e.CanConveneSummit(c, "reparations"); err != nil {
		t.Errorf("reparations summit during world war should be available: %v", err)
	}
	// Белый мир.
	tensionBefore := e.Arena.Tension
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	prestigeBefore := c.DynastyPrestige
	if err := e.ConveneSummit(pid, "white"); err != nil {
		t.Fatalf("ConveneSummit white: %v", err)
	}
	if e.Arena.WorldWarActive || e.Arena.WorldWar != nil {
		t.Errorf("white peace must end world war: %+v", e.Arena)
	}
	for _, x := range ww.CampA {
		for _, y := range ww.CampB {
			if e.IsAtWar(x, y) {
				t.Errorf("war between %s and %s must end after summit", x, y)
			}
		}
	}
	if c.Treasury != treasuryBefore-ArenaSummitCost || c.ArenaSummitsHeld != 1 || c.ArenaSummitCooldown != ArenaSummitCooldownDays {
		t.Errorf("summit state wrong: treasury=%v summits=%d cd=%d", c.Treasury, c.ArenaSummitsHeld, c.ArenaSummitCooldown)
	}
	if math.Abs(e.Arena.Tension-(tensionBefore-ArenaWorldWarSummitDrop)) > 1e-9 {
		t.Errorf("white peace tension = %v, want %v", e.Arena.Tension, tensionBefore-ArenaWorldWarSummitDrop)
	}
	if c.LaughPoints != laughBefore+6 {
		t.Errorf("white peace laugh = %v, want %v", c.LaughPoints, laughBefore+6)
	}
	if c.DynastyPrestige != clampRange(prestigeBefore+3, 0, DynastyPrestigeMax) {
		t.Errorf("white peace prestige = %d, want %d", c.DynastyPrestige, clampRange(prestigeBefore+3, 0, DynastyPrestigeMax))
	}
	if e.Arena.Summits != 1 || e.Arena.LastSummitDay != 200 {
		t.Errorf("summit counters wrong: %+v", e.Arena)
	}
	if err := e.CanConveneSummit(c, "white"); err == nil || !strings.Contains(err.Error(), "через") {
		t.Errorf("summit during cooldown must fail, got %v", err)
	}

	// Вторая мировая война и контрибуции.
	e.Arena.Tension = 90
	e.Time = 400
	e.processArena()
	if !e.Arena.WorldWarActive || e.Arena.WorldWars != 2 {
		t.Fatalf("second world war must start after cooldown: %+v", e.Arena)
	}
	ww2 := e.Arena.WorldWar
	c.ArenaSummitCooldown = 0
	opponentID := ww2.LeaderB
	if containsString(ww2.CampB, pid) {
		opponentID = ww2.LeaderA
	}
	opp := e.Countries[opponentID]
	opp.Treasury = 1000
	treasuryBefore = c.Treasury
	tensionBefore = e.Arena.Tension
	prestigeBefore = c.DynastyPrestige
	laughBefore = c.LaughPoints
	if err := e.ConveneSummit(pid, "reparations"); err != nil {
		t.Fatalf("ConveneSummit reparations: %v", err)
	}
	if e.Arena.WorldWarActive {
		t.Error("reparations summit must end world war")
	}
	// 40 казны за конференцию, 150 контрибуции (15% от 1000).
	if c.Treasury != treasuryBefore-ArenaSummitCost+150 {
		t.Errorf("reparations treasury = %v, want %v", c.Treasury, treasuryBefore-ArenaSummitCost+150)
	}
	if opp.Treasury != 850 {
		t.Errorf("opponent treasury after reparations = %v, want 850", opp.Treasury)
	}
	if c.ArenaSummitsHeld != 2 || c.ArenaSummitCooldown != ArenaSummitCooldownDays {
		t.Errorf("reparations summit counters wrong: summits=%d cd=%d", c.ArenaSummitsHeld, c.ArenaSummitCooldown)
	}
	if math.Abs(e.Arena.Tension-(tensionBefore-20)) > 1e-9 {
		t.Errorf("reparations tension = %v, want %v", e.Arena.Tension, tensionBefore-20)
	}
	if c.DynastyPrestige != clampRange(prestigeBefore+3+4, 0, DynastyPrestigeMax) {
		t.Errorf("reparations prestige = %d, want %d", c.DynastyPrestige, clampRange(prestigeBefore+7, 0, DynastyPrestigeMax))
	}
	if c.LaughPoints != laughBefore+4 {
		t.Errorf("reparations laugh = %v, want %v", c.LaughPoints, laughBefore+4)
	}

	// Обычная конференция о разоружении (вне мировой войны).
	c.ArenaSummitCooldown = 0
	e.Arena.Tension = 40
	c.Treasury = 500
	treasuryBefore, laughBefore = c.Treasury, c.LaughPoints
	legitBefore := c.Ruler.Legitimacy
	e.Time = 500
	e.Arena.NextCrisisDay = 99999
	if err := e.ConveneSummit(pid, "reparations"); err == nil {
		t.Error("reparations outside world war must fail")
	}
	if err := e.ConveneSummit(pid, "white"); err != nil {
		t.Fatalf("ConveneSummit disarmament: %v", err)
	}
	if math.Abs(e.Arena.Tension-(40-ArenaSummitTensionDrop)) > 1e-9 || e.Arena.WorldWarActive {
		t.Errorf("disarmament summit tension wrong: %v", e.Arena.Tension)
	}
	if c.Treasury != treasuryBefore-ArenaSummitCost || c.ArenaSummitsHeld != 3 || c.LaughPoints != laughBefore+4 {
		t.Errorf("disarmament summit effects wrong: treasury=%v summits=%d laugh=%v", c.Treasury, c.ArenaSummitsHeld, c.LaughPoints)
	}
	if c.Ruler.Legitimacy != clampRange(legitBefore+2, 1, LegitimacyMax) {
		t.Errorf("disarmament legitimacy = %d, want %d", c.Ruler.Legitimacy, clampRange(legitBefore+2, 1, LegitimacyMax))
	}
	// Низкое напряжение — конференция не нужна; не-великая держава не может созвать.
	e.Arena.Tension = 10
	c.ArenaSummitCooldown = 0
	if err := e.CanConveneSummit(c, "white"); err == nil {
		t.Error("summit at low tension must fail")
	}
	minorID := arenaNonGreatTarget(e, pid, nil)
	if minorID != "" {
		e.Arena.Tension = 50
		if err := e.ConveneSummit(minorID, "white"); err == nil || !strings.Contains(err.Error(), "великие державы") {
			t.Errorf("minor power summit must fail, got %v", err)
		}
	}
	// Неизвестные действия/страны.
	if err := e.ArenaAction(pid, "nope", "", ""); err == nil {
		t.Error("unknown arena action must fail")
	}
	if err := e.ArenaAction("nope", "claim_sphere", "", ""); err == nil {
		t.Error("arena action for unknown country must fail")
	}

	// Достижения слоя.
	ach := map[string]AchievementDef{}
	for _, a := range AchievementsCatalog() {
		ach[a.ID] = a
	}
	if !ach["arena_great_power"].Check(e, c) || !ach["arena_hegemon"].Check(e, c) {
		t.Error("great power / hegemon achievements must unlock")
	}
	if ach["arena_great_power"].Check(e, e.Countries[minorID]) {
		t.Error("minor power must not get great power achievement")
	}
	c.ArenaSpheres = 1
	if !ach["arena_first_sphere"].Check(e, c) || ach["arena_three_spheres"].Check(e, c) {
		t.Error("sphere achievements thresholds wrong (1 vs 3)")
	}
	c.ArenaSpheres = 3
	if !ach["arena_three_spheres"].Check(e, c) {
		t.Error("three spheres achievement must unlock")
	}
	c.ArenaHardline = 1
	c.ArenaCompromises = 3
	c.ArenaSummitsHeld = 1
	if !ach["arena_hardline"].Check(e, c) || !ach["arena_compromise"].Check(e, c) || !ach["arena_summit"].Check(e, c) {
		t.Error("crisis / summit achievements must unlock")
	}
	if !ach["arena_worldwar"].Check(e, c) {
		t.Error("world war survivor achievement must unlock after war")
	}
}

func TestArenaDeterminism(t *testing.T) {
	run := func() []byte {
		e, pid, c := newArenaEngine(t)
		industrialGrant(c)
		makeArenaHegemon(t, e, c)
		target := arenaNonGreatTarget(e, pid, nil)
		if target == "" {
			t.Fatal("no non-great target")
		}
		if err := e.ClaimSphere(pid, target); err != nil {
			t.Fatalf("claim: %v", err)
		}
		e.Arena.NextCrisisDay = 30
		e.Arena.Tension = 25
		for day := 1; day <= 25; day++ {
			e.Time = day
			e.processArena()
			if e.Arena.PendingCrisis != nil {
				if err := e.ArenaCrisisAction(pid, "compromise"); err != nil {
					t.Fatalf("crisis resolve day %d: %v", day, err)
				}
			}
		}
		data, err := json.Marshal(struct {
			A *ArenaState
			C *Country
		}{e.Arena, c})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return data
	}
	a, b := run(), run()
	if string(a) != string(b) {
		t.Errorf("arena layer must be deterministic:\n%s\n%s", a, b)
	}
}
