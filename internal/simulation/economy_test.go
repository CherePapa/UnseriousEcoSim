package simulation

import (
	"strings"
	"testing"
)

func fillResources(c *Country, amount float64) {
	for _, b := range Buildings() {
		for key := range b.Cost {
			if _, ok := c.Resources[key]; !ok {
				addResource(c, key, amount)
			}
		}
	}
	for _, res := range c.Resources {
		res.Quantity = amount
	}
}

func TestTileBuildingSlotsLimit(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Era = EraStone
	c.Treasury = 100000
	fillResources(c, 100000)
	tile := e.CapitalTile(c)
	if tile == nil {
		t.Fatal("no capital tile")
	}
	tile.City = 0
	slots := BuildingSlots(tile, c.Era)
	if slots != BaseBuildingSlots {
		t.Fatalf("stone age empty tile slots = %d, want %d", slots, BaseBuildingSlots)
	}
	// Занимаем все места реальными постройками.
	tile.Buildings = nil
	tile.Buildings = append(tile.Buildings, "farm")
	avail := []string{}
	for _, b := range Buildings() {
		if b.Level == 1 && BuildingAvailable(b, c.Era) && b.ID != "port" && b.ID != "farm" {
			avail = append(avail, b.ID)
		}
	}
	for i := 0; len(tile.Buildings) < slots && i < len(avail); i++ {
		tile.Buildings = append(tile.Buildings, avail[i])
	}
	if len(tile.Buildings) < slots {
		t.Fatalf("could not fill tile: %d/%d", len(tile.Buildings), slots)
	}
	extra := ""
	for _, bid := range avail {
		if !containsString(tile.Buildings, bid) {
			extra = bid
			break
		}
	}
	if extra == "" {
		t.Skip("no free building id to test the limit")
	}
	err := e.QueueBuilding(id, tile.Q, tile.R, extra)
	if err == nil || !strings.Contains(err.Error(), "мест под застройку") {
		t.Fatalf("full tile must reject a new building, got err=%v", err)
	}
	// Улучшение место не занимает: farm → farm_ii можно ставить и на полном гексе.
	c.Era = EraBronze
	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm_ii"); err != nil {
		t.Fatalf("upgrade on full tile must be allowed: %v", err)
	}
	// Заказ в очереди тоже занимает место: при пустой очереди проверим usage.
	c.Construction = nil
	tile.Buildings = []string{"farm"}
	for len(tile.Buildings) < slots {
		tile.Buildings = append(tile.Buildings, avail[0])
	}
	c.Construction = append(c.Construction, ConstructionOrder{TileQ: tile.Q, TileR: tile.R, Building: extra, DaysLeft: 3})
	if got := e.TileSlotUsage(c, tile); got <= slots {
		t.Errorf("queued building must count toward slots: usage=%d slots=%d", got, slots)
	}
	// Город и эпоха добавляют мест.
	if got := BuildingSlots(&Tile{City: 2}, EraEarlyModern); got <= slots {
		t.Errorf("big city in later era must have more slots: %d <= %d", got, slots)
	}
	if got := BuildingSlots(&Tile{City: 3}, EraIndustrial); got > MaxBuildingSlots {
		t.Errorf("slots = %d exceed max %d", got, MaxBuildingSlots)
	}
}

func TestAdministrationCostAndDeduction(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Treasury = 100
	cost := e.AdministrationCost(c)
	if cost <= 0 {
		t.Fatalf("administration cost must be positive, got %v", cost)
	}
	// Без выбранного игрока (старые тесты экономики) содержание не списывается.
	e.PlayerCountry = ""
	e.processAdministration(c)
	if c.Treasury != 100 {
		t.Errorf("administration must be off without player: treasury=%v", c.Treasury)
	}
	e.PlayerCountry = id
	e.processAdministration(c)
	if !almostEqualEps(c.Treasury, 100-cost, 1e-6) {
		t.Errorf("treasury after administration = %v, want %v", c.Treasury, 100-cost)
	}
	// Казна не уходит в минус.
	c.Treasury = 0
	e.processAdministration(c)
	if c.Treasury < 0 {
		t.Errorf("treasury must not go negative: %v", c.Treasury)
	}
	// Содержание растёт с эпохой.
	stoneCost := cost
	c.Era = EraIndustrial
	if got := e.AdministrationCost(c); got <= stoneCost {
		t.Errorf("industrial administration cost %v must exceed stone age %v", got, stoneCost)
	}
	// Содержание армии считается по полкам.
	c.Treasury = 10000
	e.RaiseArmy(id)
	if got := e.ArmyUpkeepCost(c); got <= 0 {
		t.Errorf("army upkeep must be positive after raising an army, got %v", got)
	}
}

