package simulation

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// 0.37 «Города и власть»: у каждого города своя верность (0..100), которая
// растёт от сытости, довольства сословий, благоустройства, городских зданий,
// гарнизона и законов, а падает от дефицита товаров, налогов, коррупции,
// смуты, войн и «Смутного времени». Ниже порога город начинает бунтовать
// (сильные дебафы), затем восстаёт (мятежники), а взятие столицы или потеря
// города свергает власть и включает «Смутное время». Всё это работает только
// в живой партии (e.Soften); в точных тестах движка поведение прежнее.
const (
	CityLoyaltyBase           = 55.0
	CityLoyaltyMoveRate       = 0.03
	CityRiotThreshold         = 20.0 // ниже — город на грани бунта
	CityRiotDaysToStart       = 3
	CityRiotRecoverTo         = 35.0
	CityRiotToUprisingDays    = 15
	CityUprisingSecedeDays    = 15
	CityRiotProdMult          = 0.25 // производство на гексе бунтующего города
	CityUprisingProdMult      = 0.0
	CityRiotTradePen          = 0.05 // к торговле страны за каждый бунтующий город
	CityUprisingTradePen      = 0.10
	CityRiotTurmoil           = 6.0
	CityUprisingTurmoil       = 12.0
	CityUprisingLaugh         = 6.0
	OverthrowDaysDuration     = 90
	OverthrowTaxMult          = 0.7
	OverthrowTradePen         = 0.20
	OverthrowResearchPen      = 0.25
	OverthrowArmyPen          = 0.20
	OverthrowTurmoilTargetAdd = 12.0
	OverthrowLoyaltyPen       = 8.0
	// 0.37: после свержения власти новая власть 365 дней не может быть свергнута
	// снова смутой (только восстанием столицы или заговором), а цель смуты
	// получает передышку −20.
	OverthrowConsolidationDays = 365
	OverthrowConsolidationDrop = 20.0

	CityDoleCostTreasury   = 15.0
	CityDoleCostWheat      = 15.0
	CityDoleLoyalty        = 15.0
	CityDoleCooldown       = 10
	CityConcessionCost     = 40.0
	CityConcessionLoyalty  = 12.0
	CityConcessionCooldown = 20
	CityTrialCost          = 20.0
	CityTrialCooldown      = 15
	CitySiegeCooldown      = 5
)

// CityLoyaltyTitle — словесная подпись верности города.
func CityLoyaltyTitle(loyalty float64, stage int) string {
	switch {
	case stage >= 2:
		return "Восстание"
	case stage == 1:
		return "Бунт"
	case loyalty >= 65:
		return "Благополучный"
	case loyalty >= 40:
		return "Ворчит"
	case loyalty >= CityRiotThreshold:
		return "Ропот"
	default:
		return "На грани бунта"
	}
}

// LiveTaxMultiplier — множитель налогов в живой партии: во время «Смутного
// времени» казна собирает на 30% меньше.
func (e *Engine) LiveTaxMultiplier(c *Country) float64 {
	if c == nil {
		return 1
	}
	if e != nil && e.Soften && c.OverthrowDays > 0 {
		return OverthrowTaxMult
	}
	return 1
}

// LoyaltyFactor — одна причина изменения верности города (0.37): что
// радует горожан и что злит (налоги, дефицит, смута, гарнизон и т.д.).
type LoyaltyFactor struct {
	Label string
	Delta float64
}

// cityLoyaltyGather собирает тяжёлые данные для расчёта верности: дефицит,
// гарнизон рядом и мятежных соседей.
func (e *Engine) cityLoyaltyGather(c *Country, tile *Tile) (short []string, garrison bool, neigh int) {
	short = e.CityNeedsShortfall(c)
	if e.World == nil {
		return short, false, 0
	}
	for _, a := range e.Armies {
		if a != nil && a.Owner == c.ID && a.Strength > 0 && axialDistance(a.Q, a.R, tile.Q, tile.R) <= 1 {
			garrison = true
			break
		}
	}
	for _, other := range e.World.TilesByOwner(c.ID) {
		if other == nil || other == tile || other.City <= 0 || other.CityRebelStage <= 0 {
			continue
		}
		if axialDistance(other.Q, other.R, tile.Q, tile.R) <= 2 {
			neigh++
		}
	}
	return short, garrison, neigh
}

// CityLoyaltyTarget — к чему стремится верность города при текущем состоянии.
func (e *Engine) CityLoyaltyTarget(c *Country, tile *Tile) float64 {
	if c == nil || tile == nil {
		return CityLoyaltyBase
	}
	short, garrison, neigh := e.cityLoyaltyGather(c, tile)
	return e.cityLoyaltyTargetWith(c, tile, short, garrison, neigh)
}

