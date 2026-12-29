package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// «Бронза и клинопись» (0.15): слой Бронзового века — стадии, писец,
// клинописные таблички, колесницы и караваны. Включается через EnsureBronzeAge
// (StartGame/LoadGame), поэтому старые точные тесты движка без BronzeReady
// остаются прежними.
const (
	BronzeStagesCount         = 4
	BronzeChariotBaseCap      = 5
	BronzeChariotTechCap      = 8
	BronzeChariotCostTreasury = 45.0
	BronzeChariotParadeCd     = 30
	BronzeParadeCostTreasury  = 25.0
	BronzeCaravanCostTreasury = 25.0
	BronzeCaravanBaseDays     = 10
	BronzeTabletPoints        = 10
	BronzeChariotPoints       = 6
	BronzeParadePoints        = 8
	BronzeCaravanPoints       = 10
)

var bronzeStageTitles = []string{"Ранняя бронза", "Города-государства", "Царства", "Первая держава"}
var bronzeStageThresholds = []int{0, 25, 65, 130}

// BronzeStageTitle — название стадии Бронзового века (0..3).
func BronzeStageTitle(stage int) string {
	if stage < 0 {
		stage = 0
	}
	if stage >= len(bronzeStageTitles) {
		stage = len(bronzeStageTitles) - 1
	}
	return bronzeStageTitles[stage]
}

// BronzeStageThreshold — сколько очков бронзы нужно для стадии stage.
func BronzeStageThreshold(stage int) int {
	if stage < 0 || stage >= len(bronzeStageThresholds) {
		return bronzeStageThresholds[len(bronzeStageThresholds)-1]
	}
	return bronzeStageThresholds[stage]
}

// BronzeScribe — главный писец Бронзового века.
type BronzeScribe struct {
	Name  string `json:"name"`
	Trait string `json:"trait"` // accountant | lawkeeper | stargazer | envoy
}

// BronzeCaravan — активный торговый караван.
type BronzeCaravan struct {
	TargetID   string  `json:"target_id"`
	TargetName string  `json:"target_name,omitempty"`
	DaysLeft   int     `json:"days_left"`
	Success    int     `json:"success"`
	Profit     float64 `json:"profit"`
}

type bronzeScribeTraitDef struct {
	ID             string
	Title          string
	Description    string
	Mods           gamedata.Modifiers
	TabletDiscount float64
	CaravanBonus   int
	InscribeLegit  int
}

var bronzeScribeTraitDefs = []bronzeScribeTraitDef{
	{
		ID: "accountant", Title: "Счётчик",
		Description:    "Считает глиняные таблички быстрее, чем они сохнут: таблички обходятся на 10% дешевле, торговля +3%.",
		Mods:           gamedata.Modifiers{TradeMult: 0.03},
		TabletDiscount: 0.10,
	},
	{
		ID: "lawkeeper", Title: "Законовед",
		Description:   "Знает, что написано в каждой табличке, и что на самом деле имелось в виду. Наука +2%, вписанные законы дают +1 легитимности.",
		Mods:          gamedata.Modifiers{ResearchMult: 0.02},
		InscribeLegit: 1,
	},
	{
		ID: "stargazer", Title: "Звездочёт",
		Description: "По звёздам предсказывает разливы рек, урожаи и время обеда. Наука +4%.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.04},
	},
	{
		ID: "envoy", Title: "Посол",
		Description:  "Умеет договориться даже с тем, кто забыл дома печать. Торговля +2%, успех караванов +8%.",
		Mods:         gamedata.Modifiers{TradeMult: 0.02},
		CaravanBonus: 8,
	},
}

// BronzeScribeTraitTitle — название характера писца.
func BronzeScribeTraitTitle(id string) string {
	for _, t := range bronzeScribeTraitDefs {
		if t.ID == id {
			return t.Title
		}
	}
	return "Писец-самоучка"
}

