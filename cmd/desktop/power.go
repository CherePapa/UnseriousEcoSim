package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Власть и смута» (0.27): представления коррупции и смуты ----------

type PowerSummaryView struct {
	Ready                bool    `json:"ready,omitempty"`
	Corruption           float64 `json:"corruption"`
	CorruptionTitle      string  `json:"corruptionTitle,omitempty"`
	Turmoil              float64 `json:"turmoil"`
	TurmoilTitle         string  `json:"turmoilTitle,omitempty"`
	TurmoilStage         int     `json:"turmoilStage"`
	Revolutions          int     `json:"revolutions,omitempty"`
	TaxPenaltyPct        int     `json:"taxPenaltyPct,omitempty"`
	TradePenaltyPct      float64 `json:"tradePenaltyPct,omitempty"`
	ResearchPenaltyPct   float64 `json:"researchPenaltyPct,omitempty"`
	ProductionPenaltyPct float64 `json:"productionPenaltyPct,omitempty"`
	Unrest               bool    `json:"unrest,omitempty"`
	// 0.37: «Смутное время» и мятежные города в сводке обзора.
	OverthrowDays  int     `json:"overthrowDays,omitempty"`
	SmutaSurvived  int     `json:"smutaSurvived,omitempty"`
	CityRiots      int     `json:"cityRiots,omitempty"`
	CityUprisings  int     `json:"cityUprisings,omitempty"`
	Cities         int     `json:"cities,omitempty"`
	CityLoyaltyMin float64 `json:"cityLoyaltyMin,omitempty"`
}

