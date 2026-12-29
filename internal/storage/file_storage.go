package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// CurrentVersion — версия формата сохранения.
// 19.0 (обновление 0.11): многодневные битвы с тактиками, резервами и
// активными боями на карте.
// 20.0 (обновление 0.12): в сейве хранятся «нравы мира» (агрессивность ИИ,
// частота событий и дилемм, скорость науки).
// 21.0 (обновление 0.13): «Корона и кровь» — династии, наследники, регентство,
// претенденты, личные унии и войны за наследство.
// 22.0 (обновление 0.14): «Первый огонь» — стадии Каменного века, тотем,
// шаман, охота на мегафауну, трофеи, наскальные рисунки и родство с племенами.
// 23.0 (обновление 0.15): «Бронза и клинопись» — стадии Бронзового века,
// писец, клинописные таблички, колесницы и караваны.
// 24.0 (обновление 0.16): «Мрамор и форум» — стадии Античности, философская
// школа, мраморные шедевры, триумфы и великие посольства.
// 25.0 (обновление 0.23): «Божественная канцелярия» — отдельный режим
// симулятора бога: флаг god_mode, состояние DivineState (вера, ранги, силы,
// благочестие, заповеди и финал). Сейвы 24.0–12.0 по-прежнему загружаются и
// мягко мигрируют; старые сейвы считаются обычными партиями без бога.
// 26.0 (обновление 0.24): «Крест, замок и чума» — стадии Средневековья,
// путь короны, твердыни, турниры, великие ярмарки и Чёрная смерть.
// 27.0 (обновление 0.25): «Услышьте молитвы» — молитвы смертных, ропот,
// заслуги канцелярии и счётчики для них в DivineState.
// 28.0 (обновление 0.26): «Порох и типографии» — стадии Раннего Нового
// времени, путь развития, институты, займы, экспедиции и ересь.
// 29.0 (обновление 0.27): «Власть и смута» — коррупция, смута, действия
// власти, революции и законы власти.
// 30.0 (обновление 0.28): «Пантеон» (режим бога 2.0) — соперник-бог,
// избранный народ, божественные сценарии и три новых божества.
// 31.0 (обновление 0.29): «Знамения небес» — нейтральное Провидение в основной игре.
// 32.0 (обновление 0.30): «Пар и сталь» — слой Индустриальной эры.
// 33.0 (обновление 0.31): «Век тревог» — экономический цикл, тревожность,
// трудовые споры, санитария и пакты с движениями.
// 34.0 (обновление 0.32): «Мировая арена» — великие державы, сферы влияния,
// кризисы, мировые войны и мирные конференции.
const CurrentVersion = "34.0"

// LegacySaveVersions — предыдущие форматы, которые ещё можно загрузить.
var LegacySaveVersions = []string{"33.0", "32.0", "31.0", "30.0", "29.0", "28.0", "27.0", "26.0", "25.0", "24.0", "23.0", "22.0", "21.0", "20.0", "19.0", "18.0", "17.0", "16.0", "15.0", "14.0", "13.0", "12.0"}

// LegacySaveVersion — самый старый поддерживаемый формат (для тестов и подсказок).
const LegacySaveVersion = "12.0"

// IsLoadableVersion сообщает, поддерживается ли версия файла сохранения.
func IsLoadableVersion(version string) bool {
	if version == CurrentVersion {
		return true
	}
	for _, old := range LegacySaveVersions {
		if version == old {
			return true
		}
	}
	return false
}

