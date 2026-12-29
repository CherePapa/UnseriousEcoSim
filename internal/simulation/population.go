package simulation

import (
	"fmt"
	"math"
	"sort"
)

// Демография: раз в неделю «переписчики обходят дворы» — считают
// новорождённых, переезды между гексами, беженцев и смену сословий.
const (
	PopCensusInterval   = 7
	PopGrowthBaseRate   = 0.0011 // суточная базовая рождаемость (0.11%)
	PopFamineRate       = 0.0005 // суточная убыль при голоде
	PopGrowthMinTile    = 10     // последних жителей гекса не выселяем
	TileMigrationRate   = 0.012  // суточная доля «лишних» жителей сверх ёмкости
	TileKeepMin         = 30     // гекс не выселяется полностью
	TileUnrestPush      = 0.0025 // суточная доля бегства с обиженного гекса (при обиде 100)
	RefugeeDayRate      = 0.0004 // суточная доля беженцев за границу
	EstateShiftRate     = 0.0012 // суточная скорость перетекания между сословиями
	EstateMigrateMinGap = 5.0    // минимальная разница притягательности сословий
)

// apportionInts детерминированно делит целое total пропорционально весам
// (метод наибольших остатков; при равенстве — по порядку индекса).
func apportionInts(total int, weights []float64) []int {
	res := make([]int, len(weights))
	if total <= 0 || len(weights) == 0 {
		return res
	}
	sum := 0.0
	for _, w := range weights {
		if w > 0 {
			sum += w
		}
	}
	if sum <= 0 {
		return res
	}
	type remainder struct {
		idx  int
		frac float64
	}
	rems := make([]remainder, 0, len(weights))
	used := 0
	for i, w := range weights {
		if w <= 0 {
			continue
		}
		exact := float64(total) * w / sum
		base := int(exact)
		res[i] = base
		used += base
		rems = append(rems, remainder{idx: i, frac: exact - float64(base)})
	}
	sort.SliceStable(rems, func(i, j int) bool {
		if rems[i].frac != rems[j].frac {
			return rems[i].frac > rems[j].frac
		}
		return rems[i].idx < rems[j].idx
	})
	for k := 0; used < total && k < len(rems); k++ {
		res[rems[k].idx]++
		used++
	}
	return res
}

// ownedLandTiles возвращает сухопутные гексы страны в стабильном порядке.
func (e *Engine) ownedLandTiles(c *Country) []*Tile {
	if c == nil || e.World == nil {
		return nil
	}
	all := e.World.TilesByOwner(c.ID)
	tiles := make([]*Tile, 0, len(all))
	for _, t := range all {
		if t != nil && t.Terrain != TerrainSea {
			tiles = append(tiles, t)
		}
	}
	sort.Slice(tiles, func(i, j int) bool {
		if tiles[i].Q != tiles[j].Q {
			return tiles[i].Q < tiles[j].Q
		}
		return tiles[i].R < tiles[j].R
	})
	return tiles
}

func eraGrowthFactor(era Era) float64 {
	switch {
	case era >= EraIndustrial:
		return 1.7
	case era >= EraEarlyModern:
		return 1.5
	case era >= EraMedieval:
		return 1.3
	case era >= EraAntiquity:
		return 1.22
	case era >= EraBronze:
		return 1.15
	default:
		return 1.0
	}
}

func (e *Engine) countryAtWar(c *Country) bool {
	if c == nil {
		return false
	}
	for _, w := range e.Wars {
		if w != nil && (w.Attacker == c.ID || w.Defender == c.ID) {
			return true
		}
	}
	return false
}

