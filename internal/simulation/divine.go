package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// «Божественная канцелярия» (0.23): отдельный режим симулятора бога.
// Игрок не управляет страной, а творит чудеса, кары и пророчества за веру,
// растит божественный ранг, исполняет заповеди и выбирает финал мира.
const (
	GodCountryID        = "__god__" // служебный ID «страны игрока» в режиме бога (не совпадает ни с одной страной)
	DivineMaxHistory    = 24
	DivineStartFaith    = 40.0
	DivineBaselinePiety = 10.0
	DivinePrayerEvery   = 20 // раз в сколько дней канцелярия получает новые прошения
	DivinePrayerTTL     = 30 // сколько дней живёт молитва
	DivineBasePrayers   = 3  // базовое число слотов молитв (4 на ранге «Божок»)
	DivineWrathDecay    = 0.4
	DivineWrathHigh     = 70.0

	DivineScenarioDeadline = 300
	DivineRivalActEvery    = 20
	DivineRivalStartFavor  = 15.0
)

// DivinePrayer — молитва смертных, ждущая ответа в канцелярии.
type DivinePrayer struct {
	ID              string  `json:"id"`
	CountryID       string  `json:"country_id"`
	CountryName     string  `json:"country_name,omitempty"`
	TargetCountryID string  `json:"target_country_id,omitempty"`
	TargetName      string  `json:"target_name,omitempty"`
	Need            string  `json:"need"`
	PowerID         string  `json:"power_id"`
	Title           string  `json:"title"`
	Text            string  `json:"text"`
	Flavor          string  `json:"flavor,omitempty"`
	Q               int     `json:"q"`
	R               int     `json:"r"`
	CreatedDay      int     `json:"created_day"`
	ExpiresDay      int     `json:"expires_day"`
	RewardFaith     float64 `json:"reward_faith,omitempty"`
	PenaltyPiety    float64 `json:"penalty_piety,omitempty"`
}

// DivineState — состояние бога в сейве и движке.
type DivineState struct {
	Deity            string             `json:"deity,omitempty"`
	Faith            float64            `json:"faith"`
	FaithEarned      float64            `json:"faith_earned"`
	MiraclesCast     int                `json:"miracles_cast,omitempty"`
	CursesCast       int                `json:"curses_cast,omitempty"`
	WarsEnded        int                `json:"wars_ended,omitempty"`
	Cooldowns        map[string]int     `json:"cooldowns,omitempty"`
	Piety            map[string]float64 `json:"piety,omitempty"`
	UsedPowers       map[string]bool    `json:"used_powers,omitempty"`
	PowerCasts       map[string]int     `json:"power_casts,omitempty"`
	CommandmentsDone []string           `json:"commandments_done,omitempty"`
	History          []DivineAct        `json:"history,omitempty"`
	Ending           string             `json:"ending,omitempty"`
	EndingDay        int                `json:"ending_day,omitempty"`

	// 0.25: молитвы смертных, ропот, заслуги и счётчики для них.
	Prayers         []DivinePrayer `json:"prayers,omitempty"`
	LastPrayerDay   int            `json:"last_prayer_day,omitempty"`
	PrayersAnswered int            `json:"prayers_answered,omitempty"`
	PrayersIgnored  int            `json:"prayers_ignored,omitempty"`
	Wrath           float64        `json:"wrath,omitempty"`
	WrathPeak       int            `json:"wrath_peak,omitempty"`
	FeatsDone       []string       `json:"feats_done,omitempty"`
	PlaguesHealed   int            `json:"plagues_healed,omitempty"`
	EndingsSeen     []string       `json:"endings_seen,omitempty"`

	// 0.28: «Пантеон» (режим бога 2.0) — соперник, избранный народ и сценарий.
	RivalDeity          string  `json:"rival_deity,omitempty"`
	RivalFavor          float64 `json:"rival_favor,omitempty"`
	RivalLastActDay     int     `json:"rival_last_act_day,omitempty"`
	ChosenPeopleEnabled bool    `json:"chosen_people_enabled,omitempty"`
	ChosenCountryID     string  `json:"chosen_country_id,omitempty"`
	Scenario            string  `json:"scenario,omitempty"`
	ScenarioResult      string  `json:"scenario_result,omitempty"` // "" | won | lost
	ScenarioEndDay      int     `json:"scenario_end_day,omitempty"`
	ScenarioDismissed   bool    `json:"scenario_dismissed,omitempty"`

	// 0.38 «Бог во плоти»: аватар, заветы, творение, небесный суд и лжепророк.
	AvatarActive           bool              `json:"avatar_active,omitempty"`
	AvatarCountryID        string            `json:"avatar_country_id,omitempty"`
	AvatarTileQ            int               `json:"avatar_tile_q,omitempty"`
	AvatarTileR            int               `json:"avatar_tile_r,omitempty"`
	AvatarCapitalQ         int               `json:"avatar_capital_q,omitempty"`
	AvatarCapitalR         int               `json:"avatar_capital_r,omitempty"`
	AvatarAnchorValid      bool              `json:"avatar_anchor_valid,omitempty"`
	AvatarArrivedDay       int               `json:"avatar_arrived_day,omitempty"`
	AvatarLastMoveDay      int               `json:"avatar_last_move_day,omitempty"`
	AvatarLastDirectDay    int               `json:"avatar_last_direct_day,omitempty"`
	AvatarCooldown         int               `json:"avatar_cooldown,omitempty"`
	AvatarVisited          []string          `json:"avatar_visited,omitempty"`
	AvatarDescents         int               `json:"avatar_descents,omitempty"`
	AvatarMiracles         int               `json:"avatar_miracles,omitempty"`
	AvatarVisitedMax       int               `json:"avatar_visited_max,omitempty"`
	AvatarMartyrdom        int               `json:"avatar_martyrdom,omitempty"`
	AvatarPersecutions     int               `json:"avatar_persecutions,omitempty"`
	Covenants              []*DivineCovenant `json:"covenants,omitempty"`
	CovenantsSealed        int               `json:"covenants_sealed,omitempty"`
	CovenantsFulfilled     int               `json:"covenants_fulfilled,omitempty"`
	CovenantsBroken        int               `json:"covenants_broken,omitempty"`
	PeoplesCreated         int               `json:"peoples_created,omitempty"`
	LandConsecrated        int               `json:"land_consecrated,omitempty"`
	RenamesDone            int               `json:"renames_done,omitempty"`
	Souls                  float64           `json:"souls,omitempty"`
	SoulsEarned            float64           `json:"souls_earned,omitempty"`
	ProdigiesSent          int               `json:"prodigies_sent,omitempty"`
	RivalChampionName      string            `json:"rival_champion_name,omitempty"`
	RivalChampionCountryID string            `json:"rival_champion_country_id,omitempty"`
	RivalChampionDaysLeft  int               `json:"rival_champion_days_left,omitempty"`
	RivalChampionCooldown  int               `json:"rival_champion_cooldown,omitempty"`
	RivalChampionsExposed  int               `json:"rival_champions_exposed,omitempty"`
}

// DivineAct — запись о божественном деянии для летописи окна режима бога.
type DivineAct struct {
	Day     int    `json:"day"`
	PowerID string `json:"powerId,omitempty"`
	Title   string `json:"title"`
	Text    string `json:"text"`
}

// DeityDef — личность бога, выбранная при создании мира.
type DeityDef struct {
	ID           string             `json:"id"`
	Title        string             `json:"title"`
	Motto        string             `json:"motto"`
	Description  string             `json:"description"`
	FaithMult    float64            `json:"faithMult"`
	CostMult     map[string]float64 `json:"costMult,omitempty"`
	PassiveTitle string             `json:"passiveTitle,omitempty"`
	PassiveDesc  string             `json:"passiveDesc,omitempty"`
}

var deityDefs = []DeityDef{
	{
		ID: "great_goose", Title: "Великий Гусь",
		Motto:        "Милость, перо и немного чуда",
		Description:  "Добрый бог достатка и смеха: благословения обходятся дешевле, вера приходит щедрее, а кары — дороже и с неохотой.",
		FaithMult:    1.10,
		CostMult:     map[string]float64{"blessing": 0.75, "wrath": 1.25},
		PassiveTitle: "Гусиная благодать",
		PassiveDesc:  "Каждое благословение даёт +2 благочестия, а благочестие смертных остывает вдвое медленнее.",
	},
	{
		ID: "thunderer", Title: "Громовержец",
		Motto:        "Сначала молния, потом извинения",
		Description:  "Суровый бог порядка: кары и буйство стихий дешевле, благословения дороже. Смертные уважают, но не всегда любят.",
		FaithMult:    0.95,
		CostMult:     map[string]float64{"wrath": 0.70, "nature": 0.85, "blessing": 1.15},
		PassiveTitle: "Страх божий",
		PassiveDesc:  "Штрафы благочестия от кар вдвое слабее, а кары поднимают ропот смертных на 25% меньше: боятся — значит верят.",
	},
	{
		ID: "chaos", Title: "Бог случайностей",
		Motto:        "А что если?",
		Description:  "Непредсказуемое божество: почти все силы дешевле, а после каждого чуда случается маленькая случайность — иногда приятная, иногда просто смешная.",
		FaithMult:    1.05,
		CostMult:     map[string]float64{"blessing": 0.80, "prophecy": 0.80, "nature": 0.80, "wrath": 0.80, "tribes": 0.80},
		PassiveTitle: "Косые весы",
		PassiveDesc:  "После каждого чуда случается маленькая случайность, а дневной доход веры колеблется в пределах ±25%.",
	},
	{
		ID: "ancient", Title: "Древний",
		Motto:        "Он не злой. Он просто древний",
		Description:  "Забытый бог из-под древних курганов: проклятия и пророчества даются легко, а вера смертных идёт тонкой струйкой.",
		FaithMult:    0.90,
		CostMult:     map[string]float64{"wrath": 0.75, "prophecy": 0.80, "tribes": 0.90},
		PassiveTitle: "Древние культы",
		PassiveDesc:  "Благочестие даёт вдвое больший вклад в доход веры, а чума и кары пугают смертных на 20% слабее.",
	},
	{
		ID: "sun", Title: "Солнцеликий",
		Motto:        "Свет, закон и очень ранний подъём",
		Description:  "Бог солнца и писаного закона: пророчества и природа дешевле, благословения чуть дешевле, кары дороже. Смертные просыпаются с рассветом и молятся по расписанию.",
		FaithMult:    1.0,
		CostMult:     map[string]float64{"prophecy": 0.80, "nature": 0.90, "blessing": 0.95, "wrath": 1.15},
		PassiveTitle: "Утро нового дня",
		PassiveDesc:  "Каждые 10 дней благочестие всех стран растёт на +0,25 сверх обычного, а пророчества обходятся на 20% дешевле.",
	},
	{
		ID: "sea", Title: "Морской Владыка",
		Motto:        "Торгуй, плыви и не забудь про десятину",
		Description:  "Бог мореходов и торговцев: природа и благословения дешевле, пророчества чуть дешевле, кары дороже. Приносит щедрые дары и слышит молитвы выгоднее прочих.",
		FaithMult:    1.0,
		CostMult:     map[string]float64{"nature": 0.75, "blessing": 0.85, "prophecy": 0.90, "wrath": 1.10},
		PassiveTitle: "Щедрые дары",
		PassiveDesc:  "Награда за услышанные молитвы +25% веры, а «Благодатный дождь» приносит 55 пшеницы вместо 40.",
	},
	{
		ID: "death", Title: "Тихий Жнец",
		Motto:        "Все там будем, но не все вовремя",
		Description:  "Бог последнего пути: кары и пророчества дешевле, благословения дороже. Смертные помнят о вечном — особенно когда напуганы.",
		FaithMult:    0.95,
		CostMult:     map[string]float64{"wrath": 0.70, "prophecy": 0.85, "nature": 0.95, "blessing": 1.20},
		PassiveTitle: "Память о вечном",
		PassiveDesc:  "Штрафы благочестия от кар слабее на 30%, ропот от кар ×0,8, а при ропоте 40+ доход веры растёт на 10%.",
	},
}

// Deities возвращает копию каталога божеств.
func Deities() []DeityDef {
	out := make([]DeityDef, len(deityDefs))
	for i, d := range deityDefs {
		out[i] = d
		if d.CostMult != nil {
			out[i].CostMult = make(map[string]float64, len(d.CostMult))
			for k, v := range d.CostMult {
				out[i].CostMult[k] = v
			}
		}
	}
	return out
}

