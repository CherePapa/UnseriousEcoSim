package simulation

import (
	"math"
	"sort"
	"sync"
)

// Крошечная нейросеть-советник для ИИ: подсказывает, какую базовую постройку
// заложить следующей (или улучшить уже стоящую). Архитектура:
//
//	входы (70): занятость 22 базовых построек + цены 22 товаров + запасы 22
//	            товаров относительно цели + 4 признака страны (эпоха, казна,
//	            гексы, война)
//	скрытый слой: 24 нейрона, tanh
//	выходы (23): 22 базовые постройки + специальный класс «улучшить»
//
// Веса обучены имитацией на партиях этого же движка (см. nn_train_test.go,
// запуск: ECOSIM_TRAIN_NN=1 go test ./internal/simulation -run TestTrainAIBuildingNN -v)
// и лежат в сгенерированном файле ai_nn_weights.go. Сеть маленькая и
// детерминированная: она не трогает дипломатию, войны и полки, а лишь
// помогает ИИ выбирать постройки по состоянию рынка — так, чтобы игрок
// всё равно оставался сильнее.

// aiNNEnabled включает нейросетевого советника. В тесте обучения временно
// выключается, чтобы собрать решения обычного эвристического ИИ.
var aiNNEnabled = true

// aiNNHook, если задан, вызывается после каждого эвристического решения
// ИИ о постройке и собирает обучающую пару «признаки → класс».
var aiNNHook func(features []float64, label string)

// aiNNUpgradeLabel — метка класса «улучшить существующую постройку».
const aiNNUpgradeLabel = "__upgrade__"

const (
	aiNNHidden = 24
)

// aiNNNet — веса сети (плоские срезы, чтобы файл весов был компактным).
type aiNNNet struct {
	In     int
	Hidden int
	Out    int
	W1     []float64 // [Hidden][In]
	B1     []float64 // [Hidden]
	W2     []float64 // [Out][Hidden]
	B2     []float64 // [Out]
}

var (
	aiBuildingOnce sync.Once
	aiBaseIDs      []string
	aiBaseIndex    map[string]int
	aiBaseOfID     map[string]string
)

// aiBuildingsData возвращает список базовых построек (порядок данных),
// индекс «базовая постройка → выход сети» и карту «любая постройка → базовая».
func aiBuildingsData() ([]string, map[string]int, map[string]string) {
	aiBuildingOnce.Do(func() {
		all := Buildings()
		aiBaseIndex = make(map[string]int)
		aiBaseOfID = make(map[string]string)
		for _, b := range all {
			if b.Level <= 1 {
				aiBaseIndex[b.ID] = len(aiBaseIDs)
				aiBaseIDs = append(aiBaseIDs, b.ID)
				aiBaseOfID[b.ID] = b.ID
			}
		}
		// Улучшения ведут к базовой постройке по цепочке UpgradeTo.
		for _, b := range all {
			if b.Level <= 1 {
				continue
			}
			cur := b.ID
			for steps := 0; steps < 4 && cur != ""; steps++ {
				prev := ""
				for _, x := range all {
					if x.UpgradeTo == cur {
						prev = x.ID
						break
					}
				}
				if prev == "" {
					break
				}
				if base, ok := aiBaseOfID[prev]; ok {
					aiBaseOfID[b.ID] = base
					break
				}
				cur = prev
			}
		}
	})
	return aiBaseIDs, aiBaseIndex, aiBaseOfID
}

// aiNNInputDim — размер вектора признаков: постройки + цены + запасы + 4.
func aiNNInputDim() int {
	bases, _, _ := aiBuildingsData()
	return len(bases) + 2*len(Goods()) + 4
}

// aiNNOutputDim — число классов: базовые постройки + «улучшить».
func aiNNOutputDim() int {
	bases, _, _ := aiBuildingsData()
	return len(bases) + 1
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// aiBuildingFeatures строит вход нейросети по текущему состоянию страны.
func (e *Engine) aiBuildingFeatures(c *Country) []float64 {
	bases, baseIndex, baseOf := aiBuildingsData()
	goods := Goods()
	nb, ng := len(bases), len(goods)
	f := make([]float64, nb+2*ng+4)

	// 1. Насыщенность базовыми постройками (с учётом улучшений), 0..1.
	counts := make([]int, nb)
	tiles := 0
	if e.World != nil {
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if tile.Terrain == TerrainSea {
				continue
			}
			tiles++
			for _, id := range tile.Buildings {
				if base, ok := baseOf[id]; ok {
					if idx, ok := baseIndex[base]; ok {
						counts[idx]++
					}
				}
			}
		}
	}
	for i := 0; i < nb; i++ {
		cnt := counts[i]
		if cnt > 3 {
			cnt = 3
		}
		f[i] = float64(cnt) / 3
	}
	// 2. Цены товаров относительно базовых: 0.4…2.5 → 0…1.
	for i, g := range goods {
		base := g.Price
		if base <= 0 {
			base = 1
		}
		ratio := e.PriceOf(g.ID) / base
		ratio = clampFloat(ratio, 0.4, 2.5)
		f[nb+i] = (ratio - 0.4) / 2.1
	}
	// 3. Запасы товаров относительно цели: 0…2.5 → 0…1.
	for i, g := range goods {
		target := e.tradeTarget(c, g.ID)
		if target <= 0 {
			target = 1
		}
		ratio := resourceQuantity(c, g.ID) / target
		f[nb+ng+i] = clampFloat(ratio, 0, 2.5) / 2.5
	}
	// 4. Контекст страны.
	off := nb + 2*ng
	f[off] = float64(c.Era.Rank()) / 5
	f[off+1] = clampFloat(c.Treasury/1000, 0, 2) / 2
	f[off+2] = clampFloat(float64(tiles)/10, 0, 2) / 2
	if len(e.enemyCountries(c.ID)) > 0 {
		f[off+3] = 1
	}
	return f
}

