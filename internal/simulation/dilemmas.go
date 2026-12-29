package simulation

import (
	"errors"
	"fmt"
)

// ---------- Эхо решений (отложенные последствия) ----------

// PendingEcho — последствие выбора, которое сработает в будущем.
type PendingEcho struct {
	Due int    `json:"due"`
	ID  string `json:"id"`
}

// EchoDef — отложенное последствие решения.
type EchoDef struct {
	ID    string
	Title string
	Apply func(e *Engine, c *Country)
}

var echoDefs = []EchoDef{
	{
		ID: "communal_harvest", Title: "Община собрала рекордный урожай",
		Apply: func(e *Engine, c *Country) {
			addResource(c, "wheat", 30)
			c.LaughPoints += 8
		},
	},
	{
		ID: "noble_gratitude", Title: "Дворяне прислали казне дар",
		Apply: func(e *Engine, c *Country) {
			c.Treasury += 120
			e.applyLoyaltyShift(c, map[string]float64{"nobility": 5}, 1)
		},
	},
	{
		ID: "brewery_boom", Title: "Пивоварня приносит доход и славу",
		Apply: func(e *Engine, c *Country) {
			addResource(c, "beer", 20)
			c.LaughPoints += 6
		},
	},
	{
		ID: "parade_glory", Title: "Парад вошёл в летописи",
		Apply: func(e *Engine, c *Country) {
			c.Population += 4
			c.LaughPoints += 8
		},
	},
	{
		ID: "scientist_book", Title: "Труд странствующего учёного издан",
		Apply: func(e *Engine, c *Country) {
			if c.Research != "" {
				c.ResearchPoints += 25
			}
			c.LaughPoints += 5
		},
	},
	{
		ID: "trade_boom", Title: "Торговля приносит барыши",
		Apply: func(e *Engine, c *Country) {
			c.Treasury += 50
			c.LaughPoints += 5
		},
	},
	{
		ID: "tax_revolt", Title: "Откупщики довели народ до бунта",
		Apply: func(e *Engine, c *Country) {
			if c.Treasury > 30 {
				c.Treasury -= 30
			}
			e.applyLoyaltyShift(c, map[string]float64{"peasants": -5, "workers": -3}, 1)
		},
	},
	{
		ID: "railway_boom", Title: "Железная дорога связала страну",
		Apply: func(e *Engine, c *Country) {
			c.Treasury += 100
			c.LaughPoints += 8
			e.applyLoyaltyShift(c, map[string]float64{"capitalists": 3}, 1)
		},
	},
	{
		ID: "museum_glory", Title: "Музей стал гордостью страны",
		Apply: func(e *Engine, c *Country) {
			c.Treasury += 40
			c.LaughPoints += 10
		},
	},
	{
		ID: "poem_fame", Title: "Стихи разошлись по всей стране",
		Apply: func(e *Engine, c *Country) {
			c.LaughPoints += 10
		},
	},
	{
		ID: "good_harvest", Title: "Небывалый урожай",
		Apply: func(e *Engine, c *Country) {
			addResource(c, "wheat", 40)
			e.applyLoyaltyShift(c, map[string]float64{"peasants": 4}, 1)
			c.LaughPoints += 4
		},
	},
	{
		ID: "foreign_doctor", Title: "Заморский лекарь остановил хворь",
		Apply: func(e *Engine, c *Country) {
			c.Population += 15
			c.LaughPoints += 6
		},
	},
	{
		ID: "naval_trade", Title: "Морская торговля приносит доход",
		Apply: func(e *Engine, c *Country) {
			c.Treasury += 70
			e.applyLoyaltyShift(c, map[string]float64{"burghers": 4}, 1)
			c.LaughPoints += 4
		},
	},
	{
		ID: "wheat_bubble", Title: "Гречневый пузырь лопнул: биржа в панике",
		Apply: func(e *Engine, c *Country) {
			if c.Treasury > 60 {
				c.Treasury -= 60
			}
			e.applyLoyaltyShift(c, map[string]float64{"burghers": -3}, 1)
			c.LaughPoints += 6
		},
	},
	{
		ID: "share_dividends", Title: "Акционеры «Всё включено» дождались дивидендов",
		Apply: func(e *Engine, c *Country) {
			c.Treasury += 70
			c.LaughPoints += 6
		},
	},
}

func lookupEchoDef(id string) (EchoDef, bool) {
	for _, def := range echoDefs {
		if def.ID == id {
			return def, true
		}
	}
	return EchoDef{}, false
}

// scheduleEcho планирует последствие через delay дней.
func (e *Engine) scheduleEcho(c *Country, id string, delay int) {
	if _, ok := lookupEchoDef(id); !ok {
		return
	}
	c.PendingEchoes = append(c.PendingEchoes, PendingEcho{Due: e.Time + delay, ID: id})
}

// processEchoes применяет созревшие последствия.
func (e *Engine) processEchoes(c *Country) {
	if len(c.PendingEchoes) == 0 {
		return
	}
	kept := c.PendingEchoes[:0]
	for _, echo := range c.PendingEchoes {
		if e.Time < echo.Due {
			kept = append(kept, echo)
			continue
		}
		if def, ok := lookupEchoDef(echo.ID); ok {
			def.Apply(e, c)
			e.addCountryChronicle(c, fmt.Sprintf("Эхо прошлого в стране %s: %s", c.Name, def.Title))
		}
	}
	c.PendingEchoes = kept
}

// ---------- Дилеммы (события с выбором) ----------

// DilemmaOption — вариант ответа в дилемме.
type DilemmaOption struct {
	Text  string
	Apply func(e *Engine, c *Country)
}

// DilemmaDef — событие с выбором.
type DilemmaDef struct {
	ID      string
	Title   string
	Text    string
	Chance  int
	Trigger func(e *Engine, c *Country) bool
	Options []DilemmaOption
}

// DilemmaInfo — то, что видит интерфейс игрока.
type DilemmaInfo struct {
	ID      string
	Title   string
	Text    string
	Options []string
}

