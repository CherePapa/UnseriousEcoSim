package simulation

import (
	"fmt"
	"sort"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Праздники и карнавалы: государственные гулянья с бюджетом, кулдауном и
// последствиями. Пока праздник идёт, его модификаторы суммируются в
// CountryModifiers, а прирост населения получает бонус GrowthBonus.
type FestivalDef struct {
	ID           string
	Title        string
	Description  string
	Effect       string
	EndNote      string
	CostTreasury float64
	CostGoods    map[string]float64
	DurationDays int
	CooldownDays int
	Laugh        float64
	AllLoyalty   float64
	Loyalty      map[string]float64
	GrowthBonus  float64
	Mods         gamedata.Modifiers
}

var festivalDefs = []FestivalDef{
	{
		ID: "laugh_fair", Title: "Ярмарка смеха",
		Description:  "Палатки со скоморохами, лотки с пирожками и конкурс «кто громче рассмешит старосту». Староста участвует вне конкурса.",
		Effect:       "Смех +7 сразу, всем сословиям +3, торговля +5% на 20 дней, прирост населения +10%",
		EndNote:      "Ярмарка закрылась, скоморохи ушли в отпуск, а староста всё ещё улыбается воспоминаниям.",
		CostTreasury: 120, CostGoods: map[string]float64{"wood": 20},
		DurationDays: 20, CooldownDays: 60, Laugh: 7, AllLoyalty: 3, GrowthBonus: 0.10,
		Mods: gamedata.Modifiers{TradeMult: 0.05},
	},
	{
		ID: "harvest_fest", Title: "Праздник урожая",
		Description:  "Столы ломятся от каравая, пугала наряжены в лучшие рубахи, а главный колос проносят по улице с почётом.",
		Effect:       "Смех +5, крестьянам +6, производство пшеницы +10% на 25 дней, прирост населения +15%",
		EndNote:      "Урожай убран, пугала вернулись к работе, каравай доеден — в том числе соседями.",
		CostTreasury: 80, CostGoods: map[string]float64{"wheat": 30},
		DurationDays: 25, CooldownDays: 60, Laugh: 5, Loyalty: map[string]float64{"peasants": 6}, GrowthBonus: 0.15,
		Mods: gamedata.Modifiers{Production: map[string]float64{"wheat": 0.10}},
	},
	{
		ID: "goose_day", Title: "День гуся",
		Description:  "Гусей чествуют, моют, наряжают в ленты и не едят до заката. После заката — по расписанию ужина, но об этом не вслух.",
		Effect:       "Смех +6, всем сословиям +2, сила войска +8% на 20 дней, прирост населения +5%",
		EndNote:      "Гуси получили грамоты и разошлись по дворам. Один остался на площади и теперь там живёт.",
		CostTreasury: 100, CostGoods: map[string]float64{"wool": 15},
		DurationDays: 20, CooldownDays: 60, Laugh: 6, AllLoyalty: 2, GrowthBonus: 0.05,
		Mods: gamedata.Modifiers{ArmyMult: 0.08},
	},
	{
		ID: "reverse_carnival", Title: "Карнавал наоборот",
		Description:  "Один день всё шиворот-навыворот: купцы метут площади, чиновники торгуют, а правитель честно пытается ничего не решать.",
		Effect:       "Смех +8, купцам +5, рабочим +3, наука +10% на 20 дней, прирост населения +10%",
		EndNote:      "Карнавал кончился, всё вернулось на круги своя, но чиновники теперь умеют мести.",
		CostTreasury: 150, CostGoods: map[string]float64{"clothes": 15},
		DurationDays: 20, CooldownDays: 90, Laugh: 8,
		Loyalty: map[string]float64{"burghers": 5, "workers": 3}, GrowthBonus: 0.10,
		Mods: gamedata.Modifiers{ResearchMult: 0.10},
	},
	{
		ID: "dumpling_fest", Title: "Пельменный фестиваль",
		Description:  "Сотни рук лепят пельмени, главный приз — право съесть первый, не обжигаясь. Судьи обжигаются, но мужественно.",
		Effect:       "Смех +5, крестьянам +4, всем +1, прирост населения +25% на 20 дней",
		EndNote:      "Пельмени закончились, рецепт «как у бабушки» признан государственным достоянием.",
		CostTreasury: 60, CostGoods: map[string]float64{"wheat": 25, "salt": 10},
		DurationDays: 20, CooldownDays: 60, Laugh: 5, AllLoyalty: 1, GrowthBonus: 0.25,
		Loyalty: map[string]float64{"peasants": 4},
	},
	{
		ID: "queue_night", Title: "Ночь длинных очередей",
		Description:  "Горожане добровольно стоят в очереди за «новым дефицитным товаром». Товар пока не определён, но очередь уже культурное явление.",
		Effect:       "Смех +10, всем сословиям −2, торговля +10% и наука +5% на 10 дней",
		EndNote:      "Очередь рассосалась сама собой. Товар так и не завезли, зато все перезнакомились.",
		CostTreasury: 40,
		DurationDays: 10, CooldownDays: 90, Laugh: 10, AllLoyalty: -2,
		Mods: gamedata.Modifiers{TradeMult: 0.10, ResearchMult: 0.05},
	},
}

// FestivalCatalog возвращает копию каталога праздников.
func FestivalCatalog() []FestivalDef {
	return append([]FestivalDef(nil), festivalDefs...)
}

// LookupFestival ищет праздник по ID.
func LookupFestival(id string) (FestivalDef, bool) {
	for _, def := range festivalDefs {
		if def.ID == id {
			return def, true
		}
	}
	return FestivalDef{}, false
}

// CanStartFestival проверяет, можно ли стране устроить праздник.
func (e *Engine) CanStartFestival(countryID, festivalID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	def, ok := LookupFestival(festivalID)
	if !ok {
		return fmt.Errorf("unknown festival %q", festivalID)
	}
	if c.Festival != "" && c.FestivalDays > 0 {
		name := c.Festival
		if active, ok := LookupFestival(c.Festival); ok {
			name = active.Title
		}
		return fmt.Errorf("сейчас уже идёт праздник «%s» (осталось %d дн.)", name, c.FestivalDays)
	}
	if c.FestivalCooldown > 0 {
		return fmt.Errorf("новый праздник можно устроить через %d дн.", c.FestivalCooldown)
	}
	if c.Treasury+1e-9 < def.CostTreasury {
		return fmt.Errorf("не хватает казны на праздник: нужно %.0f", def.CostTreasury)
	}
	keys := make([]string, 0, len(def.CostGoods))
	for key := range def.CostGoods {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		need := def.CostGoods[key]
		if need > 0 && resourceQuantity(c, key)+1e-9 < need {
			return fmt.Errorf("не хватает ресурса «%s»: нужно %.0f", ResourceTitle(key), need)
		}
	}
	return nil
}

// StartFestival устраивает праздник: списывает казну и товары, даёт
// мгновенные эффекты и запускает временные модификаторы.
func (e *Engine) StartFestival(countryID, festivalID string) error {
	if err := e.CanStartFestival(countryID, festivalID); err != nil {
		return err
	}
	c := e.Countries[countryID]
	def, _ := LookupFestival(festivalID)
	c.Treasury -= def.CostTreasury
	for key, need := range def.CostGoods {
		if need > 0 {
			spendResource(c, key, need)
		}
	}
	c.Festival = def.ID
	c.FestivalDays = def.DurationDays
	c.FestivalCooldown = def.CooldownDays
	c.FestivalsHeld++
	if def.AllLoyalty != 0 {
		e.applyLoyaltyShift(c, allEstatesShift(def.AllLoyalty), 1)
	}
	if len(def.Loyalty) > 0 {
		e.applyLoyaltyShift(c, def.Loyalty, 1)
	}
	c.LaughPoints += def.Laugh
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s начался праздник «%s»! %s", c.Name, def.Title, def.Description))
	if countryID != e.PlayerCountry {
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: в стране %s вовсю идёт «%s» — соседи завидуют и просят рецепт", c.Name, def.Title))
	}
	return nil
}

// processFestivals тикает таймеры праздника и кулдауна.
func (e *Engine) processFestivals(c *Country) {
	if c == nil {
		return
	}
	if c.FestivalCooldown > 0 {
		c.FestivalCooldown--
	}
	if c.Festival == "" {
		c.FestivalDays = 0
		return
	}
	if c.FestivalDays > 0 {
		c.FestivalDays--
	}
	if c.FestivalDays > 0 {
		return
	}
	def, ok := LookupFestival(c.Festival)
	c.Festival = ""
	c.FestivalDays = 0
	if ok {
		e.addCountryChronicle(c, fmt.Sprintf("Праздник «%s» в стране %s закончился. %s", def.Title, c.Name, def.EndNote))
	}
}

// aiFestivals — ИИ устраивает праздники, когда казна позволяет и есть повод
// (низковатое довольство или просто избыток денег).
func (e *Engine) aiFestivals(c *Country) {
	if c == nil || c.ID == e.PlayerCountry || c.Festival != "" || c.FestivalCooldown > 0 {
		return
	}
	mood := e.PublicMood(c)
	if mood >= 60 && c.Treasury < 450 {
		return
	}
	for _, def := range festivalDefs {
		if c.Treasury < def.CostTreasury+150 {
			continue
		}
		if e.CanStartFestival(c.ID, def.ID) != nil {
			continue
		}
		_ = e.StartFestival(c.ID, def.ID)
		return
	}
}

// FestivalName возвращает название активного праздника или пустую строку.
func FestivalName(c *Country) string {
	if c == nil || c.Festival == "" || c.FestivalDays <= 0 {
		return ""
	}
	if def, ok := LookupFestival(c.Festival); ok {
		return def.Title
	}
	return c.Festival
}
