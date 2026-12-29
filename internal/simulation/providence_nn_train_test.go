package simulation

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// providenceTeacherScores — эвристика-учитель для обучения сети знамений страны.
// Признаки: 0 mood, 1 balance, 2 lastKind, 3 noise, 4 pop, 5 treasury,
// 6 wheat, 7 war, 8 publicMood, 9 legitimacy, 10 eraRank, 11 corruption,
// 12 turmoil, 13 heresy, 14 plague, 15 crises, 16 research, 17 laugh,
// 18 worldWarFrac, 19 worldAvgMood, 20 worldCrisisFrac, 21 worldAvgTreasury,
// 22 wheatShortage, 23 worldPlagueFrac.
func providenceTeacherScores(f []float64) []float64 {
	mood, balance, lastKind, noise := f[0], f[1], f[2], f[3]
	pop, treasury, wheat := f[4], f[5], f[6]
	pubMood, legit, era, corrupt := f[8], f[9], f[10], f[11]
	turmoil, plague, crises := f[12], f[14], f[15]
	research := f[16]
	worldPlague := f[23]
	shortage := f[22]
	mercy := mood
	wrath := 1 - mood
	blessAdj := 1.2 - (balance-0.5)*1.4
	curseAdj := 1.2 + (balance-0.5)*1.4
	blessBase := mercy*1.6 + blessAdj*0.35 + (lastKind-0.5)*0.8
	curseBase := wrath*1.6 + curseAdj*0.35 - (lastKind-0.5)*0.8
	coef := func(id string) float64 {
		h := stableHash("prov-noise-coef", id)
		return (float64(h%100)/100.0 - 0.5) * 0.9
	}
	addNoise := func(base float64, id string) float64 { return base + noise*coef(id) }
	scores := make([]float64, ProvidenceCountryEvents)
	for i := 0; i < ProvidenceCountryEvents; i++ {
		def := providenceEventDefs[i]
		var s float64
		switch def.ID {
		case "manna":
			s = blessBase + 1.5*(1-wheat) + 0.7*shortage
		case "gentle_rain":
			s = blessBase - 0.2 + 0.9*(1-wheat) + 0.4*(1-pop) + 0.1*(1-shortage)
		case "bright_thought":
			s = blessBase - 0.1 + 1.3*research + 0.6*era + 0.3*legit
		case "golden_feather":
			s = blessBase - 0.1 + 1.4*(1-treasury) + 0.3*pubMood
		case "quiet_mercy":
			s = blessBase + 0.2 + 2.0*plague + 1.3*crises
		case "fertility":
			s = blessBase - 0.1 + 0.9*pubMood + 0.4*wheat - 0.3*plague - 0.2*crises
		case "locusts":
			s = curseBase + 1.1*wheat - 0.3*shortage
		case "eclipse":
			s = curseBase - 0.1 + 0.8*pubMood + 0.4*f[17] - 0.4*legit - 0.2*plague
		case "sky_stone":
			s = curseBase - 0.1 + 0.9*pop + 0.4*treasury - 0.3*plague
		case "goose_murrain":
			s = curseBase - 0.2 + 1.0*pop + 0.6*(1-plague) - 0.4*worldPlague
		case "flood":
			s = curseBase - 0.1 + 0.9*treasury + 0.4*wheat
		case "heavenly_audit":
			s = curseBase - 0.1 + 1.4*treasury + 0.8*corrupt + 0.4*turmoil
		}
		// Небольшие смещения, чтобы редкие знамения тоже встречались в обучении.
		switch def.ID {
		case "gentle_rain":
			s += 0.6
		case "sky_stone":
			s += 0.7
		case "flood":
			s += 0.6
		case "eclipse":
			s += 0.35
		case "goose_murrain":
			s += 0.55
		}
		_ = turmoil
		scores[i] = addNoise(s, def.ID)
	}
	return scores
}

