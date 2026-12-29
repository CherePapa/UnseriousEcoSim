package simulation

import (
	"testing"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

func newBronzeEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	c := e.Countries[e.PlayerCountry]
	c.Era = EraBronze
	e.EnsureBronzeAge(c)
	return e, e.PlayerCountry, c
}

func bronzeGrant(c *Country) {
	c.Treasury = 5000
	for _, good := range []string{"wheat", "wood", "tools", "wool", "pottery", "stone", "iron"} {
		addResource(c, good, 500)
	}
}

func TestBronzeInitStagesAndTechGate(t *testing.T) {
	e, pid, c := newBronzeEngine(t)
	if !c.BronzeReady || c.Era != EraBronze || c.BronzeStage != 0 {
		t.Fatalf("bronze layer not initialized: ready=%v era=%v stage=%d", c.BronzeReady, c.Era, c.BronzeStage)
	}
	if c.BronzeScribe == nil || c.BronzeScribe.Name == "" || c.BronzeScribe.Trait == "" {
		t.Fatalf("scribe not generated: %+v", c.BronzeScribe)
	}
	if BronzeScribeTraitTitle(c.BronzeScribe.Trait) == "" || BronzeScribeTraitDesc(c.BronzeScribe.Trait) == "" {
		t.Error("scribe trait title/desc must not be empty")
	}
	if len(BronzeTablets()) != 8 || len(bronzeScribeTraitDefs) != 4 {
		t.Errorf("bronze catalog sizes wrong: tablets=%d traits=%d", len(BronzeTablets()), len(bronzeScribeTraitDefs))
	}

	// Античность закрыта до стадии «Первая держава».
	c.Techs = append(c.Techs, "fire", "stone_tools", "pottery", "bronze_working", "writing")
	antTech := mustTech(t, "ancient_civilization")
	if reason := e.BronzeResearchBlocked(c, antTech); reason == "" {
		t.Fatal("antiquity must be blocked before bronze stage 3")
	}
	if err := e.SetResearch(pid, "ancient_civilization"); err == nil {
		t.Fatal("SetResearch ancient_civilization must fail before stage 3")
	}
	for _, tech := range e.AvailableTechs(pid) {
		if tech.ID == "ancient_civilization" {
			t.Error("ancient_civilization must not be available before stage 3")
		}
	}

	// Очки бронзы двигают стадии (не более одной в день).
	c.BronzePoints += 300
	e.processBronzeAge(c)
	if c.BronzeStage != 1 {
		t.Fatalf("stage after one day = %d, want 1", c.BronzeStage)
	}
	for i := 0; i < 5 && c.BronzeStage < 3; i++ {
		e.processBronzeAge(c)
	}
	if c.BronzeStage != 3 {
		t.Fatalf("stage after days = %d, want 3", c.BronzeStage)
	}
	if reason := e.BronzeResearchBlocked(c, antTech); reason != "" {
		t.Errorf("antiquity must unlock at stage 3: %s", reason)
	}
	if err := e.SetResearch(pid, "ancient_civilization"); err != nil {
		t.Fatalf("SetResearch ancient_civilization at stage 3: %v", err)
	}
	// Вне бронзового слоя гейт не мешает старым тестам.
	plain := newTestEngine(t)
	pc := plain.Countries[firstID(plain)]
	pc.Techs = []string{"bronze_working", "writing"}
	if plain.BronzeResearchBlocked(pc, antTech) != "" {
		t.Error("legacy engine without BronzeReady must not be gated")
	}
}

