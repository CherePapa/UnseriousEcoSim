package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Параметры сухопутных армий и оккупации.
const (
	ArmySize             = 500.0 // номинальный размер полка
	ArmyMaxShare         = 0.06  // максимальная доля населения в армии
	ArmyStartingShare    = 0.03  // стартовое ополчение
	ArmyRecruitTreasury  = 25.0  // стоимость полка в казне
	ArmyRecruitTools     = 5.0
	ArmyRecruitIron      = 2.0
	ArmyRecruitCloth     = 2.0   // 0.36: обмундирование (ткани) на полк
	ArmyUpkeepPerSoldier = 0.008 // содержание в казне за солдата в день

	// 0.36 «Тыл и довольство»: снабжение полков. Каждый день полки съедают
	// провиант, обмундирование и инструменты (с Раннего Нового времени —
	// порох, в Индустриальной эре — сталь). Нормы — на солдата в день: на полк
	// в 500 человек это 1 пшеницы, 0.2 ткани, 0.1 инструментов, 0.1 пороха
	// или 0.05 стали. Без снабжения полк теряет мораль, дерётся вполсилы,
	// не пополняется и не нанимается, а через 10 дней начинает дезертировать.
	ArmySupplyWheatPerSoldier     = 0.002
	ArmySupplyClothPerSoldier     = 0.0004
	ArmySupplyToolsPerSoldier     = 0.0002
	ArmySupplyGunpowderPerSoldier = 0.0002
	ArmySupplySteelPerSoldier     = 0.0001
	ArmyUnsuppliedMoraleLoss      = 5.0
	ArmyUnsuppliedPowerMult       = 0.30 // 0.37: без пайка полк воюет втрое хуже
	ArmyUnsuppliedDesertAfter     = 5
	ArmyUnsuppliedDesertRate      = 0.05
	ArmyReinforceWheatPerSoldier  = 0.004 // 0.36: провиант на пополнение (500 чел. → 2 пшеницы)
	ArmyMoveDays                  = 3     // дней на гекс без дороги
	ArmyRoadMoveDays              = 2     // дней на гекс по дороге
	ArmyBattleWinScore            = 8     // вклад победы в бою в перевес войны
	ArmyCaptureScore              = 25    // вклад закрепления гекса в перевес войны
	OccupationBaseDays            = 3
	OccupationAdjacentDays        = 2
	OccupationMaxDays             = 4
)

// TileCoord — координаты гекса (для маршрутов армий).
type TileCoord struct {
	Q int `json:"q"`
	R int `json:"r"`
}

// Army — сухопутный полк страны на карте.
type Army struct {
	ID           string      `json:"id"`
	Owner        string      `json:"owner"`
	Name         string      `json:"name"`
	Q            int         `json:"q"`
	R            int         `json:"r"`
	Strength     float64     `json:"strength"`
	MaxStrength  float64     `json:"max_strength"`
	Morale       float64     `json:"morale"`
	Moving       bool        `json:"moving,omitempty"`
	Path         []TileCoord `json:"path,omitempty"`
	MoveDaysLeft int         `json:"move_days_left,omitempty"`
	Wins         int         `json:"wins,omitempty"` // победы в боях; с третьей полк становится «Гвардейским»
}

// ArmyTitle — название полка для интерфейса и газеты: после трёх побед полк
// получает почётное звание «Гвардейский».
func ArmyTitle(a *Army) string {
	if a == nil {
		return "Полк"
	}
	if a.Wins >= 3 {
		return "Гвардейский «" + a.Name + "»"
	}
	return "«" + a.Name + "»"
}

// RecruitOffer — условия найма очередного полка.
type RecruitOffer struct {
	Size       int
	Treasury   float64
	Tools      float64
	Iron       float64
	Cloth      float64 // 0.36: обмундирование (0 в тестах без Soften)
	Population int
	Reason     string // пусто — полк можно нанять
}

// ArmySupplyLine — одна строка дневного снабжения полков страны.
type ArmySupplyLine struct {
	Good   string
	Amount float64
	Have   float64
	OK     bool
}