// LookupDeity ищет божество по ID (неизвестное — Великий Гусь).
func LookupDeity(id string) DeityDef {
	for _, d := range deityDefs {
		if d.ID == id {
			return d
		}
	}
	return deityDefs[0]
}

// NormalizeDeity приводит ID божества к допустимому.
func NormalizeDeity(id string) string {
	for _, d := range deityDefs {
		if d.ID == id {
			return id
		}
	}
	return deityDefs[0].ID
}

func (d DeityDef) costMult(category string) float64 {
	if category == "final" {
		return 1
	}
	if m, ok := d.CostMult[category]; ok && m > 0 {
		return m
	}
	return 1
}

// DivineRankThresholds — пороги накопленной веры для божественных рангов.
var DivineRankThresholds = []float64{0, 150, 500, 1500, 4000}

var divineRankTitles = []string{"Искра", "Дух", "Божок", "Творец", "Абсолют"}

// DivineRankTitle возвращает название ранга (0..4).
func DivineRankTitle(rank int) string {
	if rank < 0 {
		rank = 0
	}
	if rank >= len(divineRankTitles) {
		rank = len(divineRankTitles) - 1
	}
	return divineRankTitles[rank]
}

// Rank вычисляет ранг по накопленной вере.
func (d *DivineState) Rank() int {
	if d == nil {
		return 0
	}
	rank := 0
	for i, threshold := range DivineRankThresholds {
		if d.FaithEarned+1e-9 >= threshold {
			rank = i
		}
	}
	return rank
}

// DivineRank возвращает текущий ранг бога.
func (e *Engine) DivineRank() int {
	if e == nil || e.Divine == nil {
		return 0
	}
	return e.Divine.Rank()
}

// DivinePowerDef — описание божественной силы.
type DivinePowerDef struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Flavor      string  `json:"flavor"`
	Category    string  `json:"category"` // blessing | prophecy | nature | wrath | tribes | final
	Target      string  `json:"target"`   // world | country | tile
	Cost        float64 `json:"cost"`
	Cooldown    int     `json:"cooldown"`
	UnlockRank  int     `json:"unlockRank"`
}

var divinePowerDefs = []DivinePowerDef{
	// Благословения
	{ID: "harvest", Title: "Хлеб насущный", Category: "blessing", Target: "country", Cost: 25, Cooldown: 20, UnlockRank: 0,
		Description: "Осыпать страну пшеницей с небес и напомнить крестьянам, кто тут главный по урожаю.",
		Flavor:      "Манна небесная, только с привкусом гусиного пуха."},
	{ID: "inspiration", Title: "Гусиное вдохновение", Category: "blessing", Target: "country", Cost: 30, Cooldown: 25, UnlockRank: 0,
		Description: "Подтолкнуть учёных страны к открытию: +35% к текущему исследованию и пригоршня смеха.",
		Flavor:      "Идея приходит внезапно, вместе с гоготанием в голове."},
	{ID: "golden_goose", Title: "Золотой гусь", Category: "blessing", Target: "country", Cost: 30, Cooldown: 30, UnlockRank: 1,
		Description: "Подбросить в казну страны 120 золота и 10 смеха — пусть казначей подавится от счастья.",
		Flavor:      "Гусь нести золото не обязан, но за веру — пожалуйста."},
	{ID: "heal", Title: "Исцеление", Category: "blessing", Target: "country", Cost: 40, Cooldown: 30, UnlockRank: 1,
		Description: "Снять все кризисы страны, подлечить население (+2%) и поднять лояльность всех сословий на 5.",
		Flavor:      "Лечит всё: чуму, голод и дурное настроение."},
	// Пророчества
	{ID: "prophet", Title: "Пророк", Category: "prophecy", Target: "country", Cost: 65, Cooldown: 45, UnlockRank: 1,
		Description: "Послать в страну пророка: +20 благочестия, святыня, +8 легитимности и +3 лояльности сословий.",
		Flavor:      "Пророк говорит загадками, но зарплату просит звонкой монетой."},
	{ID: "whisper", Title: "Шёпот в ухо королю", Category: "prophecy", Target: "country", Cost: 55, Cooldown: 40, UnlockRank: 1,
		Description: "Закончить все войны страны белым миром и улучшить её отношения со всеми соседями на 15.",
		Flavor:      "Иногда достаточно шепнуть: «может, хватит воевать?»."},
	{ID: "arms", Title: "Благословение оружия", Category: "prophecy", Target: "country", Cost: 45, Cooldown: 40, UnlockRank: 2,
		Description: "Укрепить полки страны на 15%, поднять им боевой дух до 100 и добавить наглости.",
		Flavor:      "Мечи начинают блестеть сами. Кузнецы в недоумении."},
	{ID: "tribe_call", Title: "Племенной зов", Category: "tribes", Target: "country", Cost: 45, Cooldown: 35, UnlockRank: 1,
		Description: "Позвать соседние племена к костру страны: отношение +25 (до трёх племён) и торговый договор.",
		Flavor:      "Племена слышат зов даже сквозь вековой лес."},
	// Природа
	{ID: "rain", Title: "Благодатный дождь", Category: "nature", Target: "country", Cost: 30, Cooldown: 25, UnlockRank: 0,
		Description: "Напоить поля страны: +40 пшеницы, +2% населения и +3 лояльности крестьянам и рабочим.",
		Flavor:      "Дождь идёт только над полями и только по заказу."},
	{ID: "meteor", Title: "Гусиный метеор", Category: "nature", Target: "tile", Cost: 50, Cooldown: 35, UnlockRank: 1,
		Description: "Уронить с неба каменного гуся на выбранный гекс: −25% населения гекса, разрушение постройки, паника и смех.",
		Flavor:      "Астрономы уверяют, что это была комета. Гуси уверяют, что нет."},
	{ID: "flood", Title: "Гусевой потоп", Category: "nature", Target: "country", Cost: 65, Cooldown: 50, UnlockRank: 2,
		Description: "Затопить страну: −4% населения, −10% казны, до четырёх построек смыто, лояльность −3 и благочестие −12.",
		Flavor:      "Ковчег не предусмотрен, зато предусмотрен большой смех."},
	// Кары
	{ID: "locusts", Title: "Саранча", Category: "wrath", Target: "country", Cost: 35, Cooldown: 30, UnlockRank: 0,
		Description: "Пустить саранчу на склады страны: половина пшеницы съедена, крестьяне в ярости, благочестие −12.",
		Flavor:      "Саранча прилетает строго по расписанию."},
	{ID: "eclipse", Title: "Затмение", Category: "wrath", Target: "country", Cost: 28, Cooldown: 25, UnlockRank: 0,
		Description: "Погасить солнце над страной: всем сословиям −4 лояльности, благочестие −8, зато +5 смеха.",
		Flavor:      "Петухи сбились с расписания, астрономы — с толку."},
	{ID: "plague", Title: "Гусиная чума", Category: "wrath", Target: "country", Cost: 60, Cooldown: 45, UnlockRank: 2,
		Description: "Наслать на страну мор: −6% населения, эпидемия, −5 лояльности всем сословиям, благочестие −15.",
		Flavor:      "Знахари советуют вдыхать пары гусиного жира. Не помогает."},
	{ID: "dispute", Title: "Божественный диспут", Category: "prophecy", Target: "world", Cost: 90, Cooldown: 60, UnlockRank: 2,
		Description: "Вызвать соперника на небесный диспут: его влияние на смертных падает на 25 (до 0), а газеты неделю обсуждают вашу риторику.",
		Flavor:      "«А ты докажи!» — сказало небо и приготовило аргументы."},
	// Творение (0.38)
	{ID: "create_people", Title: "Сотворить народ", Category: "creation", Target: "tile", Cost: 150, Cooldown: 20, UnlockRank: 2,
		Description: "На ничейной земле (в том числе на земле племени — оно войдёт в новый народ) вырастить народ с городом, казной, полями и правителем по имени Вождь. Не больше трёх народов за партию; новый народ сразу почитает вас (благочестие 65).",
		Flavor:      "Из горсти пера, щепотки глины и очень уверенного гоготания."},
	{ID: "consecrate", Title: "Освятить землю", Category: "creation", Target: "tile", Cost: 35, Cooldown: 15, UnlockRank: 1,
		Description: "Превратить выбранный гекс суши в вечную святыню: страна-владелец получает +8 благочестия и +3 смеха, а святыня навсегда усиливает веру и благочестие (до 12 святых земель).",
		Flavor:      "Земля становится святой. Гуси — торжественными."},
	// Финал
	{ID: "golden_age", Title: "Золотой век", Category: "final", Target: "world", Cost: 250, Cooldown: 0, UnlockRank: 4,
		Description: "Завершить все войны, одарить все страны пшеницей, золотом и смехом, поднять всем сословиям лояльность и благочестие. Финал милосердия.",
		Flavor:      "Смертные запомнят этот день как лучший. Или как последний."},
	{ID: "apocalypse", Title: "Конец света", Category: "final", Target: "world", Cost: 300, Cooldown: 0, UnlockRank: 4,
		Description: "Устроить великий катаклизм: −30% населения всем странам, половина казны, разрушенные постройки и +100 смеха. Финал гнева.",
		Flavor:      "Никто не выживет... кроме гусей, конечно."},
}

// DivinePowers возвращает копию каталога сил.
func DivinePowers() []DivinePowerDef {
	return append([]DivinePowerDef(nil), divinePowerDefs...)
}

// DivineCategories возвращает названия категорий сил для интерфейса.
func DivineCategoryTitle(category string) string {
	switch category {
	case "blessing":
		return "Благословения"
	case "prophecy":
		return "Пророчества"
	case "nature":
		return "Природа"
	case "wrath":
		return "Кары"
	case "tribes":
		return "Племена"
	case "creation":
		return "Творение"
	case "final":
		return "Финал"
	default:
		return category
	}
}

// LookupDivinePower ищет силу по ID.
func LookupDivinePower(id string) (DivinePowerDef, bool) {
	for _, p := range divinePowerDefs {
		if p.ID == id {
			return p, true
		}
	}
	return DivinePowerDef{}, false
}

// EnsureDivine создаёт/дополняет состояние бога (идемпотентно).
func (e *Engine) EnsureDivine(deity string) *DivineState {
	if e == nil {
		return nil
	}
	if e.Divine == nil {
		e.Divine = &DivineState{
			Deity:       NormalizeDeity(deity),
			Faith:       DivineStartFaith,
			FaithEarned: DivineStartFaith,
			Cooldowns:   map[string]int{},
			Piety:       map[string]float64{},
			UsedPowers:  map[string]bool{},
			PowerCasts:  map[string]int{},
			Wrath:       0,
		}
	}
	d := e.Divine
	if d.Deity == "" {
		d.Deity = NormalizeDeity(deity)
	}
	if d.Cooldowns == nil {
		d.Cooldowns = map[string]int{}
	}
	if d.Piety == nil {
		d.Piety = map[string]float64{}
	}
	if d.UsedPowers == nil {
		d.UsedPowers = map[string]bool{}
	}
	if d.PowerCasts == nil {
		d.PowerCasts = map[string]int{}
	}
	if d.Scenario == "" {
		d.Scenario = "sandbox"
	}
	if d.RivalDeity == "" || d.RivalDeity == d.Deity {
		d.RivalDeity = rivalDeityFor(d.Deity)
		if d.RivalFavor == 0 {
			d.RivalFavor = 15
		}
	}
	for _, id := range e.CountryIDs() {
		if _, ok := d.Piety[id]; !ok {
			d.Piety[id] = 8 + float64(stableHash(id, "divine-piety")%9)
		}
	}
	return d
}

// EnableGodMode (0.23) включает полноценный режим бога на текущем движке:
// ИИ управляет всеми странами, слои эпох и династии активны, а игрок
// становится наблюдателем-божеством без собственной страны.
func (e *Engine) EnableGodMode(deity string) {
	e.EnableGodModeWithOptions(deity, false, "sandbox")
}

