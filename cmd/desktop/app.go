package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/CherePapa/EcoSim/internal/core"
	"github.com/CherePapa/EcoSim/internal/discordrpc"
	"github.com/CherePapa/EcoSim/internal/simulation"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const defaultDiscordClientID = "1585384495022997810"

type persistedSettings struct {
	AutosaveDays int    `json:"autosaveDays"`
	ShowTips     bool   `json:"showTips"`
	DiscordOff   bool   `json:"discordOff,omitempty"`
	Aggression   string `json:"aggression,omitempty"`
	EventRate    int    `json:"eventRate,omitempty"`
	DilemmaRate  int    `json:"dilemmaRate,omitempty"`
	ResearchRate int    `json:"researchRate,omitempty"`
	AutoResearch bool   `json:"autoResearch"`           // 0.18: «Гусиный советник» выбирает науку
	CountryCount int    `json:"countryCount,omitempty"` // 0.22: сколько государств в новом мире
	Language     string `json:"language,omitempty"`     // 0.33: язык интерфейса ru/en
}

// normalizeLanguage приводит код языка к поддерживаемому значению (ru/en).
func normalizeLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "en", "english", "англ", "английский":
		return "en"
	default:
		return "ru"
	}
}

// App — Wails-приложение: держит игру, тикер, настройки и Rich Presence.
type App struct {
	mu      sync.Mutex
	ctx     context.Context
	game    *core.GameCore
	seed    int64
	saveDir string

	screen       string // start | select | game
	playerID     string
	selectedTile *[2]int
	speed        int
	playing      bool
	stopCh       chan struct{}
	cmdCh        chan time.Duration
	worldSeq     int

	selectedArmyID       string
	autosaveDays         int
	lastAutosaveDay      int
	continueAfterVictory bool
	gameOverNotified     bool

	toastSeq  int
	toastText string

	settingsPath string
	showTips     bool
	discordOff   bool
	// 0.18: «Гусиный советник» — автовыбор науки и приветственное окно.
	autoResearch   bool
	welcomePending bool
	// 0.33: язык интерфейса и текстов (ru/en); применяется переводчиком на фронте.
	language string
	// 0.34: окно поверх остальных, пока игра в фокусе; при переключении на
	// другое приложение уходит на задний план (SetWindowFocus).
	windowTopmost bool
	// 0.32.1: день последнего показа «шумных» советов, чтобы советник не
	// повторял одни и те же плашки каждый день (становится памяткой, а не спамом).
	advisorShownDay map[string]int
	// 0.22: число государств для новых миров.
	countryCount int
	// defaultRules — «нравы мира» по умолчанию: применяются к новым партиям;
	// у сохранённой партии свои правила, они лежат в движке и в сейве.
	defaultRules simulation.WorldRules

	discordID  string
	presenceMu sync.Mutex
	presence   *discordrpc.Client
}

func NewApp(saveDir string, seed int64, discordID string) *App {
	game, err := core.NewGameWithSeed(saveDir, seed)
	if err != nil {
		panic("не удалось создать игру: " + err.Error())
	}
	a := &App{
		game: game, seed: seed, saveDir: saveDir,
		screen: "start", speed: 1,
		autosaveDays: 120, showTips: true, autoResearch: true,
		language:     "ru",
		countryCount: simulation.DefaultCountryCount,
		defaultRules: simulation.DefaultWorldRules(),
		discordID:    strings.TrimSpace(discordID),
	}
	a.settingsPath = defaultSettingsPath(saveDir)
	a.loadSettings()
	return a
}

func defaultSettingsPath(saveDir string) string {
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "eco-hi-hi", "settings.json")
	}
	return filepath.Join(saveDir, "settings.json")
}

func (a *App) loadSettings() {
	raw, err := os.ReadFile(a.settingsPath)
	if err != nil {
		return
	}
	var s persistedSettings
	if json.Unmarshal(raw, &s) != nil {
		return
	}
	// Полировка 0.17: если в старом/частичном settings.json нет полей,
	// оставляем разумные значения по умолчанию, а не 0/false.
	var probe map[string]json.RawMessage
	if json.Unmarshal(raw, &probe) == nil {
		if _, ok := probe["autosaveDays"]; !ok {
			s.AutosaveDays = 120
		}
		if _, ok := probe["showTips"]; !ok {
			s.ShowTips = true
		}
		// 0.18: старые settings.json без autoResearch получают включённый автовыбор.
		if _, ok := probe["autoResearch"]; !ok {
			s.AutoResearch = true
		}
	}
	if s.AutosaveDays < 0 {
		s.AutosaveDays = 120
	}
	a.autosaveDays = s.AutosaveDays
	a.showTips = s.ShowTips
	a.discordOff = s.DiscordOff
	a.autoResearch = s.AutoResearch
	a.language = normalizeLanguage(s.Language)
	// 0.22: старые settings.json без countryCount получают прежние 22 страны.
	a.countryCount = simulation.NormalizeCountryCount(s.CountryCount)
	a.defaultRules = simulation.WorldRules{
		Aggression:   s.Aggression,
		EventRate:    s.EventRate,
		DilemmaRate:  s.DilemmaRate,
		ResearchRate: s.ResearchRate,
	}.Normalized()
}