var dilemmaDefs = []DilemmaDef{
	{
		ID: "peasant_land", Title: "Крестьяне просят землю",
		Text:   "Общинники пришли к правителю: земли мало, семьи растут. Дворяне насторожились.",
		Chance: 3,
		Trigger: func(e *Engine, c *Country) bool {
			return e.EstateLoyalty(c, "peasants") < 45 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Отдать землю общине (крестьяне +, дворяне −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 12, "nobility": -12}, 1)
					e.scheduleEcho(c, "communal_harvest", 40)
				},
			},
			{
				Text: "Отказать (дворяне +, крестьяне −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": -10, "nobility": 8}, 1)
					e.scheduleEcho(c, "noble_gratitude", 35)
				},
			},
			{
				Text: "Выдать половину (всем понемногу)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 4, "nobility": -4}, 1)
				},
			},
		},
	},
	{
		ID: "brewery_offer", Title: "Купцы предлагают сварить пиво",
		Text:   "Горожане просят казённых денег на пивоварню: обещают славу и весёлый народ.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 150 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Дать денег (−150 казны, купцы +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 150
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 8}, 1)
					c.LaughPoints += 10
					e.scheduleEcho(c, "brewery_boom", 45)
				},
			},
			{
				Text: "Отказать (купцы −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -5}, 1)
				},
			},
		},
	},
	{
		ID: "general_parade", Title: "Генералы просят провести парад",
		Text:   "Ополчение хочет блеснуть строем. Дворяне ждут приглашений, рабочие — выходного.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 80 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Провести парад (−80 казны, дворяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 80
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 6, "workers": -3}, 1)
					c.LaughPoints += 6
					e.scheduleEcho(c, "parade_glory", 30)
				},
			},
			{
				Text: "Отменить (дворяне −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -4}, 1)
				},
			},
		},
	},
	{
		ID: "wandering_scientist", Title: "Странствующий учёный просит кров",
		Text:   "Одетый не по погоде мудрец обещает научить народ многому, если его приютят.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 60 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Приютить (−60 казны, наука +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 60
					if c.Research != "" {
						c.ResearchPoints += 20
					}
					c.LaughPoints += 5
					e.scheduleEcho(c, "scientist_book", 40)
				},
			},
			{
				Text: "Прогнать",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 3}, 1)
				},
			},
		},
	},
	{
		ID: "beer_festival", Title: "Пивной фестиваль",
		Text:   "Пивовары предлагают устроить праздник на весь мир. Духовенство косится, народ ждёт.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "beer") >= 10 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Устроить праздник (−10 пива, все сословия +, смех +)",
				Apply: func(e *Engine, c *Country) {
					spendResource(c, "beer", 10)
					e.applyLoyaltyShift(c, map[string]float64{
						"nobility": 3, "clergy": 3, "burghers": 3, "peasants": 3, "workers": 3, "capitalists": 3,
					}, 1)
					c.LaughPoints += 12
				},
			},
			{
				Text: "Запретить (духовенство +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5, "workers": -3}, 1)
				},
			},
		},
	},
	// ---------- Города, торговля и сословия ----------
	{
		ID: "city_charter", Title: "Горожане просят вольностей",
		Text:   "Богатые горожане напоминают: города кормят казну, а прав у них меньше, чем у последнего барона.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 60 && c.Estates != nil && e.EstateLoyalty(c, "burghers") < 60
		},
		Options: []DilemmaOption{
			{
				Text: "Дать городам вольности (−60 казны, горожане +, дворяне −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 60
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 8, "nobility": -6}, 1)
					e.scheduleEcho(c, "trade_boom", 40)
				},
			},
			{
				Text: "Отказать (горожане −, дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -6, "nobility": 4}, 1)
				},
			},
			{
				Text: "Пообещать подумать (смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 1}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "military_reform", Title: "Военная реформа",
		Text:   "Ополчение собирается с миру по нитке. Старые вояки предлагают завести регулярное войско.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 100 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Создать регулярное войско (−100 казны, дворяне +, рабочие −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 100
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 6, "workers": -4}, 1)
					c.LaughPoints += 3
				},
			},
			{
				Text: "Оставить ополчение (рабочие +, дворяне −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": 4, "nobility": -4}, 1)
				},
			},
		},
	},
	{
		ID: "heretic_preacher", Title: "Проповедник-еретик",
		Text:   "Босой проповедник собрал на площади толпу и вещает, что земля круглая, а налоги несправедливы.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && len(c.Estates) > 0 && e.EstateLoyalty(c, "clergy") < 60
		},
		Options: []DilemmaOption{
			{
				Text: "Сжечь проповедника (духовенство +, рабочие −, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 8, "workers": -4}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Изгнать из страны (духовенство +, горожане +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 3, "burghers": 3}, 1)
				},
			},
			{
				Text: "Пусть проповедует (духовенство −, крестьяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": -8, "peasants": 6}, 1)
					c.LaughPoints += 6
					e.StartMeme(c.ID, "potato_cult")
				},
			},
		},
	},
	{
		ID: "plague_rumors", Title: "Слухи о море",
		Text:   "В портовом кабаке рассказывают о страшной хвори, которая косит соседей. Народ нервничает.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Population >= 8000 && c.Treasury >= 50
		},
		Options: []DilemmaOption{
			{
				Text: "Закрыть города на карантин (−50 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 50
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -2}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Понадеяться на авось (может начаться эпидемия)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 3}, 1)
					c.LaughPoints += 2
					e.startCrisis(c, "epidemic", 10)
				},
			},
			{
				Text: "Устроить крестный ход (духовенство +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "golden_rumor", Title: "Слухи о золотой лихорадке",
		Text:   "В кабаке клянутся: за дальним лесом нашли золотую жилу. Народ уже скупает лопаты.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraAntiquity && c.Treasury >= 100 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Снарядить старателей (начнётся золотая лихорадка, капиталисты +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"capitalists": 4}, 1)
					c.LaughPoints += 3
					e.startCrisis(c, "gold_rush", 12)
				},
			},
			{
				Text: "Запретить слухи (купцы −, дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -3, "nobility": 3}, 1)
				},
			},
		},
	},
	{
		ID: "dynastic_marriage", Title: "Династический брак",
		Text:   "Корона подыскала выгодную партию, но дворяне спорят, не слишком ли скромен род жениха.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return (c.Government == "monarchy" || c.Government == "theocracy") &&
				c.Treasury >= 60 && len(c.Estates) > 0 && e.EstateLoyalty(c, "nobility") < 70
		},
		Options: []DilemmaOption{
			{
				Text: "Сыграть свадьбу (−60 казны, дворяне +, духовенство +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 60
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 8, "clergy": 4}, 1)
					e.scheduleEcho(c, "noble_gratitude", 40)
				},
			},
			{
				Text: "Отказать (дворяне −, крестьяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -5, "peasants": 3}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Женить принца на простолюдинке (дворяне −, крестьяне +, горожане +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -8, "peasants": 8, "burghers": 4}, 1)
					c.LaughPoints += 8
				},
			},
		},
	},
	{
		ID: "religious_schism", Title: "Спор о вере",
		Text:   "Два почтенных богослова сцепились на диспуте: один за старые обряды, другой за новые книги.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraAntiquity && len(c.Estates) > 0 && e.EstateLoyalty(c, "clergy") < 65
		},
		Options: []DilemmaOption{
			{
				Text: "Созвать собор (начнётся религиозный раскол, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 2}, 1)
					c.LaughPoints += 3
					e.startCrisis(c, "religious_schism", 10)
				},
			},
			{
				Text: "Запретить споры (духовенство +, горожане −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5, "burghers": -3}, 1)
				},
			},
		},
	},
	{
		ID: "guild_strike", Title: "Забастовка цехов",
		Text:   "Мастера побросали инструменты: требуют прибавки и уважения к цеховым уставам.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 70 && len(c.Estates) > 0 && e.EstateLoyalty(c, "workers") < 50
		},
		Options: []DilemmaOption{
			{
				Text: "Поднять жалованье (−70 казны, рабочие +, предприниматели −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 70
					e.applyLoyaltyShift(c, map[string]float64{"workers": 8, "capitalists": -5}, 1)
				},
			},
			{
				Text: "Разогнать забастовку (рабочие −, предприниматели +, дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": -8, "capitalists": 6, "nobility": 3}, 1)
				},
			},
			{
				Text: "Позвать к столу переговоров (рабочие +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": 4, "capitalists": -2}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "machine_breaking", Title: "Луддиты ломают станки",
		Text:   "Толпа рабочих ночью разгромила новые станки: говорят, машины отнимают хлеб.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraIndustrial && len(c.Estates) > 0 &&
				(e.countBuildings(c.ID, "steel_mill") > 0 || e.countBuildings(c.ID, "machine_works") > 0)
		},
		Options: []DilemmaOption{
			{
				Text: "Наказать зачинщиков (рабочие −, предприниматели +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": -6, "capitalists": 5}, 1)
				},
			},
			{
				Text: "Дать им землю (−40 казны, рабочие +, крестьяне +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, map[string]float64{"workers": 5, "peasants": 2, "capitalists": -3}, 1)
				},
			},
			{
				Text: "Переучить на новые станки (−50 казны, наука, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 50
					e.applyLoyaltyShift(c, map[string]float64{"workers": 3}, 1)
					if c.Research != "" {
						c.ResearchPoints += 10
					}
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "peasant_uprising", Title: "Крестьянское восстание",
		Text:   "Деревни перестали платить подати, вооружились вилами и идут к уездному городу.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 40 && len(c.Estates) > 0 && e.EstateLoyalty(c, "peasants") < 25
		},
		Options: []DilemmaOption{
			{
				Text: "Пойти на уступки (−40 казны, крестьяне +, дворяне −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 8, "nobility": -5}, 1)
				},
			},
			{
				Text: "Подавить силой (крестьяне −, дворяне +, население −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": -8, "nobility": 5}, 1)
					adjustPopulation(c, -10)
				},
			},
			{
				Text: "Пообещать реформы (крестьяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 4}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "noble_duel", Title: "Дуэль на площади",
		Text:   "Два дворянина выясняют отношения на шпагах прямо у ратуши. Горожане делают ставки.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && len(c.Estates) > 0 && e.EstateLoyalty(c, "nobility") < 65
		},
		Options: []DilemmaOption{
			{
				Text: "Разрешить дуэли (дворяне +, рабочие −, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 4, "workers": -3}, 1)
					c.LaughPoints += 5
				},
			},
			{
				Text: "Запретить (дворяне −, горожане +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -3, "burghers": 3}, 1)
				},
			},
		},
	},
	{
		ID: "tax_collector", Title: "Сборщик налогов перестарался",
		Text:   "Ретивый мытарь обобрал целую волость до последнего куска хлеба и привёз казне тугой мешок.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 300 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Наказать сборщика (−30 казны, крестьяне +, горожане +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 30
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 4, "burghers": 4}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Наградить за усердие (+40 казны, крестьяне −, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 40
					e.applyLoyaltyShift(c, map[string]float64{"peasants": -4}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "star_shower", Title: "Звездопад",
		Text:   "Небо осыпалось звёздами. Одни видят в этом дурное знамение, другие — повод для науки.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era <= EraMedieval && c.Treasury >= 30 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Устроить ночь наблюдений (−30 казны, наука, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 30
					e.applyLoyaltyShift(c, map[string]float64{"clergy": -3}, 1)
					if c.Research != "" {
						c.ResearchPoints += 8
					}
					c.LaughPoints += 8
				},
			},
			{
				Text: "Объявить знамением (духовенство +, крестьяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5, "peasants": 3}, 1)
				},
			},
		},
	},
	{
		ID: "talking_cow", Title: "Говорящая корова",
		Text:   "Пастух клянётся: его корова заговорила человеческим голосом и предсказала дождь.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return (resourceQuantity(c, "wheat") >= 50 || resourceQuantity(c, "wool") >= 30) && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Объявить корову святой (духовенство +, крестьяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5, "peasants": 5}, 1)
					c.LaughPoints += 10
					e.StartMeme(c.ID, "potato_cult")
				},
			},
			{
				Text: "Продавать билеты (+40 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 40
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 3}, 1)
					c.LaughPoints += 6
				},
			},
			{
				Text: "Устроить пир (крестьяне −, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": -3}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "talent_contest", Title: "Конкурс талантов",
		Text:   "На площади объявился распорядитель, который обещает найти самых талантливых певцов и плясунов.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 40 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Провести конкурс (−40 казны, горожане +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 4}, 1)
					c.LaughPoints += 8
				},
			},
			{
				Text: "Отменить (дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2}, 1)
				},
			},
		},
	},
	{
		ID: "foreign_merchants", Title: "Заморские купцы",
		Text:   "В город прибыли чужеземные купцы с диковинными товарами. Местные торговцы смотрят косо.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && len(c.Estates) > 0 && e.EstateLoyalty(c, "burghers") < 65
		},
		Options: []DilemmaOption{
			{
				Text: "Открыть рынок (+30 казны, горожане +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 30
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 6}, 1)
					e.scheduleEcho(c, "trade_boom", 35)
				},
			},
			{
				Text: "Ограничить (дворяне +, горожане −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 4, "burghers": -4}, 1)
				},
			},
			{
				Text: "Обложить пошлиной (+60 казны, горожане −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 60
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -2}, 1)
				},
			},
		},
	},
	{
		ID: "silk_road", Title: "Караван с диковинами",
		Text:   "Из дальних земель пришёл караван: чай, вино и шёлка на любой вкус. Купцы просят поддержки.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraAntiquity && c.Treasury >= 70 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Купить диковины (−70 казны, чай и вино, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 70
					addResource(c, "tea", 15)
					addResource(c, "wine", 10)
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 4}, 1)
					c.LaughPoints += 5
				},
			},
			{
				Text: "Отобрать товар (+30 казны, купцы −, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 30
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -4}, 1)
					c.LaughPoints += 3
				},
			},
			{
				Text: "Проводить караван (−30 казны, торговля впереди)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 30
					e.scheduleEcho(c, "trade_boom", 30)
				},
			},
		},
	},
	{
		ID: "printing_boom", Title: "Печатный станок",
		Text:   "В подвале дома нашлась типография. Книги выходят быстрее, чем писцы успевают их запрещать.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraMedieval && c.Treasury >= 40 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Печатать книги (−40 казны, наука, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					if c.Research != "" {
						c.ResearchPoints += 20
					}
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 3}, 1)
					c.LaughPoints += 5
				},
			},
			{
				Text: "Ввести цензуру (духовенство +, дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 6, "nobility": 3}, 1)
					c.LaughPoints += 2
				},
			},
			{
				Text: "Пустить памфлеты (горожане +, дворяне −, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 5, "nobility": -3}, 1)
					c.LaughPoints += 6
				},
			},
		},
	},
	{
		ID: "coffee_house", Title: "Кофейни и сплетни",
		Text:   "В городе открылась кофейня: там спорят о политике, науке и ценах на перец.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraEarlyModern && c.Treasury >= 30 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Открыть кофейни (−30 казны, горожане +, наука, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 30
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 5}, 1)
					if c.Research != "" {
						c.ResearchPoints += 15
					}
					c.LaughPoints += 4
				},
			},
			{
				Text: "Закрыть (духовенство +, горожане −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 4, "burghers": -3}, 1)
				},
			},
		},
	},
	{
		ID: "naval_glory", Title: "Флотская слава",
		Text:   "Капитан дальнего плавания предлагает построить флот и напомнить соседям, кто хозяин на море.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 80 && e.hasCoastalTile(c.ID) && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Построить флот (−80 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 80
					c.LaughPoints += 6
					e.scheduleEcho(c, "naval_trade", 40)
				},
			},
			{
				Text: "Обойтись береговой стражей (дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2}, 1)
				},
			},
		},
	},
	{
		ID: "pirate_attack", Title: "Пираты у берегов",
		Text:   "Бородатый капитан прислал письмо: либо выкуп, либо его молодцы сами возьмут что захотят.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 60 && e.hasCoastalTile(c.ID) && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Заплатить пиратам (−60 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 60
					c.LaughPoints += 2
				},
			},
			{
				Text: "Дать бой (исход зависит от удачи)",
				Apply: func(e *Engine, c *Country) {
					if e.randIntn(100) < 60 {
						c.Treasury += 30
						c.LaughPoints += 8
						adjustPopulation(c, 2)
					} else {
						adjustPopulation(c, -10)
						c.LaughPoints += 2
						e.applyLoyaltyShift(c, map[string]float64{"workers": -3}, 1)
					}
				},
			},
			{
				Text: "Нанять пиратов (дворяне −, +20 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 20
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -4}, 1)
					c.LaughPoints += 10
				},
			},
		},
	},
	// ---------- Наука, культура и вера ----------
	{
		ID: "poet_patron", Title: "Поэт просит покровительства",
		Text:   "Кудрявый стихотворец читает оду на площади и намекает, что за кров и стол прославит страну в веках.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraAntiquity && c.Treasury >= 50 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Стать покровителем (−50 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 50
					c.LaughPoints += 12
					e.scheduleEcho(c, "poem_fame", 35)
				},
			},
			{
				Text: "Отказать (духовенство +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 3}, 1)
					c.LaughPoints += 1
				},
			},
		},
	},
	{
		ID: "university_land", Title: "Университет просит земли",
		Text:   "Совет учёных мужей просит участок под университет: обещают учить лекарей, звездочётов и чиновников.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraMedieval && c.Treasury >= 90 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Дать земли (−90 казны, наука, горожане +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 90
					if c.Research != "" {
						c.ResearchPoints += 25
					}
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 5}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Отказать (духовенство +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 4, "burghers": -2}, 1)
				},
			},
		},
	},
	{
		ID: "witch_trial", Title: "Суд над ведьмой",
		Text:   "Соседи обвиняют старуху в порче коровы. Судья уже приготовил костёр, а горожане — места получше.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era <= EraEarlyModern && len(c.Estates) > 0 && e.EstateLoyalty(c, "clergy") < 70
		},
		Options: []DilemmaOption{
			{
				Text: "Сжечь ведьму (духовенство +, крестьяне −, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 8, "peasants": -5}, 1)
					c.LaughPoints += 3
				},
			},
			{
				Text: "Оправдать (духовенство −, горожане +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": -4, "burghers": 4}, 1)
					c.LaughPoints += 5
				},
			},
			{
				Text: "Устроить представление (+30 казны, смех +, духовенство −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 30
					e.applyLoyaltyShift(c, map[string]float64{"clergy": -3}, 1)
					c.LaughPoints += 8
				},
			},
		},
	},
	{
		ID: "tax_farming", Title: "Откупщики предлагают сделку",
		Text:   "Богатые откупщики готовы сразу засыпать казну золотом, если им отдадут сбор податей с целой области.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 150 && len(c.Estates) > 0 && e.EstateLoyalty(c, "peasants") > 25
		},
		Options: []DilemmaOption{
			{
				Text: "Продать откуп (+90 казны, крестьяне −, горожане −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 90
					e.applyLoyaltyShift(c, map[string]float64{"peasants": -6, "burghers": -3}, 1)
					e.scheduleEcho(c, "tax_revolt", 45)
				},
			},
			{
				Text: "Отказаться (крестьяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 3}, 1)
				},
			},
		},
	},
	{
		ID: "harvest_festival", Title: "Праздник урожая",
		Text:   "Амбары полны. Крестьяне предлагают устроить праздник урожая на всю страну.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "wheat") >= 150 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Устроить пир (−40 пшеницы, все сословия +, смех +)",
				Apply: func(e *Engine, c *Country) {
					spendResource(c, "wheat", 40)
					e.applyLoyaltyShift(c, allEstatesShift(3), 1)
					c.LaughPoints += 8
				},
			},
			{
				Text: "Продать зерно (+60 казны, крестьяне −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 60
					e.applyLoyaltyShift(c, map[string]float64{"peasants": -2}, 1)
				},
			},
		},
	},
	{
		ID: "wine_tasting", Title: "Дегустация молодого вина",
		Text:   "Виноделы принесли первую бочку молодого вина: просят устроить дегустацию для знати и народа.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "wine") >= 10 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Устроить дегустацию (−10 вина, все сословия +, смех +)",
				Apply: func(e *Engine, c *Country) {
					spendResource(c, "wine", 10)
					e.applyLoyaltyShift(c, allEstatesShift(2), 1)
					c.LaughPoints += 8
					e.scheduleEcho(c, "good_harvest", 40)
				},
			},
			{
				Text: "Продать вино (+50 казны)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 50
				},
			},
		},
	},
	{
		ID: "fish_nets", Title: "Рыбаки просят сети",
		Text:   "Рыбацкая артель жалуется, что старые сети совсем прохудились, и просит помочь с новыми.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 50 && e.hasCoastalTile(c.ID) && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Купить сети (−50 казны, рыба +15, крестьяне +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 50
					addResource(c, "fish", 15)
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 4}, 1)
				},
			},
			{
				Text: "Отказать (горожане +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 2}, 1)
				},
			},
		},
	},
	{
		ID: "cloth_fashion", Title: "Мода на новое платье",
		Text:   "Городские щёголи решили, что прошлогодние наряды носить неприлично, и скупают все ткани.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "cloth") >= 20 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Поддержать моду (горожане +, одежда +10, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 5}, 1)
					addResource(c, "clothes", 10)
					c.LaughPoints += 5
					e.scheduleEcho(c, "trade_boom", 30)
				},
			},
			{
				Text: "Запретить роскошь (духовенство +, горожане −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 4, "burghers": -3}, 1)
				},
			},
		},
	},
	{
		ID: "salt_riot", Title: "Соляной бунт",
		Text:   "Соли на складах не осталось, а цена на неё взлетела. Народ у соляных лавок волнуется.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && resourceQuantity(c, "salt") < 5 && c.Treasury >= 40 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Снизить цену (−40 казны, крестьяне +, рабочие +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 6, "workers": 4}, 1)
				},
			},
			{
				Text: "Навести порядок (рабочие −, дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": -5, "nobility": 4}, 1)
				},
			},
		},
	},
	{
		ID: "school_for_all", Title: "Школа для всех",
		Text:   "Учителя предлагают открыть бесплатную школу для детей горожан и крестьян.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 100 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Открыть школы (−100 казны, наука, горожане +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 100
					if c.Research != "" {
						c.ResearchPoints += 20
					}
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 4}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Отложить (дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2}, 1)
				},
			},
		},
	},
	{
		ID: "steam_accident", Title: "Взрыв на заводе",
		Text:   "На заводе рванул паровой котёл. Рабочие требуют ответа, хозяева — замять дело.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraIndustrial && c.Treasury >= 80 && len(c.Estates) > 0 &&
				(e.countBuildings(c.ID, "steel_mill") > 0 || e.countBuildings(c.ID, "machine_works") > 0)
		},
		Options: []DilemmaOption{
			{
				Text: "Выплатить компенсации (−80 казны, рабочие +, предприниматели −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 80
					e.applyLoyaltyShift(c, map[string]float64{"workers": 7, "capitalists": -4}, 1)
				},
			},
			{
				Text: "Скрыть правду (рабочие −, предприниматели +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": -6, "capitalists": 4}, 1)
					c.LaughPoints += 2
				},
			},
			{
				Text: "Провести расследование (−40 казны, рабочие +, наука)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, map[string]float64{"workers": 3}, 1)
					if c.Research != "" {
						c.ResearchPoints += 10
					}
				},
			},
		},
	},
	// ---------- Большие городские и военные сюжеты ----------
	{
		ID: "city_fire", Title: "Большой пожар в городе",
		Text:   "Полгорода выгорело дотла. Погорельцы просят помочь, а купцы прикидывают, где строить заново.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 70 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Отстроить заново (−70 казны, горожане +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 70
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 6}, 1)
					c.LaughPoints += 3
				},
			},
			{
				Text: "Оставить как есть (горожане −, население −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -6}, 1)
					adjustPopulation(c, -15)
				},
			},
			{
				Text: "Найти виновных и прославиться (смех +, горожане −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -2}, 1)
					c.LaughPoints += 5
				},
			},
		},
	},
	{
		ID: "railway_race", Title: "Железная дорога",
		Text:   "Инженеры предлагают проложить первую железную дорогу. Паровоз пыхтит, акционеры потирают руки.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraIndustrial && c.Treasury >= 150 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Строить железную дорогу (−150 казны, предприниматели +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 150
					e.applyLoyaltyShift(c, map[string]float64{"capitalists": 8, "workers": 4}, 1)
					c.LaughPoints += 8
					e.scheduleEcho(c, "railway_boom", 50)
				},
			},
			{
				Text: "Отложить (дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 3}, 1)
				},
			},
		},
	},
	{
		ID: "museum_offer", Title: "Коллекционер предлагает музей",
		Text:   "Седой коллекционер готов продать собрание древностей для первого музея страны.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return (c.LaughPoints >= 50 || c.Era >= EraAntiquity) && c.Treasury >= 100 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Купить коллекцию (−100 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 100
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 4}, 1)
					c.LaughPoints += 12
					e.scheduleEcho(c, "museum_glory", 45)
				},
			},
			{
				Text: "Отказаться (дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2}, 1)
				},
			},
		},
	},
	{
		ID: "street_theatre", Title: "Уличный театр",
		Text:   "Бродячие актёры просят разрешения ставить пьесы на площади. В их репертуаре есть и про власть имущих.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraAntiquity && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Разрешить театр (смех +, рабочие +, духовенство −)",
				Apply: func(e *Engine, c *Country) {
					c.LaughPoints += 8
					e.applyLoyaltyShift(c, map[string]float64{"workers": 3, "clergy": -3}, 1)
				},
			},
			{
				Text: "Запретить (духовенство +, рабочие −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 4, "workers": -2}, 1)
				},
			},
		},
	},
	{
		ID: "carnival", Title: "Карнавал",
		Text:   "Пивовары и скоморохи предлагают устроить карнавал с песнями, плясками и реками пива.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "beer") >= 10 && c.Treasury >= 30 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Устроить карнавал (−10 пива, −30 казны, все +, смех +)",
				Apply: func(e *Engine, c *Country) {
					spendResource(c, "beer", 10)
					c.Treasury -= 30
					e.applyLoyaltyShift(c, allEstatesShift(2), 1)
					c.LaughPoints += 12
				},
			},
			{
				Text: "Отменить (духовенство +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 3}, 1)
				},
			},
		},
	},
	{
		ID: "joke_competition", Title: "Конкурс народной шутки",
		Text:   "В стране уже ходят анекдоты про правительство. Шутники предлагают провести официальный конкурс.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.LaughPoints >= 30 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Провести конкурс шуток (смех +)",
				Apply: func(e *Engine, c *Country) {
					c.LaughPoints += 10
					e.scheduleEcho(c, "poem_fame", 30)
				},
			},
			{
				Text: "Не до шуток (дворяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2}, 1)
				},
			},
		},
	},
	{
		ID: "general_ambition", Title: "Генерал рвётся к власти",
		Text:   "Популярный военачальник всё чаще появляется на приёмах в парадном мундире и раздаёт обещания.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && len(c.Estates) > 0 && e.EstateLoyalty(c, "nobility") < 50
		},
		Options: []DilemmaOption{
			{
				Text: "Повысить генерала (дворяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 6}, 1)
					c.LaughPoints += 3
				},
			},
			{
				Text: "Отправить в отставку (дворяне −, рабочие +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -5, "workers": 4}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Сослать подальше (смех +, дворяне −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -6}, 1)
					c.LaughPoints += 5
				},
			},
		},
	},
	{
		ID: "workers_delegation", Title: "Рабочие пришли к правителю",
		Text:   "Делегация мастеровых принесла список требований: сократить день, поднять плату, открыть больницу.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 60 && len(c.Estates) > 0 && e.EstateLoyalty(c, "workers") < 50
		},
		Options: []DilemmaOption{
			{
				Text: "Принять требования (−60 казны, рабочие +, предприниматели −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 60
					e.applyLoyaltyShift(c, map[string]float64{"workers": 8, "capitalists": -4}, 1)
				},
			},
			{
				Text: "Арестовать зачинщиков (рабочие −, предприниматели +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": -7, "capitalists": 3}, 1)
				},
			},
			{
				Text: "Выслушать и пообещать (рабочие +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": 3}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "church_land_sale", Title: "Церковь продаёт земли",
		Text:   "Монастыри обеднели и готовы продать часть угодий. Дворяне уже присматриваются к лучшим лугам.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 100 && len(c.Estates) > 0 && e.EstateLoyalty(c, "clergy") < 60
		},
		Options: []DilemmaOption{
			{
				Text: "Купить земли (−100 казны, дворяне +, духовенство +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 100
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 5, "clergy": 4}, 1)
					e.scheduleEcho(c, "noble_gratitude", 35)
				},
			},
			{
				Text: "Отказаться (духовенство −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": -3}, 1)
				},
			},
		},
	},
	{
		ID: "foreign_princess", Title: "Заграничная принцесса",
		Text:   "Из-за моря прибыла знатная невеста с богатым приданым. Двор ждёт решения правителя.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return (c.Government == "monarchy" || c.Government == "theocracy") && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Сыграть свадьбу (+80 казны, дворяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 80
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 5}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Отказать (дворяне −, крестьяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": -3, "peasants": 3}, 1)
				},
			},
		},
	},
	{
		ID: "oligarch_ultimatum", Title: "Олигархи ставят ультиматум",
		Text:   "Богатейшие семейства требуют новых льгот, намекая, что казна пуста без их займов.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return (c.Government == "oligarchy" || c.Government == "republic") &&
				len(c.Estates) > 0 && e.EstateLoyalty(c, "capitalists") < 55
		},
		Options: []DilemmaOption{
			{
				Text: "Уступить олигархам (предприниматели +, рабочие −, дворяне −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"capitalists": 8, "workers": -5, "nobility": -3}, 1)
				},
			},
			{
				Text: "Проявить твёрдость (предприниматели −, рабочие +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"capitalists": -7, "workers": 5}, 1)
					c.LaughPoints += 4
				},
			},
		},
	},
	{
		ID: "peasant_song", Title: "Народная песня",
		Text:   "По деревням пошла новая песня о тяжёлой доле и добром царе. Мелодия уж очень запоминается.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return len(c.Estates) > 0 && e.EstateLoyalty(c, "peasants") < 55
		},
		Options: []DilemmaOption{
			{
				Text: "Выучить народную песню (крестьяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 5}, 1)
					c.LaughPoints += 10
				},
			},
			{
				Text: "Запретить песню (дворяне +, крестьяне −)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 3, "peasants": -3}, 1)
				},
			},
		},
	},
	{
		ID: "dragon_bone", Title: "Кости дракона",
		Text:   "Пахари выкопали огромные кости неизвестного зверя. Учёные спорят, церковь хмурится, народ дивится.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era <= EraMedieval && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Продать кости (+90 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 90
					c.LaughPoints += 5
				},
			},
			{
				Text: "Хранить как реликвию (духовенство +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5}, 1)
					c.LaughPoints += 7
				},
			},
			{
				Text: "Смолоть на лекарства (лекарства +10, смех +)",
				Apply: func(e *Engine, c *Country) {
					addResource(c, "medicine", 10)
					c.LaughPoints += 4
				},
			},
		},
	},
	{
		ID: "shooting_star", Title: "Падающая звезда",
		Text:   "Ясной ночью над страной пронеслась яркая звезда. Все загадывают желания, а учёные просят денег на обсерваторию.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 40 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Построить обсерваторию (−40 казны, наука, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					if c.Research != "" {
						c.ResearchPoints += 12
					}
					c.LaughPoints += 4
				},
			},
			{
				Text: "Просто загадать желание (смех +)",
				Apply: func(e *Engine, c *Country) {
					c.LaughPoints += 5
				},
			},
		},
	},
	{
		ID: "crop_circles", Title: "Круги на полях",
		Text:   "На пшеничном поле появились загадочные круги. Соседи говорят о проделках духов, крестьяне — о знамении.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "wheat") >= 80 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Изучить круги (наука, смех +)",
				Apply: func(e *Engine, c *Country) {
					if c.Research != "" {
						c.ResearchPoints += 10
					}
					c.LaughPoints += 8
				},
			},
			{
				Text: "Объявить знамением (духовенство +, крестьяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5, "peasants": 5}, 1)
					c.LaughPoints += 6
				},
			},
			{
				Text: "Просто убрать урожай (+20 пшеницы, смех +)",
				Apply: func(e *Engine, c *Country) {
					addResource(c, "wheat", 20)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "moving_statue", Title: "Ожившая статуя",
		Text:   "Горожане уверяют, что статуя на площади по ночам меняет позу. К ней уже потянулись паломники.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraAntiquity && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Устроить паломничество (+30 казны, смех +, духовенство +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 30
					c.LaughPoints += 10
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 5}, 1)
				},
			},
			{
				Text: "Не обращать внимания (наука чуть-чуть)",
				Apply: func(e *Engine, c *Country) {
					if c.Research != "" {
						c.ResearchPoints += 5
					}
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "time_capsule", Title: "Капсула времени",
		Text:   "Городские власти предлагают заложить в фундамент ратуши капсулу с посланием потомкам.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraIndustrial && c.Treasury >= 30 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Заложить капсулу (−30 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 30
					c.LaughPoints += 10
					e.scheduleEcho(c, "museum_glory", 40)
				},
			},
			{
				Text: "Продать место в капсуле (+50 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 50
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "foreign_doctor", Title: "Заморский лекарь",
		Text:   "Из дальних стран приехал лекарь с чудодейственными снадобьями и странными приборами.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 50 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Нанять лекаря (−50 казны, население +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 50
					adjustPopulation(c, 15)
					c.LaughPoints += 5
					e.scheduleEcho(c, "foreign_doctor", 40)
				},
			},
			{
				Text: "Отказать (духовенство +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 3}, 1)
				},
			},
		},
	},
	{
		ID: "goose_exchange", Title: "Гусиная биржа",
		Text:   "Купцы открывают биржу, где торгуют гусями, перьями и видами на урожай. Гуси пока не в курсе, но уже дорожают.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 70 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Разрешить биржу (+60 казны, купцы +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 60
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 5, "capitalists": 3}, 1)
					c.LaughPoints += 6
					e.scheduleEcho(c, "trade_boom", 40)
				},
			},
			{
				Text: "Обложить гусиной пошлиной (+40 казны, купцы −, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 40
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -3}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Запретить (дворяне +, купцы −, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 4, "burghers": -4}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "wheat_futures", Title: "Фьючерсы на гречку",
		Text:   "Биржевые воротилы предлагают торговать будущим урожаем гречки. Прошлый урожай, по слухам, уже продан дважды.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 120 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Сыграть на повышение (+120 казны, купцы −, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 120
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -4}, 1)
					c.LaughPoints += 5
					e.scheduleEcho(c, "wheat_bubble", 45)
				},
			},
			{
				Text: "Разрешить, но взять долю (+50 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 50
					c.LaughPoints += 3
					e.scheduleEcho(c, "trade_boom", 40)
				},
			},
			{
				Text: "Запретить спекуляции (купцы −, крестьяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -4, "peasants": 5}, 1)
				},
			},
		},
	},
	{
		ID: "counterfeit_coins", Title: "Фальшивые пятаки",
		Text:   "В подвале ратуши нашли станок для чеканки монет с профилем правителя, но чужим носом. Мастер уверяет: нос — для красоты.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 60 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Объявить новые деньги курсом выше (+100 казны, купцы −, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 100
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -4}, 1)
					c.LaughPoints += 6
				},
			},
			{
				Text: "Свалить всё на соседей (+30 казны, дворяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 30
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 3}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Казнить фальшивомонетчиков (горожане +, рабочие +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 4, "workers": 3}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "tax_the_air", Title: "Налог на воздух",
		Text:   "Молодые чиновники предлагают обложить налогом воздух: он есть у всех, а платить никто не привык. Ведомство уже готовит 47 форм.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 80 && len(c.Estates) > 0 && c.Era >= EraBronze
		},
		Options: []DilemmaOption{
			{
				Text: "Ввести налог (+110 казны, все сословия −, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 110
					e.applyLoyaltyShift(c, allEstatesShift(-3), 1)
					c.LaughPoints += 8
				},
			},
			{
				Text: "Обложить только казённые учреждения (+30 казны, смех +)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 30
					c.LaughPoints += 5
				},
			},
			{
				Text: "Отправить чиновника считать облака (дворяне +, смех +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 3}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "joint_stock_all", Title: "Акционерное общество «Всё включено»",
		Text:   "Купцы принесли проспект общества по добыче всего сразу. В графе «где» честно написано: «мы не знаем, но точно есть».",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 120 && len(c.Estates) > 0 && c.Era >= EraAntiquity
		},
		Options: []DilemmaOption{
			{
				Text: "Купить акций на 100 казны (купцы +, смех +)",
				Apply: func(e *Engine, c *Country) {
					if c.Treasury >= 100 {
						c.Treasury -= 100
					}
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 4, "capitalists": 3}, 1)
					c.LaughPoints += 5
					e.scheduleEcho(c, "share_dividends", 45)
				},
			},
			{
				Text: "Продать госдолю (+80 казны, купцы −)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 80
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -3}, 1)
				},
			},
			{
				Text: "Запретить как аферу (купцы −, крестьяне +)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -4, "peasants": 4}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "grain_contract", Title: "Госзаказ на каравай",
		Text:   "Интенданты просят закупить пшеницу для ополчения с наценкой за срочность. Ополчение обещает съесть её до последней крошки и не жаловаться на привар.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "wheat") >= 120 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Продать 100 пшеницы интендантам (+казны по 125% цены, смех +)",
				Apply: func(e *Engine, c *Country) {
					price := e.PriceOf("wheat")
					if price <= 0 {
						price = ResourcePrice("wheat")
					}
					if resourceQuantity(c, "wheat") >= 100 {
						spendResource(c, "wheat", 100)
						c.Treasury += 100 * price * 1.25
					}
					c.LaughPoints += 4
				},
			},
			{
				Text: "Придержать до лучших времён (крестьяне +4, смех +1)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 4}, 1)
					c.LaughPoints += 1
				},
			},
		},
	},
	{
		ID: "timber_contract", Title: "Казённая стройка",
		Text:   "Подрядчики просят продать казне лес на новый мост через ручей. Мост обещают назвать в вашу честь — правда, ещё не решили, в чью именно.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return resourceQuantity(c, "wood") >= 100 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Продать 80 дерева казне (+казны по 120% цены, смех +)",
				Apply: func(e *Engine, c *Country) {
					price := e.PriceOf("wood")
					if price <= 0 {
						price = ResourcePrice("wood")
					}
					if resourceQuantity(c, "wood") >= 80 {
						spendResource(c, "wood", 80)
						c.Treasury += 80 * price * 1.2
					}
					c.LaughPoints += 4
				},
			},
			{
				Text: "Пусть строят из того, что есть (купцы −3, смех +1)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -3}, 1)
					c.LaughPoints += 1
				},
			},
		},
	},
	{
		ID: "iron_contract", Title: "Рельсы к празднику",
		Text:   "Кузнецы предлагают сдать железо на нужды армии по выгодной цене. Генералы уже рисуют новые каски и спорят, какого цвета будут перья.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && resourceQuantity(c, "iron") >= 60 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Продать 50 железа армии (+казны по 125% цены, дворяне +3, смех +)",
				Apply: func(e *Engine, c *Country) {
					price := e.PriceOf("iron")
					if price <= 0 {
						price = ResourcePrice("iron")
					}
					if resourceQuantity(c, "iron") >= 50 {
						spendResource(c, "iron", 50)
						c.Treasury += 50 * price * 1.25
					}
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 3}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Обойдутся старыми касками (купцы −3, смех +2)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -3}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "tax_amnesty", Title: "Налоговая амнистия",
		Text:   "Купцы готовы добровольно доплатить старые недоимки, если им простят пени и страшные сны про ревизора.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 80 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Объявить амнистию (+80 казны, купцы +6, смех +2)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 80
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 6}, 1)
					c.LaughPoints += 2
				},
			},
			{
				Text: "Устроить показательный суд (+30 казны, купцы −4, рабочие +3, смех +5)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 30
					e.applyLoyaltyShift(c, map[string]float64{"burghers": -4, "workers": 3}, 1)
					c.LaughPoints += 5
				},
			},
		},
	},
	{
		ID: "wheel_patent", Title: "Патент на колесо",
		Text:   "Изобретатели принесли круглый чертёж и просят патент. Юристы уже спорят, можно ли запатентовать то, что катится само.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && c.Treasury >= 80 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Запатентовать колесо (+60 казны, купцы +3, смех +4)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 60
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 3}, 1)
					c.LaughPoints += 4
				},
			},
			{
				Text: "Объявить колесо всеобщим достоянием (рабочие +3, смех +6)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": 3}, 1)
					c.LaughPoints += 6
				},
			},
		},
	},
	{
		ID: "public_wonder", Title: "Всенародная стройка",
		Text:   "Горожане предлагают всем миром скинуться на великое чудо. Архитектор обещает, что оно точно поместится и почти не упадёт.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 180 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Скинуться на чудо (−60 казны, рабочие +3, купцы +3, смех +8)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 60
					e.applyLoyaltyShift(c, map[string]float64{"workers": 3, "burghers": 3}, 1)
					c.LaughPoints += 8
				},
			},
			{
				Text: "Пусть строят в другой раз (крестьяне +2, смех +2)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 2}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "cucumber_spa", Title: "Огуречный спа",
		Text:   "Предприимчивые горожане предлагают открыть спа на огуречных компрессах. Огурцы уже завезли, клиентов пока нет.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraBronze && resourceQuantity(c, "wheat") >= 80 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Открыть спа (−40 пшеницы, +35 казны, все сословия +2, смех +5)",
				Apply: func(e *Engine, c *Country) {
					spendResource(c, "wheat", 40)
					c.Treasury += 35
					e.applyLoyaltyShift(c, allEstatesShift(2), 1)
					c.LaughPoints += 5
				},
			},
			{
				Text: "Оставить огурцы на грядках (+10 пшеницы, крестьяне +3, смех +2)",
				Apply: func(e *Engine, c *Country) {
					addResource(c, "wheat", 10)
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 3}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "goose_orchestra", Title: "Гусиный оркестр",
		Text:   "Дирижёр утверждает, что гусиное гоготание складывается в симфонию. Гуси утверждают, что они просто гуси.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 60 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Профинансировать оркестр (−40 казны, все сословия +3, смех +8)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, allEstatesShift(3), 1)
					c.LaughPoints += 8
				},
			},
			{
				Text: "Обойтись свистом (крестьяне +1, смех +2)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 1}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "accidental_telephone", Title: "Случайный телефон",
		Text:   "Мастер случайно собрал аппарат, по которому слышно соседнюю страну. Соседняя страна просит передать, чтобы перестали дышать в трубку.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraIndustrial && c.Treasury >= 90 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Внедрить (−50 казны, +40 очков абсурда, смех +10)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 50
					c.InventionPoints += 40
					c.LaughPoints += 10
				},
			},
			{
				Text: "Запретить как колдовство (духовенство +4, смех +2)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"clergy": 4}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "cheese_tax", Title: "Сырная пошлина",
		Text:   "Купец привёз диковинный сыр и предлагает обложить его пошлиной. Сыр пока не согласен, но запах у него решительный.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Era >= EraMedieval && c.Treasury >= 100 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Ввести пошлину (+70 казны, крестьяне −2, смех +3)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 70
					e.applyLoyaltyShift(c, map[string]float64{"peasants": -2}, 1)
					c.LaughPoints += 3
				},
			},
			{
				Text: "Отменить пошлину (купцы +3, смех +3)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"burghers": 3}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "marriage_alliance", Title: "Династическая свадьба",
		Text:   "Сваха уже расписала церемонию на три дня вперёд, а гусиный пирог заказан в двух экземплярах. Осталось решить, гулять так гулять или тихо расписаться в приёмной.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 120 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Сыграть свадьбу с размахом (−80 казны, все сословия +2, смех +8)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 80
					e.applyLoyaltyShift(c, allEstatesShift(2), 1)
					c.LaughPoints += 8
				},
			},
			{
				Text: "Тихо расписаться и сэкономить (дворяне +2, смех +2)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "vassal_feast", Title: "Пир у вассала",
		Text:   "Вассал прислал приглашение на пир в честь очередной годовщины присяги. В письме отдельно уточняется, что гусь уже на вертеле и обратно не полетит.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return len(e.vassalsOf(c.ID)) > 0 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Принять дань и накрыть стол (−40 казны, все сословия +2, смех +6)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, allEstatesShift(2), 1)
					c.LaughPoints += 6
				},
			},
			{
				Text: "Забрать всё в казну, пир отменить (+50 казны, рабочие −2, смех +3)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury += 50
					e.applyLoyaltyShift(c, map[string]float64{"workers": -2}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "congress_bribe", Title: "Кулуарная агитация",
		Text:   "Делегаты Великого конгресса намекают, что неплохо бы поставить на стол чай с печеньем. Печенье, по их словам, решает исход голосования лучше любых аргументов.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return e.Congress != nil && c.Treasury >= 60 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Проставить чай и печенье (−60 казны, все сословия +1, смех +6)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 60
					e.applyLoyaltyShift(c, allEstatesShift(1), 1)
					c.LaughPoints += 6
				},
			},
			{
				Text: "Ограничиться честным словом (дворяне +2, смех +2)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2}, 1)
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "goose_referendum", Title: "Гусиный референдум",
		Text:   "Горожане требуют всенародного голосования по вопросу: считать ли гуся официальным символом страны или сначала спросить у самих гусей. Гуси пока воздерживаются.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return c.Treasury >= 50 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Провести референдум (−30 казны, все сословия +2, смех +10)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 30
					e.applyLoyaltyShift(c, allEstatesShift(2), 1)
					c.LaughPoints += 10
				},
			},
			{
				Text: "Отложить до следующего гуся (смех +2)",
				Apply: func(e *Engine, c *Country) {
					c.LaughPoints += 2
				},
			},
		},
	},
	{
		ID: "city_mayor_election", Title: "Выборы градоначальника",
		Text:   "Мэр города обещает починить всё сразу: мостовую, крышу ратуши и отношения с соседями. Бюджет обещаний уже превысил казну в три раза, но звучит убедительно.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return e.countryHasCity(c) && c.Treasury >= 40 && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Устроить выборы с гусями (−40 казны, все сословия +2, смех +8)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 40
					e.applyLoyaltyShift(c, allEstatesShift(2), 1)
					c.LaughPoints += 8
				},
			},
			{
				Text: "Назначить мэра из знати (дворяне +2, купцы +1, смех +3)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"nobility": 2, "burghers": 1}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
	{
		ID: "city_estate_dispute", Title: "Спор сословий на площади",
		Text:   "Купцы, рабочие и крестьяне собрались на главной площади и спорят, чей вклад в процветание города больше. Стража делает вид, что охраняет порядок, а не слушает.",
		Chance: 2,
		Trigger: func(e *Engine, c *Country) bool {
			return e.countryHasCity(c) && len(c.Estates) > 0
		},
		Options: []DilemmaOption{
			{
				Text: "Помирить всех пирогом (−30 казны, все сословия +1, смех +6)",
				Apply: func(e *Engine, c *Country) {
					c.Treasury -= 30
					e.applyLoyaltyShift(c, allEstatesShift(1), 1)
					c.LaughPoints += 6
				},
			},
			{
				Text: "Поддержать рабочих и купцов (рабочие +2, купцы +2, смех +3)",
				Apply: func(e *Engine, c *Country) {
					e.applyLoyaltyShift(c, map[string]float64{"workers": 2, "burghers": 2}, 1)
					c.LaughPoints += 3
				},
			},
		},
	},
}

