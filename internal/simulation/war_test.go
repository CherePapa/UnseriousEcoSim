package simulation

import (
	"math"
	"reflect"
	"testing"
)

func largestTribeTile(e *Engine) *Tile {
	var best *Tile
	for _, tile := range e.World.Tiles {
		if tile.Tribe == nil {
			continue
		}
		if best == nil || tile.Tribe.Population > best.Tribe.Population {
			best = tile
		}
	}
	return best
}

func TestTerrainDefenseBonus(t *testing.T) {
	plains := TerrainPlains.DefenseBonus()
	if math.Abs(plains-1.0) > 1e-9 {
		t.Errorf("plains defense = %v, want 1.0", plains)
	}
	if TerrainForest.DefenseBonus() <= plains {
		t.Error("forest must defend better than plains")
	}
	if TerrainHills.DefenseBonus() <= TerrainForest.DefenseBonus() {
		t.Error("hills must defend better than forest")
	}
	if TerrainMountains.DefenseBonus() <= TerrainHills.DefenseBonus() {
		t.Error("mountains must defend better than hills")
	}
	if TerrainPasture.DefenseBonus() != plains {
		t.Error("pasture defense must equal plains")
	}
}

func TestArmyStrengthComponents(t *testing.T) {
	e := NewEngine(42)
	if got := e.ArmyStrength("XXX"); got != 0 {
		t.Errorf("unknown country strength = %v, want 0", got)
	}

	country := e.Countries[firstID(e)]
	pop := float64(country.Population)
	base := pop * MilitiaShare
	if got := e.ArmyStrength(firstID(e)); math.Abs(got-base) > 1e-9 {
		t.Fatalf("base army = %v, want %v", got, base)
	}

	// Инструменты на складе усиливают ополчение.
	country.Resources["tools"] = &Resource{Name: "Инструменты", Price: 90, Quantity: 10}
	if got, want := e.ArmyStrength(firstID(e)), base+10*ToolsStrengthBonus; math.Abs(got-want) > 1e-9 {
		t.Errorf("army with tools = %v, want %v", got, want)
	}

	// Эпоха усиливает ополчение (инструменты дают фиксированную прибавку).
	country.Era = EraBronze
	if got, want := e.ArmyStrength(firstID(e)), base*1.25+10*ToolsStrengthBonus; math.Abs(got-want) > 1e-9 {
		t.Errorf("bronze army = %v, want %v", got, want)
	}
	country.Era = EraIndustrial
	if got, want := e.ArmyStrength(firstID(e)), base*1.6+10*ToolsStrengthBonus; math.Abs(got-want) > 1e-9 {
		t.Errorf("industrial army = %v, want %v", got, want)
	}
	country.Era = EraStone

	// Мастерская инструментов даёт +5% за каждую.
	tile := ownedTile(e, firstID(e))
	tile.Buildings = append(tile.Buildings, "toolsmith")
	if got, want := e.ArmyStrength(firstID(e)), (base+10*ToolsStrengthBonus)*(1+ToolsmithStrengthBonus); math.Abs(got-want) > 1e-9 {
		t.Errorf("army with toolsmith = %v, want %v", got, want)
	}
	tile.Buildings = append(tile.Buildings, "toolsmith")
	if got, want := e.ArmyStrength(firstID(e)), (base+10*ToolsStrengthBonus)*(1+2*ToolsmithStrengthBonus); math.Abs(got-want) > 1e-9 {
		t.Errorf("army with two toolsmiths = %v, want %v", got, want)
	}
}

func TestTribeStrengthDependsOnTraitAndTerrain(t *testing.T) {
	if got := TribeStrength(nil, TerrainPlains); got != 0 {
		t.Errorf("nil tribe strength = %v, want 0", got)
	}
	peaceful := &Tribe{Population: 1000, Trait: "peaceful"}
	warlike := &Tribe{Population: 1000, Trait: "warlike"}

	p := TribeStrength(peaceful, TerrainPlains)
	w := TribeStrength(warlike, TerrainPlains)
	if w <= p {
		t.Errorf("warlike strength %v must exceed peaceful %v", w, p)
	}
	if m := TribeStrength(peaceful, TerrainMountains); m <= p {
		t.Errorf("mountains must boost tribe strength: %v <= %v", m, p)
	}
	if got, want := w, 1000*MilitiaShare*1.6; math.Abs(got-want) > 1e-9 {
		t.Errorf("warlike plains strength = %v, want %v", got, want)
	}
}

