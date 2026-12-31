package main

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// CommandResult — ответ на команду для фронтенда (и тост).
type CommandResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// ---------- Получение данных ----------

func (a *App) GetState() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stateLocked()
}

func (a *App) GetWorld() WorldMap {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.worldLocked()
}

func (a *App) GetDiplomacy() DiplomacyView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return DiplomacyView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.diplomacyLocked(p)
	}
	return DiplomacyView{}
}

func (a *App) GetScience() ScienceView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return ScienceView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.scienceLocked(p)
	}
	return ScienceView{}
}

func (a *App) GetMarket() MarketView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return MarketView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.marketLocked(p)
	}
	return MarketView{}
}

func (a *App) GetStates() StatesView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return StatesView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.statesLocked(p)
	}
	return StatesView{}
}

func (a *App) GetLaws() LawsView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return LawsView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.lawsLocked(p)
	}
	return LawsView{}
}

func (a *App) GetChronicle() ChronicleView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return ChronicleView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.chronicleLocked(p)
	}
	return ChronicleView{}
}

func (a *App) GetBuild(q, r int) BuildView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return BuildView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.buildLocked(p, q, r)
	}
	return BuildView{}
}

func (a *App) GetAlmanac() AlmanacView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return AlmanacView{}
	}
	if p := a.game.Engine.Countries[a.playerID]; p != nil {
		return a.almanacLocked(p)
	}
	return AlmanacView{}
}

// ---------- Меню и сохранения ----------

func (a *App) NewWorld() CommandResult {
	a.mu.Lock()
	a.stopTickerLocked()
	// 0.22: новый мир создаётся с выбранным в настройках числом государств.
	a.game.NewEngineWithCountries(a.countryCount)
	// Новый мир рождается с теми «нравами», что выбраны в настройках.
	a.game.Engine.Rules = a.defaultRules.Normalized()
	// 0.18: живая партия играет по щадящим правилам, а советник помогает с наукой.
	a.game.Engine.Soften = true
	a.game.Engine.PlayerAssist = a.autoResearch
	a.screen = "select"
	a.playerID = ""
	a.selectedTile = nil
	a.selectedArmyID = ""
	a.welcomePending = false
	a.worldSeq++
	a.mu.Unlock()
	a.emit()
	return CommandResult{OK: true}
}

func (a *App) StartGame(countryID string) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	if engine.Countries[countryID] == nil {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Страна не найдена"}
	}
	a.stopTickerLocked()
	// Экран выбора страны мог поменять сложность после генерации мира —
	// применяем актуальные нравы к свежей партии (у загруженных сейвов свои).
	fromSelect := a.screen == "select"
	if fromSelect {
		engine.Rules = a.defaultRules.Normalized()
	}
	engine.Soften = true
	engine.PlayerAssist = a.autoResearch
	engine.PlayerCountry = countryID
	// 0.13: «Корона и кровь» — династии оживают при старте партии.
	engine.EnsureDynasties()
	// 0.14: «Первый огонь» — Каменный век получает стадии, тотемы и охоту.
	engine.EnsureStoneAges()
	// 0.15: «Бронза и клинопись» — слой Бронзового века.
	engine.EnsureBronzeAges()
	// 0.16: «Мрамор и форум» — слой Античности.
	engine.EnsureAntiquityAges()
	// 0.24: «Крест, замок и чума» — слой Средневековья.
	engine.EnsureMedievalAges()
	// 0.26: «Порох и типографии» — слой Раннего Нового времени.
	engine.EnsureEarlyModernAges()
	// 0.30: «Пар и сталь» — слой Индустриальной эры.
	engine.EnsureIndustrialAges()
	// 0.31: «Век тревог» — экономический цикл, тревоги, споры и санитария.
	engine.EnsureAnxiety()
	// 0.32: «Мировая арена» — великие державы, сферы, кризисы и конференции.
	engine.EnsureArena()
	// 0.27: «Власть и смута» — коррупция, смута и действия власти.
	engine.EnsurePowers()
	// 0.29: «Знамения небес» — нейтральное Провидение для всех стран.
	engine.EnsureProvidence()
	// 0.34: «Наставник» — цепочка первых задач и награды за первые шаги.
	engine.MentorEnabled = true
	if p := engine.Countries[countryID]; p != nil {
		engine.InitMentorState(p)
	}
	a.playerID = countryID
	a.screen = "game"
	a.speed = 1
	a.selectedTile = nil
	a.selectedArmyID = ""
	a.lastAutosaveDay = 0
	a.continueAfterVictory = false
	a.gameOverNotified = false
	a.welcomePending = fromSelect && a.showTips
	a.advisorShownDay = map[string]int{}
	a.worldSeq++
	a.mu.Unlock()
	a.emit()
	return CommandResult{OK: true}
}

