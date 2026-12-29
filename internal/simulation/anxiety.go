package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// «Век тревог» (0.31): индустриальное общество на нервах.
// Слой включается через EnsureAnxiety (StartGame / LoadGame / EnableGodMode).
// В нём — экономические циклы с биржевой уверенностью, общественное
// напряжение, трудовые споры с требованиями рабочих, городская санитария с
// эпидемиями и пакты с политическими движениями. Старые точные тесты движка
// без EnsureAnxiety не затрагиваются: без слоя процессоры сразу выходят.
const (
	AnxietyCampaignCost     = 20.0
	AnxietyCampaignCd       = 20
	AnxietyCampaignDrop     = 8.0
	AnxietyCalmCost         = 25.0
	AnxietyCalmCd           = 15
	AnxietyCalmBoost        = 10.0
	AnxietyBailoutCost      = 120.0
	AnxietyBailoutCd        = 30
	AnxietyBailoutBoost     = 22.0
	AnxietyWorksSmallCost   = 25.0
	AnxietyWorksSmallCd     = 10
	AnxietyWorksSmallGain   = 6.0
	AnxietyWorksBigCost     = 60.0
	AnxietyWorksBigStone    = 25.0
	AnxietyWorksBigCd       = 20
	AnxietyWorksBigGain     = 18.0
	AnxietyPactChangeCost   = 50.0
	AnxietyPactChangeLaugh  = 5.0
	AnxietyPactCooldownDays = 45

	LaborDisputeDays         = 10
	LaborDisputeCooldownDays = 30
	LaborDisputeSuppressCost = 20.0
)

// EconomyPhaseDef — фаза экономического цикла.
type EconomyPhaseDef struct {
	ID               string
	Title            string
	Description      string
	Effects          string
	News             string
	TradeMult        float64
	ResearchMult     float64
	AnxietyDelta     float64
	TargetConfidence float64
}

var economyPhaseDefs = []EconomyPhaseDef{
	{
		ID: "boom", Title: "Биржевое веселье",
		Description: "Акции растут, фабриканты заказывают новые паровозы, а биржевые маклеры впервые за месяц спят спокойно. Кажется, кризисов больше не будет. Обычно это плохой знак.",
		Effects:     "Торговля +5%, наука +2%, тревожность −6. Уверенность стремится к 80.",
		News:        "Жёлтая газета: биржа гудит от восторга — акции, паровозы и гусиные перья в цене!",
		TradeMult:   0.05, ResearchMult: 0.02, AnxietyDelta: -6, TargetConfidence: 80,
	},
	{
		ID: "recovery", Title: "Оживление",
		Description: "После спада заводы снова дымят, склады разбирают, а безработные переквалифицируются в специалистов по котельным. Уверенность осторожно растёт.",
		Effects:     "Торговля +2%, наука +1%, тревожность −2. Уверенность стремится к 58.",
		News:        "Жёлтая газета: на бирже оживление — спрос вернулся, а вместе с ним и надежда на премию.",
		TradeMult:   0.02, ResearchMult: 0.01, AnxietyDelta: -2, TargetConfidence: 58,
	},
	{
		ID: "recession", Title: "Спад",
		Description: "Заказы тают, фабричные трубы остывают, а в конторах появляется загадочное слово «оптимизация». Люди затягивают пояса и начинают внимательнее слушать радикалов.",
		Effects:     "Торговля −3%, наука −1%, тревожность +6. Уверенность стремится к 42.",
		News:        "Жёлтая газета: спад! Заводы сокращают смены, а торговцы пересчитывают убытки на пальцах.",
		TradeMult:   -0.03, ResearchMult: -0.01, AnxietyDelta: 6, TargetConfidence: 42,
	},
	{
		ID: "panic", Title: "Биржевая паника",
		Description: "Вкладчики штурмуют банки, векселя летят из окон, а самые спокойные люди города скупают соль и патроны. Паника заразительнее любой эпидемии.",
		Effects:     "Торговля −7%, наука −4%, тревожность +15. Уверенность стремится к 18.",
		News:        "Жёлтая газета: БИРЖЕВАЯ ПАНИКА! Вкладчики у дверей банков, маклеры у окон, гуси — в ужасе.",
		TradeMult:   -0.07, ResearchMult: -0.04, AnxietyDelta: 15, TargetConfidence: 18,
	},
}

// LookupEconomyPhase ищет фазу экономического цикла по ID.
func LookupEconomyPhase(id string) (EconomyPhaseDef, bool) {
	for _, p := range economyPhaseDefs {
		if p.ID == id {
			return p, true
		}
	}
	return EconomyPhaseDef{}, false
}

// EconomyPhaseTitle — название фазы цикла.
func EconomyPhaseTitle(id string) string {
	if p, ok := LookupEconomyPhase(id); ok {
		return p.Title
	}
	return "Неизвестная фаза"
}

// AnxietyState — глобальное состояние слоя «Век тревог» (экономический цикл).
type AnxietyState struct {
	Enabled           bool      `json:"enabled"`
	CyclePhase        string    `json:"cycle_phase,omitempty"`
	Confidence        float64   `json:"confidence,omitempty"`
	CycleDaysLeft     int       `json:"cycle_days_left,omitempty"`
	CycleDays         int       `json:"cycle_days,omitempty"`
	LastCycleDay      int       `json:"last_cycle_day,omitempty"`
	Cycles            int       `json:"cycles,omitempty"`
	Booms             int       `json:"booms,omitempty"`
	Panics            int       `json:"panics,omitempty"`
	ConfidenceHistory []float64 `json:"confidence_history,omitempty"`
}

