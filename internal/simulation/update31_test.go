package simulation

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

// «Век тревог» (0.31): экономический цикл, тревожность, санитария,
// трудовые споры, движения и пакты, законы, чудеса и достижения.

func newAnxietyEngine(t *testing.T) (*Engine, string, *Country) {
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
	c := e.Countries[e.PlayerCountry]
	c.Era = EraIndustrial
	e.EnsureIndustrialAge(c)
	return e, e.PlayerCountry, c
}

func setAllLoyaltyAnxiety(c *Country, v float64) {
	if c == nil {
		return
	}
	for _, st := range c.Estates {
		st.Loyalty = v
	}
}

func TestAnxietyInitCatalogAndDeterminism(t *testing.T) {
	e, _, c := newAnxietyEngine(t)
	if e.Anxiety == nil || !e.Anxiety.Enabled {
		t.Fatal("EnsureAnxiety must enable the layer")
	}
	if e.Anxiety.CyclePhase != "recovery" || e.Anxiety.Confidence != 52 || e.Anxiety.CycleDaysLeft != 24 {
		t.Errorf("initial cycle wrong: %+v", e.Anxiety)
	}
	for _, id := range e.CountryIDs() {
		cc := e.Countries[id]
		if !cc.AnxietyReady {
			t.Fatalf("country %s missing anxiety layer", id)
		}
		if cc.SocialAnxiety < 18 || cc.SocialAnxiety >= 28 {
			t.Errorf("initial anxiety of %s = %v, want 18..27", id, cc.SocialAnxiety)
		}
		if cc.Sanitation < 58 || cc.Sanitation >= 76 {
			t.Errorf("initial sanitation of %s = %v, want 58..75", id, cc.Sanitation)
		}
		if cc.AnxietyCooldowns == nil {
			t.Errorf("country %s cooldowns map nil", id)
		}
	}
	// Идемпотентность: повторный EnsureAnxiety не сбрасывает состояние.
	c.SocialAnxiety = 55
	c.Sanitation = 44
	c.MovementPact = "workers"
	e.Anxiety.Confidence = 77
	e.EnsureAnxiety()
	if c.SocialAnxiety != 55 || c.Sanitation != 44 || c.MovementPact != "workers" || e.Anxiety.Confidence != 77 {
		t.Errorf("EnsureAnxiety must be idempotent: anxiety=%v sanitation=%v pact=%q conf=%v", c.SocialAnxiety, c.Sanitation, c.MovementPact, e.Anxiety.Confidence)
	}

	if len(economyPhaseDefs) != 4 || len(Movements()) != 4 || len(MovementPacts()) != 4 || len(laborDemandDefs) != 3 {
		t.Errorf("catalog sizes wrong: phases=%d movements=%d pacts=%d demands=%d", len(economyPhaseDefs), len(Movements()), len(MovementPacts()), len(laborDemandDefs))
	}
	for _, phase := range []string{"boom", "recovery", "recession", "panic"} {
		def, ok := LookupEconomyPhase(phase)
		if !ok || def.Title == "" || def.Description == "" || def.Effects == "" {
			t.Errorf("economy phase %q incomplete: %+v", phase, def)
		}
	}
	for _, id := range []string{"workers", "industrialists", "reformers", "radicals"} {
		if m, ok := LookupMovement(id); !ok || m.Title == "" || m.Description == "" {
			t.Errorf("movement %q missing", id)
		}
		p, ok := LookupMovementPact(id)
		if !ok || p.Title == "" || p.Effects == "" {
			t.Errorf("movement pact %q missing", id)
		}
	}
	if _, ok := LookupMovement("nope"); ok {
		t.Error("unknown movement must not be found")
	}
	if _, ok := LookupEconomyPhase("nope"); ok {
		t.Error("unknown phase must not be found")
	}

	// Законы, чудеса и достижения 0.31 на месте.
	for _, id := range []string{"law_eight_hour_day", "law_union_rights", "law_stock_exchange_act", "law_city_sanitation"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("anxiety law %q missing", id)
			continue
		}
		if law.Group != "anxiety_laws" || law.MinEra != "industrial" {
			t.Errorf("anxiety law %q wrong group/era: %q %q", id, law.Group, law.MinEra)
		}
	}
	if len(Laws()) != 56 {
		t.Errorf("laws = %d, want 56", len(Laws()))
	}
	for _, id := range []string{"garden_city", "world_bourse"} {
		w, ok := LookupWonder(id)
		if !ok || w.MinEra != EraIndustrial {
			t.Errorf("anxiety wonder %q missing or wrong era: %+v", id, w)
		}
	}
	if len(WonderCatalog()) != 22 {
		t.Errorf("wonders = %d, want 22", len(WonderCatalog()))
	}
	wantAch := map[string]bool{
		"anxiety_first": true, "anxiety_concessions": true, "anxiety_calm": true, "anxiety_sanitation": true,
		"anxiety_pact": true, "anxiety_panic": true, "anxiety_boom": true, "anxiety_wonder": true,
	}
	for _, a := range AchievementsCatalog() {
		delete(wantAch, a.ID)
	}
	if len(wantAch) > 0 {
		t.Errorf("anxiety achievements missing: %v", wantAch)
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}

	// Детерминизм: одинаковые партии дают одинаковое состояние слоя.
	run := func() []byte {
		ee, p, cc := newAnxietyEngine(t)
		industrialGrant(cc)
		cc.Era = EraIndustrial
		cc.LaborMovement = 62
		cc.SocialAnxiety = 48
		cc.Sanitation = 44
		cc.MovementPact = "reformers"
		cc.MovementPactCooldown = 12
		for day := 1; day <= 35; day++ {
			ee.Tick()
			if cc.LaborDispute != nil && ee.Time == 5 {
				_ = ee.LaborDisputeAction(p, "negotiate")
			}
		}
		data, err := json.Marshal(struct {
			A *AnxietyState
			C *Country
		}{ee.Anxiety, cc})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return data
	}
	a, b := run(), run()
	if string(a) != string(b) {
		t.Errorf("anxiety layer must be deterministic:\n%s\n%s", a, b)
	}
}

