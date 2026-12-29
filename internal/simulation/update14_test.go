package simulation

import (
	"testing"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

func newStoneEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsureStoneAges()
	c := e.Countries[e.PlayerCountry]
	return e, e.PlayerCountry, c
}

func TestStoneAgeInitTotemsStagesAndBronzeGate(t *testing.T) {
	e, pid, c := newStoneEngine(t)
	if !c.StoneReady || c.Era != EraStone || c.StoneStage != 0 {
		t.Fatalf("stone age not initialized: ready=%v era=%v stage=%d", c.StoneReady, c.Era, c.StoneStage)
	}
	if c.StoneShaman == nil || c.StoneShaman.Name == "" || c.StoneShaman.Trait == "" {
		t.Fatalf("shaman not generated: %+v", c.StoneShaman)
	}
	if c.StoneTotem != "" {
		t.Errorf("player must choose totem themselves, got %q", c.StoneTotem)
	}
	// У ИИ тотем выбирается автоматически.
	ai := e.Countries[e.CountryIDs()[1]]
	if ai.StoneTotem == "" {
		t.Error("AI country must get a totem automatically")
	}
	if len(StoneTotems()) != 6 || len(StoneRituals()) != 4 || len(StoneHunts()) != 5 || len(StoneMurals()) != 8 {
		t.Errorf("catalog sizes wrong: totems=%d rituals=%d hunts=%d murals=%d",
			len(StoneTotems()), len(StoneRituals()), len(StoneHunts()), len(StoneMurals()))
	}

	// Первый выбор тотема бесплатный.
	c.Treasury, c.LaughPoints = 500, 100
	if err := e.ChooseTotem(pid, "great_goose"); err != nil {
		t.Fatalf("ChooseTotem first: %v", err)
	}
	if c.StoneTotem != "great_goose" || StoneTotemTitle(c.StoneTotem) != "Великий Гусь" {
		t.Errorf("totem not applied: %q", c.StoneTotem)
	}
	if err := e.ChooseTotem(pid, "great_goose"); err == nil {
		t.Error("same totem must fail")
	}
	// Смена тотема стоит 60 казны и 10 смеха.
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseTotem(pid, "bear"); err != nil {
		t.Fatalf("ChooseTotem change: %v", err)
	}
	if c.Treasury != treasuryBefore-StoneTotemChangeCost {
		t.Errorf("totem change treasury = %v, want %v", c.Treasury, treasuryBefore-StoneTotemChangeCost)
	}
	if c.LaughPoints < laughBefore-StoneTotemChangeLaugh {
		t.Errorf("totem change must spend laugh: before=%v after=%v", laughBefore, c.LaughPoints)
	}
	if mods := e.CountryModifiers(c); mods.ArmyMult < 0.06 {
		t.Errorf("bear totem must add ArmyMult, got %+v", mods)
	}

	// Бронза закрыта до стадии «Вождество» в живом Каменном веке.
	c.Techs = append(c.Techs, "fire", "stone_tools")
	if reason := e.stoneResearchBlocked(c, mustTech(t, "bronze_working")); reason == "" {
		t.Fatal("bronze must be blocked before stage 3")
	}
	if err := e.SetResearch(pid, "bronze_working"); err == nil {
		t.Fatal("SetResearch bronze_working must fail before stage 3")
	}
	found := false
	for _, tech := range e.AvailableTechs(pid) {
		if tech.ID == "bronze_working" {
			found = true
		}
	}
	if found {
		t.Error("bronze_working must not be listed as available before stage 3")
	}

	// Очки древности двигают стадии автоматически (не более одной в день).
	c.StonePoints += 200
	e.processStoneAge(c)
	if c.StoneStage != 1 {
		t.Fatalf("stage after one day = %d, want 1", c.StoneStage)
	}
	for i := 0; i < 4 && c.StoneStage < 3; i++ {
		e.processStoneAge(c)
	}
	if c.StoneStage != 3 {
		t.Fatalf("stage after several days = %d, want 3", c.StoneStage)
	}
	if e.stoneResearchBlocked(c, mustTech(t, "bronze_working")) != "" {
		t.Error("bronze must be unlocked at stage 3")
	}
	if err := e.SetResearch(pid, "bronze_working"); err != nil {
		t.Fatalf("SetResearch bronze_working at stage 3: %v", err)
	}
}