// EnsureAnxiety включает «Век тревог»: экономический цикл и состояние всех стран.
func (e *Engine) EnsureAnxiety() {
	if e == nil {
		return
	}
	if e.Anxiety == nil {
		e.Anxiety = &AnxietyState{
			Enabled: true, CyclePhase: "recovery", Confidence: 52,
			CycleDaysLeft: 24, ConfidenceHistory: []float64{},
		}
	} else {
		e.Anxiety.Enabled = true
		if _, ok := LookupEconomyPhase(e.Anxiety.CyclePhase); !ok {
			e.Anxiety.CyclePhase = "recovery"
		}
		if e.Anxiety.CycleDaysLeft <= 0 {
			e.Anxiety.CycleDaysLeft = 16
		}
		if e.Anxiety.Confidence <= 0 {
			e.Anxiety.Confidence = 50
		}
	}
	for _, id := range e.CountryIDs() {
		e.EnsureAnxietyCountry(e.Countries[id])
	}
}

// EnsureAnxieties — синоним для единообразия с EnsurePowers/EnsureIndustrialAges.
func (e *Engine) EnsureAnxieties() {
	e.EnsureAnxiety()
}

// EnsureAnxietyCountry готовит поля слоя у страны (идемпотентно).
func (e *Engine) EnsureAnxietyCountry(c *Country) {
	if c == nil {
		return
	}
	if c.AnxietyCooldowns == nil {
		c.AnxietyCooldowns = map[string]int{}
	}
	if c.AnxietyReady {
		return
	}
	c.AnxietyReady = true
	c.SocialAnxiety = 18 + float64(stableHash(c.ID, "anxiety-start")%10)
	c.Sanitation = 58 + float64(stableHash(c.ID, "sanitation-start")%18)
}

// ---------- Экономический цикл ----------

func nextEconomyPhase(phase string, confidence float64, day int) (string, int) {
	h := int(stableHash("anxiety-next-phase", phase, fmt.Sprintf("%d", day)) % 100)
	switch phase {
	case "recovery":
		if confidence >= 55 && h < 70 {
			return "boom", 20 + h%15
		}
		return "recession", 18 + h%12
	case "boom":
		if h < 20 {
			return "panic", 10 + h%8
		}
		return "recession", 18 + h%12
	case "recession":
		if confidence < 38 || h < 35 {
			return "panic", 10 + h%8
		}
		return "recovery", 16 + h%10
	case "panic":
		if h < 75 {
			return "recovery", 16 + h%10
		}
		return "recession", 18 + h%12
	default:
		return "recovery", 20
	}
}

func (e *Engine) advanceEconomyCycle() {
	a := e.Anxiety
	if a == nil {
		return
	}
	next, days := nextEconomyPhase(a.CyclePhase, a.Confidence, e.Time)
	a.CyclePhase = next
	a.CycleDaysLeft = days
	a.CycleDays = 0
	a.LastCycleDay = e.Time
	a.Cycles++
	def, _ := LookupEconomyPhase(next)
	switch next {
	case "boom":
		a.Booms++
		a.Confidence = clampFloat(a.Confidence+4, 0, 100)
		for _, id := range e.CountryIDs() {
			if c := e.Countries[id]; c != nil && c.AnxietyReady {
				c.BoomsSeen++
			}
		}
	case "panic":
		a.Panics++
		a.Confidence = clampFloat(a.Confidence-8, 0, 100)
		for _, id := range e.CountryIDs() {
			if c := e.Countries[id]; c != nil && c.AnxietyReady {
				c.PanicsSeen++
			}
		}
	}
	if def.News != "" {
		e.addWorldNews(def.News)
	}
}

func (e *Engine) processEconomyCycle() {
	a := e.Anxiety
	if a == nil || !a.Enabled {
		return
	}
	if def, ok := LookupEconomyPhase(a.CyclePhase); ok {
		target := def.TargetConfidence
		// Войны подтачивают уверенность: каждая идущая война в мире снижает цель.
		wars := 0
		for _, w := range e.Wars {
			if w != nil {
				wars++
			}
		}
		if wars > 0 {
			target -= math.Min(15, float64(wars)*1.5)
		}
		a.Confidence += (target - a.Confidence) * 0.04
	}
	a.Confidence = clampFloat(a.Confidence, 0, 100)
	a.CycleDays++
	a.CycleDaysLeft--
	if e.Time > 0 && e.Time%5 == 0 {
		a.ConfidenceHistory = append(a.ConfidenceHistory, math.Round(a.Confidence*10)/10)
		if len(a.ConfidenceHistory) > 36 {
			a.ConfidenceHistory = append([]float64(nil), a.ConfidenceHistory[len(a.ConfidenceHistory)-36:]...)
		}
	}
	if a.CycleDaysLeft <= 0 {
		e.advanceEconomyCycle()
	}
}

// ---------- Тревожность и санитария ----------

// AnxietyTitle — словесная оценка общественной тревожности.
func AnxietyTitle(a float64) string {
	switch {
	case a < 25:
		return "Безмятежность"
	case a < 45:
		return "Лёгкое беспокойство"
	case a < 65:
		return "Тревога"
	case a < 82:
		return "Паника"
	default:
		return "Кризис доверия"
	}
}

// SanitationTitle — словесная оценка городской санитарии.
func SanitationTitle(s float64) string {
	switch {
	case s < 20:
		return "Зловонная клоака"
	case s < 40:
		return "Грязные улицы"
	case s < 60:
		return "Терпимо, но воняет"
	case s < 80:
		return "Чистые кварталы"
	default:
		return "Образцовый город"
	}
}

// AnxietyTarget — к чему плавно стремится общественная тревожность страны.
func (e *Engine) AnxietyTarget(c *Country) float64 {
	if c == nil || !c.AnxietyReady {
		return 0
	}
	anx := 8.0
	if c.IndustrialReady && c.Era >= EraIndustrial {
		anx += 4
	}
	anx += clampFloat(c.LaborMovement, 0, 100) * 0.22
	if c.PowerReady {
		anx += clampFloat(c.Turmoil, 0, 100) * 0.20
	}
	if mood := e.PublicMood(c); mood < 60 {
		anx += (60 - mood) * 0.30
	}
	if c.Sanitation < 55 {
		anx += (55 - c.Sanitation) * 0.25
	} else if c.Sanitation >= 75 {
		anx -= 4
	}
	anx += float64(powerWarCount(e, c)) * 3
	if e.Anxiety != nil {
		if def, ok := LookupEconomyPhase(e.Anxiety.CyclePhase); ok {
			anx += def.AnxietyDelta
		}
	}
	if c.MovementPact != "" {
		if p, ok := LookupMovementPact(c.MovementPact); ok {
			anx += p.AnxietyDelta
		}
	}
	if lawActive(c, "law_eight_hour_day") {
		anx -= 6
	}
	if lawActive(c, "law_city_sanitation") {
		anx -= 4
	}
	if lawActive(c, "law_stock_exchange_act") {
		anx -= 3
	}
	return clampFloat(anx, 0, 100)
}

