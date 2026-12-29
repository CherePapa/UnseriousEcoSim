package simulation

import (
	"fmt"
	"math"
)

// «Знамения небес» 2.0 (0.29): нейросети Провидения.
//
// Три крошечные сети (архитектура aiNNNet, tanh в скрытом слое):
//
//  1. Сеть настроения (10 → 12 → 5): по состоянию мира и текущему настроению
//     выбирает одно из пяти настроений («Гнев небес», «Немилость»,
//     «Равновесие», «Милость», «Благодать»), к которому плавно движется
//     настроение Провидения.
//  2. Мировая сеть (13 → 12 → 4): решает, нужно ли сейчас мировое знамение
//     («Год изобилия», «Небесное перемирие», «Всемирная проверка») или
//     лучше обратиться к одной стране (класс «не сейчас»).
//  3. Сеть знамений страны (24 → 20 → 12): для каждой страны оценивает
//     12 благословений и кар и выбирает самую уверенную пару «страна + знамение».
//
// В признаках нет ничего, что отличало бы страну игрока от стран ИИ:
// все державы оцениваются по одним и тем же правилам. Веса обучены
// имитацией учителя (см. providence_nn_train_test.go, запуск:
// ECOSIM_TRAIN_PROV_NN=1 go test ./internal/simulation -run TestTrainProvidenceNN -v)
// и лежат в сгенерированном файле providence_nn_weights.go.

const (
	ProvidenceNNInputDim     = 24 // признаки страны + мира (без «это игрок»)
	ProvidenceNNHidden       = 20
	ProvidenceCountryEvents  = 12 // 6 благословений + 6 кар (первые 12 в каталоге)
	ProvidenceWorldInputDim  = 13
	ProvidenceWorldHidden    = 12
	ProvidenceWorldClasses   = 4 // 0..2 — мировые знамения, 3 — «не сейчас»
	ProvidenceWorldNoneClass = 3
	ProvidenceMoodInputDim   = 10
	ProvidenceMoodHidden     = 12
	ProvidenceMoodClasses    = 5
	ProvidenceStartMood      = 50.0
)

var providenceMoodClassTargets = []float64{10, 30, 50, 70, 90}

// ProvidenceMoodTitle — словесное описание настроения Провидения (0–100).
func ProvidenceMoodTitle(mood float64) string {
	switch {
	case mood < 25:
		return "Гнев небес"
	case mood < 45:
		return "Немилость"
	case mood < 60:
		return "Равновесие"
	case mood < 80:
		return "Милость"
	default:
		return "Благодать"
	}
}

// ProvidenceMoodClassTarget — целевое настроение для класса 0..4.
func ProvidenceMoodClassTarget(class int) float64 {
	if class < 0 {
		class = 0
	}
	if class >= len(providenceMoodClassTargets) {
		class = len(providenceMoodClassTargets) - 1
	}
	return providenceMoodClassTargets[class]
}

// ProvidenceWorldEventIndex — индекс мирового события в каталоге по классу 0..2 (иначе -1).
func ProvidenceWorldEventIndex(class int) int {
	if class < 0 || class >= 3 {
		return -1
	}
	idx := ProvidenceCountryEvents + class
	if idx >= len(providenceEventDefs) {
		return -1
	}
	return idx
}

func providenceLastKind(d *ProvidenceState) float64 {
	if d == nil || len(d.History) == 0 {
		return 0.5
	}
	switch d.History[len(d.History)-1].Kind {
	case "blessing":
		return 0
	case "curse":
		return 1
	default:
		return 0.5
	}
}

func providenceNormalizeMood(mood float64) float64 {
	if math.IsNaN(mood) || math.IsInf(mood, 0) {
		return ProvidenceStartMood
	}
	return clampFloat(mood, 2, 98)
}

