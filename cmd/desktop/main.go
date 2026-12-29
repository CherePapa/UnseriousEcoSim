package main

import (
	"embed"
	"flag"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:dist
var assets embed.FS

func main() {
	saveDir := flag.String("saves", "./saves", "Save directory path")
	seed := flag.Int64("seed", 0, "World seed (0 = random)")
	discordID := flag.String("discord-client-id", defaultDiscordClientID, "Discord Rich Presence application ID (empty = off)")
	flag.Parse()

	app := NewApp(*saveDir, *seed, *discordID)
	err := wails.Run(&options.App{
		Title:            "Unserious EcoSim",
		Width:            1600,
		Height:           920,
		MinWidth:         1180,
		MinHeight:        720,
		BackgroundColour: &options.RGBA{R: 11, G: 16, B: 24, A: 1},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		OnBeforeClose:    app.beforeClose,
		Bind:             []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
