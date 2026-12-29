package simulation

import (
	"fmt"
	"math"
)

// Параметры «бурчания на кухнях» и соседских обид.
const (
	WearinessMax      = 100
	WearinessFreeDays = 10 // первые дни война ещё терпима
	AggressionMax     = 100
	ChatThreshold     = 30 // с какой наглости соседи создают чат
	ChatWarThreshold  = 60 // с какой наглости чат выходит во двор
	TributeDays       = 60
	GooseDays         = 30
)

// Tribute — дань квасом и пельменями: одна страна N дней платит другой долю дохода.
type Tribute struct {
	From     string  `json:"from"`
	To       string  `json:"to"`
	Daily    float64 `json:"daily"`
	DaysLeft int     `json:"days_left"`
}

// KitchenMoodLabel — словесная подпись «бурчания на кухнях».
func KitchenMoodLabel(w int) string {
	switch {
	case w < 20:
		return "Тихо. Даже кот доволен"
	case w < 40:
		return "На кухнях ворчат, но ещё по-доброму"
	case w < 60:
		return "Бабушки перешли на крик"
	case w < 80:
		return "У ратуши пахнет пирожками и назревающим бунтом"
	default:
		return "Народ достал вилы. Пока деревянные"
	}
}

// wearinessMult — штраф к производству и науке от бурчания (до −20%).
func wearinessMult(c *Country) float64 {
	if c == nil || c.WarWeariness <= 0 {
		return 1
	}
	w := c.WarWeariness
	if w > WearinessMax {
		w = WearinessMax
	}
	return 1 - 0.2*float64(w)/float64(WearinessMax)
}

// processKitchen обновляет бурчание, трофейного гуся, наглость и запускает
// кухонные события. Вызывается раз в тик для каждой страны.
func (e *Engine) processKitchen(c *Country) {
	if c == nil {
		return
	}
	// Трофейный гусь радует страну, пока не надоест.
	if c.GooseDays > 0 {
		c.GooseDays--
		c.LaughPoints++
		if c.GooseDays == 0 {
			e.addChronicle(fmt.Sprintf("Трофейный гусь страны %s улетел на юг. Дипломаты уверяют, что он вернётся с новостями", c.Name))
		}
	}

	// Наглость понемногу выветривается.
	if c.Aggression > 0 {
		c.Aggression = maxInt(0, c.Aggression-1)
	}

	enemies := e.enemyCountries(c.ID)
	if len(enemies) == 0 {
		if c.WarWeariness > 0 {
			c.WarWeariness = maxInt(0, c.WarWeariness-2)
		}
		for c.KitchenStage > 0 && c.WarWeariness < 20*c.KitchenStage {
			c.KitchenStage--
		}
		return
	}

	// Бурчание растёт: +1/день после 10-го дня войны, +1 если проигрываем,
	// +1 за каждую дополнительную войну.
	gain := 0
	for _, enemyID := range enemies {
		w := e.warBetween(c.ID, enemyID)
		if w == nil {
			continue
		}
		if e.Time-w.StartedAt >= WearinessFreeDays {
			gain++
		}
		if (w.Attacker == c.ID && w.Score <= -10) || (w.Defender == c.ID && w.Score >= 10) {
			gain++
		}
	}
	if len(enemies) > 1 {
		gain += len(enemies) - 1
	}
	if gain > 4 {
		gain = 4
	}
	c.WarWeariness = clampWeariness(c.WarWeariness + gain)

	// Пересечение порогов 20/40/60/80 — кухонное событие.
	for c.KitchenStage < 4 && c.WarWeariness >= 20*(c.KitchenStage+1) {
		c.KitchenStage++
		e.fireKitchenEvent(c)
	}
	// Спад ниже порога позволяет событию отыграть заново в следующую войну.
	for c.KitchenStage > 0 && c.WarWeariness < 20*c.KitchenStage {
		c.KitchenStage--
	}

	// Ультиматум игроку: «Поставить чайник» или «Арестовать зачинщиков».
	if c.ID == e.PlayerCountry && c.WarWeariness >= 80 && c.PendingDilemma == "" {
		c.PendingDilemma = "kitchen_ultimatum"
	}

	// Бунт на кухне: бурчание 80+ и низкое довольство.
	if c.WarWeariness >= 80 && e.PublicMood(c) <= 35 {
		e.startCrisis(c, "kitchen_revolt", 2)
	}
}