func providenceBalance(d *ProvidenceState) float64 {
	if d == nil || d.Acts <= 0 {
		return 0.5
	}
	return clamp01(0.5 + 0.5*float64(d.Blessings-d.Curses)/float64(d.Acts))
}

type providenceWorldStats struct {
	n            float64
	warFrac      float64
	avgMood      float64
	crisisFrac   float64
	plagueFrac   float64
	avgTreasury  float64
	avgHeresy    float64
	avgPop       float64
	avgWheat     float64
	avgLegit     float64
	avgEra       float64
	avgCorrupt   float64
	avgTurmoil   float64
	avgCrises    float64
	researchFrac float64
	avgLaugh     float64
	shortageFrac float64
}

func (e *Engine) providenceWorldStats() providenceWorldStats {
	ids := e.CountryIDs()
	var s providenceWorldStats
	if len(ids) == 0 {
		s.n = 1
		return s
	}
	s.n = float64(len(ids))
	for _, id := range ids {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		if powerWarCount(e, c) > 0 {
			s.warFrac++
		}
		s.avgMood += e.PublicMood(c)
		if len(c.Crises) > 0 {
			s.crisisFrac++
		}
		s.avgCrises += math.Min(1, float64(len(c.Crises))/3)
		if c.PlagueActive {
			s.plagueFrac++
		}
		s.avgTreasury += c.Treasury
		s.avgHeresy += c.Heresy
		s.avgPop += float64(c.Population)
		wheat := resourceQuantity(c, "wheat")
		s.avgWheat += clamp01(wheat / 200)
		if wheat < 30 {
			s.shortageFrac++
		}
		legit := 50.0
		if c.DynastyReady && c.Ruler != nil {
			legit = float64(c.LegitimacyValue())
		}
		s.avgLegit += legit
		s.avgEra += float64(c.Era.Rank()) / 5.0
		if c.PowerReady {
			s.avgCorrupt += clamp01(c.Corruption / 100)
			s.avgTurmoil += clamp01(c.Turmoil / 100)
		}
		if c.Research != "" {
			s.researchFrac++
		}
		s.avgLaugh += clamp01(c.LaughPoints / 100)
	}
	n := s.n
	s.warFrac = clamp01(s.warFrac / n)
	s.avgMood = clamp01(s.avgMood / n / 100)
	s.crisisFrac = clamp01(s.crisisFrac / n)
	s.avgCrises = clamp01(s.avgCrises / n)
	s.plagueFrac = clamp01(s.plagueFrac / n)
	s.avgTreasury = clamp01(s.avgTreasury / n / 500)
	s.avgHeresy = clamp01(s.avgHeresy / n / 100)
	s.avgPop = clamp01(s.avgPop / n / 200000)
	s.avgWheat = clamp01(s.avgWheat / n)
	s.avgLegit = clamp01(s.avgLegit / n / 100)
	s.avgEra = clamp01(s.avgEra / n)
	s.avgCorrupt = clamp01(s.avgCorrupt / n)
	s.avgTurmoil = clamp01(s.avgTurmoil / n)
	s.researchFrac = clamp01(s.researchFrac / n)
	s.avgLaugh = clamp01(s.avgLaugh / n)
	s.shortageFrac = clamp01(s.shortageFrac / n)
	return s
}

// providenceMoodFeatures — вход сети настроения (10 признаков).
func (e *Engine) providenceMoodFeatures(d *ProvidenceState) []float64 {
	ws := e.providenceWorldStats()
	f := make([]float64, ProvidenceMoodInputDim)
	f[0] = clamp01(d.Mood / 100)
	f[1] = providenceBalance(d)
	f[2] = providenceLastKind(d)
	h := stableHash("providence-mood-noise", fmt.Sprintf("%d", e.Time))
	f[3] = float64(h%1000) / 1000
	f[4] = ws.warFrac
	f[5] = ws.avgMood
	f[6] = ws.crisisFrac
	f[7] = ws.plagueFrac
	f[8] = ws.avgTreasury
	f[9] = ws.avgHeresy
	return f
}