// BronzeScribeTraitDesc — описание характера писца.
func BronzeScribeTraitDesc(id string) string {
	for _, t := range bronzeScribeTraitDefs {
		if t.ID == id {
			return t.Description
		}
	}
	return "Пишет, что велят, и делает вид, что так и было."
}

func bronzeScribeTrait(id string) bronzeScribeTraitDef {
	for _, t := range bronzeScribeTraitDefs {
		if t.ID == id {
			return t
		}
	}
	return bronzeScribeTraitDefs[0]
}

func newBronzeScribe(c *Country) *BronzeScribe {
	if c == nil {
		return nil
	}
	h := stableHash(c.ID, "bronze-scribe")
	name := regentNameFor(c, int(h%1000))
	trait := bronzeScribeTraitDefs[int((h>>7)%uint32(len(bronzeScribeTraitDefs)))].ID
	return &BronzeScribe{Name: name, Trait: trait}
}

// BronzeTabletDef — клинописная табличка (указ/трактат) Бронзового века.
type BronzeTabletDef struct {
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

var bronzeTabletDefs = []BronzeTabletDef{
	{
		ID: "measures", Title: "Таблица мер и весов",
		Description:  "Единые меры зерна, пива и гуся. Купцы больше не спорят, чей мешок тяжелее, — теперь они спорят о ценах.",
		Motto:        "Один гусь — одна мера",
		CostTreasury: 60, CostGoods: map[string]float64{"pottery": 15},
		Mods: gamedata.Modifiers{TradeMult: 0.05}, Laugh: 6,
	},
	{
		ID: "laws", Title: "Свод законов",
		Description:  "«Если человек сломал чужой забор — пусть построит два». Первый сборник правил, высеченный на глине и в сердцах.",
		Motto:        "Написано — значит закон",
		CostTreasury: 70, CostGoods: map[string]float64{"pottery": 20},
		Mods: gamedata.Modifiers{TradeMult: 0.03, ResearchMult: 0.03}, Laugh: 6,
		Loyalty: map[string]float64{"burghers": 3, "peasants": 2, "nobility": -2},
	},
	{
		ID: "kings", Title: "Список царей",
		Description:  "Длинный перечень правителей с годами правления, подвигами и оправданиями. Все великие, все скромные, все по очереди.",
		Motto:        "Был царь — была и запись",
		CostTreasury: 65, CostGoods: map[string]float64{"pottery": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.04}, Laugh: 5, Legitimacy: 3, Prestige: 2,
	},
	{
		ID: "calendar", Title: "Звёздный календарь",
		Description:  "Жрецы считают дни по луне и звёздам. Теперь посевная не зависит от настроения погоды, а праздники — от настроения царя.",
		Motto:        "Двенадцать месяцев — двенадцать поводов",
		CostTreasury: 70, CostGoods: map[string]float64{"pottery": 15, "tools": 5},
		Mods: gamedata.Modifiers{ResearchMult: 0.05}, Laugh: 6,
	},
	{
		ID: "trade_routes", Title: "Карта торговых путей",
		Description:  "На глине нарисованы реки, горы и города, куда стоит везти товар. Карта врёт только в сторону оптимизма.",
		Motto:        "Все дороги ведут к базару",
		CostTreasury: 80, CostGoods: map[string]float64{"pottery": 20},
		Mods: gamedata.Modifiers{TradeMult: 0.06}, Laugh: 6,
	},
	{
		ID: "goose_hymn", Title: "Гимн Великому Гусю",
		Description:  "Поэма из 120 строк о том, как гусь научил людей письменности, торговле и вовремя платить налоги. Считается классикой.",
		Motto:        "Гогочи, о Великий!",
		CostTreasury: 40, CostGoods: map[string]float64{"pottery": 10},
		Mods: gamedata.Modifiers{ResearchMult: 0.02}, Laugh: 12,
	},
	{
		ID: "war_code", Title: "Военный устав",
		Description:  "Строй, дисциплина, колесницы и запасная сандалия в походе. Нарушителей заставляют читать устав вслух перед строем.",
		Motto:        "Шаг в ногу — гусь в строю",
		CostTreasury: 75, CostGoods: map[string]float64{"pottery": 15, "tools": 10},
		Mods: gamedata.Modifiers{ArmyMult: 0.06}, Laugh: 5,
	},
	{
		ID: "genealogy", Title: "Царская родословная",
		Description:  "Древо правителей, возведённое к богам и (через дальнее родство) к Великому Гусю. Семейные скелеты аккуратно закрашены.",
		Motto:        "Корни глубокие, как колодец",
		CostTreasury: 70, CostGoods: map[string]float64{"pottery": 15},
		Mods: gamedata.Modifiers{TradeMult: 0.02, ResearchMult: 0.02, ArmyMult: 0.02}, Laugh: 5, Legitimacy: 2, Prestige: 3,
	},
}

// BronzeTablets возвращает каталог клинописных табличек.
func BronzeTablets() []BronzeTabletDef { return append([]BronzeTabletDef(nil), bronzeTabletDefs...) }

// LookupBronzeTablet ищет табличку по ID.
func LookupBronzeTablet(id string) (BronzeTabletDef, bool) {
	for _, t := range bronzeTabletDefs {
		if t.ID == id {
			return t, true
		}
	}
	return BronzeTabletDef{}, false
}

func newBronzeCaravan(target *Country) *BronzeCaravan {
	if target == nil {
		return nil
	}
	return &BronzeCaravan{TargetID: target.ID, TargetName: target.Name}
}

// EnsureBronzeAge готовит слой Бронзового века для страны (идемпотентно).
func (e *Engine) EnsureBronzeAge(c *Country) {
	if e == nil || c == nil {
		return
	}
	if !c.BronzeReady {
		c.BronzeReady = true
	}
	if c.Era > EraBronze {
		c.BronzeStage = 3
		return
	}
	if c.Era < EraBronze {
		// Страна ещё в Каменном веке: слой оживёт при входе в Бронзу.
		return
	}
	if c.BronzeScribe == nil {
		c.BronzeScribe = newBronzeScribe(c)
	}
	for c.BronzeStage < 3 && e.BronzeProgress(c) >= BronzeStageThreshold(c.BronzeStage+1) {
		c.BronzeStage++
	}
}

// EnsureBronzeAges включает «Бронзу и клинопись» для всех стран живой партии.
func (e *Engine) EnsureBronzeAges() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsureBronzeAge(e.Countries[id])
	}
}

