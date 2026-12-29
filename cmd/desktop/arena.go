package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Мировая арена» (0.32): представления слоя ----------

type ArenaSummaryView struct {
	Ready            bool             `json:"ready,omitempty"`
	Tension          float64          `json:"tension,omitempty"`
	TensionTitle     string           `json:"tensionTitle,omitempty"`
	HegemonID        string           `json:"hegemonId,omitempty"`
	HegemonName      string           `json:"hegemonName,omitempty"`
	PlayerRank       int              `json:"playerRank,omitempty"`
	PlayerGreatPower bool             `json:"playerGreatPower,omitempty"`
	Spheres          int              `json:"spheres,omitempty"`
	PendingCrisis    *ArenaCrisisView `json:"pendingCrisis,omitempty"`
	WorldWarActive   bool             `json:"worldWarActive,omitempty"`
}

type ArenaCrisisView struct {
	ID               string  `json:"id"`
	Title            string  `json:"title"`
	Text             string  `json:"text"`
	Flavor           string  `json:"flavor,omitempty"`
	CountryAName     string  `json:"countryAName,omitempty"`
	CountryBName     string  `json:"countryBName,omitempty"`
	TargetName       string  `json:"targetName,omitempty"`
	DaysLeft         int     `json:"daysLeft"`
	TensionGain      float64 `json:"tensionGain"`
	CompromiseCost   float64 `json:"compromiseCost"`
	CanYield         bool    `json:"canYield"`
	CanCompromise    bool    `json:"canCompromise"`
	CanDefy          bool    `json:"canDefy"`
	CompromiseReason string  `json:"compromiseReason,omitempty"`
}

type GreatPowerView struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Color     string  `json:"color,omitempty"`
	Rank      int     `json:"rank"`
	Score     float64 `json:"score"`
	IsPlayer  bool    `json:"isPlayer,omitempty"`
	IsHegemon bool    `json:"isHegemon,omitempty"`
	GDP       float64 `json:"gdp"`
	Army      float64 `json:"army"`
	Techs     int     `json:"techs"`
	Wonders   int     `json:"wonders"`
	Spheres   int     `json:"spheres"`
}

type SphereClaimView struct {
	OwnerID      string  `json:"ownerId"`
	OwnerName    string  `json:"ownerName"`
	TargetID     string  `json:"targetId"`
	TargetName   string  `json:"targetName"`
	Influence    float64 `json:"influence"`
	Consolidated bool    `json:"consolidated,omitempty"`
	Since        int     `json:"since"`
	PlayerOwner  bool    `json:"playerOwner,omitempty"`
}

type ArenaTargetView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Color      string  `json:"color,omitempty"`
	Relation   int     `json:"relation"`
	GreatPower bool    `json:"greatPower,omitempty"`
	AtWar      bool    `json:"atWar,omitempty"`
	Claimed    bool    `json:"claimed,omitempty"`
	CanClaim   bool    `json:"canClaim"`
	Reason     string  `json:"reason,omitempty"`
	Cost       float64 `json:"cost"`
}

type WorldWarView struct {
	StartedAt   int      `json:"startedAt"`
	LeaderAID   string   `json:"leaderAId,omitempty"`
	LeaderAName string   `json:"leaderAName,omitempty"`
	LeaderBID   string   `json:"leaderBId,omitempty"`
	LeaderBName string   `json:"leaderBName,omitempty"`
	CampA       []string `json:"campA,omitempty"`
	CampB       []string `json:"campB,omitempty"`
}

type ArenaActionView struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Flavor       string `json:"flavor,omitempty"`
	CostText     string `json:"costText"`
	Cooldown     int    `json:"cooldown"`
	CooldownLeft int    `json:"cooldownLeft"`
	CanDo        bool   `json:"canDo"`
	Reason       string `json:"reason,omitempty"`
}

