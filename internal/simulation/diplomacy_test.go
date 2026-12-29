package simulation

import (
	"math"
	"testing"
)

func findTribeTile(e *Engine, countryID string, minAtt, maxAtt int) *Tile {
	for _, tile := range e.World.Tiles {
		if tile.Tribe == nil {
			continue
		}
		att := tile.Tribe.Attitude[countryID]
		if att >= minAtt && att <= maxAtt {
			return tile
		}
	}
	return nil
}

func smallestTribeTile(e *Engine) *Tile {
	var best *Tile
	for _, tile := range e.World.Tiles {
		if tile.Tribe == nil {
			continue
		}
		if best == nil || tile.Tribe.Population < best.Tribe.Population {
			best = tile
		}
	}
	return best
}

func countTribes(e *Engine) int {
	return len(e.World.Tribes())
}

func TestGiftIncreasesAttitudeAndCostsWheat(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	tile := smallestTribeTile(e)
	if tile == nil {
		t.Fatal("no tribes in world")
	}
	tribe := tile.Tribe
	country := e.Countries[firstID(e)]
	tribe.Attitude[firstID(e)] = 0
	country.Resources["wheat"].Quantity = 500

	cost := GiftCost(tribe)
	if cost < 20 {
		t.Fatalf("gift cost %v is too low", cost)
	}
	if err := e.GiftTribe(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("GiftTribe: %v", err)
	}
	if got := tribe.Attitude[firstID(e)]; got != GiftAttitudeGain {
		t.Errorf("attitude = %d, want %d", got, GiftAttitudeGain)
	}
	if got, want := country.Resources["wheat"].Quantity, 500-cost; math.Abs(got-want) > 1e-9 {
		t.Errorf("wheat = %v, want %v", got, want)
	}
	// Подарок другому племени не должен менять это отношение.
	if err := e.GiftTribe(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("second gift: %v", err)
	}
	if got := tribe.Attitude[firstID(e)]; got != 2*GiftAttitudeGain {
		t.Errorf("attitude after second gift = %d, want %d", got, 2*GiftAttitudeGain)
	}
}

func TestGiftNotEnoughWheat(t *testing.T) {
	e := NewEngine(42)
	tile := smallestTribeTile(e)
	tribe := tile.Tribe
	tribe.Attitude[firstID(e)] = 10
	e.Countries[firstID(e)].Resources["wheat"].Quantity = 0

	err := e.GiftTribe(firstID(e), tile.Q, tile.R)
	if err == nil {
		t.Fatal("expected error when there is no wheat for a gift")
	}
	if got := tribe.Attitude[firstID(e)]; got != 10 {
		t.Errorf("attitude changed without payment: %d", got)
	}
}

func TestGiftRespectsMaxAttitude(t *testing.T) {
	e := NewEngine(42)
	tile := smallestTribeTile(e)
	tribe := tile.Tribe
	e.Countries[firstID(e)].Resources["wheat"].Quantity = 1000

	tribe.Attitude[firstID(e)] = MaxAttitude
	if err := e.GiftTribe(firstID(e), tile.Q, tile.R); err == nil {
		t.Error("expected error when attitude is already max")
	}

	tribe.Attitude[firstID(e)] = MaxAttitude - 5
	if err := e.GiftTribe(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("GiftTribe near max: %v", err)
	}
	if got := tribe.Attitude[firstID(e)]; got != MaxAttitude {
		t.Errorf("attitude = %d, want clamped %d", got, MaxAttitude)
	}
	if got := e.Countries[firstID(e)].Resources["wheat"].Quantity; got != 1000-GiftCost(tribe) {
		t.Errorf("wheat = %v, want %v", got, 1000-GiftCost(tribe))
	}
}

func TestGiftRejectsInvalidTargets(t *testing.T) {
	e := NewEngine(42)
	owned := e.World.TilesByOwner(firstID(e))[0]
	if err := e.GiftTribe(firstID(e), owned.Q, owned.R); err == nil {
		t.Error("expected error for own tile")
	}
	if err := e.GiftTribe(firstID(e), 999, 999); err == nil {
		t.Error("expected error for missing tile")
	}
	if err := e.GiftTribe("XXX", owned.Q, owned.R); err == nil {
		t.Error("expected error for unknown country")
	}
}

