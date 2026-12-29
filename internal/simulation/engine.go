package simulation

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

// Параметры экономики за один тик.
const (
	resourceDecayRate         = 0.99   // естественное истощение ресурсов
	wheatConsumptionPerCapita = 0.0004 // 1 пшеница на 2500 жителей за тик
	ironBonusBronze           = 1.2
	coalBonusIndustrial       = 1.3
	oilBonusIndustrial        = 1.4
)

// Engine — состояние симуляции.
type Engine struct {
	Countries map[string]*Country
	World     *World
	Time      int
	// Prices — текущие рыночные цены товаров (меняются от запасов стран).
	Prices map[string]float64
	// PlayerCountry — страна игрока; остальными управляет ИИ.
	// Пустая строка — ИИ выключен.
	PlayerCountry string
	// Rules — нравы мира (0.12): агрессивность ИИ, частота событий, дилемм
	// и скорость науки. Нулевое значение = обычные нравы.
	Rules       WorldRules `json:"rules,omitempty"`
	EventsByEra map[Era][]RandomEvent
	// PlayerAssist (0.18): «Гусиный советник» сам выбирает исследование, пока
	// игрок не выбрал своё. Не сериализуется: App включает его по настройке.
	PlayerAssist bool `json:"-"`
	// Soften (0.18): щадящие правила живой партии — кулдаун повторных событий
	// и пощада для игрока в войнах ИИ. Включает App; в старых точных тестах
	// движка без App флаг выключен и поведение прежнее.
	Soften bool `json:"-"`
	// MentorEnabled (0.34): «Наставник» начисляет награды за первые задачи
	// только в живой партии, запущенной приложением (не в точных тестах движка).
	MentorEnabled bool `json:"-"`
	// PlayerGoal (0.35): «Курс державы» — выбранный игроком путь к победе
	// (laugh/science/diplomacy/military/industrial); пусто — любая победа.
	PlayerGoal string `json:"player_goal,omitempty"`
	// GodMode (0.23): отдельный режим симулятора бога — ИИ управляет всеми
	// странами, PlayerCountry хранит служебный GodCountryID, а игрок творит
	// чудеса через Divine.
	GodMode bool         `json:"god_mode,omitempty"`
	Divine  *DivineState `json:"divine,omitempty"`
	// Providence (0.29): нейтральный бог основной игры — знамения для всех стран.
	Providence *ProvidenceState `json:"providence,omitempty"`
	// Anxiety (0.31): «Век тревог» — мировой экономический цикл, трудовые споры
	// и общественные тревоги индустриального общества.
	Anxiety *AnxietyState `json:"anxiety,omitempty"`
	// Arena (0.32): «Мировая арена» — великие державы, сферы влияния, кризисы,
	// мировые войны и мирные конференции.
	Arena *ArenaState `json:"arena,omitempty"`

	// Летопись мира, мировые новости и активные веяния (мемы).
	Chronicle []ChronicleEntry `json:"chronicle,omitempty"`
	WorldNews []WorldNewsItem  `json:"world_news,omitempty"`
	Memes     []*MemeState     `json:"memes,omitempty"`
	Wars      []*WarState      `json:"wars,omitempty"`
	Armies    []*Army          `json:"armies,omitempty"`
	ArmySeq   int              `json:"army_seq,omitempty"`
	// 0.11: активные многодневные битвы.
	Battles      []*Battle            `json:"battles,omitempty"`
	BattleSeq    int                  `json:"battle_seq,omitempty"`
	Tributes     []*Tribute           `json:"tributes,omitempty"`
	PriceHistory map[string][]float64 `json:"price_history,omitempty"`

	// Живой рынок: стакан заявок, торговые пути и лента сделок.
	Market      map[string]*MarketState `json:"market,omitempty"`
	TradeRoutes []*TradeRoute           `json:"trade_routes,omitempty"`
	TradeDeals  []TradeDeal             `json:"trade_deals,omitempty"`
	RouteSeq    int                     `json:"route_seq,omitempty"`

	// 0.8: Великий конгресс и его действующие резолюции.
	Congress            *CongressState `json:"congress,omitempty"`
	CongressNext        int            `json:"congress_next,omitempty"`
	CongressNumber      int            `json:"congress_number,omitempty"`
	CongressResolutions map[string]int `json:"congress_resolutions,omitempty"`
	CongressHistory     []string       `json:"congress_history,omitempty"`

	// 0.13: личные унии и войны за наследство («Корона и кровь»).
	Unions       []*PersonalUnion `json:"unions,omitempty"`
	UnionSeq     int              `json:"union_seq,omitempty"`
	ThroneClaims []*ThroneClaim   `json:"throne_claims,omitempty"`

	rng       *rand.Rand         // не сериализуется; при nil создаётся лениво
	tradeFlow map[string]float64 // несериализуемый импульс ручных сделок до пересчёта цены
}

