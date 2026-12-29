package simulation

import (
	"errors"
	"fmt"
)

const (
	RoadWoodCost    = 20.0
	RoadStoneCost   = 10.0
	MoveCapitalCost = 100.0

	logisticsDistancePenalty = 0.08
	logisticsMinMultiplier   = 0.35
	roadYieldBonus           = 0.10
	roadDistanceDiscount     = 2
)

// EnsureCapitals назначает столицы странам, у которых они ещё не заданы
// (после генерации мира и после загрузки сохранения).
func (e *Engine) EnsureCapitals() {
	if e.World == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		if c.HasCapital {
			if tile := e.World.TileAt(c.CapitalQ, c.CapitalR); tile != nil && tile.Owner == id {
				continue
			}
		}
		tiles := e.World.TilesByOwner(id)
		if len(tiles) == 0 {
			c.HasCapital = false
			continue
		}
		c.CapitalQ, c.CapitalR = tiles[0].Q, tiles[0].R
		c.HasCapital = true
	}
}

// CapitalTile возвращает гекс столицы страны или nil.
func (e *Engine) CapitalTile(c *Country) *Tile {
	if e.World == nil || c == nil || !c.HasCapital {
		return nil
	}
	tile := e.World.TileAt(c.CapitalQ, c.CapitalR)
	if tile == nil || tile.Owner != c.ID {
		return nil
	}
	return tile
}

// SetCapital переносит столицу страны на свой гекс за плату.
func (e *Engine) SetCapital(countryID string, q, r int) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if e.World == nil {
		return errors.New("world is not generated")
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return fmt.Errorf("tile (%d,%d) not found", q, r)
	}
	if tile.Owner != countryID {
		return errors.New("столица может быть только на своей земле")
	}
	if tile.Terrain == TerrainSea {
		return errors.New("в море столицу не поставить")
	}
	if country.HasCapital && country.CapitalQ == q && country.CapitalR == r {
		return errors.New("этот гекс уже столица")
	}
	if country.Treasury+1e-9 < MoveCapitalCost {
		return fmt.Errorf("не хватает казны: нужно %d", int(MoveCapitalCost))
	}
	country.Treasury -= MoveCapitalCost
	country.CapitalQ, country.CapitalR = q, r
	country.HasCapital = true
	e.addChronicle(fmt.Sprintf("В стране %s перенесена столица на гекс (%d; %d)", country.Name, q, r))
	return nil
}

// relocationCapital подбирает новую столицу, если старая потеряна (например, на войне).
func (e *Engine) relocateCapital(c *Country) {
	if c == nil || e.World == nil || !c.HasCapital {
		return
	}
	if tile := e.World.TileAt(c.CapitalQ, c.CapitalR); tile != nil && tile.Owner == c.ID {
		return
	}
	tiles := e.World.TilesByOwner(c.ID)
	if len(tiles) == 0 {
		c.HasCapital = false
		return
	}
	c.CapitalQ, c.CapitalR = tiles[0].Q, tiles[0].R
	e.addChronicle(fmt.Sprintf("Страна %s перенесла столицу в (%d; %d)", c.Name, c.CapitalQ, c.CapitalR))
}

// LogisticsReach — радиус снабжения от столицы (растёт с эпохой).
func LogisticsReach(c *Country) int {
	if c == nil {
		return 2
	}
	return 2 + c.Era.Rank()
}

// LogisticsDistance — расстояние гекса до столицы с учётом дороги.
func (e *Engine) LogisticsDistance(c *Country, tile *Tile) int {
	if c == nil || tile == nil {
		return 0
	}
	capital := e.CapitalTile(c)
	if capital == nil {
		return 0
	}
	dist := axialDistance(tile.Q, tile.R, capital.Q, capital.R)
	if tile.Road {
		dist -= roadDistanceDiscount
	}
	if dist < 0 {
		dist = 0
	}
	return dist
}

// LogisticsMultiplier — доля дохода гекса с учётом удалённости от столицы и дороги.
func (e *Engine) LogisticsMultiplier(c *Country, tile *Tile) float64 {
	return e.logisticsMultiplier(c, tile)
}

// logisticsMultiplier — доля дохода гекса с учётом удалённости от столицы и дороги.
func (e *Engine) logisticsMultiplier(c *Country, tile *Tile) float64 {
	if c == nil || tile == nil || e.CapitalTile(c) == nil {
		return 1
	}
	dist := e.LogisticsDistance(c, tile)
	reach := LogisticsReach(c)
	mult := 1.0
	if dist > reach {
		mult -= float64(dist-reach) * logisticsDistancePenalty
		if mult < logisticsMinMultiplier {
			mult = logisticsMinMultiplier
		}
	}
	if tile.Road {
		mult += roadYieldBonus
	}
	return mult
}

// BuildRoad прокладывает дорогу на своём гексе: +10% к доходу и ближе к столице.
func (e *Engine) BuildRoad(countryID string, q, r int) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if e.World == nil {
		return errors.New("world is not generated")
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return fmt.Errorf("tile (%d,%d) not found", q, r)
	}
	if tile.Owner != countryID {
		return errors.New("дорогу можно строить только на своей земле")
	}
	if tile.Terrain == TerrainSea {
		return errors.New("по морю дороги не прокладывают")
	}
	if tile.Road {
		return errors.New("дорога здесь уже проложена")
	}
	if resourceQuantity(country, "wood")+1e-9 < RoadWoodCost {
		return fmt.Errorf("не хватает дерева: нужно %d", int(RoadWoodCost))
	}
	if resourceQuantity(country, "stone")+1e-9 < RoadStoneCost {
		return fmt.Errorf("не хватает камня: нужно %d", int(RoadStoneCost))
	}
	spendResource(country, "wood", RoadWoodCost)
	spendResource(country, "stone", RoadStoneCost)
	tile.Road = true
	e.addChronicle(fmt.Sprintf("В стране %s проложена дорога на гексе (%d; %d)", country.Name, q, r))
	return nil
}
