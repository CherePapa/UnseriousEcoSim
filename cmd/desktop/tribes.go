package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// «Племена и союзы» (0.21): окно «Племена» (F4), сводка для обзора державы и
// карточки племён с поручениями, клятвами, дарами и набегами.

var tribeAxial = [6][2]int{{1, 0}, {1, -1}, {0, -1}, {-1, 0}, {-1, 1}, {0, 1}}

type TribesSummaryView struct {
	Total      int `json:"total"`
	Border     int `json:"border"`
	Friendly   int `json:"friendly"`
	Hostile    int `json:"hostile"`
	Great      int `json:"great"`
	Pledged    int `json:"pledged"`
	QuestsDone int `json:"questsDone"`
	Gifts      int `json:"gifts"`
	GiftsTotal int `json:"giftsTotal"`
}

type TribeQuestView struct {
	simulation.TribeQuestDef
	Available    bool    `json:"available"`
	CanComplete  bool    `json:"canComplete"`
	Reason       string  `json:"reason,omitempty"`
	ResourceName string  `json:"resourceName,omitempty"`
	Have         float64 `json:"have"` // без omitempty: 0 на складе должен приходить как 0, а не undefined
	Summary      string  `json:"summary,omitempty"`
}

type TribeCardView struct {
	ID              string          `json:"id"`
	Q               int             `json:"q"`
	R               int             `json:"r"`
	Name            string          `json:"name"`
	Trait           string          `json:"trait"`
	TraitTitle      string          `json:"traitTitle"`
	TraitDesc       string          `json:"traitDesc"`
	Population      int             `json:"population"`
	Great           bool            `json:"great"`
	Attitude        int             `json:"attitude"`
	AttitudeTxt     string          `json:"attitudeTxt"`
	Trade           bool            `json:"trade"`
	Kin             bool            `json:"kin"`
	Pledged         bool            `json:"pledged"`
	GiftID          string          `json:"giftId"`
	GiftTitle       string          `json:"giftTitle"`
	GiftDesc        string          `json:"giftDesc"`
	Distance        int             `json:"distance"`
	Border          bool            `json:"border"`
	Staging         bool            `json:"staging"`
	ArmyStrength    float64         `json:"armyStrength"`
	TribePower      float64         `json:"tribePower"`
	Assessment      string          `json:"assessment"`
	CanGift         bool            `json:"canGift"`
	CanTrade        bool            `json:"canTrade"`
	CanBuyout       bool            `json:"canBuyout"`
	CanJoin         bool            `json:"canJoin"`
	GiftCost        float64         `json:"giftCost"`
	BuyoutWheat     float64         `json:"buyoutWheat"`
	BuyoutIron      float64         `json:"buyoutIron"`
	QuestTier       int             `json:"questTier"`
	QuestsMax       int             `json:"questsMax"`
	QuestAllDone    bool            `json:"questAllDone"`
	QuestLocked     bool            `json:"questLocked"`
	QuestLockReason string          `json:"questLockReason,omitempty"`
	Quest           *TribeQuestView `json:"quest,omitempty"`
}

type TribesView struct {
	Filter  string            `json:"filter"`
	Summary TribesSummaryView `json:"summary"`
	Items   []TribeCardView   `json:"items"`
}

func tribeHexDistance(q1, r1, q2, r2 int) int {
	dq, dr := q1-q2, r1-r2
	d := dq + dr
	if d < 0 {
		d = -d
	}
	a := dq
	if a < 0 {
		a = -a
	}
	c := dr
	if c < 0 {
		c = -c
	}
	return (a + d + c) / 2
}

func (a *App) tribesBorderCoordsLocked(player *simulation.Country) map[[2]int]bool {
	coords := map[[2]int]bool{}
	if a.game == nil || a.game.Engine == nil || a.game.Engine.World == nil || player == nil {
		return coords
	}
	for _, tile := range a.game.Engine.World.TilesByOwner(player.ID) {
		for _, d := range tribeAxial {
			coords[[2]int{tile.Q + d[0], tile.R + d[1]}] = true
		}
	}
	return coords
}

// tribesSummaryLocked — лёгкая сводка для обзора державы (без обхода поручений).
func (a *App) tribesSummaryLocked(player *simulation.Country) TribesSummaryView {
	sv := TribesSummaryView{GiftsTotal: len(simulation.TribeGifts())}
	e := a.game.Engine
	if e == nil || e.World == nil || player == nil {
		return sv
	}
	sv.QuestsDone = player.TribeQuestsDone
	sv.Pledged = player.TribePledges
	sv.Gifts = len(player.TribeGifts)
	border := a.tribesBorderCoordsLocked(player)
	for _, tile := range e.World.Tiles {
		if tile == nil || tile.Tribe == nil {
			continue
		}
		t := tile.Tribe
		sv.Total++
		if border[[2]int{tile.Q, tile.R}] {
			sv.Border++
		}
		att := 0
		if t.Attitude != nil {
			att = t.Attitude[player.ID]
		}
		pledged := simulation.TribePledged(t, player.ID)
		if att >= 40 || pledged {
			sv.Friendly++
		}
		if att <= -15 {
			sv.Hostile++
		}
		if simulation.IsGreatTribe(t) {
			sv.Great++
		}
	}
	return sv
}

