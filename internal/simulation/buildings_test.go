package simulation

import (
	"math"
	"testing"
)

func ownedTile(e *Engine, countryID string) *Tile {
	tiles := e.World.TilesByOwner(countryID)
	if len(tiles) == 0 {
		return nil
	}
	return tiles[0]
}

func TestCatalogConsistency(t *testing.T) {
	goods := Goods()
	if len(goods) == 0 {
		t.Fatal("goods registry is empty")
	}
	known := map[string]bool{}
	for _, good := range goods {
		known[good.ID] = true
	}
	if ResourceTitle("tools") != "Инструменты" {
		t.Errorf("ResourceTitle(tools) = %q", ResourceTitle("tools"))
	}
	if ResourceTitle("unknown_good") != "unknown_good" {
		t.Errorf("unknown good title must fall back to id")
	}
	if ResourcePrice("wheat") <= 0 {
		t.Error("wheat must have a positive price")
	}

	buildingsList := Buildings()
	if len(buildingsList) == 0 {
		t.Fatal("buildings registry is empty")
	}
	for _, b := range buildingsList {
		for field, values := range map[string]map[string]float64{
			"cost": b.Cost, "inputs": b.Inputs, "outputs": b.Outputs,
		} {
			for key := range values {
				if !known[key] {
					t.Errorf("building %s: %s references unknown good %q", b.ID, field, key)
				}
			}
		}
		if len(b.Outputs) == 0 {
			t.Errorf("building %s has no outputs", b.ID)
		}
		if len(b.Cost) == 0 {
			t.Errorf("building %s has no cost", b.ID)
		}
		if b.BuildDays < 1 {
			t.Errorf("building %s: build days %d", b.ID, b.BuildDays)
		}
	}
	// В стартовой эпохе должна быть доступна хотя бы одна постройка,
	// а нефтяная вышка — только с бронзового века.
	stoneAvailable := 0
	for _, b := range buildingsList {
		if BuildingAvailable(b, EraStone) {
			stoneAvailable++
		}
	}
	if stoneAvailable == 0 {
		t.Error("no buildings available in stone age")
	}
	derrick, ok := LookupBuilding("oil_derrick")
	if !ok {
		t.Fatal("oil_derrick not found")
	}
	if BuildingAvailable(derrick, EraStone) {
		t.Error("oil derrick must not be available in stone age")
	}
	if !BuildingAvailable(derrick, EraBronze) {
		t.Error("oil derrick must be available in bronze age")
	}
}

func TestQueueBuildingValidation(t *testing.T) {
	e := NewEngine(42)
	country := e.Countries[firstID(e)]
	tile := ownedTile(e, firstID(e))
	if tile == nil {
		t.Fatal("RUS owns no tiles")
	}

	// Неизвестная постройка.
	if err := e.QueueBuilding(firstID(e), tile.Q, tile.R, "castle"); err == nil {
		t.Error("expected error for unknown building")
	}
	// Чужой гекс.
	var tribeTile *Tile
	for _, tl := range e.World.Tiles {
		if tl.Tribe != nil {
			tribeTile = tl
			break
		}
	}
	if err := e.QueueBuilding(firstID(e), tribeTile.Q, tribeTile.R, "farm"); err == nil {
		t.Error("expected error when building on a foreign/tribe tile")
	}
	// Неизвестная страна.
	if err := e.QueueBuilding("XXX", tile.Q, tile.R, "farm"); err == nil {
		t.Error("expected error for unknown country")
	}
	// Не хватает ресурсов: ферме нужно 15 дерева, а его нет.
	country.Resources["wood"] = &Resource{Name: "Дерево", Price: 15, Quantity: 0}
	if err := e.QueueBuilding(firstID(e), tile.Q, tile.R, "farm"); err == nil {
		t.Error("expected error when resources are insufficient")
	}
	if len(country.Construction) != 0 {
		t.Error("failed order must not be queued")
	}

	// Успешная постановка: дерево списывается, заказ в очереди.
	country.Resources["wood"].Quantity = 20
	if err := e.QueueBuilding(firstID(e), tile.Q, tile.R, "farm"); err != nil {
		t.Fatalf("QueueBuilding: %v", err)
	}
	if got := country.Resources["wood"].Quantity; got != 5 {
		t.Errorf("wood after order = %v, want 5", got)
	}
	if len(country.Construction) != 1 {
		t.Fatalf("construction queue len = %d, want 1", len(country.Construction))
	}
	farm, _ := LookupBuilding("farm")
	order := country.Construction[0]
	if order.Building != "farm" || order.TileQ != tile.Q || order.TileR != tile.R || order.DaysLeft != farm.BuildDays {
		t.Errorf("unexpected order: %+v", order)
	}
}

