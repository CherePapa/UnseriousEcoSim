package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- Основной снимок состояния игры ----------

type ToastView struct {
	Seq  int    `json:"seq"`
	Text string `json:"text"`
}

type State struct {
	Screen      string `json:"screen"` // start | select | game
	PlayerID    string `json:"playerId,omitempty"`
	PlayerName  string `json:"playerName,omitempty"`
	PlayerColor string `json:"playerColor,omitempty"`
	Day         int    `json:"day"`
	Date        string `json:"date"`
	Era         string `json:"era"`
	EraKey      string `json:"eraKey"`
	Playing     bool   `json:"playing"`
	Speed       int    `json:"speed"`
	WorldSig    string `json:"worldSig,omitempty"`

	Stats    StatsView     `json:"stats"`
	Research ResearchView  `json:"research"`
	Selected *ProvinceView `json:"selected,omitempty"`
	Overview *OverviewView `json:"overview,omitempty"`
	Battle   *BattleView   `json:"battle,omitempty"`
	Markers  []MarkerView  `json:"markers,omitempty"`
	Route    []CoordView   `json:"route,omitempty"`
	Weather  []WeatherView `json:"weather,omitempty"`

	PendingDilemma *DilemmaView  `json:"pendingDilemma,omitempty"`
	PendingIdea    *IdeaPickView `json:"pendingIdea,omitempty"`
	AllyCall       *AllyCallView `json:"allyCall,omitempty"`
	GameOver       *GameOverView `json:"gameOver,omitempty"`

	SelectedArmy string    `json:"selectedArmy,omitempty"`
	Toast        ToastView `json:"toast"`
	// 0.39: причина авто-паузы (показывается, пока игра стоит после угрозы).
	AutoPauseReason string `json:"autoPauseReason,omitempty"`

	Countries []CountryCard  `json:"countries,omitempty"`
	Saves     []SaveMetaView `json:"saves,omitempty"`
	Settings  SettingsView   `json:"settings"`
	Seed      int64          `json:"seed"`

	// 0.13: краткая сводка «Короны и крови» для обзора державы.
	Dynasty DynastySummaryView `json:"dynasty"`
	// 0.14: краткая сводка «Первого огня» (Каменный век).
	Stone StoneSummaryView `json:"stone"`
	// 0.15: краткая сводка «Бронзы и клинописи» (Бронзовый век).
	Bronze BronzeSummaryView `json:"bronze"`
	// 0.16: краткая сводка «Мрамора и форума» (Античность).
	Antiquity AntiquitySummaryView `json:"antiquity"`
	// 0.24: краткая сводка «Креста, замка и чумы» (Средневековье).
	Medieval MedievalSummaryView `json:"medieval"`
	// 0.26: краткая сводка «Пороха и типографий» (Раннее Новое время).
	EarlyModern EarlyModernSummaryView `json:"earlyModern"`
	// 0.30: краткая сводка «Пара и стали» (Индустриальная эра).
	Industrial IndustrialSummaryView `json:"industrial"`
	// 0.31: краткая сводка «Века тревог» (тревожность, цикл, споры).
	Anxiety AnxietySummaryView `json:"anxiety"`
	// 0.32: краткая сводка «Мировой арены» (напряжение, великие державы, кризисы).
	Arena ArenaSummaryView `json:"arena"`
	// 0.27: краткая сводка «Власти и смуты».
	Power PowerSummaryView `json:"power"`
	// 0.29: нейтральное Провидение основной игры (знамения небес).
	Providence *ProvidenceView `json:"providence,omitempty"`
	// 0.18: «Гусиный советник» и приветственное окно новой партии.
	Welcome bool             `json:"welcome,omitempty"`
	Advisor []AdvisorTipView `json:"advisor,omitempty"`
	// 0.21: краткая сводка «Племён и союзов» для обзора державы.
	Tribes TribesSummaryView `json:"tribes"`
	// 0.23: состояние отдельного режима симулятора бога.
	God *GodView `json:"god,omitempty"`
	// 0.34: «Наставник» — первые шаги новичка.
	Mentor MentorView `json:"mentor"`
}

type SettingsView struct {
	AutosaveDays int    `json:"autosaveDays"`
	ShowTips     bool   `json:"showTips"`
	DiscordRPC   bool   `json:"discordRpc"`
	Aggression   string `json:"aggression"`
	EventRate    int    `json:"eventRate"`
	DilemmaRate  int    `json:"dilemmaRate"`
	ResearchRate int    `json:"researchRate"`
	AutoResearch bool   `json:"autoResearch"`
	CountryCount int    `json:"countryCount"`
	Language     string `json:"language"`
	AutoPause    bool   `json:"autoPause"`
}

// settingsViewLocked показывает настройки для экрана: в партии — «нравы»
// текущего движка (они могли прийти из сейва), в меню — значения по умолчанию.
func (a *App) settingsViewLocked() SettingsView {
	rules := a.defaultRules.Normalized()
	if (a.screen == "game" || a.screen == "god") && a.game != nil && a.game.Engine != nil {
		rules = a.game.Engine.Rules.Normalized()
	}
	return SettingsView{
		AutosaveDays: a.autosaveDays,
		ShowTips:     a.showTips,
		DiscordRPC:   !a.discordOff,
		Aggression:   rules.Aggression,
		EventRate:    rules.EventRate,
		DilemmaRate:  rules.DilemmaRate,
		ResearchRate: rules.ResearchRate,
		AutoResearch: a.autoResearch,
		CountryCount: simulation.NormalizeCountryCount(a.countryCount),
		Language:     normalizeLanguage(a.language),
		AutoPause:    a.autoPause,
	}
}

type CoordView struct {
	Q int `json:"q"`
	R int `json:"r"`
}

type WeatherView struct {
	Q    int    `json:"q"`
	R    int    `json:"r"`
	Kind string `json:"kind"`
}

type StatsView struct {
	Population  int      `json:"population"`
	PopGrowth   float64  `json:"popGrowth"`
	GDP         float64  `json:"gdp"`
	Treasury    float64  `json:"treasury"`
	Laugh       float64  `json:"laugh"`
	WarCount    int      `json:"warCount"`
	Crises      int      `json:"crises"`
	Weariness   int      `json:"weariness"`
	Kitchen     string   `json:"kitchen"`
	GooseDays   int      `json:"gooseDays"`
	Aggression  int      `json:"aggression"`
	Chat        []string `json:"chat"`
	TributesIn  []string `json:"tributesIn"`
	TributesOut []string `json:"tributesOut"`

	ArmyTotal  float64 `json:"armyTotal"`
	ArmyLimit  int     `json:"armyLimit"`
	ArmyCount  int     `json:"armyCount"`
	ArmyUpkeep float64 `json:"armyUpkeep"`
}