func TestWorldMarketCapacityCapsSales(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	e.PlayerCountry = ids[0]
	for _, id := range ids {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		neutralModifiers(c)
		c.Treasury = 1000
		for _, g := range Goods() {
			c.AutoTrade[g.ID] = g.ID == "wheat"
		}
		setRes(c, "wheat", 5000)
	}
	e.processMarketOrders()
	st := e.Market["wheat"]
	if st == nil {
		t.Fatal("no market state for wheat")
	}
	capVol := WorldMarketCapacity("wheat")
	if st.WorldSold > capVol+1e-6 {
		t.Errorf("world market bought %v, daily capacity is %v", st.WorldSold, capVol)
	}
	if st.WorldSold <= 0 {
		t.Errorf("world market must buy at least something, got %v", st.WorldSold)
	}
	if st.SellVolume <= capVol*5 {
		t.Fatalf("test setup: sell orders %v should greatly exceed capacity %v", st.SellVolume, capVol)
	}
	// Покупателей нет (у всех избыток), поэтому оборот пшеницы — ровно то, что
	// заплатил конечный внешний рынок, и он не превышает дневную ёмкость.
	paid := st.WorldSold * e.PriceOf("wheat") * MarketSellSpread
	if st.Matched > 1e-9 || st.WorldBought > 1e-9 {
		t.Fatalf("test setup: expected no direct deals or world purchases, got matched=%v worldBought=%v", st.Matched, st.WorldBought)
	}
	if st.TradeValue > paid+1e-5 {
		t.Errorf("wheat trade value %v exceeds external market payment %v", st.TradeValue, paid)
	}
}

func TestModerateGlutStaysAbovePriceFloor(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	ids := e.CountryIDs()
	ref := goodReferenceStock("wheat")
	worldRef := ref * float64(len(ids)) * 0.65
	// Умеренный переизбыток: суммарно в 4 раза больше мирового эталона,
	// и все страны наперебой предлагают пшеницу.
	per := worldRef * 4 / float64(len(ids))
	for _, id := range ids {
		setRes(e.Countries[id], "wheat", per)
	}
	e.Market["wheat"] = &MarketState{Pressure: -1.5}
	for i := 0; i < 200; i++ {
		e.processMarket()
	}
	price, base := e.PriceOf("wheat"), ResourcePrice("wheat")
	if price <= base*marketMinFactor+1e-6 {
		t.Errorf("moderate glut must not pin price to the floor: price=%v floor=%v", price, base*marketMinFactor)
	}
	if price >= base {
		t.Errorf("glut price must be below base: %v >= %v", price, base)
	}
	// Дефицит при этом поднимает цену к потолку, а не топчется у базы.
	for _, id := range ids {
		setRes(e.Countries[id], "wheat", 0)
	}
	e.Market["wheat"] = &MarketState{Pressure: 1.5}
	for i := 0; i < 200; i++ {
		e.processMarket()
	}
	if price = e.PriceOf("wheat"); price <= base*2 {
		t.Errorf("shortage with demand pressure must push price high: %v", price)
	}
}

func TestTaxRatesAndBudget(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	if got := e.TaxRateOf(c).ID; got != TaxNormal {
		t.Fatalf("default tax rate = %q, want normal", got)
	}
	e.PlayerCountry = id
	if err := e.SetTaxRate(id, string(TaxDraconian)); err != nil {
		t.Fatalf("SetTaxRate draconian: %v", err)
	}
	if c.TaxCooldown != TaxChangeCooldownDays {
		t.Errorf("tax cooldown = %d, want %d", c.TaxCooldown, TaxChangeCooldownDays)
	}
	if err := e.SetTaxRate(id, string(TaxLow)); err == nil {
		t.Error("cooldown must prevent immediate tax change")
	}
	// Подушная подать и городской налог растут со ставкой.
	c.TaxRate = string(TaxNormal)
	normalPoll := e.PollTaxDaily(c)
	c.TaxRate = string(TaxDraconian)
	dracPoll := e.PollTaxDaily(c)
	if dracPoll <= normalPoll*1.5 {
		t.Errorf("draconian poll tax %v must be much higher than normal %v", dracPoll, normalPoll)
	}
	// processTaxation собирает подушную подать, тикает корейм и бьёт по
	// лояльности сословий раз в 15 дней.
	c.TaxRate = string(TaxHigh)
	c.TaxCooldown = 3
	c.Treasury = 0
	c.Estates = initialEstateStates()
	e.Time = TaxLoyaltyInterval
	byID := map[string]float64{}
	for _, st := range c.Estates {
		st.Loyalty = 60
		byID[st.ID] = st.Loyalty
	}
	e.processTaxation(c)
	if c.Treasury <= 0 {
		t.Error("poll tax must add treasury in live game")
	}
	if c.TaxCooldown != 2 {
		t.Errorf("tax cooldown = %d, want 2", c.TaxCooldown)
	}
	dropped := false
	for _, st := range c.Estates {
		if st.Loyalty < byID[st.ID] {
			dropped = true
		}
	}
	if !dropped {
		t.Error("high tax must lower estate loyalty on loyalty interval")
	}
	// Без выбранного игрока налоги не меняют старую экономику.
	e.PlayerCountry = ""
	c.Treasury = 0
	c.TaxCooldown = 5
	e.processTaxation(c)
	if c.Treasury != 0 || c.TaxCooldown != 5 {
		t.Errorf("taxation must be off without player: treasury=%v cooldown=%d", c.Treasury, c.TaxCooldown)
	}
}

