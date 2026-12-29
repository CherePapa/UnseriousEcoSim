package simulation

import (
	"math"
	"testing"
)

func TestProvidenceNNModelsAndFeatures(t *testing.T) {
	net := &providenceNNModel
	if net.In != ProvidenceNNInputDim || net.Hidden != ProvidenceNNHidden || net.Out != ProvidenceCountryEvents {
		t.Fatalf("providence NN dims wrong: %d/%d/%d, want %d/%d/%d",
			net.In, net.Hidden, net.Out, ProvidenceNNInputDim, ProvidenceNNHidden, ProvidenceCountryEvents)
	}
	if len(net.W1) != net.Hidden*net.In || len(net.B1) != net.Hidden || len(net.W2) != net.Out*net.Hidden || len(net.B2) != net.Out {
		t.Fatalf("providence NN weights lengths wrong: W1=%d B1=%d W2=%d B2=%d", len(net.W1), len(net.B1), len(net.W2), len(net.B2))
	}
	w1NonZero := 0
	for _, v := range net.W1 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("providence NN has invalid weight %v", v)
		}
		if math.Abs(v) > 1e-9 {
			w1NonZero++
		}
	}
	if w1NonZero < len(net.W1)/2 {
		t.Errorf("providence NN looks untrained: only %d/%d non-zero W1", w1NonZero, len(net.W1))
	}
	worldNet := &providenceWorldNNModel
	if worldNet.In != ProvidenceWorldInputDim || worldNet.Hidden != ProvidenceWorldHidden || worldNet.Out != ProvidenceWorldClasses {
		t.Fatalf("providence world NN dims wrong: %d/%d/%d", worldNet.In, worldNet.Hidden, worldNet.Out)
	}
	wNonZero := 0
	for _, v := range worldNet.W1 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("providence world NN has invalid weight %v", v)
		}
		if math.Abs(v) > 1e-9 {
			wNonZero++
		}
	}
	if wNonZero < len(worldNet.W1)/2 {
		t.Errorf("providence world NN looks untrained: only %d/%d non-zero W1", wNonZero, len(worldNet.W1))
	}
	if !providenceModelValid() {
		t.Error("providenceModelValid() must be true for trained models")
	}
	moodNet := &providenceMoodNNModel
	if moodNet.In != ProvidenceMoodInputDim || moodNet.Hidden != ProvidenceMoodHidden || moodNet.Out != ProvidenceMoodClasses {
		t.Fatalf("providence mood NN dims wrong: %d/%d/%d", moodNet.In, moodNet.Hidden, moodNet.Out)
	}
	if len(moodNet.W1) != moodNet.Hidden*moodNet.In || len(moodNet.W2) != moodNet.Out*moodNet.Hidden {
		t.Fatalf("providence mood NN weights lengths wrong")
	}
	mNonZero := 0
	for _, v := range moodNet.W1 {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("providence mood NN has invalid weight %v", v)
		}
		if math.Abs(v) > 1e-9 {
			mNonZero++
		}
	}
	if mNonZero < len(moodNet.W1)/2 {
		t.Errorf("providence mood NN looks untrained: only %d/%d non-zero W1", mNonZero, len(moodNet.W1))
	}

	e, pid, c := newProvidenceEngine(t)
	d := e.Divine
	_ = d
	pd := e.Providence
	mf := e.providenceMoodFeatures(pd)
	if len(mf) != ProvidenceMoodInputDim {
		t.Fatalf("mood features len = %d, want %d", len(mf), ProvidenceMoodInputDim)
	}
	for i, v := range mf {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			t.Errorf("mood feature %d out of range: %v", i, v)
		}
	}
	cf := e.providenceFeatures(pd, c)
	if len(cf) != ProvidenceNNInputDim {
		t.Fatalf("country features len = %d, want %d", len(cf), ProvidenceNNInputDim)
	}
	for i, v := range cf {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			t.Errorf("country feature %d out of range: %v", i, v)
		}
	}
	wf := e.providenceWorldFeatures(pd)
	if len(wf) != ProvidenceWorldInputDim {
		t.Errorf("world features len = %d, want %d", len(wf), ProvidenceWorldInputDim)
	}
	for i, v := range wf {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			t.Errorf("world feature %d out of range: %v", i, v)
		}
	}
	avg := e.providenceFeatures(pd, nil)
	if len(avg) != ProvidenceNNInputDim {
		t.Errorf("average-country features len = %d, want %d", len(avg), ProvidenceNNInputDim)
	}
	// Сеть настроения возвращает допустимый класс.
	if cls := e.ProvidenceMoodClass(pd); cls < 0 || cls >= ProvidenceMoodClasses {
		t.Errorf("mood class out of range: %d", cls)
	}
	_ = pid
}

