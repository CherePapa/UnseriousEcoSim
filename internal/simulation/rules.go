package simulation

// WorldRules — «нравы мира» (0.12): настройки агрессивности ИИ, частоты
// событий и дилемм, скорости науки. Нулевое значение означает «Обычные
// нравы»: агрессивность normal, все частоты 100% — то есть ровно прежнее
// поведение движка (это важно для старых сейвов и тестов).
type WorldRules struct {
	Aggression   string `json:"aggression,omitempty"`    // peaceful | normal | aggressive | ruthless
	EventRate    int    `json:"event_rate,omitempty"`    // % частоты случайных событий и кризисов (100 — обычно)
	DilemmaRate  int    `json:"dilemma_rate,omitempty"`  // % частоты дилемм
	ResearchRate int    `json:"research_rate,omitempty"` // % скорости науки
}

// Уровни агрессивности ИИ.
const (
	AggressionPeaceful   = "peaceful"
	AggressionNormal     = "normal"
	AggressionAggressive = "aggressive"
	AggressionRuthless   = "ruthless"
)

// Допустимые границы частот (в процентах от обычной).
const (
	RateNormal = 100
	RateMin    = 25
	RateMax    = 400
)

// DefaultWorldRules возвращает обычные нравы мира (как в версиях до 0.12).
func DefaultWorldRules() WorldRules {
	return WorldRules{
		Aggression:   AggressionNormal,
		EventRate:    RateNormal,
		DilemmaRate:  RateNormal,
		ResearchRate: RateNormal,
	}
}

// Пресеты сложности новой партии (0.18): «Спокойная» — для знакомства с игрой
// (соседи не нападают, события и дилеммы вдвое реже, наука в полтора раза
// быстрее), «Обычная» — прежние нравы, «Сложная» — для тех, кто просил
// побольше пожаров и войн.
func PresetWorldRules(id string) (WorldRules, bool) {
	switch id {
	case "calm":
		return WorldRules{
			Aggression:   AggressionPeaceful,
			EventRate:    50,
			DilemmaRate:  50,
			ResearchRate: 150,
		}, true
	case "normal":
		return DefaultWorldRules(), true
	case "hard":
		return WorldRules{
			Aggression:   AggressionAggressive,
			EventRate:    150,
			DilemmaRate:  150,
			ResearchRate: 75,
		}, true
	default:
		return WorldRules{}, false
	}
}

// aiAttacksPlayerAt — может ли ИИ объявить войну стране игрока в этот день.
// На спокойных нравах ИИ не нападает на игрока первым, на обычных — не
// трогает его первые 60 дней, пока игрок осматривается и строит планы.
func (r WorldRules) aiAttacksPlayerAt(day int) bool {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return false
	case AggressionNormal:
		return day >= 60
	default:
		return true
	}
}

// aiPlayerWarLimit — сколько ИИ-стран могут одновременно воевать с игроком
// (0 — без ограничения). На обычных нравах не больше одной: соседи не
// сговариваются добить новичка, на спокойных — ноль (первым ИИ не нападает).
func (r WorldRules) aiPlayerWarLimit() int {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return 0
	case AggressionNormal:
		return 1
	default:
		return 0
	}
}

// NormalizeAggression приводит строку к одному из четырёх известных уровней.
func NormalizeAggression(v string) string {
	switch v {
	case AggressionPeaceful, AggressionNormal, AggressionAggressive, AggressionRuthless:
		return v
	default:
		return AggressionNormal
	}
}

func normalizeRate(v int) int {
	if v <= 0 {
		return RateNormal
	}
	if v < RateMin {
		return RateMin
	}
	if v > RateMax {
		return RateMax
	}
	return v
}

// Normalized возвращает правила с заполненными значениями по умолчанию.
func (r WorldRules) Normalized() WorldRules {
	return WorldRules{
		Aggression:   NormalizeAggression(r.Aggression),
		EventRate:    normalizeRate(r.EventRate),
		DilemmaRate:  normalizeRate(r.DilemmaRate),
		ResearchRate: normalizeRate(r.ResearchRate),
	}
}

// AggressionTitle — короткое название уровня агрессивности для интерфейса.
func (r WorldRules) AggressionTitle() string {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return "Мирные гуси"
	case AggressionAggressive:
		return "Воинственные"
	case AggressionRuthless:
		return "Бешеные гуси"
	default:
		return "Обычные нравы"
	}
}

// aiWarChance — шанс (в процентах за ход ИИ), что страна решит объявить войну.
func (r WorldRules) aiWarChance() int {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return 2
	case AggressionAggressive:
		return 16
	case AggressionRuthless:
		return 28
	default:
		return 8
	}
}

// aiWarRatio — во сколько раз армия ИИ должна превосходить жертву.
func (r WorldRules) aiWarRatio() float64 {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return 3.2
	case AggressionAggressive:
		return 1.55
	case AggressionRuthless:
		return 1.2
	default:
		return 2.0
	}
}

// aiWarRelationLimit — насколько тёплыми могут быть отношения, чтобы ИИ
// всё ещё рассматривал соседа как цель (при отношениях выше лимита — никакой войны).
func (r WorldRules) aiWarRelationLimit() int {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return -15
	case AggressionAggressive:
		return 10
	case AggressionRuthless:
		return 25
	default:
		return 0
	}
}

// coalitionWarChance — шанс (за день), что соседский чат «выйдет во двор».
// При мирных гусях чаты ограничиваются сотней сообщений и не воюют.
func (r WorldRules) coalitionWarChance() int {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return 0
	case AggressionAggressive:
		return 20
	case AggressionRuthless:
		return 35
	default:
		return 10
	}
}

// allyCallBonus — добавка (в процентах) к шансу, что союзник вступится за
// защитника. При обычных нравах — 0, как и было раньше.
func (r WorldRules) allyCallBonus() int {
	switch r.Normalized().Aggression {
	case AggressionPeaceful:
		return -15
	case AggressionAggressive:
		return 15
	case AggressionRuthless:
		return 30
	default:
		return 0
	}
}
