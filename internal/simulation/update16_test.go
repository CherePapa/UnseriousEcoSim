package simulation

import (
	"testing"
)

func newAntiquityEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	e.EnsureAntiquityAges()
	c := e.Countries[e.PlayerCountry]
	c.Era = EraAntiquity
	e.EnsureAntiquityAge(c)
	return e, e.PlayerCountry, c
}

func antiquityGrant(c *Country) {
	c.Treasury = 5000
	for _, good := range []string{"wheat", "wood", "tools", "wool", "pottery", "stone", "iron", "paper"} {
		addResource(c, good, 500)
	}
}

func TestAntiquityInitSchoolStageAndGate(t *testing.T) {
	e, pid, c := newAntiquityEngine(t)
	if !c.AntiquityReady || c.Era != EraAntiquity || c.AntiquityStage != 0 {
		t.Fatalf("antiquity layer not initialized: ready=%v era=%v stage=%d", c.AntiquityReady, c.Era, c.AntiquityStage)
	}
	if c.AntiquitySchool != "" {
		t.Errorf("player must choose school themselves, got %q", c.AntiquitySchool)
	}
	ai := e.Countries[e.CountryIDs()[1]]
	if ai.Era == EraAntiquity && ai.AntiquitySchool == "" {
		t.Error("AI country in Antiquity must get a school automatically")
	}
	if len(AntiquitySchools()) != 4 || len(AntiquityMonuments()) != 8 {
		t.Errorf("antiquity catalog sizes wrong: schools=%d monuments=%d", len(AntiquitySchools()), len(AntiquityMonuments()))
	}

	// Первый выбор школы бесплатный, смена — 80 казны и 10 смеха.
	c.Treasury, c.LaughPoints = 500, 100
	if err := e.ChooseAntiquitySchool(pid, "cynics"); err != nil {
		t.Fatalf("ChooseAntiquitySchool first: %v", err)
	}
	if c.AntiquitySchool != "cynics" || AntiquitySchoolTitle(c.AntiquitySchool) != "Киники" {
		t.Errorf("school not applied: %q", c.AntiquitySchool)
	}
	if err := e.ChooseAntiquitySchool(pid, "cynics"); err == nil {
		t.Error("same school must fail")
	}
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseAntiquitySchool(pid, "stoics"); err != nil {
		t.Fatalf("ChooseAntiquitySchool change: %v", err)
	}
	if c.Treasury != treasuryBefore-AntiquitySchoolChangeCost {
		t.Errorf("school change treasury = %v, want %v", c.Treasury, treasuryBefore-AntiquitySchoolChangeCost)
	}
	if c.LaughPoints < laughBefore-AntiquitySchoolChangeLaugh {
		t.Errorf("school change must spend laugh")
	}
	if mods := e.CountryModifiers(c); mods.ArmyMult < 0.03 {
		t.Errorf("stoics school must add ArmyMult, got %+v", mods)
	}

	// Средневековье закрыто до стадии «Империя».
	c.Techs = append(c.Techs, "bronze_working", "writing", "ancient_civilization", "bloomery")
	feudal := mustTech(t, "feudal_order")
	if reason := e.AntiquityResearchBlocked(c, feudal); reason == "" {
		t.Fatal("medieval must be blocked before antiquity stage 3")
	}
	if err := e.SetResearch(pid, "feudal_order"); err == nil {
		t.Fatal("SetResearch feudal_order must fail before stage 3")
	}
	for _, tech := range e.AvailableTechs(pid) {
		if tech.ID == "feudal_order" {
			t.Error("feudal_order must not be available before stage 3")
		}
	}

	c.AntiquityPoints += 400
	e.processAntiquityAge(c)
	if c.AntiquityStage != 1 {
		t.Fatalf("stage after one day = %d, want 1", c.AntiquityStage)
	}
	for i := 0; i < 5 && c.AntiquityStage < 3; i++ {
		e.processAntiquityAge(c)
	}
	if c.AntiquityStage != 3 {
		t.Fatalf("stage after days = %d, want 3", c.AntiquityStage)
	}
	if reason := e.AntiquityResearchBlocked(c, feudal); reason != "" {
		t.Errorf("medieval must unlock at stage 3: %s", reason)
	}
	if err := e.SetResearch(pid, "feudal_order"); err != nil {
		t.Fatalf("SetResearch feudal_order at stage 3: %v", err)
	}
	// Вне слоя Античности гейт не мешает старым тестам.
	plain := newTestEngine(t)
	pc := plain.Countries[firstID(plain)]
	pc.Techs = []string{"ancient_civilization", "bloomery"}
	if plain.AntiquityResearchBlocked(pc, feudal) != "" {
		t.Error("legacy engine without AntiquityReady must not be gated")
	}
}

