package simulation

import (
	"reflect"
	"testing"
)

func testSetups() []CountrySetup {
	return []CountrySetup{
		{ID: "RUS", StartTiles: 2, Population: 12000},
		{ID: "USA", StartTiles: 3, Population: 15000},
		{ID: "CHN", StartTiles: 1, Population: 18000},
	}
}

func TestGenerateWorldDeterministic(t *testing.T) {
	a := GenerateWorld(777, testSetups())
	b := GenerateWorld(777, testSetups())
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed must produce identical worlds")
	}
	c := GenerateWorld(778, testSetups())
	if reflect.DeepEqual(a, c) {
		t.Fatal("different seeds should produce different worlds")
	}
}

func TestGenerateWorldShape(t *testing.T) {
	world := GenerateWorld(1, testSetups())

	wantTiles := 1 + 3*WorldRadius*(WorldRadius+1) // 169
	if len(world.Tiles) != wantTiles {
		t.Fatalf("radius %d world must have %d tiles, got %d", WorldRadius, wantTiles, len(world.Tiles))
	}

	seen := map[[2]int]bool{}
	ownedTotal := 0
	for _, tile := range world.Tiles {
		key := [2]int{tile.Q, tile.R}
		if seen[key] {
			t.Fatalf("duplicate tile coordinates %v", key)
		}
		seen[key] = true

		dist := (absInt(tile.Q) + absInt(tile.R) + absInt(tile.Q+tile.R)) / 2
		if dist > WorldRadius {
			t.Errorf("tile (%d,%d) is outside radius %d", tile.Q, tile.R, WorldRadius)
		}
		expectedYield := tile.Terrain.Yields()
		if tile.Feature != "" {
			feature, ok := LookupFeature(tile.Feature)
			if !ok {
				t.Errorf("tile (%d,%d): unknown feature %q", tile.Q, tile.R, tile.Feature)
			} else {
				merged := map[string]float64{}
				for key, value := range expectedYield {
					merged[key] = value
				}
				for key, value := range feature.YieldBonus {
					merged[key] += value
				}
				expectedYield = merged
			}
		}
		if !reflect.DeepEqual(tile.Yield, expectedYield) {
			t.Errorf("tile (%d,%d): yield %v does not match terrain %q + feature %q",
				tile.Q, tile.R, tile.Yield, tile.Terrain, tile.Feature)
		}
		if tile.Terrain == TerrainSea {
			if tile.Owner != "" || tile.Tribe != nil {
				t.Errorf("sea tile (%d,%d) must not have an owner or tribe", tile.Q, tile.R)
			}
		} else if tile.Owner == "" {
			if tile.Tribe == nil {
				t.Errorf("neutral tile (%d,%d) must have a tribe", tile.Q, tile.R)
			} else if tile.Population != tile.Tribe.Population {
				t.Errorf("neutral tile (%d,%d): population %d != tribe population %d",
					tile.Q, tile.R, tile.Population, tile.Tribe.Population)
			}
		} else {
			ownedTotal++
			if tile.Tribe != nil {
				t.Errorf("owned tile (%d,%d) must not have a tribe", tile.Q, tile.R)
			}
			if tile.Population <= 0 {
				t.Errorf("owned tile (%d,%d) must have population", tile.Q, tile.R)
			}
		}
	}

	for _, setup := range testSetups() {
		tiles := world.TilesByOwner(setup.ID)
		if len(tiles) != setup.StartTiles {
			t.Errorf("%s owns %d tiles, want %d", setup.ID, len(tiles), setup.StartTiles)
		}
		sum := 0
		for _, tile := range tiles {
			sum += tile.Population
		}
		if sum != setup.Population {
			t.Errorf("%s: tile population sum %d, want %d", setup.ID, sum, setup.Population)
		}
		if !tilesConnected(tiles) {
			t.Errorf("%s: starting tiles are not connected", setup.ID)
		}
	}

	if got, want := len(world.Tribes()), wantTiles-ownedTotal-world.SeaTiles(); got != want {
		t.Errorf("tribes = %d, want %d", got, want)
	}
	if world.SeaTiles() == 0 {
		t.Error("outer ring must be sea")
	}
}

func tilesConnected(tiles []*Tile) bool {
	if len(tiles) == 0 {
		return true
	}
	set := map[[2]int]bool{}
	for _, tile := range tiles {
		set[[2]int{tile.Q, tile.R}] = true
	}
	visited := map[[2]int]bool{}
	queue := [][2]int{{tiles[0].Q, tiles[0].R}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur] {
			continue
		}
		visited[cur] = true
		for _, d := range axialDirections {
			next := [2]int{cur[0] + d[0], cur[1] + d[1]}
			if set[next] && !visited[next] {
				queue = append(queue, next)
			}
		}
	}
	return len(visited) == len(set)
}

