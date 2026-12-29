package simulation

import "fmt"

// aiProfile — «сообразительность» ИИ в живой партии (0.19). В отличие от
// агрессивности (как часто ИИ объявляет войны), этот профиль задаёт, насколько
// ИИ расторопен и безошибочен: как быстро он занимает племена, как хорошо
// исследует технологии и какую армию держит в мире.
//
//	Спокойные нравы  — ИИ медлит, ошибается и поздно выходит к племенам:
//	                   игрок успевает освоиться и занять своё.
//	Обычные нравы    — ИИ середнячок: иногда «задумывается», но играть с ним
//	                   интересно, а ошибки игрока не наказываются мгновенно.
//	Воинственные     — ИИ собран и умён: не пропускает ходы, берёт вехи эпох
//	                   раньше, выбирает слабые племена и держит большую армию.
//	Бешеные гуси     — то же, но ещё быстрее и злее.
//
// В старых точных тестах движка без Soften профиль нейтральный и совпадает
// с прежним поведением ИИ.
type aiProfile struct {
	ActChance         int     // % ходов, когда ИИ вообще действует (иначе «задумался»)
	FirstExpandDay    int     // раньше этого дня ИИ не трогает племена
	ExpandEveryDays   int     // период ходов по племенам (должен быть кратен AIInterval)
	TribeWarRatio     float64 // во сколько раз армия должна быть сильнее племени для нападения
	TribeActionChance int     // % результативных ходов по племенам (иначе ИИ упустил шанс)
	ResearchFactor    float64 // множитель очков науки ИИ
	TechMistakeChance int     // % шанс выбрать случайную доступную технологию вместо умной
	EraGateDiscount   int     // на сколько технологий раньше ИИ берёт веху смены эпохи
	MilitaryTarget    float64 // доля лимита армии, которую ИИ держит в мирное время
	ExpandSmart       bool    // выбирать для нападения самое слабое племя, а не первое по отношению
}

func defaultAIProfile() aiProfile {
	return aiProfile{
		ActChance:         100,
		FirstExpandDay:    0,
		ExpandEveryDays:   30,
		TribeWarRatio:     aiWarAdvantage,
		TribeActionChance: 100,
		ResearchFactor:    1,
		TechMistakeChance: 0,
		EraGateDiscount:   0,
		MilitaryTarget:    0.55,
		ExpandSmart:       false,
	}
}

// aiProfile возвращает профиль ИИ для текущих нравов мира. Пока Soften
// выключен (прямые вызовы движка в старых тестах), профиль нейтральный.
func (e *Engine) aiProfile() aiProfile {
	if e == nil || !e.Soften {
		return defaultAIProfile()
	}
	switch e.Rules.Normalized().Aggression {
	case AggressionPeaceful:
		return aiProfile{
			ActChance:         80,
			FirstExpandDay:    30,
			ExpandEveryDays:   60,
			TribeWarRatio:     3.0,
			TribeActionChance: 70,
			ResearchFactor:    0.55,
			TechMistakeChance: 35,
			EraGateDiscount:   0,
			MilitaryTarget:    0.42,
			ExpandSmart:       false,
		}
	case AggressionAggressive:
		return aiProfile{
			ActChance:         100,
			FirstExpandDay:    0,
			ExpandEveryDays:   20,
			TribeWarRatio:     1.65,
			TribeActionChance: 100,
			ResearchFactor:    1.35,
			TechMistakeChance: 0,
			EraGateDiscount:   3,
			MilitaryTarget:    0.8,
			ExpandSmart:       true,
		}
	case AggressionRuthless:
		return aiProfile{
			ActChance:         100,
			FirstExpandDay:    0,
			ExpandEveryDays:   10,
			TribeWarRatio:     1.5,
			TribeActionChance: 100,
			ResearchFactor:    1.5,
			TechMistakeChance: 0,
			EraGateDiscount:   5,
			MilitaryTarget:    0.9,
			ExpandSmart:       true,
		}
	default: // обычные нравы
		return aiProfile{
			ActChance:         92,
			FirstExpandDay:    10,
			ExpandEveryDays:   40,
			TribeWarRatio:     2.4,
			TribeActionChance: 88,
			ResearchFactor:    0.9,
			TechMistakeChance: 18,
			EraGateDiscount:   0,
			MilitaryTarget:    0.5,
			ExpandSmart:       false,
		}
	}
}

