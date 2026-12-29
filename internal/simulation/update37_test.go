package simulation

import (
	"math"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// ---------- 0.37 «Города и власть» ----------

// cityOwnedTiles возвращает сухопутные гексы страны в стабильном порядке.
func cityTestTiles(e *Engine, pid string) []*Tile {
	var out []*Tile
	for _, tile := range e.World.TilesByOwner(pid) {
		if tile != nil && tile.Terrain != TerrainSea {
			out = append(out, tile)
		}
	}
	return out
}

func makeTestCity(c *Country, tile *Tile, pop int) {
	tile.Population = pop
	tile.City = 1
	tile.CityName = ""
	tile.CityProsperity = 50
	tile.CitySpecialty = ""
	tile.CityBuildings = nil
	tile.CityLoyaltyInit = false
	tile.CityLoyalty = 0
	tile.CityRebelStage = 0
	tile.CityRebelDays = 0
	tile.CityRiotPressure = 0
	tile.CityRebelStrength = 0
}

// TestEconomyNoAirIncomeLive (0.37): в живой партии доход (ВВП) не растёт из
// воздуха: без построек и ресурсов гексов он равен нулю, а постройка его создаёт.
func TestEconomyNoAirIncomeLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	tiles := cityTestTiles(e, pid)
	for _, tile := range tiles {
		tile.Yield = nil
		tile.Buildings = nil
	}
	c.GDP = 0
	c.Resources = map[string]*Resource{}
	e.updateCountry(c)
	e.applyTileYields(c)
	if c.GDP != 0 {
		t.Fatalf("GDP without buildings and tile yields = %.2f, want 0 (no income out of thin air)", c.GDP)
	}
	// Лесопилка не требует сырья и сразу даёт дерево и доход.
	tiles[0].Buildings = []string{"logging"}
	e.runBuilding(c, mustBuildingByID(t, "logging"))
	if got := resourceQuantity(c, "wood"); got < 2.9 {
		t.Errorf("logging wood = %.2f, want ~3", got)
	}
	if c.GDP <= 0 {
		t.Errorf("GDP after logging = %.2f, want > 0", c.GDP)
	}
	// Мастерская инструментов без железа и дерева простаивает.
	tiles[0].Buildings = []string{"toolsmith"}
	setRes(c, "iron", 0)
	setRes(c, "wood", 0)
	setRes(c, "tools", 0)
	e.runBuilding(c, mustBuildingByID(t, "toolsmith"))
	if got := resourceQuantity(c, "tools"); got != 0 {
		t.Errorf("toolsmith without inputs produced %.2f tools, want 0", got)
	}
	setRes(c, "iron", 10)
	setRes(c, "wood", 10)
	e.runBuilding(c, mustBuildingByID(t, "toolsmith"))
	if got := resourceQuantity(c, "tools"); math.Abs(got-1) > 1e-9 {
		t.Errorf("toolsmith tools = %.2f, want 1", got)
	}
	if got := resourceQuantity(c, "iron"); math.Abs(got-8) > 1e-9 {
		t.Errorf("toolsmith iron = %.2f, want 8", got)
	}
}

func mustBuildingByID(t *testing.T, id string) gamedata.Building {
	t.Helper()
	got, ok := LookupBuilding(id)
	if !ok {
		t.Fatalf("building %q not found", id)
	}
	return got
}