// SaveData — то, что реально пишется в файл сохранения.
type SaveData struct {
	Version       string                             `json:"version"`
	SavedAt       time.Time                          `json:"saved_at"`
	Time          int                                `json:"time"`
	PlayerCountry string                             `json:"player_country,omitempty"`
	GodMode       bool                               `json:"god_mode,omitempty"`
	Divine        *simulation.DivineState            `json:"divine,omitempty"`
	Providence    *simulation.ProvidenceState        `json:"providence,omitempty"`
	Anxiety       *simulation.AnxietyState           `json:"anxiety,omitempty"`
	Arena         *simulation.ArenaState             `json:"arena,omitempty"`
	Rules         simulation.WorldRules              `json:"rules,omitempty"`
	Prices        map[string]float64                 `json:"prices,omitempty"`
	Chronicle     []simulation.ChronicleEntry        `json:"chronicle,omitempty"`
	WorldNews     []simulation.WorldNewsItem         `json:"world_news,omitempty"`
	Memes         []*simulation.MemeState            `json:"memes,omitempty"`
	Wars          []*simulation.WarState             `json:"wars,omitempty"`
	Armies        []*simulation.Army                 `json:"armies,omitempty"`
	ArmySeq       int                                `json:"army_seq,omitempty"`
	Battles       []*simulation.Battle               `json:"battles,omitempty"`
	BattleSeq     int                                `json:"battle_seq,omitempty"`
	Tributes      []*simulation.Tribute              `json:"tributes,omitempty"`
	PriceHistory  map[string][]float64               `json:"price_history,omitempty"`
	Market        map[string]*simulation.MarketState `json:"market,omitempty"`
	TradeRoutes   []*simulation.TradeRoute           `json:"trade_routes,omitempty"`
	TradeDeals    []simulation.TradeDeal             `json:"trade_deals,omitempty"`
	RouteSeq      int                                `json:"route_seq,omitempty"`
	Congress      *simulation.CongressState          `json:"congress,omitempty"`
	CongressNext  int                                `json:"congress_next,omitempty"`
	CongressNum   int                                `json:"congress_number,omitempty"`
	CongressRes   map[string]int                     `json:"congress_resolutions,omitempty"`
	CongressHist  []string                           `json:"congress_history,omitempty"`
	Unions        []*simulation.PersonalUnion        `json:"unions,omitempty"`
	UnionSeq      int                                `json:"union_seq,omitempty"`
	ThroneClaims  []*simulation.ThroneClaim          `json:"throne_claims,omitempty"`
	Countries     map[string]*simulation.Country     `json:"countries"`
	World         *simulation.World                  `json:"world"`
}

// Storage — файловое хранилище сохранений.
type Storage struct {
	saveDir string
}

// New создаёт хранилище в указанной папке (папка создаётся при необходимости).
func New(path string) (*Storage, error) {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create save directory: %w", err)
	}
	return &Storage{saveDir: path}, nil
}

// writeJSONAtomic записывает JSON во временный файл и подменяет целевой
// файл одним Rename — так сохранение не побьётся при сбое посреди записи.
func writeJSONAtomic(filename string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal save: %w", err)
	}

	dir := filepath.Dir(filename)
	tmp, err := os.CreateTemp(dir, ".save-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpName, filename); err != nil {
		cleanup()
		return fmt.Errorf("replace save file: %w", err)
	}
	return nil
}

// SaveGame сохраняет всю игру в один файл и возвращает его имя.
func (s *Storage) SaveGame(engine *simulation.Engine) (string, error) {
	now := time.Now()
	name := fmt.Sprintf("ecosim_%s.json", now.Format("2006-01-02_15-04-05"))
	if _, err := os.Stat(filepath.Join(s.saveDir, name)); err == nil {
		// Два сохранения в одну секунду — добавляем миллисекунды.
		name = fmt.Sprintf("ecosim_%s.json", now.Format("2006-01-02_15-04-05.000"))
	}

	data := SaveData{
		Version:       CurrentVersion,
		SavedAt:       now.UTC(),
		Time:          engine.Time,
		PlayerCountry: engine.PlayerCountry,
		GodMode:       engine.GodMode,
		Divine:        engine.Divine,
		Providence:    engine.Providence,
		Anxiety:       engine.Anxiety,
		Arena:         engine.Arena,
		Rules:         engine.Rules.Normalized(),
		Prices:        engine.Prices,
		Chronicle:     engine.Chronicle,
		WorldNews:     engine.WorldNews,
		Memes:         engine.Memes,
		Wars:          engine.Wars,
		Armies:        engine.Armies,
		ArmySeq:       engine.ArmySeq,
		Battles:       engine.Battles,
		BattleSeq:     engine.BattleSeq,
		Tributes:      engine.Tributes,
		PriceHistory:  engine.PriceHistory,
		Market:        engine.Market,
		TradeRoutes:   engine.TradeRoutes,
		TradeDeals:    engine.TradeDeals,
		RouteSeq:      engine.RouteSeq,
		Congress:      engine.Congress,
		CongressNext:  engine.CongressNext,
		CongressNum:   engine.CongressNumber,
		CongressRes:   engine.CongressResolutions,
		CongressHist:  engine.CongressHistory,
		Unions:        engine.Unions,
		UnionSeq:      engine.UnionSeq,
		ThroneClaims:  engine.ThroneClaims,
		Countries:     engine.Countries,
		World:         engine.World,
	}
	if err := writeJSONAtomic(filepath.Join(s.saveDir, name), data); err != nil {
		return "", err
	}
	return name, nil
}

