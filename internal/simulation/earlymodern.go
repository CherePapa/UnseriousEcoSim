package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// «Порох и типографии» (0.26): слой Раннего Нового времени — стадии,
// путь развития, институты, королевские займы, колониальные экспедиции
// и Реформация (ересь). Включается через EnsureEarlyModernAge.
const (
	EarlyModernStagesCount       = 4
	EarlyModernInstitutionPoints = 10
	EarlyModernLoanPoints        = 6
	EarlyModernExpeditionPoints  = 10
	EarlyModernLoanCooldownDays  = 45
	EarlyModernLoanBase          = 120.0
	EarlyModernLoanAbsolutism    = 40.0
	EarlyModernExpeditionCost    = 40.0
	EarlyModernExpeditionDays    = 12
	EarlyModernPathChangeCost    = 80.0
	EarlyModernPathChangeLaugh   = 10.0
	EarlyModernHeresyCost        = 60.0
	EarlyModernHeresyLaugh       = 8.0
	EarlyModernHeresySpread      = 0.25
	EarlyModernHeresyUnrestAt    = 60.0
)

var earlyModernStageTitles = []string{"Реформация", "Абсолютизм", "Меркантилизм", "Просвещённый век"}
var earlyModernStageThresholds = []int{0, 30, 80, 150}

// EarlyModernStageTitle — название стадии Раннего Нового времени (0..3).
func EarlyModernStageTitle(stage int) string {
	if stage < 0 {
		stage = 0
	}
	if stage >= len(earlyModernStageTitles) {
		stage = len(earlyModernStageTitles) - 1
	}
	return earlyModernStageTitles[stage]
}

// EarlyModernStageThreshold — сколько очков нужно для стадии stage.
func EarlyModernStageThreshold(stage int) int {
	if stage < 0 || stage >= len(earlyModernStageThresholds) {
		return earlyModernStageThresholds[len(earlyModernStageThresholds)-1]
	}
	return earlyModernStageThresholds[stage]
}

// EarlyModernExpedition — активная колониальная экспедиция.
type EarlyModernExpedition struct {
	DaysLeft int `json:"days_left"`
	Success  int `json:"success"`
}

// EarlyModernPathDef — путь развития Раннего Нового времени.
type EarlyModernPathDef struct {
	ID              string
	Title           string
	Description     string
	Motto           string
	Mods            gamedata.Modifiers
	LoanBonus       float64
	ExpeditionBonus int
	LaughPerTick    float64
}

var earlyModernPathDefs = []EarlyModernPathDef{
	{
		ID: "absolutism", Title: "Королевский абсолютизм",
		Description: "Один монарх, один закон, одна казна и очень длинная очередь просителей. Войско и пшеница крепче, а королевский заём даёт больше золота.",
		Motto:       "Государство — это я, и это взаимно",
		Mods:        gamedata.Modifiers{ArmyMult: 0.05, Production: map[string]float64{"wheat": 0.05}},
		LoanBonus:   40, LaughPerTick: 0.02,
	},
	{
		ID: "reformation", Title: "Реформация",
		Description:  "Своя вера, свои типографии и свои переводы Писания. Наука идёт вперёд, а ересь распространяется медленнее: церковь уже реформирована.",
		Motto:        "Каждый читает сам — и это подозрительно",
		Mods:         gamedata.Modifiers{ResearchMult: 0.05, Production: map[string]float64{"paper": 0.05}},
		LaughPerTick: 0.03,
	},
	{
		ID: "mercantilism", Title: "Меркантилизм",
		Description:     "Государство считает каждую монету, а потом пересчитывает ещё раз. Торговля и соль в цене, а колониальные экспедиции успешнее.",
		Motto:           "Внешняя торговля должна быть с плюсом, а лучше с двумя",
		Mods:            gamedata.Modifiers{TradeMult: 0.06, Production: map[string]float64{"salt": 0.06, "fish": 0.04}},
		ExpeditionBonus: 10, LaughPerTick: 0.02,
	},
	{
		ID: "scientific", Title: "Научная революция",
		Description:     "Обсерватории, линзы и привычка всё проверять. Наука заметно растёт, а карты и приборы помогают экспедициям.",
		Motto:           "А давайте проверим?",
		Mods:            gamedata.Modifiers{ResearchMult: 0.06, Production: map[string]float64{"glass": 0.05}},
		ExpeditionBonus: 5, LaughPerTick: 0.02,
	},
}

// EarlyModernPaths возвращает каталог путей развития.
func EarlyModernPaths() []EarlyModernPathDef {
	return append([]EarlyModernPathDef(nil), earlyModernPathDefs...)
}

