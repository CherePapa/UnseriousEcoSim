package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// «Крест, замок и чума» (0.24): слой Средневековья — стадии, путь короны,
// твердыни, королевские турниры, великие ярмарки и Чёрная смерть.
// Включается через EnsureMedievalAge (StartGame/LoadGame/EnableGodMode);
// старые тесты без MedievalReady остаются прежними.
const (
	MedievalStagesCount        = 4
	MedievalKeepPoints         = 10
	MedievalTournamentPoints   = 8
	MedievalFairPoints         = 10
	MedievalTournamentCd       = 30
	MedievalTournamentCost     = 25.0
	MedievalFairCost           = 30.0
	MedievalFairBaseDays       = 10
	MedievalPathChangeCost     = 80.0
	MedievalPathChangeLaugh    = 10.0
	MedievalPlagueDays         = 45
	MedievalQuarantineDays     = 15
	MedievalQuarantineCost     = 25.0
	MedievalPlagueBaseRate     = 0.0022
	MedievalPlagueQuarantine   = 0.5
	MedievalPlagueLazaretMult  = 0.6
	MedievalPlagueMonksMult    = 0.85
	MedievalPlagueMendicants   = 0.9
	MedievalPlagueSurviveBonus = 6
)

var medievalStageTitles = []string{"Раннее Средневековье", "Зрелое Средневековье", "Высокое Средневековье", "Позднее Средневековье"}
var medievalStageThresholds = []int{0, 30, 80, 150}

// MedievalStageTitle — название стадии Средневековья (0..3).
func MedievalStageTitle(stage int) string {
	if stage < 0 {
		stage = 0
	}
	if stage >= len(medievalStageTitles) {
		stage = len(medievalStageTitles) - 1
	}
	return medievalStageTitles[stage]
}

// MedievalStageThreshold — сколько очков Средневековья нужно для стадии stage.
func MedievalStageThreshold(stage int) int {
	if stage < 0 || stage >= len(medievalStageThresholds) {
		return medievalStageThresholds[len(medievalStageThresholds)-1]
	}
	return medievalStageThresholds[stage]
}

// MedievalFair — активная великая ярмарка.
type MedievalFair struct {
	TargetID   string `json:"target_id"`
	TargetName string `json:"target_name,omitempty"`
	DaysLeft   int    `json:"days_left"`
	Success    int    `json:"success"`
}

// MedievalPathDef — путь короны Средневековья (аналог философских школ).
type MedievalPathDef struct {
	ID              string
	Title           string
	Description     string
	Motto           string
	Mods            gamedata.Modifiers
	TournamentBonus int
	FairBonus       int
	LaughPerTick    float64
}

var medievalPathDefs = []MedievalPathDef{
	{
		ID: "knights", Title: "Рыцарский орден",
		Description:     "Турниры, кодекс чести и тяжёлая конница. Войско крепче, знать довольна, а победитель турнира получает право выбирать приз и рассказывать о нём до следующего турнира.",
		Motto:           "Копьё к бою, гусь к турниру!",
		Mods:            gamedata.Modifiers{ArmyMult: 0.06},
		TournamentBonus: 10, LaughPerTick: 0.03,
	},
	{
		ID: "monks", Title: "Монастырский орден",
		Description:  "Переписывают книги, варят эль и ведут хроники. Наука идёт вперёд, а в чуму монастыри закрывают ворота раньше всех — умирает меньше.",
		Motto:        "Ora et labora, но эль — после вечерни",
		Mods:         gamedata.Modifiers{ResearchMult: 0.06},
		LaughPerTick: 0.04,
	},
	{
		ID: "guilds", Title: "Гильдейский союз",
		Description: "Мастера объединяются в цехи: инструменты и ткани дешевеют, а купцы с ярмарок привозят не только товар, но и свежие сплетни. Ярмарки успешнее.",
		Motto:       "Свои цены, свои правила, свои люди",
		Mods:        gamedata.Modifiers{TradeMult: 0.05, Production: map[string]float64{"tools": 0.05, "cloth": 0.05}},
		FairBonus:   10, LaughPerTick: 0.02,
	},
	{
		ID: "crown", Title: "Королевская власть",
		Description:     "Один трон, один указ, одна очередь к королю. Королевские земли кормят лучше, турниры и ярмарки идут под присмотром короны.",
		Motto:           "Государство — это я, и это взаимно",
		Mods:            gamedata.Modifiers{Production: map[string]float64{"wheat": 0.06}, ArmyMult: 0.03},
		TournamentBonus: 4, FairBonus: 4,
	},
}