func TestEconomyCyclePhasesAndModifiers(t *testing.T) {
	e, _, c := newAnxietyEngine(t)
	// База: recovery, тревожность 0, без пакта, санитария 60.
	e.Anxiety.CyclePhase = "recovery"
	c.SocialAnxiety = 0
	c.Sanitation = 60
	c.MovementPact = ""
	base := e.CountryModifiers(c)
	e.Anxiety.CyclePhase = "boom"
	boom := e.CountryModifiers(c)
	if math.Abs((boom.TradeMult-base.TradeMult)-0.03) > 1e-9 || math.Abs((boom.ResearchMult-base.ResearchMult)-0.01) > 1e-9 {
		t.Errorf("boom must add +3%% trade and +1%% research over recovery: %v %v", boom.TradeMult-base.TradeMult, boom.ResearchMult-base.ResearchMult)
	}
	e.Anxiety.CyclePhase = "recession"
	rec := e.CountryModifiers(c)
	if math.Abs((rec.TradeMult-base.TradeMult)+0.05) > 1e-9 || math.Abs((rec.ResearchMult-base.ResearchMult)+0.02) > 1e-9 {
		t.Errorf("recession must subtract 5%% trade and 2%% research vs recovery: %v %v", rec.TradeMult-base.TradeMult, rec.ResearchMult-base.ResearchMult)
	}
	e.Anxiety.CyclePhase = "panic"
	panicM := e.CountryModifiers(c)
	if math.Abs((panicM.TradeMult-base.TradeMult)+0.09) > 1e-9 || math.Abs((panicM.ResearchMult-base.ResearchMult)+0.05) > 1e-9 {
		t.Errorf("panic must subtract 9%% trade and 5%% research vs recovery: %v %v", panicM.TradeMult-base.TradeMult, panicM.ResearchMult-base.ResearchMult)
	}

	// Тревожность и санитария.
	e.Anxiety.CyclePhase = "recovery"
	c.SocialAnxiety = 50
	anx50 := e.CountryModifiers(c)
	if math.Abs((anx50.TradeMult-base.TradeMult)+0.02) > 1e-9 || math.Abs((anx50.ResearchMult-base.ResearchMult)+0.02) > 1e-9 {
		t.Errorf("anxiety 50 must give -2%% trade/research: %v %v", anx50.TradeMult-base.TradeMult, anx50.ResearchMult-base.ResearchMult)
	}
	c.SocialAnxiety = 75
	anx75 := e.CountryModifiers(c)
	if math.Abs((anx75.TradeMult-base.TradeMult)+0.04) > 1e-9 || math.Abs((anx75.ResearchMult-base.ResearchMult)+0.04) > 1e-9 {
		t.Errorf("anxiety 75 must give -4%% trade/research: %v %v", anx75.TradeMult-base.TradeMult, anx75.ResearchMult-base.ResearchMult)
	}
	c.SocialAnxiety = 0
	c.Sanitation = 80
	clean := e.CountryModifiers(c)
	if math.Abs((clean.TradeMult-base.TradeMult)-0.01) > 1e-9 || math.Abs((clean.ResearchMult-base.ResearchMult)-0.01) > 1e-9 {
		t.Errorf("clean city must give +1%% trade/research: %v %v", clean.TradeMult-base.TradeMult, clean.ResearchMult-base.ResearchMult)
	}

	// Пакты с движениями.
	c.Sanitation = 60
	for _, tc := range []struct {
		pact     string
		trade    float64
		research float64
		army     float64
		tools    float64
		cloth    float64
		steel    float64
	}{
		{"workers", 0, 0, 0, 0.03, 0.03, 0},
		{"industrialists", 0.05, 0, 0, 0, 0, 0.03},
		{"reformers", 0.02, 0.04, 0, 0, 0, 0},
		{"radicals", -0.02, -0.02, 0.04, 0, 0, 0},
	} {
		c.MovementPact = tc.pact
		mods := e.CountryModifiers(c)
		if math.Abs((mods.TradeMult-base.TradeMult)-tc.trade) > 1e-9 || math.Abs((mods.ResearchMult-base.ResearchMult)-tc.research) > 1e-9 ||
			math.Abs((mods.ArmyMult-base.ArmyMult)-tc.army) > 1e-9 || math.Abs((mods.Production["tools"]-base.Production["tools"])-tc.tools) > 1e-9 ||
			math.Abs((mods.Production["cloth"]-base.Production["cloth"])-tc.cloth) > 1e-9 || math.Abs((mods.Production["steel"]-base.Production["steel"])-tc.steel) > 1e-9 {
			t.Errorf("pact %q modifiers wrong: trade=%v research=%v army=%v tools=%v cloth=%v steel=%v", tc.pact, mods.TradeMult-base.TradeMult, mods.ResearchMult-base.ResearchMult, mods.ArmyMult-base.ArmyMult, mods.Production["tools"]-base.Production["tools"], mods.Production["cloth"]-base.Production["cloth"], mods.Production["steel"]-base.Production["steel"])
		}
	}
	c.MovementPact = ""

	// Переходы фаз.
	findRecoveryBoomDay, findBoomRecessionDay := 0, 0
	for day := 1; day <= 500 && (findRecoveryBoomDay == 0 || findBoomRecessionDay == 0); day++ {
		if next, _ := nextEconomyPhase("recovery", 60, day); next == "boom" && findRecoveryBoomDay == 0 {
			findRecoveryBoomDay = day
		}
		if next, _ := nextEconomyPhase("boom", 85, day); next == "recession" && findBoomRecessionDay == 0 {
			findBoomRecessionDay = day
		}
	}
	if findRecoveryBoomDay == 0 || findBoomRecessionDay == 0 {
		t.Fatalf("cannot find phase transition days: %d %d", findRecoveryBoomDay, findBoomRecessionDay)
	}
	if next, _ := nextEconomyPhase("recession", 20, 1); next != "panic" {
		t.Errorf("low-confidence recession must lead to panic, got %q", next)
	}
	if next, _ := nextEconomyPhase("panic", 20, 1); next == "" {
		t.Error("panic must have a next phase")
	}
	// Уверенность плавно движется к цели фазы.
	e.Anxiety.CyclePhase = "panic"
	e.Anxiety.Confidence = 60
	e.Anxiety.CycleDaysLeft = 20
	e.Time = 5
	e.processEconomyCycle()
	if math.Abs(e.Anxiety.Confidence-(60+(18-60)*0.04)) > 1e-6 {
		t.Errorf("confidence drift wrong: %v, want %v", e.Anxiety.Confidence, 60+(18-60)*0.04)
	}
	// Переход recovery → boom.
	e.Anxiety.CyclePhase = "recovery"
	e.Anxiety.Confidence = 60
	e.Anxiety.CycleDaysLeft = 1
	e.Anxiety.Booms = 0
	e.Time = findRecoveryBoomDay
	beforeNews := len(e.WorldNews)
	e.processEconomyCycle()
	if e.Anxiety.CyclePhase != "boom" || e.Anxiety.Booms != 1 || e.Anxiety.Cycles == 0 || e.Anxiety.LastCycleDay != findRecoveryBoomDay {
		t.Errorf("recovery→boom transition wrong: %+v", e.Anxiety)
	}
	if len(e.WorldNews) <= beforeNews {
		t.Error("cycle transition must add world news")
	}
	if c.BoomsSeen == 0 {
		t.Error("boom must increment BoomsSeen for countries")
	}
	// Переход recession → panic.
	e.Anxiety.CyclePhase = "recession"
	e.Anxiety.Confidence = 20
	e.Anxiety.CycleDaysLeft = 1
	e.Anxiety.Panics = 0
	e.Time = 1234
	beforeNews = len(e.WorldNews)
	e.processEconomyCycle()
	if e.Anxiety.CyclePhase != "panic" || e.Anxiety.Panics != 1 {
		t.Errorf("recession→panic transition wrong: %+v", e.Anxiety)
	}
	if c.PanicsSeen == 0 || !c.PanicSeen() {
		t.Error("panic must increment PanicsSeen for countries")
	}
	if !strings.Contains(e.WorldNews[len(e.WorldNews)-1].Text, "ПАНИКА") {
		t.Errorf("panic news missing: %+v", e.WorldNews[len(e.WorldNews)-1])
	}
}