// NewEngine создаёт движок с заданным seed генератора случайных чисел.
// Одинаковый seed + одинаковая последовательность вызовов Tick дают
// одинаковый результат — это удобно для тестов и воспроизведения.
func NewEngine(seed int64) *Engine {
	return NewEngineWithCountries(seed, DefaultCountryCount)
}

// NewEngineWithCountries (0.22) создаёт движок с выбранным числом государств
// (см. AllowedCountryCounts: 6–30). Мир детерминирован от seed и числа стран.
func NewEngineWithCountries(seed int64, countryCount int) *Engine {
	countryCount = NormalizeCountryCount(countryCount)
	e := &Engine{
		Prices:       make(map[string]float64),
		PriceHistory: make(map[string][]float64),
		rng:          rand.New(rand.NewSource(seed)),
		CongressNext: CongressFirstDay,
		Rules:        DefaultWorldRules(),
	}
	for _, good := range Goods() {
		e.Prices[good.ID] = good.Price
	}
	countries, setups := GenerateCountries(seed, countryCount)
	e.Countries = countries
	e.World = GenerateWorld(seed, setups)
	e.EnsureCapitals()
	e.CreateStartingArmies()
	e.EnsureTradeDefaults()
	e.InitEvents()
	return e
}

// NewCountries создаёт движок со случайным seed (для обычной игры).
func NewCountries() *Engine {
	return NewEngine(time.Now().UnixNano())
}

// InitEvents раскладывает события по эпохам. Повторный вызов безопасен.
func (e *Engine) InitEvents() {
	e.EventsByEra = make(map[Era][]RandomEvent)
	for _, event := range Events {
		eras := event.Eras
		if len(eras) == 0 {
			eras = AllEras
		}
		for _, era := range eras {
			e.EventsByEra[era] = append(e.EventsByEra[era], event)
		}
	}
}

func (e *Engine) randIntn(n int) int {
	if n <= 0 {
		return 0
	}
	return e.ensureRng().Intn(n)
}

func (e *Engine) randFloat64() float64 {
	return e.ensureRng().Float64()
}

