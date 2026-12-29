package api

import (
	"path/filepath"
	"sync"

	"github.com/CherePapa/EcoSim/internal/core"
	"github.com/gin-gonic/gin"
)

// Server — HTTP-сервер с явными зависимостями (без глобальных переменных).
type Server struct {
	game   *core.GameCore
	router *gin.Engine

	// mu защищает game.Engine: запросы приходят concurrently.
	mu sync.Mutex
}

// NewServer создаёт сервер. staticDir — папка со статикой фронтенда;
// если пустая, статика не раздаётся.
func NewServer(game *core.GameCore, staticDir string) *Server {
	s := &Server{
		game:   game,
		router: gin.Default(),
	}

	if staticDir != "" {
		s.router.Static("/static", staticDir)
		s.router.StaticFile("/", filepath.Join(staticDir, "index.html"))
	}
	s.setupRoutes()
	return s
}

// Run запускает HTTP-сервер на указанном порту.
func (s *Server) Run(port string) error {
	return s.router.Run(":" + port)
}

// Handler возвращает http.Handler (удобно для тестов).
func (s *Server) Handler() *gin.Engine {
	return s.router
}

func (s *Server) setupRoutes() {
	s.router.GET("/health", s.healthHandler)
	s.router.GET("/game", s.getGameHandler)
	s.router.POST("/tick", s.tickHandler)
	s.router.GET("/countries", s.listCountriesHandler)
	s.router.POST("/save", s.saveGameHandler)
	s.router.GET("/saves", s.listSavesHandler)
	s.router.POST("/load", s.loadGameHandler)
}
