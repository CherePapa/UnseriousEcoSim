package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Параметры живого рынка и торговых путей.
const (
	RoutePriceFactor   = 0.97 // цена по торговому пути чуть выгоднее внешнего рынка
	RouteMaxIdleDays   = 6    // сколько дней путь может простаивать, прежде чем закроется
	TradeDealsMax      = 60   // сколько последних сделок хранит лента
	PlayerTradeReserve = 50.0 // неприкосновенный запас казны игрока для автоторговли
	AITradeReserve     = 80.0 // запас казны ИИ для автоторговли
	// 0.37: общий дневной лимит автоскупки игрока — доля казны на ВСЕ товары
	// сразу (раньше 1.2% считались на каждый товар отдельно и съедали казну).
	PlayerTradeDailyShare   = 0.005
	PlayerTradeDailyShareAI = 0.012
	marketFlowImpact        = 0.22 // насколько перекос спроса/предложения двигает цену
	// WorldMarketDailyShare — доля эталонного запаса товара, которую внешний
	// рынок готов принять/продать за день. Внешний рынок конечен: излишки
	// нельзя бесконечно сбывать за наличные, надо искать покупателей
	// (встречные сделки, торговые пути), а цены перестают упираться в дно.
	WorldMarketDailyShare = 0.05
)

// WorldMarketCapacity — сколько единиц товара внешний рынок готов купить или
// продать за один день.
func WorldMarketCapacity(goodID string) float64 {
	return math.Max(1, goodReferenceStock(goodID)*WorldMarketDailyShare)
}

// MarketState — итоги торгов за день по товару (стакан заявок и давление).
type MarketState struct {
	BuyVolume   float64 `json:"buy_volume,omitempty"`   // заявки на покупку за день
	SellVolume  float64 `json:"sell_volume,omitempty"`  // заявки на продажу за день
	Matched     float64 `json:"matched,omitempty"`      // свопнуто напрямую между странами
	WorldBought float64 `json:"world_bought,omitempty"` // куплено у внешнего рынка
	WorldSold   float64 `json:"world_sold,omitempty"`   // продано внешнему рынку
	RouteVolume float64 `json:"route_volume,omitempty"` // провезено по торговым путям
	TradeValue  float64 `json:"trade_value,omitempty"`  // оборот в казне за день
	Pressure    float64 `json:"pressure,omitempty"`     // >0 дефицит, <0 избыток
	PrevPrice   float64 `json:"prev_price,omitempty"`   // цена до последнего пересчёта
}

// TradeRoute — торговый путь между двумя странами с торговым договором.
type TradeRoute struct {
	ID        string  `json:"id"`
	Owner     string  `json:"owner"` // кто открыл путь (считается в лимит)
	From      string  `json:"from"`  // экспортёр
	To        string  `json:"to"`    // импортёр
	Good      string  `json:"good"`
	Volume    float64 `json:"volume"` // текущий объём в день (разгоняется постепенно)
	Days      int     `json:"days"`
	IdleDays  int     `json:"idle_days,omitempty"`
	Revenue   float64 `json:"revenue,omitempty"`
	LastQty   float64 `json:"last_qty,omitempty"`
	LastPrice float64 `json:"last_price,omitempty"`
}

// TradeDeal — запись ленты сделок для окна «Рынок».
type TradeDeal struct {
	Time  int     `json:"time"`
	Kind  string  `json:"kind"` // deal | buy | sell | route
	From  string  `json:"from,omitempty"`
	To    string  `json:"to,omitempty"`
	Good  string  `json:"good"`
	Qty   float64 `json:"qty"`
	Price float64 `json:"price"`
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func goodReferenceStock(goodID string) float64 {
	if g, ok := lookupGood(goodID); ok && g.ReferenceStock > 0 {
		return g.ReferenceStock
	}
	return 100
}

func (e *Engine) marketState(goodID string) *MarketState {
	if e.Market == nil {
		e.Market = make(map[string]*MarketState)
	}
	st, ok := e.Market[goodID]
	if !ok || st == nil {
		st = &MarketState{}
		e.Market[goodID] = st
	}
	return st
}

// EnsureTradeDefaults включает автоторговлю по всем товарам для стран без
// настроек (новая игра или старый сейв) и готовит карту рынка.
func (e *Engine) EnsureTradeDefaults() {
	if e.Market == nil {
		e.Market = make(map[string]*MarketState)
	}
	if e.tradeFlow == nil {
		e.tradeFlow = make(map[string]float64)
	}
	goods := Goods()
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil || c.AutoTrade != nil {
			continue
		}
		c.AutoTrade = make(map[string]bool, len(goods))
		for _, g := range goods {
			c.AutoTrade[g.ID] = true
		}
	}
}

