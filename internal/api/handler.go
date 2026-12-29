package api

import (
	"net/http"

	"github.com/CherePapa/EcoSim/internal/simulation"
	"github.com/gin-gonic/gin"
)

func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// sampleEra — эпоха первой по списку страны (в веб-режиме эпоха у каждой своя).
func sampleEra(engine *simulation.Engine) simulation.Era {
	ids := engine.CountryIDs()
	if len(ids) == 0 {
		return simulation.EraStone
	}
	if country, ok := engine.Countries[ids[0]]; ok {
		return country.Era
	}
	return simulation.EraStone
}

func (s *Server) getGameHandler(c *gin.Context) {
	s.mu.Lock()
	era := sampleEra(s.game.Engine)
	state := gin.H{
		"time":      s.game.Engine.Time,
		"era":       era.Key(),
		"eraTitle":  era.String(),
		"countries": s.game.Engine.Countries,
	}
	s.mu.Unlock()
	c.JSON(http.StatusOK, state)
}

func (s *Server) listCountriesHandler(c *gin.Context) {
	s.mu.Lock()
	countries := s.game.Engine.Countries
	s.mu.Unlock()
	c.JSON(http.StatusOK, countries)
}

func (s *Server) tickHandler(c *gin.Context) {
	s.mu.Lock()
	s.game.Tick()
	time := s.game.Engine.Time
	sample := sampleEra(s.game.Engine)
	s.mu.Unlock()
	era := sample.Key()
	eraTitle := sample.String()
	c.JSON(http.StatusOK, gin.H{
		"time":     time,
		"era":      era,
		"eraTitle": eraTitle,
	})
}

func (s *Server) saveGameHandler(c *gin.Context) {
	s.mu.Lock()
	name, err := s.game.Save()
	s.mu.Unlock()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Game saved", "file": name})
}

func (s *Server) listSavesHandler(c *gin.Context) {
	saves, err := s.game.Storage.ListSaves()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"saves": saves})
}

func (s *Server) loadGameHandler(c *gin.Context) {
	var req struct {
		File string `json:"file" form:"file" binding:"required"`
	}
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	engine, err := s.game.Storage.LoadGame(req.File)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s.game.Engine = engine
	c.JSON(http.StatusOK, gin.H{
		"message": "Game loaded",
		"file":    req.File,
		"time":    engine.Time,
		"era":     sampleEra(engine).Key(),
	})
}