func (e *Engine) anxietyNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func anxietyCooldown(c *Country, kind string) int {
	if c == nil || c.AnxietyCooldowns == nil {
		return 0
	}
	return c.AnxietyCooldowns[kind]
}

func (e *Engine) setAnxietyCooldown(c *Country, kind string, days int) {
	if c == nil {
		return
	}
	if c.AnxietyCooldowns == nil {
		c.AnxietyCooldowns = map[string]int{}
	}
	c.AnxietyCooldowns[kind] = days
}

func (e *Engine) triggerUrbanEpidemic(c *Country) {
	if c == nil || c.Population <= 0 {
		return
	}
	c.Population = int(float64(c.Population) * 0.98)
	if c.Population < 1 {
		c.Population = 1
	}
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, map[string]float64{
			"nobility": -2, "clergy": -2, "burghers": -2, "peasants": -2, "workers": -2, "capitalists": -2,
		}, 1)
	}
	c.SocialAnxiety = clampFloat(c.SocialAnxiety+6, 0, 100)
	c.LaughPoints += 3
	text := fmt.Sprintf("Эпидемия в стране %s: грязная вода и тесные кварталы сделали своё дело (санитария %.0f%%). Население −2%%, сословия −2, тревожность +6, +3 смеха. Городу нужны водопровод и бани", c.Name, c.Sanitation)
	e.anxietyNews(c, text)
}

// processAnxietyCountry — ежедневный тик слоя для одной страны.
func (e *Engine) processAnxietyCountry(c *Country) {
	if c == nil || e.Anxiety == nil || !e.Anxiety.Enabled || !c.AnxietyReady {
		return
	}
	for kind, left := range c.AnxietyCooldowns {
		if left <= 1 {
			delete(c.AnxietyCooldowns, kind)
		} else {
			c.AnxietyCooldowns[kind] = left - 1
		}
	}
	if c.MovementPactCooldown > 0 {
		c.MovementPactCooldown--
	}

	// Санитария: медленно падает от роста городов; законы и работы её поднимают.
	if lawActive(c, "law_city_sanitation") {
		c.Sanitation = clampFloat(c.Sanitation+0.02, 0, 100)
	} else {
		drop := 0.01
		if c.Era >= EraIndustrial {
			drop = 0.025
		}
		if c.Population > 250000 && c.Era >= EraIndustrial {
			drop += 0.01
		}
		c.Sanitation = clampFloat(c.Sanitation-drop, 0, 100)
	}

	target := e.AnxietyTarget(c)
	c.SocialAnxiety = clampFloat(c.SocialAnxiety+(target-c.SocialAnxiety)*0.06, 0, 100)
	if c.SocialAnxiety < 0.05 {
		c.SocialAnxiety = 0
	}

	if e.Time > 0 && e.Time%30 == 0 && c.Sanitation < 35 {
		e.triggerUrbanEpidemic(c)
	}

	if c.LaborDispute != nil {
		c.LaborDispute.DaysLeft--
		if c.LaborDispute.DaysLeft <= 0 {
			e.expireLaborDispute(c)
		}
	}

	// ИИ сам тушит пожары: успокаивает улицы, заключает пакты и чистит города.
	if c.ID != e.PlayerCountry && e.Time%5 == int(stableHash(c.ID, "anxiety-ai")%5) {
		switch {
		case c.LaborDispute != nil:
			switch {
			case c.Treasury > 250 && e.CanLaborDisputeAction(c, "negotiate") == nil:
				_ = e.LaborDisputeAction(c.ID, "negotiate")
			case e.CanLaborDisputeAction(c, "suppress") == nil:
				_ = e.LaborDisputeAction(c.ID, "suppress")
			}
		case c.SocialAnxiety >= 55 && e.CanAnxietyCampaign(c) == nil && c.Treasury > 80:
			_ = e.AnxietyAction(c.ID, "campaign", "")
		case c.Sanitation < 45 && e.CanAnxietyWorksBig(c) == nil && c.Treasury > 200:
			_ = e.AnxietyAction(c.ID, "works_big", "")
		}
		if c.MovementPact == "" && c.MovementPactCooldown == 0 && c.Era >= EraEarlyModern && c.Treasury > 120 {
			pick := anxietyAIPact(c)
			if pick != "" {
				_ = e.ChooseMovementPact(c.ID, pick)
			}
		}
	}
}

func anxietyAIPact(c *Country) string {
	if c == nil {
		return ""
	}
	switch {
	case c.LaborMovement >= 50 || c.SocialAnxiety >= 55:
		return "workers"
	case c.PanicSeen() && c.Treasury > 200:
		return "reformers"
	case c.Turmoil >= 60:
		return "radicals"
	default:
		h := int(stableHash(c.ID, "anxiety-ai-pact") % 3)
		return []string{"industrialists", "reformers", "workers"}[h]
	}
}

// PanicSeen сообщает, пережила ли страна биржевую панику.
func (c *Country) PanicSeen() bool {
	return c != nil && c.PanicsSeen > 0
}

// ---------- Действия слоя ----------

// AnxietyActionTitle — название действия слоя.
func AnxietyActionTitle(kind string) string {
	switch kind {
	case "campaign":
		return "Кампания спокойствия"
	case "calm_market":
		return "Заверить вкладчиков"
	case "bailout_banks":
		return "Спасти банки"
	case "works_small":
		return "Городская уборка"
	case "works_big":
		return "Водопровод и бани"
	}
	return kind
}

