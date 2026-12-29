package simulation

import (
	"math"
	"strings"
	"testing"
)

func sumLandPopulation(tiles []*Tile) int {
	total := 0
	for _, t := range tiles {
		if t != nil && t.Terrain != TerrainSea {
			total += t.Population
		}
	}
	return total
}

func TestPopulationGrowsNaturally(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	id := firstID(e)
	c := e.Countries[id]
	setRes(c, "wheat", 100000)
	if e.PublicMood(c) < 40 {
		for _, st := range c.Estates {
			st.Loyalty = 60
		}
	}
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		t.Fatal("country has no land tiles")
	}
	popBefore := c.Population
	tileBefore := sumLandPopulation(tiles)
	for i := 0; i < 8; i++ {
		e.Time += PopCensusInterval
		e.processPopulation(c)
	}
	if c.Population <= popBefore {
		t.Fatalf("population must grow: %d -> %d", popBefore, c.Population)
	}
	if c.PopGrowthLast <= 0 {
		t.Errorf("last census growth = %d, want positive", c.PopGrowthLast)
	}
	if got := sumLandPopulation(tiles) - tileBefore; got != c.Population-popBefore {
		t.Errorf("tile growth %d must equal country growth %d", got, c.Population-popBefore)
	}
	if rate := e.PopulationGrowthPerDay(c); rate <= 0 {
		t.Errorf("PopulationGrowthPerDay = %v, want positive", rate)
	}
	// Перепись идёт только раз в неделю: в обычный день население не меняется.
	popNow := c.Population
	e.Time = PopCensusInterval + 1
	e.processPopulation(c)
	if c.Population != popNow {
		t.Errorf("population changed on a non-census day: %d -> %d", popNow, c.Population)
	}
}

func TestPopulationFamineShrinks(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	id := firstID(e)
	c := e.Countries[id]
	setRes(c, "wheat", 0)
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		t.Fatal("country has no land tiles")
	}
	popBefore := c.Population
	for i := 0; i < 4; i++ {
		e.Time += PopCensusInterval
		e.processPopulation(c)
	}
	if c.Population >= popBefore {
		t.Fatalf("famine must shrink population: %d -> %d", popBefore, c.Population)
	}
	if c.PopGrowthLast >= 0 {
		t.Errorf("famine growth = %d, want negative", c.PopGrowthLast)
	}
	for _, tile := range tiles {
		if tile.Population < PopGrowthMinTile {
			t.Errorf("famine dropped tile (%d; %d) to %d, floor is %d", tile.Q, tile.R, tile.Population, PopGrowthMinTile)
		}
	}
	if c.Population < 1 {
		t.Errorf("population must stay positive, got %d", c.Population)
	}
}

func TestTileMigrationMovesToCity(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	var c *Country
	var tiles []*Tile
	for _, id := range e.CountryIDs() {
		cand := e.Countries[id]
		owned := e.World.TilesByOwner(id)
		if len(owned) >= 2 {
			c = cand
			tiles = owned
			break
		}
	}
	if c == nil {
		t.Skip("no country with 2+ tiles in seed 42")
	}
	// Оставляем стране ровно два гекса и чиним индекс.
	for i := 2; i < len(tiles); i++ {
		tiles[i].Owner = ""
	}
	e.World.InvalidateIndex()
	tiles = e.ownedLandTiles(c)
	if len(tiles) != 2 {
		t.Fatalf("expected 2 land tiles, got %d", len(tiles))
	}
	hub, village := tiles[0], tiles[1]
	hub.City = 2
	hub.Buildings = []string{"farm", "farm", "farm", "farm", "farm", "farm"}
	hub.Population = 1000
	hub.Unrest = 0
	village.City = 0
	village.Buildings = nil
	village.Population = 4000
	village.Unrest = 80
	c.Population = 5000
	moved := e.processTileMigration(c, PopCensusInterval)
	if moved <= 0 {
		t.Fatalf("expected internal migration, got %d", moved)
	}
	if hub.Population <= 1000 {
		t.Errorf("city tile must gain people: %d -> %d", 1000, hub.Population)
	}
	if village.Population >= 4000 {
		t.Errorf("unhappy overcrowded village must lose people: %d -> %d", 4000, village.Population)
	}
	if got := hub.Population + village.Population; got != 5000 {
		t.Errorf("internal migration must conserve population: %d != 5000", got)
	}
	if c.Population != 5000 {
		t.Errorf("internal migration must not change country population: %d", c.Population)
	}
	if hub.PopFlow <= 0 || village.PopFlow >= 0 {
		t.Errorf("pop flows wrong: hub=%d village=%d", hub.PopFlow, village.PopFlow)
	}
	if hub.PopFlow+village.PopFlow != 0 {
		t.Errorf("pop flows must sum to zero: %d + %d", hub.PopFlow, village.PopFlow)
	}
}

