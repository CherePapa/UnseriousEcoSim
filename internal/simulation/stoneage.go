package simulation

import (
	"errors"
	"fmt"
	"sort"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// «Первый огонь» (0.14): большой слой Каменного века — стадии, тотемы, шаман,
// охота на мегафауну, наскальная живопись и племенные обряды. Включается
// через EnsureStoneAge (StartGame/LoadGame), поэтому старые точные тесты
// движка без StoneReady остаются прежними.
const (
	StoneStagesCount        = 4
	StoneTotemChangeCost    = 60.0
	StoneTotemChangeLaugh   = 10.0
	StoneRitualBaseCooldown = 20
	StoneHuntHelpMax        = 45
	StoneArtistBaseCost     = 30.0
	StoneArtistCostStep     = 15.0
)

var stoneStageTitles = []string{"Дикое стойбище", "Родовая община", "Племенной союз", "Вождество"}
var stoneStageThresholds = []int{0, 20, 55, 110}

// StoneStageTitle — название стадии Каменного века (0..3).
func StoneStageTitle(stage int) string {
	if stage < 0 {
		stage = 0
	}
	if stage >= len(stoneStageTitles) {
		stage = len(stoneStageTitles) - 1
	}
	return stoneStageTitles[stage]
}

// StoneStageThreshold — сколько очков древности нужно для стадии stage.
func StoneStageThreshold(stage int) int {
	if stage < 0 || stage >= len(stoneStageThresholds) {
		return stoneStageThresholds[len(stoneStageThresholds)-1]
	}
	return stoneStageThresholds[stage]
}

// StoneShaman — шаман Каменного века и его характер.
type StoneShaman struct {
	Name  string `json:"name"`
	Trait string `json:"trait"` // rainmaker | bone_setter | goose_listener | stargazer
}

// StoneHunt — активная охота на мегафауну.
type StoneHunt struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	DaysLeft int    `json:"days_left"`
	Success  int    `json:"success"` // шанс успеха в процентах на момент старта
}

// StoneTotemDef — тотем Каменного века.
type StoneTotemDef struct {
	ID           string
	Title        string
	Description  string
	Motto        string
	Mods         gamedata.Modifiers
	TribeBonus   int
	HuntBonus    int
	LaughPerTick float64
}

var stoneTotemDefs = []StoneTotemDef{
	{
		ID: "great_goose", Title: "Великий Гусь",
		Description: "Птица, которая знает, где смешно. Гуси приносят удачу, а племена уважают тех, кто с ними на одной волне.",
		Motto:       "Гогочи — и воздастся",
		Mods:        gamedata.Modifiers{TradeMult: 0.04, ResearchMult: 0.03},
		TribeBonus:  2, HuntBonus: 5, LaughPerTick: 0.05,
	},
	{
		ID: "bear", Title: "Медведь",
		Description: "Хозяин тайги и главный аргумент в споре с мамонтом. Охотники подражают его походке и реже падают духом.",
		Motto:       "Спи зимою — воюй весною",
		Mods:        gamedata.Modifiers{ArmyMult: 0.06},
		HuntBonus:   12, LaughPerTick: 0.01,
	},
	{
		ID: "mammoth", Title: "Мамонт",
		Description: "Большой, шерстяной и запасливый. Покровитель тех, кто копит дерево, зерно и обещания.",
		Motto:       "Тяжело, зато надолго",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"wood": 0.06, "wheat": 0.05}},
		HuntBonus:   8, LaughPerTick: 0.01,
	},
	{
		ID: "wolf", Title: "Волк",
		Description: "Серый стратег: всегда знает, где слабое место у соседа и где спрятана лишняя кость.",
		Motto:       "Свои не воют на своих",
		Mods:        gamedata.Modifiers{ArmyMult: 0.05, Production: map[string]float64{"iron": 0.04}},
		HuntBonus:   10, LaughPerTick: 0.01,
	},
	{
		ID: "bison", Title: "Зубр",
		Description: "Символ сытости и упрямства. Стада зубров — это шерсть, мясо и уверенность в завтрашнем дне.",
		Motto:       "Идём туда, где трава",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"wheat": 0.08, "wool": 0.08}},
		TribeBonus:  1, HuntBonus: 4, LaughPerTick: 0.01,
	},
	{
		ID: "owl", Title: "Сова",
		Description: "Ночной мыслитель. Видит то, что скрыто в темноте, и первым узнаёт, что пора что-то изобретать.",
		Motto:       "Ух — и готово",
		Mods:        gamedata.Modifiers{ResearchMult: 0.07},
		TribeBonus:  1, HuntBonus: 3, LaughPerTick: 0.02,
	},
}

// StoneTotems возвращает каталог тотемов.
func StoneTotems() []StoneTotemDef { return append([]StoneTotemDef(nil), stoneTotemDefs...) }

// LookupStoneTotem ищет тотем по ID.
func LookupStoneTotem(id string) (StoneTotemDef, bool) {
	for _, t := range stoneTotemDefs {
		if t.ID == id {
			return t, true
		}
	}
	return StoneTotemDef{}, false
}

// StoneTotemTitle — название тотема или пустая строка.
func StoneTotemTitle(id string) string {
	if t, ok := LookupStoneTotem(id); ok {
		return t.Title
	}
	return ""
}

type stoneShamanTraitDef struct {
	ID          string
	Title       string
	Description string
}

var stoneShamanTraitDefs = []stoneShamanTraitDef{
	{ID: "rainmaker", Title: "Заклинатель дождя", Description: "Обряд дождя приносит больше зерна."},
	{ID: "bone_setter", Title: "Костоправ", Description: "Изгнание духов крепче держит власть и нервы знати."},
	{ID: "goose_listener", Title: "Гусеслух", Description: "Гусиный шабаш смешнее и громче обычного."},
	{ID: "stargazer", Title: "Звездочёт", Description: "Каждый обряд приносит больше очков древности."},
}