// EnableGodModeWithOptions (0.28) включает режим бога 2.0 с опциями:
// избранный народ (опция) и божественный сценарий.
func (e *Engine) EnableGodModeWithOptions(deity string, chosenPeople bool, scenario string) {
	if e == nil {
		return
	}
	e.GodMode = true
	e.PlayerCountry = GodCountryID
	e.PlayerAssist = false
	e.Soften = true
	e.Divine = nil
	e.Providence = nil // в режиме бога нейтральное Провидение не действует
	e.EnsureDynasties()
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	e.EnsureAntiquityAges()
	e.EnsureMedievalAges()
	e.EnsureEarlyModernAges()
	e.EnsureIndustrialAges()
	e.EnsureAnxiety()
	e.EnsureArena()
	e.EnsurePowers()
	d := e.EnsureDivine(deity)
	d.Scenario = NormalizeDivineScenario(scenario)
	if d.Scenario == "chosen" {
		chosenPeople = true
	}
	d.ChosenPeopleEnabled = chosenPeople
	d.ChosenCountryID = ""
	d.RivalDeity = rivalDeityFor(d.Deity)
	d.RivalFavor = DivineRivalStartFavor
	d.RivalLastActDay = 0
	d.ScenarioResult = ""
	d.ScenarioEndDay = 0
	d.ScenarioDismissed = false
}

// rivalDeityFor выбирает соперника-бога детерминированно, не равного игроку.
func rivalDeityFor(deity string) string {
	deity = NormalizeDeity(deity)
	others := make([]string, 0, len(deityDefs)-1)
	for _, d := range deityDefs {
		if d.ID != deity {
			others = append(others, d.ID)
		}
	}
	if len(others) == 0 {
		return deity
	}
	h := stableHash(deity, "divine-rival")
	return others[int(h%uint32(len(others)))]
}

// RivalStatusTitle — словесная оценка влияния соперника.
func RivalStatusTitle(favor float64) string {
	switch {
	case favor < 20:
		return "Соперник почти не слышен"
	case favor < 45:
		return "Соперник нашёптывает"
	case favor < 70:
		return "Соперник набирает силу"
	default:
		return "Соперник затмевает вас"
	}
}

// DivineScenarioDef — божественный сценарий режима бога.
type DivineScenarioDef struct {
	ID           string
	Title        string
	Description  string
	Goal         string
	DeadlineDays int
}

var divineScenarioDefs = []DivineScenarioDef{
	{
		ID: "sandbox", Title: "Песочница",
		Description: "Свободное творение без цели и срока: творите чудеса, отвечайте на молитвы и выбирайте финал сами.",
		Goal:        "Без ограничений", DeadlineDays: 0,
	},
	{
		ID: "golden_path", Title: "Золотой век",
		Description: "Пастырь народов: к 300-му дню доведите благочестие всех стран до 60 и провозгласите «Золотой век».",
		Goal:        "Благочестие всех стран 60+ и «Золотой век»", DeadlineDays: DivineScenarioDeadline,
	},
	{
		ID: "doomsday", Title: "Сумерки богов",
		Description: "Гнев небес: к 300-му дню устройте «Конец света», использовав не менее 8 разных обычных сил.",
		Goal:        "8 разных сил и «Конец света»", DeadlineDays: DivineScenarioDeadline,
	},
	{
		ID: "rivalry", Title: "Спор богов",
		Description: "Пантеон не терпит двоевластия: к 300-му дню опустите влияние соперника до 10 и достигните ранга «Абсолют».",
		Goal:        "Влияние соперника ≤ 10 и ранг «Абсолют»", DeadlineDays: DivineScenarioDeadline,
	},
	{
		ID: "chosen", Title: "Избранный народ",
		Description: "У вашего народа есть любимцы: выберите избранную страну, доведите её благочестие до 90 и достигните ранга «Абсолют» к 300-му дню.",
		Goal:        "Избранный народ с благочестием 90+ и ранг «Абсолют»", DeadlineDays: DivineScenarioDeadline,
	},
	{
		ID: "second_coming", Title: "Второе пришествие",
		Description: "Бог сходит к смертным: к 300-му дню сойдите в мир трижды и обратите три страны — доведите их благочестие до 80+.",
		Goal:        "3 воплощения и 3 страны с благочестием 80+", DeadlineDays: DivineScenarioDeadline,
	},
}

// DivineScenarios возвращает каталог божественных сценариев.
func DivineScenarios() []DivineScenarioDef {
	return append([]DivineScenarioDef(nil), divineScenarioDefs...)
}

// LookupDivineScenario ищет сценарий по ID.
func LookupDivineScenario(id string) (DivineScenarioDef, bool) {
	for _, s := range divineScenarioDefs {
		if s.ID == id {
			return s, true
		}
	}
	return DivineScenarioDef{}, false
}

// NormalizeDivineScenario приводит ID сценария к допустимому.
func NormalizeDivineScenario(id string) string {
	if _, ok := LookupDivineScenario(id); ok {
		return id
	}
	return "sandbox"
}

// DivineScenarioTitle — название сценария.
func DivineScenarioTitle(id string) string {
	if s, ok := LookupDivineScenario(id); ok {
		return s.Title
	}
	return DivineScenarioTitle("sandbox")
}

// ChooseChosenPeople (0.28) избирает страну избранным народом (один раз за партию).
func (e *Engine) ChooseChosenPeople(countryID string) error {
	if e == nil || !e.GodMode || e.Divine == nil {
		return errors.New("режим бога не активен")
	}
	d := e.Divine
	if !d.ChosenPeopleEnabled {
		return errors.New("избранный народ не был включён при сотворении мира")
	}
	if d.ChosenCountryID != "" {
		return errors.New("избранный народ уже выбран")
	}
	if d.Ending != "" {
		return errors.New("после финала избранный народ уже не выбрать")
	}
	c := e.Countries[countryID]
	if c == nil {
		return errors.New("страна не найдена")
	}
	d.ChosenCountryID = c.ID
	e.addPiety(c.ID, 10)
	c.LaughPoints += 5
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, allEstatesShift(5), 1)
	}
	d.RivalFavor = clampFloat(d.RivalFavor+5, 0, 100)
	text := fmt.Sprintf("Избранный народ — страна %s! Благочестие +10, сословия +5, +5 смеха; остальные смертные завистливо косятся (влияние соперника +5)", c.Name)
	e.addChronicle("Божественная канцелярия: " + text)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// DismissDivineScenario закрывает окно результата божественного сценария.
func (e *Engine) DismissDivineScenario() {
	if e == nil || e.Divine == nil {
		return
	}
	if e.Divine.ScenarioResult != "" {
		e.Divine.ScenarioDismissed = true
	}
}

// DivineScenarioProgress возвращает прогресс сценария (cur, goal, текст).
func DivineScenarioProgress(e *Engine, d *DivineState) (int, int, string) {
	if e == nil || d == nil {
		return 0, 1, ""
	}
	total := len(e.Countries)
	if total < 1 {
		total = 1
	}
	switch d.Scenario {
	case "golden_path":
		n := divinePietyCount(e, d, 60)
		hasEnding := containsString(d.EndingsSeen, "golden_age") || d.Ending == "golden_age" || containsString(d.CommandmentsDone, "golden_age")
		cur := minInt(n, total)
		if hasEnding {
			cur++
		}
		ending := "нет"
		if hasEnding {
			ending = "да"
		}
		return cur, total + 1, fmt.Sprintf("благочестие 60+: %d/%d · Золотой век: %s", n, total, ending)
	case "doomsday":
		used := 0
		for _, p := range divinePowerDefs {
			if p.Category != "final" && d.UsedPowers[p.ID] {
				used++
			}
		}
		hasEnding := containsString(d.EndingsSeen, "apocalypse") || d.Ending == "apocalypse" || containsString(d.CommandmentsDone, "apocalypse")
		cur := minInt(used, 8)
		if hasEnding {
			cur++
		}
		ending := "нет"
		if hasEnding {
			ending = "да"
		}
		return cur, 9, fmt.Sprintf("сил использовано: %d/8 · Конец света: %s", used, ending)
	case "rivalry":
		goalRank := len(DivineRankThresholds) - 1
		rank := d.Rank()
		cur := 0
		if d.RivalFavor <= 10 {
			cur++
		}
		if rank >= goalRank {
			cur++
		}
		return cur, 2, fmt.Sprintf("влияние соперника %.0f/10 · ранг «%s»", d.RivalFavor, DivineRankTitle(rank))
	case "chosen":
		if d.ChosenCountryID == "" || e.Countries[d.ChosenCountryID] == nil {
			return 0, 2, "избранный народ ещё не выбран"
		}
		c := e.Countries[d.ChosenCountryID]
		piety := d.Piety[c.ID]
		rank := d.Rank()
		goalRank := len(DivineRankThresholds) - 1
		cur := 0
		if piety >= 90 {
			cur++
		}
		if rank >= goalRank {
			cur++
		}
		return cur, 2, fmt.Sprintf("благочестие избранных %.0f/90 · ранг «%s»", piety, DivineRankTitle(rank))
	case "second_coming":
		n := divinePietyCount(e, d, 80)
		desc := minInt(d.AvatarDescents, 3)
		cur := minInt(n, 3) + desc
		return cur, 6, fmt.Sprintf("воплощений: %d/3 · стран с благочестием 80+: %d/3", desc, minInt(n, 3))
	}
	return 0, 1, ""
}

// DivineScenarioResultInfo возвращает заголовок и текст итога сценария.
func DivineScenarioResultInfo(scenario, result string) (title, text string) {
	if result == "" || scenario == "sandbox" {
		return "", ""
	}
	won := result == "won"
	switch scenario {
	case "golden_path":
		if won {
			return "Золотой век наступил", "Все народы уверовали, амбары полны, а вы доказали: добрым словом и верой можно сделать больше, чем молнией. Сценарий «Золотой век» исполнен — мир остаётся вашей песочницей."
		}
		return "Свет не дошёл", "К 300-му дню не все народы обратились к свету, и «Золотой век» так и не наступил. Сценарий провален, но божественные каникулы продолжаются."
	case "doomsday":
		if won {
			return "Сумерки богов", "Восемь разных сил, один Конец света — и очень довольные гуси. Сценарий «Сумерки богов» исполнен; пепел можно использовать как удобрение для новой песочницы."
		}
		return "Апокалипсис откладывается", "К 300-му дню мир так и не увидел достойного Конца света. Сценарий провален — смертные выдохнули, а вы можете продолжать."
	case "rivalry":
		if won {
			return "Спор богов выигран", "Соперник почти не слышен, а ваше имя произносят с придыханием. Сценарий «Спор богов» исполнен — пантеон признал ваше первенство."
		}
		return "Соперник устоял", "К 300-му дню влияние соперника не удалось свести на нет. Сценарий провален, но небесная канцелярия ещё работает."
	case "chosen":
		if won {
			return "Слава избранных", "Избранный народ достиг благочестия 90, а вы — ранга «Абсолют». Сценарий «Избранный народ» исполнен; остальные смертные всё ещё завидуют."
		}
		return "Избранные не оправдали", "К 300-му дню избранный народ не дошёл до благочестия 90 или вы не достигли «Абсолюта». Сценарий провален — но любимцы всё ещё ваши."
	case "second_coming":
		if won {
			return "Второе пришествие состоялось", "Вы трижды сходили в мир и обратили три народа. Сценарий «Второе пришествие» исполнен — гуси поют вам осанну (на своём, гусином)."
		}
		return "Пришествие не задалось", "К 300-му дню вы не успели сойти в мир трижды или обратить три страны. Сценарий провален — но небеса всё ещё открыты."
	}
	return "", ""
}

// updateDivineScenario проверяет условия и срок божественного сценария.
func (e *Engine) updateDivineScenario() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	if d.Scenario == "" || d.Scenario == "sandbox" || d.ScenarioResult != "" {
		return
	}
	cur, goal, _ := DivineScenarioProgress(e, d)
	if goal > 0 && cur >= goal {
		d.ScenarioResult = "won"
		d.ScenarioEndDay = e.Time
		d.ScenarioDismissed = false
		title, text := DivineScenarioResultInfo(d.Scenario, "won")
		e.addChronicle("Божественный сценарий исполнен: " + title + " — " + text)
		e.addWorldNews("Жёлтая газета: " + title)
		return
	}
	if e.Time > DivineScenarioDeadline {
		d.ScenarioResult = "lost"
		d.ScenarioEndDay = e.Time
		d.ScenarioDismissed = false
		title, text := DivineScenarioResultInfo(d.Scenario, "lost")
		e.addChronicle("Божественный сценарий провален: " + title + " — " + text)
		e.addWorldNews("Жёлтая газета: " + title)
	}
}

// DisableGodMode выключает режим бога (для тестов/сброса).
func (e *Engine) DisableGodMode() {
	if e == nil {
		return
	}
	e.GodMode = false
	e.Divine = nil
	if e.PlayerCountry == GodCountryID {
		e.PlayerCountry = ""
	}
}

// DivineWrathPenalty — множитель дохода веры при ропоте смертных.
func DivineWrathPenalty(wrath float64) float64 {
	if wrath <= 40 {
		return 1
	}
	return 1 - 0.4*math.Min(1, (wrath-40)/60)
}

