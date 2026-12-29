package simulation

import (
	"math"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// TestMentorBuildingTasksSurviveUpgrades (0.35): улучшенная Лесопилка II/III,
// Ферма II или Мастерская II — та же постройка, и задача наставника не должна
// снова становиться невыполненной после улучшения (найдено «освоившимся»
// игроком в плейтесте).
func TestMentorBuildingTasksSurviveUpgrades(t *testing.T) {
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	c := e.Countries[e.PlayerCountry]
	tile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	if tile == nil {
		t.Fatal("capital tile missing")
	}
	tile.Buildings = append(tile.Buildings, "logging_iii", "farm_ii", "toolsmith_ii")
	for _, id := range []string{"sawmill", "farm", "toolsmith"} {
		if !mentorTaskDone(e, c, id) {
			t.Errorf("mentor task %q must count upgraded buildings as done", id)
		}
	}
	for _, task := range e.MentorTasks(c) {
		if (task.ID == "sawmill" || task.ID == "farm" || task.ID == "toolsmith") && !task.Done {
			t.Errorf("mentor task %q shows undone with upgraded building", task.ID)
		}
	}
}

func goalByKey(e *Engine, countryID, key string) VictoryGoal {
	for _, g := range e.VictoryGoals(countryID) {
		if g.Key == key {
			return g
		}
	}
	return VictoryGoal{}
}

// newLiveTestEngine — движок «живой» партии (Soften, выбран игрок, слои эпох
// готовы), чтобы проверять новое поведение 0.35.
func newLiveTestEngine(t *testing.T) (*Engine, string) {
	t.Helper()
	e := newTestEngine(t)
	e.Soften = true
	pid := e.CountryIDs()[0]
	e.PlayerCountry = pid
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	e.EnsureAntiquityAges()
	e.EnsureMedievalAges()
	e.EnsureEarlyModernAges()
	e.EnsureIndustrialAges()
	return e, pid
}

// industrialTechIDs — реальные технологии Индустриальной эры: не вехи эпох и
// не ветвевые b_*_14/15 (те закрыты длинной цепочкой b_*_3…b_*_13).
func industrialTechIDs() []string {
	var ids []string
	for _, tech := range Technologies() {
		if tech.Era == "industrial" && tech.SetsEra == "" && !strings.HasPrefix(tech.ID, "b_") {
			ids = append(ids, tech.ID)
		}
	}
	return ids
}

// TestPlayerGoalCourseTargets (0.35): у выбранного курса своя цель, а без
// курса (старые сейвы/тесты без Soften) цели прежние.
func TestPlayerGoalCourseTargets(t *testing.T) {
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	pid := e.PlayerCountry

	if got := goalByKey(e, pid, VictoryLaugh).Target; got != LaughVictoryThreshold {
		t.Errorf("default laugh target = %.0f, want %.0f", got, LaughVictoryThreshold)
	}
	if got := goalByKey(e, pid, VictoryDiplomacy).Target; got != float64(DiplomaticVictoryPartners) {
		t.Errorf("default diplomacy target = %.0f, want %d", got, DiplomaticVictoryPartners)
	}
	if e.militaryShareFor(pid) != MilitaryVictoryShare {
		t.Errorf("default military share = %.2f, want %.2f", e.militaryShareFor(pid), MilitaryVictoryShare)
	}

	e.ChoosePlayerGoal(pid, VictoryLaugh)
	if got := goalByKey(e, pid, VictoryLaugh).Target; got != LaughCourseThreshold {
		t.Errorf("laugh course target = %.0f, want %.0f", got, LaughCourseThreshold)
	}
	e.ChoosePlayerGoal(pid, VictoryDiplomacy)
	if got := goalByKey(e, pid, VictoryDiplomacy).Target; got != float64(DiplomacyCoursePartners) {
		t.Errorf("diplomacy course target = %.0f, want %d", got, DiplomacyCoursePartners)
	}
	e.ChoosePlayerGoal(pid, VictoryMilitary)
	if e.militaryShareFor(pid) != MilitaryCourseShare {
		t.Errorf("military course share = %.2f, want %.2f", e.militaryShareFor(pid), MilitaryCourseShare)
	}
}

// TestEraGateAndStretchedVictories (0.35): «эпохи как в Civ V» — победить можно
// только в Индустриальной эре, а финальные цели растянуты на всю партию:
// смех 3000/3500, наука — технологии Индустриальной эры, дипломатия — союзы.
func TestEraGateAndStretchedVictories(t *testing.T) {
	// 1. Смех: до Индустриальной эры победы нет, даже если порог набран.
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	e.ChoosePlayerGoal(pid, VictoryLaugh)
	c.LaughPoints = LaughVictoryThreshold + 100
	c.Era = EraEarlyModern
	if w, k := e.Victory(); w != "" || k != "" {
		t.Fatalf("laugh victory before Industrial era = (%q, %q), want none", w, k)
	}
	for _, g := range e.VictoryGoals(pid) {
		if g.Done {
			t.Errorf("goal %q must be era-locked before Industrial era", g.Title)
		}
		if g.Note != "победа откроется в Индустриальной эре" {
			t.Errorf("goal %q note = %q, want era gate note", g.Title, g.Note)
		}
	}
	c.Era = EraIndustrial
	if w, k := e.Victory(); w != pid || k != VictoryLaugh {
		t.Fatalf("laugh course in Industrial era: victory = (%q, %q), want (%q, %q)", w, k, pid, VictoryLaugh)
	}

	// Свободному курсу порога курса (3000) мало — нужно 3500.
	e2, pid2 := newLiveTestEngine(t)
	c2 := e2.Countries[pid2]
	c2.Era = EraIndustrial
	c2.LaughPoints = LaughCourseThreshold
	if w, k := e2.Victory(); w != "" || k != "" {
		t.Errorf("free course won at course laugh threshold %.0f: (%q, %q)", LaughCourseThreshold, w, k)
	}
	c2.LaughPoints = LaughVictoryThreshold
	if w, k := e2.Victory(); w != pid2 || k != VictoryLaugh {
		t.Errorf("free course laugh victory = (%q, %q), want (%q, %q)", w, k, pid2, VictoryLaugh)
	}

	// 2. Наука: 60 абстрактных технологий больше не побеждают; нужны
	// технологии Индустриальной эры (курс 20, свободный 24, ИИ 30).
	es, ps := newLiveTestEngine(t)
	cs := es.Countries[ps]
	es.ChoosePlayerGoal(ps, VictoryScience)
	cs.Era = EraIndustrial
	for i := 0; i < ScienceVictoryTechs+5; i++ {
		cs.Techs = append(cs.Techs, "test_tech")
	}
	if w, k := es.Victory(); w != "" || k != "" {
		t.Fatalf("old 60 techs must not win science in live game: (%q, %q)", w, k)
	}
	ids := industrialTechIDs()
	if len(ids) < ScienceVictoryIndustrialTechs {
		t.Fatalf("not enough industrial techs in catalog: %d", len(ids))
	}
	for _, id := range ids[:ScienceCourseIndustrialTechs-1] {
		cs.Techs = append(cs.Techs, id)
	}
	if got := goalByKey(es, ps, VictoryScience).Target; got != float64(ScienceCourseIndustrialTechs) {
		t.Errorf("science course goal target = %.0f, want %d", got, ScienceCourseIndustrialTechs)
	}
	if w, _ := es.Victory(); w != "" {
		t.Fatalf("science course must not win at %d industrial techs", ScienceCourseIndustrialTechs-1)
	}
	cs.Techs = append(cs.Techs, ids[ScienceCourseIndustrialTechs-1])
	if w, k := es.Victory(); w != ps || k != VictoryScience {
		t.Errorf("science course victory at %d industrial techs = (%q, %q), want (%q, %q)", ScienceCourseIndustrialTechs, w, k, ps, VictoryScience)
	}
	// Свободный курс требует больше (9).
	es.ChoosePlayerGoal(ps, "")
	if w, _ := es.Victory(); w != "" {
		t.Fatalf("free course must need %d industrial techs, not %d", ScienceVictoryIndustrialTechs, ScienceCourseIndustrialTechs)
	}
	for _, id := range ids[ScienceCourseIndustrialTechs:ScienceVictoryIndustrialTechs] {
		cs.Techs = append(cs.Techs, id)
	}
	if w, k := es.Victory(); w != ps || k != VictoryScience {
		t.Errorf("free course science victory = (%q, %q), want (%q, %q)", w, k, ps, VictoryScience)
	}
	if got := es.ScienceTarget(es.CountryIDs()[1]); got != ScienceAIIndustrialTechs {
		t.Errorf("AI science target = %d, want %d", got, ScienceAIIndustrialTechs)
	}

	// 3. Дипломатия: торговые договоры без союзов не побеждают; нужны союзы.
	ed, pd := newLiveTestEngine(t)
	cd := ed.Countries[pd]
	ed.ChoosePlayerGoal(pd, VictoryDiplomacy)
	cd.Era = EraIndustrial
	idsD := ed.CountryIDs()
	for _, id := range idsD {
		if id != pd && len(cd.TradePartners) < DiplomacyCoursePartners+2 {
			cd.TradePartners = append(cd.TradePartners, id)
		}
	}
	if w, k := ed.Victory(); w != "" || k != "" {
		t.Fatalf("trade partners alone must not win diplomacy: (%q, %q)", w, k)
	}
	for _, id := range idsD {
		if id != pd && len(cd.Allies) < DiplomacyCoursePartners {
			cd.Allies = append(cd.Allies, id)
		}
	}
	if w, k := ed.Victory(); w != pd || k != VictoryDiplomacy {
		t.Fatalf("diplomacy course with %d allies: victory = (%q, %q), want (%q, %q)", DiplomacyCoursePartners, w, k, pd, VictoryDiplomacy)
	}
	ed.ChoosePlayerGoal(pd, "")
	if w, _ := ed.Victory(); w != "" {
		t.Fatalf("free course must need %d allies, not %d", DiplomaticVictoryPartners, DiplomacyCoursePartners)
	}

	// 4. Военная гегемония: доля курса 20%, вассальные земли засчитываются.
	em, pm := newLiveTestEngine(t)
	em.ChoosePlayerGoal(pm, VictoryMilitary)
	if got := em.militaryShareFor(pm); math.Abs(got-MilitaryCourseShare) > 1e-9 {
		t.Errorf("military course share = %.2f, want %.2f", got, MilitaryCourseShare)
	}
	cm := em.Countries[pm]
	cm.Era = EraIndustrial
	ownTiles := len(em.World.TilesByOwner(pm))
	vassal := em.Countries[em.CountryIDs()[1]]
	before := em.MilitaryTilesFor(pm)
	vassal.Overlord = pm
	after := em.MilitaryTilesFor(pm)
	if after-before != len(em.World.TilesByOwner(vassal.ID)) {
		t.Errorf("vassal tiles not counted: before=%d after=%d vassal=%d", before, after, len(em.World.TilesByOwner(vassal.ID)))
	}
	if before != ownTiles {
		t.Errorf("own tiles = %d, want %d", before, ownTiles)
	}
}

// TestMilitaryCourseBalance (0.35): перки военного курса — лимит армии +30%,
// наём и содержание дешевле, оккупация быстрее, полки помогают брать племена.
func TestMilitaryCourseBalance(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Treasury = 1000
	limitBefore := e.ArmyLimit(pid)
	offerBefore := e.ArmyRecruitOffer(pid)
	e.ChoosePlayerGoal(pid, VictoryMilitary)
	limitAfter := e.ArmyLimit(pid)
	if limitAfter <= limitBefore || math.Abs(float64(limitAfter)/float64(limitBefore)-MilitaryCourseArmyLimitMult) > 0.02 {
		t.Errorf("military course army limit = %d, base %d, want ×%.2f", limitAfter, limitBefore, MilitaryCourseArmyLimitMult)
	}
	offerAfter := e.ArmyRecruitOffer(pid)
	if offerBefore.Size <= 0 || offerAfter.Size <= 0 {
		t.Fatalf("recruit offer size = %d (base) / %d (military)", offerBefore.Size, offerAfter.Size)
	}
	// Цена за солдата со скидкой курса (размер полка зависит от лимита, поэтому
	// сравниваем удельную цену, округлённую вверх).
	wantBaseTreasury := math.Ceil(ArmyRecruitTreasury * float64(offerBefore.Size) / ArmySize)
	if math.Abs(offerBefore.Treasury-wantBaseTreasury) > 1e-9 {
		t.Errorf("base recruit treasury = %.0f, want %.0f", offerBefore.Treasury, wantBaseTreasury)
	}
	wantMilTreasury := math.Ceil(ArmyRecruitTreasury * float64(offerAfter.Size) / ArmySize * (1 - MilitaryCourseRecruitDiscount))
	if math.Abs(offerAfter.Treasury-wantMilTreasury) > 1e-9 {
		t.Errorf("military recruit treasury = %.0f, want %.0f (discount %.0f%%)", offerAfter.Treasury, wantMilTreasury, MilitaryCourseRecruitDiscount*100)
	}
	wantMilTools := math.Ceil(ArmyRecruitTools * float64(offerAfter.Size) / ArmySize * (1 - MilitaryCourseRecruitDiscount))
	if math.Abs(offerAfter.Tools-wantMilTools) > 1e-9 {
		t.Errorf("military recruit tools = %.0f, want %.0f", offerAfter.Tools, wantMilTools)
	}
	// Содержание полка дешевле на 25%.
	e.addArmy(pid, "Тестовый полк", c.CapitalQ, c.CapitalR, ArmySize, 100)
	upkeepMil := e.ArmyUpkeepCost(c)
	e.ChoosePlayerGoal(pid, "")
	upkeepBase := e.ArmyUpkeepCost(c)
	if upkeepMil <= 0 || math.Abs(upkeepMil/upkeepBase-(1-MilitaryCourseUpkeepDiscount)) > 0.01 {
		t.Errorf("military upkeep = %.3f, base %.3f, want ×%.2f", upkeepMil, upkeepBase, 1-MilitaryCourseUpkeepDiscount)
	}
	// Оккупация гекса быстрее на 1 день.
	tile := ownedTile(e, pid)
	baseOcc := e.occupationDays(pid, tile)
	e.ChoosePlayerGoal(pid, VictoryMilitary)
	milOcc := e.occupationDays(pid, tile)
	if baseOcc > 1 && milOcc != baseOcc-MilitaryCourseOccupationSave {
		t.Errorf("occupation days with military course = %d, base %d, want -%d", milOcc, baseOcc, MilitaryCourseOccupationSave)
	}
	// Полк рядом с племенем усиливает удар.
	tribes := e.adjacentTribeTiles(pid)
	if len(tribes) == 0 {
		t.Skip("no adjacent tribe tiles to test army support")
	}
	tt := tribes[0]
	before := e.TribeAttackStrength(pid, tt.Q, tt.R)
	e.addArmy(pid, "Полк у племени", tt.Q, tt.R, 400, 100)
	after := e.TribeAttackStrength(pid, tt.Q, tt.R)
	if math.Abs(after-before-400*TribeArmySupport) > 1e-6 {
		t.Errorf("tribe attack strength with nearby army = %.1f, before %.1f, want +%.1f", after, before, 400*TribeArmySupport)
	}
}

// TestEraPacingAndRewardsLive (0.35): в живой партии очки стадий идут на 20%
// медленнее (эпохи растянуты), а награда за стадию растёт с эпохой; без
// Soften — прежнее поведение.
func TestEraPacingAndRewardsLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	neutralModifiers(c)
	c.Techs = nil
	c.Mutations = nil
	c.Ideas = nil
	c.Era = EraBronze
	e.EnsureBronzeAge(c) // создаёт писца и готовит слой, стадия ещё 0
	c.BronzeStage = 0
	c.BronzePoints = 30
	if got := e.BronzeProgress(c); got != 24 {
		t.Fatalf("live bronze progress = %d, want 24 (30 × 0.8)", got)
	}
	e.processBronzeAge(c)
	if c.BronzeStage != 0 {
		t.Fatalf("stage rose at 24/25 points: %d", c.BronzeStage)
	}
	modsBefore := e.CountryModifiers(c)
	c.BronzePoints = 40 // 32 ≥ 25
	laughBefore, treasuryBefore := c.LaughPoints, c.Treasury
	e.processBronzeAge(c)
	if c.BronzeStage != 1 {
		t.Fatalf("stage = %d, want 1", c.BronzeStage)
	}
	if got, want := c.LaughPoints-laughBefore, eraStageLaugh(EraBronze, 1); got != want {
		t.Errorf("stage laugh reward = %.0f, want %.0f", got, want)
	}
	if got, want := c.Treasury-treasuryBefore, eraStageTreasury(EraBronze, 1); got != want {
		t.Errorf("stage treasury reward = %.0f, want %.0f", got, want)
	}
	// Награда растёт от эпохи к эпохе.
	if eraStageLaugh(EraEarlyModern, 1) <= eraStageLaugh(EraBronze, 1) {
		t.Errorf("stage laugh reward must grow with era")
	}
	if eraStageTreasury(EraEarlyModern, 1) <= eraStageTreasury(EraBronze, 1) {
		t.Errorf("stage treasury reward must grow with era")
	}
	// Постоянный бонус за пройденную стадию: +1.5% науки и торговли, +0.8% армии
	// (плюс прежний бонус стадии Бронзы +1% к науке).
	modsAfter := e.CountryModifiers(c)
	if got := modsAfter.ResearchMult - modsBefore.ResearchMult; math.Abs(got-0.025) > 1e-9 {
		t.Errorf("stage research bonus = %v, want 0.025", got)
	}
	if got := modsAfter.TradeMult - modsBefore.TradeMult; math.Abs(got-0.015) > 1e-9 {
		t.Errorf("stage trade bonus = %v, want 0.015", got)
	}
	if got := modsAfter.ArmyMult - modsBefore.ArmyMult; math.Abs(got-0.008) > 1e-9 {
		t.Errorf("stage army bonus = %v, want 0.008", got)
	}

	// Без Soften — старый темп и старые очки.
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	lc.Era = EraBronze
	lc.BronzeReady = true
	lc.BronzePoints = 30
	if got := legacy.BronzeProgress(lc); got != 30 {
		t.Errorf("legacy bronze progress = %d, want 30", got)
	}
}