// StoneShamanTraitTitle — название характера шамана.
func StoneShamanTraitTitle(id string) string {
	for _, t := range stoneShamanTraitDefs {
		if t.ID == id {
			return t.Title
		}
	}
	return "Шаман-самоучка"
}

// StoneShamanTraitDesc — описание характера шамана.
func StoneShamanTraitDesc(id string) string {
	for _, t := range stoneShamanTraitDefs {
		if t.ID == id {
			return t.Description
		}
	}
	return "Делает что может, остальное списывает на духов."
}

// StoneRitualDef — обряд шамана.
type StoneRitualDef struct {
	ID           string
	Title        string
	Description  string
	CostTreasury float64
	CostGoods    map[string]float64
	Cooldown     int
	Points       int
	Laugh        float64
}

var stoneRitualDefs = []StoneRitualDef{
	{
		ID: "rain", Title: "Обряд дождя",
		Description:  "Шаман бьёт в бубен и просит небо не скупиться. Обычно помогает, особенно если все вышли из дома с зонтами.",
		CostTreasury: 25, CostGoods: map[string]float64{"wood": 15}, Cooldown: StoneRitualBaseCooldown, Points: 5, Laugh: 3,
	},
	{
		ID: "hunt", Title: "Благословение охоты",
		Description:  "Шаман заговаривает наконечники и обещает духам долю добычи. Следующая охота станет удачливее.",
		CostTreasury: 25, CostGoods: map[string]float64{"wheat": 10}, Cooldown: StoneRitualBaseCooldown, Points: 4, Laugh: 2,
	},
	{
		ID: "spirits", Title: "Изгнание злых духов",
		Description:  "Окуривание дымом, бубны и громкие заклинания против завистливых соседей и внутренних сомнений.",
		CostTreasury: 30, CostGoods: map[string]float64{"wood": 10}, Cooldown: 25, Points: 6, Laugh: 3,
	},
	{
		ID: "goose", Title: "Гусиный шабаш",
		Description:  "Главный праздник Каменного века: все гогочут, машут крыльями и делают вид, что так и задумано.",
		CostTreasury: 20, CostGoods: map[string]float64{"wheat": 10}, Cooldown: 25, Points: 4, Laugh: 5,
	},
}

// StoneRituals возвращает каталог обрядов.
func StoneRituals() []StoneRitualDef { return append([]StoneRitualDef(nil), stoneRitualDefs...) }

// LookupStoneRitual ищет обряд по ID.
func LookupStoneRitual(id string) (StoneRitualDef, bool) {
	for _, r := range stoneRitualDefs {
		if r.ID == id {
			return r, true
		}
	}
	return StoneRitualDef{}, false
}

// StoneHuntDef — описание охоты на мегафауну.
type StoneHuntDef struct {
	ID           string
	Title        string
	Description  string
	Trophy       string
	TrophyTitle  string
	Terrains     []Terrain
	CostTreasury float64
	CostGoods    map[string]float64
	Days         int
	BaseSuccess  int
	Points       int
	Laugh        float64
	Rewards      map[string]float64
	Legitimacy   int
	Landmark     string
}

var stoneHuntDefs = []StoneHuntDef{
	{
		ID: "mammoth", Title: "Великая охота на мамонта",
		Description: "Огромный шерстяной исполин топчет посевы. Загоняем его в овраг, пока он не затоптал овраг вместе с нами.",
		Trophy:      "mammoth_tusk", TrophyTitle: "Бивень мамонта",
		Terrains:  []Terrain{TerrainForest, TerrainPlains, TerrainHills},
		CostGoods: map[string]float64{"wheat": 30, "wood": 20, "tools": 5}, Days: 18, BaseSuccess: 50,
		Points: 22, Laugh: 14, Rewards: map[string]float64{"wheat": 40, "wool": 10}, Legitimacy: 3, Landmark: "Мамонтово кладбище",
	},
	{
		ID: "woolly_rhino", Title: "Охота на шерстистого носорога",
		Description: "Носорог с шерстью — это как обычный носорог, только теплее и с более скверным характером.",
		Trophy:      "rhino_horn", TrophyTitle: "Рог шерстистого носорога",
		Terrains:  []Terrain{TerrainPlains, TerrainHills},
		CostGoods: map[string]float64{"wheat": 25, "wood": 15, "tools": 6}, Days: 15, BaseSuccess: 45,
		Points: 18, Laugh: 10, Rewards: map[string]float64{"stone": 15, "wheat": 20}, Legitimacy: 2, Landmark: "Рогатая балка",
	},
	{
		ID: "bison", Title: "Охота на зубра",
		Description: "Стадо зубров — это мясо, шерсть и красивые черепа для украшения стойбища. Главное — не перепутать зубра с соседом.",
		Trophy:      "bison_skull", TrophyTitle: "Череп зубра",
		Terrains:  []Terrain{TerrainPlains, TerrainPasture},
		CostGoods: map[string]float64{"wheat": 15, "wood": 15, "tools": 3}, Days: 12, BaseSuccess: 65,
		Points: 12, Laugh: 8, Rewards: map[string]float64{"wheat": 35, "wool": 12}, Landmark: "Зубриная тропа",
	},
	{
		ID: "cave_goose", Title: "Облава на пещерного гуся",
		Description: "Пещерный гусь размером с овцу. Говорят, именно он научил людей смеяться и вовремя уворачиваться.",
		Trophy:      "goose_feather", TrophyTitle: "Перо пещерного гуся",
		Terrains:  []Terrain{TerrainForest, TerrainPlains, TerrainPasture},
		CostGoods: map[string]float64{"wheat": 15}, Days: 12, BaseSuccess: 60,
		Points: 10, Laugh: 8, Rewards: map[string]float64{"wheat": 20}, Landmark: "Гусиное гнездовье",
	},
	{
		ID: "sabertooth_hamster", Title: "Охота на саблезубого хомяка",
		Description: "Маленький, пушистый и чрезвычайно опасный. Клыки как кинжалы, а аппетит как у казны перед выборами.",
		Trophy:      "hamster_fang", TrophyTitle: "Клык саблезубого хомяка",
		Terrains:  []Terrain{TerrainForest, TerrainHills},
		CostGoods: map[string]float64{"wheat": 20, "tools": 5}, Days: 14, BaseSuccess: 40,
		Points: 20, Laugh: 14, Rewards: map[string]float64{"wheat": 10}, Landmark: "Хомячья нора",
	},
}

