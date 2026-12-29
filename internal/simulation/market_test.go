package simulation

import (
	"math"
	"testing"
)

func TestMarketPricesInitializedAtBase(t *testing.T) {
	e := NewEngine(42)
	for _, good := range Goods() {
		if got := e.PriceOf(good.ID); !almostEqualEps(got, good.Price, 1e-9) {
			t.Errorf("%s: initial price %v, want base %v", good.ID, got, good.Price)
		}
	}
	if got, want := e.PriceOf("unknown_good"), ResourcePrice("unknown_good"); got != want {
		t.Errorf("unknown good price = %v, want %v", got, want)
	}
}

func TestMarketPriceMovesWithScarcity(t *testing.T) {
	// Дефицит: обнуляем пшеницу у всех стран → цена должна расти.
	scarce := NewEngine(42)
	scarce.EventsByEra = map[Era][]RandomEvent{}
	for _, id := range scarce.CountryIDs() {
		scarce.Countries[id].Resources["wheat"].Quantity = 0
	}
	before := scarce.PriceOf("wheat")
	scarce.processMarket()
	after := scarce.PriceOf("wheat")
	if after <= before {
		t.Errorf("scarce wheat price must rise: %v -> %v", before, after)
	}

	// Изобилие: огромный запас → цена должна падать.
	abundant := NewEngine(42)
	for _, id := range abundant.CountryIDs() {
		abundant.Countries[id].Resources["wheat"].Quantity = 100000
	}
	before = abundant.PriceOf("wheat")
	abundant.processMarket()
	after = abundant.PriceOf("wheat")
	if after >= before {
		t.Errorf("abundant wheat price must fall: %v -> %v", before, after)
	}
}

func TestMarketPriceStaysWithinBounds(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	base := ResourcePrice("wheat")
	for i := 0; i < 200; i++ {
		e.processMarket()
	}
	got := e.PriceOf("wheat")
	if got < base*marketMinFactor-1e-9 || got > base*marketMaxFactor+1e-9 {
		t.Errorf("wheat price %v is outside [%v, %v]", got, base*marketMinFactor, base*marketMaxFactor)
	}
	// Складские цены синхронизируются с рыночными.
	for _, id := range e.CountryIDs() {
		price := e.Countries[id].Resources["wheat"].Price
		if !almostEqualEps(price, got, 1e-9) {
			t.Errorf("%s: stored wheat price %v, want market price %v", id, price, got)
		}
	}
}

func TestMarketPricesChangeDuringTicks(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	for i := 0; i < 10; i++ {
		e.Tick()
	}
	changed := false
	for _, good := range Goods() {
		if !almostEqualEps(e.PriceOf(good.ID), good.Price, 1e-9) {
			changed = true
		}
	}
	if !changed {
		t.Error("prices must adjust after ticks")
	}
}

func TestSellAndBuyGood(t *testing.T) {
	e := NewEngine(42)
	id := firstID(e)
	c := e.Countries[id]
	c.Treasury = 0
	c.Resources["wheat"].Quantity = 100
	price := e.PriceOf("wheat")

	revenue, err := e.SellGood(id, "wheat", 10)
	if err != nil {
		t.Fatalf("SellGood: %v", err)
	}
	if want := 10 * price * MarketSellSpread; !almostEqualEps(revenue, want, 1e-9) {
		t.Errorf("revenue = %v, want %v", revenue, want)
	}
	if !almostEqualEps(c.Treasury, revenue, 1e-9) {
		t.Errorf("treasury = %v, want %v", c.Treasury, revenue)
	}
	if got := resourceQuantity(c, "wheat"); !almostEqualEps(got, 90, 1e-9) {
		t.Errorf("wheat after sale = %v, want 90", got)
	}

	// Покупка дороже рыночной цены.
	cost, err := e.BuyGood(id, "wheat", 5)
	if err != nil {
		t.Fatalf("BuyGood: %v", err)
	}
	if want := 5 * price * MarketBuySpread; !almostEqualEps(cost, want, 1e-9) {
		t.Errorf("cost = %v, want %v", cost, want)
	}
	if !almostEqualEps(c.Treasury, revenue-cost, 1e-9) {
		t.Errorf("treasury = %v, want %v", c.Treasury, revenue-cost)
	}
	if got := resourceQuantity(c, "wheat"); !almostEqualEps(got, 95, 1e-9) {
		t.Errorf("wheat after purchase = %v, want 95", got)
	}
}

func TestMarketErrors(t *testing.T) {
	e := NewEngine(42)
	id := firstID(e)
	c := e.Countries[id]
	c.Treasury = 0
	stockBefore := resourceQuantity(c, "wheat")

	if _, err := e.SellGood(id, "wheat", 0); err == nil {
		t.Error("sell amount 0 must fail")
	}
	if _, err := e.SellGood(id, "wheat", -5); err == nil {
		t.Error("negative sell amount must fail")
	}
	if _, err := e.SellGood(id, "wheat", math.NaN()); err == nil {
		t.Error("NaN amount must fail")
	}
	if _, err := e.BuyGood(id, "wheat", math.Inf(1)); err == nil {
		t.Error("Inf amount must fail")
	}
	if _, err := e.SellGood(id, "wheat", 1e9); err == nil {
		t.Error("selling more than stock must fail")
	}
	if _, err := e.SellGood("XXX", "wheat", 1); err == nil {
		t.Error("unknown country must fail")
	}
	if _, err := e.SellGood(id, "nope", 1); err == nil {
		t.Error("unknown good must fail")
	}
	if _, err := e.BuyGood(id, "wheat", 10); err == nil {
		t.Error("buying with empty treasury must fail")
	}
	if got := c.Treasury; got != 0 {
		t.Errorf("treasury changed on failed operations: %v", got)
	}
	if got := resourceQuantity(c, "wheat"); got != stockBefore {
		t.Errorf("stock changed on failed operations: %v, want %v", got, stockBefore)
	}
}

func TestGDPGrowsFromProduction(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}

	// Изолированная страна: только базовая добыча пшеницы (+10).
	c := &Country{
		GDP:       0,
		Resources: map[string]*Resource{"wheat": {Name: "Пшеница", Price: 10, Quantity: 100}},
	}
	e.updateCountry(c)
	if want := 10 * e.PriceOf("wheat"); !almostEqualEps(c.GDP, want, 1e-9) {
		t.Errorf("GDP from base production = %v, want %v", c.GDP, want)
	}

	// Постройка добавляет стоимость продукции в ВВП.
	e2 := NewEngine(42)
	e2.EventsByEra = map[Era][]RandomEvent{}
	id2 := firstID(e2)
	country := e2.Countries[id2]
	neutralModifiers(country)
	tile := ownedTile(e2, id2)
	tile.Buildings = []string{"farm"}
	before := country.GDP
	e2.processBuildings(country)
	if want := 5 * e2.PriceOf("wheat"); !almostEqualEps(country.GDP-before, want, 1e-9) {
		t.Errorf("GDP from farm = %v, want %v", country.GDP-before, want)
	}

	// Тик начисляет ВВП от всей добычи: он должен вырасти.
	e3 := NewEngine(42)
	e3.EventsByEra = map[Era][]RandomEvent{}
	id3 := secondID(e3)
	gdpBefore := e3.Countries[id3].GDP
	e3.Tick()
	if e3.Countries[id3].GDP <= gdpBefore {
		t.Errorf("GDP must grow after a tick: %v -> %v", gdpBefore, e3.Countries[id3].GDP)
	}
}
