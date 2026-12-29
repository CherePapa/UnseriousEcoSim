package simulation

import (
	"fmt"
	"math/rand"
	"sync"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Tribe — племя, живущее на нейтральном гексе. Его можно присоединить
// дипломатией, экономикой или войной (см. следующие этапы).
type Tribe struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Population int    `json:"population"`
	Trait      string `json:"trait"`
	// Attitude — отношение племени к каждой стране, от -100 до 100.
	Attitude map[string]int `json:"attitude"`
	// Trade — страны, с которыми у племени действует торговый договор.
	Trade map[string]bool `json:"trade,omitempty"`
	// Gift — особенность племени, которую страна перенимает при присоединении
	// (или долгой торговле).
	Gift string `json:"gift,omitempty"`
	// 0.14: «Первый огонь» — страны, породнившиеся с вождём племени.
	KinWith []string `json:"kin_with,omitempty"`
	// 0.21: «Племена и союзы» — сколько ступеней поручений выполнила каждая
	// страна и какие страны связаны с племенем клятвой дружбы.
	QuestDone map[string]int `json:"quest_done,omitempty"`
	Pledged   []string       `json:"pledged,omitempty"`
}

var (
	tribeDataOnce sync.Once
	tribeData     gamedata.TribeData
	tribeDataErr  error
)

func mustTribeData() gamedata.TribeData {
	tribeDataOnce.Do(func() { tribeData, tribeDataErr = gamedata.LoadTribes() })
	if tribeDataErr != nil {
		panic(fmt.Sprintf("simulation: invalid embedded tribe data: %v", tribeDataErr))
	}
	return tribeData
}

// LookupTribeTrait возвращает описание характера племени по его ID.
func LookupTribeTrait(id string) (gamedata.TribeTrait, bool) {
	for _, trait := range mustTribeData().Traits {
		if trait.ID == id {
			return trait, true
		}
	}
	return gamedata.TribeTrait{}, false
}

// TribeTraitTitle возвращает название характера племени для интерфейса.
func TribeTraitTitle(id string) string {
	if trait, ok := LookupTribeTrait(id); ok {
		return trait.Title
	}
	return id
}

// TribeTraitDescription возвращает описание характера племени.
func TribeTraitDescription(id string) string {
	if trait, ok := LookupTribeTrait(id); ok {
		return trait.Description
	}
	return ""
}

// rollTribePopulation бросает население племени: большинство племён малы,
// но иногда встречаются крупные и огромные.
func rollTribePopulation(rng *rand.Rand, mult float64) int {
	base := float64(500 + rng.Intn(2500))
	switch p := rng.Intn(100); {
	case p < 72: // малые: 0.5–3 тыс.
	case p < 94: // средние: ×2..6
		base *= 2 + float64(rng.Intn(5))
	case p < 99: // большие: ×8..24
		base *= 8 + float64(rng.Intn(17))
	default: // огромные: ×25..69 (до ~200 тыс.)
		base *= 25 + float64(rng.Intn(45))
	}
	pop := int(base * mult)
	if pop < 200 {
		pop = 200
	}
	return pop
}

func pickTrait(rng *rand.Rand, traits []gamedata.TribeTrait) gamedata.TribeTrait {
	total := 0
	for _, trait := range traits {
		total += trait.Weight
	}
	n := rng.Intn(total)
	for _, trait := range traits {
		if n < trait.Weight {
			return trait
		}
		n -= trait.Weight
	}
	return traits[len(traits)-1]
}

func pickTribeName(rng *rand.Rand, data gamedata.TribeData, used map[string]bool) string {
	for attempt := 0; attempt < 30; attempt++ {
		name := data.Prefixes[rng.Intn(len(data.Prefixes))] + " " + data.Nouns[rng.Intn(len(data.Nouns))]
		if !used[name] {
			used[name] = true
			return name
		}
	}
	// Все варианты заняты — добавляем римскую цифру.
	base := data.Prefixes[rng.Intn(len(data.Prefixes))] + " " + data.Nouns[rng.Intn(len(data.Nouns))]
	name := base
	for n := 2; ; n++ {
		name = fmt.Sprintf("%s %s", base, romanNumeral(n))
		if !used[name] {
			used[name] = true
			return name
		}
	}
}

func romanNumeral(n int) string {
	values := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	symbols := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var out string
	for i, v := range values {
		for n >= v {
			out += symbols[i]
			n -= v
		}
	}
	return out
}

// generateTribe создаёт племя с детерминированным набором свойств.
func generateTribe(rng *rand.Rand, data gamedata.TribeData, countryIDs []string, usedNames map[string]bool, index int) *Tribe {
	trait := pickTrait(rng, data.Traits)
	name := pickTribeName(rng, data, usedNames)
	pop := rollTribePopulation(rng, trait.PopulationMult)

	attitude := make(map[string]int, len(countryIDs))
	for _, id := range countryIDs {
		attitude[id] = rng.Intn(21) - 10 // от -10 до +10
	}

	gift := tribeGiftDefs[rng.Intn(len(tribeGiftDefs))].ID

	return &Tribe{
		ID:         fmt.Sprintf("tribe_%03d", index),
		Name:       name,
		Population: pop,
		Trait:      trait.ID,
		Attitude:   attitude,
		Gift:       gift,
	}
}