// LookupEarlyModernPath ищет путь развития по ID.
func LookupEarlyModernPath(id string) (EarlyModernPathDef, bool) {
	for _, p := range earlyModernPathDefs {
		if p.ID == id {
			return p, true
		}
	}
	return EarlyModernPathDef{}, false
}

// EarlyModernPathTitle — название пути развития.
func EarlyModernPathTitle(id string) string {
	if p, ok := LookupEarlyModernPath(id); ok {
		return p.Title
	}
	return ""
}

func aiEarlyModernPath(c *Country) string {
	if c == nil {
		return "absolutism"
	}
	h := stableHash(c.ID, "early-modern-path")
	return earlyModernPathDefs[int(h%uint32(len(earlyModernPathDefs)))].ID
}

// EarlyModernInstitutionDef — институт Раннего Нового времени.
type EarlyModernInstitutionDef struct {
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

var earlyModernInstitutionDefs = []EarlyModernInstitutionDef{
	{
		ID: "stock_exchange", Title: "Биржа",
		Description:  "Здание с колоннами, где кричат, машут бумагами и делают состояния (иногда за один день). Торговля идёт бойче, а горожане и капиталисты довольны.",
		Motto:        "Купил слух — продал мешок",
		CostTreasury: 100, CostGoods: map[string]float64{"stone": 20, "paper": 15, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.05}, Laugh: 8, Prestige: 1,
		Loyalty: map[string]float64{"burghers": 3, "capitalists": 2},
	},
	{
		ID: "observatory", Title: "Обсерватория",
		Description:  "Башня с телескопом, где звёзды считают, кометы обсуждают, а гуси перелетают по расписанию. Наука прирастает.",
		Motto:        "Звёзды ближе, чем кажется",
		CostTreasury: 110, CostGoods: map[string]float64{"stone": 30, "glass": 20, "tools": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.05}, Laugh: 7, Prestige: 1,
		Loyalty: map[string]float64{"clergy": 1, "burghers": 1},
	},
	{
		ID: "printing_house", Title: "Типография",
		Description:  "Станки печатают книги, указы и «Жёлтую газету» тиражом, о котором раньше и не мечтали. Знания и торговля растут, а сплетни становятся массовыми.",
		Motto:        "Что напечатано — то не вырубишь топором",
		CostTreasury: 90, CostGoods: map[string]float64{"wood": 20, "paper": 25, "tools": 10},
		Mods: gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.02}, Laugh: 8,
		Loyalty: map[string]float64{"burghers": 2, "workers": 1},
	},
	{
		ID: "academy", Title: "Академия",
		Description:  "Учёное собрание с гербом, уставом и вечным спором о том, сколько гусей поместится на кончике пера. Наука и престиж растут.",
		Motto:        "Спасибо, я уже поспорил",
		CostTreasury: 120, CostGoods: map[string]float64{"stone": 30, "paper": 25, "glass": 10},
		Mods: gamedata.Modifiers{ResearchMult: 0.06}, Laugh: 7, Prestige: 2,
		Loyalty: map[string]float64{"clergy": 1, "burghers": 2},
	},
	{
		ID: "customs_house", Title: "Таможня",
		Description:  "Застава, где проверяют каждый тюк и находят пошлину даже там, где её не было. Торговля богатеет, а горожане привыкают к очередям.",
		Motto:        "Всё проверим, всё запишем, всё возьмём",
		CostTreasury: 95, CostGoods: map[string]float64{"stone": 25, "wood": 15, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.05}, Laugh: 5,
		Loyalty: map[string]float64{"burghers": 2},
	},
	{
		ID: "naval_port", Title: "Морской порт",
		Description:  "Причалы, склады, краны и вечно недовольные грузчики. Рыба и торговля идут бойче, а корабли наконец есть где приткнуть.",
		Motto:        "Море кормит, море и считает",
		CostTreasury: 100, CostGoods: map[string]float64{"stone": 25, "wood": 25, "tools": 15},
		Mods: gamedata.Modifiers{TradeMult: 0.03, Production: map[string]float64{"fish": 0.06}}, Laugh: 6,
		Loyalty: map[string]float64{"burghers": 2, "workers": 1},
	},
	{
		ID: "musketeer_school", Title: "Мушкетёрская школа",
		Description:  "Плац, пороховой склад и сержант с громовым голосом. Полки получают закалённых стрелков, а знать — повод носить плащ и шпагу.",
		Motto:        "Стой ровно, дыши реже, стреляй дружно",
		CostTreasury: 105, CostGoods: map[string]float64{"stone": 20, "iron": 20, "gunpowder": 10},
		Mods: gamedata.Modifiers{ArmyMult: 0.05}, Laugh: 6, Legitimacy: 1, Prestige: 1,
		Loyalty: map[string]float64{"nobility": 2, "workers": 1},
	},
	{
		ID: "charter_company", Title: "Дом компаний",
		Description:  "Контора, где составляют уставы дальних плаваний, делят будущие прибыли и спорят, кто виноват в прошлых убытках. Торговля и экспедиции в выигрыше.",
		Motto:        "Прибыль разделим честно, убытки — поровну",
		CostTreasury: 115, CostGoods: map[string]float64{"paper": 15, "tools": 15, "cloth": 15},
		Mods: gamedata.Modifiers{TradeMult: 0.04, Production: map[string]float64{"tea": 0.05}}, Laugh: 7, Prestige: 1,
		Loyalty: map[string]float64{"capitalists": 3, "burghers": 1},
	},
}