// CityLoyaltyFactors — из чего складывается цель верности города: список
// причин с вкладом в пунктах («драконовские налоги −14», «гарнизон рядом +8»).
func (e *Engine) CityLoyaltyFactors(c *Country, tile *Tile) []LoyaltyFactor {
	if c == nil || tile == nil {
		return nil
	}
	short, garrison, neigh := e.cityLoyaltyGather(c, tile)
	return e.cityLoyaltyFactorsWith(c, tile, short, garrison, neigh)
}

// cityLoyaltyTargetWith — расчёт цели верности по заранее собранным данным
// (чтобы ежедневный тик не перебирал всех соседей и полки для каждого города).
func (e *Engine) cityLoyaltyTargetWith(c *Country, tile *Tile, short []string, hasGarrison bool, rebelNeighbors int) float64 {
	if c == nil || tile == nil {
		return CityLoyaltyBase
	}
	t := CityLoyaltyBase
	for _, f := range e.cityLoyaltyFactorsWith(c, tile, short, hasGarrison, rebelNeighbors) {
		t += f.Delta
	}
	return clampFloat(t, 0, 100)
}

// cityLoyaltyFactorsWith — вклад каждой причины в цель верности города.
func (e *Engine) cityLoyaltyFactorsWith(c *Country, tile *Tile, short []string, hasGarrison bool, rebelNeighbors int) []LoyaltyFactor {
	if c == nil || tile == nil {
		return nil
	}
	var out []LoyaltyFactor
	add := func(label string, delta float64) {
		if math.Abs(delta) >= 0.05 {
			out = append(out, LoyaltyFactor{Label: label, Delta: delta})
		}
	}
	add("благоустройство", (clampFloat(float64(tile.CityProsperity), 0, 100)-50)*0.2)
	if len(c.Estates) > 0 {
		add("настроение сословий", (e.PublicMood(c)-50)*0.2)
	}
	add("городские здания", 3*float64(len(tile.CityBuildings)))
	if tile.CitySpecialty != "" {
		add("устав города", 3)
	}
	// Обязательные товары: еда (рыба или пшеница) и с Бронзы одежда.
	foodMissing, clothesMissing := false, false
	for _, s := range short {
		if strings.HasPrefix(s, "еда") {
			foodMissing = true
		} else if s == "одежда" {
			clothesMissing = true
		}
	}
	if !foodMissing && !clothesMissing {
		add("сытость и одежда", 5)
	} else {
		if foodMissing {
			pen := 6.0
			if lawActive(c, "law_grain_reserve") {
				pen -= 3
			}
			if hasCityBuilding(tile, "granary") {
				pen -= 3
			}
			if pen > 0 {
				add("нехватка еды", -pen)
			}
		}
		if clothesMissing {
			add("нехватка одежды", -6)
		}
	}
	switch NormalizeTaxRate(c.TaxRate) {
	case TaxLow:
		add("льготные налоги", 6)
	case TaxHigh:
		add("высокие налоги", -6)
	case TaxDraconian:
		add("драконовские налоги", -14)
	}
	if c.PowerReady {
		// Коррупция выше 20% злит горожан, чистая власть — слегка радует.
		add("коррупция", -clampFloat((c.Corruption-20)*0.10, -2, 8))
		add("смута", -clampFloat(c.Turmoil, 0, 100)*0.10)
	}
	if w := powerWarCount(e, c); w > 0 {
		if w > 2 {
			w = 2
		}
		add("война", -4*float64(w))
	}
	// Гарнизон рядом с городом успокаивает улицы.
	if hasGarrison {
		add("гарнизон рядом", 8)
	}
	if c.DynastyReady && c.Ruler != nil {
		add("легитимность", (float64(c.LegitimacyValue())-50)*0.2)
	}
	if lawActive(c, "law_city_selfrule") {
		add("городское самоуправление", 7)
	}
	if lawActive(c, "law_curfew") {
		add("комендантский час", -4)
	}
	if lawActive(c, "law_petition_right") {
		add("право петиций", 4)
	}
	if hasCityBuilding(tile, "city_watch") {
		add("городская стража", 8)
	}
	if hasCityBuilding(tile, "granary") {
		add("хлебный амбар", 6)
	}
	// Мятежные соседи заражают улицы.
	if rebelNeighbors > 2 {
		rebelNeighbors = 2
	}
	add("мятежные соседи", -4*float64(rebelNeighbors))
	if c.OverthrowDays > 0 {
		add("Смутное время", -OverthrowLoyaltyPen)
	}
	return out
}

// cityRebelBaseStrength — базовая сила мятежников в городе (до множителей).
func cityRebelBaseStrength(tile *Tile) float64 {
	if tile == nil {
		return 0
	}
	return float64(tile.Population)*0.05 + 150*float64(tile.City)
}

// cityRebelStrengthMult — городские здания и законы, ослабляющие мятеж.
func cityRebelStrengthMult(c *Country, tile *Tile) float64 {
	mult := 1.0
	if tile != nil && hasCityBuilding(tile, "city_watch") {
		mult *= 0.8
	}
	if c != nil && lawActive(c, "law_curfew") {
		mult *= 0.85
	}
	return mult
}