func mustTech(t *testing.T, id string) (tech gamedata.Tech) {
	t.Helper()
	tt, ok := LookupTech(id)
	if !ok {
		t.Fatalf("tech %q not found", id)
	}
	return tt
}

func TestStoneRitualsHuntsMuralsAndTribes(t *testing.T) {
	e, pid, c := newStoneEngine(t)
	c.Treasury = 5000
	for _, good := range []string{"wheat", "wood", "tools", "stone"} {
		addResource(c, good, 500)
	}
	// Гарантируем подходящие угодья для охоты.
	owned := e.World.TilesByOwner(pid)
	if len(owned) == 0 {
		t.Fatal("player owns no tiles")
	}
	owned[0].Terrain = TerrainPlains

	// Обряды.
	if err := e.ChooseTotem(pid, "owl"); err != nil {
		t.Fatalf("ChooseTotem: %v", err)
	}
	if err := e.PerformRitual(pid, "rain"); err != nil {
		t.Fatalf("PerformRitual rain: %v", err)
	}
	if c.StoneRitualCooldown <= 0 || c.StoneRitualsDone != 1 {
		t.Errorf("ritual cooldown/done wrong: cooldown=%d done=%d", c.StoneRitualCooldown, c.StoneRitualsDone)
	}
	if err := e.PerformRitual(pid, "hunt"); err == nil {
		t.Error("ritual during cooldown must fail")
	}
	c.StoneRitualCooldown = 0
	if err := e.PerformRitual(pid, "hunt"); err != nil {
		t.Fatalf("PerformRitual hunt: %v", err)
	}
	if c.StoneHuntHelp <= 0 {
		t.Error("hunt ritual must add hunt help")
	}
	if err := e.CanPerformRitual(c, "no_such_ritual"); err == nil {
		t.Error("unknown ritual must fail")
	}

	// Охота: с гарантированным успехом.
	if err := e.StartStoneHunt(pid, "bison"); err != nil {
		t.Fatalf("StartStoneHunt: %v", err)
	}
	if c.StoneHunt == nil || c.StoneHunt.ID != "bison" {
		t.Fatalf("active hunt missing: %+v", c.StoneHunt)
	}
	if err := e.StartStoneHunt(pid, "cave_goose"); err == nil {
		t.Error("second hunt while active must fail")
	}
	c.StoneHunt.Success = 100
	pointsBefore := c.StonePoints
	for i := 0; i < 30 && c.StoneHunt != nil; i++ {
		e.Time++
		e.processStoneAge(c)
	}
	if c.StoneHunt != nil {
		t.Fatal("hunt must resolve after its days")
	}
	if c.StoneHuntsDone != 1 || !containsString(c.StoneTrophies, "bison_skull") {
		t.Errorf("successful hunt wrong: done=%d failed=%d trophies=%v", c.StoneHuntsDone, c.StoneHuntsFailed, c.StoneTrophies)
	}
	if c.StonePoints <= pointsBefore {
		t.Errorf("hunt must add stone points: before=%d after=%d", pointsBefore, c.StonePoints)
	}

	// Охота с провалом (шанс 0 → бросок не меньше 0; ставим Success = -1? нельзя;
	// используем Success = 0, чтобы гарантированно провалиться).
	c.StoneHunt = &StoneHunt{ID: "mammoth", Title: "Тест", DaysLeft: 1, Success: 0}
	e.Time++
	e.processStoneAge(c)
	if c.StoneHunt != nil || c.StoneHuntsFailed != 1 {
		t.Errorf("failed hunt wrong: hunt=%+v failed=%d", c.StoneHunt, c.StoneHuntsFailed)
	}

	// Наскальные рисунки: все 8.
	for i := 0; i < len(StoneMurals()); i++ {
		if err := e.SendCaveArtist(pid); err != nil {
			t.Fatalf("SendCaveArtist #%d: %v", i+1, err)
		}
	}
	if len(c.StoneMurals) != len(StoneMurals()) || c.StoneArtistsSent != len(StoneMurals()) {
		t.Errorf("murals = %d sent=%d, want %d", len(c.StoneMurals), c.StoneArtistsSent, len(StoneMurals()))
	}
	if err := e.SendCaveArtist(pid); err == nil {
		t.Error("ninth mural must fail")
	}

	// Племена: обряд, родство, помощь на охоте.
	tiles := e.StoneTribeTilesNear(c)
	if len(tiles) == 0 {
		t.Fatal("no tribes in test world")
	}
	tile := tiles[0]
	tribe := tile.Tribe
	if tribe.Attitude == nil {
		tribe.Attitude = map[string]int{}
	}
	tribe.Attitude[pid] = 60
	before := tribe.Attitude[pid]
	if err := e.TribeRitual(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("TribeRitual: %v", err)
	}
	if tribe.Attitude[pid] <= before {
		t.Errorf("tribe ritual must raise attitude: %d -> %d", before, tribe.Attitude[pid])
	}
	c.StoneHuntHelp = 0
	if err := e.CanStoneKinship(c, tribe); err != nil {
		t.Fatalf("CanStoneKinship: %v", err)
	}
	if err := e.KinshipTribe(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("KinshipTribe: %v", err)
	}
	if !containsString(tribe.KinWith, pid) || c.StoneKinTribes != 1 || !tribe.Trade[pid] {
		t.Errorf("kinship not applied: kin=%v trade=%v count=%d", tribe.KinWith, tribe.Trade, c.StoneKinTribes)
	}
	if err := e.KinshipTribe(pid, tile.Q, tile.R); err == nil {
		t.Error("second kinship with same tribe must fail")
	}
	c.StoneHuntHelp = 0
	if err := e.AskTribeHuntHelp(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("AskTribeHuntHelp: %v", err)
	}
	if c.StoneHuntHelp <= 0 || c.StoneHuntHelpBy == "" {
		t.Errorf("hunt help not set: %d %q", c.StoneHuntHelp, c.StoneHuntHelpBy)
	}
}