// StoneHunts возвращает каталог охот.
func StoneHunts() []StoneHuntDef { return append([]StoneHuntDef(nil), stoneHuntDefs...) }

// LookupStoneHunt ищет охоту по ID.
func LookupStoneHunt(id string) (StoneHuntDef, bool) {
	for _, h := range stoneHuntDefs {
		if h.ID == id {
			return h, true
		}
	}
	return StoneHuntDef{}, false
}

// StoneMuralDef — наскальный рисунок.
type StoneMuralDef struct {
	ID          string
	Title       string
	Description string
}

var stoneMuralDefs = []StoneMuralDef{
	{ID: "goose_river", Title: "Великий гусь над рекой", Description: "Огромный гусь парит над извилистой рекой, а внизу человечки почтительно машут."},
	{ID: "mammoth_sunset", Title: "Мамонт на закате", Description: "Мамонт идёт в сторону солнца. Солнце нарисовано в виде лепёшки, мамонт — в виде мамонта."},
	{ID: "first_fire", Title: "Первый костёр", Description: "Первый костёр, вокруг него — первый круг сплетников. История начинается здесь."},
	{ID: "dancing_people", Title: "Пляшущие человечки и гусь", Description: "Учёные до сих пор спорят, кто кому подражает."},
	{ID: "hamster_hunt", Title: "Охота на саблезубого хомяка", Description: "Сцена охоты: хомяк нарисован в три раза больше охотников. Художник был честным."},
	{ID: "boat_river", Title: "Лодка через реку", Description: "Долблёнка, вёсла и оптимизм. Через реку перебрались все, кроме автора рисунка."},
	{ID: "horned_chief", Title: "Вождь в рогатом шлеме", Description: "Первый портрет в истории: вождь без шлема никому не нравится."},
	{ID: "star_map", Title: "Звёздная карта", Description: "Созвездие Гуся, созвездие Мамонта и созвездие Большой Лепёшки."},
}

// StoneMurals возвращает каталог наскальных рисунков.
func StoneMurals() []StoneMuralDef { return append([]StoneMuralDef(nil), stoneMuralDefs...) }

// LookupStoneMural ищет рисунок по ID.
func LookupStoneMural(id string) (StoneMuralDef, bool) {
	for _, m := range stoneMuralDefs {
		if m.ID == id {
			return m, true
		}
	}
	return StoneMuralDef{}, false
}

// StoneTrophyTitle — название трофея по его ID (ID совпадает с ID охоты).
func StoneTrophyTitle(trophyID string) string {
	for _, h := range stoneHuntDefs {
		if h.Trophy == trophyID {
			return h.TrophyTitle
		}
	}
	return trophyID
}

func newStoneShaman(c *Country) *StoneShaman {
	if c == nil {
		return nil
	}
	h := stableHash(c.ID, "stone-shaman")
	name := regentNameFor(c, int(h%1000))
	trait := stoneShamanTraitDefs[int((h>>7)%uint32(len(stoneShamanTraitDefs)))].ID
	return &StoneShaman{Name: name, Trait: trait}
}

func aiStoneTotem(c *Country) string {
	if c == nil {
		return ""
	}
	h := stableHash(c.ID, "stone-totem")
	return stoneTotemDefs[int(h%uint32(len(stoneTotemDefs)))].ID
}

// EnsureStoneAge готовит слой Каменного века для страны (идемпотентно).
func (e *Engine) EnsureStoneAge(c *Country) {
	if e == nil || c == nil {
		return
	}
	if c.StoneReady {
		if c.Era == EraStone && c.StoneShaman == nil {
			c.StoneShaman = newStoneShaman(c)
		}
		if c.Era == EraStone && c.StoneTotem == "" && e.PlayerCountry != "" && c.ID != e.PlayerCountry {
			c.StoneTotem = aiStoneTotem(c)
		}
		return
	}
	c.StoneReady = true
	if c.Era > EraStone {
		c.StoneStage = 3
		return
	}
	if c.StoneShaman == nil {
		c.StoneShaman = newStoneShaman(c)
	}
	if c.StoneTotem == "" && e.PlayerCountry != "" && c.ID != e.PlayerCountry {
		c.StoneTotem = aiStoneTotem(c)
	}
	// Старые каменные сейвы получают стадию по уже накопленному прогрессу.
	for c.StoneStage < 3 && e.StoneProgress(c) >= StoneStageThreshold(c.StoneStage+1) {
		c.StoneStage++
	}
}

// EnsureStoneAges включает «Первый огонь» для всех стран живой партии.
func (e *Engine) EnsureStoneAges() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsureStoneAge(e.Countries[id])
	}
}