// EarlyModernInstitutions возвращает каталог институтов.
func EarlyModernInstitutions() []EarlyModernInstitutionDef {
	return append([]EarlyModernInstitutionDef(nil), earlyModernInstitutionDefs...)
}

// LookupEarlyModernInstitution ищет институт по ID.
func LookupEarlyModernInstitution(id string) (EarlyModernInstitutionDef, bool) {
	for _, inst := range earlyModernInstitutionDefs {
		if inst.ID == id {
			return inst, true
		}
	}
	return EarlyModernInstitutionDef{}, false
}

// HeresyStanceDef — стойкость страны к Реформации и ереси.
type HeresyStanceDef struct {
	ID           string
	Title        string
	Description  string
	Motto        string
	Mods         gamedata.Modifiers
	LaughPerTick float64
}

var heresyStanceDefs = []HeresyStanceDef{
	{
		ID: "tolerate", Title: "Веротерпимость",
		Description: "Пусть верят как хотят: наука и торговля выигрывают от свободных умов, но ересь расползается быстрее. Волнений из-за веры не будет.",
		Motto:       "Каждый молится по-своему, а налоги платит одинаково",
		Mods:        gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.02}, LaughPerTick: 0.02,
	},
	{
		ID: "suppress", Title: "Костёр инквизиции",
		Description: "Ересь выжигают на площадях: сразу −45 ереси, духовенство и знать в восторге, горожане и рабочие в ужасе. Наука немного проседает, войско — крепче.",
		Motto:       "Нет ереси — нет вопроса",
		Mods:        gamedata.Modifiers{ResearchMult: -0.02, ArmyMult: 0.02},
	},
	{
		ID: "lead", Title: "Своя церковь",
		Description: "Нельзя победить Реформацию — её можно возглавить. Требует ереси не ниже 30: ересь становится государственной верой (остаётся 8), духовенство и знать в ярости, горожане и рабочие ликуют, легитимность −5, наука и торговля в плюсе.",
		Motto:       "Если не можешь запретить — возглавь и возьми десятину",
		Mods:        gamedata.Modifiers{ResearchMult: 0.05, TradeMult: 0.03, ArmyMult: 0.02}, LaughPerTick: 0.03,
	},
}

// HeresyStances возвращает каталог стоек к ереси.
func HeresyStances() []HeresyStanceDef {
	return append([]HeresyStanceDef(nil), heresyStanceDefs...)
}

// LookupHeresyStance ищет стойкость по ID.
func LookupHeresyStance(id string) (HeresyStanceDef, bool) {
	for _, s := range heresyStanceDefs {
		if s.ID == id {
			return s, true
		}
	}
	return HeresyStanceDef{}, false
}

// HeresyStanceTitle — название стойкости.
func HeresyStanceTitle(id string) string {
	if s, ok := LookupHeresyStance(id); ok {
		return s.Title
	}
	return ""
}

// EnsureEarlyModernAge готовит слой Раннего Нового времени (идемпотентно).
func (e *Engine) EnsureEarlyModernAge(c *Country) {
	if e == nil || c == nil {
		return
	}
	if !c.EarlyModernReady {
		c.EarlyModernReady = true
	}
	if c.Era > EraEarlyModern {
		c.EarlyModernStage = 3
		if c.EarlyModernExpedition != nil {
			c.EarlyModernExpedition = nil
		}
		return
	}
	if c.Era < EraEarlyModern {
		return
	}
	if c.EarlyModernPath == "" && e.PlayerCountry != "" && c.ID != e.PlayerCountry {
		c.EarlyModernPath = aiEarlyModernPath(c)
	}
	for c.EarlyModernStage < 3 && e.EarlyModernProgress(c) >= EarlyModernStageThreshold(c.EarlyModernStage+1) {
		c.EarlyModernStage++
	}
}

