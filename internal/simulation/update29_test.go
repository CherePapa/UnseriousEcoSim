package simulation

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func newProvidenceEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureProvidence()
	return e, e.PlayerCountry, e.Countries[e.PlayerCountry]
}

func TestProvidenceCatalogNeutralAndGodMode(t *testing.T) {
	events := ProvidenceEvents()
	if len(events) != 15 {
		t.Fatalf("providence events = %d, want 15", len(events))
	}
	counts := map[string]int{}
	ids := map[string]bool{}
	for _, ev := range events {
		counts[ev.Kind]++
		if ev.ID == "" || ev.Title == "" || ev.Text == "" || ev.Flavor == "" || ev.Apply == nil {
			t.Errorf("event incomplete: %+v", ev)
		}
		if ids[ev.ID] {
			t.Errorf("duplicate event id %q", ev.ID)
		}
		ids[ev.ID] = true
		if ev.Kind != "blessing" && ev.Kind != "curse" && ev.Kind != "world" {
			t.Errorf("event %q unknown kind %q", ev.ID, ev.Kind)
		}
		if ev.Kind == "world" && strings.Contains(ev.Text, "%s") {
			t.Errorf("world event %q must not have country placeholder in text", ev.ID)
		}
	}
	// Нейтральность: благословений и кар поровну, плюс мировые события.
	if counts["blessing"] != 6 || counts["curse"] != 6 || counts["world"] != 3 {
		t.Errorf("providence event balance wrong: %v", counts)
	}
	if _, ok := LookupProvidenceEvent("manna"); !ok {
		t.Error("LookupProvidenceEvent(manna) failed")
	}
	if _, ok := LookupProvidenceEvent("nope"); ok {
		t.Error("unknown event must not be found")
	}

	e, _, _ := newProvidenceEngine(t)
	if e.Providence == nil || !e.Providence.Enabled {
		t.Fatal("EnsureProvidence must enable providence")
	}
	e.EnsureProvidence()
	if !e.Providence.Enabled {
		t.Error("EnsureProvidence must be idempotent")
	}

	// В режиме бога нейтральное Провидение не действует.
	ge := newTestEngine(t)
	ge.EnableGodMode("great_goose")
	if ge.Providence != nil {
		t.Errorf("god mode must not have providence, got %+v", ge.Providence)
	}
	ge.EnsureProvidence()
	if ge.Providence != nil {
		t.Error("EnsureProvidence must do nothing in god mode")
	}
	ge.Time = 100
	ge.processProvidence()
	if ge.Providence != nil {
		t.Error("processProvidence must do nothing in god mode")
	}
}

func TestProvidenceScheduleAndDeterminism(t *testing.T) {
	run := func() ([]byte, *Engine) {
		e := newTestEngine(t)
		e.PlayerCountry = e.CountryIDs()[0]
		e.EnsureProvidence()
		for day := 1; day <= 70; day++ {
			e.Tick()
		}
		data, err := json.Marshal(e.Providence)
		if err != nil {
			t.Fatalf("marshal providence: %v", err)
		}
		return data, e
	}
	a, ea := run()
	b, _ := run()
	if string(a) != string(b) {
		t.Errorf("providence must be deterministic:\n%s\n%s", a, b)
	}
	p := ea.Providence
	if p.Acts == 0 {
		t.Fatal("providence must have acted within 70 days")
	}
	if p.Acts != p.Blessings+p.Curses+p.WorldActs {
		t.Errorf("act counters mismatch: acts=%d b=%d c=%d w=%d", p.Acts, p.Blessings, p.Curses, p.WorldActs)
	}
	if len(p.History) != p.Acts {
		t.Errorf("history len = %d, want acts %d", len(p.History), p.Acts)
	}
	if p.LastActDay == 0 || p.LastActDay > 70 {
		t.Errorf("last act day = %d", p.LastActDay)
	}
	for i := 1; i < len(p.History); i++ {
		if gap := p.History[i].Day - p.History[i-1].Day; gap < 10 || gap > 16 {
			t.Errorf("acts gap = %d days, want 10..16 (days %d -> %d)", gap, p.History[i-1].Day, p.History[i].Day)
		}
	}
	// Игрок или весь мир за 70 дней должны были получить хотя бы одно знамение.
	if p.Blessings+p.Curses+p.WorldActs == 0 {
		t.Error("no acts recorded")
	}
}

