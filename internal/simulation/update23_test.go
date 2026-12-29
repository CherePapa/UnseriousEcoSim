package simulation

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestGodModeEnableAndWorldRuns(t *testing.T) {
	e := NewEngine(42)
	e.EnableGodMode("great_goose")
	if !e.GodMode || e.PlayerCountry != GodCountryID {
		t.Fatalf("god mode not enabled: god=%v player=%q", e.GodMode, e.PlayerCountry)
	}
	if e.Divine == nil || e.Divine.Deity != "great_goose" || e.Divine.Faith <= 0 {
		t.Fatalf("divine state not initialized: %+v", e.Divine)
	}
	if len(e.Divine.Piety) != len(e.Countries) {
		t.Errorf("piety initialized for %d of %d countries", len(e.Divine.Piety), len(e.Countries))
	}
	faith0 := e.Divine.Faith
	for i := 0; i < 45; i++ {
		e.Tick()
	}
	if e.Divine.Faith <= faith0 {
		t.Errorf("faith did not grow over 45 days: %v -> %v", faith0, e.Divine.Faith)
	}
	if winner, kind := e.Victory(); winner != "" || kind != "" {
		t.Errorf("god mode must not trigger mortal victory: %q %q", winner, kind)
	}
	if len(e.Chronicle) == 0 {
		t.Error("god mode chronicle should record world events")
	}
	// ИИ должен управлять всеми странами: у кого-то появляются технологии/постройки.
	anyTech, anyBuild := false, false
	for _, c := range e.Countries {
		if len(c.Techs) > 0 {
			anyTech = true
		}
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if len(tile.Buildings) > 0 {
				anyBuild = true
			}
		}
	}
	if !anyTech {
		t.Error("AI countries should research in god mode")
	}
	if !anyBuild {
		t.Error("AI countries should build in god mode")
	}
	// Без режима бога всё по-прежнему: PlayerCountry не служебный, Divine nil.
	e2 := NewEngine(42)
	if e2.GodMode || e2.Divine != nil {
		t.Error("new regular engine must not be in god mode")
	}
}

func godTestEngine(t *testing.T, deity string, seed int64) (*Engine, *Country, *Tile) {
	t.Helper()
	e := NewEngine(seed)
	e.EnableGodMode(deity)
	id := e.CountryIDs()[0]
	c := e.Countries[id]
	tile := e.CapitalTile(c)
	if tile == nil {
		t.Fatalf("country %s has no capital", id)
	}
	return e, c, tile
}