// ArmySupplyLines — из чего состоит дневной паёк полков страны в её эпоху.
func (e *Engine) ArmySupplyLines(c *Country) []ArmySupplyLine {
	if c == nil {
		return nil
	}
	need := e.TotalArmyStrength(c.ID)
	line := func(good string, perSoldier float64) ArmySupplyLine {
		amount := perSoldier * need
		have := resourceQuantity(c, good)
		return ArmySupplyLine{Good: good, Amount: amount, Have: have, OK: have+1e-9 >= amount}
	}
	lines := []ArmySupplyLine{line("wheat", ArmySupplyWheatPerSoldier)}
	if c.Era >= EraBronze {
		lines = append(lines, line("cloth", ArmySupplyClothPerSoldier))
	}
	lines = append(lines, line("tools", ArmySupplyToolsPerSoldier))
	if c.Era >= EraEarlyModern {
		lines = append(lines, line("gunpowder", ArmySupplyGunpowderPerSoldier))
	}
	if c.Era >= EraIndustrial {
		lines = append(lines, line("steel", ArmySupplySteelPerSoldier))
	}
	return lines
}

func eraArmyCapMult(era Era) float64 {
	switch era {
	case EraBronze:
		return 1.1
	case EraAntiquity:
		return 1.2
	case EraMedieval:
		return 1.3
	case EraEarlyModern:
		return 1.4
	case EraIndustrial:
		return 1.5
	default:
		return 1.0
	}
}

// ArmyLimit — лимит общей численности армии страны (6% населения × эпоха).
func (e *Engine) ArmyLimit(countryID string) int {
	c := e.Countries[countryID]
	if c == nil {
		return 0
	}
	// Солдаты — те же жители страны, поэтому лимит считается от всего населения.
	pop := float64(c.Population) + e.TotalArmyStrength(countryID)
	limitMult := 1.0
	// 0.35: военный курс — «всеобщая мобилизация»: лимит армии +30%.
	if e.courseFor(countryID) == VictoryMilitary {
		limitMult = MilitaryCourseArmyLimitMult
	}
	return int(pop*ArmyMaxShare*eraArmyCapMult(c.Era)*limitMult + 0.5)
}

// TotalArmyStrength — суммарная численность всех полков страны.
func (e *Engine) TotalArmyStrength(countryID string) float64 {
	total := 0.0
	for _, a := range e.Armies {
		if a != nil && a.Owner == countryID && a.Strength > 0 {
			total += a.Strength
		}
	}
	return total
}

// CountryArmies возвращает полки страны в стабильном порядке.
func (e *Engine) CountryArmies(countryID string) []*Army {
	var result []*Army
	for _, a := range e.Armies {
		if a != nil && a.Owner == countryID && a.Strength > 0 {
			result = append(result, a)
		}
	}
	return result
}

// LookupArmy ищет полк по ID.
func (e *Engine) LookupArmy(id string) *Army {
	for _, a := range e.Armies {
		if a != nil && a.ID == id {
			return a
		}
	}
	return nil
}

func (e *Engine) addArmy(ownerID, name string, q, r int, strength, morale float64) *Army {
	e.ArmySeq++
	army := &Army{
		ID:          fmt.Sprintf("A%03d", e.ArmySeq),
		Owner:       ownerID,
		Name:        name,
		Q:           q,
		R:           r,
		Strength:    strength,
		MaxStrength: strength,
		Morale:      clampMorale(morale),
	}
	e.Armies = append(e.Armies, army)
	return army
}

// CreateStartingArmies создаёт стартовое ополчение странам, у которых ещё нет полков.
func (e *Engine) CreateStartingArmies() {
	if e.World == nil {
		return
	}
	has := map[string]bool{}
	for _, a := range e.Armies {
		if a != nil {
			has[a.Owner] = true
		}
	}
	for _, id := range e.CountryIDs() {
		if has[id] {
			continue
		}
		c := e.Countries[id]
		if c == nil {
			continue
		}
		tile := e.CapitalTile(c)
		if tile == nil {
			tiles := e.World.TilesByOwner(id)
			if len(tiles) > 0 {
				tile = tiles[0]
			}
		}
		if tile == nil {
			continue
		}
		size := math.Round(float64(c.Population) * ArmyStartingShare)
		if size < 100 {
			size = 100
		}
		if limit := float64(e.ArmyLimit(id)); size > limit {
			size = limit
		}
		if size < 1 {
			continue
		}
		e.addArmy(id, "Ополчение", tile.Q, tile.R, size, 100)
	}
}