// AnxietyActionCost — цена действия в казне (и камне для большого благоустройства).
func AnxietyActionCost(kind string) (treasury, stone float64) {
	switch kind {
	case "campaign":
		return AnxietyCampaignCost, 0
	case "calm_market":
		return AnxietyCalmCost, 0
	case "bailout_banks":
		return AnxietyBailoutCost, 0
	case "works_small":
		return AnxietyWorksSmallCost, 0
	case "works_big":
		return AnxietyWorksBigCost, AnxietyWorksBigStone
	}
	return 0, 0
}

// AnxietyActionCooldownDays — перезарядка действия.
func AnxietyActionCooldownDays(kind string) int {
	switch kind {
	case "campaign":
		return AnxietyCampaignCd
	case "calm_market":
		return AnxietyCalmCd
	case "bailout_banks":
		return AnxietyBailoutCd
	case "works_small":
		return AnxietyWorksSmallCd
	case "works_big":
		return AnxietyWorksBigCd
	}
	return 0
}

func (e *Engine) anxietyChecks(c *Country) error {
	if e == nil || c == nil {
		return errors.New("страна не найдена")
	}
	if e.Anxiety == nil || !e.Anxiety.Enabled {
		return errors.New("«Век тревог» ещё не наступил")
	}
	if !c.AnxietyReady {
		e.EnsureAnxietyCountry(c)
	}
	return nil
}

// CanAnxietyCampaign проверяет «Кампанию спокойствия».
func (e *Engine) CanAnxietyCampaign(c *Country) error {
	if err := e.anxietyChecks(c); err != nil {
		return err
	}
	if c.SocialAnxiety < 25 {
		return fmt.Errorf("тревожность и так невелика (%.0f%%)", c.SocialAnxiety)
	}
	if cd := anxietyCooldown(c, "campaign"); cd > 0 {
		return fmt.Errorf("кампания уже идёт: осталось %d дн.", cd)
	}
	if c.Treasury+1e-9 < AnxietyCampaignCost {
		return fmt.Errorf("на кампанию нужно %.0f казны", AnxietyCampaignCost)
	}
	return nil
}

// CanAnxietyCalmMarket проверяет «Заверить вкладчиков».
func (e *Engine) CanAnxietyCalmMarket(c *Country) error {
	if err := e.anxietyChecks(c); err != nil {
		return err
	}
	if e.Anxiety.Confidence >= 92 {
		return fmt.Errorf("биржевая уверенность и так высока (%.0f%%)", e.Anxiety.Confidence)
	}
	if cd := anxietyCooldown(c, "calm_market"); cd > 0 {
		return fmt.Errorf("заверения уже прозвучали: осталось %d дн.", cd)
	}
	if c.Treasury+1e-9 < AnxietyCalmCost {
		return fmt.Errorf("на заверения нужно %.0f казны", AnxietyCalmCost)
	}
	return nil
}

// CanAnxietyBailoutBanks проверяет «Спасти банки».
func (e *Engine) CanAnxietyBailoutBanks(c *Country) error {
	if err := e.anxietyChecks(c); err != nil {
		return err
	}
	if e.Anxiety.Confidence > 80 {
		return fmt.Errorf("банкам пока ничего не угрожает (уверенность %.0f%%)", e.Anxiety.Confidence)
	}
	if cd := anxietyCooldown(c, "bailout_banks"); cd > 0 {
		return fmt.Errorf("программа спасения уже действует: осталось %d дн.", cd)
	}
	if c.Treasury+1e-9 < AnxietyBailoutCost {
		return fmt.Errorf("на спасение банков нужно %.0f казны", AnxietyBailoutCost)
	}
	return nil
}

// CanAnxietyWorksSmall проверяет «Городскую уборку».
func (e *Engine) CanAnxietyWorksSmall(c *Country) error {
	if err := e.anxietyChecks(c); err != nil {
		return err
	}
	if c.Sanitation >= 92 {
		return fmt.Errorf("в городе и так чисто (санитария %.0f%%)", c.Sanitation)
	}
	if cd := anxietyCooldown(c, "works_small"); cd > 0 {
		return fmt.Errorf("уборка уже идёт: осталось %d дн.", cd)
	}
	if c.Treasury+1e-9 < AnxietyWorksSmallCost {
		return fmt.Errorf("на уборку нужно %.0f казны", AnxietyWorksSmallCost)
	}
	return nil
}

// CanAnxietyWorksBig проверяет «Водопровод и бани».
func (e *Engine) CanAnxietyWorksBig(c *Country) error {
	if err := e.anxietyChecks(c); err != nil {
		return err
	}
	if c.Sanitation >= 86 {
		return fmt.Errorf("городу уже не нужны новые бани (санитария %.0f%%)", c.Sanitation)
	}
	if cd := anxietyCooldown(c, "works_big"); cd > 0 {
		return fmt.Errorf("стройка уже идёт: осталось %d дн.", cd)
	}
	if c.Treasury+1e-9 < AnxietyWorksBigCost {
		return fmt.Errorf("на водопровод нужно %.0f казны", AnxietyWorksBigCost)
	}
	if resourceQuantity(c, "stone")+1e-9 < AnxietyWorksBigStone {
		return fmt.Errorf("на водопровод нужно %.0f камня", AnxietyWorksBigStone)
	}
	return nil
}