func TestWarAssessment(t *testing.T) {
	if got := WarAssessment(720, 0); got != "племя не окажет сопротивления" {
		t.Errorf("zero tribe assessment = %q", got)
	}
	if WarAssessment(1000, 100) != "явный перевес на вашей стороне" {
		t.Errorf("dominant army assessment = %q", WarAssessment(1000, 100))
	}
	if WarAssessment(100, 100) != "силы примерно равны" {
		t.Errorf("equal assessment = %q", WarAssessment(100, 100))
	}
	if WarAssessment(100, 1000) != "племя намного сильнее" {
		t.Errorf("hopeless assessment = %q", WarAssessment(100, 1000))
	}
}

func TestAttackVictoryAnnexesTribe(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	tile := smallestTribeTile(e)
	tribe := tile.Tribe
	origPop := tribe.Population
	tribe.Gift = "" // без дара племени, чтобы не менять бонусы страны

	// Убеждаемся, что у страны подавляющий перевес при любом раскладе удачи.
	if TribeStrength(tribe, tile.Terrain)*1.25 >= e.ArmyStrength(firstID(e))*0.75 {
		t.Fatalf("test expects an easy victory: army=%v tribe=%v", e.ArmyStrength(firstID(e)), TribeStrength(tribe, tile.Terrain))
	}

	country := e.Countries[firstID(e)]
	neutralModifiers(country)
	popBefore := country.Population
	wheatBefore := resourceQuantity(country, "wheat")
	ironBefore := resourceQuantity(country, "iron")
	tribesBefore := countTribes(e)

	res, err := e.AttackTribe(firstID(e), tile.Q, tile.R)
	if err != nil {
		t.Fatalf("AttackTribe: %v", err)
	}
	if !res.Victory || !res.Annexed {
		t.Fatalf("expected victory and annexation, got %+v", res)
	}
	if tile.Owner != firstID(e) || tile.Tribe != nil {
		t.Errorf("tile not annexed: owner=%q tribe=%v", tile.Owner, tile.Tribe)
	}
	if res.TribeLosses <= 0 || res.TribeLosses >= origPop {
		t.Errorf("tribe losses = %d, want between 1 and %d", res.TribeLosses, origPop-1)
	}
	if res.Joined != origPop-res.TribeLosses || tile.Population != res.Joined {
		t.Errorf("joined = %d, tile pop = %d, want %d", res.Joined, tile.Population, origPop-res.TribeLosses)
	}
	if res.CountryLosses <= 0 {
		t.Errorf("victory must cost some lives, got %d losses", res.CountryLosses)
	}
	if want := popBefore - res.CountryLosses + res.Joined; country.Population != want {
		t.Errorf("country population = %d, want %d", country.Population, want)
	}
	if countTribes(e) != tribesBefore-1 {
		t.Errorf("tribes count = %d, want %d", countTribes(e), tribesBefore-1)
	}
	if len(res.Loot) == 0 {
		t.Error("victory must yield loot")
	}
	if got, want := resourceQuantity(country, "wheat")-wheatBefore, res.Loot["wheat"]; math.Abs(got-want) > 1e-9 {
		t.Errorf("wheat loot = %v, want %v", got, want)
	}
	if got, want := resourceQuantity(country, "iron")-ironBefore, res.Loot["iron"]; math.Abs(got-want) > 1e-9 {
		t.Errorf("iron loot = %v, want %v", got, want)
	}
	// Бывший гекс племени теперь приносит стране доход как обычный.
	before := map[string]float64{}
	want := map[string]float64{}
	weather := e.WeatherCells()
	for _, owned := range e.World.TilesByOwner(firstID(e)) {
		factor := weatherMultiplier(weather, owned.Q, owned.R)
		if owned.Landmark != "" {
			factor *= 1.1
		}
		if owned.Terrain == TerrainSea {
			continue
		}
		factor *= e.logisticsMultiplier(country, owned)
		for key, amount := range owned.Yield {
			want[key] += amount * factor
		}
	}
	for key := range want {
		before[key] = resourceQuantity(country, key)
	}
	e.applyTileYields(country)
	for key, amount := range want {
		if got := resourceQuantity(country, key) - before[key]; math.Abs(got-amount) > 1e-9 {
			t.Errorf("%s: conquered tile yield %v, want %v", key, got, amount)
		}
	}

	// Повторная атака уже невозможна.
	if _, err := e.AttackTribe(firstID(e), tile.Q, tile.R); err == nil {
		t.Error("expected error when attacking an already owned tile")
	}
}

