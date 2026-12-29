package main

import (
	"math"
	"math/rand"
	"testing"
)

// aiNet — небольшая нейросеть: скрытый слой (tanh) для выбора макро-действия
// («фокуса») и оценки ценности V(s), плюс отдельная линейная голова выбора
// курса державы прямо от признаков состояния (курс выбирается один раз за
// партию, поэтому его голова не зависит от дрейфа скрытого слоя — это чистый
// контекстный бандит с тем же value-baseline). Обучение — policy gradient
// (REINFORCE с advantage и value-baseline), оптимизатор Adam. Всё на чистом
// Go, без внешних зависимостей, чтобы сеть можно было гонять прямо в `go test`.
type aiNet struct {
	in, hid, nFocus, nCourse int
	params                   []float64
	m, v                     []float64
	adamT                    int

	// смещения частей сети в плоском векторе params
	oW1, oB1, oWF, oBF, oWC, oBC, oWV, oBV int
}

func newAINet(in, hid, nFocus, nCourse int, rng *rand.Rand) *aiNet {
	n := &aiNet{in: in, hid: hid, nFocus: nFocus, nCourse: nCourse}
	off := 0
	n.oW1 = off
	off += hid * in
	n.oB1 = off
	off += hid
	n.oWF = off
	off += nFocus * hid
	n.oBF = off
	off += nFocus
	n.oWC = off
	off += nCourse * in
	n.oBC = off
	off += nCourse
	n.oWV = off
	off += hid
	n.oBV = off
	off++
	n.params = make([]float64, off)
	n.m = make([]float64, off)
	n.v = make([]float64, off)

	// Небольшие случайные веса: стартовая политика почти равномерная,
	// value-голова пока ничего не знает.
	initW := func(off, count int, std float64) {
		for i := 0; i < count; i++ {
			n.params[off+i] = rng.NormFloat64() * std
		}
	}
	initW(n.oW1, hid*in, 0.6/math.Sqrt(float64(in)))
	initW(n.oWF, nFocus*hid, 0.5/math.Sqrt(float64(hid)))
	initW(n.oWC, nCourse*in, 0.3/math.Sqrt(float64(in)))
	return n
}

// forward прогоняет сеть: h — активации скрытого слоя, lf/lc — логиты
// фокуса и курса, val — оценка ценности состояния.
func (n *aiNet) forward(x []float64) (h, lf, lc []float64, val float64) {
	h = make([]float64, n.hid)
	for i := 0; i < n.hid; i++ {
		s := n.params[n.oB1+i]
		w := n.params[n.oW1+i*n.in : n.oW1+(i+1)*n.in]
		for j := 0; j < n.in; j++ {
			s += w[j] * x[j]
		}
		h[i] = math.Tanh(s)
	}
	lf = make([]float64, n.nFocus)
	for i := 0; i < n.nFocus; i++ {
		s := n.params[n.oBF+i]
		w := n.params[n.oWF+i*n.hid : n.oWF+(i+1)*n.hid]
		for j := 0; j < n.hid; j++ {
			s += w[j] * h[j]
		}
		lf[i] = s
	}
	lc = make([]float64, n.nCourse)
	for i := 0; i < n.nCourse; i++ {
		s := n.params[n.oBC+i]
		w := n.params[n.oWC+i*n.in : n.oWC+(i+1)*n.in]
		for j := 0; j < n.in; j++ {
			s += w[j] * x[j]
		}
		lc[i] = s
	}
	val = n.params[n.oBV]
	wv := n.params[n.oWV : n.oWV+n.hid]
	for j := 0; j < n.hid; j++ {
		val += wv[j] * h[j]
	}
	return
}

// aiStep — один шаг решения сети в эпизоде (для обучения).
type aiStep struct {
	x        []float64
	h        []float64
	isCourse bool
	action   int
	probs    []float64
	mask     []bool
	value    float64
	reward   float64
}

func aiMaskedSoftmax(logits []float64, mask []bool) []float64 {
	p := make([]float64, len(logits))
	maxV := math.Inf(-1)
	for i, z := range logits {
		if mask != nil && !mask[i] {
			continue
		}
		if z > maxV {
			maxV = z
		}
	}
	sum := 0.0
	for i, z := range logits {
		if mask != nil && !mask[i] {
			continue
		}
		e := math.Exp(z - maxV)
		p[i] = e
		sum += e
	}
	if sum <= 0 {
		return p
	}
	for i := range p {
		p[i] /= sum
	}
	return p
}

