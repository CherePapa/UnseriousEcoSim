package simulation

import (
	"math"
	"strings"
	"testing"
)

// ---------- 0.36 «Тыл и довольство» ----------

// TestBaseExtractionCutLive (0.36–0.37): в живой партии «бесплатная» добыча из
// воздуха обнулена (всё дают гексы и постройки), а без Soften — прежняя.
func TestBaseExtractionCutLive(t *testing.T) {
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	lc.Era = EraStone
	if got := legacy.production(lc)["wheat"]; got != 10 {
		t.Errorf("legacy stone wheat = %v, want 10", got)
	}
	lc.Era = EraBronze
	if got := legacy.production(lc)["wheat"]; got != 10 {
		t.Errorf("legacy bronze wheat = %v, want 10", got)
	}
	if got := legacy.production(lc)["iron"]; math.Abs(got-5*ironBonusBronze) > 1e-9 {
		t.Errorf("legacy bronze iron = %v, want %v", got, 5*ironBonusBronze)
	}

	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	for _, era := range []Era{EraStone, EraBronze, EraIndustrial} {
		c.Era = era
		prod := e.production(c)
		for _, key := range []string{"wheat", "iron", "coal", "oil", "tea"} {
			if got := prod[key]; got != 0 {
				t.Errorf("live era %v: air production %s = %v, want 0 (no GDP out of thin air)", era, key, got)
			}
		}
	}
}

// TestCityBuildingTaxBonusLive (0.36): каждое здание на гексе города даёт
// +5% к городскому налогу этого гекса (только в живой партии).
func TestCityBuildingTaxBonusLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Era = EraStone
	c.Treasury = 0
	for _, tl := range e.World.TilesByOwner(pid) {
		tl.Population = 100
		tl.City = 0
		tl.Buildings = nil
		tl.CitySpecialty = ""
		tl.CityProsperity = 50
	}
	tile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	if tile == nil {
		t.Fatal("capital tile missing")
	}
	tile.Population = 2000
	tile.City = 0
	tile.Buildings = nil
	tile.CitySpecialty = ""
	tile.CityProsperity = 50
	e.processCities(c)
	base := c.Treasury
	if base <= 0 {
		t.Fatalf("base city tax = %v, want > 0", base)
	}
	c.Treasury = 0
	tile.CityProsperity = 50
	tile.Buildings = []string{"logging", "farm"}
	e.processCities(c)
	withTwo := c.Treasury
	if math.Abs(withTwo-base*1.10) > 1e-6 {
		t.Errorf("city tax with 2 buildings = %v, want %v (base × 1.10)", withTwo, base*1.10)
	}

	// Без Soften бонуса нет.
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	lc.Era = EraStone
	lc.Treasury = 0
	for _, tl := range legacy.World.TilesByOwner(lc.ID) {
		tl.Population = 100
		tl.City = 0
		tl.Buildings = nil
		tl.CitySpecialty = ""
		tl.CityProsperity = 50
	}
	lt := legacy.World.TileAt(lc.CapitalQ, lc.CapitalR)
	if lt == nil {
		t.Fatal("legacy capital tile missing")
	}
	lt.Population = 2000
	lt.City = 0
	lt.Buildings = nil
	lt.CitySpecialty = ""
	legacy.processCities(lc)
	lb := lc.Treasury
	lc.Treasury = 0
	lt.Buildings = []string{"logging", "farm"}
	legacy.processCities(lc)
	if math.Abs(lc.Treasury-lb) > 1e-9 {
		t.Errorf("legacy city tax with buildings = %v, want %v (no bonus without Soften)", lc.Treasury, lb)
	}
}