func TestEstateMigrationDriftsToContent(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	id := firstID(e)
	c := e.Countries[id]
	c.Estates = initialEstateStates()
	c.Privileges = nil
	c.Laws = nil
	c.TradePartners = nil
	e.PlayerCountry = id
	for _, st := range c.Estates {
		switch st.ID {
		case "peasants":
			st.Loyalty = 20
		case "burghers":
			st.Loyalty = 90
		default:
			st.Loyalty = 55
		}
	}
	burghersBefore := e.estateState(c, "burghers").Share
	peasantsBefore := e.estateState(c, "peasants").Share
	for i := 0; i < 300; i++ {
		e.processEstateMigration(c)
	}
	burghersAfter := e.estateState(c, "burghers").Share
	peasantsAfter := e.estateState(c, "peasants").Share
	if burghersAfter <= burghersBefore {
		t.Errorf("burghers share must grow: %.4f -> %.4f", burghersBefore, burghersAfter)
	}
	if peasantsAfter >= peasantsBefore {
		t.Errorf("peasants share must shrink: %.4f -> %.4f", peasantsBefore, peasantsAfter)
	}
	sum := 0.0
	for _, st := range c.Estates {
		if st.Share <= 0 {
			t.Errorf("estate %s share must stay positive: %v", st.ID, st.Share)
		}
		sum += st.Share
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("shares sum = %v, want 1", sum)
	}
	fromID, toID, fromName, toName, gap := e.EstateDrift(c)
	if fromID != "peasants" || toID != "burghers" {
		t.Errorf("estate drift = %s -> %s, want peasants -> burghers", fromID, toID)
	}
	if gap <= 0 || fromName == "" || toName == "" {
		t.Errorf("estate drift names/gap wrong: %q -> %q gap=%v", fromName, toName, gap)
	}
	// Летописная шутка про социальный лифт.
	c.EstateShiftAcc = 0.05
	e.Time = 45
	e.processEstateMigration(c)
	e.estateMigrationChronicle(c)
	found := false
	for _, entry := range e.ChronicleEntries() {
		low := strings.ToLower(entry.Text)
		if strings.Contains(low, "сослов") || strings.Contains(low, "социальный лифт") {
			found = true
			break
		}
	}
	if !found {
		t.Error("estate migration must produce a humorous chronicle entry")
	}
}

func TestRefugeesFleeUnhappyTile(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		t.Fatal("country has no land tiles")
	}
	source := tiles[0]
	source.Population = 2000
	source.Unrest = 80
	c.Population = sumLandPopulation(tiles)
	beforeCountry := c.Population
	fled := e.processRefugees(c)
	if fled <= 0 {
		t.Fatal("expected refugees from an angry tile")
	}
	if source.Population != 2000-fled {
		t.Errorf("source tile pop = %d, want %d", source.Population, 2000-fled)
	}
	if c.Population != beforeCountry-fled {
		t.Errorf("source country pop = %d, want %d", c.Population, beforeCountry-fled)
	}
	// Кто-то из соседей принял беженцев.
	accepted := false
	for _, nid := range e.neighboursOf(id) {
		if n := e.Countries[nid]; n != nil {
			for _, nt := range e.ownedLandTiles(n) {
				if nt.PopFlow > 0 {
					accepted = true
				}
			}
		}
	}
	if !accepted {
		t.Error("a neighbour tile must receive the refugees")
	}
	found := false
	for _, entry := range e.ChronicleEntries() {
		if strings.Contains(entry.Text, "чемоданами") || strings.Contains(entry.Text, "переехали") || strings.Contains(entry.Text, "подались") {
			found = true
			break
		}
	}
	if !found {
		t.Error("refugee flight must be recorded in the chronicle")
	}
}

func TestPopulationAchievements(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	id := firstID(e)
	c := e.Countries[id]
	c.Achievements = nil
	c.Population = 30000
	c.Estates = initialEstateStates()
	for _, st := range c.Estates {
		switch st.ID {
		case "workers":
			st.Share = 0.2
		case "capitalists":
			st.Share = 0.1
		}
	}
	normalizeShares(c)
	e.processAchievements(c)
	if !containsString(c.Achievements, "pop_boom") {
		t.Errorf("pop_boom achievement must unlock, got %v", c.Achievements)
	}
	if !containsString(c.Achievements, "middle_class") {
		t.Errorf("middle_class achievement must unlock, got %v", c.Achievements)
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements catalog = %d, want 143", len(AchievementsCatalog()))
	}
}