// AnxietyAction выполняет действие слоя: campaign, calm_market, bailout_banks,
// works_small, works_big или choose_pact (choice — ID пакта).
func (e *Engine) AnxietyAction(countryID, kind, choice string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	switch kind {
	case "campaign":
		if err := e.CanAnxietyCampaign(c); err != nil {
			return err
		}
		c.Treasury -= AnxietyCampaignCost
		e.setAnxietyCooldown(c, "campaign", AnxietyCampaignCd)
		c.SocialAnxiety = clampFloat(c.SocialAnxiety-AnxietyCampaignDrop, 0, 100)
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{
				"nobility": 1, "clergy": 1, "burghers": 1, "peasants": 1, "workers": 1, "capitalists": 1,
			}, 1)
		}
		c.LaughPoints += 3
		e.anxietyNews(c, fmt.Sprintf("В стране %s прошла кампания спокойствия: газеты пишут о уверенности, а на площадях раздают пироги. Тревожность −%.0f, сословия +1, +3 смеха", c.Name, AnxietyCampaignDrop))
	case "calm_market":
		if err := e.CanAnxietyCalmMarket(c); err != nil {
			return err
		}
		c.Treasury -= AnxietyCalmCost
		e.setAnxietyCooldown(c, "calm_market", AnxietyCalmCd)
		e.Anxiety.Confidence = clampFloat(e.Anxiety.Confidence+AnxietyCalmBoost, 0, 100)
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"capitalists": 1}, 1)
		}
		c.LaughPoints += 3
		e.anxietyNews(c, fmt.Sprintf("Страна %s заверила вкладчиков: «Всё под контролем, деньги целы, гуси тоже». Уверенность биржи +%.0f, капиталисты +1, +3 смеха", c.Name, AnxietyCalmBoost))
	case "bailout_banks":
		if err := e.CanAnxietyBailoutBanks(c); err != nil {
			return err
		}
		c.Treasury -= AnxietyBailoutCost
		e.setAnxietyCooldown(c, "bailout_banks", AnxietyBailoutCd)
		e.Anxiety.Confidence = clampFloat(e.Anxiety.Confidence+AnxietyBailoutBoost, 0, 100)
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"capitalists": 3, "workers": -1}, 1)
		}
		c.LaughPoints += 2
		e.anxietyNews(c, fmt.Sprintf("Страна %s спасла банки: казна оплатила счета, а банкиры обещали больше не рисковать (до следующего раза). Уверенность биржи +%.0f, капиталисты +3, рабочие −1, +2 смеха", c.Name, AnxietyBailoutBoost))
	case "works_small":
		if err := e.CanAnxietyWorksSmall(c); err != nil {
			return err
		}
		c.Treasury -= AnxietyWorksSmallCost
		e.setAnxietyCooldown(c, "works_small", AnxietyWorksSmallCd)
		c.Sanitation = clampFloat(c.Sanitation+AnxietyWorksSmallGain, 0, 100)
		c.LaughPoints += 1
		e.anxietyNews(c, fmt.Sprintf("В стране %s на улицы вышли метлы и гуси-санитары: санитария +%.0f, +1 смеха", c.Name, AnxietyWorksSmallGain))
	case "works_big":
		if err := e.CanAnxietyWorksBig(c); err != nil {
			return err
		}
		c.Treasury -= AnxietyWorksBigCost
		spendResource(c, "stone", AnxietyWorksBigStone)
		e.setAnxietyCooldown(c, "works_big", AnxietyWorksBigCd)
		c.Sanitation = clampFloat(c.Sanitation+AnxietyWorksBigGain, 0, 100)
		e.Anxiety.Confidence = clampFloat(e.Anxiety.Confidence+5, 0, 100)
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"workers": 2, "peasants": 2}, 1)
		}
		c.LaughPoints += 5
		e.anxietyNews(c, fmt.Sprintf("В стране %s открыт водопровод и общественные бани: вода чище, воздух свежее, очереди культурнее. Санитария +%.0f, уверенность биржи +5, рабочие и крестьяне +2, +5 смеха", c.Name, AnxietyWorksBigGain))
	case "choose_pact":
		return e.ChooseMovementPact(countryID, choice)
	default:
		return fmt.Errorf("неизвестное действие «Века тревог»: %s", kind)
	}
	return nil
}

// ---------- Политические движения и пакты ----------

// MovementDef — политическое движение индустриального общества.
type MovementDef struct {
	ID          string
	Title       string
	Description string
	Motto       string
}

var movementDefs = []MovementDef{
	{
		ID: "workers", Title: "Рабочие комитеты",
		Description: "Организованные рабочие: требуют сокращения дня, прибавки и признания профсоюзов. Чем выше рабочее движение, тем громче их голос.",
		Motto:       "Хлеба и зрелищ, и восьмичасовой день",
	},
	{
		ID: "industrialists", Title: "Фабриканты и биржа",
		Description: "Владельцы заводов, банкиры и биржевые маклеры. Поддерживают порядок, торговлю и уверенный рост — и не любят забастовок.",
		Motto:       "Невидимая рука рынка уже подписала контракт",
	},
	{
		ID: "reformers", Title: "Лига реформ",
		Description: "Горожане, публицисты и просвещённые чиновники: верят в законы, санитарию, школы и мирное решение рабочего вопроса.",
		Motto:       "Реформы лучше революции — и дешевле ремонта баррикад",
	},
	{
		ID: "radicals", Title: "Улица и радикалы",
		Description: "Те, кому надоело ждать: растут из тревоги, смуты и недовольства. Союз с ними успокаивает улицу, но пугает собственность и закон.",
		Motto:       "Хватит терпеть! Где наши права и где пироги?",
	},
}

// Movements возвращает каталог движений.
func Movements() []MovementDef {
	return append([]MovementDef(nil), movementDefs...)
}

// LookupMovement ищет движение по ID.
func LookupMovement(id string) (MovementDef, bool) {
	for _, m := range movementDefs {
		if m.ID == id {
			return m, true
		}
	}
	return MovementDef{}, false
}

// MovementSupport — процентная доля поддержки движения (сумма долей ≈ 100).
type MovementSupport struct {
	ID    string
	Title string
	Share float64
}