func (e *Engine) ensureRng() *rand.Rand {
	if e.rng == nil {
		e.rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	return e.rng
}

// Tick продвигает симуляцию на один шаг.
// Эпоха не растёт сама по себе: её двигают изученные технологии (SetsEra).
func (e *Engine) Tick() {
	e.Time++
	// 0.18: если игрок ещё не выбрал науку, «Гусиный советник» подставит
	// разумный курс до начала обработки стран.
	e.processPlayerAssist()

	for _, id := range e.CountryIDs() {
		country := e.Countries[id]
		e.triggerEvent(country)
		e.processPopulation(country)
		e.updateCountry(country)
		e.processAdministration(country)
		e.processTaxation(country)
		e.processLoans(country)
		e.applyTileYields(country)
		e.processConstruction(country)
		e.processBuildings(country)
		e.processResearch(country)
		e.processInventions(country)
		e.processMutations(country)
		e.processEstates(country)
		e.processLaws(country)
		e.processCities(country)
		e.processFestivals(country)
		e.processWonders(country)
		e.processCrises(country)
		e.processDilemmas(country)
		e.processEchoes(country)
		e.processRulers(country)
		e.processDynasty(country)
		e.processStoneAge(country)
		e.processBronzeAge(country)
		e.processAntiquityAge(country)
		e.processMedievalAge(country)
		e.processEarlyModernAge(country)
		e.processAnxietyCountry(country)
		e.processArenaCountry(country)
		e.processIndustrialAge(country)
		e.processPower(country)
		e.processCityPower(country)
		e.processCourt(country)
		e.processGreatPeople(country)
		e.processExpeditions(country)
		e.processEspionage(country)
		e.processPendingIdeas(country)
		e.processCountryDiplomacy(country)
		e.processVassals(country)
		e.processRoyalMarriages(country)
		e.processCouncilProposals(country)
		e.processKitchen(country)
		e.processHistory(country)
		e.processAchievements(country)
		e.processMentor(country)
	}
	// 0.18: если наука завершилась в этом тике, советник сразу подставит
	// следующую, чтобы в интерфейсе не мелькало «Наука не выбрана».
	e.processPlayerAssist()
	e.processWars()
	e.processArmies()
	e.processUnrest()
	e.processTributes()
	e.processUnions()
	e.processCongress()
	e.processCoalitions()
	e.processMemes()
	e.processTrade()
	e.processTribes()
	e.processDivine()
	e.processProvidence()
	e.processEconomyCycle()
	e.processArena()
	e.processMarketOrders()
	e.processTradeRoutes()
	e.processMarket()
	e.processPriceHistory()
	e.processAI()
	e.processStockDeltas()
}

// processHistory сохраняет точки для графика ВВП и населения (раз в 30 дней).
func (e *Engine) processHistory(c *Country) {
	if c == nil || e.Time <= 0 || e.Time%30 != 0 {
		return
	}
	c.GDPHistory = append(c.GDPHistory, c.GDP)
	if len(c.GDPHistory) > 24 {
		c.GDPHistory = append([]float64(nil), c.GDPHistory[len(c.GDPHistory)-24:]...)
	}
	c.PopHistory = append(c.PopHistory, c.Population)
	if len(c.PopHistory) > 24 {
		c.PopHistory = append([]int(nil), c.PopHistory[len(c.PopHistory)-24:]...)
	}
}

// CountryIDs возвращает ID всех стран в стабильном (отсортированном) порядке.
func (e *Engine) CountryIDs() []string {
	ids := make([]string, 0, len(e.Countries))
	for id := range e.Countries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// production возвращает добычу ресурсов за тик с учётом эпохи страны.
func (e *Engine) production(c *Country) map[string]float64 {
	iron := 5.0
	coal := 8.0
	oil := 3.0
	if c.Era >= EraBronze {
		iron *= ironBonusBronze
	}
	if c.Era >= EraIndustrial {
		coal *= coalBonusIndustrial
		oil *= oilBonusIndustrial
	}
	out := map[string]float64{
		"wheat": 10,
		"iron":  iron,
		"coal":  coal,
		"oil":   oil,
		"tea":   2,
	}
	// 0.36–0.37 «Тыл и довольство»: в живой партии «бесплатная» добыча из
	// воздуха обнулена. Доход (ВВП) и ресурсы теперь дают только естественные
	// богатства гексов (tile.Yield) и постройки: Лесопилка, Ферма, рудники,
	// мастерские и заводы. Нет построек — нет и роста. В точных тестах движка
	// без Soften прежние значения.
	if e != nil && e.Soften && c != nil {
		return map[string]float64{}
	}
	return out
}

// updateCountry применяет к стране добычу, потребление, истощение и рост ВВП.
// ВВП растёт на стоимость произведённой за тик продукции по рыночным ценам.
func (e *Engine) updateCountry(c *Country) {
	production := e.production(c)
	mods := e.CountryModifiers(c)

	// Отсортированный обход — чтобы сумма ВВП не зависела от порядка map.
	names := make([]string, 0, len(c.Resources))
	for name := range c.Resources {
		names = append(names, name)
	}
	sort.Strings(names)

	value := 0.0
	wm := wearinessMult(c)
	for _, name := range names {
		res := c.Resources[name]
		produced := production[name] * (1 + mods.Production[name]) * wm
		qty := res.Quantity*resourceDecayRate + produced
		if name == "wheat" {
			qty -= float64(c.Population) * wheatConsumptionPerCapita
		}
		if qty < 0 {
			qty = 0
		}
		if res.Price < 0 {
			res.Price = 0
		}
		res.Quantity = qty
		if produced > 0 {
			value += produced * e.PriceOf(name)
		}
	}

	if c.Population < 0 {
		c.Population = 0
	}
	c.GDP += value
}

// applyTileYields начисляет стране доходы со всех её гексов.
func (e *Engine) applyTileYields(c *Country) {
	if e.World == nil {
		return
	}
	mods := e.CountryModifiers(c)
	weather := e.WeatherCells()
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile.Terrain == TerrainSea {
			continue
		}
		// Оккупированный врагом гекс не приносит дохода владельцу.
		if tile.Occupier != "" && tile.Occupier != c.ID {
			continue
		}
		mult := weatherMultiplier(weather, tile.Q, tile.R)
		mult *= UnrestIncomeMult(tile) // обиженный гекс работает спустя рукава
		if tile.Landmark != "" {
			mult *= 1.1 // памятное место слегка поднимает доход гекса
		}
		mult *= e.logisticsMultiplier(c, tile)
		if tile.Feature != "" {
			if feature, ok := LookupFeature(tile.Feature); ok {
				c.LaughPoints += feature.LaughPerTick
			}
		}
		// Сортировка ключей — чтобы порядок сложений не зависел от map.
		keys := make([]string, 0, len(tile.Yield))
		for key := range tile.Yield {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			amount := tile.Yield[key] * (1 + mods.Production[key]) * mult
			addResource(c, key, amount)
			c.GDP += amount * e.PriceOf(key)
		}
	}

	// Оккупант получает половину дохода с занятых им чужих гексов.
	for _, tile := range e.World.Tiles {
		if tile.Terrain == TerrainSea || tile.Occupier != c.ID || tile.Owner == c.ID {
			continue
		}
		mult := weatherMultiplier(weather, tile.Q, tile.R) * 0.5
		if tile.Landmark != "" {
			mult *= 1.1
		}
		keys := make([]string, 0, len(tile.Yield))
		for key := range tile.Yield {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			amount := tile.Yield[key] * (1 + mods.Production[key]) * mult
			addResource(c, key, amount)
			c.GDP += amount * e.PriceOf(key)
		}
	}
}

// addResource добавляет ресурс в склад страны, создавая запись при необходимости.
func addResource(c *Country, key string, amount float64) {
	res, ok := c.Resources[key]
	if !ok {
		good, _ := lookupGood(key)
		name := good.Name
		if name == "" {
			name = key
		}
		res = &Resource{Name: name, Price: good.Price}
		c.Resources[key] = res
	}
	res.Quantity += amount
}

// crisisTriggerEvents — события-«приглашения» к кризисам. Чтобы кризисы
// оставались драматичными, а не шли косяком каждый месяц, второму кризису
// при активном первом не бывать, да и шанс запуска приглушён впятеро.
var crisisTriggerEvents = map[string]bool{
	"Эпидемия на пороге":   true,
	"Великий голод":        true,
	"Золотая лихорадка":    true,
	"Династический кризис": true,
	"Религиозный раскол":   true,
}

// triggerEvent бросает события эпохи страны; срабатывает не более одного за тик.
// Частота событий задаётся настройкой WorldRules.EventRate: при 100% (обычные
// нравы) последовательность бросков и шансы остаются прежними.
func (e *Engine) triggerEvent(c *Country) {
	rate := e.Rules.Normalized().EventRate
	for _, event := range e.EventsByEra[c.Era] {
		if event.Chance <= 0 {
			continue
		}
		// 0.18: одно и то же событие не повторяется слишком часто. Кулдаун
		// зависит от частоты событий: при 100% — 45 дней, при 250% — 18,
		// при 50% — 90, так что «редко/обычно/хаос» по-прежнему отличаются.
		if e.Soften && c.LastEvents != nil {
			if last, ok := c.LastEvents[event.Name]; ok && e.Time-last < eventCooldown(rate) {
				continue
			}
		}
		if crisisTriggerEvents[event.Name] {
			if len(c.Crises) > 0 {
				continue
			}
			if rate == RateNormal {
				if e.randIntn(5) != 0 {
					continue
				}
			} else {
				// Обычно кризис «приглашается» с шансом 20%; масштабируем его частотой.
				crisisChance := 20 * rate / RateNormal
				if crisisChance <= 0 || e.randIntn(100) >= crisisChance {
					continue
				}
			}
		}
		chance := event.Chance
		if rate != RateNormal {
			chance = chance * rate / RateNormal
			if chance < 1 {
				chance = 1
			}
			if chance > 100 {
				chance = 100
			}
		}
		if e.randIntn(100) < chance && event.Trigger(c, e) {
			if e.Soften {
				if c.LastEvents == nil {
					c.LastEvents = make(map[string]int)
				}
				c.LastEvents[event.Name] = e.Time
			}
			event.Effect(c, e)
			e.addCountryChronicle(c, fmt.Sprintf("Событие «%s» в стране %s", event.Name, c.Name))
			return
		}
	}
}

// TODO: Рофляные ивенты с ресурсами
// - Нашел нефть в каменном веке → поджег → -население, +опыт
// - Уголь в бронзовом веке → черные лица, +смех, -продуктивность
// - Пшеница забродила → открыл пиво → +настроение, -работоспособность

// TODO: Система "глупых изобретений"
// - 1% шанс создать бесполезную но смешную технологию
// - "Каменный iPod" → трата ресурсов, но +к счастью
// - "Доисторичный автомобиль" → медленнее ходьбы, но круто выглядит

// TODO: Кризисы-приколы
// - "Мода на дубины" → все тратят железо на дубины вместо инструментов
// - "Религия картошки" → население молится картошке, игнорируя другие культуры
// - "Великая миграция к шаурме" → население уходит в поисках легендарной шаурмы

// TODO: Прогрессия через юмор
// - "Эра Великого Смеха" → после 10 смешных ивентов открывается Новая эра
// - "Технология рофла" → увеличивает шанс смешных ивентов
// - "Цивилизация юмористов" → победа через сбор 1000 "очков смеха"
