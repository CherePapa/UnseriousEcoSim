package simulation

import (
	"math"
	"strings"
	"testing"
)

func TestWorldRulesNormalizeAndHelpers(t *testing.T) {
	def := DefaultWorldRules()
	if def.Aggression != AggressionNormal || def.EventRate != 100 || def.DilemmaRate != 100 || def.ResearchRate != 100 {
		t.Fatalf("default rules wrong: %+v", def)
	}
	var zero WorldRules
	if got := zero.Normalized(); got != def {
		t.Errorf("zero rules must normalize to defaults, got %+v", got)
	}
	bad := WorldRules{Aggression: "nonsense", EventRate: -5, DilemmaRate: 1, ResearchRate: 9999}.Normalized()
	if bad.Aggression != AggressionNormal || bad.EventRate != 100 || bad.DilemmaRate != RateMin || bad.ResearchRate != RateMax {
		t.Errorf("bad rules normalized wrong: %+v", bad)
	}
	if got := (WorldRules{Aggression: AggressionRuthless}).Normalized().Aggression; got != AggressionRuthless {
		t.Errorf("known aggression lost: %q", got)
	}

	// При обычных нравах вспомогательные пороги совпадают с прежними константами.
	if def.aiWarChance() != 8 || def.aiWarRatio() != 2.0 || def.aiWarRelationLimit() != 0 {
		t.Errorf("normal AI war parameters changed: chance=%d ratio=%v rel=%d", def.aiWarChance(), def.aiWarRatio(), def.aiWarRelationLimit())
	}
	if def.coalitionWarChance() != 10 || def.allyCallBonus() != 0 {
		t.Errorf("normal coalition/ally parameters changed: %d/%d", def.coalitionWarChance(), def.allyCallBonus())
	}

	levels := []string{AggressionPeaceful, AggressionNormal, AggressionAggressive, AggressionRuthless}
	for i, level := range levels {
		r := WorldRules{Aggression: level}.Normalized()
		if r.AggressionTitle() == "" {
			t.Errorf("%s: empty title", level)
		}
		if i > 0 {
			prev := WorldRules{Aggression: levels[i-1]}.Normalized()
			if r.aiWarChance() <= prev.aiWarChance() {
				t.Errorf("%s: war chance must grow: %d <= %d", level, r.aiWarChance(), prev.aiWarChance())
			}
			if r.aiWarRatio() >= prev.aiWarRatio() {
				t.Errorf("%s: war ratio must shrink: %v >= %v", level, r.aiWarRatio(), prev.aiWarRatio())
			}
			if r.aiWarRelationLimit() <= prev.aiWarRelationLimit() {
				t.Errorf("%s: relation limit must grow: %d <= %d", level, r.aiWarRelationLimit(), prev.aiWarRelationLimit())
			}
			if r.coalitionWarChance() <= prev.coalitionWarChance() {
				t.Errorf("%s: coalition chance must grow: %d <= %d", level, r.coalitionWarChance(), prev.coalitionWarChance())
			}
			if r.allyCallBonus() <= prev.allyCallBonus() {
				t.Errorf("%s: ally bonus must grow: %d <= %d", level, r.allyCallBonus(), prev.allyCallBonus())
			}
		}
	}
	if (WorldRules{Aggression: AggressionPeaceful}).coalitionWarChance() != 0 {
		t.Error("peaceful ganders must never take chats to war")
	}
}

// TestWorldRulesDefaultsKeepDeterminism: нулевые правила и явные обычные
// правила дают одинаковый мир — старые сейвы и тесты не меняют поведение.
func TestWorldRulesDefaultsKeepDeterminism(t *testing.T) {
	run := func(rules WorldRules) *Engine {
		e := NewEngine(777)
		e.PlayerCountry = e.CountryIDs()[0]
		e.Rules = rules
		for i := 0; i < 140; i++ {
			e.Tick()
		}
		return e
	}
	a := run(DefaultWorldRules())
	b := run(WorldRules{})
	if a.Time != b.Time || len(a.Chronicle) != len(b.Chronicle) || len(a.Wars) != len(b.Wars) || len(a.Armies) != len(b.Armies) {
		t.Fatalf("default and zero rules diverged: time %d/%d chronicle %d/%d wars %d/%d armies %d/%d",
			a.Time, b.Time, len(a.Chronicle), len(b.Chronicle), len(a.Wars), len(b.Wars), len(a.Armies), len(b.Armies))
	}
	for _, id := range a.CountryIDs() {
		if a.Countries[id].GDP != b.Countries[id].GDP || a.Countries[id].LaughPoints != b.Countries[id].LaughPoints {
			t.Fatalf("country %s diverged: GDP %v/%v laugh %v/%v", id,
				a.Countries[id].GDP, b.Countries[id].GDP, a.Countries[id].LaughPoints, b.Countries[id].LaughPoints)
		}
	}
}