// MedievalPaths возвращает каталог путей короны.
func MedievalPaths() []MedievalPathDef {
	return append([]MedievalPathDef(nil), medievalPathDefs...)
}

// LookupMedievalPath ищет путь короны по ID.
func LookupMedievalPath(id string) (MedievalPathDef, bool) {
	for _, p := range medievalPathDefs {
		if p.ID == id {
			return p, true
		}
	}
	return MedievalPathDef{}, false
}

// MedievalPathTitle — название пути короны.
func MedievalPathTitle(id string) string {
	if p, ok := LookupMedievalPath(id); ok {
		return p.Title
	}
	return ""
}

func aiMedievalPath(c *Country) string {
	if c == nil {
		return "knights"
	}
	h := stableHash(c.ID, "medieval-path")
	return medievalPathDefs[int(h%uint32(len(medievalPathDefs)))].ID
}

// MedievalKeepDef — твердыня Средневековья (аналог мраморных шедевров).
type MedievalKeepDef struct {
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

var medievalKeepDefs = []MedievalKeepDef{
	{
		ID: "goose_castle", Title: "Замок Великого Гуся",
		Description:  "Каменный замок с башнями, рвом и подъёмным мостом, который застревает ровно на середине. Враги смотрят, восхищаются и выбирают цель попроще.",
		Motto:        "Мой дом — моя крепость, и я в ней главный",
		CostTreasury: 90, CostGoods: map[string]float64{"stone": 40, "tools": 15},
		Mods: gamedata.Modifiers{ArmyMult: 0.05}, Laugh: 7, Legitimacy: 2, Prestige: 2,
		Loyalty: map[string]float64{"nobility": 2},
	},
	{
		ID: "st_goose_cathedral", Title: "Собор Святого Гуся",
		Description:  "Собор с витражами, колокольней и хором, который поёт так, что у соседей дрожат подвалы. Строили три поколения, достраивает четвёртое.",
		Motto:        "Высоко, светло и акустика божественная",
		CostTreasury: 100, CostGoods: map[string]float64{"stone": 45, "tools": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.03}, Laugh: 7, Prestige: 1,
		Loyalty: map[string]float64{"clergy": 3, "peasants": 1},
	},
	{
		ID: "town_hall", Title: "Ратуша",
		Description:  "Дом, где совет города решает, кто виноват в ценах на хлеб и почему мостовая опять не там. Заседания идут долго, зато торговля — бойко.",
		Motto:        "Всё по протоколу, но с прибылью",
		CostTreasury: 85, CostGoods: map[string]float64{"stone": 30, "wood": 15, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.04, ResearchMult: 0.02}, Laugh: 6,
		Loyalty: map[string]float64{"burghers": 3, "workers": 1},
	},
	{
		ID: "university", Title: "Университет",
		Description:  "Учёные диспуты, латинские трактаты и вечные споры о том, сколько гусей поместится на кончике пера. Знания дорожают, бороды отрастают.",
		Motto:        "Спасибо, я уже поспорил",
		CostTreasury: 105, CostGoods: map[string]float64{"stone": 35, "paper": 15, "tools": 10},
		Mods: gamedata.Modifiers{ResearchMult: 0.05}, Laugh: 6, Prestige: 1,
		Loyalty: map[string]float64{"clergy": 1, "burghers": 1},
	},
	{
		ID: "knight_hall", Title: "Рыцарский зал",
		Description:  "Зал с гербами, доспехами и длинным столом, за которым рыцари обсуждают подвиги и недоеденную дичь. Здесь куют не только мечи, но и репутацию.",
		Motto:        "Честь превыше всего, обед — чуть-чуть превыше чести",
		CostTreasury: 95, CostGoods: map[string]float64{"stone": 35, "tools": 20},
		Mods: gamedata.Modifiers{ArmyMult: 0.04}, Laugh: 6, Prestige: 1,
		Loyalty: map[string]float64{"nobility": 3},
	},
	{
		ID: "plague_lazaret", Title: "Чумной лазарет",
		Description:  "Длинный барак за городской стеной, где врачи носят клювастые маски, а вход разрешён только с молитвой и уксусом. В чуму здешние стены спасают больше всего жизней.",
		Motto:        "На всякий мор — свой лазарет",
		CostTreasury: 80, CostGoods: map[string]float64{"stone": 25, "wood": 15, "tools": 15},
		Mods: gamedata.Modifiers{ResearchMult: 0.01}, Laugh: 4,
		Loyalty: map[string]float64{"peasants": 2, "workers": 1},
	},
	{
		ID: "goose_fair", Title: "Гусиная ярмарка",
		Description:  "Площадь с торговыми рядами, балаганами и гусиными бегами. Сюда съезжаются купцы со всей округи, а цены узнают раньше, чем новости.",
		Motto:        "Шум, гам и скидки только сегодня",
		CostTreasury: 80, CostGoods: map[string]float64{"wood": 25, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.05}, Laugh: 9,
		Loyalty: map[string]float64{"burghers": 2, "peasants": 1},
	},
	{
		ID: "wine_cellar", Title: "Винный погреб",
		Description:  "Прохладный подвал с дубовыми бочками, где выдерживается лучшее вино державы (и немного уксуса для народа). Считается, что вино отпугивает чуму — по крайней мере, грусть.",
		Motto:        "Кто с вином, тот с хорошим настроением",
		CostTreasury: 70, CostGoods: map[string]float64{"stone": 15, "wood": 20, "tools": 10},
		Mods: gamedata.Modifiers{TradeMult: 0.02}, Laugh: 10,
		Loyalty: map[string]float64{"nobility": 1, "burghers": 1, "workers": 1},
	},
}

// MedievalKeeps возвращает каталог твердынь.
func MedievalKeeps() []MedievalKeepDef {
	return append([]MedievalKeepDef(nil), medievalKeepDefs...)
}

// LookupMedievalKeep ищет твердыню по ID.
func LookupMedievalKeep(id string) (MedievalKeepDef, bool) {
	for _, k := range medievalKeepDefs {
		if k.ID == id {
			return k, true
		}
	}
	return MedievalKeepDef{}, false
}

// EnsureMedievalAge готовит слой Средневековья (идемпотентно).
func (e *Engine) EnsureMedievalAge(c *Country) {
	if e == nil || c == nil {
		return
	}
	if !c.MedievalReady {
		c.MedievalReady = true
	}
	if c.Era > EraMedieval {
		c.MedievalStage = 3
		if c.PlagueActive {
			c.PlagueActive = false
			c.PlagueDays = 0
			c.PlagueQuarantine = 0
		}
		if !c.PlagueSeen {
			c.PlagueSeen = true
		}
		return
	}
	if c.Era < EraMedieval {
		return
	}
	if c.MedievalPath == "" && e.PlayerCountry != "" && c.ID != e.PlayerCountry {
		c.MedievalPath = aiMedievalPath(c)
	}
	for c.MedievalStage < 3 && e.MedievalProgress(c) >= MedievalStageThreshold(c.MedievalStage+1) {
		c.MedievalStage++
	}
}

// EnsureMedievalAges включает «Крест, замок и чуму» для всех стран живой партии.
func (e *Engine) EnsureMedievalAges() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsureMedievalAge(e.Countries[id])
	}
}

