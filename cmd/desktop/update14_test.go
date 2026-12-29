package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestAppUpdate14StoneAgeFlow проверяет «Первый огонь» через Wails-бэкенд:
// старт партии с каменным слоем, окно «Первый огонь», тотем, обряд, охота,
// рисунок, племя, сохранение и загрузка.
func TestAppUpdate14StoneAgeFlow(t *testing.T) {
	saveDir := t.TempDir()
	app := NewApp(saveDir, 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	if len(st.Countries) == 0 {
		t.Fatal("no countries")
	}
	pid := st.Countries[0].ID
	if res := app.StartGame(pid); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	st = app.GetState()
	if !st.Stone.Ready || !st.Stone.InStoneAge || st.Stone.StageTitle == "" {
		t.Fatalf("state stone summary missing: %+v", st.Stone)
	}
	view := app.GetStoneAge()
	if !view.InStoneAge || view.Shaman == nil || len(view.Totems) != 6 || len(view.Hunts) != 5 || len(view.Murals) != 8 {
		t.Fatalf("stone age view wrong: inStone=%v shaman=%+v totems=%d hunts=%d murals=%d",
			view.InStoneAge, view.Shaman, len(view.Totems), len(view.Hunts), len(view.Murals))
	}
	if !view.BronzeBlocked || view.BronzeReason == "" {
		t.Errorf("bronze must be blocked at stage 0: %+v", view.BronzeBlocked)
	}

	app.mu.Lock()
	e := app.game.Engine
	player := e.Countries[pid]
	player.Treasury = 5000
	for _, good := range []string{"wheat", "wood", "tools", "stone"} {
		if player.Resources[good] == nil {
			player.Resources[good] = &simulation.Resource{Name: good, Price: 1}
		}
		player.Resources[good].Quantity = 500
	}
	owned := e.World.TilesByOwner(pid)
	if len(owned) > 0 {
		owned[0].Terrain = simulation.TerrainPlains
	}
	app.mu.Unlock()

	if res := app.StoneAgeAction("choose_totem", "", "great_goose"); !res.OK {
		t.Fatalf("choose_totem: %+v", res)
	}
	view = app.GetStoneAge()
	if view.TotemID != "great_goose" || view.TotemTitle != "Великий Гусь" {
		t.Errorf("totem not reflected: %q %q", view.TotemID, view.TotemTitle)
	}
	if res := app.StoneAgeAction("ritual", "", "rain"); !res.OK {
		t.Fatalf("ritual: %+v", res)
	}
	view = app.GetStoneAge()
	if view.RitualCooldown <= 0 || view.RitualsDone != 1 {
		t.Errorf("ritual not applied: cooldown=%d done=%d", view.RitualCooldown, view.RitualsDone)
	}
	if res := app.StoneAgeAction("start_hunt", "", "bison"); !res.OK {
		t.Fatalf("start_hunt: %+v", res)
	}
	view = app.GetStoneAge()
	if view.ActiveHunt == nil || view.ActiveHunt.DaysLeft <= 0 {
		t.Errorf("active hunt not shown: %+v", view.ActiveHunt)
	}
	if res := app.StoneAgeAction("cave_artist", "", ""); !res.OK {
		t.Fatalf("cave_artist: %+v", res)
	}
	view = app.GetStoneAge()
	if view.MuralsFound != 1 || len(view.Murals) != 8 || !view.Murals[0].Found {
		t.Errorf("mural not applied: found=%d murals=%+v", view.MuralsFound, view.Murals)
	}

	// Племя: породниться.
	app.mu.Lock()
	tiles := e.StoneTribeTilesNear(player)
	app.mu.Unlock()
	if len(tiles) == 0 {
		t.Fatal("no tribes near player")
	}
	tile := tiles[0]
	app.mu.Lock()
	if tile.Tribe.Attitude == nil {
		tile.Tribe.Attitude = map[string]int{}
	}
	tile.Tribe.Attitude[pid] = 70
	app.mu.Unlock()
	coord := fmt.Sprintf("%d:%d", tile.Q, tile.R)
	if res := app.StoneAgeAction("tribe_kinship", coord, ""); !res.OK {
		t.Fatalf("tribe_kinship: %+v", res)
	}
	view = app.GetStoneAge()
	if view.KinTribes != 1 || len(view.Tribes) == 0 || !view.Tribes[0].Kin {
		t.Errorf("kinship not reflected: kin=%d tribes=%+v", view.KinTribes, view.Tribes[:min(1, len(view.Tribes))])
	}
	if res := app.StoneAgeAction("no_such_action", "", ""); res.OK {
		t.Error("unknown stone action must fail")
	}

	// Сохранение и загрузка сохраняют каменный слой.
	if res := app.SaveGame(); !res.OK {
		t.Fatalf("SaveGame: %+v", res)
	}
	metas, err := app.game.Storage.ListSaveInfos()
	if err != nil || len(metas) == 0 {
		t.Fatalf("ListSaveInfos: %v metas=%d", err, len(metas))
	}
	saveName := metas[len(metas)-1].FileName
	app.mu.Lock()
	e.Countries[pid].StoneTotem = ""
	app.mu.Unlock()
	if res := app.LoadGame(saveName); !res.OK {
		t.Fatalf("LoadGame: %+v", res)
	}
	view = app.GetStoneAge()
	if view.TotemID != "great_goose" || view.MuralsFound != 1 || view.KinTribes != 1 {
		t.Errorf("stone state not restored: totem=%q murals=%d kin=%d", view.TotemID, view.MuralsFound, view.KinTribes)
	}
	if st := app.GetState(); st.Stone.TotemTitle != "Великий Гусь" {
		t.Errorf("state summary not restored: %+v", st.Stone)
	}
}