// LoadGame загружает игру из файла в папке сохранений.
// Принимает только имя файла: путь за пределы папки сохранений невозможен.
func (s *Storage) LoadGame(filename string) (*simulation.Engine, error) {
	name := filepath.Base(filename)
	if name != filename || !strings.EqualFold(filepath.Ext(name), ".json") {
		return nil, errors.New("invalid save file name")
	}

	raw, err := os.ReadFile(filepath.Join(s.saveDir, name))
	if err != nil {
		return nil, fmt.Errorf("read save %q: %w", name, err)
	}
	// Некоторые редакторы сохраняют JSON с BOM — терпим его.
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	var data struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("parse save header %q: %w", name, err)
	}
	if !IsLoadableVersion(data.Version) {
		return nil, fmt.Errorf("unsupported save version %q (expected %q or legacy 33.0–12.0)", data.Version, CurrentVersion)
	}

	var save SaveData
	if err := json.Unmarshal(raw, &save); err != nil {
		return nil, fmt.Errorf("parse save %q: %w", name, err)
	}
	if save.World == nil || len(save.World.Tiles) == 0 {
		return nil, fmt.Errorf("save %q has no world map", name)
	}

	engine := simulation.NewEngine(0)
	engine.Time = save.Time
	engine.PlayerCountry = save.PlayerCountry
	engine.GodMode = save.GodMode
	engine.Divine = save.Divine
	engine.Providence = save.Providence
	engine.Anxiety = save.Anxiety
	engine.Arena = save.Arena
	// Старые сейвы (19.0 и раньше) не знали нравов мира — им достаются обычные.
	engine.Rules = save.Rules.Normalized()
	if len(save.Prices) > 0 {
		engine.Prices = save.Prices
	}
	engine.World = save.World
	engine.World.RebuildIndex()
	engine.Chronicle = save.Chronicle
	engine.WorldNews = save.WorldNews
	engine.Memes = save.Memes
	engine.Wars = save.Wars
	engine.Armies = save.Armies
	engine.ArmySeq = save.ArmySeq
	engine.Battles = save.Battles
	engine.BattleSeq = save.BattleSeq
	engine.Tributes = save.Tributes
	if len(save.PriceHistory) > 0 {
		engine.PriceHistory = save.PriceHistory
	}
	if save.Countries != nil {
		engine.Countries = save.Countries
	}
	if save.Market != nil {
		engine.Market = save.Market
	}
	engine.TradeRoutes = save.TradeRoutes
	engine.TradeDeals = save.TradeDeals
	engine.RouteSeq = save.RouteSeq
	engine.Congress = save.Congress
	engine.CongressNumber = save.CongressNum
	engine.CongressResolutions = save.CongressRes
	engine.CongressHistory = save.CongressHist
	engine.Unions = save.Unions
	engine.UnionSeq = save.UnionSeq
	engine.ThroneClaims = save.ThroneClaims
	if save.CongressNext > 0 {
		engine.CongressNext = save.CongressNext
	} else {
		// Старые сейвы (15.0 и раньше): первый Конгресс соберётся через месяц.
		engine.CongressNext = engine.Time + 30
	}
	engine.EnsureCapitals()
	// Старые сейвы (16.0 и раньше) не знали имён и благоустройства городов.
	engine.EnsureCityNames()
	// Старые сейвы (до 0.10.1) не знали рек — прокладываем их по рельефу.
	if engine.World != nil {
		engine.World.EnsureRivers()
	}
	if save.Armies == nil && save.ArmySeq == 0 {
		engine.CreateStartingArmies()
	}
	engine.EnsureTradeDefaults()
	engine.InitEvents()
	// 0.23: сейв режима бога возвращается в том же режиме и с живыми слоями.
	if engine.GodMode {
		engine.PlayerCountry = simulation.GodCountryID
		engine.Soften = true
		engine.PlayerAssist = false
		engine.Providence = nil // в режиме бога нейтральное Провидение не действует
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
	}
	return engine, nil
}