// providenceWorldFeatures — вход мировой сети (13 признаков).
func (e *Engine) providenceWorldFeatures(d *ProvidenceState) []float64 {
	ws := e.providenceWorldStats()
	mood := d.Mood
	if mood == 0 {
		mood = ProvidenceStartMood
	}
	f := make([]float64, ProvidenceWorldInputDim)
	f[0] = clamp01(mood / 100)
	f[1] = providenceBalance(d)
	f[2] = providenceLastKind(d)
	h := stableHash("providence-noise", fmt.Sprintf("%d", e.Time), "world")
	f[3] = float64(h%1000) / 1000
	f[4] = ws.warFrac
	f[5] = ws.avgMood
	f[6] = ws.crisisFrac
	f[7] = ws.plagueFrac
	f[8] = ws.avgTreasury
	f[9] = ws.avgHeresy
	f[10] = ws.avgTurmoil
	f[11] = ws.avgCorrupt
	f[12] = ws.avgWheat
	return f
}

// providenceFeatures — вход сети знамений страны (24 признака).
// Признаки: 0 mood, 1 balance, 2 lastKind, 3 noise, 4 pop, 5 treasury,
// 6 wheat, 7 war, 8 publicMood, 9 legitimacy, 10 eraRank, 11 corruption,
// 12 turmoil, 13 heresy, 14 plague, 15 crises, 16 research, 17 laugh,
// 18 worldWarFrac, 19 worldAvgMood, 20 worldCrisisFrac, 21 worldAvgTreasury,
// 22 wheatShortage, 23 worldPlagueFrac.
func (e *Engine) providenceFeatures(d *ProvidenceState, c *Country) []float64 {
	ws := e.providenceWorldStats()
	f := make([]float64, ProvidenceNNInputDim)
	mood := d.Mood
	if mood == 0 {
		mood = ProvidenceStartMood
	}
	f[0] = clamp01(mood / 100)
	f[1] = providenceBalance(d)
	f[2] = providenceLastKind(d)
	label := "world"
	if c != nil {
		label = c.ID
	}
	h := stableHash("providence-noise", fmt.Sprintf("%d", e.Time), label)
	f[3] = float64(h%1000) / 1000
	if c == nil {
		// «Средняя страна» мира — для диагностики и тестов.
		f[4] = ws.avgPop
		f[5] = ws.avgTreasury
		f[6] = ws.avgWheat
		f[7] = ws.warFrac
		f[8] = ws.avgMood
		f[9] = ws.avgLegit
		f[10] = ws.avgEra
		f[11] = ws.avgCorrupt
		f[12] = ws.avgTurmoil
		f[13] = ws.avgHeresy
		f[14] = ws.plagueFrac
		f[15] = ws.avgCrises
		f[16] = ws.researchFrac
		f[17] = ws.avgLaugh
		f[18] = ws.warFrac
		f[19] = ws.avgMood
		f[20] = ws.crisisFrac
		f[21] = ws.avgTreasury
		f[22] = ws.shortageFrac
		f[23] = ws.plagueFrac
		return f
	}
	f[4] = clamp01(float64(c.Population) / 200000)
	f[5] = clamp01(c.Treasury / 500)
	wheat := resourceQuantity(c, "wheat")
	f[6] = clamp01(wheat / 200)
	if powerWarCount(e, c) > 0 {
		f[7] = 1
	}
	f[8] = clamp01(e.PublicMood(c) / 100)
	legit := 50.0
	if c.DynastyReady && c.Ruler != nil {
		legit = float64(c.LegitimacyValue())
	}
	f[9] = clamp01(legit / 100)
	f[10] = clamp01(float64(c.Era.Rank()) / 5)
	if c.PowerReady {
		f[11] = clamp01(c.Corruption / 100)
		f[12] = clamp01(c.Turmoil / 100)
	}
	f[13] = clamp01(c.Heresy / 100)
	if c.PlagueActive {
		f[14] = 1
	}
	f[15] = clamp01(float64(len(c.Crises)) / 3)
	if c.Research != "" {
		f[16] = 1
	}
	f[17] = clamp01(c.LaughPoints / 100)
	f[18] = ws.warFrac
	f[19] = ws.avgMood
	f[20] = ws.crisisFrac
	f[21] = ws.avgTreasury
	if wheat < 30 {
		f[22] = 1
	}
	f[23] = ws.plagueFrac
	return f
}