// EnsureEarlyModernAges включает «Порох и типографии» для всех стран живой партии.
func (e *Engine) EnsureEarlyModernAges() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsureEarlyModernAge(e.Countries[id])
	}
}

// EarlyModernProgress — очки Раннего Нового времени.
func (e *Engine) EarlyModernProgress(c *Country) int {
	if c == nil || !c.EarlyModernReady {
		return 0
	}
	if c.Era > EraEarlyModern {
		return EarlyModernStageThreshold(3)
	}
	if c.Era < EraEarlyModern {
		return 0
	}
	pts := c.EarlyModernPoints
	for _, id := range c.Techs {
		if tech, ok := LookupTech(id); ok && tech.Era == "early_modern" && tech.SetsEra == "" {
			pts += 5
		}
	}
	pts += len(c.EarlyModernInstitutions) * 8
	if c.EarlyModernPath != "" {
		pts += 5
	}
	loans := c.EarlyModernLoans * 2
	if loans > 10 {
		loans = 10
	}
	pts += loans
	exp := c.EarlyModernExpeditionsDone * 2
	if exp > 10 {
		exp = 10
	}
	pts += exp
	if c.HeresyStance != "" {
		pts += 5
	}
	routes := 0
	for _, r := range e.TradeRoutes {
		if r != nil && (r.From == c.ID || r.To == c.ID) && routes < 4 {
			pts += 4
			routes++
		}
	}
	for _, id := range c.Laws {
		if law, ok := LookupLaw(id); ok && law.MinEra == "early_modern" {
			pts += 4
		}
	}
	if pts > 999 {
		pts = 999
	}
	return e.scaleEraPoints(pts)
}

// EarlyModernNextThreshold — сколько очков нужно для следующей стадии.
func EarlyModernNextThreshold(c *Country) int {
	if c == nil || !c.EarlyModernReady || c.Era != EraEarlyModern || c.EarlyModernStage >= 3 {
		return 0
	}
	return EarlyModernStageThreshold(c.EarlyModernStage + 1)
}

func (e *Engine) earlyModernNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func (e *Engine) raiseEarlyModernStage(c *Country) {
	if c == nil || c.EarlyModernStage >= 3 {
		return
	}
	c.EarlyModernStage++
	stage := c.EarlyModernStage
	if e.Soften {
		// 0.35: эпохи стали заметно выгоднее (только в живой партии).
		c.LaughPoints += eraStageLaugh(EraEarlyModern, stage)
		c.Treasury += eraStageTreasury(EraEarlyModern, stage)
	} else {
		c.LaughPoints += float64(3 + 2*stage)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
		e.addDynastyPrestige(c, 2)
	}
	text := fmt.Sprintf("Страна %s вступила в новую стадию Раннего Нового времени: «%s»!", c.Name, EarlyModernStageTitle(stage))
	if stage == 3 {
		text += " Путь в Индустриальную эру открыт — осталось изучить «Паровой двигатель»."
	}
	e.earlyModernNews(c, text)
}

// AdvanceEarlyModernStage добровольно поднимает стадию, если хватает очков.
func (e *Engine) AdvanceEarlyModernStage(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	e.EnsureEarlyModernAge(c)
	if c.Era < EraEarlyModern {
		return errors.New("Раннее Новое время ещё не наступило")
	}
	if c.Era > EraEarlyModern {
		return errors.New("Раннее Новое время уже позади")
	}
	if c.EarlyModernStage >= 3 {
		return errors.New("страна уже на стадии «Просвещённый век»")
	}
	need := EarlyModernStageThreshold(c.EarlyModernStage + 1)
	if got := e.EarlyModernProgress(c); got < need {
		return fmt.Errorf("нужно %d очков Раннего Нового времени (сейчас %d)", need, got)
	}
	e.raiseEarlyModernStage(c)
	return nil
}

// earlyModernResearchBlocked закрывает Индустриальную эру до стадии «Просвещённый век».
func (e *Engine) earlyModernResearchBlocked(c *Country, tech gamedata.Tech) string {
	if c == nil || !c.EarlyModernReady || c.Era != EraEarlyModern || tech.SetsEra != "industrial" {
		return ""
	}
	if c.EarlyModernStage >= 3 {
		return ""
	}
	return fmt.Sprintf("Индустриальная эра откроется на стадии «%s»: порох и типографии ещё не отпечатали историю (сейчас «%s», очки Раннего Нового времени %d/%d)",
		EarlyModernStageTitle(3), EarlyModernStageTitle(c.EarlyModernStage), e.EarlyModernProgress(c), EarlyModernStageThreshold(3))
}