// MedievalProgress — очки Средневековья.
func (e *Engine) MedievalProgress(c *Country) int {
	if c == nil || !c.MedievalReady {
		return 0
	}
	if c.Era > EraMedieval {
		return MedievalStageThreshold(3)
	}
	if c.Era < EraMedieval {
		return 0
	}
	pts := c.MedievalPoints
	for _, id := range c.Techs {
		if tech, ok := LookupTech(id); ok && tech.Era == "medieval" && tech.SetsEra == "" {
			pts += 5
		}
	}
	pts += len(c.MedievalKeeps) * 8
	if c.MedievalPath != "" {
		pts += 5
	}
	pts += c.MedievalTournaments * 5
	fairs := c.MedievalFairsDone * 2
	if fairs > 10 {
		fairs = 10
	}
	pts += fairs
	routes := 0
	for _, r := range e.TradeRoutes {
		if r != nil && (r.From == c.ID || r.To == c.ID) && routes < 4 {
			pts += 4
			routes++
		}
	}
	for _, id := range c.Laws {
		if law, ok := LookupLaw(id); ok && law.MinEra == "medieval" {
			pts += 4
		}
	}
	if pts > 999 {
		pts = 999
	}
	return e.scaleEraPoints(pts)
}

// MedievalNextThreshold — сколько очков нужно для следующей стадии.
func MedievalNextThreshold(c *Country) int {
	if c == nil || !c.MedievalReady || c.Era != EraMedieval || c.MedievalStage >= 3 {
		return 0
	}
	return MedievalStageThreshold(c.MedievalStage + 1)
}

