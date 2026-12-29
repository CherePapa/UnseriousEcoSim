package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// «Пар и сталь» (0.30): слой Индустриальной эры — стадии, путь развития,
// предприятия, железнодорожные стройки и рабочее движение.
// Включается через EnsureIndustrialAge (StartGame/LoadGame/EnableGodMode).
const (
	IndustrialStagesCount       = 4
	IndustrialEnterprisePoints  = 10
	IndustrialRailwayPoints     = 12
	IndustrialRailwayCost       = 45.0
	IndustrialRailwayDays       = 14
	IndustrialPathChangeCost    = 80.0
	IndustrialPathChangeLaugh   = 10.0
	IndustrialLaborCost         = 60.0
	IndustrialLaborLaugh        = 8.0
	IndustrialLaborSpread       = 0.015
	IndustrialLaborStrikeAt     = 60.0
	IndustrialRailwayTradeBonus = 0.015
	IndustrialRailwayMaxTrade   = 6
)

var industrialStageTitles = []string{"Пар и уголь", "Фабричный век", "Стальные дороги", "Всемирная мастерская"}
var industrialStageThresholds = []int{0, 30, 75, 120}

// industrialLayerTechs — восемь технологий, добавленных слоем «Пар и сталь»
// (0.30). Только они дают очки Индустриальной эры: старые ветвистые
// технологии эпохи (b_*_14/15, «Сталеварение») могли быть изучены ещё до
// открытия слоя и не должны перескакивать стадии галопом.
var industrialLayerTechs = map[string]bool{
	"assembly_line":       true,
	"railway_engineering": true,
	"mass_production":     true,
	"electrification":     true,
	"telegraph_network":   true,
	"heavy_industry":      true,
	"chemical_industry":   true,
	"corporations":        true,
}

// IndustrialStageTitle — название стадии Индустриальной эры (0..3).
func IndustrialStageTitle(stage int) string {
	if stage < 0 {
		stage = 0
	}
	if stage >= len(industrialStageTitles) {
		stage = len(industrialStageTitles) - 1
	}
	return industrialStageTitles[stage]
}

// IndustrialStageThreshold — сколько очков нужно для стадии stage.
func IndustrialStageThreshold(stage int) int {
	if stage < 0 || stage >= len(industrialStageThresholds) {
		return industrialStageThresholds[len(industrialStageThresholds)-1]
	}
	return industrialStageThresholds[stage]
}

// IndustrialRailway — активная железнодорожная стройка.
type IndustrialRailway struct {
	DaysLeft int `json:"days_left"`
	Success  int `json:"success"`
}

// IndustrialPathDef — путь развития Индустриальной эры.
type IndustrialPathDef struct {
	ID           string
	Title        string
	Description  string
	Motto        string
	Mods         gamedata.Modifiers
	RailwayBonus int
	LaughPerTick float64
}

var industrialPathDefs = []IndustrialPathDef{
	{
		ID: "capitalism", Title: "Промышленный капитализм",
		Description:  "Фабрики, банки и свободный рынок: капитал ищет прибыль, рабочие ищут смену, а государство старается не мешать. Торговля, сталь и инструменты в выигрыше.",
		Motto:        "Невидимая рука рынка уже подписала контракт",
		Mods:         gamedata.Modifiers{TradeMult: 0.05, Production: map[string]float64{"steel": 0.04, "tools": 0.04}},
		RailwayBonus: 5, LaughPerTick: 0.02,
	},
	{
		ID: "state_industry", Title: "Государственное производство",
		Description:  "Заводы строит казна, планы пишет министерство. Сталь и уголь растут быстрее, армия крепче, а частная инициатива скромно стоит в очереди за разрешением.",
		Motto:        "План — закон, закон — план",
		Mods:         gamedata.Modifiers{Production: map[string]float64{"steel": 0.06, "coal": 0.04}, ArmyMult: 0.04},
		LaughPerTick: 0.02,
	},
	{
		ID: "railways", Title: "Железнодорожная империя",
		Description:  "Рельсы связывают страну в единый организм: уголь, железо и торговля идут в гору, а железнодорожные стройки успешнее на 15%.",
		Motto:        "Главное — не опоздать на поезд",
		Mods:         gamedata.Modifiers{TradeMult: 0.04, Production: map[string]float64{"coal": 0.06, "iron": 0.03}},
		RailwayBonus: 15, LaughPerTick: 0.02,
	},
	{
		ID: "science_industry", Title: "Научно-техническая революция",
		Description:  "Лаборатории при заводах, чертежи на конвейере и электричество в каждом цеху. Наука и машиностроение растут заметнее прочего.",
		Motto:        "Если работает — значит, ещё не запатентовано",
		Mods:         gamedata.Modifiers{ResearchMult: 0.06, Production: map[string]float64{"machinery": 0.05}},
		RailwayBonus: 5, LaughPerTick: 0.03,
	},
}