// TestLawsBoostLive (0.35): в живой партии эффекты законов усилены, военные
// законы на военном курсе — ещё сильнее; без Soften — прежние значения.
func TestLawsBoostLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	neutralModifiers(c)
	c.Techs = nil
	c.Mutations = nil
	c.Ideas = nil
	c.Laws = []string{"law_free_trade"}
	if got := e.CountryModifiers(c).TradeMult; math.Abs(got-0.12*LawLiveTradeMult) > 1e-9 {
		t.Errorf("live free trade trade mult = %v, want %v", got, 0.12*LawLiveTradeMult)
	}
	e.ChoosePlayerGoal(pid, VictoryMilitary)
	c.Laws = []string{"law_conscription"}
	want := 0.20 * LawLiveArmyMult * LawCourseArmyExtra
	if got := e.CountryModifiers(c).ArmyMult; math.Abs(got-want) > 1e-9 {
		t.Errorf("live conscription army mult (military course) = %v, want %v", got, want)
	}
	if eff := e.LawEffectsFor(c, mustLaw(t, "law_conscription")); eff == "" {
		t.Error("law effects text must not be empty")
	}
	// Дни реформы сокращены (в данных laws.json).
	if law, _ := LookupLaw("law_free_trade"); law.Days > 12 {
		t.Errorf("law_free_trade days = %d, want ≤ 12", law.Days)
	}
	// Без Soften — прежние значения laws.json.
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	neutralModifiers(lc)
	lc.Techs = nil
	lc.Ideas = nil
	lc.Mutations = nil
	lc.Laws = []string{"law_free_trade"}
	if got := legacy.CountryModifiers(lc).TradeMult; math.Abs(got-0.12) > 1e-9 {
		t.Errorf("legacy free trade trade mult = %v, want 0.12", got)
	}
}

