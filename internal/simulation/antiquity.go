package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// «Мрамор и форум» (0.16): слой Античности — стадии, философская школа,
// мраморные шедевры, триумфы и великие посольства. Включается через
// EnsureAntiquityAge (StartGame/LoadGame); старые тесты без AntiquityReady
// остаются прежними.
const (
	AntiquityStagesCount       = 4
	AntiquityMonumentPoints    = 10
	AntiquityTriumphPoints     = 8
	AntiquityEmbassyPoints     = 10
	AntiquityTriumphCd         = 30
	AntiquityTriumphCost       = 25.0
	AntiquityEmbassyCost       = 30.0
	AntiquityEmbassyBaseDays   = 10
	AntiquitySchoolChangeCost  = 80.0
	AntiquitySchoolChangeLaugh = 10.0
)

var antiquityStageTitles = []string{"Ранние полисы", "Расцвет полисов", "Эллинистические царства", "Империя"}
var antiquityStageThresholds = []int{0, 30, 80, 150}

// AntiquityStageTitle — название стадии Античности (0..3).
func AntiquityStageTitle(stage int) string {
	if stage < 0 {
		stage = 0
	}
	if stage >= len(antiquityStageTitles) {
		stage = len(antiquityStageTitles) - 1
	}
	return antiquityStageTitles[stage]
}

// AntiquityStageThreshold — сколько очков античности нужно для стадии stage.
func AntiquityStageThreshold(stage int) int {
	if stage < 0 || stage >= len(antiquityStageThresholds) {
		return antiquityStageThresholds[len(antiquityStageThresholds)-1]
	}
	return antiquityStageThresholds[stage]
}

// AntiquityEmbassy — активное великое посольство.
type AntiquityEmbassy struct {
	TargetID   string `json:"target_id"`
	TargetName string `json:"target_name,omitempty"`
	DaysLeft   int    `json:"days_left"`
	Success    int    `json:"success"`
}

// AntiquitySchoolDef — философская школа Античности.
type AntiquitySchoolDef struct {
	ID           string
	Title        string
	Description  string
	Motto        string
	Mods         gamedata.Modifiers
	EmbassyBonus int
	LaughPerTick float64
}

var antiquitySchoolDefs = []AntiquitySchoolDef{
	{
		ID: "stoics", Title: "Стоики",
		Description: "Спокойно принимают удары судьбы, очереди и рост цен. Войско и наука под их влиянием становятся собраннее.",
		Motto:       "Не бесись — и всё пройдёт",
		Mods:        gamedata.Modifiers{ResearchMult: 0.03, ArmyMult: 0.03},
	},
	{
		ID: "epicureans", Title: "Эпикурейцы",
		Description:  "Счастье — в малом: в хорошем обеде, беседе и умеренной торговле. Народ с ними веселее.",
		Motto:        "Живи вкусно, но не до объедения",
		Mods:         gamedata.Modifiers{TradeMult: 0.02},
		LaughPerTick: 0.08,
	},
	{
		ID: "skeptics", Title: "Скептики",
		Description:  "Подвергают сомнению всё: традиции, налоги, царские указы и существование соседа. Зато наука идёт вперёд.",
		Motto:        "А точно ли?",
		Mods:         gamedata.Modifiers{ResearchMult: 0.06},
		EmbassyBonus: 4,
	},
	{
		ID: "cynics", Title: "Киники",
		Description:  "Живут в бочке, презирают богатство и блестяще спорят с послами. Торговля +3%, смех +0,05/день, посольства +8%.",
		Motto:        "Всё суета, но бочка хороша",
		Mods:         gamedata.Modifiers{TradeMult: 0.03},
		EmbassyBonus: 8, LaughPerTick: 0.05,
	},
}

// AntiquitySchools возвращает каталог философских школ.
func AntiquitySchools() []AntiquitySchoolDef {
	return append([]AntiquitySchoolDef(nil), antiquitySchoolDefs...)
}

// LookupAntiquitySchool ищет школу по ID.
func LookupAntiquitySchool(id string) (AntiquitySchoolDef, bool) {
	for _, s := range antiquitySchoolDefs {
		if s.ID == id {
			return s, true
		}
	}
	return AntiquitySchoolDef{}, false
}