type ResearchView struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Progress float64 `json:"progress"`
	Percent  int     `json:"percent"`
	Points   float64 `json:"points"`
	Cost     float64 `json:"cost"`
	Rate     float64 `json:"rate"`
	// 0.34: наука простаивает — советник рекомендует технологию в один клик.
	Idle            bool    `json:"idle,omitempty"`
	HintID          string  `json:"hintId,omitempty"`
	HintName        string  `json:"hintName,omitempty"`
	HintCost        float64 `json:"hintCost,omitempty"`
	HintDescription string  `json:"hintDescription,omitempty"`
	HintReason      string  `json:"hintReason,omitempty"`
	// 0.39: очередь исследований в шапке.
	QueueLen int    `json:"queueLen,omitempty"`
	NextName string `json:"nextName,omitempty"`
}

type CountryCard struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Color      string         `json:"color"`
	Archetype  string         `json:"archetype"`
	Era        string         `json:"era"`
	Population int            `json:"population"`
	GDP        float64        `json:"gdp"`
	Treasury   float64        `json:"treasury"`
	Resources  []ResourceLine `json:"resources"`
}

type ResourceLine struct {
	Key  string  `json:"key"`
	Name string  `json:"name"`
	Qty  float64 `json:"qty"`
}

type SaveMetaView struct {
	FileName    string  `json:"fileName"`
	Label       string  `json:"label"`
	Country     string  `json:"country"`
	Era         string  `json:"era"`
	Day         int     `json:"day"`
	GDP         float64 `json:"gdp"`
	Valid       bool    `json:"valid"`
	Legacy      bool    `json:"legacy,omitempty"`
	Autosave    bool    `json:"autosave"`
	God         bool    `json:"god,omitempty"`
	SavedAtText string  `json:"savedAtText"`
}

type MarkerView struct {
	Q        int    `json:"q"`
	R        int    `json:"r"`
	Owner    string `json:"owner"`
	Color    string `json:"color"`
	Strength int    `json:"strength"`
	Player   bool   `json:"player"`
	Selected bool   `json:"selected"`
	Moving   bool   `json:"moving"`
	PlayerID string `json:"playerArmyId,omitempty"` // ID полка игрока на гексе
	ArmyName string `json:"armyName,omitempty"`
	// 0.11: куда идёт выбранный полк (для линии маршрута и подсказки).
	HasDest  bool `json:"hasDest,omitempty"`
	DestQ    int  `json:"destQ,omitempty"`
	DestR    int  `json:"destR,omitempty"`
	DaysLeft int  `json:"daysLeft,omitempty"`
}

type YieldLine struct {
	Key   string  `json:"key"`
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

type BuildingLine struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Level int    `json:"level"`
}

type TileArmyView struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Display   string  `json:"display"`
	Owner     string  `json:"owner"`
	OwnerName string  `json:"ownerName"`
	Color     string  `json:"color"`
	Strength  float64 `json:"strength"`
	Morale    float64 `json:"morale"`
	Moving    bool    `json:"moving"`
	Player    bool    `json:"player"`
	Wins      int     `json:"wins"`
}

type ProvinceView struct {
	Q            int    `json:"q"`
	R            int    `json:"r"`
	Terrain      string `json:"terrain"`
	TerrainTitle string `json:"terrainTitle"`
	Population   int    `json:"population"`
	City         int    `json:"city"`
	CityTitle    string `json:"cityTitle"`
	// 0.9: город, благоустройство, устав и здания сословий.
	CityName             string                `json:"cityName,omitempty"`
	CityProsperity       int                   `json:"cityProsperity"`
	CitySpecialty        string                `json:"citySpecialty,omitempty"`
	CitySpecialtyTitle   string                `json:"citySpecialtyTitle,omitempty"`
	CitySpecialtyOptions []CitySpecialtyView   `json:"citySpecialtyOptions,omitempty"`
	CityBuildings        []CityBuiltView       `json:"cityBuildings,omitempty"`
	CityBuildingActive   string                `json:"cityBuildingActive,omitempty"`
	CityBuildingDays     int                   `json:"cityBuildingDays,omitempty"`
	CityBuildOptions     []CityBuildOptionView `json:"cityBuildOptions,omitempty"`
	CityLoyalty          float64               `json:"cityLoyalty,omitempty"`
	CityLoyaltyTitle     string                `json:"cityLoyaltyTitle,omitempty"`
	CityRebelStage       int                   `json:"cityRebelStage,omitempty"`
	CityLoyaltyReasons   []string              `json:"cityLoyaltyReasons,omitempty"`
	HasCapital           bool                  `json:"hasCapital"`
	Road                 bool                  `json:"road"`
	Coastal              bool                  `json:"coastal"`
	Weather              string                `json:"weather"`
	Landmark             string                `json:"landmark"`
	FeatureTitle         string                `json:"featureTitle,omitempty"`
	FeatureDesc          string                `json:"featureDesc,omitempty"`
	IsSea                bool                  `json:"isSea"`

	OwnerID    string `json:"ownerId"`
	OwnerName  string `json:"ownerName"`
	OwnerColor string `json:"ownerColor"`
	IsOwn      bool   `json:"isOwn"`
	IsTribe    bool   `json:"isTribe"`

	LogisticsPct int `json:"logisticsPct"`
	LogDist      int `json:"logDist"`
	LogReach     int `json:"logReach"`

	Buildings []BuildingLine `json:"buildings"`
	Orders    []string       `json:"orders"`
	Yield     []YieldLine    `json:"yield"`

	Armies         []TileArmyView `json:"armies,omitempty"`
	OccupierName   string         `json:"occupierName,omitempty"`
	Occupation     int            `json:"occupation,omitempty"`
	OccupationNeed int            `json:"occupationNeed,omitempty"`

	Unrest          int    `json:"unrest,omitempty"`
	UnrestMood      string `json:"unrestMood,omitempty"`
	FormerOwnerName string `json:"formerOwnerName,omitempty"`

	// Демография гекса: прирост в день и чистое переселение за перепись.
	PopGrowth float64 `json:"popGrowth"`
	PopFlow   int     `json:"popFlow"`

	// Великое чудо на гексе (0.5).
	WonderID     string `json:"wonderId,omitempty"`
	WonderTitle  string `json:"wonderTitle,omitempty"`
	WonderDesc   string `json:"wonderDesc,omitempty"`
	WonderEffect string `json:"wonderEffect,omitempty"`

	// Ресурсы игрока для доступности действий.
	Treasury      float64 `json:"treasury"`
	Wood          float64 `json:"wood"`
	Stone         float64 `json:"stone"`
	Wheat         float64 `json:"wheat"`
	RoadWoodCost  float64 `json:"roadWoodCost"`
	RoadStoneCost float64 `json:"roadStoneCost"`
	FairTreasury  float64 `json:"fairTreasuryCost"`
	FairWheat     float64 `json:"fairWheatCost"`
	CanBuild      bool    `json:"canBuild"`
	CanSetCapital bool    `json:"canSetCapital"`

	Tribe *TribeView `json:"tribe,omitempty"`
}