func TestProvidenceEventEffects(t *testing.T) {
	eventByID := func(id string) ProvidenceEventDef {
		d, ok := LookupProvidenceEvent(id)
		if !ok {
			t.Fatalf("event %q missing", id)
		}
		return d
	}

	// Благословения.
	e, _, c := newProvidenceEngine(t)
	c.LaughPoints = 0
	wheat0 := resourceQuantity(c, "wheat")
	summary := eventByID("manna").Apply(e, c)
	if resourceQuantity(c, "wheat") <= wheat0 || c.LaughPoints != 4 || summary == "" {
		t.Errorf("manna effect wrong: wheat %v -> %v laugh=%v summary=%q", wheat0, resourceQuantity(c, "wheat"), c.LaughPoints, summary)
	}
	pop0 := c.Population
	eventByID("gentle_rain").Apply(e, c)
	if resourceQuantity(c, "wheat") < wheat0+70-1e-6 || c.Population <= pop0 {
		t.Errorf("gentle rain effect wrong: wheat=%v pop=%d", resourceQuantity(c, "wheat"), c.Population)
	}
	c.Research = "fire"
	c.ResearchPoints = 0
	eventByID("bright_thought").Apply(e, c)
	if c.ResearchPoints <= 0 {
		t.Errorf("bright thought must add research points, got %v", c.ResearchPoints)
	}
	tr0 := c.Treasury
	eventByID("golden_feather").Apply(e, c)
	if math.Abs(c.Treasury-(tr0+80)) > 1e-6 {
		t.Errorf("golden feather treasury = %v, want %v", c.Treasury, tr0+80)
	}
	c.PlagueActive = true
	c.PlagueSeen = false
	c.PlagueDays = 10
	c.LaughPoints = 0
	eventByID("quiet_mercy").Apply(e, c)
	if c.PlagueActive || !c.PlagueSeen || len(c.Crises) != 0 || c.LaughPoints != 3 {
		t.Errorf("quiet mercy failed: active=%v seen=%v crises=%d laugh=%v", c.PlagueActive, c.PlagueSeen, len(c.Crises), c.LaughPoints)
	}
	pop1 := c.Population
	eventByID("fertility").Apply(e, c)
	if c.Population <= pop1 {
		t.Errorf("fertility must grow population: %d -> %d", pop1, c.Population)
	}

	// Кары.
	c.Resources["wheat"].Quantity = 100
	eventByID("locusts").Apply(e, c)
	if q := resourceQuantity(c, "wheat"); math.Abs(q-65) > 1e-6 {
		t.Errorf("locusts wheat = %v, want 65", q)
	}
	setAllLoyalty(c, 50)
	eventByID("eclipse").Apply(e, c)
	for _, st := range c.Estates {
		if math.Abs(st.Loyalty-47) > 1e-6 {
			t.Errorf("eclipse loyalty = %v, want 47", st.Loyalty)
		}
	}
	cap := e.CapitalTile(c)
	cap.Buildings = append(cap.Buildings, "logging")
	pop2 := c.Population
	bcount := len(cap.Buildings)
	eventByID("sky_stone").Apply(e, c)
	if c.Population >= pop2 || len(cap.Buildings) != bcount-1 {
		t.Errorf("sky stone wrong: pop %d -> %d, buildings %d -> %d", pop2, c.Population, bcount, len(cap.Buildings))
	}
	c.Population = 10000
	eventByID("goose_murrain").Apply(e, c)
	if c.Population != 9600 || !hasActiveCrisis(c, "epidemic") {
		t.Errorf("goose murrain wrong: pop=%d crisis=%v", c.Population, hasActiveCrisis(c, "epidemic"))
	}
	c.Treasury = 200
	pop3 := c.Population
	eventByID("flood").Apply(e, c)
	if math.Abs(c.Treasury-186) > 1e-6 || c.Population >= pop3 {
		t.Errorf("flood wrong: treasury=%v pop %d -> %d", c.Treasury, pop3, c.Population)
	}
	c.Treasury = 200
	setAllLoyalty(c, 50)
	eventByID("heavenly_audit").Apply(e, c)
	if math.Abs(c.Treasury-170) > 1e-6 {
		t.Errorf("heavenly audit treasury = %v, want 170", c.Treasury)
	}
	for _, st := range c.Estates {
		if st.ID == "burghers" && math.Abs(st.Loyalty-47) > 1e-6 {
			t.Errorf("heavenly audit burghers = %v, want 47", st.Loyalty)
		}
	}

	// Мировые знамения.
	e2, _, c2 := newProvidenceEngine(t)
	ids := e2.CountryIDs()
	other := e2.Countries[ids[1]]
	wheatC := resourceQuantity(c2, "wheat")
	wheatO := resourceQuantity(other, "wheat")
	trC, trO := c2.Treasury, other.Treasury
	eventByID("year_of_plenty").Apply(e2, nil)
	if resourceQuantity(c2, "wheat") < wheatC+25-1e-6 || resourceQuantity(other, "wheat") < wheatO+25-1e-6 ||
		c2.Treasury < trC+20-1e-6 || other.Treasury < trO+20-1e-6 {
		t.Errorf("year of plenty did not affect all countries: wheat %v/%v, treasury %v/%v", resourceQuantity(c2, "wheat"), resourceQuantity(other, "wheat"), c2.Treasury, other.Treasury)
	}
	e2.Wars = []*WarState{{Attacker: ids[0], Defender: ids[1], StartedAt: 1, EndsAt: 100}}
	setAllLoyalty(c2, 50)
	c2.LaughPoints = 0
	eventByID("heavenly_truce").Apply(e2, nil)
	if len(e2.Wars) != 0 {
		t.Errorf("heavenly truce must end wars, left %d", len(e2.Wars))
	}
	for _, st := range c2.Estates {
		if math.Abs(st.Loyalty-52) > 1e-6 {
			t.Errorf("heavenly truce loyalty = %v, want 52", st.Loyalty)
		}
	}
	if c2.LaughPoints != 3 {
		t.Errorf("heavenly truce laugh = %v, want 3", c2.LaughPoints)
	}
	c2.Treasury = 200
	eventByID("world_audit").Apply(e2, nil)
	if math.Abs(c2.Treasury-180) > 1e-6 {
		t.Errorf("world audit treasury = %v, want 180", c2.Treasury)
	}
}