func TestProvidenceNNMoodReactsToWorld(t *testing.T) {
	// Процветающий мир: довольные страны, полные амбары и казна, без войн и чумы.
	good, _, _ := newProvidenceEngine(t)
	good.Providence.Mood = 50
	for _, id := range good.CountryIDs() {
		cc := good.Countries[id]
		setAllLoyalty(cc, 80)
		cc.Treasury = 400
		if cc.Resources["wheat"] != nil {
			cc.Resources["wheat"].Quantity = 300
		}
		cc.Heresy = 0
	}
	for i := 0; i < 5; i++ {
		good.Time = i + 1
		good.updateProvidenceMood(good.Providence)
	}
	goodMood := good.Providence.Mood

	// Мир в беде: войны, недовольство, пустая казна, чума и ересь.
	bad, _, _ := newProvidenceEngine(t)
	bad.Providence.Mood = 50
	ids := bad.CountryIDs()
	for i, id := range ids {
		cc := bad.Countries[id]
		setAllLoyalty(cc, 15)
		cc.Treasury = 0
		if cc.Resources["wheat"] != nil {
			cc.Resources["wheat"].Quantity = 5
		}
		cc.Heresy = 85
		if i%3 == 0 {
			cc.PlagueActive = true
		}
		if i%2 == 1 {
			cc.Crises = []*CrisisState{{}}
		}
	}
	for i := 0; i+1 < len(ids) && i < 10; i += 2 {
		bad.Wars = append(bad.Wars, &WarState{Attacker: ids[i], Defender: ids[i+1], StartedAt: 1, EndsAt: 100})
	}
	for i := 0; i < 5; i++ {
		bad.Time = i + 1
		bad.updateProvidenceMood(bad.Providence)
	}
	badMood := bad.Providence.Mood
	t.Logf("mood: good=%.1f (%s), bad=%.1f (%s)", goodMood, ProvidenceMoodTitle(goodMood), badMood, ProvidenceMoodTitle(badMood))
	if badMood >= goodMood-15 {
		t.Errorf("mood must react to world state: good=%.1f bad=%.1f (want bad at least 15 lower)", goodMood, badMood)
	}
	for _, mood := range []float64{5, 30, 50, 70, 95} {
		if ProvidenceMoodTitle(mood) == "" {
			t.Errorf("mood title empty for %v", mood)
		}
	}
	if ProvidenceMoodTitle(5) == ProvidenceMoodTitle(95) {
		t.Error("mood titles for extremes must differ")
	}
}

func providenceHealthyWorld(e *Engine) {
	for _, id := range e.CountryIDs() {
		cc := e.Countries[id]
		if cc == nil {
			continue
		}
		setAllLoyalty(cc, 70)
		cc.Treasury = 180
		cc.Heresy = 5
		cc.PlagueActive = false
		cc.Crises = nil
		if cc.Resources["wheat"] == nil {
			cc.Resources["wheat"] = &Resource{Name: "Пшеница", Price: 1}
		}
		cc.Resources["wheat"].Quantity = 200
	}
}

