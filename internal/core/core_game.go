package core

import (
	"time"

	"github.com/CherePapa/EcoSim/internal/simulation"
	"github.com/CherePapa/EcoSim/internal/storage"
)

type GameCore struct {
	Engine  *simulation.Engine
	Storage *storage.Storage

	// seed фиксирует генератор мира (0 — каждый раз новый случайный).
	seed int64
}

// NewGame создаёт игру со случайным миром.
func NewGame(saveDir string) (*GameCore, error) {
	return NewGameWithSeed(saveDir, 0)
}

// NewGameWithSeed создаёт игру с фиксированным seed мира (0 — случайный).
func NewGameWithSeed(saveDir string, seed int64) (*GameCore, error) {
	store, err := storage.New(saveDir)
	if err != nil {
		return nil, err
	}
	game := &GameCore{Storage: store, seed: seed}
	game.NewEngine()
	return game, nil
}

// NewEngine создаёт свежий движок: при фиксированном seed мир каждый раз
// одинаковый, при случайном — новый.
func (g *GameCore) NewEngine() *simulation.Engine {
	return g.NewEngineWithCountries(simulation.DefaultCountryCount)
}

// NewEngineWithCountries (0.22) создаёт свежий движок с выбранным числом государств.
func (g *GameCore) NewEngineWithCountries(countryCount int) *simulation.Engine {
	seed := g.seed
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	g.Engine = simulation.NewEngineWithCountries(seed, countryCount)
	// 0.18–0.20: живая партия играет по щадящим правилам для игрока;
	// 0.19 добавил профиль ИИ, 0.20 — усиленных племён. Прямые вызовы
	// simulation.NewEngine в старых точных тестах остаются нейтральными.
	g.Engine.Soften = true
	return g.Engine
}

// Tick продвигает симуляцию на один шаг. Никакого диска здесь нет:
// запись на каждый тик убивала производительность и не проверялась на ошибки.
func (g *GameCore) Tick() {
	g.Engine.Tick()
}

// Save сохраняет текущую игру и возвращает имя файла сохранения.
func (g *GameCore) Save() (string, error) {
	return g.Storage.SaveGame(g.Engine)
}