// TestArmySupplySoft37Live: без снабжения полк воюет втрое хуже (×0.3) и
// помогает ополчению по племенам лишь на четверть, а с 5-го дня дезертирует.
func TestArmySupplySoft37Live(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Treasury = 1000
	c.Population = 50000
	kept := e.Armies[:0]
	for _, a := range e.Armies {
		if a != nil && a.Owner != pid {
			kept = append(kept, a)
		}
	}
	e.Armies = kept
	e.addArmy(pid, "Тестовый полк", c.CapitalQ, c.CapitalR, ArmySize, 100)
	army := e.CountryArmies(pid)[0]
	if army == nil {
		t.Fatal("army not created")
	}
	for _, g := range []string{"wheat", "cloth", "tools", "gunpowder", "steel"} {
		setRes(c, g, 0)
	}
	c.ArmyUnsupplied = 0
	sup := e.battleArmyPower(army, false, nil)
	c.ArmyUnsupplied = 1
	un := e.battleArmyPower(army, false, nil)
	if math.Abs(un-sup*0.3) > 1e-6 {
		t.Errorf("unsupplied power = %.3f, want ×0.3 of %.3f", un, sup)
	}
	if ArmyUnsuppliedDesertAfter != 5 || ArmyUnsuppliedDesertRate != 0.05 {
		t.Errorf("desertion constants = (%d, %.2f), want (5, 0.05)", ArmyUnsuppliedDesertAfter, ArmyUnsuppliedDesertRate)
	}
	// Удар по племени: с голодным полком ополчение бьёт слабее (×0.8), а вклад
	// полка рядом — лишь четверть.
	tile := e.World.TileAt(c.CapitalQ+1, c.CapitalR)
	if tile == nil {
		tile = cityTestTiles(e, pid)[0]
	}
	c.ArmyUnsupplied = 0
	full := e.TribeAttackStrength(pid, tile.Q, tile.R)
	c.ArmyUnsupplied = 1
	weak := e.TribeAttackStrength(pid, tile.Q, tile.R)
	if !(weak < full) {
		t.Errorf("unsupplied tribe attack = %.1f, want less than supplied %.1f", weak, full)
	}
}

// TestCityLoyaltyAndRiotLive: низкая верность ведёт к бунту, бунт даёт
// сильные дебафы, а хлебные раздачи его гасят.
func TestCityLoyaltyAndRiotLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	e.EnsurePowers()
	c := e.Countries[pid]
	tiles := cityTestTiles(e, pid)
	if len(tiles) == 0 {
		t.Fatal("no land tiles")
	}
	tile := tiles[0]
	if tile.Q == c.CapitalQ && tile.R == c.CapitalR && len(tiles) > 1 {
		tile = tiles[1]
	}
	makeTestCity(c, tile, 4000)
	// Делаем город предельно недовольным: драконовские налоги, коррупция,
	// смута, дефицит еды и одежды (Бронза), война.
	c.Era = EraBronze
	c.Treasury = 200
	c.Corruption = 95
	c.Turmoil = 60
	c.TaxRate = string(TaxDraconian)
	setRes(c, "wheat", 0)
	setRes(c, "fish", 0)
	setRes(c, "clothes", 0)
	c.CityNeedsDeficit = 20
	e.Wars = append(e.Wars, &WarState{Attacker: pid, Defender: e.CountryIDs()[len(e.CountryIDs())-1]})
	target := e.CityLoyaltyTarget(c, tile)
	if target >= CityRiotThreshold {
		t.Fatalf("angry city target = %.1f, want < %.1f", target, CityRiotThreshold)
	}
	tile.CityLoyaltyInit = true
	tile.CityLoyalty = 5
	baseNightMods := e.CountryModifiers(c)
	// Три дня ниже порога — бунт.
	for i := 0; i < CityRiotDaysToStart; i++ {
		tile.CityLoyalty = 5
		e.processCityPower(c)
	}
	if tile.CityRebelStage != 1 {
		t.Fatalf("rebel stage = %d, want 1 (riot)", tile.CityRebelStage)
	}
	if c.CityRiotsStarted != 1 {
		t.Errorf("CityRiotsStarted = %d, want 1", c.CityRiotsStarted)
	}
	// Дебафы бунта: производство на гексе ×0.25, торговля −5%, налог города 0.
	if got := CityRebellionProductionMult(tile); math.Abs(got-0.25) > 1e-9 {
		t.Errorf("riot production mult = %.2f, want 0.25", got)
	}
	if pen := e.CityRebelTradePenalty(c); math.Abs(pen-CityRiotTradePen) > 1e-9 {
		t.Errorf("riot trade penalty = %.3f, want %.3f", pen, CityRiotTradePen)
	}
	if mods := e.CountryModifiers(c); mods.TradeMult > baseNightMods.TradeMult-CityRiotTradePen+1e-9 {
		t.Errorf("trade mult with riot = %.3f, want ≤ base %.3f − %.2f", mods.TradeMult, baseNightMods.TradeMult, CityRiotTradePen)
	}
	tile.Buildings = []string{"logging"}
	setRes(c, "wood", 0)
	e.runBuildingWithMult(c, mustBuildingByID(t, "logging"), e.CountryModifiers(c), CityRebellionProductionMult(tile))
	if got := resourceQuantity(c, "wood"); got > 0.9 {
		t.Errorf("riot logging wood = %.2f, want ~0.75 (×0.25)", got)
	}
	// Стройка в бунтующем городе заморожена.
	c.Construction = append(c.Construction, ConstructionOrder{TileQ: tile.Q, TileR: tile.R, Building: "farm", DaysLeft: 5})
	e.processConstruction(c)
	if len(c.Construction) == 0 || c.Construction[len(c.Construction)-1].DaysLeft != 5 {
		t.Errorf("construction in rioting city must be frozen at 5 days")
	}
	// Хлебные раздачи: +15 верности и бунт угасает.
	c.Treasury = 200
	setRes(c, "wheat", 100)
	if err := e.CanCityDole(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("CanCityDole: %v", err)
	}
	tile.CityLoyalty = 25
	if err := e.CityDole(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("CityDole: %v", err)
	}
	if tile.CityRebelStage != 0 {
		t.Errorf("rebel stage after dole = %d, want 0 (calmed)", tile.CityRebelStage)
	}
	if tile.CityLoyalty < 39.9 || tile.CityLoyalty > 40.1 {
		t.Errorf("loyalty after dole = %.1f, want 40", tile.CityLoyalty)
	}
	if c.CityRiotsPeaceful != 1 {
		t.Errorf("CityRiotsPeaceful = %d, want 1", c.CityRiotsPeaceful)
	}
	if c.CityDoles != 1 {
		t.Errorf("CityDoles = %d, want 1", c.CityDoles)
	}
}

