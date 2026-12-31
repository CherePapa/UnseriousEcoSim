package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// «Божественная канцелярия» (0.23): бэкенд отдельного режима симулятора бога.

type DeityView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Motto        string  `json:"motto"`
	Description  string  `json:"description"`
	FaithMult    float64 `json:"faithMult"`
	CostSummary  string  `json:"costSummary,omitempty"`
	PassiveTitle string  `json:"passiveTitle,omitempty"`
	PassiveDesc  string  `json:"passiveDesc,omitempty"`
}

type GodPrayerView struct {
	ID                string  `json:"id"`
	CountryID         string  `json:"countryId"`
	CountryName       string  `json:"countryName"`
	TargetName        string  `json:"targetName,omitempty"`
	Q                 int     `json:"q"`
	R                 int     `json:"r"`
	PowerID           string  `json:"powerId"`
	PowerTitle        string  `json:"powerTitle"`
	PowerCost         float64 `json:"powerCost"`
	PowerCooldown     int     `json:"powerCooldown"`
	PowerCooldownLeft int     `json:"powerCooldownLeft"`
	Need              string  `json:"need"`
	Title             string  `json:"title"`
	Text              string  `json:"text"`
	Flavor            string  `json:"flavor,omitempty"`
	DaysLeft          int     `json:"daysLeft"`
	RewardFaith       float64 `json:"rewardFaith"`
	PenaltyPiety      float64 `json:"penaltyPiety"`
	CanAnswer         bool    `json:"canAnswer"`
	Reason            string  `json:"reason,omitempty"`
}

type GodFeatView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	RewardFaith  float64 `json:"rewardFaith"`
	Done         bool    `json:"done"`
	Progress     int     `json:"progress"`
	Goal         int     `json:"goal"`
	ProgressText string  `json:"progressText"`
}

type GodScenarioView struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Goal         string `json:"goal"`
	DeadlineDays int    `json:"deadlineDays"`
}

type GodPowerView struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Flavor          string  `json:"flavor"`
	Category        string  `json:"category"`
	CategoryTitle   string  `json:"categoryTitle"`
	Target          string  `json:"target"`
	BaseCost        float64 `json:"baseCost"`
	Cost            float64 `json:"cost"`
	Cooldown        int     `json:"cooldown"`
	CooldownLeft    int     `json:"cooldownLeft"`
	UnlockRank      int     `json:"unlockRank"`
	UnlockRankTitle string  `json:"unlockRankTitle"`
	CanCast         bool    `json:"canCast"`
	Reason          string  `json:"reason,omitempty"`
}

type GodCommandmentView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	RewardFaith  float64 `json:"rewardFaith"`
	Done         bool    `json:"done"`
	Progress     int     `json:"progress"`
	Goal         int     `json:"goal"`
	ProgressText string  `json:"progressText"`
}

type GodCountryView struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Color        string  `json:"color"`
	Archetype    string  `json:"archetype"`
	Government   string  `json:"government"`
	Era          string  `json:"era"`
	CapitalQ     int     `json:"capitalQ"`
	CapitalR     int     `json:"capitalR"`
	Population   int     `json:"population"`
	GDP          float64 `json:"gdp"`
	Treasury     float64 `json:"treasury"`
	Laugh        float64 `json:"laugh"`
	Piety        float64 `json:"piety"`
	Army         float64 `json:"army"`
	Wars         int     `json:"wars"`
	Selected     bool    `json:"selected,omitempty"`
	Pledged      int     `json:"pledged,omitempty"`
	QuestsDone   int     `json:"questsDone,omitempty"`
	WonderCount  int     `json:"wonders,omitempty"`
	EraStage     string  `json:"eraStage,omitempty"`
	Plague       bool    `json:"plague,omitempty"`
	HolySites    int     `json:"holySites,omitempty"`
	PrayerTitle  string  `json:"prayerTitle,omitempty"`
	Cult         string  `json:"cult,omitempty"`
	Chosen       bool    `json:"chosen,omitempty"`
	Covenant     string  `json:"covenant,omitempty"`
	AvatarHost   bool    `json:"avatarHost,omitempty"`
	FalseProphet bool    `json:"falseProphet,omitempty"`
}

type GodTargetView struct {
	Kind       string  `json:"kind"` // none | country | tribe | land | sea
	Q          int     `json:"q"`
	R          int     `json:"r"`
	Title      string  `json:"title"`
	Subtitle   string  `json:"subtitle"`
	Hint       string  `json:"hint"`
	CountryID  string  `json:"countryId,omitempty"`
	Color      string  `json:"color,omitempty"`
	Population int     `json:"population,omitempty"`
	Piety      float64 `json:"piety,omitempty"`
	Wars       int     `json:"wars,omitempty"`
	EraStage   string  `json:"eraStage,omitempty"`
	Plague     bool    `json:"plague,omitempty"`
	HolySites  int     `json:"holySites,omitempty"`
	Cult       string  `json:"cult,omitempty"`
	Chosen     bool    `json:"chosen,omitempty"`
	IsCountry  bool    `json:"isCountry,omitempty"`
	IsTile     bool    `json:"isTile,omitempty"`
}

