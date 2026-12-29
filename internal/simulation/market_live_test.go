package simulation

import (
	"math"
	"testing"
)

func TestMarketOrdersAutoTradeAndPressure(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	e.PlayerCountry = a
	// Изолируем рынок пшеницы: у всех, кроме a, пшеницы нет, но есть казна.
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		c.Treasury = 1000
		if id != a {
			setRes(c, "wheat", 0)
		}
	}
	for _, g := range Goods() {
		if g.ID != "wheat" {
			ca.AutoTrade[g.ID] = false // изолируем только пшеницу
		}
	}
	setRes(ca, "wheat", 2000)
	ca.Treasury = 1000
	ca.AutoTrade["wheat"] = true
	amountA := resourceQuantity(ca, "wheat")
	dealsBefore := len(e.TradeDeals)

	e.processMarketOrders()

	st := e.Market["wheat"]
	if st == nil {
		t.Fatal("market state for wheat was not created")
	}
	if st.SellVolume <= 0 {
		t.Errorf("seller must place sell orders: %+v", st)
	}
	if st.BuyVolume <= 0 {
		t.Errorf("deficit countries must place buy orders: %+v", st)
	}
	if got := resourceQuantity(ca, "wheat"); got >= amountA {
		t.Errorf("surplus country did not sell wheat: %v -> %v", amountA, got)
	}
	if ca.Treasury <= 1000 {
		t.Errorf("seller must receive money for wheat: treasury=%v", ca.Treasury)
	}
	if got := resourceQuantity(cb, "wheat"); got <= 0 {
		t.Errorf("deficit country did not buy wheat: %v", got)
	}
	if cb.Treasury >= 1000 {
		t.Errorf("buyer must pay for wheat: treasury=%v", cb.Treasury)
	}
	if len(e.TradeDeals) <= dealsBefore {
		t.Error("executed trades must appear in the deals feed")
	}
	if st.TradeValue <= 0 {
		t.Errorf("trade value must be positive: %+v", st)
	}
}

func TestPricePressureAndManualImpulse(t *testing.T) {
	base := NewEngine(42)
	up := NewEngine(42)
	down := NewEngine(42)
	up.Market["wheat"] = &MarketState{Pressure: 1.0}
	down.Market["wheat"] = &MarketState{Pressure: -1.0}
	base.processMarket()
	up.processMarket()
	down.processMarket()
	if up.PriceOf("wheat") <= base.PriceOf("wheat") {
		t.Errorf("positive pressure must raise price: up=%v base=%v", up.PriceOf("wheat"), base.PriceOf("wheat"))
	}
	if down.PriceOf("wheat") >= base.PriceOf("wheat") {
		t.Errorf("negative pressure must lower price: down=%v base=%v", down.PriceOf("wheat"), base.PriceOf("wheat"))
	}

	// Ручная покупка создаёт импульс: цена растёт относительно контрольного движка.
	manual := NewEngine(42)
	control := NewEngine(42)
	id := firstID(manual)
	manual.Countries[id].Treasury = 100000
	if _, err := manual.BuyGood(id, "wheat", 1000); err != nil {
		t.Fatalf("BuyGood: %v", err)
	}
	manual.processMarket()
	control.processMarket()
	if manual.PriceOf("wheat") <= control.PriceOf("wheat") {
		t.Errorf("manual purchase must push price up: manual=%v control=%v", manual.PriceOf("wheat"), control.PriceOf("wheat"))
	}
	// Импульс одноразовый: после пересчёта он обнулён.
	if got := manual.tradeFlow["wheat"]; got != 0 {
		t.Errorf("price impulse must be consumed after recalculation, got %v", got)
	}
}