// TestCityUprisingSuppressAndSecedeLive: восстание подавляется полком рядом
// или отделяет город Вольным городом, если его не подавить.
func TestCityUprisingSuppressAndSecedeLive(t *testing.T) {
	// --- Подавление полком ---
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	tiles := cityTestTiles(e, pid)
	tile := tiles[0]
	makeTestCity(c, tile, 4000)
	c.Era = EraStone
	tile.CityLoyaltyInit = true
	tile.CityLoyalty = 5
	e.startCityRiot(c, tile)
	e.startCityUprising(c, tile)
	if tile.CityRebelStage != 2 || tile.CityRebelStrength <= 0 {
		t.Fatalf("uprising not started: stage=%d strength=%.1f", tile.CityRebelStage, tile.CityRebelStrength)
	}
	// Полк рядом, снабжение в порядке.
	c.Treasury = 5000
	setRes(c, "wheat", 500)
	setRes(c, "tools", 500)
	c.ArmyUnsupplied = 0
	e.addArmy(pid, "Карательный", tile.Q, tile.R, ArmySize, 100)
	for i := 0; i < 10 && tile.CityRebelStage == 2; i++ {
		e.processCityPower(c)
	}
	if tile.CityRebelStage != 0 {
		t.Fatalf("uprising not suppressed after 10 days with a regiment: stage=%d strength=%.1f", tile.CityRebelStage, tile.CityRebelStrength)
	}
	if c.CityUprisingsSuppressed != 1 {
		t.Errorf("CityUprisingsSuppressed = %d, want 1", c.CityUprisingsSuppressed)
	}
	if tile.CityProsperity > 25 {
		t.Errorf("prosperity after suppression = %d, want ≤ 25 (lost 30)", tile.CityProsperity)
	}
	if tile.CityLoyalty < 44.9 || tile.CityLoyalty > 45.1 {
		t.Errorf("loyalty after suppression = %.1f, want 45", tile.CityLoyalty)
	}

	// --- Отделение без полков ---
	e2, pid2 := newLiveTestEngine(t)
	c2 := e2.Countries[pid2]
	tiles2 := cityTestTiles(e2, pid2)
	var city *Tile
	for _, tl := range tiles2 {
		if tl.Q != c2.CapitalQ || tl.R != c2.CapitalR {
			city = tl
			break
		}
	}
	if city == nil {
		t.Skip("live engine country has no second land tile")
	}
	makeTestCity(c2, city, 4000)
	c2.Era = EraStone
	kept2 := e2.Armies[:0]
	for _, a := range e2.Armies {
		if a != nil && a.Owner != pid2 {
			kept2 = append(kept2, a)
		}
	}
	e2.Armies = kept2
	city.CityLoyaltyInit = true
	city.CityLoyalty = 5
	e2.startCityRiot(c2, city)
	e2.startCityUprising(c2, city)
	limit := CityUprisingSecedeDays
	for i := 0; i < limit; i++ {
		e2.processCityPower(c2)
	}
	if city.Owner == pid2 {
		t.Fatalf("uprising city did not secede after %d days", limit)
	}
	free := e2.Countries[city.Owner]
	if free == nil || !strings.HasPrefix(free.Name, "Вольный город") {
		t.Fatalf("seceded city owner = %v, want a Free City country", city.Owner)
	}
	if c2.CitiesSeceded != 1 {
		t.Errorf("CitiesSeceded = %d, want 1", c2.CitiesSeceded)
	}
	if free.CapitalQ != city.Q || free.CapitalR != city.R || !free.HasCapital {
		t.Errorf("free city capital = (%d; %d) has=%v", free.CapitalQ, free.CapitalR, free.HasCapital)
	}
	if city.CityRebelStage != 0 {
		t.Errorf("seceded city rebel stage = %d, want 0", city.CityRebelStage)
	}
	// Мир не должен ломаться: несколько тиков с новым Вольным городом.
	for i := 0; i < 15; i++ {
		e2.Tick()
	}
	if e2.Countries[city.Owner] == nil || city.Owner != free.ID {
		t.Errorf("free city disappeared or changed owner during ticks")
	}
}

