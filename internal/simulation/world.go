package simulation

import (
	"math"
	"math/rand"
	"sort"
)

// Terrain — тип местности гекса.
type Terrain string

const (
	TerrainPlains    Terrain = "plains"
	TerrainForest    Terrain = "forest"
	TerrainPasture   Terrain = "pasture"
	TerrainHills     Terrain = "hills"
	TerrainMountains Terrain = "mountains"
	TerrainSea       Terrain = "sea"
)

var terrainTitles = map[Terrain]string{
	TerrainPlains:    "Равнины",
	TerrainForest:    "Лес",
	TerrainPasture:   "Пастбища",
	TerrainHills:     "Холмы",
	TerrainMountains: "Горы",
	TerrainSea:       "Море",
}

// Title возвращает название местности для интерфейса.
func (t Terrain) Title() string {
	if title, ok := terrainTitles[t]; ok {
		return title
	}
	return string(t)
}

// Yields — сколько ресурсов гекс даёт владельцу за один тик.
func (t Terrain) Yields() map[string]float64 {
	switch t {
	case TerrainPlains:
		return map[string]float64{"wheat": 2}
	case TerrainForest:
		return map[string]float64{"wood": 2}
	case TerrainPasture:
		return map[string]float64{"wool": 2}
	case TerrainHills:
		return map[string]float64{"coal": 1, "iron": 1, "stone": 1}
	case TerrainMountains:
		return map[string]float64{"iron": 2, "stone": 1}
	default:
		return nil
	}
}

// Tile — один гекс мира (в дальнейшем — провинция).
type Tile struct {
	Q          int                `json:"q"`
	R          int                `json:"r"`
	Terrain    Terrain            `json:"terrain"`
	Owner      string             `json:"owner,omitempty"`
	Population int                `json:"population"`
	PopFlow    int                `json:"pop_flow,omitempty"` // чистое переселение за прошлую перепись
	Wonder     string             `json:"wonder,omitempty"`   // ID построенного великого чуда
	Yield      map[string]float64 `json:"yield,omitempty"`
	// Tribe заполнен только у нейтральных гексов, где живёт племя.
	Tribe *Tribe `json:"tribe,omitempty"`
	// Buildings — ID построек, возведённых на гексе.
	Buildings []string `json:"buildings,omitempty"`
	// Feature — чудо природы на гексе (ID из каталога чудес), если есть.
	Feature string `json:"feature,omitempty"`
	// Landmark — памятное место с историей («Место Великого Пожара»).
	Landmark string `json:"landmark,omitempty"`
	// Road — проложенная дорога: +10% к доходу и ближе к столице.
	Road bool `json:"road,omitempty"`
	// DivineHoly — 0.38: земля освящена богом (постоянная святыня на карте).
	DivineHoly bool `json:"divine_holy,omitempty"`
	// City — уровень города на гексе (0..3), растёт с населением.
	City int `json:"city,omitempty"`
	// 0.9: имя города, благоустройство, устав и здания сословий.
	CityName         string   `json:"city_name,omitempty"`
	CityProsperity   int      `json:"city_prosperity,omitempty"`
	CitySpecialty    string   `json:"city_specialty,omitempty"`
	CityBuildings    []string `json:"city_buildings,omitempty"`
	CityBuilding     string   `json:"city_building,omitempty"`
	CityBuildingDays int      `json:"city_building_days,omitempty"`
	// 0.37 «Города и власть»: верность города и состояние мятежа.
	CityLoyalty       float64 `json:"city_loyalty,omitempty"`        // 0..100
	CityLoyaltyInit   bool    `json:"city_loyalty_init,omitempty"`   // шкала уже заведена
	CityRiotPressure  int     `json:"city_riot_pressure,omitempty"`  // дней подряд ниже порога
	CityRebelStage    int     `json:"city_rebel_stage,omitempty"`    // 0 — мир, 1 — бунт, 2 — восстание
	CityRebelDays     int     `json:"city_rebel_days,omitempty"`     // дней в текущей стадии
	CityRebelStrength float64 `json:"city_rebel_strength,omitempty"` // сила мятежников
	// Оккупация: гекс ещё принадлежит Owner, но занят армией Occupier.
	Occupier       string `json:"occupier,omitempty"`
	Occupation     int    `json:"occupation,omitempty"`      // сколько дней уже идёт закрепление
	OccupationNeed int    `json:"occupation_need,omitempty"` // сколько дней нужно для закрепления
	// Обида гекса после закрепления: 0..100, помнит прежнего владельца.
	Unrest      int    `json:"unrest,omitempty"`
	UnrestStage int    `json:"unrest_stage,omitempty"` // 0/1/2 — какие пороги событий уже отыграны
	FormerOwner string `json:"former_owner,omitempty"`
	// RiverMask — рёбра гекса, по которым течёт река (бит i = ребро i).
	RiverMask uint8 `json:"river_mask,omitempty"`
}