// aiActsNow — детерминированная проверка «проснулся ли ИИ в этот ход».
// Глупые правители иногда просто пропускают свой ход.
func (e *Engine) aiActsNow(countryID string) bool {
	p := e.aiProfile()
	if p.ActChance >= 100 {
		return true
	}
	h := stableHash(countryID, "ai-lazy", fmt.Sprintf("%d", e.Time))
	return int(h%100) < p.ActChance
}

// aiTribesDue — пора ли ИИ заниматься племенами в этот ход. На спокойных и
// обычных нравах ИИ выходит к племенам позже и реже, на высокой сложности —
// чаще; старые тесты без Soften получают прежний ритм раз в 30 дней.
func (e *Engine) aiTribesDue(c *Country) bool {
	if c == nil {
		return false
	}
	if !e.Soften {
		return (e.Time/AIInterval)%3 == 1
	}
	p := e.aiProfile()
	if e.Time < p.FirstExpandDay {
		return false
	}
	period := p.ExpandEveryDays
	if period < AIInterval {
		period = AIInterval
	}
	slots := uint32(period / AIInterval)
	if slots == 0 {
		slots = 1
	}
	offset := int(stableHash(c.ID, "ai-expand-offset")%slots) * AIInterval
	start := p.FirstExpandDay + offset
	if e.Time < start {
		return false
	}
	return (e.Time-start)%period == 0
}

// aiTribesMistake — шанс, что ИИ в этот раз упустит возможность с племенем.
func (e *Engine) aiTribesMistake(c *Country) bool {
	if c == nil || !e.Soften {
		return false
	}
	p := e.aiProfile()
	if p.TribeActionChance >= 100 {
		return false
	}
	h := stableHash(c.ID, "ai-tribe-mistake", fmt.Sprintf("%d", e.Time))
	return int(h%100) >= p.TribeActionChance
}

// aiPickSmartTech — собранный выбор технологий для высокой сложности: сначала
// доступная веха смены эпох (с учётом порога), иначе самая дешёвая обычная
// технология. Детерминирован и не тратит время на дорогие бесполезные ветки.
func (e *Engine) aiPickSmartTech(c *Country, gate int) bool {
	if c == nil {
		return false
	}
	bestID := ""
	bestCost := 0.0
	for _, tech := range Technologies() {
		if containsString(c.Techs, tech.ID) || !TechRequirementsMet(c, tech) {
			continue
		}
		if len(tech.RequiresMutations) > 0 {
			continue
		}
		if tech.SetsEra != "" {
			if len(c.Techs) < gate {
				continue
			}
			if err := e.SetResearch(c.ID, tech.ID); err == nil {
				return true
			}
			continue
		}
		if bestID == "" || tech.Cost < bestCost {
			bestID, bestCost = tech.ID, tech.Cost
		}
	}
	if bestID != "" {
		return e.SetResearch(c.ID, bestID) == nil
	}
	return false
}

// aiPickRandomTech — «ошибочный» выбор технологии: ИИ берёт первую подходящую
// по детерминированному жребию, а не самую полезную. Используется на спокойных
// и обычных нравах, чтобы ИИ иногда уходил в бесполезные ветки.
func (e *Engine) aiPickRandomTech(c *Country) bool {
	if c == nil {
		return false
	}
	var avail []string
	for _, tech := range Technologies() {
		if containsString(c.Techs, tech.ID) {
			continue
		}
		if !TechRequirementsMet(c, tech) {
			continue
		}
		avail = append(avail, tech.ID)
	}
	if len(avail) == 0 {
		return false
	}
	h := stableHash(c.ID, "ai-tech-mistake-pick", fmt.Sprintf("%d", len(c.Techs)), fmt.Sprintf("%d", e.Time/10))
	idx := int(h % uint32(len(avail)))
	for k := 0; k < len(avail); k++ {
		if err := e.SetResearch(c.ID, avail[(idx+k)%len(avail)]); err == nil {
			return true
		}
	}
	return false
}