// TestOverthrowSmutaLive (0.37): свержение власти включает «Смутное время»
// на 90 дней с сильными дебафами (налоги −30%, наука −25%, торговля −20%,
// армия −20%, смута растёт), а по истечении даёт достижение/счётчик.
func TestOverthrowSmutaLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	e.EnsurePowers()
	c := e.Countries[pid]
	c.Treasury = 1000
	c.Population = 50000
	e.addArmy(pid, "Тестовый полк", c.CapitalQ, c.CapitalR, ArmySize, 100)
	army := e.CountryArmies(pid)[len(e.CountryArmies(pid))-1]
	_ = army
	// Считаем штрафы до переворота.
	e.EnsurePower(c)
	c.ArmyUnsupplied = 0
	e.addArmy(pid, "Полк для боя", c.CapitalQ, c.CapitalR, ArmySize, 100)
	testArmy := e.CountryArmies(pid)[len(e.CountryArmies(pid))-1]
	baseTax := e.LiveTaxMultiplier(c)

	e.triggerRevolution(c)
	if c.OverthrowDays != OverthrowDaysDuration {
		t.Fatalf("OverthrowDays = %d, want %d", c.OverthrowDays, OverthrowDaysDuration)
	}
	if c.Overthrows != 1 || c.LastOverthrowDay != e.Time {
		t.Errorf("Overthrows=%d LastOverthrowDay=%d, want 1/%d", c.Overthrows, c.LastOverthrowDay, e.Time)
	}
	if c.OverthrowCooldown != OverthrowConsolidationDays {
		t.Errorf("OverthrowCooldown = %d, want %d (no repeated coups for a year)", c.OverthrowCooldown, OverthrowConsolidationDays)
	}
	// Для сравнения штрафов «Смутного времени» снимаем передышку-кулдаун:
	// иначе он сам снижает цель смуты на 20.
	c.OverthrowCooldown = 0
	if got := e.LiveTaxMultiplier(c); math.Abs(got-OverthrowTaxMult) > 1e-9 {
		t.Errorf("tax multiplier in smuta = %.2f, want %.2f", got, baseTax*OverthrowTaxMult)
	}
	// Сравниваем один и тот же момент игры с активным Смутным временем и без него.
	powerWith := e.battleArmyPower(testArmy, false, nil)
	modsWith := e.CountryModifiers(c)
	targetWith := e.PowerTurmoilTarget(c)
	c.OverthrowDays = 0
	powerNo := e.battleArmyPower(testArmy, false, nil)
	modsNo := e.CountryModifiers(c)
	targetNo := e.PowerTurmoilTarget(c)
	c.OverthrowDays = OverthrowDaysDuration
	if math.Abs(powerWith-powerNo*(1+modsWith.ArmyMult)/(1+modsNo.ArmyMult)) > 1e-6 {
		t.Errorf("smuta army power = %.2f, want %.2f (ArmyMult %.2f vs %.2f)", powerWith, powerNo*(1+modsWith.ArmyMult)/(1+modsNo.ArmyMult), modsWith.ArmyMult, modsNo.ArmyMult)
	}
	if math.Abs((modsNo.TradeMult-modsWith.TradeMult)-OverthrowTradePen) > 1e-9 {
		t.Errorf("smuta trade penalty = %.3f, want %.2f", modsNo.TradeMult-modsWith.TradeMult, OverthrowTradePen)
	}
	if math.Abs((modsNo.ResearchMult-modsWith.ResearchMult)-OverthrowResearchPen) > 1e-9 {
		t.Errorf("smuta research penalty = %.3f, want %.2f", modsNo.ResearchMult-modsWith.ResearchMult, OverthrowResearchPen)
	}
	if targetWith <= targetNo || targetWith-targetNo > OverthrowTurmoilTargetAdd+1e-9 {
		t.Errorf("smuta turmoil target = %.1f, want %.1f + up to %.1f (nonzero part)", targetWith, targetNo, OverthrowTurmoilTargetAdd)
	}
	// 90 дней — и Смутное время заканчивается.
	for i := 0; i < OverthrowDaysDuration; i++ {
		c.Turmoil = 35 // не даём смуте дойти до нового переворота
		e.processPower(c)
	}
	if c.OverthrowDays != 0 {
		t.Errorf("OverthrowDays after 90 days = %d, want 0", c.OverthrowDays)
	}
	if c.SmutaSurvived != 1 {
		t.Errorf("SmutaSurvived = %d, want 1", c.SmutaSurvived)
	}
}

