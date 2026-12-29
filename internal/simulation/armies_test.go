package simulation

import (
	"math"
	"strings"
	"testing"
)

func clearAllArmies(e *Engine) {
	e.Armies = nil
}

func borderTiles(e *Engine, a, b string) (*Tile, *Tile) {
	for _, ta := range e.World.TilesByOwner(a) {
		for _, d := range axialDirections {
			tb := e.World.TileAt(ta.Q+d[0], ta.R+d[1])
			if tb != nil && tb.Owner == b {
				return ta, tb
			}
		}
	}
	return nil, nil
}

func ownedNeighborTiles(e *Engine, id string) (*Tile, *Tile) {
	for _, ta := range e.World.TilesByOwner(id) {
		for _, d := range axialDirections {
			tb := e.World.TileAt(ta.Q+d[0], ta.R+d[1])
			if tb != nil && tb.Owner == id {
				return ta, tb
			}
		}
	}
	return nil, nil
}

func TestStartingArmies(t *testing.T) {
	e := newTestEngine(t)
	for _, id := range e.CountryIDs() {
		armies := e.CountryArmies(id)
		if len(armies) == 0 {
			t.Fatalf("%s has no starting army", id)
		}
		total := e.TotalArmyStrength(id)
		if total <= 0 {
			t.Errorf("%s: total army strength = %v", id, total)
		}
		if limit := float64(e.ArmyLimit(id)); total > limit+1e-9 {
			t.Errorf("%s: army strength %v exceeds limit %v", id, total, limit)
		}
		a := armies[0]
		tile := e.World.TileAt(a.Q, a.R)
		if tile == nil || tile.Owner != id {
			t.Errorf("%s: starting army is not on own tile: %+v", id, a)
		}
		if a.Morale != 100 || a.MaxStrength != a.Strength {
			t.Errorf("%s: bad starting army stats: %+v", id, a)
		}
	}
}

func TestRaiseDisbandAndArmyLimit(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	clearAllArmies(e)
	c.Population = 10000
	c.Era = EraStone
	c.Treasury = 1000
	c.ArmyCounter = 0
	setRes(c, "tools", 100)
	setRes(c, "iron", 100)

	if got := e.ArmyLimit(id); got != 600 {
		t.Fatalf("army limit = %d, want 600", got)
	}
	offer := e.ArmyRecruitOffer(id)
	if offer.Reason != "" || offer.Size != 500 || offer.Treasury != 25 || offer.Tools != 5 || offer.Iron != 2 {
		t.Fatalf("unexpected first offer: %+v", offer)
	}
	if err := e.RaiseArmy(id); err != nil {
		t.Fatalf("RaiseArmy first: %v", err)
	}
	if c.Population != 9500 || c.Treasury != 975 || resourceQuantity(c, "tools") != 95 || resourceQuantity(c, "iron") != 98 {
		t.Errorf("after raise: pop=%d treasury=%v tools=%v iron=%v", c.Population, c.Treasury, resourceQuantity(c, "tools"), resourceQuantity(c, "iron"))
	}
	if len(e.CountryArmies(id)) != 1 || c.ArmyCounter != 1 || e.CountryArmies(id)[0].Name != "1-й полк" {
		t.Fatalf("unexpected armies after raise: %+v", e.CountryArmies(id))
	}
	// Остаток лимита — 100 человек, полк получается частичным.
	offer = e.ArmyRecruitOffer(id)
	if offer.Reason != "" || offer.Size != 100 || offer.Treasury != 5 {
		t.Fatalf("unexpected second offer: %+v", offer)
	}
	if err := e.RaiseArmy(id); err != nil {
		t.Fatalf("RaiseArmy second: %v", err)
	}
	if got := e.TotalArmyStrength(id); got != 600 {
		t.Errorf("total army = %v, want 600", got)
	}
	if offer := e.ArmyRecruitOffer(id); offer.Reason == "" {
		t.Error("offer must be unavailable when army limit is reached")
	}
	if err := e.RaiseArmy(id); err == nil {
		t.Error("RaiseArmy over limit must fail")
	}
	// Роспуск возвращает половину солдат в население.
	popBefore := c.Population
	armyID := e.CountryArmies(id)[0].ID
	armyStrength := e.CountryArmies(id)[0].Strength
	if err := e.DisbandArmy(id, armyID); err != nil {
		t.Fatalf("DisbandArmy: %v", err)
	}
	if len(e.CountryArmies(id)) != 1 {
		t.Errorf("army was not disbanded")
	}
	if want := popBefore + int(armyStrength*0.5); c.Population != want {
		t.Errorf("population after disband = %d, want %d", c.Population, want)
	}
	if err := e.DisbandArmy(id, "nope"); err == nil {
		t.Error("disband unknown army must fail")
	}
	// Без ресурсов полк не нанять.
	c.Treasury = 0
	if offer := e.ArmyRecruitOffer(id); offer.Reason == "" {
		t.Error("offer must require treasury")
	}
}