type GodChronicleLine struct {
	Time int    `json:"time"`
	Text string `json:"text"`
}

type GodView struct {
	Active          bool                   `json:"active"`
	Deity           string                 `json:"deity"`
	DeityTitle      string                 `json:"deityTitle"`
	DeityMotto      string                 `json:"deityMotto"`
	DeityDesc       string                 `json:"deityDesc"`
	PassiveTitle    string                 `json:"passiveTitle,omitempty"`
	PassiveDesc     string                 `json:"passiveDesc,omitempty"`
	RankPerk        string                 `json:"rankPerk,omitempty"`
	NextRankPerk    string                 `json:"nextRankPerk,omitempty"`
	Faith           float64                `json:"faith"`
	FaithPerDay     float64                `json:"faithPerDay"`
	FaithEarned     float64                `json:"faithEarned"`
	Rank            int                    `json:"rank"`
	RankTitle       string                 `json:"rankTitle"`
	NextRankTitle   string                 `json:"nextRankTitle,omitempty"`
	NextRankFaith   float64                `json:"nextRankFaith,omitempty"`
	RankProgress    float64                `json:"rankProgress"`
	MiraclesCast    int                    `json:"miraclesCast"`
	CursesCast      int                    `json:"cursesCast"`
	WarsEnded       int                    `json:"warsEnded"`
	Countries       int                    `json:"countries"`
	WorldWars       int                    `json:"worldWars"`
	WorldPopulation int                    `json:"worldPopulation"`
	Powers          []GodPowerView         `json:"powers"`
	Commandments    []GodCommandmentView   `json:"commandments"`
	CountriesList   []GodCountryView       `json:"countriesList,omitempty"`
	Target          *GodTargetView         `json:"target,omitempty"`
	Ending          string                 `json:"ending,omitempty"`
	EndingTitle     string                 `json:"endingTitle,omitempty"`
	EndingText      string                 `json:"endingText,omitempty"`
	EndingDay       int                    `json:"endingDay,omitempty"`
	History         []simulation.DivineAct `json:"history,omitempty"`
	Chronicle       []GodChronicleLine     `json:"chronicle,omitempty"`

	// 0.25: молитвы смертных, ропот, заслуги и бонусы рангов.
	PrayerSlots     int             `json:"prayerSlots"`
	Prayers         []GodPrayerView `json:"prayers"`
	PrayersAnswered int             `json:"prayersAnswered"`
	PrayersIgnored  int             `json:"prayersIgnored"`
	Wrath           float64         `json:"wrath"`
	WrathPeak       int             `json:"wrathPeak,omitempty"`
	WrathTitle      string          `json:"wrathTitle,omitempty"`
	WrathPenaltyPct int             `json:"wrathPenaltyPct,omitempty"`
	WrathHigh       bool            `json:"wrathHigh,omitempty"`
	Feats           []GodFeatView   `json:"feats"`
	FeatsDone       int             `json:"featsDone"`
	FeatsTotal      int             `json:"featsTotal"`
	PlaguesHealed   int             `json:"plaguesHealed,omitempty"`
	EndingsSeen     []string        `json:"endingsSeen,omitempty"`

	// 0.28: «Пантеон» — соперник, избранный народ и божественный сценарий.
	RivalDeity              string  `json:"rivalDeity,omitempty"`
	RivalTitle              string  `json:"rivalTitle,omitempty"`
	RivalMotto              string  `json:"rivalMotto,omitempty"`
	RivalFavor              float64 `json:"rivalFavor"`
	RivalStatus             string  `json:"rivalStatus,omitempty"`
	RivalPenaltyPct         int     `json:"rivalPenaltyPct,omitempty"`
	ChosenPeopleEnabled     bool    `json:"chosenPeopleEnabled,omitempty"`
	ChosenCountryID         string  `json:"chosenCountryId,omitempty"`
	ChosenCountryName       string  `json:"chosenCountryName,omitempty"`
	Scenario                string  `json:"scenario"`
	ScenarioTitle           string  `json:"scenarioTitle,omitempty"`
	ScenarioDesc            string  `json:"scenarioDesc,omitempty"`
	ScenarioGoal            string  `json:"scenarioGoal,omitempty"`
	ScenarioProgress        int     `json:"scenarioProgress"`
	ScenarioGoalMax         int     `json:"scenarioGoalMax"`
	ScenarioText            string  `json:"scenarioText,omitempty"`
	ScenarioDaysLeft        int     `json:"scenarioDaysLeft,omitempty"`
	ScenarioDeadlineDay     int     `json:"scenarioDeadlineDay,omitempty"`
	ScenarioResult          string  `json:"scenarioResult,omitempty"`
	ScenarioResultTitle     string  `json:"scenarioResultTitle,omitempty"`
	ScenarioResultText      string  `json:"scenarioResultText,omitempty"`
	ScenarioResultDismissed bool    `json:"scenarioResultDismissed,omitempty"`
	ScenarioEndDay          int     `json:"scenarioEndDay,omitempty"`

	// 0.38 «Бог во плоти»: аватар, заветы, творение, Небесный суд и лжепророк.
	Avatar                   *simulation.DivineAvatarInfo     `json:"avatar,omitempty"`
	AvatarDescendCan         bool                             `json:"avatarDescendCan,omitempty"`
	AvatarDescendReason      string                           `json:"avatarDescendReason,omitempty"`
	AvatarDescendCost        float64                          `json:"avatarDescendCost,omitempty"`
	AvatarMoveCan            bool                             `json:"avatarMoveCan,omitempty"`
	AvatarMoveReason         string                           `json:"avatarMoveReason,omitempty"`
	AvatarMoveCost           float64                          `json:"avatarMoveCost,omitempty"`
	Covenants                []simulation.DivineCovenantView  `json:"covenants,omitempty"`
	CovenantOffers           []simulation.DivineCovenantOffer `json:"covenantOffers,omitempty"`
	CovenantReward           string                           `json:"covenantReward,omitempty"`
	CovenantFailure          string                           `json:"covenantFailure,omitempty"`
	CovenantSlots            int                              `json:"covenantSlots,omitempty"`
	CovenantsSealed          int                              `json:"covenantsSealed,omitempty"`
	CovenantsFulfilled       int                              `json:"covenantsFulfilled,omitempty"`
	CovenantsBroken          int                              `json:"covenantsBroken,omitempty"`
	PeoplesCreated           int                              `json:"peoplesCreated,omitempty"`
	PeoplesMax               int                              `json:"peoplesMax,omitempty"`
	LandConsecrated          int                              `json:"landConsecrated,omitempty"`
	HolyMax                  int                              `json:"holyMax,omitempty"`
	RenamesDone              int                              `json:"renamesDone,omitempty"`
	Souls                    float64                          `json:"souls"`
	SoulsPerDay              float64                          `json:"soulsPerDay"`
	SoulsEarned              float64                          `json:"soulsEarned,omitempty"`
	ProdigiesSent            int                              `json:"prodigiesSent,omitempty"`
	Prodigies                []GodProdigyView                 `json:"prodigies,omitempty"`
	RivalChampionName        string                           `json:"rivalChampionName,omitempty"`
	RivalChampionCountryID   string                           `json:"rivalChampionCountryId,omitempty"`
	RivalChampionCountryName string                           `json:"rivalChampionCountryName,omitempty"`
	RivalChampionDaysLeft    int                              `json:"rivalChampionDaysLeft,omitempty"`
	RivalChampionCooldown    int                              `json:"rivalChampionCooldown,omitempty"`
	RivalChampionsExposed    int                              `json:"rivalChampionsExposed,omitempty"`
}