// MovementShares вычисляет поддержку четырёх движений (нормируется к 100).
func (e *Engine) MovementShares(c *Country) []MovementSupport {
	out := make([]MovementSupport, 0, len(movementDefs))
	if c == nil {
		return out
	}
	estateShare := func(id string) float64 {
		if st := e.estateState(c, id); st != nil {
			return st.Share * 100
		}
		return 0
	}
	mood := e.PublicMood(c)
	conf := 50.0
	phase := "recovery"
	if e.Anxiety != nil {
		conf = e.Anxiety.Confidence
		phase = e.Anxiety.CyclePhase
	}
	legit := 50.0
	if c.DynastyReady {
		legit = float64(c.LegitimacyValue())
	}
	corr := 0.0
	turmoil := 0.0
	if c.PowerReady {
		corr = c.Corruption
		turmoil = c.Turmoil
	}
	labor := clampFloat(c.LaborMovement, 0, 100)
	anx := clampFloat(c.SocialAnxiety, 0, 100)

	scores := map[string]float64{}
	scores["workers"] = estateShare("workers")*1.3 + labor*0.35 + anx*0.15 + estateShare("peasants")*0.15
	phaseBoost := 0.0
	switch phase {
	case "boom":
		phaseBoost = 12
	case "recovery":
		phaseBoost = 4
	case "recession":
		phaseBoost = -6
	case "panic":
		phaseBoost = -12
	}
	scores["industrialists"] = estateShare("capitalists")*1.6 + estateShare("burghers")*0.45 + conf*0.25 + phaseBoost - labor*0.10
	scores["reformers"] = estateShare("burghers")*0.9 + estateShare("clergy")*0.35 + math.Min(22, float64(len(c.Techs))*0.22) + legit*0.16 - corr*0.18 + anx*0.12 + 8
	scores["radicals"] = anx*0.48 + turmoil*0.35 + (100-mood)*0.20 + labor*0.10 - legit*0.05 + 2
	for _, m := range movementDefs {
		if c.MovementPact == m.ID {
			scores[m.ID] += 14
		}
	}
	total := 0.0
	for _, m := range movementDefs {
		if scores[m.ID] < 1 {
			scores[m.ID] = 1
		}
		total += scores[m.ID]
	}
	for _, m := range movementDefs {
		share := 25.0
		if total > 0 {
			share = scores[m.ID] / total * 100
		}
		out = append(out, MovementSupport{ID: m.ID, Title: m.Title, Share: math.Round(share*10) / 10})
	}
	return out
}

// MovementPactDef — пакт (союз) с политическим движением.
type MovementPactDef struct {
	ID           string
	Title        string
	Description  string
	Motto        string
	Effects      string
	Mods         gamedata.Modifiers
	AnxietyDelta float64
	Loyalty      map[string]float64
	Legitimacy   int
}

var movementPactDefs = []MovementPactDef{
	{
		ID: "workers", Title: "Пакт с рабочими комитетами",
		Description:  "Признать выборных представителей рабочих и договориться о мире в цехах. Рабочие довольны, фабриканты ворчат, инструменты и ткани дешевеют, а тревожность заметно спадает.",
		Motto:        "Лучше делегаты за столом, чем баррикады на улице",
		Effects:      "Инструменты и ткани +3%, тревожность −6; рабочие +5, капиталисты −2",
		Mods:         gamedata.Modifiers{Production: map[string]float64{"tools": 0.03, "cloth": 0.03}},
		AnxietyDelta: -6,
		Loyalty:      map[string]float64{"workers": 5, "capitalists": -2},
	},
	{
		ID: "industrialists", Title: "Пакт с фабрикантами и биржей",
		Description:  "Дать капиталу свободу и место в управлении: торговля растёт, биржа увереннее, а рабочие слышат, что «так устроен рынок». Тревожность не снижается, зато кошельки полнее.",
		Motto:        "Что хорошо для биржи, то хорошо для гусей",
		Effects:      "Торговля +5%, сталь +3%; капиталисты +5, рабочие −2",
		Mods:         gamedata.Modifiers{TradeMult: 0.05, Production: map[string]float64{"steel": 0.03}},
		AnxietyDelta: 0,
		Loyalty:      map[string]float64{"capitalists": 5, "workers": -2},
	},
	{
		ID: "reformers", Title: "Пакт с Лигой реформ",
		Description:  "Опираться на законы, школы и санитарию: реформы смягчают напряжение, а общество становится образованнее и спокойнее.",
		Motto:        "Терпение, господа: реформа длиннее жизни, но короче революции",
		Effects:      "Наука +4%, торговля +2%, тревожность −5; горожане +4, духовенство +1, легитимность +2",
		Mods:         gamedata.Modifiers{ResearchMult: 0.04, TradeMult: 0.02},
		AnxietyDelta: -5,
		Loyalty:      map[string]float64{"burghers": 4, "clergy": 1},
		Legitimacy:   2,
	},
	{
		ID: "radicals", Title: "Пакт с улицей и радикалами",
		Description:  "Договориться с самыми громкими: улица получает признание и успокаивается, армия — боевой задор, а собственники и знать хватаются за сердце. Наука и торговля слегка проседают от революционной энергии.",
		Motto:        "Улица любит смелых, но не любит бухгалтеров",
		Effects:      "Армия +4%, тревожность −10, наука и торговля −2%; рабочие +2, крестьяне +2, капиталисты −3, знать −2",
		Mods:         gamedata.Modifiers{ArmyMult: 0.04, ResearchMult: -0.02, TradeMult: -0.02},
		AnxietyDelta: -10,
		Loyalty:      map[string]float64{"workers": 2, "peasants": 2, "capitalists": -3, "nobility": -2},
	},
}

// MovementPacts возвращает каталог пактов.
func MovementPacts() []MovementPactDef {
	return append([]MovementPactDef(nil), movementPactDefs...)
}

// LookupMovementPact ищет пакт по ID движения.
func LookupMovementPact(id string) (MovementPactDef, bool) {
	for _, p := range movementPactDefs {
		if p.ID == id {
			return p, true
		}
	}
	return MovementPactDef{}, false
}

// MovementPactTitle — название пакта.
func MovementPactTitle(id string) string {
	if p, ok := LookupMovementPact(id); ok {
		return p.Title
	}
	return ""
}