// IsAutoTrade сообщает, включена ли автоторговля страны по товару.
func (e *Engine) IsAutoTrade(countryID, goodID string) bool {
	c := e.Countries[countryID]
	if c == nil {
		return false
	}
	if c.AutoTrade == nil {
		return true
	}
	v, ok := c.AutoTrade[goodID]
	if !ok {
		return true
	}
	return v
}

// SetAutoTrade включает или выключает автоторговлю страны по товару.
func (e *Engine) SetAutoTrade(countryID, goodID string, enabled bool) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if _, ok := lookupGood(goodID); !ok {
		return fmt.Errorf("unknown good %q", goodID)
	}
	if c.AutoTrade == nil {
		c.AutoTrade = make(map[string]bool)
		goods := Goods()
		for _, g := range goods {
			c.AutoTrade[g.ID] = true
		}
	}
	c.AutoTrade[goodID] = enabled
	return nil
}

// TradeTarget — целевой запас товара для страны (эталон × размер страны у ИИ).
func (e *Engine) TradeTarget(countryID, goodID string) float64 {
	c := e.Countries[countryID]
	if c == nil {
		return goodReferenceStock(goodID)
	}
	return e.tradeTarget(c, goodID)
}

func (e *Engine) tradeTarget(c *Country, goodID string) float64 {
	ref := goodReferenceStock(goodID)
	target := ref
	if c.TradeTarget != nil {
		if v := c.TradeTarget[goodID]; v > 0 {
			target = v
		}
	}
	if c.ID != e.PlayerCountry {
		popFactor := math.Sqrt(float64(maxInt(c.Population, 1)) / 10000.0)
		popFactor = clampFloat(popFactor, 0.5, 1.8)
		target *= popFactor
		if c.Era >= EraIndustrial {
			target *= 1.1
		}
	}
	if target < 1 {
		target = 1
	}
	return target
}

// tradeBudget — сколько казны страна готова тратить на автозакупку за один тик.
func (e *Engine) tradeBudget(c *Country) float64 {
	if c == nil || c.Treasury <= 0 {
		return 0
	}
	reserve := AITradeReserve
	share := PlayerTradeDailyShareAI
	if c.ID == e.PlayerCountry {
		// для игрока резерв меньше, а дневной лимит — общий и щадящий
		reserve = PlayerTradeReserve
		share = PlayerTradeDailyShare
	}
	avail := c.Treasury - reserve
	if avail <= 0 {
		return 0
	}
	cap := c.Treasury * share
	if cap > avail {
		cap = avail
	}
	if cap < 0 {
		cap = 0
	}
	return cap
}

// AutoTradeAllEnabled сообщает, включена ли автоторговля у страны целиком
// (общий тумблер «Автоскупка»: все товары включены).
func (e *Engine) AutoTradeAllEnabled(countryID string) bool {
	c := e.Countries[countryID]
	if c == nil {
		return false
	}
	goods := Goods()
	if len(goods) == 0 {
		return false
	}
	// 0.37: общий тумблер; у старых сейвов с частично включёнными товарами
	// считаем по большинству (ровно половина — включено).
	enabled := 0
	for _, g := range goods {
		if e.IsAutoTrade(countryID, g.ID) {
			enabled++
		}
	}
	return enabled*2 >= len(goods)
}

