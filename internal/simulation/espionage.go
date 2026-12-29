package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Тайная канцелярия (0.7): шпионские операции против других стран.
// Одна операция раз в 20 дней; успех зависит от эпохи, придворных и
// настроения цели, провал бьёт по отношениям и попадает в газеты.
const EspionageCooldownDays = 20

// EspionageDef — описание шпионской операции.
type EspionageDef struct {
	ID             string
	Title          string
	Description    string
	Cost           float64
	BaseChance     float64
	LaughOnSuccess float64
	FailRelation   int
}

// EspionageOutcome — результат проведённой операции.
type EspionageOutcome struct {
	Success bool
	Message string
}

var espionageDefs = []EspionageDef{
	{
		ID: "steal_research", Title: "Стащить чертёж",
		Description: "Агент обещает вынести из чужой лаборатории пару страниц с формулами. Главное — не перепутать их с рецептом пирога.",
		Cost:        70, BaseChance: 0.60, LaughOnSuccess: 2, FailRelation: 12,
	},
	{
		ID: "steal_gold", Title: "Вынести сундук",
		Description: "Ночная операция у чужой казны. Сундук тяжёлый, совесть — ещё тяжелее, зато комиссионные бодрят.",
		Cost:        80, BaseChance: 0.55, LaughOnSuccess: 3, FailRelation: 18,
	},
	{
		ID: "incite_unrest", Title: "Посеять смуту",
		Description: "Агенты шепчут на базаре, что соседний правитель жалуется на погоду слишком громко. Народ прислушивается.",
		Cost:        60, BaseChance: 0.60, LaughOnSuccess: 3, FailRelation: 14,
	},
	{
		ID: "sabotage_wonder", Title: "Сорвать стройку",
		Description: "Подкупленный писарь путает чертежи великого чуда: колонны — вверх ногами, фундамент — в смете на обои.",
		Cost:        90, BaseChance: 0.50, LaughOnSuccess: 4, FailRelation: 16,
	},
	{
		ID: "spread_rumor", Title: "Распустить слух",
		Description: "Все во дворце целителя уверены, что правитель соседней страны тайно коллекционирует носки. Рейтинг одобрения тает.",
		Cost:        70, BaseChance: 0.58, LaughOnSuccess: 3, FailRelation: 10,
	},
	{
		ID: "steal_goose", Title: "Похитить гуся",
		Description: "Трофейный гусь — дело государственной важности. Агент обещает вернуть его целым, но с другой пропиской.",
		Cost:        100, BaseChance: 0.50, LaughOnSuccess: 8, FailRelation: 20,
	},
}

// EspionageCatalog возвращает копию каталога операций.
func EspionageCatalog() []EspionageDef {
	return append([]EspionageDef(nil), espionageDefs...)
}

// LookupEspionage ищет операцию по ID.
func LookupEspionage(id string) (EspionageDef, bool) {
	for _, def := range espionageDefs {
		if def.ID == id {
			return def, true
		}
	}
	return EspionageDef{}, false
}

func espionageTargetTile(e *Engine, target *Country) *Tile {
	tiles := e.ownedLandTiles(target)
	if len(tiles) == 0 {
		return nil
	}
	best := tiles[0]
	for _, t := range tiles[1:] {
		if t.Population > best.Population || (t.Population == best.Population && (t.Q < best.Q || (t.Q == best.Q && t.R < best.R))) {
			best = t
		}
	}
	return best
}

// CanRunEspionage проверяет, можно ли провести операцию против цели.
func (e *Engine) CanRunEspionage(actorID, targetID, missionID string) error {
	actor := e.Countries[actorID]
	if actor == nil {
		return fmt.Errorf("unknown country %q", actorID)
	}
	target := e.Countries[targetID]
	if target == nil {
		return fmt.Errorf("unknown country %q", targetID)
	}
	if actorID == targetID {
		return errors.New("тайная канцелярия не работает против собственной страны")
	}
	if _, ok := LookupEspionage(missionID); !ok {
		return fmt.Errorf("unknown espionage mission %q", missionID)
	}
	if e.CongressResolutions["anti_spy_pact"] > 0 {
		return errors.New("действует конвенция о честных шпионах: шпионы официально в отпуске")
	}
	if actor.SpyCooldown > 0 {
		return fmt.Errorf("тайная канцелярия перегруппировывается: осталось %d дн.", actor.SpyCooldown)
	}
	def, _ := LookupEspionage(missionID)
	if actor.Treasury+1e-9 < def.Cost {
		return fmt.Errorf("не хватает казны на операцию: нужно %.0f", def.Cost)
	}
	switch missionID {
	case "steal_gold":
		if target.Treasury < 40 {
			return errors.New("у цели слишком пустая казна — красть нечего")
		}
	case "sabotage_wonder":
		if target.WonderOrder == nil {
			return errors.New("у цели сейчас нет великой стройки")
		}
	case "spread_rumor":
		if len(target.Estates) == 0 {
			return errors.New("у цели нет сословий, которым можно испортить настроение")
		}
	case "steal_goose":
		if target.GooseDays <= 0 {
			return errors.New("у цели нет трофейного гуся")
		}
	}
	return nil
}