type TribeView struct {
	Name         string  `json:"name"`
	Population   int     `json:"population"`
	TraitTitle   string  `json:"traitTitle"`
	TraitDesc    string  `json:"traitDesc"`
	Attitude     int     `json:"attitude"`
	AttitudeTxt  string  `json:"attitudeTxt"`
	Trade        bool    `json:"trade"`
	TradeYield   string  `json:"tradeYield"`
	GiftCost     float64 `json:"giftCost"`
	CanGift      bool    `json:"canGift"`
	CanTrade     bool    `json:"canTrade"`
	CanBuyout    bool    `json:"canBuyout"`
	CanJoin      bool    `json:"canJoin"`
	ArmyStrength float64 `json:"armyStrength"`
	TribePower   float64 `json:"tribePower"`
	Staging      bool    `json:"staging,omitempty"` // 0.20: племя настороже, пока страна — «Дикое стойбище»
	Assessment   string  `json:"assessment"`
	JoinMin      int     `json:"joinMin"`
	BuyoutMin    int     `json:"buyoutMin"`
}

type OverviewView struct {
	RulerTitle  string       `json:"rulerTitle"`
	RulerQuirk  string       `json:"rulerQuirk"`
	QuirkDesc   string       `json:"quirkDesc"`
	Government  string       `json:"government"`
	Archetype   string       `json:"archetype"`
	Mood        float64      `json:"mood"`
	MoodNote    string       `json:"moodNote"`
	Estates     []EstateLine `json:"estates"`
	Wars        []string     `json:"wars"`
	Crises      []string     `json:"crises"`
	Headlines   []string     `json:"headlines"`
	GreatPeople []string     `json:"greatPeople"`
	Nickname    string       `json:"nickname"`
	GDPHistory  []float64    `json:"gdpHistory"`
	PopHistory  []int        `json:"popHistory"`
	Capital     string       `json:"capital"`
	Tiles       int          `json:"tiles"`
	ActiveMemes []string     `json:"activeMemes"`
	AdminCost   float64      `json:"adminCost"`
	ArmyUpkeep  float64      `json:"armyUpkeep"`

	// Демография: естественный прирост, переезды и «социальный лифт».
	PopGrowth      float64 `json:"popGrowth"`
	PopGrowthLast  int     `json:"popGrowthLast"`
	PopMoved       int     `json:"popMoved"`
	PopEstateDrift string  `json:"popEstateDrift"`

	// 0.5: праздник, великие стройки и изобретения.
	FestivalTitle    string `json:"festivalTitle,omitempty"`
	FestivalDays     int    `json:"festivalDays"`
	FestivalTotal    int    `json:"festivalTotal"`
	FestivalCooldown int    `json:"festivalCooldown"`
	WonderOrderTitle string `json:"wonderOrderTitle,omitempty"`
	WonderOrderDays  int    `json:"wonderOrderDays"`
	WondersBuilt     int    `json:"wondersBuilt"`
	InventionsDone   int    `json:"inventionsDone"`
	InventionsKnown  int    `json:"inventionsKnown"`

	// 0.6: Совет сословий и кредит.
	CouncilApproved   int     `json:"councilApproved"`
	CouncilMood       float64 `json:"councilMood"`
	LoanDebt          float64 `json:"loanDebt"`
	LoanDaysLeft      int     `json:"loanDaysLeft"`
	LoanDailyInterest float64 `json:"loanDailyInterest"`
	LoanRatePct       float64 `json:"loanRatePct"`

	// 0.7: двор, интриги и экспедиции.
	CourtFilled     int     `json:"courtFilled"`
	CourtTotal      int     `json:"courtTotal"`
	CourtSalary     float64 `json:"courtSalary"`
	SpySuccesses    int     `json:"spySuccesses"`
	SpyFailures     int     `json:"spyFailures"`
	SpyCooldown     int     `json:"spyCooldown"`
	ExpeditionsDone int     `json:"expeditionsDone"`
	Relics          int     `json:"relics"`
	ExpeditionTitle string  `json:"expeditionTitle,omitempty"`
	ExpeditionDays  int     `json:"expeditionDays"`

	// 0.8: вассалы, династические браки и Великий конгресс.
	Vassals        int    `json:"vassals"`
	RoyalTies      int    `json:"royalTies"`
	CongressActive bool   `json:"congressActive"`
	CongressTitle  string `json:"congressTitle,omitempty"`
	CongressDays   int    `json:"congressDays"`
	// 0.37 «Строительный центр»: площадки, свободные места, очередь и лучший гекс.
	BuildSites     int         `json:"buildSites,omitempty"`
	BuildSitesUsed int         `json:"buildSitesUsed,omitempty"`
	BuildFreeSlots int         `json:"buildFreeSlots,omitempty"`
	BuildBestQ     int         `json:"buildBestQ,omitempty"`
	BuildBestR     int         `json:"buildBestR,omitempty"`
	BuildBestTitle string      `json:"buildBestTitle,omitempty"`
	BuildQueue     []QueueLine `json:"buildQueue,omitempty"`
}

type EstateLine struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Loyalty float64 `json:"loyalty"`
	Share   float64 `json:"share"`
}

type DilemmaView struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
}

type IdeaPickView struct {
	Era   string     `json:"era"`
	Ideas []IdeaCard `json:"ideas"`
}

type IdeaCard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type AllyCallView struct {
	DefenderID   string `json:"defenderId"`
	DefenderName string `json:"defenderName"`
	AttackerID   string `json:"attackerId"`
	AttackerName string `json:"attackerName"`
}