type ArenaView struct {
	Ready          bool      `json:"ready"`
	Tension        float64   `json:"tension"`
	TensionTitle   string    `json:"tensionTitle"`
	TensionTarget  float64   `json:"tensionTarget"`
	TensionHistory []float64 `json:"tensionHistory"`

	HegemonID        string `json:"hegemonId,omitempty"`
	HegemonName      string `json:"hegemonName,omitempty"`
	PlayerRank       int    `json:"playerRank"`
	PlayerGreatPower bool   `json:"playerGreatPower"`
	PlayerIsHegemon  bool   `json:"playerIsHegemon"`

	GreatPowers []GreatPowerView `json:"greatPowers"`

	Claims         []SphereClaimView `json:"claims"`
	ClaimsByPlayer int               `json:"claimsByPlayer"`
	MaxClaims      int               `json:"maxClaims"`
	Spheres        int               `json:"spheres"`
	ClaimCooldown  int               `json:"claimCooldown"`
	ClaimCost      float64           `json:"claimCost"`
	Targets        []ArenaTargetView `json:"targets"`

	PendingCrisis  *ArenaCrisisView `json:"pendingCrisis,omitempty"`
	CrisisHistory  []string         `json:"crisisHistory"`
	Crises         int              `json:"crises"`
	ResolvedCrises int              `json:"resolvedCrises"`

	WorldWarActive bool          `json:"worldWarActive"`
	WorldWar       *WorldWarView `json:"worldWar,omitempty"`
	WorldWars      int           `json:"worldWars"`

	Summits        int               `json:"summits"`
	SummitsHeld    int               `json:"summitsHeld"`
	SummitCooldown int               `json:"summitCooldown"`
	SummitCost     float64           `json:"summitCost"`
	Actions        []ArenaActionView `json:"actions"`

	Treasury float64 `json:"treasury"`
}

func countryDisplayName(e *simulation.Engine, id string) string {
	if c := e.Countries[id]; c != nil {
		return c.Name
	}
	return id
}

func (a *App) arenaCrisisViewLocked(e *simulation.Engine, player *simulation.Country) *ArenaCrisisView {
	if e.Arena == nil || e.Arena.PendingCrisis == nil {
		return nil
	}
	cr := e.Arena.PendingCrisis
	v := &ArenaCrisisView{
		ID: cr.ID, Title: cr.Title, Text: cr.Text, Flavor: cr.Flavor,
		CountryAName: countryDisplayName(e, cr.CountryA),
		CountryBName: countryDisplayName(e, cr.CountryB),
		TargetName:   countryDisplayName(e, cr.TargetID),
		DaysLeft:     cr.DaysLeft, TensionGain: cr.TensionGain,
		CompromiseCost: simulation.ArenaCompromiseCost,
	}
	if player == nil {
		v.CanYield, v.CanDefy = true, true
		v.CanCompromise = true
		return v
	}
	v.CanYield = e.CanArenaCrisisOption(player, "yield") == nil
	v.CanDefy = e.CanArenaCrisisOption(player, "defy") == nil
	if err := e.CanArenaCrisisOption(player, "compromise"); err == nil {
		v.CanCompromise = true
	} else {
		v.CompromiseReason = err.Error()
	}
	return v
}

func (a *App) arenaSummaryLocked(player *simulation.Country) ArenaSummaryView {
	e := a.game.Engine
	if player == nil || !player.ArenaReady || e.Arena == nil || !e.Arena.Enabled {
		return ArenaSummaryView{}
	}
	st := e.Arena
	sum := ArenaSummaryView{
		Ready:            true,
		Tension:          round1(st.Tension),
		TensionTitle:     simulation.ArenaTensionTitle(st.Tension),
		HegemonID:        st.Hegemon,
		HegemonName:      countryDisplayName(e, st.Hegemon),
		PlayerRank:       e.GreatPowerRank(player.ID),
		PlayerGreatPower: e.IsGreatPower(player.ID),
		Spheres:          player.ArenaSpheres,
		PendingCrisis:    a.arenaCrisisViewLocked(e, player),
		WorldWarActive:   st.WorldWarActive,
	}
	return sum
}