// DivineWrathTitle — словесное описание настроения смертных по шкале ропота.
func DivineWrathTitle(wrath float64) string {
	switch {
	case wrath < 25:
		return "Смертные довольны"
	case wrath < 50:
		return "Смертные ворчат"
	case wrath < 75:
		return "Смертные ропщут"
	case wrath < 95:
		return "Смертные бунтуют"
	default:
		return "Богохульная неделя"
	}
}

// DivineRankPerk — бонус текущего ранга (для интерфейса и справки).
func DivineRankPerk(rank int) string {
	switch {
	case rank >= 4:
		return "Абсолют: доход веры +15%, кулдаун метеора вдвое меньше, доступны финалы"
	case rank == 3:
		return "Творец: доход веры +10%"
	case rank == 2:
		return "Божок: +1 слот молитв (всего 4)"
	case rank == 1:
		return "Дух: кулдауны всех сил −10%"
	default:
		return "Искра: базовые силы и 3 слота молитв"
	}
}

// DivineNextRankPerk — что даст следующий ранг (пусто на «Абсолюте»).
func DivineNextRankPerk(rank int) string {
	if rank >= len(DivineRankThresholds)-1 {
		return ""
	}
	return DivineRankPerk(rank + 1)
}

// DivineFaithPerDay — сколько веры приносит мир за день.
func (e *Engine) DivineFaithPerDay() float64 {
	if e == nil || e.Divine == nil {
		return 0
	}
	d := e.Divine
	deity := LookupDeity(d.Deity)
	pop := 0
	for _, c := range e.Countries {
		if c != nil {
			pop += c.Population
		}
	}
	base := 1.5 + float64(pop)/35000.0
	pietyWeight := 0.6
	if deity.ID == "ancient" {
		// «Древние культы»: благочестие даёт вдвое больший вклад в веру.
		pietyWeight = 1.2
	}
	pietyBonus := 0.0
	keeps := 0
	for id, c := range e.Countries {
		if c != nil {
			pietyBonus += d.Piety[id] / 100.0 * pietyWeight
			keeps += len(c.MedievalKeeps)
		}
	}
	if d.ChosenCountryID != "" {
		if cc := e.Countries[d.ChosenCountryID]; cc != nil {
			// 0.28: благочестие избранного народа ценится в 1,8 раза сильнее.
			pietyBonus += d.Piety[d.ChosenCountryID] / 100.0 * 0.8
		}
	}
	wonders := 0
	holy := 0
	if e.World != nil {
		for _, t := range e.World.Tiles {
			if t != nil && t.Wonder != "" {
				wonders++
			}
			if t != nil && t.DivineHoly {
				holy++
			}
		}
	}
	total := base + pietyBonus + float64(wonders)*0.3 + float64(keeps)*0.15 + float64(holy)*0.2
	if rank := d.Rank(); rank >= 4 {
		total *= 1.15
	} else if rank >= 3 {
		total *= 1.10
	}
	total *= DivineWrathPenalty(d.Wrath)
	total *= deity.FaithMult
	// 0.28: соперник забирает часть веры, а «Тихий Жнец» получает +10% при высоком ропоте.
	total *= 1 - clampFloat(d.RivalFavor, 0, 100)/250.0
	if deity.ID == "death" && d.Wrath >= 40 {
		total *= 1.10
	}
	if deity.ID == "chaos" {
		// «Косые весы»: дневной доход случайно колеблется в пределах ±25%.
		h := stableHash("divine-chaos-faith", fmt.Sprintf("%d", e.Time))
		total *= 0.75 + float64(h%51)/100.0
	}
	return math.Round(total*100) / 100
}

// DivineCooldown — эффективный кулдаун силы с учётом ранга и пассивок.
func (e *Engine) DivineCooldown(def DivinePowerDef) int {
	cd := def.Cooldown
	if cd <= 0 {
		return 0
	}
	rank := 0
	if e != nil && e.Divine != nil {
		rank = e.Divine.Rank()
	}
	if rank >= 1 {
		cd = cd * 9 / 10
		if cd < 1 {
			cd = 1
		}
	}
	if rank >= 4 && def.ID == "meteor" {
		cd /= 2
		if cd < 1 {
			cd = 1
		}
	}
	return cd
}

// DivinePrayerSlots — сколько молитв может ждать ответа одновременно.
func (e *Engine) DivinePrayerSlots() int {
	slots := DivineBasePrayers
	if e != nil && e.Divine != nil && e.Divine.Rank() >= 2 {
		slots++
	}
	return slots
}

// DivinePowerCost — эффективная цена силы с учётом личности бога.
func (e *Engine) DivinePowerCost(def DivinePowerDef) float64 {
	deity := LookupDeity("")
	if e != nil && e.Divine != nil {
		deity = LookupDeity(e.Divine.Deity)
	}
	cost := def.Cost * deity.costMult(def.Category)
	if def.Category == "final" {
		cost = def.Cost
	}
	return math.Round(cost)
}

func divineTargetInfo(e *Engine, def DivinePowerDef, q, r int) (*Country, *Tile, string) {
	if e == nil || e.World == nil {
		return nil, nil, "мир ещё не создан"
	}
	tile := e.World.TileAt(q, r)
	switch def.Target {
	case "world":
		return nil, nil, ""
	case "tile":
		if tile == nil || tile.Terrain == TerrainSea {
			return nil, nil, "выберите гекс суши на карте"
		}
		return nil, tile, ""
	case "country":
		if tile == nil || tile.Owner == "" {
			return nil, nil, "выберите гекс страны на карте — она станет целью"
		}
		c := e.Countries[tile.Owner]
		if c == nil {
			return nil, nil, "на выбранном гексе нет страны"
		}
		if def.ID == "tribe_call" && len(e.adjacentTribeTiles(c.ID)) == 0 {
			return nil, tile, "у этой страны нет соседних племён"
		}
		return c, tile, ""
	default:
		return nil, tile, "неизвестная цель силы"
	}
}

// DivinePowerAvailable проверяет, можно ли сотворить силу сейчас.
// Возвращает эффективную цену и причину отказа (пустая строка — можно).
func (e *Engine) DivinePowerAvailable(powerID string, q, r int) (float64, string) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return 0, "режим бога не активен"
	}
	def, ok := LookupDivinePower(powerID)
	if !ok {
		return 0, fmt.Sprintf("неизвестная сила %q", powerID)
	}
	d := e.Divine
	if d.Ending != "" {
		return 0, "финал уже состоялся — закройте его и продолжайте песочницу"
	}
	if left := d.Cooldowns[def.ID]; left > 0 {
		return 0, fmt.Sprintf("сила восстанавливается: ещё %d дн.", left)
	}
	if rank := d.Rank(); rank < def.UnlockRank {
		return 0, fmt.Sprintf("откроется на ранге «%s»", DivineRankTitle(def.UnlockRank))
	}
	cost := e.DivinePowerCostFor(def, q, r)
	if d.Faith+1e-9 < cost {
		return cost, fmt.Sprintf("не хватает веры: нужно %.0f, есть %.0f", cost, d.Faith)
	}
	var targetTile *Tile
	if e.World != nil {
		targetTile = e.World.TileAt(q, r)
	}
	if def.ID == "create_people" {
		if reason := e.creatorCreatePeopleAvailable(targetTile); reason != "" {
			return cost, reason
		}
	}
	if def.ID == "consecrate" {
		if reason := e.creatorConsecrateAvailable(targetTile); reason != "" {
			return cost, reason
		}
	}
	if _, _, reason := divineTargetInfo(e, def, q, r); reason != "" {
		return cost, reason
	}
	return cost, ""
}

func (e *Engine) addPiety(countryID string, delta float64) float64 {
	if e == nil || e.Divine == nil {
		return 0
	}
	if e.Divine.Piety == nil {
		e.Divine.Piety = map[string]float64{}
	}
	cur := e.Divine.Piety[countryID]
	next := clampFloat(cur+delta, 0, 100)
	e.Divine.Piety[countryID] = next
	return next
}

// addDivinePiety начисляет благочестие с учётом пассивок божества:
// Громовержец вдвое смягчает штрафы кар, Древний — на 20%.
func (e *Engine) addDivinePiety(c *Country, delta float64) float64 {
	if c == nil || e == nil || e.Divine == nil {
		return 0
	}
	if delta < 0 {
		switch e.Divine.Deity {
		case "thunderer":
			delta *= 0.5
		case "ancient":
			delta *= 0.8
		case "death":
			delta *= 0.7
		}
	}
	return e.addPiety(c.ID, delta)
}

var divineWrathDeltas = map[string]float64{
	"harvest": -3, "rain": -4, "heal": -8, "inspiration": -2,
	"golden_goose": -3, "prophet": -6, "whisper": -5, "tribe_call": -2,
	"arms": 0, "meteor": 10, "flood": 15, "locusts": 12, "eclipse": 8, "plague": 18,
	"create_people": -10, "consecrate": -5,
}

// divineWrathDelta — насколько сила поднимает (или опускает) ропот смертных.
func (e *Engine) divineWrathDelta(def DivinePowerDef) float64 {
	delta := divineWrathDeltas[def.ID]
	if delta > 0 && e != nil && e.Divine != nil {
		switch e.Divine.Deity {
		case "thunderer":
			// «Страх божий»: кары Громовержца возмущают смертных на 25% меньше.
			delta *= 0.75
		case "death":
			// «Память о вечном»: ропот от кар ×0,8.
			delta *= 0.8
		}
	}
	return delta
}

// CastDivinePower применяет силу бога к выбранному гексу (q,r; для мировых
// сил координаты игнорируются). Возвращает текст деяния для интерфейса.
func (e *Engine) CastDivinePower(powerID string, q, r int) (string, error) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return "", errors.New("режим бога не активен")
	}
	def, ok := LookupDivinePower(powerID)
	if !ok {
		return "", fmt.Errorf("неизвестная божественная сила %q", powerID)
	}
	cost, reason := e.DivinePowerAvailable(powerID, q, r)
	if reason != "" {
		return "", errors.New(reason)
	}
	c, tile, _ := divineTargetInfo(e, def, q, r)
	d := e.Divine
	d.Faith -= cost
	if d.Faith < 0 {
		d.Faith = 0
	}
	msg, err := e.applyDivinePower(def, c, tile)
	if err != nil {
		d.Faith += cost
		return "", err
	}
	d.MiraclesCast++
	// 0.38: благословения, пока аватар рядом, дают +1 благочестия.
	if def.Category == "blessing" && c != nil && d.AvatarActive && d.AvatarCountryID == c.ID {
		d.AvatarMiracles++
		e.addPiety(c.ID, 1)
		msg += " Аватар рядом: благочестие +1."
	}
	if d.UsedPowers == nil {
		d.UsedPowers = map[string]bool{}
	}
	d.UsedPowers[def.ID] = true
	if d.PowerCasts == nil {
		d.PowerCasts = map[string]int{}
	}
	d.PowerCasts[def.ID]++
	if def.Category == "wrath" {
		d.CursesCast++
	}
	if cd := e.DivineCooldown(def); cd > 0 {
		if d.Cooldowns == nil {
			d.Cooldowns = map[string]int{}
		}
		d.Cooldowns[def.ID] = cd
	}
	// Великий Гусь: каждое благословение даёт +2 благочестия.
	if d.Deity == "great_goose" && def.Category == "blessing" && c != nil {
		e.addPiety(c.ID, 2)
		msg += " Гусиная благодать: благочестие +2."
	}
	// 0.28: благословение избранного народа даёт +1 благочестия.
	if def.Category == "blessing" && c != nil && d.ChosenCountryID == c.ID {
		e.addPiety(c.ID, 1)
		msg += " Избранный народ: благочестие +1."
	}
	// Ропот смертных: кары и бедствия поднимают его, благословения — опускают.
	if def.Category != "final" {
		oldWrath := d.Wrath
		d.Wrath = clampFloat(d.Wrath+e.divineWrathDelta(def), 0, 100)
		if r := int(math.Round(d.Wrath)); r > d.WrathPeak {
			d.WrathPeak = r
		}
		if oldWrath < 80 && d.Wrath >= 80 {
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: ропот смертных достиг %.0f — в храмах всё громче шепчутся о небесных порядках", d.Wrath))
		}
		if oldWrath < 100 && d.Wrath >= 100 {
			e.addWorldNews("Жёлтая газета: БОГОХУЛЬНАЯ НЕДЕЛЯ! Смертные открыто бранят небеса, а вера тает на глазах")
		}
	}
	// Бог случайностей: после чуда случается маленькая случайность.
	if d.Deity == "chaos" && def.Category != "final" {
		switch e.randIntn(3) {
		case 0:
			refund := math.Round(cost * 0.25)
			d.Faith += refund
			msg += fmt.Sprintf(" Случайность улыбнулась: +%.0f веры.", refund)
		case 1:
			if c != nil {
				c.LaughPoints += 4
				msg += " Случайность хихикнула: +4 смеха стране " + c.Name + "."
			} else {
				msg += " Случайность хихикнула."
			}
		default:
			msg += " Случайность просто пожала плечами."
		}
	}
	act := DivineAct{Day: e.Time, PowerID: def.ID, Title: def.Title, Text: msg}
	d.History = append(d.History, act)
	if len(d.History) > DivineMaxHistory {
		d.History = append([]DivineAct(nil), d.History[len(d.History)-DivineMaxHistory:]...)
	}
	e.addChronicle("Божественное деяние: " + msg)
	e.addWorldNews("Жёлтая газета: " + msg)
	e.updateDivineCommandments()
	e.updateDivineFeats()
	e.updateDivineScenario()
	return msg, nil
}