func TestQueueBuildingEraLock(t *testing.T) {
	e := NewEngine(42)
	country := e.Countries[firstID(e)]
	tile := ownedTile(e, firstID(e))
	country.Resources["wood"] = &Resource{Name: "Дерево", Price: 15, Quantity: 100}
	country.Resources["iron"].Quantity = 100

	country.Era = EraStone
	if err := e.QueueBuilding(firstID(e), tile.Q, tile.R, "oil_derrick"); err == nil {
		t.Error("oil derrick must be locked in stone age")
	}
	country.Era = EraBronze
	if err := e.QueueBuilding(firstID(e), tile.Q, tile.R, "oil_derrick"); err != nil {
		t.Fatalf("oil derrick in bronze age: %v", err)
	}
}

func TestConstructionCompletesAfterDays(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	country := e.Countries[firstID(e)]
	tile := ownedTile(e, firstID(e))
	country.Resources["wood"] = &Resource{Name: "Дерево", Price: 15, Quantity: 100}

	if err := e.QueueBuilding(firstID(e), tile.Q, tile.R, "farm"); err != nil {
		t.Fatalf("QueueBuilding: %v", err)
	}
	farm, _ := LookupBuilding("farm")

	for i := 1; i < farm.BuildDays; i++ {
		e.Tick()
		if len(tile.Buildings) != 0 {
			t.Fatalf("building finished too early at tick %d", i)
		}
		if len(country.Construction) != 1 || country.Construction[0].DaysLeft != farm.BuildDays-i {
			t.Fatalf("tick %d: unexpected queue state %+v", i, country.Construction)
		}
	}
	e.Tick()
	if len(tile.Buildings) != 1 || tile.Buildings[0] != "farm" {
		t.Fatalf("building not finished after %d ticks: %v", farm.BuildDays, tile.Buildings)
	}
	if len(country.Construction) != 0 {
		t.Errorf("queue must be empty, got %+v", country.Construction)
	}
}

func TestBuildingsProduceAndConsume(t *testing.T) {
	e := NewEngine(42)
	country := e.Countries[firstID(e)]
	tile := ownedTile(e, firstID(e))

	// Ферма: производит +5 пшеницы без сырья.
	tile.Buildings = append(tile.Buildings, "farm")
	before := resourceQuantity(country, "wheat")
	e.processBuildings(country)
	if got := resourceQuantity(country, "wheat") - before; math.Abs(got-5) > 1e-9 {
		t.Errorf("farm wheat output = %v, want 5", got)
	}

	// Мастерская инструментов: железо 2 + дерево 1 → инструменты 1.
	country.Resources["iron"].Quantity = 10
	country.Resources["wood"] = &Resource{Name: "Дерево", Price: 15, Quantity: 10}
	country.Resources["tools"] = &Resource{Name: "Инструменты", Price: 90, Quantity: 0}
	tile.Buildings = []string{"toolsmith"}

	e.processBuildings(country)
	if got := resourceQuantity(country, "tools"); got != 1 {
		t.Errorf("tools = %v, want 1", got)
	}
	if got := resourceQuantity(country, "iron"); got != 8 {
		t.Errorf("iron = %v, want 8", got)
	}
	if got := resourceQuantity(country, "wood"); got != 9 {
		t.Errorf("wood = %v, want 9", got)
	}
	e.processBuildings(country)
	if got := resourceQuantity(country, "tools"); got != 2 {
		t.Errorf("tools after second run = %v, want 2", got)
	}
}

func TestBuildingIdlesWithoutInputs(t *testing.T) {
	e := NewEngine(42)
	country := e.Countries[firstID(e)]
	tile := ownedTile(e, firstID(e))
	tile.Buildings = []string{"toolsmith"}
	country.Resources["iron"].Quantity = 1 // нужно 2
	country.Resources["wood"] = &Resource{Name: "Дерево", Price: 15, Quantity: 10}
	country.Resources["tools"] = &Resource{Name: "Инструменты", Price: 90, Quantity: 0}

	e.processBuildings(country)

	if got := resourceQuantity(country, "tools"); got != 0 {
		t.Errorf("tools = %v, want 0 while idling", got)
	}
	if got := resourceQuantity(country, "iron"); got != 1 {
		t.Errorf("iron was partially consumed: %v", got)
	}
	if got := resourceQuantity(country, "wood"); got != 10 {
		t.Errorf("wood was consumed while idling: %v", got)
	}
}

func TestTickIncludesBuildingProduction(t *testing.T) {
	// Сравниваем два одинаковых мира: с фермой и без неё.
	withFarm := NewEngine(42)
	withoutFarm := NewEngine(42)
	withFarm.EventsByEra = map[Era][]RandomEvent{}
	withoutFarm.EventsByEra = map[Era][]RandomEvent{}

	tile := ownedTile(withFarm, firstID(withFarm))
	tile.Buildings = append(tile.Buildings, "farm")

	withFarm.Tick()
	withoutFarm.Tick()

	a := resourceQuantity(withFarm.Countries[firstID(withFarm)], "wheat")
	b := resourceQuantity(withoutFarm.Countries[firstID(withoutFarm)], "wheat")
	if diff := a - b; math.Abs(diff-5) > 1e-9 {
		t.Errorf("wheat difference from farm = %v, want 5", diff)
	}
}