// GodProdigyView — вид великого человека Небесного суда для интерфейса.
type GodProdigyView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	EffectText   string  `json:"effectText"`
	Cost         float64 `json:"cost"`
	Cooldown     int     `json:"cooldown"`
	CooldownLeft int     `json:"cooldownLeft"`
	CanSend      bool    `json:"canSend"`
	Reason       string  `json:"reason,omitempty"`
}

// GetGodScenarios возвращает каталог божественных сценариев для экрана выбора.
func (a *App) GetGodScenarios() []GodScenarioView {
	defs := simulation.DivineScenarios()
	out := make([]GodScenarioView, 0, len(defs))
	for _, s := range defs {
		out = append(out, GodScenarioView{ID: s.ID, Title: s.Title, Description: s.Description, Goal: s.Goal, DeadlineDays: s.DeadlineDays})
	}
	return out
}

func godCultTitle(e *simulation.Engine, c *simulation.Country, piety, rivalFavor float64) string {
	if e == nil || c == nil || e.Divine == nil {
		return ""
	}
	deity := simulation.LookupDeity(e.Divine.Deity)
	rival := simulation.LookupDeity(e.Divine.RivalDeity)
	if c.HeresyStance == "lead" {
		return "Своя церковь"
	}
	if rivalFavor >= 60 && piety < 30 {
		return "Культ «" + rival.Title + "»"
	}
	if c.Heresy >= 50 && c.HeresyStance != "suppress" {
		return "Расколотая вера"
	}
	switch {
	case piety >= 75:
		return "Правоверный культ «" + deity.Title + "»"
	case piety >= 45:
		return "Храм «" + deity.Title + "»"
	case piety <= 15:
		return "Забывшие богов"
	default:
		return "Колеблющиеся"
	}
}