// ProvidenceMoodClass — класс настроения, предсказанный сетью (0..4).
func (e *Engine) ProvidenceMoodClass(d *ProvidenceState) int {
	if e == nil || d == nil {
		return 2
	}
	net := &providenceMoodNNModel
	if net.In != ProvidenceMoodInputDim || net.Hidden != ProvidenceMoodHidden || net.Out != ProvidenceMoodClasses {
		return 2
	}
	scores := aiNNForward(net, e.providenceMoodFeatures(d))
	if len(scores) == 0 {
		return 2
	}
	best := 0
	for i := 1; i < len(scores); i++ {
		if scores[i] > scores[best] {
			best = i
		}
	}
	return best
}

// updateProvidenceMood двигает настроение Провидения к цели, выбранной сетью.
func (e *Engine) updateProvidenceMood(d *ProvidenceState) {
	if e == nil || d == nil {
		return
	}
	if d.Mood == 0 {
		d.Mood = ProvidenceStartMood
	}
	target := ProvidenceMoodClassTarget(e.ProvidenceMoodClass(d))
	d.Mood = providenceNormalizeMood(d.Mood + (target-d.Mood)*0.5)
}

func providenceTopClass(logits []float64) (int, float64) {
	if len(logits) == 0 {
		return -1, 0
	}
	best := 0
	for i := 1; i < len(logits); i++ {
		if logits[i] > logits[best] {
			best = i
		}
	}
	max := logits[best]
	sum := 0.0
	for _, v := range logits {
		sum += math.Exp(v - max)
	}
	if sum <= 0 {
		return best, 0
	}
	return best, 1 / sum
}

func providenceModelValid() bool {
	ev := &providenceNNModel
	wd := &providenceWorldNNModel
	md := &providenceMoodNNModel
	okEvent := ev.In == ProvidenceNNInputDim && ev.Hidden == ProvidenceNNHidden && ev.Out == ProvidenceCountryEvents &&
		len(ev.W1) == ev.Hidden*ev.In && len(ev.B1) == ev.Hidden && len(ev.W2) == ev.Out*ev.Hidden && len(ev.B2) == ev.Out
	okWorld := wd.In == ProvidenceWorldInputDim && wd.Hidden == ProvidenceWorldHidden && wd.Out == ProvidenceWorldClasses &&
		len(wd.W1) == wd.Hidden*wd.In && len(wd.B1) == wd.Hidden && len(wd.W2) == wd.Out*wd.Hidden && len(wd.B2) == wd.Out
	okMood := md.In == ProvidenceMoodInputDim && md.Hidden == ProvidenceMoodHidden && md.Out == ProvidenceMoodClasses &&
		len(md.W1) == md.Hidden*md.In && len(md.B1) == md.Hidden && len(md.W2) == md.Out*md.Hidden && len(md.B2) == md.Out
	return okEvent && okWorld && okMood
}

// providenceWorldDecision — решение мировой сети: 0..2 — мировое знамение
// (класс), 3 — «не сейчас» (действовать на одну страну).
func (e *Engine) providenceWorldDecision(d *ProvidenceState) int {
	if e == nil || d == nil || !providenceModelValid() {
		return ProvidenceWorldNoneClass
	}
	scores := aiNNForward(&providenceWorldNNModel, e.providenceWorldFeatures(d))
	if len(scores) != ProvidenceWorldClasses {
		return ProvidenceWorldNoneClass
	}
	cls := 0
	for i := 1; i < len(scores); i++ {
		if scores[i] > scores[cls] {
			cls = i
		}
	}
	return cls
}

