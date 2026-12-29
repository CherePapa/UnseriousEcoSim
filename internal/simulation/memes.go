package simulation

import (
	"fmt"
	"sort"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// MemeDef — «веяние» (мем), которое охватывает страну и перекидывается на соседей.
type MemeDef struct {
	ID           string
	Title        string
	Description  string
	Modifiers    gamedata.Modifiers
	LaughPerTick float64
	Duration     int // сколько дней длится веяние
}

var memeDefs = []MemeDef{
	{
		ID: "beer_fashion", Title: "Пивная мода",
		Description:  "Все варят пиво и спорят о рецептах. Наука буксует, зато весело.",
		Modifiers:    gamedata.Modifiers{Production: map[string]float64{"beer": 0.15}, ResearchMult: -0.05},
		LaughPerTick: 0.2, Duration: 160,
	},
	{
		ID: "club_fashion", Title: "Мода на дубины",
		Description:  "Каждый уважающий себя горожанин обзавёлся дубиной. Железо уходит на них, ополчение бодрится.",
		Modifiers:    gamedata.Modifiers{Production: map[string]float64{"iron": -0.1}, ArmyMult: 0.05, ResearchMult: -0.05},
		LaughPerTick: 0.1, Duration: 140,
	},
	{
		ID: "potato_cult", Title: "Религия картошки",
		Description:  "Картофель объявлен священным. Урожаи растут, учёные вздыхают.",
		Modifiers:    gamedata.Modifiers{Production: map[string]float64{"wheat": 0.1}, ResearchMult: -0.08},
		LaughPerTick: 0.2, Duration: 180,
	},
	{
		ID: "shawarma_migration", Title: "Тяга к шаурме",
		Description:  "Легенда о великой шаурме гонит людей в дорогу и оживляет торговлю.",
		Modifiers:    gamedata.Modifiers{Production: map[string]float64{"wheat": -0.05}, TradeMult: 0.05},
		LaughPerTick: 0.15, Duration: 150,
	},
	{
		ID: "republic_fever", Title: "Республиканская лихорадка",
		Description:  "Разговоры о свободе и выборах занимают умы. Наука идёт вперёд, ополчение думает о другом.",
		Modifiers:    gamedata.Modifiers{ResearchMult: 0.05, ArmyMult: -0.05},
		LaughPerTick: 0.0, Duration: 180,
	},
}

// MemeState — активное веяние в стране.
type MemeState struct {
	ID        string `json:"id"`
	CountryID string `json:"country"`
	Remaining int    `json:"remaining"`
}

// MemeCatalog возвращает копию каталога веяний.
func MemeCatalog() []MemeDef {
	return append([]MemeDef(nil), memeDefs...)
}

// LookupMeme ищет веяние по ID.
func LookupMeme(id string) (MemeDef, bool) {
	for _, m := range memeDefs {
		if m.ID == id {
			return m, true
		}
	}
	return MemeDef{}, false
}

// ActiveMemes возвращает активные веяния страны.
func (e *Engine) ActiveMemes(countryID string) []MemeState {
	var result []MemeState
	for _, meme := range e.Memes {
		if meme.CountryID == countryID {
			result = append(result, *meme)
		}
	}
	return result
}

// StartMeme запускает веяние в стране (если оно уже не активно).
func (e *Engine) StartMeme(countryID, memeID string) bool {
	def, ok := LookupMeme(memeID)
	if !ok {
		return false
	}
	country, ok := e.Countries[countryID]
	if !ok {
		return false
	}
	for _, meme := range e.Memes {
		if meme.CountryID == countryID && meme.ID == memeID {
			return false
		}
	}
	e.Memes = append(e.Memes, &MemeState{ID: memeID, CountryID: countryID, Remaining: def.Duration})
	e.addCountryChronicle(country, fmt.Sprintf("В стране %s началось веяние «%s»", country.Name, def.Title))
	return true
}

// neighboursOf возвращает ID стран, имеющих общую границу с данной.
func (e *Engine) neighboursOf(countryID string) []string {
	if e.World == nil {
		return nil
	}
	seen := map[string]bool{}
	for _, tile := range e.World.TilesByOwner(countryID) {
		for _, d := range axialDirections {
			other := e.World.TileAt(tile.Q+d[0], tile.R+d[1])
			if other != nil && other.Owner != "" && other.Owner != countryID {
				seen[other.Owner] = true
			}
		}
	}
	result := make([]string, 0, len(seen))
	for id := range seen {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}

// processMemes: веяния тлеют, начисляют смех и перекидываются на соседей.
func (e *Engine) processMemes() {
	if len(e.Memes) == 0 {
		return
	}
	// Копируем срез: во время обхода в него добавляются новые веяния.
	current := append([]*MemeState(nil), e.Memes...)
	kept := make([]*MemeState, 0, len(current))
	var spawned []*MemeState
	hasMeme := func(countryID, memeID string) bool {
		// Учитываем и ещё не обработанные веяния этого тика: иначе сосед,
		// у которого веяние уже есть, получил бы дубликат при «перекидывании».
		for _, m := range current {
			if m.CountryID == countryID && m.ID == memeID && m.Remaining > 1 {
				return true
			}
		}
		for _, m := range kept {
			if m.CountryID == countryID && m.ID == memeID {
				return true
			}
		}
		for _, m := range spawned {
			if m.CountryID == countryID && m.ID == memeID {
				return true
			}
		}
		return false
	}
	for _, meme := range current {
		def, ok := LookupMeme(meme.ID)
		country := e.Countries[meme.CountryID]
		if !ok || country == nil {
			continue
		}
		country.LaughPoints += def.LaughPerTick
		meme.Remaining--
		if meme.Remaining <= 0 {
			e.addCountryChronicle(country, fmt.Sprintf("В стране %s сошло на нет веяние «%s»", country.Name, def.Title))
			continue
		}
		// Раз в 20 дней веяние может перекинуться на соседа.
		if meme.Remaining%20 == 0 && e.randIntn(100) < 40 {
			neighbours := e.neighboursOf(meme.CountryID)
			if len(neighbours) > 0 {
				target := neighbours[e.randIntn(len(neighbours))]
				if !hasMeme(target, meme.ID) {
					spawned = append(spawned, &MemeState{ID: meme.ID, CountryID: target, Remaining: def.Duration})
					if tc := e.Countries[target]; tc != nil {
						e.addPlayersChronicle(fmt.Sprintf("Веяние «%s» перекинулось на страну %s", def.Title, tc.Name), meme.CountryID, target)
					}
				}
			}
		}
		kept = append(kept, meme)
	}
	e.Memes = append(kept, spawned...)
}

// activeMemeModifiers суммирует модификаторы активных веяний страны.
func (e *Engine) activeMemeModifiers(countryID string) []gamedata.Modifiers {
	var result []gamedata.Modifiers
	for _, meme := range e.Memes {
		if meme.CountryID != countryID {
			continue
		}
		if def, ok := LookupMeme(meme.ID); ok {
			result = append(result, def.Modifiers)
		}
	}
	return result
}