func TestSignTradeRules(t *testing.T) {
	e := NewEngine(42)
	tile := smallestTribeTile(e)
	tribe := tile.Tribe

	tribe.Attitude[firstID(e)] = -5
	if err := e.SignTrade(firstID(e), tile.Q, tile.R); err == nil {
		t.Error("expected error when attitude is negative")
	}

	tribe.Attitude[firstID(e)] = 0
	if err := e.SignTrade(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("SignTrade: %v", err)
	}
	if !tribe.Trade[firstID(e)] {
		t.Error("trade flag is not set")
	}
	// Повторный договор с тем же племенем запрещён.
	if err := e.SignTrade(firstID(e), tile.Q, tile.R); err == nil {
		t.Error("expected error for duplicate trade agreement")
	}
	// Другая страна может заключить свой договор.
	tribe.Attitude[secondID(e)] = 10
	if err := e.SignTrade(secondID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("SignTrade USA: %v", err)
	}
}

func TestTradeIncomeAndAttitudeGrowth(t *testing.T) {
	e := NewEngine(42)
	tile := smallestTribeTile(e)
	tribe := tile.Tribe
	tribe.Attitude[firstID(e)] = 10
	if err := e.SignTrade(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("SignTrade: %v", err)
	}
	country := e.Countries[firstID(e)]
	neutralModifiers(country)

	before := map[string]float64{}
	for key := range tile.Yield {
		before[key] = resourceQuantity(country, key)
	}

	// Тик не кратен TradeTickInterval: только доход, отношение не растёт.
	e.Time = 1
	e.processTrade()
	for key, amount := range tile.Yield {
		got := resourceQuantity(country, key) - before[key]
		if math.Abs(got-amount) > 1e-9 {
			t.Errorf("%s: trade income %v, want %v", key, got, amount)
		}
	}
	if got := tribe.Attitude[firstID(e)]; got != 10 {
		t.Errorf("attitude = %d, want unchanged 10", got)
	}

	// Тик кратен TradeTickInterval: отношение +1.
	e.Time = TradeTickInterval
	e.processTrade()
	if got := tribe.Attitude[firstID(e)]; got != 11 {
		t.Errorf("attitude = %d, want 11", got)
	}

	// Выше TradeAttitudeCap торговля отношение не поднимает.
	tribe.Attitude[firstID(e)] = TradeAttitudeCap
	e.Time = 2 * TradeTickInterval
	e.processTrade()
	if got := tribe.Attitude[firstID(e)]; got != TradeAttitudeCap {
		t.Errorf("attitude = %d, want capped at %d", got, TradeAttitudeCap)
	}
}

func TestTradeBreaksOnHostileAttitude(t *testing.T) {
	e := NewEngine(42)
	tile := smallestTribeTile(e)
	tribe := tile.Tribe
	tribe.Attitude[firstID(e)] = 10
	if err := e.SignTrade(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("SignTrade: %v", err)
	}
	tribe.Attitude[firstID(e)] = TradeBreakAttitude - 1

	country := e.Countries[firstID(e)]
	before := resourceQuantity(country, "wood")
	e.Time = 1
	e.processTrade()

	if tribe.Trade[firstID(e)] {
		t.Error("trade agreement must be cancelled for hostile attitude")
	}
	if got := resourceQuantity(country, "wood"); got != before {
		t.Errorf("hostile tribe still traded: wood %v -> %v", before, got)
	}
}

func TestJoinTribeRules(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	tile := smallestTribeTile(e)
	tribe := tile.Tribe
	tribe.Gift = "" // без дара племени, чтобы не менять бонусы страны
	tribePop := tribe.Population
	country := e.Countries[firstID(e)]
	neutralModifiers(country)
	popBefore := country.Population
	tribesBefore := countTribes(e)

	tribe.Attitude[firstID(e)] = JoinMinAttitude - 1
	if err := e.JoinTribe(firstID(e), tile.Q, tile.R); err == nil {
		t.Fatal("expected error when attitude is below threshold")
	}
	if tile.Owner != "" || tile.Tribe == nil {
		t.Fatal("tile changed after rejected join")
	}

	tribe.Attitude[firstID(e)] = JoinMinAttitude
	if err := e.JoinTribe(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("JoinTribe: %v", err)
	}
	if tile.Owner != firstID(e) {
		t.Errorf("tile owner = %q, want RUS", tile.Owner)
	}
	if tile.Tribe != nil {
		t.Error("tile still has a tribe after joining")
	}
	if tile.Population != tribePop {
		t.Errorf("tile population = %d, want %d", tile.Population, tribePop)
	}
	if country.Population != popBefore+tribePop {
		t.Errorf("country population = %d, want %d", country.Population, popBefore+tribePop)
	}
	if countTribes(e) != tribesBefore-1 {
		t.Errorf("tribes count = %d, want %d", countTribes(e), tribesBefore-1)
	}

	// Повторное присоединение уже невозможно.
	if err := e.JoinTribe(firstID(e), tile.Q, tile.R); err == nil {
		t.Error("expected error when joining an already owned tile")
	}

	// Бывший гекс племени теперь приносит доход стране как обычный гекс.
	before := map[string]float64{}
	want := map[string]float64{}
	weather := e.WeatherCells()
	for _, owned := range e.World.TilesByOwner(firstID(e)) {
		factor := weatherMultiplier(weather, owned.Q, owned.R)
		if owned.Landmark != "" {
			factor *= 1.1
		}
		if owned.Terrain == TerrainSea {
			continue
		}
		factor *= e.logisticsMultiplier(country, owned)
		for key, amount := range owned.Yield {
			want[key] += amount * factor
		}
	}
	for key := range want {
		before[key] = resourceQuantity(country, key)
	}
	e.applyTileYields(country)
	for key, amount := range want {
		if got := resourceQuantity(country, key) - before[key]; math.Abs(got-amount) > 1e-9 {
			t.Errorf("%s: owned tile yield %v, want %v", key, got, amount)
		}
	}
}

