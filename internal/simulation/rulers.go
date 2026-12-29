package simulation

import (
	"fmt"
	"math/rand"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Ruler — правитель страны с причудой.
type Ruler struct {
	Name      string `json:"name"`
	Epithet   string `json:"epithet,omitempty"` // «Дважды битый» и прочие следы бурного прошлого
	Dynasty   string `json:"dynasty,omitempty"` // династия (дом) правителя
	Quirk     string `json:"quirk"`
	TicksLeft int    `json:"ticks_left"`
	// 0.13: «Корона и кровь».
	Age           int    `json:"age,omitempty"`
	AgeDays       int    `json:"age_days,omitempty"`   // дней до следующего дворцового года
	Legitimacy    int    `json:"legitimacy,omitempty"` // 1..100; 0 — старый сейв, считаем 60
	Spouse        string `json:"spouse,omitempty"`
	SpouseHouse   string `json:"spouse_house,omitempty"`
	SpouseCountry string `json:"spouse_country,omitempty"`
	ReignDays     int    `json:"reign_days,omitempty"`
}

// QuirkDef — причуда правителя.
type QuirkDef struct {
	ID           string
	Title        string
	Description  string
	Modifiers    gamedata.Modifiers
	LaughPerTick float64
}

var quirkDefs = []QuirkDef{
	{
		// Нейтральная причуда: не выпадает случайно, используется в тестах.
		ID: "none", Title: "Без причуд",
	},
	{
		ID: "beer_lover", Title: "Любит пиво",
		Description: "Правитель знает толк в пивоварении и не прочь поднять кружку за науку.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"beer": 0.15}, ResearchMult: -0.05},
	},
	{
		ID: "warrior", Title: "Воин до мозга костей",
		Description: "Лично водит ополчение в походы.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.1, ResearchMult: -0.03},
	},
	{
		ID: "builder", Title: "Строитель",
		Description: "Не может пройти мимо недостроенной стены.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wood": 0.08, "tools": 0.05}},
	},
	{
		ID: "glutton", Title: "Обжора",
		Description:  "Пиршества при дворе опустошают амбары, зато народ весел.",
		Modifiers:    gamedata.Modifiers{Production: map[string]float64{"wheat": 0.1}, ArmyMult: -0.05},
		LaughPerTick: 0.08,
	},
	{
		ID: "philosopher", Title: "Философ на троне",
		Description: "Размышляет о вечном и покровительствует учёным.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.1, ArmyMult: -0.05},
	},
	{
		ID: "merchant", Title: "Купчишка",
		Description: "Считает каждую монету и знает все торговые тропы.",
		Modifiers:   gamedata.Modifiers{TradeMult: 0.1, ResearchMult: -0.03},
	},
	{
		ID: "eccentric", Title: "Чудак",
		Description:  "Носит корону задом наперёд и коллекционирует каменные iPod'ы.",
		Modifiers:    gamedata.Modifiers{ResearchMult: 0.03},
		LaughPerTick: 0.15,
	},
	{
		ID: "tyrant", Title: "Самодур",
		Description: "Правит страхом, науку презирает.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.05, ResearchMult: -0.05, TradeMult: -0.05},
	},
}

// specialQuirkDefs — особые причуды, которые не выпадают случайно: их дают
// события и кризисы (например, кот Барсик после «Бунта на кухне»).
var specialQuirkDefs = []QuirkDef{
	{
		ID: "cat_ruler", Title: "Кот на троне",
		Description:  "Спит на троне, но рейтинг одобрения 98%: мышей не ловит, налоги не повышает.",
		Modifiers:    gamedata.Modifiers{TradeMult: 0.05},
		LaughPerTick: 0.5,
	},
	{
		ID: "goose_lover", Title: "Гусевод",
		Description:  "Лично следит за трофейными гусями и считает гуся лучшим дипломатом эпохи.",
		Modifiers:    gamedata.Modifiers{ArmyMult: 0.03, TradeMult: 0.03},
		LaughPerTick: 0.1,
	},
}

// LookupQuirk ищет причуду правителя по ID.
func LookupQuirk(id string) (QuirkDef, bool) {
	for _, q := range quirkDefs {
		if q.ID == id {
			return q, true
		}
	}
	for _, q := range specialQuirkDefs {
		if q.ID == id {
			return q, true
		}
	}
	return QuirkDef{}, false
}

var rulerFirstNames = []string{
	"Борис", "Иван", "Всеволод", "Мирослав", "Ростислав", "Ярополк", "Добрыня",
	"Святослав", "Любомир", "Радомир", "Тихон", "Захар", "Лука", "Аскольд",
	"Глеб", "Олег", "Ратибор", "Мечислав", "Драгомир", "Ян", "Светозар",
}