// TestParallelConstructionLive (0.36): в живой партии идёт 1 + номер эпохи
// параллельных строек, заказ Совета строится отдельной линией; без Soften —
// по-прежнему один заказ за раз.
func TestParallelConstructionLive(t *testing.T) {
	// Без Soften: только первый заказ.
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	lt := ownedTile(legacy, lc.ID)
	lt.Buildings = nil
	lc.Construction = []ConstructionOrder{
		{TileQ: lt.Q, TileR: lt.R, Building: "logging", DaysLeft: 2},
		{TileQ: lt.Q, TileR: lt.R, Building: "farm", DaysLeft: 2},
	}
	legacy.processConstruction(lc)
	legacy.processConstruction(lc)
	if !containsString(lt.Buildings, "logging") {
		t.Fatalf("legacy: logging must be built after 2 days, got %v", lt.Buildings)
	}
	if containsString(lt.Buildings, "farm") {
		t.Errorf("legacy: farm must wait in queue, got %v", lt.Buildings)
	}
	if len(lc.Construction) != 1 || lc.Construction[0].Building != "farm" || lc.Construction[0].DaysLeft != 2 {
		t.Errorf("legacy queue after 2 days = %+v, want farm with 2 days left", lc.Construction)
	}

	// Живая партия: Античность → 3 площадки + 1 линия Совета.
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Era = EraAntiquity
	if got := e.ConstructionSites(c); got != 3 {
		t.Fatalf("ConstructionSites(Antiquity) = %d, want 3", got)
	}
	tile := ownedTile(e, pid)
	tile.Buildings = nil
	c.Construction = []ConstructionOrder{
		{TileQ: tile.Q, TileR: tile.R, Building: "quarry", DaysLeft: 2, Council: true},
		{TileQ: tile.Q, TileR: tile.R, Building: "logging", DaysLeft: 2},
		{TileQ: tile.Q, TileR: tile.R, Building: "farm", DaysLeft: 2},
		{TileQ: tile.Q, TileR: tile.R, Building: "ranch", DaysLeft: 2},
		{TileQ: tile.Q, TileR: tile.R, Building: "brewery", DaysLeft: 2},
	}
	e.processConstruction(c)
	e.processConstruction(c)
	// За 2 дня: заказ Совета (quarry) и три заказа страны (logging, farm, ranch).
	for _, want := range []string{"quarry", "logging", "farm", "ranch"} {
		if !containsString(tile.Buildings, want) {
			t.Errorf("live: %q must be built in 2 days, got %v", want, tile.Buildings)
		}
	}
	if containsString(tile.Buildings, "brewery") {
		t.Errorf("live: brewery (4th country order, 3 sites) must wait, got %v", tile.Buildings)
	}
	if len(c.Construction) != 1 || c.Construction[0].Building != "brewery" || c.Construction[0].DaysLeft != 2 {
		t.Fatalf("live queue after 2 days = %+v, want only brewery with 2 days left", c.Construction)
	}
	e.processConstruction(c)
	e.processConstruction(c)
	if !containsString(tile.Buildings, "brewery") {
		t.Errorf("live: brewery must be built after 2 more days, got %v", tile.Buildings)
	}

	// Петиция Совета в живой партии помечается как заказ Совета.
	c.Treasury = 10000
	setRes(c, "iron", 100)
	setRes(c, "wood", 100)
	if err := e.executeCouncilProposal(c, &CouncilProposal{Kind: CouncilProposalBuilding, Q: tile.Q, R: tile.R, TargetID: "pottery_works"}); err != nil {
		t.Fatalf("executeCouncilProposal: %v", err)
	}
	last := c.Construction[len(c.Construction)-1]
	if !last.Council || last.Building != "pottery_works" {
		t.Errorf("council building order = %+v, want Council=true pottery_works", last)
	}
	// А без Soften петиция идёт в общую очередь.
	legacy2 := newTestEngine(t)
	lc2 := legacy2.Countries[firstID(legacy2)]
	lt2 := ownedTile(legacy2, lc2.ID)
	lc2.Treasury = 10000
	setRes(lc2, "iron", 100)
	setRes(lc2, "wood", 100)
	if err := legacy2.executeCouncilProposal(lc2, &CouncilProposal{Kind: CouncilProposalBuilding, Q: lt2.Q, R: lt2.R, TargetID: "pottery_works"}); err != nil {
		t.Fatalf("legacy executeCouncilProposal: %v", err)
	}
	if lc2.Construction[len(lc2.Construction)-1].Council {
		t.Errorf("legacy council order must not be marked Council (no separate lane without Soften)")
	}
}

