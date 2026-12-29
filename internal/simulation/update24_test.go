package simulation

import (
	"strings"
	"testing"
)

func newMedievalEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	e.EnsureAntiquityAges()
	e.EnsureMedievalAges()
	c := e.Countries[e.PlayerCountry]
	c.Era = EraMedieval
	e.EnsureMedievalAge(c)
	return e, e.PlayerCountry, c
}

func TestMedievalInitPathStageAndGate(t *testing.T) {
	e, pid, c := newMedievalEngine(t)
	if !c.MedievalReady || c.Era != EraMedieval || c.MedievalStage != 0 {
		t.Fatalf("medieval layer not initialized: ready=%v era=%v stage=%d", c.MedievalReady, c.Era, c.MedievalStage)
	}
	if c.MedievalPath != "" {
		t.Errorf("player must choose path themselves, got %q", c.MedievalPath)
	}
	// ИИ в Средневековье получает путь короны автоматически.
	var aiID string
	for _, id := range e.CountryIDs() {
		if id != pid {
			aiID = id
			break
		}
	}
	ai := e.Countries[aiID]
	ai.Era = EraMedieval
	e.EnsureMedievalAge(ai)
	if ai.MedievalPath == "" {
		t.Error("AI country in Medieval must get a crown path automatically")
	}
	if len(MedievalPaths()) != 4 || len(MedievalKeeps()) != 8 {
		t.Errorf("medieval catalog sizes wrong: paths=%d keeps=%d", len(MedievalPaths()), len(MedievalKeeps()))
	}

	// Первый выбор пути бесплатный, смена — 80 казны и 10 смеха.
	c.Treasury, c.LaughPoints = 500, 100
	if err := e.ChooseMedievalPath(pid, "guilds"); err != nil {
		t.Fatalf("ChooseMedievalPath first: %v", err)
	}
	if c.MedievalPath != "guilds" || MedievalPathTitle(c.MedievalPath) != "Гильдейский союз" {
		t.Errorf("path not applied: %q", c.MedievalPath)
	}
	if err := e.ChooseMedievalPath(pid, "guilds"); err == nil {
		t.Error("same path must fail")
	}
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseMedievalPath(pid, "knights"); err != nil {
		t.Fatalf("ChooseMedievalPath change: %v", err)
	}
	if c.Treasury != treasuryBefore-MedievalPathChangeCost {
		t.Errorf("path change treasury = %v, want %v", c.Treasury, treasuryBefore-MedievalPathChangeCost)
	}
	if c.LaughPoints < laughBefore-MedievalPathChangeLaugh {
		t.Errorf("path change must spend laugh")
	}
	if mods := e.CountryModifiers(c); mods.ArmyMult < 0.06 {
		t.Errorf("knights path must add ArmyMult, got %+v", mods)
	}

	// Раннее Новое время закрыто до стадии «Позднее Средневековье».
	c.Techs = append(c.Techs, "feudal_order", "writing")
	printing := mustTech(t, "printing_press")
	if reason := e.MedievalResearchBlocked(c, printing); reason == "" {
		t.Fatal("early modern must be blocked before medieval stage 3")
	}
	if err := e.SetResearch(pid, "printing_press"); err == nil {
		t.Fatal("SetResearch printing_press must fail before stage 3")
	}
	for _, tech := range e.AvailableTechs(pid) {
		if tech.ID == "printing_press" {
			t.Error("printing_press must not be available before stage 3")
		}
	}

	c.MedievalPoints += 400
	e.processMedievalAge(c)
	if c.MedievalStage != 1 {
		t.Fatalf("stage after one day = %d, want 1", c.MedievalStage)
	}
	for i := 0; i < 5 && c.MedievalStage < 3; i++ {
		e.Time++
		e.processMedievalAge(c)
	}
	if c.MedievalStage != 3 {
		t.Fatalf("stage after days = %d, want 3", c.MedievalStage)
	}
	if !c.PlagueActive || c.PlagueSeen {
		t.Errorf("reaching late medieval must start the plague: active=%v seen=%v", c.PlagueActive, c.PlagueSeen)
	}
	if reason := e.MedievalResearchBlocked(c, printing); reason != "" {
		t.Errorf("early modern must unlock at stage 3: %s", reason)
	}
	if err := e.SetResearch(pid, "printing_press"); err != nil {
		t.Fatalf("SetResearch printing_press at stage 3: %v", err)
	}
	// Вне слоя Средневековья гейт не мешает старым тестам.
	plain := newTestEngine(t)
	pc := plain.Countries[firstID(plain)]
	pc.Techs = []string{"feudal_order", "writing"}
	if plain.MedievalResearchBlocked(pc, printing) != "" {
		t.Error("legacy engine without MedievalReady must not be gated")
	}
}

