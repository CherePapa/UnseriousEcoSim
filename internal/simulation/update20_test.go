package simulation

import (
	"math"
	"testing"
)

// TestTribePowerForLiveBuff (0.20): в живой партии племена крепче, а пока
// страна на стадии «Дикое стойбище», у них есть дополнительный отпор.
// Без Soften (старые точные тесты) сила племени прежняя.
func TestTribePowerForLiveBuff(t *testing.T) {
	e := NewEngine(42)
	tile := smallestTribeTile(e)
	if tile == nil {
		t.Fatal("no tribes in world")
	}
	tribe := tile.Tribe
	base := TribeStrength(tribe, tile.Terrain)

	// Без Soften новая функция совпадает со старой формулой.
	if got := e.TribePowerFor(firstID(e), tribe, tile.Terrain); math.Abs(got-base) > 1e-9 {
		t.Fatalf("without Soften TribePowerFor = %v, want legacy %v", got, base)
	}

	e.Soften = true
	e.EnsureStoneAges()
	pid := firstID(e)
	p := e.Countries[pid]
	if p.Era != EraStone || p.StoneStage != 0 {
		t.Fatalf("fresh country must be a stone-age staging ground: era=%v stage=%d", p.Era, p.StoneStage)
	}
	stage0 := e.TribePowerFor(pid, tribe, tile.Terrain)
	want0 := base*TribeLiveSizeMult + TribeHomeGuard + TribeStagingGuard
	if math.Abs(stage0-want0) > 1e-9 {
		t.Errorf("stage 0 tribe power = %v, want %v", stage0, want0)
	}

	p.StoneStage = 1
	stage1 := e.TribePowerFor(pid, tribe, tile.Terrain)
	want1 := base*TribeLiveSizeMult + TribeHomeGuard
	if math.Abs(stage1-want1) > 1e-9 {
		t.Errorf("stage 1 tribe power = %v, want %v", stage1, want1)
	}
	if !(stage1 < stage0) {
		t.Errorf("tribe staging guard must drop after leaving stage 0: %v >= %v", stage1, stage0)
	}
	if !(stage1 > base) {
		t.Errorf("live tribe must be permanently stronger than legacy: %v <= %v", stage1, base)
	}

	p.Era = EraBronze
	if got := e.TribePowerFor(pid, tribe, tile.Terrain); math.Abs(got-want1) > 1e-9 {
		t.Errorf("post-stone era must not get staging guard: %v, want %v", got, want1)
	}
}

// TestTribesNotCapturableOnDayOne: в живой партии ни одна страна не может
// победить самое слабое племя с первого дня — даже при максимальной удаче.
func TestTribesNotCapturableOnDayOne(t *testing.T) {
	for seed := int64(1); seed <= 12; seed++ {
		e := NewEngine(seed)
		e.EventsByEra = map[Era][]RandomEvent{}
		e.Soften = true
		e.EnsureStoneAges()
		for _, cid := range e.CountryIDs() {
			c := e.Countries[cid]
			army := e.ArmyStrength(cid)
			minPower := math.Inf(1)
			var weakest *Tile
			for _, tile := range e.World.Tiles {
				if tile.Tribe == nil {
					continue
				}
				power := e.TribePowerFor(cid, tile.Tribe, tile.Terrain)
				if power < minPower {
					minPower = power
					weakest = tile
				}
			}
			if weakest == nil {
				continue
			}
			if army*1.25 >= minPower*0.75 {
				t.Errorf("seed %d: %s (%s) has army %.0f and could beat weakest tribe %.1f on day one (pop %d, trait %s, terrain %v)",
					seed, c.Name, c.Archetype, army, minPower, weakest.Tribe.Population, weakest.Tribe.Trait, weakest.Terrain)
			}
		}
	}

	// Практическая проверка: сильнейшая страна пробует взять самое слабое
	// соседнее племя в первый же день и проигрывает.
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	e.Soften = true
	e.EnsureStoneAges()
	var bestCountry string
	bestArmy := 0.0
	for _, cid := range e.CountryIDs() {
		if a := e.ArmyStrength(cid); a > bestArmy {
			bestArmy, bestCountry = a, cid
		}
	}
	var target *Tile
	targetPower := math.Inf(1)
	for _, tile := range e.adjacentTribeTiles(bestCountry) {
		if power := e.TribePowerFor(bestCountry, tile.Tribe, tile.Terrain); power < targetPower {
			target, targetPower = tile, power
		}
	}
	if target == nil {
		t.Skip("strongest country has no adjacent tribes")
	}
	res, err := e.AttackTribe(bestCountry, target.Q, target.R)
	if err != nil {
		t.Fatalf("AttackTribe: %v", err)
	}
	if res.Victory {
		t.Errorf("strongest country (%s, army %.0f) beat a day-one tribe (power %.0f): %+v", bestCountry, bestArmy, targetPower, res)
	}
}

// TestTribesBeatableAfterFirstStep: как только страна выходит из «Дикого
// стойбища» и подрастает, слабые племена снова можно брать силой — усиление
// не превращает их в неприступные стены на всю игру.
func TestTribesBeatableAfterFirstStep(t *testing.T) {
	for seed := int64(1); seed <= 20; seed++ {
		e := NewEngine(seed)
		e.EventsByEra = map[Era][]RandomEvent{}
		e.Soften = true
		e.EnsureStoneAges()
		cid := e.CountryIDs()[0]
		c := e.Countries[cid]
		c.StoneStage = 1 // «Родовая община»
		c.Population = 30000
		c.Resources["tools"] = &Resource{Name: "Инструменты", Price: 90, Quantity: 200}
		army := e.ArmyStrength(cid)
		var target *Tile
		for _, tile := range e.adjacentTribeTiles(cid) {
			power := e.TribePowerFor(cid, tile.Tribe, tile.Terrain)
			// Перевес при любом раскладе удачи.
			if power*1.25 < army*0.75 {
				target = tile
				break
			}
		}
		if target == nil {
			continue
		}
		target.Tribe.Gift = ""
		res, err := e.AttackTribe(cid, target.Q, target.R)
		if err != nil {
			t.Fatalf("seed %d: AttackTribe: %v", seed, err)
		}
		if !res.Victory {
			t.Errorf("seed %d: grown country (army %.0f) lost to a weak tribe (power %.0f)", seed, army, e.TribePowerFor(cid, target.Tribe, target.Terrain))
		}
		return
	}
	t.Skip("no seed had an adjacent tribe weak enough for the grown country")
}
