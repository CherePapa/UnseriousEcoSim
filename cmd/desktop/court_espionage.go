package main

import (
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- Двор и должности (0.7) ----------

type CourtierView struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	TraitID      string  `json:"traitId"`
	TraitTitle   string  `json:"traitTitle"`
	TraitDesc    string  `json:"traitDesc"`
	Effect       string  `json:"effect"`
	LaughPerTick float64 `json:"laughPerTick,omitempty"`
	Salary       float64 `json:"salary"`
	Slot         string  `json:"slot,omitempty"`
	SlotTitle    string  `json:"slotTitle,omitempty"`
}

type CourtSlotView struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Description  string        `json:"description"`
	BaseEffect   string        `json:"baseEffect"`
	LoyaltyBonus float64       `json:"loyaltyBonus,omitempty"`
	Courtier     *CourtierView `json:"courtier,omitempty"`
}

type CourtView struct {
	Slots      []CourtSlotView `json:"slots"`
	Candidates []CourtierView  `json:"candidates"`
	Salary     float64         `json:"salary"`
	Filled     int             `json:"filled"`
	Total      int             `json:"total"`
	Hint       string          `json:"hint"`
}

func courtierViewOf(ct *simulation.Courtier) CourtierView {
	cv := CourtierView{ID: ct.ID, Name: ct.Name, TraitID: ct.Trait, Salary: ct.Salary, Slot: ct.Slot}
	if trait, ok := simulation.LookupCourtTrait(ct.Trait); ok {
		cv.TraitTitle, cv.TraitDesc, cv.LaughPerTick = trait.Title, trait.Description, trait.LaughPerTick
		eff := simulation.DescribeModifiers(trait.Modifiers)
		if trait.LaughPerTick > 0 {
			if eff != "" {
				eff += "; "
			}
			eff += fmt.Sprintf("Смех +%.2f в день", trait.LaughPerTick)
		}
		if eff == "" {
			eff = "без особых бонусов"
		}
		cv.Effect = eff
	}
	if slot, ok := simulation.LookupCourtSlot(ct.Slot); ok {
		cv.SlotTitle = slot.Title
	}
	return cv
}

func (a *App) courtView(player *simulation.Country) CourtView {
	e := a.game.Engine
	e.EnsureCourt(player)
	cv := CourtView{
		Salary: math.Round(e.CourtSalary(player)*100) / 100,
		Total:  len(simulation.CourtSlots()),
		Hint:   "Должность даёт базовый бонус, а придворный — ещё и бонус своего характера; жалованье списывается каждый день. Духовник повышает целевую лояльность всех сословий на 2. Кандидаты уже ждут в приёмной: назначайте, освобождайте и ищите баланс между талантами и казной.",
	}
	for _, slot := range simulation.CourtSlots() {
		sv := CourtSlotView{
			ID: slot.ID, Title: slot.Title, Description: slot.Description,
			BaseEffect: simulation.DescribeModifiers(slot.Modifiers), LoyaltyBonus: slot.EstateLoyaltyBonus,
		}
		if sv.BaseEffect == "" {
			sv.BaseEffect = "без базовых бонусов"
		}
		if ct := e.CourtierInSlot(player, slot.ID); ct != nil {
			view := courtierViewOf(ct)
			sv.Courtier = &view
			cv.Filled++
		}
		cv.Slots = append(cv.Slots, sv)
	}
	for _, ct := range simulation.SortedCourtiers(player) {
		if ct != nil && ct.Slot == "" {
			cv.Candidates = append(cv.Candidates, courtierViewOf(ct))
		}
	}
	return cv
}

// ---------- Тайная канцелярия (0.7) ----------

type EspionageMissionView struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Cost         float64 `json:"cost"`
	ChancePct    int     `json:"chancePct"`
	Laugh        float64 `json:"laugh"`
	FailRelation int     `json:"failRelation"`
	Available    bool    `json:"available"`
	Reason       string  `json:"reason,omitempty"`
}

type EspionageTargetView struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Color    string                 `json:"color"`
	Relation int                    `json:"relation"`
	AtWar    bool                   `json:"atWar"`
	Missions []EspionageMissionView `json:"missions"`
}

type EspionageView struct {
	Cooldown  int                   `json:"cooldown"`
	Successes int                   `json:"successes"`
	Failures  int                   `json:"failures"`
	Targets   []EspionageTargetView `json:"targets"`
	Hint      string                `json:"hint"`
}

