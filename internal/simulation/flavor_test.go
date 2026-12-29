package simulation

import (
	"math"
	"strings"
	"testing"
)

func TestEstateWantsChangeWithEraAndTech(t *testing.T) {
	e := newTestEngine(t)
	c := firstCountry(e)
	c.Era = EraStone
	c.Techs = nil

	stone := e.EstateWants(c, "peasants")
	if len(stone) != 2 {
		t.Fatalf("stone-age peasant wants = %d, want 2", len(stone))
	}

	c.Era = EraBronze
	bronze := e.EstateWants(c, "peasants")
	if len(bronze) != 3 {
		t.Fatalf("bronze-age peasant wants = %d, want 3", len(bronze))
	}
	foundPotteryWant := false
	for _, w := range bronze {
		if strings.Contains(w.Description, "посуда") {
			foundPotteryWant = true
			if w.Met {
				t.Error("pottery want must be unmet without pottery tech")
			}
		}
	}
	if !foundPotteryWant {
		t.Fatalf("bronze-age wants must include pottery want: %+v", bronze)
	}

	// Изучили технологию — хотелка выполнена, целевая лояльность выросла на 24.
	targetBefore := e.estateLoyaltyTarget(c, "peasants")
	c.Techs = []string{"pottery"}
	targetAfter := e.estateLoyaltyTarget(c, "peasants")
	if math.Abs(targetAfter-targetBefore-24) > 1e-9 {
		t.Errorf("loyalty target must rise by 24 after pottery: %v -> %v", targetBefore, targetAfter)
	}

	c.Era = EraIndustrial
	if ind := e.EstateWants(c, "peasants"); len(ind) != 5 {
		t.Errorf("industrial peasant wants = %d, want 5", len(ind))
	}
}

func TestEstatesDataConsistency(t *testing.T) {
	for _, est := range Estates() {
		for _, want := range est.Wants {
			if want.RequiresTech != "" {
				if _, ok := LookupTech(want.RequiresTech); !ok {
					t.Errorf("estate %s: want requires unknown tech %q", est.ID, want.RequiresTech)
				}
			}
			if want.Tech != "" {
				if _, ok := LookupTech(want.Tech); !ok {
					t.Errorf("estate %s: want references unknown tech %q", est.ID, want.Tech)
				}
			}
			if want.Building != "" {
				if _, ok := LookupBuilding(want.Building); !ok {
					t.Errorf("estate %s: want references unknown building %q", est.ID, want.Building)
				}
			}
			if want.Resource != "" {
				if _, ok := lookupGood(want.Resource); !ok {
					t.Errorf("estate %s: want references unknown resource %q", est.ID, want.Resource)
				}
			}
			if want.Privilege != "" {
				if _, ok := LookupPrivilege(want.Privilege); !ok {
					t.Errorf("estate %s: want references unknown privilege %q", est.ID, want.Privilege)
				}
			}
			if want.Law != "" {
				if _, ok := LookupLaw(want.Law); !ok {
					t.Errorf("estate %s: want references unknown law %q", est.ID, want.Law)
				}
			}
		}
	}
	for _, p := range Privileges() {
		if _, ok := LookupEstate(p.Estate); !ok {
			t.Errorf("privilege %s references unknown estate %q", p.ID, p.Estate)
		}
		for _, g := range p.AllowedGovernments {
			if _, ok := LookupGovernment(g); !ok {
				t.Errorf("privilege %s allows unknown government %q", p.ID, g)
			}
		}
	}
	if _, ok := LookupMutation("hybrid_bone_bellows"); !ok {
		t.Error("hybrid mutation must be present in mutation catalog")
	}
}

func TestChronicleRecordsProgress(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Population = 12000
	neutralResearchSetup(c)

	if err := e.SetResearch(id, "fire"); err != nil {
		t.Fatalf("SetResearch: %v", err)
	}
	for i := 0; i < 4; i++ {
		e.Tick()
	}

	found := false
	for _, entry := range e.ChronicleEntries() {
		if strings.Contains(entry.Text, "изучена технология «Огонь»") && strings.Contains(entry.Text, c.Name) {
			found = true
		}
	}
	if !found {
		t.Fatalf("chronicle must record learned tech, got %+v", e.ChronicleEntries())
	}
}