func TestUrbanRawConsumption(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Era = EraIndustrial
	neutralModifiers(c)
	tile := ownedTile(e, id)
	if tile == nil {
		t.Fatal("no owned tile")
	}
	tile.Population = 10000
	tile.City = 3
	for _, key := range []string{"wood", "coal", "tools", "iron"} {
		setRes(c, key, 500)
	}
	before := map[string]float64{}
	for _, key := range []string{"wood", "coal", "tools", "iron"} {
		before[key] = resourceQuantity(c, key)
	}
	e.processCities(c)
	for _, key := range []string{"wood", "coal", "tools", "iron"} {
		if got := resourceQuantity(c, key); got >= before[key] {
			t.Errorf("cities must consume %s: %v -> %v", key, before[key], got)
		}
	}
	// Без запаса потребление не уводит склад в минус.
	setRes(c, "wood", 0)
	e.processCities(c)
	if got := resourceQuantity(c, "wood"); got < 0 {
		t.Errorf("wood stock must not go negative: %v", got)
	}
}

func TestConstructionTreasuryCost(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	tile := ownedTile(e, id)
	if tile == nil {
		t.Fatal("no owned tile")
	}
	farm, ok := LookupBuilding("farm")
	if !ok {
		t.Fatal("farm building missing")
	}
	if got := e.ConstructionTreasuryCost(farm); got != 0 {
		t.Errorf("without player treasury cost must be 0, got %v", got)
	}
	e.PlayerCountry = id
	c.Era = EraStone
	neutralModifiers(c)
	fillResources(c, 100000)
	tile.Buildings = nil
	tile.City = 0
	c.Construction = nil
	cost := e.ConstructionTreasuryCost(farm)
	if cost <= 0 {
		t.Fatal("with player treasury cost must be positive")
	}
	c.Treasury = cost + 10
	start := c.Treasury
	if err := e.QueueBuilding(id, tile.Q, tile.R, "farm"); err != nil {
		t.Fatalf("QueueBuilding: %v", err)
	}
	if !almostEqualEps(c.Treasury, start-cost, 1e-6) {
		t.Errorf("treasury after build = %v, want %v", c.Treasury, start-cost)
	}
	// Не хватает казны — отказ, ресурсы не списываются.
	c.Construction = nil
	tile.Buildings = nil
	c.Treasury = cost - 1
	wheatBefore := resourceQuantity(c, "wheat")
	if err := e.QueueBuilding(id, tile.Q, tile.R, "farm"); err == nil {
		t.Error("building must fail when treasury cannot pay contractors")
	}
	if resourceQuantity(c, "wheat") != wheatBefore {
		t.Error("resources must not be spent on a failed queue")
	}
	// Улучшение тоже стоит казны.
	c.Era = EraBronze
	tile.Buildings = []string{"farm"}
	c.Construction = nil
	c.Treasury = 10000
	up, ok := LookupBuilding("farm_ii")
	if !ok {
		t.Skip("farm_ii missing")
	}
	upCost := e.ConstructionTreasuryCost(up)
	start = c.Treasury
	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm_ii"); err != nil {
		t.Fatalf("QueueUpgrade: %v", err)
	}
	if !almostEqualEps(c.Treasury, start-upCost, 1e-6) {
		t.Errorf("treasury after upgrade = %v, want %v", c.Treasury, start-upCost)
	}
}

func TestAIEraGateStaggersAndArchetypes(t *testing.T) {
	e := newTestEngine(t)
	seen := map[int]bool{}
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		stagger := eraGateFor(c) - eraAnchorTechGate(c.Era)
		if stagger < 0 || stagger > 12 {
			t.Fatalf("stagger %d out of range for %s", stagger, id)
		}
		seen[stagger] = true
	}
	if len(seen) < 4 {
		t.Errorf("expected AI era gates to differ between countries, got %v", seen)
	}
	// Стили исследования различаются: часть стран «книжные», часть «ремесленные».
	styles := map[bool]bool{}
	for _, id := range e.CountryIDs() {
		styles[aiPrefersAnchors(id)] = true
	}
	if len(styles) < 2 {
		t.Errorf("expected both AI research styles to occur in the world, got %v", styles)
	}
	if got := techBranch("b_farming_3"); got != "farming" {
		t.Errorf("techBranch(b_farming_3) = %q, want farming", got)
	}
	if got := techBranch("fire"); got != "" {
		t.Errorf("techBranch(anchor) = %q, want empty", got)
	}
	if br := archetypeBranches("Торговцы"); len(br) == 0 || br[0] != "trade" {
		t.Errorf("archetypeBranches(Торговцы) = %v, want trade first", br)
	}
	if br := archetypeBranches("Рудокопы"); len(br) == 0 || br[0] != "mining" {
		t.Errorf("archetypeBranches(Рудокопы) = %v, want mining first", br)
	}
}