// BronzeProgress — очки бронзы: бронзовые технологии, постройки, таблички,
// колесницы, караваны, торговые пути и бронзовые законы.
func (e *Engine) BronzeProgress(c *Country) int {
	if c == nil || !c.BronzeReady {
		return 0
	}
	if c.Era > EraBronze {
		return BronzeStageThreshold(3)
	}
	if c.Era < EraBronze {
		return 0
	}
	pts := c.BronzePoints
	for _, id := range c.Techs {
		if tech, ok := LookupTech(id); ok && tech.Era == "bronze" && tech.SetsEra == "" {
			pts += 5
		}
	}
	if e.World != nil {
		n := 0
		for _, tile := range e.World.TilesByOwner(c.ID) {
			for _, bid := range tile.Buildings {
				if n >= 16 {
					break
				}
				if b, ok := LookupBuilding(bid); ok && b.Era == "bronze" {
					pts += 2
					n++
				}
			}
		}
	}
	pts += len(c.BronzeTablets)*8 + c.BronzeChariots*6
	caravans := c.BronzeCaravansDone * 2
	if caravans > 10 {
		caravans = 10
	}
	pts += caravans
	routes := 0
	for _, r := range e.TradeRoutes {
		if r != nil && (r.From == c.ID || r.To == c.ID) && routes < 4 {
			pts += 4
			routes++
		}
	}
	for _, id := range c.Laws {
		if law, ok := LookupLaw(id); ok && law.MinEra == "bronze" {
			pts += 4
		}
	}
	if pts > 999 {
		pts = 999
	}
	return e.scaleEraPoints(pts)
}