// CanChooseMovementPact проверяет заключение/смену пакта с движением.
func (e *Engine) CanChooseMovementPact(c *Country, pactID string) error {
	if _, ok := LookupMovementPact(pactID); !ok {
		return errors.New("неизвестное движение")
	}
	if err := e.anxietyChecks(c); err != nil {
		return err
	}
	if c.Era < EraEarlyModern {
		return errors.New("пакты с движениями доступны с Раннего Нового времени")
	}
	if c.MovementPact == pactID {
		return errors.New("этот пакт уже заключён")
	}
	if c.MovementPactCooldown > 0 {
		return fmt.Errorf("переговоры с движениями будут доступны через %d дн.", c.MovementPactCooldown)
	}
	if c.MovementPact != "" {
		if c.Treasury+1e-9 < AnxietyPactChangeCost {
			return fmt.Errorf("на смену пакта нужно %.0f казны", AnxietyPactChangeCost)
		}
		if c.LaughPoints+1e-9 < AnxietyPactChangeLaugh {
			return fmt.Errorf("за смену пакта просят %.0f очков смеха", AnxietyPactChangeLaugh)
		}
	}
	return nil
}

// ChooseMovementPact заключает пакт с движением (первый — бесплатно).
func (e *Engine) ChooseMovementPact(countryID, pactID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseMovementPact(c, pactID); err != nil {
		return err
	}
	def, _ := LookupMovementPact(pactID)
	changed := c.MovementPact != ""
	if changed {
		if prev, ok := LookupMovementPact(c.MovementPact); ok && len(prev.Loyalty) > 0 && len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, prev.Loyalty, -1)
		}
		c.Treasury -= AnxietyPactChangeCost
		c.LaughPoints -= AnxietyPactChangeLaugh
	}
	c.MovementPact = pactID
	c.MovementPactCooldown = AnxietyPactCooldownDays
	if len(def.Loyalty) > 0 && len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, def.Loyalty, 1)
	}
	if def.Legitimacy != 0 && c.DynastyReady {
		e.addLegitimacy(c, def.Legitimacy)
	}
	c.SocialAnxiety = clampFloat(c.SocialAnxiety-3, 0, 100)
	c.LaughPoints += 4
	text := fmt.Sprintf("Страна %s заключила пакт с движением «%s»: %s. «%s»", c.Name, def.Title, def.Effects, def.Motto)
	if changed {
		text = fmt.Sprintf("Страна %s сменила пакт на «%s»: старые союзники ушли, прихватив листовки. %s. «%s»", c.Name, def.Title, def.Effects, def.Motto)
	}
	e.anxietyNews(c, text)
	return nil
}

// ---------- Трудовые споры ----------

// LaborDemandDef — требование рабочих в трудовом споре.
type LaborDemandDef struct {
	ID      string
	Title   string
	Text    string
	Flavor  string
	Cost    float64
	Loyalty map[string]float64
}

var laborDemandDefs = []LaborDemandDef{
	{
		ID: "wages", Title: "Прибавка к жалованью",
		Text:    "Рабочие требуют прибавки: цены растут быстрее зарплаты, а хозяева ездят на новых паровозах. Делегация уже стоит у ворот с ведомостью.",
		Flavor:  "«Мы не просим невозможного — только чтобы хватало до следующей получки»",
		Cost:    50,
		Loyalty: map[string]float64{"workers": 5, "capitalists": -2},
	},
	{
		ID: "hours", Title: "Сокращение рабочего дня",
		Text:    "Рабочие требуют сократить смену: солнце они видят только по праздникам, а дети засыпают у станка. Фабриканты говорят, что это конец промышленности (уже в третий раз за год).",
		Flavor:  "«Восемь часов — работе, восемь — сну, восемь — гусям»",
		Cost:    30,
		Loyalty: map[string]float64{"workers": 4, "capitalists": -2},
	},
	{
		ID: "unions", Title: "Признание профсоюзов",
		Text:    "Рабочие требуют признать выборных представителей и не штрафовать за членство в профсоюзе. Хозяева называют это «подрывом основ», а рабочие — «основами, наконец-то».",
		Flavor:  "«Нас много, и мы умеем считать»",
		Cost:    35,
		Loyalty: map[string]float64{"workers": 5, "capitalists": -3, "burghers": 1},
	},
}

// LookupLaborDemand ищет требование по ID.
func LookupLaborDemand(id string) (LaborDemandDef, bool) {
	for _, d := range laborDemandDefs {
		if d.ID == id {
			return d, true
		}
	}
	return LaborDemandDef{}, false
}

// LaborDispute — активный трудовой спор (забастовка с требованиями).
type LaborDispute struct {
	ID         string `json:"id"`
	Demand     string `json:"demand"`
	Title      string `json:"title"`
	Text       string `json:"text"`
	Flavor     string `json:"flavor,omitempty"`
	Severity   int    `json:"severity"`
	DaysLeft   int    `json:"days_left"`
	StartedDay int    `json:"started_day"`
}

// LaborDisputeDemandTitle — название требования.
func LaborDisputeDemandTitle(id string) string {
	if d, ok := LookupLaborDemand(id); ok {
		return d.Title
	}
	return id
}

// LaborDisputeConcedeCost — цена уступки по требованию (зависит от тяжести спора).
func LaborDisputeConcedeCost(c *Country, sev int) float64 {
	if c == nil || c.LaborDispute == nil {
		return 0
	}
	d, ok := LookupLaborDemand(c.LaborDispute.Demand)
	if !ok {
		return 0
	}
	if sev < 1 {
		sev = 1
	}
	return math.Round(d.Cost*(1+0.5*float64(sev-1))*10) / 10
}

// LaborDisputeNegotiateCost — цена переговоров (половина уступки).
func LaborDisputeNegotiateCost(c *Country, sev int) float64 {
	return math.Round(LaborDisputeConcedeCost(c, sev)*0.5*10) / 10
}

func laborDisputeSeverity(c *Country) int {
	if c == nil {
		return 1
	}
	sev := 1
	if c.LaborMovement >= 80 || c.SocialAnxiety >= 65 {
		sev++
	}
	if c.LaborMovement >= 95 && c.SocialAnxiety >= 80 {
		sev++
	}
	if sev > 3 {
		sev = 3
	}
	return sev
}

