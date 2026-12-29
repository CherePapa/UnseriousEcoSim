package simulation

import (
	"fmt"
	"math"
	"math/rand"
	"sort"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// DefaultCountryCount — сколько случайных стран генерируется в мире.
const DefaultCountryCount = 22

// 0.22: настройка числа государств в новой партии (6–30, шаг 4).
const (
	MinCountryCount = 6
	MaxCountryCount = 30
)

// AllowedCountryCounts — варианты числа государств для настройки и экрана выбора.
func AllowedCountryCounts() []int {
	return []int{6, 10, 14, 18, 22, 26, 30}
}

// NormalizeCountryCount приводит число государств к допустимому значению
// (неизвестное или вышедшее за границы — обычные 22).
func NormalizeCountryCount(count int) int {
	for _, v := range AllowedCountryCounts() {
		if count == v {
			return count
		}
	}
	return DefaultCountryCount
}

// GenerateCountries создаёт случайные страны мира по шаблонам-архетипам.
// Детерминировано от seed: тот же seed — тот же набор стран.
func GenerateCountries(seed int64, count int) (map[string]*Country, []CountrySetup) {
	data, err := gamedata.LoadWorldGen()
	if err != nil {
		panic(fmt.Sprintf("simulation: invalid embedded worldgen data: %v", err))
	}
	if count < 2 {
		count = 2
	}

	// Отдельный поток случайных чисел, чтобы не сбивать rng движка.
	rng := rand.New(rand.NewSource(seed ^ 0x5DEECE66D))
	usedNames := make(map[string]bool, count)
	countries := make(map[string]*Country, count)
	setups := make([]CountrySetup, 0, count)

	for i := 0; i < count; i++ {
		tpl := pickTemplate(rng, data.Templates)
		name := generateCountryName(rng, data, usedNames)
		id := fmt.Sprintf("C%02d", i+1)

		startTiles := randBetweenInt(rng, tpl.StartTilesMin, tpl.StartTilesMax)
		population := randBetweenInt(rng, tpl.PopulationMin, tpl.PopulationMax)
		perCapita := randBetweenFloat(rng, tpl.GDPPerCapitaMin, tpl.GDPPerCapitaMax)
		gdp := math.Round(float64(population) * perCapita)
		treasury := math.Round(randBetweenFloat(rng, tpl.TreasuryMin, tpl.TreasuryMax))

		// Стабильный порядок обхода — чтобы разброс количеств был детерминирован.
		keys := make([]string, 0, len(tpl.Resources))
		for key := range tpl.Resources {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		resources := make(map[string]*Resource, len(keys))
		for _, key := range keys {
			good, _ := lookupGood(key)
			resources[key] = &Resource{
				Name:     good.Name,
				Price:    good.Price,
				Quantity: math.Round(tpl.Resources[key] * (0.85 + rng.Float64()*0.3)),
			}
		}

		govID := randomGovernment(rng)
		country := &Country{
			ID:         id,
			Name:       name,
			Color:      countryColor(i),
			Archetype:  tpl.Title,
			Government: govID,
			Era:        EraStone,
			GDP:        gdp,
			Treasury:   treasury,
			Population: population,
			Resources:  resources,
			Estates:    initialEstateStates(),
			Ruler:      newRuler(rng, govID),
		}
		normalizeShares(country)
		countries[id] = country
		setups = append(setups, CountrySetup{ID: id, StartTiles: startTiles, Population: population})
	}
	return countries, setups
}

func pickTemplate(rng *rand.Rand, templates []gamedata.CountryTemplate) gamedata.CountryTemplate {
	total := 0
	for _, tpl := range templates {
		total += tpl.Weight
	}
	n := rng.Intn(total)
	for _, tpl := range templates {
		if n < tpl.Weight {
			return tpl
		}
		n -= tpl.Weight
	}
	return templates[len(templates)-1]
}

func generateCountryName(rng *rand.Rand, data gamedata.WorldGenData, used map[string]bool) string {
	for attempt := 0; attempt < 200; attempt++ {
		name := data.NameStems[rng.Intn(len(data.NameStems))] + data.NameEndings[rng.Intn(len(data.NameEndings))]
		if !used[name] {
			used[name] = true
			return name
		}
	}
	base := data.NameStems[rng.Intn(len(data.NameStems))] + data.NameEndings[rng.Intn(len(data.NameEndings))]
	name := base
	for n := 2; ; n++ {
		name = fmt.Sprintf("%s %s", base, romanNumeral(n))
		if !used[name] {
			used[name] = true
			return name
		}
	}
}

func randBetweenInt(rng *rand.Rand, lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rng.Intn(hi-lo+1)
}

func randBetweenFloat(rng *rand.Rand, lo, hi float64) float64 {
	if hi <= lo {
		return lo
	}
	return lo + rng.Float64()*(hi-lo)
}

// countryColor подбирает каждой стране свой яркий цвет методом «золотого угла»
// по кругу HSV — соседние страны получаются хорошо различимыми.
func countryColor(index int) string {
	hue := math.Mod(18+float64(index)*137.508, 360)
	s, v := 0.62, 0.86
	c := v * s
	x := c * (1 - math.Abs(math.Mod(hue/60, 2)-1))
	var r, g, b float64
	switch {
	case hue < 60:
		r, g, b = c, x, 0
	case hue < 120:
		r, g, b = x, c, 0
	case hue < 180:
		r, g, b = 0, c, x
	case hue < 240:
		r, g, b = 0, x, c
	case hue < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	m := v - c
	return fmt.Sprintf("#%02x%02x%02x",
		int((r+m)*255+0.5), int((g+m)*255+0.5), int((b+m)*255+0.5))
}