func clampWeariness(v int) int {
	if v < 0 {
		return 0
	}
	if v > WearinessMax {
		return WearinessMax
	}
	return v
}

// kitchenEvents — забавные события на порогах бурчания.
var kitchenEvents = []func(e *Engine, c *Country) string{
	func(e *Engine, c *Country) string {
		e.applyLoyaltyShift(c, map[string]float64{"peasants": -2, "workers": -2}, 1)
		c.LaughPoints += 2
		return fmt.Sprintf("Бабушки страны %s пикетируют ратушу: «Верните дефицит и мир!»", c.Name)
	},
	func(e *Engine, c *Country) string {
		for _, a := range e.CountryArmies(c.ID) {
			a.Morale = clampMorale(a.Morale - 5)
		}
		c.LaughPoints += 2
		return fmt.Sprintf("Кузнецы страны %s перешли на выпуск ложек и двуручных вилок", c.Name)
	},
	func(e *Engine, c *Country) string {
		loss := math.Min(c.Treasury*0.02, 10)
		if loss < 0 {
			loss = 0
		}
		c.Treasury -= loss
		c.LaughPoints += 1
		return fmt.Sprintf("Кот лавочника в стране %s лёг посреди дороги и требует сметану", c.Name)
	},
	func(e *Engine, c *Country) string {
		for _, a := range e.CountryArmies(c.ID) {
			a.Morale = clampMorale(a.Morale + 5)
		}
		c.LaughPoints += 1
		return fmt.Sprintf("Гармонь в стране %s признана стратегическим оружием: мораль полков выросла", c.Name)
	},
	func(e *Engine, c *Country) string {
		armies := e.CountryArmies(c.ID)
		if len(armies) > 0 {
			army := armies[e.randIntn(len(armies))]
			army.Strength *= 0.95
			if army.Strength < 1 {
				army.Strength = 1
			}
			c.LaughPoints += 2
			return fmt.Sprintf("Полк «%s» страны %s ушёл на посевную: урожай будет, полка почти нет", army.Name, c.Name)
		}
		c.LaughPoints += 2
		return fmt.Sprintf("Жители страны %s ушли на посевную всем миром", c.Name)
	},
	func(e *Engine, c *Country) string {
		c.ResearchPoints *= 0.9
		c.LaughPoints += 1
		return fmt.Sprintf("Голубиная почта страны %s объявила забастовку: учёные переписываются записками", c.Name)
	},
	func(e *Engine, c *Country) string {
		for _, a := range e.CountryArmies(c.ID) {
			a.Morale = clampMorale(a.Morale - 3)
		}
		c.LaughPoints += 2
		return fmt.Sprintf("Война страны %s идёт так долго, что даже пугало на огороде устало", c.Name)
	},
}

func (e *Engine) fireKitchenEvent(c *Country) {
	if len(kitchenEvents) == 0 {
		return
	}
	idx := e.randIntn(len(kitchenEvents))
	text := kitchenEvents[idx](e, c)
	e.addChronicle(text)
	e.addWorldNews("Жёлтая газета: " + text)
}

// processTributes собирает дань квасом и пельменями. Дань прекращается, если
// плательщику нечем платить или страны снова воюют.
func (e *Engine) processTributes() {
	if len(e.Tributes) == 0 {
		return
	}
	kept := e.Tributes[:0]
	for _, t := range e.Tributes {
		if t == nil || t.DaysLeft <= 0 {
			continue
		}
		from, to := e.Countries[t.From], e.Countries[t.To]
		if from == nil || to == nil || e.IsAtWar(t.From, t.To) {
			if from != nil && to != nil {
				e.addWorldNews(fmt.Sprintf("Жёлтая газета: дань квасом из страны %s в страну %s прекращена — страны снова в ссоре", from.Name, to.Name))
			}
			continue
		}
		if from.Treasury+1e-9 < t.Daily {
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: страна %s не смогла заплатить дань квасом стране %s — платить нечем", from.Name, to.Name))
			continue
		}
		from.Treasury -= t.Daily
		to.Treasury += t.Daily
		t.DaysLeft--
		if t.DaysLeft <= 0 {
			e.addChronicle(fmt.Sprintf("Страна %s полностью расплатилась квасом со страной %s", from.Name, to.Name))
			continue
		}
		kept = append(kept, t)
	}
	e.Tributes = kept
}