// ArmyRecruitOffer рассчитывает следующий полк и его стоимость.
func (e *Engine) ArmyRecruitOffer(countryID string) RecruitOffer {
	c := e.Countries[countryID]
	if c == nil {
		return RecruitOffer{Reason: "нет страны"}
	}
	if e.World == nil {
		return RecruitOffer{Reason: "мир не создан"}
	}
	remaining := e.ArmyLimit(countryID) - int(math.Round(e.TotalArmyStrength(countryID)))
	if remaining < 100 {
		return RecruitOffer{Reason: "лимит армии исчерпан"}
	}
	size := int(ArmySize)
	if remaining < size {
		size = remaining
	}
	if c.Population <= size {
		return RecruitOffer{Reason: "мало населения для набора"}
	}
	// 0.36: неснабжаемые полки не нанимают новых — сначала тыл.
	if e.Soften && c.ArmyUnsupplied > 0 {
		return RecruitOffer{Reason: "полки не снабжены — сначала наладьте снабжение (провиант, ткани, инструменты, порох)"}
	}
	ratio := float64(size) / ArmySize
	discount := 1.0
	// 0.35: военный курс — наём полка дешевле на 25%.
	if e.courseFor(countryID) == VictoryMilitary {
		discount = 1 - MilitaryCourseRecruitDiscount
	}
	treasury := math.Ceil(ArmyRecruitTreasury * ratio * discount)
	if treasury < 1 {
		treasury = 1
	}
	tools := math.Ceil(ArmyRecruitTools * ratio * discount)
	iron := math.Ceil(ArmyRecruitIron * ratio * discount)
	cloth := 0.0
	if e.Soften {
		cloth = math.Ceil(ArmyRecruitCloth * ratio * discount)
		if cloth < 1 {
			cloth = 1
		}
	}
	offer := RecruitOffer{
		Size:       size,
		Treasury:   treasury,
		Tools:      tools,
		Iron:       iron,
		Cloth:      cloth,
		Population: size,
	}
	switch {
	case c.Treasury+1e-9 < treasury:
		offer.Reason = fmt.Sprintf("нужно %d казны", int(treasury))
	case resourceQuantity(c, "tools")+1e-9 < tools:
		offer.Reason = fmt.Sprintf("нужно %d инструментов", int(tools))
	case resourceQuantity(c, "iron")+1e-9 < iron:
		offer.Reason = fmt.Sprintf("нужно %d железа", int(iron))
	case e.Soften && resourceQuantity(c, "cloth")+1e-9 < cloth:
		offer.Reason = fmt.Sprintf("нужно %d ткани на обмундирование", int(cloth))
	}
	return offer
}

// RaiseArmy формирует новый полк в столице.
func (e *Engine) RaiseArmy(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	offer := e.ArmyRecruitOffer(countryID)
	if offer.Reason != "" {
		return errors.New(offer.Reason)
	}
	tile := e.CapitalTile(c)
	if tile == nil {
		tiles := e.World.TilesByOwner(countryID)
		if len(tiles) > 0 {
			tile = tiles[0]
		}
	}
	if tile == nil || tile.Terrain == TerrainSea {
		return errors.New("нет гекса для размещения полка")
	}
	c.Treasury -= offer.Treasury
	spendResource(c, "tools", offer.Tools)
	spendResource(c, "iron", offer.Iron)
	if offer.Cloth > 0 {
		spendResource(c, "cloth", offer.Cloth)
	}
	c.Population -= offer.Population
	if c.Population < 1 {
		c.Population = 1
	}
	tile.Population -= offer.Population
	if tile.Population < 1 {
		tile.Population = 1
	}
	c.ArmyCounter++
	name := fmt.Sprintf("%d-й полк", c.ArmyCounter)
	e.addArmy(c.ID, name, tile.Q, tile.R, float64(offer.Size), 100)
	e.addChronicle(fmt.Sprintf("Страна %s сформировала %s (%d чел.)", c.Name, name, offer.Size))
	return nil
}