func aiSample(probs []float64, rng *rand.Rand) int {
	u := rng.Float64()
	acc := 0.0
	last := 0
	for i, p := range probs {
		if p <= 0 {
			continue
		}
		last = i
		acc += p
		if u <= acc {
			return i
		}
	}
	return last
}

func aiArgmax(probs []float64) int {
	best, bestP := 0, -1.0
	for i, p := range probs {
		if p > bestP {
			best, bestP = i, p
		}
	}
	return best
}

// accumulateGrad добавляет в g градиент функции потерь по одному шагу:
//
//	loss = −A·log π(a|s) − β·H(π) + cV·(V(s) − G)²
//
// courseBoost усиливает градиент головы курса: решение о курсе принимается
// один раз за партию, поэтому ему нужен более крупный шаг.
func (n *aiNet) accumulateGrad(g []float64, st *aiStep, adv, beta, cV, ret, courseBoost float64) {
	var dlog []float64
	var size int
	if st.isCourse {
		size = n.nCourse
	} else {
		size = n.nFocus
	}
	dlog = make([]float64, size)
	H := 0.0
	for _, p := range st.probs {
		if p > 0 {
			H -= p * math.Log(p)
		}
	}
	for i, p := range st.probs {
		if p <= 0 && i != st.action {
			continue
		}
		d := adv * p
		if i == st.action {
			d = adv * (p - 1)
		}
		if p > 0 {
			d += beta * p * (math.Log(p) + H)
		}
		if st.isCourse {
			d *= courseBoost
		}
		dlog[i] = d
	}

	dh := make([]float64, n.hid)
	if st.isCourse {
		// Голова курса — напрямую от признаков, скрытый слой не трогаем.
		for i := 0; i < n.nCourse; i++ {
			dl := dlog[i]
			if dl == 0 {
				continue
			}
			g[n.oBC+i] += dl
			grow := g[n.oWC+i*n.in : n.oWC+(i+1)*n.in]
			for j := 0; j < n.in; j++ {
				grow[j] += dl * st.x[j]
			}
		}
	} else {
		for i := 0; i < n.nFocus; i++ {
			dl := dlog[i]
			if dl == 0 {
				continue
			}
			g[n.oBF+i] += dl
			grow := g[n.oWF+i*n.hid : n.oWF+(i+1)*n.hid]
			wrow := n.params[n.oWF+i*n.hid : n.oWF+(i+1)*n.hid]
			for j := 0; j < n.hid; j++ {
				grow[j] += dl * st.h[j]
				dh[j] += dl * wrow[j]
			}
		}
	}

	// value-loss: cV * (V − G)²
	dv := 2 * cV * (st.value - ret)
	g[n.oBV] += dv
	for j := 0; j < n.hid; j++ {
		g[n.oWV+j] += dv * st.h[j]
		dh[j] += dv * n.params[n.oWV+j]
	}

	// скрытый слой: tanh'(z) = 1 − h²
	for j := 0; j < n.hid; j++ {
		dz := dh[j] * (1 - st.h[j]*st.h[j])
		g[n.oB1+j] += dz
		grow := g[n.oW1+j*n.in : n.oW1+(j+1)*n.in]
		for k := 0; k < n.in; k++ {
			grow[k] += dz * st.x[k]
		}
	}
}