// allEstatesShift — одинаковый сдвиг лояльности для всех сословий.
func allEstatesShift(delta float64) map[string]float64 {
	shifts := make(map[string]float64)
	for _, est := range mustEstatesData().Estates {
		shifts[est.ID] = delta
	}
	return shifts
}

// hasCoastalTile — есть ли у страны гекс на берегу моря.
func (e *Engine) hasCoastalTile(countryID string) bool {
	if e.World == nil {
		return false
	}
	for _, tile := range e.World.TilesByOwner(countryID) {
		if e.World.IsCoastal(tile) {
			return true
		}
	}
	return false
}

func lookupDilemmaDef(id string) (DilemmaDef, bool) {
	for _, def := range dilemmaDefs {
		if def.ID == id {
			return def, true
		}
	}
	return DilemmaDef{}, false
}

// LookupDilemma возвращает описание дилеммы для интерфейса.
func LookupDilemma(id string) (DilemmaInfo, bool) {
	def, ok := lookupDilemmaDef(id)
	if !ok {
		return DilemmaInfo{}, false
	}
	info := DilemmaInfo{ID: def.ID, Title: def.Title, Text: def.Text}
	for _, opt := range def.Options {
		info.Options = append(info.Options, opt.Text)
	}
	return info, true
}

// ResolveDilemma применяет выбор игрока (или AI) и закрывает дилемму.
func (e *Engine) ResolveDilemma(countryID string, optionIndex int) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if country.PendingDilemma == "" {
		return errors.New("нет активной дилеммы")
	}
	def, ok := lookupDilemmaDef(country.PendingDilemma)
	if !ok {
		country.PendingDilemma = ""
		return errors.New("неизвестная дилемма")
	}
	if optionIndex < 0 || optionIndex >= len(def.Options) {
		return fmt.Errorf("неверный вариант ответа")
	}
	e.initEstates(country)
	opt := def.Options[optionIndex]
	opt.Apply(e, country)
	country.PendingDilemma = ""
	country.DilemmaCooldown = e.dilemmaCooldownForRules()
	e.addCountryChronicle(country, fmt.Sprintf("%s: в стране %s решили «%s»", def.Title, country.Name, opt.Text))
	return nil
}