func TestStoneAgeContentCatalog(t *testing.T) {
	for _, id := range []string{"dog_taming", "totem_lore", "cave_painting", "clan_order", "dugout_canoe", "great_hunt", "flint_craft", "shaman_ways"} {
		if _, ok := LookupTech(id); !ok {
			t.Errorf("stone tech %q missing", id)
		}
	}
	regular, mutated := 0, 0
	for _, tech := range Technologies() {
		if len(tech.RequiresMutations) > 0 {
			mutated++
		} else {
			regular++
		}
	}
	if regular > 290 || mutated < 140 {
		t.Errorf("tech catalog bounds broken: regular=%d mutated=%d", regular, mutated)
	}
	for _, id := range []string{"law_elders", "law_hospitality", "law_blood_feud", "law_ancestor_cult", "law_communal_land"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("stone custom %q missing", id)
			continue
		}
		if law.MinEra != "stone" {
			t.Errorf("custom %q min era = %q, want stone", id, law.MinEra)
		}
	}
	for _, id := range []string{"great_goose_circle", "mammoth_kurgan"} {
		w, ok := LookupWonder(id)
		if !ok || w.MinEra != EraStone {
			t.Errorf("stone wonder %q missing or wrong era: %+v", id, w)
		}
	}
	if len(WonderCatalog()) != 22 {
		t.Errorf("wonders = %d, want 22", len(WonderCatalog()))
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
}
