package main

import (
	"fmt"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- Альманах: праздники, чудеса, изобретения, достижения ----------

type AlmanacView struct {
	Treasury             float64           `json:"treasury"`
	FestivalTitle        string            `json:"festivalTitle,omitempty"`
	FestivalDays         int               `json:"festivalDays"`
	FestivalTotal        int               `json:"festivalTotal"`
	FestivalCooldown     int               `json:"festivalCooldown"`
	Festivals            []FestivalCard    `json:"festivals"`
	Wonders              []WonderCard      `json:"wonders"`
	WonderOrder          *WonderOrderView  `json:"wonderOrder,omitempty"`
	Inventions           []InventionCard   `json:"inventions"`
	InventionPoints      float64           `json:"inventionPoints"`
	InventionThreshold   float64           `json:"inventionThreshold"`
	InventionCooldown    int               `json:"inventionCooldown"`
	InventionDone        int               `json:"inventionDone"`
	InventionArchived    int               `json:"inventionArchived"`
	InventionKnown       int               `json:"inventionKnown"`
	Achievements         []AchievementCard `json:"achievements"`
	AchievementsUnlocked int               `json:"achievementsUnlocked"`
	AchievementsTotal    int               `json:"achievementsTotal"`

	// 0.7: экспедиции и диковины.
	Expeditions     []ExpeditionCard     `json:"expeditions"`
	Expedition      *ExpeditionOrderView `json:"expedition,omitempty"`
	RelicsCollected int                  `json:"relicsCollected"`
	RelicsTotal     int                  `json:"relicsTotal"`
	ExpeditionsDone int                  `json:"expeditionsDone"`
}

type FestivalCard struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Effect       string         `json:"effect"`
	CostTreasury float64        `json:"costTreasury"`
	CostGoods    []ResourceLine `json:"costGoods"`
	DurationDays int            `json:"durationDays"`
	CooldownDays int            `json:"cooldownDays"`
	Laugh        float64        `json:"laugh"`
	GrowthPct    int            `json:"growthPct"`
	Active       bool           `json:"active"`
	DaysLeft     int            `json:"daysLeft"`
	CooldownLeft int            `json:"cooldownLeft"`
	CanStart     bool           `json:"canStart"`
	Reason       string         `json:"reason,omitempty"`
}

type WonderOrderView struct {
	Wonder   string `json:"wonder"`
	Title    string `json:"title"`
	Q        int    `json:"q"`
	R        int    `json:"r"`
	DaysLeft int    `json:"daysLeft"`
	Total    int    `json:"total"`
}

type WonderCard struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Effect       string         `json:"effect"`
	MinEra       string         `json:"minEra"`
	MinCity      int            `json:"minCity"`
	Coastal      bool           `json:"coastal"`
	CostTreasury float64        `json:"costTreasury"`
	CostGoods    []ResourceLine `json:"costGoods"`
	Days         int            `json:"days"`
	Laugh        float64        `json:"laugh"`
	Status       string         `json:"status"` // available | yours | foreign | building | building_foreign
	OwnerID      string         `json:"ownerId,omitempty"`
	OwnerName    string         `json:"ownerName,omitempty"`
	TileQ        int            `json:"tileQ"`
	TileR        int            `json:"tileR"`
	DaysLeft     int            `json:"daysLeft,omitempty"`
	OnThisTile   bool           `json:"onThisTile,omitempty"`
	CanBuild     bool           `json:"canBuild,omitempty"`
	Reason       string         `json:"reason,omitempty"`
}

type InventionCard struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Quirk        string  `json:"quirk"`
	Effect       string  `json:"effect"`
	MinEra       string  `json:"minEra"`
	Laugh        float64 `json:"laugh"`
	ArchiveLaugh float64 `json:"archiveLaugh"`
	State        string  `json:"state"` // known | implemented | archived | unknown
}

type AchievementCard struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Laugh       float64 `json:"laugh"`
	Unlocked    bool    `json:"unlocked"`
}

func (a *App) festivalCards(player *simulation.Country) []FestivalCard {
	e := a.game.Engine
	cards := make([]FestivalCard, 0, len(simulation.FestivalCatalog()))
	for _, def := range simulation.FestivalCatalog() {
		card := FestivalCard{
			ID: def.ID, Title: def.Title, Description: def.Description, Effect: def.Effect,
			CostTreasury: def.CostTreasury, DurationDays: def.DurationDays, CooldownDays: def.CooldownDays,
			Laugh: def.Laugh, GrowthPct: int(def.GrowthBonus*100 + 0.5),
			CooldownLeft: player.FestivalCooldown,
		}
		for _, key := range sortedMapKeys(def.CostGoods) {
			card.CostGoods = append(card.CostGoods, ResourceLine{Key: key, Name: simulation.ResourceTitle(key), Qty: def.CostGoods[key]})
		}
		if player.Festival == def.ID && player.FestivalDays > 0 {
			card.Active = true
			card.DaysLeft = player.FestivalDays
		}
		if err := e.CanStartFestival(player.ID, def.ID); err == nil {
			card.CanStart = true
		} else {
			card.Reason = err.Error()
		}
		cards = append(cards, card)
	}
	return cards
}