// SetAutoTradeAll включает или выключает автоторговлю (скупку и продажу
// излишков) сразу по всем товарам — один общий тумблер вместо 22.
func (e *Engine) SetAutoTradeAll(countryID string, enabled bool) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if c.AutoTrade == nil {
		c.AutoTrade = make(map[string]bool)
	}
	for _, g := range Goods() {
		c.AutoTrade[g.ID] = enabled
	}
	return nil
}

// AutoTradeDailyLimit — сколько казны игрок может потратить на автоскупку за
// день (общий лимит на все товары).
func (e *Engine) AutoTradeDailyLimit(c *Country) float64 {
	if c == nil || !e.AutoTradeAllEnabled(c.ID) {
		return 0
	}
	return math.Round(e.tradeBudget(c)*10) / 10
}

// playerAutoBuyWanted — какие товары игроку вообще стоит автодокупать в эту
// эпоху: еда, сырьё, топливо и нужные армии/городам/стройке товары, но не
// вино/бумага/лекарства в Каменном веке.
// AutoBuyWanted — купит ли автоскупка этот товар в текущей эпохе (для UI).
func (e *Engine) AutoBuyWanted(countryID, goodID string) bool {
	return e.playerAutoBuyWanted(e.Countries[countryID], goodID)
}

// AutoBuyWantedGoods — названия товаров, которые автоскупка докупает в эту
// эпоху (для подписи в «Рынке»).
func (e *Engine) AutoBuyWantedGoods(countryID string) []string {
	c := e.Countries[countryID]
	if c == nil {
		return nil
	}
	var out []string
	for _, g := range Goods() {
		if e.playerAutoBuyWanted(c, g.ID) {
			out = append(out, g.Name)
		}
	}
	return out
}

func (e *Engine) playerAutoBuyWanted(c *Country, goodID string) bool {
	if c == nil {
		return false
	}
	switch goodID {
	case "wheat", "fish", "wood", "stone", "iron", "coal", "wool", "tools":
		return true
	case "cloth", "salt", "beer", "pottery", "clothes", "tea":
		return c.Era >= EraBronze
	case "paper", "wine":
		return c.Era >= EraMedieval
	case "gunpowder":
		return c.Era >= EraEarlyModern
	case "steel", "medicine", "machinery":
		return c.Era >= EraIndustrial
	}
	return false
}

// autoOrderFor вычисляет заявки страны на продажу и покупку товара за день
// с дневным лимитом на один товар (для прямых вызовов и тестов).
func (e *Engine) autoOrderFor(c *Country, goodID string) (sell, buy float64) {
	return e.autoOrderForWithBudget(c, goodID, e.tradeBudget(c))
}