func (a *App) LoadGame(name string) CommandResult {
	a.mu.Lock()
	a.stopTickerLocked()
	engine, err := a.game.Storage.LoadGame(name)
	if err != nil {
		res := a.resultLocked(fmt.Errorf("не удалось загрузить сохранение: %w", err), "")
		a.mu.Unlock()
		a.emit()
		return res
	}
	a.game.Engine = engine
	if engine.GodMode {
		// 0.23: сохранение режима бога возвращается в отдельный экран бога.
		engine.PlayerCountry = simulation.GodCountryID
		engine.Soften = true
		engine.PlayerAssist = false
		engine.EnsureDynasties()
		engine.EnsureStoneAges()
		engine.EnsureBronzeAges()
		engine.EnsureAntiquityAges()
		engine.EnsureMedievalAges()
		engine.EnsureEarlyModernAges()
		engine.EnsureIndustrialAges()
		engine.EnsureAnxiety()
		engine.EnsureArena()
		engine.EnsurePowers()
		deity := ""
		if engine.Divine != nil {
			deity = engine.Divine.Deity
		}
		engine.EnsureDivine(deity)
		a.playerID = ""
		a.screen = "god"
		a.speed = 1
		a.selectedTile = nil
		a.selectedArmyID = ""
		a.lastAutosaveDay = engine.Time
		a.continueAfterVictory = false
		a.gameOverNotified = false
		a.welcomePending = false
		a.worldSeq++
		res := a.resultLocked(nil, "Сохранение загружено")
		a.mu.Unlock()
		a.emit()
		return res
	}
	playerID := engine.PlayerCountry
	if engine.Countries[playerID] == nil {
		ids := engine.CountryIDs()
		if len(ids) == 0 {
			res := a.resultLocked(errors.New("в сохранении нет стран"), "")
			a.mu.Unlock()
			a.emit()
			return res
		}
		playerID = ids[0]
	}
	engine.PlayerCountry = playerID
	// 0.37: у старых сейвов с частично включённой автоторговлей приводим все
	// товары к общему тумблеру «Автоскупка» (по большинству).
	if p := engine.Countries[playerID]; p != nil {
		_ = engine.SetAutoTradeAll(playerID, engine.AutoTradeAllEnabled(playerID))
	}
	// 0.18: в живой партии включаются щадящие правила и «Гусиный советник».
	engine.Soften = true
	engine.PlayerAssist = a.autoResearch
	// 0.13: старые сейвы и новые загруженные партии получают династии.
	engine.EnsureDynasties()
	// 0.14: слой Каменного века оживает и в старых сейвах.
	engine.EnsureStoneAges()
	// 0.15: слой Бронзового века оживает и в старых сейвах.
	engine.EnsureBronzeAges()
	// 0.16: слой Античности оживает и в старых сейвах.
	engine.EnsureAntiquityAges()
	// 0.24: слой Средневековья оживает и в старых сейвах.
	engine.EnsureMedievalAges()
	// 0.26: слой Раннего Нового времени оживает и в старых сейвах.
	engine.EnsureEarlyModernAges()
	// 0.27: «Власть и смута» оживает и в старых сейвах.
	engine.EnsurePowers()
	// 0.30: слой Индустриальной эры оживает и в старых сейвах.
	engine.EnsureIndustrialAges()
	// 0.31: «Век тревог» оживает и в старых сейвах.
	engine.EnsureAnxiety()
	// 0.32: «Мировая арена» оживает и в старых сейвах.
	engine.EnsureArena()
	// 0.29: нейтральное Провидение оживает и в старых сейвах.
	engine.EnsureProvidence()
	// 0.34: «Наставник» продолжает цепочку первых задач; уже выполненные
	// задачи старого сейва тихо помечаются полученными, без повторных наград.
	engine.MentorEnabled = true
	if p := engine.Countries[playerID]; p != nil {
		engine.InitMentorState(p)
	}
	a.playerID = playerID
	a.screen = "game"
	a.speed = 1
	a.selectedTile = nil
	a.selectedArmyID = ""
	a.lastAutosaveDay = engine.Time
	a.continueAfterVictory = false
	a.gameOverNotified = false
	a.welcomePending = false
	a.advisorShownDay = map[string]int{}
	a.worldSeq++
	res := a.resultLocked(nil, "Сохранение загружено")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) DeleteSave(name string) CommandResult {
	a.mu.Lock()
	err := a.game.Storage.DeleteSave(name)
	res := a.resultLocked(err, "Сохранение удалено")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) SaveGame() CommandResult {
	a.mu.Lock()
	if a.screen != "game" && a.screen != "god" {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Нет активной игры"}
	}
	name, err := a.saveGameLocked()
	okMsg := "Игра сохранена"
	if name != "" {
		okMsg = "Игра сохранена: " + name
	}
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) BackToStart() CommandResult {
	a.mu.Lock()
	a.stopTickerLocked()
	a.screen = "start"
	a.playerID = ""
	a.selectedTile = nil
	a.selectedArmyID = ""
	a.welcomePending = false
	a.mu.Unlock()
	a.emit()
	return CommandResult{OK: true}
}