// AntiquitySchoolTitle — название школы.
func AntiquitySchoolTitle(id string) string {
	if s, ok := LookupAntiquitySchool(id); ok {
		return s.Title
	}
	return ""
}

func aiAntiquitySchool(c *Country) string {
	if c == nil {
		return "stoics"
	}
	h := stableHash(c.ID, "antiquity-school")
	return antiquitySchoolDefs[int(h%uint32(len(antiquitySchoolDefs)))].ID
}

// AntiquityMonumentDef — мраморный шедевр Античности.
type AntiquityMonumentDef struct {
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

var antiquityMonumentDefs = []AntiquityMonumentDef{
	{
		ID: "goose_statue", Title: "Статуя Великого Гуся",
		Description:  "Мраморный гусь в полный рост, с венком и выражением глубокой государственной мудрости. Голуби уважительно облетают.",
		Motto:        "Памятник тому, кто всех перегогочет",
		CostTreasury: 70, CostGoods: map[string]float64{"stone": 30, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.03, ResearchMult: 0.02}, Laugh: 8, Prestige: 1,
	},
	{
		ID: "forum", Title: "Форум",
		Description:  "Площадь с колоннами, трибунами и вечным спором. Здесь решают судьбы державы и выясняют, кто занял место с лучшим видом.",
		Motto:        "Выйди на форум — и узнаешь новости",
		CostTreasury: 80, CostGoods: map[string]float64{"stone": 30, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.04, ResearchMult: 0.02}, Laugh: 7,
		Loyalty: map[string]float64{"burghers": 2, "workers": 1},
	},
	{
		ID: "aqueduct", Title: "Акведук",
		Description:  "Каменная аркада тянется через поля и несёт воду в город. Инженеры горды, крестьяне поливают, город растёт.",
		Motto:        "Вода сама приходит в гости",
		CostTreasury: 90, CostGoods: map[string]float64{"stone": 40, "tools": 15},
		Mods: gamedata.Modifiers{Production: map[string]float64{"wheat": 0.05}}, Laugh: 7,
		Loyalty: map[string]float64{"peasants": 3},
	},
	{
		ID: "amphitheater", Title: "Амфитеатр",
		Description:  "Овальная арена на тысячи зрителей. Тут сражаются гладиаторы, гусы участвуют в забегах, а зрители громко болеют за любимцев.",
		Motto:        "Хлеба и гусиных бегов!",
		CostTreasury: 100, CostGoods: map[string]float64{"stone": 45, "wood": 10, "tools": 15},
		Mods: gamedata.Modifiers{TradeMult: 0.03}, Laugh: 12,
		Loyalty: map[string]float64{"workers": 2, "burghers": 2},
	},
	{
		ID: "triumphal_arch", Title: "Триумфальная арка",
		Description:  "Арка в честь великих побед (и ещё нескольких, о которых лучше не спрашивать). Надпись «Победителям» предусмотрительно без имён.",
		Motto:        "Все победы ведут в Рим (или куда-то рядом)",
		CostTreasury: 90, CostGoods: map[string]float64{"stone": 40, "tools": 15},
		Mods: gamedata.Modifiers{ArmyMult: 0.05}, Laugh: 6, Legitimacy: 2, Prestige: 2,
	},
	{
		ID: "basilica", Title: "Базилика",
		Description:  "Просторный зал с колоннами для суда, торгов и философских бесед. Скамьи твёрдые — чтобы истина быстрее находилась.",
		Motto:        "Всё под крышей и под законом",
		CostTreasury: 100, CostGoods: map[string]float64{"stone": 40, "paper": 10, "tools": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.04, TradeMult: 0.02}, Laugh: 6,
		Loyalty: map[string]float64{"clergy": 2},
	},
	{
		ID: "thermae", Title: "Термы",
		Description:  "Бани с горячей и холодной водой, где моются, лечатся и обсуждают политику. Чистота — залог здоровья и сплетен.",
		Motto:        "В здоровом теле — здоровый слух",
		CostTreasury: 95, CostGoods: map[string]float64{"stone": 35, "wood": 10, "tools": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.02}, Laugh: 10,
		Loyalty: map[string]float64{"nobility": 1, "clergy": 1, "burghers": 2, "peasants": 1, "workers": 2, "capitalists": 1},
	},
	{
		ID: "theater", Title: "Театр",
		Description:  "Полукруг каменных скамей и сцена, где ставят трагедии, комедии и пьесы про сборщиков налогов. Автор всегда в восторге.",
		Motto:        "Весь мир — сцена, и гуси на ней играют",
		CostTreasury: 85, CostGoods: map[string]float64{"stone": 30, "wood": 10, "tools": 10},
		Mods: gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.02}, Laugh: 10,
		Loyalty: map[string]float64{"burghers": 1, "workers": 2},
	},
}