type GameOverView struct {
	Win               bool     `json:"win"`
	Title             string   `json:"title"`
	Subtitle          string   `json:"subtitle"`
	WinnerName        string   `json:"winnerName"`
	Days              int      `json:"days"`
	Era               string   `json:"era"`
	Tiles             int      `json:"tiles"`
	Population        int      `json:"population"`
	GDP               float64  `json:"gdp"`
	Treasury          float64  `json:"treasury"`
	Techs             int      `json:"techs"`
	TechsTotal        int      `json:"techsTotal"`
	Laws              int      `json:"laws"`
	Ideas             int      `json:"ideas"`
	Achievements      int      `json:"achievements"`
	AchievementsTotal int      `json:"achievementsTotal"`
	Mutations         []string `json:"mutations"`
	Kind              string   `json:"kind"`
}

// ---------- Вспомогательные функции ----------

func formatGameDate(days int) string {
	year := 1000 + days/360
	month := (days/30)%12 + 1
	day := days%30 + 1
	months := []string{
		"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря",
	}
	return fmt.Sprintf("%d %s %d г.", day, months[month-1], year)
}

func formatAttitude(value int) string {
	word := "нейтральное"
	switch {
	case value >= 40:
		word = "дружелюбное"
	case value >= 15:
		word = "тёплое"
	case value <= -40:
		word = "враждебное"
	case value <= -15:
		word = "настороженное"
	}
	return fmt.Sprintf("%s (%+d)", word, value)
}

func enemyCount(e *simulation.Engine, countryID string) int {
	n := 0
	for _, w := range e.Wars {
		if w.Attacker == countryID || w.Defender == countryID {
			n++
		}
	}
	return n
}

func countryName(e *simulation.Engine, id string) string {
	name, _ := countryColorName(e, id)
	return name
}

func countryColorName(e *simulation.Engine, id string) (string, string) {
	if c := e.Countries[id]; c != nil {
		return c.Name, c.Color
	}
	return "Нейтральная земля", "#8a99ab"
}

func formatYieldList(yield map[string]float64) string {
	keys := make([]string, 0, len(yield))
	for k := range yield {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s +%g", simulation.ResourceTitle(k), yield[k]))
	}
	return strings.Join(parts, ", ")
}

// ---------- Сборка состояния ----------

func (a *App) stateLocked() State {
	st := State{
		Screen:          a.screen,
		Day:             a.game.Engine.Time,
		Date:            formatGameDate(a.game.Engine.Time),
		Playing:         a.playing,
		Speed:           a.speed,
		Toast:           ToastView{Seq: a.toastSeq, Text: a.toastText},
		Settings:        a.settingsViewLocked(),
		Seed:            a.seed,
		SelectedArmy:    a.selectedArmyID,
		AutoPauseReason: a.autoPauseReason,
	}
	if st.Screen == "" {
		st.Screen = "start"
	}
	if st.Screen == "god" {
		// 0.23: отдельный экран режима бога — без страны игрока и её окон.
		e := a.game.Engine
		st.WorldSig = a.worldSigLocked()
		st.God = a.godViewLocked()
		st.Markers = a.markersLocked(nil)
		for _, cell := range e.WeatherCells() {
			st.Weather = append(st.Weather, WeatherView{Q: cell.Q, R: cell.R, Kind: cell.Kind})
		}
		if a.selectedTile != nil && e.World != nil {
			if tile := e.World.TileAt(a.selectedTile[0], a.selectedTile[1]); tile != nil {
				ownerName, ownerColor := countryColorName(e, tile.Owner)
				pv := &ProvinceView{
					Q: tile.Q, R: tile.R, Terrain: string(tile.Terrain), TerrainTitle: tile.Terrain.Title(),
					Population: tile.Population, City: tile.City, Road: tile.Road,
					Coastal: e.World.IsCoastal(tile), Weather: e.TileWeather(tile.Q, tile.R),
					Landmark: tile.Landmark, OwnerID: tile.Owner, OwnerName: ownerName, OwnerColor: ownerColor,
					IsSea: tile.Terrain == simulation.TerrainSea,
				}
				st.Selected = pv
			}
		}
	} else if st.Screen != "game" {
		st.Saves = a.saveMetasLocked()
	} else {
		st.WorldSig = a.worldSigLocked()
		player := a.game.Engine.Countries[a.playerID]
		if player != nil {
			st.PlayerID = player.ID
			st.PlayerName = player.Name
			st.PlayerColor = player.Color
			st.Era = player.Era.String()
			st.EraKey = player.Era.Key()
			st.Stats = a.statsLocked(player)
			st.Dynasty = a.dynastySummaryLocked(player)
			st.Stone = a.stoneSummaryLocked(player)
			st.Bronze = a.bronzeSummaryLocked(player)
			st.Antiquity = a.antiquitySummaryLocked(player)
			st.Medieval = a.medievalSummaryLocked(player)
			st.EarlyModern = a.earlyModernSummaryLocked(player)
			st.Industrial = a.industrialSummaryLocked(player)
			st.Anxiety = a.anxietySummaryLocked(player)
			st.Arena = a.arenaSummaryLocked(player)
			st.Power = a.powerSummaryLocked(player)
			st.Providence = a.providenceViewLocked()
			st.Research = a.researchLocked(player)
			st.Mentor = a.mentorViewLocked(player)
			st.Overview = a.overviewLocked(player)
			st.Markers = a.markersLocked(player)
			st.Welcome = a.welcomePending
			st.Advisor = a.advisorLocked(player)
			// 0.39: самые срочные советы — первыми (AdvisorBar показывает три).
			sortAdvisorTips(st.Advisor)
			st.Tribes = a.tribesSummaryLocked(player)
			for _, b := range a.game.Engine.Battles {
				if b != nil && (b.AttackerID == player.ID || b.DefenderID == player.ID) {
					st.Battle = a.battleViewLocked(player, b)
					break
				}
			}
			st.Route = a.routeLocked()
			if a.selectedTile != nil {
				st.Selected = a.provinceLocked(player, a.selectedTile[0], a.selectedTile[1])
			}
			if player.PendingDilemma != "" && !a.gameOverNotified {
				if info, ok := simulation.LookupDilemma(player.PendingDilemma); ok {
					st.PendingDilemma = &DilemmaView{ID: info.ID, Title: info.Title, Text: info.Text, Options: info.Options}
				}
			}
			if player.PendingIdea != "" && !a.gameOverNotified {
				era, _ := simulation.ParseEra(player.PendingIdea)
				options := a.game.Engine.PendingIdeaOptions(player.ID)
				ideas := make([]IdeaCard, 0, len(options))
				for _, o := range options {
					ideas = append(ideas, IdeaCard{ID: o.ID, Name: o.Name, Description: o.Description})
				}
				st.PendingIdea = &IdeaPickView{Era: era.String(), Ideas: ideas}
			}
			if player.PendingCall != nil && !a.gameOverNotified {
				defName, _ := countryColorName(a.game.Engine, player.PendingCall.Defender)
				attName, _ := countryColorName(a.game.Engine, player.PendingCall.Attacker)
				st.AllyCall = &AllyCallView{
					DefenderID: player.PendingCall.Defender, DefenderName: defName,
					AttackerID: player.PendingCall.Attacker, AttackerName: attName,
				}
			}
			if winnerID, kind := a.game.Engine.Victory(); winnerID != "" && !a.continueAfterVictory && !a.gameOverNotified {
				st.GameOver = a.gameOverLocked(player, winnerID, kind)
				a.gameOverNotified = true
			}
			// погода на карте
			for _, cell := range a.game.Engine.WeatherCells() {
				st.Weather = append(st.Weather, WeatherView{Q: cell.Q, R: cell.R, Kind: cell.Kind})
			}
		}
	}
	if st.Screen == "select" {
		st.Countries = a.countryCardsLocked()
	}
	return st
}

