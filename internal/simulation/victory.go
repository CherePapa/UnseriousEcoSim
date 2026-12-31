package simulation

import (
	"fmt"
	"math"
	"strings"
)

// VictoryTech — технология, открывающая индустриальную эру.
const VictoryTech = "steam_engine"

// Альтернативные условия победы.
const (
	// ScienceVictoryTechs — порог старой (без Soften) научной победы.
	ScienceVictoryTechs = 60
	// DiplomaticVictoryPartners — сколько союзников нужно для дипломатической
	// победы (свободный курс / старая проверка).
	DiplomaticVictoryPartners = 14
	// MilitaryVictoryShare — доля земель мира для военной победы (свободный курс).
	MilitaryVictoryShare = 0.30
)

// 0.35: «Курс державы» — выбранный игроком путь к победе. Победа любого курса
// открывается только в последней (Индустриальной) эре и растянута на всю
// партию, как в Civilization V: счётчики копятся с древности, а финальная
// цель каждого пути требует довести дело до конца.
const (
	// Смех: 3000 (курс) / 3500 (свободный курс) — накапливается всю партию.
	LaughCourseThreshold = 3000.0
	// Наука: изучить технологии Индустриальной эры (курс 8, свободный 9, ИИ 9).
	// Считаются «настоящие» технологии эпохи (Паровой двигатель, конвейер,
	// электрификация, корпорации и т.д.) — всего их 9; ветвевые b_*_14/15
	// в счёт не идут: они закрыты длинной цепочкой b_*_3…b_*_13 и служат
	// лишь бонусом, а не обязательной программой.
	ScienceCourseIndustrialTechs  = 8
	ScienceVictoryIndustrialTechs = 9
	ScienceAIIndustrialTechs      = 9
	// Дипломатия: настоящие союзы (не просто торговые договоры) без войн:
	// курс 12, свободный курс 14, ИИ 16.
	DiplomacyCoursePartners = 12
	DiplomacyAIPartners     = 16
	// Военная гегемония: 20% земель мира (курс), 30% (свободный), 35% (ИИ);
	// считаются свои гексы и земли вассалов.
	MilitaryCourseShare = 0.20
	MilitaryAIShare     = 0.35
	// Индустрия: ИИ-державе для победы мало «Парового двигателя» и лидерства
	// по доходу — нужно ещё 8 технологий Индустриальной эры.
	IndustrialAIIndustrialTechs = 8

	// 0.35: «Военная гегемония 2.0» — перки военного курса.
	MilitaryCourseArmyLimitMult   = 1.3  // лимит армии +30%
	MilitaryCourseRecruitDiscount = 0.25 // наём дешевле на 25%
	MilitaryCourseUpkeepDiscount  = 0.25 // содержание дешевле на 25%
	MilitaryCourseOccupationSave  = 1    // оккупация быстрее на 1 день
	MilitaryCaptureLaugh          = 8.0  // смех за взятый гекс
	MilitaryCaptureTreasury       = 25.0 // военная добыча за взятый гекс
	TribeArmySupport              = 0.75 // вклад полков рядом с племенем в удар
)

// NormalizePlayerGoal приводит выбор курса к одному из пяти ID победы
// (или "" — свободный курс, как в старых сейвах).
func NormalizePlayerGoal(goal string) string {
	switch goal {
	case VictoryLaugh, VictoryScience, VictoryDiplomacy, VictoryMilitary, VictoryIndustrial:
		return goal
	default:
		return ""
	}
}

// PlayerGoalTitle возвращает название курса державы.
func PlayerGoalTitle(goal string) string {
	switch NormalizePlayerGoal(goal) {
	case VictoryLaugh:
		return "Цивилизация юмористов"
	case VictoryScience:
		return "Научная гегемония"
	case VictoryDiplomacy:
		return "Дипломатическая победа"
	case VictoryMilitary:
		return "Военная гегемония"
	case VictoryIndustrial:
		return "Индустриальная держава"
	default:
		return ""
	}
}