func TestDilemmaResolveAndEcho(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Estates = initialEstateStates()
	c.Government = "monarchy"
	c.Treasury = 500
	c.PendingDilemma = "peasant_land"

	if err := e.ResolveDilemma(id, 99); err == nil {
		t.Error("expected error for invalid option index")
	}
	if c.PendingDilemma == "" {
		t.Fatal("dilemma must stay pending after a bad choice")
	}

	peasantsBefore := e.EstateLoyalty(c, "peasants")
	noblesBefore := e.EstateLoyalty(c, "nobility")
	wheatBefore := resourceQuantity(c, "wheat")
	laughBefore := c.LaughPoints

	if err := e.ResolveDilemma(id, 0); err != nil {
		t.Fatalf("ResolveDilemma: %v", err)
	}
	if c.PendingDilemma != "" {
		t.Error("dilemma must be resolved")
	}
	if c.DilemmaCooldown != DilemmaCooldownDays {
		t.Errorf("dilemma cooldown = %d, want %d", c.DilemmaCooldown, DilemmaCooldownDays)
	}
	// Пока идёт передышка, новые дилеммы не выпадают даже при низкой лояльности.
	c.PendingDilemma = ""
	for i := 0; i < DilemmaCooldownDays; i++ {
		e.processDilemmas(c)
		if c.PendingDilemma != "" {
			t.Fatalf("dilemma %q triggered during cooldown on day %d", c.PendingDilemma, i)
		}
	}
	if e.EstateLoyalty(c, "peasants") <= peasantsBefore {
		t.Error("peasants must be happier after option 0")
	}
	if e.EstateLoyalty(c, "nobility") >= noblesBefore {
		t.Error("nobility must be less happy after option 0")
	}
	if len(c.PendingEchoes) != 1 || c.PendingEchoes[0].ID != "communal_harvest" {
		t.Fatalf("expected scheduled echo, got %+v", c.PendingEchoes)
	}
	if got := c.PendingEchoes[0].Due; got != e.Time+40 {
		t.Errorf("echo due = %d, want %d", got, e.Time+40)
	}

	// До срока эхо не срабатывает.
	e.processEchoes(c)
	if len(c.PendingEchoes) != 1 || resourceQuantity(c, "wheat") != wheatBefore {
		t.Error("echo must not fire before due day")
	}

	e.Time = c.PendingEchoes[0].Due
	e.processEchoes(c)
	if len(c.PendingEchoes) != 0 {
		t.Error("echo must be consumed after firing")
	}
	if got := resourceQuantity(c, "wheat") - wheatBefore; !almostEqualEps(got, 30, 1e-9) {
		t.Errorf("echo wheat bonus = %v, want 30", got)
	}
	if got := c.LaughPoints - laughBefore; !almostEqualEps(got, 8, 1e-9) {
		t.Errorf("echo laugh bonus = %v, want 8", got)
	}

	if err := e.ResolveDilemma(id, 0); err == nil {
		t.Error("expected error when there is no pending dilemma")
	}
	if err := e.ResolveDilemma("XXX", 0); err == nil {
		t.Error("expected error for unknown country")
	}
}

func TestDilemmaAIResolvesAutomatically(t *testing.T) {
	e, _, aiID := isolateAI(t)
	ai := e.Countries[aiID]
	ai.Government = "monarchy"
	ai.Treasury = 1000
	if len(ai.Estates) == 0 {
		ai.Estates = initialEstateStates()
	}
	for _, st := range ai.Estates {
		if st.ID == "peasants" {
			st.Loyalty = 10
		}
	}

	resolved := false
	for i := 0; i < 3000; i++ {
		e.processDilemmas(ai)
		// Решённая ИИ дилемма уходит на кулдаун (в летопись игрока чужие
		// решения не пишутся, поэтому проверяем состояние страны).
		if ai.DilemmaCooldown > 0 && ai.PendingDilemma == "" {
			resolved = true
			break
		}
	}
	if !resolved {
		t.Fatal("AI never resolved a dilemma")
	}
	if ai.PendingDilemma != "" {
		t.Error("AI must resolve dilemmas immediately")
	}
}