// EarlyModernResearchBlocked — публичная проверка гейта для интерфейса.
func (e *Engine) EarlyModernResearchBlocked(c *Country, tech gamedata.Tech) string {
	return e.earlyModernResearchBlocked(c, tech)
}

func hasEarlyModernTech(c *Country, techID string) bool {
	return c != nil && containsString(c.Techs, techID)
}

// ---------- Путь развития ----------

// CanChooseEarlyModernPath проверяет выбор/смену пути развития.
func (e *Engine) CanChooseEarlyModernPath(c *Country, pathID string) error {
	if _, ok := LookupEarlyModernPath(pathID); !ok {
		return errors.New("неизвестный путь развития")
	}
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.EarlyModernReady {
		e.EnsureEarlyModernAge(c)
	}
	if c.Era != EraEarlyModern {
		return errors.New("путь развития выбирают только в Раннем Новом времени")
	}
	if c.EarlyModernPath == pathID {
		return errors.New("этот путь уже избран")
	}
	if c.EarlyModernPath != "" {
		if c.Treasury+1e-9 < EarlyModernPathChangeCost {
			return fmt.Errorf("на смену пути нужно %.0f казны", EarlyModernPathChangeCost)
		}
		if c.LaughPoints+1e-9 < EarlyModernPathChangeLaugh {
			return fmt.Errorf("за смену пути просят %.0f очков смеха", EarlyModernPathChangeLaugh)
		}
	}
	return nil
}

// ChooseEarlyModernPath выбирает путь развития (первый — бесплатно).
func (e *Engine) ChooseEarlyModernPath(countryID, pathID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseEarlyModernPath(c, pathID); err != nil {
		return err
	}
	def, _ := LookupEarlyModernPath(pathID)
	changed := c.EarlyModernPath != ""
	if changed {
		c.Treasury -= EarlyModernPathChangeCost
		c.LaughPoints -= EarlyModernPathChangeLaugh
	}
	c.EarlyModernPath = pathID
	c.EarlyModernPoints += 4
	c.LaughPoints += 5
	text := fmt.Sprintf("В стране %s избран путь развития «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	if changed {
		text = fmt.Sprintf("Страна %s сменила путь развития на «%s»: прежние советники ушли в отставку, прихватив архивы. «%s»", c.Name, def.Title, def.Motto)
	}
	e.earlyModernNews(c, text)
	return nil
}

// ---------- Институты ----------

// EarlyModernInstitutionCost — цена института с учётом «Научного метода».
func EarlyModernInstitutionCost(c *Country, def EarlyModernInstitutionDef) (float64, map[string]float64) {
	mult := 1.0
	if hasEarlyModernTech(c, "scientific_method") {
		mult -= 0.15
	}
	return math.Round(def.CostTreasury*mult*10) / 10, def.CostGoods
}