func deityCostSummary(d simulation.DeityDef) string {
	parts := make([]string, 0, 5)
	add := func(cat, label string) {
		m, ok := d.CostMult[cat]
		if !ok || m == 1 {
			return
		}
		pct := int(math.Round((m - 1) * 100))
		if pct < 0 {
			parts = append(parts, fmt.Sprintf("%s −%d%%", label, -pct))
		} else {
			parts = append(parts, fmt.Sprintf("%s +%d%%", label, pct))
		}
	}
	add("blessing", "Благословения")
	add("prophecy", "Пророчества")
	add("nature", "Природа")
	add("wrath", "Кары")
	add("tribes", "Племена")
	return strings.Join(parts, " · ")
}

// GetGodDeities возвращает каталог божеств для экрана создания мира.
func (a *App) GetGodDeities() []DeityView {
	defs := simulation.Deities()
	out := make([]DeityView, 0, len(defs))
	for _, d := range defs {
		out = append(out, DeityView{
			ID: d.ID, Title: d.Title, Motto: d.Motto, Description: d.Description,
			FaithMult: d.FaithMult, CostSummary: deityCostSummary(d),
			PassiveTitle: d.PassiveTitle, PassiveDesc: d.PassiveDesc,
		})
	}
	return out
}

func godCountryEraStage(c *simulation.Country) string {
	if c == nil {
		return ""
	}
	switch c.Era {
	case simulation.EraAntiquity:
		return simulation.AntiquityStageTitle(c.AntiquityStage)
	case simulation.EraMedieval:
		return simulation.MedievalStageTitle(c.MedievalStage)
	}
	return ""
}

func (a *App) godCountryHolySites(c *simulation.Country) int {
	if c == nil {
		return 0
	}
	n := len(c.MedievalKeeps)
	e := a.game.Engine
	if e != nil && e.World != nil {
		for _, t := range e.World.Tiles {
			if t != nil && t.Owner == c.ID && (t.Wonder != "" || t.DivineHoly) {
				n++
			}
		}
	}
	return n
}

func (a *App) godTargetLocked() *GodTargetView {
	e := a.game.Engine
	if e == nil || e.World == nil || a.selectedTile == nil {
		return nil
	}
	q, r := a.selectedTile[0], a.selectedTile[1]
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return nil
	}
	tv := &GodTargetView{Q: tile.Q, R: tile.R}
	if tile.Owner != "" {
		c := e.Countries[tile.Owner]
		if c == nil {
			return nil
		}
		tv.Kind = "country"
		tv.Title = c.Name
		era := c.Era.String()
		gov := c.Government
		if gov == "" {
			gov = "без власти"
		}
		tv.Subtitle = fmt.Sprintf("%s · %s · %s", c.Archetype, gov, era)
		tv.Hint = "Страна выбрана целью. Чудеса стран и пророчества подействуют на неё."
		tv.CountryID = c.ID
		tv.Color = c.Color
		tv.Population = c.Population
		tv.Piety = e.Divine.Piety[c.ID]
		tv.Wars = enemyCount(e, c.ID)
		tv.EraStage = godCountryEraStage(c)
		tv.Plague = c.PlagueActive
		tv.HolySites = a.godCountryHolySites(c)
		tv.Cult = godCultTitle(e, c, e.Divine.Piety[c.ID], e.Divine.RivalFavor)
		tv.Chosen = e.Divine.ChosenCountryID != "" && e.Divine.ChosenCountryID == c.ID
		tv.IsCountry = true
		tv.IsTile = true
		return tv
	}
	if tile.Tribe != nil {
		tv.Kind = "tribe"
		tv.Title = "Племя «" + tile.Tribe.Name + "»"
		tv.Subtitle = fmt.Sprintf("%s · %s жителей · %s", simulation.TribeTraitTitle(tile.Tribe.Trait), formatNumberThin(tile.Tribe.Population), tile.Terrain.Title())
		tv.Hint = "Гекс племени: сюда можно уронить метеор или сотворить новый народ (племя войдёт в него). Для чудес стран выберите гекс государства."
		tv.Population = tile.Tribe.Population
		tv.IsTile = true
		return tv
	}
	if tile.Terrain == simulation.TerrainSea {
		tv.Kind = "sea"
		tv.Title = "Море"
		tv.Subtitle = "Ничейные воды"
		tv.Hint = "Море не цель для чудес — выберите гекс страны или суши."
		return tv
	}
	tv.Kind = "land"
	tv.Title = tile.Terrain.Title()
	tv.Subtitle = "Ничья земля"
	tv.Hint = "Гекс суши: сюда можно уронить метеор, сотворить народ или освятить землю. Для чудес стран выберите гекс государства."
	tv.IsTile = true
	return tv
}

// formatNumberThin печатает население с пробелами без импорта UI-хелперов.
func formatNumberThin(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, " ")
}

