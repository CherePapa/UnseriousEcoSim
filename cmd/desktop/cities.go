package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- Города и горожане (0.9) ----------

type CitySpecialtyView struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Effect      string `json:"effect"`
	Available   bool   `json:"available"`
	Reason      string `json:"reason,omitempty"`
}

type CityBuiltView struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	EstateTitle string `json:"estateTitle,omitempty"`
	Effect      string `json:"effect,omitempty"`
}

type CityBuildOptionView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	EstateTitle  string  `json:"estateTitle"`
	Description  string  `json:"description"`
	Effect       string  `json:"effect"`
	CostTreasury float64 `json:"costTreasury"`
	CostGoods    string  `json:"costGoods,omitempty"`
	Days         int     `json:"days"`
	Laugh        float64 `json:"laugh"`
	CanBuild     bool    `json:"canBuild"`
	Reason       string  `json:"reason,omitempty"`
	Built        bool    `json:"built"`
}

func formatCityGoods(costs map[string]float64) string {
	if len(costs) == 0 {
		return ""
	}
	keys := make([]string, 0, len(costs))
	for k := range costs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %.0f", simulation.GoodTitle(k), costs[k]))
	}
	return strings.Join(parts, ", ")
}

func tileHasCityBuilding(tile *simulation.Tile, id string) bool {
	if tile == nil {
		return false
	}
	for _, built := range tile.CityBuildings {
		if built == id {
			return true
		}
	}
	return false
}

func (a *App) fillCityLocked(pv *ProvinceView, player *simulation.Country, tile *simulation.Tile) {
	if pv == nil || tile == nil || tile.City <= 0 {
		return
	}
	e := a.game.Engine
	owner := e.Countries[tile.Owner]
	pv.CityName = simulation.CityNameFor(owner, tile)
	pv.CityProsperity = tile.CityProsperity
	if pv.CityProsperity <= 0 {
		pv.CityProsperity = simulation.CityProsperityDefault
	}
	pv.CitySpecialty = tile.CitySpecialty
	pv.CitySpecialtyTitle = simulation.CitySpecialtyTitle(tile.CitySpecialty)
	// 0.37: верность города и причины (почему растёт или падает).
	if owner != nil && e.Soften && tile.CityLoyaltyInit {
		pv.CityLoyalty = math.Round(tile.CityLoyalty*10) / 10
		pv.CityLoyaltyTitle = simulation.CityLoyaltyTitle(tile.CityLoyalty, tile.CityRebelStage)
		pv.CityRebelStage = tile.CityRebelStage
		pv.CityLoyaltyReasons = cityLoyaltyReasons(e.CityLoyaltyFactors(owner, tile))
	}
	if tile.CityBuilding != "" {
		pv.CityBuildingActive = simulation.CityBuildingTitle(tile.CityBuilding)
		pv.CityBuildingDays = tile.CityBuildingDays
	}
	for _, id := range tile.CityBuildings {
		if def, ok := simulation.LookupCityBuilding(id); ok {
			pv.CityBuildings = append(pv.CityBuildings, CityBuiltView{
				ID: def.ID, Title: def.Title, EstateTitle: def.EstateTitle, Effect: def.Effect,
			})
		} else {
			pv.CityBuildings = append(pv.CityBuildings, CityBuiltView{ID: id, Title: id})
		}
	}
	if !pv.IsOwn || player == nil {
		return
	}
	for _, def := range simulation.CitySpecialtyCatalog() {
		opt := CitySpecialtyView{ID: def.ID, Title: def.Title, Description: def.Description, Effect: def.Effect}
		if tile.CitySpecialty != "" {
			opt.Reason = "устав уже выбран: " + simulation.CitySpecialtyTitle(tile.CitySpecialty)
		} else if err := e.CanChooseCitySpecialty(player.ID, tile.Q, tile.R, def.ID); err != nil {
			opt.Reason = err.Error()
		} else {
			opt.Available = true
		}
		pv.CitySpecialtyOptions = append(pv.CitySpecialtyOptions, opt)
	}
	for _, def := range simulation.CityBuildingCatalog() {
		opt := CityBuildOptionView{
			ID: def.ID, Title: def.Title, EstateTitle: def.EstateTitle,
			Description: def.Description, Effect: def.Effect,
			CostTreasury: def.CostTreasury, CostGoods: formatCityGoods(def.CostGoods),
			Days: def.Days, Laugh: def.Laugh,
		}
		opt.Built = tileHasCityBuilding(tile, def.ID)
		if opt.Built {
			opt.Reason = "здание уже построено в этом городе"
		} else if err := e.CanStartCityBuilding(player.ID, tile.Q, tile.R, def.ID); err != nil {
			opt.Reason = err.Error()
		} else {
			opt.CanBuild = true
		}
		pv.CityBuildOptions = append(pv.CityBuildOptions, opt)
	}
}

// ChooseCitySpecialty — игрок вручную выбирает устав города.
func (a *App) ChooseCitySpecialty(q, r int, specialty string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.ChooseCitySpecialty(a.playerID, q, r, specialty)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Город получил устав «"+simulation.CitySpecialtyTitle(specialty)+"»")
	a.mu.Unlock()
	a.emit()
	return res
}

// StartCityBuilding — игрок закладывает городское здание сословия.
func (a *App) StartCityBuilding(q, r int, buildingID string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.StartCityBuilding(a.playerID, q, r, buildingID)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Заложено городское здание «"+simulation.CityBuildingTitle(buildingID)+"»")
	a.mu.Unlock()
	a.emit()
	return res
}