// AntiquityMonuments возвращает каталог мраморных шедевров.
func AntiquityMonuments() []AntiquityMonumentDef {
	return append([]AntiquityMonumentDef(nil), antiquityMonumentDefs...)
}

// LookupAntiquityMonument ищет шедевр по ID.
func LookupAntiquityMonument(id string) (AntiquityMonumentDef, bool) {
	for _, m := range antiquityMonumentDefs {
		if m.ID == id {
			return m, true
		}
	}
	return AntiquityMonumentDef{}, false
}

// EnsureAntiquityAge готовит слой Античности (идемпотентно).
func (e *Engine) EnsureAntiquityAge(c *Country) {
	if e == nil || c == nil {
		return
	}
	if !c.AntiquityReady {
		c.AntiquityReady = true
	}
	if c.Era > EraAntiquity {
		c.AntiquityStage = 3
		return
	}
	if c.Era < EraAntiquity {
		return
	}
	if c.AntiquitySchool == "" && e.PlayerCountry != "" && c.ID != e.PlayerCountry {
		c.AntiquitySchool = aiAntiquitySchool(c)
	}
	for c.AntiquityStage < 3 && e.AntiquityProgress(c) >= AntiquityStageThreshold(c.AntiquityStage+1) {
		c.AntiquityStage++
	}
}

// EnsureAntiquityAges включает «Мрамор и форум» для всех стран живой партии.
func (e *Engine) EnsureAntiquityAges() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsureAntiquityAge(e.Countries[id])
	}
}

// AntiquityProgress — очки античности.
func (e *Engine) AntiquityProgress(c *Country) int {
	if c == nil || !c.AntiquityReady {
		return 0
	}
	if c.Era > EraAntiquity {
		return AntiquityStageThreshold(3)
	}
	if c.Era < EraAntiquity {
		return 0
	}
	pts := c.AntiquityPoints
	for _, id := range c.Techs {
		if tech, ok := LookupTech(id); ok && tech.Era == "antiquity" && tech.SetsEra == "" {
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
				if b, ok := LookupBuilding(bid); ok && b.Era == "antiquity" {
					pts += 2
					n++
				}
			}
		}
	}
	pts += len(c.AntiquityMonuments) * 8
	if c.AntiquitySchool != "" {
		pts += 5
	}
	pts += c.AntiquityTriumphs * 5
	emb := c.AntiquityEmbassiesDone * 2
	if emb > 10 {
		emb = 10
	}
	pts += emb
	routes := 0
	for _, r := range e.TradeRoutes {
		if r != nil && (r.From == c.ID || r.To == c.ID) && routes < 4 {
			pts += 4
			routes++
		}
	}
	for _, id := range c.Laws {
		if law, ok := LookupLaw(id); ok && law.MinEra == "antiquity" {
			pts += 4
		}
	}
	if pts > 999 {
		pts = 999
	}
	return e.scaleEraPoints(pts)
}

// AntiquityNextThreshold — сколько очков нужно для следующей стадии.
func AntiquityNextThreshold(c *Country) int {
	if c == nil || !c.AntiquityReady || c.Era != EraAntiquity || c.AntiquityStage >= 3 {
		return 0
	}
	return AntiquityStageThreshold(c.AntiquityStage + 1)
}