// ChoosePlayerGoal устанавливает курс державы игрока и пишет об этом в летопись.
func (e *Engine) ChoosePlayerGoal(countryID, goal string) {
	if e == nil {
		return
	}
	next := NormalizePlayerGoal(goal)
	if e.PlayerGoal == next {
		return
	}
	e.PlayerGoal = next
	c := e.Countries[countryID]
	if c == nil {
		return
	}
	if title := PlayerGoalTitle(next); title != "" {
		e.addCountryChronicle(c, fmt.Sprintf("Курс державы: «%s». Партию завершит только победа этим путём — другие цели больше не оборвут игру случайно", title))
	} else {
		e.addCountryChronicle(c, "Курс державы сброшен: партию завершит любая из побед")
	}
}

// courseFor возвращает выбранный курс, если countryID — страна игрока.
func (e *Engine) courseFor(countryID string) string {
	if e == nil || e.PlayerCountry == "" || countryID != e.PlayerCountry {
		return ""
	}
	return NormalizePlayerGoal(e.PlayerGoal)
}

func (e *Engine) laughTargetFor(countryID string) float64 {
	if e.courseFor(countryID) == VictoryLaugh {
		return LaughCourseThreshold
	}
	return LaughVictoryThreshold
}

// LaughTarget — порог победы смехом для страны с учётом её курса державы.
func (e *Engine) LaughTarget(countryID string) float64 {
	return e.laughTargetFor(countryID)
}

// isLiveAI — страна не игрок, а партия живая (Soften): для ИИ-держав цели
// победы растянуты сильнее, чтобы мир не заканчивался раньше времени.
func (e *Engine) isLiveAI(countryID string) bool {
	return e != nil && e.Soften && e.PlayerCountry != "" && countryID != e.PlayerCountry
}

func (e *Engine) diplomacyTargetFor(countryID string) int {
	target := DiplomaticVictoryPartners
	if e.courseFor(countryID) == VictoryDiplomacy {
		target = DiplomacyCoursePartners
	} else if e.isLiveAI(countryID) {
		target = DiplomacyAIPartners
	}
	// 0.39: на малой карте союзников физически меньше, чем нужно для победы
	// (на 6 странах всего 5 соседей) — в живой партии цель ограничена числом
	// остальных стран. Точные проверки без Soften не меняются.
	if e.Soften && e.PlayerCountry != "" {
		if others := len(e.CountryIDs()) - 1; others > 0 && target > others {
			target = others
		}
	}
	return target
}

// diplomaticAlliesCount — число действительных союзников страны (0.35:
// дипломатическая победа считается по союзам, а не по торговым договорам:
// торговля — это середина пути, союз — его финал).
func (e *Engine) diplomaticAlliesCount(c *Country) int {
	if c == nil {
		return 0
	}
	seen := map[string]bool{}
	for _, id := range c.Allies {
		if id != c.ID && e.Countries[id] != nil {
			seen[id] = true
		}
	}
	return len(seen)
}

// DiplomaticAlliesCount — экспорт для интерфейса и тестов.
func (e *Engine) DiplomaticAlliesCount(countryID string) int {
	return e.diplomaticAlliesCount(e.Countries[countryID])
}

func (e *Engine) militaryShareFor(countryID string) float64 {
	if e.courseFor(countryID) == VictoryMilitary {
		return MilitaryCourseShare
	}
	if e.isLiveAI(countryID) {
		return MilitaryAIShare
	}
	return MilitaryVictoryShare
}

// goalEnabled сообщает, может ли страна победить этим путём с учётом курса.
func (e *Engine) goalEnabled(countryID, victory string) bool {
	course := e.courseFor(countryID)
	return course == "" || course == victory
}

// victoryEraReady — 0.35: победить можно только дойдя до последней эпохи
// (Индустриальной), а не просто зарашив дипломатию или науку. В точных
// тестах движка без Soften (и в старых сейвах-проверках) условие не
// применяется, чтобы прежние проверки победы оставались прежними.
func (e *Engine) victoryEraReady(c *Country) bool {
	if e == nil || c == nil {
		return false
	}
	if !e.Soften {
		return true
	}
	return c.Era >= EraIndustrial
}