// aiNNForward — прямой проход сети: tanh в скрытом слое, линейные выходы.
func aiNNForward(net *aiNNNet, x []float64) []float64 {
	if net == nil || len(x) != net.In || net.Hidden <= 0 || net.Out <= 0 {
		return nil
	}
	if len(net.W1) != net.Hidden*net.In || len(net.B1) != net.Hidden ||
		len(net.W2) != net.Out*net.Hidden || len(net.B2) != net.Out {
		return nil
	}
	hid := make([]float64, net.Hidden)
	for j := 0; j < net.Hidden; j++ {
		row := net.W1[j*net.In : (j+1)*net.In]
		s := net.B1[j]
		for i := 0; i < net.In; i++ {
			s += row[i] * x[i]
		}
		hid[j] = math.Tanh(s)
	}
	out := make([]float64, net.Out)
	for k := 0; k < net.Out; k++ {
		row := net.W2[k*net.Hidden : (k+1)*net.Hidden]
		s := net.B2[k]
		for j := 0; j < net.Hidden; j++ {
			s += row[j] * hid[j]
		}
		out[k] = s
	}
	return out
}

// aiNoteDecision сообщает обучающему хуку, что ИИ выбрал постройку.
func (e *Engine) aiNoteDecision(c *Country, label string) {
	if aiNNHook == nil || c == nil {
		return
	}
	aiNNHook(e.aiBuildingFeatures(c), label)
}

// aiTileForBaseBuilding ищет свой гекс со свободным местом, где ещё нет
// такой базовой постройки (среди равных — с наименьшим числом зданий).
func (e *Engine) aiTileForBaseBuilding(c *Country, baseID string) *Tile {
	if e.World == nil || c == nil {
		return nil
	}
	var best *Tile
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile.Terrain == TerrainSea {
			continue
		}
		if e.TileSlotUsage(c, tile) >= BuildingSlots(tile, c.Era) {
			continue
		}
		if tileHasBuilding(tile, baseID) {
			continue
		}
		if best == nil || len(tile.Buildings) < len(best.Buildings) {
			best = tile
		}
	}
	return best
}

// aiNNBuild — решение нейросети: смотрит на состояние рынка и страны и
// пытается поставить лучшую (по мнению сети) доступную постройку или
// улучшить существующую. Если ничего не вышло — false, и ИИ откатывается
// к обычным правилам (aiBuild).
func (e *Engine) aiNNBuild(c *Country) bool {
	if e.World == nil || c == nil {
		return false
	}
	bases, _, _ := aiBuildingsData()
	net := &aiNNModel
	if net.In != aiNNInputDim() || net.Out != aiNNOutputDim() {
		return false
	}
	x := e.aiBuildingFeatures(c)
	scores := aiNNForward(net, x)
	if scores == nil {
		return false
	}
	type cand struct {
		idx   int
		score float64
	}
	cands := make([]cand, len(scores))
	for i, s := range scores {
		cands[i] = cand{idx: i, score: s}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].idx < cands[j].idx
	})
	upgradeIdx := len(bases)
	for _, cd := range cands {
		if cd.idx == upgradeIdx {
			if e.aiUpgradeFirst(c) {
				return true
			}
			continue
		}
		if cd.idx < 0 || cd.idx >= len(bases) {
			continue
		}
		baseID := bases[cd.idx]
		b, ok := LookupBuilding(baseID)
		if !ok || b.Level > 1 || !BuildingAvailable(b, c.Era) || !canAfford(c, b.Cost) {
			continue
		}
		var tile *Tile
		if baseID == "port" {
			tile = e.bestCoastalBuildTile(c.ID)
		} else {
			tile = e.aiTileForBaseBuilding(c, baseID)
		}
		if tile == nil {
			continue
		}
		if err := e.QueueBuilding(c.ID, tile.Q, tile.R, baseID); err == nil {
			return true
		}
	}
	return false
}