// DilemmaCooldownDays — сколько дней после решения страна живёт без новых дилемм.
const DilemmaCooldownDays = 30

// dilemmaCooldownForRules — пауза между дилеммами с учётом нравов: на «Спокойной»
// (50%) вдвое дольше, на «Сложной» (150%) короче (0.37: раньше ставка резала
// только шанс, а частоту всё равно ограничивал 30-дневный кулдаун).
func (e *Engine) dilemmaCooldownForRules() int {
	rate := e.Rules.Normalized().DilemmaRate
	if rate <= 0 {
		rate = RateNormal
	}
	d := DilemmaCooldownDays * RateNormal / rate
	if d < 15 {
		d = 15
	}
	if d > 180 {
		d = 180
	}
	return d
}

// processDilemmas проверяет, не наступило ли время дилеммы. Игроку дилемма
// кладётся в PendingDilemma и ждёт выбора; ИИ решает сам (первый вариант).
func (e *Engine) processDilemmas(c *Country) {
	// Если игрок не выбран, ИИ выключен: дилеммы не разыгрываются,
	// чтобы тесты чистой экономики не зависели от случайных сюжетов.
	if e.PlayerCountry == "" {
		return
	}
	if c.DilemmaCooldown > 0 {
		c.DilemmaCooldown--
		return
	}
	if c.PendingDilemma != "" {
		return
	}
	dilemmaRate := e.Rules.Normalized().DilemmaRate
	for _, def := range dilemmaDefs {
		chance := def.Chance
		if dilemmaRate != RateNormal {
			chance = chance * dilemmaRate / RateNormal
			if chance < 1 {
				chance = 1
			}
			if chance > 100 {
				chance = 100
			}
		}
		roll := e.randIntn(100)
		if roll >= chance {
			continue
		}
		if !def.Trigger(e, c) {
			continue
		}
		if c.ID == e.PlayerCountry {
			c.PendingDilemma = def.ID
			e.addCountryChronicle(c, fmt.Sprintf("В стране %s ждут решения: «%s»", c.Name, def.Title))
			return
		}
		// ИИ выбирает первый вариант.
		opt := def.Options[0]
		e.initEstates(c)
		opt.Apply(e, c)
		c.DilemmaCooldown = e.dilemmaCooldownForRules()
		e.addCountryChronicle(c, fmt.Sprintf("%s: в стране %s решили «%s»", def.Title, c.Name, opt.Text))
		return
	}
}