// DisbandArmy распускает полк: половина солдат возвращается в население.
func (e *Engine) DisbandArmy(countryID, armyID string) error {
	army := e.LookupArmy(armyID)
	if army == nil || army.Owner != countryID {
		return errors.New("полк не найден")
	}
	idx := -1
	for i, a := range e.Armies {
		if a == army {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("полк не найден")
	}
	if c := e.Countries[countryID]; c != nil {
		c.Population += int(army.Strength * 0.5)
	}
	e.Armies = append(e.Armies[:idx], e.Armies[idx+1:]...)
	e.addChronicle(fmt.Sprintf("Страна %s распустила полк «%s»", e.countryName(countryID), army.Name))
	return nil
}

func (e *Engine) countryName(id string) string {
	if c := e.Countries[id]; c != nil {
		return c.Name
	}
	return id
}

func clampMorale(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// armyPassable: полк ходит только по своей земле и земле врагов по войне.
func (e *Engine) armyPassable(ownerID string, tile *Tile) bool {
	if tile == nil || tile.Terrain == TerrainSea {
		return false
	}
	if tile.Owner == ownerID {
		return true
	}
	return tile.Owner != "" && e.IsAtWar(ownerID, tile.Owner)
}

func (e *Engine) armyStepDays(from, to *Tile) int {
	if (from != nil && from.Road) || (to != nil && to.Road) {
		return ArmyRoadMoveDays
	}
	return ArmyMoveDays
}

// OrderArmyMarch прокладывает маршрут полка к гексу (tq; tr).
func (e *Engine) OrderArmyMarch(countryID, armyID string, tq, tr int) error {
	if e.World == nil {
		return errors.New("world is not generated")
	}
	army := e.LookupArmy(armyID)
	if army == nil || army.Owner != countryID {
		return errors.New("полк не найден")
	}
	target := e.World.TileAt(tq, tr)
	if target == nil {
		return errors.New("гекс не найден")
	}
	if target.Terrain == TerrainSea {
		return errors.New("по морю армия не пройдёт")
	}
	if army.Q == tq && army.R == tr {
		return errors.New("полк уже на этом гексе")
	}
	if !e.armyPassable(countryID, target) {
		return errors.New("туда нельзя пройти: это не ваша земля и не территория врага")
	}
	start := TileCoord{Q: army.Q, R: army.R}
	goal := TileCoord{Q: tq, R: tr}
	queue := []TileCoord{start}
	visited := map[TileCoord]bool{start: true}
	parent := map[TileCoord]TileCoord{}
	found := false
	for len(queue) > 0 && !found {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range axialDirections {
			next := TileCoord{Q: cur.Q + d[0], R: cur.R + d[1]}
			if visited[next] {
				continue
			}
			tile := e.World.TileAt(next.Q, next.R)
			if tile == nil || !e.armyPassable(countryID, tile) {
				continue
			}
			visited[next] = true
			parent[next] = cur
			if next == goal {
				found = true
				break
			}
			queue = append(queue, next)
		}
	}
	if !found {
		return errors.New("нет пути к гексу")
	}
	path := make([]TileCoord, 0, 8)
	for cur := goal; cur != start; cur = parent[cur] {
		path = append(path, cur)
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	army.Path = path
	army.Moving = true
	firstTile := e.World.TileAt(start.Q, start.R)
	army.MoveDaysLeft = e.armyStepDays(firstTile, e.World.TileAt(path[0].Q, path[0].R))
	return nil
}

// OrderArmyHome отправляет полк в столицу (или ближайший свой гекс).
func (e *Engine) OrderArmyHome(countryID, armyID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return errors.New("нет страны")
	}
	army := e.LookupArmy(armyID)
	if army == nil || army.Owner != countryID {
		return errors.New("полк не найден")
	}
	target := e.CapitalTile(c)
	if target == nil {
		tiles := e.World.TilesByOwner(countryID)
		if len(tiles) > 0 {
			target = tiles[0]
		}
	}
	if target == nil {
		return errors.New("нет своей земли")
	}
	if army.Q == target.Q && army.R == target.R {
		army.Moving = false
		army.Path = nil
		army.MoveDaysLeft = 0
		return nil
	}
	return e.OrderArmyMarch(countryID, armyID, target.Q, target.R)
}

func (e *Engine) armiesOnTile(ownerID string, q, r int) []*Army {
	var result []*Army
	for _, a := range e.Armies {
		if a != nil && a.Owner == ownerID && a.Q == q && a.R == r && a.Strength > 0 {
			result = append(result, a)
		}
	}
	return result
}

func (e *Engine) armiesAt(q, r int) []*Army {
	var result []*Army
	for _, a := range e.Armies {
		if a != nil && a.Q == q && a.R == r && a.Strength > 0 {
			result = append(result, a)
		}
	}
	return result
}

// processArmySupply списывает дневной паёк полков (0.36, живая партия) и
// применяет последствия нехватки: мораль −5/день, бой ×0.3, найм и
// пополнение недоступны, после 5 дней голода — дезертирство (−5% силы/день).
func (e *Engine) processArmySupply(c *Country, armies []*Army) {
	if c == nil {
		return
	}
	lines := e.ArmySupplyLines(c)
	for _, l := range lines {
		if !l.OK {
			c.ArmyUnsupplied++
			for _, a := range armies {
				a.Morale = clampMorale(a.Morale - ArmyUnsuppliedMoraleLoss)
				if c.ArmyUnsupplied >= ArmyUnsuppliedDesertAfter {
					a.Strength *= 1 - ArmyUnsuppliedDesertRate
				}
			}
			return
		}
	}
	for _, l := range lines {
		if l.Amount > 0 {
			spendResource(c, l.Good, l.Amount)
		}
	}
	c.ArmyUnsupplied = 0
}

// processArmies: содержание, движение, бои, оккупация и чистка погибших полков.
func (e *Engine) processArmies() {
	if e.World == nil {
		return
	}
	// Содержание армий.
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		armies := e.CountryArmies(id)
		if len(armies) == 0 {
			if e.Soften {
				c.ArmyUnsupplied = 0
			}
			continue
		}
		upkeep := 0.0
		upkeepFactor := 1.0
		if e.courseFor(id) == VictoryMilitary {
			upkeepFactor = 1 - MilitaryCourseUpkeepDiscount
		}
		for _, a := range armies {
			upkeep += a.Strength * ArmyUpkeepPerSoldier * upkeepFactor
		}
		if c.Treasury >= upkeep {
			c.Treasury -= upkeep
		} else {
			c.Treasury = 0
			for _, a := range armies {
				a.Morale = clampMorale(a.Morale - 10)
				if a.Morale < 15 {
					a.Strength *= 0.92
				}
			}
		}
		// 0.36 «Тыл и довольство»: дневной паёк полков (провиант,
		// обмундирование, инструменты, с Нового времени — порох, в
		// Индустриальную эру — сталь). Только в живой партии.
		if e.Soften {
			e.processArmySupply(c, armies)
		}
	}

	// Движение по маршрутам.
	for _, a := range e.Armies {
		if a == nil || a.Strength <= 0 {
			continue
		}
		if !a.Moving || len(a.Path) == 0 {
			a.Moving = false
			a.Path = nil
			a.MoveDaysLeft = 0
			continue
		}
		a.MoveDaysLeft--
		if a.MoveDaysLeft > 0 {
			continue
		}
		next := a.Path[0]
		tile := e.World.TileAt(next.Q, next.R)
		if tile == nil || !e.armyPassable(a.Owner, tile) {
			a.Moving = false
			a.Path = nil
			a.MoveDaysLeft = 0
			continue
		}
		a.Q, a.R = next.Q, next.R
		a.Path = a.Path[1:]
		if len(a.Path) == 0 {
			a.Moving = false
			a.Path = nil
			a.MoveDaysLeft = 0
		} else {
			nextTile := e.World.TileAt(a.Path[0].Q, a.Path[0].R)
			a.MoveDaysLeft = e.armyStepDays(tile, nextTile)
		}
	}

	e.processBattles()
	e.processOccupation()

	// Чистка: уничтоженные полки и полки исчезнувших стран.
	kept := e.Armies[:0]
	for _, a := range e.Armies {
		if a == nil || a.Strength < 1 || e.Countries[a.Owner] == nil {
			continue
		}
		kept = append(kept, a)
	}
	e.Armies = kept
}

func (e *Engine) sideBattlePower(armies []*Army, defending bool, tile *Tile) float64 {
	total := 0.0
	for _, a := range armies {
		if a == nil || a.Strength <= 0 {
			continue
		}
		c := e.Countries[a.Owner]
		if c == nil {
			continue
		}
		power := a.Strength * (0.55 + 0.45*a.Morale/100)
		power *= 1 + e.CountryModifiers(c).ArmyMult
		power *= eraArmyMultiplier(c.Era)
		if c.GooseDays > 0 {
			power *= 1.05 // трофейный гусь вдохновляет полки
		}
		if defending && tile != nil {
			power *= tile.Terrain.DefenseBonus()
			if tile.City > 0 {
				power *= 1 + 0.08*float64(tile.City)
			}
		}
		total += power
	}
	return total
}

// awardBattleWins начисляет победы уцелевшим победителям; после третьей
// победы полк становится «Гвардейским» и получает медаль.
func (e *Engine) awardBattleWins(winners []*Army) {
	for _, a := range winners {
		if a == nil || a.Strength < 1 {
			continue
		}
		a.Wins++
		if a.Wins == 3 {
			a.Morale = clampMorale(a.Morale + 10)
			ownerName := e.countryName(a.Owner)
			if c := e.Countries[a.Owner]; c != nil {
				c.LaughPoints += 5
			}
			msg := fmt.Sprintf("Полк «%s» страны %s получил почётное звание «Гвардейский»! Медаль «За взятие огорода»", a.Name, ownerName)
			e.addChronicle(msg)
			e.addWorldNews("Жёлтая газета: " + msg)
		}
	}
}

// retreatArmy отводит полк в ближайший свой гекс, кроме указанного.
func (e *Engine) retreatArmy(a *Army, avoidQ, avoidR int) bool {
	return e.retreatArmyFrom(a, avoidQ, avoidR, true)
}

func (e *Engine) retreatArmyFrom(a *Army, avoidQ, avoidR int, avoidEnemies bool) bool {
	if a == nil || e.World == nil {
		return false
	}
	var best *Tile
	bestDist := math.MaxInt
	for _, tile := range e.World.TilesByOwner(a.Owner) {
		if tile.Terrain == TerrainSea {
			continue
		}
		if tile.Q == avoidQ && tile.R == avoidR {
			continue
		}
		if avoidEnemies && e.hasEnemyArmy(a.Owner, tile) {
			continue
		}
		d := axialDistance(a.Q, a.R, tile.Q, tile.R)
		if best == nil || d < bestDist || (d == bestDist && (tile.Q < best.Q || (tile.Q == best.Q && tile.R < best.R))) {
			best = tile
			bestDist = d
		}
	}
	if best == nil && avoidEnemies {
		return e.retreatArmyFrom(a, avoidQ, avoidR, false)
	}
	if best == nil {
		return false
	}
	a.Q, a.R = best.Q, best.R
	a.Moving = false
	a.Path = nil
	a.MoveDaysLeft = 0
	return true
}

func (e *Engine) hasEnemyArmy(ownerID string, tile *Tile) bool {
	if tile == nil {
		return false
	}
	for _, a := range e.Armies {
		if a != nil && a.Strength > 0 && a.Q == tile.Q && a.R == tile.R && a.Owner != "" && a.Owner != ownerID && e.IsAtWar(ownerID, a.Owner) {
			return true
		}
	}
	return false
}

func (e *Engine) clearOccupation(tile *Tile) {
	if tile == nil {
		return
	}
	tile.Occupier = ""
	tile.Occupation = 0
	tile.OccupationNeed = 0
}

func (e *Engine) adjacentToOwnTerritory(ownerID string, tile *Tile) bool {
	if e.World == nil || tile == nil {
		return false
	}
	for _, d := range axialDirections {
		other := e.World.TileAt(tile.Q+d[0], tile.R+d[1])
		if other != nil && other.Owner == ownerID && other.Terrain != TerrainSea {
			return true
		}
	}
	return false
}

// captureTile закрепляет оккупированный гекс за оккупантом.
func (e *Engine) captureTile(occupierID, ownerID string, tile *Tile) bool {
	if e.World == nil || tile == nil || tile.Owner != ownerID || occupierID == "" || occupierID == ownerID {
		return false
	}
	winner, loser := e.Countries[occupierID], e.Countries[ownerID]
	if winner == nil || loser == nil {
		return false
	}
	if len(e.World.TilesByOwner(ownerID)) <= 1 {
		return false // последний гекс страны не отбирается
	}
	transferred := tile.Population
	if transferred >= loser.Population {
		transferred = loser.Population - 1
	}
	if transferred < 0 {
		transferred = 0
	}
	loser.Population -= transferred
	if loser.Population < 1 {
		loser.Population = 1
	}
	winner.Population += transferred
	if transferred < tile.Population {
		tile.Population = transferred
		if tile.Population < 1 {
			tile.Population = 1
		}
	}
	wasCapital := loser.HasCapital && loser.CapitalQ == tile.Q && loser.CapitalR == tile.R
	tile.Owner = winner.ID
	e.clearOccupation(tile)
	// Гекс помнит прежнего владельца: обида и новый быт.
	tile.FormerOwner = ownerID
	tile.Unrest = UnrestCaptureBase
	if wasCapital {
		tile.Unrest += UnrestCaptureCapital
	}
	tile.UnrestStage = 0
	e.World.InvalidateIndex()
	// 0.35: взятый гекс приносит военную добычу — смех и казну.
	winner.LaughPoints += MilitaryCaptureLaugh
	winner.Treasury += MilitaryCaptureTreasury
	winner.Aggression = clampAggression(winner.Aggression + 10)
	e.relocateCapital(loser)
	if w := e.warBetween(occupierID, ownerID); w != nil {
		if w.Attacker == occupierID {
			w.Score += ArmyCaptureScore
		} else {
			w.Score -= ArmyCaptureScore
		}
		if w.Score > WarMaxScore {
			w.Score = WarMaxScore
		}
		if w.Score < -WarMaxScore {
			w.Score = -WarMaxScore
		}
	}
	e.addChronicle(fmt.Sprintf("Страна %s закрепила гекс (%d; %d) за собой (бывшая земля страны %s). Новую вывеску ещё не повесили",
		winner.Name, tile.Q, tile.R, loser.Name))
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: %s отжала гекс (%d; %d) у страны %s. Местные делают вид, что так и было",
		winner.Name, tile.Q, tile.R, loser.Name))
	return true
}