func arenaSummitDesc(id string, wwActive bool) (title, desc, flavor string) {
	switch id {
	case "summit_white":
		if wwActive {
			return "Белый мир", "Созвать мирную конференцию и окончить мировую войну «как есть»: границы остаются прежними, напряжение −25, +6 смеха, +3 престижа дома и +2 к легитимности.", "«Победила дружба. Проигравших нет — есть те, кто подпишет завтра»"
		}
		return "Конференция о разоружении", "Созвать конференцию о разоружении (нужно напряжение 30%+): напряжение −15, +4 смеха, легитимность +2, +3 престижа дома.", "«Лучше длинные речи, чем короткие войны»"
	case "summit_reparations":
		return "Требовать контрибуции", "В мировой войне потребовать с противоположной коалиции до 150 казны (15% её казны): напряжение −20, +4 смеха, +7 престижа дома, отношения с соперником −15. Только для великой державы и только во время мировой войны.", "«Мы, конечно, за мир. Но за чужой счёт — приятнее»"
	case "summit_disarmament":
		if wwActive {
			return "Мир и разоружение", "Созвать мирную конференцию с программой разоружения: окончить мировую войну, напряжение −35, +4 смеха, +5 престижа дома, +2 к легитимности.", "«Пушки — на металлолом, медали — дипломатам»"
		}
		return "Призвать к разоружению", "Провести конференцию о разоружении (нужно напряжение 30%+): напряжение −15, +4 смеха, +3 престижа дома, легитимность +2.", "«Мир — это когда никто не пересчитывает порох»"
	}
	return id, "", ""
}