// IndustrialPaths возвращает каталог путей развития.
func IndustrialPaths() []IndustrialPathDef {
	return append([]IndustrialPathDef(nil), industrialPathDefs...)
}

// LookupIndustrialPath ищет путь развития по ID.
func LookupIndustrialPath(id string) (IndustrialPathDef, bool) {
	for _, p := range industrialPathDefs {
		if p.ID == id {
			return p, true
		}
	}
	return IndustrialPathDef{}, false
}

// IndustrialPathTitle — название пути развития.
func IndustrialPathTitle(id string) string {
	if p, ok := LookupIndustrialPath(id); ok {
		return p.Title
	}
	return ""
}

func aiIndustrialPath(c *Country) string {
	if c == nil {
		return "capitalism"
	}
	h := stableHash(c.ID, "industrial-path")
	return industrialPathDefs[int(h%uint32(len(industrialPathDefs)))].ID
}

// IndustrialEnterpriseDef — предприятие Индустриальной эры.
type IndustrialEnterpriseDef struct {
	ID           string
	Title        string
	Description  string
	Motto        string
	CostTreasury float64
	CostGoods    map[string]float64
	Mods         gamedata.Modifiers
	Laugh        float64
	Legitimacy   int
	Prestige     int
	Loyalty      map[string]float64
}

var industrialEnterpriseDefs = []IndustrialEnterpriseDef{
	{
		ID: "steel_mill", Title: "Сталелитейный завод",
		Description:  "Домны ревут, искры летят, а сталь идёт рекой. Рабочие гордятся, капиталисты считают прибыль, армия получает броню.",
		Motto:        "Сталь — это застывшая воля",
		CostTreasury: 120, CostGoods: map[string]float64{"stone": 30, "iron": 30, "coal": 20},
		Mods: gamedata.Modifiers{Production: map[string]float64{"steel": 0.06}, ArmyMult: 0.02}, Laugh: 7, Prestige: 1,
		Loyalty: map[string]float64{"workers": 2, "capitalists": 1},
	},
	{
		ID: "rail_depot", Title: "Железнодорожное депо",
		Description:  "Платформы, паровозы и вечно опаздывающие пассажиры. Торговля и угольная промышленность получают надёжную дорогу.",
		Motto:        "Отправление ровно по расписанию. Наверное",
		CostTreasury: 110, CostGoods: map[string]float64{"stone": 25, "iron": 25, "tools": 20},
		Mods: gamedata.Modifiers{TradeMult: 0.05, Production: map[string]float64{"coal": 0.04}}, Laugh: 6, Prestige: 1,
		Loyalty: map[string]float64{"workers": 2, "burghers": 1},
	},
	{
		ID: "electric_station", Title: "Электростанция",
		Description:  "Гудящие динамо-машины и лампочки, которые горят даже днём. Машиностроение и наука чувствуют прилив энергии.",
		Motto:        "Свет будет, даже если придётся подождать",
		CostTreasury: 130, CostGoods: map[string]float64{"stone": 25, "iron": 20, "tools": 20},
		Mods: gamedata.Modifiers{ResearchMult: 0.04, Production: map[string]float64{"machinery": 0.05}}, Laugh: 6,
		Loyalty: map[string]float64{"workers": 1, "burghers": 2},
	},
	{
		ID: "telegraph", Title: "Телеграф",
		Description:  "Провода опутали страну, а новости теперь приходят быстрее сплетен. Торговля и наука ускоряются.",
		Motto:        "Точка, тире, «вы уволены»",
		CostTreasury: 100, CostGoods: map[string]float64{"wood": 15, "iron": 10, "paper": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03}, Laugh: 6,
		Loyalty: map[string]float64{"burghers": 2, "capitalists": 1},
	},
	{
		ID: "factory_school", Title: "Фабричная школа",
		Description:  "Дети рабочих учатся читать, считать и не совать пальцы в станок. Рабочие довольны, инструменты и наука растут.",
		Motto:        "Читать, писать, считать и не лезть в шестерёнки",
		CostTreasury: 110, CostGoods: map[string]float64{"stone": 20, "paper": 20, "tools": 10},
		Mods: gamedata.Modifiers{ResearchMult: 0.04, Production: map[string]float64{"tools": 0.04}}, Laugh: 4,
		Loyalty: map[string]float64{"workers": 3},
	},
	{
		ID: "workers_quarter", Title: "Рабочий квартал",
		Description:  "Кирпичные казармы у самой проходной: до станка — пять минут пешком. Рабочие и крестьяне довольны, ткани и инструменты дешевеют.",
		Motto:        "Дом рядом с работой — мечта, которая сбылась слишком буквально",
		CostTreasury: 90, CostGoods: map[string]float64{"stone": 20, "wood": 15, "tools": 10},
		Mods: gamedata.Modifiers{Production: map[string]float64{"tools": 0.03, "cloth": 0.03}}, Laugh: 4,
		Loyalty: map[string]float64{"workers": 3, "peasants": 1},
	},
	{
		ID: "central_bank", Title: "Центральный банк",
		Description:  "Золотые подвалы, векселя и очень серьёзные люди в цилиндрах. Торговля и престиж державы растут.",
		Motto:        "Деньги любят тишину и надёжные сейфы",
		CostTreasury: 130, CostGoods: map[string]float64{"stone": 25, "paper": 30, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.06, ResearchMult: 0.01}, Laugh: 6, Prestige: 2,
		Loyalty: map[string]float64{"capitalists": 2, "burghers": 2},
	},
	{
		ID: "exhibition_hall", Title: "Выставочный зал",
		Description:  "Павильон с паровыми машинами, диковинами и достижениями науки. Горожане, капиталисты и рабочие уходят с чувством гордости.",
		Motto:        "Всё лучшее — на всеобщее обозрение",
		CostTreasury: 110, CostGoods: map[string]float64{"stone": 25, "glass": 25, "iron": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.02}, Laugh: 8, Prestige: 2,
		Loyalty: map[string]float64{"burghers": 2, "capitalists": 1, "workers": 1},
	},
}