// autoOrderForWithBudget — то же с явным бюджетом покупки (в processMarketOrders
// бюджет делится на все товары страны сразу).
func (e *Engine) autoOrderForWithBudget(c *Country, goodID string, budget float64) (sell, buy float64) {
	if c == nil {
		return 0, 0
	}
	isPlayer := c.ID == e.PlayerCountry
	if isPlayer && !e.IsAutoTrade(c.ID, goodID) {
		return 0, 0
	}
	stock := resourceQuantity(c, goodID)
	target := e.tradeTarget(c, goodID)
	if target <= 0 {
		return 0, 0
	}
	price := e.PriceOf(goodID)
	base := ResourcePrice(goodID)
	if base <= 0 {
		base = price
	}

	if isPlayer {
		// Продаём только явные излишки (держим буфер 25% сверх цели).
		if stock > target*1.25 {
			sell = math.Min(stock-target*1.25, target*0.03)
		}
		// На пике цены распродаём часть резерва.
		if price > base*1.35 && stock > target*1.25 {
			extra := stock - target*0.6
			if extra > sell {
				sell = math.Min(extra, target*0.05)
			}
		}
		// Покупаем только при серьёзном дефиците (ниже 45% цели).
		if stock < target*0.45 && c.Treasury > 150 {
			buy = math.Min(target*0.45-stock, target*0.03)
		}
		// Дешёвый товар скупаем в запас (не выше 1.2 цели).
		if price < base*0.75 && c.Treasury > 300 && stock < target {
			extra := math.Min(target*1.2-stock, target*0.04)
			if extra > buy {
				buy = extra
			}
		}
		// 0.37: игрок не скупает вино/бумагу/лекарства в Камне — только нужное эпохе.
		if buy > 0 && !e.playerAutoBuyWanted(c, goodID) {
			buy = 0
		}
	} else {
		step := target * 0.04
		if stock > target*1.15 {
			sell = math.Min(stock-target*1.15, step)
		}
		if price > base*1.3 {
			extra := stock - target*0.4
			if extra > sell {
				sell = math.Min(extra, step*1.5)
			}
		}
		if stock < target*0.55 {
			buy = math.Min(target*0.55-stock, step)
		}
		if price < base*0.8 {
			extra := math.Min(target*1.4-stock, step*1.5)
			if extra > buy {
				buy = extra
			}
		}
	}

	if buy > 0 {
		if price <= 0 {
			buy = 0
		} else {
			spendCap := budget
			if math.IsInf(budget, 1) {
				spendCap = c.Treasury
			}
			if isPlayer && c.Treasury <= 150 && stock >= target*0.45 {
				spendCap = 0
			}
			afford := spendCap / (price * MarketBuySpread)
			if buy > afford {
				buy = afford
			}
		}
	}
	if sell > stock {
		sell = stock
	}
	if buy < 0.05 {
		buy = 0
	}
	if sell < 0.05 {
		sell = 0
	}
	return sell, buy
}

// addTradeDeal добавляет сделку в ленту (последние TradeDealsMax штук).
func (e *Engine) addTradeDeal(d TradeDeal) {
	if d.Qty < 0.05 {
		return
	}
	d.Qty = math.Round(d.Qty*10) / 10
	if d.Qty < 0.1 {
		d.Qty = 0.1
	}
	d.Price = math.Round(d.Price*100) / 100
	e.TradeDeals = append(e.TradeDeals, d)
	if len(e.TradeDeals) > TradeDealsMax {
		e.TradeDeals = append([]TradeDeal(nil), e.TradeDeals[len(e.TradeDeals)-TradeDealsMax:]...)
	}
}

func (e *Engine) noteTradeFlow(goodID string, delta float64) {
	if e.tradeFlow == nil {
		e.tradeFlow = make(map[string]float64)
	}
	e.tradeFlow[goodID] += delta
}