func TestArmyMarchAndRoads(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Treasury = 100000
	ensureTwoTiles(t, e, id)
	ta, tb := ownedNeighborTiles(e, id)
	if ta == nil || tb == nil {
		t.Fatal("no adjacent owned tiles")
	}
	ta.Road, tb.Road = false, false
	clearAllArmies(e)
	army := e.addArmy(id, "Тест", ta.Q, ta.R, 300, 100)

	if err := e.OrderArmyMarch(id, "nope", tb.Q, tb.R); err == nil {
		t.Error("unknown army must fail")
	}
	if err := e.OrderArmyMarch(id, army.ID, ta.Q, ta.R); err == nil {
		t.Error("march to same tile must fail")
	}
	// Нейтральный гекс с племенем непроходим.
	for _, tile := range e.World.Tiles {
		if tile.Tribe != nil && tile.Terrain != TerrainSea {
			if err := e.OrderArmyMarch(id, army.ID, tile.Q, tile.R); err == nil {
				t.Error("march into neutral tribe tile must fail")
			}
			break
		}
	}
	// Море непроходимо.
	for _, tile := range e.World.Tiles {
		if tile.Terrain == TerrainSea {
			if err := e.OrderArmyMarch(id, army.ID, tile.Q, tile.R); err == nil {
				t.Error("march into sea must fail")
			}
			break
		}
	}

	if err := e.OrderArmyMarch(id, army.ID, tb.Q, tb.R); err != nil {
		t.Fatalf("OrderArmyMarch: %v", err)
	}
	if !army.Moving || len(army.Path) != 1 || army.MoveDaysLeft != ArmyMoveDays {
		t.Fatalf("unexpected march state: %+v", army)
	}
	for i := 0; i < ArmyMoveDays-1; i++ {
		e.processArmies()
		if army.Q != ta.Q || army.R != ta.R {
			t.Fatalf("army moved too early on day %d", i+1)
		}
	}
	e.processArmies()
	if army.Q != tb.Q || army.R != tb.R || army.Moving || len(army.Path) != 0 {
		t.Fatalf("army did not arrive after %d days: %+v", ArmyMoveDays, army)
	}

	// Дорога ускоряет марш.
	tb.Road = true
	army.Q, army.R = ta.Q, ta.R
	if err := e.OrderArmyMarch(id, army.ID, tb.Q, tb.R); err != nil {
		t.Fatalf("OrderArmyMarch by road: %v", err)
	}
	if army.MoveDaysLeft != ArmyRoadMoveDays {
		t.Errorf("road march days = %d, want %d", army.MoveDaysLeft, ArmyRoadMoveDays)
	}
}