func (a *App) arenaViewLocked(player *simulation.Country) ArenaView {
	e := a.game.Engine
	e.EnsureArena()
	st := e.Arena
	view := ArenaView{
		Ready:            true,
		Tension:          round1(st.Tension),
		TensionTitle:     simulation.ArenaTensionTitle(st.Tension),
		TensionTarget:    round1(e.ArenaTensionTarget()),
		TensionHistory:   append([]float64(nil), st.TensionHistory...),
		HegemonID:        st.Hegemon,
		HegemonName:      countryDisplayName(e, st.Hegemon),
		PlayerRank:       e.GreatPowerRank(player.ID),
		PlayerGreatPower: e.IsGreatPower(player.ID),
		PlayerIsHegemon:  st.Hegemon == player.ID,
		GreatPowers:      []GreatPowerView{},
		Claims:           []SphereClaimView{},
		ClaimsByPlayer:   e.ArenaClaimCount(player.ID),
		MaxClaims:        simulation.ArenaClaimMaxPerCountry,
		Spheres:          player.ArenaSpheres,
		ClaimCooldown:    player.ArenaClaimCooldown,
		ClaimCost:        simulation.ArenaClaimCost,
		Targets:          []ArenaTargetView{},
		CrisisHistory:    append([]string(nil), st.CrisisHistory...),
		Crises:           st.Crises,
		ResolvedCrises:   st.ResolvedCrises,
		WorldWarActive:   st.WorldWarActive,
		WorldWars:        st.WorldWars,
		Summits:          st.Summits,
		SummitsHeld:      player.ArenaSummitsHeld,
		SummitCooldown:   player.ArenaSummitCooldown,
		SummitCost:       simulation.ArenaSummitCost,
		Actions:          []ArenaActionView{},
		Treasury:         round1(player.Treasury),
	}
	if view.TensionHistory == nil {
		view.TensionHistory = []float64{}
	}
	if view.CrisisHistory == nil {
		view.CrisisHistory = []string{}
	}
	if st.WorldWar != nil {
		ww := &WorldWarView{
			StartedAt: st.WorldWar.StartedAt,
			LeaderAID: st.WorldWar.LeaderA, LeaderAName: countryDisplayName(e, st.WorldWar.LeaderA),
			LeaderBID: st.WorldWar.LeaderB, LeaderBName: countryDisplayName(e, st.WorldWar.LeaderB),
		}
		for _, id := range st.WorldWar.CampA {
			ww.CampA = append(ww.CampA, countryDisplayName(e, id))
		}
		for _, id := range st.WorldWar.CampB {
			ww.CampB = append(ww.CampB, countryDisplayName(e, id))
		}
		view.WorldWar = ww
	}
	// Великие державы.
	for i, id := range st.GreatPowers {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		view.GreatPowers = append(view.GreatPowers, GreatPowerView{
			ID: id, Name: c.Name, Color: c.Color, Rank: i + 1,
			Score: round1(e.GreatPowerScore(c)), IsPlayer: id == player.ID, IsHegemon: id == st.Hegemon,
			GDP: round1(c.GDP), Army: round1(e.ArmyStrength(id)), Techs: len(c.Techs),
			Wonders: e.CountryWonders(id), Spheres: c.ArenaSpheres,
		})
	}
	// Сферы влияния (сначала свои, затем по владельцу).
	claims := append([]*simulation.ImperialClaim(nil), st.Claims...)
	sort.SliceStable(claims, func(i, j int) bool {
		pi, pj := claims[i].OwnerID == player.ID, claims[j].OwnerID == player.ID
		if pi != pj {
			return pi
		}
		if claims[i].OwnerID != claims[j].OwnerID {
			return claims[i].OwnerID < claims[j].OwnerID
		}
		return claims[i].TargetID < claims[j].TargetID
	})
	for _, cl := range claims {
		if cl == nil {
			continue
		}
		view.Claims = append(view.Claims, SphereClaimView{
			OwnerID: cl.OwnerID, OwnerName: countryDisplayName(e, cl.OwnerID),
			TargetID: cl.TargetID, TargetName: countryDisplayName(e, cl.TargetID),
			Influence: round1(cl.Influence), Consolidated: cl.Consolidated, Since: cl.Since,
			PlayerOwner: cl.OwnerID == player.ID,
		})
	}
	// Цели для сфер: сначала доступные, затем по силе/имени.
	for _, id := range e.CountryIDs() {
		if id == player.ID {
			continue
		}
		c := e.Countries[id]
		if c == nil {
			continue
		}
		tv := ArenaTargetView{
			ID: id, Name: c.Name, Color: c.Color,
			Relation:   e.RelationBetween(player.ID, id),
			GreatPower: e.IsGreatPower(id), AtWar: e.IsAtWar(player.ID, id),
			Claimed: e.HasClaim(player.ID, id),
			Cost:    simulation.ArenaClaimCost,
		}
		if err := e.CanClaimSphere(player, id); err == nil {
			tv.CanClaim = true
		} else {
			tv.Reason = err.Error()
		}
		view.Targets = append(view.Targets, tv)
	}
	sort.SliceStable(view.Targets, func(i, j int) bool {
		if view.Targets[i].CanClaim != view.Targets[j].CanClaim {
			return view.Targets[i].CanClaim
		}
		return view.Targets[i].Name < view.Targets[j].Name
	})
	view.PendingCrisis = a.arenaCrisisViewLocked(e, player)
	for _, id := range []string{"summit_white", "summit_reparations", "summit_disarmament"} {
		choice := strings.TrimPrefix(id, "summit_")
		title, desc, flavor := arenaSummitDesc(id, st.WorldWarActive)
		av := ArenaActionView{
			ID: id, Title: title, Description: desc, Flavor: flavor,
			CostText: fmt.Sprintf("%.0f казны", simulation.ArenaSummitCost),
			Cooldown: simulation.ArenaSummitCooldownDays, CooldownLeft: player.ArenaSummitCooldown,
		}
		if err := e.CanConveneSummit(player, choice); err == nil {
			av.CanDo = true
		} else {
			av.Reason = err.Error()
		}
		view.Actions = append(view.Actions, av)
	}
	return view
}

// GetArena возвращает данные окна «Мировая арена».
func (a *App) GetArena() ArenaView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return ArenaView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return ArenaView{}
	}
	return a.arenaViewLocked(player)
}

// ArenaAction выполняет действие слоя:
// kind=claim_sphere (target — ID страны), kind=crisis (choice=yield|compromise|defy),
// kind=summit (choice=white|reparations|disarmament).
func (a *App) ArenaAction(kind, target, choice string) CommandResult {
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
	case "claim_sphere":
		err = e.ArenaAction(pid, "claim_sphere", target, "")
		okMsg = "Сфера влияния заявлена"
	case "crisis":
		err = e.ArenaAction(pid, "crisis", "", choice)
		okMsg = "Мировой кризис урегулирован"
	case "summit":
		err = e.ArenaAction(pid, "summit", "", choice)
		okMsg = "Мировая конференция завершена"
	default:
		err = fmt.Errorf("неизвестное действие «Мировой арены»: %s", kind)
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