func (e *Engine) applyDivinePower(def DivinePowerDef, c *Country, tile *Tile) (string, error) {
	switch def.ID {
	case "create_people":
		return e.applyCreatePeople(tile)
	case "consecrate":
		return e.applyConsecrate(tile)
	case "harvest":
		amt := math.Round(60 + float64(c.Population)/400)
		addResource(c, "wheat", amt)
		e.applyLoyaltyShift(c, map[string]float64{"peasants": 4}, 1)
		e.addDivinePiety(c, 8)
		return fmt.Sprintf("Хлеб насущный: страна %s получила %.0f пшеницы, крестьяне довольны, благочестие +8", c.Name, amt), nil
	case "rain":
		wheatAmt := 40.0
		if e.Divine != nil && e.Divine.Deity == "sea" {
			// «Щедрые дары» Морского Владыки: дождь приносит больше пшеницы.
			wheatAmt = 55
		}
		addResource(c, "wheat", wheatAmt)
		add := c.Population / 50
		if add < 1 {
			add = 1
		}
		c.Population += add
		e.applyLoyaltyShift(c, map[string]float64{"peasants": 3, "workers": 3}, 1)
		e.addDivinePiety(c, 6)
		return fmt.Sprintf("Благодатный дождь напоил поля страны %s: +%.0f пшеницы, +%d жителей, благочестие +6", c.Name, wheatAmt, add), nil
	case "inspiration":
		if tech, ok := LookupTech(c.Research); ok && c.Research != "" && tech.Cost > 0 {
			c.ResearchPoints += tech.Cost * 0.35
		} else {
			c.InventionPoints += 15
		}
		c.LaughPoints += 6
		e.addDivinePiety(c, 6)
		return fmt.Sprintf("Гусиное вдохновение посетило страну %s: учёные в восторге, +6 смеха, благочестие +6", c.Name), nil
	case "golden_goose":
		c.Treasury += 120
		c.LaughPoints += 10
		e.addDivinePiety(c, 7)
		return fmt.Sprintf("Золотой гусь снёс в казну страны %s 120 золота и +10 смеха, благочестие +7", c.Name), nil
	case "heal":
		c.Crises = nil
		plagueCured := false
		if c.PlagueActive {
			// 0.24: «Исцеление» изгоняет и средневековую Чёрную смерть.
			c.PlagueActive = false
			c.PlagueSeen = true
			c.PlagueDays = 0
			c.PlagueQuarantine = 0
			e.Divine.PlaguesHealed++
			plagueCured = true
		}
		add := c.Population / 50
		if add < 1 {
			add = 1
		}
		c.Population += add
		e.applyLoyaltyShift(c, allEstatesShift(5), 1)
		c.LaughPoints += 3
		e.addDivinePiety(c, 10)
		if plagueCured {
			return fmt.Sprintf("Исцеление: страна %s избавлена от кризисов и Чёрной смерти, +%d жителей, сословия довольны, благочестие +10", c.Name, add), nil
		}
		return fmt.Sprintf("Исцеление: страна %s избавлена от кризисов, +%d жителей, сословия довольны, благочестие +10", c.Name, add), nil
	case "prophet":
		e.addLandmark(c, "Святыня Божественной канцелярии")
		if c.DynastyReady {
			e.addLegitimacy(c, 8)
		}
		e.applyLoyaltyShift(c, allEstatesShift(3), 1)
		c.LaughPoints += 10
		e.addDivinePiety(c, 20)
		return fmt.Sprintf("Пророк пришёл в страну %s: святыня, +8 легитимности, +3 лояльности сословий, +10 смеха, благочестие +20", c.Name), nil
	case "whisper":
		ended := 0
		for _, w := range append([]*WarState(nil), e.Wars...) {
			if w.Attacker == c.ID || w.Defender == c.ID {
				e.makePeaceInternal(w)
				ended++
			}
		}
		for _, oid := range e.CountryIDs() {
			if oid != c.ID {
				e.ChangeRelations(c.ID, oid, 15)
			}
		}
		if ended > 0 {
			e.Divine.WarsEnded++
		}
		c.LaughPoints += 4
		e.addDivinePiety(c, 5)
		if ended > 0 {
			return fmt.Sprintf("Шёпот в ухо королю страны %s: войны окончены (%d), отношения с соседями +15, благочестие +5", c.Name, ended), nil
		}
		return fmt.Sprintf("Шёпот в ухо королю страны %s: отношения с соседями +15, +4 смеха, благочестие +5", c.Name), nil
	case "arms":
		count := 0
		for _, a := range e.CountryArmies(c.ID) {
			a.Morale = 100
			a.Strength *= 1.15
			if a.Strength > a.MaxStrength {
				a.MaxStrength = a.Strength
			}
			count++
		}
		c.Aggression = clampRange(c.Aggression+15, 0, 100)
		c.LaughPoints += 4
		e.addDivinePiety(c, 4)
		return fmt.Sprintf("Благословение оружия страны %s: %d полков усилены на 15%%, боевой дух 100, благочестие +4", c.Name, count), nil
	case "tribe_call":
		boosted := 0
		for _, t := range e.adjacentTribeTiles(c.ID) {
			if boosted >= 3 {
				break
			}
			tr := t.Tribe
			if tr == nil {
				continue
			}
			if tr.Attitude == nil {
				tr.Attitude = map[string]int{}
			}
			tr.Attitude[c.ID] = clampRange(tr.Attitude[c.ID]+25, MinAttitude, MaxAttitude)
			if tr.Trade == nil {
				tr.Trade = map[string]bool{}
			}
			tr.Trade[c.ID] = true
			boosted++
		}
		c.LaughPoints += 5
		e.addDivinePiety(c, 5)
		return fmt.Sprintf("Племенной зов у страны %s: племён призвано %d, отношение +25, торговля открыта, благочестие +5", c.Name, boosted), nil
	case "locusts":
		qty := resourceQuantity(c, "wheat")
		loss := math.Round(qty*0.5*10) / 10
		if loss < 1 && qty > 0 {
			loss = qty
		}
		spendResource(c, "wheat", loss)
		e.applyLoyaltyShift(c, map[string]float64{"peasants": -8}, 1)
		c.LaughPoints += 6
		e.addDivinePiety(c, -12)
		return fmt.Sprintf("Саранча обрушилась на страну %s: съедено %.0f пшеницы, крестьяне в ярости, благочестие −12", c.Name, loss), nil
	case "eclipse":
		e.applyLoyaltyShift(c, allEstatesShift(-4), 1)
		c.LaughPoints += 5
		e.addDivinePiety(c, -8)
		return fmt.Sprintf("Затмение накрыло страну %s: сословия унылы (−4), +5 смеха, благочестие −8", c.Name), nil
	case "meteor":
		removed := ""
		if len(tile.Buildings) > 0 {
			removed = tile.Buildings[len(tile.Buildings)-1]
			tile.Buildings = tile.Buildings[:len(tile.Buildings)-1]
		}
		loss := tile.Population / 4
		if loss < 1 && tile.Population > 0 {
			loss = tile.Population
		}
		tile.Population -= loss
		if tile.Owner != "" {
			if c == nil {
				c = e.Countries[tile.Owner]
			}
			if c != nil {
				c.Population -= maxInt(1, c.Population/33)
				if c.Population < 1 {
					c.Population = 1
				}
				c.LaughPoints += 6
				e.addDivinePiety(c, -10)
			}
		}
		if tile.Landmark == "" {
			tile.Landmark = "Кратер Гусиного метеора"
		}
		buildingText := "постройки не было"
		if removed != "" {
			buildingText = "разрушена постройка «" + removed + "»"
		}
		return fmt.Sprintf("Гусиный метеор ударил в гекс (%d;%d): −%d жителей, %s, паника и смех", tile.Q, tile.R, loss, buildingText), nil
	case "flood":
		loss := c.Population / 25
		if loss < 1 {
			loss = 1
		}
		c.Population -= loss
		c.Treasury *= 0.9
		washed := 0
		for _, t := range e.World.TilesByOwner(c.ID) {
			if washed >= 4 {
				break
			}
			if len(t.Buildings) > 0 {
				t.Buildings = t.Buildings[:len(t.Buildings)-1]
				washed++
			}
		}
		e.applyLoyaltyShift(c, allEstatesShift(-3), 1)
		c.LaughPoints += 8
		e.addDivinePiety(c, -12)
		return fmt.Sprintf("Гусевой потоп обрушился на страну %s: −%d жителей, −10%% казны, смыто построек: %d, благочестие −12", c.Name, loss, washed), nil
	case "plague":
		loss := c.Population * 6 / 100
		if loss < 1 {
			loss = 1
		}
		c.Population -= loss
		if !hasActiveCrisis(c, "epidemic") {
			e.startCrisis(c, "epidemic", 5)
		}
		e.applyLoyaltyShift(c, allEstatesShift(-5), 1)
		c.LaughPoints += 7
		e.addDivinePiety(c, -15)
		medievalPlague := false
		if c.MedievalReady && c.Era == EraMedieval {
			if !c.PlagueActive {
				// 0.24: кара запускает настоящую средневековую Чёрную смерть.
				c.PlagueActive = true
				c.PlagueDays = 0
				c.PlagueQuarantine = 0
				c.PlagueQuarantined = false
				c.PlagueSeen = false
				medievalPlague = true
			}
		}
		if medievalPlague {
			return fmt.Sprintf("Гусиная чума пришла в страну %s: −%d жителей, эпидемия, сословия в панике, благочестие −15. В стране начинается Чёрная смерть!", c.Name, loss), nil
		}
		return fmt.Sprintf("Гусиная чума пришла в страну %s: −%d жителей, эпидемия, сословия в панике, благочестие −15", c.Name, loss), nil
	case "dispute":
		rival := LookupDeity(e.Divine.RivalDeity)
		old := e.Divine.RivalFavor
		e.Divine.RivalFavor = clampFloat(e.Divine.RivalFavor-25, 0, 100)
		bonus := ""
		if e.Divine.RivalFavor <= 10 && old > 10 {
			e.Divine.Faith += 40
			e.Divine.FaithEarned += 40
			bonus = " Смертные массово переходят под ваше крыло: +40 веры."
		}
		if e.Divine.RivalChampionCountryID != "" {
			if extra := e.exposeChampion(c, "Божественный диспут"); extra != "" {
				bonus += " " + extra
			}
		}
		return fmt.Sprintf("Божественный диспут: небеса схлестнулись в споре, соперник «%s» теряет влияние (было %.0f, стало %.0f).%s", rival.Title, old, e.Divine.RivalFavor, bonus), nil
	case "golden_age":
		for _, w := range append([]*WarState(nil), e.Wars...) {
			e.makePeaceInternal(w)
		}
		for _, id := range e.CountryIDs() {
			cc := e.Countries[id]
			if cc == nil {
				continue
			}
			addResource(cc, "wheat", 200)
			cc.Treasury += 100
			cc.LaughPoints += 30
			e.applyLoyaltyShift(cc, allEstatesShift(15), 1)
			e.addDivinePiety(cc, 15)
			// 0.24: Золотой век изгоняет Чёрную смерть и кризисы.
			if cc.PlagueActive {
				cc.PlagueActive = false
				cc.PlagueSeen = true
				cc.PlagueDays = 0
				cc.PlagueQuarantine = 0
			}
			cc.Crises = nil
		}
		e.Divine.Ending = "golden_age"
		e.Divine.EndingDay = e.Time
		e.Divine.Wrath = 0
		e.Divine.RivalFavor = clampFloat(e.Divine.RivalFavor-15, 0, 100)
		e.clearAvatarOnEnding()
		e.divineMarkEnding("golden_age")
		msg := "Золотой век объявлен: войны окончены, Чёрная смерть изгнана, все страны получили хлеб, золото и смех, а благочестие выросло до небес!"
		e.addChronicle("Божественное деяние: " + msg)
		return msg, nil
	case "apocalypse":
		for _, id := range e.CountryIDs() {
			cc := e.Countries[id]
			if cc == nil {
				continue
			}
			cc.Population = int(float64(cc.Population) * 0.7)
			if cc.Population < 1 {
				cc.Population = 1
			}
			cc.Treasury *= 0.5
			e.applyLoyaltyShift(cc, allEstatesShift(-10), 1)
			cc.LaughPoints += 100
			e.addDivinePiety(cc, -20)
			for _, t := range e.World.TilesByOwner(cc.ID) {
				if len(t.Buildings) > 0 {
					t.Buildings = t.Buildings[:len(t.Buildings)-1]
				}
			}
			// 0.24: Конец света рушит последнюю твердыню каждой страны.
			if len(cc.MedievalKeeps) > 0 {
				cc.MedievalKeeps = cc.MedievalKeeps[:len(cc.MedievalKeeps)-1]
			}
		}
		e.Divine.Ending = "apocalypse"
		e.Divine.EndingDay = e.Time
		e.Divine.Wrath = 100
		if e.Divine.WrathPeak < 100 {
			e.Divine.WrathPeak = 100
		}
		e.clearAvatarOnEnding()
		e.divineMarkEnding("apocalypse")
		msg := "Конец света состоялся: население сократилось на треть, постройки пали, твердыни рассыпались в прах, а гуси почему-то целы и очень довольны!"
		e.addChronicle("Божественное деяние: " + msg)
		return msg, nil
	default:
		return "", fmt.Errorf("у силы %q пока нет эффекта", def.ID)
	}
}