// CanCommissionInstitution проверяет доступность института.
func (e *Engine) CanCommissionInstitution(c *Country, instID string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.EarlyModernReady {
		e.EnsureEarlyModernAge(c)
	}
	if c.Era < EraEarlyModern {
		return errors.New("институты появляются в Раннем Новом времени")
	}
	if c.Era > EraEarlyModern {
		return errors.New("Раннее Новое время уже позади — институты стали классикой")
	}
	def, ok := LookupEarlyModernInstitution(instID)
	if !ok {
		return errors.New("неизвестный институт")
	}
	if containsString(c.EarlyModernInstitutions, instID) {
		return errors.New("этот институт уже учреждён")
	}
	treasury, goods := EarlyModernInstitutionCost(c, def)
	if c.Treasury+1e-9 < treasury {
		return fmt.Errorf("на институт нужно %.1f казны", treasury)
	}
	for good, need := range goods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для института не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// CommissionInstitution учреждает институт с постоянным бонусом.
func (e *Engine) CommissionInstitution(countryID, instID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanCommissionInstitution(c, instID); err != nil {
		return err
	}
	def, _ := LookupEarlyModernInstitution(instID)
	treasury, goods := EarlyModernInstitutionCost(c, def)
	c.Treasury -= treasury
	for good, need := range goods {
		spendResource(c, good, need)
	}
	c.EarlyModernInstitutions = append(c.EarlyModernInstitutions, instID)
	c.EarlyModernPoints += EarlyModernInstitutionPoints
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
	text := fmt.Sprintf("В стране %s учреждён институт «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	e.earlyModernNews(c, text)
	return nil
}

// ---------- Королевские займы ----------

// CanTakeRoyalLoan проверяет возможность королевского займа.
func (e *Engine) CanTakeRoyalLoan(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.EarlyModernReady {
		e.EnsureEarlyModernAge(c)
	}
	if c.Era != EraEarlyModern {
		return errors.New("королевские займы берут только в Раннем Новом времени")
	}
	if c.EarlyModernLoanCooldown > 0 {
		return fmt.Errorf("следующий заём доступен через %d дн.", c.EarlyModernLoanCooldown)
	}
	return nil
}

// TakeRoyalLoan берёт королевский заём: казна растёт, горожане и крестьяне ворчат.
func (e *Engine) TakeRoyalLoan(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanTakeRoyalLoan(c); err != nil {
		return err
	}
	amount := EarlyModernLoanBase
	if c.EarlyModernPath == "absolutism" {
		amount += EarlyModernLoanAbsolutism
	}
	c.Treasury += amount
	c.EarlyModernLoanCooldown = EarlyModernLoanCooldownDays
	c.EarlyModernLoans++
	c.EarlyModernPoints += EarlyModernLoanPoints
	e.applyLoyaltyShift(c, map[string]float64{"burghers": -3, "peasants": -2}, 1)
	text := fmt.Sprintf("Королевский заём в стране %s: казна +%.0f, но горожане и крестьяне ворчат (−3/−2 лояльности). +%d очков Раннего Нового времени", c.Name, amount, EarlyModernLoanPoints)
	e.earlyModernNews(c, text)
	return nil
}

// ---------- Колониальные экспедиции ----------

// EarlyModernExpeditionSuccess — оценка шанса успеха колониальной экспедиции.
func EarlyModernExpeditionSuccess(e *Engine, c *Country) int {
	if e == nil || c == nil {
		return 0
	}
	success := 50
	if c.EarlyModernPath != "" {
		if p, ok := LookupEarlyModernPath(c.EarlyModernPath); ok {
			success += p.ExpeditionBonus
		}
	}
	if hasEarlyModernTech(c, "joint_stock") {
		success += 8
	}
	if hasEarlyModernTech(c, "cartography") {
		success += 8
	}
	if e.World != nil {
		for _, t := range e.World.TilesByOwner(c.ID) {
			if t != nil && e.World.IsCoastal(t) {
				success += 5
				break
			}
		}
	}
	success += len(c.EarlyModernInstitutions)
	return clampRange(success, 15, 95)
}

// CanStartEarlyModernExpedition проверяет, можно ли снарядить экспедицию.
func (e *Engine) CanStartEarlyModernExpedition(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.EarlyModernReady {
		e.EnsureEarlyModernAge(c)
	}
	if c.Era != EraEarlyModern {
		return errors.New("колониальные экспедиции снаряжают только в Раннем Новом времени")
	}
	if c.EarlyModernExpedition != nil {
		return fmt.Errorf("экспедиция уже в пути: осталось %d дн.", c.EarlyModernExpedition.DaysLeft)
	}
	if c.Treasury+1e-9 < EarlyModernExpeditionCost {
		return fmt.Errorf("на экспедицию нужно %.0f казны", EarlyModernExpeditionCost)
	}
	if resourceQuantity(c, "tools")+1e-9 < 15 {
		return errors.New("кораблю нужно 15 инструментов")
	}
	if resourceQuantity(c, "wood")+1e-9 < 10 {
		return errors.New("на обшивку нужно 10 дерева")
	}
	return nil
}

// StartEarlyModernExpedition снаряжает колониальную экспедицию.
func (e *Engine) StartEarlyModernExpedition(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanStartEarlyModernExpedition(c); err != nil {
		return err
	}
	c.Treasury -= EarlyModernExpeditionCost
	spendResource(c, "tools", 15)
	spendResource(c, "wood", 10)
	days := EarlyModernExpeditionDays
	if hasEarlyModernTech(c, "cartography") {
		days -= 2
	}
	success := EarlyModernExpeditionSuccess(e, c)
	c.EarlyModernExpedition = &EarlyModernExpedition{DaysLeft: days, Success: success}
	text := fmt.Sprintf("Колониальная экспедиция страны %s отправилась за моря: %d дн. в пути, шанс успеха %d%% (гусь-штурман уже на борту)", c.Name, days, success)
	e.earlyModernNews(c, text)
	return nil
}

func (e *Engine) resolveEarlyModernExpedition(c *Country) {
	if c == nil || c.EarlyModernExpedition == nil {
		return
	}
	exp := c.EarlyModernExpedition
	c.EarlyModernExpedition = nil
	roll := int(stableHash(c.ID, "early-modern-expedition", fmt.Sprintf("%d", e.Time)) % 100)
	if roll < exp.Success {
		c.EarlyModernExpeditionsDone++
		c.EarlyModernPoints += EarlyModernExpeditionPoints
		c.LaughPoints += 6
		c.Treasury += 160
		addResource(c, "tea", 25)
		addResource(c, "salt", 25)
		if c.DynastyReady {
			e.addDynastyPrestige(c, 2)
		}
		text := fmt.Sprintf("Колониальная экспедиция страны %s вернулась с триумфом: заморские товары (чай +25, соль +25), казна +160, +%d очков Раннего Нового времени, +6 смеха и +2 престижа дома", c.Name, EarlyModernExpeditionPoints)
		e.earlyModernNews(c, text)
		return
	}
	c.EarlyModernExpeditionsFailed++
	c.EarlyModernPoints += 2
	c.LaughPoints += 1
	text := fmt.Sprintf("Экспедиция страны %s сгинула в неизвестности (вернулся только гусь-штурман с картой, где всё наоборот). +2 очка Раннего Нового времени и +1 смеха", c.Name)
	e.earlyModernNews(c, text)
}

// ---------- Реформация и ересь ----------

// CanChooseHeresyStance проверяет выбор/смену стойкости к ереси.
func (e *Engine) CanChooseHeresyStance(c *Country, stanceID string) error {
	if _, ok := LookupHeresyStance(stanceID); !ok {
		return errors.New("неизвестная стойкость к ереси")
	}
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.EarlyModernReady {
		e.EnsureEarlyModernAge(c)
	}
	if c.Era != EraEarlyModern {
		return errors.New("вопросы веры решают только в Раннем Новом времени")
	}
	if c.HeresyStance == stanceID {
		return errors.New("эта стойкость уже выбрана")
	}
	if stanceID == "lead" && c.Heresy+1e-9 < 30 {
		return fmt.Errorf("возглавить ересь можно при ереси не ниже 30 (сейчас %.0f)", c.Heresy)
	}
	if c.HeresyStance != "" {
		if c.Treasury+1e-9 < EarlyModernHeresyCost {
			return fmt.Errorf("на смену стойкости нужно %.0f казны", EarlyModernHeresyCost)
		}
		if c.LaughPoints+1e-9 < EarlyModernHeresyLaugh {
			return fmt.Errorf("за смену стойкости просят %.0f очков смеха", EarlyModernHeresyLaugh)
		}
	}
	return nil
}

// ChooseHeresyStance выбирает стойкость к ереси (первая — бесплатно).
func (e *Engine) ChooseHeresyStance(countryID, stanceID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseHeresyStance(c, stanceID); err != nil {
		return err
	}
	def, _ := LookupHeresyStance(stanceID)
	changed := c.HeresyStance != ""
	if changed {
		c.Treasury -= EarlyModernHeresyCost
		c.LaughPoints -= EarlyModernHeresyLaugh
	}
	c.HeresyStance = stanceID
	c.EarlyModernPoints += 4
	c.LaughPoints += 5
	text := fmt.Sprintf("В стране %s выбрана стойкость к ереси «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	switch stanceID {
	case "suppress":
		before := c.Heresy
		c.Heresy = clampFloat(c.Heresy-45, 0, 100)
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"clergy": 4, "nobility": 2, "burghers": -2, "workers": -2}, 1)
		}
		text = fmt.Sprintf("В стране %s — «%s»: ересь выжжена с %.0f до %.0f, духовенство и знать в восторге, горожане и рабочие в ужасе. «%s»",
			c.Name, def.Title, before, c.Heresy, def.Motto)
	case "lead":
		c.Heresy = 8
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"clergy": -4, "nobility": -2, "burghers": 3, "workers": 3, "peasants": 2}, 1)
		}
		if c.DynastyReady {
			e.addLegitimacy(c, -5)
		}
		c.EarlyModernPoints += 10
		c.LaughPoints += 10
		text = fmt.Sprintf("Страна %s возглавила Реформацию: своя церковь учреждена (ересь 8), духовенство и знать в ярости, горожане и рабочие ликуют, легитимность −5. «%s»", c.Name, def.Motto)
	}
	e.earlyModernNews(c, text)
	return nil
}

