package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Первый огонь» (0.14): представления Каменного века ----------

type StoneSummaryView struct {
	Ready          bool   `json:"ready,omitempty"`
	InStoneAge     bool   `json:"inStoneAge,omitempty"`
	Stage          int    `json:"stage"`
	StageTitle     string `json:"stageTitle,omitempty"`
	Progress       int    `json:"progress"`
	NextThreshold  int    `json:"nextThreshold,omitempty"`
	NextStageTitle string `json:"nextStageTitle,omitempty"`
	BronzeBlocked  bool   `json:"bronzeBlocked,omitempty"`
	BronzeReason   string `json:"bronzeReason,omitempty"`
	TotemID        string `json:"totemId,omitempty"`
	TotemTitle     string `json:"totemTitle,omitempty"`
	ShamanName     string `json:"shamanName,omitempty"`
	ShamanTrait    string `json:"shamanTrait,omitempty"`
	HuntTitle      string `json:"huntTitle,omitempty"`
	HuntDays       int    `json:"huntDays,omitempty"`
	HuntSuccess    int    `json:"huntSuccess,omitempty"`
	Murals         int    `json:"murals"`
	MuralsTotal    int    `json:"muralsTotal"`
	Trophies       int    `json:"trophies"`
	TrophiesTotal  int    `json:"trophiesTotal"`
	KinTribes      int    `json:"kinTribes"`
	HuntHelp       int    `json:"huntHelp"`
	HuntHelpBy     string `json:"huntHelpBy,omitempty"`
}

type StoneStageView struct {
	Index     int    `json:"index"`
	Title     string `json:"title"`
	Threshold int    `json:"threshold"`
	Reached   bool   `json:"reached"`
	Current   bool   `json:"current"`
}

type StoneTotemView struct {
	Recommended  bool    `json:"recommended,omitempty"`
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Motto        string  `json:"motto"`
	Mods         string  `json:"mods"`
	TribeBonus   int     `json:"tribeBonus"`
	HuntBonus    int     `json:"huntBonus"`
	LaughPerTick float64 `json:"laughPerTick"`
	Selected     bool    `json:"selected"`
	CanChoose    bool    `json:"canChoose"`
	CostTreasury float64 `json:"costTreasury"`
	CostLaugh    float64 `json:"costLaugh"`
	Reason       string  `json:"reason,omitempty"`
}

type StoneShamanView struct {
	Name       string `json:"name"`
	Trait      string `json:"trait"`
	TraitTitle string `json:"traitTitle"`
	TraitDesc  string `json:"traitDesc"`
}

type StoneRitualView struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	CostText    string  `json:"costText"`
	Points      int     `json:"points"`
	Laugh       float64 `json:"laugh"`
	Available   bool    `json:"available"`
	Reason      string  `json:"reason,omitempty"`
}

type StoneHuntCatalogView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	TrophyTitle  string  `json:"trophyTitle"`
	TerrainsText string  `json:"terrainsText"`
	CostText     string  `json:"costText"`
	Days         int     `json:"days"`
	BaseSuccess  int     `json:"baseSuccess"`
	Points       int     `json:"points"`
	Laugh        float64 `json:"laugh"`
	Owned        bool    `json:"owned"`
	CanStart     bool    `json:"canStart"`
	Reason       string  `json:"reason,omitempty"`
}

type StoneActiveHuntView struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	DaysLeft int    `json:"daysLeft"`
	Success  int    `json:"success"`
}

type StoneTrophyView struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Owned bool   `json:"owned"`
}

type StoneMuralView struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Found       bool   `json:"found"`
}

type StoneTribeView struct {
	Q               int    `json:"q"`
	R               int    `json:"r"`
	Name            string `json:"name"`
	TraitTitle      string `json:"traitTitle"`
	Population      int    `json:"population"`
	Attitude        int    `json:"attitude"`
	Kin             bool   `json:"kin"`
	Trade           bool   `json:"trade"`
	GiftTitle       string `json:"giftTitle,omitempty"`
	RitualAvailable bool   `json:"ritualAvailable"`
	RitualReason    string `json:"ritualReason,omitempty"`
	KinAvailable    bool   `json:"kinAvailable"`
	KinReason       string `json:"kinReason,omitempty"`
	HelpAvailable   bool   `json:"helpAvailable"`
	HelpReason      string `json:"helpReason,omitempty"`
}