func TestAnxietyDisputeLifecycle(t *testing.T) {
	e, pid, c := newAnxietyEngine(t)
	industrialGrant(c)
	c.Treasury = 1000
	c.LaughPoints = 100
	c.LaborStance = ""
	c.LaborMovement = 65
	c.SocialAnxiety = 30
	setAllLoyaltyAnxiety(c, 50)
	e.Time = 100
	e.processIndustrialAge(c)
	if c.LaborDispute == nil {
		t.Fatal("labor dispute must start when labor movement is high and anxiety layer is on")
	}
	d := c.LaborDispute
	if d.DaysLeft != LaborDisputeDays || d.Severity != 1 || d.ID == "" || d.Title == "" || d.Text == "" || d.StartedDay != 100 {
		t.Errorf("labor dispute fields wrong: %+v", d)
	}
	if c.LaborDisputesStarted != 1 {
		t.Errorf("LaborDisputesStarted = %d, want 1", c.LaborDisputesStarted)
	}
	if _, ok := LookupLaborDemand(d.Demand); !ok {
		t.Errorf("unknown demand %q", d.Demand)
	}
	// Второй тик не создаёт второй спор, пока активен первый.
	e.Time = 101
	e.processIndustrialAge(c)
	if c.LaborDisputesStarted != 1 {
		t.Errorf("active dispute must not be duplicated: started=%d", c.LaborDisputesStarted)
	}

	// Переговоры: половина цены, половина сдвига лояльности.
	workersBefore, capsBefore := estateLoyalty(e, c, "workers"), estateLoyalty(e, c, "capitalists")
	anxietyBefore, laborBefore, laughBefore := c.SocialAnxiety, c.LaborMovement, c.LaughPoints
	sev := c.LaborDispute.Severity
	needNeg := LaborDisputeNegotiateCost(c, sev)
	if err := e.LaborDisputeAction(pid, "negotiate"); err != nil {
		t.Fatalf("negotiate: %v", err)
	}
	if c.LaborDispute != nil {
		t.Error("negotiate must end the dispute")
	}
	if math.Abs(c.Treasury-(1000-needNeg)) > 1e-6 {
		t.Errorf("negotiate treasury = %v, want %v", c.Treasury, 1000-needNeg)
	}
	if estateLoyalty(e, c, "workers") <= workersBefore || estateLoyalty(e, c, "capitalists") >= capsBefore {
		t.Errorf("negotiate loyalty shifts wrong: workers %v->%v capitalists %v->%v", workersBefore, estateLoyalty(e, c, "workers"), capsBefore, estateLoyalty(e, c, "capitalists"))
	}
	if c.SocialAnxiety >= anxietyBefore || c.LaborMovement >= laborBefore {
		t.Errorf("negotiate must lower anxiety and labor movement: anxiety %v->%v labor %v->%v", anxietyBefore, c.SocialAnxiety, laborBefore, c.LaborMovement)
	}
	if c.LaborDisputesResolved != 1 || c.LaborConcessions != 1 || c.LaborStrikesTotal != 0 || c.LaborDisputeNextDay != e.Time+LaborDisputeCooldownDays {
		t.Errorf("dispute counters after negotiate wrong: resolved=%d concessions=%d strikes=%d next=%d", c.LaborDisputesResolved, c.LaborConcessions, c.LaborStrikesTotal, c.LaborDisputeNextDay)
	}
	if c.LaughPoints < laughBefore+3 {
		t.Errorf("negotiate must add laugh: %v -> %v", laughBefore, c.LaughPoints)
	}
	if err := e.LaborDisputeAction(pid, "negotiate"); err == nil {
		t.Error("action without active dispute must fail")
	}
	// До следующего дня спор не начинается.
	nextDay := c.LaborDisputeNextDay
	c.LaborMovement = 70
	e.Time = nextDay - 1
	e.processIndustrialAge(c)
	if c.LaborDispute != nil {
		t.Error("new dispute must wait for cooldown day")
	}

	// Уступка: полная цена, полный сдвиг.
	e.Time = nextDay
	c.LaborMovement = 70
	c.SocialAnxiety = 30
	e.processIndustrialAge(c)
	if c.LaborDispute == nil {
		t.Fatal("second dispute must start after cooldown")
	}
	c.Treasury = 1000
	workersBefore, capsBefore = estateLoyalty(e, c, "workers"), estateLoyalty(e, c, "capitalists")
	anxietyBefore, laborBefore = c.SocialAnxiety, c.LaborMovement
	sev = c.LaborDispute.Severity
	if sev != 1 {
		t.Fatalf("second dispute severity = %d, want 1", sev)
	}
	needConc := LaborDisputeConcedeCost(c, sev)
	if err := e.LaborDisputeAction(pid, "concede"); err != nil {
		t.Fatalf("concede: %v", err)
	}
	if c.LaborDispute != nil || math.Abs(c.Treasury-(1000-needConc)) > 1e-6 {
		t.Errorf("concede wrong: dispute=%+v treasury=%v", c.LaborDispute, c.Treasury)
	}
	if estateLoyalty(e, c, "workers") <= workersBefore || estateLoyalty(e, c, "capitalists") >= capsBefore {
		t.Errorf("concede loyalty shifts wrong: workers %v->%v caps %v->%v", workersBefore, estateLoyalty(e, c, "workers"), capsBefore, estateLoyalty(e, c, "capitalists"))
	}
	if c.SocialAnxiety >= anxietyBefore || c.LaborMovement >= laborBefore {
		t.Errorf("concede must lower anxiety/labor: %v->%v %v->%v", anxietyBefore, c.SocialAnxiety, laborBefore, c.LaborMovement)
	}
	if c.LaborDisputesResolved != 2 || c.LaborConcessions != 2 || c.LaborDisputeNextDay != e.Time+LaborDisputeCooldownDays {
		t.Errorf("counters after concede wrong: resolved=%d concessions=%d next=%d time=%d", c.LaborDisputesResolved, c.LaborConcessions, c.LaborDisputeNextDay, e.Time)
	}

	// Разгон: казна 20, рабочие и крестьяне недовольны, тревожность и смута растут.
	e.Time = c.LaborDisputeNextDay
	c.LaborMovement = 75
	c.SocialAnxiety = 30
	c.LaborStance = ""
	e.processIndustrialAge(c)
	if c.LaborDispute == nil {
		t.Fatal("third dispute must start")
	}
	c.Treasury = 1000
	workersBefore = estateLoyalty(e, c, "workers")
	anxietyBefore = c.SocialAnxiety
	turmoilBefore := c.Turmoil
	sev = c.LaborDispute.Severity
	if err := e.LaborDisputeAction(pid, "suppress"); err != nil {
		t.Fatalf("suppress: %v", err)
	}
	if math.Abs(c.Treasury-(1000-LaborDisputeSuppressCost)) > 1e-6 {
		t.Errorf("suppress treasury = %v, want %v", c.Treasury, 1000-LaborDisputeSuppressCost)
	}
	if estateLoyalty(e, c, "workers") >= workersBefore {
		t.Errorf("suppress must lower workers loyalty: %v -> %v", workersBefore, estateLoyalty(e, c, "workers"))
	}
	if c.SocialAnxiety <= anxietyBefore || c.Turmoil <= turmoilBefore {
		t.Errorf("suppress must raise anxiety/turmoil: anxiety %v->%v turmoil %v->%v", anxietyBefore, c.SocialAnxiety, turmoilBefore, c.Turmoil)
	}
	if c.LaborDisputesResolved != 3 || c.LaborConcessions != 2 || c.LaborStrikesTotal != 0 {
		t.Errorf("counters after suppress wrong: resolved=%d concessions=%d strikes=%d", c.LaborDisputesResolved, c.LaborConcessions, c.LaborStrikesTotal)
	}

	// Просрочка: забастовка бьёт по казне, рабочим и тревожности.
	c.LaborDispute = &LaborDispute{ID: "dispute-test", Demand: "wages", Title: "Прибавка к жалованью", Severity: 2, DaysLeft: 1, StartedDay: 200}
	c.Treasury = 1000
	c.LaborStance = ""
	c.LaborMovement = 70
	c.SocialAnxiety = 30
	workersBefore = estateLoyalty(e, c, "workers")
	laughBefore = c.LaughPoints
	anxietyBefore = c.SocialAnxiety
	e.Time = 201
	e.processAnxietyCountry(c)
	if c.LaborDispute != nil {
		t.Error("expired dispute must end with a strike")
	}
	if math.Abs(c.Treasury-900) > 1e-6 {
		t.Errorf("strike treasury = %v, want 900", c.Treasury)
	}
	if estateLoyalty(e, c, "workers") != workersBefore-6 {
		t.Errorf("strike workers = %v, want %v", estateLoyalty(e, c, "workers"), workersBefore-6)
	}
	if c.SocialAnxiety < anxietyBefore+8 {
		t.Errorf("strike must raise anxiety: %v -> %v", anxietyBefore, c.SocialAnxiety)
	}
	if c.LaborDisputesResolved != 4 || c.LaborStrikesTotal != 1 || c.LaborConcessions != 2 || c.LaborDisputeNextDay != 231 {
		t.Errorf("counters after strike wrong: resolved=%d strikes=%d concessions=%d next=%d", c.LaborDisputesResolved, c.LaborStrikesTotal, c.LaborConcessions, c.LaborDisputeNextDay)
	}
	if c.LaughPoints < laughBefore+5 {
		t.Errorf("strike laugh wrong: %v -> %v", laughBefore, c.LaughPoints)
	}

	// Нехватка казны не даёт решить спор.
	c.LaborDispute = &LaborDispute{ID: "d2", Demand: "wages", Title: "Прибавка к жалованью", Severity: 1, DaysLeft: 5}
	c.LaborDisputeNextDay = 0
	c.Treasury = 5
	for _, action := range []string{"negotiate", "concede", "suppress"} {
		if err := e.LaborDisputeAction(pid, action); err == nil {
			t.Errorf("%s without treasury must fail", action)
		}
		if err := e.CanLaborDisputeAction(c, action); err == nil {
			t.Errorf("Can %s without treasury must fail", action)
		}
	}

	// Партнёрство и рабочий контроль не допускают споров.
	for _, stance := range []string{"partnership", "soviets"} {
		c.LaborDispute = nil
		c.LaborDisputeNextDay = 0
		c.LaborMovement = 70
		c.LaborStance = stance
		c.Treasury = 1000
		e.Time = 500
		e.processIndustrialAge(c)
		if c.LaborDispute != nil {
			t.Errorf("stance %q must prevent labor disputes", stance)
		}
	}

	// Без слоя «Век тревог» остаётся прежняя мгновенная стачка (тесты 0.30).
	legacy, _, lc := newIndustrialEngine(t)
	if legacy.Anxiety != nil || lc.AnxietyReady {
		t.Fatal("legacy engine without EnsureAnxiety must not have the layer")
	}
	lc.LaborStance = ""
	lc.LaborMovement = 70
	lc.Treasury = 1000
	legacy.Time = 30
	legacy.processIndustrialAge(lc)
	if lc.LaborDispute != nil {
		t.Error("legacy behavior must not create labor disputes")
	}
	if math.Abs(lc.Treasury-950) > 1e-6 {
		t.Errorf("legacy immediate strike treasury = %v, want 950", lc.Treasury)
	}
}