// HasRiver сообщает, проходит ли по границе гекса река.
func (t *Tile) HasRiver() bool { return t != nil && t.RiverMask != 0 }

// RiverEdge сообщает, течёт ли река по ребру i (0..5).
func (t *Tile) RiverEdge(i int) bool {
	return t != nil && i >= 0 && i < 6 && t.RiverMask&(1<<uint(i)) != 0
}

// World — гекс-карта мира.
type World struct {
	Radius int     `json:"radius"`
	Tiles  []*Tile `json:"tiles"`

	// Индекс «страна → её гексы» (не сериализуется, пересобирается лениво).
	ownerIndex map[string][]*Tile
}

// WorldRadius — минимальный радиус мира: 1 + 3*R*(R+1) = 169 гексов.
const WorldRadius = 7

// worldRadiusFor подбирает радиус карты под число стран:
// примерно 24 гекса на страну (0.22: для 22 стран — радиус 14, 631 гекс),
// чтобы государства не толпились вплотную друг к другу и между ними
// оставалось место для племён и экспансии игрока.
func worldRadiusFor(countries int) int {
	if countries <= 3 {
		return WorldRadius
	}
	r := int(math.Ceil(math.Sqrt(float64(countries) * 24.0 / 3.0)))
	if r < WorldRadius {
		r = WorldRadius
	}
	return r
}

// countryGroupSizes разбивает страны на небольшие группы по 2–3 державы
// (0.22): внутри группы страны соседствуют, а между группами остаётся
// простор с племенами. Сумма размеров равна total.
func countryGroupSizes(total int) []int {
	if total <= 0 {
		return nil
	}
	if total == 1 {
		return []int{1}
	}
	if total == 2 {
		return []int{2}
	}
	groups := int(math.Round(float64(total) / 2.5))
	if groups < 1 {
		groups = 1
	}
	if groups > total/2 {
		groups = total / 2
	}
	sizes := make([]int, groups)
	for i := range sizes {
		sizes[i] = total / groups
	}
	for i := 0; i < total%groups; i++ {
		sizes[i]++
	}
	return sizes
}

// MaxStartTiles — максимум стартовых гексов у страны.
const MaxStartTiles = 3

// CountrySetup — параметры страны для генерации мира.
type CountrySetup struct {
	ID         string
	StartTiles int
	Population int
}

// axialDirections — шесть соседей гекса в аксиальных координатах.
var axialDirections = [][2]int{{1, 0}, {1, -1}, {0, -1}, {-1, 0}, {-1, 1}, {0, 1}}

