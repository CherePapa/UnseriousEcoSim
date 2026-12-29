package simulation

import (
	"fmt"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// GreatPerson — великий человек, который служит стране (учёный, полководец, писатель).
type GreatPerson struct {
	DefID       string `json:"def_id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Description string `json:"description,omitempty"`
	TicksLeft   int    `json:"ticks_left"`
}

// GreatPersonDef — описание великого человека в каталоге.
type GreatPersonDef struct {
	ID           string
	Name         string
	Role         string
	Description  string
	MinEra       Era
	Duration     int
	Modifiers    gamedata.Modifiers
	LaughPerTick float64
}

var greatPersonDefs = []GreatPersonDef{
	{
		ID: "gp_eureka", Name: "Архимед Изобретательный", Role: "Учёный", MinEra: EraBronze, Duration: 160,
		Description:  "Сидит в ванне и кричит «Эврика!» так громко, что слышит вся страна.",
		Modifiers:    gamedata.Modifiers{ResearchMult: 0.10, Production: map[string]float64{"tools": 0.05}},
		LaughPerTick: 0.05,
	},
	{
		ID: "gp_stargazer", Name: "Галилео Кривошей", Role: "Учёный", MinEra: EraAntiquity, Duration: 160,
		Description:  "Смотрит на звёзды в подзорную трубу и уверяет, что Земля вертится.",
		Modifiers:    gamedata.Modifiers{ResearchMult: 0.12},
		LaughPerTick: 0.03,
	},
	{
		ID: "gp_chemist", Name: "Дмитрий Периодический", Role: "Учёный", MinEra: EraIndustrial, Duration: 170,
		Description: "Разложил всё по клеточкам и обещает, что таблица приснится каждому студенту.",
		Modifiers: gamedata.Modifiers{
			ResearchMult: 0.10,
			Production:   map[string]float64{"steel": 0.08, "medicine": 0.08},
		},
		LaughPerTick: 0.04,
	},
	{
		ID: "gp_drummer", Name: "Фельдмаршал Барабан", Role: "Полководец", MinEra: EraBronze, Duration: 160,
		Description:  "Командует парадом так, что враги сдаются от одного ритма.",
		Modifiers:    gamedata.Modifiers{ArmyMult: 0.15},
		LaughPerTick: 0.03,
	},
	{
		ID: "gp_cavalry", Name: "Генерал Кавалерия", Role: "Полководец", MinEra: EraAntiquity, Duration: 160,
		Description:  "Всегда атакует первым, даже если пришёл на переговоры.",
		Modifiers:    gamedata.Modifiers{ArmyMult: 0.18},
		LaughPerTick: 0.02,
	},
	{
		ID: "gp_engineer", Name: "Генерал-Инженер", Role: "Полководец", MinEra: EraIndustrial, Duration: 170,
		Description: "Строит мосты, форты и паровые катапульты — армия и заводы в восторге.",
		Modifiers: gamedata.Modifiers{
			ArmyMult:   0.12,
			Production: map[string]float64{"iron": 0.05, "machinery": 0.05},
		},
		LaughPerTick: 0.02,
	},
	{
		ID: "gp_poet", Name: "Поэт Балалаечник", Role: "Писатель", MinEra: EraBronze, Duration: 150,
		Description:  "Слагает оды правителю и частушки про соседей — народ хохочет.",
		LaughPerTick: 0.10,
	},
	{
		ID: "gp_satirist", Name: "Сатирик Кузьма", Role: "Писатель", MinEra: EraMedieval, Duration: 150,
		Description:  "Пишет басни о чиновниках: купцы смеются, чиновники обижаются.",
		Modifiers:    gamedata.Modifiers{TradeMult: 0.04, ResearchMult: 0.04},
		LaughPerTick: 0.12,
	},
	{
		ID: "gp_novelist", Name: "Романист Толстяк", Role: "Писатель", MinEra: EraEarlyModern, Duration: 150,
		Description:  "Пишет роман-эпопею в четырёх томах; его цитируют даже в летописи.",
		Modifiers:    gamedata.Modifiers{ResearchMult: 0.06, TradeMult: 0.03},
		LaughPerTick: 0.10,
	},
}

// GreatPeopleCatalog возвращает копию каталога великих людей.
func GreatPeopleCatalog() []GreatPersonDef {
	return append([]GreatPersonDef(nil), greatPersonDefs...)
}

// LookupGreatPersonDef ищет определение великого человека по ID.
func LookupGreatPersonDef(id string) (GreatPersonDef, bool) {
	for _, def := range greatPersonDefs {
		if def.ID == id {
			return def, true
		}
	}
	return GreatPersonDef{}, false
}

// greatPersonModifiers суммирует бонусы активных великих людей страны.
func (e *Engine) greatPersonModifiers(c *Country) []gamedata.Modifiers {
	if c == nil {
		return nil
	}
	var result []gamedata.Modifiers
	for _, person := range c.GreatPeople {
		if person == nil {
			continue
		}
		if def, ok := LookupGreatPersonDef(person.DefID); ok {
			result = append(result, def.Modifiers)
		}
	}
	return result
}

// processGreatPeople: великие люди приходят, служат стране, sometimes уходят.
func (e *Engine) processGreatPeople(c *Country) {
	if c == nil {
		return
	}
	// Уход по сроку и конфликт с правителем-самодуром.
	if len(c.GreatPeople) > 0 {
		kept := c.GreatPeople[:0]
		for i, person := range c.GreatPeople {
			if person == nil {
				continue
			}
			if def, ok := LookupGreatPersonDef(person.DefID); ok {
				c.LaughPoints += def.LaughPerTick
			}
			person.TicksLeft--
			if person.TicksLeft <= 0 {
				e.addCountryChronicle(c, fmt.Sprintf("Великий человек %s покидает страну %s", person.Name, c.Name))
				continue
			}
			// Самодур на троне может выжить гения из страны.
			if i == 0 && c.Ruler != nil && c.Ruler.Quirk == "tyrant" && e.Time%30 == 0 && e.randIntn(100) < 35 {
				e.addCountryChronicle(c, fmt.Sprintf("%s покидает страну %s: не сошёлся характером с правителем-самодуром", person.Name, c.Name))
				continue
			}
			kept = append(kept, person)
		}
		c.GreatPeople = kept
	}

	// Появление нового великого человека.
	if len(c.GreatPeople) >= 3 || e.Time <= 0 || e.Time%20 != 0 || e.randIntn(100) >= 25 {
		return
	}
	var candidates []GreatPersonDef
	for _, def := range greatPersonDefs {
		if def.MinEra > c.Era {
			continue
		}
		active := false
		for _, person := range c.GreatPeople {
			if person != nil && person.DefID == def.ID {
				active = true
				break
			}
		}
		if !active {
			candidates = append(candidates, def)
		}
	}
	if len(candidates) == 0 {
		return
	}
	def := candidates[e.randIntn(len(candidates))]
	c.GreatPeople = append(c.GreatPeople, &GreatPerson{
		DefID:       def.ID,
		Name:        def.Name,
		Role:        def.Role,
		Description: def.Description,
		TicksLeft:   def.Duration,
	})
	c.LaughPoints += 3
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s появляется %s: %s", c.Name, def.Role, def.Name))
	e.addWorldNews(fmt.Sprintf("В стране %s появился %s %s", c.Name, def.Role, def.Name))
}