func (e *Engine) startLaborDispute(c *Country) {
	if c == nil || c.LaborDispute != nil {
		return
	}
	def := laborDemandDefs[int(stableHash(c.ID, "labor-demand", fmt.Sprintf("%d", e.Time), fmt.Sprintf("%d", c.LaborDisputesStarted))%uint32(len(laborDemandDefs)))]
	sev := laborDisputeSeverity(c)
	c.LaborDispute = &LaborDispute{
		ID:         fmt.Sprintf("dispute-%s-%d", c.ID, e.Time),
		Demand:     def.ID,
		Title:      def.Title,
		Text:       def.Text,
		Flavor:     def.Flavor,
		Severity:   sev,
		DaysLeft:   LaborDisputeDays,
		StartedDay: e.Time,
	}
	c.LaborDisputesStarted++
	c.LaughPoints += 1
	text := fmt.Sprintf("Трудовой спор в стране %s: «%s» (тяжесть %d/3, %d дн. на решение). «%s»", c.Name, def.Title, sev, LaborDisputeDays, def.Flavor)
	e.anxietyNews(c, text)
}

func (e *Engine) finishLaborDispute(c *Country) {
	if c == nil {
		return
	}
	c.LaborDispute = nil
	c.LaborDisputeNextDay = e.Time + LaborDisputeCooldownDays
}

func (e *Engine) expireLaborDispute(c *Country) {
	if c == nil || c.LaborDispute == nil {
		return
	}
	d := c.LaborDispute
	sev := d.Severity
	c.LaborDisputesResolved++
	c.LaborStrikesTotal++
	c.Treasury *= 0.9
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, map[string]float64{"workers": -float64(4 + sev)}, 1)
	}
	c.SocialAnxiety = clampFloat(c.SocialAnxiety+float64(8+2*sev), 0, 100)
	c.LaughPoints += float64(3 + sev)
	text := fmt.Sprintf("Забастовка в стране %s: спор «%s» остался без ответа, рабочие остановили заводы. Казна −10%%, рабочие −%d, тревожность +%d, +%d смеха", c.Name, d.Title, 4+sev, 8+2*sev, 3+sev)
	e.finishLaborDispute(c)
	e.anxietyNews(c, text)
}

// CanLaborDisputeAction проверяет действие по активному спору.
func (e *Engine) CanLaborDisputeAction(c *Country, action string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if c.LaborDispute == nil {
		return errors.New("сейчас нет активного трудового спора")
	}
	sev := c.LaborDispute.Severity
	if sev < 1 {
		sev = 1
	}
	switch action {
	case "negotiate":
		need := LaborDisputeNegotiateCost(c, sev)
		if c.Treasury+1e-9 < need {
			return fmt.Errorf("на переговоры нужно %.1f казны", need)
		}
		return nil
	case "concede":
		need := LaborDisputeConcedeCost(c, sev)
		if c.Treasury+1e-9 < need {
			return fmt.Errorf("на уступку нужно %.1f казны", need)
		}
		return nil
	case "suppress":
		if c.Treasury+1e-9 < LaborDisputeSuppressCost {
			return fmt.Errorf("на разгон забастовки нужно %.0f казны", LaborDisputeSuppressCost)
		}
		return nil
	}
	return fmt.Errorf("неизвестное действие по спору: %s", action)
}

// LaborDisputeAction разрешает активный трудовой спор: negotiate, concede или suppress.
func (e *Engine) LaborDisputeAction(countryID, action string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanLaborDisputeAction(c, action); err != nil {
		return err
	}
	d := c.LaborDispute
	def, ok := LookupLaborDemand(d.Demand)
	if !ok {
		e.finishLaborDispute(c)
		return nil
	}
	sev := d.Severity
	if sev < 1 {
		sev = 1
	}
	title := d.Title
	switch action {
	case "negotiate":
		cost := LaborDisputeNegotiateCost(c, sev)
		c.Treasury -= cost
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, def.Loyalty, 0.5)
		}
		c.SocialAnxiety = clampFloat(c.SocialAnxiety-float64(3+sev), 0, 100)
		c.LaborMovement = clampFloat(c.LaborMovement-float64(4+sev), 0, 100)
		c.LaborDisputesResolved++
		c.LaborConcessions++
		c.LaughPoints += float64(2 + sev)
		e.anxietyNews(c, fmt.Sprintf("В стране %s спор «%s» решён переговорами: стороны подписали протокол и разошлись пить чай (казна −%.1f, тревожность −%d, +%d смеха)", c.Name, title, cost, 3+sev, 2+sev))
	case "concede":
		cost := LaborDisputeConcedeCost(c, sev)
		c.Treasury -= cost
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, def.Loyalty, 1)
		}
		c.SocialAnxiety = clampFloat(c.SocialAnxiety-float64(6+2*sev), 0, 100)
		c.LaborMovement = clampFloat(c.LaborMovement-float64(8+2*sev), 0, 100)
		c.LaborDisputesResolved++
		c.LaborConcessions++
		c.LaughPoints += float64(3 + sev)
		e.anxietyNews(c, fmt.Sprintf("В стране %s рабочие добились своего: «%s». Казна −%.1f, тревожность −%d, рабочее движение −%d, +%d смеха", c.Name, title, cost, 6+2*sev, 8+2*sev, 3+sev))
	case "suppress":
		c.Treasury -= LaborDisputeSuppressCost
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"workers": -float64(3 + sev), "peasants": -1}, 1)
		}
		c.SocialAnxiety = clampFloat(c.SocialAnxiety+float64(2+sev), 0, 100)
		if c.PowerReady {
			c.Turmoil = clampFloat(c.Turmoil+float64(2+sev), 0, 100)
		}
		c.LaborDisputesResolved++
		c.LaughPoints += float64(2 + sev)
		e.anxietyNews(c, fmt.Sprintf("В стране %s забастовка «%s» разогнана: жандармы, свистки и очень убедительные гуси. Рабочие −%d, тревожность +%d, смута +%d, +%d смеха", c.Name, title, 3+sev, 2+sev, 2+sev, 2+sev))
	}
	e.finishLaborDispute(c)
	return nil
}