// godViewLocked собирает полное состояние окна режима бога.
func (a *App) godViewLocked() *GodView {
	e := a.game.Engine
	if e == nil || !e.GodMode || e.Divine == nil {
		return nil
	}
	d := e.Divine
	deity := simulation.LookupDeity(d.Deity)
	gv := &GodView{
		Active:          true,
		Deity:           deity.ID,
		DeityTitle:      deity.Title,
		DeityMotto:      deity.Motto,
		DeityDesc:       deity.Description,
		PassiveTitle:    deity.PassiveTitle,
		PassiveDesc:     deity.PassiveDesc,
		Faith:           math.Round(d.Faith*10) / 10,
		FaithEarned:     math.Round(d.FaithEarned*10) / 10,
		FaithPerDay:     e.DivineFaithPerDay(),
		MiraclesCast:    d.MiraclesCast,
		CursesCast:      d.CursesCast,
		WarsEnded:       d.WarsEnded,
		Countries:       len(e.Countries),
		WorldWars:       len(e.Wars),
		Ending:          d.Ending,
		EndingDay:       d.EndingDay,
		PrayerSlots:     e.DivinePrayerSlots(),
		PrayersAnswered: d.PrayersAnswered,
		PrayersIgnored:  d.PrayersIgnored,
		Wrath:           math.Round(d.Wrath*10) / 10,
		WrathPeak:       d.WrathPeak,
		WrathTitle:      simulation.DivineWrathTitle(d.Wrath),
		WrathPenaltyPct: int(math.Round((1 - simulation.DivineWrathPenalty(d.Wrath)) * 100)),
		WrathHigh:       d.Wrath >= simulation.DivineWrathHigh,
		PlaguesHealed:   d.PlaguesHealed,
		EndingsSeen:     append([]string(nil), d.EndingsSeen...),
		Prayers:         []GodPrayerView{},
		Feats:           []GodFeatView{},
	}
	rank := d.Rank()
	gv.Rank = rank
	gv.RankTitle = simulation.DivineRankTitle(rank)
	gv.RankPerk = simulation.DivineRankPerk(rank)
	gv.NextRankPerk = simulation.DivineNextRankPerk(rank)

	// 0.28: соперник, избранный народ и сценарий.
	rival := simulation.LookupDeity(d.RivalDeity)
	gv.RivalDeity = rival.ID
	gv.RivalTitle = rival.Title
	gv.RivalMotto = rival.Motto
	gv.RivalFavor = math.Round(d.RivalFavor*10) / 10
	gv.RivalStatus = simulation.RivalStatusTitle(d.RivalFavor)
	gv.RivalPenaltyPct = int(math.Round(d.RivalFavor / 2.5))
	gv.ChosenPeopleEnabled = d.ChosenPeopleEnabled
	gv.ChosenCountryID = d.ChosenCountryID
	if cc := e.Countries[d.ChosenCountryID]; cc != nil {
		gv.ChosenCountryName = cc.Name
	}
	sc := simulation.NormalizeDivineScenario(d.Scenario)
	gv.Scenario = sc
	if sd, ok := simulation.LookupDivineScenario(sc); ok {
		gv.ScenarioTitle = sd.Title
		gv.ScenarioDesc = sd.Description
		gv.ScenarioGoal = sd.Goal
		if sd.DeadlineDays > 0 {
			gv.ScenarioDeadlineDay = sd.DeadlineDays
			if d.ScenarioResult == "" {
				left := sd.DeadlineDays - e.Time
				if left < 0 {
					left = 0
				}
				gv.ScenarioDaysLeft = left
			}
		}
	}
	gv.ScenarioProgress, gv.ScenarioGoalMax, gv.ScenarioText = simulation.DivineScenarioProgress(e, d)
	if d.ScenarioResult != "" {
		gv.ScenarioResult = d.ScenarioResult
		gv.ScenarioResultDismissed = d.ScenarioDismissed
		gv.ScenarioEndDay = d.ScenarioEndDay
		gv.ScenarioResultTitle, gv.ScenarioResultText = simulation.DivineScenarioResultInfo(sc, d.ScenarioResult)
	}
	if rank < len(simulation.DivineRankThresholds)-1 {
		cur := simulation.DivineRankThresholds[rank]
		next := simulation.DivineRankThresholds[rank+1]
		gv.NextRankTitle = simulation.DivineRankTitle(rank + 1)
		gv.NextRankFaith = next
		if next > cur {
			prog := (d.FaithEarned - cur) / (next - cur) * 100
			gv.RankProgress = clampPct(prog)
		}
	} else {
		gv.RankProgress = 100
	}
	if d.Ending != "" {
		gv.EndingTitle, gv.EndingText = simulation.DivineEndingInfo(d.Ending)
	}

	target := a.godTargetLocked()
	gv.Target = target

	// Силы.
	for _, def := range simulation.DivinePowers() {
		_, reason := e.DivinePowerAvailable(def.ID, selectedQ(a), selectedR(a))
		pv := GodPowerView{
			ID: def.ID, Title: def.Title, Description: def.Description, Flavor: def.Flavor,
			Category: def.Category, CategoryTitle: simulation.DivineCategoryTitle(def.Category),
			Target: def.Target, BaseCost: def.Cost, Cost: e.DivinePowerCostFor(def, selectedQ(a), selectedR(a)),
			Cooldown: e.DivineCooldown(def), CooldownLeft: d.Cooldowns[def.ID],
			UnlockRank: def.UnlockRank, UnlockRankTitle: simulation.DivineRankTitle(def.UnlockRank),
			CanCast: reason == "", Reason: reason,
		}
		if def.Category == "final" {
			pv.Cost = def.Cost
		}
		gv.Powers = append(gv.Powers, pv)
	}

	// 0.38: аватар, заветы, творение, Небесный суд и лжепророк.
	selectedCountryID := ""
	if target != nil {
		selectedCountryID = target.CountryID
	}
	avatar := e.DivineAvatarInfo()
	gv.Avatar = &avatar
	gv.AvatarDescendCost, gv.AvatarDescendReason = e.DivineAvatarAvailable(selectedCountryID)
	gv.AvatarDescendCan = gv.AvatarDescendReason == ""
	gv.AvatarMoveCost, gv.AvatarMoveReason = e.DivineAvatarMoveAvailable(selectedCountryID)
	gv.AvatarMoveCan = gv.AvatarMoveReason == ""
	gv.Covenants = e.DivineCovenantViews()
	if selectedCountryID != "" {
		gv.CovenantOffers = e.DivineCovenantOffers(selectedCountryID)
	}
	gv.CovenantReward = simulation.DivineCovenantRewardText()
	gv.CovenantFailure = simulation.DivineCovenantFailureText()
	gv.CovenantSlots = simulation.DivineCovenantMaxActive
	gv.CovenantsSealed = d.CovenantsSealed
	gv.CovenantsFulfilled = d.CovenantsFulfilled
	gv.CovenantsBroken = d.CovenantsBroken
	gv.PeoplesCreated = d.PeoplesCreated
	gv.PeoplesMax = simulation.DivineCreatorMaxPeoples
	gv.LandConsecrated = d.LandConsecrated
	gv.HolyMax = simulation.DivineConsecrateMax
	gv.RenamesDone = d.RenamesDone
	gv.Souls = math.Round(d.Souls*10) / 10
	gv.SoulsPerDay = e.DivineSoulsPerDay()
	gv.SoulsEarned = math.Round(d.SoulsEarned*10) / 10
	gv.ProdigiesSent = d.ProdigiesSent
	for _, pd := range simulation.DivineProdigies() {
		pv := GodProdigyView{ID: pd.ID, Title: pd.Title, Description: pd.Description, EffectText: pd.EffectText, Cost: pd.Cost, Cooldown: pd.Cooldown, CooldownLeft: d.Cooldowns["prodigy_"+pd.ID]}
		_, reason := e.DivineProdigyAvailable(pd.ID, selectedCountryID)
		pv.CanSend = reason == ""
		pv.Reason = reason
		gv.Prodigies = append(gv.Prodigies, pv)
	}
	champ := e.DivineRivalChampionInfo()
	if champ.Active {
		gv.RivalChampionName = champ.Name
		gv.RivalChampionCountryID = champ.CountryID
		gv.RivalChampionCountryName = champ.CountryName
		gv.RivalChampionDaysLeft = champ.DaysLeft
	}
	gv.RivalChampionCooldown = champ.Cooldown
	gv.RivalChampionsExposed = champ.Exposed

	// Заповеди.
	for _, cmd := range e.DivineCommandmentInfos() {
		gv.Commandments = append(gv.Commandments, GodCommandmentView{
			ID: cmd.ID, Title: cmd.Title, Description: cmd.Description,
			RewardFaith: cmd.RewardFaith, Done: cmd.Done,
			Progress: cmd.Progress, Goal: cmd.Goal, ProgressText: cmd.ProgressText,
		})
	}

	// 0.25: молитвы смертных.
	for _, p := range d.Prayers {
		def, _ := simulation.LookupDivinePower(p.PowerID)
		_, _, _, _, reason := e.DivinePrayerAvailable(p.ID)
		daysLeft := p.ExpiresDay - e.Time
		if daysLeft < 0 {
			daysLeft = 0
		}
		gv.Prayers = append(gv.Prayers, GodPrayerView{
			ID: p.ID, CountryID: p.CountryID, CountryName: p.CountryName, TargetName: p.TargetName,
			Q: p.Q, R: p.R, PowerID: p.PowerID, PowerTitle: def.Title,
			PowerCost: e.DivinePowerCost(def), PowerCooldown: e.DivineCooldown(def),
			PowerCooldownLeft: d.Cooldowns[def.ID],
			Need:              p.Need, Title: p.Title, Text: p.Text, Flavor: p.Flavor,
			DaysLeft: daysLeft, RewardFaith: p.RewardFaith, PenaltyPiety: p.PenaltyPiety,
			CanAnswer: reason == "", Reason: reason,
		})
	}

	// 0.25: заслуги канцелярии.
	for _, f := range e.DivineFeatInfos() {
		if f.Done {
			gv.FeatsDone++
		}
		gv.Feats = append(gv.Feats, GodFeatView{
			ID: f.ID, Title: f.Title, Description: f.Description, RewardFaith: f.RewardFaith,
			Done: f.Done, Progress: f.Progress, Goal: f.Goal, ProgressText: f.ProgressText,
		})
	}
	gv.FeatsTotal = len(gv.Feats)

	// Страны.
	selectedCountry := selectedCountryID
	prayerByCountry := map[string]string{}
	for _, p := range d.Prayers {
		if _, exists := prayerByCountry[p.CountryID]; !exists {
			prayerByCountry[p.CountryID] = p.Title
		}
	}
	wondersBy := map[string]int{}
	holyBy := map[string]int{}
	if e.World != nil {
		for _, t := range e.World.Tiles {
			if t == nil || t.Owner == "" {
				continue
			}
			if t.Wonder != "" {
				wondersBy[t.Owner]++
			}
			if t.DivineHoly {
				holyBy[t.Owner]++
			}
		}
	}
	covenantBy := map[string]string{}
	for _, cov := range gv.Covenants {
		covenantBy[cov.CountryID] = cov.Title
	}
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		wars := enemyCount(e, id)
		gv.WorldPopulation += c.Population
		gv.CountriesList = append(gv.CountriesList, GodCountryView{
			ID: c.ID, Name: c.Name, Color: c.Color, Archetype: c.Archetype,
			Government: c.Government, Era: c.Era.String(),
			CapitalQ: c.CapitalQ, CapitalR: c.CapitalR,
			Population: c.Population, GDP: c.GDP, Treasury: c.Treasury, Laugh: c.LaughPoints,
			Piety: math.Round(d.Piety[id]*10) / 10,
			Army:  e.TotalArmyStrength(id), Wars: wars,
			Selected: id == selectedCountry,
			Pledged:  c.TribePledges, QuestsDone: c.TribeQuestsDone,
			WonderCount:  wondersBy[id],
			EraStage:     godCountryEraStage(c),
			Plague:       c.PlagueActive,
			HolySites:    wondersBy[id] + len(c.MedievalKeeps) + holyBy[id],
			PrayerTitle:  prayerByCountry[id],
			Cult:         godCultTitle(e, c, d.Piety[id], d.RivalFavor),
			Chosen:       d.ChosenCountryID != "" && d.ChosenCountryID == id,
			Covenant:     covenantBy[id],
			AvatarHost:   avatar.Active && avatar.CountryID == id,
			FalseProphet: champ.Active && champ.CountryID == id,
		})
	}
	sort.SliceStable(gv.CountriesList, func(i, j int) bool {
		if gv.CountriesList[i].Piety != gv.CountriesList[j].Piety {
			return gv.CountriesList[i].Piety > gv.CountriesList[j].Piety
		}
		return gv.CountriesList[i].ID < gv.CountriesList[j].ID
	})

	gv.History = append([]simulation.DivineAct(nil), d.History...)
	if e.World != nil {
		ch := e.Chronicle
		start := 0
		if len(ch) > 30 {
			start = len(ch) - 30
		}
		for _, entry := range ch[start:] {
			gv.Chronicle = append(gv.Chronicle, GodChronicleLine{Time: entry.Time, Text: entry.Text})
		}
	}
	return gv
}