func countEvents(e *Engine) int {
	n := 0
	for _, entry := range e.Chronicle {
		if strings.HasPrefix(entry.Text, "Событие «") {
			n++
		}
	}
	return n
}

// TestWorldRulesEventRate: чаще события — больше событий; реже — меньше.
func TestWorldRulesEventRate(t *testing.T) {
	run := func(rate int) *Engine {
		e := NewEngine(4242)
		e.PlayerCountry = e.CountryIDs()[0]
		e.Rules = WorldRules{Aggression: AggressionNormal, EventRate: rate, DilemmaRate: 100, ResearchRate: 100}
		for i := 0; i < 160; i++ {
			e.Tick()
		}
		return e
	}
	rare, normal, chaos := run(50), run(100), run(250)
	r, n, c := countEvents(rare), countEvents(normal), countEvents(chaos)
	t.Logf("event chronicle entries: rare=%d normal=%d chaos=%d", r, n, c)
	if r >= n {
		t.Errorf("rare events must be fewer than normal: %d >= %d", r, n)
	}
	if c <= n {
		t.Errorf("chaos events must be more than normal: %d <= %d", c, n)
	}
}

// TestWorldRulesAggressionWarCount: агрессивные нравы рождают больше войн.
func TestWorldRulesAggressionWarCount(t *testing.T) {
	// 0.22: карта и расстановка стран изменились, поэтому сравниваем суммарное
	// число войн на нескольких seed'ах — так проверка остаётся устойчивой.
	run := func(level string) int {
		total := 0
		for _, seed := range []int64{42, 43, 44, 45} {
			e := NewEngine(seed)
			e.PlayerCountry = e.CountryIDs()[0]
			e.Rules = WorldRules{Aggression: level, EventRate: 100, DilemmaRate: 100, ResearchRate: 100}
			for i := 0; i < 100; i++ {
				e.Tick()
			}
			total += len(e.Wars)
		}
		return total
	}
	p := run(AggressionPeaceful)
	n := run(AggressionNormal)
	g := run(AggressionAggressive)
	r := run(AggressionRuthless)
	t.Logf("active wars at day 100: peaceful=%d normal=%d aggressive=%d ruthless=%d", p, n, g, r)
	if p > n {
		t.Errorf("peaceful ganders must not declare more wars than normal: %d > %d", p, n)
	}
	if g <= n {
		t.Errorf("aggressive ganders must declare more wars than normal: %d <= %d", g, n)
	}
	if r <= p {
		t.Errorf("ruthless ganders must declare more wars than peaceful: %d <= %d", r, p)
	}
}

// TestWorldRulesResearchRate: скорость науки масштабирует очки исследований.
func TestWorldRulesResearchRate(t *testing.T) {
	sample := func(rate int) float64 {
		e := newTestEngine(t)
		c := firstCountry(e)
		c.Research = "pottery"
		c.ResearchPoints = 0
		e.Rules = WorldRules{ResearchRate: rate}
		e.processResearch(c)
		return c.ResearchPoints
	}
	base := sample(100)
	if base <= 0 {
		t.Fatalf("base research points = %v, want > 0", base)
	}
	if got := sample(200); math.Abs(got-base*2) > 1e-9 {
		t.Errorf("research at 200%% = %v, want %v", got, base*2)
	}
	if got := sample(75); math.Abs(got-base*0.75) > 1e-9 {
		t.Errorf("research at 75%% = %v, want %v", got, base*0.75)
	}
}