// IndustrialTechsLearned — сколько технологий Индустриальной эры изучила
// страна. 0.35: научная победа в живой партии — это доведённая до конца
// научная программа последней эпохи (как космическая программа в Civ V).
// Ветвевые технологии b_*_14/15 (продолжения 15 ветвей развития) не
// считаются: их 30 штук из 39, и они закрыты длинной цепочкой b_*_3…b_*_13,
// так что научная победа превращалась бы в гриндинг ветвей, а не в
// программу последней эпохи.
func (e *Engine) IndustrialTechsLearned(c *Country) int {
	if c == nil {
		return 0
	}
	n := 0
	for _, id := range c.Techs {
		if strings.HasPrefix(id, "b_") {
			continue
		}
		if tech, ok := LookupTech(id); ok && tech.Era == "industrial" && tech.SetsEra == "" {
			n++
		}
	}
	return n
}

// scienceProgress — прогресс научной победы: в живой партии это число
// изученных технологий Индустриальной эры, в старых проверках без Soften —
// общее число технологий (как раньше).
func (e *Engine) scienceProgress(c *Country) float64 {
	if c == nil {
		return 0
	}
	if e != nil && e.Soften {
		return float64(e.IndustrialTechsLearned(c))
	}
	return float64(len(c.Techs))
}

// ScienceTarget — сколько нужно для научной победы: в живой партии — технологии
// Индустриальной эры (курс 8, свободный 9, ИИ 9), без Soften — 60 технологий.
func (e *Engine) ScienceTarget(countryID string) int {
	if e == nil || !e.Soften {
		return ScienceVictoryTechs
	}
	if e.courseFor(countryID) == VictoryScience {
		return ScienceCourseIndustrialTechs
	}
	if e.isLiveAI(countryID) {
		return ScienceAIIndustrialTechs
	}
	return ScienceVictoryIndustrialTechs
}

// militaryTilesFor — земли «под рукой» страны: свои гексы плюс гексы её
// вассалов (0.35: вассалы засчитываются в военную гегемонию).
func (e *Engine) militaryTilesFor(countryID string) int {
	if e == nil || e.World == nil || e.Countries[countryID] == nil {
		return 0
	}
	tiles := len(e.World.TilesByOwner(countryID))
	for _, v := range e.vassalsOf(countryID) {
		tiles += len(e.World.TilesByOwner(v.ID))
	}
	return tiles
}

// MilitaryTilesFor — экспорт для интерфейса и тестов.
func (e *Engine) MilitaryTilesFor(countryID string) int { return e.militaryTilesFor(countryID) }

// VictoryEraReady — экспорт для интерфейса и тестов.
func (e *Engine) VictoryEraReady(c *Country) bool { return e.victoryEraReady(c) }

// Виды победы.
const (
	VictoryLaugh      = "laugh"
	VictoryScience    = "science"
	VictoryDiplomacy  = "diplomacy"
	VictoryMilitary   = "military"
	VictoryIndustrial = "industrial"
)