func TestMemeModifiersAndExpiry(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)

	if !e.StartMeme(id, "beer_fashion") {
		t.Fatal("StartMeme failed")
	}
	if e.StartMeme(id, "beer_fashion") {
		t.Error("duplicate meme must be rejected")
	}
	if e.StartMeme(id, "nope") {
		t.Error("unknown meme must be rejected")
	}
	mods := e.CountryModifiers(c)
	if !almostEqualEps(mods.Production["beer"], 0.15, 1e-9) || !almostEqualEps(mods.ResearchMult, -0.05, 1e-9) {
		t.Errorf("meme modifiers not applied: %+v", mods)
	}

	c.LaughPoints = 0
	e.Memes[0].Remaining = 1
	e.processMemes()
	if len(e.ActiveMemes(id)) != 0 {
		t.Error("meme must expire")
	}
	if c.LaughPoints <= 0 {
		t.Error("meme must give laugh points while active")
	}
}

func TestMemeSpreadsToNeighbour(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	if len(e.neighboursOf(id)) == 0 {
		t.Skip("country has no neighbours")
	}
	e.StartMeme(id, "republic_fever")

	spread := false
	for i := 0; i < 150; i++ {
		for _, meme := range e.Memes {
			if meme.CountryID == id {
				meme.Remaining = 21 // после тика станет 20 — бросок на распространение
			}
		}
		e.processMemes()
		for _, meme := range e.Memes {
			if meme.CountryID != id && meme.ID == "republic_fever" {
				spread = true
			}
		}
		if spread {
			break
		}
	}
	if !spread {
		t.Fatal("meme never spread to a neighbour")
	}
}

func TestMemeSpreadDoesNotDuplicate(t *testing.T) {
	for attempt := 0; attempt < 40; attempt++ {
		e := NewEngine(int64(1000 + attempt))
		e.EventsByEra = map[Era][]RandomEvent{}
		a, b := adjacentPair(t, e)
		e.Memes = []*MemeState{
			{ID: "beer_fashion", CountryID: a, Remaining: 21},
			{ID: "beer_fashion", CountryID: b, Remaining: 100},
		}
		for i := 0; i < 30; i++ {
			e.processMemes()
			seen := map[string]bool{}
			for _, m := range e.Memes {
				key := m.CountryID + "|" + m.ID
				if seen[key] {
					t.Fatalf("duplicate active meme %s after %d ticks (attempt %d)", key, i, attempt)
				}
				seen[key] = true
			}
			for _, m := range e.Memes {
				if m.CountryID == a && m.ID == "beer_fashion" {
					m.Remaining = 21 // снова готов к броску на распространение
				}
			}
		}
	}
}

func TestRulerQuirksAndChange(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	if c.Ruler == nil {
		t.Fatal("country must start with a ruler")
	}
	if _, ok := LookupQuirk(c.Ruler.Quirk); !ok || c.Ruler.Quirk == "none" {
		t.Fatalf("random ruler must have a real quirk, got %q", c.Ruler.Quirk)
	}
	if RulerTitle(c.Ruler) == "" {
		t.Error("RulerTitle must not be empty")
	}

	neutralModifiers(c)
	base := e.CountryModifiers(c)
	c.Ruler = &Ruler{Name: "Тест", Quirk: "philosopher", TicksLeft: 2}
	mods := e.CountryModifiers(c)
	if !almostEqualEps(mods.ResearchMult-base.ResearchMult, 0.1, 1e-9) ||
		!almostEqualEps(mods.ArmyMult-base.ArmyMult, -0.05, 1e-9) {
		t.Errorf("philosopher quirk modifiers wrong: base=%+v now=%+v", base, mods)
	}

	before := len(e.Chronicle)
	e.processRulers(c)
	if c.Ruler.Quirk != "philosopher" {
		t.Error("ruler changed too early")
	}
	e.processRulers(c)
	if c.Ruler.TicksLeft <= 0 {
		t.Error("new ruler must get a new term")
	}
	if len(e.Chronicle) <= before {
		t.Error("ruler change must be recorded in the chronicle")
	}
}