// EspionageSuccessChance — шанс успеха операции (0..1).
func (e *Engine) EspionageSuccessChance(actor, target *Country, missionID string) float64 {
	if actor == nil || target == nil {
		return 0
	}
	def, ok := LookupEspionage(missionID)
	if !ok {
		return 0
	}
	chance := def.BaseChance
	eraDiff := float64(actor.Era.Rank() - target.Era.Rank())
	if eraDiff > 3 {
		eraDiff = 3
	}
	if eraDiff < -3 {
		eraDiff = -3
	}
	chance += eraDiff * 0.04
	court := 0
	for _, ct := range actor.Court {
		if ct != nil && ct.Slot != "" {
			court++
		}
	}
	if court > 4 {
		court = 4
	}
	chance += 0.04 * float64(court)
	if len(target.Estates) > 0 && e.PublicMood(target) > 65 {
		chance -= 0.05
	}
	if chance < 0.15 {
		chance = 0.15
	}
	if chance > 0.90 {
		chance = 0.90
	}
	return chance
}

// RunEspionageMission проводит операцию: списывает казну, бросает жребий и
// применяет последствия. Ошибка (err != nil) означает, что операция не
// началась (кулдаун, нет денег, неподходящая цель).
func (e *Engine) RunEspionageMission(actorID, targetID, missionID string) (EspionageOutcome, error) {
	if err := e.CanRunEspionage(actorID, targetID, missionID); err != nil {
		return EspionageOutcome{}, err
	}
	actor := e.Countries[actorID]
	target := e.Countries[targetID]
	def, _ := LookupEspionage(missionID)
	chance := e.EspionageSuccessChance(actor, target, missionID)
	actor.Treasury -= def.Cost
	actor.SpyCooldown = EspionageCooldownDays
	success := e.randIntn(100) < int(chance*100+0.5)
	out := EspionageOutcome{Success: success}
	if success {
		actor.SpySuccesses++
		actor.LaughPoints += def.LaughOnSuccess
		switch missionID {
		case "steal_research":
			stolen := math.Min(target.ResearchPoints, 35)
			if target.ResearchPoints > 0 {
				target.ResearchPoints -= stolen
			}
			if actor.Research != "" {
				gain := stolen + 10
				if gain > 45 {
					gain = 45
				}
				actor.ResearchPoints += gain
				out.Message = fmt.Sprintf("Операция «%s» удалась: агент вынес чертёж (враг потерял %.0f очков, вы получили %.0f)", def.Title, stolen, gain)
			} else {
				actor.LaughPoints += 5
				out.Message = fmt.Sprintf("Операция «%s» удалась: чертёж оказался настолько непонятным, что его сдали в архив курьёзов (+5 смеха)", def.Title)
			}
		case "steal_gold":
			amount := math.Min(math.Max(target.Treasury*0.08, 20), 110)
			if amount > target.Treasury {
				amount = target.Treasury
			}
			target.Treasury -= amount
			actor.Treasury += amount
			out.Message = fmt.Sprintf("Операция «%s» удалась: из казны страны %s вынесено %.0f казны", def.Title, target.Name, amount)
		case "incite_unrest":
			tile := espionageTargetTile(e, target)
			if tile != nil {
				tile.Unrest += 28
				if tile.Unrest > UnrestMax {
					tile.Unrest = UnrestMax
				}
				out.Message = fmt.Sprintf("Операция «%s» удалась: на гексе (%d; %d) страны %s посеяна смута (обида %d/100)", def.Title, tile.Q, tile.R, target.Name, tile.Unrest)
			} else {
				out.Message = fmt.Sprintf("Операция «%s» удалась, но сеять смуту оказалось негде", def.Title)
			}
		case "sabotage_wonder":
			order := target.WonderOrder
			title := order.Wonder
			if wd, ok := LookupWonder(order.Wonder); ok {
				title = wd.Title
			}
			order.DaysLeft += 25
			out.Message = fmt.Sprintf("Операция «%s» удалась: стройка чуда «%s» в стране %s затянется на 25 дн.", def.Title, title, target.Name)
		case "spread_rumor":
			e.applyLoyaltyShift(target, allEstatesShift(-2), 1)
			out.Message = fmt.Sprintf("Операция «%s» удалась: лояльность всех сословий страны %s упала на 2", def.Title, target.Name)
		case "steal_goose":
			stolen := target.GooseDays
			if stolen < 40 {
				stolen = 40
			}
			target.GooseDays = 0
			if actor.GooseDays < stolen {
				actor.GooseDays = stolen
			}
			out.Message = fmt.Sprintf("Операция «%s» удалась: трофейный гусь тайно переехал в страну %s (радовать будет %d дн.)", def.Title, actor.Name, stolen)
		}
		e.addCountryChronicle(actor, out.Message)
		return out, nil
	}

	// Провал: отношения падают, цель узнаёт о шпионе и смеётся.
	actor.SpyFailures++
	e.ChangeRelations(actorID, targetID, -def.FailRelation)
	target.LaughPoints += 3
	out.Message = fmt.Sprintf("Провал операции «%s»: агента поймали на месте с поличным, отношения с %s упали на %d", def.Title, target.Name, def.FailRelation)
	e.addPlayersChronicle(out.Message, actorID, targetID)
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: шпиона страны %s поймали в стране %s с чемоданом отмычек и методичкой «Как не надо шпионить»", actor.Name, target.Name))
	return out, nil
}

// processEspionage тикает перезарядку тайной канцелярии.
func (e *Engine) processEspionage(c *Country) {
	if c != nil && c.SpyCooldown > 0 {
		c.SpyCooldown--
	}
}