// occupationDays — сколько дней нужно на закрепление гекса: базово 3,
// 2 если гекс примыкает к своей земле или на нём дорога, +1 за город.
func (e *Engine) occupationDays(occupierID string, tile *Tile) int {
	if tile == nil {
		return OccupationBaseDays
	}
	need := OccupationBaseDays
	if tile.Road || e.adjacentToOwnTerritory(occupierID, tile) {
		need = OccupationAdjacentDays
	}
	if tile.City > 0 {
		need++
	}
	// 0.35: военный курс — оккупация гекса быстрее на 1 день.
	if e.courseFor(occupierID) == VictoryMilitary {
		need -= MilitaryCourseOccupationSave
	}
	if need > OccupationMaxDays {
		need = OccupationMaxDays
	}
	if need < 1 {
		need = 1
	}
	return need
}

// startOccupation начинает оккупацию вражеского гекса и бросает локальное событие.
func (e *Engine) startOccupation(occupierID, ownerID string, tile *Tile) bool {
	occupier, owner := e.Countries[occupierID], e.Countries[ownerID]
	if occupier == nil || owner == nil || tile == nil {
		return false
	}
	need := e.occupationDays(occupierID, tile)
	isCapital := owner.HasCapital && owner.CapitalQ == tile.Q && owner.CapitalR == tile.R
	eventText := "Тихое закрепление — без происшествий"
	roll := e.randIntn(100)
	switch {
	case roll < 12 && !isCapital:
		if e.captureTile(occupierID, ownerID, tile) {
			e.addChronicle(fmt.Sprintf("Мэр гекса (%d; %d) перешёл на сторону страны %s — гекс занят без боя",
				tile.Q, tile.R, occupier.Name))
			return true
		}
		eventText = "Мэр перешёл на вашу сторону, но последний оплот устоял"
	case roll < 30:
		need--
		if need < 1 {
			need = 1
		}
		eventText = "Жители встретили хлебом-солью: закрепление быстрее"
	case roll < 50:
		need++
		if need > OccupationMaxDays {
			need = OccupationMaxDays
		}
		occupier.LaughPoints += 2
		eventText = "Партизаны спрятали колокол: +1 день, зато +2 смеха"
	case roll < 66:
		eventText = "Гарнизон заперся в ратуше: −10 солдат"
		for _, a := range e.armiesOnTile(occupierID, tile.Q, tile.R) {
			a.Strength -= 10
			if a.Strength < 1 {
				a.Strength = 1
			}
			break
		}
	case roll < 82:
		if need > 1 {
			need--
		}
		for _, a := range e.armiesOnTile(occupierID, tile.Q, tile.R) {
			a.Morale = clampMorale(a.Morale + 5)
		}
		eventText = "Староста просит защиты: +мораль полку, закрепление быстрее"
	}
	tile.Occupier = occupierID
	tile.Occupation = 0
	tile.OccupationNeed = need
	e.addChronicle(fmt.Sprintf("Страна %s начала оккупацию гекса (%d; %d) страны %s (закрепление %d дн.): %s",
		occupier.Name, tile.Q, tile.R, owner.Name, need, eventText))
	return false
}