// DismissDivineEnding закрывает финальный экран, оставляя бога в песочнице.
func (e *Engine) DismissDivineEnding() {
	if e == nil || e.Divine == nil {
		return
	}
	e.Divine.Ending = ""
	e.Divine.EndingDay = 0
}

func (e *Engine) divineMarkEnding(ending string) {
	if e == nil || e.Divine == nil || ending == "" {
		return
	}
	if !containsString(e.Divine.EndingsSeen, ending) {
		e.Divine.EndingsSeen = append(e.Divine.EndingsSeen, ending)
	}
}

// ---------- Молитвы смертных (0.25) ----------

type divinePrayerKind struct {
	Need    string
	PowerID string
	Title   string
	Text    string // формат: %s — страна; для vengeance второй %s — враг
	Flavor  string
	Reward  float64
	Penalty float64
}

var divinePrayerKinds = map[string]divinePrayerKind{
	"harvest": {
		Need: "harvest", PowerID: "harvest", Title: "Хлеба насущного!",
		Text:   "В стране %s не хватает хлеба: амбары пусты, а гуси уже посматривают на соседские поля.",
		Flavor: "«Пошли нам хлеба, и мы обещаем не гоготать до следующей ярмарки».",
		Reward: 15, Penalty: 4,
	},
	"rain": {
		Need: "rain", PowerID: "rain", Title: "Дождя!",
		Text:   "Поля страны %s изнывают от суши: крестьяне молятся о дожде, а колодцы — о выходном.",
		Flavor: "«Пусть дождь пойдёт хотя бы над нашими полями, а не над соседями».",
		Reward: 12, Penalty: 3,
	},
	"heal": {
		Need: "heal", PowerID: "heal", Title: "Исцеления!",
		Text:   "Страна %s стонет от мора и хворей: врачи в клювах, гуси в трауре, народ просит чуда.",
		Flavor: "«Исцели нас, и мы поставим тебе свечку. Или две, если поможет».",
		Reward: 25, Penalty: 6,
	},
	"inspiration": {
		Need: "inspiration", PowerID: "inspiration", Title: "Мудрости!",
		Text:   "Учёные страны %s застряли в тупике и просят знамения (желательно с формулами).",
		Flavor: "«Пошли нам гениальную мысль. Мы уже подготовили чистый пергамент».",
		Reward: 18, Penalty: 4,
	},
	"whisper": {
		Need: "whisper", PowerID: "whisper", Title: "Мира!",
		Text:   "Страна %s устала от войны: солдаты хотят домой, купцы — на ярмарку, а матери — тишины.",
		Flavor: "«Шепни королю, что пора мириться. Он иногда слушает».",
		Reward: 30, Penalty: 6,
	},
	"golden_goose": {
		Need: "golden_goose", PowerID: "golden_goose", Title: "Золота!",
		Text:   "Казна страны %s пуста: чиновники считают мышей, а мыши — чиновников.",
		Flavor: "«Золотой гусь, залети к нам хотя бы на огонёк».",
		Reward: 15, Penalty: 4,
	},
	"prophet": {
		Need: "prophet", PowerID: "prophet", Title: "Пророка!",
		Text:   "В стране %s шатается трон: подданные сомневаются в правителе, а правитель — в подданных.",
		Flavor: "«Пришли нам пророка с убедительной речью и безупречной репутацией».",
		Reward: 30, Penalty: 5,
	},
	"vengeance": {
		Need: "vengeance", PowerID: "eclipse", Title: "Покарай врага!",
		Text:   "Страна %s просит покарать врага — страну %s — и не стесняется в выражениях.",
		Flavor: "«Затми им солнце! Или хотя бы настроение».",
		Reward: 18, Penalty: 4,
	},
}

var divinePrayerOrder = []string{"heal", "harvest", "rain", "whisper", "inspiration", "golden_goose", "prophet", "vengeance"}

func (e *Engine) divinePrayerTile(c *Country) *Tile {
	if e == nil || c == nil {
		return nil
	}
	if e.World != nil {
		if cap := e.CapitalTile(c); cap != nil && cap.Owner == c.ID {
			return cap
		}
		for _, t := range e.ownedLandTiles(c) {
			if t != nil && t.Owner == c.ID {
				return t
			}
		}
	}
	return nil
}

func (e *Engine) divinePrayerEnemy(c *Country) *Country {
	if e == nil || c == nil {
		return nil
	}
	for _, id := range e.CountryIDs() {
		if id == c.ID {
			continue
		}
		if e.IsAtWar(c.ID, id) {
			if other := e.Countries[id]; other != nil {
				return other
			}
		}
	}
	return nil
}

// divinePrayerCheck проверяет, актуальна ли нужда страны для молитвы need,
// и возвращает гекс-цель (и имя врага для мести).
func (e *Engine) divinePrayerCheck(c *Country, need string) (q, r int, enemy *Country, ok bool) {
	if c == nil {
		return 0, 0, nil, false
	}
	tile := e.divinePrayerTile(c)
	if tile == nil {
		return 0, 0, nil, false
	}
	switch need {
	case "heal":
		if !c.PlagueActive && len(c.Crises) == 0 {
			return 0, 0, nil, false
		}
		return tile.Q, tile.R, nil, true
	case "harvest":
		if resourceQuantity(c, "wheat") >= 60 {
			return 0, 0, nil, false
		}
		return tile.Q, tile.R, nil, true
	case "rain":
		if resourceQuantity(c, "wheat") >= 110 {
			return 0, 0, nil, false
		}
		return tile.Q, tile.R, nil, true
	case "inspiration":
		if c.Population < 1500 {
			return 0, 0, nil, false
		}
		return tile.Q, tile.R, nil, true
	case "whisper":
		if e.divinePrayerEnemy(c) == nil {
			return 0, 0, nil, false
		}
		return tile.Q, tile.R, nil, true
	case "golden_goose":
		if c.Treasury >= 20 {
			return 0, 0, nil, false
		}
		return tile.Q, tile.R, nil, true
	case "prophet":
		if !c.DynastyReady || c.Ruler == nil || c.Ruler.Legitimacy >= 55 {
			return 0, 0, nil, false
		}
		return tile.Q, tile.R, nil, true
	case "vengeance":
		enemy = e.divinePrayerEnemy(c)
		if enemy == nil {
			return 0, 0, nil, false
		}
		et := e.divinePrayerTile(enemy)
		if et == nil {
			return 0, 0, nil, false
		}
		return et.Q, et.R, enemy, true
	}
	return 0, 0, nil, false
}

// generateDivinePrayers наполняет свободные слоты молитв прошениями смертных.
func (e *Engine) generateDivinePrayers() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	slots := e.DivinePrayerSlots()
	if len(d.Prayers) >= slots {
		return
	}
	ids := e.CountryIDs()
	if len(ids) == 0 {
		return
	}
	used := map[string]bool{}
	for _, p := range d.Prayers {
		used[p.CountryID+"|"+p.Need] = true
	}
	offset := int(stableHash("divine-prayers", fmt.Sprintf("%d", e.Time)) % uint32(len(ids)))
	for k := 0; k < len(ids) && len(d.Prayers) < slots; k++ {
		id := ids[(offset+k)%len(ids)]
		c := e.Countries[id]
		if c == nil {
			continue
		}
		needOffset := int(stableHash(id, "divine-prayer-need", fmt.Sprintf("%d", e.Time)) % uint32(len(divinePrayerOrder)))
		for j := 0; j < len(divinePrayerOrder); j++ {
			need := divinePrayerOrder[(needOffset+j)%len(divinePrayerOrder)]
			if used[id+"|"+need] {
				continue
			}
			q, r, enemy, ok := e.divinePrayerCheck(c, need)
			if !ok {
				continue
			}
			kind := divinePrayerKinds[need]
			text := fmt.Sprintf(kind.Text, c.Name)
			targetName := ""
			targetCountryID := ""
			if enemy != nil {
				targetName = enemy.Name
				targetCountryID = enemy.ID
				text = fmt.Sprintf(kind.Text, c.Name, enemy.Name)
			}
			p := DivinePrayer{
				ID:              fmt.Sprintf("prayer-%d-%d", e.Time, k),
				CountryID:       c.ID,
				CountryName:     c.Name,
				TargetCountryID: targetCountryID,
				TargetName:      targetName,
				Need:            need,
				PowerID:         kind.PowerID,
				Title:           kind.Title,
				Text:            text,
				Flavor:          kind.Flavor,
				Q:               q,
				R:               r,
				CreatedDay:      e.Time,
				ExpiresDay:      e.Time + DivinePrayerTTL,
				RewardFaith:     kind.Reward,
				PenaltyPiety:    kind.Penalty,
			}
			d.Prayers = append(d.Prayers, p)
			used[id+"|"+need] = true
			e.addChronicle(fmt.Sprintf("Молитва смертных: страна %s просит «%s»", c.Name, kind.Title))
			break
		}
	}
}

// removeDivinePrayer удаляет молитву по ID, возвращая её индекс или -1.
func (e *Engine) removeDivinePrayer(id string) int {
	if e == nil || e.Divine == nil {
		return -1
	}
	for i, p := range e.Divine.Prayers {
		if p.ID == id {
			e.Divine.Prayers = append(e.Divine.Prayers[:i], e.Divine.Prayers[i+1:]...)
			return i
		}
	}
	return -1
}

// expireDivinePrayers списывает просроченные молитвы и наказывает благочестие.
func (e *Engine) expireDivinePrayers() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	kept := d.Prayers[:0]
	for _, p := range d.Prayers {
		if e.Time <= p.ExpiresDay {
			kept = append(kept, p)
			continue
		}
		d.PrayersIgnored++
		if c := e.Countries[p.CountryID]; c != nil {
			e.addPiety(c.ID, -p.PenaltyPiety)
			e.addChronicle(fmt.Sprintf("Молитва страны %s осталась без ответа: «%s» — благочестие −%.0f", c.Name, p.Title, p.PenaltyPiety))
		}
	}
	d.Prayers = kept
}

