package simulation

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Обучение крошечной нейросети ИИ на партиях этого же движка (имитация
// эвристического ИИ). Запуск:
//
//	$env:ECOSIM_TRAIN_NN='1'
//	$env:ECOSIM_TRAIN_REPORT='C:\...\nn_report.txt'
//	go test ./internal/simulation -run TestTrainAIBuildingNN -v -timeout 600s
//
// Тест перезаписывает internal/simulation/ai_nn_weights.go (веса модели).
// Без ECOSIM_TRAIN_NN тест пропускается.
func TestTrainAIBuildingNN(t *testing.T) {
	if os.Getenv("ECOSIM_TRAIN_NN") == "" {
		t.Skip("set ECOSIM_TRAIN_NN=1 to train the AI neural network")
	}
	reportPath := os.Getenv("ECOSIM_TRAIN_REPORT")
	if reportPath == "" {
		reportPath = filepath.Join(os.TempDir(), "ecosim_nn_train_report.txt")
	}
	var rep strings.Builder
	logf := func(format string, args ...any) {
		fmt.Fprintf(&rep, format+"\n", args...)
	}
	started := time.Now()
	inDim, outDim := aiNNInputDim(), aiNNOutputDim()
	bases, _, _ := aiBuildingsData()
	logf("=== Обучение нейросети ИИ построек ===")
	logf("Архитектура: %d входов → %d скрытых (tanh) → %d выходов", inDim, aiNNHidden, outDim)
	logf("Выходы: %d базовых построек + класс «%s»", len(bases), aiNNUpgradeLabel)

	// 1. Сбор датасета: играем партии обычным эвристическим ИИ и записываем
	//    его решения (признаки состояния → выбранная постройка).
	trainSeeds := []int64{101, 102, 103, 104, 105, 106}
	episodeTicks := 200
	aiNNEnabled = false
	aiNNHook = nil
	var xs [][]float64
	var ys []int
	aiNNHook = func(features []float64, label string) {
		_, idx, _ := aiBuildingsData()
		outIdx := len(bases)
		if label != aiNNUpgradeLabel {
			i, ok := idx[label]
			if !ok {
				return
			}
			outIdx = i
		}
		xs = append(xs, append([]float64(nil), features...))
		ys = append(ys, outIdx)
	}
	for _, seed := range trainSeeds {
		runTeacherEpisode(seed, episodeTicks)
	}
	aiNNHook = nil
	aiNNEnabled = true
	logf("Собрано примеров: %d (партий: %d по %d дней, seed %v)", len(xs), len(trainSeeds), episodeTicks, trainSeeds)
	if len(xs) < 200 {
		t.Fatalf("too few training samples: %d", len(xs))
	}
	classCount := make([]int, outDim)
	for _, y := range ys {
		classCount[y]++
	}
	top := make([]int, outDim)
	for i := range top {
		top[i] = i
	}
	sort.SliceStable(top, func(i, j int) bool { return classCount[top[i]] > classCount[top[j]] })
	logf("Топ классов в датасете:")
	for i := 0; i < 8 && i < len(top); i++ {
		name := aiNNUpgradeLabel
		if top[i] < len(bases) {
			name = bases[top[i]]
		}
		logf("  %-16s %d", name, classCount[top[i]])
	}

	// 2. Перемешиваем и делим на обучение/валидацию.
	rng := rand.New(rand.NewSource(20261224))
	perm := rng.Perm(len(xs))
	valN := len(xs) / 6
	valIdx := append([]int(nil), perm[:valN]...)
	trainIdx := append([]int(nil), perm[valN:]...)
	logf("Обучение: %d примеров, валидация: %d", len(trainIdx), len(valIdx))

	net := nnInitWeights(inDim, aiNNHidden, outDim, 42)
	epochs := 32
	lr := 0.03
	for ep := 1; ep <= epochs; ep++ {
		order := append([]int(nil), trainIdx...)
		rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		st := nnTrainEpoch(&net, xs, ys, order, lr)
		lr *= 0.96
		if ep == 1 || ep%4 == 0 || ep == epochs {
			valLoss, valAcc := nnEvalDataset(&net, xs, ys, valIdx)
			logf("эпоха %2d: loss %.4f, acc(train) %.3f | loss(val) %.4f, acc(val) %.3f, lr %.4f",
				ep, st.loss/float64(len(order)), st.accuracy/float64(len(order)), valLoss, valAcc, lr)
		}
	}
	_, trainAcc := nnEvalDataset(&net, xs, ys, trainIdx)
	_, valAcc := nnEvalDataset(&net, xs, ys, valIdx)
	logf("Итог обучения: top-1 accuracy train=%.3f, val=%.3f", trainAcc, valAcc)

	// 3. Сохраняем веса в ai_nn_weights.go.
	if err := writeNNWeightsFile("ai_nn_weights.go", &net); err != nil {
		t.Fatalf("write weights: %v", err)
	}
	logf("Веса записаны в ai_nn_weights.go")

	// 4. Проверяем, как ИИ играет с сетью и без неё (честное сравнение на
	//    отложенных seed-ах).
	aiNNModel = net
	evalSeeds := []int64{201, 202, 203}
	evalTicks := 180
	aiNNEnabled = false
	baseM := nnRunEval(evalSeeds, evalTicks)
	aiNNEnabled = true
	nnM := nnRunEval(evalSeeds, evalTicks)
	aiNNEnabled = true
	logf("")
	logf("Сравнение на отложенных партиях (seed %v, %d дней; средние по ИИ-странам):", evalSeeds, evalTicks)
	logf("  показатель        эвристика     нейросеть    разница")
	row := func(name string, a, b float64) {
		delta := 0.0
		if a != 0 {
			delta = (b/a - 1) * 100
		}
		logf("  %-14s %11.2f %11.2f  %+6.1f%%", name, a, b, delta)
	}
	row("ВВП", baseM.gdp, nnM.gdp)
	row("население", baseM.pop, nnM.pop)
	row("технологии", baseM.tech, nnM.tech)
	row("гексы", baseM.tiles, nnM.tiles)
	row("постройки", baseM.buildings, nnM.buildings)
	row("смех", baseM.laugh, nnM.laugh)
	logf("")
	logf("Готово за %s", time.Since(started).Round(time.Second))

	if err := os.WriteFile(reportPath, []byte(rep.String()), 0o644); err != nil {
		t.Logf("cannot write report: %v", err)
	}
	t.Logf("nn training report: %s", reportPath)
}

// runTeacherEpisode прогоняет партию без нейросети, собирая решения хуком.
func runTeacherEpisode(seed int64, ticks int) {
	e := NewEngine(seed)
	ids := e.CountryIDs()
	if len(ids) == 0 {
		return
	}
	e.PlayerCountry = ids[0]
	for i := 0; i < ticks; i++ {
		e.Tick()
		resolveDummyPlayer(e)
	}
}

func resolveDummyPlayer(e *Engine) {
	c := e.Countries[e.PlayerCountry]
	if c == nil {
		return
	}
	if c.PendingDilemma != "" {
		_ = e.ResolveDilemma(c.ID, 0)
	}
	if c.PendingIdea != "" {
		_ = e.ChooseIdea(c.ID, 0)
	}
	if c.PendingCall != nil {
		_ = e.ResolveAllyCall(c.ID, false)
	}
}

func nnInitWeights(in, hid, out int, seed int64) aiNNNet {
	rng := rand.New(rand.NewSource(seed))
	net := aiNNNet{
		In: in, Hidden: hid, Out: out,
		W1: make([]float64, hid*in), B1: make([]float64, hid),
		W2: make([]float64, out*hid), B2: make([]float64, out),
	}
	s1 := math.Sqrt(1.0 / float64(in))
	for i := range net.W1 {
		net.W1[i] = rng.NormFloat64() * s1
	}
	s2 := math.Sqrt(1.0 / float64(hid))
	for i := range net.W2 {
		net.W2[i] = rng.NormFloat64() * s2
	}
	return net
}

func nnSoftmax(logits []float64) []float64 {
	m := logits[0]
	for _, v := range logits[1:] {
		if v > m {
			m = v
		}
	}
	out := make([]float64, len(logits))
	sum := 0.0
	for i, v := range logits {
		e := math.Exp(v - m)
		out[i] = e
		sum += e
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

type nnEpochStats struct {
	loss     float64
	accuracy float64
}

// nnTrainEpoch — одна эпоха стохастического градиентного спуска (кросс-энтропия).
func nnTrainEpoch(net *aiNNNet, xs [][]float64, ys []int, order []int, lr float64) nnEpochStats {
	in, hid, out := net.In, net.Hidden, net.Out
	var stats nnEpochStats
	h := make([]float64, hid)
	dH := make([]float64, hid)
	dOut := make([]float64, out)
	logits := make([]float64, out)
	for _, si := range order {
		x := xs[si]
		y := ys[si]
		if len(x) != in {
			continue
		}
		// Прямой проход.
		for j := 0; j < hid; j++ {
			row := net.W1[j*in : (j+1)*in]
			s := net.B1[j]
			for i := 0; i < in; i++ {
				s += row[i] * x[i]
			}
			h[j] = math.Tanh(s)
			dH[j] = 0
		}
		for k := 0; k < out; k++ {
			row := net.W2[k*hid : (k+1)*hid]
			s := net.B2[k]
			for j := 0; j < hid; j++ {
				s += row[j] * h[j]
			}
			logits[k] = s
		}
		probs := nnSoftmax(logits)
		stats.loss -= math.Log(math.Max(probs[y], 1e-12))
		pred := 0
		for k := 1; k < out; k++ {
			if probs[k] > probs[pred] {
				pred = k
			}
		}
		if pred == y {
			stats.accuracy++
		}
		// Обратный проход.
		for k := 0; k < out; k++ {
			d := probs[k]
			if k == y {
				d -= 1
			}
			dOut[k] = d
		}
		for k := 0; k < out; k++ {
			d := dOut[k]
			if d == 0 {
				continue
			}
			row := net.W2[k*hid : (k+1)*hid]
			for j := 0; j < hid; j++ {
				dH[j] += d * row[j]
				row[j] -= lr * d * h[j]
			}
			net.B2[k] -= lr * d
		}
		for j := 0; j < hid; j++ {
			d := dH[j] * (1 - h[j]*h[j])
			if d == 0 {
				continue
			}
			net.B1[j] -= lr * d
			row := net.W1[j*in : (j+1)*in]
			for i := 0; i < in; i++ {
				row[i] -= lr * d * x[i]
			}
		}
	}
	return stats
}

func nnEvalDataset(net *aiNNNet, xs [][]float64, ys []int, idxs []int) (loss, acc float64) {
	for _, si := range idxs {
		logits := aiNNForward(net, xs[si])
		if logits == nil {
			continue
		}
		probs := nnSoftmax(logits)
		loss -= math.Log(math.Max(probs[ys[si]], 1e-12))
		pred := 0
		for k := 1; k < len(probs); k++ {
			if probs[k] > probs[pred] {
				pred = k
			}
		}
		if pred == ys[si] {
			acc++
		}
	}
	n := float64(len(idxs))
	if n == 0 {
		return 0, 0
	}
	return loss / n, acc / n
}

type nnEvalMetrics struct {
	gdp, pop, tech, tiles, buildings, laugh float64
}

func nnRunEval(seeds []int64, ticks int) nnEvalMetrics {
	var m nnEvalMetrics
	var n float64
	aiNNHook = nil
	for _, seed := range seeds {
		e := NewEngine(seed)
		ids := e.CountryIDs()
		if len(ids) == 0 {
			continue
		}
		e.PlayerCountry = ids[0]
		for i := 0; i < ticks; i++ {
			e.Tick()
			resolveDummyPlayer(e)
		}
		for _, id := range ids {
			if id == e.PlayerCountry {
				continue
			}
			c := e.Countries[id]
			if c == nil {
				continue
			}
			tiles := e.World.TilesByOwner(id)
			m.gdp += c.GDP
			m.pop += float64(c.Population)
			m.tech += float64(len(c.Techs))
			m.tiles += float64(len(tiles))
			m.laugh += c.LaughPoints
			for _, tile := range tiles {
				m.buildings += float64(len(tile.Buildings))
			}
			n++
		}
	}
	if n > 0 {
		m.gdp /= n
		m.pop /= n
		m.tech /= n
		m.tiles /= n
		m.buildings /= n
		m.laugh /= n
	}
	return m
}

func writeNNWeightsFile(path string, net *aiNNNet) error {
	fmtFloat := func(v float64) string {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "0"
		}
		return strconv.FormatFloat(v, 'g', 7, 64)
	}
	var b strings.Builder
	b.WriteString("package simulation\n\n")
	b.WriteString("// Code generated by TestTrainAIBuildingNN; DO NOT EDIT.\n")
	b.WriteString("// aiNNModel — веса крошечной нейросети ИИ (выбор постройки по состоянию рынка),\n")
	b.WriteString("// обученной имитацией на партиях движка. Переобучение:\n")
	b.WriteString("// ECOSIM_TRAIN_NN=1 go test ./internal/simulation -run TestTrainAIBuildingNN -v\n")
	b.WriteString("var aiNNModel = aiNNNet{\n")
	fmt.Fprintf(&b, "\tIn: %d, Hidden: %d, Out: %d,\n", net.In, net.Hidden, net.Out)
	writeSlice := func(name string, vals []float64) {
		b.WriteString("\t" + name + ": []float64{\n")
		for i := 0; i < len(vals); i += 14 {
			end := i + 14
			if end > len(vals) {
				end = len(vals)
			}
			b.WriteString("\t\t")
			for j := i; j < end; j++ {
				b.WriteString(fmtFloat(vals[j]))
				b.WriteString(", ")
			}
			b.WriteString("\n")
		}
		b.WriteString("\t},\n")
	}
	writeSlice("W1", net.W1)
	writeSlice("B1", net.B1)
	writeSlice("W2", net.W2)
	writeSlice("B2", net.B2)
	b.WriteString("}\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