// adamStep делает шаг Adam с глобальным клиппингом нормы градиента.
// courseLR — отдельный шаг для головы курса (она получает один сигнал за
// партию, поэтому ей нужен шаг покрупнее, чем остальной сети).
func (n *aiNet) adamStep(g []float64, lr, clip, courseLR float64) {
	norm := 0.0
	for _, v := range g {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	scale := 1.0
	if norm > clip && norm > 0 {
		scale = clip / norm
	}
	n.adamT++
	const b1, b2, eps = 0.9, 0.999, 1e-8
	t := float64(n.adamT)
	c1 := 1 - math.Pow(b1, t)
	c2 := 1 - math.Pow(b2, t)
	for i := range n.params {
		gi := g[i] * scale
		n.m[i] = b1*n.m[i] + (1-b1)*gi
		n.v[i] = b2*n.v[i] + (1-b2)*gi*gi
		mh := n.m[i] / c1
		vh := n.v[i] / c2
		stepLR := lr
		if i >= n.oWC && i < n.oBC+n.nCourse {
			stepLR = courseLR
		}
		n.params[i] -= stepLR * mh / (math.Sqrt(vh) + eps)
	}
}

// aiEpisodeReturn — дисконтированный возврат с начала эпизода G_0.
func aiEpisodeReturn(steps []aiStep, gamma float64) float64 {
	run := 0.0
	for i := len(steps) - 1; i >= 0; i-- {
		run = steps[i].reward + gamma*run
	}
	return run
}

// aiComputeGrad возвращает усреднённый по шагам градиент функции потерь
// политики и value-головы по траектории одного эпизода (без шага Adam).
//
// Для шагов-фокусов используется GAE(λ): A_t = δ_t + γλ·A_{t+1}, где
// δ_t = r_t + γV(s_{t+1}) − V(s_t). Для шага выбора курса (он один на
// партию) — отдельное преимущество courseAdv = (G_0 − baseline) / std,
// которое приходит извне: это контекстный бандит с собственным baseline.
// Value-голова учится на полных возвратах G_t.
func aiComputeGrad(net *aiNet, steps []aiStep, gamma, lambda, beta, cV, courseAdv, courseBoost float64) []float64 {
	g := make([]float64, len(net.params))
	n := len(steps)
	if n == 0 {
		return g
	}
	rets := make([]float64, n)
	run := 0.0
	for i := n - 1; i >= 0; i-- {
		run = steps[i].reward + gamma*run
		rets[i] = run
	}
	// GAE(λ) для фокусов.
	adv := make([]float64, n)
	next := 0.0
	for i := n - 1; i >= 0; i-- {
		nextV := 0.0
		if i+1 < n {
			nextV = steps[i+1].value
		}
		delta := steps[i].reward + gamma*nextV - steps[i].value
		adv[i] = delta + gamma*lambda*next
		next = adv[i]
	}
	sumSq, cnt := 0.0, 0
	for i := range steps {
		if steps[i].isCourse {
			continue
		}
		sumSq += adv[i] * adv[i]
		cnt++
	}
	std := math.Sqrt(sumSq/math.Max(1, float64(cnt))) + 1e-8
	for i := range steps {
		if steps[i].isCourse {
			net.accumulateGrad(g, &steps[i], courseAdv, beta, cV, rets[i], courseBoost)
		} else {
			net.accumulateGrad(g, &steps[i], adv[i]/std, beta, cV, rets[i], 1.0)
		}
	}
	invN := 1.0 / float64(n)
	for i := range g {
		g[i] *= invN
	}
	return g
}

// trainPolicyStep — один шаг обучения по траектории (используется в тесте
// бандита: один шаг-курс, преимущество = награда − baseline).
func trainPolicyStep(net *aiNet, steps []aiStep, gamma, beta, cV, lr, clip, courseBoost, courseAdv float64) {
	if len(steps) == 0 {
		return
	}
	g := aiComputeGrad(net, steps, gamma, 0.95, beta, cV, courseAdv, courseBoost)
	net.adamStep(g, lr, clip, lr)
}

// TestAINetLearnsBandit — проверка самой нейросети: на бандите из 5 «курсов»
// (награда только у одного, как у лучшего курса державы) политика должна
// за десятки эпизодов заметно сместиться к выгодному действию.
func TestAINetLearnsBandit(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	net := newAINet(2, 8, 4, 5, rng)
	good := 2
	paramRng := rand.New(rand.NewSource(11))
	total := 0.0
	base := 0.0
	for ep := 0; ep < 80; ep++ {
		x := []float64{paramRng.Float64(), paramRng.Float64()}
		h, _, lc, val := net.forward(x)
		probs := aiMaskedSoftmax(lc, nil)
		act := aiSample(probs, rng)
		rew := 0.0
		if act == good {
			rew = 1.0
		}
		total += rew
		adv := rew - base
		base = 0.8*base + 0.2*rew
		step := aiStep{x: x, h: h, isCourse: true, action: act, probs: probs, value: val, reward: rew}
		trainPolicyStep(net, []aiStep{step}, 0.99, 0.01, 0.5, 0.05, 5, 1.0, adv)
	}
	x := []float64{0.5, 0.5}
	_, _, lc, _ := net.forward(x)
	probs := aiMaskedSoftmax(lc, nil)
	if probs[good] < 0.5 {
		t.Fatalf("bandit policy did not learn: probs=%v (good=%d, avg reward=%.2f)", probs, good, total/80)
	}
}