func TestArmyBattleOccupationAndLiberation(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	ca.Population, cb.Population = 20000, 20000
	ca.Treasury, cb.Treasury = 100000, 100000
	ca.Allies, ca.TradePartners, ca.Truces, ca.Relations = nil, nil, nil, nil
	cb.Allies, cb.TradePartners, cb.Truces, cb.Relations = nil, nil, nil, nil
	e.Wars = nil
	clearAllArmies(e)
	ta, tb := borderTiles(e, a, b)
	if ta == nil || tb == nil {
		t.Fatal("no border tiles")
	}
	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	attacker := e.addArmy(a, "Атакующие", ta.Q, ta.R, 1000, 100)
	defender := e.addArmy(b, "Защитники", tb.Q, tb.R, 200, 100)
	tilesBefore := len(e.World.TilesByOwner(b))
	if err := e.OrderArmyMarch(a, attacker.ID, tb.Q, tb.R); err != nil {
		t.Fatalf("OrderArmyMarch: %v", err)
	}
	captured := false
	for i := 0; i < 40; i++ {
		e.Time++
		e.processArmies()
		if tb.Owner == a {
			captured = true
			break
		}
	}
	if !captured {
		t.Fatalf("attacker did not capture tile (owner=%q occupier=%q occ=%d/%d attacker=%+v defender=%+v)",
			tb.Owner, tb.Occupier, tb.Occupation, tb.OccupationNeed, attacker, defender)
	}
	if len(e.World.TilesByOwner(b)) >= tilesBefore {
		t.Errorf("defender tiles = %d, want less than %d", len(e.World.TilesByOwner(b)), tilesBefore)
	}
	if len(e.World.TilesByOwner(b)) < 1 {
		t.Error("defender must keep at least the last tile")
	}
	if attacker.Strength <= 0 || attacker.Q != tb.Q || attacker.R != tb.R {
		t.Errorf("attacker must survive and hold the tile: %+v", attacker)
	}
	if defender.Strength > 0 && defender.Q == tb.Q && defender.R == tb.R {
		t.Errorf("defender must retreat or die: %+v", defender)
	}
	if cb.HasCapital {
		if tile := e.World.TileAt(cb.CapitalQ, cb.CapitalR); tile == nil || tile.Owner != b {
			t.Error("defender capital must be relocated after losing its tile")
		}
	}
	if tb.Occupier != "" || tb.Occupation != 0 || tb.OccupationNeed != 0 {
		t.Errorf("occupation must be cleared after capture: %+v", tb)
	}

	// Разокупация: армия владельца входит на оккупированный гекс без врага.
	other := e.World.TileAt(ta.Q, ta.R)
	_ = other
	var victim *Tile
	for _, tile := range e.World.TilesByOwner(b) {
		if tile.Terrain != TerrainSea {
			victim = tile
			break
		}
	}
	if victim == nil {
		t.Fatal("defender has no tiles")
	}
	e.Armies = nil
	victim.Occupier = a
	victim.Occupation = 1
	victim.OccupationNeed = 3
	e.addArmy(b, "Освободители", victim.Q, victim.R, 300, 100)
	laughBefore := cb.LaughPoints
	e.processArmies()
	if victim.Occupier != "" || victim.Owner != b {
		t.Errorf("owner army must liberate occupied tile: %+v", victim)
	}
	if cb.LaughPoints <= laughBefore {
		t.Error("liberation must give laugh points")
	}

	// Оккупация тает, если оккупант ушёл.
	e.Armies = nil
	victim.Occupier = a
	victim.Occupation = 2
	victim.OccupationNeed = 3
	e.processArmies()
	if victim.Occupier != a || victim.Occupation != 1 {
		t.Errorf("occupation must decay: %+v", victim)
	}
	e.processArmies()
	if victim.Occupier != "" || victim.Owner != b {
		t.Errorf("occupation must clear after decay: %+v", victim)
	}

	// Вход вражеской армии на гекс без защитников запускает оккупацию.
	e.Armies = nil
	victim.Occupier = ""
	victim.Occupation = 0
	victim.OccupationNeed = 0
	e.addArmy(a, "Оккупант", victim.Q, victim.R, 300, 100)
	e.processArmies()
	if victim.Owner != a && victim.Occupier != a {
		t.Errorf("enemy army must start occupation: %+v", victim)
	}
	if victim.Occupier == a && (victim.OccupationNeed < 1 || victim.OccupationNeed > OccupationMaxDays) {
		t.Errorf("occupation need out of range: %d", victim.OccupationNeed)
	}
}