// BronzeNextThreshold — сколько очков нужно для следующей стадии (0 — некуда).
func BronzeNextThreshold(c *Country) int {
	if c == nil || !c.BronzeReady || c.Era != EraBronze || c.BronzeStage >= 3 {
		return 0
	}
	return BronzeStageThreshold(c.BronzeStage + 1)
}

func (e *Engine) bronzeNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func (e *Engine) raiseBronzeStage(c *Country) {
	if c == nil || c.BronzeStage >= 3 {
		return
	}
	c.BronzeStage++
	stage := c.BronzeStage
	if e.Soften {
		// 0.35: эпохи стали заметно выгоднее (только в живой партии).
		c.LaughPoints += eraStageLaugh(EraBronze, stage)
		c.Treasury += eraStageTreasury(EraBronze, stage)
	} else {
		c.LaughPoints += float64(3 + 2*stage)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
		e.addDynastyPrestige(c, 2)
	}
	text := fmt.Sprintf("Страна %s вступила в новую стадию Бронзового века: «%s»!", c.Name, BronzeStageTitle(stage))
	if stage == 3 {
		text += " Путь к Античности открыт — осталось изучить «Античную цивилизацию»."
	}
	e.bronzeNews(c, text)
}

// AdvanceBronzeStage добровольно поднимает стадию, если хватает очков бронзы.
func (e *Engine) AdvanceBronzeStage(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	e.EnsureBronzeAge(c)
	if c.Era < EraBronze {
		return errors.New("Бронзовый век ещё не наступил")
	}
	if c.Era > EraBronze {
		return errors.New("Бронзовый век уже позади")
	}
	if c.BronzeStage >= 3 {
		return errors.New("страна уже на стадии «Первая держава»")
	}
	need := BronzeStageThreshold(c.BronzeStage + 1)
	if got := e.BronzeProgress(c); got < need {
		return fmt.Errorf("нужно %d очков бронзы (сейчас %d)", need, got)
	}
	e.raiseBronzeStage(c)
	return nil
}

// bronzeResearchBlocked возвращает причину, по которой технология закрыта
// бронзовым гейтом (Античность — только на стадии «Первая держава»).
func (e *Engine) bronzeResearchBlocked(c *Country, tech gamedata.Tech) string {
	if c == nil || !c.BronzeReady || c.Era != EraBronze || tech.SetsEra != "antiquity" {
		return ""
	}
	if c.BronzeStage >= 3 {
		return ""
	}
	return fmt.Sprintf("Античность откроется на стадии «%s»: писцы ещё не дописали историю (сейчас «%s», очки бронзы %d/%d)",
		BronzeStageTitle(3), BronzeStageTitle(c.BronzeStage), e.BronzeProgress(c), BronzeStageThreshold(3))
}

// BronzeResearchBlocked — публичная проверка бронзового гейта для интерфейса.
func (e *Engine) BronzeResearchBlocked(c *Country, tech gamedata.Tech) string {
	return e.bronzeResearchBlocked(c, tech)
}

func hasBronzeTech(c *Country, techID string) bool {
	return c != nil && containsString(c.Techs, techID)
}

// ---------- Клинописные таблички ----------

// BronzeTabletCost — цена таблички с учётом писца и технологии «Клинопись».
func BronzeTabletCost(c *Country, def BronzeTabletDef) (float64, map[string]float64) {
	mult := 1.0
	if c != nil {
		if c.BronzeScribe != nil {
			mult -= bronzeScribeTrait(c.BronzeScribe.Trait).TabletDiscount
		}
		if hasBronzeTech(c, "cuneiform") {
			mult -= 0.15
		}
	}
	if mult < 0.5 {
		mult = 0.5
	}
	return math.Round(def.CostTreasury*mult*10) / 10, def.CostGoods
}