// ---------- Ежедневный тик ----------

func (e *Engine) processEarlyModernAge(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.EarlyModernReady {
		return
	}
	if c.Era < EraEarlyModern {
		return
	}
	if c.Era > EraEarlyModern {
		if c.EarlyModernStage < 3 {
			c.EarlyModernStage = 3
		}
		if c.EarlyModernExpedition != nil {
			c.EarlyModernExpedition = nil
		}
		return
	}
	if c.EarlyModernPath == "" && c.ID != e.PlayerCountry {
		c.EarlyModernPath = aiEarlyModernPath(c)
	}
	if c.EarlyModernPath != "" {
		if p, ok := LookupEarlyModernPath(c.EarlyModernPath); ok && p.LaughPerTick > 0 {
			c.LaughPoints += p.LaughPerTick
		}
	}
	if c.HeresyStance != "" {
		if s, ok := LookupHeresyStance(c.HeresyStance); ok && s.LaughPerTick > 0 {
			c.LaughPoints += s.LaughPerTick
		}
	}
	if c.EarlyModernLoanCooldown > 0 {
		c.EarlyModernLoanCooldown--
	}
	if c.EarlyModernExpedition != nil {
		c.EarlyModernExpedition.DaysLeft--
		if c.EarlyModernExpedition.DaysLeft <= 0 {
			e.resolveEarlyModernExpedition(c)
		}
	}
	// Реформация: ересь медленно расползается по стране.
	spread := EarlyModernHeresySpread
	switch c.EarlyModernPath {
	case "reformation":
		spread *= 0.6
	}
	switch c.HeresyStance {
	case "suppress":
		spread *= 0.35
	case "tolerate":
		spread *= 1.15
	case "lead":
		spread *= 0.5
	}
	// Законы о вере тоже влияют на распространение ереси.
	if lawActive(c, "law_edict_toleration") || lawActive(c, "law_religious_tolerance") {
		spread *= 1.15
	}
	if lawActive(c, "law_state_church") || lawActive(c, "law_imperial_cult") {
		spread *= 0.85
	}
	if lawActive(c, "law_monastic_rule") {
		spread *= 0.9
	}
	c.Heresy = clampFloat(c.Heresy+spread, 0, 100)
	if c.Heresy >= EarlyModernHeresyUnrestAt && c.HeresyStance != "tolerate" && c.HeresyStance != "lead" && e.Time%30 == 0 {
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"clergy": -3, "peasants": -2}, 1)
		}
		c.LaughPoints += 2
		text := fmt.Sprintf("Религиозные волнения в стране %s: ересь достигла %.0f%% — духовенство и крестьяне ропщут. +2 смеха (черпают в спорах)", c.Name, c.Heresy)
		e.earlyModernNews(c, text)
	}
	if c.EarlyModernStage < 3 && e.EarlyModernProgress(c) >= EarlyModernStageThreshold(c.EarlyModernStage+1) {
		e.raiseEarlyModernStage(c)
	}
	if c.ID != e.PlayerCountry {
		e.aiEarlyModernAge(c)
	}
}