// StoneProgress — очки древности страны: теки, постройки, трофеи, рисунки,
// подарки и родство с племенами, а также очки за действия.
func (e *Engine) StoneProgress(c *Country) int {
	if c == nil || !c.StoneReady {
		return 0
	}
	if c.Era > EraStone {
		return StoneStageThreshold(3)
	}
	pts := c.StonePoints
	for _, id := range c.Techs {
		if tech, ok := LookupTech(id); ok && tech.Era == "stone" && tech.SetsEra == "" {
			pts += 5
		}
	}
	if e.World != nil {
		n := 0
		for _, tile := range e.World.TilesByOwner(c.ID) {
			for _, bid := range tile.Buildings {
				if n >= 12 {
					break
				}
				if b, ok := LookupBuilding(bid); ok && b.Era == "stone" && b.Level <= 1 {
					pts += 2
					n++
				}
			}
		}
	}
	pts += len(c.StoneTrophies)*6 + len(c.StoneMurals)*8 + len(c.TribeGifts)*6 + c.StoneKinTribes*8
	if pts > 999 {
		pts = 999
	}
	return e.scaleEraPoints(pts)
}

// StoneNextThreshold — сколько очков нужно для следующей стадии (0 — некуда).
func StoneNextThreshold(c *Country) int {
	if c == nil || c.StoneStage >= 3 {
		return 0
	}
	if c.Era > EraStone {
		return 0
	}
	return StoneStageThreshold(c.StoneStage + 1)
}

// stoneResearchBlocked возвращает причину, по которой технология закрыта
// каменным гейтом (бронза — только на стадии «Вождество»).
func (e *Engine) stoneResearchBlocked(c *Country, tech gamedata.Tech) string {
	if c == nil || !c.StoneReady || c.Era != EraStone || tech.SetsEra != "bronze" {
		return ""
	}
	if c.StoneStage >= 3 {
		return ""
	}
	return fmt.Sprintf("Бронза откроется на стадии «%s»: старейшины ещё не готовы (сейчас «%s», очки древности %d/%d)",
		StoneStageTitle(3), StoneStageTitle(c.StoneStage), e.StoneProgress(c), StoneStageThreshold(3))
}

// StoneResearchBlocked — публичная проверка каменного гейта для интерфейса.
func (e *Engine) StoneResearchBlocked(c *Country, tech gamedata.Tech) string {
	return e.stoneResearchBlocked(c, tech)
}

func (e *Engine) raiseStoneStage(c *Country) {
	if c == nil || c.StoneStage >= 3 {
		return
	}
	c.StoneStage++
	stage := c.StoneStage
	if e.Soften {
		// 0.35: эпохи стали заметно выгоднее (только в живой партии).
		c.LaughPoints += eraStageLaugh(EraStone, stage)
		c.Treasury += eraStageTreasury(EraStone, stage)
	} else {
		c.LaughPoints += float64(4 + 2*stage)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
		e.addDynastyPrestige(c, 2)
	}
	text := fmt.Sprintf("Страна %s вступила в новую стадию Каменного века: «%s»!", c.Name, StoneStageTitle(stage))
	if stage == 3 {
		text += " Путь к бронзе открыт — осталось изучить «Бронзовую обработку»."
	}
	e.stoneNews(c, text)
}

// AdvanceStoneStage добровольно поднимает стадию, если хватает очков древности.
func (e *Engine) AdvanceStoneStage(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	e.EnsureStoneAge(c)
	if c.Era != EraStone {
		return errors.New("Каменный век уже позади")
	}
	if c.StoneStage >= 3 {
		return errors.New("страна уже на стадии «Вождество»")
	}
	need := StoneStageThreshold(c.StoneStage + 1)
	if got := e.StoneProgress(c); got < need {
		return fmt.Errorf("нужно %d очков древности (сейчас %d)", need, got)
	}
	e.raiseStoneStage(c)
	return nil
}

func (e *Engine) stoneNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func hasStoneTech(c *Country, techID string) bool {
	return c != nil && containsString(c.Techs, techID)
}

func (e *Engine) stoneAddLandmark(c *Country, title string) {
	if e == nil || c == nil || e.World == nil || title == "" {
		return
	}
	tiles := e.World.TilesByOwner(c.ID)
	if len(tiles) == 0 {
		return
	}
	start := int(stableHash(c.ID, title, fmt.Sprintf("%d", e.Time)) % uint32(len(tiles)))
	for i := 0; i < len(tiles); i++ {
		tile := tiles[(start+i)%len(tiles)]
		if tile.Landmark == "" {
			tile.Landmark = title
			e.addPlayersChronicle(fmt.Sprintf("В стране %s появилось памятное место: «%s»", c.Name, title), c.ID)
			return
		}
	}
}

func (e *Engine) countryHasTerrain(c *Country, terrains []Terrain) bool {
	if e.World == nil || c == nil {
		return false
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		for _, t := range terrains {
			if tile.Terrain == t {
				return true
			}
		}
	}
	return false
}

// ---------- Тотем ----------

// CanChooseTotem проверяет, можно ли выбрать/сменить тотем.
func (e *Engine) CanChooseTotem(c *Country, totemID string) error {
	if _, ok := LookupStoneTotem(totemID); !ok {
		return errors.New("неизвестный тотем")
	}
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.StoneReady {
		e.EnsureStoneAge(c)
	}
	if c.Era != EraStone {
		return errors.New("тотем выбирают только в Каменном веке")
	}
	if c.StoneTotem == totemID {
		return errors.New("этот тотем уже выбран")
	}
	if c.StoneTotem != "" {
		if c.Treasury+1e-9 < StoneTotemChangeCost {
			return fmt.Errorf("на смену тотема нужно %.0f казны", StoneTotemChangeCost)
		}
		if c.LaughPoints+1e-9 < StoneTotemChangeLaugh {
			return fmt.Errorf("духи просят %.0f очков смеха за смену тотема", StoneTotemChangeLaugh)
		}
	}
	return nil
}

