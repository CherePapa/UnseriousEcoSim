package simulation

import (
	"math"
	"math/rand"
	"sort"
)

// Процедурная генерация рельефа в духе Civ 5 (0.10.1): вместо разрозненных
// пятен — связные горные хребты, холмы вокруг них, лесные и засушливые
// области, редкие внутренние озёра/моря и реки, текущие от гор к воде по
// рёбрам гексов. Генерация полностью детерминирована от seed.

// riverNeighborDirs — направления соседей по стороне гекса i (совпадает с
// порядком рёбер в интерфейсе: 0=ЮВ, 1=ЮЗ, 2=З, 3=СЗ, 4=СВ, 5=В).
var riverNeighborDirs = [6][2]int{{0, 1}, {-1, 1}, {-1, 0}, {0, -1}, {1, -1}, {1, 0}}

func riverEdgeIndexForDir(dq, dr int) int {
	for i, d := range riverNeighborDirs {
		if d[0] == dq && d[1] == dr {
			return i
		}
	}
	return -1
}

func cellHash(ix, iy int, seed uint64) float64 {
	h := uint64(uint32(ix))*0x9E3779B185EBCA87 ^ uint64(uint32(iy))*0xC2B2AE3D27D4EB4F ^ seed*0x165667B19E3779F9
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return float64(h>>11) / float64(uint64(1)<<53)
}

func smoothstep01(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

func valueNoise2D(x, y float64, seed uint64) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	tx, ty := smoothstep01(x-x0), smoothstep01(y-y0)
	ix, iy := int(x0), int(y0)
	a := cellHash(ix, iy, seed)
	b := cellHash(ix+1, iy, seed)
	c := cellHash(ix, iy+1, seed)
	d := cellHash(ix+1, iy+1, seed)
	top := a + (b-a)*tx
	bot := c + (d-c)*tx
	return top + (bot-top)*ty
}

func fbm2D(x, y float64, seed uint64, octaves int) float64 {
	amp, freq, sum, norm := 1.0, 1.0, 0.0, 0.0
	for i := 0; i < octaves; i++ {
		sum += amp * valueNoise2D(x*freq, y*freq, seed+uint64(i)*7919)
		norm += amp
		amp *= 0.5
		freq *= 2.03
	}
	if norm <= 0 {
		return 0
	}
	return sum / norm
}

type mountainRidge struct {
	ax, ay, bx, by float64
	width          float64
}

type terrainField struct {
	seedElev   uint64
	seedMoist  uint64
	seedDetail uint64
	ridges     []mountainRidge
}

func newTerrainField(rng *rand.Rand, radius int) terrainField {
	f := terrainField{
		seedElev:   rng.Uint64(),
		seedMoist:  rng.Uint64(),
		seedDetail: rng.Uint64(),
	}
	ridgeCount := 3 + rng.Intn(2)
	scale := float64(radius)
	for i := 0; i < ridgeCount; i++ {
		angle := rng.Float64() * math.Pi
		centerAngle := rng.Float64() * 2 * math.Pi
		centerDist := rng.Float64() * scale * 0.95
		cx, cy := math.Cos(centerAngle)*centerDist, math.Sin(centerAngle)*centerDist
		halfLen := scale * (0.8 + rng.Float64()*0.5)
		dx, dy := math.Cos(angle)*halfLen, math.Sin(angle)*halfLen
		width := scale * (0.16 + rng.Float64()*0.1)
		if width < 1.4 {
			width = 1.4
		}
		f.ridges = append(f.ridges, mountainRidge{
			ax: cx - dx, ay: cy - dy, bx: cx + dx, by: cy + dy, width: width,
		})
	}
	return f
}

func (f terrainField) ridgeValue(x, y float64) float64 {
	best := 0.0
	for idx, rg := range f.ridges {
		vx, vy := rg.bx-rg.ax, rg.by-rg.ay
		segLen2 := vx*vx + vy*vy
		if segLen2 <= 1e-9 {
			continue
		}
		t := ((x-rg.ax)*vx + (y-rg.ay)*vy) / segLen2
		// Тапер по концам хребта, чтобы горы не обрывались стеной.
		endTaper := smoothstep01(t/0.14) * smoothstep01((1-t)/0.14)
		if endTaper <= 0 {
			continue
		}
		tc := math.Max(0, math.Min(1, t))
		px, py := rg.ax+vx*tc, rg.ay+vy*tc
		// Извилистость хребта: смещаем поперечную координату шумом.
		signed := (x-px)*(-vy) + (y-py)*vx
		if segLen2 > 0 {
			signed /= math.Sqrt(segLen2)
		}
		wobble := (valueNoise2D(x*0.34+float64(idx)*17.3, y*0.34-float64(idx)*9.1, f.seedDetail+31) - 0.5) * rg.width * 1.15
		d := math.Abs(signed + wobble)
		v := 1 - d/rg.width
		if v <= 0 {
			continue
		}
		v = math.Min(1, v*1.25) * endTaper
		if v > best {
			best = v
		}
	}
	return best
}