func TestMedievalKeepsTournamentAndFairs(t *testing.T) {
	e, pid, c := newMedievalEngine(t)
	antiquityGrant(c)

	// «Готическая архитектура» снижает цену твердынь на 15%.
	def, _ := LookupMedievalKeep("goose_castle")
	baseCost, _ := MedievalKeepCost(c, def)
	c.Techs = append(c.Techs, "gothic_architecture")
	discountCost, _ := MedievalKeepCost(c, def)
	if discountCost >= baseCost || discountCost != 90*0.85 {
		t.Errorf("gothic architecture discount wrong: %v -> %v", baseCost, discountCost)
	}

	// Восемь твердынь.
	for i, k := range MedievalKeeps() {
		if err := e.CanCommissionKeep(c, k.ID); err != nil {
			t.Fatalf("CanCommissionKeep %s: %v", k.ID, err)
		}
		if err := e.CommissionKeep(pid, k.ID); err != nil {
			t.Fatalf("CommissionKeep #%d %s: %v", i+1, k.ID, err)
		}
	}
	if len(c.MedievalKeeps) != 8 || c.MedievalPoints < 8*MedievalKeepPoints {
		t.Errorf("keeps not created: %d points=%d", len(c.MedievalKeeps), c.MedievalPoints)
	}
	if err := e.CommissionKeep(pid, "goose_castle"); err == nil {
		t.Error("duplicate keep must fail")
	}
	if mods := e.CountryModifiers(c); mods.ResearchMult < 0.08 || mods.TradeMult < 0.1 || mods.ArmyMult < 0.09 {
		t.Errorf("keeps must add modifiers, got %+v", mods)
	}

	// Турнир: нужен полк.
	if e.TotalArmyStrength(pid) < 100 {
		tile := e.World.TilesByOwner(pid)[0]
		e.addArmy(pid, "Тестовый турнирный полк", tile.Q, tile.R, 200, 70)
	}
	if err := e.HoldTournament(pid); err != nil {
		t.Fatalf("HoldTournament: %v", err)
	}
	if c.MedievalTournamentCooldown <= 0 || c.MedievalTournaments != 1 {
		t.Errorf("tournament state wrong: cooldown=%d tournaments=%d", c.MedievalTournamentCooldown, c.MedievalTournaments)
	}
	if err := e.HoldTournament(pid); err == nil {
		t.Error("tournament during cooldown must fail")
	}

	// Великие ярмарки: успех и провал (на свежем движке, без твердынь).
	for _, wantSuccess := range []bool{true, false} {
		fe, fpid, fc := newMedievalEngine(t)
		antiquityGrant(fc)
		if err := fe.ChooseMedievalPath(fpid, "guilds"); err != nil {
			t.Fatalf("ChooseMedievalPath guilds: %v", err)
		}
		var targetID string
		for _, id := range fe.CountryIDs() {
			if id != fpid {
				targetID = id
				break
			}
		}
		target := fe.Countries[targetID]
		fe.ChangeRelations(fpid, targetID, 60)
		if err := fe.CanStartMedievalFair(fc, target); err != nil {
			t.Fatalf("CanStartMedievalFair: %v", err)
		}
		got := MedievalFairSuccess(fe, fc, target)
		if got < 15 || got > 95 {
			t.Errorf("fair success out of range: %d", got)
		}
		relBefore := fe.RelationBetween(fpid, targetID)
		treasuryBefore := fc.Treasury
		if err := fe.StartMedievalFair(fpid, targetID); err != nil {
			t.Fatalf("StartMedievalFair: %v", err)
		}
		if fc.MedievalFair == nil || fc.MedievalFair.TargetID != targetID {
			t.Fatalf("active fair missing: %+v", fc.MedievalFair)
		}
		if err := fe.StartMedievalFair(fpid, targetID); err == nil {
			t.Error("second fair while active must fail")
		}
		if wantSuccess {
			fc.MedievalFair.Success = 100
		} else {
			fc.MedievalFair.Success = 0
		}
		for i := 0; i < 20 && fc.MedievalFair != nil; i++ {
			fe.Time++
			fe.processMedievalAge(fc)
		}
		if fc.MedievalFair != nil {
			t.Fatalf("fair did not resolve: %+v", fc.MedievalFair)
		}
		if wantSuccess {
			if fc.MedievalFairsDone != 1 || fc.MedievalFairsFailed != 0 {
				t.Errorf("successful fair counts wrong: %d/%d", fc.MedievalFairsDone, fc.MedievalFairsFailed)
			}
			if gotRel := fe.RelationBetween(fpid, targetID); gotRel < relBefore+10 {
				t.Errorf("successful fair must improve relations: %d -> %d", relBefore, gotRel)
			}
			if fc.Treasury != treasuryBefore-MedievalFairCost+50 {
				t.Errorf("successful fair treasury = %v, want %v", fc.Treasury, treasuryBefore-MedievalFairCost+50)
			}
		} else {
			if fc.MedievalFairsFailed != 1 || fc.MedievalFairsDone != 0 {
				t.Errorf("failed fair counts wrong: %d/%d", fc.MedievalFairsDone, fc.MedievalFairsFailed)
			}
		}
	}
}