func TestGenerateWorldClampsStartTiles(t *testing.T) {
	world := GenerateWorld(5, []CountrySetup{
		{ID: "LOW", StartTiles: 0, Population: 5000},
		{ID: "HIGH", StartTiles: 99, Population: 15000},
	})
	if got := len(world.TilesByOwner("LOW")); got != 1 {
		t.Errorf("LOW owns %d tiles, want 1", got)
	}
	if got := len(world.TilesByOwner("HIGH")); got != MaxStartTiles {
		t.Errorf("HIGH owns %d tiles, want %d", got, MaxStartTiles)
	}
}

func TestGenerateWorldTribesVariety(t *testing.T) {
	var minPop, maxPop int
	var totalTribes int
	sawSmall, sawHuge := false, false
	traitSeen := map[string]bool{}

	for seed := int64(1); seed <= 15; seed++ {
		world := GenerateWorld(seed, testSetups())
		names := map[string]bool{} // уникальность имён — в пределах одного мира
		for _, tribe := range world.Tribes() {
			totalTribes++
			pop := tribe.Population
			if pop < 200 {
				t.Fatalf("seed %d: tribe %s population %d is too small", seed, tribe.Name, pop)
			}
			if pop <= 4000 {
				sawSmall = true
			}
			if pop >= 20000 {
				sawHuge = true
			}
			if minPop == 0 || pop < minPop {
				minPop = pop
			}
			if pop > maxPop {
				maxPop = pop
			}
			if names[tribe.Name] {
				t.Errorf("seed %d: duplicate tribe name %q", seed, tribe.Name)
			}
			names[tribe.Name] = true
			traitSeen[tribe.Trait] = true

			if len(tribe.Attitude) != 3 {
				t.Errorf("tribe %s: expected attitude to all 3 countries, got %d", tribe.Name, len(tribe.Attitude))
			}
			for country, value := range tribe.Attitude {
				if value < -10 || value > 10 {
					t.Errorf("tribe %s: attitude to %s = %d out of range", tribe.Name, country, value)
				}
			}
		}
	}

	if !sawSmall {
		t.Error("expected small tribes (<= 4000)")
	}
	if !sawHuge {
		t.Errorf("expected huge tribes (>= 20000), max seen = %d", maxPop)
	}
	if totalTribes == 0 {
		t.Fatal("no tribes generated")
	}
	if minPop >= maxPop {
		t.Errorf("expected population spread, got min=%d max=%d", minPop, maxPop)
	}
	if len(traitSeen) < 4 {
		t.Errorf("expected variety of tribe traits, got %v", traitSeen)
	}
}

func TestGenerateWorldIgnoresExtraCountries(t *testing.T) {
	world := GenerateWorld(1, []CountrySetup{{ID: "RUS", StartTiles: 2, Population: 12000}})
	if got := len(world.TilesByOwner("RUS")); got != 2 {
		t.Errorf("RUS owns %d tiles, want 2", got)
	}
	owned := 0
	for _, tile := range world.Tiles {
		if tile.Owner != "" {
			owned++
			if tile.Owner != "RUS" {
				t.Errorf("unexpected owner %q", tile.Owner)
			}
		}
	}
	if owned != 2 {
		t.Errorf("owned tiles = %d, want 2", owned)
	}
	if len(world.Tribes()) != len(world.Tiles)-2-world.SeaTiles() {
		t.Errorf("all non-owned land tiles must host tribes")
	}
}

func TestApplyTileYields(t *testing.T) {
	e := newTestEngine(t)

	for _, id := range e.CountryIDs() {
		country := e.Countries[id]
		neutralModifiers(country)

		// Посчитаем ожидаемую прибавку по гексам страны (с погодой и памятниками).
		weather := e.WeatherCells()
		want := map[string]float64{}
		for _, tile := range e.World.TilesByOwner(id) {
			factor := weatherMultiplier(weather, tile.Q, tile.R)
			if tile.Landmark != "" {
				factor *= 1.1
			}
			if tile.Terrain == TerrainSea {
				continue
			}
			factor *= e.logisticsMultiplier(country, tile)
			for key, amount := range tile.Yield {
				want[key] += amount * factor
			}
		}
		if len(want) == 0 {
			t.Fatalf("%s: world has no yields at all", id)
		}

		before := map[string]float64{}
		for key, res := range country.Resources {
			before[key] = res.Quantity
		}

		e.applyTileYields(country)

		for key, add := range want {
			res, ok := country.Resources[key]
			if !ok {
				t.Errorf("%s: resource %q was not created", id, key)
				continue
			}
			if res.Name == "" || res.Name == key {
				t.Errorf("%s: resource %q has no display name", id, key)
			}
			got := res.Quantity - before[key]
			if diff := got - add; diff > 1e-9 || diff < -1e-9 {
				t.Errorf("%s.%s: added %v, want %v", id, key, got, add)
			}
		}
	}
}