func selectedQ(a *App) int {
	if a.selectedTile == nil {
		return -1000
	}
	return a.selectedTile[0]
}

func selectedR(a *App) int {
	if a.selectedTile == nil {
		return -1000
	}
	return a.selectedTile[1]
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return math.Round(v*10) / 10
}

// StartGodMode (0.23) создаёт новый мир и запускает отдельный режим бога.
func (a *App) StartGodMode(deity string) CommandResult {
	return a.StartGodModeWithOptions(deity, false, "sandbox")
}

// StartGodModeWithOptions (0.28) запускает режим бога 2.0 с избранным народом
// (опция) и выбранным божественным сценарием.
func (a *App) StartGodModeWithOptions(deity string, chosenPeople bool, scenario string) CommandResult {
	a.mu.Lock()
	a.stopTickerLocked()
	a.game.NewEngineWithCountries(a.countryCount)
	e := a.game.Engine
	e.Rules = a.defaultRules.Normalized()
	e.EnableGodModeWithOptions(deity, chosenPeople, scenario)
	a.screen = "god"
	a.playerID = ""
	a.selectedTile = nil
	a.selectedArmyID = ""
	a.speed = 1
	a.lastAutosaveDay = 0
	a.continueAfterVictory = false
	a.gameOverNotified = false
	a.welcomePending = false
	a.worldSeq++
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true, Message: "Мир сотворён. Действуйте, Ваше Божество!"}
}