func TestMedievalPlagueQuarantineAndMitigation(t *testing.T) {
	e, pid, c := newMedievalEngine(t)
	antiquityGrant(c)
	c.Population = 50000
	c.PlagueDays = 0
	if err := e.ChooseMedievalPath(pid, "knights"); err != nil {
		t.Fatalf("ChooseMedievalPath: %v", err)
	}
	// Быстро доводим до «Позднего Средневековья»: чума начинается сама.
	c.MedievalPoints += 400
	started := false
	for i := 0; i < 6; i++ {
		e.Time++
		e.processMedievalAge(c)
		if c.PlagueActive {
			started = true
			break
		}
	}
	if !started || c.MedievalStage != 3 {
		t.Fatalf("plague must start at stage 3: stage=%d active=%v", c.MedievalStage, c.PlagueActive)
	}
	if !strings.Contains(e.Chronicle[len(e.Chronicle)-1].Text, "Чёрная смерть") {
		t.Errorf("plague start must be chronicled: %+v", e.Chronicle[len(e.Chronicle)-1])
	}
	if e.PlagueDeathRate(c) <= 0 {
		t.Error("plague death rate must be positive")
	}
	rateBase := e.PlagueDeathRate(c)

	// Карантин снижает смертность вдвое и тратит 25 казны.
	c.Treasury = 100
	if err := e.DeclareQuarantine(pid); err != nil {
		t.Fatalf("DeclareQuarantine: %v", err)
	}
	if c.Treasury != 75 || c.PlagueQuarantine != MedievalQuarantineDays || !c.PlagueQuarantined {
		t.Errorf("quarantine state wrong: treasury=%v days=%d used=%v", c.Treasury, c.PlagueQuarantine, c.PlagueQuarantined)
	}
	rateQuarantine := e.PlagueDeathRate(c)
	if rateQuarantine >= rateBase*0.6 {
		t.Errorf("quarantine must halve death rate: %v -> %v", rateBase, rateQuarantine)
	}
	if err := e.DeclareQuarantine(pid); err == nil {
		t.Error("second quarantine in same plague must fail")
	}
	// Лазарет тоже снижает смертность.
	c.PlagueQuarantine = 0
	rateNoLazaret := e.PlagueDeathRate(c)
	c.MedievalKeeps = append(c.MedievalKeeps, "plague_lazaret")
	rateLazaret := e.PlagueDeathRate(c)
	if rateLazaret >= rateNoLazaret {
		t.Errorf("lazaret must reduce death rate: %v -> %v", rateNoLazaret, rateLazaret)
	}

	// 45 дней чумы: население падает, эпидемия заканчивается, счётчики растут.
	popBefore := c.Population
	deaths := 0
	for i := 0; i < MedievalPlagueDays+2 && c.PlagueActive; i++ {
		e.Time++
		e.processMedievalAge(c)
		deaths++
	}
	if c.PlagueActive || !c.PlagueSeen || c.PlagueSurvived != 1 {
		t.Errorf("plague must end after %d days: active=%v seen=%v survived=%d", MedievalPlagueDays, c.PlagueActive, c.PlagueSeen, c.PlagueSurvived)
	}
	if c.Population >= popBefore {
		t.Errorf("plague must reduce population: %d -> %d", popBefore, c.Population)
	}
	if c.PlagueDeaths <= 0 || c.PlagueDeaths != popBefore-c.Population {
		t.Errorf("plague deaths counter wrong: %d (pop %d -> %d)", c.PlagueDeaths, popBefore, c.Population)
	}
	if deaths < MedievalPlagueDays {
		t.Errorf("plague lasted only %d ticks, want >= %d", deaths, MedievalPlagueDays)
	}

	// В следующую эпоху чума не возвращается и активная эпидемия снимается.
	c.Era = EraEarlyModern
	c.PlagueSeen = false
	c.PlagueActive = true
	e.processMedievalAge(c)
	if c.PlagueActive || !c.PlagueSeen {
		t.Errorf("post-medieval cleanup wrong: active=%v seen=%v", c.PlagueActive, c.PlagueSeen)
	}
	// Без эпидемии карантин недоступен.
	if err := e.CanDeclareQuarantine(c); err == nil {
		t.Error("quarantine without plague must fail")
	}
}