// processMarketOrders собирает заявки всех стран, сводит встречные сделки и
// торгует с внешним рынком. При выключенном ИИ (PlayerCountry == "") не
// работает, чтобы тесты чистой экономики оставались детерминированными.
func (e *Engine) processMarketOrders() {
	if e.World == nil || e.PlayerCountry == "" {
		return
	}
	type order struct {
		id  string
		qty float64
	}
	ids := e.CountryIDs()
	// 0.37: общий дневной лимит автоскупки на страну. Сначала считаем, сколько
	// страна хотела бы купить по всем товарам, и масштабируем заявки под
	// единый бюджет (1,2% казны ИИ / 0,5% казны игрока в день), а не под
	// лимит на каждый товар.
	buyScale := make(map[string]float64, len(ids))
	{
		desired := make(map[string]float64, len(ids))
		for _, good := range Goods() {
			price := e.PriceOf(good.ID)
			if price <= 0 {
				continue
			}
			for _, id := range ids {
				c := e.Countries[id]
				if c == nil {
					continue
				}
				_, b := e.autoOrderForWithBudget(c, good.ID, math.Inf(1))
				if b > 0 {
					desired[id] += b * price * MarketBuySpread
				}
			}
		}
		for _, id := range ids {
			c := e.Countries[id]
			if c == nil {
				continue
			}
			budget := e.tradeBudget(c)
			cost := desired[id]
			if cost <= 0 {
				buyScale[id] = 1
				continue
			}
			s := budget / cost
			if s > 1 {
				s = 1
			}
			if s < 0 {
				s = 0
			}
			buyScale[id] = s
		}
	}
	for _, good := range Goods() {
		st := e.marketState(good.ID)
		st.BuyVolume, st.SellVolume, st.Matched = 0, 0, 0
		st.WorldBought, st.WorldSold, st.TradeValue = 0, 0, 0

		price := e.PriceOf(good.ID)
		sells := make([]order, 0, len(ids))
		buys := make([]order, 0, len(ids))
		for _, id := range ids {
			c := e.Countries[id]
			if c == nil {
				continue
			}
			s, b := e.autoOrderForWithBudget(c, good.ID, math.Inf(1))
			if b > 0 {
				b *= buyScale[id]
			}
			if s > 0 {
				sells = append(sells, order{id: id, qty: s})
				st.SellVolume += s
			}
			if b > 0 {
				buys = append(buys, order{id: id, qty: b})
				st.BuyVolume += b
			}
		}

		// Встречные сделки: продавец и покупатель из разных стран не в войне.
		sellerLeft := make([]float64, len(sells))
		for i := range sells {
			sellerLeft[i] = sells[i].qty
		}
		matched, worldBought, worldSold, value := 0.0, 0.0, 0.0, 0.0
		buyLeft := make([]float64, len(buys))
		for bi := range buys {
			left := buys[bi].qty
			buyer := e.Countries[buys[bi].id]
			if buyer == nil {
				continue
			}
			for si := range sells {
				if left <= 1e-9 {
					break
				}
				if sellerLeft[si] <= 1e-9 || sells[si].id == buyer.ID || e.IsAtWar(sells[si].id, buyer.ID) {
					continue
				}
				seller := e.Countries[sells[si].id]
				if seller == nil {
					continue
				}
				qty := math.Min(left, sellerLeft[si])
				cost := qty * price
				if buyer.Treasury+1e-9 < cost {
					if price <= 0 {
						continue
					}
					qty = math.Max(0, buyer.Treasury/price)
					cost = qty * price
					if qty < 0.05 {
						continue
					}
				}
				spendResource(seller, good.ID, qty)
				addResource(buyer, good.ID, qty)
				buyer.Treasury -= cost
				seller.Treasury += cost
				sellerLeft[si] -= qty
				left -= qty
				matched += qty
				value += cost
				e.addTradeDeal(TradeDeal{Time: e.Time, Kind: "deal", From: seller.ID, To: buyer.ID, Good: good.ID, Qty: qty, Price: price})
			}
			buyLeft[bi] = left
		}

		// Внешний рынок конечен: за день он готов продать не больше
		// WorldMarketCapacity(good) единиц. Неудовлетворённый спрос просто
		// остаётся без покупки (и давит на цену вверх).
		capVol := WorldMarketCapacity(good.ID)
		totalBuy := 0.0
		for _, left := range buyLeft {
			totalBuy += left
		}
		if totalBuy > 1e-9 && price > 0 {
			factor := math.Min(1, capVol/totalBuy)
			for bi := range buys {
				left := buyLeft[bi] * factor
				if left <= 1e-9 {
					continue
				}
				buyer := e.Countries[buys[bi].id]
				if buyer == nil {
					continue
				}
				cost := left * price * MarketBuySpread
				if buyer.Treasury+1e-9 < cost {
					left = math.Max(0, buyer.Treasury/(price*MarketBuySpread))
					cost = left * price * MarketBuySpread
				}
				if left > 1e-9 {
					buyer.Treasury -= cost
					addResource(buyer, good.ID, left)
					worldBought += left
					value += cost
				}
			}
		}

		// Остатки продаж — тоже в пределах дневной ёмкости внешнего рынка;
		// непроданное остаётся на складе (его придётся везти по торговым
		// путям или ждать, пока кто-то из соседей объявит дефицит).
		totalSell := 0.0
		for si := range sells {
			left := sellerLeft[si]
			if seller := e.Countries[sells[si].id]; seller != nil {
				if stock := resourceQuantity(seller, good.ID); left > stock {
					left = stock
				}
				if left < 0 {
					left = 0
				}
			} else {
				left = 0
			}
			sellerLeft[si] = left
			totalSell += left
		}
		if totalSell > 1e-9 {
			factor := math.Min(1, capVol/totalSell)
			for si := range sells {
				left := sellerLeft[si] * factor
				if left <= 1e-9 {
					continue
				}
				seller := e.Countries[sells[si].id]
				if seller == nil {
					continue
				}
				revenue := left * price * MarketSellSpread
				spendResource(seller, good.ID, left)
				seller.Treasury += revenue
				worldSold += left
				value += revenue
			}
		}

		st.Matched = matched
		st.WorldBought = worldBought
		st.WorldSold = worldSold
		st.TradeValue += value
		// Давление — по фактическому перекосу сделок с внешним рынком, а не
		// по сумме заявок: иначе сотни неисполненных заявок на продажу
		// навсегда прибивали бы цену сырья к полу. Диапазон — от −1 до +1.
		st.Pressure = clampFloat((worldBought-worldSold)/capVol, -1, 1)
	}
}