// IndustrialEnterprises возвращает каталог предприятий.
func IndustrialEnterprises() []IndustrialEnterpriseDef {
	return append([]IndustrialEnterpriseDef(nil), industrialEnterpriseDefs...)
}

// LookupIndustrialEnterprise ищет предприятие по ID.
func LookupIndustrialEnterprise(id string) (IndustrialEnterpriseDef, bool) {
	for _, inst := range industrialEnterpriseDefs {
		if inst.ID == id {
			return inst, true
		}
	}
	return IndustrialEnterpriseDef{}, false
}

// IndustrialLaborStanceDef — отношение державы к рабочему движению.
type IndustrialLaborStanceDef struct {
	ID           string
	Title        string
	Description  string
	Motto        string
	Mods         gamedata.Modifiers
	LaughPerTick float64
	// Loyalty — разовый сдвиг лояльности при выборе стойкости. При смене
	// стойкости прежний сдвиг отменяется, чтобы не копить его переключениями.
	Loyalty map[string]float64
}

var industrialLaborStanceDefs = []IndustrialLaborStanceDef{
	{
		ID: "sweatshop", Title: "Потогонная система",
		Description: "Рабочий день от рассвета до рассвета, штрафы за опоздание и никаких профсоюзов. Инструменты и ткани дешевеют, но рабочее движение растёт быстрее, а рабочие недовольны (−3).",
		Motto:       "Смена закончилась? Значит, началась следующая",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"tools": 0.05, "cloth": 0.05}},
		Loyalty:     map[string]float64{"workers": -3},
	},
	{
		ID: "partnership", Title: "Социальное партнёрство",
		Description: "Профсоюзы за столом переговоров, страхование и восьмичасовой день. Рабочие довольны (+3), капиталисты спокойны (+1), наука и торговля растут, а рабочее движение почти не растёт и стачек не бывает.",
		Motto:       "Лучше договориться до стачки, чем после неё",
		Mods:        gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.02}, LaughPerTick: 0.03,
		Loyalty: map[string]float64{"workers": 3, "capitalists": 1},
	},
	{
		ID: "soviets", Title: "Рабочий контроль",
		Description: "Нельзя победить рабочее движение — его можно возглавить. Требует рабочего движения не ниже 30: заводы переходят под контроль рабочих комитетов (движение падает до 8), рабочие и крестьяне в восторге, капиталисты и знать в ярости, легитимность −4, но производство, армия и наука крепнут.",
		Motto:       "Вся власть — рабочим комитетам, а там разберёмся",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"tools": 0.04}, ArmyMult: 0.03, ResearchMult: 0.02}, LaughPerTick: 0.03,
		Loyalty: map[string]float64{"workers": 4, "peasants": 2, "capitalists": -4, "nobility": -2},
	},
}