// TestCityContentLive: новые законы и городские здания влияют на верность и
// мятежи, а счётчики каталогов 0.37 на месте.
func TestCityContentLive(t *testing.T) {
	if len(CityBuildingCatalog()) != 8 {
		t.Errorf("city buildings = %d, want 8", len(CityBuildingCatalog()))
	}
	laws37 := map[string]bool{"law_city_selfrule": false, "law_curfew": false, "law_grain_reserve": false, "law_petition_right": false}
	for _, law := range Laws() {
		if _, ok := laws37[law.ID]; ok {
			laws37[law.ID] = true
			if law.Group != "city_power_laws" {
				t.Errorf("law %s group = %q, want city_power_laws", law.ID, law.Group)
			}
		}
	}
	for id, ok := range laws37 {
		if !ok {
			t.Errorf("law %s missing", id)
		}
	}
	for _, b := range CityBuildingCatalog() {
		if b.ID == "city_watch" || b.ID == "granary" {
			_ = b
		}
	}
	if _, ok := LookupCityBuilding("city_watch"); !ok {
		t.Error("city_watch missing")
	}
	if _, ok := LookupCityBuilding("granary"); !ok {
		t.Error("granary missing")
	}

	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	tiles := cityTestTiles(e, pid)
	tile := tiles[0]
	makeTestCity(c, tile, 5000)
	c.Era = EraBronze
	c.TaxRate = string(TaxDraconian)
	c.Corruption = 80
	c.Turmoil = 50
	setRes(c, "wheat", 0)
	setRes(c, "fish", 0)
	setRes(c, "clothes", 0)
	base := e.CityLoyaltyTarget(c, tile)
	// Городская стража и хлебный амбар поднимают цель верности.
	tile.CityBuildings = []string{"city_watch", "granary"}
	withBuildings := e.CityLoyaltyTarget(c, tile)
	if withBuildings <= base {
		t.Errorf("city_watch+granary target = %.1f, want > base %.1f", withBuildings, base)
	}
	// Закон о городском самоуправлении поднимает верность, комендантский час —
	// опускает, но ослабляет мятежников.
	c.Laws = append(c.Laws, "law_city_selfrule")
	if got := e.CityLoyaltyTarget(c, tile); got <= withBuildings {
		t.Errorf("self-rule target = %.1f, want > %.1f", got, withBuildings)
	}
	multBefore := cityRebelStrengthMult(c, tile)
	c.Laws = append(c.Laws, "law_curfew")
	if got := cityRebelStrengthMult(c, tile); got >= multBefore {
		t.Errorf("curfew rebel strength mult = %.2f, want < %.2f", got, multBefore)
	}
	// Осада: полк рядом подавляет бунт.
	e.startCityRiot(c, tile)
	tile.CityRebelStage = 1
	tile.CityRebelDays = 0
	c.Treasury = 300
	c.ArmyUnsupplied = 0
	setRes(c, "wheat", 500)
	setRes(c, "tools", 500)
	e.addArmy(pid, "Осадный", tile.Q, tile.R, ArmySize, 100)
	if err := e.CanCitySiege(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("CanCitySiege: %v", err)
	}
	if err := e.CitySiege(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("CitySiege: %v", err)
	}
	if tile.CityRebelStage != 0 {
		t.Errorf("rebel stage after siege = %d, want 0", tile.CityRebelStage)
	}
	// Суд над зачинщиками гасит бунт и повышает смех.
	e.startCityRiot(c, tile)
	c.Treasury = 300
	c.PowerCooldowns = map[string]int{}
	laughBefore := c.LaughPoints
	if err := e.CityTrial(pid, tile.Q, tile.R); err != nil {
		t.Fatalf("CityTrial: %v", err)
	}
	if tile.CityRebelStage != 0 {
		t.Errorf("rebel stage after trial = %d, want 0", tile.CityRebelStage)
	}
	if c.LaughPoints < laughBefore+4-1e-9 {
		t.Errorf("laugh after trial = %.1f, want +4", c.LaughPoints-laughBefore)
	}
	// Ачивки 0.37 существуют.
	for _, id := range []string{"city_dole", "city_first_riot", "city_first_uprising", "city_uprising_suppressed", "city_peaceful_riots", "city_free_city", "city_overthrown", "city_smuta_survived"} {
		if _, ok := LookupAchievement(id); !ok {
			t.Errorf("achievement %s missing", id)
		}
	}
}