func TestMedievalContentCatalog(t *testing.T) {
	for _, id := range []string{"chivalric_code", "scholasticism", "gothic_architecture", "guild_charter", "three_field", "heavy_plough", "heraldry", "mendicant_orders"} {
		tech, ok := LookupTech(id)
		if !ok {
			t.Errorf("medieval tech %q missing", id)
			continue
		}
		if tech.Era != "medieval" || tech.SetsEra != "" {
			t.Errorf("tech %q era=%q sets_era=%q, want medieval non-era-setter", id, tech.Era, tech.SetsEra)
		}
	}
	printing := mustTech(t, "printing_press")
	if printing.SetsEra != "early_modern" {
		t.Errorf("printing_press sets_era = %q, want early_modern", printing.SetsEra)
	}
	for _, id := range []string{"law_feudal_levy", "law_guild_charter", "law_monastic_rule", "law_royal_court"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("medieval law %q missing", id)
			continue
		}
		if law.MinEra != "medieval" {
			t.Errorf("law %q min era = %q, want medieval", id, law.MinEra)
		}
	}
	for _, id := range []string{"goose_minster", "goose_citadel"} {
		w, ok := LookupWonder(id)
		if !ok || w.MinEra != EraMedieval {
			t.Errorf("medieval wonder %q missing or wrong era: %+v", id, w)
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
	wantAch := map[string]bool{
		"medieval_first": true, "medieval_path": true, "medieval_castellan": true, "medieval_citadel": true,
		"medieval_late": true, "medieval_tournament": true, "medieval_fair": true, "medieval_plague": true,
	}
	for _, a := range AchievementsCatalog() {
		delete(wantAch, a.ID)
	}
	if len(wantAch) > 0 {
		t.Errorf("medieval achievements missing: %v", wantAch)
	}
	// Проверяем условия нескольких достижений.
	c := &Country{MedievalReady: true, MedievalStage: 3, MedievalPath: "knights", MedievalTournaments: 1, MedievalFairsDone: 3, PlagueSurvived: 1}
	for _, a := range AchievementsCatalog() {
		switch a.ID {
		case "medieval_first", "medieval_path", "medieval_late", "medieval_tournament", "medieval_fair", "medieval_plague":
			if !a.Check(nil, c) {
				t.Errorf("achievement %q must unlock for a seasoned medieval country", a.ID)
			}
		case "medieval_castellan", "medieval_citadel":
			if a.Check(nil, c) {
				t.Errorf("achievement %q must not unlock without keeps", a.ID)
			}
		}
	}
}