// TestArmySupplyLive (0.36): полки каждый день едят провиант, обмундирование
// и инструменты. Без снабжения — мораль −5/день, бой ×0.3 (0.37), найм и пополнение
// недоступны, после 5 дней — дезертирство. Без Soften — ничего не меняется.
func TestArmySupplyLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Era = EraStone
	c.Treasury = 1000
	c.Population = 50000
	// Убираем стартовое ополчение, чтобы у страны был ровно один тестовый полк.
	keptArmies := e.Armies[:0]
	for _, a := range e.Armies {
		if a != nil && a.Owner != pid {
			keptArmies = append(keptArmies, a)
		}
	}
	e.Armies = keptArmies
	e.addArmy(pid, "Тестовый полк", c.CapitalQ, c.CapitalR, ArmySize, 100)
	army := e.CountryArmies(pid)[0]
	if army == nil {
		t.Fatal("test army not created")
	}
	for _, g := range []string{"wheat", "cloth", "tools", "gunpowder", "steel", "iron"} {
		setRes(c, g, 0)
	}

	// 1. Нет припасов — полк без снабжения.
	e.processArmies()
	if c.ArmyUnsupplied != 1 {
		t.Fatalf("ArmyUnsupplied = %d, want 1", c.ArmyUnsupplied)
	}
	if army.Morale > 100-ArmyUnsuppliedMoraleLoss+1e-9 {
		t.Errorf("morale after unsupplied day = %.1f, want %.1f", army.Morale, 100-ArmyUnsuppliedMoraleLoss)
	}
	// Найм и пополнение недоступны (полк специально неполный, чтобы дойти до проверки снабжения).
	army.Strength = ArmySize - 100
	offer := e.ArmyRecruitOffer(pid)
	if offer.Reason == "" || !strings.Contains(offer.Reason, "не снабжены") {
		t.Errorf("recruit reason = %q, want unsupplied block", offer.Reason)
	}
	if r := e.ArmyReinforceOffer(pid, army.ID); r.Reason == "" || !strings.Contains(r.Reason, "не снабжены") {
		t.Errorf("reinforce reason = %q, want unsupplied block", r.Reason)
	}
	army.Strength = ArmySize
	// Бой вполсилы.
	r0 := e.battleArmyPower(army, false, nil)
	c.ArmyUnsupplied = 0
	sup := e.battleArmyPower(army, false, nil)
	c.ArmyUnsupplied = 1
	if math.Abs(r0-sup*ArmyUnsuppliedPowerMult) > 1e-6 {
		t.Errorf("unsupplied battle power = %.2f, want %.2f (×%.2f)", r0, sup*ArmyUnsuppliedPowerMult, ArmyUnsuppliedPowerMult)
	}

	// 2. Через 10+ дней — дезертирство.
	c.ArmyUnsupplied = ArmyUnsuppliedDesertAfter
	army.Morale = 100
	before := army.Strength
	e.processArmies()
	if army.Strength > before*(1-ArmyUnsuppliedDesertRate)+1e-6 {
		t.Errorf("desertion: strength %.1f → %.1f, want ×%.2f", before, army.Strength, 1-ArmyUnsuppliedDesertRate)
	}

	// 3. Припасы есть — списываются, штрафов нет.
	c.ArmyUnsupplied = 5
	setRes(c, "wheat", 100)
	setRes(c, "tools", 100)
	setRes(c, "cloth", 100)
	army.Morale = 80
	army.Strength = ArmySize
	e.processArmies()
	if c.ArmyUnsupplied != 0 {
		t.Errorf("ArmyUnsupplied = %d after supplies, want 0", c.ArmyUnsupplied)
	}
	if army.Morale < 80 {
		t.Errorf("supplied morale = %.1f, want >= 80", army.Morale)
	}
	if got := c.Resources["wheat"].Quantity; math.Abs(got-(100-ArmySize*ArmySupplyWheatPerSoldier)) > 1e-6 {
		t.Errorf("wheat after supply = %v, want %v", got, 100-ArmySize*ArmySupplyWheatPerSoldier)
	}
	if got := c.Resources["tools"].Quantity; math.Abs(got-(100-ArmySize*ArmySupplyToolsPerSoldier)) > 1e-6 {
		t.Errorf("tools after supply = %v, want %v", got, 100-ArmySize*ArmySupplyToolsPerSoldier)
	}
	// В Каменном веке обмундирование (ткани) ещё не требуется.
	if got := c.Resources["cloth"].Quantity; math.Abs(got-100) > 1e-9 {
		t.Errorf("stone age must not eat cloth, got %v", got)
	}

	// 4. С Бронзы нужны и ткани.
	c.Era = EraBronze
	setRes(c, "cloth", 0)
	setRes(c, "wheat", 100)
	setRes(c, "tools", 100)
	e.processArmies()
	if c.ArmyUnsupplied != 1 {
		t.Errorf("bronze army without cloth: ArmyUnsupplied = %d, want 1", c.ArmyUnsupplied)
	}
	lines := e.ArmySupplyLines(c)
	hasCloth := false
	for _, l := range lines {
		if l.Good == "cloth" {
			hasCloth = true
		}
	}
	if !hasCloth {
		t.Error("bronze supply lines must include cloth")
	}

	// 5. Наём полка в живой партии требует ткани.
	c.ArmyUnsupplied = 0
	c.Treasury = 1000
	setRes(c, "tools", 100)
	setRes(c, "iron", 100)
	setRes(c, "cloth", 0)
	offer = e.ArmyRecruitOffer(pid)
	if offer.Cloth < 1 {
		t.Errorf("recruit offer cloth = %v, want >= 1", offer.Cloth)
	}
	if !strings.Contains(offer.Reason, "ткан") {
		t.Errorf("recruit reason = %q, want cloth requirement", offer.Reason)
	}
	setRes(c, "cloth", 10)
	offer = e.ArmyRecruitOffer(pid)
	if offer.Reason != "" {
		t.Errorf("recruit with cloth must be allowed, reason = %q", offer.Reason)
	}
	before = c.Resources["cloth"].Quantity
	if err := e.RaiseArmy(pid); err != nil {
		t.Fatalf("RaiseArmy: %v", err)
	}
	if got := c.Resources["cloth"].Quantity; math.Abs(got-(before-offer.Cloth)) > 1e-9 {
		t.Errorf("cloth after recruit = %v, want %v", got, before-offer.Cloth)
	}

	// 6. Пополнение требует пшеницу.
	army = e.CountryArmies(pid)[0]
	army.Strength = army.MaxStrength - 100
	setRes(c, "wheat", 0)
	setRes(c, "tools", 100)
	setRes(c, "iron", 100)
	ro := e.ArmyReinforceOffer(pid, army.ID)
	if ro.Wheat < 1 {
		t.Errorf("reinforce offer wheat = %v, want >= 1", ro.Wheat)
	}
	if !strings.Contains(ro.Reason, "пшениц") {
		t.Errorf("reinforce reason = %q, want wheat requirement", ro.Reason)
	}

	// 7. Без Soften — прежнее поведение: паёк не списывается, штрафов нет.
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	lt := ownedTile(legacy, lc.ID)
	legacy.addArmy(lc.ID, "Легаси-полк", lt.Q, lt.R, ArmySize, 100)
	la := legacy.CountryArmies(lc.ID)[0]
	for _, g := range []string{"wheat", "tools", "cloth"} {
		setRes(lc, g, 0)
	}
	legacy.processArmies()
	if lc.ArmyUnsupplied != 0 {
		t.Errorf("legacy ArmyUnsupplied = %d, want 0", lc.ArmyUnsupplied)
	}
	if la.Morale < 100 {
		t.Errorf("legacy morale = %.1f, want 100", la.Morale)
	}
	if off := legacy.ArmyRecruitOffer(lc.ID); off.Cloth != 0 {
		t.Errorf("legacy recruit cloth = %v, want 0", off.Cloth)
	}
	if ro := legacy.ArmyReinforceOffer(lc.ID, la.ID); ro.Wheat != 0 {
		t.Errorf("legacy reinforce wheat = %v, want 0", ro.Wheat)
	}
}