func TestPlayerAutoTradeToggle(t *testing.T) {
	e := newTestEngine(t)
	a := firstID(e)
	e.PlayerCountry = a
	ca := e.Countries[a]
	neutralModifiers(ca)
	ca.Treasury = 1000
	for _, g := range Goods() {
		if g.ID != "wheat" {
			ca.AutoTrade[g.ID] = false // изолируем только пшеницу
		}
	}
	for _, id := range e.CountryIDs() {
		if c := e.Countries[id]; c != nil {
			setRes(c, "wheat", 2000)
			c.Treasury = 1000
		}
	}
	setRes(ca, "wheat", 3000)

	// Автоторговля выключена — страна не торгует пшеницей.
	ca.AutoTrade["wheat"] = false
	before := resourceQuantity(ca, "wheat")
	e.processMarketOrders()
	if got := resourceQuantity(ca, "wheat"); got != before {
		t.Errorf("auto trade off: stock changed %v -> %v", before, got)
	}

	// Включена — продаёт излишки выше 125% цели.
	ca.AutoTrade["wheat"] = true
	e.processMarketOrders()
	if got := resourceQuantity(ca, "wheat"); got >= before {
		t.Errorf("auto trade on must sell surplus: %v -> %v", before, got)
	}
	if ca.Treasury <= 1000 {
		t.Errorf("auto sale must bring money: treasury=%v", ca.Treasury)
	}

	// Дефицит: при запасе ниже 45% цели и казне > 150 страна докупает.
	setRes(ca, "wheat", 10)
	ca.Treasury = 1000
	for _, id := range e.CountryIDs() {
		if id != a {
			setRes(e.Countries[id], "wheat", 2000)
		}
	}
	e.processMarketOrders()
	if got := resourceQuantity(ca, "wheat"); got <= 10 {
		t.Errorf("auto trade must buy deficit: stock=%v", got)
	}
	if ca.Treasury >= 1000 {
		t.Errorf("auto purchase must spend treasury: treasury=%v", ca.Treasury)
	}

	// Без денег автозакупка не работает.
	setRes(ca, "wheat", 10)
	ca.Treasury = 0
	e.processMarketOrders()
	if got := resourceQuantity(ca, "wheat"); got != 10 {
		t.Errorf("broke country must not auto-buy: stock=%v", got)
	}
}