func (a *App) espionageView(player *simulation.Country) EspionageView {
	e := a.game.Engine
	ev := EspionageView{
		Cooldown:  player.SpyCooldown,
		Successes: player.SpySuccesses,
		Failures:  player.SpyFailures,
		Hint:      "Одна операция раз в 20 дней. Шанс успеха выше у более развитой страны, при назначенных придворных (до +16%) и против довольной цели ниже (−5%). Провал роняет отношения, добавляет смех цели и попадает в «Жёлтую газету».",
	}
	for _, id := range e.CountryIDs() {
		if id == player.ID {
			continue
		}
		target := e.Countries[id]
		if target == nil {
			continue
		}
		tv := EspionageTargetView{
			ID: target.ID, Name: target.Name, Color: target.Color,
			Relation: e.RelationBetween(player.ID, id),
			AtWar:    e.IsAtWar(player.ID, id),
		}
		for _, def := range simulation.EspionageCatalog() {
			chance := int(e.EspionageSuccessChance(player, target, def.ID)*100 + 0.5)
			mv := EspionageMissionView{
				ID: def.ID, Title: def.Title, Description: def.Description,
				Cost: def.Cost, ChancePct: chance, Laugh: def.LaughOnSuccess, FailRelation: def.FailRelation,
			}
			if err := e.CanRunEspionage(player.ID, id, def.ID); err == nil {
				mv.Available = true
			} else {
				mv.Reason = err.Error()
			}
			tv.Missions = append(tv.Missions, mv)
		}
		ev.Targets = append(ev.Targets, tv)
	}
	return ev
}

// ---------- Экспедиции (0.7) ----------

type ExpeditionCard struct {
	ID           string         `json:"id"`
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Outcome      string         `json:"outcome"`
	MinEra       string         `json:"minEra"`
	CostTreasury float64        `json:"costTreasury"`
	CostGoods    []ResourceLine `json:"costGoods"`
	Days         int            `json:"days"`
	Laugh        float64        `json:"laugh"`
	LootTreasury float64        `json:"lootTreasury,omitempty"`
	LootGoods    []ResourceLine `json:"lootGoods,omitempty"`
	RelicID      string         `json:"relicId"`
	RelicTitle   string         `json:"relicTitle"`
	RelicDesc    string         `json:"relicDesc"`
	RelicEffect  string         `json:"relicEffect"`
	Status       string         `json:"status"` // available | done | locked
	Active       bool           `json:"active"`
	CanStart     bool           `json:"canStart"`
	Reason       string         `json:"reason,omitempty"`
}

type ExpeditionOrderView struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	DaysLeft int    `json:"daysLeft"`
	Total    int    `json:"total"`
}

func (a *App) expeditionCards(player *simulation.Country) []ExpeditionCard {
	e := a.game.Engine
	cards := make([]ExpeditionCard, 0, len(simulation.ExpeditionCatalog()))
	for _, def := range simulation.ExpeditionCatalog() {
		card := ExpeditionCard{
			ID: def.ID, Title: def.Title, Description: def.Description, Outcome: def.Outcome,
			MinEra: def.MinEra.String(), CostTreasury: def.CostTreasury, Days: def.Days,
			Laugh: def.Laugh, LootTreasury: def.LootTreasury,
			RelicID: def.Relic.ID, RelicTitle: def.Relic.Title, RelicDesc: def.Relic.Description,
			RelicEffect: simulation.RelicEffect(def), Status: "available",
		}
		for _, key := range sortedMapKeys(def.CostGoods) {
			card.CostGoods = append(card.CostGoods, ResourceLine{Key: key, Name: simulation.ResourceTitle(key), Qty: def.CostGoods[key]})
		}
		for _, key := range sortedMapKeys(def.LootGoods) {
			card.LootGoods = append(card.LootGoods, ResourceLine{Key: key, Name: simulation.ResourceTitle(key), Qty: def.LootGoods[key]})
		}
		if player.Expedition != nil && player.Expedition.Destination == def.ID {
			card.Active = true
		}
		if containsStr(player.Relics, def.Relic.ID) {
			card.Status = "done"
			card.Reason = "диковина уже в коллекции"
			cards = append(cards, card)
			continue
		}
		if player.Era < def.MinEra {
			card.Status = "locked"
		}
		if err := e.CanStartExpedition(player.ID, def.ID); err == nil {
			card.CanStart = true
		} else {
			card.Reason = err.Error()
		}
		cards = append(cards, card)
	}
	return cards
}

func expeditionOrderView(player *simulation.Country) *ExpeditionOrderView {
	if player == nil || player.Expedition == nil {
		return nil
	}
	exp := player.Expedition
	title := exp.Destination
	if def, ok := simulation.LookupExpedition(exp.Destination); ok {
		title = def.Title
	}
	return &ExpeditionOrderView{ID: exp.Destination, Title: title, DaysLeft: exp.DaysLeft, Total: exp.Total}
}