// IndustrialLaborStances возвращает каталог стоек к рабочему движению.
func IndustrialLaborStances() []IndustrialLaborStanceDef {
	return append([]IndustrialLaborStanceDef(nil), industrialLaborStanceDefs...)
}

// LookupIndustrialLaborStance ищет стойкость по ID.
func LookupIndustrialLaborStance(id string) (IndustrialLaborStanceDef, bool) {
	for _, s := range industrialLaborStanceDefs {
		if s.ID == id {
			return s, true
		}
	}
	return IndustrialLaborStanceDef{}, false
}

// IndustrialLaborStanceTitle — название стойкости к рабочему движению.
func IndustrialLaborStanceTitle(id string) string {
	if s, ok := LookupIndustrialLaborStance(id); ok {
		return s.Title
	}
	return ""
}

// LaborMovementTitle — словесная оценка рабочего движения.
func LaborMovementTitle(labor float64) string {
	switch {
	case labor < 25:
		return "Смирные цеха"
	case labor < 50:
		return "Профсоюзы крепнут"
	case labor < 75:
		return "Забастовки участились"
	default:
		return "Всеобщая стачка"
	}
}

// EnsureIndustrialAge готовит слой Индустриальной эры (идемпотентно).
func (e *Engine) EnsureIndustrialAge(c *Country) {
	if e == nil || c == nil {
		return
	}
	if !c.IndustrialReady {
		c.IndustrialReady = true
	}
	if c.Era < EraIndustrial {
		return
	}
	if c.IndustrialPath == "" && e.PlayerCountry != "" && c.ID != e.PlayerCountry {
		c.IndustrialPath = aiIndustrialPath(c)
	}
	// 0.31: в живой партии со слоем «Век тревог» рабочее движение стартует
	// не с нуля, а с уже нанятых фабричных рабочих (18–27%), иначе трудовые
	// споры просто не успевали бы случиться за партию. Ниже 30%, чтобы
	// «Рабочий контроль» не открывался с первого дня.
	if c.AnxietyReady && c.LaborMovement == 0 {
		c.LaborMovement = 18 + float64(stableHash(c.ID, "industrial-labor-start")%10)
	}
	// Стадии здесь не повышаются: это делает ежедневный тик (или явное
	// действие «Повысить стадию») через raiseIndustrialStage — с наградой,
	// записью в летопись и новостью в газету, а не молчаливым перескоком.
}

// EnsureIndustrialAges включает «Пар и сталь» для всех стран живой партии.
func (e *Engine) EnsureIndustrialAges() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsureIndustrialAge(e.Countries[id])
	}
}

// IndustrialProgress — очки Индустриальной эры.
func (e *Engine) IndustrialProgress(c *Country) int {
	if c == nil || !c.IndustrialReady {
		return 0
	}
	if c.Era < EraIndustrial {
		return 0
	}
	pts := c.IndustrialPoints
	for _, id := range c.Techs {
		if industrialLayerTechs[id] {
			pts += 5
		}
	}
	pts += len(c.IndustrialEnterprises) * 8
	if c.IndustrialPath != "" {
		pts += 5
	}
	if c.LaborStance != "" {
		pts += 5
	}
	rails := c.IndustrialRailways * 3
	if rails > 18 {
		rails = 18
	}
	pts += rails
	routes := 0
	for _, r := range e.TradeRoutes {
		if r != nil && (r.From == c.ID || r.To == c.ID) && routes < 4 {
			pts += 4
			routes++
		}
	}
	for _, id := range c.Laws {
		if law, ok := LookupLaw(id); ok && law.MinEra == "industrial" {
			pts += 4
		}
	}
	if pts > 999 {
		pts = 999
	}
	return e.scaleEraPoints(pts)
}

// IndustrialNextThreshold — сколько очков нужно для следующей стадии.
func IndustrialNextThreshold(c *Country) int {
	if c == nil || !c.IndustrialReady || c.Era < EraIndustrial || c.IndustrialStage >= 3 {
		return 0
	}
	return IndustrialStageThreshold(c.IndustrialStage + 1)
}

