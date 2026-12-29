package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ============================================================================
// «Нейросеть-ветеран»: игрок, который хорошо знает базу жанра (экономика,
// наука, армия, дипломатия, эпохи, порядок, экспансия), но не знает тонкостей
// конкретно нашей игры.
//
// Чего ветеран НЕ знает и чего не делает:
//   - не читает подсказки наставника и рекомендации советника (в «Науке» сам
//     выбирает технологию в видимом древе; баннер советника нажимает только
//     если в древе вообще ничего доступного не осталось — это единственное
//     место, где вообще показывается «Паровой двигатель»);
//   - не знает точных порогов победы и «оптимальных» порядков сборки, не
//     строит «Угольную копь» по подсказке (ставит в столице первую доступную
//     постройку из списка — как обычный игрок, который тыкает сверху вниз);
//   - не спамит племена, не знает, какая мутация что открывает, и не видит
//     чужих планов ИИ.
//
// Что он умеет (база):
//   - держать науку занятой, двигать эпохи, строить при деньгах, держать
//     войско не слабее соседей, заводить друзей и союзы, устраивать
//     праздники при достатке, принимать законы, расширяться в слабые племена.
//
// Решения о макро-действии («фокусе») каждый день принимает нейросеть:
// признаки общего состояния (21) → скрытый слой (24, tanh) → 9 фокусов.
// Сеть не обучается с подкреплением на наших правилах — она подражает
// «учителю базы» (набор общих принципов жанра), собранному на демо-партиях;
// точность подражания на отложенных состояниях печатается в отчёте.
// «Тело» (какую именно технологию/постройку/закон нажать) — обычные игровые
// действия через те же команды, что у живого игрока (headless).
//
// Запуск:
//
//	$env:ECOSIM_VETERAN_PLAYTEST='1'; go test ./cmd/desktop -run TestVeteranHeadlessPlaytest -v -timeout 30m
//
// Переменные: ECOSIM_VETERAN_DAYS (900), ECOSIM_VETERAN_PICK (0),
// ECOSIM_VETERAN_SEED (42), ECOSIM_VETERAN_COURSES
// (laugh,science,diplomacy,military,industrial), ECOSIM_VETERAN_OUT
// (по умолчанию reports/veteran в корне репозитория).
// ============================================================================

// Признаки состояния ветерана — только общие категории жанра.
const (
	vfDay        = iota // день / горизонт
	vfEra               // ранг эпохи / 5
	vfTreasury          // казна / 2000 (0..2)
	vfBroke             // в казне пусто (< 80) — 0/1
	vfGDP               // ВВП / ВВП лидера (0..1)
	vfIdle              // наука простаивает — 0/1
	vfTechs             // технологии / 100 (0..2)
	vfLaugh             // смех / 3000 (0..2)
	vfAllies            // союзы / 12 (0..1)
	vfWar               // идёт война — 0/1
	vfArmy              // своя армия / (сильнейший сосед + 50) (0..3)
	vfTiles             // гексы / 50 (0..2)
	vfPop               // население / 50000 (0..2)
	vfEraProg           // прогресс текущей стадии эпохи (0..1)
	vfStages            // пройдено стадий / 15 (0..1)
	vfLaws              // активные законы / 8 (0..1)
	vfBuildings         // 0.37: постройки / (6 + 2×эпоха) (0..1)
	vfCityMood          // 0.37: минимальная верность города / 100 (1 без городов)
	vfStress            // 0.37: полки без снабжения или мятеж в городе — 0/1
	vfCourseBase        // 19..23 — one-hot выбранного курса
)

const (
	vetBaseFeatures = vfCourseBase
	vetFeatureCount = vfCourseBase + 5
	vetHidden       = 96
)

// vetSnap — общий снимок состояния для признаков и отчёта.
type vetSnap struct {
	treasury, gdp, leaderGDP float64
	armyTotal, maxOtherArmy  float64
	techCount, tileCount     int
	allianceCount, lawCount  int
	stagesCount              int
	laugh                    float64
	buildings                int // 0.37: построек на своих гексах
	cityCount                int
	cityLoyaltyMin           float64
	rebelCities              int
	unsupplied               bool
	overthrowDays            int
	eraProg                  float64 // 0..1 до следующей стадии (1 — стадия последняя)
	stageNow                 int     // 0..3 текущая стадия
	stageNeed, stageHave     int     // очки до следующей стадии (для отчёта)
}

func (v *veteranBot) snap(st State) vetSnap {
	app := v.app
	var s vetSnap
	app.mu.Lock()
	defer app.mu.Unlock()
	e := app.game.Engine
	c := e.Countries[v.pid]
	if c == nil || e.World == nil {
		return s
	}
	s.treasury = c.Treasury
	s.gdp = c.GDP
	s.laugh = c.LaughPoints
	s.techCount = len(c.Techs)
	s.tileCount = e.MilitaryTilesFor(c.ID)
	s.allianceCount = e.DiplomaticAlliesCount(c.ID)
	s.lawCount = len(c.Laws)
	s.stagesCount = c.StoneStage + c.BronzeStage + c.AntiquityStage + c.MedievalStage + c.EarlyModernStage + c.IndustrialStage
	s.leaderGDP = c.GDP
	s.armyTotal = e.TotalArmyStrength(c.ID)
	s.unsupplied = c.ArmyUnsupplied > 0
	s.overthrowDays = c.OverthrowDays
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
	for _, id := range e.CountryIDs() {
		o := e.Countries[id]
		if o == nil || id == c.ID {
			continue
		}
		if o.GDP > s.leaderGDP {
			s.leaderGDP = o.GDP
		}
		if a := e.TotalArmyStrength(id); a > s.maxOtherArmy {
			s.maxOtherArmy = a
		}
	}
	// Прогресс стадии текущей эпохи — как его видит игрок в окне эпохи.
	setProg := func(stage int, have, need int) {
		s.stageNow = stage
		s.stageHave, s.stageNeed = have, need
		if stage >= 3 || need <= 0 {
			s.eraProg = 1
			return
		}
		s.eraProg = math.Min(1, float64(have)/float64(need))
	}
	switch c.Era {
	case simulation.EraStone:
		setProg(c.StoneStage, e.StoneProgress(c), simulation.StoneStageThreshold(c.StoneStage+1))
	case simulation.EraBronze:
		setProg(c.BronzeStage, e.BronzeProgress(c), simulation.BronzeStageThreshold(c.BronzeStage+1))
	case simulation.EraAntiquity:
		setProg(c.AntiquityStage, e.AntiquityProgress(c), simulation.AntiquityStageThreshold(c.AntiquityStage+1))
	case simulation.EraMedieval:
		setProg(c.MedievalStage, e.MedievalProgress(c), simulation.MedievalStageThreshold(c.MedievalStage+1))
	case simulation.EraEarlyModern:
		setProg(c.EarlyModernStage, e.EarlyModernProgress(c), simulation.EarlyModernStageThreshold(c.EarlyModernStage+1))
	case simulation.EraIndustrial:
		setProg(c.IndustrialStage, e.IndustrialProgress(c), simulation.IndustrialStageThreshold(c.IndustrialStage+1))
	}
	return s
}

// features — вход сети ветерана: 16 общих признаков + one-hot курса.
func (v *veteranBot) features(st State) []float64 {
	s := v.snap(st)
	f := make([]float64, vetFeatureCount)
	f[vfDay] = float64(v.day) / float64(v.days)
	f[vfEra] = float64(aiEraRank(st.EraKey)) / 5.0
	f[vfTreasury] = math.Min(3, math.Max(0, s.treasury/2000))
	if s.treasury < 80 {
		f[vfBroke] = 1
	}
	if s.leaderGDP > 0 {
		f[vfGDP] = math.Min(1, s.gdp/s.leaderGDP)
	}
	if st.Research.Idle {
		f[vfIdle] = 1
	}
	f[vfTechs] = math.Min(3, float64(s.techCount)/100.0)
	f[vfLaugh] = math.Min(3, s.laugh/3000.0)
	f[vfAllies] = math.Min(1, float64(s.allianceCount)/12.0)
	if st.Stats.WarCount > 0 {
		f[vfWar] = 1
	}
	f[vfArmy] = math.Min(4, s.armyTotal/(s.maxOtherArmy+50))
	f[vfTiles] = math.Min(3, float64(s.tileCount)/50.0)
	f[vfPop] = math.Min(3, float64(st.Stats.Population)/50000.0)
	f[vfEraProg] = math.Min(1, s.eraProg)
	f[vfStages] = math.Min(1, float64(s.stagesCount)/15.0)
	f[vfLaws] = math.Min(1, float64(s.lawCount)/8.0)
	// 0.37: основы любой экономики — постройки, довольные города, сытые полки.
	targetBuildings := 6 + 2*int(math.Round(f[vfEra]*5))
	f[vfBuildings] = math.Min(1, float64(s.buildings)/float64(targetBuildings))
	if s.cityCount > 0 {
		f[vfCityMood] = math.Max(0, math.Min(1, s.cityLoyaltyMin/100.0))
	} else {
		f[vfCityMood] = 1
	}
	if s.unsupplied || s.rebelCities > 0 || s.overthrowDays > 0 {
		f[vfStress] = 1
	}
	if v.courseIdx >= 0 && v.courseIdx < 5 {
		f[vfCourseBase+v.courseIdx] = 1
	}
	return f
}