// CanInscribeTablet проверяет доступность таблички.
func (e *Engine) CanInscribeTablet(c *Country, tabletID string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.BronzeReady {
		e.EnsureBronzeAge(c)
	}
	if c.Era < EraBronze {
		return errors.New("клинописные таблички появляются в Бронзовом веке")
	}
	if c.Era > EraBronze {
		return errors.New("Бронзовый век уже позади — таблички остались в архиве")
	}
	def, ok := LookupBronzeTablet(tabletID)
	if !ok {
		return errors.New("неизвестная табличка")
	}
	if containsString(c.BronzeTablets, tabletID) {
		return errors.New("эта табличка уже вписана")
	}
	treasury, goods := BronzeTabletCost(c, def)
	if c.Treasury+1e-9 < treasury {
		return fmt.Errorf("на табличку нужно %.1f казны", treasury)
	}
	for good, need := range goods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для таблички не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// InscribeTablet вписывает клинописную табличку и даёт постоянный бонус.
func (e *Engine) InscribeTablet(countryID, tabletID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanInscribeTablet(c, tabletID); err != nil {
		return err
	}
	def, _ := LookupBronzeTablet(tabletID)
	treasury, goods := BronzeTabletCost(c, def)
	c.Treasury -= treasury
	for good, need := range goods {
		spendResource(c, good, need)
	}
	c.BronzeTablets = append(c.BronzeTablets, tabletID)
	c.BronzePoints += BronzeTabletPoints
	c.LaughPoints += def.Laugh
	if c.DynastyReady {
		leg := def.Legitimacy
		if c.BronzeScribe != nil {
			leg += bronzeScribeTrait(c.BronzeScribe.Trait).InscribeLegit
		}
		if leg > 0 {
			e.addLegitimacy(c, leg)
		}
		if def.Prestige > 0 {
			e.addDynastyPrestige(c, def.Prestige)
		}
	}
	if len(def.Loyalty) > 0 && len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, def.Loyalty, 1)
	}
	text := fmt.Sprintf("В стране %s вписана клинописная табличка «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	e.bronzeNews(c, text)
	return nil
}

// ---------- Колесницы ----------

// MaxBronzeChariots — сколько колесниц может содержать страна.
func MaxBronzeChariots(c *Country) int {
	if c != nil && hasBronzeTech(c, "chariotry") {
		return BronzeChariotTechCap
	}
	return BronzeChariotBaseCap
}

