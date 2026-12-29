package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ============================================================================
// «Нейросеть-ученик»: обучение игре с подкреплением (policy gradient).
//
// Сеть (см. ai_net_test.go): 20 признаков состояния → скрытый слой
// (tanh, 32 нейрона) → голова фокуса (9 макро-действий, решение каждый день)
// и голова ценности V(s); плюс отдельная линейная голова курса державы
// (5 путей к победе) прямо от признаков на старте партии. Обучение — policy
// gradient с value-baseline.
//
// «Тело» игрока (эта функция) каждый день предлагает сети только доступные
// сейчас фокусы (наука, стройка, праздник, дипломатия, армия, эпоха, законы
// и двор, племена и походы, пауза), выполняет выбранное действие и считает
// награду: за прогресс (технологии, смех, ВВП, союзы, законы, земли, стадии
// эпох, племена) и крупную за финал (победа + скорость, поражение — штраф).
// Горизонт по умолчанию — 900 дней: по правилам 0.35 победа открывается
// только в Индустриальной эре, и партия растянута на все эпохи.
//
// Запуск обучения:
//
//	$env:ECOSIM_AI_TRAIN='1'; $env:ECOSIM_AI_EPISODES='100'; go test ./cmd/desktop -run TestAILearnPlaytest -v -timeout 60m
//
// Отчёты (заход 1, 10, 20, … и итоговый) пишутся в ECOSIM_AI_OUT
// (по умолчанию reports/ai в корне репозитория).
// ============================================================================

const (
	aiFocusResearch = iota
	aiFocusBuild
	aiFocusFestival
	aiFocusDiplomacy
	aiFocusArmy
	aiFocusEra
	aiFocusLaw
	aiFocusTribe
	aiFocusWait
	aiFocusCount
)

var aiFocusNames = []string{"Наука", "Стройка", "Праздник", "Дипломатия", "Армия", "Эпоха", "Законы и двор", "Племена и походы", "Пауза"}

var aiCourseKeys = []string{
	simulation.VictoryLaugh, simulation.VictoryScience, simulation.VictoryDiplomacy,
	simulation.VictoryMilitary, simulation.VictoryIndustrial,
}

var aiCourseTitles = []string{
	"Цивилизация юмористов", "Научная гегемония", "Дипломатическая победа",
	"Военная гегемония", "Индустриальная держава",
}

const (
	aiBaseFeatures = 18                 // + стройка/города/снабжение (0.37)
	aiFeatureCount = aiBaseFeatures + 5 // + one-hot курса державы
	aiHidden       = 32
)

func aiEraRank(key string) int {
	switch key {
	case "stone":
		return 0
	case "bronze":
		return 1
	case "antiquity":
		return 2
	case "medieval":
		return 3
	case "early_modern":
		return 4
	case "industrial":
		return 5
	}
	return 0
}

type aiSnap struct {
	techs           int
	laugh, gdp      float64
	partners        int
	allies          int
	laws, tiles     int
	stages          int
	tribeWins       int
	leaderGDP       float64
	needTiles       int
	armyTotal       float64
	avgNeighborArmy float64
	buildings       int     // 0.37: построек на своих гексах
	cityCount       int     // 0.37: городов
	cityLoyaltyMin  float64 // 0.37: минимальная верность города (100, если городов нет)
	rebelCities     int     // 0.37: бунтующих/восставших городов
	unsupplied      bool    // 0.37: полки без снабжения
}

type aiOption struct {
	focus int
	desc  string
	run   func() (string, bool)
}

type aiBot struct {
	net    *aiNet
	rng    *rand.Rand
	greedy bool
	seed   int64
	pick   int
	days   int
	every  int // как часто сеть принимает решение (дней между действиями; 0 = каждый день)

	app         *App
	pid         string
	card        CountryCard
	capQ, capR  int
	day         int
	course      string
	courseIdx   int
	courseTitle string

	steps    []aiStep
	prev     aiSnap
	gameOver *GameOverView

	// метрики эпизода
	err           error
	win, lose     bool
	timeout       bool
	finalKind     string
	finalDay      int
	finalTitle    string
	finalSub      string
	totalReward   float64
	focusCounts   [aiFocusCount]int
	actionLog     []string
	actionsDone   int
	actionsFailed int
	dilemmas      int
	ideas         int
	crises        int
	signs         int
	allyCalls     int
	warsDeclared  int

	// итоговые метрики
	techs       int
	laugh       float64
	gdp         float64
	pop         int
	tiles       int
	partners    int
	laws        int
	era         string
	eraKey      string
	army        float64
	mentorDone  int
	courseProbs []float64

	// награды (заполняются после эпизода)
	ret0      float64
	courseAdv float64
}

func (b *aiBot) snapshot() aiSnap {
	app := b.app
	app.mu.Lock()
	defer app.mu.Unlock()
	e := app.game.Engine
	c := e.Countries[b.pid]
	var s aiSnap
	if c == nil || e.World == nil {
		return s
	}
	s.techs = len(c.Techs)
	s.laugh = c.LaughPoints
	s.gdp = c.GDP
	seen := map[string]bool{}
	for _, id := range c.Allies {
		if _, ok := e.Countries[id]; ok && id != c.ID {
			seen[id] = true
		}
	}
	for _, id := range c.TradePartners {
		if _, ok := e.Countries[id]; ok && id != c.ID {
			seen[id] = true
		}
	}
	s.partners = len(seen)
	s.allies = e.DiplomaticAlliesCount(c.ID)
	s.laws = len(c.Laws)
	// 0.35: в военную гегемонию засчитываются и земли вассалов.
	s.tiles = e.MilitaryTilesFor(c.ID)
	s.stages = c.StoneStage + c.BronzeStage + c.AntiquityStage + c.MedievalStage + c.EarlyModernStage + c.IndustrialStage
	s.tribeWins = c.TribeWins
	totalLand := 0
	for _, t := range e.World.Tiles {
		if t.Terrain != simulation.TerrainSea {
			totalLand++
		}
	}
	s.needTiles = int(math.Ceil(float64(totalLand) * simulation.MilitaryCourseShare))
	leader := 0.0
	sumOthers, nOthers := 0.0, 0
	for _, id := range e.CountryIDs() {
		o := e.Countries[id]
		if o == nil || id == c.ID {
			continue
		}
		if o.GDP > leader {
			leader = o.GDP
		}
		sumOthers += e.TotalArmyStrength(id)
		nOthers++
	}
	s.leaderGDP = math.Max(leader, c.GDP)
	if nOthers > 0 {
		s.avgNeighborArmy = sumOthers / float64(nOthers)
	}
	s.armyTotal = e.TotalArmyStrength(c.ID)
	s.unsupplied = c.ArmyUnsupplied > 0
	s.cityLoyaltyMin = 100
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil {
			continue
		}
		s.buildings += len(tile.Buildings)
		if tile.City > 0 {
			s.cityCount++
			if tile.CityLoyaltyInit && tile.CityLoyalty < s.cityLoyaltyMin {
				s.cityLoyaltyMin = tile.CityLoyalty
			}
			if tile.CityRebelStage > 0 {
				s.rebelCities++
			}
		}
	}
	return s
}

