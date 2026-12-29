package simulation

import "fmt"

const (
	cityLevel1Pop   = 2000
	cityLevel2Pop   = 5000
	cityLevel3Pop   = 12000
	cityTaxPerLevel = 0.25
	// 0.36 «Тыл и довольство»: каждое здание на гексе города даёт +5% к его налогу.
	cityBuildingTaxBonus = 0.05
)

// maxCityLevel — максимальный уровень города в эпоху.
func maxCityLevel(era Era) int {
	switch {
	case era >= EraAntiquity:
		return 3
	case era >= EraBronze:
		return 2
	default:
		return 1
	}
}

// cityLevelForPopulation вычисляет уровень города по населению гекса.
func cityLevelForPopulation(pop int, era Era) int {
	level := 0
	switch {
	case pop >= cityLevel3Pop:
		level = 3
	case pop >= cityLevel2Pop:
		level = 2
	case pop >= cityLevel1Pop:
		level = 1
	}
	if max := maxCityLevel(era); level > max {
		level = max
	}
	return level
}

// processCities растит города, собирает городские налоги и кормит горожан.
func (e *Engine) processCities(c *Country) {
	if c == nil || e.World == nil {
		return
	}
	e.processCityBuildings(c)
	mods := e.CountryModifiers(c)
	taxMult := e.TaxRateOf(c).Multiplier
	live := e.PlayerCountry != ""
	urbanPop := 0
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile.Terrain == TerrainSea {
			continue
		}
		level := cityLevelForPopulation(tile.Population, c.Era)
		if level > tile.City {
			tile.City = level
			ensureCityIdentity(c, tile)
			c.LaughPoints += 2
			e.addCountryChronicle(c, fmt.Sprintf("В стране %s вырос город %s (%d; %d) — уровень %d", c.Name, CityNameFor(c, tile), tile.Q, tile.R, level))
		}
		if tile.City > 0 {
			ensureCityIdentity(c, tile)
			// 0.37: бунтующий или восставший город не платит налогов.
			if e.Soften && tile.CityRebelStage > 0 {
				urbanPop += tile.Population
				continue
			}
			tax := float64(tile.City) * cityTaxPerLevel * (1 + mods.TradeMult) * taxMult * e.LiveTaxMultiplier(c)
			// Устав торгового посада и дворянское собрание поднимают налог
			// именно этого города; благоустройство влияет только в живой партии,
			// чтобы точные старые тесты экономики оставались прежними.
			if tile.CitySpecialty == CitySpecTrade {
				tax *= 1.25
			}
			if hasCityBuilding(tile, "noble_assembly") {
				tax *= 1.10
			}
			if live {
				tax *= 0.8 + 0.4*float64(tile.CityProsperity)/100
			}
			// 0.36: постройки на гексе города — его доходная база (живая партия).
			if e.Soften {
				tax *= 1 + cityBuildingTaxBonus*float64(len(tile.Buildings))
			}
			c.Treasury += tax
			urbanPop += tile.Population
		}
	}
	if urbanPop <= 0 {
		return
	}
	// Горожане потребляют рыбу, чай, пиво и одежду (за это — смех), а также
	// сырьё: дрова, инструменты, с бронзы — уголь для печей, со Средневековья —
	// железо. Это даёт сырьевому рынку постоянный спрос.
	consumption := map[string]float64{
		"fish":    float64(urbanPop) * 0.00005,
		"tea":     float64(urbanPop) * 0.00002,
		"beer":    float64(urbanPop) * 0.00003,
		"clothes": float64(urbanPop) * 0.000015,
		// 0.32.1: дров нужно меньше, чтобы одна Лесопилка (+3 дерева/день)
		// покрывала быт столицы и оставляла запас на первое строительство.
		"wood":  float64(urbanPop) * 0.0002,
		"tools": float64(urbanPop) * 0.00006,
	}
	if c.Era >= EraBronze {
		coal := float64(urbanPop) * 0.0003
		if c.Era >= EraIndustrial {
			coal *= 1.8
		}
		consumption["coal"] = coal
	}
	if c.Era >= EraMedieval {
		consumption["iron"] = float64(urbanPop) * 0.00006
	}
	// Первые товары — «радости горожан» (дают смех), остальные — сырьё для
	// печей и мастерских. 0.36: в живой партии радостей больше (посуда с
	// Бронзы, вино со Средневековья), а обязательные товары (еда и одежда)
	// стали по-настоящему обязательными.
	keys := []string{"fish", "tea", "beer", "clothes"}
	joyCount := 4
	if e.Soften {
		keys = []string{"fish", "tea", "beer", "clothes", "pottery", "wine"}
		joyCount = 6
		if c.Era >= EraBronze {
			consumption["pottery"] = float64(urbanPop) * 0.00002
		}
		if c.Era >= EraMedieval {
			consumption["wine"] = float64(urbanPop) * 0.00001
		}
	}
	keys = append(keys, "wood", "tools", "coal", "iron")
	happyGoods := 0
	consumed := map[string]bool{}
	for i, key := range keys {
		need := consumption[key]
		if need > 0 && resourceQuantity(c, key) >= need {
			spendResource(c, key, need)
			consumed[key] = true
			if i < joyCount {
				c.LaughPoints += 0.000005 * float64(urbanPop)
				happyGoods++
			}
		}
	}
	// 0.36: обязательные товары горожан — еда (пшеница или рыба) и одежда
	// (с Бронзового века). Дефицит бьёт по росту, благоустройству и обиде.
	if e.Soften {
		foodOK := consumed["fish"] || e.foodGrowthFactor(c) > 0
		clothesOK := consumed["clothes"] || c.Era < EraBronze
		if foodOK && clothesOK {
			c.CityNeedsDeficit = 0
		} else {
			c.CityNeedsDeficit++
			if c.CityNeedsDeficit%10 == 0 {
				for _, tile := range e.World.TilesByOwner(c.ID) {
					if tile != nil && tile.City > 0 && tile.Unrest < UnrestMax {
						tile.Unrest += 2
						if tile.Unrest > UnrestMax {
							tile.Unrest = UnrestMax
						}
					}
				}
			}
			if c.CityNeedsDeficit >= 30 && c.CityNeedsDeficit%30 == 0 {
				what := "хлеба"
				if foodOK {
					what = "одежды"
				}
				text := fmt.Sprintf("В городах страны %s очереди за %s: горожане ворчат, обида растёт, благоустройство тает", c.Name, what)
				e.addCountryChronicle(c, text)
				if c.ID == e.PlayerCountry {
					e.addWorldNews("Жёлтая газета: " + text)
				}
				e.applyLoyaltyShift(c, map[string]float64{"workers": -2, "burghers": -2}, 1)
			}
		}
	}
	// Ярмарочные города дают смех (не больше трёх), а благоустройство
	// городов плавно подтягивается к доступности радостей горожан.
	fairs := 0
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.City <= 0 {
			continue
		}
		if tile.CitySpecialty == CitySpecFair && fairs < 3 {
			fairs++
			c.LaughPoints += 0.2
		}
		if live {
			e.updateCityProsperity(c, tile, happyGoods)
		}
	}
}

// CityLevelTitle — словесное название уровня города.
func CityLevelTitle(level int) string {
	switch {
	case level >= 3:
		return "мегаполис"
	case level == 2:
		return "большой город"
	case level == 1:
		return "город"
	default:
		return "село"
	}
}