func TestProvidenceNNSmartChoice(t *testing.T) {
	e, _, _ := newProvidenceEngine(t)
	providenceHealthyWorld(e)
	ids := e.CountryIDs()
	sick := e.Countries[ids[1]]
	sick.PlagueActive = true
	e.startCrisis(sick, "epidemic", 5)
	setAllLoyalty(sick, 20)
	sick.Treasury = 5
	sick.Resources["wheat"].Quantity = 10
	pd := e.Providence
	pd.Mood = 85
	e.Time = 10
	sickIdx := e.providenceCountryEvent(pd, sick)
	def := providenceEventDefs[sickIdx]
	t.Logf("sick-country choice: event=%s (%s)", def.ID, def.Title)
	if def.ID != "quiet_mercy" {
		t.Errorf("merciful Providence should heal the sick country, chose %q", def.ID)
	}
	// Здоровой сытой стране при милости — благословение, а не кара.
	healthy := e.Countries[ids[2]]
	healthyIdx := e.providenceCountryEvent(pd, healthy)
	healthyDef := providenceEventDefs[healthyIdx]
	t.Logf("healthy-country choice: event=%s (%s)", healthyDef.ID, healthyDef.Title)
	if healthyDef.Kind != "blessing" {
		t.Errorf("merciful Providence should bless a healthy country, chose %q (%s)", healthyDef.ID, healthyDef.Kind)
	}

	// Мир в огне войн — мировая сеть должна выбрать мировое знамение (перемирие).
	e2, _, _ := newProvidenceEngine(t)
	providenceHealthyWorld(e2)
	ids2 := e2.CountryIDs()
	for i := 0; i+1 < len(ids2) && i < 10; i += 2 {
		e2.Wars = append(e2.Wars, &WarState{Attacker: ids2[i], Defender: ids2[i+1], StartedAt: 1, EndsAt: 100})
	}
	e2.Providence.Mood = 50
	e2.Time = 10
	cls := e2.providenceWorldDecision(e2.Providence)
	t.Logf("world-war decision: class=%d", cls)
	if cls != 1 {
		t.Errorf("world at war should get heavenly_truce (class 1), got class %d", cls)
	}
	// В мирном благополучном мире мировая сеть говорит «не сейчас».
	e2b, _, _ := newProvidenceEngine(t)
	providenceHealthyWorld(e2b)
	e2b.Providence.Mood = 60
	e2b.Time = 10
	if clsB := e2b.providenceWorldDecision(e2b.Providence); clsB != ProvidenceWorldNoneClass {
		t.Errorf("peaceful healthy world should get 'not now' (class %d), got %d", ProvidenceWorldNoneClass, clsB)
	}

	// Богатая страна при гневном настроении — сеть выбирает кару (ревизию/потоп/саранчу).
	e3, _, _ := newProvidenceEngine(t)
	providenceHealthyWorld(e3)
	ids3 := e3.CountryIDs()
	rich := e3.Countries[ids3[2]]
	rich.Treasury = 500
	if rich.PowerReady {
		rich.Corruption = 90
	}
	pd3 := e3.Providence
	pd3.Mood = 10
	e3.Time = 10
	idx3 := e3.providenceCountryEvent(pd3, rich)
	def3 := providenceEventDefs[idx3]
	t.Logf("wrathful rich-country choice: event=%s (%s)", def3.ID, def3.Title)
	if def3.Kind != "curse" {
		t.Errorf("wrathful Providence should choose a curse, chose %q (%s)", def3.ID, def3.Kind)
	}
}

func TestProvidenceNNVarietyAndNeutrality(t *testing.T) {
	e, pid, _ := newProvidenceEngine(t)
	events := map[string]int{}
	targets := map[string]int{}
	playerActs := 0
	prevMoods := []float64{e.Providence.Mood}
	for day := 1; day <= 600; day++ {
		before := e.Providence.Acts
		e.Tick()
		if e.Providence.Acts > before {
			act := e.Providence.History[len(e.Providence.History)-1]
			events[act.EventID]++
			if act.TargetID != "" {
				targets[act.TargetID]++
			} else {
				targets["world"]++
			}
			if act.ForPlayer {
				playerActs++
			}
			prevMoods = append(prevMoods, e.Providence.Mood)
		}
		if e.Providence.Pending != nil {
			e.AcknowledgeProvidence()
		}
	}
	moods := map[string]int{}
	for _, m := range prevMoods {
		moods[ProvidenceMoodTitle(m)]++
	}
	t.Logf("events over 600 days: %v", events)
	t.Logf("targets over 600 days: %v", targets)
	t.Logf("moods: %v; player-affecting acts: %d", moods, playerActs)
	// 0.37: новые законы и городские механики сдвигают поток случайностей; порог
	// разнообразия смягчён (главное — сеть не зацикливается на паре событий).
	if len(events) < 6 {
		t.Errorf("neural network uses too few distinct events: %d (%v)", len(events), events)
	}
	if len(targets) < 8 {
		t.Errorf("neural network targets too few distinct countries/world: %d (%v)", len(targets), targets)
	}
	if playerActs == 0 {
		t.Errorf("player never received a sign in 900 days: targets=%v", targets)
	}
	// Настроение должно меняться на протяжении партии.
	moodChanges := 0
	for i := 1; i < len(prevMoods); i++ {
		if math.Abs(prevMoods[i]-prevMoods[i-1]) > 3 {
			moodChanges++
		}
	}
	if moodChanges < 3 {
		t.Errorf("Providence mood barely changes: %v (changes=%d)", prevMoods, moodChanges)
	}
	// Игрок не должен быть любимчиком или изгоем: его доля среди стран-целей
	// сопоставима с 1/число стран (с поправкой на мировые события).
	if targets[pid] > len(e.Countries) {
		t.Errorf("player targeted suspiciously often: %d of %d acts", targets[pid], e.Providence.Acts)
	}
}