// features — вектор признаков состояния. courseIdx < 0 — для решения о курсе
// (one-hot курса нулевой).
func (b *aiBot) features(st State, courseIdx int) []float64 {
	snap := b.snapshot()
	f := make([]float64, aiFeatureCount)
	f[0] = float64(b.day) / float64(b.days)
	f[1] = float64(aiEraRank(st.EraKey)) / 5.0
	f[2] = math.Min(3, math.Max(0, st.Stats.Treasury/2000))
	if snap.leaderGDP > 0 {
		f[3] = math.Min(1, snap.gdp/snap.leaderGDP)
	}
	f[4] = math.Min(2, math.Max(0, snap.laugh/3000))
	f[5] = math.Min(2, float64(snap.techs)/100.0)
	f[6] = math.Min(1.5, float64(snap.allies)/10.0)
	f[7] = math.Min(1, float64(snap.laws)/8.0)
	if st.Stats.WarCount > 0 {
		f[8] = 1
	}
	if snap.needTiles > 0 {
		f[9] = math.Min(1, float64(snap.tiles)/float64(snap.needTiles))
	}
	f[10] = math.Min(2, float64(st.Stats.Population)/20000.0)
	f[11] = math.Min(3, snap.armyTotal/(snap.avgNeighborArmy+50))
	if st.Research.Idle {
		f[12] = 1
	}
	f[13] = math.Min(1, st.Anxiety.Anxiety/100)
	f[14] = math.Min(1, float64(snap.stages)/15.0)
	// 0.37: основы экономики и тыла — сколько построек, довольны ли города, сыты ли полки.
	targetBuildings := 6 + 2*aiEraRank(st.EraKey)
	f[15] = math.Min(1, float64(snap.buildings)/float64(targetBuildings))
	if snap.cityCount > 0 {
		f[16] = math.Max(0, math.Min(1, snap.cityLoyaltyMin/100.0))
	} else {
		f[16] = 1
	}
	if snap.unsupplied || snap.rebelCities > 0 {
		f[17] = 1
	}
	if courseIdx >= 0 && courseIdx < 5 {
		f[aiBaseFeatures+courseIdx] = 1
	}
	return f
}

// ---------- Рефлексы «тела»: события, битвы, приказы ----------

func (b *aiBot) handlePending() {
	for iter := 0; iter < 8; iter++ {
		st := b.app.GetState()
		if st.GameOver != nil {
			g := *st.GameOver
			b.gameOver = &g
			return
		}
		if st.Arena.PendingCrisis != nil {
			cr := st.Arena.PendingCrisis
			b.crises++
			choice := "yield"
			if cr.CanCompromise && st.Stats.Treasury >= simulationCrisisCost() {
				choice = "compromise"
			}
			res := b.app.ArenaAction("crisis", "", choice)
			if !res.OK {
				b.app.ArenaAction("crisis", "", "yield")
			}
			continue
		}
		if st.Providence != nil && st.Providence.Pending != nil {
			b.signs++
			b.app.AcknowledgeProvidence()
			continue
		}
		if st.PendingDilemma != nil {
			d := st.PendingDilemma
			b.dilemmas++
			idx := settledChoice(d.Options)
			if res := b.app.ResolveDilemma(idx); !res.OK {
				b.actionsFailed++
			}
			continue
		}
		if st.PendingIdea != nil {
			p := st.PendingIdea
			b.ideas++
			idx := 0
			if p != nil && len(p.Ideas) > 0 {
				idx = b.pickIdeaAI(p.Ideas)
			}
			if res := b.app.ChooseIdea(idx); !res.OK {
				b.actionsFailed++
			}
			continue
		}
		if st.AllyCall != nil {
			b.allyCalls++
			if res := b.app.ResolveAllyCall(false); !res.OK {
				b.actionsFailed++
			}
			continue
		}
		break
	}
}

// pickIdeaAI — простая реакция на выбор национальной идеи: первая идея,
// в описании которой есть что-то про науку/казну/смех/порядок.
func (b *aiBot) pickIdeaAI(ideas []IdeaCard) int {
	good := []string{"наук", "исслед", "казн", "смех", "довольств", "лояльн", "торгов", "порядок", "школ"}
	best, bestScore := 0, 0
	for i, it := range ideas {
		low := strings.ToLower(it.Name + " " + it.Description)
		score := 0
		for _, w := range good {
			if strings.Contains(low, w) {
				score++
			}
		}
		if i == 0 || score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}

// reflexBattles — ежедневная тактика в активной битве (как у обычного игрока).
func (b *aiBot) reflexBattles(st State) {
	bt := st.Battle
	if bt == nil || bt.PlayerSide == "" {
		return
	}
	opts := map[string]bool{}
	for _, opt := range bt.TacticOptions {
		if opt.Available {
			opts[opt.ID] = true
		}
	}
	if len(opts) == 0 {
		return
	}
	ownPower, enemyPower := bt.AttackerPower, bt.DefenderPower
	if bt.PlayerSide == "defender" {
		ownPower, enemyPower = bt.DefenderPower, bt.AttackerPower
	}
	rough := strings.Contains(bt.TileTitle, "гор") || strings.Contains(bt.TileTitle, "ес") || strings.Contains(bt.TileTitle, "олм")
	desired := simulation.BattleTacticLine
	switch {
	case opts[simulation.BattleTacticGoose] && (ownPower < enemyPower*1.1 || bt.Days >= 2):
		desired = simulation.BattleTacticGoose
	case ownPower < enemyPower*0.92:
		desired = simulation.BattleTacticEntrench
	case ownPower > enemyPower*1.25:
		desired = simulation.BattleTacticAssault
	case !rough && opts[simulation.BattleTacticFlank]:
		desired = simulation.BattleTacticFlank
	}
	if !opts[desired] {
		desired = simulation.BattleTacticLine
	}
	if desired == bt.PlayerTactic {
		return
	}
	b.app.SetBattleTactic(bt.ID, desired)
}

// reflexWarOrders — если военный курс и идёт война, полки сами идут на врага.
func (b *aiBot) reflexWarOrders() {
	app := b.app
	dv := app.GetDiplomacy()
	var enemy *DiploRow
	for i := range dv.Countries {
		if dv.Countries[i].AtWar {
			enemy = &dv.Countries[i]
			break
		}
	}
	if enemy == nil {
		return
	}
	wm := app.GetWorld()
	enemyCap, hasCap := wm.Countries[enemy.ID]
	for _, a := range dv.Army.Armies {
		if a.Moving || a.InBattle || a.Occupying {
			continue
		}
		ok := false
		if hasCap {
			if app.SelectArmy(a.ID).OK {
				if app.OrderSelectedArmy(enemyCap.CapitalQ, enemyCap.CapitalR).OK {
					ok = true
				}
			}
		}
		if !ok {
			for _, tile := range wm.Tiles {
				if tile.Owner != enemy.ID {
					continue
				}
				if app.SelectArmy(a.ID).OK {
					if app.OrderSelectedArmy(tile.Q, tile.R).OK {
						ok = true
						break
					}
				}
			}
		}
		app.ClearArmySelection()
	}
}

// ---------- Планировщики фокусов: что сеть может выбрать прямо сейчас ----------

func (b *aiBot) planResearch(st State) (aiOption, bool) {
	if !st.Research.Idle {
		return aiOption{}, false
	}
	app := b.app
	sv := app.GetScience()
	var pick *TechNode
	if b.course == simulation.VictoryIndustrial {
		chain := map[string]bool{"steam_engine": true, "printing_press": true, "writing": true, "wheel": true, "bronze_working": true}
		for _, br := range sv.Branches {
			for i := range br.Stages {
				if br.Stages[i].State == "available" && chain[br.Stages[i].ID] {
					pick = &br.Stages[i]
					break
				}
			}
			if pick != nil {
				break
			}
		}
		if pick == nil {
			for i := range sv.Anchors {
				if sv.Anchors[i].State == "available" && chain[sv.Anchors[i].ID] {
					pick = &sv.Anchors[i]
					break
				}
			}
		}
	}
	if pick == nil {
		pick = sv.Recommended
	}
	if pick == nil {
		for i := range sv.Anchors {
			if sv.Anchors[i].State == "available" {
				pick = &sv.Anchors[i]
				break
			}
		}
	}
	if pick == nil {
		for _, br := range sv.Branches {
			for i := range br.Stages {
				if br.Stages[i].State == "available" {
					pick = &br.Stages[i]
					break
				}
			}
			if pick != nil {
				break
			}
		}
	}
	if pick == nil {
		return aiOption{}, false
	}
	id, name := pick.ID, pick.Name
	return aiOption{aiFocusResearch, "наука: «" + name + "»", func() (string, bool) {
		res := app.SetResearch(id)
		return "наука: «" + name + "»", res.OK
	}}, true
}

// planBuild (0.37): как обычный игрок, тело ставит доступную постройку на
// любом своём гексе и на любой свободной площадке (сначала — мастерские
// снабжения, если полки голодают, затем угольная копь под «Доменные лёгкие»,
// затем рекомендованные и первые доступные). Сеть лишь решает, когда строить.
func (b *aiBot) planBuild() (aiOption, bool) {
	cands := botBuildCandidates(b.app, b.pid, b.capQ, b.capR, 40, true)
	if len(cands) == 0 {
		return aiOption{}, false
	}
	cand := cands[0]
	return aiOption{focus: aiFocusBuild, desc: "стройка: «" + cand.Card.Name + "» на (" + itoa(cand.Q) + "; " + itoa(cand.R) + ")", run: func() (string, bool) {
		res := botQueueCandidate(b.app, cand)
		return "стройка: «" + cand.Card.Name + "»", res.OK
	}}, true
}

func (b *aiBot) planFestival() (aiOption, bool) {
	app := b.app
	alm := app.GetAlmanac()
	var best *FestivalCard
	for i := range alm.Festivals {
		f := &alm.Festivals[i]
		if !f.CanStart {
			continue
		}
		if best == nil || f.Laugh > best.Laugh {
			best = f
		}
	}
	if best == nil {
		return aiOption{}, false
	}
	id, title := best.ID, best.Title
	return aiOption{aiFocusFestival, "праздник «" + title + "»", func() (string, bool) {
		res := app.StartFestival(id)
		return "праздник «" + title + "»", res.OK
	}}, true
}

func (b *aiBot) planDiplomacy() (aiOption, bool) {
	app := b.app
	dip := app.GetDiplomacy()
	rows := append([]DiploRow(nil), dip.Countries...)
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Ally != rows[j].Ally {
			return !rows[i].Ally
		}
		if rows[i].AtWar != rows[j].AtWar {
			return !rows[i].AtWar
		}
		if rows[i].Borders != rows[j].Borders {
			return rows[i].Borders
		}
		return rows[i].Relation > rows[j].Relation
	})
	// 1. Союз, если отношения уже позволяют (0.35: победа по союзам).
	for _, row := range rows {
		if row.AtWar || row.Ally || !row.CanAlly {
			continue
		}
		id, name := row.ID, row.Name
		return aiOption{aiFocusDiplomacy, "союз с «" + name + "»", func() (string, bool) {
			res := app.DiplomacyAction("ally", id)
			return "союз с «" + name + "»", res.OK
		}}, true
	}
	// 2. Самая тёплая страна без союза: торговый договор, если можно,
	// иначе подарок к отношениям 60.
	for i := range rows {
		row := &rows[i]
		if row.AtWar || row.Ally {
			continue
		}
		if row.CanTrade && !row.Partner && dip.Treasury > 120 {
			id, name := row.ID, row.Name
			return aiOption{aiFocusDiplomacy, "торговый договор с «" + name + "»", func() (string, bool) {
				res := app.DiplomacyAction("trade", id)
				return "торговый договор с «" + name + "»", res.OK
			}}, true
		}
		if row.CanGift && row.Relation < simulation.AllianceMinRelation && dip.Treasury > 80 {
			id, name := row.ID, row.Name
			return aiOption{aiFocusDiplomacy, "подарок «" + name + "»", func() (string, bool) {
				res := app.DiplomacyAction("gift", id)
				return "подарок «" + name + "»", res.OK
			}}, true
		}
	}
	return aiOption{}, false
}