func TestAnxietySanitationPactsAndActions(t *testing.T) {
	e, pid, c := newAnxietyEngine(t)
	industrialGrant(c)
	c.Treasury = 500
	c.LaughPoints = 100
	setAllLoyaltyAnxiety(c, 50)
	c.SocialAnxiety = 50

	// Кампания спокойствия.
	if err := e.AnxietyAction(pid, "campaign", ""); err != nil {
		t.Fatalf("campaign: %v", err)
	}
	if math.Abs(c.Treasury-(500-AnxietyCampaignCost)) > 1e-6 || math.Abs(c.SocialAnxiety-(50-AnxietyCampaignDrop)) > 1e-6 {
		t.Errorf("campaign effects wrong: treasury=%v anxiety=%v", c.Treasury, c.SocialAnxiety)
	}
	if c.AnxietyCooldowns["campaign"] != AnxietyCampaignCd {
		t.Errorf("campaign cooldown = %d, want %d", c.AnxietyCooldowns["campaign"], AnxietyCampaignCd)
	}
	for _, st := range c.Estates {
		if st.Loyalty != 51 {
			t.Errorf("estate %s loyalty after campaign = %v, want 51", st.ID, st.Loyalty)
		}
	}
	if err := e.AnxietyAction(pid, "campaign", ""); err == nil {
		t.Error("campaign during cooldown must fail")
	}
	c.AnxietyCooldowns = map[string]int{}
	c.SocialAnxiety = 10
	if err := e.CanAnxietyCampaign(c); err == nil {
		t.Error("campaign at low anxiety must fail")
	}

	// Биржевые действия.
	e.Anxiety.Confidence = 55
	c.Treasury = 500
	capsBefore := estateLoyalty(e, c, "capitalists")
	workersBefore := estateLoyalty(e, c, "workers")
	if err := e.AnxietyAction(pid, "calm_market", ""); err != nil {
		t.Fatalf("calm_market: %v", err)
	}
	if math.Abs(e.Anxiety.Confidence-65) > 1e-6 || math.Abs(c.Treasury-(500-AnxietyCalmCost)) > 1e-6 || estateLoyalty(e, c, "capitalists") != capsBefore+1 {
		t.Errorf("calm_market effects wrong: conf=%v treasury=%v caps=%v", e.Anxiety.Confidence, c.Treasury, estateLoyalty(e, c, "capitalists"))
	}
	if err := e.AnxietyAction(pid, "calm_market", ""); err == nil {
		t.Error("calm_market during cooldown must fail")
	}
	delete(c.AnxietyCooldowns, "calm_market")
	e.Anxiety.Confidence = 76
	c.Treasury = 500
	capsBefore = estateLoyalty(e, c, "capitalists")
	workersBefore = estateLoyalty(e, c, "workers")
	if err := e.AnxietyAction(pid, "bailout_banks", ""); err != nil {
		t.Fatalf("bailout_banks: %v", err)
	}
	if math.Abs(e.Anxiety.Confidence-98) > 1e-6 || math.Abs(c.Treasury-(500-AnxietyBailoutCost)) > 1e-6 {
		t.Errorf("bailout effects wrong: conf=%v treasury=%v", e.Anxiety.Confidence, c.Treasury)
	}
	if estateLoyalty(e, c, "capitalists") != capsBefore+3 || estateLoyalty(e, c, "workers") != workersBefore-1 {
		t.Errorf("bailout loyalty wrong: caps %v->%v workers %v->%v", capsBefore, estateLoyalty(e, c, "capitalists"), workersBefore, estateLoyalty(e, c, "workers"))
	}
	e.Anxiety.Confidence = 95
	if err := e.CanAnxietyCalmMarket(c); err == nil {
		t.Error("calm_market at 95 confidence must fail")
	}
	if err := e.CanAnxietyBailoutBanks(c); err == nil {
		t.Error("bailout at 95 confidence must fail")
	}

	// Городские работы и эпидемия.
	c.AnxietyCooldowns = map[string]int{}
	c.Sanitation = 50
	c.Treasury = 500
	addResource(c, "stone", 100)
	if err := e.AnxietyAction(pid, "works_small", ""); err != nil {
		t.Fatalf("works_small: %v", err)
	}
	if math.Abs(c.Sanitation-(50+AnxietyWorksSmallGain)) > 1e-6 || math.Abs(c.Treasury-(500-AnxietyWorksSmallCost)) > 1e-6 {
		t.Errorf("works_small effects wrong: sanitation=%v treasury=%v", c.Sanitation, c.Treasury)
	}
	if err := e.AnxietyAction(pid, "works_small", ""); err == nil {
		t.Error("works_small during cooldown must fail")
	}
	e.Anxiety.Confidence = 50
	stoneBefore := resourceQuantity(c, "stone")
	workersBefore, peasantsBefore := estateLoyalty(e, c, "workers"), estateLoyalty(e, c, "peasants")
	beforeTreasury := c.Treasury
	if err := e.AnxietyAction(pid, "works_big", ""); err != nil {
		t.Fatalf("works_big: %v", err)
	}
	if math.Abs(c.Sanitation-(56+AnxietyWorksBigGain)) > 1e-6 || math.Abs(c.Treasury-(beforeTreasury-AnxietyWorksBigCost)) > 1e-6 {
		t.Errorf("works_big effects wrong: sanitation=%v treasury=%v", c.Sanitation, c.Treasury)
	}
	if resourceQuantity(c, "stone") != stoneBefore-AnxietyWorksBigStone {
		t.Errorf("works_big stone = %v, want %v", resourceQuantity(c, "stone"), stoneBefore-AnxietyWorksBigStone)
	}
	if math.Abs(e.Anxiety.Confidence-55) > 1e-6 {
		t.Errorf("works_big confidence = %v, want 55", e.Anxiety.Confidence)
	}
	if estateLoyalty(e, c, "workers") != workersBefore+2 || estateLoyalty(e, c, "peasants") != peasantsBefore+2 {
		t.Errorf("works_big loyalty wrong: workers %v->%v peasants %v->%v", workersBefore, estateLoyalty(e, c, "workers"), peasantsBefore, estateLoyalty(e, c, "peasants"))
	}
	c.AnxietyCooldowns = map[string]int{}
	c.Sanitation = 50
	c.Treasury = 500
	c.Resources["stone"].Quantity = 1
	if err := e.CanAnxietyWorksBig(c); err == nil {
		t.Error("works_big without stone must fail")
	}
	c.Sanitation = 95
	if err := e.CanAnxietyWorksSmall(c); err == nil {
		t.Error("works_small in a very clean city must fail")
	}
	c.Sanitation = 86
	if err := e.CanAnxietyWorksBig(c); err == nil {
		t.Error("works_big in a clean city must fail")
	}
	// Эпидемия при санитарии < 35 каждые 30 дней.
	c.AnxietyCooldowns = map[string]int{}
	c.Sanitation = 20
	c.Population = 100000
	c.SocialAnxiety = 30
	setAllLoyaltyAnxiety(c, 50)
	laughBefore := c.LaughPoints
	e.Time = 30
	e.processAnxietyCountry(c)
	if c.Population != 98000 {
		t.Errorf("epidemic population = %d, want 98000", c.Population)
	}
	if c.LaughPoints != laughBefore+3 {
		t.Errorf("epidemic laugh = %v, want %v", c.LaughPoints, laughBefore+3)
	}
	for _, st := range c.Estates {
		if st.Loyalty != 48 {
			t.Errorf("epidemic estate %s loyalty = %v, want 48", st.ID, st.Loyalty)
		}
	}
	if c.SocialAnxiety < 35 {
		t.Errorf("epidemic anxiety = %v, want >= 35", c.SocialAnxiety)
	}
	// Тот же низ санитарии, но не 30-й день — эпидемии нет.
	c.Population = 100000
	c.Sanitation = 20
	e.Time = 31
	e.processAnxietyCountry(c)
	if c.Population != 100000 {
		t.Errorf("epidemic on wrong day: population=%d", c.Population)
	}

	// Пакты с движениями.
	c.AnxietyCooldowns = map[string]int{}
	c.MovementPact = ""
	c.MovementPactCooldown = 0
	c.Treasury = 500
	c.LaughPoints = 100
	c.Era = EraMedieval
	if err := e.ChooseMovementPact(pid, "workers"); err == nil {
		t.Error("pact before Early Modern must fail")
	}
	c.Era = EraIndustrial
	setAllLoyaltyAnxiety(c, 50)
	legitBefore := c.Ruler.Legitimacy
	if err := e.ChooseMovementPact(pid, "workers"); err != nil {
		t.Fatalf("choose workers pact: %v", err)
	}
	if c.MovementPact != "workers" || c.MovementPactCooldown != AnxietyPactCooldownDays {
		t.Errorf("workers pact state wrong: pact=%q cd=%d", c.MovementPact, c.MovementPactCooldown)
	}
	if math.Abs(c.Treasury-500) > 1e-6 {
		t.Errorf("first pact must be free, treasury=%v", c.Treasury)
	}
	if estateLoyalty(e, c, "workers") != 55 || estateLoyalty(e, c, "capitalists") != 48 {
		t.Errorf("workers pact loyalty wrong: workers=%v caps=%v", estateLoyalty(e, c, "workers"), estateLoyalty(e, c, "capitalists"))
	}
	if err := e.ChooseMovementPact(pid, "workers"); err == nil {
		t.Error("same pact must fail")
	}
	if err := e.ChooseMovementPact(pid, "reformers"); err == nil {
		t.Error("pact change during cooldown must fail")
	}
	c.MovementPactCooldown = 0
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseMovementPact(pid, "reformers"); err != nil {
		t.Fatalf("switch to reformers: %v", err)
	}
	if c.MovementPact != "reformers" {
		t.Errorf("pact not switched: %q", c.MovementPact)
	}
	if math.Abs(c.Treasury-(treasuryBefore-AnxietyPactChangeCost)) > 1e-6 {
		t.Errorf("pact change treasury = %v, want %v", c.Treasury, treasuryBefore-AnxietyPactChangeCost)
	}
	if math.Abs(c.LaughPoints-(laughBefore-AnxietyPactChangeLaugh+4)) > 1e-6 {
		t.Errorf("pact change laugh = %v, want %v", c.LaughPoints, laughBefore-AnxietyPactChangeLaugh+4)
	}
	if estateLoyalty(e, c, "workers") != 50 || estateLoyalty(e, c, "capitalists") != 50 {
		t.Errorf("previous pact loyalty must be reverted: workers=%v caps=%v", estateLoyalty(e, c, "workers"), estateLoyalty(e, c, "capitalists"))
	}
	if estateLoyalty(e, c, "burghers") != 54 || estateLoyalty(e, c, "clergy") != 51 {
		t.Errorf("reformers pact loyalty wrong: burghers=%v clergy=%v", estateLoyalty(e, c, "burghers"), estateLoyalty(e, c, "clergy"))
	}
	if c.Ruler.Legitimacy != clampRange(legitBefore+2, 1, LegitimacyMax) {
		t.Errorf("reformers pact legitimacy = %d, want %d", c.Ruler.Legitimacy, clampRange(legitBefore+2, 1, LegitimacyMax))
	}
	if err := e.ChooseMovementPact(pid, "nope"); err == nil {
		t.Error("unknown pact must fail")
	}

	// Доли движений нормируются к 100.
	shares := e.MovementShares(c)
	if len(shares) != 4 {
		t.Fatalf("movement shares len = %d, want 4", len(shares))
	}
	sum := 0.0
	for _, s := range shares {
		if s.Share < 0 {
			t.Errorf("negative support for %s: %v", s.ID, s.Share)
		}
		sum += s.Share
	}
	if math.Abs(sum-100) > 0.2 {
		t.Errorf("movement shares sum = %v, want 100", sum)
	}

	// Пакет достижений слоя.
	c.LaborDisputesResolved = 1
	c.LaborConcessions = 3
	c.PanicsSeen = 1
	c.BoomsSeen = 1
	ach := map[string]AchievementDef{}
	for _, a := range AchievementsCatalog() {
		ach[a.ID] = a
	}
	if !ach["anxiety_first"].Check(e, c) || !ach["anxiety_concessions"].Check(e, c) || !ach["anxiety_pact"].Check(e, c) || !ach["anxiety_panic"].Check(e, c) || !ach["anxiety_boom"].Check(e, c) {
		t.Error("anxiety achievements must unlock on prepared country state")
	}
	c.SocialAnxiety = 10
	c.LaborMovement = 30
	if !ach["anxiety_calm"].Check(e, c) {
		t.Error("anxiety_calm must unlock at low anxiety and labor >= 25")
	}
	c.Sanitation = 85
	if !ach["anxiety_sanitation"].Check(e, c) {
		t.Error("anxiety_sanitation must unlock at sanitation >= 80")
	}
}

