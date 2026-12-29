package simulation

import (
	"errors"
	"fmt"
	"sort"
)

// Пороговые значения отношения племени к стране.
const (
	MinAttitude = -100
	MaxAttitude = 100

	JoinMinAttitude    = 70  // добровольное присоединение к стране
	BuyoutMinAttitude  = 40  // выкуп земель (нужен торговый договор)
	TradeMinAttitude   = 0   // заключение торгового договора
	TradeAttitudeCap   = 50  // выше этого торговля отношение не поднимает
	TradeBreakAttitude = -20 // ниже — договор расторгается
	TradeTickInterval  = 5   // +1 к отношению каждые N тиков
	GiftAttitudeGain   = 10  // прибавка к отношению за подарок
)

// GiftCost — стоимость подарка племени в пшенице (растёт с размером племени).
func GiftCost(t *Tribe) float64 {
	if t == nil {
		return 0
	}
	return float64(20 + t.Population/2000)
}

// BuyoutCost — стоимость выкупа земель племени: пшеница и железо.
func BuyoutCost(t *Tribe) (wheat, iron float64) {
	if t == nil {
		return 0, 0
	}
	return float64(60 + t.Population/500), float64(10 + t.Population/5000)
}

func attitudeTo(tribe *Tribe, countryID string) int {
	if value, ok := tribe.Attitude[countryID]; ok {
		return value
	}
	return 0
}

func resourceQuantity(c *Country, key string) float64 {
	if res, ok := c.Resources[key]; ok {
		return res.Quantity
	}
	return 0
}

func spendResource(c *Country, key string, amount float64) {
	if res, ok := c.Resources[key]; ok {
		res.Quantity -= amount
		if res.Quantity < 0 {
			res.Quantity = 0
		}
	}
}

// tribeContext проверяет, что на гексе (q, r) есть племя, ещё не
// принадлежащее стране, и возвращает страну, гекс и племя.
func (e *Engine) tribeContext(countryID string, q, r int) (*Country, *Tile, *Tribe, error) {
	country, ok := e.Countries[countryID]
	if !ok {
		return nil, nil, nil, fmt.Errorf("unknown country %q", countryID)
	}
	if e.World == nil {
		return nil, nil, nil, errors.New("world is not generated")
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return nil, nil, nil, fmt.Errorf("tile (%d,%d) not found", q, r)
	}
	if tile.Owner != "" {
		return nil, nil, nil, errors.New("гекс уже принадлежит стране")
	}
	if tile.Tribe == nil {
		return nil, nil, nil, errors.New("на гексе нет племени")
	}
	return country, tile, tile.Tribe, nil
}

// GiftTribe — подарить племени пшеницу: отношение растёт на GiftAttitudeGain.
func (e *Engine) GiftTribe(countryID string, q, r int) error {
	country, _, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return err
	}
	att := attitudeTo(tribe, countryID)
	if att >= MaxAttitude {
		return errors.New("племя и так в восторге")
	}
	cost := GiftCost(tribe)
	if resourceQuantity(country, "wheat") < cost {
		return fmt.Errorf("не хватает пшеницы: нужно %d", int(cost))
	}
	spendResource(country, "wheat", cost)

	next := att + GiftAttitudeGain
	if next > MaxAttitude {
		next = MaxAttitude
	}
	if tribe.Attitude == nil {
		tribe.Attitude = make(map[string]int)
	}
	tribe.Attitude[countryID] = next
	return nil
}

// SignTrade — заключить торговый договор с племенем. Договор даёт стране
// доход гекса каждый тик и постепенно (до TradeAttitudeCap) улучшает отношение.
func (e *Engine) SignTrade(countryID string, q, r int) error {
	_, _, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return err
	}
	if tribe.Trade[countryID] {
		return errors.New("торговый договор уже заключён")
	}
	if attitudeTo(tribe, countryID) < TradeMinAttitude {
		return fmt.Errorf("племя не хочет торговать: нужно отношение ≥ %d", TradeMinAttitude)
	}
	if tribe.Trade == nil {
		tribe.Trade = make(map[string]bool)
	}
	tribe.Trade[countryID] = true
	return nil
}