// Victory возвращает ID победителя и вид победы (или "", "").
//
// Победы:
//  1. Юмористическая — первой набрать LaughVictoryThreshold очков смеха.
//  2. Научная — первой изучить ScienceVictoryTechs технологий.
//  3. Дипломатическая — иметь DiplomaticVictoryPartners союзников и торговых
//     партнёров и не вести ни одной войны.
//  4. Военная — контролировать MilitaryVictoryShare всех земель мира.
//  5. Технологическая — изучить «Паровой двигатель» и иметь ВВП строго больше,
//     чем у каждой из остальных стран.
func (e *Engine) Victory() (string, string) {
	// 0.23: в режиме бога смертельные победы не завершают игру.
	if e != nil && e.GodMode {
		return "", ""
	}
	ids := e.CountryIDs()
	if len(ids) == 0 {
		return "", ""
	}

	// 1. Победа смеха. Когда выбран игрок, «Цивилизацией юмористов» может
	// стать только он: ИИ-страны копят смех для прозвищ и веселья, но не
	// обрывают партию, пересмеяв игрока на исходе первого года.
	var laughWinner *Country
	laughTie := false
	for _, id := range ids {
		c := e.Countries[id]
		if e.PlayerCountry != "" && id != e.PlayerCountry {
			continue
		}
		if !e.goalEnabled(id, VictoryLaugh) || !e.victoryEraReady(c) {
			continue
		}
		if c.LaughPoints < e.laughTargetFor(id) {
			continue
		}
		switch {
		case laughWinner == nil || c.LaughPoints > laughWinner.LaughPoints:
			laughWinner = c
			laughTie = false
		case c.LaughPoints == laughWinner.LaughPoints:
			laughTie = true
		}
	}
	if laughWinner != nil && !laughTie {
		return laughWinner.ID, VictoryLaugh
	}

	// 2. Научная победа. В живой партии — доведённая до конца научная
	// программа Индустриальной эры (число технологий этой эпохи); без Soften —
	// прежние 60 технологий.
	var scienceWinner *Country
	scienceTie := false
	for _, id := range ids {
		c := e.Countries[id]
		if !e.goalEnabled(id, VictoryScience) || !e.victoryEraReady(c) {
			continue
		}
		prog := e.scienceProgress(c)
		if prog < float64(e.ScienceTarget(id)) {
			continue
		}
		switch {
		case scienceWinner == nil || prog > e.scienceProgress(scienceWinner):
			scienceWinner = c
			scienceTie = false
		case prog == e.scienceProgress(scienceWinner):
			scienceTie = true
		}
	}
	if scienceWinner != nil && !scienceTie {
		return scienceWinner.ID, VictoryScience
	}

	// 3. Дипломатическая победа.
	var diploWinner *Country
	diploTie := false
	for _, id := range ids {
		c := e.Countries[id]
		if !e.goalEnabled(id, VictoryDiplomacy) || !e.victoryEraReady(c) {
			continue
		}
		if len(e.enemyCountries(c.ID)) > 0 {
			continue
		}
		allies := e.diplomaticAlliesCount(c)
		if allies < e.diplomacyTargetFor(id) {
			continue
		}
		switch {
		case diploWinner == nil || allies > e.diplomaticAlliesCount(diploWinner):
			diploWinner = c
			diploTie = false
		case allies == e.diplomaticAlliesCount(diploWinner):
			diploTie = true
		}
	}
	if diploWinner != nil && !diploTie {
		return diploWinner.ID, VictoryDiplomacy
	}

	// 4. Военная победа.
	if e.World != nil {
		totalLand := 0
		for _, tile := range e.World.Tiles {
			if tile.Terrain != TerrainSea {
				totalLand++
			}
		}
		if totalLand > 0 {
			var milWinner *Country
			milTie := false
			for _, id := range ids {
				c := e.Countries[id]
				if !e.goalEnabled(id, VictoryMilitary) || !e.victoryEraReady(c) {
					continue
				}
				need := int(math.Ceil(float64(totalLand) * e.militaryShareFor(id)))
				tiles := e.militaryTilesFor(id)
				if tiles < need {
					continue
				}
				switch {
				case milWinner == nil || tiles > e.militaryTilesFor(milWinner.ID):
					milWinner = c
					milTie = false
				case tiles == e.militaryTilesFor(milWinner.ID):
					milTie = true
				}
			}
			if milWinner != nil && !milTie {
				return milWinner.ID, VictoryMilitary
			}
		}
	}

	// 5. Технологическая победа.
	// Лидер по доходу определяется среди всех стран, но претендовать на победу
	// может только страна, которой этот путь разрешён курсом (или у которой
	// курс не выбран — старое поведение).
	var leader *Country
	for _, id := range ids {
		country := e.Countries[id]
		if leader == nil || country.GDP > leader.GDP {
			leader = country
		}
	}
	if leader == nil || !e.goalEnabled(leader.ID, VictoryIndustrial) || !e.victoryEraReady(leader) {
		return "", ""
	}
	if !containsString(leader.Techs, VictoryTech) {
		return "", ""
	}
	// 0.35: ИИ-державе для промышленной победы нужно ещё и 8 технологий
	// Индустриальной эры — чтобы не выигрывать в день входа в эпоху.
	if e.isLiveAI(leader.ID) && e.IndustrialTechsLearned(leader) < IndustrialAIIndustrialTechs {
		return "", ""
	}
	for _, id := range ids {
		country := e.Countries[id]
		if country.ID == leader.ID {
			continue
		}
		if country.GDP >= leader.GDP {
			return "", ""
		}
	}
	return leader.ID, VictoryIndustrial
}

// Winner возвращает ID страны-победителя или "".
func (e *Engine) Winner() string {
	id, _ := e.Victory()
	return id
}