func (e *Engine) medievalNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func (e *Engine) raiseMedievalStage(c *Country) {
	if c == nil || c.MedievalStage >= 3 {
		return
	}
	c.MedievalStage++
	stage := c.MedievalStage
	if e.Soften {
		// 0.35: эпохи стали заметно выгоднее (только в живой партии).
		c.LaughPoints += eraStageLaugh(EraMedieval, stage)
		c.Treasury += eraStageTreasury(EraMedieval, stage)
	} else {
		c.LaughPoints += float64(3 + 2*stage)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
		e.addDynastyPrestige(c, 2)
	}
	text := fmt.Sprintf("Страна %s вступила в новую стадию Средневековья: «%s»!", c.Name, MedievalStageTitle(stage))
	if stage == 3 {
		text += " Путь в Раннее Новое время открыт — осталось изучить «Книгопечатание»."
	}
	e.medievalNews(c, text)
	if stage == 3 && !c.PlagueSeen && !c.PlagueActive {
		e.startPlague(c)
	}
}

// AdvanceMedievalStage добровольно поднимает стадию, если хватает очков.
func (e *Engine) AdvanceMedievalStage(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	e.EnsureMedievalAge(c)
	if c.Era < EraMedieval {
		return errors.New("Средневековье ещё не наступило")
	}
	if c.Era > EraMedieval {
		return errors.New("Средневековье уже позади")
	}
	if c.MedievalStage >= 3 {
		return errors.New("страна уже на стадии «Позднее Средневековье»")
	}
	need := MedievalStageThreshold(c.MedievalStage + 1)
	if got := e.MedievalProgress(c); got < need {
		return fmt.Errorf("нужно %d очков Средневековья (сейчас %d)", need, got)
	}
	e.raiseMedievalStage(c)
	return nil
}

// medievalResearchBlocked закрывает Раннее Новое время до стадии «Позднее Средневековье».
func (e *Engine) medievalResearchBlocked(c *Country, tech gamedata.Tech) string {
	if c == nil || !c.MedievalReady || c.Era != EraMedieval || tech.SetsEra != "early_modern" {
		return ""
	}
	if c.MedievalStage >= 3 {
		return ""
	}
	return fmt.Sprintf("Раннее Новое время откроется на стадии «%s»: замки и соборы ещё не достроены (сейчас «%s», очки Средневековья %d/%d)",
		MedievalStageTitle(3), MedievalStageTitle(c.MedievalStage), e.MedievalProgress(c), MedievalStageThreshold(3))
}

// MedievalResearchBlocked — публичная проверка гейта для интерфейса.
func (e *Engine) MedievalResearchBlocked(c *Country, tech gamedata.Tech) string {
	return e.medievalResearchBlocked(c, tech)
}

func hasMedievalTech(c *Country, techID string) bool {
	return c != nil && containsString(c.Techs, techID)
}

// ---------- Путь короны ----------

// CanChooseMedievalPath проверяет выбор/смену пути короны.
func (e *Engine) CanChooseMedievalPath(c *Country, pathID string) error {
	if _, ok := LookupMedievalPath(pathID); !ok {
		return errors.New("неизвестный путь короны")
	}
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.MedievalReady {
		e.EnsureMedievalAge(c)
	}
	if c.Era != EraMedieval {
		return errors.New("путь короны выбирают только в Средневековье")
	}
	if c.MedievalPath == pathID {
		return errors.New("этот путь уже избран")
	}
	if c.MedievalPath != "" {
		if c.Treasury+1e-9 < MedievalPathChangeCost {
			return fmt.Errorf("на смену пути нужно %.0f казны", MedievalPathChangeCost)
		}
		if c.LaughPoints+1e-9 < MedievalPathChangeLaugh {
			return fmt.Errorf("за смену пути просят %.0f очков смеха", MedievalPathChangeLaugh)
		}
	}
	return nil
}