func tileHasBuildingPrefix(tile *Tile, prefix string) bool {
	if tile == nil {
		return false
	}
	for _, id := range tile.Buildings {
		if len(id) >= len(prefix) && id[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

// foodGrowthFactor — насколько страна сыта: запас пшеницы в днях.
// Возвращает отрицательное число, если начался голод.
func (e *Engine) foodGrowthFactor(c *Country) float64 {
	if c == nil || c.Population <= 0 {
		return 1
	}
	dailyNeed := float64(c.Population) * wheatConsumptionPerCapita
	if dailyNeed <= 0 {
		return 1
	}
	days := resourceQuantity(c, "wheat") / dailyNeed
	if days < 1.5 {
		return -1
	}
	return clampFloat(0.35+days/60.0*0.65, 0.35, 1.0)
}

// TilePopulationGrowthRate — суточный коэффициент естественного прироста
// гекса (может быть отрицательным при голоде).
func (e *Engine) TilePopulationGrowthRate(c *Country, tile *Tile) float64 {
	if c == nil || tile == nil || tile.Terrain == TerrainSea || tile.Owner != c.ID {
		return 0
	}
	food := e.foodGrowthFactor(c)
	if food < 0 {
		rate := -PopFamineRate
		if tile.Unrest > 0 {
			rate *= 1 - 0.4*float64(tile.Unrest)/float64(UnrestMax)
		}
		return rate
	}
	rate := PopGrowthBaseRate * eraGrowthFactor(c.Era) * food
	mood := clampFloat(e.PublicMood(c), 0, 100)
	rate *= 0.55 + mood/100.0*0.65
	rate *= 1 + 0.07*float64(tile.City)
	if capacity := e.TileCapacity(c, tile); capacity > 0 {
		// Теснота: когда жителей больше ёмкости гекса, рождаемость падает
		// (вплоть до ×0.2) — расти дальше помогают города, постройки и дороги.
		if ratio := float64(tile.Population) / capacity; ratio > 1 {
			rate *= clampFloat(1-0.8*clampFloat(ratio-1, 0, 1), 0.2, 1)
		}
	}
	if tile.Unrest > 0 {
		rate *= 1 - 0.5*float64(tile.Unrest)/float64(UnrestMax)
	}
	if tileHasBuildingPrefix(tile, "apothecary") {
		rate *= 1.3 // аптекари и лекари: меньше хворей, больше детей
	}
	if c.Festival != "" && c.FestivalDays > 0 {
		if def, ok := LookupFestival(c.Festival); ok && def.GrowthBonus != 0 {
			rate *= 1 + def.GrowthBonus // праздники и карнавалы бодрят демографию
		}
	}
	if e.countryAtWar(c) {
		rate *= 0.85
	}
	// 0.36: городам не хватает обязательных товаров (еды или одежды) — рост
	// населения заметно замедляется.
	if e.Soften && c.CityNeedsDeficit > 0 {
		rate *= 0.6
	}
	return rate
}

// PopulationGrowthPerDay — сглаженный естественный прирост страны в день.
func (e *Engine) PopulationGrowthPerDay(c *Country) float64 {
	if c == nil || e.World == nil {
		return 0
	}
	total := 0.0
	for _, tile := range e.ownedLandTiles(c) {
		total += float64(tile.Population) * e.TilePopulationGrowthRate(c, tile)
	}
	return total
}

// processNaturalGrowth применяет недельный прирост к гексам и стране.
// Дробный остаток копится в PopCarry, чтобы малые страны тоже росли.
func (e *Engine) processNaturalGrowth(c *Country) {
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		return
	}
	exact := make([]float64, len(tiles))
	totalExact := 0.0
	for i, t := range tiles {
		rate := e.TilePopulationGrowthRate(c, t)
		exact[i] = float64(t.Population) * rate * float64(PopCensusInterval)
		totalExact += exact[i]
	}
	acc := totalExact + c.PopCarry
	delta := int(acc)
	c.PopCarry = clampFloat(acc-float64(delta), -1, 1)
	if delta == 0 {
		c.PopGrowthLast = 0
		return
	}
	if delta > 0 {
		alloc := apportionInts(delta, exact)
		applied := 0
		for i, t := range tiles {
			if alloc[i] > 0 {
				t.Population += alloc[i]
				applied += alloc[i]
			}
		}
		c.Population += applied
		c.PopGrowthLast = applied
		return
	}
	// Голод: теряем пропорционально, но не выселяем гекс в ноль.
	weights := make([]float64, len(tiles))
	for i := range tiles {
		if exact[i] < 0 {
			weights[i] = -exact[i]
		}
	}
	alloc := apportionInts(-delta, weights)
	applied := 0
	for i, t := range tiles {
		cut := alloc[i]
		if cut > t.Population-PopGrowthMinTile {
			cut = t.Population - PopGrowthMinTile
		}
		if cut < 0 {
			cut = 0
		}
		t.Population -= cut
		applied += cut
	}
	c.Population -= applied
	if c.Population < 1 {
		c.Population = 1
	}
	c.PopGrowthLast = -applied
}

// TileCapacity — сколько жителей гекс готов принять без тесноты: города,
// постройки, дороги, природа и столичный статус; обида и оккупация ёмкость
// уменьшают.
func (e *Engine) TileCapacity(c *Country, tile *Tile) float64 {
	if tile == nil || tile.Terrain == TerrainSea {
		return 0
	}
	capacity := 1500.0 + 2500.0*float64(tile.City) + 550.0*float64(len(tile.Buildings))
	switch tile.Terrain {
	case TerrainPlains, TerrainPasture:
		capacity += 500
	case TerrainForest:
		capacity += 300
	case TerrainHills:
		capacity += 100
	case TerrainMountains:
		capacity -= 200
	}
	if tile.Road {
		capacity += 350
	}
	if tile.Feature != "" {
		capacity += 250
	}
	if tile.Landmark != "" {
		capacity += 150
	}
	if c != nil && c.HasCapital && tile.Q == c.CapitalQ && tile.R == c.CapitalR {
		capacity += 1800
	}
	if tile.Unrest > 0 {
		capacity -= 2000.0 * float64(tile.Unrest) / float64(UnrestMax)
	}
	if tile.Occupier != "" && tile.Occupier != tile.Owner {
		capacity -= 800
	}
	if capacity < 300 {
		capacity = 300
	}
	return capacity
}

// processTileMigration переселяет людей внутри страны: из переполненных,
// обиженных и оккупированных гексов — туда, где есть место, города,
// постройки и дороги. Возвращает число переехавших.
func (e *Engine) processTileMigration(c *Country, days int) int {
	tiles := e.ownedLandTiles(c)
	if len(tiles) < 2 || days <= 0 {
		for _, t := range tiles {
			t.PopFlow = 0
		}
		return 0
	}
	give := make([]float64, len(tiles))
	room := make([]float64, len(tiles))
	giveTotal, roomTotal := 0.0, 0.0
	for i, t := range tiles {
		capacity := e.TileCapacity(c, t)
		if over := float64(t.Population) - capacity; over > 0 {
			give[i] += over * TileMigrationRate * float64(days)
		}
		if t.Unrest >= 40 && t.Population > TileKeepMin {
			give[i] += float64(t.Population) * TileUnrestPush * float64(days) * float64(t.Unrest) / float64(UnrestMax)
		}
		if maxGive := float64(t.Population - TileKeepMin); give[i] > maxGive {
			give[i] = maxGive
		}
		if give[i] < 0 {
			give[i] = 0
		}
		if spare := capacity - float64(t.Population); spare > 0 {
			attract := 1.0 + 0.45*float64(t.City) + 0.06*float64(len(t.Buildings))
			if t.Road {
				attract += 0.1
			}
			room[i] = spare * attract
		}
		giveTotal += give[i]
		roomTotal += room[i]
	}
	if giveTotal <= 0 || roomTotal <= 0 {
		for _, t := range tiles {
			t.PopFlow = 0
		}
		return 0
	}
	moved := int(giveTotal + 0.5)
	if moved < 1 {
		return 0
	}
	gAlloc := apportionInts(moved, give)
	rAlloc := apportionInts(moved, room)
	actual := 0
	for i, t := range tiles {
		cut := gAlloc[i]
		if maxCut := t.Population - TileKeepMin; cut > maxCut {
			cut = maxCut
		}
		if cut < 0 {
			cut = 0
		}
		t.Population -= cut
		t.PopFlow -= cut
		actual += cut
	}
	if actual != moved {
		rAlloc = apportionInts(actual, room)
	}
	for i, t := range tiles {
		if rAlloc[i] > 0 {
			t.Population += rAlloc[i]
			t.PopFlow += rAlloc[i]
		}
	}
	return actual
}

// bestRefugeeDestination выбирает страну и гекс, куда бегут недовольные:
// среди соседей (не воюющих) — самый дружелюбный, а внутри — пограничный
// или самый вместительный гекс.
func (e *Engine) bestRefugeeDestination(c *Country, source *Tile) (*Country, *Tile) {
	neighbours := e.neighboursOf(c.ID)
	if len(neighbours) == 0 {
		return nil, nil
	}
	var target *Country
	bestRel := math.MinInt
	for _, id := range neighbours {
		if e.IsAtWar(c.ID, id) {
			continue
		}
		other := e.Countries[id]
		if other == nil {
			continue
		}
		rel := 0
		if c.Relations != nil {
			rel = c.Relations[id]
		}
		if target == nil || rel > bestRel {
			target, bestRel = other, rel
		}
	}
	if target == nil {
		return nil, nil
	}
	tiles := e.ownedLandTiles(target)
	if len(tiles) == 0 {
		return nil, nil
	}
	for _, t := range tiles {
		if axialDistance(t.Q, t.R, source.Q, source.R) == 1 {
			return target, t
		}
	}
	best := tiles[0]
	bestScore := math.Inf(-1)
	for _, t := range tiles {
		score := e.TileCapacity(target, t) * (1 + 0.35*float64(t.City))
		if score > bestScore {
			best, bestScore = t, score
		}
	}
	return target, best
}

// processRefugees — бегство за границу: с обиженных гексов и из стран с
// низким довольством, драконовской налоговой ставкой или войной.
func (e *Engine) processRefugees(c *Country) int {
	if c == nil || e.World == nil {
		return 0
	}
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		return 0
	}
	mood := e.PublicMood(c)
	pressureScore := 0.0
	switch {
	case mood < 32:
		pressureScore = 40 + (32-mood)*2
	case NormalizeTaxRate(c.TaxRate) == TaxDraconian && mood < 45:
		pressureScore = 35
	case e.countryAtWar(c):
		pressureScore = 25
	}
	var source *Tile
	bestScore := 0.0
	for _, t := range tiles {
		if t.Population <= 80 {
			continue
		}
		score := pressureScore
		if t.Unrest >= 45 {
			score += 100 + float64(t.Unrest)
		}
		if score > bestScore {
			source, bestScore = t, score
		}
	}
	if source == nil {
		return 0
	}
	target, targetTile := e.bestRefugeeDestination(c, source)
	if target == nil || targetTile == nil {
		return 0
	}
	frac := RefugeeDayRate * float64(PopCensusInterval) * (0.6 + float64(source.Unrest)/100.0)
	if pressureScore > 0 {
		frac *= 1.6
	}
	moved := int(float64(source.Population)*frac + 0.5)
	if moved < 1 {
		if source.Population > 200 && (source.Unrest >= 70 || pressureScore >= 45) {
			moved = 1
		} else {
			return 0
		}
	}
	if maxMoved := source.Population - TileKeepMin; moved > maxMoved {
		moved = maxMoved
	}
	if moved < 1 {
		return 0
	}
	source.Population -= moved
	source.PopFlow -= moved
	targetTile.Population += moved
	targetTile.PopFlow += moved
	c.Population -= moved
	if c.Population < 1 {
		c.Population = 1
	}
	target.Population += moved

	// Игроку всегда важно знать, если бегут из его страны; приток беженцев
	// к игроку пишем реже, чтобы летопись не превращалась в сводку КПП.
	shouldLog := c.ID == e.PlayerCountry ||
		(target.ID == e.PlayerCountry && moved >= 10 && e.Time%(PopCensusInterval*4) == 0)
	if shouldLog {
		var text string
		switch e.randIntn(3) {
		case 0:
			text = fmt.Sprintf("Жители гекса (%d; %d) собрали чемоданы и переехали в страну %s: «Там даже налоги пахнут иначе».", source.Q, source.R, target.Name)
		case 1:
			text = fmt.Sprintf("Исход из страны %s: %d душ с гекса (%d; %d) подались в %s. Староста обещал вернуться, как только там перестанут пугать проверками.", c.Name, moved, source.Q, source.R, target.Name)
		default:
			text = fmt.Sprintf("Пограничники страны %s насчитали %d перебежчиков с гекса (%d; %d): те объяснили, что едут «просто посмотреть», но с чемоданами.", target.Name, moved, source.Q, source.R)
		}
		e.addPlayersChronicle(text, c.ID, target.ID)
	}
	return moved
}

// processPopulation — недельная «перепись»: естественный прирост, переезды
// внутри страны, беженцы за границу и шутливые записи в летопись.
func (e *Engine) processPopulation(c *Country) {
	if c == nil || e.World == nil {
		return
	}
	if e.Time <= 0 || e.Time%PopCensusInterval != 0 {
		return
	}
	e.processNaturalGrowth(c)
	c.PopInternalMoved = e.processTileMigration(c, PopCensusInterval)
	e.processRefugees(c)
	if e.PlayerCountry == c.ID {
		e.demographyChronicle(c, c.PopInternalMoved)
	}
}

// demographyChronicle — «серьёзное хихи» про перепись, переезды и аистов.
func (e *Engine) demographyChronicle(c *Country, moved int) {
	if c == nil || e.PlayerCountry != c.ID {
		return
	}
	if moved >= 3 && e.Time%14 == 0 {
		tiles := e.ownedLandTiles(c)
		var giver, receiver *Tile
		for _, t := range tiles {
			if t.PopFlow < 0 && (giver == nil || -t.PopFlow > -giver.PopFlow) {
				giver = t
			}
			if t.PopFlow > 0 && (receiver == nil || t.PopFlow > receiver.PopFlow) {
				receiver = t
			}
		}
		if giver != nil && receiver != nil {
			n := receiver.PopFlow
			if -giver.PopFlow < n {
				n = -giver.PopFlow
			}
			var text string
			switch e.randIntn(3) {
			case 0:
				text = fmt.Sprintf("Переезд недели: %d душ с гекса (%d; %d) перебрались на гекс (%d; %d). На новом месте обещали работу, жильё и очередь в баню.",
					n, giver.Q, giver.R, receiver.Q, receiver.R)
			case 1:
				text = fmt.Sprintf("Демографический лифт: гекс (%d; %d) принял %d новосёлов из-под (%d; %d). Староста встречал с караваем, каравай прилагался к прописке.",
					receiver.Q, receiver.R, n, giver.Q, giver.R)
			default:
				text = fmt.Sprintf("В стране %s новоселье: %d жителей покинули гекс (%d; %d) и обосновались на (%d; %d). Говорят, там даже колодец глубже.",
					c.Name, n, giver.Q, giver.R, receiver.Q, receiver.R)
			}
			e.addCountryChronicle(c, text)
		}
	}
	// Беженцы пишут собственную летописную заметку прямо при побеге.
	if e.Time%90 == 0 && len(c.PopHistory) >= 2 {
		grew := c.PopHistory[len(c.PopHistory)-1] - c.PopHistory[len(c.PopHistory)-2]
		if grew > 0 {
			var text string
			switch e.randIntn(3) {
			case 0:
				text = fmt.Sprintf("Демографический отчёт: за месяц в стране %s прибыло %d душ. Аисты требуют премию, пельменная — расширение штата.", c.Name, grew)
			case 1:
				text = fmt.Sprintf("Перепись населения: в стране %s стало на %d жителей больше. В графе «откуда взялись» дружно написали: «так получилось».", c.Name, grew)
			default:
				text = fmt.Sprintf("Аисты отчитались: в стране %s плюс %d душ за месяц. В ответ им передали благодарность и адрес ближайшей поликлиники.", c.Name, grew)
			}
			e.addCountryChronicle(c, text)
		}
	}
}

// removePopulationFromTiles забирает amount жителей с гексов страны
// пропорционально их населению (для бегства за границу и т.п.).
func (e *Engine) removePopulationFromTiles(c *Country, amount int) int {
	if c == nil || e.World == nil || amount <= 0 {
		return 0
	}
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		return 0
	}
	weights := make([]float64, len(tiles))
	for i, t := range tiles {
		weights[i] = float64(t.Population)
	}
	alloc := apportionInts(amount, weights)
	removed := 0
	for i, t := range tiles {
		cut := alloc[i]
		if maxCut := t.Population - 1; cut > maxCut {
			cut = maxCut
		}
		if cut < 0 {
			cut = 0
		}
		t.Population -= cut
		removed += cut
	}
	return removed
}