// ---------- Торговые пути ----------

// TradeRouteCap — сколько путей может открыть страна: 2 + эпоха (+1 за порт).
func (e *Engine) TradeRouteCap(countryID string) int {
	c := e.Countries[countryID]
	if c == nil {
		return 0
	}
	cap := 2 + c.Era.Rank()
	if e.World != nil {
		ports := 0
		for _, tile := range e.World.TilesByOwner(countryID) {
			for _, b := range tile.Buildings {
				if b == "port" || b == "port_ii" || b == "port_iii" {
					ports++
				}
			}
		}
		if ports > 0 {
			cap++
		}
	}
	return cap
}

func (e *Engine) ownedRouteCount(countryID string) int {
	n := 0
	for _, r := range e.TradeRoutes {
		if r != nil && r.Owner == countryID {
			n++
		}
	}
	return n
}

func (e *Engine) hasRouteBetween(a, b, goodID string) bool {
	for _, r := range e.TradeRoutes {
		if r == nil || r.Good != goodID {
			continue
		}
		if (r.From == a && r.To == b) || (r.From == b && r.To == a) {
			return true
		}
	}
	return false
}

func (e *Engine) routeMaxFlow(from, to *Country, goodID string) float64 {
	ref := goodReferenceStock(goodID)
	minEra := from.Era.Rank()
	if to.Era.Rank() < minEra {
		minEra = to.Era.Rank()
	}
	// Пропускная способность пути: специализированный экспортёр везёт
	// заметный поток (до 8–20% эталона в день в зависимости от эпохи).
	flow := ref * 0.08 * (1 + 0.35*float64(minEra))
	flow = math.Round(flow*10) / 10
	if flow < 1 {
		flow = 1
	}
	return flow
}

func (e *Engine) createTradeRouteDirected(ownerID, fromID, toID, goodID string) (*TradeRoute, error) {
	from, to, err := e.countryPair(fromID, toID)
	if err != nil {
		return nil, err
	}
	good, ok := lookupGood(goodID)
	if !ok {
		return nil, fmt.Errorf("unknown good %q", goodID)
	}
	if e.IsAtWar(fromID, toID) {
		return nil, errors.New("во время войны торговый путь не открыть")
	}
	if !e.IsTradePartner(fromID, toID) {
		return nil, fmt.Errorf("нужен торговый договор со страной «%s»", to.Name)
	}
	if e.hasRouteBetween(fromID, toID, goodID) {
		return nil, fmt.Errorf("путь по товару «%s» между этими странами уже есть", good.Name)
	}
	if e.ownedRouteCount(ownerID) >= e.TradeRouteCap(ownerID) {
		return nil, fmt.Errorf("лимит торговых путей исчерпан (%d)", e.TradeRouteCap(ownerID))
	}
	e.RouteSeq++
	route := &TradeRoute{
		ID: fmt.Sprintf("R%03d", e.RouteSeq), Owner: ownerID,
		From: fromID, To: toID, Good: goodID,
	}
	e.TradeRoutes = append(e.TradeRoutes, route)
	ownerName := e.countryName(ownerID)
	msg := fmt.Sprintf("Страна %s открыла торговый путь: «%s» → страна %s", ownerName, good.Name, to.Name)
	if fromID != ownerID {
		msg = fmt.Sprintf("Страна %s открыла торговый путь: страна %s → «%s»", ownerName, from.Name, good.Name)
	}
	e.addPlayersChronicle(msg, ownerID, fromID, toID)
	if e.PlayerCountry == "" || ownerID == e.PlayerCountry || fromID == e.PlayerCountry || toID == e.PlayerCountry {
		e.addWorldNews("Жёлтая газета: " + msg)
	}
	return route, nil
}