func TestLastTileCannotBeCaptured(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ca.Treasury, cb.Treasury = 100000, 100000
	ca.Allies, ca.TradePartners, ca.Truces, ca.Relations = nil, nil, nil, nil
	cb.Allies, cb.TradePartners, cb.Truces, cb.Relations = nil, nil, nil, nil
	e.Wars = nil
	clearAllArmies(e)
	ta, tb := borderTiles(e, a, b)
	if ta == nil || tb == nil {
		t.Fatal("no border tiles")
	}
	// Оставляем защитнику только один гекс tb.
	for _, tile := range e.World.TilesByOwner(b) {
		if tile == tb {
			continue
		}
		tile.Owner = ""
		tile.Tribe = nil
	}
	cb.CapitalQ, cb.CapitalR, cb.HasCapital = tb.Q, tb.R, true
	e.World.InvalidateIndex()
	if got := len(e.World.TilesByOwner(b)); got != 1 {
		t.Fatalf("defender tiles = %d, want 1", got)
	}
	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	tb.Occupier = a
	tb.Occupation = 2
	tb.OccupationNeed = 3
	e.addArmy(a, "Оккупант", tb.Q, tb.R, 500, 100)
	e.processArmies()
	if tb.Owner != b {
		t.Errorf("last tile must not be captured, owner=%q", tb.Owner)
	}
	if tb.Occupier != a || tb.Occupation != 2 {
		t.Errorf("occupation must stall on the last tile: occupier=%q occupation=%d/%d", tb.Occupier, tb.Occupation, tb.OccupationNeed)
	}
}

func TestPeaceClearsOccupationAndWithdrawsArmies(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	ca.Allies, ca.TradePartners, ca.Truces, ca.Relations = nil, nil, nil, nil
	cb.Allies, cb.TradePartners, cb.Truces, cb.Relations = nil, nil, nil, nil
	e.Wars = nil
	clearAllArmies(e)
	_, tb := borderTiles(e, a, b)
	if tb == nil {
		t.Fatal("no border tiles")
	}
	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	army := e.addArmy(a, "Поход", tb.Q, tb.R, 500, 100)
	tb.Occupier = a
	tb.Occupation = 1
	tb.OccupationNeed = 3
	if err := e.MakePeace(a, b); err != nil {
		t.Fatalf("MakePeace: %v", err)
	}
	if tb.Occupier != "" || tb.Occupation != 0 || tb.OccupationNeed != 0 {
		t.Errorf("peace must clear occupation: %+v", tb)
	}
	tile := e.World.TileAt(army.Q, army.R)
	if tile == nil || tile.Owner != a {
		t.Errorf("army must return to own territory after peace: (%d;%d)", army.Q, army.R)
	}
	if army.Moving || len(army.Path) != 0 {
		t.Errorf("army must stop moving after peace: %+v", army)
	}
}

func TestOccupiedTileIncome(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	_, tb := borderTiles(e, a, b)
	if tb == nil {
		t.Fatal("no border tiles")
	}
	for _, tile := range e.World.Tiles {
		if tile.Owner == a || tile.Owner == b {
			tile.Yield = nil
		}
	}
	tb.Yield = map[string]float64{"wheat": 10}
	// Гекс принадлежит b, но оккупирован армией a.
	tb.Occupier = a
	setRes(cb, "wheat", 0)
	e.applyTileYields(cb)
	if got := resourceQuantity(cb, "wheat"); got != 0 {
		t.Errorf("owner must not receive income from occupied tile, got %v", got)
	}
	weather := e.WeatherCells()
	want := 10.0 * weatherMultiplier(weather, tb.Q, tb.R) * 0.5 * (1 + e.CountryModifiers(ca).Production["wheat"])
	if tb.Landmark != "" {
		want *= 1.1
	}
	setRes(ca, "wheat", 0)
	e.applyTileYields(ca)
	if got := resourceQuantity(ca, "wheat"); math.Abs(got-want) > 1e-9 {
		t.Errorf("occupier income from occupied tile = %v, want %v", got, want)
	}
}