func TestAntiquityMonumentsTriumphAndEmbassies(t *testing.T) {
	e, pid, c := newAntiquityEngine(t)
	antiquityGrant(c)

	// Восемь мраморных шедевров.
	for i, def := range AntiquityMonuments() {
		if err := e.CanCommissionMonument(c, def.ID); err != nil {
			t.Fatalf("CanCommissionMonument %s: %v", def.ID, err)
		}
		if err := e.CommissionMonument(pid, def.ID); err != nil {
			t.Fatalf("CommissionMonument #%d %s: %v", i+1, def.ID, err)
		}
	}
	if len(c.AntiquityMonuments) != 8 || c.AntiquityPoints < 8*AntiquityMonumentPoints {
		t.Errorf("monuments not created: %d points=%d", len(c.AntiquityMonuments), c.AntiquityPoints)
	}
	if err := e.CommissionMonument(pid, "forum"); err == nil {
		t.Error("duplicate monument must fail")
	}
	if mods := e.CountryModifiers(c); mods.ResearchMult < 0.1 || mods.TradeMult < 0.1 {
		t.Errorf("monuments must add trade/research modifiers, got %+v", mods)
	}

	// Триумф: нужен полк.
	if e.TotalArmyStrength(pid) < 100 {
		tile := e.World.TilesByOwner(pid)[0]
		e.addArmy(pid, "Тестовый легион", tile.Q, tile.R, 200, 70)
	}
	if err := e.HoldTriumph(pid); err != nil {
		t.Fatalf("HoldTriumph: %v", err)
	}
	if c.AntiquityTriumphCooldown <= 0 || c.AntiquityTriumphs != 1 {
		t.Errorf("triumph state wrong: cooldown=%d triumphs=%d", c.AntiquityTriumphCooldown, c.AntiquityTriumphs)
	}
	if err := e.HoldTriumph(pid); err == nil {
		t.Error("triumph during cooldown must fail")
	}

	// Великое посольство: успех и провал.
	var targetID string
	for _, id := range e.CountryIDs() {
		if id != pid {
			targetID = id
			break
		}
	}
	target := e.Countries[targetID]
	e.ChangeRelations(pid, targetID, 60)
	if err := e.CanSendAntiquityEmbassy(c, target); err != nil {
		t.Fatalf("CanSendAntiquityEmbassy: %v", err)
	}
	if got := AntiquityEmbassySuccess(e, c, target); got < 15 || got > 95 {
		t.Errorf("embassy success out of range: %d", got)
	}
	relBefore := e.RelationBetween(pid, targetID)
	if err := e.StartAntiquityEmbassy(pid, targetID); err != nil {
		t.Fatalf("StartAntiquityEmbassy: %v", err)
	}
	if c.AntiquityEmbassy == nil || c.AntiquityEmbassy.TargetID != targetID {
		t.Fatalf("active embassy missing: %+v", c.AntiquityEmbassy)
	}
	if err := e.StartAntiquityEmbassy(pid, targetID); err == nil {
		t.Error("second embassy while active must fail")
	}
	c.AntiquityEmbassy.Success = 100
	for i := 0; i < 20 && c.AntiquityEmbassy != nil; i++ {
		e.Time++
		e.processAntiquityAge(c)
	}
	if c.AntiquityEmbassy != nil || c.AntiquityEmbassiesDone != 1 {
		t.Errorf("successful embassy wrong: active=%+v done=%d", c.AntiquityEmbassy, c.AntiquityEmbassiesDone)
	}
	if got := e.RelationBetween(pid, targetID); got < relBefore+10 {
		t.Errorf("successful embassy must improve relations: %d -> %d", relBefore, got)
	}
	// Провал.
	antiquityGrant(c)
	if err := e.StartAntiquityEmbassy(pid, targetID); err != nil {
		t.Fatalf("StartAntiquityEmbassy second: %v", err)
	}
	c.AntiquityEmbassy.Success = 0
	for i := 0; i < 20 && c.AntiquityEmbassy != nil; i++ {
		e.Time++
		e.processAntiquityAge(c)
	}
	if c.AntiquityEmbassiesFailed != 1 {
		t.Errorf("failed embassy count = %d, want 1", c.AntiquityEmbassiesFailed)
	}
}

func TestAntiquityContentCatalog(t *testing.T) {
	for _, id := range []string{"rhetoric", "philosophy", "civil_architecture", "aqueducts", "republican_law", "sea_trade", "triumphal_art", "geometry"} {
		if _, ok := LookupTech(id); !ok {
			t.Errorf("antiquity tech %q missing", id)
		}
	}
	for _, id := range []string{"law_citizenship", "law_popular_assembly", "law_bread_circuses", "law_imperial_cult"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("antiquity law %q missing", id)
			continue
		}
		if law.MinEra != "antiquity" {
			t.Errorf("law %q min era = %q, want antiquity", id, law.MinEra)
		}
	}
	for _, id := range []string{"goose_colosseum", "academy_goose"} {
		w, ok := LookupWonder(id)
		if !ok || w.MinEra != EraAntiquity {
			t.Errorf("antiquity wonder %q missing or wrong era: %+v", id, w)
		}
	}
	if len(WonderCatalog()) != 22 {
		t.Errorf("wonders = %d, want 22", len(WonderCatalog()))
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
	if len(Laws()) != 56 {
		t.Errorf("laws = %d, want 56", len(Laws()))
	}
}