func (a *App) countryCardsLocked() []CountryCard {
	ids := a.game.Engine.CountryIDs()
	cards := make([]CountryCard, 0, len(ids))
	for _, id := range ids {
		c := a.game.Engine.Countries[id]
		if c == nil {
			continue
		}
		card := CountryCard{
			ID: c.ID, Name: c.Name, Color: c.Color, Archetype: c.Archetype, Era: c.Era.String(),
			Population: c.Population, GDP: c.GDP, Treasury: c.Treasury,
		}
		for _, g := range simulation.Goods() {
			if res, ok := c.Resources[g.ID]; ok && res.Quantity > 0 {
				card.Resources = append(card.Resources, ResourceLine{Key: g.ID, Name: g.Name, Qty: res.Quantity})
			}
		}
		cards = append(cards, card)
	}
	return cards
}

func (a *App) statsLocked(c *simulation.Country) StatsView {
	e := a.game.Engine
	s := StatsView{
		Population: c.Population,
		PopGrowth:  e.PopulationGrowthPerDay(c),
		GDP:        c.GDP,
		Treasury:   c.Treasury,
		Laugh:      c.LaughPoints,
		Crises:     len(c.Crises),
		Weariness:  c.WarWeariness,
		Kitchen:    simulation.KitchenMoodLabel(c.WarWeariness),
		GooseDays:  c.GooseDays,
		Aggression: c.Aggression,
		ArmyTotal:  e.TotalArmyStrength(c.ID),
		ArmyLimit:  e.ArmyLimit(c.ID),
		ArmyCount:  len(e.CountryArmies(c.ID)),
	}
	s.ArmyUpkeep = s.ArmyTotal * simulation.ArmyUpkeepPerSoldier
	s.WarCount = enemyCount(e, c.ID)
	for _, id := range e.ChatMembers(c.ID) {
		if other := e.Countries[id]; other != nil {
			s.Chat = append(s.Chat, other.Name)
		}
	}
	in, out := e.CountryTributes(c.ID)
	for _, tr := range in {
		s.TributesIn = append(s.TributesIn, fmt.Sprintf("%s — %.1f казны/день, ещё %d дн.", countryName(e, tr.From), tr.Daily, tr.DaysLeft))
	}
	for _, tr := range out {
		s.TributesOut = append(s.TributesOut, fmt.Sprintf("%s — %.1f казны/день, ещё %d дн.", countryName(e, tr.To), tr.Daily, tr.DaysLeft))
	}
	return s
}

func (a *App) researchLocked(c *simulation.Country) ResearchView {
	r := ResearchView{}
	// 0.39: очередь исследований — показываем в шапке, сколько ещё в запасе.
	if n := len(c.ResearchQueue); n > 0 {
		r.QueueLen = n
		if next, ok := simulation.LookupTech(c.ResearchQueue[0]); ok {
			r.NextName = next.Name
		}
	}
	if c.Research == "" {
		// 0.34: наука простаивает — показываем рекомендацию советника, чтобы
		// новичок мог выбрать технологию в один клик, а не ждать напоминания.
		r.Idle = true
		if tech, ok := a.game.Engine.PickAutoResearch(c); ok {
			r.HintID = tech.ID
			r.HintName = tech.Name
			r.HintCost = tech.Cost
			r.HintDescription = tech.Description
			if tech.SetsEra != "" {
				r.HintReason = "Открывает новую эпоху"
			} else {
				r.HintReason = "Совет наставника"
			}
		}
		return r
	}
	if tech, ok := simulation.LookupTech(c.Research); ok && tech.Cost > 0 {
		r.ID = tech.ID
		r.Name = tech.Name
		r.Cost = tech.Cost
		r.Points = c.ResearchPoints
		r.Progress = c.ResearchPoints / tech.Cost
		if r.Progress > 1 {
			r.Progress = 1
		}
		r.Percent = int(r.Progress*100 + 0.5)
		r.Rate = a.game.Engine.ResearchPerTick(c)
	}
	return r
}