// GodAction (0.23) применяет выбранную силу к выбранному на карте гексу.
func (a *App) GodAction(powerID string) CommandResult {
	a.mu.Lock()
	if a.screen != "god" || a.game == nil || a.game.Engine == nil || !a.game.Engine.GodMode {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Режим бога не активен"}
	}
	msg, err := a.game.Engine.CastDivinePower(powerID, selectedQ(a), selectedR(a))
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, msg)
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}

// GodAnswerPrayer (0.25) отвечает на молитву смертных: применяет нужную силу
// к адресату, начисляет награду и снимает ропот.
func (a *App) GodAnswerPrayer(prayerID string) CommandResult {
	a.mu.Lock()
	if a.screen != "god" || a.game == nil || a.game.Engine == nil || !a.game.Engine.GodMode {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Режим бога не активен"}
	}
	msg, err := a.game.Engine.AnswerDivinePrayer(prayerID)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, msg)
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}

// GodChoosePeople (0.28) избирает страну избранным народом (если опция включена).
func (a *App) GodChoosePeople(countryID string) CommandResult {
	a.mu.Lock()
	if a.screen != "god" || a.game == nil || a.game.Engine == nil || !a.game.Engine.GodMode {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Режим бога не активен"}
	}
	err := a.game.Engine.ChooseChosenPeople(countryID)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Избранный народ выбран")
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}