// providenceCountryEvent — какое из 12 знамений (благословение или кара)
// сеть считает наиболее уместным для данной страны.
func (e *Engine) providenceCountryEvent(d *ProvidenceState, c *Country) int {
	if d == nil || c == nil {
		return -1
	}
	if providenceModelValid() {
		scores := aiNNForward(&providenceNNModel, e.providenceFeatures(d, c))
		if len(scores) == ProvidenceCountryEvents {
			idx, _ := providenceTopClass(scores)
			if idx >= 0 && idx < ProvidenceCountryEvents {
				return idx
			}
		}
	}
	// Резерв без сети: детерминированный выбор среди 12 странских событий.
	return int(stableHash("providence-event", fmt.Sprintf("%d", e.Time), c.ID) % uint32(ProvidenceCountryEvents))
}

// providenceNNChoose выбирает цель и знамение:
//  1. Мировая сеть решает, нужно ли мировое знамение; если да — возвращает
//     мир (nil) и индекс мирового события.
//  2. Иначе цель выбирается нейтрально (по stableHash среди всех держав —
//     у игрока и ИИ равные шансы), а сеть стран подбирает для неё знамение
//     по текущему состоянию: голодному — хлеб, больному — исцеление,
//     богатому при гневном настроении — ревизию или потоп.
func (e *Engine) providenceNNChoose(d *ProvidenceState) (*Country, int) {
	if d == nil {
		return nil, -1
	}
	if !providenceModelValid() {
		return e.providenceFallbackChoose(e.Time)
	}
	if cls := e.providenceWorldDecision(d); cls >= 0 && cls != ProvidenceWorldNoneClass {
		if idx := ProvidenceWorldEventIndex(cls); idx >= 0 {
			return nil, idx
		}
	}
	target := e.providencePickTarget(d)
	if target == nil {
		return e.providenceFallbackChoose(e.Time)
	}
	idx := e.providenceCountryEvent(d, target)
	if idx < 0 || idx >= ProvidenceCountryEvents {
		return e.providenceFallbackChoose(e.Time)
	}
	return target, idx
}

// providencePickTarget выбирает страну нейтрально и по кругу: среди держав
// с наименьшим числом полученных знамений, при равенстве — детерминированный
// жребий (stableHash от дня и ID). Так никто не забыт и никто не любимчик:
// игрок и ИИ получают знамения поровну.
func (e *Engine) providencePickTarget(d *ProvidenceState) *Country {
	ids := e.CountryIDs()
	if len(ids) == 0 {
		return nil
	}
	var best *Country
	bestCount := int(^uint(0) >> 1)
	bestTie := uint32(0)
	for _, id := range ids {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		cnt := 0
		if d != nil && d.TargetCounts != nil {
			cnt = d.TargetCounts[id]
		}
		tie := stableHash("providence-target", fmt.Sprintf("%d", e.Time), id)
		if best == nil || cnt < bestCount || (cnt == bestCount && tie > bestTie) {
			best = c
			bestCount = cnt
			bestTie = tie
		}
	}
	return best
}

// providenceFallbackChoose — детерминированный резерв, если веса сетей не загружены.
func (e *Engine) providenceFallbackChoose(day int) (*Country, int) {
	ev := int(stableHash("providence-event", fmt.Sprintf("%d", day)) % uint32(len(providenceEventDefs)))
	if providenceEventDefs[ev].Kind == "world" {
		return nil, ev
	}
	if c := e.providencePickTarget(e.Providence); c != nil {
		return c, ev % ProvidenceCountryEvents
	}
	return nil, ev
}
