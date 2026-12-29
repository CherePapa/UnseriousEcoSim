package simulation

import "math"

// AdministrationCost — дневное содержание державы: чиновники, писцы, дороги,
// охрана казны, складов и мастерских. Растёт с числом гексов, городов,
// построек и эпохой — казна не резиновая, и большая держава требует всё
// больше расходов.
func (e *Engine) AdministrationCost(c *Country) float64 {
	if c == nil || e.World == nil {
		return 0
	}
	tiles, cities, buildings := 0, 0, 0
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile.Terrain == TerrainSea {
			continue
		}
		tiles++
		buildings += len(tile.Buildings)
		if tile.City > 0 {
			cities++
		}
	}
	cost := 1.0 + 0.6*float64(tiles) + 1.5*float64(cities) + 0.35*float64(buildings) + 2.5*float64(c.Era.Rank())
	return math.Round(cost*10) / 10
}

// ArmyUpkeepCost — дневное содержание всех полков страны.
func (e *Engine) ArmyUpkeepCost(c *Country) float64 {
	if c == nil {
		return 0
	}
	total := 0.0
	upkeepFactor := 1.0
	// 0.35: военный курс — содержание полков дешевле на 25%.
	if e.courseFor(c.ID) == VictoryMilitary {
		upkeepFactor = 1 - MilitaryCourseUpkeepDiscount
	}
	for _, a := range e.CountryArmies(c.ID) {
		if a != nil {
			total += a.Strength * ArmyUpkeepPerSoldier * upkeepFactor
		}
	}
	return math.Round(total*10) / 10
}

// processAdministration списывает содержание державы. Если казна пуста,
// жалованье не платится: чиновники и горожане начинают ворчать (лояльность
// понемногу падает). Работает только в «живой» партии с игроком, чтобы
// точные тесты чистой экономики оставались детерминированными.
func (e *Engine) processAdministration(c *Country) {
	if c == nil || e.PlayerCountry == "" {
		return
	}
	cost := e.AdministrationCost(c)
	if cost <= 0 {
		return
	}
	if c.Treasury+1e-9 >= cost {
		c.Treasury -= cost
		return
	}
	c.Treasury = 0
	if e.Time > 0 && e.Time%10 == 0 {
		e.applyLoyaltyShift(c, map[string]float64{"nobility": -1, "burghers": -1}, 1)
	}
}
