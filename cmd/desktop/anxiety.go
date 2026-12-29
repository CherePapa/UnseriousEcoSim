package main

import (
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Век тревог» (0.31): представления слоя ----------

type AnxietySummaryView struct {
	Ready           bool              `json:"ready,omitempty"`
	Anxiety         float64           `json:"anxiety,omitempty"`
	AnxietyTitle    string            `json:"anxietyTitle,omitempty"`
	Sanitation      float64           `json:"sanitation,omitempty"`
	SanitationTitle string            `json:"sanitationTitle,omitempty"`
	CyclePhase      string            `json:"cyclePhase,omitempty"`
	CycleTitle      string            `json:"cycleTitle,omitempty"`
	Confidence      float64           `json:"confidence,omitempty"`
	Dispute         *LaborDisputeView `json:"dispute,omitempty"`
	PactID          string            `json:"pactId,omitempty"`
	PactTitle       string            `json:"pactTitle,omitempty"`
}

type LaborDisputeView struct {
	ID              string  `json:"id"`
	Demand          string  `json:"demand"`
	Title           string  `json:"title"`
	Text            string  `json:"text"`
	Flavor          string  `json:"flavor,omitempty"`
	Severity        int     `json:"severity"`
	DaysLeft        int     `json:"daysLeft"`
	ConcedeCost     float64 `json:"concedeCost"`
	NegotiateCost   float64 `json:"negotiateCost"`
	SuppressCost    float64 `json:"suppressCost"`
	CanNegotiate    bool    `json:"canNegotiate"`
	CanConcede      bool    `json:"canConcede"`
	CanSuppress     bool    `json:"canSuppress"`
	NegotiateReason string  `json:"negotiateReason,omitempty"`
	ConcedeReason   string  `json:"concedeReason,omitempty"`
	SuppressReason  string  `json:"suppressReason,omitempty"`
}

type AnxietyActionView struct {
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

type MovementView struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Motto       string  `json:"motto"`
	Share       float64 `json:"share"`
	Selected    bool    `json:"selected"`
	CanChoose   bool    `json:"canChoose"`
	Effects     string  `json:"effects,omitempty"`
	Reason      string  `json:"reason,omitempty"`
}

type AnxietyView struct {
	Ready           bool    `json:"ready"`
	Anxiety         float64 `json:"anxiety"`
	AnxietyTitle    string  `json:"anxietyTitle"`
	AnxietyTarget   float64 `json:"anxietyTarget"`
	Sanitation      float64 `json:"sanitation"`
	SanitationTitle string  `json:"sanitationTitle"`
	Mood            float64 `json:"mood"`
	LaborMovement   float64 `json:"laborMovement"`
	LaborTitle      string  `json:"laborTitle"`

	CyclePhase    string    `json:"cyclePhase"`
	CycleTitle    string    `json:"cycleTitle"`
	PhaseDesc     string    `json:"phaseDesc"`
	PhaseEffects  string    `json:"phaseEffects"`
	Confidence    float64   `json:"confidence"`
	CycleDaysLeft int       `json:"cycleDaysLeft,omitempty"`
	CycleDays     int       `json:"cycleDays"`
	Cycles        int       `json:"cycles"`
	Booms         int       `json:"booms"`
	Panics        int       `json:"panics"`
	History       []float64 `json:"history"`

	Dispute *LaborDisputeView `json:"dispute,omitempty"`

	Movements       []MovementView `json:"movements"`
	PactID          string         `json:"pactId,omitempty"`
	PactTitle       string         `json:"pactTitle,omitempty"`
	PactDesc        string         `json:"pactDesc,omitempty"`
	PactEffects     string         `json:"pactEffects,omitempty"`
	PactCooldown    int            `json:"pactCooldown,omitempty"`
	PactChangeCost  float64        `json:"pactChangeCost"`
	PactChangeLaugh float64        `json:"pactChangeLaugh"`

	Actions  []AnxietyActionView `json:"actions"`
	Treasury float64             `json:"treasury"`
	Stone    float64             `json:"stone"`
}

func (a *App) laborDisputeView(e *simulation.Engine, player *simulation.Country) *LaborDisputeView {
	if player == nil || player.LaborDispute == nil {
		return nil
	}
	d := player.LaborDispute
	v := &LaborDisputeView{
		ID: d.ID, Demand: d.Demand, Title: d.Title, Text: d.Text, Flavor: d.Flavor,
		Severity: d.Severity, DaysLeft: d.DaysLeft,
		ConcedeCost:   simulation.LaborDisputeConcedeCost(player, d.Severity),
		NegotiateCost: simulation.LaborDisputeNegotiateCost(player, d.Severity),
		SuppressCost:  simulation.LaborDisputeSuppressCost,
	}
	if err := e.CanLaborDisputeAction(player, "negotiate"); err == nil {
		v.CanNegotiate = true
	} else {
		v.NegotiateReason = err.Error()
	}
	if err := e.CanLaborDisputeAction(player, "concede"); err == nil {
		v.CanConcede = true
	} else {
		v.ConcedeReason = err.Error()
	}
	if err := e.CanLaborDisputeAction(player, "suppress"); err == nil {
		v.CanSuppress = true
	} else {
		v.SuppressReason = err.Error()
	}
	return v
}

func (a *App) anxietySummaryLocked(player *simulation.Country) AnxietySummaryView {
	if player == nil || !player.AnxietyReady || a.game.Engine.Anxiety == nil || !a.game.Engine.Anxiety.Enabled {
		return AnxietySummaryView{}
	}
	e := a.game.Engine
	phase := e.Anxiety.CyclePhase
	return AnxietySummaryView{
		Ready:           true,
		Anxiety:         round1(player.SocialAnxiety),
		AnxietyTitle:    simulation.AnxietyTitle(player.SocialAnxiety),
		Sanitation:      round1(player.Sanitation),
		SanitationTitle: simulation.SanitationTitle(player.Sanitation),
		CyclePhase:      phase,
		CycleTitle:      simulation.EconomyPhaseTitle(phase),
		Confidence:      round1(e.Anxiety.Confidence),
		Dispute:         a.laborDisputeView(e, player),
		PactID:          player.MovementPact,
		PactTitle:       simulation.MovementPactTitle(player.MovementPact),
	}
}

func anxietyActionDesc(kind string) (desc, flavor, costText string, cooldown int) {
	tCost, stone := simulation.AnxietyActionCost(kind)
	cooldown = simulation.AnxietyActionCooldownDays(kind)
	costText = fmt.Sprintf("%.0f казны", tCost)
	if stone > 0 {
		costText += fmt.Sprintf(" + %.0f камня", stone)
	}
	switch kind {
	case "campaign":
		return "Устроить газетные передовицы, уличные шествия и раздачу пирогов: тревожность −8, все сословия +1, +3 смеха. Доступно при тревожности 25+.",
			"«Всё под контролем!» — гласит передовица, которую писали в спешке.", costText, cooldown
	case "calm_market":
		return "Публично заверить вкладчиков, что банки надёжны, а гуси платёжеспособны: уверенность биржи +10, капиталисты +1, +3 смеха. Доступно при уверенности ниже 92%.",
			"Слова «всё стабильно» сами по себе немного успокаивают рынок.", costText, cooldown
	case "bailout_banks":
		return "Выкупить плохие векселя и спасти банки от краха: уверенность биржи +22, капиталисты +3, рабочие −1, +2 смеха. Доступно при уверенности не выше 80%.",
			"Слишком большие, чтобы лопнуть: теперь их счета оплачивает казна.", costText, cooldown
	case "works_small":
		return "Метлы, лопаты и гуси-санитары на улицах: санитария +6, +1 смеха. Доступно, пока санитария ниже 92%.",
			"Чистота — залог здоровья. И хорошего запаха.", costText, cooldown
	case "works_big":
		return "Проложить водопровод и открыть общественные бани: санитария +18, уверенность биржи +5, рабочие и крестьяне +2, +5 смеха. Доступно при санитарии ниже 86%.",
			"Вода в кране — лучший аргумент против холеры.", costText, cooldown
	}
	return "", "", costText, cooldown
}

func (a *App) anxietyViewLocked(player *simulation.Country) AnxietyView {
	e := a.game.Engine
	e.EnsureAnxiety()
	st := e.Anxiety
	view := AnxietyView{
		Ready:           true,
		Anxiety:         round1(player.SocialAnxiety),
		AnxietyTitle:    simulation.AnxietyTitle(player.SocialAnxiety),
		AnxietyTarget:   round1(e.AnxietyTarget(player)),
		Sanitation:      round1(player.Sanitation),
		SanitationTitle: simulation.SanitationTitle(player.Sanitation),
		Mood:            round1(e.PublicMood(player)),
		LaborMovement:   round1(player.LaborMovement),
		LaborTitle:      simulation.LaborMovementTitle(player.LaborMovement),
		CyclePhase:      st.CyclePhase,
		CycleTitle:      simulation.EconomyPhaseTitle(st.CyclePhase),
		Confidence:      round1(st.Confidence),
		CycleDaysLeft:   st.CycleDaysLeft,
		CycleDays:       st.CycleDays,
		Cycles:          st.Cycles,
		Booms:           st.Booms,
		Panics:          st.Panics,
		History:         append([]float64(nil), st.ConfidenceHistory...),
		Dispute:         a.laborDisputeView(e, player),
		Movements:       []MovementView{},
		PactID:          player.MovementPact,
		PactTitle:       simulation.MovementPactTitle(player.MovementPact),
		PactCooldown:    player.MovementPactCooldown,
		PactChangeCost:  simulation.AnxietyPactChangeCost,
		PactChangeLaugh: simulation.AnxietyPactChangeLaugh,
		Actions:         []AnxietyActionView{},
		Treasury:        round1(player.Treasury),
		Stone:           round1(resourceQty(player, "stone")),
	}
	if def, ok := simulation.LookupEconomyPhase(st.CyclePhase); ok {
		view.PhaseDesc = def.Description
		view.PhaseEffects = def.Effects
	}
	if view.History == nil {
		view.History = []float64{}
	}
	if p, ok := simulation.LookupMovementPact(player.MovementPact); ok {
		view.PactDesc = p.Description
		view.PactEffects = p.Effects
	}
	shares := e.MovementShares(player)
	shareByID := map[string]float64{}
	for _, s := range shares {
		shareByID[s.ID] = s.Share
	}
	for _, m := range simulation.Movements() {
		pactDef, _ := simulation.LookupMovementPact(m.ID)
		mv := MovementView{
			ID: m.ID, Title: m.Title, Description: m.Description, Motto: m.Motto,
			Share: round1(shareByID[m.ID]), Selected: player.MovementPact == m.ID,
			Effects: pactDef.Effects,
		}
		if err := e.CanChooseMovementPact(player, m.ID); err == nil {
			mv.CanChoose = true
		} else {
			mv.Reason = err.Error()
		}
		view.Movements = append(view.Movements, mv)
	}

	checks := map[string]func(*simulation.Country) error{
		"campaign":      e.CanAnxietyCampaign,
		"calm_market":   e.CanAnxietyCalmMarket,
		"bailout_banks": e.CanAnxietyBailoutBanks,
		"works_small":   e.CanAnxietyWorksSmall,
		"works_big":     e.CanAnxietyWorksBig,
	}
	cooldownKeys := map[string]string{
		"campaign": "campaign", "calm_market": "calm_market", "bailout_banks": "bailout_banks",
		"works_small": "works_small", "works_big": "works_big",
	}
	for _, kind := range []string{"campaign", "calm_market", "bailout_banks", "works_small", "works_big"} {
		desc, flavor, costText, cd := anxietyActionDesc(kind)
		av := AnxietyActionView{
			ID: kind, Title: simulation.AnxietyActionTitle(kind), Description: desc, Flavor: flavor,
			CostText: costText, Cooldown: cd, CooldownLeft: player.AnxietyCooldowns[cooldownKeys[kind]],
		}
		if err := checks[kind](player); err == nil {
			av.CanDo = true
		} else {
			av.Reason = err.Error()
		}
		view.Actions = append(view.Actions, av)
	}
	return view
}

// GetAnxiety возвращает данные окна «Век тревог».
func (a *App) GetAnxiety() AnxietyView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return AnxietyView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return AnxietyView{}
	}
	return a.anxietyViewLocked(player)
}

// AnxietyAction выполняет действие слоя «Век тревог».
// kind: campaign, calm_market, bailout_banks, works_small, works_big,
// choose_pact (choice — ID движения), dispute_negotiate, dispute_concede,
// dispute_suppress.
func (a *App) AnxietyAction(kind, target, choice string) CommandResult {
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
	case "campaign", "calm_market", "bailout_banks", "works_small", "works_big":
		err = e.AnxietyAction(pid, kind, choice)
		okMsg = simulation.AnxietyActionTitle(kind)
	case "choose_pact":
		err = e.ChooseMovementPact(pid, choice)
		okMsg = "Пакт с движением заключён"
	case "dispute_negotiate":
		err = e.LaborDisputeAction(pid, "negotiate")
		okMsg = "Переговоры завершены"
	case "dispute_concede":
		err = e.LaborDisputeAction(pid, "concede")
		okMsg = "Требования рабочих приняты"
	case "dispute_suppress":
		err = e.LaborDisputeAction(pid, "suppress")
		okMsg = "Забастовка разогнана"
	default:
		err = fmt.Errorf("неизвестное действие «Века тревог»: %s", kind)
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