type StoneAgeView struct {
	InStoneAge     bool             `json:"inStoneAge"`
	Era            string           `json:"era"`
	Stage          int              `json:"stage"`
	StageTitle     string           `json:"stageTitle"`
	Progress       int              `json:"progress"`
	NextThreshold  int              `json:"nextThreshold"`
	NextStageTitle string           `json:"nextStageTitle,omitempty"`
	Stages         []StoneStageView `json:"stages"`

	BronzeBlocked bool    `json:"bronzeBlocked"`
	BronzeReason  string  `json:"bronzeReason,omitempty"`
	BronzeCost    float64 `json:"bronzeCost"`
	HasBronze     bool    `json:"hasBronze"`

	TotemID          string           `json:"totemId,omitempty"`
	TotemTitle       string           `json:"totemTitle,omitempty"`
	TotemDesc        string           `json:"totemDesc,omitempty"`
	TotemMotto       string           `json:"totemMotto,omitempty"`
	TotemChangeCost  float64          `json:"totemChangeCost"`
	TotemChangeLaugh float64          `json:"totemChangeLaugh"`
	Totems           []StoneTotemView `json:"totems"`

	Shaman         *StoneShamanView  `json:"shaman,omitempty"`
	RitualCooldown int               `json:"ritualCooldown"`
	Rituals        []StoneRitualView `json:"rituals"`

	ActiveHunt *StoneActiveHuntView   `json:"activeHunt,omitempty"`
	Hunts      []StoneHuntCatalogView `json:"hunts"`
	HuntHelp   int                    `json:"huntHelp"`
	HuntHelpBy string                 `json:"huntHelpBy,omitempty"`
	Trophies   []StoneTrophyView      `json:"trophies"`

	Murals         []StoneMuralView `json:"murals"`
	MuralsFound    int              `json:"muralsFound"`
	CanArtist      bool             `json:"canArtist"`
	ArtistReason   string           `json:"artistReason,omitempty"`
	ArtistCostText string           `json:"artistCostText"`

	Tribes      []StoneTribeView `json:"tribes"`
	TribesTotal int              `json:"tribesTotal"`

	Treasury    float64 `json:"treasury"`
	RitualsDone int     `json:"ritualsDone"`
	HuntsDone   int     `json:"huntsDone"`
	HuntsFailed int     `json:"huntsFailed"`
	ArtistsSent int     `json:"artistsSent"`
	KinTribes   int     `json:"kinTribes"`
}

func stoneGoodsCostText(treasury float64, goods map[string]float64) string {
	parts := make([]string, 0, len(goods)+1)
	if treasury > 0 {
		parts = append(parts, fmt.Sprintf("%.0f казны", treasury))
	}
	keys := make([]string, 0, len(goods))
	for k := range goods {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %g", simulation.ResourceTitle(k), goods[k]))
	}
	return strings.Join(parts, " · ")
}

func stoneTerrainsText(terrains []simulation.Terrain) string {
	names := make([]string, 0, len(terrains))
	for _, t := range terrains {
		switch t {
		case simulation.TerrainForest:
			names = append(names, "лес")
		case simulation.TerrainPlains:
			names = append(names, "равнины")
		case simulation.TerrainPasture:
			names = append(names, "пастбища")
		case simulation.TerrainHills:
			names = append(names, "холмы")
		case simulation.TerrainMountains:
			names = append(names, "горы")
		default:
			names = append(names, string(t))
		}
	}
	return strings.Join(names, " / ")
}