// ChooseTotem выбирает тотем (первый раз — бесплатно, смена — 60 казны и 10 смеха).
func (e *Engine) ChooseTotem(countryID, totemID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanChooseTotem(c, totemID); err != nil {
		return err
	}
	def, _ := LookupStoneTotem(totemID)
	changed := c.StoneTotem != ""
	if changed {
		c.Treasury -= StoneTotemChangeCost
		c.LaughPoints -= StoneTotemChangeLaugh
	}
	c.StoneTotem = totemID
	c.StonePoints += 4
	c.LaughPoints += 4
	text := fmt.Sprintf("Тотем страны %s — «%s»: %s. «%s»", c.Name, def.Title, def.Motto, def.Description)
	if changed {
		text = fmt.Sprintf("Страна %s сменила тотем на «%s»: старые духи получили расчёт и обещали не скучать. «%s»", c.Name, def.Title, def.Motto)
	}
	e.stoneNews(c, text)
	return nil
}

// ---------- Обряды ----------

// CanPerformRitual проверяет доступность обряда шамана.
func (e *Engine) CanPerformRitual(c *Country, ritualID string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.StoneReady {
		e.EnsureStoneAge(c)
	}
	if c.Era != EraStone {
		return errors.New("обряды совершаются только в Каменном веке")
	}
	def, ok := LookupStoneRitual(ritualID)
	if !ok {
		return errors.New("неизвестный обряд")
	}
	if c.StoneShaman == nil {
		return errors.New("у страны нет шамана")
	}
	if c.StoneRitualCooldown > 0 {
		return fmt.Errorf("шаман отдыхает: следующий обряд через %d дн.", c.StoneRitualCooldown)
	}
	if c.Treasury+1e-9 < def.CostTreasury {
		return fmt.Errorf("на обряд нужно %.0f казны", def.CostTreasury)
	}
	for good, need := range def.CostGoods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для обряда не хватает ресурса: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// PerformRitual совершает обряд шамана.
func (e *Engine) PerformRitual(countryID, ritualID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanPerformRitual(c, ritualID); err != nil {
		return err
	}
	def, _ := LookupStoneRitual(ritualID)
	c.Treasury -= def.CostTreasury
	for good, need := range def.CostGoods {
		spendResource(c, good, need)
	}
	cooldown := def.Cooldown
	points := def.Points
	laugh := def.Laugh
	trait := ""
	if c.StoneShaman != nil {
		trait = c.StoneShaman.Trait
	}
	if trait == "stargazer" {
		points += 2
	}
	if hasStoneTech(c, "shaman_ways") {
		cooldown -= 5
		points += 2
	}
	if cooldown < 5 {
		cooldown = 5
	}
	c.StoneRitualCooldown = cooldown
	text := ""
	switch ritualID {
	case "rain":
		bonus := 25.0
		if trait == "rainmaker" {
			bonus += 15
			text = "Шаман оказался настоящим специалистом: дождь пошёл ровно над полями, а над соседями — нет."
		} else {
			text = "Шаман попросил дождя. Небо немного подумало и решило не спорить."
		}
		addResource(c, "wheat", bonus)
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"peasants": 3}, 1)
		}
	case "hunt":
		c.StoneHuntHelp = clampRange(c.StoneHuntHelp+12, 0, StoneHuntHelpMax)
		c.StoneHuntHelpBy = "благословение шамана"
		text = "Шаман благословил охоту: наконечники заговорены, а духи обещали не мешать."
	case "spirits":
		leg := 3
		if trait == "bone_setter" {
			leg = 5
			laugh += 4
			text = "Костоправ изгнал злых духов так убедительно, что они ушли вместе с частью придворных интриг."
		} else {
			text = "Шаман изгнал злых духов. Духи ушли, но попросили вернуться к ужину."
		}
		if c.DynastyReady {
			e.addLegitimacy(c, leg)
		}
		if len(c.Estates) > 0 {
			e.applyLoyaltyShift(c, map[string]float64{"clergy": 2, "peasants": 2}, 1)
		}
	case "goose":
		if trait == "goose_listener" {
			laugh += 4
			text = "Гусеслух перевёл речь гусей. Оказалось, они обсуждали политику и остались довольны."
		} else {
			text = "Гусиный шабаш удался: все гоготали, махали крыльями и чувствовали себя частью великой истории."
		}
		if c.StoneTotem == "great_goose" {
			laugh += 2
		}
	}
	c.StonePoints += points
	c.LaughPoints += laugh
	c.StoneRitualsDone++
	if c.DynastyReady {
		e.addDynastyPrestige(c, 1)
	}
	full := fmt.Sprintf("Обряд «%s» в стране %s: %s (+%d очков древности, +%.0f смеха)", def.Title, c.Name, text, points, laugh)
	e.stoneNews(c, full)
	return nil
}

// ---------- Охота ----------