// providenceWorldTeacherClass — учитель мировой сети (13 признаков):
// 0 mood, 1 balance, 2 lastKind, 3 noise, 4 worldWarFrac, 5 worldAvgMood,
// 6 worldCrisisFrac, 7 worldPlagueFrac, 8 worldAvgTreasury, 9 worldAvgHeresy,
// 10 worldAvgTurmoil, 11 worldAvgCorrupt, 12 worldAvgWheat.
// Классы: 0 — «Год изобилия», 1 — «Небесное перемирие», 2 — «Всемирная
// проверка», 3 — «не сейчас» (действовать на одну страну).
func providenceWorldTeacherScores(f []float64) []float64 {
	balance, noise := f[1], f[3]
	war, avgMood, crisis, plague := f[4], f[5], f[6], f[7]
	treasury, turmoil, corrupt, wheat := f[8], f[10], f[11], f[12]
	noneScore := 1.9
	plenty := 0.1 + 1.0*(1-avgMood) + 1.0*(1-treasury) + 0.5*(1-wheat) + (0.5-balance)*0.4
	truce := 0.5 + 3.8*war + 0.3*crisis + 0.2*plague + (0.5-balance)*0.2
	audit := 0.2 + 1.1*turmoil + 0.8*corrupt + 0.6*treasury + (balance-0.5)*0.4
	coef := func(id string) float64 {
		h := stableHash("prov-world-coef", id)
		return (float64(h%100)/100.0 - 0.5) * 0.6
	}
	plenty += noise * coef("year_of_plenty")
	truce += noise * coef("heavenly_truce")
	audit += noise * coef("world_audit")
	return []float64{plenty, truce, audit, noneScore}
}

// providenceMoodTeacherClass — учитель сети настроения (10 признаков):
// 0 mood, 1 balance, 2 lastKind, 3 noise, 4 worldWarFrac, 5 worldAvgMood,
// 6 worldCrisisFrac, 7 worldPlagueFrac, 8 worldAvgTreasury, 9 worldAvgHeresy.
func providenceMoodTeacherClass(f []float64) int {
	mood, balance, lastKind, noise := f[0], f[1], f[2], f[3]
	war, avgMood, crisis, plague, treasury, heresy := f[4], f[5], f[6], f[7], f[8], f[9]
	target := 50.0
	target += (avgMood - 0.5) * 36
	target -= (war - 0.15) * 28
	target -= (crisis - 0.2) * 26
	target -= (plague - 0.1) * 24
	target += (treasury - 0.3) * 16
	target -= (heresy - 0.2) * 10
	target -= (balance - 0.5) * 40
	target += (lastKind - 0.5) * 12
	target += (noise - 0.5) * 12
	target += (mood - 0.5) * 6
	if target < 2 {
		target = 2
	}
	if target > 98 {
		target = 98
	}
	cls := int(target / 20)
	if cls < 0 {
		cls = 0
	}
	if cls >= ProvidenceMoodClasses {
		cls = ProvidenceMoodClasses - 1
	}
	return cls
}

func providenceTrainingSample(rng *rand.Rand) []float64 {
	f := make([]float64, ProvidenceNNInputDim)
	f[0] = rng.Float64()
	f[1] = rng.Float64()
	f[2] = []float64{0, 0.5, 1}[rng.Intn(3)]
	f[3] = rng.Float64()
	worldWar := rng.Float64() * rng.Float64()
	if rng.Intn(5) == 0 {
		worldWar = 0.5 + rng.Float64()*0.5
	}
	worldMood := rng.Float64()
	worldCrisis := rng.Float64() * 0.8
	worldTreasury := rng.Float64()
	worldPlague := 0.0
	if rng.Intn(6) == 0 {
		worldPlague = rng.Float64() * 0.8
	}
	f[4] = rng.Float64()
	treasury := rng.Float64()
	if rng.Intn(4) == 0 {
		treasury = rng.Float64() * 0.15
	}
	f[5] = treasury
	wheat := rng.Float64()
	if rng.Intn(4) == 0 {
		wheat = rng.Float64() * 0.2
	}
	f[6] = wheat
	if rng.Intn(5) == 0 {
		f[7] = 1
	}
	f[8] = rng.Float64()
	f[9] = 0.2 + rng.Float64()*0.7
	f[10] = rng.Float64()
	f[11] = rng.Float64() * rng.Float64()
	f[12] = rng.Float64() * rng.Float64()
	f[13] = rng.Float64() * 0.8
	if rng.Intn(8) == 0 {
		f[14] = 1
	}
	if rng.Intn(4) == 0 {
		f[15] = rng.Float64()
	}
	if rng.Intn(3) != 0 {
		f[16] = 1
	}
	f[17] = rng.Float64()
	f[18] = worldWar
	f[19] = worldMood
	f[20] = worldCrisis
	f[21] = worldTreasury
	if wheat < 0.15 || rng.Intn(10) == 0 {
		f[22] = 1
	}
	f[23] = worldPlague
	return f
}

