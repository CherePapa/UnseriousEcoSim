package simulation

import (
	"encoding/json"
	"math"
	"testing"
)

func newTestEngine(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine(42)
	// Отключаем случайные события, чтобы проверять чистую экономику.
	e.EventsByEra = map[Era][]RandomEvent{}
	return e
}

func TestNewEngineInitialState(t *testing.T) {
	e := NewEngine(1)
	if e.Time != 0 {
		t.Fatalf("unexpected initial time: %d", e.Time)
	}
	if len(e.Countries) != DefaultCountryCount {
		t.Fatalf("expected %d random countries, got %d", DefaultCountryCount, len(e.Countries))
	}
	if e.World == nil || len(e.World.Tiles) == 0 {
		t.Fatal("world must be generated")
	}
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c.Era != EraStone {
			t.Errorf("%s: initial era = %v, want stone", id, c.Era)
		}
		if c.Name == "" || c.Archetype == "" {
			t.Errorf("%s: name and archetype must be set", id)
		}
		if c.Population <= 0 || c.GDP <= 0 || c.Treasury < 0 {
			t.Errorf("%s: invalid starting economy: pop=%d gdp=%v treasury=%v", id, c.Population, c.GDP, c.Treasury)
		}
		if len(c.Resources) == 0 {
			t.Errorf("%s: no starting resources", id)
		}
		if owned := len(e.World.TilesByOwner(id)); owned < 1 || owned > MaxStartTiles {
			t.Errorf("%s: owns %d tiles, want 1..%d", id, owned, MaxStartTiles)
		}
	}
	for _, era := range AllEras {
		if len(e.EventsByEra[era]) == 0 {
			t.Errorf("era %v has no events registered", era)
		}
	}
}

func TestInitEventsIdempotent(t *testing.T) {
	e := NewEngine(1)
	first := len(e.EventsByEra[EraStone])
	e.InitEvents()
	e.InitEvents()
	if got := len(e.EventsByEra[EraStone]); got != first {
		t.Fatalf("InitEvents duplicated events: %d -> %d", first, got)
	}
}

func TestEraDoesNotAdvanceByTimeAlone(t *testing.T) {
	e := newTestEngine(t)
	for i := 0; i < 200; i++ {
		e.Tick()
	}
	for id, c := range e.Countries {
		if c.Era != EraStone {
			t.Fatalf("%s: era advanced without technologies: %v", id, c.Era)
		}
	}
}

func TestOilBonusOnlyInIndustrialEra(t *testing.T) {
	e := NewEngine(1)
	e.EventsByEra = map[Era][]RandomEvent{}

	c := &Country{
		Era: EraStone,
		Resources: map[string]*Resource{
			"oil": {Name: "Нефть", Price: 80, Quantity: 300},
		},
	}

	// Каменный век: 300*0.99 + 3 = 300 (нет индустриального множителя 1.4).
	e.updateCountry(c)
	if math.Abs(c.Resources["oil"].Quantity-300) > 1e-9 {
		t.Fatalf("stone age oil = %v, want 300 (industrial bonus must not apply)", c.Resources["oil"].Quantity)
	}

	// Индустриальная эра: 300*0.99 + 3*1.4 = 301.2.
	c.Era = EraIndustrial
	e.updateCountry(c)
	if math.Abs(c.Resources["oil"].Quantity-301.2) > 1e-9 {
		t.Fatalf("industrial oil = %v, want 301.2", c.Resources["oil"].Quantity)
	}
}

func TestIronProducedOncePerTick(t *testing.T) {
	e := NewEngine(1)
	e.EventsByEra = map[Era][]RandomEvent{}
	c := &Country{Era: EraStone, Resources: map[string]*Resource{
		"iron": {Name: "Железо", Price: 50, Quantity: 500},
	}}
	e.updateCountry(c)
	// 500*0.99 + 5 = 500 (раньше прибавлялось 2 раза).
	if math.Abs(c.Resources["iron"].Quantity-500) > 1e-9 {
		t.Fatalf("iron = %v, want 500", c.Resources["iron"].Quantity)
	}
}

func TestTickKeepsResourcesValid(t *testing.T) {
	e := NewEngine(7) // с реальными событиями
	for i := 0; i < 1500; i++ {
		e.Tick()
	}
	for id, c := range e.Countries {
		if c.Population < 0 {
			t.Errorf("%s: negative population %d", id, c.Population)
		}
		if c.GDP < 0 {
			t.Errorf("%s: negative GDP %v", id, c.GDP)
		}
		if c.Treasury < 0 {
			t.Errorf("%s: negative treasury %v", id, c.Treasury)
		}
		for name, res := range c.Resources {
			if res.Quantity < 0 || math.IsNaN(res.Quantity) || math.IsInf(res.Quantity, 0) {
				t.Errorf("%s.%s: invalid quantity %v", id, name, res.Quantity)
			}
		}
	}
}

func TestWheatStaysPositiveOverTime(t *testing.T) {
	e := newTestEngine(t)
	for i := 0; i < 2000; i++ {
		e.Tick()
	}
	for id, c := range e.Countries {
		w := resourceQuantity(c, "wheat")
		if w <= 0 {
			t.Errorf("%s: wheat ran out (%v) at tick %d", id, w, e.Time)
		}
	}
}

func TestTickIsDeterministic(t *testing.T) {
	run := func() []byte {
		e := NewEngine(12345)
		for i := 0; i < 200; i++ {
			e.Tick()
		}
		data, err := json.Marshal(struct {
			Time      int
			Countries map[string]*Country
		}{e.Time, e.Countries})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return data
	}

	a, b := run(), run()
	if string(a) != string(b) {
		t.Fatalf("same seed produced different results:\n%s\n%s", a, b)
	}
}

func TestEventEffectsApply(t *testing.T) {
	e := NewEngine(1)
	id := firstID(e)
	e.EventsByEra = map[Era][]RandomEvent{
		EraStone: {{
			Name:    "Тест",
			Chance:  100,
			Trigger: func(c *Country, _ *Engine) bool { return c.ID == id },
			Effect:  func(c *Country, _ *Engine) { c.Population += 1000 },
		}},
	}
	before := e.Countries[id].Population
	e.Tick()
	if got := e.Countries[id].Population; got != before+1000 {
		t.Fatalf("event effect not applied: population %d -> %d", before, got)
	}
}

func TestEraJSONRoundTrip(t *testing.T) {
	for _, era := range AllEras {
		data, err := json.Marshal(era)
		if err != nil {
			t.Fatalf("marshal %v: %v", era, err)
		}
		var got Era
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatalf("unmarshal %s: %v", data, err)
		}
		if got != era {
			t.Fatalf("era round trip: got %v, want %v", got, era)
		}
	}
	var bad Era
	if err := json.Unmarshal([]byte(`"space"`), &bad); err == nil {
		t.Fatal("expected error for unknown era")
	}
}