func TestTradeRoutesLifecycle(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	c := thirdID(e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	e.PlayerCountry = a
	e.Wars = nil
	ca.Allies, cb.Allies, ca.TradePartners, cb.TradePartners = nil, nil, nil, nil
	ca.Truces, cb.Truces = nil, nil
	ca.Era, cb.Era = EraStone, EraStone

	// Без торгового договора путь не открыть.
	setRes(ca, "wheat", 3000)
	setRes(cb, "wheat", 0)
	if _, err := e.CreateTradeRoute(a, b, "wheat"); err == nil {
		t.Fatal("route without trade agreement must fail")
	}
	e.setRelation(a, b, 60)
	if err := e.ProposeTrade(a, b); err != nil {
		t.Fatalf("ProposeTrade: %v", err)
	}
	if got := e.TradeRouteCap(a); got != 2 {
		t.Fatalf("stone age route cap = %d, want 2", got)
	}

	ca.Treasury, cb.Treasury = 100, 20000
	route, err := e.CreateTradeRoute(a, b, "wheat")
	if err != nil {
		t.Fatalf("CreateTradeRoute: %v", err)
	}
	if route.From != a || route.To != b || route.Owner != a {
		t.Fatalf("unexpected route direction/owner: %+v", route)
	}
	if _, err := e.CreateTradeRoute(a, b, "wheat"); err == nil {
		t.Error("duplicate route must fail")
	}
	// Второй путь по другому товару, третий упирается в лимит.
	setRes(ca, "wood", 3000)
	setRes(cb, "wood", 0)
	if _, err := e.CreateTradeRoute(a, b, "wood"); err != nil {
		t.Fatalf("second route: %v", err)
	}
	setRes(ca, "iron", 3000)
	setRes(cb, "iron", 0)
	if _, err := e.CreateTradeRoute(a, b, "iron"); err == nil {
		t.Error("route over capacity must fail")
	}
	if _, err := e.CreateTradeRoute(a, b, "nope"); err == nil {
		t.Error("unknown good route must fail")
	}

	beforeA, beforeB := resourceQuantity(ca, "wheat"), resourceQuantity(cb, "wheat")
	treasA, treasB := ca.Treasury, cb.Treasury
	for i := 0; i < 12; i++ {
		e.processTradeRoutes()
	}
	if got := resourceQuantity(ca, "wheat"); got >= beforeA {
		t.Errorf("exporter must ship wheat: %v -> %v", beforeA, got)
	}
	if got := resourceQuantity(cb, "wheat"); got <= beforeB {
		t.Errorf("importer must receive wheat: %v -> %v", beforeB, got)
	}
	if ca.Treasury <= treasA || cb.Treasury >= treasB {
		t.Errorf("route must move money: exporter %v->%v, importer %v->%v", treasA, ca.Treasury, treasB, cb.Treasury)
	}
	if route.Days != 12 || route.Volume <= 0 || route.LastQty <= 0 {
		t.Errorf("route did not operate for 12 days: %+v", route)
	}
	// Специализированный экспортёр везёт заметный поток, а не 0.5 ед./день.
	if route.LastQty < 10 {
		t.Errorf("route flow too small for a specialized exporter: %+v", route)
	}
	if want := e.PriceOf("wheat") * RoutePriceFactor; math.Abs(route.LastPrice-want) > 1e-9 {
		t.Errorf("route price = %v, want %v", route.LastPrice, want)
	}

	// Чужой не может закрыть путь, участник может.
	if err := e.CancelTradeRoute(c, route.ID); err == nil {
		t.Error("unrelated country must not cancel route")
	}
	if err := e.CancelTradeRoute(a, route.ID); err != nil {
		t.Fatalf("CancelTradeRoute: %v", err)
	}
	for _, r := range e.TradeRoutes {
		if r.ID == route.ID {
			t.Error("cancelled route still exists")
		}
	}

	// Война закрывает путь и рвёт договор.
	if _, err := e.CreateTradeRoute(a, b, "wheat"); err != nil {
		t.Fatalf("reopen route: %v", err)
	}
	if err := e.DeclareWar(b, a); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	routesBefore := len(e.TradeRoutes)
	e.processTradeRoutes()
	if len(e.TradeRoutes) >= routesBefore {
		t.Errorf("war must close trade routes: before=%d after=%d", routesBefore, len(e.TradeRoutes))
	}
}

func TestAIRouteAndMarketTickDeterminism(t *testing.T) {
	// ИИ открывает путь, когда у него избыток, а у партнёра дефицит.
	e := newTestEngine(t)
	x, y := adjacentPair(t, e)
	cx, cy := e.Countries[x], e.Countries[y]
	neutralModifiers(cx)
	neutralModifiers(cy)
	e.PlayerCountry = "NOPE" // игрока нет, но ИИ-рынок и маршруты работают
	e.Wars = nil
	cx.Allies, cy.Allies, cx.TradePartners, cy.TradePartners = nil, nil, nil, nil
	cx.Truces, cy.Truces = nil, nil
	e.setRelation(x, y, 60)
	if err := e.ProposeTrade(x, y); err != nil {
		t.Fatalf("ProposeTrade: %v", err)
	}
	setRes(cx, "wheat", 5000)
	setRes(cy, "wheat", 0)
	cy.Treasury = 2000
	e.aiTradeRoutes(cx)
	if len(e.TradeRoutes) != 1 {
		t.Fatalf("AI must open a trade route, got %d", len(e.TradeRoutes))
	}
	r := e.TradeRoutes[0]
	if r.From != x || r.To != y || r.Owner != x || r.Good != "wheat" {
		t.Errorf("unexpected AI route: %+v", r)
	}

	// Полный тик: рынок живой (объёмы, сделки, движение цен) и детерминированный.
	mk := func() *Engine {
		eng := NewEngine(42)
		eng.EventsByEra = map[Era][]RandomEvent{}
		eng.PlayerCountry = firstID(eng)
		for i := 0; i < 25; i++ {
			eng.Tick()
		}
		return eng
	}
	e1 := mk()
	e2 := mk()

	traded := 0.0
	for _, good := range Goods() {
		if st := e1.Market[good.ID]; st != nil {
			traded += st.BuyVolume + st.SellVolume + st.RouteVolume
		}
	}
	if traded <= 0 {
		t.Error("market must see constant buying and selling during ticks")
	}
	if len(e1.TradeDeals) == 0 {
		t.Error("deals feed must not be empty after ticks")
	}
	priceMoved := false
	for _, good := range Goods() {
		if !almostEqualEps(e1.PriceOf(good.ID), good.Price, 1e-9) {
			priceMoved = true
		}
		if !almostEqualEps(e1.PriceOf(good.ID), e2.PriceOf(good.ID), 1e-9) {
			t.Fatalf("market is not deterministic: %s %v vs %v", good.ID, e1.PriceOf(good.ID), e2.PriceOf(good.ID))
		}
	}
	if !priceMoved {
		t.Error("prices must move during ticks")
	}
	if len(e1.TradeRoutes) != len(e2.TradeRoutes) {
		t.Errorf("routes are not deterministic: %d vs %d", len(e1.TradeRoutes), len(e2.TradeRoutes))
	}
	if len(e1.TradeDeals) != len(e2.TradeDeals) {
		t.Errorf("deals are not deterministic: %d vs %d", len(e1.TradeDeals), len(e2.TradeDeals))
	}
	for _, id := range e1.CountryIDs() {
		c1, c2 := e1.Countries[id], e2.Countries[id]
		if !almostEqualEps(c1.Treasury, c2.Treasury, 1e-6) {
			t.Errorf("treasury of %s not deterministic: %v vs %v", id, c1.Treasury, c2.Treasury)
		}
		if !almostEqualEps(resourceQuantity(c1, "wheat"), resourceQuantity(c2, "wheat"), 1e-6) {
			t.Errorf("wheat of %s not deterministic: %v vs %v", id, resourceQuantity(c1, "wheat"), resourceQuantity(c2, "wheat"))
		}
	}
}
