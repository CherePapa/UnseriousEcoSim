package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"sync"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// ConstructionOrder — заказ на постройку здания на гексе.
// Если UpgradeFrom не пуст — по завершении старая постройка заменяется новой.
type ConstructionOrder struct {
	TileQ       int    `json:"q"`
	TileR       int    `json:"r"`
	Building    string `json:"building"`
	DaysLeft    int    `json:"days_left"`
	UpgradeFrom string `json:"upgrade_from,omitempty"`
	// 0.36: заказ Совета сословий — строится своей отдельной линией и не
	// занимает площадки страны (в живой партии).
	Council bool `json:"council,omitempty"`
}

var (
	buildingsOnce  sync.Once
	buildingsList  []gamedata.Building
	buildingsIndex map[string]gamedata.Building
	buildingsErr   error
)

func mustBuildings() ([]gamedata.Building, map[string]gamedata.Building) {
	buildingsOnce.Do(func() {
		buildingsList, buildingsErr = gamedata.LoadBuildings()
		if buildingsErr != nil {
			return
		}
		buildingsIndex = make(map[string]gamedata.Building, len(buildingsList))
		for _, building := range buildingsList {
			buildingsIndex[building.ID] = building
		}
	})
	if buildingsErr != nil {
		panic(fmt.Sprintf("simulation: invalid embedded buildings data: %v", buildingsErr))
	}
	return buildingsList, buildingsIndex
}

// Buildings возвращает копию реестра построек в порядке из данных.
func Buildings() []gamedata.Building {
	list, _ := mustBuildings()
	return append([]gamedata.Building(nil), list...)
}

// LookupBuilding ищет постройку по ID.
func LookupBuilding(id string) (gamedata.Building, bool) {
	_, index := mustBuildings()
	building, ok := index[id]
	return building, ok
}

// BuildingMinEra возвращает минимальную эпоху, в которой доступна постройка.
func BuildingMinEra(b gamedata.Building) Era {
	if b.Era == "" {
		return EraStone
	}
	if era, ok := ParseEra(b.Era); ok {
		return era
	}
	return EraStone
}

// BuildingAvailable сообщает, доступна ли постройка в указанной эпохе.
func BuildingAvailable(b gamedata.Building, era Era) bool {
	return era >= BuildingMinEra(b)
}

// Места под застройку на одном гексе. Земля не резиновая: на гексе можно
// построить ограниченное число зданий (улучшения место не занимают), поэтому
// приходится выбирать специализацию гекса и расширять границы.
const (
	BaseBuildingSlots = 4
	SlotsPerCityLevel = 2
	SlotsPerEra       = 1
	MaxBuildingSlots  = 14
)

// BuildingSlots — сколько зданий помещается на гексе при данном уровне города
// и эпохе страны.
func BuildingSlots(tile *Tile, era Era) int {
	if tile == nil {
		return BaseBuildingSlots
	}
	level := tile.City
	if level < 0 {
		level = 0
	}
	if level > 3 {
		level = 3
	}
	slots := BaseBuildingSlots + SlotsPerCityLevel*level + SlotsPerEra*era.Rank()
	if slots > MaxBuildingSlots {
		slots = MaxBuildingSlots
	}
	return slots
}

// TileBuildingSlots — мест под застройку на гексе (q, r) для страны.
func (e *Engine) TileBuildingSlots(countryID string, q, r int) int {
	era := EraStone
	if c := e.Countries[countryID]; c != nil {
		era = c.Era
	}
	tile := (*Tile)(nil)
	if e.World != nil {
		tile = e.World.TileAt(q, r)
	}
	return BuildingSlots(tile, era)
}

// TileSlotUsage — сколько мест на гексе уже занято: построенные здания плюс
// заказы на новые здания в очереди (улучшения место не занимают).
func (e *Engine) TileSlotUsage(c *Country, tile *Tile) int {
	if tile == nil {
		return 0
	}
	used := len(tile.Buildings)
	if c != nil {
		for _, order := range c.Construction {
			if order.TileQ == tile.Q && order.TileR == tile.R && order.UpgradeFrom == "" {
				used++
			}
		}
	}
	return used
}

func sortedKeys(m map[string]float64) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// QueueBuilding ставит постройку в очередь страны на гексе (q, r).
// Стоимость списывается сразу; в живой партии (0.36) идёт несколько
// параллельных площадок (1 + номер эпохи), а заказы Совета строятся своей
// отдельной линией. Без Soften — прежний порядок «по одному заказу за раз».
func (e *Engine) QueueBuilding(countryID string, q, r int, buildingID string) error {
	return e.queueBuildingEx(countryID, q, r, buildingID, false)
}