// ApplyNewGamePreset (0.18) — выбор сложности на экране выбора страны.
// Меняет нравы только для новой партии и не перезаписывает settings.json:
// глобальные настройки сохраняются отдельно, кнопкой «Сохранить настройки».
func (a *App) ApplyNewGamePreset(id string) CommandResult {
	rules, ok := simulation.PresetWorldRules(id)
	if !ok {
		return CommandResult{OK: false, Message: "! Неизвестная сложность"}
	}
	rules = rules.Normalized()
	a.mu.Lock()
	a.defaultRules = rules
	if a.screen == "select" && a.game != nil && a.game.Engine != nil {
		a.game.Engine.Rules = rules
	}
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true, Message: "Сложность выбрана"}
}

// SetCountryCount (0.22) задаёт число государств для новых миров (6–30).
// Настройка сохраняется между запусками и применяется при создании нового мира.
func (a *App) SetCountryCount(count int) CommandResult {
	count = simulation.NormalizeCountryCount(count)
	a.mu.Lock()
	a.countryCount = count
	a.saveSettingsLocked()
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true, Message: fmt.Sprintf("Государств в новом мире: %d", count)}
}

// DismissWelcome закрывает приветственное окно новой партии (0.18).
func (a *App) DismissWelcome() CommandResult {
	a.mu.Lock()
	if !a.welcomePending {
		a.mu.Unlock()
		return CommandResult{OK: true}
	}
	a.welcomePending = false
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}

// SetAutoResearch включает или выключает автовыбор науки «Гусиным советником»
// (0.18). Настройка сохраняется между запусками и сразу применяется к партии.
func (a *App) SetAutoResearch(enabled bool) CommandResult {
	a.mu.Lock()
	a.autoResearch = enabled
	if a.game != nil && a.game.Engine != nil {
		a.game.Engine.PlayerAssist = enabled
		// Явное включение автовыбора заново даёт советнику три стартовые
		// подсказки, даже если игрок уже выбирал технологии вручную.
		if enabled && a.screen == "game" {
			if c := a.game.Engine.Countries[a.playerID]; c != nil {
				c.PlayerResearchManual = false
				c.AutoResearchPicks = 0
			}
		}
	}
	a.saveSettingsLocked()
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	msg := fmt.Sprintf("Гусиный советник снова выбирает науку (до %d стартовых технологий)", simulation.AutoResearchMaxPicks)
	if !enabled {
		msg = "Наука снова выбирается вручную"
	}
	return CommandResult{OK: true, Message: msg}
}

// SetAutoPause (0.39) включает или выключает авто-паузу при угрозе: бой,
// новая война, полки без снабжения, бунт или восстание города, Смутное время.
func (a *App) SetAutoPause(enabled bool) CommandResult {
	a.mu.Lock()
	a.autoPause = enabled
	if !enabled {
		a.autoPauseReason = ""
	}
	a.saveSettingsLocked()
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	msg := "Авто-пауза при угрозе включена"
	if !enabled {
		msg = "Авто-пауза при угрозе выключена"
	}
	return CommandResult{OK: true, Message: msg}
}

// SetLanguage (0.33) переключает язык интерфейса и текстов игры (ru/en) и
// запоминает выбор в settings.json. Перевод выполняется на фронтенде по
// встроенному словарю, движок и сейвы остаются прежними.
func (a *App) SetLanguage(lang string) CommandResult {
	a.mu.Lock()
	code := strings.ToLower(strings.TrimSpace(lang))
	if code != "ru" && code != "en" {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Неизвестный язык"}
	}
	a.language = code
	a.saveSettingsLocked()
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	msg := "Язык: русский"
	if code == "en" {
		msg = "Language: English"
	}
	return CommandResult{OK: true, Message: msg}
}

// SetPlayerGoal (0.35) выбирает «Курс державы» — путь к победе для игрока.
// У курса своя цель (например, 800 смеха или 6 партнёров), а победы другими
// путями не завершают партию, пока курс выбран. Пустой ID или "any" — сброс.
func (a *App) SetPlayerGoal(goal string) CommandResult {
	a.mu.Lock()
	if a.screen != "game" || a.game == nil || a.game.Engine == nil || a.playerID == "" {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Нет активной игры"}
	}
	raw := strings.ToLower(strings.TrimSpace(goal))
	if raw == "any" {
		raw = ""
	}
	norm := simulation.NormalizePlayerGoal(raw)
	if raw != "" && norm == "" {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Неизвестный курс державы"}
	}
	a.game.Engine.ChoosePlayerGoal(a.playerID, norm)
	a.worldSeq++
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	title := simulation.PlayerGoalTitle(norm)
	if title == "" {
		return CommandResult{OK: true, Message: "Курс державы сброшен — победить можно любым путём"}
	}
	return CommandResult{OK: true, Message: fmt.Sprintf("Курс державы: «%s»", title)}
}

// pickAllowedRate возвращает значение из списка допустимых или обычные 100%.
func pickAllowedRate(v int, allowed []int, fallback int) int {
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return fallback
}