// JoinTribe — добровольное присоединение племени к стране (нужно высокое отношение).
func (e *Engine) JoinTribe(countryID string, q, r int) error {
	country, tile, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return err
	}
	att := attitudeTo(tribe, countryID)
	need := JoinMinAttitude
	if TribePledged(tribe, countryID) {
		// 0.21: племя, связанное клятвой дружбы, доверяет сильнее.
		need = TribePledgeJoinAttitude
	}
	if att < need {
		return fmt.Errorf("племя ещё не готово присоединиться: отношение %d, нужно ≥ %d", att, need)
	}
	e.annexTribe(country, tile)
	return nil
}

// BuyoutTribe — выкупить земли племени за пшеницу и железо.
// Нужны действующий торговый договор и отношение не ниже BuyoutMinAttitude.
func (e *Engine) BuyoutTribe(countryID string, q, r int) error {
	country, tile, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return err
	}
	if !tribe.Trade[countryID] {
		return errors.New("сначала заключите торговый договор")
	}
	att := attitudeTo(tribe, countryID)
	if att < BuyoutMinAttitude {
		return fmt.Errorf("племя не продаст земли: нужно отношение ≥ %d", BuyoutMinAttitude)
	}
	wheatCost, ironCost := BuyoutCost(tribe)
	if resourceQuantity(country, "wheat") < wheatCost {
		return fmt.Errorf("не хватает пшеницы: нужно %d", int(wheatCost))
	}
	if resourceQuantity(country, "iron") < ironCost {
		return fmt.Errorf("не хватает железа: нужно %d", int(ironCost))
	}
	spendResource(country, "wheat", wheatCost)
	spendResource(country, "iron", ironCost)
	e.annexTribe(country, tile)
	return nil
}

// annexTribe передаёт гекс с племенем стране: жители вливаются в её население.
func (e *Engine) annexTribe(country *Country, tile *Tile) {
	tribe := tile.Tribe
	e.releaseTribePledges(tribe)
	tile.Tribe = nil
	tile.Owner = country.ID
	country.Population += tribe.Population
	e.World.InvalidateIndex()
	e.acquireTribeGift(country, tribe)
	e.addChronicle(fmt.Sprintf("Страна %s присоединила племя «%s» (%d жителей)", country.Name, tribe.Name, tribe.Population))
}

// processTrade начисляет странам доход по торговым договорам с племенами
// и постепенно улучшает отношение. Вызывается из Tick.
func (e *Engine) processTrade() {
	if e.World == nil {
		return
	}
	for _, tile := range e.World.Tiles {
		tribe := tile.Tribe
		if tribe == nil || len(tribe.Trade) == 0 {
			continue
		}
		for _, countryID := range e.CountryIDs() {
			if !tribe.Trade[countryID] {
				continue
			}
			country, ok := e.Countries[countryID]
			if !ok {
				delete(tribe.Trade, countryID)
				continue
			}
			att := attitudeTo(tribe, countryID)
			if att < TradeBreakAttitude {
				delete(tribe.Trade, countryID)
				continue
			}

			// Доход: тот же набор ресурсов, что даёт гекс (с бонусами технологий).
			mods := e.CountryModifiers(country)
			keys := make([]string, 0, len(tile.Yield))
			for key := range tile.Yield {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				amount := tile.Yield[key] * (1 + mods.Production[key]) * (1 + mods.TradeMult)
				addResource(country, key, amount)
				country.GDP += amount * e.PriceOf(key)
			}

			// Долгая торговля иногда передаёт стране обычай племени.
			if e.Time > 0 && e.Time%40 == 0 && tribe.Gift != "" &&
				!containsString(country.TribeGifts, tribe.Gift) && e.randIntn(100) < 25 {
				e.acquireTribeGift(country, tribe)
			}

			// Отношение растёт, но только до TradeAttitudeCap.
			if e.Time%TradeTickInterval == 0 && att < TradeAttitudeCap {
				tribe.Attitude[countryID] = att + 1
			}
		}
	}
}