func providenceWorldSample(rng *rand.Rand) []float64 {
	f := make([]float64, ProvidenceWorldInputDim)
	f[0] = rng.Float64()
	f[1] = rng.Float64()
	f[2] = []float64{0, 0.5, 1}[rng.Intn(3)]
	f[3] = rng.Float64()
	if rng.Intn(4) == 0 {
		f[4] = 0.35 + rng.Float64()*0.65
	} else {
		f[4] = rng.Float64() * rng.Float64() * 0.35
	}
	f[5] = rng.Float64()
	f[6] = rng.Float64() * 0.8
	f[7] = 0.0
	if rng.Intn(5) == 0 {
		f[7] = rng.Float64() * 0.8
	}
	f[8] = rng.Float64()
	f[9] = rng.Float64() * 0.6
	f[10] = rng.Float64() * 0.8
	f[11] = rng.Float64() * 0.8
	f[12] = rng.Float64()
	return f
}

// providenceCollectRealSamples собирает признаки стран из настоящих партий
// движка (несколько seed-ов и дней), чтобы сеть училась на реальном
// распределении состояний, а не только на синтетике.
func providenceCollectRealSamples(t *testing.T) ([][]float64, []int) {
	t.Helper()
	var xs [][]float64
	var ys []int
	for seed := int64(1); seed <= 8; seed++ {
		e := NewEngine(seed)
		ids := e.CountryIDs()
		if len(ids) == 0 {
			continue
		}
		e.PlayerCountry = ids[0]
		for day := 1; day <= 140; day++ {
			e.Tick()
			if day%4 != 0 {
				continue
			}
			mood := float64((day*37 + int(seed)*13) % 101)
			acts := 8 + (day+int(seed))%60
			bless := (acts * ((day*17 + int(seed)*7) % 101)) / 100
			kind := []string{"blessing", "curse", "world"}[(day+int(seed))%3]
			st := &ProvidenceState{
				Enabled: true, Mood: mood, Acts: acts, Blessings: bless, Curses: acts - bless,
				History: []ProvidenceAct{{Kind: kind}},
			}
			for _, id := range ids {
				c := e.Countries[id]
				if c == nil {
					continue
				}
				f := e.providenceFeatures(st, c)
				xs = append(xs, f)
				ys = append(ys, providenceLabelArgmax(providenceTeacherScores(f)))
			}
		}
	}
	return xs, ys
}

func providenceMoodSample(rng *rand.Rand) []float64 {
	f := make([]float64, ProvidenceMoodInputDim)
	f[0] = rng.Float64()
	f[1] = rng.Float64()
	f[2] = []float64{0, 0.5, 1}[rng.Intn(3)]
	f[3] = rng.Float64()
	if rng.Intn(5) == 0 {
		f[4] = 0.5 + rng.Float64()*0.5
	} else {
		f[4] = rng.Float64() * rng.Float64()
	}
	f[5] = rng.Float64()
	f[6] = rng.Float64() * 0.8
	f[7] = 0.0
	if rng.Intn(6) == 0 {
		f[7] = rng.Float64() * 0.8
	}
	f[8] = rng.Float64()
	f[9] = rng.Float64() * 0.6
	return f
}