// UpdateSettings сохраняет общие настройки и «нравы мира» (0.12).
// Нравы применяются к текущей партии (если она идёт) и к новым мирам;
// у загруженных сохранений свои нравы — они хранятся в сейве.
func (a *App) UpdateSettings(autosaveDays int, showTips bool, discordRPC bool, aggression string, eventRate, dilemmaRate, researchRate int) CommandResult {
	a.mu.Lock()
	allowedAutosave := map[int]bool{0: true, 60: true, 120: true, 300: true}
	if !allowedAutosave[autosaveDays] {
		autosaveDays = 120
	}
	rules := simulation.WorldRules{
		Aggression:   simulation.NormalizeAggression(aggression),
		EventRate:    pickAllowedRate(eventRate, []int{50, 100, 150, 250}, simulation.RateNormal),
		DilemmaRate:  pickAllowedRate(dilemmaRate, []int{50, 100, 150, 250}, simulation.RateNormal),
		ResearchRate: pickAllowedRate(researchRate, []int{75, 100, 150, 200}, simulation.RateNormal),
	}
	a.autosaveDays = autosaveDays
	a.showTips = showTips
	a.discordOff = !discordRPC
	a.defaultRules = rules
	if (a.screen == "game" || a.screen == "god") && a.game.Engine != nil {
		a.game.Engine.Rules = rules
	}
	if discordRPC {
		a.enablePresence()
	} else {
		a.disablePresence()
	}
	a.saveSettingsLocked()
	// На экране выбора страны настройки меняются пресетом сложности перед
	// стартом — не показываем поверх приветственного окна тост о сохранении.
	if a.screen != "select" {
		a.toastLocked("Настройки сохранены")
	}
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true, Message: "Настройки сохранены"}
}

func (a *App) ContinueAfterVictory() CommandResult {
	a.mu.Lock()
	a.continueAfterVictory = true
	a.gameOverNotified = false
	a.toastLocked("Партия продолжена — победа засчитана, можно играть дальше")
	a.mu.Unlock()
	a.emit()
	return CommandResult{OK: true}
}

// ---------- Тикер ----------

func (a *App) TogglePlay() CommandResult {
	a.mu.Lock()
	if a.screen != "game" && a.screen != "god" {
		a.mu.Unlock()
		return CommandResult{OK: false}
	}
	a.autoPauseReason = ""
	if a.playing {
		a.stopTickerLocked()
		a.toastLocked("⏸ Пауза")
	} else if a.screen == "god" {
		a.startTickerLocked()
		a.toastLocked("▶ Мир живёт своей жизнью")
	} else {
		player := a.game.Engine.Countries[a.playerID]
		if a.game.Engine.Providence != nil && a.game.Engine.Providence.Pending != nil {
			a.toastLocked("Сначала примите знамение небес")
		} else if a.game.Engine.Arena != nil && a.game.Engine.Arena.PendingCrisis != nil {
			a.toastLocked("Сначала решите мировой кризис")
		} else if player != nil && player.PendingDilemma != "" {
			a.toastLocked("Сначала примите решение по дилемме")
		} else if player != nil && player.PendingIdea != "" {
			a.toastLocked("Сначала выберите национальную идею")
		} else if player != nil && player.PendingCall != nil {
			a.toastLocked("Сначала ответьте союзнику")
		} else {
			a.startTickerLocked()
			a.toastLocked("▶ Играем")
		}
	}
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}

func (a *App) SetSpeed(speed int) CommandResult {
	a.mu.Lock()
	if speed < 1 {
		speed = 1
	}
	if speed > 5 {
		speed = 5
	}
	a.speed = speed
	a.applySpeedLocked()
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}

// ---------- Карта, гексы, полки ----------

func (a *App) SelectTile(q, r int) CommandResult {
	a.mu.Lock()
	a.selectedTile = &[2]int{q, r}
	a.toastText = ""
	a.mu.Unlock()
	a.emit()
	return CommandResult{OK: true}
}

func (a *App) ClearTile() CommandResult {
	a.mu.Lock()
	a.selectedTile = nil
	a.mu.Unlock()
	a.emit()
	return CommandResult{OK: true}
}

func (a *App) SelectArmy(id string) CommandResult {
	a.mu.Lock()
	if a.screen != "game" {
		a.mu.Unlock()
		return CommandResult{OK: false}
	}
	army := a.game.Engine.LookupArmy(id)
	if army == nil || army.Owner != a.playerID || army.Strength < 1 {
		res := a.resultLocked(errors.New("полк не найден"), "")
		a.mu.Unlock()
		a.emit()
		return res
	}
	a.selectedArmyID = id
	a.toastLocked("Полк «" + army.Name + "» выбран: кликните гекс на карте, чтобы отдать приказ · Esc — отмена")
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}

func (a *App) ClearArmySelection() CommandResult {
	a.mu.Lock()
	if a.selectedArmyID != "" {
		a.selectedArmyID = ""
		a.toastLocked("Выбор полка снят")
	}
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return CommandResult{OK: true}
}

