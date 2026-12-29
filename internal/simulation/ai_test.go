package simulation

import (
	"encoding/json"
	"testing"
)

// newAIEngine — мир, где первая страна принадлежит игроку, остальные — ИИ.
func newAIEngine(t *testing.T) *Engine {
	t.Helper()
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	e.PlayerCountry = firstID(e)
	return e
}

// isolateAI оставляет в мире только страну игрока (первую) и одну ИИ-страну
// (вторую), чтобы проверять поведение ИИ без влияния остальных.
func isolateAI(t *testing.T) (e *Engine, playerID, aiID string) {
	t.Helper()
	e = newAIEngine(t)
	ids := e.CountryIDs()
	playerID, aiID = ids[0], ids[1]
	for _, id := range ids {
		if id != playerID && id != aiID {
			delete(e.Countries, id)
		}
	}
	return e, playerID, aiID
}

func TestAIInactiveWithoutPlayer(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	// PlayerCountry пуст → ИИ выключен, никто ничего не исследует и не строит.
	for i := 0; i < 40; i++ {
		e.Tick()
	}
	for id, c := range e.Countries {
		if len(c.Techs) > 0 || len(c.Research) > 0 || len(c.Construction) > 0 || len(c.Mutations) > 0 {
			t.Errorf("%s acted while AI is disabled: techs=%v research=%q construction=%d", id, c.Techs, c.Research, len(c.Construction))
		}
	}
}

func TestAIPlayerNotManaged(t *testing.T) {
	e := newAIEngine(t)
	playerID := e.PlayerCountry
	for i := 0; i < 60; i++ {
		e.Tick()
	}
	player := e.Countries[playerID]
	if player.Research != "" || len(player.Techs) > 0 {
		t.Errorf("player country must not be managed by AI: research=%q techs=%v", player.Research, player.Techs)
	}
	if len(player.Construction) > 0 {
		t.Error("AI queued construction for the player")
	}
	for _, tile := range e.World.TilesByOwner(playerID) {
		if len(tile.Buildings) > 0 {
			t.Error("AI built on the player's tile")
		}
	}
	// При этом ИИ-страны действительно что-то сделали.
	aiWithTech := 0
	for _, id := range e.CountryIDs() {
		if id == playerID {
			continue
		}
		if len(e.Countries[id].Techs) > 0 {
			aiWithTech++
		}
	}
	if aiWithTech == 0 {
		t.Error("AI countries did nothing in 60 ticks")
	}
}

func TestAIResearchesTechs(t *testing.T) {
	e := newAIEngine(t)
	ids := e.CountryIDs()
	for i := 0; i < 30; i++ {
		e.Tick()
	}
	for _, id := range ids[1:3] {
		if len(e.Countries[id].Techs) == 0 {
			t.Errorf("%s has not researched a single technology in 30 ticks (research=%q)", id, e.Countries[id].Research)
		}
	}
}

func TestAIBuildsBuildings(t *testing.T) {
	e := newAIEngine(t)
	for i := 0; i < 120; i++ {
		e.Tick()
	}
	playerID := e.PlayerCountry
	total := 0
	for _, id := range e.CountryIDs() {
		if id == playerID {
			continue
		}
		for _, tile := range e.World.TilesByOwner(id) {
			total += len(tile.Buildings)
		}
	}
	if total == 0 {
		t.Fatal("AI countries built nothing in 120 ticks")
	}
}

func TestAIJoinsReadyTribe(t *testing.T) {
	e, _, aiID := isolateAI(t)
	tiles := e.adjacentTribeTiles(aiID)
	if len(tiles) == 0 {
		t.Skip("AI country has no adjacent tribes")
	}
	target := tiles[0]
	tribe := target.Tribe
	tribe.Attitude[aiID] = JoinMinAttitude

	popBefore := e.Countries[aiID].Population
	e.Time = AIInterval - 1
	e.Tick()

	if target.Owner != aiID || target.Tribe != nil {
		t.Fatalf("AI must join a tribe that is ready: owner=%q tribe=%v", target.Owner, target.Tribe)
	}
	if got, want := e.Countries[aiID].Population, popBefore+tribe.Population; got != want {
		t.Errorf("AI population = %d, want %d", got, want)
	}
}

func TestAIWarsOnWeakTribe(t *testing.T) {
	e, _, aiID := isolateAI(t)
	tiles := e.adjacentTribeTiles(aiID)
	if len(tiles) == 0 {
		t.Skip("AI country has no adjacent tribes")
	}
	// Все соседние племена враждебны, а цель — самая дружелюбная из них
	// и при этом заведомо слабее ополчения ИИ.
	for _, tile := range tiles {
		tile.Tribe.Attitude[aiID] = -50
	}
	target := tiles[0]
	target.Tribe.Attitude[aiID] = 30
	target.Tribe.Population = 200
	target.Tribe.Trait = "peaceful"
	target.Population = 200

	e.Time = AIInterval - 1
	e.Tick()

	if target.Owner != aiID || target.Tribe != nil {
		t.Fatalf("AI should attack and capture a weak tribe: owner=%q", target.Owner)
	}
}

func TestAIRelationsWhenNoWar(t *testing.T) {
	e, _, aiID := isolateAI(t)
	tiles := e.adjacentTribeTiles(aiID)
	if len(tiles) == 0 {
		t.Skip("AI country has no adjacent tribes")
	}
	// Племя сильное и с нейтральным отношением: воевать нельзя,
	// значит ИИ должен заключить торговый договор.
	for _, tile := range tiles {
		tile.Tribe.Attitude[aiID] = -50
	}
	target := tiles[0]
	target.Tribe.Attitude[aiID] = 10
	target.Tribe.Population = 100000
	target.Population = 100000
	target.Tribe.Trade = nil

	e.Time = AIInterval - 1
	e.Tick()

	if target.Owner != "" {
		t.Fatal("AI must not capture an overwhelmingly strong tribe")
	}
	if !target.Tribe.Trade[aiID] {
		t.Errorf("AI should sign a trade agreement with an eligible adjacent tribe (attitude=%d, strength=%v, army=%v)",
			target.Tribe.Attitude[aiID], TribeStrength(target.Tribe, target.Terrain), e.ArmyStrength(aiID))
	}
}

func TestAIDeterministic(t *testing.T) {
	run := func() []byte {
		e := newAIEngine(t)
		for i := 0; i < 60; i++ {
			e.Tick()
		}
		data, err := json.Marshal(struct {
			Time      int
			Prices    map[string]float64
			Countries map[string]*Country
		}{e.Time, e.Prices, e.Countries})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		return data
	}
	if a, b := run(), run(); string(a) != string(b) {
		t.Fatalf("AI simulation must be deterministic:\n%s\n%s", a, b)
	}
}