func TestTickAccruesTileYields(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}

	// Ищем страну, у которой есть хотя бы один пшеничный гекс.
	var rus *Country
	for _, id := range e.CountryIDs() {
		sum := 0.0
		for _, tile := range e.World.TilesByOwner(id) {
			sum += tile.Yield["wheat"]
		}
		if sum > 0 {
			rus = e.Countries[id]
			break
		}
	}
	if rus == nil {
		t.Skip("seed produced no country with wheat tiles")
	}
	neutralModifiers(rus)

	weather := e.WeatherCells()
	tileWheat := 0.0
	for _, tile := range e.World.TilesByOwner(rus.ID) {
		factor := weatherMultiplier(weather, tile.Q, tile.R)
		if tile.Landmark != "" {
			factor *= 1.1
		}
		if tile.Terrain == TerrainSea {
			continue
		}
		if tile.Owner != rus.ID {
			continue
		}
		factor *= e.logisticsMultiplier(rus, tile)
		tileWheat += tile.Yield["wheat"] * factor
	}
	wheatBefore := resourceQuantity(rus, "wheat")

	e.Tick()

	// Затухание + базовая добыча - потребление населением + доход гексов.
	want := wheatBefore*resourceDecayRate + 10 - float64(rus.Population)*wheatConsumptionPerCapita + tileWheat
	if got := resourceQuantity(rus, "wheat"); !almostEqual(got, want) {
		t.Fatalf("wheat after tick = %v, want %v", got, want)
	}
}

func TestGenerateWorldManyCountries(t *testing.T) {
	e := NewEngine(42)
	wantTiles := 1 + 3*e.World.Radius*(e.World.Radius+1)
	if len(e.World.Tiles) != wantTiles {
		t.Fatalf("world has %d tiles, want %d (radius %d)", len(e.World.Tiles), wantTiles, e.World.Radius)
	}
	if e.World.Radius <= WorldRadius {
		t.Errorf("world for %d countries must be bigger than the minimal one: radius %d", DefaultCountryCount, e.World.Radius)
	}

	owned := 0
	ownerOf := map[[2]int]string{}
	for _, id := range e.CountryIDs() {
		tiles := e.World.TilesByOwner(id)
		if len(tiles) < 1 || len(tiles) > MaxStartTiles {
			t.Errorf("%s owns %d tiles, want 1..%d", id, len(tiles), MaxStartTiles)
		}
		if !tilesConnected(tiles) {
			t.Errorf("%s: starting tiles are not connected", id)
		}
		for _, tile := range tiles {
			key := [2]int{tile.Q, tile.R}
			if other, dup := ownerOf[key]; dup {
				t.Errorf("tile %v claimed by both %s and %s", key, other, id)
			}
			ownerOf[key] = id
		}
		owned += len(tiles)
	}
	if owned != len(ownerOf) {
		t.Errorf("owned tiles mismatch: %d vs %d", owned, len(ownerOf))
	}
	if got, want := len(e.World.Tribes()), len(e.World.Tiles)-owned-e.World.SeaTiles(); got != want {
		t.Errorf("tribes = %d, want %d", got, want)
	}
}

func TestGenerateCountriesDeterministicAndVaried(t *testing.T) {
	a, _ := GenerateCountries(77, DefaultCountryCount)
	b, _ := GenerateCountries(77, DefaultCountryCount)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed must generate identical countries")
	}
	c, _ := GenerateCountries(78, DefaultCountryCount)
	if reflect.DeepEqual(a, c) {
		t.Fatal("different seeds should generate different countries")
	}

	names := map[string]bool{}
	colors := map[string]bool{}
	templates := map[string]bool{}
	for _, country := range a {
		if names[country.Name] {
			t.Errorf("duplicate country name %q", country.Name)
		}
		names[country.Name] = true
		if colors[country.Color] {
			t.Errorf("duplicate country color %q", country.Color)
		}
		colors[country.Color] = true
		templates[country.Archetype] = true
		if len(country.Color) != 7 || country.Color[0] != '#' {
			t.Errorf("%s: invalid color %q", country.Name, country.Color)
		}
	}
	if len(names) != DefaultCountryCount {
		t.Errorf("generated %d unique names, want %d", len(names), DefaultCountryCount)
	}
	if len(templates) < 3 {
		t.Errorf("expected a variety of archetypes, got %v", templates)
	}
}

func almostEqual(a, b float64) bool {
	d := a - b
	return d < 1e-6 && d > -1e-6
}