// ChooseMedievalPath выбирает путь короны (первый — бесплатно).
func (e *Engine) ChooseMedievalPath(countryID, pathID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseMedievalPath(c, pathID); err != nil {
		return err
	}
	def, _ := LookupMedievalPath(pathID)
	changed := c.MedievalPath != ""
	if changed {
		c.Treasury -= MedievalPathChangeCost
		c.LaughPoints -= MedievalPathChangeLaugh
	}
	c.MedievalPath = pathID
	c.MedievalPoints += 4
	c.LaughPoints += 5
	text := fmt.Sprintf("В стране %s избран путь короны «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	if changed {
		text = fmt.Sprintf("Страна %s сменила путь короны на «%s»: старые советники ушли, хлопнув дверью, а герольды переписали родословные. «%s»", c.Name, def.Title, def.Motto)
	}
	e.medievalNews(c, text)
	return nil
}

// ---------- Твердыни ----------

// MedievalKeepCost — цена твердыни с учётом «Готической архитектуры».
func MedievalKeepCost(c *Country, def MedievalKeepDef) (float64, map[string]float64) {
	mult := 1.0
	if hasMedievalTech(c, "gothic_architecture") {
		mult -= 0.15
	}
	return math.Round(def.CostTreasury*mult*10) / 10, def.CostGoods
}