// CanBuildChariot проверяет возможность постройки колесницы.
func (e *Engine) CanBuildChariot(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.BronzeReady {
		e.EnsureBronzeAge(c)
	}
	if c.Era != EraBronze {
		return errors.New("колесницы строят только в Бронзовом веке")
	}
	if !hasBronzeTech(c, "wheel") {
		return errors.New("нужна технология «Колесо»")
	}
	if c.BronzeChariots >= MaxBronzeChariots(c) {
		return fmt.Errorf("достигнут предел колесниц: %d (технология «Колесничное дело» поднимает его до %d)", MaxBronzeChariots(c), BronzeChariotTechCap)
	}
	if c.Treasury+1e-9 < BronzeChariotCostTreasury {
		return fmt.Errorf("на колесницу нужно %.0f казны", BronzeChariotCostTreasury)
	}
	for good, need := range map[string]float64{"wood": 15, "tools": 5, "wool": 5} {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для колесницы не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// BuildChariot строит боевую колесницу (пассивно +4% к войску за каждую).
func (e *Engine) BuildChariot(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanBuildChariot(c); err != nil {
		return err
	}
	c.Treasury -= BronzeChariotCostTreasury
	spendResource(c, "wood", 15)
	spendResource(c, "tools", 5)
	spendResource(c, "wool", 5)
	c.BronzeChariots++
	c.BronzePoints += BronzeChariotPoints
	c.LaughPoints += 3
	text := fmt.Sprintf("В стране %s построена колесница №%d: кони сыты, возница горд, грязь летит в стороны. Войско +4%% за каждую колесницу", c.Name, c.BronzeChariots)
	e.bronzeNews(c, text)
	return nil
}

// CanChariotParade проверяет возможность устроить смотр колесниц.
func (e *Engine) CanChariotParade(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.BronzeReady {
		e.EnsureBronzeAge(c)
	}
	if c.Era != EraBronze {
		return errors.New("смотр колесниц проводят только в Бронзовом веке")
	}
	if c.BronzeChariots < 1 {
		return errors.New("нужна хотя бы одна колесница")
	}
	if c.BronzeChariotCooldown > 0 {
		return fmt.Errorf("следующий смотр через %d дн.", c.BronzeChariotCooldown)
	}
	if c.Treasury+1e-9 < BronzeParadeCostTreasury || resourceQuantity(c, "wheat")+1e-9 < 10 {
		return errors.New("на смотр нужно 25 казны и 10 пшеницы")
	}
	return nil
}

// ChariotParade устраивает смотр колесниц.
func (e *Engine) ChariotParade(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChariotParade(c); err != nil {
		return err
	}
	c.Treasury -= BronzeParadeCostTreasury
	spendResource(c, "wheat", 10)
	c.BronzeChariotCooldown = BronzeChariotParadeCd
	c.BronzeParades++
	c.BronzePoints += BronzeParadePoints
	c.LaughPoints += 6
	if c.DynastyReady {
		e.addLegitimacy(c, 1)
		e.addDynastyPrestige(c, 1)
	}
	text := fmt.Sprintf("Смотр колесниц в стране %s: %d колесниц(ы) пронеслись по площади, распугали гусей и сорвали овации. +8 очков бронзы", c.Name, c.BronzeChariots)
	e.bronzeNews(c, text)
	return nil
}

// ---------- Караваны ----------

func countBronzeTradeRoutes(e *Engine, c *Country) int {
	if e == nil || c == nil {
		return 0
	}
	n := 0
	for _, r := range e.TradeRoutes {
		if r != nil && (r.From == c.ID || r.To == c.ID) {
			n++
		}
	}
	return n
}

// CanSendBronzeCaravan проверяет, можно ли отправить караван в страну.
func (e *Engine) CanSendBronzeCaravan(c *Country, target *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.BronzeReady {
		e.EnsureBronzeAge(c)
	}
	if c.Era != EraBronze {
		return errors.New("караваны отправляют только в Бронзовом веке")
	}
	if target == nil {
		return errors.New("страна-получатель не найдена")
	}
	if target.ID == c.ID {
		return errors.New("караван в собственную страну — это просто прогулка")
	}
	if c.BronzeCaravan != nil {
		return fmt.Errorf("караван уже в пути: осталось %d дн.", c.BronzeCaravan.DaysLeft)
	}
	if e.IsAtWar(c.ID, target.ID) {
		return errors.New("в страну, с которой идёт война, караваны не ходят")
	}
	if c.Treasury+1e-9 < BronzeCaravanCostTreasury {
		return fmt.Errorf("на караван нужно %.0f казны", BronzeCaravanCostTreasury)
	}
	if resourceQuantity(c, "wheat")+1e-9 < 10 || resourceQuantity(c, "wood")+1e-9 < 5 {
		return errors.New("для каравана нужно 10 пшеницы и 5 дерева")
	}
	return nil
}

// StartBronzeCaravan отправляет торговый караван в другую страну.
func (e *Engine) StartBronzeCaravan(countryID, targetID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	target := e.Countries[targetID]
	if err := e.CanSendBronzeCaravan(c, target); err != nil {
		return err
	}
	c.Treasury -= BronzeCaravanCostTreasury
	spendResource(c, "wheat", 10)
	spendResource(c, "wood", 5)
	rel := e.RelationBetween(c.ID, target.ID)
	success := 55 + rel/10
	if e.IsTradePartner(c.ID, target.ID) {
		success += 8
	}
	if hasBronzeTech(c, "caravan_roads") {
		success += 8
	}
	if hasBronzeTech(c, "star_calendar") {
		success += 5
	}
	if c.BronzeScribe != nil {
		success += bronzeScribeTrait(c.BronzeScribe.Trait).CaravanBonus
	}
	success += len(c.BronzeTablets)
	if rt := countBronzeTradeRoutes(e, c); rt > 2 {
		success += 2
	}
	success = clampRange(success, 15, 95)
	profit := 60 + target.GDP*0.0001
	if e.IsTradePartner(c.ID, target.ID) {
		profit += 15
	}
	profit = math.Round(math.Min(profit, 120)*10) / 10
	days := BronzeCaravanBaseDays
	if hasBronzeTech(c, "star_calendar") {
		days -= 2
	}
	c.BronzeCaravan = &BronzeCaravan{
		TargetID: target.ID, TargetName: target.Name, DaysLeft: days, Success: success, Profit: profit,
	}
	text := fmt.Sprintf("Караван страны %s отправился в страну %s: %d дн. в пути, шанс успеха %d%%, ожидаемая выручка ~%.0f казны", c.Name, target.Name, days, success, profit)
	e.bronzeNews(c, text)
	return nil
}

func (e *Engine) resolveBronzeCaravan(c *Country) {
	if c == nil || c.BronzeCaravan == nil {
		return
	}
	car := c.BronzeCaravan
	c.BronzeCaravan = nil
	roll := int(stableHash(c.ID, "bronze-caravan", car.TargetID, fmt.Sprintf("%d", e.Time)) % 100)
	if roll < car.Success {
		c.BronzeCaravansDone++
		c.Treasury += car.Profit
		c.BronzePoints += BronzeCaravanPoints
		c.LaughPoints += 8
		if target := e.Countries[car.TargetID]; target != nil {
			e.ChangeRelations(c.ID, car.TargetID, 5)
		}
		text := fmt.Sprintf("Караван страны %s вернулся из страны %s с прибылью %.0f казны, +%d очков бронзы и +8 смеха. Верблюды требуют премию", c.Name, car.TargetName, car.Profit, BronzeCaravanPoints)
		e.bronzeNews(c, text)
		return
	}
	c.BronzeCaravansFailed++
	c.BronzePoints += 2
	c.LaughPoints += 1
	text := fmt.Sprintf("Караван страны %s не дошёл до страны %s: то ли разбойники, то ли ярмарка, то ли верблюд передумал. +2 очка бронзы и +1 смеха", c.Name, car.TargetName)
	e.bronzeNews(c, text)
}

// ---------- Ежедневный тик ----------

func (e *Engine) processBronzeAge(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.BronzeReady {
		return
	}
	if c.Era < EraBronze {
		return
	}
	if c.Era > EraBronze {
		if c.BronzeStage < 3 {
			c.BronzeStage = 3
		}
		if c.BronzeCaravan != nil {
			c.BronzeCaravan = nil
		}
		return
	}
	if c.BronzeScribe == nil {
		c.BronzeScribe = newBronzeScribe(c)
		text := fmt.Sprintf("В стране %s появился главный писец %s (%s): теперь указы пишут на глине, а не на заборе", c.Name, c.BronzeScribe.Name, BronzeScribeTraitTitle(c.BronzeScribe.Trait))
		e.bronzeNews(c, text)
	}
	if c.BronzeChariotCooldown > 0 {
		c.BronzeChariotCooldown--
	}
	if c.BronzeCaravan != nil {
		c.BronzeCaravan.DaysLeft--
		if c.BronzeCaravan.DaysLeft <= 0 {
			e.resolveBronzeCaravan(c)
		}
	}
	if c.BronzeStage < 3 && e.BronzeProgress(c) >= BronzeStageThreshold(c.BronzeStage+1) {
		e.raiseBronzeStage(c)
	}
	if c.ID != e.PlayerCountry {
		e.aiBronzeAge(c)
	}
}

func (e *Engine) aiBronzeAge(c *Country) {
	if c == nil || c.Era != EraBronze || !c.BronzeReady {
		return
	}
	if c.BronzeScribe == nil {
		c.BronzeScribe = newBronzeScribe(c)
	}
	if e.Time%5 != int(stableHash(c.ID, "bronze-ai")%5) {
		return
	}
	step := e.Time / 5

	// Клинописные таблички: раз в ~20 дней вписываем первую доступную.
	if (step+int(stableHash(c.ID, "bronze-ai-tablet")%4))%4 == 0 {
		for _, t := range bronzeTabletDefs {
			if e.CanInscribeTablet(c, t.ID) == nil {
				_ = e.InscribeTablet(c.ID, t.ID)
				break
			}
		}
	}

	// Колесницы и смотры.
	if hasBronzeTech(c, "wheel") {
		if c.BronzeChariots < 3 && (step+int(stableHash(c.ID, "bronze-ai-chariot")%3))%3 == 0 && e.CanBuildChariot(c) == nil {
			_ = e.BuildChariot(c.ID)
		}
		if c.BronzeChariots > 0 && c.BronzeChariotCooldown == 0 && (step+int(stableHash(c.ID, "bronze-ai-parade")%5))%5 == 0 && e.CanChariotParade(c) == nil {
			_ = e.ChariotParade(c.ID)
		}
	}

	// Караваны: раз в ~10 дней в лучшую доступную страну.
	if c.BronzeCaravan == nil && (step+int(stableHash(c.ID, "bronze-ai-caravan")%2))%2 == 0 {
		bestID := ""
		bestScore := -1 << 30
		for _, id := range e.CountryIDs() {
			if id == c.ID || id == e.PlayerCountry {
				continue
			}
			other := e.Countries[id]
			if other == nil || e.IsAtWar(c.ID, id) {
				continue
			}
			score := e.RelationBetween(c.ID, id)
			if e.IsTradePartner(c.ID, id) {
				score += 60
			}
			if other.Overlord == c.ID || c.Overlord == id {
				score -= 100
			}
			if score > bestScore {
				bestScore, bestID = score, id
			}
		}
		if bestID != "" && e.CanSendBronzeCaravan(c, e.Countries[bestID]) == nil {
			_ = e.StartBronzeCaravan(c.ID, bestID)
		}
	}
}

// BronzeCaravanProfit — оценка выручки каравана в страну (для интерфейса).
func BronzeCaravanProfit(e *Engine, c *Country, target *Country) float64 {
	if e == nil || c == nil || target == nil {
		return 0
	}
	profit := 60 + target.GDP*0.0001
	if e.IsTradePartner(c.ID, target.ID) {
		profit += 15
	}
	return math.Round(math.Min(profit, 120)*10) / 10
}

// BronzeCaravanSuccess — оценка шанса успеха каравана (для интерфейса).
func BronzeCaravanSuccess(e *Engine, c *Country, target *Country) int {
	if e == nil || c == nil || target == nil {
		return 0
	}
	rel := e.RelationBetween(c.ID, target.ID)
	success := 55 + rel/10
	if e.IsTradePartner(c.ID, target.ID) {
		success += 8
	}
	if hasBronzeTech(c, "caravan_roads") {
		success += 8
	}
	if hasBronzeTech(c, "star_calendar") {
		success += 5
	}
	if c.BronzeScribe != nil {
		success += bronzeScribeTrait(c.BronzeScribe.Trait).CaravanBonus
	}
	success += len(c.BronzeTablets)
	if rt := countBronzeTradeRoutes(e, c); rt > 2 {
		success += 2
	}
	return clampRange(success, 15, 95)
}