// GetTribes возвращает список племён для окна «Племена и союзы» (F4).
// filter: border | all | friendly | hostile | quests | great | pledged.
func (a *App) GetTribes(filter string) TribesView {
	a.mu.Lock()
	defer a.mu.Unlock()
	view := TribesView{Filter: strings.ToLower(strings.TrimSpace(filter))}
	if a.screen != "game" || a.game == nil || a.game.Engine == nil {
		return view
	}
	e := a.game.Engine
	player := e.Countries[a.playerID]
	if player == nil || e.World == nil {
		return view
	}
	switch view.Filter {
	case "border", "all", "friendly", "hostile", "quests", "great", "pledged":
	default:
		view.Filter = "border"
	}
	view.Summary = a.tribesSummaryLocked(player)
	capQ, capR := 0, 0
	if cap := e.CapitalTile(player); cap != nil {
		capQ, capR = cap.Q, cap.R
	}
	borderCoords := a.tribesBorderCoordsLocked(player)
	staging := e.Soften && player.Era == simulation.EraStone && player.StoneStage == 0
	items := make([]TribeCardView, 0, 64)
	for _, tile := range e.World.Tiles {
		if tile == nil || tile.Tribe == nil {
			continue
		}
		t := tile.Tribe
		border := borderCoords[[2]int{tile.Q, tile.R}]
		att := 0
		if t.Attitude != nil {
			att = t.Attitude[player.ID]
		}
		pledged := simulation.TribePledged(t, player.ID)
		tier := 0
		if t.QuestDone != nil {
			tier = t.QuestDone[player.ID]
		}
		switch view.Filter {
		case "border":
			if !border {
				continue
			}
		case "friendly":
			if att < 40 && !pledged && !containsStr(t.KinWith, player.ID) {
				continue
			}
		case "hostile":
			if att > -15 {
				continue
			}
		case "great":
			if !simulation.IsGreatTribe(t) {
				continue
			}
		case "pledged":
			if !pledged {
				continue
			}
		case "quests":
			if tier >= simulation.TribeQuestMaxTier || att < -10 {
				continue
			}
		}
		card := a.tribeCardLocked(player, tile, capQ, capR, border, staging, att, pledged)
		if view.Filter == "quests" && card.Quest == nil {
			continue
		}
		items = append(items, card)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Border != items[j].Border {
			return items[i].Border
		}
		if items[i].Distance != items[j].Distance {
			return items[i].Distance < items[j].Distance
		}
		return items[i].ID < items[j].ID
	})
	if len(items) > 120 {
		items = items[:120]
	}
	view.Items = items
	return view
}

func (a *App) tribeCardLocked(player *simulation.Country, tile *simulation.Tile, capQ, capR int, border, staging bool, att int, pledged bool) TribeCardView {
	e := a.game.Engine
	t := tile.Tribe
	card := TribeCardView{
		ID: t.ID, Q: tile.Q, R: tile.R, Name: t.Name,
		Trait: t.Trait, TraitTitle: simulation.TribeTraitTitle(t.Trait), TraitDesc: simulation.TribeTraitDescription(t.Trait),
		Population: t.Population, Great: simulation.IsGreatTribe(t),
		Attitude: att, AttitudeTxt: formatAttitude(att),
		Trade: t.Trade[player.ID], Kin: containsStr(t.KinWith, player.ID), Pledged: pledged,
		GiftID: t.Gift, GiftTitle: t.Gift, Distance: tribeHexDistance(capQ, capR, tile.Q, tile.R),
		Border: border, Staging: staging,
		ArmyStrength: e.TribeAttackStrength(player.ID, tile.Q, tile.R),
		TribePower:   e.TribePowerFor(player.ID, t, tile.Terrain),
		CanGift:      att < simulation.MaxAttitude,
		CanTrade:     att >= simulation.TradeMinAttitude && !t.Trade[player.ID],
		CanBuyout:    t.Trade[player.ID] && att >= simulation.BuyoutMinAttitude,
		CanJoin:      att >= simulation.JoinMinAttitude || (pledged && att >= simulation.TribePledgeJoinAttitude),
		GiftCost:     simulation.GiftCost(t),
		QuestsMax:    simulation.TribeQuestMaxTier,
	}
	if g, ok := simulation.LookupTribeGift(t.Gift); ok {
		card.GiftTitle = g.Title
		card.GiftDesc = g.Description
	}
	card.BuyoutWheat, card.BuyoutIron = simulation.BuyoutCost(t)
	card.Assessment = simulation.WarAssessment(card.ArmyStrength, card.TribePower)
	if t.QuestDone != nil {
		card.QuestTier = t.QuestDone[player.ID]
	}
	if card.QuestTier >= simulation.TribeQuestMaxTier {
		card.QuestAllDone = true
	} else if def, err := e.TribeQuestFor(player.ID, tile.Q, tile.R); err == nil {
		_, cerr := e.CanCompleteTribeQuest(player.ID, tile.Q, tile.R)
		qv := &TribeQuestView{TribeQuestDef: def, Available: true, CanComplete: cerr == nil}
		if cerr != nil {
			qv.Reason = cerr.Error()
		}
		if def.Kind == "trial" {
			qv.Have = card.ArmyStrength
		} else {
			qv.Have = resourceQty(player, def.Resource)
			qv.ResourceName = simulation.ResourceTitle(def.Resource)
		}
		var rewards []string
		rewards = append(rewards, fmt.Sprintf("отношение +%d", def.RewardAttitude))
		if def.RewardLaugh > 0 {
			rewards = append(rewards, fmt.Sprintf("смех +%d", def.RewardLaugh))
		}
		if def.RewardTreasury > 0 {
			rewards = append(rewards, fmt.Sprintf("казна +%.0f", def.RewardTreasury))
		}
		if def.RewardPoints > 0 {
			rewards = append(rewards, fmt.Sprintf("очки древности +%d", def.RewardPoints))
		}
		if def.Final {
			rewards = append(rewards, "клятва дружбы и обычай племени")
		}
		qv.Summary = strings.Join(rewards, " · ")
		card.Quest = qv
	} else if strings.Contains(err.Error(), "обижено") {
		card.QuestLocked = true
		card.QuestLockReason = err.Error()
	}
	return card
}