// CanStartStoneHunt проверяет доступность охоты.
func (e *Engine) CanStartStoneHunt(c *Country, huntID string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.StoneReady {
		e.EnsureStoneAge(c)
	}
	if c.Era != EraStone {
		return errors.New("охота на мегафауну доступна только в Каменном веке")
	}
	if c.StoneHunt != nil {
		return fmt.Errorf("охотники уже в походе: осталось %d дн.", c.StoneHunt.DaysLeft)
	}
	def, ok := LookupStoneHunt(huntID)
	if !ok {
		return errors.New("неизвестная охота")
	}
	if !e.countryHasTerrain(c, def.Terrains) {
		return errors.New("в стране нет подходящих угодий (нужны леса, равнины, пастбища или холмы)")
	}
	if c.Treasury+1e-9 < def.CostTreasury {
		return fmt.Errorf("на подготовку нужно %.0f казны", def.CostTreasury)
	}
	for good, need := range def.CostGoods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("для охоты не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// StartStoneHunt отправляет охотников на мегафауну.
func (e *Engine) StartStoneHunt(countryID, huntID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanStartStoneHunt(c, huntID); err != nil {
		return err
	}
	def, _ := LookupStoneHunt(huntID)
	if def.CostTreasury > 0 {
		c.Treasury -= def.CostTreasury
	}
	for good, need := range def.CostGoods {
		spendResource(c, good, need)
	}
	success := def.BaseSuccess
	if t, ok := LookupStoneTotem(c.StoneTotem); ok {
		success += t.HuntBonus
	}
	success += len(c.StoneTrophies) * 2
	success += c.StoneStage * 3
	if c.StoneHuntHelp > 0 {
		success += c.StoneHuntHelp
		c.StoneHuntHelp = 0
		c.StoneHuntHelpBy = ""
	}
	if hasStoneTech(c, "dog_taming") {
		success += 6
	}
	if hasStoneTech(c, "great_hunt") {
		success += 8
	}
	if hasStoneTech(c, "totem_lore") {
		success += 2
	}
	if e.hasKinTribe(c) {
		success += 8
	}
	success = clampRange(success, 15, 95)
	c.StoneHunt = &StoneHunt{ID: def.ID, Title: def.Title, DaysLeft: def.Days, Success: success}
	text := fmt.Sprintf("Охотники страны %s отправились в поход: «%s» (шанс успеха %d%%, %d дн.)", c.Name, def.Title, success, def.Days)
	e.stoneNews(c, text)
	return nil
}

func (e *Engine) hasKinTribe(c *Country) bool {
	if c == nil || e.World == nil {
		return false
	}
	for _, tile := range e.World.Tiles {
		if tile != nil && tile.Tribe != nil && containsString(tile.Tribe.KinWith, c.ID) {
			return true
		}
	}
	return false
}

func (e *Engine) resolveStoneHunt(c *Country) {
	if c == nil || c.StoneHunt == nil {
		return
	}
	hunt := c.StoneHunt
	c.StoneHunt = nil
	def, ok := LookupStoneHunt(hunt.ID)
	if !ok {
		return
	}
	roll := int(stableHash(c.ID, "stone-hunt", hunt.ID, fmt.Sprintf("%d", e.Time)) % 100)
	if roll < hunt.Success {
		c.StoneHuntsDone++
		c.StonePoints += def.Points
		c.LaughPoints += def.Laugh
		if c.DynastyReady && def.Legitimacy > 0 {
			e.addLegitimacy(c, def.Legitimacy)
			e.addDynastyPrestige(c, 2)
		}
		for good, amount := range def.Rewards {
			addResource(c, good, amount)
		}
		newTrophy := false
		if def.Trophy != "" && !containsString(c.StoneTrophies, def.Trophy) {
			c.StoneTrophies = append(c.StoneTrophies, def.Trophy)
			newTrophy = true
		}
		if def.Landmark != "" {
			e.stoneAddLandmark(c, def.Landmark)
		}
		text := fmt.Sprintf("Охота «%s» в стране %s удалась! Добыча: +%d очков древности, +%.0f смеха. Трофей «%s» отправлен в главную пещеру", def.Title, c.Name, def.Points, def.Laugh, def.TrophyTitle)
		if newTrophy {
			text += " — впервые в истории!"
		}
		e.stoneNews(c, text)
		return
	}
	c.StoneHuntsFailed++
	c.StonePoints += 2
	c.LaughPoints += 1
	text := fmt.Sprintf("Охота «%s» в стране %s провалилась: зверь оказался хитрее, быстрее и, возможно, умнее. Охотники вернулись с байками и +2 очками древности", def.Title, c.Name)
	e.stoneNews(c, text)
}

// ---------- Наскальная живопись ----------

// CaveArtistCost — цена следующего похода художника к пещере.
func CaveArtistCost(c *Country) (float64, map[string]float64) {
	n := 0
	if c != nil {
		n = len(c.StoneMurals)
	}
	treasury := StoneArtistBaseCost + StoneArtistCostStep*float64(n)
	if c != nil && hasStoneTech(c, "cave_painting") {
		treasury *= 0.8
	}
	return treasury, map[string]float64{"wood": 10, "tools": 3}
}

// CanSendCaveArtist проверяет доступность похода художника.
func (e *Engine) CanSendCaveArtist(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.StoneReady {
		e.EnsureStoneAge(c)
	}
	if c.Era != EraStone {
		return errors.New("наскальные рисунки создают только в Каменном веке")
	}
	if len(c.StoneMurals) >= len(stoneMuralDefs) {
		return errors.New("все наскальные рисунки уже найдены")
	}
	treasury, goods := CaveArtistCost(c)
	if c.Treasury+1e-9 < treasury {
		return fmt.Errorf("на поход художника нужно %.0f казны", treasury)
	}
	for good, need := range goods {
		if resourceQuantity(c, good)+1e-9 < need {
			return fmt.Errorf("художнику не хватает: %s нужно %g", ResourceTitle(good), need)
		}
	}
	return nil
}

// SendCaveArtist отправляет художника: он находит следующий наскальный рисунок.
func (e *Engine) SendCaveArtist(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanSendCaveArtist(c); err != nil {
		return err
	}
	treasury, goods := CaveArtistCost(c)
	c.Treasury -= treasury
	for good, need := range goods {
		spendResource(c, good, need)
	}
	var next *StoneMuralDef
	for i := range stoneMuralDefs {
		m := &stoneMuralDefs[i]
		if !containsString(c.StoneMurals, m.ID) {
			next = m
			break
		}
	}
	if next == nil {
		return errors.New("все рисунки уже найдены")
	}
	c.StoneMurals = append(c.StoneMurals, next.ID)
	c.StoneArtistsSent++
	points := 12
	if hasStoneTech(c, "cave_painting") {
		points += 4
	}
	c.StonePoints += points
	c.LaughPoints += 6
	if c.StoneTotem == "great_goose" {
		c.LaughPoints += 1
	}
	text := fmt.Sprintf("Художник страны %s нашёл новую пещеру и нарисовал «%s»: %s (+%d очков древности, +6 смеха)", c.Name, next.Title, next.Description, points)
	e.stoneNews(c, text)
	return nil
}

// ---------- Племена ----------

func (e *Engine) stoneTribeTiles(c *Country) []*Tile {
	if e.World == nil || c == nil {
		return nil
	}
	cq, cr := 0, 0
	if cap := e.CapitalTile(c); cap != nil {
		cq, cr = cap.Q, cap.R
	}
	var out []*Tile
	for _, tile := range e.World.Tiles {
		if tile != nil && tile.Tribe != nil && tile.Owner == "" {
			out = append(out, tile)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		di := axialDistance(cq, cr, out[i].Q, out[i].R)
		dj := axialDistance(cq, cr, out[j].Q, out[j].R)
		if di != dj {
			return di < dj
		}
		if out[i].Q != out[j].Q {
			return out[i].Q < out[j].Q
		}
		return out[i].R < out[j].R
	})
	return out
}

// StoneTribeTilesNear возвращает племенные гексы в порядке близости к столице.
func (e *Engine) StoneTribeTilesNear(c *Country) []*Tile { return e.stoneTribeTiles(c) }

// CanStoneTribeRitual проверяет обряд с племенем.
func (e *Engine) CanStoneTribeRitual(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.StoneReady {
		e.EnsureStoneAge(c)
	}
	if c.Era != EraStone {
		return errors.New("обряды с племенами проводят только в Каменном веке")
	}
	if c.Treasury+1e-9 < 10 {
		return errors.New("на обряд с племенем нужно 10 казны")
	}
	if resourceQuantity(c, "wheat")+1e-9 < 10 || resourceQuantity(c, "wood")+1e-9 < 5 {
		return errors.New("для обряда нужно 10 пшеницы и 5 дерева")
	}
	return nil
}

// TribeRitual — обряд с племенем: отношение растёт, страна получает очки древности и смех.
func (e *Engine) TribeRitual(countryID string, q, r int) error {
	c, _, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return err
	}
	if err := e.CanStoneTribeRitual(c); err != nil {
		return err
	}
	c.Treasury -= 10
	spendResource(c, "wheat", 10)
	spendResource(c, "wood", 5)
	gain := 8
	if t, ok := LookupStoneTotem(c.StoneTotem); ok {
		gain += t.TribeBonus
	}
	if hasStoneTech(c, "dog_taming") {
		gain += 2
	}
	if hasStoneTech(c, "clan_order") {
		gain += 2
	}
	if hasStoneTech(c, "totem_lore") {
		gain += 2
	}
	if containsString(tribe.KinWith, c.ID) {
		gain += 4
	}
	if tribe.Attitude == nil {
		tribe.Attitude = map[string]int{}
	}
	tribe.Attitude[c.ID] = clampRange(tribe.Attitude[c.ID]+gain, -100, 100)
	c.StonePoints += 4
	c.LaughPoints += 2
	text := fmt.Sprintf("Шаман страны %s провёл обряд с племенем «%s»: отношение +%d, племя довольно и уже просит повторить на бис", c.Name, tribe.Name, gain)
	e.stoneNews(c, text)
	return nil
}

// CanStoneKinship проверяет возможность породниться с вождём племени.
func (e *Engine) CanStoneKinship(c *Country, tribe *Tribe) error {
	if c == nil || tribe == nil {
		return errors.New("племя не найдено")
	}
	if !c.StoneReady {
		e.EnsureStoneAge(c)
	}
	if c.Era != EraStone {
		return errors.New("родство с племенами ищут только в Каменном веке")
	}
	if containsString(tribe.KinWith, c.ID) {
		return errors.New("вы уже породнились с этим племенем")
	}
	if tribe.Attitude[c.ID] < 55 {
		return errors.New("вождь согласится породниться при отношении не ниже 55")
	}
	if c.Treasury+1e-9 < 60 || resourceQuantity(c, "wheat")+1e-9 < 20 || resourceQuantity(c, "wood")+1e-9 < 10 {
		return errors.New("на свадьбу с вождём нужно 60 казны, 20 пшеницы и 10 дерева")
	}
	return nil
}

// KinshipTribe — страна роднится с вождём племени.
func (e *Engine) KinshipTribe(countryID string, q, r int) error {
	c, _, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return err
	}
	if err := e.CanStoneKinship(c, tribe); err != nil {
		return err
	}
	c.Treasury -= 60
	spendResource(c, "wheat", 20)
	spendResource(c, "wood", 10)
	tribe.KinWith = append(tribe.KinWith, c.ID)
	if tribe.Trade == nil {
		tribe.Trade = map[string]bool{}
	}
	tribe.Trade[c.ID] = true
	if tribe.Attitude[c.ID] < 80 {
		tribe.Attitude[c.ID] = 80
	}
	c.StoneKinTribes++
	c.StonePoints += 15
	c.LaughPoints += 6
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
	}
	text := fmt.Sprintf("Династический обряд: страна %s породнилась с племенем «%s»! Вождь прислал в подарок гуся, а племя теперь числится роднёй", c.Name, tribe.Name)
	e.stoneNews(c, text)
	return nil
}