// CanCommissionKeep проверяет доступность твердыни.
func (e *Engine) CanCommissionKeep(c *Country, keepID string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.MedievalReady {
		e.EnsureMedievalAge(c)
	}
	if c.Era < EraMedieval {
		return errors.New("твердыни появляются в Средневековье")
	}
	if c.Era > EraMedieval {
		return errors.New("Средневековье уже позади — твердыни остались на картинках")
	}
	def, ok := LookupMedievalKeep(keepID)
	if !ok {
		return errors.New("неизвестная твердыня")
	}
	if containsString(c.MedievalKeeps, keepID) {
		return errors.New("эта твердыня уже возведена")
	}
	treasury, goods := MedievalKeepCost(c, def)
	if c.Treasury+1e-9 < treasury {
		return fmt.Errorf("на твердыню нужно %.1f казны", treasury)
	}
	for good, need := range goods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для твердыни не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// CommissionKeep возводит твердыню с постоянным бонусом.
func (e *Engine) CommissionKeep(countryID, keepID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanCommissionKeep(c, keepID); err != nil {
		return err
	}
	def, _ := LookupMedievalKeep(keepID)
	treasury, goods := MedievalKeepCost(c, def)
	c.Treasury -= treasury
	for good, need := range goods {
		spendResource(c, good, need)
	}
	c.MedievalKeeps = append(c.MedievalKeeps, keepID)
	c.MedievalPoints += MedievalKeepPoints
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
	text := fmt.Sprintf("В стране %s возведена твердыня «%s»: %s. «%s»", c.Name, def.Title, def.Description, def.Motto)
	e.medievalNews(c, text)
	return nil
}

// ---------- Королевские турниры ----------

// CanHoldTournament проверяет возможность турнира.
func (e *Engine) CanHoldTournament(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.MedievalReady {
		e.EnsureMedievalAge(c)
	}
	if c.Era != EraMedieval {
		return errors.New("турниры устраивают только в Средневековье")
	}
	if e.TotalArmyStrength(c.ID) < 100 {
		return errors.New("для турнира нужен хотя бы один боеспособный полк")
	}
	if c.MedievalTournamentCooldown > 0 {
		return fmt.Errorf("следующий турнир через %d дн.", c.MedievalTournamentCooldown)
	}
	if c.Treasury+1e-9 < MedievalTournamentCost || resourceQuantity(c, "wheat")+1e-9 < 10 {
		return errors.New("на турнир нужно 25 казны и 10 пшеницы")
	}
	return nil
}

// HoldTournament устраивает королевский турнир.
func (e *Engine) HoldTournament(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanHoldTournament(c); err != nil {
		return err
	}
	c.Treasury -= MedievalTournamentCost
	spendResource(c, "wheat", 10)
	c.MedievalTournamentCooldown = MedievalTournamentCd
	c.MedievalTournaments++
	c.MedievalPoints += MedievalTournamentPoints
	laugh := 8.0
	extra := ""
	if p, ok := LookupMedievalPath(c.MedievalPath); ok {
		if p.TournamentBonus > 0 {
			laugh += float64(p.TournamentBonus)
			extra = fmt.Sprintf(" Путь «%s» добавляет +%d смеха.", p.Title, p.TournamentBonus)
		}
	}
	if hasMedievalTech(c, "heraldry") {
		laugh += 2
		extra += " Герольды с «Геральдикой» объявляют победителя особенно торжественно (+2 смеха)."
	}
	c.LaughPoints += laugh
	if c.DynastyReady {
		e.addLegitimacy(c, 1)
		e.addDynastyPrestige(c, 1)
	}
	text := fmt.Sprintf("Турнир в стране %s: рыцари ломают копья, гуси болеют за своих, герольды объявляют победителя, а зрители уже требуют повтор. +%d очков Средневековья, +%g смеха.%s", c.Name, MedievalTournamentPoints, laugh, extra)
	e.medievalNews(c, text)
	return nil
}

// ---------- Великие ярмарки ----------

// MedievalFairSuccess — оценка шанса успеха великой ярмарки.
func MedievalFairSuccess(e *Engine, c *Country, target *Country) int {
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
	if hasMedievalTech(c, "guild_charter") {
		success += 8
	}
	if c.MedievalPath != "" {
		if p, ok := LookupMedievalPath(c.MedievalPath); ok {
			success += p.FairBonus
		}
	}
	success += len(c.MedievalKeeps)
	success = clampRange(success, 15, 95)
	return success
}

// CanStartMedievalFair проверяет, можно ли снарядить великую ярмарку.
func (e *Engine) CanStartMedievalFair(c *Country, target *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.MedievalReady {
		e.EnsureMedievalAge(c)
	}
	if c.Era != EraMedieval {
		return errors.New("великие ярмарки устраивают только в Средневековье")
	}
	if target == nil {
		return errors.New("страна-партнёр не найдена")
	}
	if target.ID == c.ID {
		return errors.New("ярмарка для самого себя — это просто базар")
	}
	if c.MedievalFair != nil {
		return fmt.Errorf("ярмарка уже в пути: осталось %d дн.", c.MedievalFair.DaysLeft)
	}
	if e.IsAtWar(c.ID, target.ID) {
		return errors.New("в страну, с которой идёт война, купцов не шлют")
	}
	if c.Treasury+1e-9 < MedievalFairCost {
		return fmt.Errorf("на ярмарку нужно %.0f казны", MedievalFairCost)
	}
	if resourceQuantity(c, "wheat")+1e-9 < 10 {
		return errors.New("купцам в дорогу нужно 10 пшеницы")
	}
	return nil
}

// StartMedievalFair снаряжает великую ярмарку.
func (e *Engine) StartMedievalFair(countryID, targetID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	target := e.Countries[targetID]
	if err := e.CanStartMedievalFair(c, target); err != nil {
		return err
	}
	c.Treasury -= MedievalFairCost
	spendResource(c, "wheat", 10)
	days := MedievalFairBaseDays
	if hasMedievalTech(c, "guild_charter") {
		days -= 2
	}
	success := MedievalFairSuccess(e, c, target)
	c.MedievalFair = &MedievalFair{
		TargetID: target.ID, TargetName: target.Name, DaysLeft: days, Success: success,
	}
	text := fmt.Sprintf("Великая ярмарка страны %s отправилась в страну %s: %d дн. в пути, шанс успеха %d%% (товаров — на три каравана, сплетен — на четыре)", c.Name, target.Name, days, success)
	e.medievalNews(c, text)
	return nil
}

func (e *Engine) resolveMedievalFair(c *Country) {
	if c == nil || c.MedievalFair == nil {
		return
	}
	fair := c.MedievalFair
	c.MedievalFair = nil
	roll := int(stableHash(c.ID, "medieval-fair", fair.TargetID, fmt.Sprintf("%d", e.Time)) % 100)
	if roll < fair.Success {
		c.MedievalFairsDone++
		c.MedievalPoints += MedievalFairPoints
		c.LaughPoints += 6
		c.Treasury += 50
		if e.Countries[fair.TargetID] != nil {
			e.ChangeRelations(c.ID, fair.TargetID, 12)
		}
		if c.DynastyReady {
			e.addDynastyPrestige(c, 2)
		}
		text := fmt.Sprintf("Великая ярмарка страны %s в стране %s прошла с размахом: отношение +12, +%d очков Средневековья, +6 смеха, выручка +50 казны и +2 престижа дома. Купцы вернулись с прибылью, а гуси — с новыми долгами", c.Name, fair.TargetName, MedievalFairPoints)
		e.medievalNews(c, text)
		return
	}
	c.MedievalFairsFailed++
	c.MedievalPoints += 2
	c.LaughPoints += 1
	text := fmt.Sprintf("Ярмарка страны %s в стране %s провалилась: купцы привезли не тот товар, а гуси устроили забастовку. +2 очка Средневековья и +1 смеха", c.Name, fair.TargetName)
	e.medievalNews(c, text)
}

// ---------- Чёрная смерть ----------

func (e *Engine) startPlague(c *Country) {
	if c == nil || c.PlagueSeen || c.PlagueActive {
		return
	}
	c.PlagueActive = true
	c.PlagueDays = 0
	c.PlagueQuarantine = 0
	c.PlagueQuarantined = false
	text := fmt.Sprintf("В страну %s пришла Чёрная смерть (Гусиная чума)! Врачи надели клювастые маски, гуси — траур, города закрывают ворота. Эпидемия продлится около %d дней; чумной лазарет, монастырский путь и карантин смягчат удар.", c.Name, MedievalPlagueDays)
	e.medievalNews(c, text)
}

// CanDeclareQuarantine проверяет, можно ли ввести карантин во время чумы.
func (e *Engine) CanDeclareQuarantine(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.MedievalReady {
		e.EnsureMedievalAge(c)
	}
	if !c.PlagueActive {
		return errors.New("чума сейчас не бушует")
	}
	if c.PlagueQuarantined {
		return errors.New("карантин уже вводили в эту эпидемию")
	}
	if c.Treasury+1e-9 < MedievalQuarantineCost {
		return fmt.Errorf("на карантин нужно %.0f казны", MedievalQuarantineCost)
	}
	return nil
}

// DeclareQuarantine закрывает городские ворота на время чумы.
func (e *Engine) DeclareQuarantine(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanDeclareQuarantine(c); err != nil {
		return err
	}
	c.Treasury -= MedievalQuarantineCost
	c.PlagueQuarantine = MedievalQuarantineDays
	c.PlagueQuarantined = true
	text := fmt.Sprintf("Страна %s ввела карантин: ворота закрыты, врачи в клювах, гуси на удалёнке. Смертность в ближайшие %d дней снижена вдвое", c.Name, MedievalQuarantineDays)
	e.medievalNews(c, text)
	return nil
}

func (e *Engine) plagueDeathRate(c *Country) float64 {
	rate := MedievalPlagueBaseRate
	if containsString(c.MedievalKeeps, "plague_lazaret") {
		rate *= MedievalPlagueLazaretMult
	}
	if c.MedievalPath == "monks" {
		rate *= MedievalPlagueMonksMult
	}
	if hasMedievalTech(c, "mendicant_orders") {
		rate *= MedievalPlagueMendicants
	}
	if c.PlagueQuarantine > 0 {
		rate *= MedievalPlagueQuarantine
	}
	return rate
}

// PlagueDeathRate — публичная оценка дневной смертности от чумы (для интерфейса).
func (e *Engine) PlagueDeathRate(c *Country) float64 {
	if c == nil || !c.PlagueActive {
		return 0
	}
	return e.plagueDeathRate(c) * 100
}

func (e *Engine) processPlague(c *Country) {
	if c == nil || !c.PlagueActive {
		return
	}
	c.PlagueDays++
	if c.PlagueQuarantine > 0 {
		c.PlagueQuarantine--
	}
	rate := e.plagueDeathRate(c)
	deaths := int(float64(c.Population) * rate)
	if deaths < 1 && c.Population > 20 {
		deaths = 1
	}
	if deaths > c.Population-1 {
		deaths = c.Population - 1
	}
	if deaths < 0 {
		deaths = 0
	}
	if deaths > 0 {
		_ = e.removePopulationFromTiles(c, deaths)
		c.Population -= deaths
		if c.Population < 1 {
			c.Population = 1
		}
		c.PlagueDeaths += deaths
	}
	if c.Treasury > 0 {
		c.Treasury -= 1.5
		if c.Treasury < 0 {
			c.Treasury = 0
		}
	}
	switch c.PlagueDays {
	case 10:
		e.medievalNews(c, fmt.Sprintf("Чумные доктора страны %s носят клювастые маски и уверяют, что это последняя мода сезона. Умерло уже %d жителей", c.Name, c.PlagueDeaths))
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"peasants": -1, "workers": -1}, 1)
		}
	case 25:
		e.medievalNews(c, fmt.Sprintf("В стране %s бушует Чёрная смерть: горожане требуют зрелищ, врачи — жалованья, гуси — тишины. Умерло %d жителей", c.Name, c.PlagueDeaths))
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"peasants": -1, "workers": -1, "burghers": -1}, 1)
		}
	case 40:
		e.medievalNews(c, fmt.Sprintf("Чума в стране %s идёт на спад: выжившие кашляют, но уже строят планы на ярмарку", c.Name))
	}
	if c.PlagueDays >= MedievalPlagueDays {
		c.PlagueActive = false
		c.PlagueSeen = true
		c.PlagueSurvived++
		c.PlagueQuarantine = 0
		c.PlagueDays = 0
		c.MedievalPoints += MedievalPlagueSurviveBonus
		c.LaughPoints += 4
		text := fmt.Sprintf("Чёрная смерть отступила от страны %s: умерло %d жителей, но государство выстояло. +%d очков Средневековья и +4 смеха. Гуси сняли траур и вернулись к турнирам", c.Name, c.PlagueDeaths, MedievalPlagueSurviveBonus)
		e.medievalNews(c, text)
	}
}