func TestBronzeTabletsChariotsAndCaravans(t *testing.T) {
	e, pid, c := newBronzeEngine(t)
	bronzeGrant(c)
	c.Techs = append(c.Techs, "wheel")

	// Клинописные таблички: все 8.
	for i, def := range BronzeTablets() {
		if err := e.CanInscribeTablet(c, def.ID); err != nil {
			t.Fatalf("CanInscribeTablet %s: %v", def.ID, err)
		}
		if err := e.InscribeTablet(pid, def.ID); err != nil {
			t.Fatalf("InscribeTablet #%d %s: %v", i+1, def.ID, err)
		}
	}
	if len(c.BronzeTablets) != 8 || c.BronzePoints < 8*BronzeTabletPoints {
		t.Errorf("tablets not inscribed: %d points=%d", len(c.BronzeTablets), c.BronzePoints)
	}
	if err := e.InscribeTablet(pid, "measures"); err == nil {
		t.Error("duplicate tablet must fail")
	}
	if mods := e.CountryModifiers(c); mods.TradeMult < 0.10 {
		t.Errorf("tablets must add trade modifiers, got %+v", mods)
	}

	// Колесницы: без «Колеса» нельзя, с «Колесом» — до предела.
	c.Techs = removeString(c.Techs, "wheel")
	if err := e.CanBuildChariot(c); err == nil {
		t.Error("chariot without wheel must be blocked")
	}
	c.Techs = append(c.Techs, "wheel")
	for i := 0; i < BronzeChariotBaseCap; i++ {
		if err := e.BuildChariot(pid); err != nil {
			t.Fatalf("BuildChariot #%d: %v", i+1, err)
		}
	}
	if c.BronzeChariots != BronzeChariotBaseCap {
		t.Errorf("chariots = %d, want %d", c.BronzeChariots, BronzeChariotBaseCap)
	}
	if err := e.BuildChariot(pid); err == nil {
		t.Error("chariot over base cap must fail")
	}
	c.Techs = append(c.Techs, "chariotry")
	if MaxBronzeChariots(c) != BronzeChariotTechCap {
		t.Errorf("chariot cap with tech = %d, want %d", MaxBronzeChariots(c), BronzeChariotTechCap)
	}
	if err := e.BuildChariot(pid); err != nil {
		t.Fatalf("BuildChariot with chariotry tech: %v", err)
	}
	if mods := e.CountryModifiers(c); mods.ArmyMult < 0.2 {
		t.Errorf("chariots must add ArmyMult, got %+v", mods)
	}
	// Смотр колесниц и кулдаун.
	if err := e.ChariotParade(pid); err != nil {
		t.Fatalf("ChariotParade: %v", err)
	}
	if c.BronzeChariotCooldown <= 0 || c.BronzeParades != 1 {
		t.Errorf("parade state wrong: cooldown=%d parades=%d", c.BronzeChariotCooldown, c.BronzeParades)
	}
	if err := e.ChariotParade(pid); err == nil {
		t.Error("parade during cooldown must fail")
	}

	// Караван: успешный рейс.
	ids := e.CountryIDs()
	targetID := ""
	for _, id := range ids {
		if id != pid {
			targetID = id
			break
		}
	}
	target := e.Countries[targetID]
	e.ChangeRelations(pid, targetID, 60)
	if err := e.CanSendBronzeCaravan(c, target); err != nil {
		t.Fatalf("CanSendBronzeCaravan: %v", err)
	}
	if got := BronzeCaravanSuccess(e, c, target); got < 15 || got > 95 {
		t.Errorf("caravan success out of range: %d", got)
	}
	if got := BronzeCaravanProfit(e, c, target); got <= 0 {
		t.Errorf("caravan profit must be positive, got %v", got)
	}
	treasuryBefore := c.Treasury
	if err := e.StartBronzeCaravan(pid, targetID); err != nil {
		t.Fatalf("StartBronzeCaravan: %v", err)
	}
	if c.BronzeCaravan == nil || c.BronzeCaravan.TargetID != targetID {
		t.Fatalf("active caravan missing: %+v", c.BronzeCaravan)
	}
	if err := e.StartBronzeCaravan(pid, targetID); err == nil {
		t.Error("second caravan while active must fail")
	}
	profit := c.BronzeCaravan.Profit
	c.BronzeCaravan.Success = 100
	for i := 0; i < 20 && c.BronzeCaravan != nil; i++ {
		e.Time++
		e.processBronzeAge(c)
	}
	if c.BronzeCaravan != nil {
		t.Fatal("caravan must resolve after its days")
	}
	if c.BronzeCaravansDone != 1 || c.Treasury < treasuryBefore-25+profit-1 {
		t.Errorf("successful caravan wrong: done=%d treasury=%v before=%v profit=%v", c.BronzeCaravansDone, c.Treasury, treasuryBefore, profit)
	}
	// Провальный рейс.
	bronzeGrant(c)
	if err := e.StartBronzeCaravan(pid, targetID); err != nil {
		t.Fatalf("StartBronzeCaravan second: %v", err)
	}
	c.BronzeCaravan.Success = 0
	for i := 0; i < 20 && c.BronzeCaravan != nil; i++ {
		e.Time++
		e.processBronzeAge(c)
	}
	if c.BronzeCaravansFailed != 1 {
		t.Errorf("failed caravan count = %d, want 1", c.BronzeCaravansFailed)
	}
}

func TestBronzeContentCatalog(t *testing.T) {
	for _, id := range []string{"cuneiform", "chariotry", "bronze_code", "canal_irrigation", "potter_wheel", "bronze_armor", "caravan_roads", "star_calendar"} {
		if _, ok := LookupTech(id); !ok {
			t.Errorf("bronze tech %q missing", id)
		}
	}
	for _, id := range []string{"law_bronze_code", "law_royal_road", "law_chariot_levy", "law_tablet_house"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("bronze law %q missing", id)
			continue
		}
		if law.MinEra != "bronze" {
			t.Errorf("law %q min era = %q, want bronze", id, law.MinEra)
		}
	}
	for _, id := range []string{"goose_ziggurat", "sun_chariot"} {
		w, ok := LookupWonder(id)
		if !ok || w.MinEra != EraBronze {
			t.Errorf("bronze wonder %q missing or wrong era: %+v", id, w)
		}
	}
	if len(WonderCatalog()) != 22 {
		t.Errorf("wonders = %d, want 22", len(WonderCatalog()))
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
	var _ gamedata.Tech
}
