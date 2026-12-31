package simulation

// Resource — запас ресурса в стране.
type Resource struct {
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
}

// Country — государство в симуляции.
type Country struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	Color        string               `json:"color"`
	Archetype    string               `json:"archetype,omitempty"` // шаблон, по которому создана страна
	Era          Era                  `json:"era"`                 // своя эпоха у каждой страны
	GDP          float64              `json:"gdp"`
	Treasury     float64              `json:"treasury"`
	Resources    map[string]*Resource `json:"resources"`
	Population   int                  `json:"population"`
	Construction []ConstructionOrder  `json:"construction,omitempty"`

	// Политика: форма правления, сословия и их привилегии.
	Government         string         `json:"government,omitempty"`
	GovernmentCooldown int            `json:"government_cooldown,omitempty"`
	Estates            []*EstateState `json:"estates,omitempty"`
	Privileges         []string       `json:"privileges,omitempty"`

	// Законы (реформы).
	Laws           []string       `json:"laws,omitempty"`          // принятые законы
	EnactingLaw    string         `json:"enacting_law,omitempty"`  // закон, который сейчас принимается
	LawDaysLeft    int            `json:"law_days_left,omitempty"` // дней до принятия
	LawCooldown    int            `json:"law_cooldown,omitempty"`  // дней до следующей реформы
	Ideas          []string       `json:"ideas,omitempty"`         // национальные идеи
	PendingIdea    string         `json:"pending_idea,omitempty"`  // эпоха, для которой игрок выбирает идею
	GreatPeople    []*GreatPerson `json:"great_people,omitempty"`
	Crises         []*CrisisState `json:"crises,omitempty"`
	CrisesSurvived int            `json:"crises_survived,omitempty"`
	Achievements   []string       `json:"achievements,omitempty"`

	// Столица, логистика и история для интерфейса.
	CapitalQ   int       `json:"capital_q,omitempty"`
	CapitalR   int       `json:"capital_r,omitempty"`
	HasCapital bool      `json:"has_capital,omitempty"`
	GDPHistory []float64 `json:"gdp_history,omitempty"`
	PopHistory []int     `json:"pop_history,omitempty"`

	// Изменение запасов за последний тик (для окна «Рынок»).
	LastStock  map[string]float64 `json:"last_stock,omitempty"`
	StockDelta map[string]float64 `json:"stock_delta,omitempty"`

	// Живой рынок: автоторговля по товарам и целевые запасы.
	AutoTrade   map[string]bool    `json:"auto_trade,omitempty"`
	TradeTarget map[string]float64 `json:"trade_target,omitempty"`

	// Налоговая политика: low / normal / high / draconian ("" = normal).
	TaxRate     string `json:"tax_rate,omitempty"`
	TaxCooldown int    `json:"tax_cooldown,omitempty"`

	// Демография: дробный остаток прироста, итоги последней переписи и
	// накопленный сдвиг сословий для летописи.
	PopCarry         float64 `json:"pop_carry,omitempty"`
	PopGrowthLast    int     `json:"pop_growth_last,omitempty"`
	PopInternalMoved int     `json:"pop_internal_moved,omitempty"`
	EstateShiftAcc   float64 `json:"estate_shift_acc,omitempty"`

	// 0.5: лаборатория абсурда, праздники и великие стройки.
	Inventions         []string     `json:"inventions,omitempty"`          // внедрённые безумные изобретения
	KnownInventions    []string     `json:"known_inventions,omitempty"`    // изобретено, ждёт решения игрока
	ArchivedInventions []string     `json:"archived_inventions,omitempty"` // сдано в архив курьёзов
	InventionPoints    float64      `json:"invention_points,omitempty"`    // очки абсурда до следующего открытия
	InventionCooldown  int          `json:"invention_cooldown,omitempty"`  // дней до следующего открытия
	Festival           string       `json:"festival,omitempty"`            // активный праздник
	FestivalDays       int          `json:"festival_days,omitempty"`       // сколько дней ещё идёт
	FestivalCooldown   int          `json:"festival_cooldown,omitempty"`   // дней до следующего праздника
	FestivalsHeld      int          `json:"festivals_held,omitempty"`      // сколько праздников устроено
	WonderOrder        *WonderOrder `json:"wonder_order,omitempty"`        // текущая великая стройка страны

	// 0.6: совет сословий и банки/кредиты.
	CouncilApproved int `json:"council_approved,omitempty"` // сколько реформ одобрено Советом сословий
	// 0.10: петиции сословий в Совете (постройки, улучшения, городские здания, проекты).
	CouncilPetitions   int                `json:"council_petitions,omitempty"`    // сколько петиций проведено через Совет
	CouncilProposals   []*CouncilProposal `json:"council_proposals,omitempty"`    // активные петиции сословий
	CouncilProposalSeq int                `json:"council_proposal_seq,omitempty"` // счётчик ID петиций
	Loan               *Loan              `json:"loan,omitempty"`                 // текущий кредит страны (один за раз)
	LoanDefaults       int                `json:"loan_defaults,omitempty"`        // сколько раз кредит продлевали на кабальных условиях
	LoansTaken         int                `json:"loans_taken,omitempty"`          // всего взято кредитов
	LoansRepaid        int                `json:"loans_repaid,omitempty"`         // всего погашено кредитов

	// 0.7: придворные, тайная канцелярия и экспедиции.
	Court           []*Courtier      `json:"court,omitempty"`            // придворные и кандидаты
	SpyCooldown     int              `json:"spy_cooldown,omitempty"`     // дней до следующей операции
	SpySuccesses    int              `json:"spy_successes,omitempty"`    // удачных операций
	SpyFailures     int              `json:"spy_failures,omitempty"`     // провалов
	Expedition      *ExpeditionState `json:"expedition,omitempty"`       // текущая экспедиция
	Relics          []string         `json:"relics,omitempty"`           // привезённые диковины
	ExpeditionsDone int              `json:"expeditions_done,omitempty"` // завершённых экспедиций

	// 0.8: вассалы, династические браки и Великий конгресс.
	Overlord          string   `json:"overlord,omitempty"`           // сюзерен, если страна — вассал
	VassalIntegration int      `json:"vassal_integration,omitempty"` // дни интеграции в сюзерена
	RoyalTies         []string `json:"royal_ties,omitempty"`         // страны, связанные династическим браком
	MarriageCooldown  int      `json:"marriage_cooldown,omitempty"`  // дней до следующего брака
	CongressVotes     int      `json:"congress_votes,omitempty"`     // голосов в Великом конгрессе
	CongressWins      int      `json:"congress_wins,omitempty"`      // побед на Конгрессе
	AnnexedVassals    int      `json:"annexed_vassals,omitempty"`    // присоединённых вассалов

	// Войска.
	ArmyCounter int `json:"army_counter,omitempty"` // сколько полков уже сформировано
	// 0.36 «Тыл и довольство»: сколько дней подряд полки сидят без снабжения
	// (0 — снабжение в порядке) и сколько дней подряд городам не хватает
	// обязательных товаров (еды или одежды).
	ArmyUnsupplied   int `json:"army_unsupplied,omitempty"`
	CityNeedsDeficit int `json:"city_needs_deficit,omitempty"`
	// 0.11: счётчики битв для достижений и летописи.
	BattlesWon      int `json:"battles_won,omitempty"`      // выигранных битв
	GooseShouts     int `json:"goose_shouts,omitempty"`     // применённых «Гусиных кличей»
	PyrrhicWins     int `json:"pyrrhic_wins,omitempty"`     // побед с потерей больше половины сил
	OutnumberedWins int `json:"outnumbered_wins,omitempty"` // побед над заметно превосходящим врагом

	// Война по-экохихински: бурчание на кухнях, наглость и трофейный гусь.
	WarWeariness int            `json:"war_weariness,omitempty"` // 0..100 — «бурчание на кухнях»
	KitchenStage int            `json:"kitchen_stage,omitempty"` // сколько порогов бурчания уже отыграно
	Aggression   int            `json:"aggression,omitempty"`    // 0..100 — «наглость» для соседского чата
	GooseDays    int            `json:"goose_days,omitempty"`    // сколько дней ещё радует трофейный гусь
	ChatSig      string         `json:"chat_sig,omitempty"`      // состав соседского чата против страны
	PendingCall  *AllyCallState `json:"pending_call,omitempty"`  // союзник просит помощи у игрока

	// Дипломатия между странами.
	Relations     map[string]int `json:"relations,omitempty"`      // отношение к другим странам (-100..100)
	Allies        []string       `json:"allies,omitempty"`         // союзники
	TradePartners []string       `json:"trade_partners,omitempty"` // торговые партнёры
	Truces        map[string]int `json:"truces,omitempty"`         // дни перемирия с другой страной

	// Наука и мутации.
	Techs          []string `json:"techs,omitempty"`           // изученные технологии
	Mutations      []string `json:"mutations,omitempty"`       // найденные мутации
	Research       string   `json:"research,omitempty"`        // текущая исследуемая технология
	ResearchPoints float64  `json:"research_points,omitempty"` // накопленные очки на неё
	// 0.39: очередь исследований — следующие технологии после текущей.
	ResearchQueue []string `json:"research_queue,omitempty"`
	// 0.32.1: «Гусиный советник» — только стартовая помощь: после ручного
	// выбора темы или трёх автоподсказок наука переходит в руки игрока.
	PlayerResearchManual bool `json:"player_research_manual,omitempty"`
	AutoResearchPicks    int  `json:"auto_research_picks,omitempty"`

	// 0.18: когда в последний раз срабатывало случайное событие (день) —
	// одно и то же событие не спамит каждый месяц.
	LastEvents map[string]int `json:"last_events,omitempty"`

	// Атмосфера и сюжет.
	LaughPoints     float64       `json:"laugh_points,omitempty"` // очки смеха
	Ruler           *Ruler        `json:"ruler,omitempty"`        // правитель с причудой
	PendingDilemma  string        `json:"pending_dilemma,omitempty"`
	DilemmaCooldown int           `json:"dilemma_cooldown,omitempty"` // дней до следующей дилеммы
	PendingEchoes   []PendingEcho `json:"pending_echoes,omitempty"`
	TribeGifts      []string      `json:"tribe_gifts,omitempty"` // перенятые дары племён

	// 0.13: «Корона и кровь» — династия, наследники, регентство, заговоры и унии.
	DynastyReady       bool           `json:"dynasty_ready,omitempty"`
	DynastyPrestige    int            `json:"dynasty_prestige,omitempty"` // 0..100 — престиж правящего дома
	Heirs              []*Heir        `json:"heirs,omitempty"`            // наследники и преемники
	HeirSeq            int            `json:"heir_seq,omitempty"`
	Regency            *RegencyState  `json:"regency,omitempty"`    // регентство при малолетнем правителе
	Election           *ElectionState `json:"election,omitempty"`   // выборы в выборной монархии
	Pretenders         []*Pretender   `json:"pretenders,omitempty"` // претенденты и заговорщики
	PretenderSeq       int            `json:"pretender_seq,omitempty"`
	RulerChanges       int            `json:"ruler_changes,omitempty"`      // смен правителя пережито
	RegenciesSurvived  int            `json:"regencies_survived,omitempty"` // успешно завершённых регентств
	PlotsFoiled        int            `json:"plots_foiled,omitempty"`       // раскрытых заговоров
	HeirsEducated      int            `json:"heirs_educated,omitempty"`     // воспитанных наследников
	UnionsFormed       int            `json:"unions_formed,omitempty"`      // заключённых личных уний
	AnnexedUnions      int            `json:"annexed_unions,omitempty"`     // мирно присоединённых уний
	Usurpations        int            `json:"usurpations,omitempty"`        // переворотов и узурпаций
	CoronationCooldown int            `json:"coronation_cooldown,omitempty"`

	// 0.14: «Первый огонь» — стадии Каменного века, тотем, шаман, охота и пещеры.
	StoneReady  bool   `json:"stone_ready,omitempty"`
	StoneStage  int    `json:"stone_stage,omitempty"`  // 0..3
	StonePoints int    `json:"stone_points,omitempty"` // очки древности за действия
	StoneTotem  string `json:"stone_totem,omitempty"`
	// 0.34: «Наставник» — награды за первые задачи (claimed) и бонус выпускника.
	MentorClaimed       []string     `json:"mentor_claimed,omitempty"`
	MentorGraduated     bool         `json:"mentor_graduated,omitempty"`
	StoneShaman         *StoneShaman `json:"stone_shaman,omitempty"`
	StoneRitualCooldown int          `json:"stone_ritual_cooldown,omitempty"`
	StoneHunt           *StoneHunt   `json:"stone_hunt,omitempty"`
	StoneHuntHelp       int          `json:"stone_hunt_help,omitempty"`
	StoneHuntHelpBy     string       `json:"stone_hunt_help_by,omitempty"`
	StoneTrophies       []string     `json:"stone_trophies,omitempty"`
	StoneMurals         []string     `json:"stone_murals,omitempty"`
	StoneRitualsDone    int          `json:"stone_rituals_done,omitempty"`
	StoneHuntsDone      int          `json:"stone_hunts_done,omitempty"`
	StoneHuntsFailed    int          `json:"stone_hunts_failed,omitempty"`
	StoneArtistsSent    int          `json:"stone_artists_sent,omitempty"`
	StoneKinTribes      int          `json:"stone_kin_tribes,omitempty"`

	// 0.15: «Бронза и клинопись» — стадии Бронзового века, писец, таблички,
	// колесницы и караваны.
	BronzeReady           bool           `json:"bronze_ready,omitempty"`
	BronzeStage           int            `json:"bronze_stage,omitempty"` // 0..3
	BronzePoints          int            `json:"bronze_points,omitempty"`
	BronzeScribe          *BronzeScribe  `json:"bronze_scribe,omitempty"`
	BronzeTablets         []string       `json:"bronze_tablets,omitempty"`
	BronzeChariots        int            `json:"bronze_chariots,omitempty"`
	BronzeChariotCooldown int            `json:"bronze_chariot_cooldown,omitempty"`
	BronzeCaravan         *BronzeCaravan `json:"bronze_caravan,omitempty"`
	BronzeCaravansDone    int            `json:"bronze_caravans_done,omitempty"`
	BronzeCaravansFailed  int            `json:"bronze_caravans_failed,omitempty"`
	BronzeParades         int            `json:"bronze_parades,omitempty"`

	// 0.16: «Мрамор и форум» — стадии Античности, философская школа,
	// мраморные шедевры, триумфы и великие посольства.
	AntiquityReady           bool              `json:"antiquity_ready,omitempty"`
	AntiquityStage           int               `json:"antiquity_stage,omitempty"` // 0..3
	AntiquityPoints          int               `json:"antiquity_points,omitempty"`
	AntiquitySchool          string            `json:"antiquity_school,omitempty"`
	AntiquityMonuments       []string          `json:"antiquity_monuments,omitempty"`
	AntiquityTriumphCooldown int               `json:"antiquity_triumph_cooldown,omitempty"`
	AntiquityTriumphs        int               `json:"antiquity_triumphs,omitempty"`
	AntiquityEmbassy         *AntiquityEmbassy `json:"antiquity_embassy,omitempty"`
	AntiquityEmbassiesDone   int               `json:"antiquity_embassies_done,omitempty"`
	AntiquityEmbassiesFailed int               `json:"antiquity_embassies_failed,omitempty"`

	// 0.24: «Крест, замок и чума» — стадии Средневековья, путь короны,
	// твердыни, турниры, великие ярмарки и Чёрная смерть.
	MedievalReady              bool          `json:"medieval_ready,omitempty"`
	MedievalStage              int           `json:"medieval_stage,omitempty"` // 0..3
	MedievalPoints             int           `json:"medieval_points,omitempty"`
	MedievalPath               string        `json:"medieval_path,omitempty"`
	MedievalKeeps              []string      `json:"medieval_keeps,omitempty"`
	MedievalTournamentCooldown int           `json:"medieval_tournament_cooldown,omitempty"`
	MedievalTournaments        int           `json:"medieval_tournaments,omitempty"`
	MedievalFair               *MedievalFair `json:"medieval_fair,omitempty"`
	MedievalFairsDone          int           `json:"medieval_fairs_done,omitempty"`
	MedievalFairsFailed        int           `json:"medieval_fairs_failed,omitempty"`
	PlagueActive               bool          `json:"plague_active,omitempty"`
	PlagueDays                 int           `json:"plague_days,omitempty"`
	PlagueQuarantine           int           `json:"plague_quarantine,omitempty"`
	PlagueQuarantined          bool          `json:"plague_quarantined,omitempty"`
	PlagueSeen                 bool          `json:"plague_seen,omitempty"`
	PlagueDeaths               int           `json:"plague_deaths,omitempty"`
	PlagueSurvived             int           `json:"plague_survived,omitempty"`

	// 0.26: «Порох и типографии» — стадии Раннего Нового времени, путь
	// развития, институты, королевские займы, экспедиции и ересь.
	EarlyModernReady             bool                   `json:"early_modern_ready,omitempty"`
	EarlyModernStage             int                    `json:"early_modern_stage,omitempty"` // 0..3
	EarlyModernPoints            int                    `json:"early_modern_points,omitempty"`
	EarlyModernPath              string                 `json:"early_modern_path,omitempty"`
	EarlyModernInstitutions      []string               `json:"early_modern_institutions,omitempty"`
	EarlyModernLoanCooldown      int                    `json:"early_modern_loan_cooldown,omitempty"`
	EarlyModernLoans             int                    `json:"early_modern_loans,omitempty"`
	EarlyModernExpedition        *EarlyModernExpedition `json:"early_modern_expedition,omitempty"`
	EarlyModernExpeditionsDone   int                    `json:"early_modern_expeditions_done,omitempty"`
	EarlyModernExpeditionsFailed int                    `json:"early_modern_expeditions_failed,omitempty"`
	Heresy                       float64                `json:"heresy,omitempty"`
	HeresyStance                 string                 `json:"heresy_stance,omitempty"`

	// 0.30: «Пар и сталь» — стадии Индустриальной эры, путь развития,
	// предприятия, железные дороги и рабочее движение.
	IndustrialReady       bool               `json:"industrial_ready,omitempty"`
	IndustrialStage       int                `json:"industrial_stage,omitempty"` // 0..3
	IndustrialPoints      int                `json:"industrial_points,omitempty"`
	IndustrialPath        string             `json:"industrial_path,omitempty"`
	IndustrialEnterprises []string           `json:"industrial_enterprises,omitempty"`
	IndustrialRailway     *IndustrialRailway `json:"industrial_railway,omitempty"`
	IndustrialRailways    int                `json:"industrial_railways,omitempty"`
	LaborMovement         float64            `json:"labor_movement,omitempty"`
	LaborStance           string             `json:"labor_stance,omitempty"`

	// 0.31: «Век тревог» — общественное напряжение, городская санитария,
	// трудовые споры с требованиями, пакты с движениями и пережитые циклы.
	AnxietyReady          bool           `json:"anxiety_ready,omitempty"`
	SocialAnxiety         float64        `json:"social_anxiety,omitempty"`
	Sanitation            float64        `json:"sanitation,omitempty"`
	AnxietyCooldowns      map[string]int `json:"anxiety_cooldowns,omitempty"`
	LaborDispute          *LaborDispute  `json:"labor_dispute,omitempty"`
	LaborDisputeNextDay   int            `json:"labor_dispute_next_day,omitempty"`
	LaborDisputesStarted  int            `json:"labor_disputes_started,omitempty"`
	LaborDisputesResolved int            `json:"labor_disputes_resolved,omitempty"`
	LaborStrikesTotal     int            `json:"labor_strikes_total,omitempty"`
	LaborConcessions      int            `json:"labor_concessions,omitempty"`
	MovementPact          string         `json:"movement_pact,omitempty"`
	MovementPactCooldown  int            `json:"movement_pact_cooldown,omitempty"`
	BoomsSeen             int            `json:"booms_seen,omitempty"`
	PanicsSeen            int            `json:"panics_seen,omitempty"`

	// 0.32: «Мировая арена» — великие державы, сферы влияния, кризисы и конференции.
	ArenaReady          bool `json:"arena_ready,omitempty"`
	ArenaCrisesHandled  int  `json:"arena_crises_handled,omitempty"`
	ArenaHardline       int  `json:"arena_hardline,omitempty"`
	ArenaCompromises    int  `json:"arena_compromises,omitempty"`
	ArenaSummitsHeld    int  `json:"arena_summits_held,omitempty"`
	ArenaSpheres        int  `json:"arena_spheres,omitempty"`
	ArenaClaimsMade     int  `json:"arena_claims_made,omitempty"`
	ArenaClaimCooldown  int  `json:"arena_claim_cooldown,omitempty"`
	ArenaSummitCooldown int  `json:"arena_summit_cooldown,omitempty"`

	// 0.27: «Власть и смута» — коррупция, смута, действия власти и революции.
	PowerReady        bool    `json:"power_ready,omitempty"`
	Corruption        float64 `json:"corruption,omitempty"` // 0..100
	Turmoil           float64 `json:"turmoil,omitempty"`    // 0..100
	TurmoilStage      int     `json:"turmoil_stage,omitempty"`
	Revolutions       int     `json:"revolutions,omitempty"`
	LastRevolutionDay int     `json:"last_revolution_day,omitempty"`

	// 0.37: «Города и власть» — «Смутное время» после свержения власти и
	// счётчики городских бунтов/восстаний для достижений.
	OverthrowDays           int            `json:"overthrow_days,omitempty"`     // дней «Смутного времени» (0 — нет)
	OverthrowCooldown       int            `json:"overthrow_cooldown,omitempty"` // дней до возможной новой революции от смуты
	Overthrows              int            `json:"overthrows,omitempty"`         // сколько раз власть свергали
	LastOverthrowDay        int            `json:"last_overthrow_day,omitempty"`
	SmutaSurvived           int            `json:"smuta_survived,omitempty"`            // пережитых «Смутных времён»
	CityRiotsStarted        int            `json:"city_riots_started,omitempty"`        // начавшихся бунтов
	CityRiotsEnded          int            `json:"city_riots_ended,omitempty"`          // погашенных бунтов
	CityRiotsPeaceful       int            `json:"city_riots_peaceful,omitempty"`       // бунтов, погашенных миром
	CityUprisingsStarted    int            `json:"city_uprisings_started,omitempty"`    // восстаний
	CityUprisingsSuppressed int            `json:"city_uprisings_suppressed,omitempty"` // подавленных восстаний
	CitiesSeceded           int            `json:"cities_seceded,omitempty"`            // отделившихся городов
	CityDoles               int            `json:"city_doles,omitempty"`                // хлебных раздач
	CityRiotsActive         int            `json:"city_riots_active,omitempty"`         // бунтующих городов сейчас
	CityUprisingsActive     int            `json:"city_uprisings_active,omitempty"`     // восставших городов сейчас
	PowerCooldowns          map[string]int `json:"power_cooldowns,omitempty"`
	PowerActionsDone        map[string]int `json:"power_actions_done,omitempty"`

	// 0.21: «Племена и союзы» — поручения, клятвы и победы над племенами.
	TribeQuestsDone   int `json:"tribe_quests_done,omitempty"`
	TribePledges      int `json:"tribe_pledges,omitempty"`
	TribeGreatPledges int `json:"tribe_great_pledges,omitempty"`
	TribeWins         int `json:"tribe_wins,omitempty"`
}