// ---------- Ежедневный тик ----------

func (e *Engine) processMedievalAge(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.MedievalReady {
		return
	}
	if c.Era < EraMedieval {
		return
	}
	if c.Era > EraMedieval {
		if c.MedievalStage < 3 {
			c.MedievalStage = 3
		}
		if c.MedievalFair != nil {
			c.MedievalFair = nil
		}
		if c.PlagueActive {
			c.PlagueActive = false
			c.PlagueDays = 0
			c.PlagueQuarantine = 0
		}
		if !c.PlagueSeen {
			c.PlagueSeen = true
		}
		return
	}
	if c.PlagueActive {
		e.processPlague(c)
	}
	if c.MedievalPath == "" && c.ID != e.PlayerCountry {
		c.MedievalPath = aiMedievalPath(c)
	}
	if c.MedievalPath != "" {
		if p, ok := LookupMedievalPath(c.MedievalPath); ok && p.LaughPerTick > 0 {
			c.LaughPoints += p.LaughPerTick
		}
	}
	if c.MedievalTournamentCooldown > 0 {
		c.MedievalTournamentCooldown--
	}
	if c.MedievalFair != nil {
		c.MedievalFair.DaysLeft--
		if c.MedievalFair.DaysLeft <= 0 {
			e.resolveMedievalFair(c)
		}
	}
	if c.MedievalStage < 3 && e.MedievalProgress(c) >= MedievalStageThreshold(c.MedievalStage+1) {
		e.raiseMedievalStage(c)
	}
	if c.MedievalStage >= 3 && !c.PlagueSeen && !c.PlagueActive {
		e.startPlague(c)
	}
	if c.ID != e.PlayerCountry {
		e.aiMedievalAge(c)
	}
}