func (b *aiBot) planArmy(st State) (aiOption, bool) {
	app := b.app
	dip := app.GetDiplomacy()
	army := dip.Army
	military := b.course == simulation.VictoryMilitary
	for _, a := range army.Armies {
		if a.InBattle || a.Moving || !a.CanMerge {
			continue
		}
		id := a.ID
		return aiOption{aiFocusArmy, "объединить полки", func() (string, bool) {
			return "объединение полков", app.MergeArmies(id).OK
		}}, true
	}
	for _, a := range army.Armies {
		if a.InBattle || a.Moving || !a.CanReinforce || dip.Treasury <= a.ReinforceTreasury+100 {
			continue
		}
		id := a.ID
		return aiOption{aiFocusArmy, "пополнить полк", func() (string, bool) {
			return "пополнение полка", app.ReinforceArmy(id).OK
		}}, true
	}
	atWar := false
	var enemy DiploRow
	for _, row := range dip.Countries {
		if row.AtWar {
			atWar = true
			enemy = row
			break
		}
	}
	if military {
		if !atWar && b.day >= 15 && army.Count > 0 {
			myPower := dip.Army.Total
			var target *DiploRow
			for i := range dip.Countries {
				row := &dip.Countries[i]
				if !row.Borders || row.Ally || row.AtWar || !row.CanWar {
					continue
				}
				if myPower < row.Army*1.35 {
					continue
				}
				if target == nil || row.Army < target.Army {
					target = row
				}
			}
			if target != nil {
				tid, tname := target.ID, target.Name
				return aiOption{aiFocusArmy, "объявить войну «" + tname + "»", func() (string, bool) {
					res := app.DiplomacyAction("war", tid)
					if res.OK {
						b.warsDeclared++
					}
					return "война с «" + tname + "»", res.OK
				}}, true
			}
		}
		if atWar && enemy.WarScore <= -25 {
			for _, opt := range enemy.Peace {
				if opt.Term == "status_quo" && opt.Available {
					eid, ename := enemy.ID, enemy.Name
					return aiOption{aiFocusArmy, "мир со «" + ename + "»", func() (string, bool) {
						res := app.ProposePeace(eid, "status_quo")
						return "мир со «" + ename + "»", res.OK
					}}, true
				}
			}
		}
	}
	maxArmies, floor := 2, 150.0
	if military {
		maxArmies, floor = 3, 30
		if atWar {
			maxArmies = 6
		}
	}
	if army.CanRaise && army.Count < maxArmies && dip.Treasury > floor {
		return aiOption{aiFocusArmy, "нанять полк", func() (string, bool) {
			return "найм полка", app.RaiseArmy().OK
		}}, true
	}
	if !army.CanRaise && dip.Treasury > 120 && army.Count < maxArmies {
		reason := army.Offer.Reason
		if strings.Contains(reason, "инструмент") || strings.Contains(reason, "Инструмент") {
			need := army.Offer.Tools - resourceQuantityView(app, b.pid, "tools")
			if need > 0 {
				mv := app.GetMarket()
				var card *GoodCard
				for i := range mv.Goods {
					if mv.Goods[i].ID == "tools" {
						card = &mv.Goods[i]
						break
					}
				}
				if card != nil && card.CanBuy && mv.Treasury >= math.Ceil(need)*card.Price*1.15 {
					qty := math.Ceil(need)
					return aiOption{aiFocusArmy, "купить инструменты на Рынке", func() (string, bool) {
						res := app.Buy("tools", qty)
						return "покупка инструментов", res.OK
					}}, true
				}
			}
		}
	}
	if !military {
		for _, a := range army.Armies {
			if !a.OnOwn && !a.Moving && !a.InBattle {
				id := a.ID
				return aiOption{aiFocusArmy, "вернуть полк домой", func() (string, bool) {
					return "полк дома", app.OrderArmyHome(id).OK
				}}, true
			}
		}
	}
	return aiOption{}, false
}