func TestDivineCastCostsCooldownAndCommands(t *testing.T) {
	e, c, tile := godTestEngine(t, "great_goose", 42)
	d := e.Divine
	d.Faith = 1000
	d.FaithEarned = 1000
	wheat0 := resourceQuantity(c, "wheat")
	msg, err := e.CastDivinePower("harvest", tile.Q, tile.R)
	if err != nil {
		t.Fatalf("Cast harvest: %v", err)
	}
	if !strings.Contains(msg, "Хлеб насущный") {
		t.Errorf("harvest message = %q", msg)
	}
	// Великий Гусь: благословение 25 × 0.75 = 19 (с округлением).
	cost := e.DivinePowerCost(mustPower(t, "harvest"))
	if cost != 19 {
		t.Errorf("goose harvest cost = %v, want 19", cost)
	}
	// +20 за заповедь «Да будет свет» и +10 за заслугу «Первое деяние» (0.25).
	if math.Abs(d.Faith-(1000-19+20+10)) > 1e-6 {
		t.Errorf("faith after harvest + commandment + feat = %v, want %v", d.Faith, 1000-19+20+10)
	}
	if resourceQuantity(c, "wheat") <= wheat0 {
		t.Error("harvest must add wheat")
	}
	// 0.25: на ранге «Божок» (FaithEarned=1000) кулдауны −10%: 20 → 18.
	if d.Cooldowns["harvest"] != 18 {
		t.Errorf("harvest cooldown = %d, want 18", d.Cooldowns["harvest"])
	}
	if d.MiraclesCast != 1 || !d.UsedPowers["harvest"] || len(d.History) != 1 {
		t.Errorf("divine counters wrong: miracles=%d used=%v history=%d", d.MiraclesCast, d.UsedPowers, len(d.History))
	}
	if !containsString(d.CommandmentsDone, "first_light") {
		t.Errorf("first_light commandment not awarded: %v", d.CommandmentsDone)
	}
	if _, err := e.CastDivinePower("harvest", tile.Q, tile.R); err == nil || !strings.Contains(err.Error(), "восстанавливается") {
		t.Errorf("cooldown must block repeat cast: %v", err)
	}

	// Неизвестная сила.
	if _, err := e.CastDivinePower("nonsense", tile.Q, tile.R); err == nil {
		t.Error("unknown power must fail")
	}
	// Нехватка веры.
	d.Faith = 0
	if _, err := e.CastDivinePower("inspiration", tile.Q, tile.R); err == nil || !strings.Contains(err.Error(), "не хватает веры") {
		t.Errorf("faith shortage must block cast: %v", err)
	}
	// Нет цели.
	d.Faith = 1000
	if _, err := e.CastDivinePower("rain", -500, -500); err == nil || !strings.Contains(err.Error(), "выберите гекс страны") {
		t.Errorf("missing target must block country power: %v", err)
	}
	// Сила закрыта по рангу.
	d.FaithEarned = 0
	if _, err := e.CastDivinePower("golden_age", -500, -500); err == nil || !strings.Contains(err.Error(), "откроется на ранге") {
		t.Errorf("locked rank must block finale: %v", err)
	}
	// Кулдаун тикает в processDivine.
	d.FaithEarned = 1000
	for i := 0; i < 20; i++ {
		e.Time++
		e.processDivine()
	}
	if d.Cooldowns["harvest"] != 0 {
		t.Errorf("cooldown after 20 days = %d, want 0", d.Cooldowns["harvest"])
	}
	d.Faith = 1000
	if _, err := e.CastDivinePower("harvest", tile.Q, tile.R); err != nil {
		t.Errorf("harvest after cooldown: %v", err)
	}
}

func mustPower(t *testing.T, id string) DivinePowerDef {
	t.Helper()
	p, ok := LookupDivinePower(id)
	if !ok {
		t.Fatalf("power %q missing", id)
	}
	return p
}