func (e *Engine) industrialNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func (e *Engine) raiseIndustrialStage(c *Country) {
	if c == nil || c.IndustrialStage >= 3 {
		return
	}
	c.IndustrialStage++
	stage := c.IndustrialStage
	if e.Soften {
		// 0.35: эпохи стали заметно выгоднее (только в живой партии).
		c.LaughPoints += eraStageLaugh(EraIndustrial, stage)
		c.Treasury += eraStageTreasury(EraIndustrial, stage)
	} else {
		c.LaughPoints += float64(3 + 2*stage)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
		e.addDynastyPrestige(c, 2)
	}
	text := fmt.Sprintf("Страна %s вступила в новую стадию Индустриальной эры: «%s»!", c.Name, IndustrialStageTitle(stage))
	if stage == 3 {
		text += " Всемирная мастерская заработала на полную мощность!"
	}
	e.industrialNews(c, text)
}

// AdvanceIndustrialStage добровольно поднимает стадию на одну ступень, если
// хватает очков (не перескакивая сразу несколько стадий, как автотик).
func (e *Engine) AdvanceIndustrialStage(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if c.Era < EraIndustrial {
		return errors.New("Индустриальная эра ещё не наступила")
	}
	if !c.IndustrialReady {
		e.EnsureIndustrialAge(c)
	}
	if c.IndustrialStage >= 3 {
		return errors.New("страна уже на стадии «Всемирная мастерская»")
	}
	need := IndustrialStageThreshold(c.IndustrialStage + 1)
	if got := e.IndustrialProgress(c); got < need {
		return fmt.Errorf("нужно %d очков Индустриальной эры (сейчас %d)", need, got)
	}
	e.raiseIndustrialStage(c)
	return nil
}

func hasIndustrialTech(c *Country, techID string) bool {
	return c != nil && containsString(c.Techs, techID)
}

// ---------- Путь развития ----------

// CanChooseIndustrialPath проверяет выбор/смену пути развития.
func (e *Engine) CanChooseIndustrialPath(c *Country, pathID string) error {
	if _, ok := LookupIndustrialPath(pathID); !ok {
		return errors.New("неизвестный путь развития")
	}
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.IndustrialReady {
		e.EnsureIndustrialAge(c)
	}
	if c.Era < EraIndustrial {
		return errors.New("путь развития выбирают только в Индустриальную эру")
	}
	if c.IndustrialPath == pathID {
		return errors.New("этот путь уже избран")
	}
	if c.IndustrialPath != "" {
		if c.Treasury+1e-9 < IndustrialPathChangeCost {
			return fmt.Errorf("на смену пути нужно %.0f казны", IndustrialPathChangeCost)
		}
		if c.LaughPoints+1e-9 < IndustrialPathChangeLaugh {
			return fmt.Errorf("за смену пути просят %.0f очков смеха", IndustrialPathChangeLaugh)
		}
	}
	return nil
}

// ChooseIndustrialPath выбирает путь развития (первый — бесплатно).
func (e *Engine) ChooseIndustrialPath(countryID, pathID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseIndustrialPath(c, pathID); err != nil {
		return err
	}
	def, _ := LookupIndustrialPath(pathID)
	changed := c.IndustrialPath != ""
	if changed {
		c.Treasury -= IndustrialPathChangeCost
		c.LaughPoints -= IndustrialPathChangeLaugh
	}
	c.IndustrialPath = pathID
	c.IndustrialPoints += 4
	c.LaughPoints += 5
	text := fmt.Sprintf("В стране %s избран путь развития «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	if changed {
		text = fmt.Sprintf("Страна %s сменила путь развития на «%s»: старые инженеры ушли, прихватив чертежи. «%s»", c.Name, def.Title, def.Motto)
	}
	e.industrialNews(c, text)
	return nil
}

// ---------- Предприятия ----------

// IndustrialEnterpriseCost — цена предприятия с учётом «Конвейера».
func IndustrialEnterpriseCost(c *Country, def IndustrialEnterpriseDef) (float64, map[string]float64) {
	mult := 1.0
	if hasIndustrialTech(c, "assembly_line") {
		mult -= 0.15
	}
	return math.Round(def.CostTreasury*mult*10) / 10, def.CostGoods
}