// terrainAt вычисляет местность гекса по связному шумовому полю и хребтам.
func (f terrainField) terrainAt(q, r, dist, radius int) Terrain {
	if dist >= radius {
		return TerrainSea
	}
	x := math.Sqrt(3) * (float64(q) + float64(r)/2)
	y := 1.5 * float64(r)
	elev := fbm2D(x*0.135+11.7, y*0.135-4.2, f.seedElev, 4)
	moist := fbm2D(x*0.16-23.1, y*0.16+9.4, f.seedMoist, 4)
	detail := valueNoise2D(x*0.62+3.3, y*0.62-7.7, f.seedDetail)
	ridge := f.ridgeValue(x, y)
	// Внутренние озёра и моря в самых низких котловинах (не у самого края).
	if dist <= radius-2 && elev < 0.105 && ridge < 0.12 {
		return TerrainSea
	}
	score := elev*0.46 + ridge*0.76 + (detail-0.5)*0.07
	switch {
	case ridge > 0.64 || score > 0.87:
		return TerrainMountains
	case ridge > 0.28 || score > 0.58:
		return TerrainHills
	case moist > 0.53:
		return TerrainForest
	case moist < 0.4:
		return TerrainPlains
	default:
		return TerrainPasture
	}
}

func riverElevation(t *Tile) float64 {
	if t == nil {
		return 0
	}
	switch t.Terrain {
	case TerrainSea:
		return 0
	case TerrainPlains:
		return 0.25
	case TerrainPasture:
		return 0.3
	case TerrainForest:
		return 0.45
	case TerrainHills:
		return 0.68
	case TerrainMountains:
		return 1
	default:
		return 0.35
	}
}