func (a *App) saveSettingsLocked() {
	if a.settingsPath == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(a.settingsPath), 0o755); err != nil {
		return
	}
	rules := a.defaultRules.Normalized()
	raw, err := json.MarshalIndent(persistedSettings{
		AutosaveDays: a.autosaveDays,
		ShowTips:     a.showTips,
		DiscordOff:   a.discordOff,
		Aggression:   rules.Aggression,
		EventRate:    rules.EventRate,
		DilemmaRate:  rules.DilemmaRate,
		ResearchRate: rules.ResearchRate,
		AutoResearch: a.autoResearch,
		CountryCount: simulation.NormalizeCountryCount(a.countryCount),
		Language:     normalizeLanguage(a.language),
	}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(a.settingsPath, raw, 0o644)
}

func (a *App) enablePresence() {
	if strings.TrimSpace(a.discordID) == "" {
		return
	}
	a.presenceMu.Lock()
	defer a.presenceMu.Unlock()
	if a.presence != nil {
		return
	}
	p := discordrpc.New(a.discordID)
	p.Set(discordrpc.Activity{Details: "В главном меню", State: "Скоро начнётся серьёзное хихи"})
	a.presence = p
	go p.Run()
}

func (a *App) disablePresence() {
	a.presenceMu.Lock()
	p := a.presence
	a.presence = nil
	a.presenceMu.Unlock()
	if p != nil {
		p.Close()
	}
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	enabled := !a.discordOff
	a.mu.Unlock()
	if enabled {
		a.enablePresence()
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	a.stopTickerLocked()
	a.mu.Unlock()
	a.disablePresence()
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	a.stopTickerLocked()
	// Снимаем «поверх всех окон» при закрытии, чтобы не оставить хвостов.
	if a.windowTopmost && a.ctx != nil {
		runtime.WindowSetAlwaysOnTop(a.ctx, false)
		a.windowTopmost = false
	}
	a.mu.Unlock()
	return false
}

// emitLockedState отправляет состояние во фронтенд (вызывается без мьютекса).
func (a *App) emitState(st State) {
	a.updatePresence(st)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "state", st)
	}
}

// emit берёт снимок и отправляет его фронтенду.
func (a *App) emit() {
	a.mu.Lock()
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
}

func (a *App) updatePresence(st State) {
	var act discordrpc.Activity
	switch st.Screen {
	case "game":
		if st.GameOver != nil {
			act = discordrpc.Activity{Details: "Партия завершена", State: "Считаем смех и подводим итоги"}
		} else {
			details := fmt.Sprintf("Страна «%s» · %s", st.PlayerName, st.Era)
			state := fmt.Sprintf("День %d · смех: %d", st.Day, int(st.Stats.Laugh))
			if st.Stats.WarCount > 0 {
				state += fmt.Sprintf(" · войн: %d", st.Stats.WarCount)
			}
			act = discordrpc.Activity{Details: details, State: state}
		}
	case "god":
		detail := "Режим бога"
		state := fmt.Sprintf("День %d", st.Day)
		if st.God != nil {
			detail = fmt.Sprintf("Режим бога · %s", st.God.DeityTitle)
			state = fmt.Sprintf("День %d · вера %d · ранг «%s»", st.Day, int(st.God.Faith), st.God.RankTitle)
		}
		act = discordrpc.Activity{Details: detail, State: state}
	case "select":
		act = discordrpc.Activity{Details: "Выбор страны", State: "Мир сгенерирован, ждёт правителя"}
	default:
		act = discordrpc.Activity{Details: "В главном меню", State: "Скоро начнётся серьёзное хихи"}
	}
	a.presenceMu.Lock()
	if a.presence != nil {
		a.presence.Set(act)
	}
	a.presenceMu.Unlock()
}