func TestHybridMutations(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Techs = nil
	c.LaughPoints = 0
	c.Mutations = []string{"iron_lungs", "dense_bones"}

	e.processMutations(c)
	if !e.HasMutation(id, "hybrid_bone_bellows") {
		t.Fatal("hybrid mutation must be discovered from two parent mutations")
	}
	if c.LaughPoints < 10 {
		t.Errorf("hybrid discovery must give laugh points, got %v", c.LaughPoints)
	}
	e.processMutations(c)
	count := 0
	for _, mut := range c.Mutations {
		if mut == "hybrid_bone_bellows" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("hybrid mutation duplicated: %d", count)
	}
	// Бонусы: железо 0.05+0.05+0.1, уголь 0.15+0.1, войско 0.15+0.05.
	mods := e.CountryModifiers(c)
	if !almostEqualEps(mods.Production["iron"], 0.2, 1e-9) ||
		!almostEqualEps(mods.Production["coal"], 0.25, 1e-9) ||
		!almostEqualEps(mods.ArmyMult, 0.2, 1e-9) {
		t.Errorf("hybrid modifiers = %+v", mods)
	}
}

func TestTribeGiftAcquired(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)

	tile := smallestTribeTile(e)
	tile.Tribe.Gift = "forest_ear"
	tile.Tribe.Attitude[id] = JoinMinAttitude
	if err := e.JoinTribe(id, tile.Q, tile.R); err != nil {
		t.Fatalf("JoinTribe: %v", err)
	}
	if !containsString(c.TribeGifts, "forest_ear") {
		t.Fatal("tribe gift must be acquired on annexation")
	}
	if got := e.CountryModifiers(c).Production["wood"]; !almostEqualEps(got, 0.08, 1e-9) {
		t.Errorf("gift modifier wood = %v, want 0.08", got)
	}

	// Второе племя с тем же даром не дублирует его.
	for _, other := range e.World.Tribes() {
		_ = other
	}
	for _, t2 := range e.World.Tiles {
		if t2.Tribe == nil {
			continue
		}
		t2.Tribe.Gift = "forest_ear"
		t2.Tribe.Attitude[id] = JoinMinAttitude
		if err := e.JoinTribe(id, t2.Q, t2.R); err != nil {
			t.Fatalf("second JoinTribe: %v", err)
		}
		break
	}
	n := 0
	for _, g := range c.TribeGifts {
		if g == "forest_ear" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("tribe gift duplicated: %d", n)
	}
}

func TestWeatherMechanics(t *testing.T) {
	e := newTestEngine(t)
	cells := e.WeatherCells()
	if len(cells) != 2 {
		t.Fatalf("expected 2 weather cells, got %d", len(cells))
	}
	kinds := map[string]bool{}
	for _, cell := range cells {
		kinds[cell.Kind] = true
	}
	if !kinds["rain"] || !kinds["drought"] {
		t.Errorf("expected rain and drought cells, got %v", kinds)
	}

	if got := weatherMultiplier([]WeatherCell{{Q: 0, R: 0, Kind: "rain"}}, 0, 0); !almostEqualEps(got, 1.15, 1e-9) {
		t.Errorf("rain multiplier = %v, want 1.15", got)
	}
	if got := weatherMultiplier([]WeatherCell{{Q: 0, R: 0, Kind: "drought"}}, 0, 0); !almostEqualEps(got, 0.85, 1e-9) {
		t.Errorf("drought multiplier = %v, want 0.85", got)
	}
	if got := weatherMultiplier([]WeatherCell{{Q: 0, R: 0, Kind: "rain"}}, 2, 0); !almostEqualEps(got, 1, 1e-9) {
		t.Errorf("far tile multiplier = %v, want 1", got)
	}
	both := weatherMultiplier([]WeatherCell{{Q: 0, R: 0, Kind: "rain"}, {Q: 0, R: 0, Kind: "drought"}}, 0, 0)
	if !almostEqualEps(both, 1.15*0.85, 1e-9) {
		t.Errorf("overlap multiplier = %v, want %v", both, 1.15*0.85)
	}

	moved := e.WeatherCells()
	e.Time = 30
	movedLater := e.WeatherCells()
	if moved[0] == movedLater[0] && moved[1] == movedLater[1] {
		t.Error("weather cells must move over time")
	}
	e.Time = 0
	text := e.TileWeather(cells[0].Q, cells[0].R)
	if !strings.Contains(text, "дождь") {
		t.Errorf("rain cell weather text = %q", text)
	}
}