// TestAutoTradeGlobalLimitLive (0.37): автоскупка игрока — один общий тумблер
// и общий дневной лимит на все товары (не 1,2% на каждый товар), а в Камне
// она не покупает вино/бумагу/лекарства.
func TestAutoTradeGlobalLimitLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Era = EraStone
	c.Treasury = 2000
	if !e.AutoTradeAllEnabled(pid) {
		t.Fatalf("auto-trade must be on by default for a new player")
	}
	if e.AutoTradeDailyLimit(c) > c.Treasury*PlayerTradeDailyShare+0.11 {
		t.Errorf("auto-trade daily limit = %.2f, want ≤ 0.5%% of treasury", e.AutoTradeDailyLimit(c))
	}
	before := c.Treasury
	e.processMarketOrders()
	spent := before - c.Treasury
	if spent > before*PlayerTradeDailyShare+2 {
		t.Errorf("auto-trade spent %.2f in one day, want ≤ %.2f (global 0.5%% limit for all goods)", spent, before*PlayerTradeDailyShare+2)
	}
	// Вино, бумага и лекарства в Каменном веке не автоскупаются.
	for _, good := range []string{"wine", "paper", "medicine", "glass"} {
		if e.playerAutoBuyWanted(c, good) {
			t.Errorf("stone age player must not auto-buy %s", good)
		}
	}
	if !e.playerAutoBuyWanted(c, "wheat") || !e.playerAutoBuyWanted(c, "tools") {
		t.Errorf("wheat and tools must be auto-bought in stone age")
	}
	// Общий тумблер выключает автоторговлю сразу по всем товарам.
	if err := e.SetAutoTradeAll(pid, false); err != nil {
		t.Fatalf("SetAutoTradeAll(false): %v", err)
	}
	if e.AutoTradeAllEnabled(pid) {
		t.Errorf("AutoTradeAllEnabled = true after turning off")
	}
	for _, g := range Goods() {
		if e.IsAutoTrade(pid, g.ID) {
			t.Errorf("good %s still auto-traded after global toggle off", g.ID)
		}
	}
	before = c.Treasury
	e.processMarketOrders()
	if c.Treasury < before-0.01 {
		t.Errorf("with auto-trade off treasury dropped %.2f → %.2f", before, c.Treasury)
	}
	if err := e.SetAutoTradeAll(pid, true); err != nil {
		t.Fatalf("SetAutoTradeAll(true): %v", err)
	}
	if !e.AutoTradeAllEnabled(pid) {
		t.Errorf("AutoTradeAllEnabled = false after turning on")
	}
}