func TestArmyUpkeepAndDesertion(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	clearAllArmies(e)
	cap := e.CapitalTile(c)
	if cap == nil {
		t.Fatal("country has no capital")
	}
	army := e.addArmy(id, "Тест", cap.Q, cap.R, 500, 100)
	c.Treasury = 100
	e.processArmies()
	want := 100 - 500*ArmyUpkeepPerSoldier
	if math.Abs(c.Treasury-want) > 1e-9 {
		t.Errorf("treasury after upkeep = %v, want %v", c.Treasury, want)
	}
	if army.Morale != 100 {
		t.Errorf("morale must stay at 100 while treasury covers upkeep, got %v", army.Morale)
	}

	// Казна пуста — мораль падает, а при низкой морали солдаты дезертируют.
	c.Treasury = 0
	army.Morale = 20
	strengthBefore := army.Strength
	e.processArmies()
	if c.Treasury != 0 {
		t.Errorf("treasury must stay at zero, got %v", c.Treasury)
	}
	if army.Morale != 10 {
		t.Errorf("morale after unpaid day = %v, want 10", army.Morale)
	}
	if army.Strength >= strengthBefore {
		t.Errorf("army must desert when morale is low: before=%v after=%v", strengthBefore, army.Strength)
	}
}

func TestOccupationDaysRules(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ensureTwoTiles(t, e, b)
	clearAllArmies(e)
	_, tb := borderTiles(e, a, b)
	if tb == nil {
		t.Fatal("no border tiles")
	}
	tb.Road, tb.City = false, 0
	// Примыкает к своей территории — 2 дня.
	if got := e.occupationDays(a, tb); got != OccupationAdjacentDays {
		t.Errorf("adjacent tile occupation days = %d, want %d", got, OccupationAdjacentDays)
	}
	// Город добавляет день.
	tb.City = 1
	if got := e.occupationDays(a, tb); got != OccupationAdjacentDays+1 {
		t.Errorf("adjacent city occupation days = %d, want %d", got, OccupationAdjacentDays+1)
	}
	// Дорога тоже ускоряет закрепление.
	tb.City = 0
	tb.Road = true
	if got := e.occupationDays(a, tb); got != OccupationAdjacentDays {
		t.Errorf("road tile occupation days = %d, want %d", got, OccupationAdjacentDays)
	}

	// Гекс без дороги, города и без границы с оккупантом — базово 3 дня.
	var far *Tile
	for _, tile := range e.World.TilesByOwner(b) {
		if tile.Terrain == TerrainSea || tile == tb {
			continue
		}
		if !e.adjacentToOwnTerritory(a, tile) {
			far = tile
			break
		}
	}
	if far != nil {
		far.Road, far.City = false, 0
		if got := e.occupationDays(a, far); got != OccupationBaseDays {
			t.Errorf("far tile occupation days = %d, want %d", got, OccupationBaseDays)
		}
		far.City = 1
		if got := e.occupationDays(a, far); got != OccupationBaseDays+1 {
			t.Errorf("far city occupation days = %d, want %d", got, OccupationBaseDays+1)
		}
	}
}