// veteranTeacherScore — «учитель базы»: общие принципы стратегий, без знания
// тонкостей нашей игры. Возвращает условную полезность фокуса по признакам.
func veteranTeacherScore(focus int, x []float64, courseIdx int) float64 {
	era := x[vfEra] * 5
	treasury := x[vfTreasury] // 0..2 (2 = 4000+)
	broke := x[vfBroke] > 0.5
	gdp := x[vfGDP]
	laugh := x[vfLaugh]
	allies := x[vfAllies] * 12
	war := x[vfWar] > 0.5
	army := x[vfArmy]
	tiles := x[vfTiles] * 50
	eraProg := x[vfEraProg]
	laws := x[vfLaws] * 8
	score := 0.1
	switch focus {
	case aiFocusResearch:
		// Наука не должна простаивать — базовое правило любого стратега.
		score = 3.8 + 0.6*(1-era/5)
		if x[vfIdle] > 0.5 {
			// Простаивающая наука — всегда приоритет №1.
			score += 2.0
		}
		if courseIdx == 1 {
			score += 0.6
		}
		if war {
			score -= 0.5
		}
	case aiFocusEra:
		// Двигаться по эпохам: окна эпох — очевидная кнопка «вперёд».
		score = 2.5
		if era < 1 {
			score += 0.3
		}
		if eraProg > 0.6 {
			score += 0.4
		}
		if courseIdx == 4 {
			score += 0.4
		}
		if treasury > 0.4 {
			score += 0.2
		}
		if broke {
			score -= 1.6
		}
		if war {
			score -= 0.4
		}
	case aiFocusBuild:
		// Вкладываться в стройку, когда есть деньги; особенно если отстаём.
		score = 2.0
		if treasury > 0.2 {
			score += 0.5
		}
		if treasury > 0.4 {
			score += 0.5
		}
		if gdp < 0.8 {
			score += 0.9
		}
		if courseIdx == 4 {
			score += 1.2
		}
		// 0.37: пока построек мало, стройка — базовая логика любой экономики;
		// голодные полки и мятежные города тем более требуют тыла. При пустой
		// казне стройка не манит: сначала надо поправить финансы.
		if !broke && treasury > 0.15 {
			if b := x[vfBuildings]; b < 1 {
				score += 1.6 * (1 - b)
			}
			if x[vfStress] > 0.5 {
				score += 1.2
			}
		}
		if broke {
			score -= 2.0
		}
		if war {
			score -= 0.3
		}
	case aiFocusArmy:
		// Войско не слабее соседей; на войне — в первую очередь.
		score = 1.5
		if war {
			score += 2.5
		}
		if army < 0.8 {
			score += 1.4
		} else if army < 1.0 {
			score += 0.7
		}
		if courseIdx == 3 {
			score += 1.3
		}
		if treasury < 0.12 {
			score -= 1.2
		}
		if era < 1 && !war {
			score -= 0.5
		}
	case aiFocusDiplomacy:
		// Дружба и союзы: чем меньше друзей, тем полезнее.
		score = 1.4
		if allies < 1 {
			score += 0.8
		}
		if courseIdx == 2 {
			score += 1.8
		}
		if treasury < 0.12 {
			score -= 1.2
		}
		if war {
			score -= 0.8
		}
		if era < 1 {
			score -= 0.3
		}
	case aiFocusFestival:
		// Праздники — когда казна с запасом.
		score = 1.3
		if treasury > 0.3 {
			score += 0.8
		} else if treasury > 0.15 {
			score += 0.4
		} else {
			score -= 1.8
		}
		if courseIdx == 0 {
			score += 1.6
		}
		if laugh < 0.3 {
			score += 0.3
		}
	case aiFocusLaw:
		// Законы и порядок: пара первых законов, потом по настроению.
		score = 1.7
		if laws < 1 {
			score += 1.2
		} else if laws < 2 {
			score += 0.6
		}
		if era >= 2 && laws < 4 {
			score += 0.3
		}
		if treasury > 0.18 {
			score += 0.4
		} else if broke {
			score -= 3.0
		} else {
			score -= 1.0
		}
	case aiFocusTribe:
		// Экспансия: занять слабое племя рядом или принять под руку.
		score = 1.6
		if tiles < 5 {
			score += 0.8
		}
		if courseIdx == 3 {
			score += 1.5
		}
		if army > 1.2 {
			score += 0.5
		}
		if war {
			score -= 0.4
		}
	case aiFocusWait:
		score = 0.1
	}
	return score
}

// veteranTeacherPick — выбор учителя среди доступных вариантов.
func veteranTeacherPick(x []float64, opts []aiOption, courseIdx int) int {
	best, bestScore := 0, math.Inf(-1)
	for i, o := range opts {
		s := veteranTeacherScore(o.focus, x, courseIdx)
		if s > bestScore+1e-12 {
			best, bestScore = i, s
		}
	}
	return best
}

// ---------- «Тело» ветерана: общие игровые действия без тонкостей ----------

