package simulation

import "testing"

// TestAIProfileByDifficulty (0.19): на спокойных и обычных нравах ИИ медлит
// и ошибается, на высокой — собран, умён и держит большую армию. Без Soften
// профиль нейтральный (старые точные тесты движка не меняются).
func TestAIProfileByDifficulty(t *testing.T) {
	e := NewEngine(42)
	e.PlayerCountry = e.CountryIDs()[0]
	e.Rules = DefaultWorldRules()
	def := e.aiProfile()
	if def.ActChance != 100 || def.ExpandEveryDays != 30 || def.TribeWarRatio != aiWarAdvantage ||
		def.ResearchFactor != 1 || def.TechMistakeChance != 0 || def.MilitaryTarget != 0.55 || def.ExpandSmart {
		t.Fatalf("legacy AI profile changed without Soften: %+v", def)
	}

	e.Soften = true
	profile := func(aggression string) aiProfile {
		e.Rules = WorldRules{Aggression: aggression, EventRate: 100, DilemmaRate: 100, ResearchRate: 100}
		return e.aiProfile()
	}
	calm := profile(AggressionPeaceful)
	normal := profile(AggressionNormal)
	hard := profile(AggressionAggressive)
	ruthless := profile(AggressionRuthless)

	// Спокойный ИИ тупее обычного, обычный — тупее сложного.
	if !(calm.ActChance < normal.ActChance && normal.ActChance < hard.ActChance) {
		t.Errorf("act chance must grow with difficulty: calm=%d normal=%d hard=%d", calm.ActChance, normal.ActChance, hard.ActChance)
	}
	if !(calm.FirstExpandDay > normal.FirstExpandDay && normal.FirstExpandDay > hard.FirstExpandDay) {
		t.Errorf("first expansion must be later on easier levels: calm=%d normal=%d hard=%d", calm.FirstExpandDay, normal.FirstExpandDay, hard.FirstExpandDay)
	}
	if !(calm.ExpandEveryDays > normal.ExpandEveryDays && normal.ExpandEveryDays > hard.ExpandEveryDays) {
		t.Errorf("expansion period must shrink with difficulty: calm=%d normal=%d hard=%d", calm.ExpandEveryDays, normal.ExpandEveryDays, hard.ExpandEveryDays)
	}
	if !(calm.TribeWarRatio > normal.TribeWarRatio && normal.TribeWarRatio > hard.TribeWarRatio) {
		t.Errorf("tribe war ratio must shrink with difficulty: calm=%v normal=%v hard=%v", calm.TribeWarRatio, normal.TribeWarRatio, hard.TribeWarRatio)
	}
	if !(calm.ResearchFactor < normal.ResearchFactor && normal.ResearchFactor < hard.ResearchFactor) {
		t.Errorf("AI research factor must grow with difficulty: calm=%v normal=%v hard=%v", calm.ResearchFactor, normal.ResearchFactor, hard.ResearchFactor)
	}
	if !(calm.TechMistakeChance > normal.TechMistakeChance && normal.TechMistakeChance > hard.TechMistakeChance) {
		t.Errorf("AI mistakes must shrink with difficulty: calm=%d normal=%d hard=%d", calm.TechMistakeChance, normal.TechMistakeChance, hard.TechMistakeChance)
	}
	if !(calm.MilitaryTarget < normal.MilitaryTarget && normal.MilitaryTarget < hard.MilitaryTarget) {
		t.Errorf("AI army target must grow with difficulty: calm=%v normal=%v hard=%v", calm.MilitaryTarget, normal.MilitaryTarget, hard.MilitaryTarget)
	}
	if calm.ExpandSmart || normal.ExpandSmart || !hard.ExpandSmart || !ruthless.ExpandSmart {
		t.Errorf("only high difficulty AI must expand smart: calm=%v normal=%v hard=%v ruthless=%v",
			calm.ExpandSmart, normal.ExpandSmart, hard.ExpandSmart, ruthless.ExpandSmart)
	}
	if ruthless.ResearchFactor <= hard.ResearchFactor || ruthless.ExpandEveryDays > hard.ExpandEveryDays || ruthless.MilitaryTarget < hard.MilitaryTarget {
		t.Errorf("ruthless must be at least as sharp as hard: hard=%+v ruthless=%+v", hard, ruthless)
	}
	if hard.EraGateDiscount <= 0 || ruthless.EraGateDiscount < hard.EraGateDiscount {
		t.Errorf("high difficulty must take era techs earlier: hard=%d ruthless=%d", hard.EraGateDiscount, ruthless.EraGateDiscount)
	}
}

// TestAITribesSchedule: старые тесты без Soften получают прежний ритм раз в
// 30 дней, живая партия — период по сложности (спокойный реже, сложный чаще).
func TestAITribesSchedule(t *testing.T) {
	dueDays := func(soften bool, aggression string) []int {
		e := NewEngine(42)
		c := e.Countries[e.CountryIDs()[1]]
		e.Soften = soften
		e.Rules = WorldRules{Aggression: aggression, EventRate: 100, DilemmaRate: 100, ResearchRate: 100}
		var days []int
		for day := AIInterval; day <= 240; day += AIInterval {
			e.Time = day
			if e.aiTribesDue(c) {
				days = append(days, day)
			}
		}
		return days
	}
	legacy := dueDays(false, AggressionNormal)
	if len(legacy) < 3 || legacy[0] != 10 || legacy[1] != 40 || legacy[2] != 70 {
		t.Errorf("legacy tribes schedule changed: %v", legacy)
	}
	calm := dueDays(true, AggressionPeaceful)
	normal := dueDays(true, AggressionNormal)
	hard := dueDays(true, AggressionAggressive)
	ruthless := dueDays(true, AggressionRuthless)
	gap := func(days []int) int {
		if len(days) < 2 {
			return 0
		}
		return days[1] - days[0]
	}
	if !(gap(calm) == 60 && gap(normal) == 40 && gap(hard) == 20 && gap(ruthless) == 10) {
		t.Errorf("tribe schedule periods wrong: calm=%v normal=%v hard=%v ruthless=%v", calm, normal, hard, ruthless)
	}
	if len(calm) == 0 || calm[0] < 30 {
		t.Errorf("calm AI must not touch tribes before day 30: %v", calm)
	}
	if len(hard) == 0 || hard[0] > 20 {
		t.Errorf("hard AI must expand from the very first turns: %v", hard)
	}
	if !(len(calm) < len(normal) && len(normal) < len(hard) && len(hard) <= len(ruthless)) {
		t.Errorf("expansion cadence must grow with difficulty: calm=%v normal=%v hard=%v ruthless=%v", calm, normal, hard, ruthless)
	}
}