// cityRebelPower — сила обороны мятежников (с учётом уровня города).
func (e *Engine) cityRebelPower(c *Country, tile *Tile) float64 {
	if tile == nil || tile.CityRebelStrength <= 0 {
		return 0
	}
	power := tile.CityRebelStrength * (1 + 0.08*float64(tile.City)) * 1.1
	return power
}

// CityRebellionProductionMult — множитель производства на гексе города.
func CityRebellionProductionMult(tile *Tile) float64 {
	if tile == nil || tile.CityRebelStage <= 0 {
		return 1
	}
	if tile.CityRebelStage >= 2 {
		return CityUprisingProdMult
	}
	return CityRiotProdMult
}

// CityRebelTradePenalty — сколько торговли страны отнимают мятежи (O(1) по
// счётчикам активных бунтов и восстаний, которые ведёт processCityPower).
func (e *Engine) CityRebelTradePenalty(c *Country) float64 {
	if c == nil {
		return 0
	}
	return CityRiotTradePen*float64(c.CityRiotsActive) + CityUprisingTradePen*float64(c.CityUprisingsActive)
}

// CityRebelTurmoilAdd — добавка к цели смуты от мятежных городов.
func (e *Engine) CityRebelTurmoilAdd(c *Country) float64 {
	if c == nil {
		return 0
	}
	return CityRiotTurmoil*float64(c.CityRiotsActive) + CityUprisingTurmoil*float64(c.CityUprisingsActive)
}

// CityRebellionNews — запись в летопись и «Жёлтую газету» о мятеже.
func (e *Engine) cityRebelNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addCountryChronicle(c, text)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%3 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func (e *Engine) cityDisplayName(c *Country, tile *Tile) string {
	if name := CityNameFor(c, tile); name != "" {
		return name
	}
	return fmt.Sprintf("город (%d; %d)", tile.Q, tile.R)
}

// processCityPower — ежедневный тик верности городов и мятежей (0.37, live).
func (e *Engine) processCityPower(c *Country) {
	if c == nil || !e.Soften || e.World == nil {
		return
	}
	owned := append([]*Tile(nil), e.World.TilesByOwner(c.ID)...)
	// Заранее считаем всё тяжёлое один раз на страну: городское население,
	// гарнизоны рядом с гексами, мятежные города и активные счётчики.
	urban := 0
	var rebels []*Tile
	for _, tile := range owned {
		if tile == nil || tile.Owner != c.ID || tile.Terrain == TerrainSea || tile.City <= 0 {
			continue
		}
		urban += tile.Population
		if tile.CityRebelStage > 0 {
			rebels = append(rebels, tile)
		}
	}
	short := e.cityNeedsShortfallForUrban(c, urban)
	garrisonNear := map[[2]int]bool{}
	for _, a := range e.Armies {
		if a == nil || a.Owner != c.ID || a.Strength <= 0 {
			continue
		}
		garrisonNear[[2]int{a.Q, a.R}] = true
		for _, d := range axialDirections {
			garrisonNear[[2]int{a.Q + d[0], a.R + d[1]}] = true
		}
	}
	for _, tile := range owned {
		if tile == nil || tile.Owner != c.ID || tile.Terrain == TerrainSea || tile.City <= 0 {
			continue
		}
		rebelNeigh := 0
		for _, other := range rebels {
			if other != tile && axialDistance(other.Q, other.R, tile.Q, tile.R) <= 2 {
				rebelNeigh++
			}
		}
		target := e.cityLoyaltyTargetWith(c, tile, short, garrisonNear[[2]int{tile.Q, tile.R}], rebelNeigh)
		if !tile.CityLoyaltyInit {
			tile.CityLoyaltyInit = true
			tile.CityLoyalty = target
		}
		tile.CityLoyalty = clampFloat(tile.CityLoyalty+(target-tile.CityLoyalty)*CityLoyaltyMoveRate, 0, 100)

		switch tile.CityRebelStage {
		case 0:
			if tile.CityLoyalty < CityRiotThreshold {
				tile.CityRiotPressure++
				if tile.CityRiotPressure >= CityRiotDaysToStart {
					e.startCityRiot(c, tile)
				}
			} else if tile.CityRiotPressure > 0 {
				tile.CityRiotPressure--
			}
		case 1:
			tile.CityRebelDays++
			if tile.CityLoyalty >= CityRiotRecoverTo {
				e.endCityRiot(c, tile, "recovered")
			} else if tile.CityRebelDays >= CityRiotToUprisingDays || tile.CityLoyalty <= 0 {
				e.startCityUprising(c, tile)
			}
		case 2:
			e.processCityUprisingDay(c, tile)
		}
	}
	// Пересчитываем активные счётчики после возможных бунтов/подавлений.
	c.CityRiotsActive, c.CityUprisingsActive = 0, 0
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.City <= 0 {
			continue
		}
		switch tile.CityRebelStage {
		case 1:
			c.CityRiotsActive++
		case 2:
			c.CityUprisingsActive++
		}
	}
	if c.ID != e.PlayerCountry && e.Time%3 == int(stableHash(c.ID, "city-ai")%3) {
		e.aiCityPower(c)
	}
}