// TestEstateGoodsBasketsLive (0.36): товарные корзины сословий — каждый товар
// даёт ±7 к цели лояльности; старые «хотелки по запасу» в живой партии ими
// заменены. Без Soften — прежние хотелки.
func TestEstateGoodsBasketsLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Era = EraBronze
	for _, g := range []string{"wheat", "beer", "salt", "tools", "cloth", "pottery", "tea", "paper", "wine", "clothes", "medicine", "steel", "machinery"} {
		setRes(c, g, 0)
	}
	// Крестьяне в Бронзе: пшеница (≥25), пиво (≥8), соль (≥8) — три позиции.
	if got := e.estateBasketLoyalty(c, "peasants"); math.Abs(got-(-3*estateBasketLoyalty)) > 1e-9 {
		t.Errorf("peasants basket loyalty without goods = %.1f, want %.1f", got, -3*estateBasketLoyalty)
	}
	without := e.estateLoyaltyTarget(c, "peasants")
	setRes(c, "wheat", 25)
	setRes(c, "beer", 8)
	setRes(c, "salt", 8)
	if got := e.estateBasketLoyalty(c, "peasants"); math.Abs(got-3*estateBasketLoyalty) > 1e-9 {
		t.Errorf("peasants basket loyalty with goods = %.1f, want %.1f", got, 3*estateBasketLoyalty)
	}
	with := e.estateLoyaltyTarget(c, "peasants")
	if with-without < 2*estateBasketLoyalty {
		t.Errorf("peasants loyalty target with goods = %.1f, without = %.1f, want заметно выше", with, without)
	}
	// Убрали пиво — минус одна позиция.
	setRes(c, "beer", 0)
	if got := e.estateBasketLoyalty(c, "peasants"); math.Abs(got-estateBasketLoyalty) > 1e-9 {
		t.Errorf("peasants basket loyalty без пива = %.1f, want %.1f", got, estateBasketLoyalty)
	}
	// В Каменном веке активна только пшеница (пиво и соль — с Бронзы).
	c.Era = EraStone
	setRes(c, "wheat", 25)
	setRes(c, "beer", 0)
	setRes(c, "salt", 0)
	if got := e.estateBasketLoyalty(c, "peasants"); math.Abs(got-estateBasketLoyalty) > 1e-9 {
		t.Errorf("stone age peasants basket loyalty = %.1f, want %.1f", got, estateBasketLoyalty)
	}
	setRes(c, "wheat", 0)
	if got := e.estateBasketLoyalty(c, "peasants"); math.Abs(got-(-estateBasketLoyalty)) > 1e-9 {
		t.Errorf("stone age peasants basket loyalty without wheat = %.1f, want %.1f", got, -estateBasketLoyalty)
	}
	// Другие сословия: у рабочих в Бронзе — инструменты и пиво.
	c.Era = EraBronze
	setRes(c, "tools", 8)
	setRes(c, "beer", 8)
	if got := e.estateBasketLoyalty(c, "workers"); math.Abs(got-2*estateBasketLoyalty) > 1e-9 {
		t.Errorf("workers bronze basket loyalty = %.1f, want %.1f", got, 2*estateBasketLoyalty)
	}

	// В списке хотелок — новые корзины, а старых «ресурсных» хотелок нет.
	c.Era = EraBronze
	foundBasket := false
	for _, w := range e.EstateWants(c, "peasants") {
		if strings.Contains(w.Description, "Запас пшеницы не меньше 150") {
			t.Errorf("live EstateWants must replace old stock wants with baskets, got %q", w.Description)
		}
		if w.Description == "Пшеница (≥ 25)" {
			foundBasket = true
			if w.Met {
				t.Errorf("wheat ≥ 25 must be unmet with 0 wheat")
			}
		}
	}
	if !foundBasket {
		t.Errorf("live EstateWants must include basket item «Пшеница (≥ 25)», got %+v", e.EstateWants(c, "peasants"))
	}

	// Без Soften корзин нет, старые хотелки на месте.
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	lc.Era = EraBronze
	setRes(lc, "wheat", 0)
	oldFound := false
	for _, w := range legacy.EstateWants(lc, "peasants") {
		if strings.Contains(w.Description, "Запас пшеницы не меньше 150") {
			oldFound = true
		}
		if strings.Contains(w.Description, "(≥ 25)") {
			t.Errorf("legacy EstateWants must not include baskets, got %q", w.Description)
		}
	}
	if !oldFound {
		t.Error("legacy EstateWants must keep old stock wants")
	}
}