// refreshDivinePrayerTarget пересчитывает актуальную цель молитвы.
func (e *Engine) refreshDivinePrayerTarget(p *DivinePrayer) (q, r int, err error) {
	if e == nil || p == nil {
		return 0, 0, errors.New("молитва не найдена")
	}
	c := e.Countries[p.CountryID]
	if c == nil {
		return 0, 0, errors.New("страна-проситель исчезла с карты")
	}
	if p.PowerID == "eclipse" && p.TargetCountryID != "" {
		enemy := e.Countries[p.TargetCountryID]
		if enemy == nil {
			return 0, 0, errors.New("враг уже исчез с карты — прошение устарело")
		}
		tile := e.divinePrayerTile(enemy)
		if tile == nil {
			return 0, 0, errors.New("у врага не осталось земли — прошение устарело")
		}
		return tile.Q, tile.R, nil
	}
	tile := e.divinePrayerTile(c)
	if tile == nil {
		return 0, 0, errors.New("у страны не осталось земли — прошение устарело")
	}
	return tile.Q, tile.R, nil
}

// DivinePrayerAvailable проверяет, можно ли сейчас ответить на молитву.
// Возвращает саму молитву, силу и причину отказа (пустая строка — можно).
func (e *Engine) DivinePrayerAvailable(id string) (DivinePrayer, DivinePowerDef, int, int, string) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return DivinePrayer{}, DivinePowerDef{}, 0, 0, "режим бога не активен"
	}
	for _, p := range e.Divine.Prayers {
		if p.ID != id {
			continue
		}
		def, ok := LookupDivinePower(p.PowerID)
		if !ok {
			return p, DivinePowerDef{}, 0, 0, "сила для молитвы неизвестна"
		}
		q, r, err := e.refreshDivinePrayerTarget(&p)
		if err != nil {
			return p, def, 0, 0, err.Error()
		}
		if _, reason := e.DivinePowerAvailable(def.ID, q, r); reason != "" {
			return p, def, q, r, reason
		}
		return p, def, q, r, ""
	}
	return DivinePrayer{}, DivinePowerDef{}, 0, 0, "молитва уже не ждёт ответа"
}

// AnswerDivinePrayer отвечает на молитву: применяет нужную силу к адресату,
// начисляет награду, снимает ропот и поднимает благочестие просителя.
func (e *Engine) AnswerDivinePrayer(id string) (string, error) {
	p, def, q, r, reason := e.DivinePrayerAvailable(id)
	if reason != "" {
		return "", errors.New(reason)
	}
	msg, err := e.CastDivinePower(def.ID, q, r)
	if err != nil {
		return "", err
	}
	e.removeDivinePrayer(id)
	d := e.Divine
	d.PrayersAnswered++
	reward := p.RewardFaith
	if d.Deity == "sea" {
		// 0.28: «Щедрые дары» Морского Владыки — награда за молитвы +25%.
		reward = math.Round(reward*1.25*10) / 10
	}
	d.Faith += reward
	d.FaithEarned += reward
	oldWrath := d.Wrath
	d.Wrath = clampFloat(d.Wrath-6, 0, 100)
	d.RivalFavor = clampFloat(d.RivalFavor-3, 0, 100)
	if c := e.Countries[p.CountryID]; c != nil {
		e.addDivinePiety(c, 4)
		c.LaughPoints += 3
	}
	suffix := fmt.Sprintf(" Молитва услышана: +%.0f веры, благочестие просителя +4, ропот −6, влияние соперника −3.", reward)
	msg += suffix
	if n := len(d.History); n > 0 {
		d.History[n-1].Text += suffix
	}
	if oldWrath < 80 && d.Wrath >= 80 {
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: ропот смертных достиг %.0f — в храмах всё громче шепчутся о небесных порядках", d.Wrath))
	}
	e.addChronicle(fmt.Sprintf("Молитва услышана: страна %s просила «%s» — +%.0f веры", p.CountryName, p.Title, reward))
	e.updateDivineCommandments()
	e.updateDivineFeats()
	e.updateDivineScenario()
	return msg, nil
}

// ---------- Заслуги канцелярии (0.25) ----------

// DivineFeatInfo — состояние божественной заслуги для интерфейса.
type DivineFeatInfo struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	RewardFaith  float64 `json:"rewardFaith"`
	Done         bool    `json:"done"`
	Progress     int     `json:"progress"`
	Goal         int     `json:"goal"`
	ProgressText string  `json:"progressText"`
}

type divineFeatDef struct {
	ID          string
	Title       string
	Description string
	RewardFaith float64
	Progress    func(e *Engine, d *DivineState) (int, int, string)
}

func divinePietyAtLeast(e *Engine, d *DivineState, threshold float64) int {
	n := 0
	for _, c := range e.Countries {
		if c != nil && d.Piety[c.ID] >= threshold {
			n++
		}
	}
	return n
}

func divineNormalPowersCount() int {
	n := 0
	for _, p := range divinePowerDefs {
		if p.Category != "final" {
			n++
		}
	}
	return n
}

func divineUsedNormalPowers(d *DivineState) int {
	n := 0
	for _, p := range divinePowerDefs {
		if p.Category != "final" && d.UsedPowers[p.ID] {
			n++
		}
	}
	return n
}

var divineFeatDefs = []divineFeatDef{
	{ID: "first_miracle", Title: "Первое деяние", Description: "Сотворить первое чудо", RewardFaith: 10,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.MiraclesCast, 1), 1, fmt.Sprintf("%d / 1", minInt(d.MiraclesCast, 1))
		}},
	{ID: "full_registry", Title: "Полный реестр сил", Description: "Использовать все 14 обычных сил", RewardFaith: 100,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			goal := divineNormalPowersCount()
			n := divineUsedNormalPowers(d)
			return minInt(n, goal), goal, fmt.Sprintf("%d / %d", minInt(n, goal), goal)
		}},
	{ID: "hundred_deeds", Title: "Сто деяний", Description: "Сотворить 100 чудес", RewardFaith: 60,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.MiraclesCast, 100), 100, fmt.Sprintf("%d / 100", minInt(d.MiraclesCast, 100))
		}},
	{ID: "heard_prayers", Title: "Услышанные молитвы", Description: "Ответить на 10 молитв смертных", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.PrayersAnswered, 10), 10, fmt.Sprintf("%d / 10", minInt(d.PrayersAnswered, 10))
		}},
	{ID: "universal_grace", Title: "Всеобщая благодать", Description: "Довести благочестие всех стран до 80", RewardFaith: 100,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			goal := len(e.Countries)
			if goal < 1 {
				goal = 1
			}
			n := divinePietyAtLeast(e, d, 80)
			return minInt(n, goal), goal, fmt.Sprintf("%d / %d", minInt(n, goal), goal)
		}},
	{ID: "heavenly_capital", Title: "Небесный капитал", Description: "Накопить 5000 веры за всё время", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			n := int(math.Floor(d.FaithEarned))
			return minInt(n, 5000), 5000, fmt.Sprintf("%d / 5000", minInt(n, 5000))
		}},
	{ID: "absolute", Title: "Абсолют", Description: "Достичь ранга «Абсолют»", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			goal := len(DivineRankThresholds) - 1
			r := d.Rank()
			return minInt(r, goal), goal, fmt.Sprintf("%d / %d", minInt(r, goal), goal)
		}},
	{ID: "golden_age", Title: "Золотой век", Description: "Провозгласить Золотой век", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if containsString(d.EndingsSeen, "golden_age") || d.Ending == "golden_age" || containsString(d.CommandmentsDone, "golden_age") {
				return 1, 1, "исполнено"
			}
			return 0, 1, "0 / 1"
		}},
	{ID: "apocalypse", Title: "Конец света", Description: "Устроить Конец света", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if containsString(d.EndingsSeen, "apocalypse") || d.Ending == "apocalypse" || containsString(d.CommandmentsDone, "apocalypse") {
				return 1, 1, "исполнено"
			}
			return 0, 1, "0 / 1"
		}},
	{ID: "plague_doctor", Title: "Чумной доктор", Description: "Исцелить 3 эпидемии Чёрной смерти", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.PlaguesHealed, 3), 3, fmt.Sprintf("%d / 3", minInt(d.PlaguesHealed, 3))
		}},
	{ID: "calm_after_storm", Title: "Тишина после бури", Description: "Поднять ропот до 50 и снова опустить до 10", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if (d.WrathPeak >= 50 && d.Wrath <= 10) || containsString(d.FeatsDone, "calm_after_storm") {
				return 1, 1, "исполнено"
			}
			if d.WrathPeak >= 50 {
				return 1, 2, fmt.Sprintf("ропот %.0f / 10", d.Wrath)
			}
			return 0, 2, fmt.Sprintf("пик ропота %d / 50", d.WrathPeak)
		}},
	{ID: "peacemaker_5", Title: "Великий миротворец", Description: "Остановить 5 войн шёпотом в ухо королю", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.WarsEnded, 5), 5, fmt.Sprintf("%d / 5", minInt(d.WarsEnded, 5))
		}},
	{ID: "gloom_10", Title: "Гроза народов", Description: "Наслать 10 кар", RewardFaith: 40,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.CursesCast, 10), 10, fmt.Sprintf("%d / 10", minInt(d.CursesCast, 10))
		}},
	{ID: "all_commandments", Title: "Исполнитель заповедей", Description: "Исполнить все 9 заповедей", RewardFaith: 100,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			goal := len(divineCommandmentDefs)
			n := 0
			for _, def := range divineCommandmentDefs {
				if containsString(d.CommandmentsDone, def.ID) {
					n++
				}
			}
			return minInt(n, goal), goal, fmt.Sprintf("%d / %d", minInt(n, goal), goal)
		}},
	{ID: "dispute_first", Title: "Первый диспут", Description: "Провести божественный диспут с соперником", RewardFaith: 20,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			n := d.PowerCasts["dispute"]
			return minInt(n, 1), 1, fmt.Sprintf("%d / 1", minInt(n, 1))
		}},
	{ID: "dispute_winner", Title: "Победитель в споре", Description: "Опустить влияние соперника до 10 и ниже", RewardFaith: 60,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if d.RivalFavor <= 10 {
				return 1, 1, fmt.Sprintf("влияние соперника %.0f / 10", d.RivalFavor)
			}
			return 0, 1, fmt.Sprintf("влияние соперника %.0f / 10", d.RivalFavor)
		}},
	{ID: "chosen_glory", Title: "Слава избранных", Description: "Довести благочестие избранного народа до 90", RewardFaith: 60,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if !d.ChosenPeopleEnabled || d.ChosenCountryID == "" || e.Countries[d.ChosenCountryID] == nil {
				return 0, 1, "избранный народ не выбран"
			}
			piety := d.Piety[d.ChosenCountryID]
			cur := 0
			if piety >= 90 {
				cur = 1
			}
			return cur, 1, fmt.Sprintf("благочестие избранных %.0f / 90", piety)
		}},
	{ID: "scenario_winner", Title: "Сценарий исполнен", Description: "Выиграть божественный сценарий", RewardFaith: 100,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if d.Scenario != "" && d.Scenario != "sandbox" && d.ScenarioResult == "won" {
				return 1, 1, "исполнено"
			}
			if d.Scenario == "" || d.Scenario == "sandbox" {
				return 0, 1, "сценарий не выбран"
			}
			cur, goal, text := DivineScenarioProgress(e, d)
			return minInt(cur, goal), goal, text
		}},
}

// DivineFeatInfos возвращает все заслуги канцелярии с прогрессом.
func (e *Engine) DivineFeatInfos() []DivineFeatInfo {
	if e == nil || e.Divine == nil {
		return nil
	}
	d := e.Divine
	out := make([]DivineFeatInfo, 0, len(divineFeatDefs))
	for _, def := range divineFeatDefs {
		cur, goal, text := 0, 1, ""
		if def.Progress != nil {
			cur, goal, text = def.Progress(e, d)
		}
		out = append(out, DivineFeatInfo{
			ID: def.ID, Title: def.Title, Description: def.Description,
			RewardFaith: def.RewardFaith, Done: containsString(d.FeatsDone, def.ID),
			Progress: cur, Goal: goal, ProgressText: text,
		})
	}
	return out
}

// updateDivineFeats отмечает новые заслуги и начисляет за них веру.
func (e *Engine) updateDivineFeats() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	for pass := 0; pass < 3; pass++ {
		changed := false
		for _, def := range divineFeatDefs {
			if containsString(d.FeatsDone, def.ID) || def.Progress == nil {
				continue
			}
			cur, goal, _ := def.Progress(e, d)
			if goal <= 0 || cur < goal {
				continue
			}
			d.FeatsDone = append(d.FeatsDone, def.ID)
			d.Faith += def.RewardFaith
			d.FaithEarned += def.RewardFaith
			msg := fmt.Sprintf("Заслуга канцелярии: «%s» (+%.0f веры)", def.Title, def.RewardFaith)
			e.addChronicle("Божественная канцелярия: " + msg)
			e.addWorldNews("Жёлтая газета: " + msg)
			changed = true
		}
		if !changed {
			break
		}
	}
}