// TestQuickBuildDiversityLive (0.37): «тело» предлагает не только лесопилки,
// а разные постройки — под дефицитные товары и ещё не построенные базы.
func TestQuickBuildDiversityLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	c.Treasury = 2000
	c.Era = EraBronze
	sugg := e.QuickBuildCandidates(pid, 60, false, 4)
	if len(sugg) == 0 {
		t.Fatal("expected build candidates")
	}
	ids := map[string]bool{}
	for _, s := range sugg {
		ids[s.BuildingID] = true
	}
	if len(ids) < 3 {
		t.Errorf("build candidates too monotonous: %v", ids)
	}
	first := e.QuickBuildCandidates(pid, 60, true, 1)
	if len(first) != 1 {
		t.Fatalf("firstOnly returned %d candidates, want 1", len(first))
	}
	// После постройки лесопилки на первом гексе лесопилка не лезет первой
	// на каждый следующий гекс: в списке есть и другие постройки.
	hasNonLogging := false
	for _, s := range sugg {
		if s.BuildingID != "logging" {
			hasNonLogging = true
		}
	}
	if !hasNonLogging {
		t.Errorf("expected non-logging candidates, got %v", ids)
	}
}

// TestCityRiotChainNaturalLive (0.37): без ручного startCityRiot — обычный
// processCityPower при плохом правителе (драконовские налоги, коррупция,
// смута, нет еды и одежды, война) сам доводит город до бунта, восстания и
// отделения; потеря столицы свергает власть и включает Смутное время.
func TestCityRiotChainNaturalLive(t *testing.T) {
	spoil := func(e *Engine, pid string, c *Country) {
		c.Era = EraBronze
		c.Treasury = 50
		c.Corruption = 95
		c.Turmoil = 60
		c.TaxRate = string(TaxDraconian)
		setRes(c, "wheat", 0)
		setRes(c, "fish", 0)
		setRes(c, "clothes", 0)
		e.Wars = append(e.Wars, &WarState{Attacker: pid, Defender: e.CountryIDs()[len(e.CountryIDs())-1]})
		kept := e.Armies[:0]
		for _, a := range e.Armies {
			if a == nil || a.Owner != pid {
				kept = append(kept, a)
			}
		}
		e.Armies = kept
	}

	// 1. Не столица: бунт → восстание → Вольный город.
	e, pid := newLiveTestEngine(t)
	e.EnsurePowers()
	c := e.Countries[pid]
	var city *Tile
	for _, tl := range cityTestTiles(e, pid) {
		if tl.Q != c.CapitalQ || tl.R != c.CapitalR {
			city = tl
			break
		}
	}
	if city == nil {
		t.Skip("live engine country has no second land tile")
	}
	makeTestCity(c, city, 4000)
	city.FormerOwner = ""
	spoil(e, pid, c)

	rioted := false
	for day := 0; day < 10; day++ {
		e.processCityPower(c)
		if city.CityRebelStage == 1 {
			rioted = true
			break
		}
	}
	if !rioted {
		t.Fatalf("natural riot did not start: stage=%d loyalty=%.1f target=%.1f", city.CityRebelStage, city.CityLoyalty, e.CityLoyaltyTarget(c, city))
	}
	uprised := false
	for day := 0; day < CityRiotToUprisingDays+2; day++ {
		e.processCityPower(c)
		if city.CityRebelStage == 2 {
			uprised = true
			break
		}
	}
	if !uprised {
		t.Fatalf("riot did not escalate to uprising: stage=%d days=%d", city.CityRebelStage, city.CityRebelDays)
	}
	for day := 0; day < CityUprisingSecedeDays+2 && city.Owner == pid; day++ {
		e.processCityPower(c)
	}
	if city.Owner == pid {
		t.Fatalf("uprising city did not secede: stage=%d days=%d", city.CityRebelStage, city.CityRebelDays)
	}
	free := e.Countries[city.Owner]
	if free == nil || !strings.HasPrefix(free.Name, "Вольный город") {
		t.Fatalf("seceded city owner = %v, want Free City", city.Owner)
	}
	if c.CityRiotsStarted == 0 || c.CityUprisingsStarted == 0 || c.CitiesSeceded == 0 {
		t.Errorf("counters not incremented: riots=%d uprisings=%d seceded=%d", c.CityRiotsStarted, c.CityUprisingsStarted, c.CitiesSeceded)
	}

	// 2. Столица: та же цепочка свергает власть и включает Смутное время.
	e2, pid2 := newLiveTestEngine(t)
	e2.EnsurePowers()
	c2 := e2.Countries[pid2]
	cap := e2.World.TileAt(c2.CapitalQ, c2.CapitalR)
	if cap == nil {
		t.Fatal("capital tile missing")
	}
	makeTestCity(c2, cap, 4000)
	cap.FormerOwner = ""
	spoil(e2, pid2, c2)
	for day := 0; day < 45 && cap.Owner == pid2; day++ {
		e2.processCityPower(c2)
	}
	if cap.Owner == pid2 {
		t.Fatalf("capital uprising did not succeed: stage=%d days=%d", cap.CityRebelStage, cap.CityRebelDays)
	}
	if c2.OverthrowDays != OverthrowDaysDuration {
		t.Errorf("capital loss must start Smuta: OverthrowDays=%d, want %d", c2.OverthrowDays, OverthrowDaysDuration)
	}
	if c2.Overthrows < 1 {
		t.Errorf("Overthrows = %d, want >= 1", c2.Overthrows)
	}
}