// TestAdvisorUnlocksLateEraTechs (0.35): если технологии текущей эпохи
// кончились (в Индустриальной эре обычные 9 изучены, а ветви b_*_14/15 ещё
// закрыты цепочкой b_*_12 → b_*_13), советник берёт технологии ближайшей
// поздней эпохи, а не дешёвые объедки древности — иначе науки Индустриальной
// эры (20 технологий для курса) было не набрать.
func TestAdvisorUnlocksLateEraTechs(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Era = EraIndustrial
	// Оставляем доступными «остатки»: дешёвую бронзовую ветвь (b_*_5) и
	// ветви Раннего Нового времени b_*_12 (они и открывают индустриальные
	// b_*_14 через b_*_13), но сами b_*_12 и b_*_13 ещё не изучены.
	var deferred []string
	for _, tech := range Technologies() {
		if tech.Era == "industrial" || tech.ID == "b_forestry_5" || tech.ID == "steam_engine" {
			continue
		}
		if strings.HasPrefix(tech.ID, "b_") && (strings.HasSuffix(tech.ID, "_12") || strings.HasSuffix(tech.ID, "_13")) {
			deferred = append(deferred, tech.ID)
			continue
		}
		c.Techs = append(c.Techs, tech.ID)
	}
	rec, ok := e.PickAutoResearch(c)
	if !ok {
		t.Fatal("advisor returned no recommendation")
	}
	if rec.Era != "early_modern" {
		t.Fatalf("advisor picked %q (%s, cost %.0f), want an early modern tech instead of stale bronze leftovers", rec.ID, rec.Era, rec.Cost)
	}
	// Как только цепочка b_*_12 → b_*_13 пройдена, наверх выходят технологии
	// Индустриальной эры (b_*_14).
	c.Techs = append(c.Techs, deferred...)
	rec, ok = e.PickAutoResearch(c)
	if !ok {
		t.Fatal("advisor returned no recommendation after chain unlocked")
	}
	if rec.Era != "industrial" || rec.SetsEra != "" {
		t.Fatalf("advisor picked %q (%s), want an industrial tech once the branch is unlocked", rec.ID, rec.Era)
	}
}