func writeProvidenceWeightsFile(path string, eventNet, worldNet, moodNet *aiNNNet) error {
	fmtFloat := func(v float64) string {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "0"
		}
		return strconv.FormatFloat(v, 'g', 7, 64)
	}
	var b strings.Builder
	b.WriteString("package simulation\n\n")
	b.WriteString("// Code generated by TestTrainProvidenceNN; DO NOT EDIT.\n")
	b.WriteString("// Нейросети Провидения (0.29): настроение (10→12→5), мировые знамения (13→12→4)\n")
	b.WriteString("// и знамения стран (24→20→12). Переобучение:\n")
	b.WriteString("// ECOSIM_TRAIN_PROV_NN=1 go test ./internal/simulation -run TestTrainProvidenceNN -v\n")
	writeNet := func(name, comment string, net *aiNNNet) {
		fmt.Fprintf(&b, "// %s\n", comment)
		fmt.Fprintf(&b, "var %s = aiNNNet{\n", name)
		fmt.Fprintf(&b, "\tIn: %d, Hidden: %d, Out: %d,\n", net.In, net.Hidden, net.Out)
		writeSlice := func(field string, vals []float64) {
			b.WriteString("\t" + field + ": []float64{\n")
			for i := 0; i < len(vals); i += 14 {
				end := i + 14
				if end > len(vals) {
					end = len(vals)
				}
				b.WriteString("\t\t")
				for j := i; j < end; j++ {
					if j > i {
						b.WriteString(", ")
					}
					b.WriteString(fmtFloat(vals[j]))
				}
				b.WriteString(",\n")
			}
			b.WriteString("\t},\n")
		}
		writeSlice("W1", net.W1)
		writeSlice("B1", net.B1)
		writeSlice("W2", net.W2)
		writeSlice("B2", net.B2)
		b.WriteString("}\n\n")
	}
	writeNet("providenceNNModel", "providenceNNModel — выбор знамения для страны (12 благословений и кар).", eventNet)
	writeNet("providenceWorldNNModel", "providenceWorldNNModel — выбор мирового знамения (0..2) или «не сейчас» (3).", worldNet)
	writeNet("providenceMoodNNModel", "providenceMoodNNModel — настроение Провидения (5 классов: от гнева к благодати).", moodNet)
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func providenceLabelArgmax(scores []float64) int {
	best := 0
	for i := 1; i < len(scores); i++ {
		if scores[i] > scores[best] {
			best = i
		}
	}
	return best
}

// providenceBalanceDataset уравнивает классы: редкие события досэмплируются
// с небольшим дрожанием признаков, чтобы сеть не забывала о них.
func providenceBalanceDataset(xs [][]float64, ys []int, rng *rand.Rand, classes, perClass int, jitter float64) ([][]float64, []int) {
	buckets := make([][][]float64, classes)
	for i, y := range ys {
		if y >= 0 && y < classes {
			buckets[y] = append(buckets[y], xs[i])
		}
	}
	ox := make([][]float64, 0, classes*perClass)
	oy := make([]int, 0, classes*perClass)
	for c := 0; c < classes; c++ {
		b := buckets[c]
		if len(b) == 0 {
			continue
		}
		for i := 0; i < perClass; i++ {
			src := b[i%len(b)]
			if i < len(b) {
				cp := append([]float64(nil), src...)
				ox = append(ox, cp)
			} else {
				cp := append([]float64(nil), src...)
				for j := range cp {
					cp[j] = clamp01(cp[j] + rng.NormFloat64()*jitter)
				}
				ox = append(ox, cp)
			}
			oy = append(oy, c)
		}
	}
	perm := rng.Perm(len(ox))
	nx := make([][]float64, len(ox))
	ny := make([]int, len(oy))
	for i, p := range perm {
		nx[i] = ox[p]
		ny[i] = oy[p]
	}
	return nx, ny
}

