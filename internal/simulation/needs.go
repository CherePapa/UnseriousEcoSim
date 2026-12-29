package simulation

import "fmt"

// 0.36 «Тыл и довольство»: население недовольно, когда у него нет «такого
// или иного продукта». У каждого сословия своя товарная корзина (по эпохам):
// каждый товар корзины, который есть на складе в нужном количестве, поднимает
// цель лояльности сословия на estateBasketLoyalty, а отсутствие — опускает на
// столько же. Работает только в живой партии (Soften); в точных тестах движка
// без Soften остаются прежние «хотелки» из estates.json.
const estateBasketLoyalty = 7.0

// estateGoodWant — одна позиция товарной корзины сословия.
type estateGoodWant struct {
	Good   string
	Amount float64
	MinEra Era
}

// estateGoodBaskets — товарные корзины сословий. «Есть» — на складе страны
// лежит не меньше Amount (города и армия уже едят из того же склада).
var estateGoodBaskets = map[string][]estateGoodWant{
	"peasants": {
		{Good: "wheat", Amount: 25, MinEra: EraStone},
		{Good: "beer", Amount: 8, MinEra: EraBronze},
		{Good: "salt", Amount: 8, MinEra: EraBronze},
	},
	"workers": {
		{Good: "tools", Amount: 8, MinEra: EraBronze},
		{Good: "beer", Amount: 8, MinEra: EraBronze},
		{Good: "clothes", Amount: 6, MinEra: EraMedieval},
	},
	"burghers": {
		{Good: "cloth", Amount: 10, MinEra: EraBronze},
		{Good: "pottery", Amount: 8, MinEra: EraBronze},
		{Good: "tea", Amount: 6, MinEra: EraBronze},
		{Good: "paper", Amount: 6, MinEra: EraMedieval},
	},
	"nobility": {
		{Good: "pottery", Amount: 8, MinEra: EraBronze},
		{Good: "wine", Amount: 6, MinEra: EraMedieval},
		{Good: "clothes", Amount: 6, MinEra: EraMedieval},
		{Good: "medicine", Amount: 6, MinEra: EraIndustrial},
	},
	"clergy": {
		{Good: "paper", Amount: 6, MinEra: EraMedieval},
		{Good: "wine", Amount: 6, MinEra: EraMedieval},
		{Good: "medicine", Amount: 6, MinEra: EraIndustrial},
	},
	"capitalists": {
		{Good: "cloth", Amount: 10, MinEra: EraBronze},
		{Good: "tools", Amount: 12, MinEra: EraBronze},
		{Good: "steel", Amount: 6, MinEra: EraIndustrial},
		{Good: "machinery", Amount: 4, MinEra: EraIndustrial},
	},
}

// EstateGoodBaskets возвращает копию корзин сословий (для интерфейса и тестов).
func EstateGoodBaskets() map[string][]estateGoodWant {
	out := make(map[string][]estateGoodWant, len(estateGoodBaskets))
	for id, list := range estateGoodBaskets {
		out[id] = append([]estateGoodWant(nil), list...)
	}
	return out
}

func (e *Engine) estateBasketActive(c *Country, w estateGoodWant) bool {
	return c != nil && c.Era >= w.MinEra
}

func (e *Engine) estateBasketMet(c *Country, w estateGoodWant) bool {
	return c != nil && resourceQuantity(c, w.Good)+1e-9 >= w.Amount
}

// estateBasketStatuses — активные позиции корзины сословия с отметкой «есть».
func (e *Engine) estateBasketStatuses(c *Country, estateID string) []EstateWantStatus {
	list := estateGoodBaskets[estateID]
	out := make([]EstateWantStatus, 0, len(list))
	for _, w := range list {
		if !e.estateBasketActive(c, w) {
			continue
		}
		out = append(out, EstateWantStatus{
			Description: fmt.Sprintf("%s (≥ %g)", ResourceTitle(w.Good), w.Amount),
			Met:         e.estateBasketMet(c, w),
		})
	}
	return out
}

// estateBasketLoyalty — вклад товарной корзины в цель лояльности сословия.
func (e *Engine) estateBasketLoyalty(c *Country, estateID string) float64 {
	delta := 0.0
	for _, w := range estateGoodBaskets[estateID] {
		if !e.estateBasketActive(c, w) {
			continue
		}
		if e.estateBasketMet(c, w) {
			delta += estateBasketLoyalty
		} else {
			delta -= estateBasketLoyalty
		}
	}
	return delta
}

// CityNeedsShortfall — чего не хватает горожанам прямо сейчас (для подсказок
// советника и интерфейса): «одежда» (с Бронзы) и «еда» (нет ни рыбы, ни
// запаса пшеницы). Пустой список — обязательные товары есть.
func (e *Engine) CityNeedsShortfall(c *Country) []string {
	if c == nil || e.World == nil {
		return nil
	}
	urban := 0
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile != nil && tile.City > 0 && tile.Terrain != TerrainSea {
			urban += tile.Population
		}
	}
	return e.cityNeedsShortfallForUrban(c, urban)
}

// cityNeedsShortfallForUrban — то же, но по уже посчитанному городскому населению.
func (e *Engine) cityNeedsShortfallForUrban(c *Country, urban int) []string {
	if c == nil || e.World == nil {
		return nil
	}
	if urban <= 0 {
		return nil
	}
	var out []string
	if c.Era >= EraBronze && resourceQuantity(c, "clothes")+1e-9 < float64(urban)*0.000015 {
		out = append(out, "одежда")
	}
	if resourceQuantity(c, "fish")+1e-9 < float64(urban)*0.00005 && e.foodGrowthFactor(c) <= 0 {
		out = append(out, "еда (пшеница или рыба)")
	}
	return out
}
