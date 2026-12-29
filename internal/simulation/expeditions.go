package simulation

import (
	"fmt"
	"sort"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Экспедиции в дальние страны (0.7): страна снаряжает экспедицию к одному из
// шести заморских чудес, ждёт 50–100 дней и получает диковину — постоянный
// модификатор — плюс ресурсы, казну и смех. Каждое направление проходится
// один раз; одновременно может идти только одна экспедиция.

// ExpeditionState — текущая экспедиция страны.
type ExpeditionState struct {
	Destination string `json:"destination"`
	DaysLeft    int    `json:"days_left"`
	Total       int    `json:"total"`
}

// RelicDef — диковина, привезённая экспедицией.
type RelicDef struct {
	ID          string
	Title       string
	Description string
	Modifiers   gamedata.Modifiers
}

// ExpeditionDef — направление экспедиции.
type ExpeditionDef struct {
	ID           string
	Title        string
	Description  string
	Outcome      string
	MinEra       Era
	CostTreasury float64
	CostGoods    map[string]float64
	Days         int
	Laugh        float64
	LootTreasury float64
	LootGoods    map[string]float64
	Relic        RelicDef
}

var expeditionDefs = []ExpeditionDef{
	{
		ID: "spice_isles", Title: "Острова Пряностей", MinEra: EraBronze,
		Description:  "Там, где перец растёт на деревьях, а местные купцы торгуются с закрытыми глазами. Экспедиция обещает вернуться с пряностями и без цинги.",
		Outcome:      "Корабли вернулись с пряностями, рецептом счастья и командой, которая теперь чихает по расписанию.",
		CostTreasury: 120, CostGoods: map[string]float64{"wood": 30, "tools": 10}, Days: 60, Laugh: 10,
		LootGoods: map[string]float64{"tea": 30, "wine": 20},
		Relic: RelicDef{
			ID: "relic_spice_box", Title: "Пряный ларец",
			Description: "Пахнет так, что даже мыши приходят на запах и остаются на чай.",
			Modifiers:   gamedata.Modifiers{Production: map[string]float64{"tea": 0.08, "wine": 0.05}},
		},
	},
	{
		ID: "cactus_country", Title: "Страна Танцующих Кактусов", MinEra: EraBronze,
		Description:  "Местные кактусы, по уверениям путешественников, танцуют при звуках флейты. Проверить это стоит хотя бы из научного интереса.",
		Outcome:      "Экспедиция привезла кактус в горшке, который, по словам очевидцев, действительно дрыгал в такт песне.",
		CostTreasury: 100, CostGoods: map[string]float64{"wood": 15, "wheat": 20}, Days: 50, Laugh: 10,
		LootGoods: map[string]float64{"wheat": 40, "salt": 10},
		Relic: RelicDef{
			ID: "relic_cactus", Title: "Танцующий кактус",
			Description: "Стоит в кабинете правителя и поднимает настроение одним своим видом.",
			Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wheat": 0.05}, ResearchMult: 0.02},
		},
	},
	{
		ID: "monday_archipelago", Title: "Архипелаг Вечных Понедельников", MinEra: EraAntiquity,
		Description:  "Говорят, там каждое утро — понедельник, а вечером уже пятница. Местные не работают, зато прекрасно умеют отдыхать.",
		Outcome:      "Экспедиция вернулась отдохнувшей и привезла с собой вечное чувство выходного дня.",
		CostTreasury: 160, CostGoods: map[string]float64{"paper": 20, "wine": 10}, Days: 75, Laugh: 15,
		LootTreasury: 60, LootGoods: map[string]float64{"beer": 25},
		Relic: RelicDef{
			ID: "relic_eternal_weekend", Title: "Вечный выходной",
			Description: "Календарь с одним днём недели. Говорят, помогает не сойти с ума при виде налоговой отчётности.",
			Modifiers:   gamedata.Modifiers{TradeMult: 0.06, ResearchMult: 0.03},
		},
	},
	{
		ID: "ice_dumplings", Title: "Земля Ледяных Пельменей", MinEra: EraMedieval,
		Description:  "Поля там покрыты снегом, а в снегу, если верить легендам, заморожены пельмени размером с амбар. Местные едят их с морозом и без соли.",
		Outcome:      "Экспедиция привезла ледяной пельмень, который не тает даже в кастрюле. Учёные требуют ещё один.",
		CostTreasury: 200, CostGoods: map[string]float64{"salt": 30, "clothes": 10}, Days: 90, Laugh: 15,
		LootGoods: map[string]float64{"wheat": 50, "salt": 20},
		Relic: RelicDef{
			ID: "relic_ice_dumpling", Title: "Ледяной пельмень",
			Description: "Хранится вечно, согревает душу и намекает на бесконечность.",
			Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wheat": 0.05, "fish": 0.10}},
		},
	},
	{
		ID: "forgotten_socks", Title: "Долина Забытых Носков", MinEra: EraMedieval,
		Description:  "В этой долине оседают все носки, пропавшие при стирке. Местные жители вяжут из них палатки и очень удивляются гостям.",
		Outcome:      "Экспедиция вернулась с носком-невидимкой и тёплыми воспоминаниями о стирке.",
		CostTreasury: 180, CostGoods: map[string]float64{"cloth": 25, "tools": 10}, Days: 80, Laugh: 20,
		LootGoods: map[string]float64{"cloth": 20, "clothes": 10},
		Relic: RelicDef{
			ID: "relic_invisible_sock", Title: "Носок-невидимка",
			Description: "Его невозможно найти, но он точно есть. Идеальный символ для отчётности.",
			Modifiers:   gamedata.Modifiers{Production: map[string]float64{"clothes": 0.10}, TradeMult: 0.03},
		},
	},
	{
		ID: "invisible_elephants", Title: "Остров Слонов-Невидимок", MinEra: EraEarlyModern,
		Description:  "Остров, где слоны невидимы, но следы их внушительны. Экспедиция берёт с собой сети, подзорную трубу и запасную трубу для слона.",
		Outcome:      "Экспедиция вернулась с огромным невидимым слоном, который съел половину корабельных запасов и ни разу не попал на гравюру.",
		CostTreasury: 260, CostGoods: map[string]float64{"medicine": 30, "tools": 20}, Days: 100, Laugh: 25,
		LootTreasury: 80, LootGoods: map[string]float64{"tools": 20, "medicine": 15},
		Relic: RelicDef{
			ID: "relic_elephant_trace", Title: "Слоновий след",
			Description: "Огромный отпечаток в гипсе. Враги боятся, союзники уважают, слоны не признают.",
			Modifiers:   gamedata.Modifiers{ArmyMult: 0.08, ResearchMult: 0.04},
		},
	},
}

// ExpeditionCatalog возвращает копию каталога экспедиций.
func ExpeditionCatalog() []ExpeditionDef {
	return append([]ExpeditionDef(nil), expeditionDefs...)
}

// LookupExpedition ищет экспедицию по ID.
func LookupExpedition(id string) (ExpeditionDef, bool) {
	for _, def := range expeditionDefs {
		if def.ID == id {
			return def, true
		}
	}
	return ExpeditionDef{}, false
}

// LookupRelicDef ищет определение диковины по ID.
func LookupRelicDef(id string) (ExpeditionDef, bool) {
	for _, def := range expeditionDefs {
		if def.Relic.ID == id {
			return def, true
		}
	}
	return ExpeditionDef{}, false
}

// RelicEffect — человекочитаемый эффект диковины.
func RelicEffect(def ExpeditionDef) string {
	if s := DescribeModifiers(def.Relic.Modifiers); s != "" {
		return s
	}
	return "чистая экзотика"
}

// CanStartExpedition проверяет, можно ли снарядить экспедицию.
func (e *Engine) CanStartExpedition(countryID, destID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	def, ok := LookupExpedition(destID)
	if !ok {
		return fmt.Errorf("unknown expedition %q", destID)
	}
	if containsString(c.Relics, def.Relic.ID) {
		return fmt.Errorf("диковина «%s» уже привезена — экспедиция в эти края завершена", def.Relic.Title)
	}
	if c.Expedition != nil {
		title := c.Expedition.Destination
		if active, ok := LookupExpedition(c.Expedition.Destination); ok {
			title = active.Title
		}
		return fmt.Errorf("экспедиция «%s» ещё в пути (осталось %d дн.)", title, c.Expedition.DaysLeft)
	}
	if c.Era < def.MinEra {
		return fmt.Errorf("экспедиция откроется в эпоху «%s»", def.MinEra.String())
	}
	if c.Treasury+1e-9 < def.CostTreasury {
		return fmt.Errorf("не хватает казны на экспедицию: нужно %.0f", def.CostTreasury)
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

// StartExpedition снаряжает экспедицию: списывает казну и товары и запускает
// обратный отсчёт.
func (e *Engine) StartExpedition(countryID, destID string) error {
	if err := e.CanStartExpedition(countryID, destID); err != nil {
		return err
	}
	c := e.Countries[countryID]
	def, _ := LookupExpedition(destID)
	c.Treasury -= def.CostTreasury
	for key, need := range def.CostGoods {
		if need > 0 {
			spendResource(c, key, need)
		}
	}
	c.Expedition = &ExpeditionState{Destination: def.ID, DaysLeft: def.Days, Total: def.Days}
	e.addCountryChronicle(c, fmt.Sprintf("Страна %s снарядила экспедицию «%s» (%d дн.)", c.Name, def.Title, def.Days))
	return nil
}

// processExpeditions продвигает текущую экспедицию и выдаёт награды по
// возвращении.
func (e *Engine) processExpeditions(c *Country) {
	if c == nil || c.Expedition == nil {
		return
	}
	exp := c.Expedition
	if exp.DaysLeft > 0 {
		exp.DaysLeft--
	}
	if exp.DaysLeft > 0 {
		return
	}
	c.Expedition = nil
	def, ok := LookupExpedition(exp.Destination)
	if !ok {
		return
	}
	if !containsString(c.Relics, def.Relic.ID) {
		c.Relics = append(c.Relics, def.Relic.ID)
	}
	c.ExpeditionsDone++
	c.LaughPoints += def.Laugh
	if def.LootTreasury > 0 {
		c.Treasury += def.LootTreasury
	}
	for key, qty := range def.LootGoods {
		if qty > 0 {
			addResource(c, key, qty)
		}
	}
	text := fmt.Sprintf("Экспедиция «%s» вернулась в страну %s! Диковина «%s»: %s. %s",
		def.Title, c.Name, def.Relic.Title, RelicEffect(def), def.Outcome)
	e.addCountryChronicle(c, text)
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: экспедиция страны %s вернулась из краёв «%s» с диковиной «%s»", c.Name, def.Title, def.Relic.Title))
}

// aiExpeditions — ИИ изредка снаряжает экспедиции, когда богат и дорос.
func (e *Engine) aiExpeditions(c *Country) {
	if c == nil || c.ID == e.PlayerCountry || e.PlayerCountry == "" || c.Expedition != nil {
		return
	}
	if (e.Time/AIInterval+countryStagger(c.ID))%12 != 0 {
		return
	}
	for _, def := range expeditionDefs {
		if c.Era < def.MinEra || c.Treasury < def.CostTreasury+400 {
			continue
		}
		if e.StartExpedition(c.ID, def.ID) == nil {
			return
		}
	}
}
