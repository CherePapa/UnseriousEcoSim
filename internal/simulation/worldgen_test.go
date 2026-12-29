package simulation

import "testing"

func manyCountrySetups(n int) []CountrySetup {
	out := make([]CountrySetup, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, CountrySetup{ID: string(rune('A'+i/26)) + string(rune('A'+i%26)), StartTiles: 1, Population: 10000})
	}
	return out
}

func TestGenerateWorldRangesAndRivers(t *testing.T) {
	world := GenerateWorld(42, manyCountrySetups(22))
	// 0.22: карта стала просторнее — для 22 стран радиус 14 (631 гекс).
	if world.Radius != 14 {
		t.Fatalf("radius = %d, want 14", world.Radius)
	}
	counts := map[Terrain]int{}
	riverTiles := 0
	land := 0
	idx := map[[2]int]*Tile{}
	for _, tile := range world.Tiles {
		idx[[2]int{tile.Q, tile.R}] = tile
	}
	for _, tile := range world.Tiles {
		counts[tile.Terrain]++
		if tile.Terrain != TerrainSea {
			land++
		}
		if tile.RiverMask != 0 {
			riverTiles++
			if tile.RiverMask&^uint8(0x3F) != 0 {
				t.Errorf("tile (%d;%d) has river bits outside 6 edges: %06b", tile.Q, tile.R, tile.RiverMask)
			}
			if !tile.HasRiver() {
				t.Errorf("HasRiver must be true for tile with mask %06b", tile.RiverMask)
			}
			for i := 0; i < 6; i++ {
				if !tile.RiverEdge(i) {
					continue
				}
				nb := idx[[2]int{tile.Q + riverNeighborDirs[i][0], tile.R + riverNeighborDirs[i][1]}]
				if nb == nil {
					t.Errorf("river edge %d of (%d;%d) leads outside the map", i, tile.Q, tile.R)
					continue
				}
				if nb.Terrain != TerrainSea && nb.RiverMask&(1<<uint((i+3)%6)) == 0 {
					t.Errorf("river edge (%d;%d) edge %d is not mirrored on neighbour", tile.Q, tile.R, i)
				}
			}
		}
	}
	if counts[TerrainMountains] < 15 || counts[TerrainHills] < 10 || counts[TerrainForest] < 20 ||
		counts[TerrainPlains] < 15 || counts[TerrainPasture] < 15 {
		t.Errorf("terrain too scarce: mountains=%d hills=%d forest=%d plains=%d pasture=%d",
			counts[TerrainMountains], counts[TerrainHills], counts[TerrainForest], counts[TerrainPlains], counts[TerrainPasture])
	}
	if counts[TerrainMountains] > land*40/100 {
		t.Errorf("mountains cover too much land: %d of %d", counts[TerrainMountains], land)
	}
	// Горные хребты: хотя бы часть гор стоит цепочками, а не одиночками.
	mountainChain := 0
	for _, tile := range world.Tiles {
		if tile.Terrain != TerrainMountains {
			continue
		}
		n := 0
		for _, d := range riverNeighborDirs {
			if nb := idx[[2]int{tile.Q + d[0], tile.R + d[1]}]; nb != nil && nb.Terrain == TerrainMountains {
				n++
			}
		}
		if n >= 2 {
			mountainChain++
		}
	}
	if mountainChain < 8 {
		t.Errorf("mountains do not form ranges: only %d tiles have 2+ mountain neighbours", mountainChain)
	}
	if riverTiles < 20 {
		t.Errorf("too few river tiles: %d, want at least 20", riverTiles)
	}
	// Разные seed дают разные рельефы и реки.
	other := GenerateWorld(2026, manyCountrySetups(22))
	otherRivers := 0
	for _, tile := range other.Tiles {
		if tile.RiverMask != 0 {
			otherRivers++
		}
	}
	if otherRivers < 20 {
		t.Errorf("seed 2026 has too few rivers: %d", otherRivers)
	}
	sameTerrain := 0
	for i := range world.Tiles {
		if i < len(other.Tiles) && world.Tiles[i].Terrain == other.Tiles[i].Terrain {
			sameTerrain++
		}
	}
	if sameTerrain > len(world.Tiles)*80/100 {
		t.Errorf("seeds produce too similar terrain: %d/%d same", sameTerrain, len(world.Tiles))
	}
}

func TestEnsureRiversForOldWorld(t *testing.T) {
	world := GenerateWorld(7, testSetups())
	for _, tile := range world.Tiles {
		tile.RiverMask = 0
	}
	world.EnsureRivers()
	riverTiles := 0
	for _, tile := range world.Tiles {
		if tile.RiverMask != 0 {
			riverTiles++
		}
	}
	if riverTiles == 0 {
		t.Error("EnsureRivers must lay rivers in old worlds")
	}
	snapshot := make([]uint8, len(world.Tiles))
	for i, tile := range world.Tiles {
		snapshot[i] = tile.RiverMask
	}
	world.EnsureRivers()
	for i, tile := range world.Tiles {
		if tile.RiverMask != snapshot[i] {
			t.Errorf("EnsureRivers must be idempotent: tile %d changed %06b -> %06b", i, snapshot[i], tile.RiverMask)
		}
	}
}