func TestBuyoutTribeRules(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	tile := smallestTribeTile(e)
	tribe := tile.Tribe
	country := e.Countries[firstID(e)]
	tribe.Attitude[firstID(e)] = 50

	wheatCost, ironCost := BuyoutCost(tribe)
	country.Resources["wheat"].Quantity = 1000
	country.Resources["iron"].Quantity = 500

	// Без торгового договора выкуп невозможен.
	if err := e.BuyoutTribe(firstID(e), tile.Q, tile.R); err == nil {
		t.Fatal("expected error without trade agreement")
	}

	if err := e.SignTrade(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("SignTrade: %v", err)
	}

	// Низкое отношение — отказ.
	tribe.Attitude[firstID(e)] = BuyoutMinAttitude - 1
	if err := e.BuyoutTribe(firstID(e), tile.Q, tile.R); err == nil {
		t.Fatal("expected error when attitude is below buyout threshold")
	}
	tribe.Attitude[firstID(e)] = BuyoutMinAttitude

	// Не хватает железа — отказ и ничего не списывается.
	country.Resources["iron"].Quantity = ironCost - 1
	if err := e.BuyoutTribe(firstID(e), tile.Q, tile.R); err == nil {
		t.Fatal("expected error when iron is insufficient")
	}
	if got := country.Resources["wheat"].Quantity; got != 1000 {
		t.Errorf("wheat was spent on failed buyout: %v", got)
	}
	if tile.Tribe == nil {
		t.Fatal("tile lost its tribe after failed buyout")
	}

	country.Resources["iron"].Quantity = 500
	popBefore := country.Population
	if err := e.BuyoutTribe(firstID(e), tile.Q, tile.R); err != nil {
		t.Fatalf("BuyoutTribe: %v", err)
	}
	if tile.Owner != firstID(e) || tile.Tribe != nil {
		t.Errorf("tile was not annexed: owner=%q tribe=%v", tile.Owner, tile.Tribe)
	}
	if country.Population != popBefore+tribe.Population {
		t.Errorf("population = %d, want %d", country.Population, popBefore+tribe.Population)
	}
	if got, want := country.Resources["wheat"].Quantity, 1000-wheatCost; math.Abs(got-want) > 1e-9 {
		t.Errorf("wheat = %v, want %v", got, want)
	}
	if got, want := country.Resources["iron"].Quantity, 500-ironCost; math.Abs(got-want) > 1e-9 {
		t.Errorf("iron = %v, want %v", got, want)
	}
}

func TestTickIncludesTradeIncome(t *testing.T) {
	// Два одинаковых мира: в одном заключён торговый договор, в другом нет.
	// После тика разница в складе страны должна равняться доходу гекса.
	withTrade := NewEngine(42)
	withoutTrade := NewEngine(42)
	withTrade.EventsByEra = map[Era][]RandomEvent{}
	withoutTrade.EventsByEra = map[Era][]RandomEvent{}

	id := firstID(withTrade)
	neutralModifiers(withTrade.Countries[id])
	neutralModifiers(withoutTrade.Countries[id])
	tile := smallestTribeTile(withTrade)
	tile.Tribe.Attitude[id] = 10
	if err := withTrade.SignTrade(id, tile.Q, tile.R); err != nil {
		t.Fatalf("SignTrade: %v", err)
	}

	withTrade.Tick()
	withoutTrade.Tick()

	a := withTrade.Countries[id]
	b := withoutTrade.Countries[id]
	for key, amount := range tile.Yield {
		diff := resourceQuantity(a, key) - resourceQuantity(b, key)
		if math.Abs(diff-amount) > 1e-9 {
			t.Errorf("%s: tick trade difference %v, want %v", key, diff, amount)
		}
	}
}
