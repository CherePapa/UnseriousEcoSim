package simulation

import (
	"fmt"
	"strings"
)

// Era — эпоха. Это упорядоченное целое: сравнения вида e.Era >= EraIndustrial
// работают корректно, в отличие от сравнения строк.
type Era int

const (
	EraStone Era = iota
	EraBronze
	EraAntiquity
	EraMedieval
	EraEarlyModern
	EraIndustrial
)

// AllEras — все эпохи в порядке следования.
var AllEras = []Era{EraStone, EraBronze, EraAntiquity, EraMedieval, EraEarlyModern, EraIndustrial}

var eraInfo = map[Era]struct {
	key   string
	title string
}{
	EraStone:       {key: "stone", title: "Каменный век"},
	EraBronze:      {key: "bronze", title: "Бронзовый век"},
	EraAntiquity:   {key: "antiquity", title: "Античность"},
	EraMedieval:    {key: "medieval", title: "Средневековье"},
	EraEarlyModern: {key: "early_modern", title: "Раннее Новое время"},
	EraIndustrial:  {key: "industrial", title: "Индустриальная эра"},
}

// Key возвращает машинное имя эпохи (используется в сохранениях).
func (e Era) Key() string {
	if info, ok := eraInfo[e]; ok {
		return info.key
	}
	return fmt.Sprintf("unknown(%d)", int(e))
}

// Rank — порядковый номер эпохи (0 — каменный век).
func (e Era) Rank() int {
	return int(e)
}

// String возвращает человекочитаемое название эпохи для интерфейса.
func (e Era) String() string {
	if info, ok := eraInfo[e]; ok {
		return info.title
	}
	return "Неизвестная эра"
}

// ParseEra восстанавливает эпоху по её машинному имени.
func ParseEra(key string) (Era, bool) {
	for era, info := range eraInfo {
		if info.key == key {
			return era, true
		}
	}
	return EraStone, false
}

// MarshalText кодирует эпоху строкой в JSON (вместо числа).
func (e Era) MarshalText() ([]byte, error) {
	if _, ok := eraInfo[e]; !ok {
		return nil, fmt.Errorf("unknown era: %d", int(e))
	}
	return []byte(e.Key()), nil
}

// UnmarshalText декодирует эпоху из строки.
func (e *Era) UnmarshalText(text []byte) error {
	era, ok := ParseEra(strings.TrimSpace(string(text)))
	if !ok {
		return fmt.Errorf("unknown era: %q", string(text))
	}
	*e = era
	return nil
}

// 0.35: «эпохи — источник силы». Новая стадия эпохи теперь даёт заметный
// разовый припас смеха и казны (раньше это были крохи +3..9 смеха, из-за
// чего игроки и боты почти не замечали стадий), а все пройденные стадии
// дают стране постоянный бонус к науке, торговле и армии (см. CountryModifiers).
// Награда растёт от эпохи к эпохе: ранние стадии скромные, поздние — щедрые.
func eraStageLaugh(era Era, stage int) float64 {
	return float64(6 + 4*stage + 4*era.Rank())
}

func eraStageTreasury(era Era, stage int) float64 {
	return float64(25 + 10*stage + 15*era.Rank())
}

// scaleEraPoints — 0.35: «эпохи как в Civ V». В живой партии (Soften) очки
// стадий идут на 20% медленнее: эпохи растянуты на всю партию, и в
// Индустриальную эру обычно приходят во второй половине игры (дни 450–550),
// а не в первой. Точные тесты без Soften видят прежние значения.
func (e *Engine) scaleEraPoints(pts int) int {
	if e != nil && e.Soften {
		return pts * 4 / 5
	}
	return pts
}

// eraStagesDone — сколько стадий эпох страна уже прошла (для постоянного
// бонуса). В прошлых эпохах стадии выставляются в 3 при переходе дальше.
func eraStagesDone(c *Country) int {
	if c == nil {
		return 0
	}
	return c.StoneStage + c.BronzeStage + c.AntiquityStage + c.MedievalStage + c.EarlyModernStage + c.IndustrialStage
}