// CanCommissionEnterprise проверяет доступность предприятия.
func (e *Engine) CanCommissionEnterprise(c *Country, instID string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.IndustrialReady {
		e.EnsureIndustrialAge(c)
	}
	if c.Era < EraIndustrial {
		return errors.New("предприятия появляются в Индустриальную эру")
	}
	def, ok := LookupIndustrialEnterprise(instID)
	if !ok {
		return errors.New("неизвестное предприятие")
	}
	if containsString(c.IndustrialEnterprises, instID) {
		return errors.New("это предприятие уже построено")
	}
	treasury, goods := IndustrialEnterpriseCost(c, def)
	if c.Treasury+1e-9 < treasury {
		return fmt.Errorf("на предприятие нужно %.1f казны", treasury)
	}
	for good, need := range goods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для предприятия не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// CommissionEnterprise строит предприятие с постоянным бонусом.
func (e *Engine) CommissionEnterprise(countryID, instID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanCommissionEnterprise(c, instID); err != nil {
		return err
	}
	def, _ := LookupIndustrialEnterprise(instID)
	treasury, goods := IndustrialEnterpriseCost(c, def)
	c.Treasury -= treasury
	for good, need := range goods {
		spendResource(c, good, need)
	}
	c.IndustrialEnterprises = append(c.IndustrialEnterprises, instID)
	c.IndustrialPoints += IndustrialEnterprisePoints
	c.LaughPoints += def.Laugh
	if c.DynastyReady {
		if def.Legitimacy > 0 {
			e.addLegitimacy(c, def.Legitimacy)
		}
		if def.Prestige > 0 {
			e.addDynastyPrestige(c, def.Prestige)
		}
	}
	if len(def.Loyalty) > 0 && len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, def.Loyalty, 1)
	}
	text := fmt.Sprintf("В стране %s построено предприятие «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	e.industrialNews(c, text)
	return nil
}

// ---------- Железнодорожные стройки ----------

// IndustrialRailwaySuccess — оценка шанса успеха железнодорожной стройки.
func IndustrialRailwaySuccess(e *Engine, c *Country) int {
	if e == nil || c == nil {
		return 0
	}
	success := 55
	if c.IndustrialPath != "" {
		if p, ok := LookupIndustrialPath(c.IndustrialPath); ok {
			success += p.RailwayBonus
		}
	}
	if hasIndustrialTech(c, "railway_engineering") {
		success += 10
	}
	success += len(c.IndustrialEnterprises)
	return clampRange(success, 25, 95)
}

// CanStartIndustrialRailway проверяет, можно ли начать железнодорожную стройку.
func (e *Engine) CanStartIndustrialRailway(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.IndustrialReady {
		e.EnsureIndustrialAge(c)
	}
	if c.Era < EraIndustrial {
		return errors.New("железные дороги строят только в Индустриальную эру")
	}
	if c.IndustrialRailway != nil {
		return fmt.Errorf("стройка уже идёт: осталось %d дн.", c.IndustrialRailway.DaysLeft)
	}
	if c.Treasury+1e-9 < IndustrialRailwayCost {
		return fmt.Errorf("на стройку нужно %.0f казны", IndustrialRailwayCost)
	}
	if resourceQuantity(c, "wood")+1e-9 < 20 {
		return errors.New("на шпалы нужно 20 дерева")
	}
	if resourceQuantity(c, "iron")+1e-9 < 15 {
		return errors.New("на рельсы нужно 15 железа")
	}
	if resourceQuantity(c, "tools")+1e-9 < 15 {
		return errors.New("строителям нужно 15 инструментов")
	}
	return nil
}

// StartIndustrialRailway начинает железнодорожную стройку.
func (e *Engine) StartIndustrialRailway(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanStartIndustrialRailway(c); err != nil {
		return err
	}
	c.Treasury -= IndustrialRailwayCost
	spendResource(c, "wood", 20)
	spendResource(c, "iron", 15)
	spendResource(c, "tools", 15)
	days := IndustrialRailwayDays
	if hasIndustrialTech(c, "railway_engineering") {
		days -= 2
	}
	success := IndustrialRailwaySuccess(e, c)
	c.IndustrialRailway = &IndustrialRailway{DaysLeft: days, Success: success}
	text := fmt.Sprintf("Железнодорожная стройка страны %s началась: %d дн. в пути, шанс успеха %d%% (шпалы уже пахнут смолой)", c.Name, days, success)
	e.industrialNews(c, text)
	return nil
}

func (e *Engine) resolveIndustrialRailway(c *Country) {
	if c == nil || c.IndustrialRailway == nil {
		return
	}
	rail := c.IndustrialRailway
	c.IndustrialRailway = nil
	roll := int(stableHash(c.ID, "industrial-railway", fmt.Sprintf("%d", e.Time)) % 100)
	if roll < rail.Success {
		c.IndustrialRailways++
		c.IndustrialPoints += IndustrialRailwayPoints
		c.LaughPoints += 6
		c.Treasury += 220
		if c.DynastyReady {
			e.addDynastyPrestige(c, 2)
		}
		text := fmt.Sprintf("Железная дорога страны %s построена! Казна +220, +%d очков Индустриальной эры, +6 смеха и +2 престижа дома; каждая дорога (до шести) даёт +1,5%% к торговле", c.Name, IndustrialRailwayPoints)
		e.industrialNews(c, text)
		return
	}
	c.IndustrialPoints += 2
	c.LaughPoints += 1
	text := fmt.Sprintf("Железнодорожная стройка страны %s застряла в болоте (в прямом смысле: паровоз ушёл в трясину, а шпалы всплыли). +2 очка Индустриальной эры и +1 смеха", c.Name)
	e.industrialNews(c, text)
}