func (e *Engine) aiEarlyModernAge(c *Country) {
	if c == nil || c.Era != EraEarlyModern || !c.EarlyModernReady {
		return
	}
	if c.EarlyModernPath == "" {
		c.EarlyModernPath = aiEarlyModernPath(c)
	}
	// ИИ выбирает стойкость к ереси, когда та становится заметной.
	if c.HeresyStance == "" && c.Heresy >= 25 && e.CanChooseHeresyStance(c, "suppress") == nil {
		_ = e.ChooseHeresyStance(c.ID, "suppress")
	}
	if e.Time%5 != int(stableHash(c.ID, "early-modern-ai")%5) {
		return
	}
	step := e.Time / 5
	// Институты: раз в ~20 дней.
	if (step+int(stableHash(c.ID, "early-modern-ai-inst")%4))%4 == 0 {
		for _, inst := range earlyModernInstitutionDefs {
			if e.CanCommissionInstitution(c, inst.ID) == nil {
				_ = e.CommissionInstitution(c.ID, inst.ID)
				break
			}
		}
	}
	// Королевский заём: если казна совсем пуста.
	if c.Treasury < 10 && e.CanTakeRoyalLoan(c) == nil && (step+int(stableHash(c.ID, "early-modern-ai-loan")%6))%6 == 0 {
		_ = e.TakeRoyalLoan(c.ID)
	}
	// Экспедиция: раз в ~20 дней, если есть деньги и ресурсы.
	if c.EarlyModernExpedition == nil && c.Treasury > 120 && (step+int(stableHash(c.ID, "early-modern-ai-exp")%4))%4 == 0 && e.CanStartEarlyModernExpedition(c) == nil {
		_ = e.StartEarlyModernExpedition(c.ID)
	}
}