// TestCalmPresetRatesLive (0.37): на «Спокойной» сложности пауза между
// дилеммами и интервал мировых кризисов реально увеличиваются (раньше 50%
// резали только шанс, а частоту держал кулдаун).
func TestCalmPresetRatesLive(t *testing.T) {
	e, _ := newLiveTestEngine(t)
	e.Rules = DefaultWorldRules()
	if got := e.dilemmaCooldownForRules(); got != DilemmaCooldownDays {
		t.Errorf("default dilemma cooldown = %d, want %d", got, DilemmaCooldownDays)
	}
	if got := e.arenaCrisisIntervalForRules(); got != ArenaCrisisInterval {
		t.Errorf("default arena crisis interval = %d, want %d", got, ArenaCrisisInterval)
	}
	if got := e.arenaCrisisFirstDelay(); got != 40 {
		t.Errorf("default first crisis delay = %d, want 40", got)
	}
	calm, ok := PresetWorldRules("calm")
	if !ok {
		t.Fatal("calm preset missing")
	}
	e.Rules = calm
	if got := e.dilemmaCooldownForRules(); got != 60 {
		t.Errorf("calm dilemma cooldown = %d, want 60 (twice as rare)", got)
	}
	if got := e.arenaCrisisIntervalForRules(); got != 90 {
		t.Errorf("calm arena crisis interval = %d, want 90 (twice as rare)", got)
	}
	if got := e.arenaCrisisFirstDelay(); got != 80 {
		t.Errorf("calm first crisis delay = %d, want 80", got)
	}
	hard, ok := PresetWorldRules("hard")
	if !ok {
		t.Fatal("hard preset missing")
	}
	e.Rules = hard
	if got := e.dilemmaCooldownForRules(); got >= DilemmaCooldownDays {
		t.Errorf("hard dilemma cooldown = %d, want < %d", got, DilemmaCooldownDays)
	}
	if got := e.arenaCrisisIntervalForRules(); got >= ArenaCrisisInterval {
		t.Errorf("hard arena crisis interval = %d, want < %d", got, ArenaCrisisInterval)
	}
}

// TestAutoTradeMajorityNormalizeLive (0.37): у старого сейва с частично
// включённой автоторговлей общий тумблер считается по большинству.
func TestAutoTradeMajorityNormalizeLive(t *testing.T) {
	e, pid := newLiveTestEngine(t)
	c := e.Countries[pid]
	goods := Goods()
	for i, g := range goods {
		if c.AutoTrade == nil {
			c.AutoTrade = map[string]bool{}
		}
		c.AutoTrade[g.ID] = i < len(goods)*2/3 // две трети включены
	}
	if !e.AutoTradeAllEnabled(pid) {
		t.Errorf("2/3 goods enabled must read as auto-trade on (majority)")
	}
	for i, g := range goods {
		c.AutoTrade[g.ID] = i < len(goods)/4 // четверть включена
	}
	if e.AutoTradeAllEnabled(pid) {
		t.Errorf("1/4 goods enabled must read as auto-trade off (majority)")
	}
	if err := e.SetAutoTradeAll(pid, true); err != nil {
		t.Fatalf("SetAutoTradeAll(true): %v", err)
	}
	for _, g := range goods {
		if !e.IsAutoTrade(pid, g.ID) {
			t.Errorf("good %s must be on after SetAutoTradeAll(true)", g.ID)
		}
	}
}
