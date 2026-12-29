package simulation

import "fmt"

// «Наставник» (0.34) — цепочка первых задач для новичка. Задачи не хранятся
// в сейве как состояния: они выводятся из реального положения страны, а в
// сейве лежит только список уже награждённых задач (MentorClaimed), чтобы
// награда за первые шаги не повторялась.

const (
	MentorTaskReward    = 5.0
	MentorGraduateBonus = 10.0
)

// MentorTask — задача наставника с текущим прогрессом.
type MentorTask struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Reward      float64 `json:"reward"`
	Done        bool    `json:"done"`
	Claimed     bool    `json:"claimed"`
}

type mentorTaskDef struct {
	ID          string
	Title       string
	Description string
}

var mentorTaskDefs = []mentorTaskDef{
	{
		ID:          "first_science",
		Title:       "Выберите первую технологию",
		Description: "Откройте «Науку» (3): советник уже подсветил подходящую технологию, её можно взять в один клик.",
	},
	{
		ID:          "choose_goal",
		Title:       "Выберите курс державы",
		Description: "Откройте «Хронику» (2) → «Цели» и выберите путь к победе: смех, наука, дипломатия, армия или промышленность. У курса своя цель и небольшое послабление, а случайная победа другим путём не завершит партию.",
	},
	{
		ID:          "totem",
		Title:       "Выберите тотем в «Первом огне»",
		Description: "Откройте «Первый огонь» (0) и выберите тотем: он даёт постоянный бонус и открывает обряды шамана. Тотем выбирается в Каменном веке; если вы уже перешли в Бронзовый век, шаг засчитывается автоматически.",
	},
	{
		ID:          "sawmill",
		Title:       "Постройте Лесопилку",
		Description: "Кликните по своей столице на карте и откройте «Постройки на гексе» (7). Лесопилка даёт дерево для следующих построек.",
	},
	{
		ID:          "farm",
		Title:       "Постройте Ферму",
		Description: "Ферма даёт пшеницу и кормит города. Постройте её в столице или на своей земле.",
	},
	{
		ID:          "toolsmith",
		Title:       "Постройте Мастерскую инструментов",
		Description: "Мастерская делает инструменты из железа и дерева. Они нужны для найма полков и сильных построек.",
	},
	{
		ID:          "regiment",
		Title:       "Наймите первый полк",
		Description: "В «Дипломатии» (6) → «Войска» нажмите «Создать полк». Полк защищает страну и нужен, чтобы занять новые земли.",
	},
	{
		ID:          "first_law",
		Title:       "Примите первый закон",
		Description: "Откройте «Законы» (5), выберите реформу и внесите её в Совет сословий. Закон меняет всю страну.",
	},
	{
		ID:          "bronze",
		Title:       "Исследуйте «Бронзовую обработку»",
		Description: "На стадии Каменного века «Вождество» изучите «Бронзовую обработку» в «Науке» (3) — откроется Бронзовый век и новые места под застройку.",
	},
}

// MentorTaskDefs возвращает метаданные всех задач наставника.
func MentorTaskDefs() []MentorTask {
	out := make([]MentorTask, 0, len(mentorTaskDefs))
	for _, d := range mentorTaskDefs {
		out = append(out, MentorTask{ID: d.ID, Title: d.Title, Description: d.Description, Reward: MentorTaskReward})
	}
	return out
}

// LookupMentorTask ищет описание задачи по ID.
func LookupMentorTask(id string) (MentorTask, bool) {
	for _, d := range mentorTaskDefs {
		if d.ID == id {
			return MentorTask{ID: d.ID, Title: d.Title, Description: d.Description, Reward: MentorTaskReward}, true
		}
	}
	return MentorTask{}, false
}

// mentorBuildingMatches — считается ли постройка id той же самой, что и want:
// улучшенная Лесопилка II (или III) — всё ещё Лесопилка, иначе задача
// наставника «снова не выполнена» после улучшения.
func mentorBuildingMatches(id, want string) bool {
	if id == want {
		return true
	}
	cur, ok := LookupBuilding(want)
	for ok && cur.UpgradeTo != "" {
		if cur.UpgradeTo == id {
			return true
		}
		cur, ok = LookupBuilding(cur.UpgradeTo)
	}
	return false
}

func mentorHasBuilding(e *Engine, c *Country, buildingID string) bool {
	if e == nil || e.World == nil || c == nil {
		return false
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil {
			continue
		}
		for _, b := range tile.Buildings {
			if mentorBuildingMatches(b, buildingID) {
				return true
			}
		}
	}
	return false
}