func (e *Engine) antiquityNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func (e *Engine) raiseAntiquityStage(c *Country) {
	if c == nil || c.AntiquityStage >= 3 {
		return
	}
	c.AntiquityStage++
	stage := c.AntiquityStage
	if e.Soften {
		// 0.35: эпохи стали заметно выгоднее (только в живой партии).
		c.LaughPoints += eraStageLaugh(EraAntiquity, stage)
		c.Treasury += eraStageTreasury(EraAntiquity, stage)
	} else {
		c.LaughPoints += float64(3 + 2*stage)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
		e.addDynastyPrestige(c, 2)
	}
	text := fmt.Sprintf("Страна %s вступила в новую стадию Античности: «%s»!", c.Name, AntiquityStageTitle(stage))
	if stage == 3 {
		text += " Путь в Средневековье открыт — осталось изучить «Феодальный строй»."
	}
	e.antiquityNews(c, text)
}

// AdvanceAntiquityStage добровольно поднимает стадию, если хватает очков.
func (e *Engine) AdvanceAntiquityStage(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	e.EnsureAntiquityAge(c)
	if c.Era < EraAntiquity {
		return errors.New("Античность ещё не наступила")
	}
	if c.Era > EraAntiquity {
		return errors.New("Античность уже позади")
	}
	if c.AntiquityStage >= 3 {
		return errors.New("страна уже на стадии «Империя»")
	}
	need := AntiquityStageThreshold(c.AntiquityStage + 1)
	if got := e.AntiquityProgress(c); got < need {
		return fmt.Errorf("нужно %d очков античности (сейчас %d)", need, got)
	}
	e.raiseAntiquityStage(c)
	return nil
}

// antiquityResearchBlocked закрывает Средневековье до стадии «Империя».
func (e *Engine) antiquityResearchBlocked(c *Country, tech gamedata.Tech) string {
	if c == nil || !c.AntiquityReady || c.Era != EraAntiquity || tech.SetsEra != "medieval" {
		return ""
	}
	if c.AntiquityStage >= 3 {
		return ""
	}
	return fmt.Sprintf("Средневековье откроется на стадии «%s»: легионы и форум ещё не готовы (сейчас «%s», очки античности %d/%d)",
		AntiquityStageTitle(3), AntiquityStageTitle(c.AntiquityStage), e.AntiquityProgress(c), AntiquityStageThreshold(3))
}

// AntiquityResearchBlocked — публичная проверка гейта для интерфейса.
func (e *Engine) AntiquityResearchBlocked(c *Country, tech gamedata.Tech) string {
	return e.antiquityResearchBlocked(c, tech)
}

func hasAntiquityTech(c *Country, techID string) bool {
	return c != nil && containsString(c.Techs, techID)
}

// ---------- Философская школа ----------

// CanChooseAntiquitySchool проверяет выбор/смену философской школы.
func (e *Engine) CanChooseAntiquitySchool(c *Country, schoolID string) error {
	if _, ok := LookupAntiquitySchool(schoolID); !ok {
		return errors.New("неизвестная философская школа")
	}
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.AntiquityReady {
		e.EnsureAntiquityAge(c)
	}
	if c.Era != EraAntiquity {
		return errors.New("философские школы выбирают только в Античности")
	}
	if c.AntiquitySchool == schoolID {
		return errors.New("эта школа уже избрана")
	}
	if c.AntiquitySchool != "" {
		if c.Treasury+1e-9 < AntiquitySchoolChangeCost {
			return fmt.Errorf("на смену школы нужно %.0f казны", AntiquitySchoolChangeCost)
		}
		if c.LaughPoints+1e-9 < AntiquitySchoolChangeLaugh {
			return fmt.Errorf("философы просят %.0f очков смеха за смену курса", AntiquitySchoolChangeLaugh)
		}
	}
	return nil
}