// GenerateWorld детерминированно строит гекс-карту радиуса WorldRadius:
// страны получают столицу и 1–3 стартовых гекса, все остальные гексы
// занимают племена с разным населением и характером.
func GenerateWorld(seed int64, countries []CountrySetup) *World {
	rng := rand.New(rand.NewSource(seed))
	radius := worldRadiusFor(len(countries))
	world := &World{Radius: radius}

	index := make(map[[2]int]*Tile, 1+3*radius*(radius+1))
	field := newTerrainField(rng, radius)

	// 1. Рельеф: связные горные хребты, холмы, леса и равнины через
	// многослойный шум (в духе Civ 5). Внешнее кольцо — море, внутри
	// возможны редкие озёра и внутренние моря.
	for r := -radius; r <= radius; r++ {
		qMin := max(-radius, -r-radius)
		qMax := min(radius, -r+radius)
		for q := qMin; q <= qMax; q++ {
			dist := (absInt(q) + absInt(r) + absInt(q+r)) / 2
			tile := &Tile{Q: q, R: r}
			tile.Terrain = field.terrainAt(q, r, dist, radius)
			if tile.Terrain != TerrainSea {
				tile.Yield = tile.Terrain.Yields()
			}
			world.Tiles = append(world.Tiles, tile)
			index[[2]int{q, r}] = tile
		}
	}
	// Реки от гор к морю/озёрам по рёбрам гексов (собственный ГПСЧ, чтобы
	// не сдвигать расстановку стран и племён).
	GenerateRivers(world, seed)

	// 2. Страны: столица + расширение до StartTiles гексов.
	setups := append([]CountrySetup(nil), countries...)
	sort.Slice(setups, func(i, j int) bool { return setups[i].ID < setups[j].ID })
	countryIDs := make([]string, len(setups))
	for i, setup := range setups {
		countryIDs[i] = setup.ID
	}

	occupied := make(map[[2]int]bool, len(setups)*MaxStartTiles)
	// Море считается занятым: страны и племена его не получают.
	for _, tile := range world.Tiles {
		if tile.Terrain == TerrainSea {
			occupied[[2]int{tile.Q, tile.R}] = true
		}
	}
	total := len(setups)
	// 0.22: страны расселяются небольшими группами (по 2–3 державы) вокруг
	// «подсолнуховых» центров. Внутри группы есть соседи для дипломатии и
	// войн, а между группами остаются широкие просторы с племенами — все
	// государства больше не толпятся одним клубком.
	groups := countryGroupSizes(total)
	groupOf := make([]int, total)
	posInGroup := make([]int, total)
	groupStart := 0
	for gi, size := range groups {
		for k := 0; k < size && groupStart < total; k++ {
			groupOf[groupStart] = gi
			posInGroup[groupStart] = k
			groupStart++
		}
	}
	groupAnchor := make(map[int]*Tile, len(groups))
	for i, setup := range setups {
		want := setup.StartTiles
		if want < 1 {
			want = 1
		}
		if want > MaxStartTiles {
			want = MaxStartTiles
		}

		gi := 0
		pos := 0
		if i < len(groupOf) {
			gi, pos = groupOf[i], posInGroup[i]
		}
		var capital *Tile
		if pos > 0 {
			if anchor := groupAnchor[gi]; anchor != nil {
				for attempt := 0; attempt < 6; attempt++ {
					d := axialDirections[(attempt+gi+pos)%len(axialDirections)]
					nq, nr := anchor.Q+d[0], anchor.R+d[1]
					tile := index[[2]int{nq, nr}]
					if tile != nil && !occupied[[2]int{nq, nr}] {
						capital = tile
						break
					}
				}
				if capital == nil {
					capital = nearestFreeTile(index, occupied, anchor.Q, anchor.R)
				}
			}
		}
		if capital == nil {
			// Центр группы — «подсолнух» (золотой угол) по числу групп:
			// чем больше групп, тем шире круг расселения.
			var cq, cr int
			if len(groups) == 1 {
				cq, cr = 0, 0
			} else {
				frac := (float64(gi) + 0.5) / float64(len(groups))
				spread := (float64(radius) - 2.5) * math.Sqrt(frac)
				angle := float64(gi) * 2.399963229728653
				px, py := spread*math.Cos(angle), spread*math.Sin(angle)
				// px, py — в нормализованных координатах: x = √3*(q + r/2), y = 1.5*r.
				rf := py / 1.5
				qf := px/math.Sqrt(3) - rf/2
				cq, cr = axialRound(qf, rf)
			}
			capital = nearestFreeTile(index, occupied, cq, cr)
		}
		if capital == nil {
			continue
		}
		if pos == 0 {
			groupAnchor[gi] = capital
		}
		capital.Owner = setup.ID
		occupied[[2]int{capital.Q, capital.R}] = true
		owned := []*Tile{capital}

		for len(owned) < want {
			candidates := frontierTiles(owned, index, occupied)
			if len(candidates) == 0 {
				break
			}
			next := candidates[rng.Intn(len(candidates))]
			next.Owner = setup.ID
			occupied[[2]int{next.Q, next.R}] = true
			owned = append(owned, next)
		}

		distributePopulation(owned, setup.Population)
	}

	// 3. Племена на всех остальных гексах.
	tribeData := mustTribeData()
	usedNames := make(map[string]bool)
	tribeCounter := 0
	for _, tile := range world.Tiles {
		if tile.Owner != "" || tile.Terrain == TerrainSea {
			continue
		}
		tribeCounter++
		tribe := generateTribe(rng, tribeData, countryIDs, usedNames, tribeCounter)
		tile.Tribe = tribe
		tile.Population = tribe.Population
	}

	// 4. Редкие чудеса природы: бонус к доходу гекса.
	for _, tile := range world.Tiles {
		if tile.Terrain == TerrainSea || rng.Intn(100) >= 4 {
			continue
		}
		feature := featureDefs[rng.Intn(len(featureDefs))]
		tile.Feature = feature.ID
		if tile.Yield == nil {
			tile.Yield = map[string]float64{}
		}
		for key, amount := range feature.YieldBonus {
			tile.Yield[key] += amount
		}
	}

	return world
}

// AxialRound округляет дробные аксиальные координаты до ближайшего гекса
// (нужно интерфейсу, чтобы определять гекс под курсором).
func AxialRound(qf, rf float64) (int, int) {
	return axialRound(qf, rf)
}