func TestOccupationProgressAndEvents(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	e.Wars = nil
	clearAllArmies(e)
	_, tb := borderTiles(e, a, b)
	if tb == nil {
		t.Fatal("no border tiles")
	}
	cb.HasCapital = false
	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}

	kinds := map[string]bool{}
	laughBefore := ca.LaughPoints
	for i := 0; i < 14; i++ {
		// Возвращаем гекс прежнему владельцу перед новым броском события.
		tb.Owner = b
		tb.Occupier = ""
		tb.Occupation, tb.OccupationNeed = 0, 0
		tb.Road, tb.City = false, 0
		e.World.InvalidateIndex()
		ca.LaughPoints = laughBefore
		prev := len(e.Chronicle)
		captured := e.startOccupation(a, b, tb)
		if len(e.Chronicle) <= prev {
			t.Fatalf("trial %d: occupation event was not written to chronicle", i)
		}
		entry := e.Chronicle[len(e.Chronicle)-1].Text
		switch {
		case captured:
			if tb.Owner != a {
				t.Fatalf("trial %d: instant capture did not transfer tile: owner=%q", i, tb.Owner)
			}
			kinds["instant"] = true
		default:
			if tb.Occupier != a {
				t.Fatalf("trial %d: occupation did not start: occupier=%q", i, tb.Occupier)
			}
			if tb.OccupationNeed < 1 || tb.OccupationNeed > OccupationMaxDays {
				t.Fatalf("trial %d: occupation need out of range: %d", i, tb.OccupationNeed)
			}
			if tb.Occupation != 0 {
				t.Fatalf("trial %d: occupation must start from zero, got %d", i, tb.Occupation)
			}
		}
		for _, marker := range []string{"Мэр", "хлебом-солью", "колокол", "ратуше", "Староста", "Тихое"} {
			if strings.Contains(entry, marker) {
				kinds[marker] = true
				break
			}
		}
		if strings.Contains(entry, "колокол") && ca.LaughPoints != laughBefore+2 {
			t.Errorf("trial %d: bell event must give +2 laugh, got %v -> %v", i, laughBefore, ca.LaughPoints)
		}
	}
	if len(kinds) < 3 {
		t.Errorf("expected a variety of local occupation events, got only %v", kinds)
	}
	if !kinds["instant"] {
		t.Error("expected at least one instant 'mayor defected' capture across trials")
	}

	// Прогресс закрепления идёт только пока полк стоит на гексе.
	tb.Owner = b
	tb.Occupier = a
	tb.Occupation = 0
	tb.OccupationNeed = 3
	tb.Road, tb.City = false, 0
	e.World.InvalidateIndex()
	clearAllArmies(e)
	e.addArmy(a, "Гарнизон", tb.Q, tb.R, 300, 100)
	for day := 1; day <= 3; day++ {
		e.processOccupation()
		if day < 3 && (tb.Owner != b || tb.Occupation != day || tb.Occupier != a) {
			t.Fatalf("day %d: unexpected occupation progress: owner=%q occupier=%q occ=%d/%d", day, tb.Owner, tb.Occupier, tb.Occupation, tb.OccupationNeed)
		}
	}
	if tb.Owner != a || tb.Occupier != "" {
		t.Errorf("tile must be captured after 3 days: owner=%q occupier=%q", tb.Owner, tb.Occupier)
	}
}

func TestAIRaisesArmies(t *testing.T) {
	e, _, aiID := isolateAI(t)
	ai := e.Countries[aiID]
	neutralModifiers(ai)
	kept := e.Armies[:0]
	for _, a := range e.Armies {
		if a.Owner != aiID {
			kept = append(kept, a)
		}
	}
	e.Armies = kept
	ai.Population = 10000
	ai.Era = EraStone
	ai.Treasury = 1000
	ai.ArmyCounter = 0
	setRes(ai, "tools", 100)
	setRes(ai, "iron", 100)
	if len(e.CountryArmies(aiID)) != 0 {
		t.Fatal("expected no armies before AI turn")
	}
	e.aiMilitary(ai)
	if len(e.CountryArmies(aiID)) == 0 {
		t.Error("AI did not raise an army")
	}
}