// tributesFor возвращает активные дани, где страна получает или платит.
func (e *Engine) tributesFor(countryID string) (incoming, outgoing []Tribute) {
	for _, t := range e.Tributes {
		if t == nil {
			continue
		}
		if t.To == countryID {
			incoming = append(incoming, *t)
		}
		if t.From == countryID {
			outgoing = append(outgoing, *t)
		}
	}
	return incoming, outgoing
}

// CountryTributes возвращает активные дани, которые страна получает и платит.
func (e *Engine) CountryTributes(countryID string) (incoming, outgoing []Tribute) {
	return e.tributesFor(countryID)
}

// kitchen crisis and ultimatum registration.

func init() {
	crisisDefs = append(crisisDefs, CrisisDef{
		ID: "kitchen_revolt", Title: "Бунт на кухне", Interval: 8,
		Description: "Бурчание на кухнях переросло в большой скандал: тётя Глаша собирает народ.",
		Steps: []CrisisStep{
			{Title: "Народ собирается на кухне у тёти Глаши", Apply: func(e *Engine, c *Country) {
				e.applyLoyaltyShift(c, map[string]float64{"peasants": -3, "workers": -3}, 1)
				c.LaughPoints += 2
			}},
			{Title: "Бабушки требуют показать, куда ушли налоги", Apply: func(e *Engine, c *Country) {
				c.Treasury -= math.Min(c.Treasury*0.05, 25)
				c.WarWeariness = clampWeariness(c.WarWeariness - 10)
				c.LaughPoints += 2
			}},
			{Title: "Голосование: оставить правителя или назначить кота", Apply: func(e *Engine, c *Country) {
				c.Ruler = &Ruler{Name: "Кот Барсик", Quirk: "cat_ruler", TicksLeft: 150 + e.randIntn(50)}
				c.LaughPoints += 10
				c.WarWeariness = clampWeariness(c.WarWeariness - 30)
				c.KitchenStage = 0
				e.applyLoyaltyShift(c, map[string]float64{"peasants": 4, "workers": 3}, 1)
				e.addWorldNews(fmt.Sprintf("Жёлтая газета: в стране %s новый правитель — Кот Барсик. Рейтинг одобрения 98%%, мышей не ловит", c.Name))
			}},
		},
	})

	dilemmaDefs = append(dilemmaDefs, DilemmaDef{
		ID: "kitchen_ultimatum", Title: "Ультиматум с кухни",
		Text:   "Народ устал от войны и прислал делегацию с чайником: «Подписывай мир, а то сами подпишем».",
		Chance: 1,
		Trigger: func(e *Engine, c *Country) bool {
			return c.WarWeariness >= 80
		},
		Options: []DilemmaOption{
			{
				Text: "Поставить чайник (мир со всеми, бурчание спадает)",
				Apply: func(e *Engine, c *Country) {
					for _, w := range append([]*WarState(nil), e.Wars...) {
						if w.Attacker == c.ID || w.Defender == c.ID {
							e.makePeaceInternal(w)
						}
					}
					c.WarWeariness = 0
					c.KitchenStage = 0
					c.LaughPoints += 5
					e.addChronicle(fmt.Sprintf("Страна %s поставила чайник: война закончилась за чашкой чая", c.Name))
				},
			},
			{
				Text: "Арестовать зачинщиков (−10 смеха, довольство −, бурчание −30)",
				Apply: func(e *Engine, c *Country) {
					c.LaughPoints -= 10
					if c.LaughPoints < 0 {
						c.LaughPoints = 0
					}
					c.WarWeariness = clampWeariness(c.WarWeariness - 30)
					c.KitchenStage = c.WarWeariness / 20
					e.applyLoyaltyShift(c, allEstatesShift(-3), 1)
					e.addChronicle(fmt.Sprintf("В стране %s зачинщиков арестовали. Чайник всё равно поставили", c.Name))
				},
			},
			{
				Text: "Испечь пирог мира (−30 казны, бурчание −20, смех +)",
				Apply: func(e *Engine, c *Country) {
					cost := math.Min(30, math.Max(0, c.Treasury))
					c.Treasury -= cost
					c.WarWeariness = clampWeariness(c.WarWeariness - 20)
					c.KitchenStage = c.WarWeariness / 20
					c.LaughPoints += 4
					e.applyLoyaltyShift(c, map[string]float64{"peasants": 3, "workers": 2}, 1)
				},
			},
		},
	})
}