// ChooseAntiquitySchool выбирает философскую школу (первая — бесплатно).
func (e *Engine) ChooseAntiquitySchool(countryID, schoolID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseAntiquitySchool(c, schoolID); err != nil {
		return err
	}
	def, _ := LookupAntiquitySchool(schoolID)
	changed := c.AntiquitySchool != ""
	if changed {
		c.Treasury -= AntiquitySchoolChangeCost
		c.LaughPoints -= AntiquitySchoolChangeLaugh
	}
	c.AntiquitySchool = schoolID
	c.AntiquityPoints += 4
	c.LaughPoints += 5
	text := fmt.Sprintf("В стране %s открылась философская школа «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	if changed {
		text = fmt.Sprintf("Страна %s сменила философскую школу на «%s»: старые мудрецы ушли в оппозицию, забрав бочку и амфору. «%s»", c.Name, def.Title, def.Motto)
	}
	e.antiquityNews(c, text)
	return nil
}

// ---------- Мраморные шедевры ----------

// AntiquityMonumentCost — цена шедевра с учётом «Гражданской архитектуры».
func AntiquityMonumentCost(c *Country, def AntiquityMonumentDef) (float64, map[string]float64) {
	mult := 1.0
	if hasAntiquityTech(c, "civil_architecture") {
		mult -= 0.15
	}
	return math.Round(def.CostTreasury*mult*10) / 10, def.CostGoods
}