var rulerSuffixes = []string{
	"", "", "", " Мудрый", " Грозный", " Тихий", " Весёлый", " Бородатый",
	" Хитрый", " Неутомимый", " Толстый", " Рыжий",
}

// newRuler создаёт случайного правителя с причудой.
func newRuler(rng *rand.Rand, governmentID string) *Ruler {
	name := rulerFirstNames[rng.Intn(len(rulerFirstNames))] + rulerSuffixes[rng.Intn(len(rulerSuffixes))]
	// quirkDefs[0] — нейтральная «none», случайно не выпадает.
	quirk := quirkDefs[1+rng.Intn(len(quirkDefs)-1)].ID
	term := 150 + rng.Intn(101) // монархи и диктаторы правят долго
	switch governmentID {
	case "republic", "oligarchy":
		term = 80 + rng.Intn(41) // выборные правители — на срок
	}
	return &Ruler{Name: name, Dynasty: dynastyForName(name), Quirk: quirk, TicksLeft: term}
}

// processRulers стареет правителя, проводит выборы/смену власти и начисляет
// «смех» от его причуды.
func (e *Engine) processRulers(c *Country) {
	if c.Ruler == nil {
		c.Ruler = newRuler(e.ensureRng(), c.Government)
		e.addCountryChronicle(c, fmt.Sprintf("В стране %s у власти %s («%s»)", c.Name, c.Ruler.Name, quirkTitle(c.Ruler.Quirk)))
		return
	}
	liveDynasty := c.DynastyReady && e.PlayerCountry != ""
	if liveDynasty {
		// Пока идут выборы или регентство, срок правителя не тикает:
		// судьбой короны управляет processDynasty.
		if c.Election != nil || c.Regency != nil {
			return
		}
	}
	if c.Regency == nil {
		if quirk, ok := LookupQuirk(c.Ruler.Quirk); ok && quirk.LaughPerTick > 0 {
			c.LaughPoints += quirk.LaughPerTick
		}
	}
	c.Ruler.TicksLeft--
	if c.Ruler.TicksLeft > 0 {
		return
	}
	if liveDynasty {
		e.dynastySuccession(c)
		return
	}
	old := c.Ruler
	next, heir := e.successorRuler(c)
	c.Ruler = next
	event := "Новый правитель"
	switch c.Government {
	case "republic", "oligarchy":
		event = "Выборы"
	case "monarchy", "theocracy":
		event = "Новый государь"
	}
	switch {
	case heir:
		e.addCountryChronicle(c, fmt.Sprintf("%s в стране %s: %s из дома %s («%s») принял(а) корону у %s — династия продолжилась, семейные рецепты пирога сохранены", event, c.Name, c.Ruler.Name, RulerDynasty(c.Ruler), quirkTitle(c.Ruler.Quirk), old.Name))
	case RulerDynasty(old) != RulerDynasty(c.Ruler):
		suffix := ""
		if len(c.RoyalTies) > 0 {
			suffix = "; династические браки подтверждены, приданое пересчитано, гуси в недоумении"
		}
		e.addCountryChronicle(c, fmt.Sprintf("%s в стране %s: %s из дома %s («%s») сменил(а) %s из дома %s%s", event, c.Name, c.Ruler.Name, RulerDynasty(c.Ruler), quirkTitle(c.Ruler.Quirk), old.Name, RulerDynasty(old), suffix))
	default:
		e.addCountryChronicle(c, fmt.Sprintf("%s в стране %s: %s («%s») сменил(а) %s", event, c.Name, c.Ruler.Name, quirkTitle(c.Ruler.Quirk), old.Name))
	}
}

// successorRuler подбирает нового правителя. В монархиях и теократиях
// корона чаще всего остаётся в прежнем доме (наследник), в республиках и
// олигархиях власть переходит к новому роду.
func (e *Engine) successorRuler(c *Country) (*Ruler, bool) {
	rng := e.ensureRng()
	next := newRuler(rng, c.Government)
	if c.Ruler == nil {
		return next, false
	}
	familyRule := c.Government == "monarchy" || c.Government == "theocracy"
	if !familyRule || rng.Intn(100) >= 65 {
		return next, false
	}
	dynasty := RulerDynasty(c.Ruler)
	if dynasty == "" {
		return next, false
	}
	next.Dynasty = dynasty
	return next, true
}

func quirkTitle(id string) string {
	if q, ok := LookupQuirk(id); ok {
		return q.Title
	}
	return id
}

// RulerTitle — человекочитаемая подпись правителя для интерфейса.
func RulerTitle(r *Ruler) string {
	if r == nil {
		return "нет правителя"
	}
	name := r.Name
	if r.Epithet != "" {
		name += " " + r.Epithet
	}
	return fmt.Sprintf("%s — «%s»", name, quirkTitle(r.Quirk))
}