// axialRound округляет дробные аксиальные координаты до ближайшего гекса.
func axialRound(qf, rf float64) (int, int) {
	sf := -qf - rf
	rq, rr, rs := math.Round(qf), math.Round(rf), math.Round(sf)
	dq, dr, ds := math.Abs(rq-qf), math.Abs(rr-rf), math.Abs(rs-sf)
	switch {
	case dq > dr && dq > ds:
		rq = -rr - rs
	case dr > ds:
		rr = -rq - rs
	}
	return int(rq), int(rr)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// axialDistance — расстояние между гексами в шагах.
func axialDistance(aq, ar, bq, br int) int {
	dq, dr := aq-bq, ar-br
	return (absInt(dq) + absInt(dr) + absInt(dq+dr)) / 2
}

// nearestFreeTile ищет ближайший свободный гекс к (q, r).
func nearestFreeTile(index map[[2]int]*Tile, occupied map[[2]int]bool, q, r int) *Tile {
	var best *Tile
	bestDist := math.MaxInt
	for _, tile := range index {
		if occupied[[2]int{tile.Q, tile.R}] {
			continue
		}
		dist := axialDistance(tile.Q, tile.R, q, r)
		if best == nil || dist < bestDist ||
			(dist == bestDist && (tile.Q < best.Q || (tile.Q == best.Q && tile.R < best.R))) {
			best = tile
			bestDist = dist
		}
	}
	return best
}

// frontierTiles возвращает свободных соседей занятых гексов в стабильном порядке.
func frontierTiles(owned []*Tile, index map[[2]int]*Tile, occupied map[[2]int]bool) []*Tile {
	seen := make(map[[2]int]bool)
	var result []*Tile
	for _, tile := range owned {
		for _, d := range axialDirections {
			key := [2]int{tile.Q + d[0], tile.R + d[1]}
			if occupied[key] || seen[key] {
				continue
			}
			if neighbor, ok := index[key]; ok {
				seen[key] = true
				result = append(result, neighbor)
			}
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Q != result[j].Q {
			return result[i].Q < result[j].Q
		}
		return result[i].R < result[j].R
	})
	return result
}

// distributePopulation делит население страны по стартовым гексам:
// 60% — столице, остальное — поровну между остальными.
func distributePopulation(tiles []*Tile, total int) {
	if len(tiles) == 0 {
		return
	}
	if len(tiles) == 1 {
		tiles[0].Population = total
		return
	}
	capital := total * 6 / 10
	tiles[0].Population = capital
	rest := total - capital
	for i := 1; i < len(tiles); i++ {
		share := rest / (len(tiles) - i)
		tiles[i].Population = share
		rest -= share
	}
}

// TileAt ищет гекс по координатам (nil, если такого нет).
func (w *World) TileAt(q, r int) *Tile {
	if w == nil {
		return nil
	}
	for _, tile := range w.Tiles {
		if tile.Q == q && tile.R == r {
			return tile
		}
	}
	return nil
}

// RebuildIndex пересобирает индекс «страна → её гексы».
func (w *World) RebuildIndex() {
	if w == nil {
		return
	}
	index := make(map[string][]*Tile)
	for _, tile := range w.Tiles {
		if tile.Owner != "" {
			index[tile.Owner] = append(index[tile.Owner], tile)
		}
	}
	w.ownerIndex = index
}

// InvalidateIndex сбрасывает индекс владения (после смены владельца гексов).
func (w *World) InvalidateIndex() {
	if w != nil {
		w.ownerIndex = nil
	}
}

// TilesByOwner возвращает гексы указанной страны в порядке обхода карты.
func (w *World) TilesByOwner(ownerID string) []*Tile {
	if w == nil {
		return nil
	}
	if w.ownerIndex == nil {
		w.RebuildIndex()
	}
	return w.ownerIndex[ownerID]
}

// Tribes возвращает все племена мира в порядке обхода карты.
func (w *World) Tribes() []*Tribe {
	if w == nil {
		return nil
	}
	var tribes []*Tribe
	for _, tile := range w.Tiles {
		if tile.Tribe != nil {
			tribes = append(tribes, tile.Tribe)
		}
	}
	return tribes
}

// SeaTiles — сколько гексов моря на карте.
func (w *World) SeaTiles() int {
	if w == nil {
		return 0
	}
	count := 0
	for _, tile := range w.Tiles {
		if tile.Terrain == TerrainSea {
			count++
		}
	}
	return count
}

// IsCoastal сообщает, примыкает ли гекс к морю (нужно для порта).
func (w *World) IsCoastal(tile *Tile) bool {
	if w == nil || tile == nil || tile.Terrain == TerrainSea {
		return false
	}
	for _, d := range axialDirections {
		if neighbor := w.TileAt(tile.Q+d[0], tile.R+d[1]); neighbor != nil && neighbor.Terrain == TerrainSea {
			return true
		}
	}
	return false
}