// addPopulationToTiles подселяет amount жителей на гексы страны
// пропорционально уже живущим (с небольшим перекосом в пользу крупных).
func (e *Engine) addPopulationToTiles(c *Country, amount int) int {
	if c == nil || e.World == nil || amount <= 0 {
		return 0
	}
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		return 0
	}
	weights := make([]float64, len(tiles))
	for i, t := range tiles {
		weights[i] = 1 + float64(t.Population)
	}
	alloc := apportionInts(amount, weights)
	added := 0
	for i, t := range tiles {
		t.Population += alloc[i]
		added += alloc[i]
	}
	return added
}

// estatePulls — куда людей тянет «социальный лифт»: лояльность сословия
// плюс приметы времени (города, мастерские, сытость, привилегии).
func (e *Engine) estatePulls(c *Country) map[string]float64 {
	res := make(map[string]float64, 6)
	if c == nil {
		return res
	}
	cityLevels, industrial := 0, 0
	if e.World != nil {
		for _, tile := range e.World.TilesByOwner(c.ID) {
			cityLevels += tile.City
			for _, bid := range tile.Buildings {
				if industrialBuildings[bid] {
					industrial++
				}
			}
		}
	}
	wheat := resourceQuantity(c, "wheat")
	tools := resourceQuantity(c, "tools")
	for _, st := range c.Estates {
		if st == nil {
			continue
		}
		pull := st.Loyalty
		switch st.ID {
		case "burghers":
			pull += 1.5*float64(cityLevels) + 1.2*float64(len(c.TradePartners))
			if containsString(c.Privileges, "free_trade") {
				pull += 3
			}
		case "workers":
			pull += 2.0 * float64(industrial)
			if containsString(c.Privileges, "labor_rights") {
				pull += 3
			}
		case "capitalists":
			pull += 1.5 * float64(industrial)
			if tools >= 15 {
				pull += 3
			}
			if containsString(c.Privileges, "factory_charters") {
				pull += 3
			}
		case "peasants":
			if wheat >= 150 {
				pull += 4
			} else {
				pull -= 5
			}
			if containsString(c.Privileges, "communal_lands") {
				pull += 3
			}
		case "clergy":
			if containsString(c.Privileges, "church_schools") {
				pull += 4
			}
			if c.Government == "theocracy" {
				pull += 3
			}
		case "nobility":
			if containsString(c.Privileges, "noble_lands") {
				pull += 4
			}
			if c.Government == "monarchy" {
				pull += 3
			}
		}
		res[st.ID] = clampLoyalty(pull, 5, 100)
	}
	return res
}