// GenerateRivers прокладывает реки от гор к морю/озёрам по рёбрам гексов.
// Возвращает число проложенных рек. Не трогает основной ГПСЧ мира.
func GenerateRivers(world *World, seed int64) int {
	if world == nil || len(world.Tiles) == 0 {
		return 0
	}
	rng := rand.New(rand.NewSource(seed ^ 0x517cc1b727220a95))
	index := make(map[[2]int]*Tile, len(world.Tiles))
	for _, t := range world.Tiles {
		if t == nil {
			continue
		}
		t.RiverMask = 0
		index[[2]int{t.Q, t.R}] = t
	}
	// Расстояние по суше до ближайшей воды (моря/озера).
	dist := make(map[[2]int]int, len(world.Tiles))
	queue := make([][2]int, 0, len(world.Tiles))
	for _, t := range world.Tiles {
		if t != nil && t.Terrain == TerrainSea {
			key := [2]int{t.Q, t.R}
			dist[key] = 0
			queue = append(queue, key)
		}
	}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		d := dist[cur]
		for _, dir := range riverNeighborDirs {
			nb := [2]int{cur[0] + dir[0], cur[1] + dir[1]}
			t := index[nb]
			if t == nil || t.Terrain == TerrainSea {
				continue
			}
			if _, ok := dist[nb]; ok {
				continue
			}
			dist[nb] = d + 1
			queue = append(queue, nb)
		}
	}
	// Истоки — дальние от воды горы, а если гор мало — просто высокие гексы.
	var sources []*Tile
	for _, t := range world.Tiles {
		if t == nil || t.Terrain != TerrainMountains {
			continue
		}
		if d, ok := dist[[2]int{t.Q, t.R}]; ok && d >= 3 {
			sources = append(sources, t)
		}
	}
	if len(sources) == 0 {
		for _, t := range world.Tiles {
			if t == nil || t.Terrain == TerrainSea {
				continue
			}
			if d, ok := dist[[2]int{t.Q, t.R}]; ok && d >= 3 {
				sources = append(sources, t)
			}
		}
	}
	sort.SliceStable(sources, func(i, j int) bool {
		di := dist[[2]int{sources[i].Q, sources[i].R}]
		dj := dist[[2]int{sources[j].Q, sources[j].R}]
		if di != dj {
			return di > dj
		}
		if sources[i].Q != sources[j].Q {
			return sources[i].Q < sources[j].Q
		}
		return sources[i].R < sources[j].R
	})
	maxRivers := 5 + world.Radius/4
	var chosen []*Tile
	for _, s := range sources {
		if len(chosen) >= maxRivers {
			break
		}
		tooClose := false
		for _, c := range chosen {
			if axialDistance(s.Q, s.R, c.Q, c.R) < 3 {
				tooClose = true
				break
			}
		}
		if tooClose {
			continue
		}
		chosen = append(chosen, s)
	}
	made := 0
	for _, src := range chosen {
		cur := src
		curKey := [2]int{cur.Q, cur.R}
		visited := map[[2]int]bool{curKey: true}
		marked := false
		usedEdges := map[[2]int]bool{}
		sameLevelSteps := 0
		for steps := 0; steps < world.Radius*5; steps++ {
			d, ok := dist[curKey]
			if !ok || d <= 0 {
				break
			}
			// Иногда река делает изгиб вдоль того же уровня расстояния до воды.
			wantDist := d - 1
			if sameLevelSteps < 3 && rng.Float64() < 0.48 {
				wantDist = d
			}
			var best []*Tile
			var bestDirs [][2]int
			bestElev := math.Inf(1)
			for _, dir := range riverNeighborDirs {
				nb := [2]int{curKey[0] + dir[0], curKey[1] + dir[1]}
				nt := index[nb]
				if nt == nil {
					continue
				}
				nd, ok := dist[nb]
				if !ok || nd != wantDist {
					continue
				}
				if wantDist == d && (nt.Terrain == TerrainSea || visited[nb]) {
					continue
				}
				e := riverElevation(nt) + (cellHash(nb[0], nb[1], uint64(seed)+uint64(steps)*131+uint64(rng.Intn(997)))-0.5)*0.22
				if e < bestElev-1e-9 {
					bestElev = e
					best = []*Tile{nt}
					bestDirs = [][2]int{dir}
				} else if math.Abs(e-bestElev) <= 1e-9 {
					best = append(best, nt)
					bestDirs = append(bestDirs, dir)
				}
			}
			if len(best) == 0 && wantDist == d {
				// Изгиб не сложился — идём к воде кратчайшим путём.
				sameLevelSteps = 2
				for _, dir := range riverNeighborDirs {
					nb := [2]int{curKey[0] + dir[0], curKey[1] + dir[1]}
					nt := index[nb]
					if nt == nil {
						continue
					}
					nd, ok := dist[nb]
					if !ok || nd != d-1 {
						continue
					}
					e := riverElevation(nt)
					if e < bestElev {
						bestElev = e
						best = []*Tile{nt}
						bestDirs = [][2]int{dir}
					}
				}
			}
			if len(best) == 0 {
				break
			}
			pick := rng.Intn(len(best))
			next, dir := best[pick], bestDirs[pick]
			if wantDist == d {
				sameLevelSteps++
			} else {
				sameLevelSteps = 0
			}
			edgeA := riverEdgeIndexForDir(dir[0], dir[1])
			if edgeA < 0 {
				break
			}
			edgeKey := [2]int{curKey[0]*2 + dir[0], curKey[1]*2 + dir[1]}
			if !usedEdges[edgeKey] {
				usedEdges[edgeKey] = true
				cur.RiverMask |= 1 << uint(edgeA)
				if next.Terrain != TerrainSea {
					next.RiverMask |= 1 << uint((edgeA+3)%6)
				}
				marked = true
			}
			if next.Terrain == TerrainSea {
				break
			}
			cur = next
			curKey = [2]int{cur.Q, cur.R}
			visited[curKey] = true
		}
		if marked {
			made++
		}
	}
	return made
}

// EnsureRivers прокладывает реки в старых мирах, где их ещё нет (сейвы до 0.10.1).
func (w *World) EnsureRivers() {
	if w == nil || len(w.Tiles) == 0 {
		return
	}
	for _, t := range w.Tiles {
		if t != nil && t.RiverMask != 0 {
			return
		}
	}
	seed := int64(0)
	for _, t := range w.Tiles {
		if t != nil {
			seed = seed*31 + int64(t.Q*7+t.R*13) + 17
		}
	}
	GenerateRivers(w, seed)
}