func (b *aiBot) planEra(st State) (aiOption, bool) {
	app := b.app
	switch st.EraKey {
	case "stone":
		view := app.GetStoneAge()
		if !view.InStoneAge {
			return aiOption{}, false
		}
		if view.TotemID == "" {
			var tp *StoneTotemView
			for i := range view.Totems {
				if view.Totems[i].Recommended && view.Totems[i].CanChoose {
					tp = &view.Totems[i]
					break
				}
			}
			if tp == nil {
				for i := range view.Totems {
					if view.Totems[i].CanChoose && !view.Totems[i].Selected {
						tp = &view.Totems[i]
						break
					}
				}
			}
			if tp != nil {
				id, title := tp.ID, tp.Title
				return aiOption{aiFocusEra, "тотем «" + title + "»", func() (string, bool) {
					res := app.StoneAgeAction("choose_totem", "", id)
					return "тотем «" + title + "»", res.OK
				}}, true
			}
		}
		if view.RitualCooldown == 0 {
			for _, pref := range []string{"goose", "rain", "hunt", "spirits"} {
				for _, r := range view.Rituals {
					if r.ID == pref && r.Available {
						id, title := r.ID, r.Title
						return aiOption{aiFocusEra, "обряд «" + title + "»", func() (string, bool) {
							res := app.StoneAgeAction("ritual", "", id)
							return "обряд «" + title + "»", res.OK
						}}, true
					}
				}
			}
		}
		if view.ActiveHunt == nil {
			for _, pref := range []string{"cave_goose", "bison", "mammoth", "woolly_rhino", "sabertooth_hamster"} {
				for _, h := range view.Hunts {
					if h.ID == pref && h.CanStart {
						id, title := h.ID, h.Title
						return aiOption{aiFocusEra, "охота «" + title + "»", func() (string, bool) {
							res := app.StoneAgeAction("start_hunt", "", id)
							return "охота «" + title + "»", res.OK
						}}, true
					}
				}
			}
		}
		if view.CanArtist {
			return aiOption{aiFocusEra, "наскальный художник", func() (string, bool) {
				res := app.StoneAgeAction("cave_artist", "", "")
				return "наскальный художник", res.OK
			}}, true
		}
		for _, tr := range view.Tribes {
			coord := fmt.Sprintf("%d:%d", tr.Q, tr.R)
			name := tr.Name
			if view.ActiveHunt == nil && view.HuntHelp == 0 && tr.HelpAvailable {
				return aiOption{aiFocusEra, "помощь племени «" + name + "»", func() (string, bool) {
					res := app.StoneAgeAction("tribe_hunt_help", coord, "")
					return "помощь племени «" + name + "»", res.OK
				}}, true
			}
			if !tr.Kin && tr.KinAvailable {
				return aiOption{aiFocusEra, "родство с племенем «" + name + "»", func() (string, bool) {
					res := app.StoneAgeAction("tribe_kinship", coord, "")
					return "родство с племенем «" + name + "»", res.OK
				}}, true
			}
			if tr.RitualAvailable && tr.Attitude < 65 {
				return aiOption{aiFocusEra, "обряд с племенем «" + name + "»", func() (string, bool) {
					res := app.StoneAgeAction("tribe_ritual", coord, "")
					return "обряд с племенем «" + name + "»", res.OK
				}}, true
			}
		}
	case "bronze":
		view := app.GetBronzeAge()
		if !view.InBronzeAge {
			return aiOption{}, false
		}
		for _, t := range view.Tablets {
			if t.CanInscribe {
				id, title := t.ID, t.Title
				return aiOption{aiFocusEra, "табличка «" + title + "»", func() (string, bool) {
					res := app.BronzeAction("inscribe_tablet", "", id)
					return "табличка «" + title + "»", res.OK
				}}, true
			}
		}
		if view.CanBuildChariot && view.Chariots < view.ChariotCap && view.Chariots < 4 {
			return aiOption{aiFocusEra, "колесница", func() (string, bool) {
				res := app.BronzeAction("build_chariot", "", "")
				return "колесница", res.OK
			}}, true
		}
		if view.CanParade {
			return aiOption{aiFocusEra, "смотр колесниц", func() (string, bool) {
				res := app.BronzeAction("chariot_parade", "", "")
				return "смотр колесниц", res.OK
			}}, true
		}
		if view.ActiveCaravan == nil {
			for _, t := range view.Targets {
				if t.CanSend {
					id, name := t.ID, t.Name
					return aiOption{aiFocusEra, "караван в «" + name + "»", func() (string, bool) {
						res := app.BronzeAction("send_caravan", id, "")
						return "караван в «" + name + "»", res.OK
					}}, true
				}
			}
		}
	case "antiquity":
		view := app.GetAntiquityAge()
		if !view.InAntiquity {
			return aiOption{}, false
		}
		if view.SchoolID == "" {
			for _, s := range view.Schools {
				if s.CanChoose {
					id, title := s.ID, s.Title
					return aiOption{aiFocusEra, "школа «" + title + "»", func() (string, bool) {
						res := app.AntiquityAction("choose_school", "", id)
						return "школа «" + title + "»", res.OK
					}}, true
				}
			}
		}
		for _, m := range view.Monuments {
			if m.CanCommission {
				id, title := m.ID, m.Title
				return aiOption{aiFocusEra, "шедевр «" + title + "»", func() (string, bool) {
					res := app.AntiquityAction("commission_monument", "", id)
					return "шедевр «" + title + "»", res.OK
				}}, true
			}
		}
		if view.CanTriumph {
			return aiOption{aiFocusEra, "триумф", func() (string, bool) {
				res := app.AntiquityAction("hold_triumph", "", "")
				return "триумф", res.OK
			}}, true
		}
		if view.ActiveEmbassy == nil {
			for _, t := range view.Targets {
				if t.CanSend {
					id, name := t.ID, t.Name
					return aiOption{aiFocusEra, "посольство в «" + name + "»", func() (string, bool) {
						res := app.AntiquityAction("send_embassy", id, "")
						return "посольство в «" + name + "»", res.OK
					}}, true
				}
			}
		}
	case "medieval":
		view := app.GetMedievalAge()
		if !view.InMedieval {
			return aiOption{}, false
		}
		if view.PathID == "" {
			for _, p := range view.Paths {
				if p.CanChoose {
					id, title := p.ID, p.Title
					return aiOption{aiFocusEra, "путь «" + title + "»", func() (string, bool) {
						res := app.MedievalAction("choose_path", "", id)
						return "путь «" + title + "»", res.OK
					}}, true
				}
			}
		}
		for _, k := range view.Keeps {
			if k.CanCommission {
				id, title := k.ID, k.Title
				return aiOption{aiFocusEra, "твердыня «" + title + "»", func() (string, bool) {
					res := app.MedievalAction("commission_keep", "", id)
					return "твердыня «" + title + "»", res.OK
				}}, true
			}
		}
		if view.CanTournament {
			return aiOption{aiFocusEra, "турнир", func() (string, bool) {
				res := app.MedievalAction("hold_tournament", "", "")
				return "турнир", res.OK
			}}, true
		}
		if view.ActiveFair == nil {
			for _, t := range view.Targets {
				if t.CanSend {
					id, name := t.ID, t.Name
					return aiOption{aiFocusEra, "ярмарка в «" + name + "»", func() (string, bool) {
						res := app.MedievalAction("start_fair", id, "")
						return "ярмарка в «" + name + "»", res.OK
					}}, true
				}
			}
		}
		if view.CanQuarantine {
			return aiOption{aiFocusEra, "карантин", func() (string, bool) {
				res := app.MedievalAction("quarantine", "", "")
				return "карантин", res.OK
			}}, true
		}
	case "early_modern":
		view := app.GetEarlyModernAge()
		if !view.InEarlyModern {
			return aiOption{}, false
		}
		if view.PathID == "" {
			for _, p := range view.Paths {
				if p.CanChoose {
					id, title := p.ID, p.Title
					return aiOption{aiFocusEra, "путь «" + title + "»", func() (string, bool) {
						res := app.EarlyModernAction("choose_path", "", id)
						return "путь «" + title + "»", res.OK
					}}, true
				}
			}
		}
		if view.HeresyStanceID == "" {
			for _, want := range []string{"tolerate", "suppress"} {
				for _, s := range view.HeresyStances {
					if s.ID == want && s.CanChoose {
						id, title := s.ID, s.Title
						return aiOption{aiFocusEra, "ересь: " + title, func() (string, bool) {
							res := app.EarlyModernAction("choose_heresy", "", id)
							return "ересь: " + title, res.OK
						}}, true
					}
				}
			}
			for _, s := range view.HeresyStances {
				if s.CanChoose && s.ID != "lead" {
					id, title := s.ID, s.Title
					return aiOption{aiFocusEra, "ересь: " + title, func() (string, bool) {
						res := app.EarlyModernAction("choose_heresy", "", id)
						return "ересь: " + title, res.OK
					}}, true
				}
			}
		}
		for _, inst := range view.Institutions {
			if inst.CanCommission {
				id, title := inst.ID, inst.Title
				return aiOption{aiFocusEra, "институт «" + title + "»", func() (string, bool) {
					res := app.EarlyModernAction("commission_institution", "", id)
					return "институт «" + title + "»", res.OK
				}}, true
			}
		}
		if view.ActiveExpedition == nil && view.CanExpedition {
			return aiOption{aiFocusEra, "экспедиция", func() (string, bool) {
				res := app.EarlyModernAction("start_expedition", "", "")
				return "экспедиция", res.OK
			}}, true
		}
		if view.CanLoan && view.Treasury < 150 && view.InstitutionsBuilt < 4 {
			return aiOption{aiFocusEra, "королевский заём", func() (string, bool) {
				res := app.EarlyModernAction("take_loan", "", "")
				return "королевский заём", res.OK
			}}, true
		}
	case "industrial":
		view := app.GetIndustrialAge()
		if !view.InIndustrial {
			return aiOption{}, false
		}
		if view.PathID == "" {
			for _, p := range view.Paths {
				if p.CanChoose {
					id, title := p.ID, p.Title
					return aiOption{aiFocusEra, "путь «" + title + "»", func() (string, bool) {
						res := app.IndustrialAction("choose_path", "", id)
						return "путь «" + title + "»", res.OK
					}}, true
				}
			}
		}
		if view.LaborStanceID == "" {
			for _, want := range []string{"partnership", "soviets", "sweatshop"} {
				for _, s := range view.LaborStances {
					if s.ID == want && s.CanChoose {
						id, title := s.ID, s.Title
						return aiOption{aiFocusEra, "труд: " + title, func() (string, bool) {
							res := app.IndustrialAction("choose_labor", "", id)
							return "труд: " + title, res.OK
						}}, true
					}
				}
			}
		}
		for _, ent := range view.Enterprises {
			if ent.CanCommission {
				id, title := ent.ID, ent.Title
				return aiOption{aiFocusEra, "предприятие «" + title + "»", func() (string, bool) {
					res := app.IndustrialAction("commission_enterprise", "", id)
					return "предприятие «" + title + "»", res.OK
				}}, true
			}
		}
		if view.ActiveRailway == nil && view.CanRailway {
			return aiOption{aiFocusEra, "железная дорога", func() (string, bool) {
				res := app.IndustrialAction("start_railway", "", "")
				return "железная дорога", res.OK
			}}, true
		}
		if view.NextThreshold > 0 && view.Progress >= view.NextThreshold {
			return aiOption{aiFocusEra, "новая стадия", func() (string, bool) {
				res := app.IndustrialAction("advance_stage", "", "")
				return "новая стадия", res.OK
			}}, true
		}
	}
	return aiOption{}, false
}