// startCityRiot начинает бунт в городе (верность ниже порога три дня подряд).
func (e *Engine) startCityRiot(c *Country, tile *Tile) {
	if c == nil || tile == nil {
		return
	}
	tile.CityRebelStage = 1
	tile.CityRebelDays = 0
	tile.CityRiotPressure = 0
	tile.CityRebelStrength = 0
	c.CityRiotsStarted++
	c.CityRiotsActive++
	if c.PowerReady {
		c.Turmoil = clampFloat(c.Turmoil+CityRiotTurmoil, 0, 100)
	}
	name := e.cityDisplayName(c, tile)
	text := fmt.Sprintf("БУНТ в городе %s (%d; %d): налоги не платятся, мастерские стоят, торговля проседает. Верность города %.0f — нужны хлеб, уступки или порядок", name, tile.Q, tile.R, tile.CityLoyalty)
	e.cityRebelNews(c, text)
	if c.ID == e.PlayerCountry {
		e.addCountryChronicle(c, "Горожане "+name+" вышли на площадь с вилами и очень серьёзными требованиями")
	}
}

// endCityRiot заканчивает бунт (без восстания).
func (e *Engine) endCityRiot(c *Country, tile *Tile, how string) {
	if tile == nil {
		return
	}
	tile.CityRebelStage = 0
	tile.CityRebelDays = 0
	tile.CityRebelStrength = 0
	tile.CityRebelDays = 0
	if c != nil {
		c.CityRiotsEnded++
		if c.CityRiotsActive > 0 {
			c.CityRiotsActive--
		}
		if how == "recovered" || how == "dole" || how == "concession" {
			c.CityRiotsPeaceful++
		}
	}
	name := e.cityDisplayName(c, tile)
	var text string
	switch how {
	case "recovered":
		text = fmt.Sprintf("Бунт в городе %s утих: горожане вернулись к работе, верность %.0f", name, tile.CityLoyalty)
	case "dole":
		text = fmt.Sprintf("Хлебные раздачи в городе %s: бунт прекращён, горожане довольны, верность %.0f", name, tile.CityLoyalty)
	case "concession":
		text = fmt.Sprintf("Город %s получил уступки: бунт прекращён, горожане довольны, верность %.0f", name, tile.CityLoyalty)
	case "trial":
		text = fmt.Sprintf("Суд над зачинщиками в городе %s: бунт задавлен, горожане притихли, верность %.0f", name, tile.CityLoyalty)
	case "siege":
		text = fmt.Sprintf("Мятеж в городе %s подавлен силой: порядок восстановлен, горожане обижены", name)
	default:
		text = fmt.Sprintf("Волнения в городе %s прекращены", name)
	}
	e.cityRebelNews(c, text)
}

// startCityUprising переводит бунт в вооружённое восстание.
func (e *Engine) startCityUprising(c *Country, tile *Tile) {
	if c == nil || tile == nil {
		return
	}
	tile.CityRebelStage = 2
	tile.CityRebelDays = 0
	tile.CityRebelStrength = cityRebelBaseStrength(tile) * cityRebelStrengthMult(c, tile)
	c.CityUprisingsStarted++
	if c.CityRiotsActive > 0 {
		c.CityRiotsActive--
	}
	c.CityUprisingsActive++
	if c.PowerReady {
		c.Turmoil = clampFloat(c.Turmoil+10, 0, 100)
	}
	name := e.cityDisplayName(c, tile)
	text := fmt.Sprintf("ВОССТАНИЕ в городе %s (%d; %d)! Мятежники (%.0f чел.) подняли старый флаг и не пускают сборщиков налогов", name, tile.Q, tile.R, tile.CityRebelStrength)
	e.cityRebelNews(c, text)
}