func (a *App) stoneSummaryLocked(player *simulation.Country) StoneSummaryView {
	if player == nil || !player.StoneReady {
		return StoneSummaryView{}
	}
	e := a.game.Engine
	sum := StoneSummaryView{
		Ready:         true,
		InStoneAge:    player.Era == simulation.EraStone,
		Stage:         player.StoneStage,
		StageTitle:    simulation.StoneStageTitle(player.StoneStage),
		Progress:      e.StoneProgress(player),
		NextThreshold: simulation.StoneNextThreshold(player),
		TotemID:       player.StoneTotem,
		TotemTitle:    simulation.StoneTotemTitle(player.StoneTotem),
		Murals:        len(player.StoneMurals),
		MuralsTotal:   len(simulation.StoneMurals()),
		Trophies:      len(player.StoneTrophies),
		TrophiesTotal: len(simulation.StoneHunts()),
		KinTribes:     player.StoneKinTribes,
		HuntHelp:      player.StoneHuntHelp,
		HuntHelpBy:    player.StoneHuntHelpBy,
	}
	if player.Era == simulation.EraStone && player.StoneStage < 3 {
		sum.NextStageTitle = simulation.StoneStageTitle(player.StoneStage + 1)
		sum.BronzeBlocked = true
		sum.BronzeReason = fmt.Sprintf("Бронза откроется на стадии «%s»: очки древности %d/%d", simulation.StoneStageTitle(3), sum.Progress, simulation.StoneStageThreshold(3))
	}
	if player.StoneShaman != nil {
		sum.ShamanName = player.StoneShaman.Name
		sum.ShamanTrait = simulation.StoneShamanTraitTitle(player.StoneShaman.Trait)
	}
	if player.StoneHunt != nil {
		sum.HuntTitle = player.StoneHunt.Title
		sum.HuntDays = player.StoneHunt.DaysLeft
		sum.HuntSuccess = player.StoneHunt.Success
	}
	return sum
}

