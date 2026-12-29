package simulation

import (
	"math"
	"testing"
)

func TestBuildingCatalogUpgradeChains(t *testing.T) {
	buildings := Buildings()
	baseCount := 0
	for _, b := range buildings {
		if b.Level <= 1 {
			baseCount++
			if b.UpgradeTo == "" {
				t.Errorf("base building %s has no upgrade", b.ID)
				continue
			}
			next, ok := LookupBuilding(b.UpgradeTo)
			if !ok {
				t.Errorf("building %s upgrades to unknown %q", b.ID, b.UpgradeTo)
				continue
			}
			if next.Level != 2 || next.UpgradeTo == "" {
				t.Errorf("building %s: expected level 2 with next upgrade, got level %d upgrade_to %q", b.ID, next.Level, next.UpgradeTo)
				continue
			}
			third, ok := LookupBuilding(next.UpgradeTo)
			if !ok || third.Level != 3 {
				t.Errorf("building %s: expected level 3 at the end of the chain", b.ID)
			}
		}
	}
	if baseCount < 20 {
		t.Errorf("expected at least 20 base buildings, got %d", baseCount)
	}
	if len(buildings) != baseCount*3 {
		t.Errorf("expected 3 levels for every base building: %d buildings, %d base", len(buildings), baseCount)
	}
}

func TestQueueBuildingRejectsUpgrades(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Treasury = 1000
	tile := ownedTile(e, id)
	if err := e.QueueBuilding(id, tile.Q, tile.R, "farm_ii"); err == nil {
		t.Error("level-2 building must not be buildable directly")
	}
}

func TestQueueUpgradeRules(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Era = EraStone
	tile := ownedTile(e, id)
	tile.Buildings = nil

	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm"); err == nil {
		t.Error("expected error: farm is not an upgrade")
	}
	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm_ii"); err == nil {
		t.Error("expected error: no farm on tile")
	}

	tile.Buildings = []string{"farm"}
	c.Resources["wood"] = &Resource{Name: "Дерево", Price: 15, Quantity: 1000}

	// В каменном веке улучшение «Ферма II» ещё закрыто (бронзовый век).
	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm_ii"); err == nil {
		t.Error("expected era lock for farm_ii in stone age")
	}
	c.Era = EraBronze

	// Не хватает ресурсов.
	c.Resources["wood"].Quantity = 1
	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm_ii"); err == nil {
		t.Error("expected error when resources are insufficient")
	}
	c.Resources["wood"].Quantity = 1000

	next, _ := LookupBuilding("farm_ii")
	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm_ii"); err != nil {
		t.Fatalf("QueueUpgrade farm_ii: %v", err)
	}
	if got, want := c.Resources["wood"].Quantity, 1000-next.Cost["wood"]; math.Abs(got-want) > 1e-9 {
		t.Errorf("wood after order = %v, want %v", got, want)
	}
	if len(c.Construction) != 1 {
		t.Fatalf("construction queue len = %d, want 1", len(c.Construction))
	}
	order := c.Construction[0]
	if order.Building != "farm_ii" || order.UpgradeFrom != "farm" {
		t.Errorf("unexpected order: %+v", order)
	}
}

func TestUpgradeCompletesAndReplacesBuilding(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Era = EraBronze
	next, _ := LookupBuilding("farm_ii")
	c.Resources["wood"] = &Resource{Name: "Дерево", Price: 15, Quantity: 1000}
	tile := ownedTile(e, id)
	// На гексе может стоять что-то ещё (например, от ИИ) — оставляем только ферму.
	tile.Buildings = []string{"farm"}

	if err := e.QueueUpgrade(id, tile.Q, tile.R, "farm_ii"); err != nil {
		t.Fatalf("QueueUpgrade: %v", err)
	}
	for i := 0; i < next.BuildDays; i++ {
		e.Tick()
	}
	if len(tile.Buildings) != 1 || tile.Buildings[0] != "farm_ii" {
		t.Fatalf("upgrade did not replace the building: %v", tile.Buildings)
	}
	if len(c.Construction) != 0 {
		t.Errorf("queue must be empty after upgrade, got %+v", c.Construction)
	}

	// Улучшенная ферма даёт больше пшеницы: 5 × 1.8 = 9.
	neutralModifiers(c)
	before := resourceQuantity(c, "wheat")
	e.processBuildings(c)
	if got := resourceQuantity(c, "wheat") - before; !almostEqualEps(got, 9, 1e-9) {
		t.Errorf("farm_ii wheat output = %v, want 9", got)
	}
}

func TestUpgradeLevelsProduction(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	tile := ownedTile(e, id)
	expected := map[string]float64{"farm": 5, "farm_ii": 9, "farm_iii": 15}
	for buildingID, want := range expected {
		tile.Buildings = []string{buildingID}
		before := resourceQuantity(c, "wheat")
		e.processBuildings(c)
		if got := resourceQuantity(c, "wheat") - before; !almostEqualEps(got, want, 1e-9) {
			t.Errorf("%s wheat output = %v, want %v", buildingID, got, want)
		}
	}
}

func TestNewGoodsAndBuildingsExist(t *testing.T) {
	goods := map[string]bool{}
	for _, good := range Goods() {
		goods[good.ID] = true
	}
	if len(goods) < 22 {
		t.Errorf("expected at least 22 goods, got %d", len(goods))
	}
	for _, id := range []string{"stone", "fish", "salt", "paper", "glass", "wine", "clothes", "gunpowder"} {
		if !goods[id] {
			t.Errorf("missing new good %q", id)
		}
	}
	// Каждый новый товар кто-то производит.
	produced := map[string]bool{}
	for _, b := range Buildings() {
		for key := range b.Outputs {
			produced[key] = true
		}
	}
	for _, id := range []string{"stone", "fish", "salt", "paper", "glass", "wine", "clothes", "gunpowder"} {
		if !produced[id] {
			t.Errorf("good %q is not produced by any building", id)
		}
	}
	if _, ok := LookupBuilding("quarry"); !ok {
		t.Error("quarry building not found")
	}
	if _, ok := LookupBuilding("quarry_iii"); !ok {
		t.Error("quarry_iii upgrade not found")
	}
	// Холмы и горы дают камень.
	if TerrainHills.Yields()["stone"] <= 0 || TerrainMountains.Yields()["stone"] <= 0 {
		t.Error("hills and mountains must yield stone")
	}
}

func TestAIUpgradesBuildings(t *testing.T) {
	e := newAIEngine(t)
	playerID := e.PlayerCountry
	countUpgraded := func() int {
		upgraded := 0
		for _, id := range e.CountryIDs() {
			if id == playerID {
				continue
			}
			for _, tile := range e.World.TilesByOwner(id) {
				for _, bid := range tile.Buildings {
					if b, ok := LookupBuilding(bid); ok && b.Level >= 2 {
						upgraded++
					}
				}
			}
		}
		return upgraded
	}

	// ИИ сначала обустраивается базовыми постройками, затем берётся за улучшения.
	upgraded := 0
	for i := 0; i < 1500 && upgraded == 0; i++ {
		e.Tick()
		upgraded = countUpgraded()
	}
	if upgraded == 0 {
		t.Error("AI never upgraded a building in 1500 ticks")
	}
}