// processCityUprisingDay — один день восстания: бой с полками рядом и отсчёт
// до отделения города.
func (e *Engine) processCityUprisingDay(c *Country, tile *Tile) {
	if c == nil || tile == nil {
		return
	}
	tile.CityRebelDays++
	var near []*Army
	for _, a := range e.Armies {
		if a != nil && a.Owner == c.ID && a.Strength > 0 && axialDistance(a.Q, a.R, tile.Q, tile.R) <= 1 {
			near = append(near, a)
		}
	}
	if len(near) > 0 && tile.CityRebelStrength > 0 {
		govtPower := 0.0
		for _, a := range near {
			govtPower += e.battleArmyPower(a, false, tile)
		}
		rebelPower := e.cityRebelPower(c, tile)
		ratio := govtPower / math.Max(rebelPower, 1)
		dmg := clampFloat(ratio*0.35, 0.05, 0.6)
		tile.CityRebelStrength -= tile.CityRebelStrength * dmg
		for _, a := range near {
			loss := clampFloat(0.06/ratio, 0.02, 0.15)
			a.Strength *= 1 - loss
			a.Morale = clampMorale(a.Morale - 2)
		}
		base := cityRebelBaseStrength(tile) * cityRebelStrengthMult(c, tile)
		if tile.CityRebelStrength <= 20 || tile.CityRebelStrength <= base*0.2 {
			e.suppressCityUprising(c, tile, false)
			return
		}
	}
	limit := CityUprisingSecedeDays
	if hasCityBuilding(tile, "city_watch") {
		limit += 5
	}
	if lawActive(c, "law_curfew") {
		limit += 5
	}
	if tile.CityRebelDays >= limit {
		e.secedeCity(c, tile, limit)
	}
}

// suppressCityUprising подавляет восстание силой: город возвращается к мирной
// жизни, но платит благоустройством, людьми и обидой.
func (e *Engine) suppressCityUprising(c *Country, tile *Tile, bySiege bool) {
	if c == nil || tile == nil {
		return
	}
	if bySiege {
		for _, a := range e.Armies {
			if a != nil && a.Owner == c.ID && a.Strength > 0 && axialDistance(a.Q, a.R, tile.Q, tile.R) <= 1 {
				a.Strength *= 0.95
			}
		}
	}
	tile.CityRebelStage = 0
	tile.CityRebelDays = 0
	tile.CityRebelStrength = 0
	tile.CityRiotPressure = 0
	tile.CityLoyalty = 45
	tile.CityProsperity -= 30
	if tile.CityProsperity < CityProsperityMin {
		tile.CityProsperity = CityProsperityMin
	}
	loss := int(float64(tile.Population) * 0.03)
	if loss < 1 && tile.Population > 1 {
		loss = 1
	}
	tile.Population -= loss
	c.Population -= loss
	if c.Population < 0 {
		c.Population = 0
	}
	if c.PowerReady {
		c.Turmoil = clampFloat(c.Turmoil-10, 0, 100)
	}
	c.CityUprisingsSuppressed++
	if c.CityUprisingsActive > 0 {
		c.CityUprisingsActive--
	}
	c.LaughPoints += CityUprisingLaugh
	e.applyLoyaltyShift(c, map[string]float64{"workers": -2, "burghers": -2, "peasants": -1, "nobility": 2}, 1)
	name := e.cityDisplayName(c, tile)
	how := "Полки подавили восстание"
	if bySiege {
		how = "Осада и штурм подавили восстание"
	}
	text := fmt.Sprintf("%s в городе %s (%d; %d): благоустройство −30, жителей −%d, рабочие и горожане ворчат, знать довольна. +%.0f смеха", how, name, tile.Q, tile.R, loss, CityUprisingLaugh)
	e.cityRebelNews(c, text)
}

// secedeCity отделяет восставший город: прежнему владельцу (если он ещё
// существует) или в новый «Вольный город». Потеря столицы свергает власть.
func (e *Engine) secedeCity(c *Country, tile *Tile, limit int) {
	if c == nil || tile == nil || e.World == nil {
		return
	}
	if len(e.World.TilesByOwner(c.ID)) <= 1 {
		// Последний гекс страны не отдаём: мятежники держат оборону.
		tile.CityRebelDays = limit - 1
		return
	}
	wasCapital := c.HasCapital && c.CapitalQ == tile.Q && c.CapitalR == tile.R
	name := e.cityDisplayName(c, tile)
	pop := tile.Population

	tile.CityRebelStage = 0
	tile.CityRebelDays = 0
	tile.CityRebelStrength = 0
	tile.CityRiotPressure = 0
	if c.CityUprisingsActive > 0 {
		c.CityUprisingsActive--
	}
	tile.CityLoyaltyInit = false
	tile.CityLoyalty = 0
	tile.CityProsperity -= 20
	if tile.CityProsperity < CityProsperityMin {
		tile.CityProsperity = CityProsperityMin
	}
	e.clearOccupation(tile)

	former := e.Countries[tile.FormerOwner]
	hasFormer := tile.FormerOwner != "" && former != nil && tile.FormerOwner != c.ID
	if hasFormer {
		tile.Owner = former.ID
		tile.FormerOwner = ""
		tile.Unrest = 0
		tile.UnrestStage = 0
		former.Population += pop
		former.LaughPoints += 5
		c.Population -= pop
		if c.Population < 0 {
			c.Population = 0
		}
		c.CitiesSeceded++
		if c.PowerReady {
			c.Turmoil = clampFloat(c.Turmoil+8, 0, 100)
		}
		e.cityRebelNews(c, fmt.Sprintf("Город %s (%d; %d) восстал и вернулся к стране %s под старым флагом", name, tile.Q, tile.R, former.Name))
	} else {
		free := e.createFreeCity(c, tile)
		tile.Owner = free.ID
		tile.FormerOwner = ""
		tile.Unrest = 0
		tile.UnrestStage = 0
		c.Population -= pop
		if c.Population < 0 {
			c.Population = 0
		}
		c.CitiesSeceded++
		if c.PowerReady {
			c.Turmoil = clampFloat(c.Turmoil+8, 0, 100)
		}
		e.cityRebelNews(c, fmt.Sprintf("Город %s (%d; %d) отделился от страны %s и стал Вольным городом — со своей ратушей, своей стражей и очень серьёзным гимном", name, tile.Q, tile.R, c.Name))
	}
	// Убираем заказы страны на потерянном гексе.
	kept := c.Construction[:0]
	for _, order := range c.Construction {
		if order.TileQ == tile.Q && order.TileR == tile.R {
			continue
		}
		kept = append(kept, order)
	}
	c.Construction = kept
	e.World.InvalidateIndex()
	e.relocateCapital(c)
	if wasCapital {
		e.triggerRevolution(c)
		e.cityRebelNews(c, fmt.Sprintf("Восстание в столице %s свергло власть страны %s! Началось Смутное время", name, c.Name))
	}
}