// findDefeatSetup ищет движок, в котором самое большое племя гарантированно
// сильнее ополчения России (даже при самой удачной для страны случайности).
func findDefeatSetup(t *testing.T) (*Engine, *Tile) {
	t.Helper()
	for seed := int64(1); seed <= 40; seed++ {
		e := NewEngine(seed)
		e.EventsByEra = map[Era][]RandomEvent{}
		tile := largestTribeTile(e)
		if tile == nil {
			continue
		}
		army := e.ArmyStrength(firstID(e))
		if TribeStrength(tile.Tribe, tile.Terrain)*0.75 > army*1.25 {
			return e, tile
		}
	}
	t.Skip("no seed with an overwhelmingly strong tribe found")
	return nil, nil
}

func TestAttackDefeatHurtsCountryAndAngersTribe(t *testing.T) {
	e, tile := findDefeatSetup(t)
	tribe := tile.Tribe
	origTribePop := tribe.Population
	tribe.Attitude[firstID(e)] = 0
	tribe.Trade = map[string]bool{firstID(e): true}

	country := e.Countries[firstID(e)]
	popBefore := country.Population
	tribesBefore := countTribes(e)

	res, err := e.AttackTribe(firstID(e), tile.Q, tile.R)
	if err != nil {
		t.Fatalf("AttackTribe: %v", err)
	}
	if res.Victory || res.Annexed {
		t.Fatalf("expected defeat, got %+v", res)
	}
	if tile.Owner != "" || tile.Tribe != tribe {
		t.Error("tile must stay with the tribe after a failed attack")
	}
	if res.CountryLosses <= 0 {
		t.Errorf("defeat must cost lives, got %d", res.CountryLosses)
	}
	if country.Population != popBefore-res.CountryLosses {
		t.Errorf("country population = %d, want %d", country.Population, popBefore-res.CountryLosses)
	}
	if res.TribeLosses <= 0 || tribe.Population != origTribePop-res.TribeLosses {
		t.Errorf("tribe losses = %d, tribe population = %d (was %d)", res.TribeLosses, tribe.Population, origTribePop)
	}
	if tile.Population != tribe.Population {
		t.Errorf("tile population = %d, want %d", tile.Population, tribe.Population)
	}
	if got := tribe.Attitude[firstID(e)]; got != -warDefeatAttitudePenalty {
		t.Errorf("attitude after attack = %d, want %d", got, -warDefeatAttitudePenalty)
	}
	if tribe.Trade[firstID(e)] {
		t.Error("trade agreement must be cancelled after a failed attack")
	}
	if countTribes(e) != tribesBefore {
		t.Error("failed attack must not remove the tribe")
	}
	if len(res.Loot) != 0 {
		t.Errorf("defeat must not give loot, got %v", res.Loot)
	}
}

func TestAttackDefeatClampsAttitude(t *testing.T) {
	e, tile := findDefeatSetup(t)
	trile := tile.Tribe
	trineAttitude := MinAttitude + 10 // -90
	trile.Attitude[firstID(e)] = trineAttitude

	res, err := e.AttackTribe(firstID(e), tile.Q, tile.R)
	if err != nil {
		t.Fatalf("AttackTribe: %v", err)
	}
	if res.Victory {
		t.Fatal("expected defeat")
	}
	if got := trile.Attitude[firstID(e)]; got != MinAttitude {
		t.Errorf("attitude = %d, want clamped to %d", got, MinAttitude)
	}
}

func TestAttackRejectsInvalidTargets(t *testing.T) {
	e := NewEngine(42)
	owned := e.World.TilesByOwner(firstID(e))[0]
	if _, err := e.AttackTribe(firstID(e), owned.Q, owned.R); err == nil {
		t.Error("expected error when attacking own tile")
	}
	if _, err := e.AttackTribe(firstID(e), 999, 999); err == nil {
		t.Error("expected error for missing tile")
	}
	if _, err := e.AttackTribe("XXX", owned.Q, owned.R); err == nil {
		t.Error("expected error for unknown country")
	}
}

func TestAttackIsDeterministic(t *testing.T) {
	run := func() (WarResult, int, int) {
		e := NewEngine(42)
		e.EventsByEra = map[Era][]RandomEvent{}
		tile := smallestTribeTile(e)
		res, err := e.AttackTribe(firstID(e), tile.Q, tile.R)
		if err != nil {
			t.Fatalf("AttackTribe: %v", err)
		}
		return res, e.Countries[firstID(e)].Population, tile.Population
	}
	resA, popA, tilePopA := run()
	resB, popB, tilePopB := run()
	if !reflect.DeepEqual(resA, resB) || popA != popB || tilePopA != tilePopB {
		t.Fatalf("same seed produced different war results:\n%+v\n%+v", resA, resB)
	}
}
