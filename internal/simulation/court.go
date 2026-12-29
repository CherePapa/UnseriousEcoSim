package simulation

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Двор и должности (0.7): четыре придворные должности, которые можно занять
// придворными с характерами. Каждый придворный даёт модификаторы своего
// характера плюс базовый бонус должности, а казна платит ему жалованье.
const (
	CourtSlotChancellor = "chancellor"
	CourtSlotTreasurer  = "treasurer"
	CourtSlotMarshal    = "marshal"
	CourtSlotSpiritual  = "spiritual"
	CourtCandidateCount = 6
)

// CourtSlotDef — описание придворной должности.
type CourtSlotDef struct {
	ID                 string
	Title              string
	Description        string
	Modifiers          gamedata.Modifiers
	EstateLoyaltyBonus float64 // + к целевой лояльности всех сословий (духовник)
}

// CourtTraitDef — характер (черта) придворного.
type CourtTraitDef struct {
	ID           string
	Title        string
	Description  string
	Modifiers    gamedata.Modifiers
	LaughPerTick float64
	Salary       float64 // жалованье в казны/день
}

// Courtier — придворный (кандидат или назначенный на должность).
type Courtier struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Trait  string  `json:"trait"`
	Slot   string  `json:"slot,omitempty"` // "" — свободный кандидат
	Salary float64 `json:"salary"`
}

var courtSlotDefs = []CourtSlotDef{
	{
		ID: CourtSlotChancellor, Title: "Канцлер",
		Description: "Ведёт переговоры, переписку и делает вид, что помнит все имена.",
		Modifiers:   gamedata.Modifiers{TradeMult: 0.03, ResearchMult: 0.02},
	},
	{
		ID: CourtSlotTreasurer, Title: "Казначей",
		Description: "Считает каждую монету дважды и один раз — на всякий случай.",
		Modifiers: gamedata.Modifiers{
			TradeMult:  0.02,
			Production: map[string]float64{"wheat": 0.02, "wood": 0.02, "stone": 0.02, "iron": 0.02},
		},
	},
	{
		ID: CourtSlotMarshal, Title: "Воевода",
		Description: "Отвечает за полки, смотры и строевую подготовку гусей.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.06},
	},
	{
		ID: CourtSlotSpiritual, Title: "Духовник",
		Description:        "Печётся о нравах двора и душевном равновесии сословий.",
		Modifiers:          gamedata.Modifiers{ResearchMult: 0.02},
		EstateLoyaltyBonus: 2,
	},
}

var courtTraitDefs = []CourtTraitDef{
	{
		ID: "honest", Title: "Честный до боли",
		Description: "Говорит правду в глаза даже тогда, когда лучше промолчать.",
		Modifiers:   gamedata.Modifiers{TradeMult: 0.04}, Salary: 1.1,
	},
	{
		ID: "greedy", Title: "Берёт на лапу",
		Description: "Умеет находить выгоду там, где другие видят только взятку.",
		Modifiers:   gamedata.Modifiers{TradeMult: 0.06}, Salary: 1.8,
	},
	{
		ID: "learned", Title: "Книжный червь",
		Description: "Прочитал всё, включая счётные книги и чужие письма.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.05, Production: map[string]float64{"paper": 0.04}},
		Salary:      1.2,
	},
	{
		ID: "warhawk", Title: "Ястреб",
		Description: "Считает, что любой спор можно решить строевым шагом.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.08, ResearchMult: -0.02},
		Salary:      1.3,
	},
	{
		ID: "builder", Title: "Мастер на все руки",
		Description: "Чинит всё: от мостов до репутации правителя.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wood": 0.05, "stone": 0.05, "iron": 0.04}},
		Salary:      1.2,
	},
	{
		ID: "joker", Title: "Придворный шут",
		Description:  "Даже когда молчит, кажется, что сейчас что-то сморозит.",
		Modifiers:    gamedata.Modifiers{ResearchMult: 0.01},
		LaughPerTick: 0.05, Salary: 0.9,
	},
	{
		ID: "drunkard", Title: "Любит приложиться",
		Description: "Пивная бочка для него — рабочий инструмент дипломата.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"beer": 0.08}, ResearchMult: -0.03},
		Salary:      0.8,
	},
	{
		ID: "monk", Title: "Смиренный инок",
		Description: "Молится за урожай, за мир и отдельно — за сохранность чертежей.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.04, ArmyMult: -0.03},
		Salary:      0.8,
	},
	{
		ID: "sly", Title: "Интриган",
		Description: "Знает, кто с кем обедал, и умеет этим пользоваться.",
		Modifiers:   gamedata.Modifiers{TradeMult: 0.04, ArmyMult: 0.03},
		Salary:      1.5,
	},
	{
		ID: "glutton", Title: "Обжора",
		Description: "Государственные пиры при нём всегда проходят с размахом.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wheat": 0.07}, ArmyMult: -0.04},
		Salary:      1.0,
	},
	{
		ID: "engineer", Title: "Инженер-самоучка",
		Description: "Собрал из подручных средств машину, которая сама себя чинит.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"tools": 0.06, "machinery": 0.05}},
		Salary:      1.4,
	},
	{
		ID: "orator", Title: "Краснобай",
		Description:  "Может уговорить даже гусей не гоготать.",
		Modifiers:    gamedata.Modifiers{TradeMult: 0.05},
		LaughPerTick: 0.03, Salary: 1.2,
	},
}

