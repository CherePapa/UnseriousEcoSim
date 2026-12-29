package simulation

import (
	"errors"
	"fmt"
	"math"
)

// MilitiaShare — доля населения, которую сторона может поднять в ополчение.
const MilitiaShare = 0.06

// Параметры абстрактной войны.
const (
	ToolsStrengthBonus       = 2.0  // силы за каждую единицу инструментов на складе
	ToolsmithStrengthBonus   = 0.05 // +5% к силе за каждую мастерскую инструментов
	warLuckSpread            = 0.5  // разброс удачи: множитель 0.75..1.25
	warAttackLossBase        = 0.05 // доля ополчения, гибнущая при победе (базовая)
	warAttackLossByPower     = 0.15 // добавка к потерям, если племя было почти равно по силе
	warDefeatLossFraction    = 0.25 // доля ополчения, гибнущая при поражении
	warDefeatTribeLosses     = 0.05 // доля населения племени, гибнущая при его победе
	warDefeatAttitudePenalty = 50   // насколько падает отношение племени после нападения
)

// DefenseBonus — насколько местность помогает племени обороняться.
func (t Terrain) DefenseBonus() float64 {
	switch t {
	case TerrainForest:
		return 1.1
	case TerrainHills:
		return 1.25
	case TerrainMountains:
		return 1.4
	default:
		return 1.0
	}
}

func eraArmyMultiplier(era Era) float64 {
	switch era {
	case EraBronze:
		return 1.25
	case EraAntiquity:
		return 1.3
	case EraMedieval:
		return 1.4
	case EraEarlyModern:
		return 1.5
	case EraIndustrial:
		return 1.6
	default:
		return 1.0
	}
}

// ArmyStrength — абстрактная сила ополчения страны: население, эпоха,
// инструменты на складе и мастерские инструментов.
func (e *Engine) ArmyStrength(countryID string) float64 {
	country, ok := e.Countries[countryID]
	if !ok {
		return 0
	}
	strength := float64(country.Population) * MilitiaShare * eraArmyMultiplier(country.Era)
	strength += resourceQuantity(country, "tools") * ToolsStrengthBonus

	toolsmiths := e.countBuildings(countryID, "toolsmith")
	strength *= 1 + ToolsmithStrengthBonus*float64(toolsmiths)
	strength *= 1 + e.CountryModifiers(country).ArmyMult
	return strength
}

// TribeStrength — сила ополчения племени: население, характер и местность.
func TribeStrength(tribe *Tribe, terrain Terrain) float64 {
	if tribe == nil {
		return 0
	}
	mult := 1.0
	if trait, ok := LookupTribeTrait(tribe.Trait); ok {
		mult = trait.StrengthMult
	}
	return float64(tribe.Population) * MilitiaShare * mult * terrain.DefenseBonus()
}

// 0.20: «племена посильнее». В живой партии у племён есть постоянный
// гарнизон и +25% к силе, а пока страна сидит на стадии «Дикое стойбище» —
// ещё и сплочённый отпор: с первого дня племя силой не взять, нужно сначала
// подняться до «Родовой общины» (или действовать подарками и выкупом).
const (
	TribeLiveSizeMult = 1.25   // общий множитель силы племён в живой партии
	TribeHomeGuard    = 350.0  // постоянный гарнизон (прибавляется после множителей)
	TribeStagingGuard = 2100.0 // дополнительный отпор на стадии «Дикое стойбище»
)

// TribePowerFor возвращает силу племени против конкретной страны с учётом
// живой партии (0.20). В старых точных тестах движка без Soften совпадает с
// TribeStrength; на спокойных/обычных/сложных нравах работает одинаково —
// племена сильны для всех, включая ИИ.
func (e *Engine) TribePowerFor(countryID string, tribe *Tribe, terrain Terrain) float64 {
	base := TribeStrength(tribe, terrain)
	if e == nil || tribe == nil || !e.Soften {
		return base
	}
	power := base*TribeLiveSizeMult + TribeHomeGuard
	if c := e.Countries[countryID]; c != nil && c.Era == EraStone && c.StoneStage == 0 {
		power += TribeStagingGuard
	}
	// 0.21: Великие племена (от 25 тыс. жителей) ещё на 10% крепче.
	if IsGreatTribe(tribe) {
		power *= 1.10
	}
	return power
}

// WarAssessment - словесная оценка соотношения сил.
func WarAssessment(army, tribe float64) string {
	if tribe <= 0 {
		return "племя не окажет сопротивления"
	}
	ratio := army / tribe
	switch {
	case ratio >= 1.6:
		return "явный перевес на вашей стороне"
	case ratio >= 1.15:
		return "перевес на вашей стороне"
	case ratio >= 0.87:
		return "силы примерно равны"
	case ratio >= 0.6:
		return "перевес у племени"
	default:
		return "племя намного сильнее"
	}
}

// WarResult — итог нападения на племя.
type WarResult struct {
	Victory       bool
	Annexed       bool
	CountryLosses int                // погибшие жители страны
	TribeLosses   int                // погибшие в племени
	Joined        int                // жители племени, вошедшие в страну (при победе)
	Loot          map[string]float64 // трофеи (при победе)
	ArmyStrength  float64            // сила страны до битвы
	TribeStrength float64            // сила племени до битвы
}