// createFreeCity создаёт новую страну-«Вольный город» на гексе восставшего
// города (сам гекс переводит вызывающий код).
func (e *Engine) createFreeCity(owner *Country, tile *Tile) *Country {
	base := fmt.Sprintf("free_%s_%d_%d", owner.ID, tile.Q, tile.R)
	id := base
	for n := 2; e.Countries[id] != nil; n++ {
		id = fmt.Sprintf("%s_%d", base, n)
	}
	cityName := CityNameFor(owner, tile)
	if cityName == "" {
		cityName = "Вольный"
	}
	idx := 100 + int(stableHash(id, "free-color")%500)
	nc := &Country{
		ID:         id,
		Name:       "Вольный город " + cityName,
		Color:      countryColor(idx),
		Archetype:  "горожане",
		Government: "republic",
		Era:        owner.Era,
		Treasury:   120,
		Population: tile.Population,
		Resources:  map[string]*Resource{},
		Estates:    initialEstateStates(),
		CapitalQ:   tile.Q,
		CapitalR:   tile.R,
		HasCapital: true,
		TaxRate:    string(TaxNormal),
		Relations:  map[string]int{owner.ID: -40},
		Truces:     map[string]int{owner.ID: 120},
	}
	normalizeShares(nc)
	for _, key := range []string{"wheat", "wood", "iron"} {
		qty := map[string]float64{"wheat": 80, "wood": 20, "iron": 10}[key]
		addResource(nc, key, qty)
	}
	nc.Ruler = newDeterministicRuler(nc, "Городской голова", "", "", "free-"+id)
	e.Countries[id] = nc
	e.EnsurePower(nc)
	if e.Divine != nil {
		// 0.38: в режиме бога новый Вольный город получает обычное стартовое
		// благочестие, а не 0 («Забывшие богов») до перезагрузки сейва.
		if e.Divine.Piety == nil {
			e.Divine.Piety = map[string]float64{}
		}
		e.Divine.Piety[id] = 8 + float64(stableHash(id, "divine-piety")%9)
	}
	if owner.Relations == nil {
		owner.Relations = map[string]int{}
	}
	owner.Relations[id] = -40
	if owner.Truces == nil {
		owner.Truces = map[string]int{}
	}
	owner.Truces[id] = 120
	return nc
}

// ---------- Действия правителя: города ----------

// CityActionTitle — название городского действия.
func CityActionTitle(kind string) string {
	switch kind {
	case "dole":
		return "Хлебные раздачи"
	case "concession":
		return "Уступки городу"
	case "trial":
		return "Суд над зачинщиками"
	case "siege":
		return "Осадить мятежный город"
	}
	return kind
}

func cityActionCooldown(c *Country, kind string) int {
	if c == nil || c.PowerCooldowns == nil {
		return 0
	}
	return c.PowerCooldowns[kind]
}

func (e *Engine) cityActionContext(countryID string, q, r int) (*Country, *Tile, error) {
	c := e.Countries[countryID]
	if c == nil {
		return nil, nil, errors.New("страна не найдена")
	}
	if e.World == nil {
		return nil, nil, errors.New("мир не создан")
	}
	tile := e.World.TileAt(q, r)
	if tile == nil || tile.Owner != c.ID {
		return nil, nil, errors.New("это не ваш город")
	}
	if tile.City <= 0 {
		return nil, nil, errors.New("на гексе нет города")
	}
	return c, tile, nil
}