// ---------- Рабочее движение ----------

// CanChooseIndustrialLaborStance проверяет выбор/смену стойкости к рабочему движению.
func (e *Engine) CanChooseIndustrialLaborStance(c *Country, stanceID string) error {
	if _, ok := LookupIndustrialLaborStance(stanceID); !ok {
		return errors.New("неизвестная стойкость к рабочему движению")
	}
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.IndustrialReady {
		e.EnsureIndustrialAge(c)
	}
	if c.Era < EraIndustrial {
		return errors.New("рабочий вопрос решают только в Индустриальную эру")
	}
	if c.LaborStance == stanceID {
		return errors.New("эта стойкость уже выбрана")
	}
	if stanceID == "soviets" && c.LaborMovement+1e-9 < 30 {
		return fmt.Errorf("рабочий контроль возможен при рабочем движении не ниже 30 (сейчас %.0f)", c.LaborMovement)
	}
	if c.LaborStance != "" {
		if c.Treasury+1e-9 < IndustrialLaborCost {
			return fmt.Errorf("на смену стойкости нужно %.0f казны", IndustrialLaborCost)
		}
		if c.LaughPoints+1e-9 < IndustrialLaborLaugh {
			return fmt.Errorf("за смену стойкости просят %.0f очков смеха", IndustrialLaborLaugh)
		}
	}
	return nil
}

// ChooseIndustrialLaborStance выбирает стойкость к рабочему движению.
func (e *Engine) ChooseIndustrialLaborStance(countryID, stanceID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseIndustrialLaborStance(c, stanceID); err != nil {
		return err
	}
	def, _ := LookupIndustrialLaborStance(stanceID)
	changed := c.LaborStance != ""
	prevID := c.LaborStance
	if changed {
		// Сначала отменяем разовый сдвиг прежней стойкости, затем применяем новый:
		// так переключения не копят лояльность.
		if prev, ok := LookupIndustrialLaborStance(prevID); ok && len(prev.Loyalty) > 0 && len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, prev.Loyalty, -1)
		}
		c.Treasury -= IndustrialLaborCost
		c.LaughPoints -= IndustrialLaborLaugh
	}
	c.LaborStance = stanceID
	c.IndustrialPoints += 4
	c.LaughPoints += 5
	if len(def.Loyalty) > 0 && len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, def.Loyalty, 1)
	}
	text := fmt.Sprintf("В стране %s выбрана стойкость к рабочему движению «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	switch stanceID {
	case "sweatshop":
		text = fmt.Sprintf("В стране %s введена «%s»: рабочие недовольны (−3), а рабочее движение растёт быстрее. «%s»", c.Name, def.Title, def.Motto)
	case "partnership":
		text = fmt.Sprintf("В стране %s введено «%s»: рабочие довольны (+3), капиталисты спокойны (+1), стачек не будет, а рабочее движение почти замерло. «%s»", c.Name, def.Title, def.Motto)
	case "soviets":
		c.LaborMovement = 8
		if c.DynastyReady {
			e.addLegitimacy(c, -4)
		}
		c.IndustrialPoints += 10
		c.LaughPoints += 10
		text = fmt.Sprintf("Страна %s встала на путь рабочего контроля: рабочее движение спало до 8, рабочие и крестьяне ликуют, капиталисты и знать в ярости, легитимность −4. «%s»", c.Name, def.Motto)
	}
	e.industrialNews(c, text)
	return nil
}

// ---------- Ежедневный тик ----------