func (a *App) stoneAgeViewLocked(player *simulation.Country) StoneAgeView {
	e := a.game.Engine
	e.EnsureStoneAge(player)
	view := StoneAgeView{
		InStoneAge:       player.Era == simulation.EraStone,
		Era:              player.Era.String(),
		Stage:            player.StoneStage,
		StageTitle:       simulation.StoneStageTitle(player.StoneStage),
		Progress:         e.StoneProgress(player),
		NextThreshold:    simulation.StoneNextThreshold(player),
		TotemID:          player.StoneTotem,
		TotemChangeCost:  simulation.StoneTotemChangeCost,
		TotemChangeLaugh: simulation.StoneTotemChangeLaugh,
		RitualCooldown:   player.StoneRitualCooldown,
		HuntHelp:         player.StoneHuntHelp,
		HuntHelpBy:       player.StoneHuntHelpBy,
		MuralsFound:      len(player.StoneMurals),
		TribesTotal:      len(e.StoneTribeTilesNear(player)),
		Treasury:         player.Treasury,
		RitualsDone:      player.StoneRitualsDone,
		HuntsDone:        player.StoneHuntsDone,
		HuntsFailed:      player.StoneHuntsFailed,
		ArtistsSent:      player.StoneArtistsSent,
		KinTribes:        player.StoneKinTribes,
		Stages:           []StoneStageView{},
		Totems:           []StoneTotemView{},
		Rituals:          []StoneRitualView{},
		Hunts:            []StoneHuntCatalogView{},
		Trophies:         []StoneTrophyView{},
		Murals:           []StoneMuralView{},
		Tribes:           []StoneTribeView{},
	}
	if view.InStoneAge && view.Stage < 3 {
		view.NextStageTitle = simulation.StoneStageTitle(view.Stage + 1)
		view.BronzeBlocked = true
		view.BronzeReason = fmt.Sprintf("Бронза откроется на стадии «%s»: очки древности %d/%d", simulation.StoneStageTitle(3), view.Progress, simulation.StoneStageThreshold(3))
	}
	for _, tech := range simulation.Technologies() {
		if tech.SetsEra == "bronze" && tech.ID == "bronze_working" {
			view.BronzeCost = tech.Cost
			break
		}
	}
	view.HasBronze = containsStr(player.Techs, "bronze_working")
	for i := 0; i < simulation.StoneStagesCount; i++ {
		th := simulation.StoneStageThreshold(i)
		view.Stages = append(view.Stages, StoneStageView{
			Index: i, Title: simulation.StoneStageTitle(i), Threshold: th,
			Reached: player.StoneStage >= i || player.Era > simulation.EraStone,
			Current: player.StoneStage == i,
		})
	}
	if def, ok := simulation.LookupStoneTotem(player.StoneTotem); ok {
		view.TotemTitle = def.Title
		view.TotemDesc = def.Description
		view.TotemMotto = def.Motto
	}
	for _, t := range simulation.StoneTotems() {
		tv := StoneTotemView{
			ID: t.ID, Title: t.Title, Description: t.Description, Motto: t.Motto,
			Mods: simulation.DescribeModifiers(t.Mods), TribeBonus: t.TribeBonus,
			HuntBonus: t.HuntBonus, LaughPerTick: t.LaughPerTick,
			Selected:     player.StoneTotem == t.ID,
			CostTreasury: simulation.StoneTotemChangeCost, CostLaugh: simulation.StoneTotemChangeLaugh,
		}
		if err := e.CanChooseTotem(player, t.ID); err == nil {
			tv.CanChoose = true
		} else {
			tv.Reason = err.Error()
		}
		// 0.34: первому тотему новичка учит наставник.
		if player.StoneTotem == "" && t.ID == "great_goose" && tv.CanChoose {
			tv.Recommended = true
		}
		view.Totems = append(view.Totems, tv)
	}
	if player.StoneShaman != nil {
		view.Shaman = &StoneShamanView{
			Name: player.StoneShaman.Name, Trait: player.StoneShaman.Trait,
			TraitTitle: simulation.StoneShamanTraitTitle(player.StoneShaman.Trait),
			TraitDesc:  simulation.StoneShamanTraitDesc(player.StoneShaman.Trait),
		}
	}
	for _, r := range simulation.StoneRituals() {
		rv := StoneRitualView{
			ID: r.ID, Title: r.Title, Description: r.Description,
			CostText: stoneGoodsCostText(r.CostTreasury, r.CostGoods),
			Points:   r.Points, Laugh: r.Laugh,
		}
		if err := e.CanPerformRitual(player, r.ID); err == nil {
			rv.Available = true
		} else {
			rv.Reason = err.Error()
		}
		view.Rituals = append(view.Rituals, rv)
	}
	if player.StoneHunt != nil {
		view.ActiveHunt = &StoneActiveHuntView{
			ID: player.StoneHunt.ID, Title: player.StoneHunt.Title,
			DaysLeft: player.StoneHunt.DaysLeft, Success: player.StoneHunt.Success,
		}
	}
	for _, h := range simulation.StoneHunts() {
		hv := StoneHuntCatalogView{
			ID: h.ID, Title: h.Title, Description: h.Description, TrophyTitle: h.TrophyTitle,
			TerrainsText: stoneTerrainsText(h.Terrains),
			CostText:     stoneGoodsCostText(h.CostTreasury, h.CostGoods),
			Days:         h.Days, BaseSuccess: h.BaseSuccess, Points: h.Points, Laugh: h.Laugh,
			Owned: containsStr(player.StoneTrophies, h.Trophy),
		}
		if err := e.CanStartStoneHunt(player, h.ID); err == nil {
			hv.CanStart = true
		} else {
			hv.Reason = err.Error()
		}
		view.Hunts = append(view.Hunts, hv)
		view.Trophies = append(view.Trophies, StoneTrophyView{ID: h.Trophy, Title: h.TrophyTitle, Owned: containsStr(player.StoneTrophies, h.Trophy)})
	}
	artistTreasury, artistGoods := simulation.CaveArtistCost(player)
	view.ArtistCostText = stoneGoodsCostText(artistTreasury, artistGoods)
	if err := e.CanSendCaveArtist(player); err == nil {
		view.CanArtist = true
	} else {
		view.ArtistReason = err.Error()
	}
	for _, m := range simulation.StoneMurals() {
		view.Murals = append(view.Murals, StoneMuralView{
			ID: m.ID, Title: m.Title, Description: m.Description, Found: containsStr(player.StoneMurals, m.ID),
		})
	}
	// Ближайшие племена (до 12).
	tiles := e.StoneTribeTilesNear(player)
	if len(tiles) > 12 {
		tiles = tiles[:12]
	}
	for _, tile := range tiles {
		tribe := tile.Tribe
		if tribe == nil {
			continue
		}
		att := 0
		if tribe.Attitude != nil {
			att = tribe.Attitude[player.ID]
		}
		tv := StoneTribeView{
			Q: tile.Q, R: tile.R, Name: tribe.Name, TraitTitle: simulation.TribeTraitTitle(tribe.Trait),
			Population: tribe.Population, Attitude: att, Kin: containsStr(tribe.KinWith, player.ID),
			Trade: tribe.Trade != nil && tribe.Trade[player.ID],
		}
		if def, ok := simulation.LookupTribeGift(tribe.Gift); ok {
			tv.GiftTitle = def.Title
		}
		if err := e.CanStoneTribeRitual(player); err == nil {
			tv.RitualAvailable = true
		} else {
			tv.RitualReason = err.Error()
		}
		if err := e.CanStoneKinship(player, tribe); err == nil {
			tv.KinAvailable = true
		} else {
			tv.KinReason = err.Error()
		}
		if err := e.CanStoneTribeHuntHelp(player, tribe); err == nil {
			tv.HelpAvailable = true
		} else {
			tv.HelpReason = err.Error()
		}
		view.Tribes = append(view.Tribes, tv)
	}
	return view
}