type PowerActionView struct {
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

type PowerView struct {
	Ready             bool    `json:"ready"`
	Corruption        float64 `json:"corruption"`
	CorruptionTitle   string  `json:"corruptionTitle"`
	Turmoil           float64 `json:"turmoil"`
	TurmoilTitle      string  `json:"turmoilTitle"`
	TurmoilStage      int     `json:"turmoilStage"`
	TurmoilStageTitle string  `json:"turmoilStageTitle"`
	Revolutions       int     `json:"revolutions"`
	LastRevolutionDay int     `json:"lastRevolutionDay,omitempty"`

	TaxPenaltyPct      int     `json:"taxPenaltyPct"`
	TradePenaltyPct    float64 `json:"tradePenaltyPct"`
	ResearchPenaltyPct float64 `json:"researchPenaltyPct"`
	ProdPenaltyPct     float64 `json:"prodPenaltyPct"`
	ArmyPenaltyPct     float64 `json:"armyPenaltyPct"`

	Mood           float64 `json:"mood"`
	Legitimacy     int     `json:"legitimacy"`
	Wars           int     `json:"wars"`
	TargetTurmoil  float64 `json:"targetTurmoil"`
	Treasury       float64 `json:"treasury"`
	Wheat          float64 `json:"wheat"`
	TaxRate        string  `json:"taxRate"`
	TaxRateNote    string  `json:"taxRateNote,omitempty"`
	PowerLaws      int     `json:"powerLaws"`
	PowerLawsTotal int     `json:"powerLawsTotal"`

	// 0.37 «Города и власть».
	OverthrowDays int             `json:"overthrowDays,omitempty"`
	OverthrowNote string          `json:"overthrowNote,omitempty"`
	SmutaSurvived int             `json:"smutaSurvived,omitempty"`
	CityRiots     int             `json:"cityRiots,omitempty"`
	CityUprisings int             `json:"cityUprisings,omitempty"`
	Cities        []CityPowerView `json:"cities"`

	Actions []PowerActionView `json:"actions"`
}

// CityPowerView — карточка города во вкладке «Города» окна «Города и власть».
type CityPowerView struct {
	Q             int     `json:"q"`
	R             int     `json:"r"`
	Name          string  `json:"name"`
	Level         int     `json:"level"`
	Loyalty       float64 `json:"loyalty"`
	LoyaltyTarget float64 `json:"loyaltyTarget"`
	LoyaltyTitle  string  `json:"loyaltyTitle"`
	RebelStage    int     `json:"rebelStage"`
	RebelDays     int     `json:"rebelDays"`
	RebelStrength float64 `json:"rebelStrength,omitempty"`
	Prosperity    int     `json:"prosperity"`
	Needs         string  `json:"needs,omitempty"`
	HasGarrison   bool    `json:"hasGarrison,omitempty"`
	// 0.37: почему у города такая верность (до трёх главных причин).
	LoyaltyReasons []string `json:"loyaltyReasons,omitempty"`

	CanDole          bool   `json:"canDole"`
	DoleReason       string `json:"doleReason,omitempty"`
	CanConcession    bool   `json:"canConcession"`
	ConcessionReason string `json:"concessionReason,omitempty"`
	CanTrial         bool   `json:"canTrial"`
	TrialReason      string `json:"trialReason,omitempty"`
	CanSiege         bool   `json:"canSiege"`
	SiegeReason      string `json:"siegeReason,omitempty"`
	DoleCd           int    `json:"doleCd,omitempty"`
	ConcessionCd     int    `json:"concessionCd,omitempty"`
	TrialCd          int    `json:"trialCd,omitempty"`
	SiegeCd          int    `json:"siegeCd,omitempty"`
	// 0.39: «цена решения» — сколько зерна останется после раздач и на сколько
	// дней его хватит полкам при текущем пайке.
	DoleWheatAfter     float64 `json:"doleWheatAfter"`
	DoleWheatDaysNow   float64 `json:"doleWheatDaysNow"`
	DoleWheatDaysAfter float64 `json:"doleWheatDaysAfter"`
}

// cityGarrisonNear сообщает, стоит ли полк страны на гексе города или рядом.
func cityGarrisonNear(e *simulation.Engine, countryID string, tile *simulation.Tile) bool {
	if e == nil || tile == nil {
		return false
	}
	for _, a := range e.Armies {
		if a == nil || a.Owner != countryID || a.Strength <= 0 {
			continue
		}
		dq := a.Q - tile.Q
		dr := a.R - tile.R
		if dq < 0 {
			dq = -dq
		}
		if dr < 0 {
			dr = -dr
		}
		s := dq + dr
		if s < 0 {
			s = -s
		}
		if (dq+dr+s)/2 <= 1 {
			return true
		}
	}
	return false
}

func powerPenalties(c *simulation.Country) (taxPct int, trade, research, prod, army float64, stage int) {
	if c == nil || !c.PowerReady {
		return 0, 0, 0, 0, 0, 0
	}
	corr := math.Max(0, math.Min(100, c.Corruption)) / 100.0
	stage = simulation.TurmoilStageFor(c.Turmoil)
	taxPct = int(math.Round((1 - simulation.CorruptionTaxMultiplier(c)) * 100))
	trade = math.Round((0.06*corr+0.02*float64(stage))*1000) / 10
	research = math.Round((0.05*corr+0.02*float64(stage))*1000) / 10
	prod = math.Round(0.03*float64(stage)*1000) / 10
	army = math.Round(0.01*float64(stage)*1000) / 10
	return
}

func (a *App) powerSummaryLocked(player *simulation.Country) PowerSummaryView {
	if player == nil || !player.PowerReady {
		return PowerSummaryView{}
	}
	taxPct, trade, research, prod, _, stage := powerPenalties(player)
	sum := PowerSummaryView{
		Ready:                true,
		Corruption:           round1(player.Corruption),
		CorruptionTitle:      simulation.CorruptionTitle(player.Corruption),
		Turmoil:              round1(player.Turmoil),
		TurmoilTitle:         simulation.TurmoilStageTitle(simulation.TurmoilStageFor(player.Turmoil)),
		TurmoilStage:         stage,
		Revolutions:          player.Revolutions,
		TaxPenaltyPct:        taxPct,
		TradePenaltyPct:      trade,
		ResearchPenaltyPct:   research,
		ProductionPenaltyPct: prod,
		Unrest:               player.Turmoil >= 50,
		OverthrowDays:        player.OverthrowDays,
		SmutaSurvived:        player.SmutaSurvived,
	}
	if e := a.game.Engine; e != nil && e.World != nil {
		minLoyalty := 100.0
		for _, tile := range e.World.TilesByOwner(player.ID) {
			if tile == nil || tile.City <= 0 {
				continue
			}
			sum.Cities++
			if tile.CityRebelStage == 1 {
				sum.CityRiots++
			} else if tile.CityRebelStage >= 2 {
				sum.CityUprisings++
			}
			if tile.CityLoyaltyInit && tile.CityLoyalty < minLoyalty {
				minLoyalty = tile.CityLoyalty
			}
		}
		if sum.Cities > 0 {
			sum.CityLoyaltyMin = round1(minLoyalty)
		}
	}
	return sum
}

func powerActionDesc(kind string) (desc, flavor, costText string, cooldown int) {
	tCost, wheat := simulation.PowerActionCost(kind)
	cooldown = simulation.PowerActionCooldownDays(kind)
	if wheat > 0 {
		costText = fmt.Sprintf("%.0f казны + %.0f пшеницы", tCost, wheat)
	} else {
		costText = fmt.Sprintf("%.0f казны", tCost)
	}
	switch kind {
	case "purge":
		return "Устроить внезапную проверку чиновникам: коррупция −22, смута −4, знать и горожане обижены (−2), рабочие и крестьяне довольны (+1), +4 смеха.",
			"Ревизор приехал без предупреждения — и, что удивительно, без взятки.",
			costText, cooldown
	case "suppress":
		return "Послать войска и полицию разогнать смутьянов: смута −18, рабочие, крестьяне и горожане недовольны, легитимность +2.",
			"Сначала порядок, потом разберёмся, чей он.",
			costText, cooldown
	case "amnesty":
		return "Выпустить заключённых, простить долги и снизить штрафы: смута −8, рабочие и крестьяне довольны (+2), знать ворчит (−1), +4 смеха.",
			"Лучше отпустить с миром, чем потом ловить с вилами.",
			costText, cooldown
	case "speech":
		return "Выйти на балкон и сказать речь: смута −6, все сословия +2, легитимность +3, +3 смеха.",
			"«Я вас услышал!» — сказал правитель и велел подать обед.",
			costText, cooldown
	}
	return "", "", costText, cooldown
}

func (a *App) powerViewLocked(player *simulation.Country) PowerView {
	e := a.game.Engine
	e.EnsurePower(player)
	taxPct, trade, research, prod, army, stage := powerPenalties(player)
	legit := 50
	if player.DynastyReady && player.Ruler != nil {
		legit = player.LegitimacyValue()
	}
	taxRate := simulation.NormalizeTaxRate(player.TaxRate)
	taxNote := ""
	switch taxRate {
	case simulation.TaxDraconian:
		taxNote = "Драконовские налоги: коррупция +0,04/д и смута +14 к цели"
	case simulation.TaxHigh:
		taxNote = "Высокие налоги: коррупция +0,02/д и смута +6 к цели"
	case simulation.TaxLow:
		taxNote = "Низкие налоги: смута −4 к цели"
	}
	powerLawsTotal := 0
	for _, law := range simulation.Laws() {
		if law.Group == "power_laws" {
			powerLawsTotal++
		}
	}
	powerLaws := 0
	for _, id := range player.Laws {
		if law, ok := simulation.LookupLaw(id); ok && law.Group == "power_laws" {
			powerLaws++
		}
	}
	view := PowerView{
		Ready:              true,
		Corruption:         round1(player.Corruption),
		CorruptionTitle:    simulation.CorruptionTitle(player.Corruption),
		Turmoil:            round1(player.Turmoil),
		TurmoilTitle:       simulation.TurmoilStageTitle(stage),
		TurmoilStage:       stage,
		TurmoilStageTitle:  simulation.TurmoilStageTitle(stage),
		Revolutions:        player.Revolutions,
		LastRevolutionDay:  player.LastRevolutionDay,
		TaxPenaltyPct:      taxPct,
		TradePenaltyPct:    trade,
		ResearchPenaltyPct: research,
		ProdPenaltyPct:     prod,
		ArmyPenaltyPct:     army,
		Mood:               round1(e.PublicMood(player)),
		Legitimacy:         legit,
		Wars:               enemyCount(e, player.ID),
		TargetTurmoil:      round1(e.PowerTurmoilTarget(player)),
		Treasury:           round1(player.Treasury),
		Wheat:              resourceQuantity(player, "wheat"),
		TaxRate:            string(taxRate),
		TaxRateNote:        taxNote,
		PowerLaws:          powerLaws,
		PowerLawsTotal:     powerLawsTotal,
		Actions:            []PowerActionView{},
	}
	checks := map[string]func(*simulation.Country) error{
		"purge":    e.CanPurgeCorruption,
		"suppress": e.CanSuppressUnrest,
		"amnesty":  e.CanGrantAmnesty,
		"speech":   e.CanAddressNation,
	}
	for _, kind := range []string{"purge", "suppress", "amnesty", "speech"} {
		desc, flavor, costText, cd := powerActionDesc(kind)
		av := PowerActionView{
			ID: kind, Title: simulation.PowerActionTitle(kind), Description: desc, Flavor: flavor,
			CostText: costText, Cooldown: cd, CooldownLeft: player.PowerCooldowns[kind],
		}
		if err := checks[kind](player); err == nil {
			av.CanDo = true
		} else {
			av.Reason = err.Error()
		}
		view.Actions = append(view.Actions, av)
	}
	// 0.37 «Города и власть»: «Смутное время» и верность городов.
	view.OverthrowDays = player.OverthrowDays
	if player.OverthrowDays > 0 {
		view.OverthrowNote = fmt.Sprintf("Смутное время: ещё %d дн. Налоги −30%%, наука −25%%, торговля −20%%, армия −20%%.", player.OverthrowDays)
	}
	view.SmutaSurvived = player.SmutaSurvived
	view.Cities = []CityPowerView{}
	if e.World != nil {
		short := e.CityNeedsShortfall(player)
		needs := strings.Join(short, ", ")
		wheatNow := resourceQuantity(player, "wheat")
		armyWheatPerDay := e.TotalArmyStrength(player.ID) * simulation.ArmySupplyWheatPerSoldier
		doleWheatAfter := math.Max(0, wheatNow-simulation.CityDoleCostWheat)
		tiles := append([]*simulation.Tile(nil), e.World.TilesByOwner(player.ID)...)
		// 0.37: сначала самое горящее — восстания, затем бунты, затем города с
		// наименьшей верностью (при 50–70 городах это сразу видно).
		loyaltyOf := func(t *simulation.Tile) float64 {
			if t.CityLoyaltyInit {
				return t.CityLoyalty
			}
			return 100
		}
		sort.SliceStable(tiles, func(i, j int) bool {
			if tiles[i].CityRebelStage != tiles[j].CityRebelStage {
				return tiles[i].CityRebelStage > tiles[j].CityRebelStage
			}
			li, lj := loyaltyOf(tiles[i]), loyaltyOf(tiles[j])
			if li != lj {
				return li < lj
			}
			if tiles[i].Q != tiles[j].Q {
				return tiles[i].Q < tiles[j].Q
			}
			return tiles[i].R < tiles[j].R
		})
		for _, tile := range tiles {
			if tile == nil || tile.City <= 0 {
				continue
			}
			name := simulation.CityNameFor(player, tile)
			if name == "" {
				name = fmt.Sprintf("Город (%d; %d)", tile.Q, tile.R)
			}
			cv := CityPowerView{
				Q: tile.Q, R: tile.R, Name: name, Level: tile.City,
				Loyalty: round1(tile.CityLoyalty), LoyaltyTarget: round1(e.CityLoyaltyTarget(player, tile)),
				LoyaltyTitle: simulation.CityLoyaltyTitle(tile.CityLoyalty, tile.CityRebelStage),
				RebelStage:   tile.CityRebelStage, RebelDays: tile.CityRebelDays,
				RebelStrength: math.Round(tile.CityRebelStrength), Prosperity: tile.CityProsperity,
				Needs: needs, HasGarrison: cityGarrisonNear(e, player.ID, tile),
				LoyaltyReasons: cityLoyaltyReasons(e.CityLoyaltyFactors(player, tile)),
			}
			if err := e.CanCityDole(player.ID, tile.Q, tile.R); err == nil {
				cv.CanDole = true
			} else {
				cv.DoleReason = err.Error()
			}
			cv.DoleWheatAfter = round1(doleWheatAfter)
			if armyWheatPerDay > 0 {
				cv.DoleWheatDaysNow = round1(wheatNow / armyWheatPerDay)
				cv.DoleWheatDaysAfter = round1(doleWheatAfter / armyWheatPerDay)
			}
			if err := e.CanCityConcession(player.ID, tile.Q, tile.R); err == nil {
				cv.CanConcession = true
			} else {
				cv.ConcessionReason = err.Error()
			}
			if err := e.CanCityTrial(player.ID, tile.Q, tile.R); err == nil {
				cv.CanTrial = true
			} else {
				cv.TrialReason = err.Error()
			}
			if err := e.CanCitySiege(player.ID, tile.Q, tile.R); err == nil {
				cv.CanSiege = true
			} else {
				cv.SiegeReason = err.Error()
			}
			if player.PowerCooldowns != nil {
				cv.DoleCd = player.PowerCooldowns["dole"]
				cv.ConcessionCd = player.PowerCooldowns["concession"]
				cv.TrialCd = player.PowerCooldowns["trial"]
				cv.SiegeCd = player.PowerCooldowns["siege"]
			}
			if tile.CityRebelStage == 1 {
				view.CityRiots++
			}
			if tile.CityRebelStage >= 2 {
				view.CityUprisings++
			}
			view.Cities = append(view.Cities, cv)
		}
	}
	return view
}

// cityLoyaltyReasons превращает факторы верности в короткие строки для UI:
// до двух самых сильных минусов и один плюс.
func cityLoyaltyReasons(factors []simulation.LoyaltyFactor) []string {
	type item struct {
		label string
		delta int
	}
	var negs, poss []item
	for _, f := range factors {
		d := int(math.Round(f.Delta))
		if d == 0 {
			continue
		}
		if d < 0 {
			negs = append(negs, item{f.Label, d})
		} else {
			poss = append(poss, item{f.Label, d})
		}
	}
	sort.SliceStable(negs, func(i, j int) bool { return negs[i].delta < negs[j].delta })
	sort.SliceStable(poss, func(i, j int) bool { return poss[i].delta > poss[j].delta })
	pick := make([]item, 0, 3)
	for _, it := range negs {
		if len(pick) < 2 {
			pick = append(pick, it)
		}
	}
	for _, it := range poss {
		if len(pick) < 3 {
			pick = append(pick, it)
		}
	}
	if len(pick) == 0 {
		return nil
	}
	out := make([]string, 0, len(pick))
	for _, it := range pick {
		sign := "+"
		d := it.delta
		if d < 0 {
			sign = "−"
			d = -d
		}
		out = append(out, fmt.Sprintf("%s %s%d", it.label, sign, d))
	}
	return out
}

// GetPower возвращает данные окна «Власть и смута».
func (a *App) GetPower() PowerView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return PowerView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return PowerView{}
	}
	return a.powerViewLocked(player)
}

