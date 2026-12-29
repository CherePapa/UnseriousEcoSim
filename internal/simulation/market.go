package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Параметры внешнего рынка.
const (
	MarketSellSpread = 0.95 // продаём чуть дешевле рыночной цены
	MarketBuySpread  = 1.05 // покупаем чуть дороже рыночной цены
	marketAdjustRate = 0.15 // скорость подтягивания цены к целевой за тик
	marketMinFactor  = 0.4  // цена не ниже 40% базовой
	marketMaxFactor  = 2.5  // цена не выше 250% базовой
)

// PriceOf — текущая рыночная цена товара (если рынок ещё не считался —
// базовая цена из goods.json).
func (e *Engine) PriceOf(good string) float64 {
	if e.Prices != nil {
		if price, ok := e.Prices[good]; ok && price > 0 {
			return price
		}
	}
	return ResourcePrice(good)
}

// PriceHistoryFor возвращает копию истории цены товара (последние точки).
func (e *Engine) PriceHistoryFor(good string) []float64 {
	return append([]float64(nil), e.PriceHistory[good]...)
}

// processPriceHistory записывает цены на рынке раз в 5 дней (до 24 точек).
func (e *Engine) processPriceHistory() {
	if e.Time <= 0 || e.Time%5 != 0 {
		return
	}
	if e.PriceHistory == nil {
		e.PriceHistory = make(map[string][]float64)
	}
	for _, good := range Goods() {
		hist := append(e.PriceHistory[good.ID], e.PriceOf(good.ID))
		if len(hist) > 24 {
			hist = append([]float64(nil), hist[len(hist)-24:]...)
		}
		e.PriceHistory[good.ID] = hist
	}
}

// processStockDeltas запоминает изменение запасов каждой страны за тик.
func (e *Engine) processStockDeltas() {
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		first := c.LastStock == nil
		if first {
			c.LastStock = make(map[string]float64)
		}
		if c.StockDelta == nil {
			c.StockDelta = make(map[string]float64)
		}
		for _, good := range Goods() {
			qty := resourceQuantity(c, good.ID)
			if first {
				c.StockDelta[good.ID] = 0
			} else {
				c.StockDelta[good.ID] = qty - c.LastStock[good.ID]
			}
			c.LastStock[good.ID] = qty
		}
	}
}

// processMarket пересчитывает цены: чем меньше товара на складах всех стран
// относительно эталонного запаса, тем дороже товар, и наоборот. Дополнительно
// учитывается перекос спроса и предложения (давление стакана заявок и импульс
// ручных сделок), поэтому цены двигаются каждый день.
func (e *Engine) processMarket() {
	if e.Prices == nil {
		e.Prices = make(map[string]float64)
	}
	ids := e.CountryIDs()
	for _, good := range Goods() {
		total := 0.0
		for _, id := range ids {
			total += resourceQuantity(e.Countries[id], good.ID)
		}
		if total < 1 {
			total = 1 // дефицит: цена стремится к максимуму
		}
		reference := good.ReferenceStock
		if reference <= 0 {
			reference = 100
		}
		// Перекос спроса и предложения: давление заявок + импульс ручных сделок.
		flow := 0.0
		if e.Market != nil {
			if st := e.Market[good.ID]; st != nil {
				flow += st.Pressure
			}
		}
		if e.tradeFlow != nil {
			flow += e.tradeFlow[good.ID] / math.Max(1, reference*0.05)
		}
		flow = clampFloat(flow, -1.5, 1.5)

		// Сравниваем суммарные запасы всех стран с мировым эталоном
		// (эталон одного гекса/страны × число стран), чтобы цены не упирались
		// в минимум уже на старте и могли двигаться в обе стороны.
		worldRef := reference * float64(len(ids)) * 0.65
		if worldRef < 1 {
			worldRef = 1
		}
		// Затоваривание мягче давит на цену: степень 0.38 и нижний порог
		// складского множителя 0.6 не дают сырью прилипать к самому дну
		// (0.4 от базовой цены), даже когда склады ломятся от излишков.
		stockFactor := clampFloat(math.Pow(worldRef/total, 0.38), 0.6, 1.9)
		// Избыток давит на цену мягче (×0.4), чем дефицит её поднимает.
		pressureMult := 1 + marketFlowImpact*flow
		if flow < 0 {
			pressureMult = 1 + marketFlowImpact*flow*0.4
		}
		factor := clampFloat(stockFactor*pressureMult, marketMinFactor, marketMaxFactor)
		target := good.Price * factor
		current := e.PriceOf(good.ID)
		if e.Market != nil {
			e.marketState(good.ID).PrevPrice = current
		}
		e.Prices[good.ID] = current + (target-current)*marketAdjustRate
	}
	if len(e.tradeFlow) > 0 {
		for key := range e.tradeFlow {
			e.tradeFlow[key] = 0
		}
	}

	// Цены в складах стран держим равными рыночным.
	for _, id := range ids {
		for key, res := range e.Countries[id].Resources {
			res.Price = e.PriceOf(key)
		}
	}
}

// SellGood продаёт товар из склада страны на внешний рынок и возвращает
// выручку в казну.
func (e *Engine) SellGood(countryID, goodID string, amount float64) (float64, error) {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, errors.New("количество должно быть больше нуля")
	}
	country, ok := e.Countries[countryID]
	if !ok {
		return 0, fmt.Errorf("unknown country %q", countryID)
	}
	if _, ok := lookupGood(goodID); !ok {
		return 0, fmt.Errorf("unknown good %q", goodID)
	}
	if resourceQuantity(country, goodID)+1e-9 < amount {
		return 0, fmt.Errorf("не хватает товара: %s", ResourceTitle(goodID))
	}
	price := e.PriceOf(goodID)
	revenue := amount * price * MarketSellSpread
	spendResource(country, goodID, amount)
	country.Treasury += revenue
	e.noteTradeFlow(goodID, -amount)
	if amount > 0 {
		e.addTradeDeal(TradeDeal{Time: e.Time, Kind: "sell", From: countryID, Good: goodID, Qty: amount, Price: price * MarketSellSpread})
	}
	return revenue, nil
}

// BuyGood закупает товар на внешнем рынке за казну и возвращает стоимость
// покупки.
func (e *Engine) BuyGood(countryID, goodID string, amount float64) (float64, error) {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, errors.New("количество должно быть больше нуля")
	}
	country, ok := e.Countries[countryID]
	if !ok {
		return 0, fmt.Errorf("unknown country %q", countryID)
	}
	if _, ok := lookupGood(goodID); !ok {
		return 0, fmt.Errorf("unknown good %q", goodID)
	}
	cost := amount * e.PriceOf(goodID) * MarketBuySpread
	if country.Treasury+1e-9 < cost {
		return 0, fmt.Errorf("не хватает казны: нужно %d", int(math.Ceil(cost)))
	}
	country.Treasury -= cost
	addResource(country, goodID, amount)
	e.noteTradeFlow(goodID, amount)
	e.addTradeDeal(TradeDeal{Time: e.Time, Kind: "buy", To: countryID, Good: goodID, Qty: amount, Price: e.PriceOf(goodID) * MarketBuySpread})
	return cost, nil
}