func (e *Engine) processOccupation() {
	if e.World == nil {
		return
	}
	for _, tile := range e.World.Tiles {
		if tile.Terrain == TerrainSea || tile.Owner == "" {
			if tile.Occupier != "" {
				e.clearOccupation(tile)
			}
			continue
		}
		ownerID := tile.Owner
		owner := e.Countries[ownerID]
		ownerArmies := e.armiesOnTile(ownerID, tile.Q, tile.R)

		if tile.Occupier != "" {
			occupierID := tile.Occupier
			occupier := e.Countries[occupierID]
			if occupier == nil || occupierID == ownerID || !e.IsAtWar(occupierID, ownerID) {
				e.clearOccupation(tile)
				continue
			}
			occArmies := e.armiesOnTile(occupierID, tile.Q, tile.R)
			if len(ownerArmies) > 0 && len(occArmies) == 0 {
				// Владелец вернул гекс.
				e.clearOccupation(tile)
				owner.LaughPoints += 2
				e.addChronicle(fmt.Sprintf("Страна %s освободила гекс (%d; %d) от оккупации", owner.Name, tile.Q, tile.R))
				continue
			}
			if len(occArmies) == 0 {
				// Оккупант ушёл — прогресс тает.
				tile.Occupation--
				if tile.Occupation <= 0 {
					e.clearOccupation(tile)
					e.addChronicle(fmt.Sprintf("Оккупация гекса (%d; %d) страной %s снята: войска ушли", tile.Q, tile.R, occupier.Name))
				}
				continue
			}
			if len(ownerArmies) > 0 {
				// Идут бои — прогресс стоит.
				continue
			}
			if tile.Occupation < tile.OccupationNeed {
				tile.Occupation++
			}
			if tile.Occupation >= tile.OccupationNeed {
				if !e.captureTile(occupierID, ownerID, tile) {
					tile.Occupation = tile.OccupationNeed - 1
					if tile.Occupation < 0 {
						tile.Occupation = 0
					}
				}
			}
			continue
		}

		if len(ownerArmies) > 0 {
			continue
		}
		// Ищем вражеский полк на гексе.
		var invader *Army
		for _, a := range e.Armies {
			if a == nil || a.Strength <= 0 || a.Q != tile.Q || a.R != tile.R {
				continue
			}
			if a.Owner != "" && a.Owner != ownerID && e.IsAtWar(a.Owner, ownerID) {
				invader = a
				break
			}
		}
		if invader != nil {
			e.startOccupation(invader.Owner, ownerID, tile)
		}
	}
}
