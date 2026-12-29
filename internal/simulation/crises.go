package simulation

import "fmt"

// CrisisState — активный кризис страны (цепочка событий).
type CrisisState struct {
	ID   string `json:"id"`
	Step int    `json:"step"`
	Due  int    `json:"due"`
}

// CrisisStep — один шаг кризиса.
type CrisisStep struct {
	Title string
	Apply func(e *Engine, c *Country)
}

// CrisisDef — мини-сюжет из нескольких шагов.
type CrisisDef struct {
	ID          string
	Title       string
	Description string
	Interval    int // дней между шагами
	Steps       []CrisisStep
}

var crisisDefs = []CrisisDef{
	{
		ID: "epidemic", Title: "Эпидемия", Interval: 14,
		Description: "По городам ползёт хворь: лекари бессильны, народ в страхе.",
		Steps: []CrisisStep{
			{Title: "В городе замечена странная хворь", Apply: func(e *Engine, c *Country) {
				adjustPopulation(c, -maxInt(5, c.Population/50))
				e.applyLoyaltyShift(c, map[string]float64{"burghers": -3, "workers": -3}, 1)
			}},
			{Title: "Хворь косит горожан", Apply: func(e *Engine, c *Country) {
				adjustPopulation(c, -maxInt(8, c.Population/35))
				c.Treasury *= 0.96
			}},
			{Title: "Народ ропщет на лекарей и власти", Apply: func(e *Engine, c *Country) {
				e.applyLoyaltyShift(c, map[string]float64{"peasants": -4, "workers": -4, "clergy": -3}, 1)
			}},
			{Title: "Хворь отступила", Apply: func(e *Engine, c *Country) {
				c.LaughPoints += 8
				e.applyLoyaltyShift(c, map[string]float64{"clergy": 4, "peasants": 3}, 1)
			}},
		},
	},
	{
		ID: "dynastic_crisis", Title: "Династический кризис", Interval: 16,
		Description: "Двор раскололся на сторонников разных претендентов на престол.",
		Steps: []CrisisStep{
			{Title: "Спор о престоле", Apply: func(e *Engine, c *Country) {
				e.applyLoyaltyShift(c, map[string]float64{"nobility": -5}, 1)
			}},
			{Title: "Двор раскололся на партии", Apply: func(e *Engine, c *Country) {
				c.Treasury -= minFloat(c.Treasury*0.1, 60)
				e.applyLoyaltyShift(c, map[string]float64{"nobility": -3, "burghers": -2}, 1)
			}},
			{Title: "Претендент собирает войско", Apply: func(e *Engine, c *Country) {
				adjustPopulation(c, -maxInt(4, c.Population/200))
			}},
			{Title: "Кризис разрешён: у власти новый правитель", Apply: func(e *Engine, c *Country) {
				c.Ruler = newRuler(e.ensureRng(), c.Government)
				c.LaughPoints += 6
				e.applyLoyaltyShift(c, map[string]float64{"nobility": 5}, 1)
			}},
		},
	},
	{
		ID: "religious_schism", Title: "Религиозный раскол", Interval: 15,
		Description: "В вере наметился раскол: старые жрецы спорят с новыми проповедниками.",
		Steps: []CrisisStep{
			{Title: "Проповедники объявляют о расколе", Apply: func(e *Engine, c *Country) {
				e.applyLoyaltyShift(c, map[string]float64{"clergy": -6, "peasants": -2}, 1)
			}},
			{Title: "Приходы делят имущество", Apply: func(e *Engine, c *Country) {
				e.applyLoyaltyShift(c, map[string]float64{"peasants": -4, "workers": -3}, 1)
				c.Treasury -= minFloat(c.Treasury*0.05, 30)
			}},
			{Title: "Спор доходит до площади", Apply: func(e *Engine, c *Country) {
				adjustPopulation(c, -maxInt(3, c.Population/300))
			}},
			{Title: "Раскол преодолён", Apply: func(e *Engine, c *Country) {
				e.applyLoyaltyShift(c, map[string]float64{"clergy": 6, "nobility": 3}, 1)
				if c.Research != "" {
					c.ResearchPoints += 10
				}
				c.LaughPoints += 5
			}},
		},
	},
	{
		ID: "gold_rush", Title: "Золотая лихорадка", Interval: 14,
		Description: "По стране разнёсся слух о несметных сокровищах — все бросились искать удачу.",
		Steps: []CrisisStep{
			{Title: "Слух о золоте будоражит народ", Apply: func(e *Engine, c *Country) {
				c.Treasury += 30
				e.applyLoyaltyShift(c, map[string]float64{"burghers": 3, "peasants": 2}, 1)
			}},
			{Title: "Золотая лихорадка в разгаре", Apply: func(e *Engine, c *Country) {
				c.Treasury += 60
				adjustPopulation(c, maxInt(3, c.Population/300))
				e.applyLoyaltyShift(c, map[string]float64{"capitalists": 4, "workers": 2}, 1)
			}},
			{Title: "Разбой на дорогах и пустые поля", Apply: func(e *Engine, c *Country) {
				c.Treasury -= minFloat(c.Treasury*0.1, 50)
				e.applyLoyaltyShift(c, map[string]float64{"peasants": -4, "nobility": -2}, 1)
			}},
			{Title: "Золото кончилось, остались легенды", Apply: func(e *Engine, c *Country) {
				c.LaughPoints += 10
			}},
		},
	},
	{
		ID: "great_famine", Title: "Великий голод", Interval: 14,
		Description: "Амбары пусты: неурожай грозит голодом.",
		Steps: []CrisisStep{
			{Title: "Амбары пустеют", Apply: func(e *Engine, c *Country) {
				spendResource(c, "wheat", resourceQuantity(c, "wheat")*0.4)
				e.applyLoyaltyShift(c, map[string]float64{"peasants": -5}, 1)
			}},
			{Title: "Голод косит деревни", Apply: func(e *Engine, c *Country) {
				adjustPopulation(c, -maxInt(8, c.Population/40))
				e.applyLoyaltyShift(c, map[string]float64{"peasants": -4, "workers": -3}, 1)
			}},
			{Title: "Урожай спасён общими усилиями", Apply: func(e *Engine, c *Country) {
				addResource(c, "wheat", 40)
				e.applyLoyaltyShift(c, map[string]float64{"peasants": 4, "clergy": 3}, 1)
				c.LaughPoints += 4
			}},
		},
	},
}