func (a *App) overviewLocked(c *simulation.Country) *OverviewView {
	e := a.game.Engine
	ov := &OverviewView{
		Government: c.Government,
		Archetype:  c.Archetype,
		Mood:       e.PublicMood(c),
		Headlines:  e.Newspaper(c),
		Nickname:   e.Nickname(c),
		GDPHistory: c.GDPHistory,
		PopHistory: c.PopHistory,
		AdminCost:  e.AdministrationCost(c),
		ArmyUpkeep: e.ArmyUpkeepCost(c),

		PopGrowth:     e.PopulationGrowthPerDay(c),
		PopGrowthLast: c.PopGrowthLast,
		PopMoved:      c.PopInternalMoved,

		FestivalCooldown: c.FestivalCooldown,
		WondersBuilt:     e.CountryWonders(c.ID),
		InventionsDone:   len(c.Inventions),
		InventionsKnown:  len(c.KnownInventions),

		CouncilApproved: c.CouncilApproved,
		CouncilMood:     e.CouncilLoyaltyMood(c),

		CourtTotal:      len(simulation.CourtSlots()),
		SpySuccesses:    c.SpySuccesses,
		SpyFailures:     c.SpyFailures,
		SpyCooldown:     c.SpyCooldown,
		ExpeditionsDone: c.ExpeditionsDone,
		Relics:          len(c.Relics),
	}
	e.EnsureCourt(c)
	ov.CourtSalary = math.Round(e.CourtSalary(c)*100) / 100
	for _, slot := range simulation.CourtSlots() {
		if e.CourtierInSlot(c, slot.ID) != nil {
			ov.CourtFilled++
		}
	}
	if c.Expedition != nil {
		ov.ExpeditionDays = c.Expedition.DaysLeft
		ov.ExpeditionTitle = c.Expedition.Destination
		if def, ok := simulation.LookupExpedition(c.Expedition.Destination); ok {
			ov.ExpeditionTitle = def.Title
		}
	}
	ov.RoyalTies = len(c.RoyalTies)
	for _, id := range e.CountryIDs() {
		if vc := e.Countries[id]; vc != nil && vc.Overlord == c.ID {
			ov.Vassals++
		}
	}
	if e.Congress != nil {
		ov.CongressActive = true
		ov.CongressDays = e.Congress.DaysLeft
		ov.CongressTitle = e.Congress.Topic
		if def, ok := simulation.LookupCongressTopic(e.Congress.Topic); ok {
			ov.CongressTitle = def.Title
		}
	}
	if c.Loan != nil {
		ov.LoanDebt = math.Round(c.Loan.Principal*100) / 100
		ov.LoanDaysLeft = c.Loan.DaysLeft
		ov.LoanDailyInterest = math.Round(c.Loan.Principal*c.Loan.DailyRate*100) / 100
		ov.LoanRatePct = math.Round(c.Loan.DailyRate*10000) / 100
	}
	if _, _, from, to, gap := e.EstateDrift(c); gap >= simulation.EstateMigrateMinGap {
		ov.PopEstateDrift = from + " → " + to
	}
	if c.Festival != "" && c.FestivalDays > 0 {
		if def, ok := simulation.LookupFestival(c.Festival); ok {
			ov.FestivalTitle, ov.FestivalTotal = def.Title, def.DurationDays
		} else {
			ov.FestivalTitle = c.Festival
		}
		ov.FestivalDays = c.FestivalDays
	}
	if c.WonderOrder != nil {
		ov.WonderOrderTitle = c.WonderOrder.Wonder
		if def, ok := simulation.LookupWonder(c.WonderOrder.Wonder); ok {
			ov.WonderOrderTitle = def.Title
		}
		ov.WonderOrderDays = c.WonderOrder.DaysLeft
	}
	if ov.Government == "" {
		ov.Government = "племенной строй"
	} else if gov, ok := simulation.LookupGovernment(ov.Government); ok {
		ov.Government = gov.Name
	}
	if c.Ruler != nil {
		ov.RulerTitle = simulation.RulerTitle(c.Ruler)
		if q, ok := simulation.LookupQuirk(c.Ruler.Quirk); ok {
			ov.RulerQuirk = q.Title
			ov.QuirkDesc = q.Description
		}
	} else {
		ov.RulerTitle = "нет правителя"
	}
	switch {
	case ov.Mood >= 65:
		ov.MoodNote = "+5% к производству и науке"
	case ov.Mood <= 35:
		ov.MoodNote = "−10% к производству, науке и войску"
	default:
		ov.MoodNote = "нейтральное настроение"
	}
	for _, st := range c.Estates {
		name := st.ID
		if est, ok := simulation.LookupEstate(st.ID); ok {
			name = est.Name
		}
		ov.Estates = append(ov.Estates, EstateLine{ID: st.ID, Name: name, Loyalty: st.Loyalty, Share: st.Share})
	}
	for _, w := range e.Wars {
		enemyID, score := "", w.Score
		switch {
		case w.Attacker == c.ID:
			enemyID = w.Defender
		case w.Defender == c.ID:
			enemyID = w.Attacker
			score = -score
		default:
			continue
		}
		lead := "равный бой"
		if score >= 10 {
			lead = fmt.Sprintf("перевес ваш (+%d)", score)
		} else if score <= -10 {
			lead = fmt.Sprintf("перевес у противника (%d)", score)
		}
		ov.Wars = append(ov.Wars, fmt.Sprintf("Война со страной «%s»: %s, идёт %d дн.", countryName(e, enemyID), lead, e.Time-w.StartedAt))
	}
	for _, state := range c.Crises {
		title := state.ID
		steps := 0
		for _, def := range simulation.CrisesCatalog() {
			if def.ID == state.ID {
				title = def.Title
				steps = len(def.Steps)
				break
			}
		}
		ov.Crises = append(ov.Crises, fmt.Sprintf("«%s» — шаг %d из %d", title, state.Step+1, steps))
	}
	for _, gp := range c.GreatPeople {
		if gp != nil {
			ov.GreatPeople = append(ov.GreatPeople, fmt.Sprintf("%s %s (%s)", gp.Role, gp.Name, gp.DefID))
		}
	}
	for _, meme := range e.ActiveMemes(c.ID) {
		if def, ok := simulation.LookupMeme(meme.ID); ok {
			ov.ActiveMemes = append(ov.ActiveMemes, def.Title)
		}
	}
	if e.World != nil {
		ov.Tiles = len(e.World.TilesByOwner(c.ID))
	}
	if cap := e.CapitalTile(c); cap != nil {
		ov.Capital = fmt.Sprintf("(%d; %d)", cap.Q, cap.R)
	}
	// 0.37: строительный центр страны.
	if e.Soften && e.World != nil {
		ov.BuildSites = e.ConstructionSites(c)
		bestFree := 0
		for _, tl := range e.World.TilesByOwner(c.ID) {
			if tl == nil || tl.Terrain == simulation.TerrainSea || tl.Tribe != nil {
				continue
			}
			free := simulation.BuildingSlots(tl, c.Era) - e.TileSlotUsage(c, tl)
			if free <= 0 {
				continue
			}
			ov.BuildFreeSlots += free
			if free > bestFree || (free == bestFree && tl.City > 0 && ov.BuildBestTitle == "") {
				bestFree = free
				ov.BuildBestQ, ov.BuildBestR = tl.Q, tl.R
				if tl.City > 0 {
					if name := simulation.CityNameFor(c, tl); name != "" {
						ov.BuildBestTitle = fmt.Sprintf("город %s (%d; %d)", name, tl.Q, tl.R)
					} else {
						ov.BuildBestTitle = fmt.Sprintf("город (%d; %d)", tl.Q, tl.R)
					}
				} else {
					ov.BuildBestTitle = fmt.Sprintf("гекс (%d; %d)", tl.Q, tl.R)
				}
			}
		}
		for i, o := range c.Construction {
			if !o.Council {
				ov.BuildSitesUsed++
			}
			name := o.Building
			if b, ok := simulation.LookupBuilding(o.Building); ok {
				name = b.Name
			}
			ov.BuildQueue = append(ov.BuildQueue, QueueLine{Index: i, Building: name, Q: o.TileQ, R: o.TileR, DaysLeft: o.DaysLeft, Council: o.Council})
		}
	}
	return ov
}

