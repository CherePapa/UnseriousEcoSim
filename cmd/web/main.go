package main

import (
	"flag"
	"log"

	"github.com/CherePapa/EcoSim/internal/api"
	"github.com/CherePapa/EcoSim/internal/core"
)

func main() {
	saveDir := flag.String("saves", "./saves", "Save directory path")
	port := flag.String("port", "8080", "Server port")
	staticDir := flag.String("static", "./legacy/web-frontend/static", "Frontend static files directory")
	flag.Parse()

	game, err := core.NewGame(*saveDir)
	if err != nil {
		log.Fatalf("Failed to initialize game: %v", err)
	}

	server := api.NewServer(game, *staticDir)
	log.Printf("Starting web server on :%s", *port)
	if err := server.Run(*port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