func TestLandmarkPlacedAndGivesBonus(t *testing.T) {
	a := NewEngine(42)
	b := NewEngine(42)
	a.EventsByEra = map[Era][]RandomEvent{}
	b.EventsByEra = map[Era][]RandomEvent{}
	id := firstID(a)
	ca, cb := a.Countries[id], b.Countries[id]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ta, tb := ownedTile(a, id), ownedTile(b, id)
	ta.Landmark = "Тестовое место"

	beforeA, beforeB := resourceQuantity(ca, "wheat"), resourceQuantity(cb, "wheat")
	a.applyTileYields(ca)
	b.applyTileYields(cb)
	gotExtra := (resourceQuantity(ca, "wheat") - beforeA) - (resourceQuantity(cb, "wheat") - beforeB)
	wantExtra := ta.Yield["wheat"] * weatherMultiplier(a.WeatherCells(), ta.Q, ta.R) * 0.1
	if !almostEqualEps(gotExtra, wantExtra, 1e-9) {
		t.Errorf("landmark bonus = %v, want %v", gotExtra, wantExtra)
	}
	if tb.Landmark != "" {
		t.Fatal("second world must have no landmark on tile")
	}

	// addLandmark ставит памятник и пишет в летопись.
	before := len(a.Chronicle)
	a.addLandmark(ca, "Место Великой Шаурмы")
	if len(a.Chronicle) != before+1 {
		t.Error("addLandmark must add a chronicle entry")
	}
	found := false
	for _, tile := range a.World.TilesByOwner(id) {
		if tile.Landmark == "Место Великой Шаурмы" {
			found = true
		}
	}
	if !found {
		t.Error("landmark was not placed on an owned tile")
	}
}

func TestNicknameAndNewspaper(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)

	if got := e.Nickname(c); got == "" {
		t.Fatal("nickname must not be empty")
	}
	c.Mutations = []string{"iron_lungs"}
	if got := e.Nickname(c); got != "Народ «Доменные лёгкие»" {
		t.Errorf("nickname = %q", got)
	}
	c.Mutations = nil
	c.LaughPoints = LaughVictoryThreshold
	if got := e.Nickname(c); got != "Цивилизация юмористов" {
		t.Errorf("nickname = %q", got)
	}
	c.LaughPoints = 0

	c.Ruler = &Ruler{Name: "Борис", Quirk: "philosopher", TicksLeft: 100}
	c.Research = "fire"
	c.ResearchPoints = 10
	c.Estates = []*EstateState{{ID: "peasants", Share: 1, Loyalty: 10}}
	c.Treasury = 0
	joined := strings.Join(e.Newspaper(c), " | ")
	for _, want := range []string{"Борис", "Философ", "Крестьянство", "Огонь", "Казна"} {
		if !strings.Contains(joined, want) {
			t.Errorf("newspaper missing %q: %s", want, joined)
		}
	}
	if got := e.Newspaper(nil); got != nil {
		t.Errorf("Newspaper(nil) = %v, want nil", got)
	}
}

func TestLaughVictory(t *testing.T) {
	e := newTestEngine(t)
	ids := e.CountryIDs()
	for _, id := range ids {
		e.Countries[id].GDP = 100000
		e.Countries[id].Techs = nil
		e.Countries[id].LaughPoints = 0
	}
	winner, other := ids[0], ids[1]

	e.Countries[winner].LaughPoints = LaughVictoryThreshold
	if got := e.Winner(); got != winner {
		t.Errorf("Winner() = %q, want %q (laugh victory)", got, winner)
	}

	// Равенство очков смеха — победителя нет.
	e.Countries[other].LaughPoints = LaughVictoryThreshold
	if got := e.Winner(); got != "" {
		t.Errorf("tie in laugh points must not win, got %q", got)
	}

	// Чуть ниже порога — победы нет.
	e.Countries[other].LaughPoints = 0
	e.Countries[winner].LaughPoints = LaughVictoryThreshold - 0.01
	if got := e.Winner(); got != "" {
		t.Errorf("below laugh threshold must not win, got %q", got)
	}
}