func (b *aiBot) planLaw() (aiOption, bool) {
	app := b.app
	sv := app.GetStates()
	lv := app.GetLaws()
	if lv.Enacting == "" && sv.Treasury > 60 {
		activeGroups := map[string]bool{}
		for _, l := range lv.Laws {
			if l.Active {
				activeGroups[l.Group] = true
			}
		}
		var pick *LawCard
		for i := range lv.Laws {
			l := &lv.Laws[i]
			if l.Recommended && l.Available && l.CouncilPasses && !l.Active && !l.Enacting && !activeGroups[l.Group] {
				pick = l
				break
			}
		}
		if pick == nil {
			for i := range lv.Laws {
				l := &lv.Laws[i]
				if l.Available && l.CouncilPasses && !l.Active && !l.Enacting && !activeGroups[l.Group] {
					pick = l
					break
				}
			}
		}
		if pick != nil && sv.Treasury >= pick.Cost+20 {
			id, name := pick.ID, pick.Name
			return aiOption{aiFocusLaw, "закон «" + name + "»", func() (string, bool) {
				res := app.EnactLaw(id)
				return "закон «" + name + "»", res.OK
			}}, true
		}
	}
	for _, p := range sv.Council.Petitions {
		if p.CanVote && p.Passes && sv.Treasury >= p.CostTreasury+50 {
			id, title := p.ID, p.Title
			return aiOption{aiFocusLaw, "петиция «" + title + "»", func() (string, bool) {
				res := app.VoteCouncilProposal(id)
				return "петиция «" + title + "»", res.OK
			}}, true
		}
	}
	if sv.Treasury > 260 && len(sv.Privileges) > 0 {
		bestIdx := -1
		bestScore := 0.5
		for i, pv := range sv.Privileges {
			if pv.Active || !pv.Allowed {
				continue
			}
			score := 0.0
			for _, v := range pv.Loyalty {
				score += v
			}
			if score > bestScore {
				bestScore = score
				bestIdx = i
			}
		}
		if bestIdx >= 0 {
			pv := sv.Privileges[bestIdx]
			id, name := pv.ID, pv.Name
			return aiOption{aiFocusLaw, "привилегия «" + name + "»", func() (string, bool) {
				res := app.GrantPrivilege(id)
				return "привилегия «" + name + "»", res.OK
			}}, true
		}
	}
	dv := app.GetDynasty()
	if dv.CanCoronation {
		return aiOption{aiFocusLaw, "коронация", func() (string, bool) {
			res := app.DynastyAction("coronation", "", "")
			return "коронация", res.OK
		}}, true
	}
	designated := false
	for _, h := range dv.Heirs {
		if h.Designated {
			designated = true
		}
	}
	if !designated && len(dv.Heirs) > 0 {
		best := dv.Heirs[0]
		for _, h := range dv.Heirs[1:] {
			if h.Claim > best.Claim || (h.Claim == best.Claim && h.Adult && !best.Adult) {
				best = h
			}
		}
		id, name := best.ID, best.Name
		return aiOption{aiFocusLaw, "назначить наследника " + name, func() (string, bool) {
			res := app.DynastyAction("designate", id, "")
			return "наследник " + name, res.OK
		}}, true
	}
	if !dv.CanCoronation && dv.Treasury > 150 && len(dv.Upbringings) > 0 {
		for _, h := range dv.Heirs {
			if h.Upbringing != "" || h.Adult {
				continue
			}
			var up *UpbringingView
			for i := range dv.Upbringings {
				if dv.Upbringings[i].Cost+50 <= dv.Treasury {
					up = &dv.Upbringings[i]
					break
				}
			}
			if up == nil {
				break
			}
			hid, upid, title := h.ID, up.ID, up.Title
			return aiOption{aiFocusLaw, "воспитание наследника", func() (string, bool) {
				res := app.DynastyAction("educate", hid, upid)
				return "воспитание наследника: " + title, res.OK
			}}, true
		}
	}
	if len(dv.Pretenders) > 0 && dv.Treasury > dv.ExposeCost*1.5 {
		p := dv.Pretenders[0]
		for _, pr := range dv.Pretenders[1:] {
			if pr.Plot > p.Plot {
				p = pr
			}
		}
		if p.PlotReady || p.Plot >= 35 {
			id, name := p.ID, p.Name
			return aiOption{aiFocusLaw, "раскрыть заговор " + name, func() (string, bool) {
				res := app.DynastyAction("expose", id, "")
				return "раскрыт заговор " + name, res.OK
			}}, true
		}
	}
	return aiOption{}, false
}