// GodDismissScenario (0.28) закрывает окно результата божественного сценария.
func (a *App) GodDismissScenario() CommandResult {
	a.mu.Lock()
	if a.game != nil && a.game.Engine != nil && a.game.Engine.GodMode {
		a.game.Engine.DismissDivineScenario()
		a.toastLocked("Сценарий остался в летописи — песочница продолжается")
	}
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}

// DismissDivineEnding закрывает финальный экран и оставляет игрока в песочнице.
func (a *App) DismissDivineEnding() CommandResult {
	a.mu.Lock()
	if a.game != nil && a.game.Engine != nil && a.game.Engine.GodMode && a.game.Engine.Divine != nil {
		a.game.Engine.DismissDivineEnding()
		a.toastLocked("Финал остался в летописи — песочница продолжается")
	}
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}

// godRun38 выполняет команду режима бога 0.38: блокирует мир, вызывает движок,
// рассылает состояние. refreshWorld нужен, когда меняются гексы или имена стран.
func (a *App) godRun38(fn func(e *simulation.Engine) (string, error), refreshWorld bool) CommandResult {
	a.mu.Lock()
	if a.screen != "god" || a.game == nil || a.game.Engine == nil || !a.game.Engine.GodMode {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Режим бога не активен"}
	}
	msg, err := fn(a.game.Engine)
	if err == nil && refreshWorld {
		a.worldSeq++
	}
	res := a.resultLocked(err, msg)
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}

// GodDescendAvatar (0.38) — «Сойти в мир»: аватар воплощается в стране.
func (a *App) GodDescendAvatar(countryID string) CommandResult {
	return a.godRun38(func(e *simulation.Engine) (string, error) {
		return e.DescendAvatar(countryID)
	}, true)
}

// GodMoveAvatar (0.38) — «Направить аватара» в выбранную страну.
func (a *App) GodMoveAvatar(countryID string) CommandResult {
	return a.godRun38(func(e *simulation.Engine) (string, error) {
		return e.MoveAvatarTo(countryID)
	}, true)
}

// GodAscendAvatar (0.38) — «Вознестись»: вернуть аватара на небеса.
func (a *App) GodAscendAvatar() CommandResult {
	return a.godRun38(func(e *simulation.Engine) (string, error) {
		return e.AscendAvatar()
	}, true)
}

// GodSealCovenant (0.38) — заключить завет со страной.
func (a *App) GodSealCovenant(countryID, kind string) CommandResult {
	return a.godRun38(func(e *simulation.Engine) (string, error) {
		return e.SealDivineCovenant(countryID, kind)
	}, false)
}

// GodSendProdigy (0.38) — Небесный суд: послать стране великого человека.
func (a *App) GodSendProdigy(kind, countryID string) CommandResult {
	return a.godRun38(func(e *simulation.Engine) (string, error) {
		return e.SendDivineProdigy(kind, countryID)
	}, false)
}

// GodRenameCountry (0.38) — «Наречь»: дать стране новое имя.
func (a *App) GodRenameCountry(countryID, name string) CommandResult {
	return a.godRun38(func(e *simulation.Engine) (string, error) {
		return e.RenameDivineCountry(countryID, name)
	}, true)
}