func (e *Engine) queueBuildingEx(countryID string, q, r int, buildingID string, council bool) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if e.World == nil {
		return errors.New("world is not generated")
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return fmt.Errorf("tile (%d,%d) not found", q, r)
	}
	if tile.Owner != countryID {
		return errors.New("строить можно только на своей земле")
	}
	building, ok := LookupBuilding(buildingID)
	if !ok {
		return fmt.Errorf("unknown building %q", buildingID)
	}
	if building.Level > 1 {
		return errors.New("это улучшение: его строят через улучшение существующей постройки")
	}
	if !BuildingAvailable(building, country.Era) {
		return fmt.Errorf("постройка откроется в эпоху «%s»", BuildingMinEra(building).String())
	}
	if building.ID == "port" && !e.World.IsCoastal(tile) {
		return errors.New("порт можно строить только на берегу моря")
	}
	if slots := BuildingSlots(tile, country.Era); e.TileSlotUsage(country, tile) >= slots {
		return fmt.Errorf("на гексе нет свободных мест под застройку (%d/%d): растите город, меняйте эпоху или занимайте новые земли",
			e.TileSlotUsage(country, tile), slots)
	}
	tc := e.ConstructionTreasuryCost(building)
	if tc > 0 && country.Treasury+1e-9 < tc {
		return fmt.Errorf("не хватает казны на подрядчиков: нужно %.0f", tc)
	}
	if err := e.payBuildCost(country, building.Cost); err != nil {
		return err
	}
	if tc > 0 {
		country.Treasury -= tc
	}

	country.Construction = append(country.Construction, ConstructionOrder{
		TileQ:    q,
		TileR:    r,
		Building: buildingID,
		DaysLeft: building.BuildDays,
		Council:  council,
	})
	return nil
}

// ConstructionTreasuryCost — плата подрядчикам из казны за постройку или
// улучшение. В «живой» партии с игроком деньги — такой же ресурс стройки,
// как дерево и камень: они конкурируют с армией и дипломатией. В тестах без
// игрока (PlayerCountry == "") стоимость нулевая, чтобы старые проверки
// строительства не менялись.
func (e *Engine) ConstructionTreasuryCost(b gamedata.Building) float64 {
	if e.PlayerCountry == "" {
		return 0
	}
	base := 20.0 + 6.0*float64(b.BuildDays)
	if b.Level > 1 {
		base *= 1 + 0.5*float64(b.Level-1)
	}
	return math.Round(base)
}

// payBuildCost проверяет наличие всех ресурсов и затем списывает их.
func (e *Engine) payBuildCost(country *Country, cost map[string]float64) error {
	for _, key := range sortedKeys(cost) {
		need := cost[key]
		if resourceQuantity(country, key)+1e-9 < need {
			return fmt.Errorf("не хватает ресурса: %s (нужно %g)", ResourceTitle(key), need)
		}
	}
	for _, key := range sortedKeys(cost) {
		spendResource(country, key, cost[key])
	}
	return nil
}

// QueueUpgrade ставит в очередь улучшение существующей постройки на гексе:
// старая постройка заменяется следующей ступенью из цепочки upgrade_to.
func (e *Engine) QueueUpgrade(countryID string, q, r int, targetID string) error {
	return e.queueUpgradeEx(countryID, q, r, targetID, false)
}

func (e *Engine) queueUpgradeEx(countryID string, q, r int, targetID string, council bool) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if e.World == nil {
		return errors.New("world is not generated")
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return fmt.Errorf("tile (%d,%d) not found", q, r)
	}
	if tile.Owner != countryID {
		return errors.New("улучшать можно только свою постройку")
	}
	target, ok := LookupBuilding(targetID)
	if !ok {
		return fmt.Errorf("unknown building %q", targetID)
	}
	if target.Level <= 1 {
		return errors.New("это не улучшение")
	}
	fromID := ""
	for _, id := range tile.Buildings {
		if current, ok := LookupBuilding(id); ok && current.UpgradeTo == targetID {
			fromID = id
			break
		}
	}
	if fromID == "" {
		return errors.New("на гексе нет подходящей постройки для улучшения")
	}
	if !BuildingAvailable(target, country.Era) {
		return fmt.Errorf("улучшение откроется в эпоху «%s»", BuildingMinEra(target).String())
	}
	tc := e.ConstructionTreasuryCost(target)
	if tc > 0 && country.Treasury+1e-9 < tc {
		return fmt.Errorf("не хватает казны на подрядчиков: нужно %.0f", tc)
	}
	if err := e.payBuildCost(country, target.Cost); err != nil {
		return err
	}
	if tc > 0 {
		country.Treasury -= tc
	}
	country.Construction = append(country.Construction, ConstructionOrder{
		TileQ:       q,
		TileR:       r,
		Building:    targetID,
		DaysLeft:    target.BuildDays,
		UpgradeFrom: fromID,
		Council:     council,
	})
	return nil
}

// CancelConstruction отменяет заказ в очереди по индексу (без возврата ресурсов).
func (e *Engine) CancelConstruction(countryID string, index int) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if index < 0 || index >= len(country.Construction) {
		return errors.New("в очереди нет такой стройки")
	}
	country.Construction = append(country.Construction[:index], country.Construction[index+1:]...)
	return nil
}

// CancelConstructionAt отменяет первый заказ на указанном гексе.
func (e *Engine) CancelConstructionAt(countryID string, q, r int) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	for i, order := range country.Construction {
		if order.TileQ == q && order.TileR == r {
			country.Construction = append(country.Construction[:i], country.Construction[i+1:]...)
			return nil
		}
	}
	return errors.New("на этом гексе нет стройки")
}