// planTribe — «Племена и походы»: присоединить, завоевать или купить племя на
// границе (510 из 547 суши — племена, и это главный путь военной гегемонии;
// полки рядом с племенем усиливают удар).
func (b *aiBot) planTribe(st State) (aiOption, bool) {
	app := b.app
	tv := app.GetTribes("border")
	if len(tv.Items) == 0 {
		return aiOption{}, false
	}
	type frontier struct {
		q, r  int
		kind  string
		score float64
		name  string
	}
	best := frontier{score: -1}
	for i := range tv.Items {
		card := &tv.Items[i]
		if !card.Border {
			continue
		}
		kind, score := "", 0.0
		switch {
		case card.CanJoin:
			kind, score = "join", 1e9
		case card.ArmyStrength > 0 && card.ArmyStrength > card.TribePower*1.2:
			kind, score = "attack", card.ArmyStrength/card.TribePower+float64(st.Stats.Treasury)/1000.0
		case card.CanBuyout && st.Stats.Treasury > 500:
			kind, score = "buyout", 1.5
		case card.CanGift && st.Stats.Treasury > 300 && card.Attitude >= simulation.JoinMinAttitude-12:
			kind, score = "gift", 0.5
		}
		if kind == "" {
			continue
		}
		if score > best.score {
			best = frontier{card.Q, card.R, kind, score, card.Name}
		}
	}
	if best.kind == "" {
		return aiOption{}, false
	}
	q, r, kind, name := best.q, best.r, best.kind, best.name
	desc := ""
	switch kind {
	case "join":
		desc = "племя «" + name + "» присоединяется"
	case "attack":
		desc = "поход на племя «" + name + "»"
	case "buyout":
		desc = "выкуп племени «" + name + "»"
	case "gift":
		desc = "подарок племени «" + name + "»"
	}
	return aiOption{aiFocusTribe, desc, func() (string, bool) {
		res := app.TribeAction(kind, q, r)
		return desc, res.OK
	}}, true
}

func (b *aiBot) buildOptions(st State) []aiOption {
	opts := make([]aiOption, 0, aiFocusCount)
	if o, ok := b.planResearch(st); ok {
		opts = append(opts, o)
	}
	if o, ok := b.planBuild(); ok {
		opts = append(opts, o)
	}
	if o, ok := b.planFestival(); ok {
		opts = append(opts, o)
	}
	if o, ok := b.planDiplomacy(); ok {
		opts = append(opts, o)
	}
	if o, ok := b.planArmy(st); ok {
		opts = append(opts, o)
	}
	if o, ok := b.planEra(st); ok {
		opts = append(opts, o)
	}
	if o, ok := b.planLaw(); ok {
		opts = append(opts, o)
	}
	if o, ok := b.planTribe(st); ok {
		opts = append(opts, o)
	}
	opts = append(opts, aiOption{focus: aiFocusWait, desc: "пауза"})
	return opts
}

func (b *aiBot) decideCourse(st State) {
	x := b.features(st, -1)
	h, _, lc, val := b.net.forward(x)
	probs := aiMaskedSoftmax(lc, nil)
	var idx int
	if b.greedy {
		idx = aiArgmax(probs)
	} else {
		idx = aiSample(probs, b.rng)
	}
	step := aiStep{x: x, h: h, isCourse: true, action: idx, probs: probs, value: val}
	b.steps = append(b.steps, step)
	b.course = aiCourseKeys[idx]
	b.courseIdx = idx
	b.courseTitle = aiCourseTitles[idx]
	b.courseProbs = append([]float64(nil), probs...)
	if res := b.app.SetPlayerGoal(b.course); !res.OK {
		b.actionsFailed++
	}
	b.actionLog = append(b.actionLog, fmt.Sprintf("[день 0] выбран курс «%s»", b.courseTitle))
}

func (b *aiBot) decideFocus(st State) {
	opts := b.buildOptions(st)
	mask := make([]bool, aiFocusCount)
	for _, o := range opts {
		mask[o.focus] = true
	}
	x := b.features(st, b.courseIdx)
	h, lf, _, val := b.net.forward(x)
	probs := aiMaskedSoftmax(lf, mask)
	var action int
	if b.greedy {
		action = aiArgmax(probs)
	} else {
		action = aiSample(probs, b.rng)
	}
	chosen := opts[len(opts)-1]
	for _, o := range opts {
		if o.focus == action {
			chosen = o
			break
		}
	}
	step := aiStep{x: x, h: h, action: action, probs: probs, mask: mask, value: val}
	b.steps = append(b.steps, step)
	b.focusCounts[action]++
	b.actionLog = append(b.actionLog, fmt.Sprintf("[день %d] %s", b.day, chosen.desc))
	// Время — ресурс: если были другие доступные действия, а сеть выбрала
	// «паузу», это маленький штраф (иначе «ничего не делать» тоже получает
	// положительное преимущество в победных партиях).
	if chosen.focus == aiFocusWait && len(opts) > 1 {
		b.addReward(-aiRew.idleCost)
	}
	if chosen.run != nil {
		if _, ok := chosen.run(); ok {
			b.actionsDone++
			if chosen.focus == aiFocusBuild {
				// 0.37: «Стройка» — большая стройка: занимаем все свободные площадки.
				for _, m := range botFillSites(b.app, b.pid, b.capQ, b.capR, 40, "") {
					b.actionLog = append(b.actionLog, fmt.Sprintf("[день %d] стройка: %s", b.day, m))
					b.actionsDone++
				}
			}
		} else {
			b.actionsFailed++
		}
	}
}

func (b *aiBot) addReward(r float64) {
	b.totalReward += r
	if len(b.steps) > 0 {
		b.steps[len(b.steps)-1].reward += r
	}
}

// aiRewards — веса награды за прогресс (настраиваются env-переменными для
// экспериментов; значения по умолчанию — в aiRew).
type aiRewards struct {
	tech, laugh, gdp, partner, ally, law, tile, stage, tribe, idleCost float64
}

var aiRew = aiRewards{tech: 1.0, laugh: 1.0, gdp: 0.5, partner: 0.15, ally: 0.5, law: 0.05, tile: 0.5, stage: 0.6, tribe: 0.01, idleCost: 0.02}

// creditShaping начисляет награду за прогресс с прошлого шага и возвращает её.
// 0.35: цели растянуты (смех 3000, наука — 100+ технологий, союзы, стадии
// эпох, племена), поэтому и награда нормирована под этот масштаб.
func (b *aiBot) creditShaping() float64 {
	snap := b.snapshot()
	r := 0.0
	r += float64(snap.techs-b.prev.techs) / 100.0 * aiRew.tech
	r += (snap.laugh - b.prev.laugh) / 3000.0 * aiRew.laugh
	if b.prev.gdp > 0 && snap.gdp > b.prev.gdp {
		r += (snap.gdp - b.prev.gdp) / b.prev.gdp * aiRew.gdp
	}
	r += float64(snap.partners-b.prev.partners) / 10.0 * aiRew.partner
	r += float64(snap.allies-b.prev.allies) / 10.0 * aiRew.ally
	r += float64(snap.laws-b.prev.laws) * aiRew.law
	if snap.needTiles > 0 {
		r += float64(snap.tiles-b.prev.tiles) / float64(snap.needTiles) * aiRew.tile
	}
	r += float64(snap.stages-b.prev.stages) * aiRew.stage
	r += float64(snap.tribeWins-b.prev.tribeWins) * aiRew.tribe
	b.prev = snap
	return r
}

func (b *aiBot) fillFinalMetrics(st State) {
	snap := b.snapshot()
	b.techs = snap.techs
	b.laugh = snap.laugh
	b.gdp = snap.gdp
	b.laws = snap.laws
	b.partners = snap.partners
	b.tiles = snap.tiles
	b.pop = st.Stats.Population
	b.era = st.Era
	b.eraKey = st.EraKey
	b.army = st.Stats.ArmyTotal
	b.mentorDone = st.Mentor.Done
}

func (b *aiBot) finish(win bool, gv GameOverView) {
	r := b.creditShaping()
	term := -6.0
	if win {
		// Победа тем ценнее, чем раньше она случилась: от +10 на горизонте
		// до +22 в первый же день (на практике — +10…+18).
		term = 10.0 + 12.0*float64(b.days-b.day)/float64(b.days)
		if term < 10 {
			term = 10
		}
	}
	b.addReward(r + term)
	b.win = win
	b.lose = !win
	b.finalKind = gv.Kind
	b.finalDay = b.day
	b.finalTitle = gv.Title
	b.finalSub = gv.Subtitle
	b.fillFinalMetrics(b.app.GetState())
}

