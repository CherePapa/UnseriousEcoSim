package simulation

import (
	"fmt"
	"sort"
)

// RandomEvent — случайное событие, которое может произойти со страной за тик.
// Если Eras пуст, событие доступно во всех эпохах.
type RandomEvent struct {
	Name    string
	Chance  int // вероятность в процентах (0..100)
	Eras    []Era
	Trigger func(*Country, *Engine) bool
	Effect  func(*Country, *Engine)
}

var Events = []RandomEvent{
	{
		Name:   "Нефтяной пожар",
		Chance: 5,
		Eras:   []Era{EraStone, EraBronze},
		Trigger: func(c *Country, e *Engine) bool {
			_, hasOil := c.Resources["oil"]
			return hasOil
		},
		Effect: func(c *Country, e *Engine) {
			c.Population -= 10
			c.LaughPoints += 10
			e.addLandmark(c, "Место Великого Пожара")
		},
	},
	{
		Name:   "Угольный шашлык",
		Chance: 3,
		Eras:   []Era{EraStone},
		Trigger: func(c *Country, e *Engine) bool {
			_, hasCoal := c.Resources["coal"]
			return hasCoal
		},
		Effect: func(c *Country, e *Engine) {
			c.Population += 5
			c.LaughPoints += 5
		},
	},
	{
		Name:   "Случайная находка",
		Chance: 2,
		Trigger: func(c *Country, e *Engine) bool {
			return len(c.Resources) >= 2
		},
		Effect: func(c *Country, e *Engine) {
			// Выбираем ресурс детерминированно (по сортировке имён),
			// чтобы результат не зависел от порядка обхода map.
			names := make([]string, 0, len(c.Resources))
			for name := range c.Resources {
				names = append(names, name)
			}
			sort.Strings(names)
			name := names[e.randIntn(len(names))]
			c.Resources[name].Quantity *= 1.5
			c.LaughPoints += 2
		},
	},
	{
		Name:   "Пшеница забродила",
		Chance: 4,
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "wheat") >= 120
		},
		Effect: func(c *Country, e *Engine) {
			// Открыл пиво: часть зерна ушла на праздник, зато повеселело.
			spendResource(c, "wheat", 20)
			c.Population += 5
			c.LaughPoints += 8
			e.StartMeme(c.ID, "beer_fashion")
			e.addLandmark(c, "Первая пивоварня")
		},
	},
	{
		Name:   "Мода на дубины",
		Chance: 3,
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "iron") >= 30
		},
		Effect: func(c *Country, e *Engine) {
			// Железо уходит на дубины вместо инструментов.
			spendResource(c, "iron", 12)
			c.Population += 3
			c.LaughPoints += 6
			e.StartMeme(c.ID, "club_fashion")
		},
	},
	{
		Name:   "Религия картошки",
		Chance: 2,
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "wheat") >= 150
		},
		Effect: func(c *Country, e *Engine) {
			spendResource(c, "wheat", 10)
			c.Population += 8
			c.LaughPoints += 8
			e.StartMeme(c.ID, "potato_cult")
			e.addLandmark(c, "Картофельное поле")
		},
	},
	{
		Name:   "Великая миграция к шаурме",
		Chance: 2,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Population >= 14000
		},
		Effect: func(c *Country, e *Engine) {
			// Люди уходят в поисках легендарной шаурмы, оставив дома и казну.
			c.Population -= 25
			c.Treasury += 40
			c.LaughPoints += 10
			e.StartMeme(c.ID, "shawarma_migration")
			e.addLandmark(c, "Врата шаурмы")
		},
	},
	{
		Name:   "Нефтяной фонтан",
		Chance: 4,
		Eras:   []Era{EraIndustrial},
		Trigger: func(c *Country, e *Engine) bool {
			_, hasOil := c.Resources["oil"]
			return hasOil
		},
		Effect: func(c *Country, e *Engine) {
			addResource(c, "oil", 40)
			c.LaughPoints += 3
		},
	},
	{
		Name:   "Крестьянский бунт",
		Chance: 4,
		Trigger: func(c *Country, e *Engine) bool {
			return e.EstateLoyalty(c, "peasants") < 20 && resourceQuantity(c, "wheat") >= 10
		},
		Effect: func(c *Country, e *Engine) {
			spendResource(c, "wheat", resourceQuantity(c, "wheat")*0.2)
			c.Population -= 12
		},
	},
	{
		Name:   "Стачка мастеровых",
		Chance: 4,
		Trigger: func(c *Country, e *Engine) bool {
			return e.EstateLoyalty(c, "workers") < 20 && c.Treasury >= 40
		},
		Effect: func(c *Country, e *Engine) {
			c.Treasury *= 0.85
			spendResource(c, "tools", resourceQuantity(c, "tools")*0.1)
		},
	},
	{
		Name:   "Дворянский заговор",
		Chance: 3,
		Trigger: func(c *Country, e *Engine) bool {
			return e.EstateLoyalty(c, "nobility") < 20 && c.Treasury >= 40
		},
		Effect: func(c *Country, e *Engine) {
			c.Treasury *= 0.9
			c.Population -= 5
		},
	},
	{
		Name:   "Каменный iPod",
		Chance: 3,
		Eras:   []Era{EraStone},
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "iron") >= 60
		},
		Effect: func(c *Country, e *Engine) {
			// Бесполезная, но модная штука: железо потрачено, зато все довольны.
			spendResource(c, "iron", 15)
			c.Population += 4
			c.LaughPoints += 15
			e.addLandmark(c, "Мастерская каменных iPod")
		},
	},
	{
		Name:   "Пограничный спор",
		Chance: 2,
		Trigger: func(c *Country, e *Engine) bool {
			return len(e.Countries) > 1 && e.Time%10 == 0
		},
		Effect: func(c *Country, e *Engine) {
			if other := randomOtherCountry(e, c); other != nil {
				e.ChangeRelations(c.ID, other.ID, -15)
				c.LaughPoints += 2
				e.addChronicle(fmt.Sprintf("Пограничный спор между странами %s и %s", c.Name, other.Name))
			}
		},
	},
	{
		Name:   "Дружеский визит",
		Chance: 2,
		Trigger: func(c *Country, e *Engine) bool {
			return len(e.Countries) > 1 && e.Time%10 == 0
		},
		Effect: func(c *Country, e *Engine) {
			if other := randomOtherCountry(e, c); other != nil {
				e.ChangeRelations(c.ID, other.ID, 8)
				c.LaughPoints += 2
				e.addChronicle(fmt.Sprintf("Дружеский визит: %s и %s обменялись посольствами", c.Name, other.Name))
			}
		},
	},
	{
		Name:   "Дипломатический скандал",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return len(e.Countries) > 1 && e.Time%10 == 0
		},
		Effect: func(c *Country, e *Engine) {
			if other := randomOtherCountry(e, c); other != nil {
				e.ChangeRelations(c.ID, other.ID, -20)
				e.addWorldNews(fmt.Sprintf("Скандал: посол страны %s выслан из %s", c.Name, other.Name))
			}
		},
	},
	{
		Name:   "Эпидемия на пороге",
		Chance: 1,
		Eras:   []Era{EraBronze, EraAntiquity, EraMedieval, EraEarlyModern},
		Trigger: func(c *Country, e *Engine) bool {
			return c.Population >= 8000 && !hasActiveCrisis(c, "epidemic")
		},
		Effect: func(c *Country, e *Engine) {
			e.startCrisis(c, "epidemic", 5)
		},
	},
	{
		Name:   "Великий голод",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Population >= 6000 && resourceQuantity(c, "wheat") < 30 && !hasActiveCrisis(c, "great_famine")
		},
		Effect: func(c *Country, e *Engine) {
			e.startCrisis(c, "great_famine", 5)
		},
	},
	{
		Name:   "Золотая лихорадка",
		Chance: 1,
		Eras:   []Era{EraAntiquity, EraMedieval, EraEarlyModern, EraIndustrial},
		Trigger: func(c *Country, e *Engine) bool {
			return c.Treasury >= 120 && !hasActiveCrisis(c, "gold_rush")
		},
		Effect: func(c *Country, e *Engine) {
			e.startCrisis(c, "gold_rush", 6)
		},
	},
	{
		Name:   "Династический кризис",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Ruler != nil && (c.Government == "monarchy" || c.Government == "theocracy") &&
				len(c.RoyalTies) == 0 && !hasActiveCrisis(c, "dynastic_crisis")
		},
		Effect: func(c *Country, e *Engine) {
			e.startCrisis(c, "dynastic_crisis", 6)
		},
	},
	{
		Name:   "Религиозный раскол",
		Chance: 1,
		Eras:   []Era{EraAntiquity, EraMedieval, EraEarlyModern, EraIndustrial},
		Trigger: func(c *Country, e *Engine) bool {
			return len(c.Estates) > 0 && !hasActiveCrisis(c, "religious_schism")
		},
		Effect: func(c *Country, e *Engine) {
			e.startCrisis(c, "religious_schism", 6)
		},
	},
	{
		Name:   "Угольные лица",
		Chance: 2,
		Eras:   []Era{EraBronze, EraAntiquity},
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "coal") >= 20
		},
		Effect: func(c *Country, e *Engine) {
			spendResource(c, "coal", 8)
			c.LaughPoints += 4
			e.applyLoyaltyShift(c, map[string]float64{"workers": 2}, 1)
		},
	},
	{
		Name:   "Доисторический автомобиль",
		Chance: 1,
		Eras:   []Era{EraStone},
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "wood") >= 80
		},
		Effect: func(c *Country, e *Engine) {
			spendResource(c, "wood", 20)
			c.LaughPoints += 5
			c.InventionPoints += 15
		},
	},
	{
		Name:   "Аукцион наоборот",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Treasury >= 150
		},
		Effect: func(c *Country, e *Engine) {
			c.Treasury -= 25
			c.LaughPoints += 4
			e.applyLoyaltyShift(c, map[string]float64{"burghers": 1}, 1)
		},
	},
	{
		Name:   "Гусиная перепись",
		Chance: 2,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Population >= 8000
		},
		Effect: func(c *Country, e *Engine) {
			c.LaughPoints += 3
			e.applyLoyaltyShift(c, map[string]float64{"peasants": 2, "workers": 1}, 1)
		},
	},
	{
		Name:   "Кот в казне",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Treasury >= 120
		},
		Effect: func(c *Country, e *Engine) {
			c.Treasury += 8
			c.LaughPoints += 4
			e.addLandmark(c, "Котовальня")
		},
	},
	{
		Name:   "Огуречный бум",
		Chance: 2,
		Eras:   []Era{EraBronze, EraAntiquity, EraMedieval},
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "wheat") >= 60
		},
		Effect: func(c *Country, e *Engine) {
			spendResource(c, "wheat", 15)
			c.LaughPoints += 5
			addResource(c, "salt", 4)
		},
	},
	{
		Name:   "Шаурма-фестиваль",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Population >= 12000 && resourceQuantity(c, "wheat") >= 40
		},
		Effect: func(c *Country, e *Engine) {
			spendResource(c, "wheat", 20)
			c.LaughPoints += 5
			e.applyLoyaltyShift(c, allEstatesShift(1), 1)
			e.StartMeme(c.ID, "shawarma_migration")
		},
	},
	{
		Name:   "Ревизор с проверкой",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Treasury >= 200
		},
		Effect: func(c *Country, e *Engine) {
			c.Treasury -= 20
			c.LaughPoints += 4
			e.startCrisisCheckBribe(c)
		},
	},
	{
		Name:   "Гусь-дипломат",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Population >= 8000
		},
		Effect: func(c *Country, e *Engine) {
			c.LaughPoints += 5
			e.applyLoyaltyShift(c, allEstatesShift(1), 1)
		},
	},
	{
		Name:   "Диспут о пельмене",
		Chance: 1,
		Eras:   []Era{EraBronze, EraAntiquity, EraMedieval},
		Trigger: func(c *Country, e *Engine) bool {
			return resourceQuantity(c, "wheat") >= 25 && len(c.Estates) > 0
		},
		Effect: func(c *Country, e *Engine) {
			spendResource(c, "wheat", 10)
			c.LaughPoints += 5
			e.applyLoyaltyShift(c, map[string]float64{"peasants": 1}, 1)
		},
	},
	{
		Name:   "Сон канцлера",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Ruler != nil && (c.Research != "" || len(c.Court) > 0)
		},
		Effect: func(c *Country, e *Engine) {
			c.LaughPoints += 4
			if c.Research != "" {
				c.ResearchPoints += 5
			}
		},
	},
	{
		Name:   "Ночная перепись гусей",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return c.Population >= 6000
		},
		Effect: func(c *Country, e *Engine) {
			c.LaughPoints += 4
		},
	},
	{
		Name:   "Городская ярмарка",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return e.countryHasCity(c)
		},
		Effect: func(c *Country, e *Engine) {
			c.LaughPoints += 5
			e.applyLoyaltyShift(c, map[string]float64{"burghers": 1, "workers": 1}, 1)
		},
	},
	{
		Name:   "Приезжий архитектор",
		Chance: 1,
		Trigger: func(c *Country, e *Engine) bool {
			return e.countryHasCity(c) && c.Treasury >= 50
		},
		Effect: func(c *Country, e *Engine) {
			c.LaughPoints += 4
			c.Treasury -= 15
			e.applyLoyaltyShift(c, map[string]float64{"workers": 1, "nobility": 1}, 1)
		},
	},
}

// startCrisisCheckBribe — микро-шутка ревизора: иногда проверка находит
// нарушение, и его приходится «урегулировать» (маленький штраф).
func (e *Engine) startCrisisCheckBribe(c *Country) {
	if c == nil || c.Treasury < 10 {
		return
	}
	c.Treasury -= 6
}

func randomOtherCountry(e *Engine, c *Country) *Country {
	if e == nil || c == nil {
		return nil
	}
	var others []string
	for _, id := range e.CountryIDs() {
		if id != c.ID {
			others = append(others, id)
		}
	}
	if len(others) == 0 {
		return nil
	}
	return e.Countries[others[e.randIntn(len(others))]]
}

func hasActiveCrisis(c *Country, id string) bool {
	if c == nil {
		return false
	}
	for _, state := range c.Crises {
		if state.ID == id {
			return true
		}
	}
	return false
}