func (a *App) markersLocked(player *simulation.Country) []MarkerView {
	e := a.game.Engine
	// В режиме бога player == nil: все полки показываются чужими флажками.
	// Группируем полки по гексу И владельцу: на карте число показывает
	// только своя страна, а чужие полки видны скромными значками без цифр.
	type markerKey struct {
		q, r  int
		owner string
	}
	index := map[markerKey]int{}
	var markers []MarkerView
	for _, army := range e.Armies {
		if army == nil || army.Strength < 1 {
			continue
		}
		key := markerKey{q: army.Q, r: army.R, owner: army.Owner}
		idx, ok := index[key]
		if !ok {
			_, col := countryColorName(e, army.Owner)
			idx = len(markers)
			index[key] = idx
			markers = append(markers, MarkerView{Q: army.Q, R: army.R, Owner: army.Owner, Color: col, Strength: 0})
		}
		m := &markers[idx]
		m.Strength += int(army.Strength + 0.5)
		if player != nil && army.Owner == player.ID {
			m.Player = true
			m.Color = player.Color
			if m.PlayerID == "" || army.ID == a.selectedArmyID {
				m.PlayerID = army.ID
				m.ArmyName = army.Name
			}
		}
		if army.ID == a.selectedArmyID {
			m.Selected = true
		}
		if army.Moving {
			m.Moving = true
		}
	}
	for i := range markers {
		m := &markers[i]
		if !m.Player || m.PlayerID == "" {
			continue
		}
		if army := e.LookupArmy(m.PlayerID); army != nil && army.Moving && len(army.Path) > 0 {
			last := army.Path[len(army.Path)-1]
			m.HasDest = true
			m.DestQ, m.DestR = last.Q, last.R
			m.DaysLeft = army.MoveDaysLeft
		}
	}
	return markers
}

func (a *App) routeLocked() []CoordView {
	e := a.game.Engine
	if a.selectedArmyID == "" {
		return nil
	}
	army := e.LookupArmy(a.selectedArmyID)
	if army == nil || army.Owner != a.playerID || army.Strength < 1 {
		return nil
	}
	route := make([]CoordView, 0, len(army.Path)+1)
	for _, step := range army.Path {
		route = append(route, CoordView{Q: step.Q, R: step.R})
	}
	return route
}

func (a *App) provinceLocked(player *simulation.Country, q, r int) *ProvinceView {
	e := a.game.Engine
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return nil
	}
	ownerName, ownerColor := countryColorName(e, tile.Owner)
	pv := &ProvinceView{
		Q: tile.Q, R: tile.R, Terrain: string(tile.Terrain), TerrainTitle: tile.Terrain.Title(),
		Population: tile.Population, City: tile.City, Road: tile.Road,
		Coastal: e.World.IsCoastal(tile), Weather: e.TileWeather(tile.Q, tile.R),
		Landmark: tile.Landmark, OwnerID: tile.Owner, OwnerName: ownerName, OwnerColor: ownerColor,
		IsOwn: tile.Owner == player.ID, IsSea: tile.Terrain == simulation.TerrainSea,
		Treasury:     player.Treasury,
		RoadWoodCost: simulation.RoadWoodCost, RoadStoneCost: simulation.RoadStoneCost,
		FairTreasury: simulation.FairTreasuryCost, FairWheat: simulation.FairWheatCost,
	}
	if pv.City > 0 {
		pv.CityTitle = simulation.CityLevelTitle(pv.City)
	}
	if tile.Owner != "" {
		if owner := e.Countries[tile.Owner]; owner != nil {
			pv.HasCapital = owner.HasCapital && owner.CapitalQ == tile.Q && owner.CapitalR == tile.R
		}
	}
	if tile.Feature != "" {
		if f, ok := simulation.LookupFeature(tile.Feature); ok {
			pv.FeatureTitle, pv.FeatureDesc = f.Title, f.Description
		}
	}
	if tile.Wonder != "" {
		if w, ok := simulation.LookupWonder(tile.Wonder); ok {
			pv.WonderID, pv.WonderTitle, pv.WonderDesc, pv.WonderEffect = w.ID, w.Title, w.Description, w.Effect
		} else {
			pv.WonderID = tile.Wonder
		}
	}
	a.fillCityLocked(pv, player, tile)
	if res, ok := player.Resources["wood"]; ok {
		pv.Wood = res.Quantity
	}
	if res, ok := player.Resources["stone"]; ok {
		pv.Stone = res.Quantity
	}
	if res, ok := player.Resources["wheat"]; ok {
		pv.Wheat = res.Quantity
	}
	if c := e.Countries[tile.Owner]; c != nil {
		pv.LogisticsPct = int(e.LogisticsMultiplier(c, tile)*100 + 0.5)
		pv.LogDist = e.LogisticsDistance(c, tile)
		pv.LogReach = simulation.LogisticsReach(c)
		if tile.Tribe == nil {
			pv.PopGrowth = float64(tile.Population) * e.TilePopulationGrowthRate(c, tile)
			pv.PopFlow = tile.PopFlow
		}
	}
	if pv.IsSea {
		return pv
	}
	if tile.Tribe != nil {
		pv.IsTribe = true
		pv.Tribe = a.tribeLocked(player, tile)
		return pv
	}
	for _, id := range tile.Buildings {
		name, level := id, 0
		if b, ok := simulation.LookupBuilding(id); ok {
			name, level = b.Name, b.Level
		}
		pv.Buildings = append(pv.Buildings, BuildingLine{ID: id, Name: name, Level: level})
	}
	if tile.Owner != "" {
		if owner := e.Countries[tile.Owner]; owner != nil {
			for _, order := range owner.Construction {
				if order.TileQ == tile.Q && order.TileR == tile.R {
					name := order.Building
					if b, ok := simulation.LookupBuilding(order.Building); ok {
						name = b.Name
					}
					pv.Orders = append(pv.Orders, fmt.Sprintf("%s (%d дн.)", name, order.DaysLeft))
				}
			}
		}
	}
	keys := make([]string, 0, len(tile.Yield))
	for k := range tile.Yield {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		pv.Yield = append(pv.Yield, YieldLine{Key: k, Name: simulation.ResourceTitle(k), Value: tile.Yield[k]})
	}
	for _, army := range e.Armies {
		if army == nil || army.Strength < 1 || army.Q != tile.Q || army.R != tile.R {
			continue
		}
		on, col := countryColorName(e, army.Owner)
		pv.Armies = append(pv.Armies, TileArmyView{
			ID: army.ID, Name: army.Name, Display: simulation.ArmyTitle(army), Owner: army.Owner, OwnerName: on,
			Color: col, Strength: army.Strength, Morale: army.Morale, Moving: army.Moving,
			Player: army.Owner == player.ID, Wins: army.Wins,
		})
	}
	if tile.Occupier != "" {
		pv.OccupierName, _ = countryColorName(e, tile.Occupier)
		pv.Occupation = tile.Occupation
		pv.OccupationNeed = tile.OccupationNeed
	}
	pv.Unrest = tile.Unrest
	if tile.Unrest > 0 {
		pv.UnrestMood = simulation.UnrestMood(tile.Unrest)
		if tile.FormerOwner != "" {
			pv.FormerOwnerName, _ = countryColorName(e, tile.FormerOwner)
		}
	}
	pv.CanBuild = pv.IsOwn
	pv.CanSetCapital = pv.IsOwn && !pv.HasCapital
	return pv
}