func TestDivineAllPowersSmoke(t *testing.T) {
	for _, def := range DivinePowers() {
		if def.Category == "final" {
			continue
		}
		e := NewEngine(42)
		e.EnableGodMode("great_goose")
		d := e.Divine
		d.Faith = 10000
		d.FaithEarned = 5000
		id := e.CountryIDs()[0]
		c := e.Countries[id]
		tile := e.CapitalTile(c)
		if tile == nil {
			t.Fatalf("%s: no capital", def.ID)
		}
		q, r := tile.Q, tile.R
		if def.ID == "tribe_call" {
			found := false
			for _, cid := range e.CountryIDs() {
				cc := e.Countries[cid]
				if len(e.adjacentTribeTiles(cid)) > 0 {
					id = cid
					c = cc
					tile = e.CapitalTile(cc)
					q, r = tile.Q, tile.R
					found = true
					break
				}
			}
			if !found {
				t.Logf("skip tribe_call: no adjacent tribes in seed")
				continue
			}
			before := attitudeTo(e.adjacentTribeTiles(id)[0].Tribe, id)
			if _, err := e.CastDivinePower(def.ID, q, r); err != nil {
				t.Errorf("%s: %v", def.ID, err)
				continue
			}
			after := attitudeTo(e.adjacentTribeTiles(id)[0].Tribe, id)
			if after < before {
				t.Errorf("tribe_call lowered attitude: %d -> %d", before, after)
			}
			continue
		}
		if def.ID == "create_people" {
			// 0.38: новый народ создаётся только на ничейной земле без племени.
			var free *Tile
			for _, tt := range e.World.Tiles {
				if tt != nil && tt.Terrain != TerrainSea && tt.Owner == "" && tt.Tribe == nil {
					free = tt
					break
				}
			}
			if free == nil {
				t.Logf("skip create_people: no free land in seed")
				continue
			}
			q, r = free.Q, free.R
		}
		if def.ID == "meteor" {
			tile.Buildings = append(tile.Buildings, "logging")
		}
		if def.ID == "plague" {
			c.Crises = nil
		}
		var popBefore int
		if def.ID == "plague" || def.ID == "flood" || def.ID == "apocalypse" {
			popBefore = c.Population
		}
		msg, err := e.CastDivinePower(def.ID, q, r)
		if err != nil {
			t.Errorf("%s: cast failed: %v", def.ID, err)
			continue
		}
		if msg == "" {
			t.Errorf("%s: empty message", def.ID)
		}
		if d.MiraclesCast != 1 || !d.UsedPowers[def.ID] || len(d.History) != 1 {
			t.Errorf("%s: counters wrong miracles=%d used=%v history=%d", def.ID, d.MiraclesCast, d.UsedPowers, len(d.History))
		}
		if def.ID == "plague" && c.Population >= popBefore {
			t.Errorf("plague did not reduce population: %d -> %d", popBefore, c.Population)
		}
		if def.ID == "flood" && c.Population >= popBefore {
			t.Errorf("flood did not reduce population: %d -> %d", popBefore, c.Population)
		}
		if d.Faith < 0 {
			t.Errorf("%s: faith went negative: %v", def.ID, d.Faith)
		}
	}
}

func TestDivineFinales(t *testing.T) {
	e, c, _ := godTestEngine(t, "great_goose", 42)
	d := e.Divine
	d.Faith = 10000
	d.FaithEarned = 5000
	d.Piety[c.ID] = 50
	totalPopBefore := 0
	for _, cc := range e.Countries {
		totalPopBefore += cc.Population
	}
	if _, err := e.CastDivinePower("golden_age", -500, -500); err != nil {
		t.Fatalf("golden_age: %v", err)
	}
	if d.Ending != "golden_age" || d.EndingDay != e.Time {
		t.Errorf("golden_age ending state wrong: %q day %d", d.Ending, d.EndingDay)
	}
	if d.Piety[c.ID] < 50 {
		t.Errorf("golden_age must raise piety: %v", d.Piety[c.ID])
	}
	title, text := DivineEndingInfo(d.Ending)
	if title == "" || text == "" {
		t.Errorf("ending info empty: %q %q", title, text)
	}
	if _, err := e.CastDivinePower("harvest", c.CapitalQ, c.CapitalR); err == nil || !strings.Contains(err.Error(), "финал уже состоялся") {
		t.Errorf("ending must block powers until dismissed: %v", err)
	}
	e.DismissDivineEnding()
	if d.Ending != "" {
		t.Error("DismissDivineEnding must clear ending")
	}
	if winner, _ := e.Victory(); winner != "" {
		t.Error("finale must not trigger mortal victory")
	}

	e2, _, _ := godTestEngine(t, "thunderer", 43)
	d2 := e2.Divine
	d2.Faith = 10000
	d2.FaithEarned = 5000
	totalBefore := 0
	for _, cc := range e2.Countries {
		totalBefore += cc.Population
	}
	if _, err := e2.CastDivinePower("apocalypse", -500, -500); err != nil {
		t.Fatalf("apocalypse: %v", err)
	}
	totalAfter := 0
	for _, cc := range e2.Countries {
		totalAfter += cc.Population
	}
	if d2.Ending != "apocalypse" || totalAfter >= totalBefore {
		t.Errorf("apocalypse wrong: ending=%q pop %d -> %d", d2.Ending, totalBefore, totalAfter)
	}
	if d2.CommandmentsDone == nil || !containsString(d2.CommandmentsDone, "apocalypse") {
		t.Errorf("apocalypse commandment not awarded: %v", d2.CommandmentsDone)
	}
}