var courtSurnames = []string{
	"Пельменев", "Гусарёв", "Калачёв", "Огурцов", "Сушкина", "Баранкин",
	"Тютелькин", "Селёдкин", "Плюшкин", "Ватрушкин", "Сковородкин", "Пуговкин",
	"Тапочкин", "Кренделёв", "Самоваров", "Бубликов", "Шпротов", "Компотов",
}

// CourtSlots возвращает копию каталога должностей.
func CourtSlots() []CourtSlotDef {
	return append([]CourtSlotDef(nil), courtSlotDefs...)
}

// LookupCourtSlot ищет должность по ID.
func LookupCourtSlot(id string) (CourtSlotDef, bool) {
	for _, def := range courtSlotDefs {
		if def.ID == id {
			return def, true
		}
	}
	return CourtSlotDef{}, false
}

// CourtTraits возвращает копию каталога характеров.
func CourtTraits() []CourtTraitDef {
	return append([]CourtTraitDef(nil), courtTraitDefs...)
}

// LookupCourtTrait ищет характер по ID.
func LookupCourtTrait(id string) (CourtTraitDef, bool) {
	for _, def := range courtTraitDefs {
		if def.ID == id {
			return def, true
		}
	}
	return CourtTraitDef{}, false
}

func courtSeed(id string, index int) uint64 {
	h := uint64(1469598103934665603)
	for i := 0; i < len(id); i++ {
		h ^= uint64(id[i])
		h *= 1099511628211
	}
	h ^= uint64(index+1) * 0x9e3779b97f4a7c15
	h *= 1099511628211
	return h
}

func (e *Engine) newCourtier(c *Country, index int) *Courtier {
	rng := rand.New(rand.NewSource(int64(courtSeed(c.ID, index))))
	used := map[string]bool{}
	for _, ct := range c.Court {
		if ct != nil {
			used[ct.Trait] = true
		}
	}
	var trait CourtTraitDef
	order := rng.Perm(len(courtTraitDefs))
	picked := false
	for _, idx := range order {
		if !used[courtTraitDefs[idx].ID] {
			trait = courtTraitDefs[idx]
			picked = true
			break
		}
	}
	if !picked {
		trait = courtTraitDefs[order[0]]
	}
	// Имена в пределах одного двора не повторяются.
	name := ""
	for attempt := 0; attempt < 40; attempt++ {
		cand := rulerFirstNames[rng.Intn(len(rulerFirstNames))] + " " + courtSurnames[rng.Intn(len(courtSurnames))]
		dup := false
		for _, ct := range c.Court {
			if ct != nil && ct.Name == cand {
				dup = true
				break
			}
		}
		if !dup {
			name = cand
			break
		}
	}
	if name == "" {
		name = fmt.Sprintf("%s %s %d", rulerFirstNames[rng.Intn(len(rulerFirstNames))], courtSurnames[rng.Intn(len(courtSurnames))], index+1)
	}
	return &Courtier{
		ID: fmt.Sprintf("court_%s_%d", c.ID, index), Name: name,
		Trait: trait.ID, Salary: trait.Salary,
	}
}

// EnsureCourt гарантирует, что у страны есть пул придворных-кандидатов.
func (e *Engine) EnsureCourt(c *Country) {
	if c == nil {
		return
	}
	if c.Court == nil {
		c.Court = []*Courtier{}
	}
	for len(c.Court) < CourtCandidateCount {
		c.Court = append(c.Court, e.newCourtier(c, len(c.Court)))
	}
}

// CourtierByID ищет придворного по ID.
func (e *Engine) CourtierByID(c *Country, id string) *Courtier {
	if c == nil {
		return nil
	}
	for _, ct := range c.Court {
		if ct != nil && ct.ID == id {
			return ct
		}
	}
	return nil
}

// CourtierInSlot возвращает придворного, занимающего должность.
func (e *Engine) CourtierInSlot(c *Country, slot string) *Courtier {
	if c == nil {
		return nil
	}
	for _, ct := range c.Court {
		if ct != nil && ct.Slot == slot {
			return ct
		}
	}
	return nil
}

// CourtSalary — суммарное жалованье назначенных придворных в день.
func (e *Engine) CourtSalary(c *Country) float64 {
	if c == nil {
		return 0
	}
	total := 0.0
	for _, ct := range c.Court {
		if ct != nil && ct.Slot != "" {
			total += ct.Salary
		}
	}
	return total
}