func (a *App) tribeLocked(player *simulation.Country, tile *simulation.Tile) *TribeView {
	e := a.game.Engine
	t := tile.Tribe
	tv := &TribeView{
		Name: t.Name, Population: t.Population,
		TraitTitle: simulation.TribeTraitTitle(t.Trait), TraitDesc: simulation.TribeTraitDescription(t.Trait),
		Attitude: t.Attitude[player.ID], AttitudeTxt: formatAttitude(t.Attitude[player.ID]),
		Trade: t.Trade[player.ID], GiftCost: simulation.GiftCost(t),
		ArmyStrength: e.TribeAttackStrength(player.ID, tile.Q, tile.R),
		TribePower:   e.TribePowerFor(player.ID, t, tile.Terrain),
		Staging:      e.Soften && player.Era == simulation.EraStone && player.StoneStage == 0,
		JoinMin:      simulation.JoinMinAttitude, BuyoutMin: simulation.BuyoutMinAttitude,
	}
	if tv.Trade {
		tv.TradeYield = formatYieldList(tile.Yield)
	}
	tv.CanGift = tv.Attitude < simulation.MaxAttitude
	tv.CanTrade = tv.Attitude >= simulation.TradeMinAttitude && !tv.Trade
	tv.CanBuyout = tv.Trade && tv.Attitude >= simulation.BuyoutMinAttitude
	tv.CanJoin = tv.Attitude >= simulation.JoinMinAttitude
	tv.Assessment = simulation.WarAssessment(tv.ArmyStrength, tv.TribePower)
	return tv
}

func (a *App) gameOverLocked(player *simulation.Country, winnerID, kind string) *GameOverView {
	e := a.game.Engine
	win := winnerID == player.ID
	winnerName := winnerID
	if w := e.Countries[winnerID]; w != nil {
		winnerName = w.Name
	}
	gv := &GameOverView{
		Win: win, WinnerName: winnerName, Kind: kind,
		Days: e.Time, Era: player.Era.String(),
		Tiles:      len(e.World.TilesByOwner(player.ID)),
		Population: player.Population, GDP: player.GDP, Treasury: player.Treasury,
		Techs: len(player.Techs), TechsTotal: len(simulation.Technologies()),
		Laws: len(player.Laws), Ideas: len(player.Ideas),
		Achievements: len(player.Achievements), AchievementsTotal: len(simulation.AchievementsCatalog()),
	}
	for _, id := range player.Mutations {
		name := id
		if m, ok := simulation.LookupMutation(id); ok {
			name = m.Name
		}
		gv.Mutations = append(gv.Mutations, name)
	}
	switch kind {
	case simulation.VictoryLaugh:
		target := int(e.LaughTarget(winnerID))
		if win {
			gv.Subtitle = fmt.Sprintf("Ваша страна набрала %d очков смеха и стала Цивилизацией юмористов!", target)
		} else {
			gv.Subtitle = fmt.Sprintf("Страна «%s» набрала %d очков смеха и первой стала Цивилизацией юмористов.", winnerName, target)
		}
	case simulation.VictoryScience:
		target := e.ScienceTarget(winnerID)
		if win {
			gv.Subtitle = fmt.Sprintf("Ваша страна довела до конца научную программу (технологий: %d) и достигла научной гегемонии!", target)
		} else {
			gv.Subtitle = fmt.Sprintf("Страна «%s» первой довела до конца научную программу (технологий: %d) и достигла научной гегемонии.", winnerName, target)
		}
	case simulation.VictoryDiplomacy:
		if win {
			gv.Subtitle = "Ваша страна объединила мир союзами и торговыми договорами и победила дипломатически!"
		} else {
			gv.Subtitle = fmt.Sprintf("Страна «%s» добилась дипломатической победы: союзы, торговля и мир со всеми.", winnerName)
		}
	case simulation.VictoryMilitary:
		if win {
			gv.Subtitle = "Ваша страна подмяла под себя большую часть мира и установила военную гегемонию!"
		} else {
			gv.Subtitle = fmt.Sprintf("Страна «%s» захватила большую часть мира и установила военную гегемонию.", winnerName)
		}
	default:
		if win {
			gv.Subtitle = "Ваша страна первой вступила в индустриальную эру и стала экономическим лидером мира!"
		} else {
			gv.Subtitle = fmt.Sprintf("Страна «%s» первой вступила в индустриальную эру и вырвалась в экономические лидеры.", winnerName)
		}
	}
	if win {
		gv.Title = "ПОБЕДА!"
	} else {
		gv.Title = "ПОРАЖЕНИЕ"
	}
	return gv
}