// SaveGameNamed сохраняет игру под заданным именем файла (например,
// «ecosim_autosave.json»). Имя не должно содержать путь.
func (s *Storage) SaveGameNamed(engine *simulation.Engine, name string) error {
	base := filepath.Base(name)
	if base != name || !strings.EqualFold(filepath.Ext(base), ".json") {
		return errors.New("invalid save file name")
	}
	now := time.Now()
	data := SaveData{
		Version:       CurrentVersion,
		SavedAt:       now.UTC(),
		Time:          engine.Time,
		PlayerCountry: engine.PlayerCountry,
		GodMode:       engine.GodMode,
		Divine:        engine.Divine,
		Providence:    engine.Providence,
		Anxiety:       engine.Anxiety,
		Arena:         engine.Arena,
		Rules:         engine.Rules.Normalized(),
		Prices:        engine.Prices,
		Chronicle:     engine.Chronicle,
		WorldNews:     engine.WorldNews,
		Memes:         engine.Memes,
		Wars:          engine.Wars,
		Armies:        engine.Armies,
		ArmySeq:       engine.ArmySeq,
		Battles:       engine.Battles,
		BattleSeq:     engine.BattleSeq,
		Tributes:      engine.Tributes,
		PriceHistory:  engine.PriceHistory,
		Market:        engine.Market,
		TradeRoutes:   engine.TradeRoutes,
		TradeDeals:    engine.TradeDeals,
		RouteSeq:      engine.RouteSeq,
		Congress:      engine.Congress,
		CongressNext:  engine.CongressNext,
		CongressNum:   engine.CongressNumber,
		CongressRes:   engine.CongressResolutions,
		CongressHist:  engine.CongressHistory,
		Unions:        engine.Unions,
		UnionSeq:      engine.UnionSeq,
		ThroneClaims:  engine.ThroneClaims,
		Countries:     engine.Countries,
		World:         engine.World,
	}
	return writeJSONAtomic(filepath.Join(s.saveDir, base), data)
}

// SaveMeta — краткая информация о сохранении для списка в меню загрузки.
type SaveMeta struct {
	FileName      string
	SavedAt       time.Time
	Time          int
	PlayerCountry string
	PlayerName    string
	Era           string
	GDP           float64
	Version       string
	Valid         bool
	Legacy        bool
	GodMode       bool // 0.23: сохранение режима бога
}

// ListSaveInfos читает метаданные всех сохранений (без загрузки мира).
func (s *Storage) ListSaveInfos() ([]SaveMeta, error) {
	names, err := s.ListGameSaves()
	if err != nil {
		return nil, err
	}
	metas := make([]SaveMeta, 0, len(names))
	for _, name := range names {
		meta := SaveMeta{FileName: name}
		raw, readErr := os.ReadFile(filepath.Join(s.saveDir, name))
		if readErr == nil {
			raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
			var info struct {
				Version       string    `json:"version"`
				SavedAt       time.Time `json:"saved_at"`
				Time          int       `json:"time"`
				PlayerCountry string    `json:"player_country"`
				GodMode       bool      `json:"god_mode"`
				Countries     map[string]struct {
					Name string  `json:"name"`
					Era  string  `json:"era"`
					GDP  float64 `json:"gdp"`
				} `json:"countries"`
			}
			if json.Unmarshal(raw, &info) == nil {
				meta.Version = info.Version
				meta.Valid = IsLoadableVersion(info.Version)
				meta.Legacy = info.Version != CurrentVersion && meta.Valid
				meta.SavedAt = info.SavedAt
				meta.Time = info.Time
				meta.PlayerCountry = info.PlayerCountry
				meta.GodMode = info.GodMode
				if info.GodMode {
					meta.PlayerName = "Мир богов"
					meta.Era = "Режим бога"
				}
				if c, ok := info.Countries[info.PlayerCountry]; ok {
					meta.PlayerName = c.Name
					meta.Era = c.Era
					meta.GDP = c.GDP
				}
			}
		}
		if meta.SavedAt.IsZero() {
			if stat, statErr := os.Stat(filepath.Join(s.saveDir, name)); statErr == nil {
				meta.SavedAt = stat.ModTime()
			}
		}
		metas = append(metas, meta)
	}
	return metas, nil
}

// DeleteSave удаляет файл сохранения (только из папки сохранений).
func (s *Storage) DeleteSave(name string) error {
	base := filepath.Base(name)
	if base != name || !strings.EqualFold(filepath.Ext(base), ".json") {
		return errors.New("invalid save file name")
	}
	return os.Remove(filepath.Join(s.saveDir, base))
}

// ListGameSaves возвращает только сохранения игры (ecosim_*.json),
// отсортированные от новых к старым.
func (s *Storage) ListGameSaves() ([]string, error) {
	saves, err := s.ListSaves()
	if err != nil {
		return nil, err
	}
	var games []string
	for _, name := range saves {
		if strings.HasPrefix(name, "ecosim_") {
			games = append(games, name)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(games)))
	return games, nil
}

// ListSaves возвращает отсортированный список доступных сохранений.
func (s *Storage) ListSaves() ([]string, error) {
	files, err := os.ReadDir(s.saveDir)
	if err != nil {
		return nil, err
	}

	var saves []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			saves = append(saves, file.Name())
		}
	}
	sort.Strings(saves)
	return saves, nil
}