func (a *App) OrderSelectedArmy(q, r int) CommandResult {
	a.mu.Lock()
	if a.screen != "game" || a.selectedArmyID == "" {
		a.mu.Unlock()
		return CommandResult{OK: false}
	}
	engine := a.game.Engine
	army := engine.LookupArmy(a.selectedArmyID)
	name := ""
	if army != nil {
		name = army.Name
	}
	err := engine.OrderArmyMarch(a.playerID, a.selectedArmyID, q, r)
	if err != nil {
		res := a.resultLocked(err, "")
		st := a.stateLocked()
		a.mu.Unlock()
		a.emitState(st)
		return res
	}
	// Полк остаётся выбранным: так видна линия маршрута, а приказ можно
	// сразу переиграть или отменить. Выбор снимается кнопкой/Esc.
	a.selectedTile = &[2]int{q, r}
	res := a.resultLocked(nil, fmt.Sprintf("Полк «%s» получил приказ идти на гекс (%d; %d)", name, q, r))
	a.worldSeq++
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}

func (a *App) OrderArmyHome(id string) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.OrderArmyHome(a.playerID, id), "Полк идёт домой")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) DisbandArmy(id string) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	name := "Полк"
	if army := engine.LookupArmy(id); army != nil {
		name = "«" + army.Name + "»"
	}
	err := engine.DisbandArmy(a.playerID, id)
	if err == nil && a.selectedArmyID == id {
		a.selectedArmyID = ""
	}
	res := a.resultLocked(err, "Полк "+name+" распущен: половина солдат вернулась в население")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) RaiseArmy() CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.RaiseArmy(a.playerID), "Новый полк сформирован в столице")
	a.mu.Unlock()
	a.emit()
	return res
}

// ---------- Действия на гексе ----------

func (a *App) HoldFair(q, r int) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.HoldFair(a.playerID, q, r), "Шашлык всё уладил: староста обещал подумать до пятницы")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) BuildRoad(q, r int) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.BuildRoad(a.playerID, q, r), "Дорога проложена")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) SetCapital(q, r int) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.SetCapital(a.playerID, q, r), "Столица перенесена")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) QueueBuilding(q, r int, buildingID string) CommandResult {
	a.mu.Lock()
	name := buildingID
	if b, ok := simulation.LookupBuilding(buildingID); ok {
		name = b.Name
	}
	res := a.resultLocked(a.game.Engine.QueueBuilding(a.playerID, q, r, buildingID), "Стройка начата: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) QueueUpgrade(q, r int, targetID string) CommandResult {
	a.mu.Lock()
	name := targetID
	if b, ok := simulation.LookupBuilding(targetID); ok {
		name = b.Name
	}
	res := a.resultLocked(a.game.Engine.QueueUpgrade(a.playerID, q, r, targetID), "Улучшение начато: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) CancelConstruction(index int) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.CancelConstruction(a.playerID, index), "Стройка отменена")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) CancelConstructionAt(q, r int) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.CancelConstructionAt(a.playerID, q, r), "Стройка на гексе отменена")
	a.mu.Unlock()
	a.emit()
	return res
}

func warResultText(r simulation.WarResult) string {
	if r.Victory {
		msg := fmt.Sprintf("Победа! Гекс присоединён. Ваши силы: %d · племени: %d · потери: %d",
			int(math.Round(r.ArmyStrength)), int(math.Round(r.TribeStrength)), r.CountryLosses)
		if r.Joined > 0 {
			msg += fmt.Sprintf(" · жителей вошло: %d", r.Joined)
		}
		return msg
	}
	return fmt.Sprintf("Поражение. Ваши силы: %d · племени: %d · потери: %d. Племя стало враждебным.",
		int(math.Round(r.ArmyStrength)), int(math.Round(r.TribeStrength)), r.CountryLosses)
}

func (a *App) TribeAction(kind string, q, r int) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	var err error
	okMsg := ""
	switch kind {
	case "gift":
		err = engine.GiftTribe(a.playerID, q, r)
		okMsg = "Подарок принят: отношение выросло"
	case "trade":
		err = engine.SignTrade(a.playerID, q, r)
		okMsg = "Торговый договор заключён"
	case "buyout":
		err = engine.BuyoutTribe(a.playerID, q, r)
		okMsg = "Земли выкуплены: гекс стал вашим"
	case "join":
		err = engine.JoinTribe(a.playerID, q, r)
		okMsg = "Племя добровольно присоединилось!"
	case "attack":
		var res simulation.WarResult
		res, err = engine.AttackTribe(a.playerID, q, r)
		if err == nil {
			okMsg = warResultText(res)
		}
	case "quest":
		var def simulation.TribeQuestDef
		def, err = engine.CompleteTribeQuest(a.playerID, q, r)
		if err == nil {
			okMsg = fmt.Sprintf("Поручение «%s» выполнено: отношение +%d, смех +%d", def.Title, def.RewardAttitude, def.RewardLaugh)
			if def.RewardTreasury > 0 {
				okMsg += fmt.Sprintf(", казна +%.0f", def.RewardTreasury)
			}
			if def.Final {
				okMsg += ". Племя присягнуло вам и делится обычаем!"
			}
		}
	default:
		err = errors.New("неизвестное действие с племенем")
	}
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

// ---------- Дипломатия ----------

func (a *App) DiplomacyAction(kind, targetID string) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	pid := a.playerID
	targetName, _ := countryColorName(engine, targetID)
	var err error
	okMsg := ""
	switch kind {
	case "gift":
		err = engine.SendGiftToCountry(pid, targetID)
		okMsg = "Дары отправлены стране «" + targetName + "»"
	case "trade":
		err = engine.ProposeTrade(pid, targetID)
		okMsg = "Торговый договор со страной «" + targetName + "» заключён"
	case "ally":
		err = engine.ProposeAlliance(pid, targetID)
		okMsg = "Союз со страной «" + targetName + "» заключён"
	case "break":
		err = engine.BreakAlliance(pid, targetID)
		okMsg = "Союз со страной «" + targetName + "» расторгнут"
	case "war":
		err = engine.DeclareWar(pid, targetID)
		okMsg = "⚔ Война объявлена стране «" + targetName + "»"
	case "marriage":
		err = engine.ArrangeMarriage(pid, targetID)
		okMsg = "Династический брак со страной «" + targetName + "» заключён! Гусиный пирог уже разрезан"
	case "vassal":
		err = engine.OfferVassalage(pid, targetID)
		okMsg = "Страна «" + targetName + "» присягнула вам на верность!"
	case "release_vassal":
		err = engine.BreakVassalage(pid, targetID)
		okMsg = "Вассал «" + targetName + "» отпущен на волю"
	case "annex_vassal":
		err = engine.AnnexVassal(pid, targetID)
		okMsg = "Вассал «" + targetName + "» окончательно вошёл в состав вашей державы!"
	default:
		err = errors.New("неизвестное дипломатическое действие")
	}
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) ProposePeace(otherID, term string) CommandResult {
	a.mu.Lock()
	res, err := a.game.Engine.ProposePeace(a.playerID, otherID, simulation.PeaceTerm(term))
	var out CommandResult
	switch {
	case err != nil:
		out = a.resultLocked(err, "")
	case !res.Accepted:
		msg := "✗ " + res.Message
		a.toastLocked(msg)
		out = CommandResult{OK: false, Message: msg}
	default:
		a.worldSeq++
		out = a.resultLocked(nil, res.Message)
	}
	a.mu.Unlock()
	a.emit()
	return out
}

// ---------- Дилеммы, идеи, союзники ----------

func (a *App) ResolveDilemma(index int) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	player := engine.Countries[a.playerID]
	optionText := "Решение принято"
	if player != nil && player.PendingDilemma != "" {
		if info, ok := simulation.LookupDilemma(player.PendingDilemma); ok && index >= 0 && index < len(info.Options) {
			optionText = "Решение принято: " + info.Options[index]
		}
	}
	res := a.resultLocked(engine.ResolveDilemma(a.playerID, index), optionText)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) ChooseIdea(index int) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.ChooseIdea(a.playerID, index), "Национальная идея выбрана")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) ResolveAllyCall(join bool) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.ResolveAllyCall(a.playerID, join)
	okMsg := "Союзнику отправлен гусь мира. Дипломатический вес гуся оценён экспертами как достаточный"
	if join {
		okMsg = "Вступаемся за союзника! Война объявлена агрессору"
		a.worldSeq++
	}
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