func TestAnxietyLawsSpreadAndSanitation(t *testing.T) {
	e, _, c := newAnxietyEngine(t)
	industrialGrant(c)
	c.LaborStance = ""
	c.IndustrialPath = ""
	c.SocialAnxiety = 30
	c.LaborMovement = 20
	setAllLoyaltyAnxiety(c, 50)

	// В «Век тревог» базовый рост ×8: 0,015 × 8 × 0,9 (низкая тревожность) = 0,108.
	e.Time = 7
	e.processIndustrialAge(c)
	if math.Abs(c.LaborMovement-(20+0.015*8*0.9)) > 1e-9 {
		t.Errorf("base labor growth = %v, want %v", c.LaborMovement-20, 0.015*8*0.9)
	}
	// Права профсоюзов: ×0.75.
	c.LaborMovement = 20
	c.Laws = []string{"law_union_rights"}
	e.processIndustrialAge(c)
	if math.Abs(c.LaborMovement-(20+0.015*8*0.9*0.75)) > 1e-9 {
		t.Errorf("union rights growth = %v, want %v", c.LaborMovement-20, 0.015*8*0.9*0.75)
	}
	// Восьмичасовой день: ×0.7.
	c.LaborMovement = 20
	c.Laws = []string{"law_eight_hour_day"}
	e.processIndustrialAge(c)
	if math.Abs(c.LaborMovement-(20+0.015*8*0.9*0.7)) > 1e-9 {
		t.Errorf("eight hour day growth = %v, want %v", c.LaborMovement-20, 0.015*8*0.9*0.7)
	}
	// Высокая тревожность: ×1.2.
	c.LaborMovement = 20
	c.SocialAnxiety = 70
	c.Laws = nil
	e.processIndustrialAge(c)
	if math.Abs(c.LaborMovement-(20+0.015*8*1.2)) > 1e-9 {
		t.Errorf("high anxiety growth = %v, want %v", c.LaborMovement-20, 0.015*8*1.2)
	}

	// Санитария: закон поднимает, обычно медленно падает.
	c.SocialAnxiety = 30
	c.Sanitation = 60
	c.Population = 50000
	c.Laws = []string{"law_city_sanitation"}
	e.Time = 7
	e.processAnxietyCountry(c)
	if math.Abs(c.Sanitation-(60+0.02)) > 1e-9 {
		t.Errorf("city sanitation law sanitation = %v, want %v", c.Sanitation, 60.02)
	}
	c.Sanitation = 60
	c.Laws = nil
	e.processAnxietyCountry(c)
	if math.Abs(c.Sanitation-(60-0.025)) > 1e-9 {
		t.Errorf("industrial sanitation decay = %v, want %v", c.Sanitation, 60-0.025)
	}
	c.Era = EraEarlyModern
	c.Sanitation = 60
	e.processAnxietyCountry(c)
	if math.Abs(c.Sanitation-(60-0.01)) > 1e-9 {
		t.Errorf("pre-industrial sanitation decay = %v, want %v", c.Sanitation, 60-0.01)
	}

	// Цель тревожности зависит от рабочего движения, тревожности и фазы цикла.
	e.Anxiety.CyclePhase = "recovery"
	c.SocialAnxiety = 0
	c.Sanitation = 60
	c.Laws = nil
	c.Era = EraIndustrial
	c.LaborMovement = 0
	low := e.AnxietyTarget(c)
	c.LaborMovement = 80
	high := e.AnxietyTarget(c)
	if high <= low {
		t.Errorf("labor movement must raise anxiety target: low=%v high=%v", low, high)
	}
	c.LaborMovement = 0
	e.Anxiety.CyclePhase = "panic"
	panicTarget := e.AnxietyTarget(c)
	e.Anxiety.CyclePhase = "boom"
	boomTarget := e.AnxietyTarget(c)
	if panicTarget-boomTarget < 15 {
		t.Errorf("cycle must shift anxiety target: panic=%v boom=%v", panicTarget, boomTarget)
	}
	c.SocialAnxiety = 80
}