func (e *Engine) processIndustrialAge(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.IndustrialReady {
		return
	}
	if c.Era < EraIndustrial {
		return
	}
	if c.IndustrialPath == "" && c.ID != e.PlayerCountry {
		c.IndustrialPath = aiIndustrialPath(c)
	}
	if c.IndustrialPath != "" {
		if p, ok := LookupIndustrialPath(c.IndustrialPath); ok && p.LaughPerTick > 0 {
			c.LaughPoints += p.LaughPerTick
		}
	}
	if c.LaborStance != "" {
		if s, ok := LookupIndustrialLaborStance(c.LaborStance); ok && s.LaughPerTick > 0 {
			c.LaughPoints += s.LaughPerTick
		}
	}
	if c.IndustrialRailway != nil {
		c.IndustrialRailway.DaysLeft--
		if c.IndustrialRailway.DaysLeft <= 0 {
			e.resolveIndustrialRailway(c)
		}
	}
	// Рабочее движение медленно растёт; стойкости и законы меняют темп.
	spread := IndustrialLaborSpread
	if c.IndustrialPath == "capitalism" {
		spread *= 1.15
	}
	if lawActive(c, "law_labor_code") {
		spread *= 0.6
	}
	if lawActive(c, "law_union_rights") {
		spread *= 0.75
	}
	if lawActive(c, "law_eight_hour_day") {
		spread *= 0.7
	}
	if c.AnxietyReady {
		// В «Век тревог» рабочее движение растёт в 8 раз быстрее (0,12 в день):
		// за партию оно успевает дойти до забастовок, споров и переговоров.
		spread *= 8
		if c.SocialAnxiety >= 65 {
			spread *= 1.2
		} else if c.SocialAnxiety <= 35 {
			spread *= 0.9
		}
	}
	switch c.LaborStance {
	case "sweatshop":
		spread *= 1.3
	case "partnership", "soviets":
		spread *= 0.5
	}
	c.LaborMovement = clampFloat(c.LaborMovement+spread, 0, 100)
	if c.LaborMovement >= IndustrialLaborStrikeAt && c.LaborStance != "partnership" && c.LaborStance != "soviets" {
		if e.Anxiety != nil && e.Anxiety.Enabled && c.AnxietyReady {
			// 0.31: вместо мгновенного штрафа — трудовой спор с требованиями,
			// который можно решить переговорами, уступкой или разгоном.
			if c.LaborDispute == nil && e.Time >= c.LaborDisputeNextDay {
				e.startLaborDispute(c)
			}
		} else if e.Time%30 == 0 {
			// Старое поведение без слоя «Век тревог» (точные тесты 0.30).
			c.Treasury *= 0.95
			if len(c.Estates) > 0 {
				e.applyLoyaltyShift(c, map[string]float64{"workers": -2}, 1)
			}
			c.LaughPoints += 3
			text := fmt.Sprintf("Стачка в стране %s: рабочие остановили заводы и вышли на площадь с плакатами «Хлеба и зрелищ, и это не про театр». Казна −5%%, рабочие −2, +3 смеха", c.Name)
			e.industrialNews(c, text)
		}
	}
	if c.IndustrialStage < 3 && e.IndustrialProgress(c) >= IndustrialStageThreshold(c.IndustrialStage+1) {
		e.raiseIndustrialStage(c)
	}
	if c.ID != e.PlayerCountry {
		e.aiIndustrialAge(c)
	}
}

func (e *Engine) aiIndustrialAge(c *Country) {
	if c == nil || c.Era < EraIndustrial || !c.IndustrialReady {
		return
	}
	if c.IndustrialPath == "" {
		c.IndustrialPath = aiIndustrialPath(c)
	}
	if c.LaborStance == "" && c.LaborMovement >= 25 {
		// ИИ выбирает стойкость по характеру страны: большинство договаривается
		// с рабочими, но некоторые держат потогонную систему (и получают споры).
		prefs := []string{"partnership"}
		switch stableHash(c.ID, "industrial-ai-labor") % 3 {
		case 0:
			prefs = []string{"sweatshop", "partnership"}
		case 1:
			prefs = []string{"soviets", "partnership"}
		}
		for _, stance := range prefs {
			if e.CanChooseIndustrialLaborStance(c, stance) == nil {
				_ = e.ChooseIndustrialLaborStance(c.ID, stance)
				break
			}
		}
	}
	if e.Time%5 != int(stableHash(c.ID, "industrial-ai")%5) {
		return
	}
	step := e.Time / 5
	// Предприятия: раз в ~20 дней.
	if (step+int(stableHash(c.ID, "industrial-ai-ent")%4))%4 == 0 {
		for _, ent := range industrialEnterpriseDefs {
			if e.CanCommissionEnterprise(c, ent.ID) == nil {
				_ = e.CommissionEnterprise(c.ID, ent.ID)
				break
			}
		}
	}
	// Железная дорога: раз в ~20 дней, если есть деньги на стройку и запас.
	if c.IndustrialRailway == nil && c.Treasury > 140 &&
		(step+int(stableHash(c.ID, "industrial-ai-rail")%4))%4 == 0 &&
		e.CanStartIndustrialRailway(c) == nil {
		_ = e.StartIndustrialRailway(c.ID)
	}
}