func mentorTaskDone(e *Engine, c *Country, taskID string) bool {
	if e == nil || c == nil {
		return false
	}
	switch taskID {
	case "first_science":
		return c.Research != "" || len(c.Techs) > 0
	case "choose_goal":
		return e.courseFor(c.ID) != ""
	case "sawmill":
		return mentorHasBuilding(e, c, "logging")
	case "farm":
		return mentorHasBuilding(e, c, "farm")
	case "toolsmith":
		return mentorHasBuilding(e, c, "toolsmith")
	case "regiment":
		// Стартовое ополчение не считается: задача про первый полк, который
		// игрок нанял сам (RaiseArmy увеличивает ArmyCounter).
		return c.ArmyCounter > 0
	case "first_law":
		return len(c.Laws) > 0 || c.EnactingLaw != ""
	case "bronze":
		return e.HasTech(c.ID, "bronze_working")
	case "totem":
		// Тотем выбирается только в Каменном веке: если игрок уже перешёл в
		// Бронзу, шаг не должен висеть несбыточным хвостом.
		return c.StoneTotem != "" || c.Era > EraStone
	}
	return false
}

// MentorTasks возвращает список первых задач с отметками о выполнении.
func (e *Engine) MentorTasks(c *Country) []MentorTask {
	if e == nil || c == nil {
		return nil
	}
	claimed := make(map[string]bool, len(c.MentorClaimed))
	for _, id := range c.MentorClaimed {
		claimed[id] = true
	}
	out := make([]MentorTask, 0, len(mentorTaskDefs))
	for _, d := range mentorTaskDefs {
		out = append(out, MentorTask{
			ID:          d.ID,
			Title:       d.Title,
			Description: d.Description,
			Reward:      MentorTaskReward,
			Done:        mentorTaskDone(e, c, d.ID),
			Claimed:     claimed[d.ID],
		})
	}
	return out
}

// MentorProgress возвращает число выполненных задач и общее количество.
func (e *Engine) MentorProgress(c *Country) (done, total int) {
	tasks := e.MentorTasks(c)
	for _, t := range tasks {
		if t.Done {
			done++
		}
	}
	return done, len(tasks)
}

// InitMentorState тихо помечает уже выполненные задачи полученными — чтобы
// загрузка старого сейва или сохранённой партии не выдавала награды заново.
func (e *Engine) InitMentorState(c *Country) {
	if e == nil || c == nil {
		return
	}
	claimed := make(map[string]bool, len(c.MentorClaimed))
	for _, id := range c.MentorClaimed {
		claimed[id] = true
	}
	for _, d := range mentorTaskDefs {
		if !claimed[d.ID] && mentorTaskDone(e, c, d.ID) {
			c.MentorClaimed = append(c.MentorClaimed, d.ID)
		}
	}
	if len(c.MentorClaimed) >= len(mentorTaskDefs) {
		c.MentorGraduated = true
	}
}

// processMentor начисляет награду за выполненные первые задачи и хвалит
// игрока в летописи. Работает только в живой партии игрока (не в режиме бога
// и не в точных тестах движка без MentorEnabled).
func (e *Engine) processMentor(c *Country) {
	if e == nil || c == nil || !e.MentorEnabled || !e.Soften || e.GodMode || e.PlayerCountry == "" || c.ID != e.PlayerCountry {
		return
	}
	claimed := make(map[string]bool, len(c.MentorClaimed))
	for _, id := range c.MentorClaimed {
		claimed[id] = true
	}
	changed := false
	for _, d := range mentorTaskDefs {
		if claimed[d.ID] || !mentorTaskDone(e, c, d.ID) {
			continue
		}
		c.MentorClaimed = append(c.MentorClaimed, d.ID)
		claimed[d.ID] = true
		c.LaughPoints += MentorTaskReward
		changed = true
		e.addPlayersChronicle(fmt.Sprintf("Наставник: задача «%s» выполнена (+%.0f смеха)", d.Title, MentorTaskReward), c.ID)
	}
	if changed && !c.MentorGraduated && len(c.MentorClaimed) >= len(mentorTaskDefs) {
		c.MentorGraduated = true
		c.LaughPoints += MentorGraduateBonus
		e.addPlayersChronicle(fmt.Sprintf("Наставник: первые шаги пройдены! Все %d задач выполнены (+%.0f смеха). Дальше — большая политика, торговля и эпохи", len(mentorTaskDefs), MentorGraduateBonus), c.ID)
	}
}