func mustLaw(t *testing.T, id string) gamedata.Law {
	t.Helper()
	l, ok := LookupLaw(id)
	if !ok {
		t.Fatalf("law %q not found", id)
	}
	return l
}

// TestIndustrialEraGateLive (0.35): «Доменные лёгкие» в живой партии
// открываются гарантированно при Бронзовой обработке и Угольной копье (даже
// улучшенной), а «Паровой двигатель» становится доступен и рекомендуется
// советником на стадии «Просвещённый век».
func TestIndustrialEraGateLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Techs = []string{"fire", "stone_tools", "pottery", "bronze_working", "wheel", "writing",
		"ancient_civilization", "bloomery", "feudal_order", "printing_press"}
	tile := ownedTile(e, pid)
	tile.Buildings = append(tile.Buildings, "coal_mine_ii")
	c.Era = EraEarlyModern
	e.EnsureEarlyModernAge(c)
	e.processMutations(c)
	if !e.HasMutation(pid, "iron_lungs") {
		t.Fatal("iron_lungs must be granted in live game with bronze_working + upgraded coal mine")
	}
	c.EarlyModernStage = 2
	for _, tc := range e.AvailableTechs(pid) {
		if tc.ID == "steam_engine" {
			t.Fatal("steam_engine must stay blocked before Early Modern stage 3")
		}
	}
	c.EarlyModernStage = 3
	avail := false
	for _, tc := range e.AvailableTechs(pid) {
		if tc.ID == "steam_engine" {
			avail = true
		}
	}
	if !avail {
		t.Fatal("steam_engine must be available at Early Modern stage 3 with iron_lungs")
	}
	rec, ok := e.PickAutoResearch(c)
	if !ok || rec.ID != "steam_engine" {
		t.Fatalf("advisor must recommend steam_engine (era tech), got %q", rec.ID)
	}
}