func (b *aiBot) run() {
	dir, err := os.MkdirTemp("", "ecosim-ai-*")
	if err != nil {
		b.err = err
		return
	}
	defer os.RemoveAll(dir)
	every := b.every
	if every <= 0 {
		every = 1
	}
	app := NewApp(dir, b.seed, "")
	app.settingsPath = filepath.Join(dir, "settings.json")
	b.app = app
	if res := app.NewWorld(); !res.OK {
		b.err = fmt.Errorf("NewWorld: %s", res.Message)
		return
	}
	st := app.GetState()
	if len(st.Countries) == 0 {
		b.err = fmt.Errorf("no countries")
		return
	}
	if b.pick >= len(st.Countries) {
		b.pick = 0
	}
	b.card = st.Countries[b.pick]
	if res := app.StartGame(b.card.ID); !res.OK {
		b.err = fmt.Errorf("StartGame: %s", res.Message)
		return
	}
	b.pid = b.card.ID
	st = app.GetState()
	if st.Welcome {
		app.DismissWelcome()
		st = app.GetState()
	}
	app.mu.Lock()
	p := app.game.Engine.Countries[b.pid]
	b.capQ, b.capR = p.CapitalQ, p.CapitalR
	app.mu.Unlock()
	b.prev = b.snapshot()

	// День 0: курс державы и первый фокус.
	b.decideCourse(st)
	b.decideFocus(st)

	for day := 1; day <= b.days; day++ {
		b.day = day
		app.game.Tick()
		b.handlePending()
		for _, m := range botBodyReflexes(app) {
			b.actionLog = append(b.actionLog, fmt.Sprintf("[день %d] %s", day, m))
		}
		if b.gameOver != nil {
			b.finish(b.gameOver.Win, *b.gameOver)
			return
		}
		st = app.GetState()
		if st.GameOver != nil {
			b.finish(st.GameOver.Win, *st.GameOver)
			return
		}
		b.reflexBattles(st)
		if b.course == simulation.VictoryMilitary {
			b.reflexWarOrders()
		}
		if every <= 1 || day%every == 0 {
			b.addReward(b.creditShaping())
			b.decideFocus(st)
		}
		app.mu.Lock()
		wID, wKind := app.game.Engine.Victory()
		var gv *GameOverView
		if wID != "" && !app.continueAfterVictory {
			gv = app.gameOverLocked(app.game.Engine.Countries[b.pid], wID, wKind)
		}
		app.mu.Unlock()
		if gv != nil {
			b.finish(gv.Win, *gv)
			return
		}
	}
	b.timeout = true
	b.addReward(b.creditShaping() - 1.0)
	b.finalDay = b.days
	b.finalTitle = "Время вышло"
	b.finalSub = fmt.Sprintf("За %d дней партия не завершилась", b.days)
	b.finalKind = ""
	b.fillFinalMetrics(app.GetState())
}

// ---------- Обучение и отчёты ----------

// aiEpisodeRecord — строка журнала обучения (один заход сети).
type aiEpisodeRecord struct {
	Ep          int
	Reward      float64
	Ret0        float64
	Win         bool
	Timeout     bool
	Kind        string
	Day         int
	Course      int
	Techs       int
	Laugh       float64
	GDP         float64
	Pop         int
	Partners    int
	Tiles       int
	Laws        int
	Era         string
	Mentor      int
	FocusCounts [aiFocusCount]int
	Actions     int
	Failed      int
	Wars        int
	CourseProbs []float64
}

type aiEvalRecord struct {
	Ep          int
	Win         bool
	Timeout     bool
	Kind        string
	Day         int
	Course      int
	CourseProbs []float64
	FocusCounts [aiFocusCount]int
	Techs       int
	Laugh       float64
	GDP         float64
	Partners    int
	Tiles       int
	Era         string
	Actions     []string
	Mentor      int
	Reward      float64
	Failed      int
}

func aiToEpisodeRecord(ep int, b *aiBot) aiEpisodeRecord {
	return aiEpisodeRecord{
		Ep: ep, Reward: b.totalReward, Ret0: b.ret0, Win: b.win, Timeout: b.timeout,
		Kind: b.finalKind, Day: b.finalDay, Course: b.courseIdx,
		Techs: b.techs, Laugh: b.laugh, GDP: b.gdp, Pop: b.pop, Partners: b.partners,
		Tiles: b.tiles, Laws: b.laws, Era: b.era, Mentor: b.mentorDone,
		FocusCounts: b.focusCounts, Actions: b.actionsDone, Failed: b.actionsFailed,
		Wars: b.warsDeclared, CourseProbs: append([]float64(nil), b.courseProbs...),
	}
}

func aiToEvalRecord(ep int, b *aiBot) aiEvalRecord {
	return aiEvalRecord{
		Ep: ep, Win: b.win, Timeout: b.timeout, Kind: b.finalKind, Day: b.finalDay,
		Course: b.courseIdx, CourseProbs: append([]float64(nil), b.courseProbs...),
		FocusCounts: b.focusCounts, Techs: b.techs, Laugh: b.laugh, GDP: b.gdp,
		Partners: b.partners, Tiles: b.tiles, Era: b.era,
		Actions: append([]string(nil), b.actionLog...), Mentor: b.mentorDone,
		Reward: b.totalReward, Failed: b.actionsFailed,
	}
}