// CanCityDole проверяет «Хлебные раздачи».
func (e *Engine) CanCityDole(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if tile.CityRebelStage == 0 && tile.CityLoyalty >= 65 {
		return errors.New("горожане и так сыты и довольны")
	}
	if cd := cityActionCooldown(c, "dole"); cd > 0 {
		return fmt.Errorf("хлебные раздачи будут доступны через %d дн.", cd)
	}
	if c.Treasury+1e-9 < CityDoleCostTreasury || resourceQuantity(c, "wheat")+1e-9 < CityDoleCostWheat {
		return fmt.Errorf("на раздачи нужно %.0f казны и %.0f пшеницы", CityDoleCostTreasury, CityDoleCostWheat)
	}
	return nil
}

// CityDole проводит хлебные раздачи: +15 верности, бунт может угаснуть.
func (e *Engine) CityDole(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if err := e.CanCityDole(countryID, q, r); err != nil {
		return err
	}
	c.Treasury -= CityDoleCostTreasury
	spendResource(c, "wheat", CityDoleCostWheat)
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["dole"] = CityDoleCooldown
	tile.CityLoyalty = clampFloat(tile.CityLoyalty+CityDoleLoyalty, 0, 100)
	tile.CityRiotPressure = 0
	c.CityDoles++
	if tile.CityRebelStage == 1 && tile.CityLoyalty >= CityRiotRecoverTo {
		e.endCityRiot(c, tile, "dole")
	} else {
		name := e.cityDisplayName(c, tile)
		e.cityRebelNews(c, fmt.Sprintf("Хлебные раздачи в городе %s: верность +%.0f (теперь %.0f), горожане едят и ворчат тише", name, CityDoleLoyalty, tile.CityLoyalty))
	}
	return nil
}

// CanCityConcession проверяет «Уступки городу».
func (e *Engine) CanCityConcession(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if tile.CityRebelStage == 0 && tile.CityLoyalty >= 60 {
		return errors.New("городу пока не нужны уступки")
	}
	if cd := cityActionCooldown(c, "concession"); cd > 0 {
		return fmt.Errorf("уступки будут доступны через %d дн.", cd)
	}
	if c.Treasury+1e-9 < CityConcessionCost {
		return fmt.Errorf("на уступки городу нужно %.0f казны", CityConcessionCost)
	}
	return nil
}

// CityConcession даёт городу уступки: +12 верности, бунт может угаснуть.
func (e *Engine) CityConcession(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if err := e.CanCityConcession(countryID, q, r); err != nil {
		return err
	}
	c.Treasury -= CityConcessionCost
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["concession"] = CityConcessionCooldown
	tile.CityLoyalty = clampFloat(tile.CityLoyalty+CityConcessionLoyalty, 0, 100)
	tile.CityRiotPressure = 0
	e.applyLoyaltyShift(c, map[string]float64{"burghers": 2, "workers": 1, "nobility": -1}, 1)
	if tile.CityRebelStage == 1 && tile.CityLoyalty >= CityRiotRecoverTo {
		e.endCityRiot(c, tile, "concession")
	} else {
		name := e.cityDisplayName(c, tile)
		e.cityRebelNews(c, fmt.Sprintf("Город %s получил уступки: верность +%.0f (теперь %.0f), горожане довольны, знать ворчит", name, CityConcessionLoyalty, tile.CityLoyalty))
	}
	return nil
}

// CanCityTrial проверяет «Суд над зачинщиками».
func (e *Engine) CanCityTrial(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if tile.CityRebelStage == 0 && tile.CityLoyalty >= CityRiotThreshold {
		return errors.New("в городе нет волнений для суда")
	}
	if cd := cityActionCooldown(c, "trial"); cd > 0 {
		return fmt.Errorf("суд будет доступен через %d дн.", cd)
	}
	if c.Treasury+1e-9 < CityTrialCost {
		return fmt.Errorf("на суд над зачинщиками нужно %.0f казны", CityTrialCost)
	}
	return nil
}

// CityTrial судит зачинщиков: бунт гаснет, но верность падает, знать довольна.
func (e *Engine) CityTrial(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if err := e.CanCityTrial(countryID, q, r); err != nil {
		return err
	}
	c.Treasury -= CityTrialCost
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["trial"] = CityTrialCooldown
	tile.CityLoyalty = clampFloat(tile.CityLoyalty-10, CityRiotThreshold, 100)
	tile.CityRiotPressure = 0
	e.applyLoyaltyShift(c, map[string]float64{"nobility": 2, "workers": -2, "burghers": -1}, 1)
	if c.PowerReady {
		c.Turmoil = clampFloat(c.Turmoil+3, 0, 100)
	}
	c.LaughPoints += 4
	switch tile.CityRebelStage {
	case 1:
		e.endCityRiot(c, tile, "trial")
	case 2:
		// Суд над зачинщиками надламывает восстание, но не заменяет осаду.
		tile.CityRebelStrength *= 0.6
		name := e.cityDisplayName(c, tile)
		e.cityRebelNews(c, fmt.Sprintf("Суд над зачинщиками в городе %s: мятежники теряют сторонников (сила ×0.6), знать довольна, рабочие ворчат. +4 смеха", name))
	default:
		name := e.cityDisplayName(c, tile)
		e.cityRebelNews(c, fmt.Sprintf("Профилактический суд над зачинщиками в городе %s: знать довольна, рабочие ворчат. +4 смеха", name))
	}
	return nil
}