// PowerAction выполняет действие из окна «Власть и смута».
func (a *App) PowerAction(kind string) CommandResult {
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
	case "purge":
		err = e.PurgeCorruption(pid)
		okMsg = "Чистка аппарата проведена"
	case "suppress":
		err = e.SuppressUnrest(pid)
		okMsg = "Смута подавлена"
	case "amnesty":
		err = e.GrantAmnesty(pid)
		okMsg = "Амнистия объявлена"
	case "speech":
		err = e.AddressNation(pid)
		okMsg = "Обращение к народу произнесено"
	default:
		err = fmt.Errorf("неизвестное действие власти: %s", kind)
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

// PowerCityAction выполняет городское действие из окна «Города и власть» (0.37).
func (a *App) PowerCityAction(kind string, q, r int) CommandResult {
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
	case "dole":
		err = e.CityDole(pid, q, r)
		okMsg = "Хлебные раздачи проведены"
	case "concession":
		err = e.CityConcession(pid, q, r)
		okMsg = "Городу даны уступки"
	case "trial":
		err = e.CityTrial(pid, q, r)
		okMsg = "Суд над зачинщиками состоялся"
	case "siege":
		err = e.CitySiege(pid, q, r)
		okMsg = "Осада проведена"
	default:
		err = fmt.Errorf("неизвестное городское действие: %s", kind)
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