func lookupCrisisDef(id string) (CrisisDef, bool) {
	for _, def := range crisisDefs {
		if def.ID == id {
			return def, true
		}
	}
	return CrisisDef{}, false
}

// CrisesCatalog возвращает копию каталога кризисов (для тестов и интерфейса).
func CrisesCatalog() []CrisisDef {
	return append([]CrisisDef(nil), crisisDefs...)
}

// ActiveCrises возвращает активные кризисы страны.
func (e *Engine) ActiveCrises(countryID string) []CrisisState {
	c, ok := e.Countries[countryID]
	if !ok || c == nil {
		return nil
	}
	result := make([]CrisisState, 0, len(c.Crises))
	for _, crisis := range c.Crises {
		result = append(result, *crisis)
	}
	return result
}

// startCrisis запускает цепочку событий; первый шаг сработает через firstDelay дней.
func (e *Engine) startCrisis(c *Country, id string, firstDelay int) bool {
	if c == nil {
		return false
	}
	def, ok := lookupCrisisDef(id)
	if !ok {
		return false
	}
	for _, active := range c.Crises {
		if active.ID == id {
			return false
		}
	}
	if firstDelay < 1 {
		firstDelay = 1
	}
	c.Crises = append(c.Crises, &CrisisState{ID: id, Step: 0, Due: e.Time + firstDelay})
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s начинается кризис «%s»", c.Name, def.Title))
	e.addWorldNews(fmt.Sprintf("В стране %s начинается кризис «%s»", c.Name, def.Title))
	return true
}

// processCrises двигает активные кризисы: когда срок пришёл, срабатывает
// очередной шаг; после последнего шага кризис завершается.
func (e *Engine) processCrises(c *Country) {
	if c == nil || len(c.Crises) == 0 {
		return
	}
	kept := c.Crises[:0]
	for _, state := range c.Crises {
		def, ok := lookupCrisisDef(state.ID)
		if !ok || state.Step >= len(def.Steps) {
			continue
		}
		if e.Time < state.Due {
			kept = append(kept, state)
			continue
		}
		step := def.Steps[state.Step]
		if step.Apply != nil {
			step.Apply(e, c)
		}
		e.addCountryChronicle(c, fmt.Sprintf("Кризис «%s» в стране %s: %s", def.Title, c.Name, step.Title))
		state.Step++
		if state.Step >= len(def.Steps) {
			c.CrisesSurvived++
			e.addCountryChronicle(c, fmt.Sprintf("Кризис «%s» в стране %s завершён", def.Title, c.Name))
			continue
		}
		state.Due = e.Time + def.Interval
		kept = append(kept, state)
	}
	c.Crises = kept
}

func adjustPopulation(c *Country, delta int) {
	c.Population += delta
	if c.Population < 1 {
		c.Population = 1
	}
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