// CanCitySiege проверяет «Осадить мятежный город».
func (e *Engine) CanCitySiege(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if tile.CityRebelStage == 0 {
		return errors.New("в городе нет ни бунта, ни восстания")
	}
	if cd := cityActionCooldown(c, "siege"); cd > 0 {
		return fmt.Errorf("осада будет доступна через %d дн.", cd)
	}
	hasArmy := false
	for _, a := range e.Armies {
		if a != nil && a.Owner == c.ID && a.Strength > 0 && axialDistance(a.Q, a.R, tile.Q, tile.R) <= 1 {
			hasArmy = true
			break
		}
	}
	if !hasArmy {
		return errors.New("рядом с городом нет вашего полка — осаждать некому")
	}
	return nil
}

// CitySiege — осада мятежного города: при перевесе подавляет бунт или
// восстание, при неудаче полки рядом несут потери.
func (e *Engine) CitySiege(countryID string, q, r int) error {
	c, tile, err := e.cityActionContext(countryID, q, r)
	if err != nil {
		return err
	}
	if err := e.CanCitySiege(countryID, q, r); err != nil {
		return err
	}
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["siege"] = CitySiegeCooldown
	name := e.cityDisplayName(c, tile)
	var near []*Army
	govtPower := 0.0
	for _, a := range e.Armies {
		if a != nil && a.Owner == c.ID && a.Strength > 0 && axialDistance(a.Q, a.R, tile.Q, tile.R) <= 1 {
			near = append(near, a)
			govtPower += e.battleArmyPower(a, false, tile)
		}
	}
	if tile.CityRebelStage == 1 {
		for _, a := range near {
			a.Strength *= 0.97
		}
		tile.CityProsperity -= 10
		if tile.CityProsperity < CityProsperityMin {
			tile.CityProsperity = CityProsperityMin
		}
		tile.CityLoyalty = clampFloat(tile.CityLoyalty-5, 0, 100)
		e.applyLoyaltyShift(c, map[string]float64{"workers": -2, "burghers": -1, "nobility": 2}, 1)
		e.endCityRiot(c, tile, "siege")
		return nil
	}
	rebelPower := e.cityRebelPower(c, tile)
	if govtPower >= rebelPower*0.8 {
		e.suppressCityUprising(c, tile, true)
		return nil
	}
	for _, a := range near {
		a.Strength *= 0.92
		a.Morale = clampMorale(a.Morale - 5)
	}
	c.LaughPoints += 2
	e.cityRebelNews(c, fmt.Sprintf("Осада города %s провалилась: мятежники отбились (%.0f против %.0f), полки потеряли 8%% сил. +2 смеха за упорство", name, govtPower, rebelPower))
	return nil
}

// aiCityPower — ИИ тушит городские мятежи доступными средствами.
func (e *Engine) aiCityPower(c *Country) {
	if c == nil || e.World == nil || c.ID == e.PlayerCountry {
		return
	}
	for _, tile := range append([]*Tile(nil), e.World.TilesByOwner(c.ID)...) {
		if tile == nil || tile.Owner != c.ID || tile.City <= 0 {
			continue
		}
		if tile.CityRebelStage > 0 {
			if e.CanCityDole(c.ID, tile.Q, tile.R) == nil && c.Treasury > 40 {
				_ = e.CityDole(c.ID, tile.Q, tile.R)
				continue
			}
			if tile.CityRebelStage == 2 && e.CanCitySiege(c.ID, tile.Q, tile.R) == nil {
				_ = e.CitySiege(c.ID, tile.Q, tile.R)
				continue
			}
			if e.CanCityTrial(c.ID, tile.Q, tile.R) == nil && c.Treasury > 60 {
				_ = e.CityTrial(c.ID, tile.Q, tile.R)
				continue
			}
			if e.CanCityConcession(c.ID, tile.Q, tile.R) == nil && c.Treasury > 80 {
				_ = e.CityConcession(c.ID, tile.Q, tile.R)
				continue
			}
		} else if tile.CityLoyalty < 35 {
			if e.CanCityDole(c.ID, tile.Q, tile.R) == nil && c.Treasury > 60 && resourceQuantity(c, "wheat") > 60 {
				_ = e.CityDole(c.ID, tile.Q, tile.R)
			} else if e.CanCityConcession(c.ID, tile.Q, tile.R) == nil && c.Treasury > 120 {
				_ = e.CityConcession(c.ID, tile.Q, tile.R)
			}
		}
	}
}