// TestCityNeedsDeficitLive (0.36): без обязательных товаров (еды и одежды)
// города беднеют: рост населения ×0.6, благоустройство тает, обида гекса
// растёт, а через 30 дней — жалобы и минус лояльности.
func TestCityNeedsDeficitLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Era = EraMedieval
	tile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	if tile == nil {
		t.Fatal("capital tile missing")
	}
	c.Population = 5000
	tile.Population = 5000
	tile.City = 2
	tile.CityProsperity = 60
	tile.Unrest = 0
	tile.Buildings = nil
	for _, g := range []string{"fish", "clothes", "wheat", "tea", "beer", "pottery", "wine", "wood", "tools", "coal", "iron"} {
		setRes(c, g, 0)
	}
	c.CityNeedsDeficit = 0
	e.processCities(c)
	if c.CityNeedsDeficit != 1 {
		t.Fatalf("CityNeedsDeficit = %d without clothes/food, want 1", c.CityNeedsDeficit)
	}
	// Рост населения ×0.6 (при сытой стране).
	setRes(c, "wheat", 100000)
	c.CityNeedsDeficit = 0
	r0 := e.TilePopulationGrowthRate(c, tile)
	c.CityNeedsDeficit = 3
	r1 := e.TilePopulationGrowthRate(c, tile)
	if r0 <= 0 {
		t.Fatalf("base growth rate = %v, want > 0", r0)
	}
	if math.Abs(r1/r0-0.6) > 1e-9 {
		t.Errorf("deficit growth rate ratio = %.3f, want 0.6", r1/r0)
	}
	c.CityNeedsDeficit = 0
	setRes(c, "wheat", 0)
	// Обида гекса растёт на 10-й день дефицита.
	c.CityNeedsDeficit = 9
	tile.Unrest = 0
	e.processCities(c)
	if c.CityNeedsDeficit != 10 {
		t.Fatalf("CityNeedsDeficit = %d, want 10", c.CityNeedsDeficit)
	}
	if tile.Unrest != 2 {
		t.Errorf("city tile unrest after 10 days of deficit = %d, want 2", tile.Unrest)
	}
	// Благоустройство тает: цель ниже, чем без дефицита.
	c.CityNeedsDeficit = 0
	tile.CityProsperity = 50
	setRes(c, "clothes", 10)
	setRes(c, "wheat", 500)
	setRes(c, "fish", 10)
	e.processCities(c)
	okPros := tile.CityProsperity
	if c.CityNeedsDeficit != 0 {
		t.Errorf("CityNeedsDeficit = %d with clothes and food, want 0", c.CityNeedsDeficit)
	}
	tile.CityProsperity = 50
	for _, g := range []string{"clothes", "fish", "wheat"} {
		setRes(c, g, 0)
	}
	e.processCities(c)
	if tile.CityProsperity >= okPros {
		t.Errorf("deficit must drain prosperity: ok=%d deficit=%d", okPros, tile.CityProsperity)
	}
	if c.CityNeedsDeficit == 0 {
		t.Errorf("CityNeedsDeficit must be > 0 without mandatory goods")
	}
	if short := e.CityNeedsShortfall(c); len(short) < 2 {
		t.Errorf("CityNeedsShortfall = %v, want одежда and еда", short)
	}

	// 30 дней дефицита: жалоба в летопись и минус лояльности рабочим и горожанам.
	c.CityNeedsDeficit = 29
	for _, g := range []string{"clothes", "fish", "wheat"} {
		setRes(c, g, 0)
	}
	workersBefore := e.EstateLoyalty(c, "workers")
	e.processCities(c)
	if c.CityNeedsDeficit != 30 {
		t.Fatalf("CityNeedsDeficit = %d, want 30", c.CityNeedsDeficit)
	}
	if got := e.EstateLoyalty(c, "workers"); got >= workersBefore {
		t.Errorf("workers loyalty after 30 days of deficit = %.2f, want < %.2f", got, workersBefore)
	}
	foundNews := false
	for _, entry := range e.ChronicleEntries() {
		if strings.Contains(entry.Text, "очереди за") {
			foundNews = true
		}
	}
	if !foundNews {
		t.Error("30 days of city deficit must add a chronicle complaint")
	}

	// Без Soften дефицит не считается.
	legacy := newTestEngine(t)
	lc := legacy.Countries[firstID(legacy)]
	lc.Era = EraMedieval
	lt := legacy.World.TileAt(lc.CapitalQ, lc.CapitalR)
	lt.Population = 5000
	lt.City = 2
	for _, g := range []string{"fish", "clothes", "wheat"} {
		setRes(lc, g, 0)
	}
	legacy.processCities(lc)
	if lc.CityNeedsDeficit != 0 {
		t.Errorf("legacy CityNeedsDeficit = %d, want 0", lc.CityNeedsDeficit)
	}
}
