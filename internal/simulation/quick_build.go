package simulation

import (
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// BuildSuggestion — дешёвый совет «что можно поставить в стройку» (0.37) для
// «тела» ботов и подсказок: без построения тяжёлого окна построек.
type BuildSuggestion struct {
	Q, R       int
	BuildingID string
	Name       string
	Upgrade    bool
}

// QuickBuildCandidates перебирает свои гексы (столица, затем города, затем
// остальные) и возвращает до maxPerTile доступных построек на гекс:
//  1. мастерские снабжения (если полки голодают);
//  2. угольную копь под «Доменные лёгкие»;
//  3. постройки, дающие дефицитный товар (склад ниже 55% цели), не больше 3
//     таких зданий каждой базы;
//  4. ещё не построенные базы (меньше 2) в порядке данных;
//  5. остальные базовые постройки и улучшения (когда на гексе нечего ставить
//     или казна с запасом).
//
// firstOnly — вернуть только первый найденный вариант (для ежедневного
// выбора фокуса сетью).
func (e *Engine) QuickBuildCandidates(countryID string, reserve float64, firstOnly bool, maxPerTile int) []BuildSuggestion {
	c := e.Countries[countryID]
	if c == nil || e.World == nil || maxPerTile <= 0 {
		return nil
	}
	sites := 1
	if e.Soften {
		sites = e.ConstructionSites(c)
	}
	used := 0
	for _, order := range c.Construction {
		if !order.Council {
			used++
		}
	}
	if used >= sites || c.Treasury < reserve {
		return nil
	}
	tiles := append([]*Tile(nil), e.World.TilesByOwner(countryID)...)
	sort.SliceStable(tiles, func(i, j int) bool {
		ci := tiles[i].Q == c.CapitalQ && tiles[i].R == c.CapitalR
		cj := tiles[j].Q == c.CapitalQ && tiles[j].R == c.CapitalR
		if ci != cj {
			return ci
		}
		if tiles[i].City != tiles[j].City {
			return tiles[i].City > tiles[j].City
		}
		if tiles[i].Q != tiles[j].Q {
			return tiles[i].Q < tiles[j].Q
		}
		return tiles[i].R < tiles[j].R
	})

	all := Buildings()
	// База для каждого ID (улучшения считаются той же базой) и сколько каких
	// баз уже стоит на гексах страны.
	baseOf := map[string]string{}
	for _, b := range all {
		if b.Level == 1 {
			baseOf[b.ID] = b.ID
		}
	}
	for pass := 0; pass < 3; pass++ {
		for _, b := range all {
			if b.Level > 1 && b.UpgradeTo != "" {
				if base, ok := baseOf[b.ID]; ok {
					if _, done := baseOf[b.UpgradeTo]; !done {
						baseOf[b.UpgradeTo] = base
					}
				}
			}
		}
	}
	have := map[string]int{}
	// Заодно считаем, каких товаров не хватает (склад ниже 55% цели).
	for _, tile := range tiles {
		if tile == nil {
			continue
		}
		for _, id := range tile.Buildings {
			base := baseOf[id]
			if base == "" {
				if b, ok := LookupBuilding(id); ok {
					base = b.ID
				}
			}
			if base != "" {
				have[base]++
			}
		}
	}
	scarce := map[string]bool{}
	for _, g := range Goods() {
		target := e.tradeTarget(c, g.ID)
		if target <= 0 {
			continue
		}
		if resourceQuantity(c, g.ID) < target*0.55 {
			scarce[g.ID] = true
		}
	}
	producesScarce := func(b gamedata.Building) bool {
		for good, amount := range b.Outputs {
			if amount > 0 && scarce[good] {
				return true
			}
		}
		return false
	}

	// Расходы на снабжение важнее любых других построек.
	var supplyOrder []string
	if e.Soften && c.ArmyUnsupplied > 0 {
		for _, line := range e.ArmySupplyLines(c) {
			if line.OK {
				continue
			}
			switch line.Good {
			case "wheat":
				supplyOrder = append(supplyOrder, "farm")
			case "cloth":
				supplyOrder = append(supplyOrder, "weaver")
			case "tools":
				supplyOrder = append(supplyOrder, "toolsmith")
			case "gunpowder":
				supplyOrder = append(supplyOrder, "powder_mill")
			case "steel":
				supplyOrder = append(supplyOrder, "steel_mill")
			}
		}
	}
	needCoal := e.HasTech(countryID, "bronze_working") && !e.HasMutation(countryID, "iron_lungs")

	var out []BuildSuggestion
	for _, tile := range tiles {
		if tile == nil || tile.Terrain == TerrainSea || tile.Tribe != nil {
			continue
		}
		picked := map[string]bool{}
		add := func(b gamedata.Building, upgrade bool) bool {
			if picked[b.ID] || len(picked) >= maxPerTile {
				return false
			}
			if upgrade {
				if e.queueUpgradeBlockReason(c, tile, b) != nil {
					return false
				}
			} else if e.queueBuildingBlockReason(c, tile, b) != nil {
				return false
			}
			picked[b.ID] = true
			out = append(out, BuildSuggestion{Q: tile.Q, R: tile.R, BuildingID: b.ID, Name: b.Name, Upgrade: upgrade})
			return true
		}
		// 1. Мастерские снабжения (если полки голодают).
		for _, want := range supplyOrder {
			if len(picked) >= maxPerTile {
				break
			}
			for _, b := range all {
				if b.Level == 1 && (b.ID == want || strings.HasPrefix(b.ID, want+"_")) {
					add(b, false)
					break
				}
			}
		}
		// 2. Угольная копь под «Доменные лёгкие».
		if needCoal && len(picked) < maxPerTile && have["coal_mine"] < 1 {
			for _, b := range all {
				if b.Level == 1 && strings.HasPrefix(b.ID, "coal_mine") {
					if add(b, false) {
						have["coal_mine"]++
					}
					break
				}
			}
		}
		// 3. Постройки под дефицитный товар (не больше 3 каждой базы).
		for _, b := range all {
			if len(picked) >= maxPerTile {
				break
			}
			if b.Level != 1 || have[b.ID] >= 3 || !producesScarce(b) {
				continue
			}
			if add(b, false) {
				have[b.ID]++
			}
		}
		// 4. Ещё не построенные базы (меньше 2) в порядке данных.
		for _, b := range all {
			if len(picked) >= maxPerTile {
				break
			}
			if b.Level != 1 || have[b.ID] >= 2 {
				continue
			}
			if add(b, false) {
				have[b.ID]++
			}
		}
		// 5. Остальные базовые постройки (не больше 4 каждой базы).
		for _, b := range all {
			if len(picked) >= maxPerTile {
				break
			}
			if b.Level != 1 || have[b.ID] >= 4 {
				continue
			}
			if add(b, false) {
				have[b.ID]++
			}
		}
		// 6. Улучшения — когда базовые уже есть или казна с запасом.
		if (len(picked) == 0 || c.Treasury > reserve+250) && len(picked) < maxPerTile {
			for _, id := range tile.Buildings {
				cur, ok := LookupBuilding(id)
				if !ok || cur.UpgradeTo == "" {
					continue
				}
				next, ok := LookupBuilding(cur.UpgradeTo)
				if !ok {
					continue
				}
				add(next, true)
				break
			}
		}
		if firstOnly && len(out) > 0 {
			break
		}
	}
	return out
}