// CanStoneTribeHuntHelp проверяет, можно ли позвать племя на охоту.
func (e *Engine) CanStoneTribeHuntHelp(c *Country, tribe *Tribe) error {
	if c == nil || tribe == nil {
		return errors.New("племя не найдено")
	}
	if !c.StoneReady {
		e.EnsureStoneAge(c)
	}
	if c.Era != EraStone {
		return errors.New("на охоту племена зовут только в Каменном веке")
	}
	if c.StoneHuntHelp > 0 {
		return fmt.Errorf("помощь уже обещана: %s (+%d%%)", c.StoneHuntHelpBy, c.StoneHuntHelp)
	}
	kin := containsString(tribe.KinWith, c.ID)
	if tribe.Attitude[c.ID] < 25 && !kin {
		return errors.New("племя поможет на охоте при отношении не ниже 25")
	}
	if resourceQuantity(c, "wheat")+1e-9 < 10 {
		return errors.New("за помощь племени нужно 10 пшеницы")
	}
	return nil
}

// AskTribeHuntHelp — племя помогает в следующей охоте.
func (e *Engine) AskTribeHuntHelp(countryID string, q, r int) error {
	c, _, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return err
	}
	if err := e.CanStoneTribeHuntHelp(c, tribe); err != nil {
		return err
	}
	spendResource(c, "wheat", 10)
	bonus := 10
	kin := containsString(tribe.KinWith, c.ID)
	if kin {
		bonus += 5
	}
	if t, ok := LookupStoneTotem(c.StoneTotem); ok {
		bonus += t.HuntBonus / 3
	}
	c.StoneHuntHelp = clampRange(bonus, 5, StoneHuntHelpMax)
	c.StoneHuntHelpBy = "племя «" + tribe.Name + "»"
	c.StonePoints += 2
	c.LaughPoints += 2
	text := fmt.Sprintf("Племя «%s» обещало помочь стране %s на охоте: +%d%% к успеху следующей вылазки. Вождь попросил долю добычи и место у костра", tribe.Name, c.Name, bonus)
	e.stoneNews(c, text)
	return nil
}