// worldSigLocked — отпечаток мира для перерисовки карты: владение, оккупация,
// население, города, дороги, обида, племена и счётчик новых миров.
func (a *App) worldSigLocked() string {
	const (
		offset64 = 1469598103934665603
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	mix := func(v uint64) {
		h ^= v
		h *= prime64
	}
	mix(uint64(a.worldSeq))
	for _, tile := range a.game.Engine.World.Tiles {
		for i := 0; i < len(tile.Owner); i++ {
			mix(uint64(tile.Owner[i]))
		}
		for i := 0; i < len(tile.Occupier); i++ {
			mix(uint64(tile.Occupier[i]))
		}
		mix(uint64(tile.Population))
		mix(uint64(tile.City))
		mix(uint64(tile.Unrest))
		mix(uint64(tile.Occupation))
		for i := 0; i < len(tile.Wonder); i++ {
			mix(uint64(tile.Wonder[i]))
		}
		if tile.Road {
			mix(0x9e3779b97f4a7c15)
		}
		// 0.38: маркеры бунтов/восстаний и святая земля на карте должны
		// обновляться без ручных действий игрока.
		if tile.CityLoyaltyInit {
			mix(uint64(int64(tile.CityLoyalty)))
		}
		mix(uint64(tile.CityRebelStage))
		if tile.DivineHoly {
			mix(0xd1b54a32d192ed03)
		}
		if tile.Tribe != nil {
			mix(0x517cc1b727220a95)
			mix(uint64(tile.Tribe.Population))
		}
	}
	return fmt.Sprintf("%d:%x", a.worldSeq, h)
}

// resultLocked формирует ответ команды и ставит тост.
func (a *App) resultLocked(err error, okMsg string) CommandResult {
	if err != nil {
		msg := "! " + err.Error()
		a.toastSeq++
		a.toastText = msg
		return CommandResult{OK: false, Message: msg}
	}
	msg := "✓ " + okMsg
	a.toastSeq++
	a.toastText = msg
	return CommandResult{OK: true, Message: msg}
}

func (a *App) toastLocked(msg string) {
	a.toastSeq++
	a.toastText = msg
}

func (a *App) saveMetasLocked() []SaveMetaView {
	metas, err := a.game.Storage.ListSaveInfos()
	if err != nil {
		return nil
	}
	out := make([]SaveMetaView, 0, len(metas))
	for _, m := range metas {
		label := m.SavedAt.Format("02.01.2006 · 15:04")
		auto := strings.EqualFold(m.FileName, "ecosim_autosave.json")
		if auto {
			label = "Автосохранение · " + m.SavedAt.Format("02.01.2006 · 15:04")
		}
		out = append(out, SaveMetaView{
			FileName: m.FileName, Label: label, Country: m.PlayerName, Era: m.Era,
			Day: m.Time, GDP: m.GDP, Valid: m.Valid, Legacy: m.Legacy, Autosave: auto,
			God:         m.GodMode,
			SavedAtText: m.SavedAt.Format("02.01.2006 15:04"),
		})
	}
	return out
}

func (a *App) saveGameLocked() (string, error) {
	name, err := a.game.Save()
	if err != nil {
		return "", err
	}
	return name, nil
}

func speedDuration(speed int) time.Duration {
	switch speed {
	case 1:
		return time.Second
	case 2:
		return 500 * time.Millisecond
	case 3:
		return 250 * time.Millisecond
	case 4:
		return 125 * time.Millisecond
	case 5:
		return 60 * time.Millisecond
	default:
		return time.Second
	}
}

func (a *App) startTickerLocked() {
	if a.playing {
		return
	}
	a.playing = true
	stop := make(chan struct{})
	cmd := make(chan time.Duration, 1)
	a.stopCh, a.cmdCh = stop, cmd
	go a.runTicker(stop, cmd, speedDuration(a.speed))
}

func (a *App) stopTickerLocked() {
	a.playing = false
	if a.stopCh != nil {
		close(a.stopCh)
		a.stopCh = nil
	}
	a.cmdCh = nil
}

func (a *App) applySpeedLocked() {
	if !a.playing || a.cmdCh == nil {
		return
	}
	select {
	case <-a.cmdCh:
	default:
	}
	select {
	case a.cmdCh <- speedDuration(a.speed):
	default:
	}
}

func (a *App) runTicker(stop <-chan struct{}, cmd <-chan time.Duration, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	lastEmit := time.Now()
	for {
		select {
		case <-ticker.C:
			a.mu.Lock()
			if a.screen != "game" && a.screen != "god" {
				a.mu.Unlock()
				return
			}
			a.game.Tick()
			if a.screen == "game" {
				player := a.game.Engine.Countries[a.playerID]
				if player != nil && (player.PendingDilemma != "" || player.PendingIdea != "" || player.PendingCall != nil) {
					a.stopTickerLocked()
				}
				if a.game.Engine.Providence != nil && a.game.Engine.Providence.Pending != nil {
					a.stopTickerLocked()
				}
				if a.game.Engine.Arena != nil && a.game.Engine.Arena.PendingCrisis != nil {
					a.stopTickerLocked()
				}
				if winnerID, _ := a.game.Engine.Victory(); winnerID != "" && !a.continueAfterVictory {
					a.stopTickerLocked()
				}
			}
			// Автосохранение.
			if a.autosaveDays > 0 {
				days := a.game.Engine.Time
				if days > 0 && days%a.autosaveDays == 0 && a.lastAutosaveDay != days {
					a.lastAutosaveDay = days
					if _, err := a.saveGameLocked(); err == nil {
						a.toastLocked("Автосохранение: " + formatGameDate(days))
					}
				}
			}
			st := a.stateLocked()
			now := time.Now()
			shouldEmit := now.Sub(lastEmit) >= 80*time.Millisecond || !a.playing
			if shouldEmit {
				lastEmit = now
			}
			a.mu.Unlock()
			if shouldEmit {
				a.emitState(st)
			}
		case iv := <-cmd:
			ticker.Reset(iv)
		case <-stop:
			return
		}
	}
}