func (a *App) inventionCards(player *simulation.Country) []InventionCard {
	all := simulation.InventionCatalog()
	cards := make([]InventionCard, 0, len(all))
	for _, def := range all {
		state := "unknown"
		switch {
		case containsStr(player.Inventions, def.ID):
			state = "implemented"
		case containsStr(player.ArchivedInventions, def.ID):
			state = "archived"
		case containsStr(player.KnownInventions, def.ID):
			state = "known"
		}
		cards = append(cards, InventionCard{
			ID: def.ID, Title: def.Title, Description: def.Description, Quirk: def.Quirk,
			Effect: simulation.InventionEffect(def), MinEra: def.MinEra.String(),
			Laugh: def.Laugh, ArchiveLaugh: def.ArchiveLaugh, State: state,
		})
	}
	return cards
}

func wonderOrderView(e *simulation.Engine, c *simulation.Country) *WonderOrderView {
	if c == nil || c.WonderOrder == nil {
		return nil
	}
	order := c.WonderOrder
	title := order.Wonder
	total := 0
	if def, ok := simulation.LookupWonder(order.Wonder); ok {
		title, total = def.Title, def.BuildDays
	}
	return &WonderOrderView{Wonder: order.Wonder, Title: title, Q: order.TileQ, R: order.TileR, DaysLeft: order.DaysLeft, Total: total}
}

// wonderCards строит карточки чудес; если tile != nil, добавляет проверку
// возможности заложить чудо именно на этом гексе.
func (a *App) wonderCards(player *simulation.Country, tile *simulation.Tile) []WonderCard {
	e := a.game.Engine
	cards := make([]WonderCard, 0, len(simulation.WonderCatalog()))
	for _, def := range simulation.WonderCatalog() {
		card := WonderCard{
			ID: def.ID, Title: def.Title, Description: def.Description, Effect: def.Effect,
			MinEra: def.MinEra.String(), MinCity: def.MinCity, Coastal: def.Coastal,
			CostTreasury: def.CostTreasury, Days: def.BuildDays, Laugh: def.Laugh,
			Status: "available",
		}
		for _, key := range sortedMapKeys(def.CostGoods) {
			card.CostGoods = append(card.CostGoods, ResourceLine{Key: key, Name: simulation.ResourceTitle(key), Qty: def.CostGoods[key]})
		}
		state, ownerID, q, r, daysLeft := e.WonderStatus(def.ID)
		card.OwnerID, card.TileQ, card.TileR, card.DaysLeft = ownerID, q, r, daysLeft
		if ownerID != "" {
			if owner := e.Countries[ownerID]; owner != nil {
				card.OwnerName = owner.Name
			}
		}
		switch state {
		case "built":
			if ownerID == player.ID {
				card.Status = "yours"
			} else {
				card.Status = "foreign"
			}
		case "building":
			if ownerID == player.ID {
				card.Status = "building"
			} else {
				card.Status = "building_foreign"
			}
		}
		if tile != nil {
			if tile.Wonder == def.ID {
				card.OnThisTile = true
			}
			if err := e.CanStartWonder(player.ID, tile.Q, tile.R, def.ID); err == nil {
				card.CanBuild = true
			} else {
				card.Reason = err.Error()
			}
		}
		cards = append(cards, card)
	}
	return cards
}

func (a *App) achievementCards(player *simulation.Country) []AchievementCard {
	all := simulation.AchievementsCatalog()
	cards := make([]AchievementCard, 0, len(all))
	for _, def := range all {
		cards = append(cards, AchievementCard{
			ID: def.ID, Title: def.Title, Description: def.Description, Laugh: def.Laugh,
			Unlocked: containsStr(player.Achievements, def.ID),
		})
	}
	return cards
}

func (a *App) almanacLocked(player *simulation.Country) AlmanacView {
	e := a.game.Engine
	av := AlmanacView{
		Treasury:           player.Treasury,
		FestivalTitle:      simulation.FestivalName(player),
		FestivalDays:       player.FestivalDays,
		FestivalCooldown:   player.FestivalCooldown,
		Festivals:          a.festivalCards(player),
		Wonders:            a.wonderCards(player, nil),
		WonderOrder:        wonderOrderView(e, player),
		Inventions:         a.inventionCards(player),
		InventionPoints:    player.InventionPoints,
		InventionThreshold: simulation.InventionPointsThreshold,
		InventionCooldown:  player.InventionCooldown,
		InventionDone:      len(player.Inventions),
		InventionArchived:  len(player.ArchivedInventions),
		InventionKnown:     len(player.KnownInventions),
		Achievements:       a.achievementCards(player),
		Expeditions:        a.expeditionCards(player),
		Expedition:         expeditionOrderView(player),
		RelicsCollected:    len(player.Relics),
		RelicsTotal:        len(simulation.ExpeditionCatalog()),
		ExpeditionsDone:    player.ExpeditionsDone,
	}
	if player.Festival != "" && player.FestivalDays > 0 {
		if def, ok := simulation.LookupFestival(player.Festival); ok {
			av.FestivalTotal = def.DurationDays
		}
	}
	for _, ch := range av.Achievements {
		if ch.Unlocked {
			av.AchievementsUnlocked++
		}
	}
	av.AchievementsTotal = len(av.Achievements)
	return av
}

// festivalSummaryLine — короткая строка для обзора державы.
func festivalSummaryLine(c *simulation.Country) string {
	if c == nil {
		return ""
	}
	if title := simulation.FestivalName(c); title != "" {
		return fmt.Sprintf("%s — ещё %d дн.", title, c.FestivalDays)
	}
	return ""
}