func (e *Engine) aiMedievalAge(c *Country) {
	if c == nil || c.Era != EraMedieval || !c.MedievalReady {
		return
	}
	if c.MedievalPath == "" {
		c.MedievalPath = aiMedievalPath(c)
	}
	// Карантин: ИИ закрывает ворота через пару дней после начала мора,
	// если у казны есть небольшой запас.
	if c.PlagueActive && !c.PlagueQuarantined && c.PlagueDays >= 3 && c.Treasury >= 45 && e.CanDeclareQuarantine(c) == nil {
		_ = e.DeclareQuarantine(c.ID)
	}
	if e.Time%5 != int(stableHash(c.ID, "medieval-ai")%5) {
		return
	}
	step := e.Time / 5

	// Твердыни: раз в ~20 дней.
	if (step+int(stableHash(c.ID, "medieval-ai-keep")%4))%4 == 0 {
		for _, k := range medievalKeepDefs {
			if e.CanCommissionKeep(c, k.ID) == nil {
				_ = e.CommissionKeep(c.ID, k.ID)
				break
			}
		}
	}

	// Турнир: раз в ~30 дней, если есть армия.
	if c.MedievalTournamentCooldown == 0 && (step+int(stableHash(c.ID, "medieval-ai-tournament")%6))%6 == 0 && e.CanHoldTournament(c) == nil {
		_ = e.HoldTournament(c.ID)
	}

	// Великие ярмарки: раз в ~10 дней в лучшую доступную страну.
	if c.MedievalFair == nil && (step+int(stableHash(c.ID, "medieval-ai-fair")%2))%2 == 0 {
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
		if bestID != "" && e.CanStartMedievalFair(c, e.Countries[bestID]) == nil {
			_ = e.StartMedievalFair(c.ID, bestID)
		}
	}
}