func TestDivineDeitiesCostsFaithAndCommandments(t *testing.T) {
	if len(Deities()) != 7 {
		t.Fatalf("expected 7 deities, got %d", len(Deities()))
	}
	if NormalizeDeity("nonsense") != "great_goose" || NormalizeDeity("thunderer") != "thunderer" {
		t.Error("deity normalization wrong")
	}
	harvest := mustPower(t, "harvest")
	costs := map[string]float64{}
	for _, id := range []string{"great_goose", "thunderer", "chaos", "ancient"} {
		e := NewEngine(42)
		e.EnableGodMode(id)
		costs[id] = e.DivinePowerCost(harvest)
	}
	if !(costs["great_goose"] < costs["ancient"] && costs["ancient"] < costs["thunderer"]) {
		t.Errorf("deity blessing costs wrong: %+v", costs)
	}
	if costs["chaos"] >= costs["ancient"] {
		t.Errorf("chaos must be cheaper: %+v", costs)
	}
	// Вера в день растёт с благочестием.
	e, _, _ := godTestEngine(t, "great_goose", 42)
	base := e.DivineFaithPerDay()
	if base <= 0 {
		t.Fatalf("faith per day = %v", base)
	}
	for id := range e.Divine.Piety {
		e.Divine.Piety[id] = 100
	}
	if high := e.DivineFaithPerDay(); high <= base {
		t.Errorf("piety must increase faith income: %v <= %v", high, base)
	}
	// Заповеди.
	d := e.Divine
	d.Faith, d.FaithEarned = 0, 0
	d.MiraclesCast = 5
	d.CursesCast = 1
	d.WarsEnded = 1
	for _, id := range []string{"harvest", "rain", "inspiration", "prophet", "whisper"} {
		d.UsedPowers[id] = true
	}
	ids := e.CountryIDs()
	for i, id := range ids {
		if i < 5 {
			d.Piety[id] = 80
		} else {
			d.Piety[id] = 20
		}
	}
	d.FaithEarned = DivineRankThresholds[len(DivineRankThresholds)-1]
	e.updateDivineCommandments()
	for _, want := range []string{"first_light", "heavenly_office", "bread_and_circuses", "heavenly_wrath", "peacemaker", "shepherd", "creator"} {
		if !containsString(d.CommandmentsDone, want) {
			t.Errorf("commandment %q must be done, got %v", want, d.CommandmentsDone)
		}
	}
	if d.Faith <= 0 {
		t.Error("commandments must award faith")
	}
	if got := d.Rank(); got != 4 || DivineRankTitle(got) != "Абсолют" {
		t.Errorf("rank at max faith = %d %q", got, DivineRankTitle(got))
	}
}

func TestGodModeDeterminism(t *testing.T) {
	run := func() []byte {
		e := NewEngine(99)
		e.EnableGodMode("chaos")
		d := e.Divine
		d.Faith = 2000
		d.FaithEarned = 2000
		c := e.Countries[e.CountryIDs()[0]]
		tile := e.CapitalTile(c)
		e.Time = 1
		if _, err := e.CastDivinePower("harvest", tile.Q, tile.R); err != nil {
			t.Fatalf("cast: %v", err)
		}
		for i := 0; i < 20; i++ {
			e.Tick()
		}
		data, err := json.Marshal(struct {
			Time       int
			Divine     *DivineState
			GDP        float64
			Population int
		}{e.Time, e.Divine, c.GDP, c.Population})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return data
	}
	a, b := run(), run()
	if string(a) != string(b) {
		t.Errorf("god mode must be deterministic:\n%s\n%s", a, b)
	}
}
