package main

import (
	"flag"
	"log"

	"github.com/CherePapa/EcoSim/cmd/gui"
	"github.com/CherePapa/EcoSim/internal/core"
)

func main() {
	saveDir := flag.String("saves", "./saves", "Save directory path")
	seed := flag.Int64("seed", 0, "World seed (0 = random)")
	discordID := flag.String("discord-client-id", gui.DefaultDiscordClientID, "Discord Rich Presence application ID (empty = off)")
	flag.Parse()
	game, err := core.NewGameWithSeed(*saveDir, *seed)
	if err != nil {
		log.Fatalf("Failed to initialize game: %v", err)
	}

	app := gui.NewGUIApp(game)
	app.SetDiscordClientID(*discordID)
	app.Run()
}