// TribeAttackStrength — сила, с которой страна бьёт племя на гексе (q, r):
// ополчение (ArmyStrength) плюс поддержка полков, стоящих на гексе или рядом
// с ним (0.35: полки помогают брать племена; каждый солдат даёт
// TribeArmySupport к силе удара).
func (e *Engine) TribeAttackStrength(countryID string, q, r int) float64 {
	strength := e.ArmyStrength(countryID)
	if e == nil || e.World == nil {
		return strength
	}
	unsupplied := false
	if e.Soften {
		if c := e.Countries[countryID]; c != nil && c.ArmyUnsupplied > 0 {
			unsupplied = true
		}
	}
	if unsupplied {
		// 0.37: без снабжения полки почти не помогают ополчению, а голодное
		// ополчение бьёт по племени слабее.
		strength *= 0.8
	}
	for _, a := range e.Armies {
		if a == nil || a.Owner != countryID || a.Strength <= 0 {
			continue
		}
		if axialDistance(a.Q, a.R, q, r) <= 1 {
			support := TribeArmySupport
			if unsupplied {
				support *= 0.25
			}
			strength += a.Strength * support
		}
	}
	return strength
}

// AttackTribe — напасть на племя на гексе (q, r).
// Исход абстрактный: сравниваются силы ополчений (с поддержкой полков рядом)
// со случайным разбросом ±25%.
func (e *Engine) AttackTribe(countryID string, q, r int) (WarResult, error) {
	country, tile, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return WarResult{}, err
	}
	army := e.TribeAttackStrength(countryID, q, r)
	tribePower := e.TribePowerFor(countryID, tribe, tile.Terrain)
	if army <= 0 {
		return WarResult{}, errors.New("у страны нет ополчения")
	}

	// 0.21: нападение на племя, с которым связан клятвой, разрывает клятву.
	e.breakTribePledge(country, tribe)

	armyScore := army * (1 - warLuckSpread/2 + e.randFloat64()*warLuckSpread)
	tribeScore := tribePower * (1 - warLuckSpread/2 + e.randFloat64()*warLuckSpread)

	result := WarResult{
		Victory:       armyScore > tribeScore,
		ArmyStrength:  army,
		TribeStrength: tribePower,
	}
	originalPop := tribe.Population

	if result.Victory {
		// Чем сильнее было племя, тем больше потери с обеих сторон.
		ratio := tribePower / army
		if ratio > 1 {
			ratio = 1
		}

		tribeLosses := int(float64(originalPop) * (0.15 + 0.25*ratio))
		if tribeLosses < 1 && originalPop > 0 {
			tribeLosses = 1
		}
		if tribeLosses > originalPop {
			tribeLosses = originalPop
		}

		countryLosses := int(float64(country.Population) * MilitiaShare * (warAttackLossBase + warAttackLossByPower*ratio))
		if countryLosses >= country.Population {
			countryLosses = country.Population - 1
		}
		if countryLosses < 0 {
			countryLosses = 0
		}

		remaining := originalPop - tribeLosses
		country.Population = country.Population - countryLosses + remaining

		// Трофеи: часть запасов племени.
		loot := map[string]float64{}
		for key, share := range map[string]float64{"wheat": 0.01, "iron": 0.005} {
			amount := math.Round(float64(originalPop) * share)
			if amount > 0 {
				loot[key] = amount
				addResource(country, key, amount)
			}
		}

		e.releaseTribePledges(tribe)
		tile.Tribe = nil
		tile.Owner = country.ID
		tile.Population = remaining
		e.World.InvalidateIndex()
		e.acquireTribeGift(country, tribe)
		country.TribeWins++
		// 0.35: победа над племенем приносит добычу и славу.
		country.LaughPoints += 4
		country.Treasury += 10
		country.Aggression = clampAggression(country.Aggression + 4)
		e.addChronicle(fmt.Sprintf("Страна %s победила племя «%s» в бою (+%d жителей)", country.Name, tribe.Name, remaining))

		result.Annexed = true
		result.CountryLosses = countryLosses
		result.TribeLosses = tribeLosses
		result.Joined = remaining
		result.Loot = loot
		return result, nil
	}

	// Поражение: страна несёт потери, племя — меньше, отношение резко падает.
	countryLosses := int(float64(country.Population) * MilitiaShare * warDefeatLossFraction)
	if countryLosses < 1 {
		countryLosses = 1
	}
	if countryLosses >= country.Population {
		countryLosses = country.Population - 1
	}
	if countryLosses < 0 {
		countryLosses = 0
	}
	tribeLosses := int(float64(originalPop) * warDefeatTribeLosses)
	if tribeLosses > originalPop {
		tribeLosses = originalPop
	}

	country.Population -= countryLosses
	tribe.Population = originalPop - tribeLosses
	tile.Population = tribe.Population

	if tribe.Attitude == nil {
		tribe.Attitude = make(map[string]int)
	}
	attitude := attitudeTo(tribe, countryID) - warDefeatAttitudePenalty
	if attitude < MinAttitude {
		attitude = MinAttitude
	}
	tribe.Attitude[countryID] = attitude
	if tribe.Trade[countryID] {
		delete(tribe.Trade, countryID)
	}

	e.addChronicle(fmt.Sprintf("Страна %s проиграла битву племени «%s» (−%d жителей)", country.Name, tribe.Name, countryLosses))
	result.CountryLosses = countryLosses
	result.TribeLosses = tribeLosses
	return result, nil
}