// CanCommissionMonument проверяет доступность шедевра.
func (e *Engine) CanCommissionMonument(c *Country, monumentID string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.AntiquityReady {
		e.EnsureAntiquityAge(c)
	}
	if c.Era < EraAntiquity {
		return errors.New("мраморные шедевры появляются в Античности")
	}
	if c.Era > EraAntiquity {
		return errors.New("Античность уже позади — шедевры остались в музее")
	}
	def, ok := LookupAntiquityMonument(monumentID)
	if !ok {
		return errors.New("неизвестный шедевр")
	}
	if containsString(c.AntiquityMonuments, monumentID) {
		return errors.New("этот шедевр уже создан")
	}
	treasury, goods := AntiquityMonumentCost(c, def)
	if c.Treasury+1e-9 < treasury {
		return fmt.Errorf("на шедевр нужно %.1f казны", treasury)
	}
	for good, need := range goods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для шедевра не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// CommissionMonument создаёт мраморный шедевр с постоянным бонусом.
func (e *Engine) CommissionMonument(countryID, monumentID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanCommissionMonument(c, monumentID); err != nil {
		return err
	}
	def, _ := LookupAntiquityMonument(monumentID)
	treasury, goods := AntiquityMonumentCost(c, def)
	c.Treasury -= treasury
	for good, need := range goods {
		spendResource(c, good, need)
	}
	c.AntiquityMonuments = append(c.AntiquityMonuments, monumentID)
	c.AntiquityPoints += AntiquityMonumentPoints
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
	text := fmt.Sprintf("В стране %s создан мраморный шедевр «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	e.antiquityNews(c, text)
	return nil
}

// ---------- Триумфы ----------

// CanHoldTriumph проверяет возможность триумфа.
func (e *Engine) CanHoldTriumph(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.AntiquityReady {
		e.EnsureAntiquityAge(c)
	}
	if c.Era != EraAntiquity {
		return errors.New("триумфы устраивают только в Античности")
	}
	if e.TotalArmyStrength(c.ID) < 100 {
		return errors.New("для триумфа нужен хотя бы один боеспособный полк")
	}
	if c.AntiquityTriumphCooldown > 0 {
		return fmt.Errorf("следующий триумф через %d дн.", c.AntiquityTriumphCooldown)
	}
	if c.Treasury+1e-9 < AntiquityTriumphCost || resourceQuantity(c, "wheat")+1e-9 < 10 {
		return errors.New("на триумф нужно 25 казны и 10 пшеницы")
	}
	return nil
}

// HoldTriumph устраивает триумф в честь армии.
func (e *Engine) HoldTriumph(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanHoldTriumph(c); err != nil {
		return err
	}
	c.Treasury -= AntiquityTriumphCost
	spendResource(c, "wheat", 10)
	c.AntiquityTriumphCooldown = AntiquityTriumphCd
	c.AntiquityTriumphs++
	c.AntiquityPoints += AntiquityTriumphPoints
	c.LaughPoints += 8
	if c.DynastyReady {
		e.addLegitimacy(c, 1)
		e.addDynastyPrestige(c, 1)
	}
	text := fmt.Sprintf("Триумф в стране %s: полки прошли по улицам под лавровыми венками, гуси — в первых рядах, зрители — в восторге. +%d очков античности", c.Name, AntiquityTriumphPoints)
	e.antiquityNews(c, text)
	return nil
}

// ---------- Великие посольства ----------

// AntiquityEmbassySuccess — оценка шанса успеха посольства.
func AntiquityEmbassySuccess(e *Engine, c *Country, target *Country) int {
	if e == nil || c == nil || target == nil {
		return 0
	}
	success := 50 + e.RelationBetween(c.ID, target.ID)/5
	if e.IsAlly(c.ID, target.ID) {
		success += 8
	}
	if e.IsTradePartner(c.ID, target.ID) {
		success += 5
	}
	if hasAntiquityTech(c, "rhetoric") {
		success += 8
	}
	if c.AntiquitySchool != "" {
		if s, ok := LookupAntiquitySchool(c.AntiquitySchool); ok {
			success += s.EmbassyBonus
		}
	}
	success += len(c.AntiquityMonuments)
	success = clampRange(success, 15, 95)
	return success
}

// CanSendAntiquityEmbassy проверяет, можно ли отправить посольство.
func (e *Engine) CanSendAntiquityEmbassy(c *Country, target *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.AntiquityReady {
		e.EnsureAntiquityAge(c)
	}
	if c.Era != EraAntiquity {
		return errors.New("великие посольства отправляют только в Античности")
	}
	if target == nil {
		return errors.New("страна-получатель не найдена")
	}
	if target.ID == c.ID {
		return errors.New("посольство к самому себе — это просто собрание")
	}
	if c.AntiquityEmbassy != nil {
		return fmt.Errorf("посольство уже в пути: осталось %d дн.", c.AntiquityEmbassy.DaysLeft)
	}
	if e.IsAtWar(c.ID, target.ID) {
		return errors.New("в страну, с которой идёт война, послов не шлют")
	}
	if c.Treasury+1e-9 < AntiquityEmbassyCost {
		return fmt.Errorf("на посольство нужно %.0f казны", AntiquityEmbassyCost)
	}
	if resourceQuantity(c, "wheat")+1e-9 < 10 {
		return errors.New("послам в дорогу нужно 10 пшеницы")
	}
	return nil
}

// StartAntiquityEmbassy отправляет великое посольство.
func (e *Engine) StartAntiquityEmbassy(countryID, targetID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	target := e.Countries[targetID]
	if err := e.CanSendAntiquityEmbassy(c, target); err != nil {
		return err
	}
	c.Treasury -= AntiquityEmbassyCost
	spendResource(c, "wheat", 10)
	days := AntiquityEmbassyBaseDays
	if hasAntiquityTech(c, "republican_law") {
		days -= 2
	}
	success := AntiquityEmbassySuccess(e, c, target)
	c.AntiquityEmbassy = &AntiquityEmbassy{
		TargetID: target.ID, TargetName: target.Name, DaysLeft: days, Success: success,
	}
	text := fmt.Sprintf("Великое посольство страны %s отправилось в страну %s: %d дн. в пути, шанс успеха %d%% (говорить будут красиво и долго)", c.Name, target.Name, days, success)
	e.antiquityNews(c, text)
	return nil
}

func (e *Engine) resolveAntiquityEmbassy(c *Country) {
	if c == nil || c.AntiquityEmbassy == nil {
		return
	}
	emb := c.AntiquityEmbassy
	c.AntiquityEmbassy = nil
	roll := int(stableHash(c.ID, "antiquity-embassy", emb.TargetID, fmt.Sprintf("%d", e.Time)) % 100)
	if roll < emb.Success {
		c.AntiquityEmbassiesDone++
		c.AntiquityPoints += AntiquityEmbassyPoints
		c.LaughPoints += 6
		if e.Countries[emb.TargetID] != nil {
			e.ChangeRelations(c.ID, emb.TargetID, 12)
		}
		if c.DynastyReady {
			e.addDynastyPrestige(c, 2)
		}
		text := fmt.Sprintf("Посольство страны %s вернулось из страны %s с успехом: отношение +12, +%d очков античности и +6 смеха. Речь посла признана блестящей даже теми, кто её не слушал", c.Name, emb.TargetName, AntiquityEmbassyPoints)
		e.antiquityNews(c, text)
		return
	}
	c.AntiquityEmbassiesFailed++
	c.AntiquityPoints += 2
	c.LaughPoints += 1
	text := fmt.Sprintf("Посольство страны %s в стране %s провалилось: послы перепутали дары, титулы и язык. +2 очка античности и +1 смеха", c.Name, emb.TargetName)
	e.antiquityNews(c, text)
}

// ---------- Ежедневный тик ----------

func (e *Engine) processAntiquityAge(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.AntiquityReady {
		return
	}
	if c.Era < EraAntiquity {
		return
	}
	if c.Era > EraAntiquity {
		if c.AntiquityStage < 3 {
			c.AntiquityStage = 3
		}
		if c.AntiquityEmbassy != nil {
			c.AntiquityEmbassy = nil
		}
		return
	}
	if c.AntiquitySchool == "" && c.ID != e.PlayerCountry {
		c.AntiquitySchool = aiAntiquitySchool(c)
	}
	if c.AntiquitySchool != "" {
		if s, ok := LookupAntiquitySchool(c.AntiquitySchool); ok && s.LaughPerTick > 0 {
			c.LaughPoints += s.LaughPerTick
		}
	}
	if c.AntiquityTriumphCooldown > 0 {
		c.AntiquityTriumphCooldown--
	}
	if c.AntiquityEmbassy != nil {
		c.AntiquityEmbassy.DaysLeft--
		if c.AntiquityEmbassy.DaysLeft <= 0 {
			e.resolveAntiquityEmbassy(c)
		}
	}
	if c.AntiquityStage < 3 && e.AntiquityProgress(c) >= AntiquityStageThreshold(c.AntiquityStage+1) {
		e.raiseAntiquityStage(c)
	}
	if c.ID != e.PlayerCountry {
		e.aiAntiquityAge(c)
	}
}

func (e *Engine) aiAntiquityAge(c *Country) {
	if c == nil || c.Era != EraAntiquity || !c.AntiquityReady {
		return
	}
	if c.AntiquitySchool == "" {
		c.AntiquitySchool = aiAntiquitySchool(c)
	}
	if e.Time%5 != int(stableHash(c.ID, "antiquity-ai")%5) {
		return
	}
	step := e.Time / 5

	// Мраморные шедевры: раз в ~20 дней.
	if (step+int(stableHash(c.ID, "antiquity-ai-monument")%4))%4 == 0 {
		for _, m := range antiquityMonumentDefs {
			if e.CanCommissionMonument(c, m.ID) == nil {
				_ = e.CommissionMonument(c.ID, m.ID)
				break
			}
		}
	}

	// Триумф: раз в ~30 дней, если есть армия.
	if c.AntiquityTriumphCooldown == 0 && (step+int(stableHash(c.ID, "antiquity-ai-triumph")%6))%6 == 0 && e.CanHoldTriumph(c) == nil {
		_ = e.HoldTriumph(c.ID)
	}

	// Великие посольства: раз в ~10 дней в лучшую доступную страну.
	if c.AntiquityEmbassy == nil && (step+int(stableHash(c.ID, "antiquity-ai-embassy")%2))%2 == 0 {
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
			if e.IsAlly(c.ID, id) {
				score += 70
			} else if e.IsTradePartner(c.ID, id) {
				score += 40
			}
			if other.Overlord == c.ID || c.Overlord == id {
				score -= 100
			}
			if score > bestScore {
				bestScore, bestID = score, id
			}
		}
		if bestID != "" && e.CanSendAntiquityEmbassy(c, e.Countries[bestID]) == nil {
			_ = e.StartAntiquityEmbassy(c.ID, bestID)
		}
	}
}