// EstateDrift возвращает направление «социального лифта»: из какого
// сословия люди охотнее всего уходят и в какое — приходят.
func (e *Engine) EstateDrift(c *Country) (fromID, toID, fromName, toName string, gap float64) {
	if c == nil || len(c.Estates) == 0 {
		return "", "", "", "", 0
	}
	pulls := e.estatePulls(c)
	minPull, maxPull := math.Inf(1), math.Inf(-1)
	for _, st := range c.Estates {
		if st == nil {
			continue
		}
		p := pulls[st.ID]
		if p < minPull {
			minPull = p
			fromID = st.ID
		}
		if p > maxPull {
			maxPull = p
			toID = st.ID
		}
	}
	estateName := func(id string) string {
		if def, ok := LookupEstate(id); ok && def.Name != "" {
			return def.Name
		}
		return id
	}
	fromName, toName = estateName(fromID), estateName(toID)
	if fromID == toID {
		return fromID, toID, fromName, toName, 0
	}
	return fromID, toID, fromName, toName, maxPull - minPull
}

// processEstateMigration плавно перетекает доли сословий к «притягательности»
// каждого: люди идут туда, где сытнее, свободнее и почётнее. Возвращает
// долю населения, сменившую сословие за этот тик.
func (e *Engine) processEstateMigration(c *Country) float64 {
	if c == nil || len(c.Estates) == 0 {
		return 0
	}
	pulls := e.estatePulls(c)
	weights := make([]float64, len(c.Estates))
	sumW := 0.0
	for i, st := range c.Estates {
		if st == nil {
			continue
		}
		base := 0.25
		if def, ok := LookupEstate(st.ID); ok && def.BaseShare > 0 {
			base = def.BaseShare
		}
		w := base * clampFloat(pulls[st.ID]/50.0, 0.25, 2.2)
		weights[i] = w
		sumW += w
	}
	if sumW <= 0 {
		return 0
	}
	moved := 0.0
	for i, st := range c.Estates {
		if st == nil {
			continue
		}
		target := weights[i] / sumW
		delta := (target - st.Share) * EstateShiftRate
		st.Share += delta
		if st.Share < 0.01 {
			st.Share = 0.01
		}
		if delta < 0 {
			moved += -delta
		} else {
			moved += delta
		}
	}
	normalizeShares(c)
	return moved * 0.5
}