func TestProvidencePendingAndAcknowledge(t *testing.T) {
	e, pid, _ := newProvidenceEngine(t)
	sawPending, sawAITarget := false, false
	var pendingAct *ProvidenceAct
	for day := 1; day <= 600 && (!sawPending || !sawAITarget); day++ {
		e.Time = day
		before := e.Providence.Acts
		e.processProvidence()
		if e.Providence.Acts == before {
			continue
		}
		act := e.Providence.History[len(e.Providence.History)-1]
		if act.ForPlayer {
			if e.Providence.Pending == nil {
				t.Fatalf("day %d: player/world act must set pending: %+v", day, act)
			}
			if act.TargetID == pid || act.Kind == "world" {
				sawPending = true
				pendingAct = e.Providence.Pending
				// Пока окно не закрыто, новых знамений нет.
				actsBefore := e.Providence.Acts
				e.Time = day + 100
				e.processProvidence()
				if e.Providence.Acts != actsBefore {
					t.Errorf("pending act must pause new providence acts: %d -> %d", actsBefore, e.Providence.Acts)
				}
				if e.Providence.Pending == nil || e.Providence.Pending.Title == "" || e.Providence.Pending.Text == "" || e.Providence.Pending.Effects == "" {
					t.Errorf("pending act incomplete: %+v", e.Providence.Pending)
				}
				e.AcknowledgeProvidence()
				if e.Providence.Pending != nil {
					t.Error("AcknowledgeProvidence must clear pending")
				}
			}
		} else {
			if e.Providence.Pending != nil {
				t.Errorf("day %d: AI-targeted act must not set pending: %+v", day, act)
			}
			sawAITarget = true
		}
	}
	if !sawPending {
		t.Error("player/world providence act did not occur within 600 days")
	}
	if !sawAITarget {
		t.Error("AI-targeted providence act did not occur within 600 days")
	}
	if pendingAct == nil {
		t.Error("pending act missing")
	}

	// Детерминированный выбор цели и события: для одного дня результат одинаков.
	e2, pid2, _ := newProvidenceEngine(t)
	for day := 1; day <= 20; day++ {
		e2.Time = day
		e2.processProvidence()
	}
	// Сравниваем с движком с тем же seed (newTestEngine(42)).
	e3 := newTestEngine(t)
	e3.PlayerCountry = e3.CountryIDs()[0]
	e3.EnsureProvidence()
	for day := 1; day <= 20; day++ {
		e3.Time = day
		e3.processProvidence()
	}
	if e2.Providence.Acts != e3.Providence.Acts {
		t.Errorf("deterministic acts mismatch: %d vs %d", e2.Providence.Acts, e3.Providence.Acts)
	}
	_ = pid2
}