// CreateTradeRoute открывает торговый путь между странами с торговым договором.
// Направление выбирается само: кто богаче товаром относительно цели, тот и везёт.
func (e *Engine) CreateTradeRoute(countryID, partnerID, goodID string) (*TradeRoute, error) {
	me, partner, err := e.countryPair(countryID, partnerID)
	if err != nil {
		return nil, err
	}
	if _, ok := lookupGood(goodID); !ok {
		return nil, fmt.Errorf("unknown good %q", goodID)
	}
	myRatio := resourceQuantity(me, goodID) / math.Max(1, e.tradeTarget(me, goodID))
	partnerRatio := resourceQuantity(partner, goodID) / math.Max(1, e.tradeTarget(partner, goodID))
	if myRatio >= partnerRatio {
		return e.createTradeRouteDirected(countryID, countryID, partnerID, goodID)
	}
	return e.createTradeRouteDirected(countryID, partnerID, countryID, goodID)
}

// CancelTradeRoute закрывает торговый путь (открывшая сторона или участник).
func (e *Engine) CancelTradeRoute(countryID, routeID string) error {
	idx := -1
	for i, r := range e.TradeRoutes {
		if r != nil && r.ID == routeID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("торговый путь не найден")
	}
	r := e.TradeRoutes[idx]
	if r.Owner != countryID && r.From != countryID && r.To != countryID {
		return errors.New("это не ваш торговый путь")
	}
	goodName := resourceTitleSafe(r.Good)
	e.TradeRoutes = append(e.TradeRoutes[:idx], e.TradeRoutes[idx+1:]...)
	e.addPlayersChronicle(fmt.Sprintf("Страна %s закрыла торговый путь «%s» (%s → %s)",
		e.countryName(countryID), goodName, e.countryName(r.From), e.countryName(r.To)), countryID, r.From, r.To)
	return nil
}

func resourceTitleSafe(goodID string) string {
	if g, ok := lookupGood(goodID); ok && g.Name != "" {
		return g.Name
	}
	return goodID
}