// GetStoneAge возвращает данные окна «Первый огонь».
func (a *App) GetStoneAge() StoneAgeView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return StoneAgeView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return StoneAgeView{}
	}
	return a.stoneAgeViewLocked(player)
}

// StoneAgeAction выполняет действие из окна «Первый огонь».
func (a *App) StoneAgeAction(kind, target, choice string) CommandResult {
	a.mu.Lock()
	if a.screen != "game" {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Нет активной игры"}
	}
	e := a.game.Engine
	pid := a.playerID
	if e.Countries[pid] == nil {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Страна игрока не найдена"}
	}
	kind = strings.TrimSpace(kind)
	var err error
	okMsg := "Готово"
	switch kind {
	case "choose_totem":
		err = e.ChooseTotem(pid, choice)
		okMsg = "Тотем выбран"
	case "ritual":
		err = e.PerformRitual(pid, choice)
		okMsg = "Обряд совершён"
	case "start_hunt":
		err = e.StartStoneHunt(pid, choice)
		okMsg = "Охотники отправились в поход"
	case "cave_artist":
		err = e.SendCaveArtist(pid)
		okMsg = "Художник нашёл новую пещеру"
	case "tribe_ritual", "tribe_kinship", "tribe_hunt_help":
		q, r, perr := parseStoneCoords(target)
		if perr != nil {
			err = perr
			break
		}
		switch kind {
		case "tribe_ritual":
			err = e.TribeRitual(pid, q, r)
			okMsg = "Обряд с племенем проведён"
		case "tribe_kinship":
			err = e.KinshipTribe(pid, q, r)
			okMsg = "Вы породнились с вождём племени"
		default:
			err = e.AskTribeHuntHelp(pid, q, r)
			okMsg = "Племя обещало помочь на охоте"
		}
	case "advance_stage":
		err = e.AdvanceStoneStage(pid)
		okMsg = "Стадия Каменного века выросла"
	default:
		err = fmt.Errorf("неизвестное действие Каменного века: %s", kind)
	}
	if err != nil {
		res := a.resultLocked(err, "")
		st := a.stateLocked()
		a.mu.Unlock()
		a.emitState(st)
		return res
	}
	a.worldSeq++
	res := a.resultLocked(nil, okMsg)
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}

func parseStoneCoords(s string) (int, int, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неверные координаты племени: %q", s)
	}
	q, err1 := strconv.Atoi(parts[0])
	r, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("неверные координаты племени: %q", s)
	}
	return q, r, nil
}