// DivineEndingInfo возвращает заголовок и текст финала для интерфейса.
func DivineEndingInfo(ending string) (title, text string) {
	switch ending {
	case "golden_age":
		return "Золотой век",
			"Мир озарился светом: войны стихли, амбары полны, а смертные поют гимны вашему имени (и немного про гусей). Даже летописцы впервые не знают, что придумать. Можно остаться в этом мире и дальше творить чудеса — или начать новый мир."
	case "apocalypse":
		return "Конец света",
			"Небо треснуло, реки повернули вспять, а из каждого амбара раздалось обиженное гоготание. Смертные пережили катаклизм, но запомнят его надолго. Впрочем, у бога всегда есть время на песочницу."
	default:
		return "", ""
	}
}

// ---------- Заповеди ----------

// DivineCommandmentInfo — состояние заповеди для интерфейса.
type DivineCommandmentInfo struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	RewardFaith  float64 `json:"rewardFaith"`
	Done         bool    `json:"done"`
	Progress     int     `json:"progress"`
	Goal         int     `json:"goal"`
	ProgressText string  `json:"progressText"`
}

type divineCommandmentDef struct {
	ID          string
	Title       string
	Description string
	RewardFaith float64
	Progress    func(e *Engine, d *DivineState) (int, int, string)
}

func divinePietyCount(e *Engine, d *DivineState, threshold float64) int {
	n := 0
	for _, c := range e.Countries {
		if c != nil && d.Piety[c.ID] >= threshold {
			n++
		}
	}
	return n
}

func divineUsedCategory(d *DivineState, category string) bool {
	for id := range d.UsedPowers {
		if def, ok := LookupDivinePower(id); ok && def.Category == category {
			return true
		}
	}
	return false
}

var divineCommandmentDefs = []divineCommandmentDef{
	{ID: "first_light", Title: "Да будет свет", Description: "Сотворить первое чудо", RewardFaith: 20,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.MiraclesCast, 1), 1, fmt.Sprintf("%d / 1", minInt(d.MiraclesCast, 1))
		}},
	{ID: "heavenly_office", Title: "Небесная канцелярия", Description: "Использовать 5 разных сил", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			n := len(d.UsedPowers)
			return minInt(n, 5), 5, fmt.Sprintf("%d / 5", minInt(n, 5))
		}},
	{ID: "bread_and_circuses", Title: "Хлеб и зрелища", Description: "Довести благочестие трёх стран до 60", RewardFaith: 40,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			n := divinePietyCount(e, d, 60)
			return minInt(n, 3), 3, fmt.Sprintf("%d / 3", minInt(n, 3))
		}},
	{ID: "heavenly_wrath", Title: "Гроза небесная", Description: "Наслать на смертных кару", RewardFaith: 30,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if d.CursesCast > 0 {
				return 1, 1, "кара наслана"
			}
			return 0, 1, "0 / 1"
		}},
	{ID: "peacemaker", Title: "Миротворец", Description: "Остановить войну шёпотом в ухо королю", RewardFaith: 60,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			return minInt(d.WarsEnded, 1), 1, fmt.Sprintf("%d / 1", minInt(d.WarsEnded, 1))
		}},
	{ID: "shepherd", Title: "Пастырь народов", Description: "Довести благочестие пяти стран до 70", RewardFaith: 80,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			goal := minInt(5, len(e.Countries))
			if goal < 1 {
				goal = 1
			}
			n := divinePietyCount(e, d, 70)
			return minInt(n, goal), goal, fmt.Sprintf("%d / %d", minInt(n, goal), goal)
		}},
	{ID: "creator", Title: "Творец", Description: "Достичь ранга «Абсолют»", RewardFaith: 100,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			r := d.Rank()
			goal := len(DivineRankThresholds) - 1
			return minInt(r, goal), goal, fmt.Sprintf("%d / %d", minInt(r, goal), goal)
		}},
	{ID: "golden_age", Title: "Золотой век", Description: "Провозгласить Золотой век", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if d.Ending == "golden_age" || containsString(d.CommandmentsDone, "golden_age") {
				return 1, 1, "исполнено"
			}
			return 0, 1, "0 / 1"
		}},
	{ID: "apocalypse", Title: "Конец света", Description: "Устроить Конец света", RewardFaith: 50,
		Progress: func(e *Engine, d *DivineState) (int, int, string) {
			if d.Ending == "apocalypse" || containsString(d.CommandmentsDone, "apocalypse") {
				return 1, 1, "исполнено"
			}
			return 0, 1, "0 / 1"
		}},
}

// DivineCommandmentInfos возвращает все заповеди с прогрессом и отметкой выполнения.
func (e *Engine) DivineCommandmentInfos() []DivineCommandmentInfo {
	if e == nil || e.Divine == nil {
		return nil
	}
	d := e.Divine
	out := make([]DivineCommandmentInfo, 0, len(divineCommandmentDefs))
	for _, def := range divineCommandmentDefs {
		cur, goal, text := 0, 1, ""
		if def.Progress != nil {
			cur, goal, text = def.Progress(e, d)
		}
		out = append(out, DivineCommandmentInfo{
			ID: def.ID, Title: def.Title, Description: def.Description,
			RewardFaith: def.RewardFaith, Done: containsString(d.CommandmentsDone, def.ID),
			Progress: cur, Goal: goal, ProgressText: text,
		})
	}
	return out
}

// updateDivineCommandments отмечает выполненные заповеди и начисляет веру.
func (e *Engine) updateDivineCommandments() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	for pass := 0; pass < 3; pass++ {
		changed := false
		for _, def := range divineCommandmentDefs {
			if containsString(d.CommandmentsDone, def.ID) {
				continue
			}
			if def.Progress == nil {
				continue
			}
			cur, goal, _ := def.Progress(e, d)
			if goal <= 0 || cur < goal {
				continue
			}
			d.CommandmentsDone = append(d.CommandmentsDone, def.ID)
			d.Faith += def.RewardFaith
			d.FaithEarned += def.RewardFaith
			msg := fmt.Sprintf("Заповедь исполнена: «%s» (+%.0f веры)", def.Title, def.RewardFaith)
			e.addChronicle("Божественная канцелярия: " + msg)
			e.addWorldNews("Жёлтая газета: " + msg)
			changed = true
		}
		if !changed {
			break
		}
	}
}

// sortTribeTilesStable — вспомогательная сортировка не нужна, но оставлена
// для детерминированного порядка в силах, работающих с племенами.
func sortTribeTilesStable(tiles []*Tile) []*Tile {
	out := append([]*Tile(nil), tiles...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Q != out[j].Q {
			return out[i].Q < out[j].Q
		}
		return out[i].R < out[j].R
	})
	return out
}

// rivalAct — соперник-бог раз в 20 дней нашёптывает сомнение одной стране.
func (e *Engine) rivalAct(d *DivineState) {
	if e == nil || d == nil || d.Ending != "" {
		return
	}
	ids := e.CountryIDs()
	if len(ids) == 0 {
		return
	}
	candidates := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != d.ChosenCountryID && e.Countries[id] != nil && !(d.AvatarActive && id == d.AvatarCountryID) {
			candidates = append(candidates, id)
		}
	}
	if len(candidates) == 0 {
		candidates = ids
	}
	h := stableHash("rival-act", fmt.Sprintf("%d", e.Time))
	target := e.Countries[candidates[int(h%uint32(len(candidates)))]]
	if target == nil {
		return
	}
	loss := 2.0 + d.RivalFavor/50.0
	e.addPiety(target.ID, -loss)
	d.RivalFavor = clampFloat(d.RivalFavor+3, 0, 100)
	rival := LookupDeity(d.RivalDeity)
	text := fmt.Sprintf("Соперник «%s» нашёптал сомнение стране %s: благочестие −%.1f, влияние соперника %.0f%% («%s»)",
		rival.Title, target.Name, loss, d.RivalFavor, RivalStatusTitle(d.RivalFavor))
	e.addChronicle(text)
	e.addWorldNews("Жёлтая газета: " + text)
}

// processDivine — ежедневный тик режима бога: кулдауны, вера, ропот,
// молитвы смертных, дрейф благочестия, соперник, сценарий, заповеди и заслуги.
func (e *Engine) processDivine() {
	if e == nil || !e.GodMode {
		return
	}
	d := e.EnsureDivine("")
	for id, left := range d.Cooldowns {
		if left <= 1 {
			delete(d.Cooldowns, id)
		} else {
			d.Cooldowns[id] = left - 1
		}
	}
	if d.Wrath > 0 {
		d.Wrath = clampFloat(d.Wrath-DivineWrathDecay, 0, 100)
	}
	gain := e.DivineFaithPerDay()
	d.Faith += gain
	d.FaithEarned += gain

	// 0.38: души, заветы, аватар и лжепророк соперника.
	e.processDivineSouls()
	e.processDivineCovenants()
	e.processDivineAvatar()
	e.processDivineRivalChampion()

	// 0.25: просроченные молитвы и новые прошения смертных.
	e.expireDivinePrayers()
	if e.Time >= 5 {
		need := d.LastPrayerDay == 0 || e.Time-d.LastPrayerDay >= DivinePrayerEvery
		if !need && len(d.Prayers) == 0 && e.Time-d.LastPrayerDay >= 5 {
			need = true
		}
		if !need && len(d.Prayers) < e.DivinePrayerSlots() && e.Time-d.LastPrayerDay >= 5 {
			need = true
		}
		if need {
			d.LastPrayerDay = e.Time
			e.generateDivinePrayers()
		}
	}
	// 0.28: соперник-бог действует раз в 20 дней.
	if e.Time >= DivineRivalActEvery && (d.RivalLastActDay == 0 || e.Time-d.RivalLastActDay >= DivineRivalActEvery) {
		d.RivalLastActDay = e.Time
		e.rivalAct(d)
	}

	if e.Time%10 == 0 {
		wrathHigh := d.Wrath >= DivineWrathHigh
		holyBy := map[string]int{}
		if e.World != nil {
			for _, t := range e.World.Tiles {
				if t != nil && t.DivineHoly && t.Owner != "" {
					holyBy[t.Owner]++
				}
			}
		}
		for id, p := range d.Piety {
			c := e.Countries[id]
			if c == nil {
				delete(d.Piety, id)
				continue
			}
			// 0.24: святыни, монастыри и чума подпитывают благочестие.
			grow := 0.0
			if d.Deity == "sun" {
				// «Утро нового дня»: +0,25 благочестия всем странам каждые 10 дней.
				grow += 0.25
			}
			if d.ChosenCountryID == c.ID {
				grow += 0.3
			}
			if c.MedievalPath == "monks" {
				grow += 0.4
			}
			if containsString(c.MedievalKeeps, "st_goose_cathedral") {
				grow += 0.3
			}
			if containsString(c.MedievalKeeps, "university") {
				grow += 0.15
			}
			if c.PlagueActive {
				grow += 0.5
			}
			if holyBy[c.ID] > 0 {
				grow += float64(holyBy[c.ID]) * 0.2
			}
			// 0.38: религиозная политика страны влияет на благочестие.
			switch c.HeresyStance {
			case "suppress":
				grow += 0.2
			case "lead":
				grow -= 0.4
			}
			if c.Heresy >= 40 && c.HeresyStance != "suppress" && c.HeresyStance != "lead" {
				grow -= 0.25
			}
			if lawActive(c, "law_state_church") || lawActive(c, "law_imperial_cult") {
				grow += 0.15
			}
			if lawActive(c, "law_monastic_rule") {
				grow += 0.1
			}
			p = clampFloat(p+grow, 0, 100)
			if p > DivineBaselinePiety+0.5 {
				step := 0.5
				if d.Deity == "great_goose" {
					// «Гусиная благодать»: благочестие остывает вдвое медленнее.
					step = 0.25
				}
				if wrathHigh {
					// Высокий ропот подтачивает веру.
					step += 0.5
				}
				p -= step
			} else if p < DivineBaselinePiety-0.5 {
				p += 0.5
			}
			d.Piety[id] = clampFloat(p, 0, 100)
		}
	}
	e.updateDivineCommandments()
	e.updateDivineFeats()
	e.updateDivineScenario()
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// DivineEndingSummary — человекочитаемый список целей для отладки/тестов.
func DivineEndingSummary(ending string) string {
	title, text := DivineEndingInfo(ending)
	if title == "" {
		return ""
	}
	return strings.TrimSpace(title + ": " + text)
}