// ---------- Наука, рынок, законы, сословия ----------

func (a *App) SetResearch(techID string) CommandResult {
	a.mu.Lock()
	name := techID
	if t, ok := simulation.LookupTech(techID); ok {
		name = t.Name
	}
	res := a.resultLocked(a.game.Engine.SetResearch(a.playerID, techID), "Исследуется: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

// QueueResearch (0.39) добавляет технологию в очередь исследований.
func (a *App) QueueResearch(techID string) CommandResult {
	a.mu.Lock()
	name := techID
	if t, ok := simulation.LookupTech(techID); ok {
		name = t.Name
	}
	res := a.resultLocked(a.game.Engine.QueueResearch(a.playerID, techID), "В очереди исследований: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

// UnqueueResearch (0.39) убирает технологию из очереди исследований.
func (a *App) UnqueueResearch(techID string) CommandResult {
	a.mu.Lock()
	name := techID
	if t, ok := simulation.LookupTech(techID); ok {
		name = t.Name
	}
	res := a.resultLocked(a.game.Engine.UnqueueResearch(a.playerID, techID), "Убрано из очереди: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

func goodName(id string) string {
	for _, g := range simulation.Goods() {
		if g.ID == id {
			return g.Name
		}
	}
	return id
}

func (a *App) Buy(goodID string, amount float64) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	name := goodName(goodID)
	spent, err := engine.BuyGood(a.playerID, goodID, amount)
	okMsg := fmt.Sprintf("Куплено: %s ×%g за %.1f казны", name, amount, spent)
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) Sell(goodID string, amount float64) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	name := goodName(goodID)
	earned, err := engine.SellGood(a.playerID, goodID, amount)
	okMsg := fmt.Sprintf("Продано: %s ×%g за %.1f казны", name, amount, earned)
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

// SetAutoTradeAll — общий тумблер «Автоскупка»: включает или выключает
// автоторговлю сразу по всем товарам (0.37).
func (a *App) SetAutoTradeAll(enabled bool) CommandResult {
	a.mu.Lock()
	okMsg := "Автоскупка включена: только нужное эпохе, не больше лимита казны в день"
	if !enabled {
		okMsg = "Автоскупка выключена: покупайте и продавайте вручную"
	}
	res := a.resultLocked(a.game.Engine.SetAutoTradeAll(a.playerID, enabled), okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) SetAutoTrade(goodID string, enabled bool) CommandResult {
	a.mu.Lock()
	name := goodName(goodID)
	okMsg := "Автоторговля: " + name + " включена"
	if !enabled {
		okMsg = "Автоторговля: " + name + " выключена"
	}
	res := a.resultLocked(a.game.Engine.SetAutoTrade(a.playerID, goodID, enabled), okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) SetTaxRate(rate string) CommandResult {
	a.mu.Lock()
	def, _ := simulation.LookupTaxPolicy(simulation.NormalizeTaxRate(rate))
	okMsg := "Налоговая ставка: «" + def.Title + "»"
	res := a.resultLocked(a.game.Engine.SetTaxRate(a.playerID, rate), okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) CreateTradeRoute(partnerID, goodID string) CommandResult {
	a.mu.Lock()
	route, err := a.game.Engine.CreateTradeRoute(a.playerID, partnerID, goodID)
	okMsg := ""
	if err == nil && route != nil {
		gName := goodName(goodID)
		partnerName := countryName(a.game.Engine, partnerID)
		if route.From == a.playerID {
			okMsg = fmt.Sprintf("Торговый путь открыт: «%s» → %s", gName, partnerName)
		} else {
			okMsg = fmt.Sprintf("Торговый путь открыт: %s → «%s»", partnerName, gName)
		}
	}
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) CancelTradeRoute(routeID string) CommandResult {
	a.mu.Lock()
	res := a.resultLocked(a.game.Engine.CancelTradeRoute(a.playerID, routeID), "Торговый путь закрыт")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) EnactLaw(lawID string) CommandResult {
	a.mu.Lock()
	name := lawID
	days := 0
	if law, ok := simulation.LookupLaw(lawID); ok {
		name, days = law.Name, law.Days
	}
	res := a.resultLocked(a.game.Engine.EnactLaw(a.playerID, lawID), fmt.Sprintf("Реформа запущена: %s (%d дн.)", name, days))
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) RepealLaw(lawID string) CommandResult {
	a.mu.Lock()
	name := lawID
	if law, ok := simulation.LookupLaw(lawID); ok {
		name = law.Name
	}
	res := a.resultLocked(a.game.Engine.RepealLaw(a.playerID, lawID), "Закон отменён: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) GrantPrivilege(privID string) CommandResult {
	a.mu.Lock()
	name := privID
	for _, p := range simulation.Privileges() {
		if p.ID == privID {
			name = p.Name
		}
	}
	res := a.resultLocked(a.game.Engine.GrantPrivilege(a.playerID, privID), "Привилегия выдана: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) RevokePrivilege(privID string) CommandResult {
	a.mu.Lock()
	name := privID
	for _, p := range simulation.Privileges() {
		if p.ID == privID {
			name = p.Name
		}
	}
	res := a.resultLocked(a.game.Engine.RevokePrivilege(a.playerID, privID), "Привилегия отозвана: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

// ---------- 0.5: праздники, изобретения, великие стройки ----------

func (a *App) StartFestival(festivalID string) CommandResult {
	a.mu.Lock()
	title := festivalID
	if def, ok := simulation.LookupFestival(festivalID); ok {
		title = def.Title
	}
	res := a.resultLocked(a.game.Engine.StartFestival(a.playerID, festivalID), "Праздник начался: «"+title+"»!")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) ResolveInvention(inventionID string, accept bool) CommandResult {
	a.mu.Lock()
	title := inventionID
	if def, ok := simulation.LookupInvention(inventionID); ok {
		title = def.Title
	}
	okMsg := "Изобретение сдано в архив курьёзов: «" + title + "»"
	if accept {
		okMsg = "Изобретение внедрено: «" + title + "»"
	}
	res := a.resultLocked(a.game.Engine.ResolveInvention(a.playerID, inventionID, accept), okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) StartWonder(q, r int, wonderID string) CommandResult {
	a.mu.Lock()
	title := wonderID
	days := 0
	if def, ok := simulation.LookupWonder(wonderID); ok {
		title, days = def.Title, def.BuildDays
	}
	okMsg := fmt.Sprintf("Заложено великое чудо «%s» — работа займёт %d дн.", title, days)
	res := a.resultLocked(a.game.Engine.StartWonder(a.playerID, q, r, wonderID), okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

// ---------- 0.6: банки и кредиты ----------

func (a *App) TakeLoan(amount float64) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	okMsg := fmt.Sprintf("Кредит получен: %.0f казны", amount)
	if player := engine.Countries[a.playerID]; player != nil {
		rate := engine.LoanDailyRate(player)
		okMsg = fmt.Sprintf("Кредит получен: %.0f казны под %.2f%% в день на %d дн.", amount, rate*100, simulation.LoanTermDays)
	}
	res := a.resultLocked(engine.TakeLoan(a.playerID, amount), okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) RepayLoan(amount float64) CommandResult {
	a.mu.Lock()
	engine := a.game.Engine
	err := engine.RepayLoan(a.playerID, amount)
	okMsg := "Долг уменьшен"
	if err == nil {
		if p := engine.Countries[a.playerID]; p != nil {
			if p.Loan == nil {
				okMsg = "Кредит полностью погашен!"
			} else {
				okMsg = fmt.Sprintf("Долг уменьшен: осталось %.0f казны", p.Loan.Principal)
			}
		}
	}
	res := a.resultLocked(err, okMsg)
	a.mu.Unlock()
	a.emit()
	return res
}

// ---------- 0.7: двор, тайная канцелярия, экспедиции ----------

func (a *App) AppointCourtier(slot, courtierID string) CommandResult {
	a.mu.Lock()
	e := a.game.Engine
	name := courtierID
	if p := e.Countries[a.playerID]; p != nil {
		if ct := e.CourtierByID(p, courtierID); ct != nil {
			name = ct.Name
		}
	}
	slotTitle := slot
	if def, ok := simulation.LookupCourtSlot(slot); ok {
		slotTitle = def.Title
	}
	res := a.resultLocked(e.AppointCourtier(a.playerID, slot, courtierID), "Должность «"+slotTitle+"» занял(а) "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) DismissCourtier(slot string) CommandResult {
	a.mu.Lock()
	slotTitle := slot
	if def, ok := simulation.LookupCourtSlot(slot); ok {
		slotTitle = def.Title
	}
	res := a.resultLocked(a.game.Engine.DismissCourtier(a.playerID, slot), "Должность «"+slotTitle+"» освобождена")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) RunEspionage(targetID, missionID string) CommandResult {
	a.mu.Lock()
	out, err := a.game.Engine.RunEspionageMission(a.playerID, targetID, missionID)
	var res CommandResult
	switch {
	case err != nil:
		res = a.resultLocked(err, "")
	case !out.Success:
		a.toastSeq++
		a.toastText = "✗ " + out.Message
		res = CommandResult{OK: true, Message: a.toastText}
	default:
		res = a.resultLocked(nil, out.Message)
	}
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) StartExpedition(destID string) CommandResult {
	a.mu.Lock()
	title := destID
	days := 0
	if def, ok := simulation.LookupExpedition(destID); ok {
		title, days = def.Title, def.Days
	}
	res := a.resultLocked(a.game.Engine.StartExpedition(a.playerID, destID), fmt.Sprintf("Экспедиция «%s» снаряжена (%d дн.)", title, days))
	a.mu.Unlock()
	a.emit()
	return res
}

// ---------- 0.8: Великий конгресс ----------

func (a *App) VoteCongress(vote int) CommandResult {
	a.mu.Lock()
	label := "воздержаться"
	if vote > 0 {
		label = "за"
	} else if vote < 0 {
		label = "против"
	}
	err := a.game.Engine.VoteCongress(vote)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Голос на Великом конгрессе подан: "+label)
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) LobbyCongress() CommandResult {
	a.mu.Lock()
	err := a.game.Engine.LobbyCongress()
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Агитация в кулуарах: делегаты угощены чаем и печеньем")
	a.mu.Unlock()
	a.emit()
	return res
}

// VoteCouncilProposal выносит петицию сословия на голосование Совета.
func (a *App) VoteCouncilProposal(proposalID string) CommandResult {
	a.mu.Lock()
	vote, err := a.game.Engine.VoteCouncilProposal(a.playerID, proposalID)
	var res CommandResult
	if err != nil {
		res = a.resultLocked(err, "")
	} else {
		a.worldSeq++
		res = a.resultLocked(nil, "Совет сословий одобрил петицию! "+vote.Summary)
	}
	a.mu.Unlock()
	a.emit()
	return res
}

// DismissCouncilProposal отклоняет петицию канцелярией без голосования.
func (a *App) DismissCouncilProposal(proposalID string) CommandResult {
	a.mu.Lock()
	err := a.game.Engine.DismissCouncilProposal(a.playerID, proposalID)
	if err == nil {
		a.worldSeq++
	}
	res := a.resultLocked(err, "Петиция отклонена канцелярией — сословие ворчит, но место освободилось")
	a.mu.Unlock()
	a.emit()
	return res
}

func (a *App) ChangeGovernment(govID string) CommandResult {
	a.mu.Lock()
	name := govID
	if g, ok := simulation.LookupGovernment(govID); ok {
		name = g.Name
	}
	res := a.resultLocked(a.game.Engine.ChangeGovernment(a.playerID, govID), "Форма правления изменена: "+name)
	a.mu.Unlock()
	a.emit()
	return res
}

var _ = strings.TrimSpace