// AppointCourtier назначает свободного придворного на должность.
func (e *Engine) AppointCourtier(countryID, slot, courtierID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	slotDef, ok := LookupCourtSlot(slot)
	if !ok {
		return fmt.Errorf("unknown court slot %q", slot)
	}
	e.EnsureCourt(c)
	ct := e.CourtierByID(c, courtierID)
	if ct == nil {
		return errors.New("придворный не найден")
	}
	if ct.Slot != "" {
		if current, ok := LookupCourtSlot(ct.Slot); ok {
			return fmt.Errorf("%s уже занимает должность «%s»", ct.Name, current.Title)
		}
		return errors.New("придворный уже занимает должность")
	}
	if occupied := e.CourtierInSlot(c, slot); occupied != nil {
		return fmt.Errorf("должность «%s» уже занята: %s", slotDef.Title, occupied.Name)
	}
	ct.Slot = slot
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s должность «%s» занял(а) %s", c.Name, slotDef.Title, ct.Name))
	return nil
}

// DismissCourtier освобождает должность.
func (e *Engine) DismissCourtier(countryID, slot string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	slotDef, ok := LookupCourtSlot(slot)
	if !ok {
		return fmt.Errorf("unknown court slot %q", slot)
	}
	ct := e.CourtierInSlot(c, slot)
	if ct == nil {
		return fmt.Errorf("должность «%s» и так свободна", slotDef.Title)
	}
	ct.Slot = ""
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s %s покидает должность «%s»", c.Name, ct.Name, slotDef.Title))
	return nil
}

// courtModifiers собирает модификаторы назначенных придворных и их должностей.
func (e *Engine) courtModifiers(c *Country) []gamedata.Modifiers {
	if c == nil || len(c.Court) == 0 {
		return nil
	}
	var result []gamedata.Modifiers
	for _, ct := range c.Court {
		if ct == nil || ct.Slot == "" {
			continue
		}
		if slot, ok := LookupCourtSlot(ct.Slot); ok {
			result = append(result, slot.Modifiers)
		}
		if trait, ok := LookupCourtTrait(ct.Trait); ok {
			result = append(result, trait.Modifiers)
		}
	}
	return result
}

// CourtEstateLoyaltyBonus — бонус к целевой лояльности сословий от должностей
// (духовник даёт +2 всем сословиям).
func (e *Engine) CourtEstateLoyaltyBonus(c *Country) float64 {
	if c == nil {
		return 0
	}
	bonus := 0.0
	for _, ct := range c.Court {
		if ct == nil || ct.Slot == "" {
			continue
		}
		if slot, ok := LookupCourtSlot(ct.Slot); ok {
			bonus += slot.EstateLoyaltyBonus
		}
	}
	return bonus
}

// courtTraitScore — грубая оценка полезности характера для ИИ.
func courtTraitScore(def CourtTraitDef) float64 {
	score := def.Modifiers.ResearchMult + def.Modifiers.TradeMult + def.Modifiers.ArmyMult + def.LaughPerTick*0.5
	for _, v := range def.Modifiers.Production {
		score += v * 0.5
	}
	return score
}

// processCourt платит жалованье придворным и начисляет смех от шутов.
// Работает только в живой партии с игроком.
func (e *Engine) processCourt(c *Country) {
	if c == nil || e.PlayerCountry == "" {
		return
	}
	e.EnsureCourt(c)
	if salary := e.CourtSalary(c); salary > 0 {
		if c.Treasury+1e-9 >= salary {
			c.Treasury -= salary
		} else {
			c.Treasury = 0
		}
	}
	for _, ct := range c.Court {
		if ct == nil || ct.Slot == "" {
			continue
		}
		if trait, ok := LookupCourtTrait(ct.Trait); ok && trait.LaughPerTick > 0 {
			c.LaughPoints += trait.LaughPerTick
		}
	}
}

// aiCourt назначает ИИ лучших свободных придворных на пустые должности.
func (e *Engine) aiCourt(c *Country) {
	if c == nil || c.ID == e.PlayerCountry || e.PlayerCountry == "" {
		return
	}
	e.EnsureCourt(c)
	for _, slot := range courtSlotDefs {
		if e.CourtierInSlot(c, slot.ID) != nil {
			continue
		}
		var best *Courtier
		bestScore := -1e9
		for _, ct := range c.Court {
			if ct == nil || ct.Slot != "" {
				continue
			}
			if c.Treasury < ct.Salary*40+80 {
				continue
			}
			def, ok := LookupCourtTrait(ct.Trait)
			if !ok {
				continue
			}
			if score := courtTraitScore(def); score > bestScore {
				best, bestScore = ct, score
			}
		}
		if best != nil {
			_ = e.AppointCourtier(c.ID, slot.ID, best.ID)
		}
	}
}

// SortedCourtiers возвращает придворных в стабильном порядке (для интерфейса).
func SortedCourtiers(c *Country) []*Courtier {
	if c == nil {
		return nil
	}
	out := append([]*Courtier(nil), c.Court...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i] == nil {
			return false
		}
		if out[j] == nil {
			return true
		}
		return out[i].ID < out[j].ID
	})
	return out
}