// ---------- Ежедневный тик ----------

func (e *Engine) processStoneAge(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.StoneReady {
		return
	}
	if c.Era != EraStone {
		if c.StoneStage < 3 {
			c.StoneStage = 3
		}
		if c.StoneHunt != nil {
			c.StoneHunt = nil
		}
		return
	}
	if c.StoneShaman == nil {
		c.StoneShaman = newStoneShaman(c)
	}
	if c.StoneRitualCooldown > 0 {
		c.StoneRitualCooldown--
	}
	if t, ok := LookupStoneTotem(c.StoneTotem); ok && t.LaughPerTick > 0 {
		c.LaughPoints += t.LaughPerTick
	}
	if c.StoneHunt != nil {
		c.StoneHunt.DaysLeft--
		if c.StoneHunt.DaysLeft <= 0 {
			e.resolveStoneHunt(c)
		}
	}
	// Стадия растёт сама, когда очков древности достаточно (не чаще раза в день).
	if c.StoneStage < 3 && e.StoneProgress(c) >= StoneStageThreshold(c.StoneStage+1) {
		e.raiseStoneStage(c)
	}
	if c.ID != e.PlayerCountry {
		e.aiStoneAge(c)
	}
}

func (e *Engine) aiStoneAge(c *Country) {
	if c == nil || c.Era != EraStone || !c.StoneReady {
		return
	}
	if c.StoneTotem == "" {
		c.StoneTotem = aiStoneTotem(c)
	}
	if e.Time%5 != int(stableHash(c.ID, "stone-ai")%5) {
		return
	}
	step := e.Time / 5
	h := stableHash(c.ID, "stone-ai-step", fmt.Sprintf("%d", step))

	// Обряды шамана (примерно раз в 15 дней).
	if c.StoneRitualCooldown == 0 && c.Treasury >= 60 && (step+int(stableHash(c.ID, "stone-ai-ritual")%3))%3 == 0 {
		ids := []string{"rain", "hunt", "spirits", "goose"}
		id := ids[int(h)%len(ids)]
		_ = e.PerformRitual(c.ID, id)
	}

	// Племена: обряд, родство, помощь на охоте.
	tiles := e.stoneTribeTiles(c)
	if len(tiles) > 0 && c.StoneStage < 3 {
		tile := tiles[int((h>>4)%uint32(len(tiles)))]
		tribe := tile.Tribe
		rel := tribe.Attitude[c.ID]
		if !containsString(tribe.KinWith, c.ID) && rel >= 55 && c.Treasury >= 120 && c.StoneKinTribes < 2 &&
			(step+int(stableHash(c.ID, "stone-ai-kin")%6))%6 == 0 {
			_ = e.KinshipTribe(c.ID, tile.Q, tile.R)
		} else if rel < 65 && (step+int(stableHash(c.ID, "stone-ai-tribe")%3))%3 == 0 {
			_ = e.TribeRitual(c.ID, tile.Q, tile.R)
		}
		// Помощь на охоту перед вылазкой.
		if c.StoneHunt == nil && c.StoneHuntHelp == 0 {
			for _, t := range tiles {
				if e.CanStoneTribeHuntHelp(c, t.Tribe) == nil {
					_ = e.AskTribeHuntHelp(c.ID, t.Q, t.R)
					break
				}
			}
		}
	}

	// Охота на мегафауну (примерно раз в 10 дней).
	if c.StoneHunt == nil && c.StoneStage < 3 && (step+int(stableHash(c.ID, "stone-ai-hunt")%2))%2 == 0 {
		ids := []string{"cave_goose", "bison", "mammoth", "woolly_rhino", "sabertooth_hamster"}
		for k := 0; k < len(ids); k++ {
			id := ids[(int(h>>8)+k)%len(ids)]
			if e.CanStartStoneHunt(c, id) == nil {
				_ = e.StartStoneHunt(c.ID, id)
				break
			}
		}
	}

	// Наскальная живопись (примерно раз в 25 дней).
	if c.StoneStage >= 1 && len(c.StoneMurals) < len(stoneMuralDefs) && c.Treasury >= 80 &&
		(step+int(stableHash(c.ID, "stone-ai-art")%5))%5 == 0 {
		_ = e.SendCaveArtist(c.ID)
	}
}