// ConstructionSites — сколько построек страна может вести одновременно:
// в точных тестах без Soften — одна, в живой партии (0.36) — 1 + номер эпохи
// (Каменный век — 1, Индустриальная эра — 6). Заказы Совета сословий идут
// отдельной линией (одна постройка Совета за раз) и площадки не занимают.
func (e *Engine) ConstructionSites(c *Country) int {
	if c == nil {
		return 1
	}
	if e == nil || !e.Soften {
		return 1
	}
	return 1 + c.Era.Rank()
}

// processConstruction продвигает стройки страны. В живой партии (0.36)
// параллельно идут до ConstructionSites() заказов страны плюс один заказ
// Совета; без Soften — прежний порядок: только первый заказ в очереди.
func (e *Engine) processConstruction(c *Country) {
	if len(c.Construction) == 0 || e.World == nil {
		return
	}
	sites := 1
	councilSites := 0
	if e.Soften {
		sites = e.ConstructionSites(c)
		councilSites = 1
	}
	// 0.37: один раз собираем мятежные города страны (TileAt — линейный поиск).
	var rebelTiles map[[2]int]bool
	if e.Soften {
		rebelTiles = map[[2]int]bool{}
		for _, tl := range e.World.TilesByOwner(c.ID) {
			if tl != nil && tl.CityRebelStage > 0 {
				rebelTiles[[2]int{tl.Q, tl.R}] = true
			}
		}
	}
	done := make([]bool, len(c.Construction))
	playerActive, councilActive := 0, 0
	anyDone := false
	for i := range c.Construction {
		order := &c.Construction[i]
		active := false
		if order.Council {
			if councilActive < councilSites {
				councilActive++
				active = true
			}
		} else if playerActive < sites {
			playerActive++
			active = true
		}
		if !active {
			continue
		}
		// 0.37: в бунтующем или восставшем городе стройка заморожена.
		if e.Soften && rebelTiles[[2]int{order.TileQ, order.TileR}] {
			continue
		}
		order.DaysLeft--
		if order.DaysLeft > 0 {
			continue
		}
		done[i] = true
		anyDone = true
		e.finishConstructionOrder(c, *order)
	}
	if !anyDone {
		return
	}
	kept := c.Construction[:0]
	for i, order := range c.Construction {
		if !done[i] {
			kept = append(kept, order)
		}
	}
	c.Construction = kept
}

// finishConstructionOrder достраивает заказ на гексе (если гекс всё ещё наш).
func (e *Engine) finishConstructionOrder(c *Country, order ConstructionOrder) {
	tile := e.World.TileAt(order.TileQ, order.TileR)
	if tile == nil || tile.Owner != c.ID {
		return
	}
	if order.UpgradeFrom != "" {
		for i, id := range tile.Buildings {
			if id == order.UpgradeFrom {
				tile.Buildings[i] = order.Building
				return
			}
		}
	}
	tile.Buildings = append(tile.Buildings, order.Building)
}

// processBuildings запускает производство всех построек страны.
// Модификаторы страны считаются один раз на страну за тик: производство
// построек их не меняет, а пересчёт на каждую постройку съедал половину хода.
func (e *Engine) processBuildings(c *Country) {
	if e.World == nil {
		return
	}
	var mods gamedata.Modifiers
	modsReady := false
	for _, tile := range e.World.TilesByOwner(c.ID) {
		// Оккупированные врагом гексы не работают на прежнего владельца.
		if tile.Occupier != "" && tile.Occupier != c.ID {
			continue
		}
		for _, id := range tile.Buildings {
			building, ok := LookupBuilding(id)
			if !ok {
				continue
			}
			if !modsReady {
				mods = e.CountryModifiers(c)
				modsReady = true
			}
			// 0.37: в бунтующем городе мастерские почти стоят, в восставшем — совсем.
			e.runBuildingWithMult(c, building, mods, CityRebellionProductionMult(tile))
		}
	}
}

// runBuilding: если в складе хватает сырья — списывает его и добавляет продукцию.
// Не хватает хотя бы одного ресурса — постройка простаивает.
func (e *Engine) runBuilding(c *Country, b gamedata.Building) {
	e.runBuildingWith(c, b, e.CountryModifiers(c))
}

func (e *Engine) runBuildingWith(c *Country, b gamedata.Building, mods gamedata.Modifiers) {
	e.runBuildingWithMult(c, b, mods, 1)
}

func (e *Engine) runBuildingWithMult(c *Country, b gamedata.Building, mods gamedata.Modifiers, mult float64) {
	if mult <= 0 {
		return
	}
	for _, key := range sortedKeys(b.Inputs) {
		if resourceQuantity(c, key)+1e-9 < b.Inputs[key] {
			return
		}
	}
	for _, key := range sortedKeys(b.Inputs) {
		spendResource(c, key, b.Inputs[key])
	}
	for _, key := range sortedKeys(b.Outputs) {
		amount := b.Outputs[key] * (1 + mods.Production[key]) * mult
		addResource(c, key, amount)
		c.GDP += amount * e.PriceOf(key)
	}
}