// processTradeRoutes двигает товары и деньги по торговым путям.
func (e *Engine) processTradeRoutes() {
	if e.PlayerCountry == "" {
		return
	}
	// Объёмы провоза путей считаются заново каждый день.
	for _, good := range Goods() {
		if st := e.Market[good.ID]; st != nil {
			st.RouteVolume = 0
		}
	}
	if len(e.TradeRoutes) == 0 {
		return
	}
	kept := e.TradeRoutes[:0]
	for _, r := range e.TradeRoutes {
		if r == nil {
			continue
		}
		from, to := e.Countries[r.From], e.Countries[r.To]
		if from == nil || to == nil {
			continue
		}
		goodName := resourceTitleSafe(r.Good)
		playerInvolved := e.PlayerCountry == "" || r.From == e.PlayerCountry || r.To == e.PlayerCountry
		if !e.IsTradePartner(r.From, r.To) || e.IsAtWar(r.From, r.To) {
			if playerInvolved {
				e.addWorldNews(fmt.Sprintf("Жёлтая газета: торговый путь «%s → %s» (%s) закрыт", from.Name, to.Name, goodName))
			}
			continue
		}
		price := e.PriceOf(r.Good) * RoutePriceFactor
		targetFrom := e.tradeTarget(from, r.Good)
		// Экспортёр отпускает излишки, оставляя себе 55% цели; импортёр
		// набирает запас до 160% цели — иначе пути простаивали бы, ведь
		// у стран и так обычно 110–130% цели на складе.
		avail := resourceQuantity(from, r.Good) - targetFrom*0.55
		if avail < 0 {
			avail = 0
		}
		targetTo := e.tradeTarget(to, r.Good)
		need := targetTo*1.6 - resourceQuantity(to, r.Good)
		if need < 0 {
			need = 0
		}
		budget := 0.0
		if price > 0 && to.Treasury > 0 {
			// Один путь не тратит больше четверти казны импортёра за день.
			budget = to.Treasury * 0.25 / price
		}
		maxFlow := e.routeMaxFlow(from, to, r.Good)
		desired := math.Min(math.Min(maxFlow, avail), math.Min(need, budget))
		if desired < 0.5 {
			desired = 0
		}
		if r.Volume <= 0 {
			if desired > 0 {
				r.Volume = math.Min(desired, 1)
			}
		} else {
			r.Volume += (desired - r.Volume) * 0.34
			if r.Volume < 0.05 {
				r.Volume = 0
			}
		}
		qty := math.Min(r.Volume, math.Min(avail, math.Min(need, budget)))
		if qty < 0.05 {
			r.IdleDays++
			r.Revenue, r.LastQty, r.LastPrice = 0, 0, 0
			if r.IdleDays > RouteMaxIdleDays {
				if playerInvolved {
					e.addWorldNews(fmt.Sprintf("Жёлтая газета: торговый путь «%s → %s» (%s) закрыт — товар не нужен или кончился", from.Name, to.Name, goodName))
				}
				continue
			}
			kept = append(kept, r)
			continue
		}
		r.IdleDays = 0
		spendResource(from, r.Good, qty)
		addResource(to, r.Good, qty)
		cost := qty * price
		to.Treasury -= cost
		from.Treasury += cost
		r.Revenue, r.LastQty, r.LastPrice = cost, qty, price
		r.Days++
		st := e.marketState(r.Good)
		st.RouteVolume += qty
		st.TradeValue += cost
		if r.Days == 1 || e.Time%10 == 0 {
			e.addTradeDeal(TradeDeal{Time: e.Time, Kind: "route", From: r.From, To: r.To, Good: r.Good, Qty: qty, Price: price})
		}
		kept = append(kept, r)
	}
	e.TradeRoutes = kept
}

// aiTradeRoutes: ИИ открывает выгодные торговые пути с партнёрами по договору.
// С игроком ИИ пути не открывает (игрок создаёт их сам в окне «Рынок»).
func (e *Engine) aiTradeRoutes(c *Country) {
	if c == nil || e.PlayerCountry == "" || c.ID == e.PlayerCountry || e.World == nil {
		return
	}
	if e.ownedRouteCount(c.ID) >= e.TradeRouteCap(c.ID) {
		return
	}
	partners := append([]string(nil), c.TradePartners...)
	sort.Strings(partners)
	for _, pid := range partners {
		if pid == e.PlayerCountry || pid == c.ID {
			continue
		}
		p := e.Countries[pid]
		if p == nil || e.IsAtWar(c.ID, pid) {
			continue
		}
		for _, g := range Goods() {
			if e.hasRouteBetween(c.ID, pid, g.ID) {
				continue
			}
			stockC := resourceQuantity(c, g.ID)
			targetC := e.tradeTarget(c, g.ID)
			stockP := resourceQuantity(p, g.ID)
			targetP := e.tradeTarget(p, g.ID)
			if stockC > targetC*1.4 && stockP < targetP*0.65 && p.Treasury > g.Price*2 {
				if r, err := e.createTradeRouteDirected(c.ID, c.ID, pid, g.ID); err == nil && r != nil {
					return
				}
			}
			if stockP > targetP*1.4 && stockC < targetC*0.65 && c.Treasury > g.Price*2 {
				if r, err := e.createTradeRouteDirected(c.ID, pid, c.ID, g.ID); err == nil && r != nil {
					return
				}
			}
		}
	}
}