// TestTrainProvidenceNN обучает три крошечные сети Провидения (настроение,
// мировые знамения и знамения стран) имитацией эвристик-учителей и
// генерирует файл весов. Запускается только с ECOSIM_TRAIN_PROV_NN=1.
func TestTrainProvidenceNN(t *testing.T) {
	if os.Getenv("ECOSIM_TRAIN_PROV_NN") != "1" {
		t.Skip("set ECOSIM_TRAIN_PROV_NN=1 to retrain the providence neural networks")
	}
	rng := rand.New(rand.NewSource(202629))

	// ---- 1. Сеть знамений страны (12 классов) ----
	realX, realY := providenceCollectRealSamples(t)
	t.Logf("collected %d real country samples", len(realX))
	const rawSamples = 6000
	rx := make([][]float64, 0, rawSamples+len(realX))
	ry := make([]int, 0, rawSamples+len(realY))
	rx = append(rx, realX...)
	ry = append(ry, realY...)
	for i := 0; i < rawSamples; i++ {
		f := providenceTrainingSample(rng)
		rx = append(rx, f)
		ry = append(ry, providenceLabelArgmax(providenceTeacherScores(f)))
	}
	xs, ys := providenceBalanceDataset(rx, ry, rng, ProvidenceCountryEvents, 700, 0.02)
	nSamples := len(xs)
	dist := map[int]int{}
	for _, y := range ys {
		dist[y]++
	}
	split := int(float64(nSamples) * 0.8)
	trainIdx := make([]int, split)
	valIdx := make([]int, nSamples-split)
	for i := 0; i < split; i++ {
		trainIdx[i] = i
	}
	for i := split; i < nSamples; i++ {
		valIdx[i-split] = i
	}
	eventNet := nnInitWeights(ProvidenceNNInputDim, ProvidenceNNHidden, ProvidenceCountryEvents, 202629)
	order := make([]int, len(trainIdx))
	copy(order, trainIdx)
	bestAcc, bestLoss := 0.0, math.Inf(1)
	var bestNet aiNNNet
	for epoch := 1; epoch <= 80; epoch++ {
		rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		stats := nnTrainEpoch(&eventNet, xs, ys, order, 0.06)
		if epoch%10 == 0 || epoch == 80 {
			loss, valAcc := nnEvalDataset(&eventNet, xs, ys, valIdx)
			t.Logf("event epoch %d: train acc %.3f, val acc %.3f loss %.3f", epoch, stats.accuracy/float64(len(order)), valAcc, loss)
			if valAcc > bestAcc+1e-9 || (math.Abs(valAcc-bestAcc) < 1e-9 && loss < bestLoss) {
				bestAcc, bestLoss, bestNet = valAcc, loss, eventNet
			}
		}
	}
	if bestAcc > 0 {
		eventNet = bestNet
	}
	_, eventAcc := nnEvalDataset(&eventNet, xs, ys, valIdx)
	t.Logf("country labels: %v; val acc %.3f", dist, eventAcc)
	if eventAcc < 0.8 {
		t.Fatalf("country event NN validation accuracy too low: %.3f", eventAcc)
	}

	// ---- 2. Мировая сеть (4 класса: 3 события + «не сейчас») ----
	const rawWorld = 16000
	rwx := make([][]float64, 0, rawWorld)
	rwy := make([]int, 0, rawWorld)
	for i := 0; i < rawWorld; i++ {
		f := providenceWorldSample(rng)
		rwx = append(rwx, f)
		rwy = append(rwy, providenceLabelArgmax(providenceWorldTeacherScores(f)))
	}
	wx, wy := providenceBalanceDataset(rwx, rwy, rng, ProvidenceWorldClasses, 700, 0.025)
	nWorld := len(wx)
	wdist := map[int]int{}
	for _, y := range wy {
		wdist[y]++
	}
	wsplit := int(float64(nWorld) * 0.8)
	wTrain := make([]int, wsplit)
	wVal := make([]int, nWorld-wsplit)
	for i := 0; i < wsplit; i++ {
		wTrain[i] = i
	}
	for i := wsplit; i < nWorld; i++ {
		wVal[i-wsplit] = i
	}
	worldNet := nnInitWeights(ProvidenceWorldInputDim, ProvidenceWorldHidden, ProvidenceWorldClasses, 202631)
	wOrder := make([]int, len(wTrain))
	copy(wOrder, wTrain)
	bestWAcc, bestWLoss := 0.0, math.Inf(1)
	var bestWNet aiNNNet
	for epoch := 1; epoch <= 60; epoch++ {
		rng.Shuffle(len(wOrder), func(i, j int) { wOrder[i], wOrder[j] = wOrder[j], wOrder[i] })
		stats := nnTrainEpoch(&worldNet, wx, wy, wOrder, 0.06)
		if epoch%10 == 0 || epoch == 60 {
			loss, valAcc := nnEvalDataset(&worldNet, wx, wy, wVal)
			t.Logf("world epoch %d: train acc %.3f, val acc %.3f loss %.3f", epoch, stats.accuracy/float64(len(wOrder)), valAcc, loss)
			if valAcc > bestWAcc+1e-9 || (math.Abs(valAcc-bestWAcc) < 1e-9 && loss < bestWLoss) {
				bestWAcc, bestWLoss, bestWNet = valAcc, loss, worldNet
			}
		}
	}
	if bestWAcc > 0 {
		worldNet = bestWNet
	}
	_, worldAcc := nnEvalDataset(&worldNet, wx, wy, wVal)
	t.Logf("world labels: %v; val acc %.3f", wdist, worldAcc)
	if worldAcc < 0.85 {
		t.Fatalf("world NN validation accuracy too low: %.3f", worldAcc)
	}

	// ---- 3. Сеть настроения (5 классов) ----
	const rawMood = 8000
	rmx := make([][]float64, 0, rawMood)
	rmy := make([]int, 0, rawMood)
	for i := 0; i < rawMood; i++ {
		f := providenceMoodSample(rng)
		rmx = append(rmx, f)
		rmy = append(rmy, providenceMoodTeacherClass(f))
	}
	mx, my := providenceBalanceDataset(rmx, rmy, rng, ProvidenceMoodClasses, 800, 0.02)
	nMood := len(mx)
	msplit := int(float64(nMood) * 0.8)
	mTrain := make([]int, msplit)
	mVal := make([]int, nMood-msplit)
	for i := 0; i < msplit; i++ {
		mTrain[i] = i
	}
	for i := msplit; i < nMood; i++ {
		mVal[i-msplit] = i
	}
	moodNet := nnInitWeights(ProvidenceMoodInputDim, ProvidenceMoodHidden, ProvidenceMoodClasses, 202630)
	mOrder := make([]int, len(mTrain))
	copy(mOrder, mTrain)
	bestMoodAcc, bestMoodLoss := 0.0, math.Inf(1)
	var bestMoodNet aiNNNet
	for epoch := 1; epoch <= 60; epoch++ {
		rng.Shuffle(len(mOrder), func(i, j int) { mOrder[i], mOrder[j] = mOrder[j], mOrder[i] })
		stats := nnTrainEpoch(&moodNet, mx, my, mOrder, 0.06)
		if epoch%10 == 0 || epoch == 60 {
			loss, valAcc := nnEvalDataset(&moodNet, mx, my, mVal)
			t.Logf("mood epoch %d: train acc %.3f, val acc %.3f loss %.3f", epoch, stats.accuracy/float64(len(mOrder)), valAcc, loss)
			if valAcc > bestMoodAcc+1e-9 || (math.Abs(valAcc-bestMoodAcc) < 1e-9 && loss < bestMoodLoss) {
				bestMoodAcc, bestMoodLoss, bestMoodNet = valAcc, loss, moodNet
			}
		}
	}
	if bestMoodAcc > 0 {
		moodNet = bestMoodNet
	}
	_, moodAcc := nnEvalDataset(&moodNet, mx, my, mVal)
	t.Logf("mood val acc %.3f", moodAcc)
	if moodAcc < 0.8 {
		t.Fatalf("mood NN validation accuracy too low: %.3f", moodAcc)
	}

	out := filepath.Join(".", "providence_nn_weights.go")
	if err := writeProvidenceWeightsFile(out, &eventNet, &worldNet, &moodNet); err != nil {
		t.Fatalf("write weights: %v", err)
	}
	t.Logf("wrote %s", out)
}