// TestAIDifficultyExpansionPace: за 120 дней пассивный игрок видит, что
// спокойный ИИ почти не расширяется, обычный — умеренно, а сложный
// захватывает заметно больше племён. Порядок одинаков для двух seed'ов.
func TestAIDifficultyExpansionPace(t *testing.T) {
	run := func(seed int64, preset string) (aiTiles, tribesLeft int) {
		rules, _ := PresetWorldRules(preset)
		e := NewEngine(seed)
		e.PlayerCountry = e.CountryIDs()[0]
		e.Rules = rules.Normalized()
		e.Soften = true
		e.PlayerAssist = true
		e.EnsureStoneAges() // живая партия: слой Каменного века включён
		for i := 0; i < 120; i++ {
			e.Tick()
		}
		for _, id := range e.CountryIDs() {
			if id == e.PlayerCountry {
				continue
			}
			aiTiles += len(e.World.TilesByOwner(id))
		}
		return aiTiles, len(e.World.Tribes())
	}
	for _, seed := range []int64{42, 777} {
		calmTiles, calmTribes := run(seed, "calm")
		normalTiles, normalTribes := run(seed, "normal")
		hardTiles, hardTribes := run(seed, "hard")
		t.Logf("seed %d: AI tiles calm=%d normal=%d hard=%d; tribes left calm=%d normal=%d hard=%d",
			seed, calmTiles, normalTiles, hardTiles, calmTribes, normalTribes, hardTribes)
		if !(calmTiles < normalTiles && normalTiles < hardTiles) {
			t.Errorf("seed %d: AI expansion must grow with difficulty: calm=%d normal=%d hard=%d", seed, calmTiles, normalTiles, hardTiles)
		}
		if !(calmTribes > normalTribes && normalTribes > hardTribes) {
			t.Errorf("seed %d: more tribes must survive on easier levels: calm=%d normal=%d hard=%d", seed, calmTribes, normalTribes, hardTribes)
		}
	}
}

// TestHardAIPicksEraTechFirst: умный ИИ высокой сложности не тратит время на
// дешёвые ветки, когда уже открыта веха смены эпохи.
func TestHardAIPicksEraTechFirst(t *testing.T) {
	e := NewEngine(42)
	ids := e.CountryIDs()
	c := e.Countries[ids[1]]
	e.Soften = true
	e.Rules = WorldRules{Aggression: AggressionAggressive, EventRate: 100, DilemmaRate: 100, ResearchRate: 100}
	e.EnsureStoneAges()
	c.StoneReady = true
	c.StoneStage = 3
	c.Techs = []string{"fire", "stone_tools"}
	if !e.aiPickSmartTech(c, 0) {
		t.Fatal("smart AI did not pick any tech")
	}
	if c.Research != "bronze_working" {
		t.Errorf("smart AI picked %q, want bronze_working (era tech first)", c.Research)
	}

	// «Ошибочный» выбор на спокойных нравах тоже детерминирован и валиден.
	e2 := NewEngine(43)
	c2 := e2.Countries[e2.CountryIDs()[1]]
	e2.Soften = true
	e2.Rules = WorldRules{Aggression: AggressionPeaceful, EventRate: 100, DilemmaRate: 100, ResearchRate: 100}
	if !e2.aiPickRandomTech(c2) {
		t.Fatal("random tech pick failed")
	}
	if _, ok := LookupTech(c2.Research); !ok {
		t.Errorf("random pick chose unknown tech %q", c2.Research)
	}
}

// TestAIDifficultyDeterminism: профиль сложности не ломает детерминизм.
func TestAIDifficultyDeterminism(t *testing.T) {
	run := func() (aiTiles, aiTechs, tribes int) {
		rules, _ := PresetWorldRules("hard")
		e := NewEngine(99)
		e.PlayerCountry = e.CountryIDs()[0]
		e.Rules = rules.Normalized()
		e.Soften = true
		e.PlayerAssist = true
		e.EnsureStoneAges()
		for i := 0; i < 90; i++ {
			e.Tick()
		}
		for _, id := range e.CountryIDs() {
			if id == e.PlayerCountry {
				continue
			}
			aiTiles += len(e.World.TilesByOwner(id))
			aiTechs += len(e.Countries[id].Techs)
		}
		return aiTiles, aiTechs, len(e.World.Tribes())
	}
	a1, a2, a3 := run()
	b1, b2, b3 := run()
	if a1 != b1 || a2 != b2 || a3 != b3 {
		t.Errorf("AI difficulty must be deterministic: %d/%d/%d vs %d/%d/%d", a1, a2, a3, b1, b2, b3)
	}
}