// estateMigrationChronicle — раз в 45 дней пишет игроку шутку про смену
// сословий, если люди действительно перетекали.
func (e *Engine) estateMigrationChronicle(c *Country) {
	if c == nil || e.Time <= 0 || e.Time%45 != 0 {
		return
	}
	acc := c.EstateShiftAcc
	c.EstateShiftAcc = 0
	if e.PlayerCountry != c.ID || acc <= 0 {
		return
	}
	_, _, fromName, toName, gap := e.EstateDrift(c)
	if gap < EstateMigrateMinGap {
		return
	}
	n := int(float64(c.Population)*acc + 0.5)
	if n < 1 {
		n = 1
	}
	var text string
	switch e.randIntn(3) {
	case 0:
		text = fmt.Sprintf("Социальный лифт: %d душ перешли из сословия «%s» в сословие «%s». Сословную прописку обновили быстрее, чем очередь в столовую.", n, fromName, toName)
	case 1:
		text = fmt.Sprintf("Перепись удивилась: %d душ страны %s сменили сословие — «%s» → «%s». В графе «кем вы себя чувствуете» снова победила зарплата.", n, c.Name, fromName, toName)
	default:
		text = fmt.Sprintf("Миграция из сословия в сословие: %d человек ушли из сословия «%s» в сословие «%s». На выходе выдали справку и пожелали не возвращаться.", n, fromName, toName)
	}
	e.addCountryChronicle(c, text)
}