// planResearchVeteran: сам выбирает технологию в видимом древе «Науки» —
// сначала доступная веха, открывающая новую эпоху, затем самая дешёвая
// доступная веха, затем самая дешёвая доступная ветвь. Баннер «советник
// рекомендует» нажимает только если в древе вообще ничего доступного нет
// (именно там показывается «Паровой двигатель»).
func (v *veteranBot) planResearchVeteran(st State) (aiOption, bool) {
	if !st.Research.Idle {
		return aiOption{}, false
	}
	app := v.app
	sv := app.GetScience()
	var pick *TechNode
	for i := range sv.Anchors {
		a := &sv.Anchors[i]
		if a.State == "available" && a.SetsEra != "" {
			pick = a
			break
		}
	}
	for i := range sv.Anchors {
		if pick != nil {
			break
		}
		a := &sv.Anchors[i]
		if a.State != "available" || a.IsMutation {
			continue
		}
		if pick == nil || a.Cost < pick.Cost {
			pick = a
		}
	}
	if pick == nil {
		for _, br := range sv.Branches {
			for i := range br.Stages {
				s := &br.Stages[i]
				if s.State != "available" {
					continue
				}
				if pick == nil || s.Cost < pick.Cost {
					pick = s
				}
			}
		}
	}
	if pick == nil && sv.Recommended != nil && sv.Recommended.State == "available" {
		pick = sv.Recommended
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

// planBuildVeteran (0.37): как обычный игрок, ветеран ставит первую доступную
// постройку на любом своём гексе и любой свободной площадке (без подсказок
// наставника/советника; при голодных полках — сначала мастерские снабжения,
// затем угольная копь под «Доменные лёгкие», затем первые доступные карточки
// и улучшения при запасе казны).
func (v *veteranBot) planBuildVeteran() (aiOption, bool) {
	cands := botBuildCandidates(v.app, v.pid, v.capQ, v.capR, 50, true)
	if len(cands) == 0 {
		return aiOption{}, false
	}
	cand := cands[0]
	return aiOption{focus: aiFocusBuild, desc: "стройка: «" + cand.Card.Name + "» на (" + itoa(cand.Q) + "; " + itoa(cand.R) + ")", run: func() (string, bool) {
		res := botQueueCandidate(v.app, cand)
		return "стройка: «" + cand.Card.Name + "»", res.OK
	}}, true
}

// buildOptions — доступные сейчас общие действия ветерана.
func (v *veteranBot) buildOptions(st State) []aiOption {
	b := v.aiBot
	opts := make([]aiOption, 0, aiFocusCount)
	if o, ok := v.planResearchVeteran(st); ok {
		opts = append(opts, o)
	}
	if !v.neglect {
		if o, ok := v.planBuildVeteran(); ok {
			opts = append(opts, o)
		}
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

// ---------- Нейросеть ветерана: обучение подражанием учителю базы ----------

// vetExample — один пример «состояние → доступные фокусы → выбор учителя».
type vetExample struct {
	x      []float64
	mask   []bool
	target int // индекс фокуса
}

// veteranTrainStep — один шаг Adam по кросс-энтропии на маскированном softmax.
func veteranTrainStep(net *aiNet, ex vetExample, lr, clip float64) float64 {
	h, lf, _, _ := net.forward(ex.x)
	probs := aiMaskedSoftmax(lf, ex.mask)
	loss := -math.Log(math.Max(probs[ex.target], 1e-12))
	g := make([]float64, len(net.params))
	dh := make([]float64, net.hid)
	for i := 0; i < net.nFocus; i++ {
		dl := probs[i]
		if i == ex.target {
			dl -= 1
		}
		if dl == 0 {
			continue
		}
		g[net.oBF+i] += dl
		grow := g[net.oWF+i*net.hid : net.oWF+(i+1)*net.hid]
		wrow := net.params[net.oWF+i*net.hid : net.oWF+(i+1)*net.hid]
		for j := 0; j < net.hid; j++ {
			grow[j] += dl * h[j]
			dh[j] += dl * wrow[j]
		}
	}
	for j := 0; j < net.hid; j++ {
		dz := dh[j] * (1 - h[j]*h[j])
		g[net.oB1+j] += dz
		grow := g[net.oW1+j*net.in : net.oW1+(j+1)*net.in]
		for k := 0; k < net.in; k++ {
			grow[k] += dz * ex.x[k]
		}
	}
	net.adamStep(g, lr, clip, lr)
	return loss
}

func veteranAccuracy(net *aiNet, exs []vetExample) float64 {
	if len(exs) == 0 {
		return 0
	}
	ok := 0
	for _, ex := range exs {
		_, lf, _, _ := net.forward(ex.x)
		if aiArgmax(aiMaskedSoftmax(lf, ex.mask)) == ex.target {
			ok++
		}
	}
	return float64(ok) / float64(len(exs))
}

// ---------- Прогон ветерана ----------

type vetDemo struct {
	seed   int64
	pick   int
	course string
	days   int
}

type veteranBot struct {
	*aiBot
	net       *aiNet
	seed      int64
	pick      int
	days      int
	teacher   bool // решения принимает учитель (сбор демонстраций), а не сеть
	neglect   bool // 0.37: контрольный «бездельник» — без стройки и бытовых рефлексов
	collect   bool
	examples  []vetExample
	ignoreNet bool

	// наблюдения
	focusCounts          [aiFocusCount]int
	waitChosen, onlyWait int
	idleScience          int
	researchDays         int
	brokeDays            int
	minTreasury          float64
	agree, decisions     int
	daysUnsupplied       int // 0.36: дней, когда полки сидели без снабжения
	daysCityDeficit      int // 0.36: дней, когда городам не хватало обязательных товаров
	daysRiot             int // 0.37: дней с мятежными городами
	daysOverthrow        int // 0.37: дней «Смутного времени»
	maxBuildings         int // 0.37: максимум построек за партию
	eraDay               map[string]int
	eraTimeline          []string
	stageNotes           []string
	stallNotes           []string
	diary                []string
	lastEra              string
	eraStartDay          int
	prevStages           [6]int
	stallReported        map[string]bool
	peaks                map[string]float64

	win        bool
	timeout    bool
	goView     *GameOverView
	finalDay   int
	finalState State
	goals      []GoalView
	err        error
}

func newVeteranBot(net *aiNet, seed int64, pick int, courseKey string, days int) *veteranBot {
	idx := 0
	for i, k := range aiCourseKeys {
		if k == courseKey {
			idx = i
		}
	}
	return &veteranBot{
		net: net, seed: seed, pick: pick, days: days,
		eraDay:        map[string]int{},
		stallReported: map[string]bool{},
		peaks:         map[string]float64{},
		minTreasury:   math.Inf(1),
		aiBot: &aiBot{
			course: courseKey, courseIdx: idx, courseTitle: aiCourseTitles[idx], days: days,
		},
	}
}

// decide — один день решений: собрать доступные фокусы, прогнать сеть (или
// учителя в демо-режиме), выполнить выбранное действие.
func (v *veteranBot) decide(st State) {
	opts := v.buildOptions(st)
	mask := make([]bool, aiFocusCount)
	for _, o := range opts {
		mask[o.focus] = true
	}
	x := v.features(st)
	teacherIdx := veteranTeacherPick(x, opts, v.courseIdx)
	chosenIdx := teacherIdx
	if !v.teacher {
		_, lf, _, _ := v.net.forward(x)
		probs := aiMaskedSoftmax(lf, mask)
		a := aiArgmax(probs)
		chosenIdx = len(opts) - 1
		for i, o := range opts {
			if o.focus == a {
				chosenIdx = i
				break
			}
		}
		v.decisions++
		if opts[chosenIdx].focus == opts[teacherIdx].focus {
			v.agree++
		}
	}
	chosen := opts[chosenIdx]
	v.focusCounts[chosen.focus]++
	if chosen.focus == aiFocusResearch {
		v.researchDays++
	}
	if chosen.focus == aiFocusWait {
		v.waitChosen++
	}
	if len(opts) == 1 {
		v.onlyWait++
	}
	if st.Research.Idle && !mask[aiFocusResearch] {
		v.idleScience++
	}
	if v.collect {
		v.examples = append(v.examples, vetExample{x: x, mask: mask, target: chosen.focus})
	}
	if chosen.run != nil {
		if _, ok := chosen.run(); ok {
			v.actionsDone++
			if chosen.focus == aiFocusBuild && !v.neglect {
				// 0.37: «Стройка» — занимаем все свободные площадки страны.
				for _, m := range botFillSites(v.app, v.pid, v.capQ, v.capR, 50, "") {
					v.actionsDone++
					v.diary = append(v.diary, fmt.Sprintf("- день %d: %s — стройка: %s", v.day, aiFocusNames[aiFocusBuild], m))
				}
			}
		} else {
			v.actionsFailed++
		}
	}
	v.diary = append(v.diary, fmt.Sprintf("- день %d: %s — %s", v.day, aiFocusNames[chosen.focus], chosen.desc))
}

// track — слежение за эпохами, стадиями и «заторами» (раз в день после тика).
func (v *veteranBot) track(st State) {
	app := v.app
	if st.EraKey != v.lastEra {
		title := st.Era
		v.eraDay[st.EraKey] = v.day
		v.eraTimeline = append(v.eraTimeline, fmt.Sprintf("- день %d: наступила эпоха «%s» (технологий %d, казна %.0f, смех %.0f)", v.day, title, techCountOf(app, v.pid), st.Stats.Treasury, st.Stats.Laugh))
		v.lastEra = st.EraKey
		v.eraStartDay = v.day
	}
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[v.pid]
	var stages [6]int
	unsupplied, cityDeficit, hasRiot, hasOverthrow := false, false, false, false
	buildings := 0
	if c != nil {
		stages = [6]int{c.StoneStage, c.BronzeStage, c.AntiquityStage, c.MedievalStage, c.EarlyModernStage, c.IndustrialStage}
		unsupplied = c.ArmyUnsupplied > 0
		cityDeficit = c.CityNeedsDeficit > 0
		hasOverthrow = c.OverthrowDays > 0
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if tile == nil {
				continue
			}
			buildings += len(tile.Buildings)
			if tile.CityRebelStage > 0 {
				hasRiot = true
			}
		}
	}
	app.mu.Unlock()
	if unsupplied {
		v.daysUnsupplied++
	}
	if cityDeficit {
		v.daysCityDeficit++
	}
	if hasRiot {
		v.daysRiot++
	}
	if hasOverthrow {
		v.daysOverthrow++
	}
	if buildings > v.maxBuildings {
		v.maxBuildings = buildings
	}
	eras := []simulation.Era{simulation.EraStone, simulation.EraBronze, simulation.EraAntiquity, simulation.EraMedieval, simulation.EraEarlyModern, simulation.EraIndustrial}
	for i := range stages {
		if stages[i] > v.prevStages[i] {
			v.stageNotes = append(v.stageNotes, fmt.Sprintf("- день %d: %s — стадия «%s»", v.day, eras[i].String(), vetStageTitle(eras[i], stages[i])))
		}
		v.prevStages[i] = stages[i]
	}
	// «Затор»: эпоха идёт уже 140 дней, а следующая не наступает — ветеран
	// смотрит, что пишет игра про технологию-вектор следующей эпохи.
	if !v.stallReported[st.EraKey] && v.day-v.eraStartDay == 140 && st.EraKey != "industrial" {
		v.stallReported[st.EraKey] = true
		if note := v.stallDiagnosis(st); note != "" {
			v.stallNotes = append(v.stallNotes, fmt.Sprintf("- день %d: эпоха «%s» идёт уже 140 дней; %s", v.day, st.Era, note))
		}
	}
	if st.Stats.Treasury < v.minTreasury {
		v.minTreasury = st.Stats.Treasury
	}
	if st.Stats.Treasury < 30 {
		v.brokeDays++
	}
	s := v.snap(st)
	if s.laugh > v.peaks["laugh"] {
		v.peaks["laugh"] = s.laugh
	}
	if s.gdp > v.peaks["gdp"] {
		v.peaks["gdp"] = s.gdp
	}
	if float64(s.techCount) > v.peaks["techs"] {
		v.peaks["techs"] = float64(s.techCount)
	}
	if float64(s.allianceCount) > v.peaks["allies"] {
		v.peaks["allies"] = float64(s.allianceCount)
	}
	if float64(s.tileCount) > v.peaks["tiles"] {
		v.peaks["tiles"] = float64(s.tileCount)
	}
}

func techCountOf(app *App, pid string) int {
	app.mu.Lock()
	defer app.mu.Unlock()
	if app.game == nil || app.game.Engine == nil || app.game.Engine.Countries[pid] == nil {
		return 0
	}
	return len(app.game.Engine.Countries[pid].Techs)
}

func vetStageTitle(era simulation.Era, stage int) string {
	switch era {
	case simulation.EraStone:
		return simulation.StoneStageTitle(stage)
	case simulation.EraBronze:
		return simulation.BronzeStageTitle(stage)
	case simulation.EraAntiquity:
		return simulation.AntiquityStageTitle(stage)
	case simulation.EraMedieval:
		return simulation.MedievalStageTitle(stage)
	case simulation.EraEarlyModern:
		return simulation.EarlyModernStageTitle(stage)
	case simulation.EraIndustrial:
		return simulation.IndustrialStageTitle(stage)
	}
	return ""
}

// stallDiagnosis — что видит игрок, когда эпоха не двигается: технология-
// вектор следующей эпохи, её требования и условия нужной мутации (текстом
// из окна «Наука»), видна ли эта технология в древе.
func (v *veteranBot) stallDiagnosis(st State) string {
	app := v.app
	app.mu.Lock()
	e := app.game.Engine
	c := e.Countries[v.pid]
	if c == nil {
		app.mu.Unlock()
		return ""
	}
	nextEra := ""
	switch c.Era {
	case simulation.EraStone:
		nextEra = "bronze"
	case simulation.EraBronze:
		nextEra = "antiquity"
	case simulation.EraAntiquity:
		nextEra = "medieval"
	case simulation.EraMedieval:
		nextEra = "early_modern"
	case simulation.EraEarlyModern:
		nextEra = "industrial"
	}
	if nextEra == "" {
		app.mu.Unlock()
		return ""
	}
	nextTitle := nextEra
	if er, ok := simulation.ParseEra(nextEra); ok {
		nextTitle = er.String()
	}
	var gateID, gateName string
	for _, tc := range simulation.Technologies() {
		if tc.SetsEra == nextEra {
			gateID, gateName = tc.ID, tc.Name
			break
		}
	}
	gate, _ := simulation.LookupTech(gateID)
	gateAvail := false
	for _, tc := range e.AvailableTechs(v.pid) {
		if tc.ID == gateID {
			gateAvail = true
			break
		}
	}
	blockReason := e.StoneResearchBlocked(c, gate)
	if blockReason == "" {
		blockReason = e.BronzeResearchBlocked(c, gate)
	}
	if blockReason == "" {
		blockReason = e.AntiquityResearchBlocked(c, gate)
	}
	if blockReason == "" {
		blockReason = e.MedievalResearchBlocked(c, gate)
	}
	if blockReason == "" {
		blockReason = e.EarlyModernResearchBlocked(c, gate)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "следующая эпоха «%s» открывается технологией «%s» — ", nextTitle, gateName)
	switch {
	case gateAvail:
		fmt.Fprintf(&sb, "сейчас она ДОСТУПНА для изучения. ")
	case blockReason != "":
		fmt.Fprintf(&sb, "сейчас она закрыта: %s. ", blockReason)
	default:
		fmt.Fprintf(&sb, "сейчас она закрыта (не выполнены требования). ")
	}
	// Требования технологии.
	var reqs []string
	for _, rid := range gate.Requires {
		if tc, ok := simulation.LookupTech(rid); ok {
			if containsStr(c.Techs, rid) {
				reqs = append(reqs, fmt.Sprintf("«%s» — есть", tc.Name))
			} else {
				reqs = append(reqs, fmt.Sprintf("«%s» — нет", tc.Name))
			}
		}
	}
	for _, mid := range gate.RequiresMutations {
		m, ok := simulation.LookupMutation(mid)
		if !ok {
			continue
		}
		has := containsStr(c.Mutations, mid)
		line := fmt.Sprintf("мутация «%s» — %s", m.Name, map[bool]string{true: "есть", false: "нет"}[has])
		// Что нужно для мутации — текст, который показывает окно «Наука».
		line += fmt.Sprintf(" (условия: %s; сейчас: ", simulation.DescribeMutationConditions(m))
		var parts []string
		for _, rid := range m.Requires.Techs {
			if tc, ok := simulation.LookupTech(rid); ok {
				parts = append(parts, fmt.Sprintf("технология «%s» %s", tc.Name, map[bool]string{true: "есть", false: "нет"}[containsStr(c.Techs, rid)]))
			}
		}
		for _, bid := range m.Requires.Buildings {
			n := 0
			for _, t := range e.World.Tiles {
				if t.Owner != c.ID {
					continue
				}
				for _, have := range t.Buildings {
					if have == bid || strings.HasPrefix(have, bid+"_") {
						n++
					}
				}
			}
			name := bid
			if b, ok := simulation.LookupBuilding(bid); ok {
				name = b.Name
			}
			if n > 0 {
				parts = append(parts, fmt.Sprintf("постройка «%s» — есть", name))
			} else {
				parts = append(parts, fmt.Sprintf("постройка «%s» — НЕТ", name))
			}
		}
		for key, amount := range m.Requires.Resources {
			have := 0.0
			if r, ok := c.Resources[key]; ok {
				have = r.Quantity
			}
			if have+1e-9 >= amount {
				parts = append(parts, fmt.Sprintf("%s %.0f/%.0f — есть", key, have, amount))
			} else {
				parts = append(parts, fmt.Sprintf("%s %.0f/%.0f — не хватает", key, have, amount))
			}
		}
		line += strings.Join(parts, ", ") + ")"
		reqs = append(reqs, line)
	}
	if len(reqs) > 0 {
		fmt.Fprintf(&sb, "Требования: %s. ", strings.Join(reqs, "; "))
	}
	app.mu.Unlock()
	// Видна ли технология-вектор в окне «Наука» (в древе или только баннером).
	sv := app.GetScience()
	visibleTree := false
	for _, a := range sv.Anchors {
		if a.ID == gateID {
			visibleTree = true
		}
	}
	for _, br := range sv.Branches {
		for _, s := range br.Stages {
			if s.ID == gateID {
				visibleTree = true
			}
		}
	}
	if visibleTree {
		fmt.Fprintf(&sb, "В древе «Науки» технология есть (её можно выбрать вручную, когда откроется).")
	} else {
		fmt.Fprintf(&sb, "В древе «Науки» технологии «%s» НЕТ — она появляется только баннером «советник рекомендует», когда наука простаивает.", gateName)
	}
	return sb.String()
}

// runVeteran — прогон ветерана: один мир, один курс, до `days` дней.
func (v *veteranBot) runVeteran() {
	v.neglect = v.neglect || os.Getenv("ECOSIM_VETERAN_NEGLECT") != ""
	dir, err := os.MkdirTemp("", "ecosim-veteran-*")
	if err != nil {
		v.err = err
		return
	}
	defer os.RemoveAll(dir)
	app := NewApp(dir, v.seed, "")
	app.settingsPath = filepath.Join(dir, "settings.json")
	v.aiBot.app = app
	if res := app.NewWorld(); !res.OK {
		v.err = fmt.Errorf("NewWorld: %s", res.Message)
		return
	}
	st := app.GetState()
	if len(st.Countries) == 0 {
		v.err = fmt.Errorf("no countries")
		return
	}
	if v.pick >= len(st.Countries) {
		v.pick = 0
	}
	v.card = st.Countries[v.pick]
	if res := app.StartGame(v.card.ID); !res.OK {
		v.err = fmt.Errorf("StartGame: %s", res.Message)
		return
	}
	v.pid = v.card.ID
	st = app.GetState()
	if st.Welcome {
		app.DismissWelcome()
		st = app.GetState()
	}
	app.mu.Lock()
	p := app.game.Engine.Countries[v.pid]
	v.capQ, v.capR = p.CapitalQ, p.CapitalR
	v.lastEra = app.game.Engine.Countries[v.pid].Era.Key()
	app.mu.Unlock()
	if res := app.SetPlayerGoal(v.course); !res.OK {
		v.err = fmt.Errorf("SetPlayerGoal: %s", res.Message)
		return
	}
	v.eraStartDay = 0
	v.eraDay[v.lastEra] = 0
	v.eraTimeline = append(v.eraTimeline, fmt.Sprintf("- день 0: старт — %s", st.Era))

	// День 0: первый выбор ветерана.
	v.day = 0
	v.track(st)
	v.decide(st)

	for day := 1; day <= v.days; day++ {
		v.day = day
		app.game.Tick()
		v.handlePending()
		if !v.neglect {
			for _, m := range botBodyReflexes(app) {
				v.actionsDone++
				v.diary = append(v.diary, fmt.Sprintf("- день %d: быт — %s", v.day, m))
			}
		}
		if v.gameOver != nil {
			v.finish(st, *v.gameOver)
			return
		}
		st = app.GetState()
		if st.GameOver != nil {
			v.finish(st, *st.GameOver)
			return
		}
		v.track(st)
		v.reflexBattles(st)
		if v.course == simulation.VictoryMilitary {
			v.reflexWarOrders()
		}
		v.decide(st)
		app.mu.Lock()
		wID, wKind := app.game.Engine.Victory()
		var gv *GameOverView
		if wID != "" && !app.continueAfterVictory {
			gv = app.gameOverLocked(app.game.Engine.Countries[v.pid], wID, wKind)
		}
		app.mu.Unlock()
		if gv != nil {
			v.finish(st, *gv)
			return
		}
	}
	// Горизонт исчерпан, а партия не закончилась.
	v.timeout = true
	v.finalDay = v.days
	v.finalState = st
	v.goals = veteranGoals(app)
	if note := v.finalStall(st); note != "" {
		v.stallNotes = append(v.stallNotes, note)
	}
}

func veteranGoals(app *App) []GoalView {
	cv := app.GetChronicle()
	return cv.Goals
}

func (v *veteranBot) finalStall(st State) string {
	if st.EraKey == "industrial" {
		return ""
	}
	days := v.day - v.eraStartDay
	if days < 100 {
		return ""
	}
	if note := v.stallDiagnosis(st); note != "" {
		return fmt.Sprintf("- финал: эпоха «%s» длится уже %d дней, следующая так и не наступила; %s", st.Era, days, note)
	}
	return ""
}

func (v *veteranBot) finish(st State, gv GameOverView) {
	v.goView = &gv
	v.win = gv.Win
	v.finalDay = v.day
	if gv.Days > v.finalDay {
		v.finalDay = gv.Days
	}
	// Свежий снимок на день финиша: state, прочитанный до решения, отстаёт
	// на день (эпоха и счётчики могли смениться в этом же тике).
	if fresh := v.app.GetState(); fresh.PlayerID != "" {
		st = fresh
	}
	if st.EraKey != "" && st.EraKey != v.lastEra {
		v.eraDay[st.EraKey] = v.day
		v.eraTimeline = append(v.eraTimeline, fmt.Sprintf("- день %d: наступила эпоха «%s» (технологий %d, казна %.0f, смех %.0f)", v.day, st.Era, techCountOf(v.app, v.pid), st.Stats.Treasury, st.Stats.Laugh))
		v.lastEra = st.EraKey
	}
	v.finalState = st
	v.goals = veteranGoals(v.app)
	if !gv.Win {
		if note := v.finalStall(st); note != "" {
			v.stallNotes = append(v.stallNotes, note)
		}
	}
}

// ---------- Отчёты ----------

func veteranShare(n, total int) string {
	if total <= 0 {
		return "0%"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(n)/float64(total))
}

func (v *veteranBot) outcomeText() string {
	if v.win && v.goView != nil {
		return fmt.Sprintf("победа — %s (день %d)", v.goView.Kind, v.finalDay)
	}
	if v.goView != nil && !v.timeout {
		return fmt.Sprintf("поражение — победила «%s», путь %s (день %d)", v.goView.WinnerName, v.goView.Kind, v.finalDay)
	}
	return fmt.Sprintf("не закончена за %d дней", v.days)
}

func (v *veteranBot) goalLine() string {
	for _, g := range v.goals {
		if g.Title == v.courseTitle {
			return fmt.Sprintf("%s: %.0f / %.0f %s%s", g.Title, g.Current, g.Target, g.Unit, map[bool]string{true: " — выполнено", false: ""}[g.Done])
		}
	}
	return ""
}

func (v *veteranBot) runReport() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Ветеран: курс «%s» — как игралось\n\n", v.courseTitle)
	fmt.Fprintf(&sb, "Мир seed=%d, страна «%s» (%s), горизонт %d дней. Каждый день решения принимает нейросеть-ветеран (%d общий признак состояния → %d скрытых нейронов → %d фокусов), обученная подражанию «базе жанра»: она не читает наставника и советника, не знает точных порогов и скрытых условий, строит «первую доступную» постройку и сама выбирает технологии в видимом древе. Курс выбран по просьбе разработчика — ветеран пробует каждый путь.\n\n",
		v.seed, v.card.Name, v.card.Archetype, v.days, vetFeatureCount, vetHidden, aiFocusCount)

	fmt.Fprintf(&sb, "## Итог\n\n")
	if v.win && v.goView != nil {
		fmt.Fprintf(&sb, "- **ПОБЕДА** на %d-й день — путь «%s».\n- %s\n- %s\n", v.finalDay, v.goView.Kind, v.goView.Title, v.goView.Subtitle)
	} else if v.goView != nil && !v.timeout {
		fmt.Fprintf(&sb, "- **Поражение** на %d-й день: победила страна «%s» (путь «%s»).\n- %s\n- %s\n", v.finalDay, v.goView.WinnerName, v.goView.Kind, v.goView.Title, v.goView.Subtitle)
	} else {
		fmt.Fprintf(&sb, "- Партия **не закончилась** за %d дней.\n", v.days)
	}
	if gl := v.goalLine(); gl != "" {
		fmt.Fprintf(&sb, "- Цель курса на финише: %s.\n", gl)
	}
	fs := v.finalState
	fsnap := v.snap(fs)
	fmt.Fprintf(&sb, "- Финиш: эпоха «%s», технологии %d, смех %.0f, доход %.0f, казна %.0f, население %d, гексы %d, союзы %d, законы %d.\n", fs.Era, fsnap.techCount, fsnap.laugh, fsnap.gdp, fsnap.treasury, fs.Stats.Population, fsnap.tileCount, fsnap.allianceCount, fsnap.lawCount)
	fmt.Fprintf(&sb, "- Решения сети и согласие с учителем базы: %d / %d (%.1f%%).\n\n", v.agree, v.decisions, 100*float64(v.agree)/math.Max(1, float64(v.decisions)))

	fmt.Fprintf(&sb, "## Хронология эпох\n\n")
	for _, l := range v.eraTimeline {
		fmt.Fprintf(&sb, "%s\n", l)
	}
	fmt.Fprintf(&sb, "\n")
	if len(v.stageNotes) > 0 {
		fmt.Fprintf(&sb, "Стадии:\n\n")
		for _, l := range v.stageNotes {
			fmt.Fprintf(&sb, "%s\n", l)
		}
		fmt.Fprintf(&sb, "\n")
	}

	fmt.Fprintf(&sb, "## Чем занимался (решения по дням)\n\n")
	fmt.Fprintf(&sb, "| Фокус | Дней | Доля |\n|---|---:|---:|\n")
	total := 0
	for _, n := range v.focusCounts {
		total += n
	}
	for i := 0; i < aiFocusCount; i++ {
		fmt.Fprintf(&sb, "| %s | %d | %s |\n", aiFocusNames[i], v.focusCounts[i], veteranShare(v.focusCounts[i], total))
	}
	fmt.Fprintf(&sb, "\nВсего решений: %d; пауза по выбору — %d дн., дней без единого доступного действия — %d; наука простаивала (нечего было выбрать) — %d дн.; дней с пустой казной (<30) — %d; минимальная казна — %.0f.\n\n",
		total, v.waitChosen, v.onlyWait, v.idleScience, v.brokeDays, v.minTreasury)
	fmt.Fprintf(&sb, "0.36: дней без снабжения полков — %d; дней, когда городам не хватало обязательных товаров (еды или одежды), — %d; построек в дневнике — %d; максимум построек за партию — %d.\n", v.daysUnsupplied, v.daysCityDeficit, v.countDiary("стройка:"), v.maxBuildings)
	fmt.Fprintf(&sb, "0.37: дней с мятежами — %d, дней Смутного времени — %d; %s\n\n", v.daysRiot, v.daysOverthrow, v.cityStats().line())

	fmt.Fprintf(&sb, "## Заторы и трудности\n\n")
	if len(v.stallNotes) == 0 {
		fmt.Fprintf(&sb, "- Эпохи сменялись без долгих заторов (эпоха не задерживалась дольше 140 дней без перехода).\n")
	} else {
		for _, l := range v.stallNotes {
			fmt.Fprintf(&sb, "%s\n", l)
		}
	}
	if v.idleScience > 0 {
		fmt.Fprintf(&sb, "- Наука простаивала %d дн.: в видимом древе не было доступных технологий (или не хватало денег/условий).\n", v.idleScience)
	}
	fmt.Fprintf(&sb, "\n## Дневник ветерана\n\n")
	for _, l := range v.diary {
		fmt.Fprintf(&sb, "%s\n", l)
	}
	return sb.String()
}

func veteranCourseByKey(key string) (int, bool) {
	for i, k := range aiCourseKeys {
		if k == key {
			return i, true
		}
	}
	return 0, false
}

// ---------- Тесты ----------

// TestVeteranTeacherBasics — быстрая проверка «базы» учителя: наука важнее
// всего, когда простаивает; на войне с weak-армией — армия; при пустой казне
// — никаких праздников и реформ; при богатой казне и отставании — стройка.
func TestVeteranTeacherBasics(t *testing.T) {
	mk := func(set func(f []float64)) []float64 {
		f := make([]float64, vetFeatureCount)
		f[vfIdle] = 1
		f[vfTreasury] = 1.0 // 2000
		f[vfGDP] = 0.9
		f[vfArmy] = 1.2
		f[vfLaws] = 0.12
		set(f)
		return f
	}
	pick := func(x []float64, focuses []int, course int) int {
		opts := make([]aiOption, len(focuses))
		for i, f := range focuses {
			opts[i] = aiOption{focus: f}
		}
		return opts[veteranTeacherPick(x, opts, course)].focus
	}
	all := []int{aiFocusResearch, aiFocusBuild, aiFocusFestival, aiFocusDiplomacy, aiFocusArmy, aiFocusEra, aiFocusLaw, aiFocusTribe, aiFocusWait}

	x := mk(func(f []float64) {})
	if got := pick(x, all, -1); got != aiFocusResearch {
		t.Errorf("idle science must be top priority, got %s", aiFocusNames[got])
	}
	x = mk(func(f []float64) { f[vfIdle] = 0; f[vfWar] = 1; f[vfArmy] = 0.5 })
	if got := pick(x, all, -1); got != aiFocusArmy {
		t.Errorf("at war with weak army must pick army, got %s", aiFocusNames[got])
	}
	x = mk(func(f []float64) { f[vfIdle] = 0; f[vfTreasury] = 0; f[vfBroke] = 1 })
	if got := pick(x, []int{aiFocusBuild, aiFocusFestival, aiFocusLaw, aiFocusWait}, -1); got != aiFocusWait {
		t.Errorf("with empty treasury must not spend on festivals/laws/build, got %s", aiFocusNames[got])
	}
	x = mk(func(f []float64) { f[vfIdle] = 0; f[vfGDP] = 0.5; f[vfTreasury] = 1.5 })
	if got := pick(x, []int{aiFocusBuild, aiFocusFestival, aiFocusDiplomacy, aiFocusLaw, aiFocusWait}, -1); got != aiFocusBuild {
		t.Errorf("rich and behind in GDP must build, got %s", aiFocusNames[got])
	}
	x = mk(func(f []float64) { f[vfIdle] = 0; f[vfAllies] = 0; f[vfTreasury] = 0.5 })
	if got := pick(x, []int{aiFocusDiplomacy, aiFocusFestival, aiFocusLaw, aiFocusWait}, 2); got != aiFocusDiplomacy {
		t.Errorf("diplomacy course with no allies must seek friends, got %s", aiFocusNames[got])
	}
	x = mk(func(f []float64) { f[vfIdle] = 0; f[vfTreasury] = 0.5 })
	if got := pick(x, []int{aiFocusFestival, aiFocusLaw, aiFocusWait}, 0); got != aiFocusFestival {
		t.Errorf("laugh course with comfortable treasury must hold festivals, got %s", aiFocusNames[got])
	}
	x = mk(func(f []float64) { f[vfIdle] = 0; f[vfEraProg] = 0.2; f[vfTreasury] = 0.5 })
	if got := pick(x, []int{aiFocusEra, aiFocusArmy, aiFocusTribe, aiFocusWait}, 4); got != aiFocusEra {
		t.Errorf("industrial course should push era, got %s", aiFocusNames[got])
	}
	x = mk(func(f []float64) { f[vfIdle] = 0; f[vfArmy] = 1.6; f[vfTreasury] = 0.5 })
	if got := pick(x, []int{aiFocusTribe, aiFocusFestival, aiFocusLaw, aiFocusWait}, 3); got != aiFocusTribe {
		t.Errorf("military course with strong army should expand, got %s", aiFocusNames[got])
	}
}

// TestVeteranNeglectControl (0.37): контрольный «бездельник» — тот же учитель
// базы, но без стройки, снабжения и городских рефлексов. Доказывает, что без
// построек экономика не растёт из воздуха, а города бунтуют и свергают власть.
// Запуск: ECOSIM_VETERAN_PLAYTEST=1 ECOSIM_VETERAN_NEGLECT=1 go test ./cmd/desktop -run TestVeteranNeglectControl -v
func TestVeteranNeglectControl(t *testing.T) {
	if os.Getenv("ECOSIM_VETERAN_PLAYTEST") == "" || os.Getenv("ECOSIM_VETERAN_NEGLECT") == "" {
		t.Skip("set ECOSIM_VETERAN_PLAYTEST=1 and ECOSIM_VETERAN_NEGLECT=1 to run the neglect control")
	}
	days := 900
	if v := os.Getenv("ECOSIM_VETERAN_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	net := newAINet(vetFeatureCount, vetHidden, aiFocusCount, 5, rand.New(rand.NewSource(1)))
	bot := newVeteranBot(net, 42, 0, simulation.VictoryLaugh, days)
	bot.teacher = true
	bot.neglect = true
	bot.runVeteran()
	if bot.err != nil {
		t.Fatalf("neglect control: %v", bot.err)
	}
	cs := bot.cityStats()
	snap := bot.snap(bot.finalState)
	line := fmt.Sprintf("Контрольный «бездельник» (учитель базы без стройки и бытовых рефлексов), мир seed=42, «%s», курс «%s», %d дней: итог %s; день %d; эпоха «%s»; доход %.0f; построек %d; макс. построек %d; полки без снабжения %d дн.; города в дефиците %d дн.; дней с мятежами %d; дней Смутного времени %d; %s",
		bot.card.Name, bot.courseTitle, days, bot.shortOutcome(), bot.finalDay, bot.finalState.Era, snap.gdp, cs.buildings, bot.maxBuildings, bot.daysUnsupplied, bot.daysCityDeficit, bot.daysRiot, bot.daysOverthrow, cs.line())
	t.Logf("%s", line)
	outDir := os.Getenv("ECOSIM_VETERAN_OUT")
	if outDir == "" {
		outDir = filepath.Join("..", "..", "reports", "veteran")
	}
	_ = os.MkdirAll(outDir, 0o755)
	var sb strings.Builder
	sb.WriteString("# Контроль 0.37: ветеран без стройки и снабжения («бездельник»)\n\n")
	sb.WriteString(line + "\n\n## Дневник\n\n")
	for _, l := range bot.diary {
		sb.WriteString(l + "\n")
	}
	if err := os.WriteFile(filepath.Join(outDir, "veteran_neglect.md"), []byte(sb.String()), 0o644); err != nil {
		t.Errorf("write neglect report: %v", err)
	}
}

// TestVeteranHeadlessPlaytest — нейросеть-ветеран проходит партию за партией
// (по всем пяти курсам), смотрит, как играется, и пишет отчёты в reports/veteran.
func TestVeteranHeadlessPlaytest(t *testing.T) {
	if os.Getenv("ECOSIM_VETERAN_PLAYTEST") == "" {
		t.Skip("set ECOSIM_VETERAN_PLAYTEST=1 to run the veteran neural playtest")
	}
	days := 900
	if v := strings.TrimSpace(os.Getenv("ECOSIM_VETERAN_DAYS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	seed := int64(42)
	if v := strings.TrimSpace(os.Getenv("ECOSIM_VETERAN_SEED")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			seed = n
		}
	}
	pick := 0
	if v := strings.TrimSpace(os.Getenv("ECOSIM_VETERAN_PICK")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			pick = n
		}
	}
	outDir := strings.TrimSpace(os.Getenv("ECOSIM_VETERAN_OUT"))
	if outDir == "" {
		outDir = filepath.Join("..", "..", "reports", "veteran")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", outDir, err)
	}
	courseKeys := append([]string(nil), aiCourseKeys...)
	if v := strings.TrimSpace(os.Getenv("ECOSIM_VETERAN_COURSES")); v != "" {
		courseKeys = nil
		for _, p := range strings.Split(v, ",") {
			p = strings.TrimSpace(p)
			if _, ok := veteranCourseByKey(p); ok {
				courseKeys = append(courseKeys, p)
			}
		}
		if len(courseKeys) == 0 {
			t.Fatalf("ECOSIM_VETERAN_COURSES has no known courses")
		}
	}

	// 1. Демонстрации учителя «базы»: пять партий на разных мирах и странах.
	demos := []vetDemo{
		{seed: 7, pick: 1, course: simulation.VictoryLaugh, days: 700},
		{seed: 13, pick: 5, course: simulation.VictoryScience, days: 700},
		{seed: 19, pick: 2, course: simulation.VictoryDiplomacy, days: 700},
		{seed: 23, pick: 3, course: simulation.VictoryMilitary, days: 700},
		{seed: 29, pick: 4, course: simulation.VictoryIndustrial, days: 700},
	}
	var trainEx, valEx []vetExample
	demoWins := 0
	for di, dm := range demos {
		bot := newVeteranBot(nil, dm.seed, dm.pick, dm.course, dm.days)
		bot.teacher = true
		bot.collect = true
		bot.runVeteran()
		if bot.err != nil {
			t.Fatalf("demo %d: %v", di, bot.err)
		}
		if bot.win {
			demoWins++
		}
		for i, ex := range bot.examples {
			if i%5 == 4 {
				valEx = append(valEx, ex)
			} else {
				trainEx = append(trainEx, ex)
			}
		}
	}
	if len(trainEx) == 0 || len(valEx) == 0 {
		t.Fatalf("no demonstration examples: train=%d val=%d", len(trainEx), len(valEx))
	}

	// 2. Сеть ветерана: подражание учителю (кросс-энтропия на маскированном softmax).
	rng := rand.New(rand.NewSource(7))
	net := newAINet(vetFeatureCount, vetHidden, aiFocusCount, len(aiCourseKeys), rng)
	const epochs = 200
	lr := 0.02
	var lastLoss float64
	for ep := 0; ep < epochs; ep++ {
		sum := 0.0
		for _, ex := range trainEx {
			sum += veteranTrainStep(net, ex, lr, 5.0)
		}
		lastLoss = sum / float64(len(trainEx))
	}
	trainAcc := veteranAccuracy(net, trainEx)
	valAcc := veteranAccuracy(net, valEx)
	t.Logf("veteran net: %d train / %d val examples, %d epochs, loss %.3f, train acc %.1f%%, val acc %.1f%% (teacher demos: %d/%d wins)",
		len(trainEx), len(valEx), epochs, lastLoss, 100*trainAcc, 100*valAcc, demoWins, len(demos))

	// 3. Ветеран проходит партии по курсам.
	runs := make([]*veteranBot, 0, len(courseKeys))
	for _, key := range courseKeys {
		bot := newVeteranBot(net, seed, pick, key, days)
		bot.runVeteran()
		if bot.err != nil {
			t.Fatalf("course %s: %v", key, bot.err)
		}
		runs = append(runs, bot)
		fname := "veteran_" + key + ".md"
		if err := os.WriteFile(filepath.Join(outDir, fname), []byte(bot.runReport()), 0o644); err != nil {
			t.Fatalf("write %s: %v", fname, err)
		}
		t.Logf("course %-10s | %s | эпоха «%s» | тех %d | смех %.0f | союзы %d | гексы %d | согласие с базой %.0f%% | пауза %d дн., пустых дней %d",
			key, bot.outcomeText(), bot.finalState.Era, bot.snap(bot.finalState).techCount, bot.snap(bot.finalState).laugh,
			bot.snap(bot.finalState).allianceCount, bot.snap(bot.finalState).tileCount,
			100*float64(bot.agree)/math.Max(1, float64(bot.decisions)), bot.waitChosen, bot.onlyWait)
	}

	// 4. Сводный отчёт «как играется».
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Нейросеть-ветеран: как играется Unserious EcoSim\n\n")
	fmt.Fprintf(&sb, "Ветеран — это игрок, который хорошо знает базу жанра (экономика, наука, армия, дипломатия, эпохи, порядок, экспансия), но не знает тонкостей конкретно нашей игры. Он не читает подсказки наставника и рекомендации советника, не знает точных порогов побед и скрытых условий, не спамит племена и не знает, какая мутация что открывает. Решения о макро-действии («фокусе») каждый день принимает нейросеть; «тело» выполняет выбранный фокус обычными игровыми командами (headless).\n\n")
	fmt.Fprintf(&sb, "«Тело» (одинаково для всех прогонов и не является стратегией сети): как обычный игрок, ставит первую доступную постройку на любом своём гексе и любой свободной площадке (при голодных полках — сначала мастерские снабжения, затем угольная копь под «Доменные лёгкие», затем первые доступные карточки; фокус «Стройка» занимает все свободные площадки), покупает немного пайка на рынке при голоде полков, тушит городские бунты раздачами/уступками/судом/осадой; не открывает торговые пути и не играет на бирже, не трогает чудеса света, шпионаж, придворные должности и налоги; науку берёт из видимого древа «Науки» (вехи и ветви), а не из скрытых для древа технологий.\n\n")
	fmt.Fprintf(&sb, "## Сеть и обучение\n\n")
	fmt.Fprintf(&sb, "- Вход: %d общих признаков состояния (день/горизонт; ранг эпохи; казна/2000; пустая ли казна; доход/доход лидера; простаивает ли наука; технологии/100; смех/3000; союзы/12; война; армия/сильнейший сосед; гексы/50; население/50000; прогресс стадии эпохи; стадии/15; законы/8; постройки/(6 + 2×эпоха); минимальная верность города/100; голодные полки или мятеж — 0/1; one-hot курса 5 бит).\n", vetFeatureCount)
	fmt.Fprintf(&sb, "- Скрытый слой: %d нейронов (tanh); выход: %d фокусов (наука, стройка, праздник, дипломатия, армия, эпоха, законы и двор, племена и походы, пауза). Параметров: %d.\n", vetHidden, aiFocusCount, len(net.params))
	fmt.Fprintf(&sb, "- Обучение — подражание «учителю базы» (не подкрепление на правилах игры): %d демо-партий по 700 дней на разных мирах и странах, %d примеров «состояние + доступные фокусы → выбор учителя», %d эпох Adam (lr %.2f), кросс-энтропия на маскированном softmax; отложенная выборка — каждый 5-й пример.\n", len(demos), len(trainEx)+len(valEx), epochs, lr)
	fmt.Fprintf(&sb, "- Итоговая потеря: %.3f; совпадение с учителем: на обучении %.1f%%, на отложенной выборке %.1f%%. Учитель в демо-партиях выиграл %d из %d.\n", lastLoss, 100*trainAcc, 100*valAcc, demoWins, len(demos))
	fmt.Fprintf(&sb, "- В самих прогонах ветерана сеть соглашалась с учителем в среднем в %.0f%% решений — «база» выучена, а не зашита в правилах.\n\n", 100*avgAgreement(runs))

	fmt.Fprintf(&sb, "## Прогоны (мир seed=%d, страна «%s» (%s), %d дней)\n\n", seed, runs[0].card.Name, runs[0].card.Archetype, days)
	fmt.Fprintf(&sb, "| Курс | Итог | День | Эпоха на финише | Технологий | Смех | Доход | Союзы | Гексы | Цель курса |\n|---|---|---:|---|---:|---:|---:|---:|---:|---|\n")
	for _, r := range runs {
		s := r.snap(r.finalState)
		fmt.Fprintf(&sb, "| %s | %s | %d | %s | %d | %.0f | %.0f | %d | %d | %s |\n",
			r.courseTitle, r.shortOutcome(), r.finalDay, r.finalState.Era, s.techCount, s.laugh, s.gdp, s.allianceCount, s.tileCount, r.goalProgressShort())
	}
	fmt.Fprintf(&sb, "\n## Темп эпох: когда ветеран входил в эпохи (день)\n\n")
	fmt.Fprintf(&sb, "| Курс | Бронза | Античность | Средневековье | Раннее Новое время | Индустриальная |\n|---|---:|---:|---:|---:|---:|\n")
	eraKeys := []string{"bronze", "antiquity", "medieval", "early_modern", "industrial"}
	for _, r := range runs {
		cells := make([]string, len(eraKeys))
		for i, k := range eraKeys {
			if d, ok := r.eraDay[k]; ok {
				cells[i] = strconv.Itoa(d)
			} else {
				cells[i] = "—"
			}
		}
		fmt.Fprintf(&sb, "| %s | %s |\n", r.courseTitle, strings.Join(cells, " | "))
	}
	fmt.Fprintf(&sb, "\n## Чем занимался ветеран (дней на фокус в среднем на партию)\n\n")
	avgF := [aiFocusCount]float64{}
	for _, r := range runs {
		for f := 0; f < aiFocusCount; f++ {
			avgF[f] += float64(r.focusCounts[f])
		}
	}
	parts := make([]string, 0, aiFocusCount)
	for f := 0; f < aiFocusCount; f++ {
		parts = append(parts, fmt.Sprintf("%s %.1f", aiFocusNames[f], avgF[f]/float64(len(runs))))
	}
	fmt.Fprintf(&sb, "%s.\n\n", strings.Join(parts, ", "))

	fmt.Fprintf(&sb, "## Что заметил ветеран\n\n")
	for _, r := range runs {
		fmt.Fprintf(&sb, "### %s — %s\n\n", r.courseTitle, r.shortOutcome())
		if gl := r.goalLine(); gl != "" {
			fmt.Fprintf(&sb, "- Цель курса: %s.\n", gl)
		}
		fmt.Fprintf(&sb, "- Наука: технологий %d, дней за наукой %d, простаивала (нечего выбрать) %d дн.; пауза по выбору %d дн., дней без единого доступного действия %d; дней с пустой казной %d (минимум %.0f).\n",
			r.snap(r.finalState).techCount, r.researchDays, r.idleScience, r.waitChosen, r.onlyWait, r.brokeDays, r.minTreasury)
		fmt.Fprintf(&sb, "- Победы над племенами/земли: гексов %d, союзов %d, законов %d, войн объявлено %d.\n", r.snap(r.finalState).tileCount, r.snap(r.finalState).allianceCount, r.snap(r.finalState).lawCount, r.warsDeclared)
		fmt.Fprintf(&sb, "- 0.36: полки без снабжения — %d дн., города без обязательных товаров — %d дн., построек — %d (в дневнике), максимум за партию — %d.\n", r.daysUnsupplied, r.daysCityDeficit, r.countDiary("стройка:"), r.maxBuildings)
		fmt.Fprintf(&sb, "- 0.37: дней с мятежами — %d, дней Смутного времени — %d; %s\n", r.daysRiot, r.daysOverthrow, r.cityStats().line())
		if r.goView != nil && !r.win && !r.timeout {
			fmt.Fprintf(&sb, "- Поражение: страна «%s» победила путём «%s» на %d-й день.\n", r.goView.WinnerName, r.goView.Kind, r.finalDay)
		}
		for _, l := range r.stallNotes {
			fmt.Fprintf(&sb, "%s\n", l)
		}
		fmt.Fprintf(&sb, "\n")
	}
	fmt.Fprintf(&sb, "Подробности по каждому курсу — в файлах `veteran_<курс>.md` (там же полный дневник действий по дням).\n")
	if err := os.WriteFile(filepath.Join(outDir, "veteran_summary.md"), []byte(sb.String()), 0o644); err != nil {
		t.Fatalf("write summary: %v", err)
	}
	t.Logf("veteran reports written to %s", outDir)
}

// vetCityStats — итоговая сводка 0.37 по городам и власти для отчётов.
type vetCityStats struct {
	buildings, cities, minLoyalty, rebelsNow               int
	riotsStarted, riotsEnded, peaceful, uprisingsStarted   int
	uprisingsSuppressed, seceded, overthrows, smuta, doles int
	overthrowDays                                          int
}

func (s vetCityStats) line() string {
	return fmt.Sprintf("построек %d; городов %d (мин. верность %d); бунтов начато %d (погашено %d, из них миром %d); восстаний %d (подавлено %d); отделившихся городов %d; свершений власти (переворотов и революций) %d; из них Смутных времён пережито %d; хлебных раздач %d.",
		s.buildings, s.cities, s.minLoyalty, s.riotsStarted, s.riotsEnded, s.peaceful, s.uprisingsStarted, s.uprisingsSuppressed, s.seceded, s.overthrows, s.smuta, s.doles)
}

func (v *veteranBot) cityStats() vetCityStats {
	var cs vetCityStats
	if v.app == nil || v.app.game == nil || v.app.game.Engine == nil {
		return cs
	}
	e := v.app.game.Engine
	c := e.Countries[v.pid]
	if c == nil || e.World == nil {
		return cs
	}
	cs.minLoyalty = 100
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil {
			continue
		}
		cs.buildings += len(tile.Buildings)
		if tile.City > 0 {
			cs.cities++
			if tile.CityLoyaltyInit && int(math.Round(tile.CityLoyalty)) < cs.minLoyalty {
				cs.minLoyalty = int(math.Round(tile.CityLoyalty))
			}
			if tile.CityRebelStage > 0 {
				cs.rebelsNow++
			}
		}
	}
	cs.riotsStarted = c.CityRiotsStarted
	cs.riotsEnded = c.CityRiotsEnded
	cs.peaceful = c.CityRiotsPeaceful
	cs.uprisingsStarted = c.CityUprisingsStarted
	cs.uprisingsSuppressed = c.CityUprisingsSuppressed
	cs.seceded = c.CitiesSeceded
	cs.overthrows = c.Overthrows
	cs.smuta = c.SmutaSurvived
	cs.doles = c.CityDoles
	cs.overthrowDays = c.OverthrowDays
	return cs
}

func avgAgreement(runs []*veteranBot) float64 {
	if len(runs) == 0 {
		return 0
	}
	sum := 0.0
	for _, r := range runs {
		sum += float64(r.agree) / math.Max(1, float64(r.decisions))
	}
	return sum / float64(len(runs))
}

func (v *veteranBot) shortOutcome() string {
	if v.win && v.goView != nil {
		return fmt.Sprintf("победа: %s", v.goView.Kind)
	}
	if v.goView != nil && !v.timeout {
		return fmt.Sprintf("поражение: ИИ, %s", v.goView.Kind)
	}
	return "не закончена"
}

// countDiary считает строки дневника, содержащие подстроку (например, «стройка:»).
func (v *veteranBot) countDiary(substr string) int {
	n := 0
	for _, line := range v.diary {
		if strings.Contains(line, substr) {
			n++
		}
	}
	return n
}

func (v *veteranBot) goalProgressShort() string {
	for _, g := range v.goals {
		if g.Title == v.courseTitle {
			return fmt.Sprintf("%.0f/%.0f", g.Current, g.Target)
		}
	}
	return "—"
}