func aiEnvInt(name string, def int) int {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func aiEnvFloat(name string, def float64) float64 {
	if v := strings.TrimSpace(os.Getenv(name)); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

// TestAILearnPlaytest — обучение нейросети-ученика с отчётами на заходах
// 1, 10, 20, … (ECOSIM_AI_TRAIN=1).
func TestAILearnPlaytest(t *testing.T) {
	if os.Getenv("ECOSIM_AI_TRAIN") == "" {
		t.Skip("set ECOSIM_AI_TRAIN=1 to train the neural learner")
	}
	episodes := aiEnvInt("ECOSIM_AI_EPISODES", 100)
	days := aiEnvInt("ECOSIM_AI_DAYS", 900)
	everyDays := aiEnvInt("ECOSIM_AI_EVERY", 1)
	if everyDays < 1 {
		everyDays = 1
	}
	worldSeed := int64(aiEnvInt("ECOSIM_AI_SEED", 42))
	netSeed := int64(aiEnvInt("ECOSIM_AI_NETSEED", 7))
	pick := aiEnvInt("ECOSIM_AI_PICK", 0)
	batch := aiEnvInt("ECOSIM_AI_BATCH", 1)
	if batch < 1 {
		batch = 1
	}
	every := aiEnvInt("ECOSIM_AI_REPORT_EVERY", 10)
	lr := aiEnvFloat("ECOSIM_AI_LR", 0.005)
	courseLR := aiEnvFloat("ECOSIM_AI_COURSE_LR", 0.015)
	gamma := aiEnvFloat("ECOSIM_AI_GAMMA", 0.995)
	lambda := aiEnvFloat("ECOSIM_AI_LAMBDA", 0.95)
	beta0 := aiEnvFloat("ECOSIM_AI_BETA", 0.02)
	beta1 := aiEnvFloat("ECOSIM_AI_BETA_END", 0.008)
	cV := aiEnvFloat("ECOSIM_AI_CV", 0.5)
	clip := aiEnvFloat("ECOSIM_AI_CLIP", 5.0)
	courseBoost := aiEnvFloat("ECOSIM_AI_COURSE_BOOST", 1.0)
	outDir := os.Getenv("ECOSIM_AI_OUT")
	if outDir == "" {
		outDir = filepath.Join("..", "..", "reports", "ai")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}

	aiRew.tech = aiEnvFloat("ECOSIM_AI_W_TECH", aiRew.tech)
	aiRew.laugh = aiEnvFloat("ECOSIM_AI_W_LAUGH", aiRew.laugh)
	aiRew.gdp = aiEnvFloat("ECOSIM_AI_W_GDP", aiRew.gdp)
	aiRew.partner = aiEnvFloat("ECOSIM_AI_W_PARTNER", aiRew.partner)
	aiRew.ally = aiEnvFloat("ECOSIM_AI_W_ALLY", aiRew.ally)
	aiRew.law = aiEnvFloat("ECOSIM_AI_W_LAW", aiRew.law)
	aiRew.tile = aiEnvFloat("ECOSIM_AI_W_TILE", aiRew.tile)
	aiRew.stage = aiEnvFloat("ECOSIM_AI_W_STAGE", aiRew.stage)
	aiRew.tribe = aiEnvFloat("ECOSIM_AI_W_TRIBE", aiRew.tribe)
	aiRew.idleCost = aiEnvFloat("ECOSIM_AI_W_IDLE", aiRew.idleCost)

	rng := rand.New(rand.NewSource(netSeed))
	net := newAINet(aiFeatureCount, aiHidden, aiFocusCount, len(aiCourseKeys), rng)

	cfg := aiTrainConfig{
		Episodes: episodes, Days: days, WorldSeed: worldSeed, NetSeed: netSeed, Pick: pick,
		Batch: batch, Every: every, EveryDays: everyDays, LR: lr, CourseLR: courseLR, Gamma: gamma, Lambda: lambda, Beta0: beta0, Beta1: beta1,
		CV: cV, Clip: clip, CourseBoost: courseBoost, OutDir: outDir,
	}
	aiWriteMethodDoc(cfg, net)

	records := make([]aiEpisodeRecord, 0, episodes)
	evals := make([]aiEvalRecord, 0)
	firsts := map[string]string{}
	noteFirst := func(key, text string) {
		if _, ok := firsts[key]; !ok {
			firsts[key] = text
		}
	}

	checkpoints := map[int]bool{1: true}
	for e := every; e <= episodes; e += every {
		checkpoints[e] = true
	}
	if !checkpoints[episodes] {
		checkpoints[episodes] = true
	}

	base0, var0 := 0.0, 1.0
	bestWinDay := 0
	ep := 1
	trainStart := nowFunc()
	for ep <= episodes {
		bs := batch
		if ep+bs-1 > episodes {
			bs = episodes - ep + 1
		}
		bots := make([]*aiBot, bs)
		var wg sync.WaitGroup
		// Эпизоды батча идут параллельно; сеть во время сбора траекторий
		// только читается. После wg.Wait() градиенты применяются по очереди
		// (каждый эпизод — свой шаг Adam), так что число обновлений равно
		// числу эпизодов, а не числу батчей.
		for i := 0; i < bs; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				r := rand.New(rand.NewSource(netSeed*100003 + int64(ep*137+i*17+1)))
				bot := &aiBot{net: net, rng: r, greedy: false, seed: worldSeed, pick: pick, days: days, every: everyDays}
				bot.run()
				bots[i] = bot
			}(i)
		}
		wg.Wait()
		retSum, devSqSum := 0.0, 0.0
		rets0 := make([]float64, bs)
		for i, bot := range bots {
			if bot.err != nil {
				t.Fatalf("episode %d: %v", ep+i, bot.err)
			}
			rets0[i] = aiEpisodeReturn(bot.steps, gamma)
			retSum += rets0[i]
			devSqSum += (rets0[i] - base0) * (rets0[i] - base0)
		}
		meanRet := retSum / float64(bs)
		// Курс — контекстный бандит. Если в батче несколько партий, преимущество
		// центрируем по батчу (разница «лучше/хуже среднего по батчу»); для
		// батча из одной партии — по скользящим EMA среднего и разброса.
		baseForAdv, scaleForAdv := meanRet, 0.0
		if bs >= 2 {
			v := 0.0
			for _, r := range rets0 {
				v += (r - meanRet) * (r - meanRet)
			}
			scaleForAdv = math.Sqrt(v/float64(bs)) + 1e-3
		} else {
			baseForAdv = base0
			scaleForAdv = math.Sqrt(var0) + 1e-3
		}
		for i, bot := range bots {
			adv := (rets0[i] - baseForAdv) / scaleForAdv
			if adv > 10 {
				adv = 10
			} else if adv < -10 {
				adv = -10
			}
			bot.ret0 = rets0[i]
			bot.courseAdv = adv
			e := ep + i
			betaE := beta0 + (beta1-beta0)*float64(e-1)/math.Max(1, float64(episodes-1))
			g := aiComputeGrad(net, bot.steps, gamma, lambda, betaE, cV, adv, courseBoost)
			net.adamStep(g, lr, clip, courseLR)
		}
		base0 = 0.9*base0 + 0.1*meanRet
		var0 = 0.9*var0 + 0.1*devSqSum/float64(bs)
		if os.Getenv("ECOSIM_AI_DEBUG") != "" {
			x0 := bots[0].steps[0].x
			_, _, lc, val0 := net.forward(x0)
			p := aiMaskedSoftmax(lc, nil)
			t.Logf("  [debug ep %d] course probs: laugh=%.2f science=%.2f diplo=%.2f mil=%.2f ind=%.2f V0=%.2f ret0=%.2f adv=%.2f base=%.2f std=%.2f", ep, p[0], p[1], p[2], p[3], p[4], val0, bots[0].ret0, bots[0].courseAdv, base0, math.Sqrt(var0))
		}

		for i, bot := range bots {
			e := ep + i
			rec := aiToEpisodeRecord(e, bot)
			records = append(records, rec)
			// Первые открытия: победы, новые пути, рекорды скорости.
			if rec.Win {
				noteFirst("win", fmt.Sprintf("заход %d (день %d): первая победа — курс «%s», путь «%s»", e, rec.Day, aiCourseTitles[rec.Course], rec.Kind))
				noteFirst("win:"+rec.Kind, fmt.Sprintf("заход %d: впервые победа путём «%s» (день %d, курс «%s»)", e, rec.Kind, rec.Day, aiCourseTitles[rec.Course]))
				noteFirst("course:"+strconv.Itoa(rec.Course), fmt.Sprintf("заход %d: впервые победа с курсом «%s» (день %d, путь «%s»)", e, aiCourseTitles[rec.Course], rec.Day, rec.Kind))
				if bestWinDay == 0 || rec.Day < bestWinDay {
					bestWinDay = rec.Day
					noteFirst("record:"+strconv.Itoa(rec.Day), fmt.Sprintf("заход %d: рекорд скорости — победа на %d-й день (курс «%s»)", e, rec.Day, aiCourseTitles[rec.Course]))
				}
			}
			t.Logf("ep %3d | reward %7.2f | win=%-5v %-10s day %3d | course %-20s | tech %2d laugh %4.0f gdp %7.0f | focus %v",
				e, rec.Reward, rec.Win, rec.Kind, rec.Day, aiCourseTitles[rec.Course], rec.Techs, rec.Laugh, rec.GDP, rec.FocusCounts)
		}

		// Контрольные точки: жадная проверка (без случайности) и отчёт.
		for i := range bots {
			e := ep + i
			if !checkpoints[e] {
				continue
			}
			ev := &aiBot{net: net, rng: rand.New(rand.NewSource(1)), greedy: true, seed: worldSeed, pick: pick, days: days, every: everyDays}
			ev.run()
			evRec := aiToEvalRecord(e, ev)
			evals = append(evals, evRec)
			t.Logf("CHECKPOINT %3d | greedy eval: win=%v kind=%s day=%d course=%s focus=%v", e, evRec.Win, evRec.Kind, evRec.Day, aiCourseTitles[evRec.Course], evRec.FocusCounts)
			aiWriteCheckpointReport(outDir, e, cfg, records, evals, net, firsts)
		}
		ep += bs
	}

	aiWriteFinalReport(outDir, cfg, records, evals, net, firsts)
	aiWriteTrainingCSV(outDir, records, evals)
	aiWriteWeights(outDir, net)
	t.Logf("AI training done: %d episodes in %s; reports in %s", episodes, nowFunc().Sub(trainStart).Round(1e9), outDir)
}