// VictoryGoal — строка прогресса на пути к одной из побед.
type VictoryGoal struct {
	Key     string
	Title   string
	Current float64
	Target  float64
	Unit    string
	Done    bool
	Note    string
}

// VictoryGoals возвращает прогресс страны по всем видам побед.
func (e *Engine) VictoryGoals(countryID string) []VictoryGoal {
	c := e.Countries[countryID]
	if c == nil {
		return nil
	}
	// 0.35: в живой партии любая победа откроется только в Индустриальной эре.
	eraLocked := e.Soften && c.Era < EraIndustrial
	eraNote := ""
	done := func(cond bool) bool { return cond && !eraLocked }
	if eraLocked {
		eraNote = "победа откроется в Индустриальной эре"
	}
	laughTarget := e.laughTargetFor(c.ID)
	laughNote := ""
	if eraLocked {
		laughNote = eraNote
	}
	goals := []VictoryGoal{
		{
			Key: VictoryLaugh, Title: "Цивилизация юмористов",
			Current: c.LaughPoints, Target: laughTarget, Unit: "смеха",
			Done: done(c.LaughPoints >= laughTarget), Note: laughNote,
		},
	}
	techsNeed := e.ScienceTarget(c.ID)
	techsNow := e.scienceProgress(c)
	sciUnit := "технологий"
	if e.Soften {
		sciUnit = "технологий Индустриальной эры"
	}
	goals = append(goals, VictoryGoal{
		Key: VictoryScience, Title: "Научная гегемония",
		Current: techsNow, Target: float64(techsNeed), Unit: sciUnit,
		Done: done(techsNow >= float64(techsNeed)), Note: eraNote,
	})
	allies := e.diplomaticAlliesCount(c)
	diploNote := "мир со всеми"
	if wars := len(e.enemyCountries(c.ID)); wars > 0 {
		diploNote = "идёт война — дипломатия недоступна"
	}
	if eraLocked {
		diploNote = eraNote
	}
	diploTarget := e.diplomacyTargetFor(c.ID)
	if e.Soften && e.PlayerCountry != "" && diploTarget < DiplomacyCoursePartners && diploNote == "мир со всеми" {
		diploNote = "мир со всеми · на малой карте — все соседи"
	}
	goals = append(goals, VictoryGoal{
		Key: VictoryDiplomacy, Title: "Дипломатическая победа",
		Current: float64(allies), Target: float64(diploTarget), Unit: "союзников",
		Done: done(allies >= diploTarget && len(e.enemyCountries(c.ID)) == 0),
		Note: diploNote,
	})
	if e.World != nil {
		totalLand := 0
		for _, tile := range e.World.Tiles {
			if tile.Terrain != TerrainSea {
				totalLand++
			}
		}
		tiles := e.militaryTilesFor(c.ID)
		need := int(math.Ceil(float64(totalLand) * e.militaryShareFor(c.ID)))
		milNote := ""
		if eraLocked {
			milNote = eraNote
		} else if len(e.vassalsOf(c.ID)) > 0 {
			milNote = "считаются и земли вассалов"
		}
		goals = append(goals, VictoryGoal{
			Key: VictoryMilitary, Title: "Военная гегемония",
			Current: float64(tiles), Target: float64(need), Unit: "гексов",
			Done: done(tiles >= need), Note: milNote,
		})
	}
	leaderGDP := c.GDP
	isLeader := true
	for _, id := range e.CountryIDs() {
		other := e.Countries[id]
		if other == nil {
			continue
		}
		if other.GDP > leaderGDP {
			leaderGDP = other.GDP
			isLeader = false
		}
	}
	hasTech := containsString(c.Techs, VictoryTech)
	industrialNote := "нужен «Паровой двигатель»"
	if hasTech && !isLeader {
		industrialNote = "нужно обогнать лидера по доходу"
	} else if hasTech && isLeader {
		industrialNote = "вы лидер по доходу"
	}
	if eraLocked {
		industrialNote = eraNote
	}
	goals = append(goals, VictoryGoal{
		Key: VictoryIndustrial, Title: "Индустриальная держава",
		Current: c.GDP, Target: leaderGDP, Unit: "Доход",
		Done: done(hasTech && isLeader),
		Note: industrialNote,
	})
	return goals
}
