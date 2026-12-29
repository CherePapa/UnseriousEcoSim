package simulation

import "testing"

// TestCountryCountGeneration (0.22): число государств настраивается (6–30),
// карта растёт вместе с ним, а столицы не толпятся вплотную друг к другу.
func TestCountryCountGeneration(t *testing.T) {
	wantRadius := map[int]int{6: 7, 10: 9, 14: 11, 18: 12, 22: 14, 26: 15, 30: 16}
	for _, count := range AllowedCountryCounts() {
		e := NewEngineWithCountries(42, count)
		if len(e.Countries) != count {
			t.Errorf("count %d: got %d countries", count, len(e.Countries))
		}
		if e.World == nil {
			t.Fatalf("count %d: nil world", count)
		}
		if e.World.Radius != wantRadius[count] {
			t.Errorf("count %d: radius = %d, want %d", count, e.World.Radius, wantRadius[count])
		}
		wantTiles := 1 + 3*e.World.Radius*(e.World.Radius+1)
		if len(e.World.Tiles) != wantTiles {
			t.Errorf("count %d: tiles = %d, want %d", count, len(e.World.Tiles), wantTiles)
		}
		if len(e.CountryIDs()) != count {
			t.Errorf("count %d: CountryIDs len = %d", count, len(e.CountryIDs()))
		}
		// У каждой страны есть столица и стартовые гексы.
		capitals := map[[2]int]bool{}
		for _, id := range e.CountryIDs() {
			c := e.Countries[id]
			if c == nil || !c.HasCapital {
				t.Fatalf("count %d: country %s has no capital", count, id)
			}
			key := [2]int{c.CapitalQ, c.CapitalR}
			if capitals[key] {
				t.Errorf("count %d: two countries share capital at %v", count, key)
			}
			capitals[key] = true
			if tiles := len(e.World.TilesByOwner(id)); tiles < 1 || tiles > MaxStartTiles {
				t.Errorf("count %d: %s owns %d tiles", count, id, tiles)
			}
		}
	}
}

// TestCountryCountNormalizeAndSpaciousDefault: неизвестное число государств
// превращается в 22, а мир по умолчанию стал просторнее прежнего (радиус 14,
// 631 гекс, больше племён и места между столицами).
func TestCountryCountNormalizeAndSpaciousDefault(t *testing.T) {
	for _, bad := range []int{-1, 0, 2, 7, 21, 23, 31, 99} {
		if got := NormalizeCountryCount(bad); got != DefaultCountryCount {
			t.Errorf("NormalizeCountryCount(%d) = %d, want %d", bad, got, DefaultCountryCount)
		}
	}
	for _, ok := range AllowedCountryCounts() {
		if got := NormalizeCountryCount(ok); got != ok {
			t.Errorf("NormalizeCountryCount(%d) = %d", ok, got)
		}
	}
	e := NewEngine(42)
	if e.World.Radius != 14 || len(e.World.Tiles) != 631 {
		t.Fatalf("default world must be spacious: radius=%d tiles=%d", e.World.Radius, len(e.World.Tiles))
	}
	if len(e.Countries) != DefaultCountryCount {
		t.Fatalf("default countries = %d, want %d", len(e.Countries), DefaultCountryCount)
	}
	// 0.22: державы расселены небольшими группами по 2–3: у каждой есть
	// сосед для дипломатии, но не больше двух, а между группами — простор.
	ids := e.CountryIDs()
	adjacentPairs := 0
	maxCapitalDist := 0
	for i := 0; i < len(ids); i++ {
		nb := len(e.BorderCountries(ids[i]))
		if nb < 1 || nb > 2 {
			t.Errorf("%s has %d border neighbours, want 1..2 (small cluster)", ids[i], nb)
		}
		a := e.Countries[ids[i]]
		for j := i + 1; j < len(ids); j++ {
			b := e.Countries[ids[j]]
			d := axialDistance(a.CapitalQ, a.CapitalR, b.CapitalQ, b.CapitalR)
			if d == 1 {
				adjacentPairs++
			}
			if d > maxCapitalDist {
				maxCapitalDist = d
			}
		}
	}
	if adjacentPairs <= 0 || adjacentPairs > len(ids) {
		t.Errorf("unexpected number of adjacent capital pairs: %d (22 countries must form small clusters, not one crowd)", adjacentPairs)
	}
	if maxCapitalDist < e.World.Radius-1 {
		t.Errorf("capitals are still crowded: max distance %d on radius %d", maxCapitalDist, e.World.Radius)
	}
	// Племён на просторной карте заметно больше, чем было на старой (397 гексов).
	if len(e.World.Tribes()) < 300 {
		t.Errorf("expected many tribes on the spacious map, got %d", len(e.World.Tribes()))
	}
}

// TestCountryCountDeterministic: одинаковый seed и число стран дают один мир,
// разные числа — разное количество держав.
func TestCountryCountDeterministic(t *testing.T) {
	a := NewEngineWithCountries(777, 10)
	b := NewEngineWithCountries(777, 10)
	if a.World.Radius != b.World.Radius || len(a.World.Tiles) != len(b.World.Tiles) || len(a.Countries) != len(b.Countries) {
		t.Fatal("same seed and count must produce identical worlds")
	}
	for _, id := range a.CountryIDs() {
		if a.Countries[id].Name != b.Countries[id].Name || a.Countries[id].Population != b.Countries[id].Population {
			t.Errorf("country %s differs between identical runs", id)
		}
	}
	c := NewEngineWithCountries(777, 14)
	if len(c.Countries) != 14 || len(a.Countries) != 10 {
		t.Errorf("different counts must produce different sizes: %d vs %d", len(a.Countries), len(c.Countries))
	}
}
