package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// Headless-«игрок»: гоняет настоящий Wails-бэкенд (App) без окна, принимает
// решения как живой человек и пишет журнал партии. Запуск:
//
//	$env:ECOSIM_PLAYTEST=1; go test ./cmd/desktop -run TestHeadlessPlaytest -v
//
// Журнал пишется в %TEMP%/ecosim_playtest_report.txt (или путь из
// ECOSIM_PLAYTEST_OUT).
type playScenario struct {
	Title string
	Seed  int64
	Style string // builder | warrior | curious
	Days  int
}

type playBot struct {
	t     *testing.T
	app   *App
	title string
	seed  int64
	style string
	days  int
	day   int

	id   string
	name string

	out *strings.Builder

	seenChronicle    map[string]bool
	seenWorldNews    map[string]bool
	seenAchievements map[string]bool
	dilemmaCounts    map[string]int
	ideaCounts       map[string]int

	actions  map[string]int
	failures map[string]int

	firstVictoryDay int
	firstVictoryTxt string
	continued       bool

	researchStarts int
	routeAttempt   int
	toggleIdx      int
	tribeIdx       int

	startGDP   float64
	startPop   int
	startTreas float64
	startTiles int
	startEra   string

	warSeen          map[string]bool
	foreignChronicle int
	crisisNews       int

	congressSeen  int
	congressLobby int
}

var playStyles = map[string][]string{
	"builder": {"Торгов", "Мастер", "Земледел", "Мореход"},
	"warrior": {"Кочевник", "Рудокоп", "Воин", "Земледел"},
	"curious": {"Мореход", "Лесоруб", "Торгов"},
}

func TestHeadlessPlaytest(t *testing.T) {
	if os.Getenv("ECOSIM_PLAYTEST") == "" {
		t.Skip("set ECOSIM_PLAYTEST=1 to run the headless playthrough")
	}
	scenarios := []playScenario{
		{Title: "Строитель-торговец", Seed: 42, Style: "builder", Days: 1080},
		{Title: "Завоеватель", Seed: 7, Style: "warrior", Days: 1080},
		{Title: "Любопытный обыватель", Seed: 2026, Style: "curious", Days: 1080},
	}
	var all strings.Builder
	for _, sc := range scenarios {
		bot := newPlayBot(t, sc)
		bot.run()
		all.WriteString(bot.out.String())
		all.WriteString("\n\n")
	}
	outPath := os.Getenv("ECOSIM_PLAYTEST_OUT")
	if outPath == "" {
		outPath = filepath.Join(os.TempDir(), "ecosim_playtest_report.txt")
	}
	if err := os.WriteFile(outPath, []byte(all.String()), 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}
	t.Logf("playtest report written to %s (%d bytes)", outPath, all.Len())
}

func newPlayBot(t *testing.T, sc playScenario) *playBot {
	return &playBot{
		t: t, title: sc.Title, seed: sc.Seed, style: sc.Style, days: sc.Days, day: 0,
		out:              &strings.Builder{},
		seenChronicle:    map[string]bool{},
		seenWorldNews:    map[string]bool{},
		seenAchievements: map[string]bool{},
		dilemmaCounts:    map[string]int{},
		ideaCounts:       map[string]int{},
		actions:          map[string]int{},
		failures:         map[string]int{},
		warSeen:          map[string]bool{},
	}
}

func (b *playBot) logf(format string, args ...any) {
	fmt.Fprintf(b.out, format+"\n", args...)
}

func (b *playBot) ok(kind string) { b.actions[kind]++ }
func (b *playBot) fail(kind, msg string) {
	b.failures[kind+": "+msg]++
}

func (b *playBot) pick(n int, salt string) int {
	if n <= 1 {
		return 0
	}
	h := int64(b.seed)*7919 + int64(b.day)*104729
	for _, ch := range salt {
		h = h*131 + int64(ch)
	}
	if h < 0 {
		h = -h
	}
	return int(h % int64(n))
}

func bestByKeywords(options []string, good, bad []string) int {
	best, bestScore := 0, math.MinInt
	for i, opt := range options {
		low := strings.ToLower(opt)
		score := 0
		for _, k := range good {
			if strings.Contains(low, k) {
				score += 2
			}
		}
		for _, k := range bad {
			if strings.Contains(low, k) {
				score -= 2
			}
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}

func hexDist(q1, r1, q2, r2 int) int {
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

// ---------- Запуск сценария ----------

func (b *playBot) run() {
	b.app = NewApp(b.t.TempDir(), b.seed, "")
	if res := b.app.NewWorld(); !res.OK {
		b.t.Fatalf("NewWorld: %+v", res)
	}
	st := b.app.GetState()
	cards := append([]CountryCard(nil), st.Countries...)
	// Выбор страны под стиль.
	var chosen *CountryCard
	for _, pref := range playStyles[b.style] {
		for i := range cards {
			if strings.Contains(cards[i].Archetype, pref) {
				chosen = &cards[i]
				break
			}
		}
		if chosen != nil {
			break
		}
	}
	if chosen == nil {
		chosen = &cards[b.pick(len(cards), "country")]
	}
	if res := b.app.StartGame(chosen.ID); !res.OK {
		b.t.Fatalf("StartGame: %+v", res)
	}
	b.id, b.name = chosen.ID, chosen.Name
	st = b.app.GetState()
	e := b.app.game.Engine
	p := e.Countries[b.id]
	ov := st.Overview
	if ov == nil {
		ov = &OverviewView{}
	}
	b.logf("======================================================================")
	b.logf("СЦЕНАРИЙ: %s (стиль: %s, seed %d, дней: %d)", b.title, b.style, b.seed, b.days)
	b.logf("======================================================================")
	b.logf("Страна: %s — архетип «%s», эпоха «%s», правление «%s»", b.name, chosen.Archetype, chosen.Era, ov.Government)
	b.logf("Правитель: %s · причуда «%s» — %s", ov.RulerTitle, ov.RulerQuirk, ov.QuirkDesc)
	b.logf("Прозвище народа: %s", ov.Nickname)
	b.logf("Старт: население %d, ВВП %.1f, казна %.1f, гексов %d, смех %.0f, довольство %.0f (%s)",
		p.Population, p.GDP, p.Treasury, len(e.World.TilesByOwner(p.ID)), p.LaughPoints, ov.Mood, ov.MoodNote)
	b.logf("Столица: %s · сословия: %s", ov.Capital, estateSummary(ov.Estates))
	b.startGDP, b.startPop, b.startTreas, b.startEra = p.GDP, p.Population, p.Treasury, chosen.Era
	b.startTiles = len(e.World.TilesByOwner(p.ID))

	dv := b.app.GetDiplomacy()
	var neigh []string
	for _, row := range dv.Countries {
		if row.Borders {
			neigh = append(neigh, fmt.Sprintf("%s (отн. %+d, армия %.0f, ВВП %.0f, %s)", row.Name, row.Relation, row.Army, row.GDP, row.Archetype))
		}
	}
	b.logf("Соседи: %s", strings.Join(neigh, "; "))
	wm := b.app.GetWorld()
	tribes, myTiles := 0, 0
	for _, tile := range wm.Tiles {
		if tile.Owner == b.id {
			myTiles++
		}
		if tile.HasTribe {
			tribes++
		}
	}
	b.logf("На карте: гексов у нас %d, племён в мире %d, стран %d", myTiles, tribes, len(wm.Countries))

	// Стартовая хроника и газета.
	b.logNewEntries(true)
	b.report()

	// Основной цикл. Важно: GetState вызывается только в handlePending —
	// stateLocked «защёлкивает» gameOverNotified после первого показа финала.
	for day := 1; day <= b.days; day++ {
		b.app.game.Tick()
		b.day = day
		b.handlePending()
		b.logNewEntries(false)
		b.doAnxiety()
		if day%5 == 0 {
			b.doBuild()
			b.doCongress()
			b.doBattles()
			b.doStoneAge()
			b.doBronzeAge()
			b.doAntiquityAge()
			b.doMedievalAge()
			b.doEarlyModernAge()
			b.doIndustrialAge()
			b.doArena()
			b.doPower()
		}
		if day%10 == 0 {
			b.doMarket()
		}
		if day%15 == 0 {
			b.doDiplomacy()
			b.doTribes()
		}
		if day%20 == 0 {
			b.doArmy()
			b.doRoutes()
		}
		if day%45 == 0 {
			b.doLaws()
			b.doTaxes()
		}
		if day%60 == 0 {
			b.doAlmanac()
			b.doExpeditions()
			b.doCourt()
			b.doEmpire()
			b.doCities()
			b.doCouncilPetitions()
		}
		if day%120 == 0 {
			b.doEspionage()
		}
		if day%30 == 0 {
			b.doBank()
		}
		if day%30 == 0 {
			b.report()
		}
	}
	b.finalReport()
}

func estateSummary(estates []EstateLine) string {
	var parts []string
	for _, e := range estates {
		parts = append(parts, fmt.Sprintf("%s %.0f%% (лояльн. %.0f)", e.Name, e.Share*100, e.Loyalty))
	}
	return strings.Join(parts, ", ")
}

// ---------- Обработка ожидающих решений ----------

func (b *playBot) handlePending() {
	for iter := 0; iter < 5; iter++ {
		st := b.app.GetState()
		if st.GameOver != nil {
			if b.firstVictoryDay == 0 {
				b.firstVictoryDay = b.day
				b.firstVictoryTxt = fmt.Sprintf("%s / %s", st.GameOver.Title, st.GameOver.Kind)
				b.logf("  [день %d] 🏁 ФИНАЛ: %s — %s", b.day, st.GameOver.Title, st.GameOver.Subtitle)
				b.logf("      Итоги: дней %d, эпоха %s, гексов %d, население %d, ВВП %.1f, казна %.1f, технологий %d/%d, законов %d, идей %d, достижений %d/%d, мутации: %s",
					st.GameOver.Days, st.GameOver.Era, st.GameOver.Tiles, st.GameOver.Population, st.GameOver.GDP,
					st.GameOver.Treasury, st.GameOver.Techs, st.GameOver.TechsTotal, st.GameOver.Laws, st.GameOver.Ideas,
					st.GameOver.Achievements, st.GameOver.AchievementsTotal, strings.Join(st.GameOver.Mutations, ", "))
			}
			if !b.continued {
				b.continued = true
				b.app.ContinueAfterVictory()
				b.logf("      → «Продолжить игру»")
				continue
			}
			return
		}
		// Победа могла наступить от действия игрока (подарок, племя, закон):
		// такое состояние уходит в событие emit и не ждёт следующего GetState.
		if b.firstVictoryDay == 0 {
			if winnerID, kind := b.app.game.Engine.Victory(); winnerID != "" {
				win := winnerID == b.id
				title := "ПОРАЖЕНИЕ"
				if win {
					title = "ПОБЕДА!"
				}
				wname := winnerID
				if wc := b.app.game.Engine.Countries[winnerID]; wc != nil {
					wname = wc.Name
				}
				b.firstVictoryDay = b.day
				b.firstVictoryTxt = fmt.Sprintf("%s / %s", title, kind)
				b.logf("  [день %d] 🏁 ФИНАЛ: %s — победитель: %s (вид победы: %s)", b.day, title, wname, kind)
				b.app.ContinueAfterVictory()
				b.continued = true
				continue
			}
		}
		if st.Arena.PendingCrisis != nil {
			cr := st.Arena.PendingCrisis
			choice := "compromise"
			switch b.style {
			case "warrior":
				choice = "defy"
			case "curious":
				choice = "yield"
			}
			if choice == "compromise" && !cr.CanCompromise {
				choice = "yield"
			}
			b.logf("  [день %d] 🌍 МИРОВОЙ КРИЗИС «%s»: %s", b.day, cr.Title, cr.Text)
			res := b.app.ArenaAction("crisis", "", choice)
			if res.OK {
				b.ok("мировой кризис")
				b.logf("      → Решение: %s", map[string]string{"yield": "уступить", "compromise": "компромисс", "defy": "твёрдо стоять"}[choice])
			} else {
				// Подстраховка: если компромисс не прошёл, уступаем.
				res2 := b.app.ArenaAction("crisis", "", "yield")
				if res2.OK {
					b.ok("мировой кризис")
				} else {
					b.fail("мировой кризис", res.Message)
				}
			}
			continue
		}
		if st.Providence != nil && st.Providence.Pending != nil {
			p := st.Providence.Pending
			b.logf("  [день %d] ✨ ЗНАМЕНИЕ «%s» (%s): %s — %s", b.day, p.Title, p.TargetName, p.Text, p.Effects)
			b.app.AcknowledgeProvidence()
			continue
		}
		if st.PendingDilemma != nil {
			b.resolveDilemma(st.PendingDilemma)
			continue
		}
		if st.PendingIdea != nil {
			b.resolveIdea(st.PendingIdea)
			continue
		}
		if st.AllyCall != nil {
			b.resolveAllyCall(st.AllyCall)
			continue
		}
		break
	}
}

func (b *playBot) resolveDilemma(d *DilemmaView) {
	b.dilemmaCounts[d.Title]++
	idx := 0
	switch b.style {
	case "curious":
		idx = b.pick(len(d.Options), d.ID)
	case "warrior":
		idx = bestByKeywords(d.Options, []string{"войн", "полк", "атак", "удар", "генерал", "отказ", "наглост", "сил", "смех", "трофей", "суд", "арест"}, []string{"мир", "уступить", "извин", "подарок", "отдать", "чайник"})
	default:
		idx = bestByKeywords(d.Options, []string{"наук", "казн", "торгов", "постро", "довольств", "лояльн", "смех", "мир", "пшениц", "ресурс", "город", "ярмарк", "чайник", "пирог", "музе", "школ"}, []string{"наглост", "штраф", "убыт", "разрух", "бунт", "войн"})
	}
	b.logf("  [день %d] ❓ ДИЛЕММА «%s»: %s", b.day, d.Title, d.Text)
	var opts []string
	for i, o := range d.Options {
		opts = append(opts, fmt.Sprintf("%d) %s", i+1, o))
	}
	b.logf("      Варианты: %s", strings.Join(opts, "  |  "))
	if idx >= len(d.Options) {
		idx = 0
	}
	res := b.app.ResolveDilemma(idx)
	if res.OK {
		b.ok("дилемма")
	} else {
		b.fail("дилемма", res.Message)
	}
	b.logf("      → Выбор: «%s»: %s", d.Options[idx], res.Message)
}

func (b *playBot) resolveIdea(p *IdeaPickView) {
	b.logf("  [день %d] 💡 ВЫБОР НАЦИОНАЛЬНОЙ ИДЕИ (%s)", b.day, p.Era)
	var names, descs []string
	for i, idea := range p.Ideas {
		b.logf("      %d) %s — %s", i+1, idea.Name, idea.Description)
		names = append(names, idea.Name)
		descs = append(descs, idea.Name+": "+idea.Description)
	}
	idx := 0
	switch b.style {
	case "curious":
		idx = b.pick(len(p.Ideas), p.Era)
	case "warrior":
		idx = bestByKeywords(descs, []string{"войск", "полк", "сил", "атак", "артиллер", "ополчен", "генерал"}, []string{"наук", "торгов"})
	default:
		idx = bestByKeywords(descs, []string{"наук", "торгов", "производ", "доход", "пшениц", "строит", "диплом"}, []string{"войск"})
	}
	if idx >= len(names) {
		idx = 0
	}
	res := b.app.ChooseIdea(idx)
	if res.OK {
		b.ok("идея")
	} else {
		b.fail("идея", res.Message)
	}
	if idx < len(names) {
		b.ideaCounts[names[idx]]++
		b.logf("      → Выбор: «%s»: %s", names[idx], res.Message)
	}
}

func (b *playBot) resolveAllyCall(c *AllyCallView) {
	join := true
	switch b.style {
	case "curious":
		join = b.pick(2, "allycall") == 0
	case "builder":
		join = true
	}
	b.logf("  [день %d] 🤝 ЗОВ СОЮЗНИКА: %s просит вступиться против %s", b.day, c.DefenderName, c.AttackerName)
	res := b.app.ResolveAllyCall(join)
	if res.OK {
		b.ok("зов союзника")
	} else {
		b.fail("зов союзника", res.Message)
	}
	decision := "прислать гуся мира"
	if join {
		decision = "вступиться"
	}
	b.logf("      → Решил: %s: %s", decision, res.Message)
}

// ---------- Хроника, газета, достижения ----------

func (b *playBot) logNewEntries(initial bool) {
	cv := b.app.GetChronicle()
	var fresh []ChronicleLine
	// В ChronicleView свежие записи сверху; идём от старых к новым.
	// В журнал пишем только записи про нашу страну, остальные считаем.
	foreign := 0
	for i := len(cv.Chronicle) - 1; i >= 0; i-- {
		line := cv.Chronicle[i]
		key := fmt.Sprintf("%d|%s", line.Time, line.Text)
		if b.seenChronicle[key] {
			continue
		}
		b.seenChronicle[key] = true
		if !strings.Contains(line.Text, b.name) {
			foreign++
			continue
		}
		fresh = append(fresh, line)
	}
	b.foreignChronicle += foreign
	if initial && len(fresh) > 12 {
		fresh = fresh[len(fresh)-12:]
	}
	for _, line := range fresh {
		b.logf("    📜 [%d] %s", line.Time, line.Text)
	}
	var freshNews []NewsLine
	for i := len(cv.WorldNews) - 1; i >= 0; i-- {
		line := cv.WorldNews[i]
		key := fmt.Sprintf("%d|%s", line.Time, line.Text)
		if b.seenWorldNews[key] {
			continue
		}
		b.seenWorldNews[key] = true
		if initial {
			continue
		}
		if strings.Contains(line.Text, "начинается кризис") {
			b.crisisNews++
			continue
		}
		freshNews = append(freshNews, line)
	}
	for _, line := range freshNews {
		b.logf("    🌍 [%d] %s", line.Time, line.Text)
	}
	for _, a := range cv.Achievements {
		if a.Earned && !b.seenAchievements[a.ID] {
			b.seenAchievements[a.ID] = true
			if !initial {
				b.logf("    🏆 ДОСТИЖЕНИЕ: «%s» — %s (+%g смеха)", a.Title, a.Description, a.Laugh)
			}
		}
	}
}

// ---------- Наука ----------

type availTech struct {
	node   TechNode
	branch string
}

func (b *playBot) doResearch(force bool) {
	if p := b.app.game.Engine.Countries[b.id]; p == nil || p.Research != "" {
		// исследование уже идёт — не сбиваем прогресс
		return
	}
	sv := b.app.GetScience()
	var avail []availTech
	for _, n := range sv.Anchors {
		if n.State == "available" {
			avail = append(avail, availTech{node: n})
		}
	}
	for _, br := range sv.Branches {
		for _, n := range br.Stages {
			if n.State == "available" {
				avail = append(avail, availTech{node: n, branch: br.ID})
			}
		}
	}
	if len(avail) == 0 {
		return
	}
	// Приоритет — вехи эпох.
	var era []availTech
	for _, a := range avail {
		if a.node.SetsEra != "" {
			era = append(era, a)
		}
	}
	// Опорные вехи (без ветки) — как в древе: огонь, орудия, письменность,
	// эпохи. Разумный игрок берёт доступные вехи и двигает эпоху.
	var anchors []availTech
	for _, a := range avail {
		if a.branch == "" {
			anchors = append(anchors, a)
		}
	}
	var chosen availTech
	switch {
	case len(era) > 0:
		chosen = era[0]
	case b.style == "curious":
		pool := avail
		if len(anchors) > 0 && b.pick(3, "anchor") == 0 {
			pool = anchors
		}
		chosen = pool[b.pick(len(pool), "tech")]
	case len(anchors) > 0:
		chosen = anchors[0]
	case b.style == "warrior":
		prefs := []string{"military", "metallurgy", "tools", "state", "mining", "construction", "farming", "trade", "science"}
		chosen = pickByBranch(avail, prefs)
	default:
		prefs := []string{"state", "trade", "farming", "construction", "science", "mining", "metallurgy", "tools", "textile", "medicine", "energy", "navigation"}
		chosen = pickByBranch(avail, prefs)
	}
	res := b.app.SetResearch(chosen.node.ID)
	if res.OK {
		b.ok("наука")
		b.researchStarts++
		b.logf("  [день %d] 🔬 НАУКА: «%s» (стоимость %.0f, ветка %s, доступно ещё %d)", b.day, chosen.node.Name, chosen.node.Cost, chosen.branch, len(avail))
	} else {
		b.fail("наука", res.Message)
	}
}

func pickByBranch(avail []availTech, prefs []string) availTech {
	for _, br := range prefs {
		for _, a := range avail {
			if a.branch == br {
				return a
			}
		}
	}
	return avail[0]
}

// ---------- Стройка ----------

func (b *playBot) doBuild() {
	e := b.app.game.Engine
	p := e.Countries[b.id]
	if p == nil || len(p.Construction) >= 2 {
		return
	}
	// Не тратим последнюю казну на стройку, пока нет хотя бы одного полка:
	// иначе соседи почуют слабость и придут «в гости».
	if p.Treasury < 80 && len(e.CountryArmies(b.id)) < 1 {
		return
	}
	wm := b.app.GetWorld()
	own := ownTiles(wm, b.id)
	if len(own) == 0 {
		return
	}
	// Столица первой, дальше по населению.
	sort.SliceStable(own, func(i, j int) bool {
		if own[i].Capital != own[j].Capital {
			return own[i].Capital
		}
		return own[i].Population > own[j].Population
	})
	for _, tile := range own {
		bv := b.app.GetBuild(tile.Q, tile.R)
		if !bv.CanBuild {
			continue
		}
		// Доступные карточки, сначала дешёвые базовые, потом улучшения.
		type cand struct {
			card BuildingCard
			cost float64
		}
		var cands []cand
		for _, card := range bv.Cards {
			if !card.CanQueue {
				continue
			}
			// Порт бывает только на берегу (проверка движка, не карточки).
			if strings.HasPrefix(card.ID, "port") && !tile.Coastal {
				continue
			}
			cost := 0.0
			for _, c := range card.Cost {
				cost += c.Qty
			}
			cands = append(cands, cand{card: card, cost: cost})
		}
		if len(cands) == 0 {
			continue
		}
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].card.Upgrade != cands[j].card.Upgrade {
				return !cands[i].card.Upgrade
			}
			return cands[i].cost < cands[j].cost
		})
		c := cands[0]
		var res CommandResult
		if c.card.Upgrade {
			res = b.app.QueueUpgrade(tile.Q, tile.R, c.card.ID)
		} else {
			res = b.app.QueueBuilding(tile.Q, tile.R, c.card.ID)
		}
		if res.OK {
			b.ok("стройка")
			b.logf("  [день %d] 🏗 СТРОЙКА: %s на гексе (%d,%d)%s", b.day, c.card.Name, tile.Q, tile.R, res.Message[len("✓ "):])
		} else {
			b.fail("стройка", res.Message)
		}
		return
	}
}

func ownTiles(wm WorldMap, id string) []WorldTile {
	var out []WorldTile
	for _, t := range wm.Tiles {
		if t.Owner == id && !t.HasTribe {
			out = append(out, t)
		}
	}
	return out
}

// ---------- Рынок ----------

func (b *playBot) doMarket() {
	p := b.app.game.Engine.Countries[b.id]
	if p == nil {
		return
	}
	b.doResearch(false)
	mv := b.app.GetMarket()
	if len(mv.Goods) == 0 {
		return
	}
	// Ручная покупка дешёвого товара и продажа дорогого (по одной сделке за проверку).
	if b.day%20 == 0 {
		for _, g := range mv.Goods {
			if g.Price < g.BasePrice*0.72 && g.Qty < g.Target*1.5 && g.CanBuy && mv.Treasury > 250 && g.Price*50*1.05+10 <= mv.Treasury {
				res := b.app.Buy(g.ID, 50)
				if res.OK {
					b.ok("ручная покупка")
					b.logf("  [день %d] 🛒 РЫНОК: %s", b.day, res.Message)
				} else {
					b.fail("ручная покупка", res.Message)
				}
				break
			}
		}
		for _, g := range mv.Goods {
			if g.Price > g.BasePrice*1.4 && g.Qty >= 50 && g.Qty > g.Target*0.8 && g.CanSell {
				res := b.app.Sell(g.ID, 50)
				if res.OK {
					b.ok("ручная продажа")
					b.logf("  [день %d] 💰 РЫНОК: %s", b.day, res.Message)
				} else {
					b.fail("ручная продажа", res.Message)
				}
				break
			}
		}
	}
	// Любопытный иногда щёлкает тумблер автоторговли.
	if b.style == "curious" && b.day%90 == 0 {
		g := mv.Goods[b.toggleIdx%len(mv.Goods)]
		b.toggleIdx++
		res := b.app.SetAutoTrade(g.ID, !g.Auto)
		if res.OK {
			b.ok("тумблер автоторговли")
			b.logf("  [день %d] 🔁 АВТО: %s", b.day, res.Message)
		} else {
			b.fail("тумблер автоторговли", res.Message)
		}
	}
	// Любопытный иногда закрывает один из своих путей.
	if b.style == "curious" && b.day%180 == 0 && len(mv.Routes) > 0 {
		for _, r := range mv.Routes {
			if r.CanCancel {
				res := b.app.CancelTradeRoute(r.ID)
				if res.OK {
					b.ok("закрытие пути")
					b.logf("  [день %d] 🚫 ПУТЬ ЗАКРЫТ: %s (%s: %s → %s): %s", b.day, r.ID, r.GoodName, r.FromName, r.ToName, res.Message)
				} else {
					b.fail("закрытие пути", res.Message)
				}
				break
			}
		}
	}
}

func (b *playBot) doRoutes() {
	mv := b.app.GetMarket()
	if len(mv.Partners) == 0 || mv.RouteUsed >= mv.RouteCap {
		return
	}
	// Пробуем до 4 товаров и 2 партнёров, пока путь не откроется.
	for attempt := 0; attempt < 8; attempt++ {
		partner := mv.Partners[b.routeAttempt%len(mv.Partners)]
		// Кандидаты: сначала явный излишек, потом дефицит.
		type cand struct {
			id    string
			ratio float64
		}
		var cands []cand
		for _, g := range mv.Goods {
			ratio := 0.0
			if g.Target > 0 {
				ratio = g.Qty / g.Target
			}
			cands = append(cands, cand{id: g.ID, ratio: ratio})
		}
		// Перемешиваем детерминированно: то излишки, то дефицит.
		sort.SliceStable(cands, func(i, j int) bool {
			if b.routeAttempt%2 == 0 {
				return cands[i].ratio > cands[j].ratio
			}
			return cands[i].ratio < cands[j].ratio
		})
		idx := b.routeAttempt % len(cands)
		b.routeAttempt++
		goodID := cands[idx].id
		already := false
		for _, r := range mv.Routes {
			if r.Good == goodID && ((r.FromID == b.id && r.ToID == partner.ID) || (r.FromID == partner.ID && r.ToID == b.id)) {
				already = true
				break
			}
		}
		if already {
			continue
		}
		res := b.app.CreateTradeRoute(partner.ID, goodID)
		if res.OK {
			b.ok("торговый путь открыт")
			b.logf("  [день %d] 🚢 ТОРГОВЫЙ ПУТЬ: %s (партнёр %s, товар %s)", b.day, res.Message, partner.Name, goodID)
			return
		}
		b.fail("попытка пути", res.Message)
	}
}

// ---------- Дипломатия и войны ----------

func (b *playBot) doDiplomacy() {
	dv := b.app.GetDiplomacy()
	if len(dv.Countries) == 0 {
		return
	}
	e := b.app.game.Engine
	p := e.Countries[b.id]
	if p == nil {
		return
	}
	// Войны: ищем мир.
	atWar := 0
	for _, row := range dv.Countries {
		if !row.AtWar {
			continue
		}
		atWar++
		key := fmt.Sprintf("%s-%d", row.ID, row.WarDays)
		if !b.warSeen[row.ID+"-start"] {
			b.warSeen[row.ID+"-start"] = true
			var terms []string
			for _, opt := range row.Peace {
				mark := ""
				if !opt.Available {
					mark = " (" + opt.Reason + ")"
				}
				terms = append(terms, opt.Title+mark)
			}
			b.logf("  [день %d] ⚔ ВОЙНА идёт с %s: перевес %+d, дней %d; условия мира: %s", b.day, row.Name, row.WarScore, row.WarDays, strings.Join(terms, "; "))
		}
		_ = key
		b.tryPeace(row)
	}
	if atWar > 0 {
		return
	}
	sorted := append([]DiploRow(nil), dv.Countries...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Borders != sorted[j].Borders {
			return sorted[i].Borders
		}
		return sorted[i].Relation > sorted[j].Relation
	})
	// Воинственный стиль сам ищет жертву послабее (среди соседей, с кем можно воевать).
	if b.style == "warrior" && b.day >= 60 && b.day%60 == 0 && dv.Army.Total > 0 {
		myPower := dv.Army.Total
		var target *DiploRow
		for i := range sorted {
			row := &sorted[i]
			if !row.Borders || !row.CanWar || row.Ally || row.AtWar {
				continue
			}
			// Атакуем только при явном перевесе, чтобы не повторить судьбу
			// самоуверенного завоевателя, потерявшего столицу.
			if myPower >= row.Army*1.5 {
				if target == nil || row.Army < target.Army {
					target = row
				}
			}
		}
		if target != nil {
			row := *target
			res := b.app.DiplomacyAction("war", row.ID)
			if res.OK {
				b.ok("объявление войны")
				b.logf("  [день %d] ⚔ ОБЪЯВЛЕНА ВОЙНА: %s (наша армия %.0f против %.0f, отношение %+d)", b.day, res.Message, myPower, row.Army, row.Relation)
			} else {
				b.fail("объявление войны", res.Message)
				b.logf("  [день %d] ✗ война с %s не вышла: %s", b.day, row.Name, res.Message)
			}
			return
		}
	}
	// Мирное время: подарки, торговые договоры, союзы.
	sorted = append([]DiploRow(nil), dv.Countries...)
	sort.SliceStable(sorted, func(i, j int) bool {
		// Сначала соседи с наибольшим отношением, потом остальные.
		if sorted[i].Borders != sorted[j].Borders {
			return sorted[i].Borders
		}
		return sorted[i].Relation > sorted[j].Relation
	})
	acted := false
	for _, row := range sorted {
		if acted {
			break
		}
		if row.Borders && row.CanTrade && !row.Partner {
			res := b.app.DiplomacyAction("trade", row.ID)
			b.logDiplo("торговый договор", row.Name, res)
			acted = res.OK
			if acted {
				b.ok("дипломатия")
				return
			}
		}
		if row.Borders && row.CanAlly && !row.Ally {
			res := b.app.DiplomacyAction("ally", row.ID)
			b.logDiplo("союз", row.Name, res)
			acted = res.OK
			if acted {
				b.ok("дипломатия")
				return
			}
		}
		if row.Borders && row.CanGift && row.Relation < 55 && dv.Treasury > 160 {
			res := b.app.DiplomacyAction("gift", row.ID)
			if res.OK {
				b.ok("подарок")
				b.logf("  [день %d] 🎁 ПОДАРОК: %s", b.day, res.Message)
				return
			}
			b.fail("подарок", res.Message)
		}
	}
	// Любопытный иногда пробует подарки/союзы не только соседям.
	if b.style == "curious" && b.day%60 == 0 {
		row := sorted[b.pick(len(sorted), "diplo")]
		if row.CanGift && dv.Treasury > 120 {
			res := b.app.DiplomacyAction("gift", row.ID)
			if res.OK {
				b.ok("подарок")
				b.logf("  [день %d] 🎁 ПОДАРОК: %s", b.day, res.Message)
			}
		}
	}
}

// doCongress — бот голосует на Великом конгрессе (за прогнозируемую сторону)
// и при случае агитирует печеньем.
func (b *playBot) doCongress() {
	dv := b.app.GetDiplomacy()
	cg := dv.Congress
	if !cg.Active {
		return
	}
	if b.congressSeen != cg.Number {
		b.congressSeen = cg.Number
		b.congressLobby = 0
	}
	p := b.app.game.Engine.Countries[b.id]
	if p == nil {
		return
	}
	if !cg.PlayerVoted {
		vote := 1
		if !cg.ForecastPasses {
			vote = -1
		}
		res := b.app.VoteCongress(vote)
		if res.OK {
			b.ok("конгресс: голос")
			forecast := "провалится"
			if cg.ForecastPasses {
				forecast = "примется"
			}
			b.logf("  [день %d] 🌍 КОНГРЕСС №%d: голос %+d по «%s» (прогноз: %s, %.1f против %.1f)", b.day, cg.Number, vote, cg.TopicTitle, forecast, cg.ForecastFor, cg.ForecastAgainst)
		} else {
			b.fail("конгресс: голос", res.Message)
		}
	}
	if cg.CanLobby && b.congressLobby < cg.MaxLobby && p.Treasury > 300 {
		res := b.app.LobbyCongress()
		if res.OK {
			b.congressLobby++
			b.ok("конгресс: агитация")
			b.logf("  [день %d] 🍪 КОНГРЕСС №%d: агитация печеньем (%d/%d)", b.day, cg.Number, b.congressLobby, cg.MaxLobby)
		} else {
			b.fail("конгресс: агитация", res.Message)
		}
	}
}

// doEmpire — бот заключает династические браки, принимает присягу вассалов
// и присоединяет интегрированных.
func (b *playBot) doEmpire() {
	dv := b.app.GetDiplomacy()
	p := b.app.game.Engine.Countries[b.id]
	if p == nil {
		return
	}
	for _, row := range dv.Countries {
		if row.IsVassal && row.CanAnnex {
			res := b.app.DiplomacyAction("annex_vassal", row.ID)
			if res.OK {
				b.ok("аннексия вассала")
				b.logf("  [день %d] 👑 АННЕКСИЯ: %s", b.day, res.Message)
			} else {
				b.fail("аннексия вассала", res.Message)
			}
			return
		}
	}
	for _, row := range dv.Countries {
		if row.CanVassal && !row.IsVassal && !row.IsOverlord {
			res := b.app.DiplomacyAction("vassal", row.ID)
			if res.OK {
				b.ok("вассалитет")
				b.logf("  [день %d] 🏰 ВАССАЛ: %s", b.day, res.Message)
			} else {
				b.fail("вассалитет", res.Message)
			}
			return
		}
	}
	// Растим отношения с самым слабым кандидатом в вассалы: подарки
	// работают и через границу, а присяга требует отношения ≥ 25.
	if p.Treasury >= 250 {
		myPower := p.GDP + dv.Army.Total*400
		var prospect *DiploRow
		for i := range dv.Countries {
			row := &dv.Countries[i]
			if row.AtWar || row.IsVassal || row.IsOverlord || row.OverlordName != "" {
				continue
			}
			if row.Relation >= simulation.VassalMinRelation && row.CanVassal {
				continue
			}
			if (row.GDP+row.Army*400)*1.35 > myPower {
				continue
			}
			if prospect == nil || row.GDP < prospect.GDP {
				prospect = row
			}
		}
		if prospect != nil && prospect.CanGift && prospect.Relation < simulation.VassalMinRelation {
			res := b.app.DiplomacyAction("gift", prospect.ID)
			if res.OK {
				b.ok("подарок")
				b.logf("  [день %d] 🎁 ПОДАРОК БУДУЩЕМУ ВАССАЛУ: %s", b.day, res.Message)
				return
			}
			b.fail("подарок", res.Message)
		}
	}
	if p.Treasury > 300 {
		// Сваху шлём к самому слабому из доступных: с ним потом проще
		// договориться о присяге (и бот проверит вассалитет в плейтесте).
		var brides []DiploRow
		for _, row := range dv.Countries {
			if row.CanMarry && !row.AtWar && !row.IsVassal && !row.IsOverlord {
				brides = append(brides, row)
			}
		}
		sort.SliceStable(brides, func(i, j int) bool {
			if brides[i].GDP != brides[j].GDP {
				return brides[i].GDP < brides[j].GDP
			}
			return brides[i].ID < brides[j].ID
		})
		if len(brides) > 0 {
			row := brides[0]
			res := b.app.DiplomacyAction("marriage", row.ID)
			if res.OK {
				b.ok("династический брак")
				b.logf("  [день %d] 💍 БРАК: %s", b.day, res.Message)
			} else {
				b.fail("династический брак", res.Message)
			}
		}
	}
}

// doCities — бот выбирает уставы своим городам и закладывает городские
// здания сословий, когда казна позволяет.
func (b *playBot) doCities() {
	wm := b.app.GetWorld()
	p := b.app.game.Engine.Countries[b.id]
	if p == nil {
		return
	}
	for _, tile := range wm.Tiles {
		if tile.Owner != b.id || tile.City <= 0 {
			continue
		}
		if res := b.app.SelectTile(tile.Q, tile.R); !res.OK {
			continue
		}
		sel := b.app.GetState().Selected
		if sel == nil {
			b.app.ClearTile()
			continue
		}
		if sel.CitySpecialty == "" && len(sel.CitySpecialtyOptions) > 0 {
			var pick *CitySpecialtyView
			for i := range sel.CitySpecialtyOptions {
				if sel.CitySpecialtyOptions[i].Available {
					pick = &sel.CitySpecialtyOptions[i]
					break
				}
			}
			if pick != nil {
				res := b.app.ChooseCitySpecialty(tile.Q, tile.R, pick.ID)
				if res.OK {
					b.ok("город: устав")
					b.logf("  [день %d] 🏙 УСТАВ ГОРОДА «%s»: %s", b.day, sel.CityName, res.Message)
				} else {
					b.fail("город: устав", res.Message)
				}
				b.app.ClearTile()
				return
			}
		}
		if sel.CityBuildingActive == "" && len(sel.CityBuildOptions) > 0 {
			for _, opt := range sel.CityBuildOptions {
				if opt.CanBuild && p.Treasury >= opt.CostTreasury+150 {
					res := b.app.StartCityBuilding(tile.Q, tile.R, opt.ID)
					if res.OK {
						b.ok("город: здание")
						b.logf("  [день %d] 🏗 ГОРОДСКОЕ ЗДАНИЕ «%s»: %s", b.day, sel.CityName, res.Message)
					} else {
						b.fail("город: здание", res.Message)
					}
					b.app.ClearTile()
					return
				}
			}
		}
		b.app.ClearTile()
	}
}

// doCouncilPetitions — бот выносит проходные петиции сословий на Совет
// и изредка отклоняет заведомо провальные, чтобы обновить список.
func (b *playBot) doCouncilPetitions() {
	st := b.app.GetStates()
	props := st.Council.Petitions
	if len(props) == 0 {
		return
	}
	p := b.app.game.Engine.Countries[b.id]
	if p == nil {
		return
	}
	for _, prop := range props {
		if prop.CanVote && prop.Passes && p.Treasury >= prop.CostTreasury+50 {
			res := b.app.VoteCouncilProposal(prop.ID)
			if res.OK {
				b.ok("петиция")
				b.logf("  [день %d] 📜 ПЕТИЦИЯ СОВЕТА (%s): %s", b.day, prop.EstateName, res.Message)
			} else {
				b.fail("петиция", res.Message)
			}
			return
		}
	}
	if b.day%120 == 0 {
		for _, prop := range props {
			if prop.CanVote && !prop.Passes && prop.YesSeats < 45 {
				res := b.app.DismissCouncilProposal(prop.ID)
				if res.OK {
					b.ok("петиция: отклонена")
					b.logf("  [день %d] 📜 ОТКЛОНЕНА ПЕТИЦИЯ: %s", b.day, prop.Title)
				} else {
					b.fail("петиция: отклонение", res.Message)
				}
				return
			}
		}
	}
}

func (b *playBot) logDiplo(kind, name string, res CommandResult) {
	if res.OK {
		b.logf("  [день %d] 🤝 %s: %s", b.day, strings.ToUpper(kind), res.Message)
	} else {
		b.fail("дипломатия: "+kind, res.Message)
		b.logf("  [день %d] ✗ %s с %s не вышел: %s", b.day, kind, name, res.Message)
	}
}

func (b *playBot) tryPeace(row DiploRow) {
	if len(row.Peace) == 0 {
		return
	}
	var order []string
	switch {
	case row.WarScore >= 45:
		order = []string{"humiliation", "tribute", "indemnity", "goose", "status_quo", "rps", "any_cost", "buyout"}
	case row.WarScore >= 15:
		order = []string{"goose", "indemnity", "status_quo", "tribute", "rps", "any_cost", "buyout", "humiliation"}
	case row.WarScore <= -15:
		order = []string{"status_quo", "buyout", "any_cost", "rps", "goose", "indemnity", "tribute", "humiliation"}
	default:
		order = []string{"status_quo", "goose", "rps", "indemnity", "buyout", "any_cost", "tribute", "humiliation"}
	}
	avail := map[string]PeaceOptionView{}
	for _, o := range row.Peace {
		avail[o.Term] = o
	}
	tried := 0
	for _, term := range order {
		opt, ok := avail[term]
		if !ok || !opt.Available {
			continue
		}
		tried++
		res := b.app.ProposePeace(row.ID, term)
		if res.OK {
			b.ok("мир")
			b.logf("  [день %d] 🕊 МИР с %s: «%s» → %s", b.day, row.Name, opt.Title, res.Message)
			delete(b.warSeen, row.ID+"-start")
			return
		}
		b.logf("  [день %d] 🕊 Мир с %s: «%s» отклонён: %s", b.day, row.Name, opt.Title, res.Message)
		if tried >= 2 {
			break
		}
	}
}

// ---------- Армия ----------

// doBattles — бот следит за активной битвой игрока и выбирает тактику.
func (b *playBot) doBattles() {
	st := b.app.GetState()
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
	if desired == bt.PlayerTactic || !opts[desired] {
		return
	}
	res := b.app.SetBattleTactic(bt.ID, desired)
	if res.OK {
		b.ok("битва: тактика")
		b.logf("  [день %d] ⚔ БИТВА (%d; %d): %s", b.day, bt.Q, bt.R, res.Message)
	} else {
		b.fail("битва: тактика", res.Message)
	}
}

func (b *playBot) doArmy() {
	e := b.app.game.Engine
	p := e.Countries[b.id]
	if p == nil {
		return
	}
	dv := b.app.GetDiplomacy()
	army := dv.Army
	// Сначала собираем полки на одном гексе в один и пополняем потрёпанные.
	for _, a := range army.Armies {
		if a.InBattle || a.Moving {
			continue
		}
		if a.CanMerge {
			res := b.app.MergeArmies(a.ID)
			if res.OK {
				b.ok("объединение полков")
				b.logf("  [день %d] 🛡 ОБЪЕДИНЕНИЕ: %s", b.day, res.Message)
			} else {
				b.fail("объединение полков", res.Message)
			}
			return
		}
		if a.CanReinforce && p.Treasury > a.ReinforceTreasury+120 {
			res := b.app.ReinforceArmy(a.ID)
			if res.OK {
				b.ok("пополнение полка")
				b.logf("  [день %d] 🛡 ПОПОЛНЕНИЕ: %s", b.day, res.Message)
			} else {
				b.fail("пополнение полка", res.Message)
			}
			return
		}
	}
	// Наём полков.
	maxArmies := 3
	if b.style == "warrior" {
		maxArmies = 5
	}
	// Если идёт война — можно держать больше.
	atWar := false
	var enemyID string
	var enemyRow DiploRow
	for _, row := range dv.Countries {
		if row.AtWar {
			atWar = true
			enemyID = row.ID
			enemyRow = row
			break
		}
	}
	if atWar && b.style == "warrior" {
		maxArmies = 6
	}
	if army.CanRaise && army.Count < maxArmies && dv.Treasury > 40 {
		res := b.app.RaiseArmy()
		if res.OK {
			b.ok("найм полка")
			b.logf("  [день %d] 🛡 НАЙМ: %s", b.day, res.Message)
		} else {
			b.fail("найм полка", res.Message)
		}
	}
	wm := b.app.GetWorld()
	enemyCap, hasEnemyCap := wm.Countries[enemyID]
	if !atWar {
		// Вернуть полки домой, если они не на своей земле.
		for _, a := range army.Armies {
			if !a.OnOwn && !a.Moving {
				res := b.app.OrderArmyHome(a.ID)
				if res.OK {
					b.logf("  [день %d] 🏠 ПОЛК ДОМОЙ: %s", b.day, res.Message)
				}
			}
		}
		// Воинственный стиль подтягивает полки к границе с выбранной жертвой.
		_ = enemyRow
		return
	}
	if !hasEnemyCap {
		return
	}
	for _, a := range army.Armies {
		if a.Moving || a.InBattle {
			continue
		}
		// Цель — столица врага, если дойдём; иначе ближайший вражеский гекс.
		targetQ, targetR := enemyCap.CapitalQ, enemyCap.CapitalR
		res := b.app.SelectArmy(a.ID)
		if res.OK {
			res = b.app.OrderSelectedArmy(targetQ, targetR)
		}
		if !res.OK {
			// Столица недостижима — пробуем любой вражеский гекс.
			found := false
			for _, tile := range wm.Tiles {
				if tile.Owner == enemyID {
					if r := b.app.SelectArmy(a.ID); r.OK {
						if r2 := b.app.OrderSelectedArmy(tile.Q, tile.R); r2.OK {
							res = r2
							targetQ, targetR = tile.Q, tile.R
							found = true
							break
						}
					}
				}
			}
			if !found {
				b.app.ClearArmySelection()
				continue
			}
		}
		b.ok("приказ полку")
		b.app.ClearArmySelection()
		b.logf("  [день %d] ⚔ ПРИКАЗ: полк «%s» (%.0f солдат) идёт на (%d,%d) [враг %s, перевес %+d]", b.day, a.Name, a.Strength, targetQ, targetR, enemyRow.Name, enemyRow.WarScore)
	}
}

// ---------- Племена ----------

// doStoneAge — действия бота в Каменном веке: тотем, обряды, охота, рисунки,
// племена. Без них бронза (стадия «Вождество») не откроется.
func (b *playBot) doStoneAge() {
	view := b.app.GetStoneAge()
	if !view.InStoneAge {
		return
	}
	stoneAct := func(kind, target, choice string) bool {
		res := b.app.StoneAgeAction(kind, target, choice)
		if res.OK {
			b.ok("каменный век")
			return true
		}
		b.logf("  [день %d] ⚠ Каменный век: %s (%s)", b.day, res.Message, kind)
		return false
	}
	if view.TotemID == "" {
		totems := []string{"great_goose", "bear", "owl", "bison", "mammoth", "wolf"}
		id := totems[b.pick(len(totems), "totem")]
		if stoneAct("choose_totem", "", id) {
			b.logf("  [день %d] 🔥 ТОТЕМ: «%s»", b.day, id)
		}
		view = b.app.GetStoneAge()
	}
	if view.RitualCooldown == 0 {
		for _, pref := range []string{"goose", "rain", "hunt", "spirits"} {
			done := false
			for _, r := range view.Rituals {
				if r.ID == pref && r.Available {
					done = stoneAct("ritual", "", r.ID)
					break
				}
			}
			if done {
				break
			}
		}
		view = b.app.GetStoneAge()
	}
	if view.ActiveHunt == nil {
		for _, pref := range []string{"cave_goose", "bison", "mammoth", "woolly_rhino", "sabertooth_hamster"} {
			done := false
			for _, h := range view.Hunts {
				if h.ID == pref && h.CanStart {
					done = stoneAct("start_hunt", "", h.ID)
					break
				}
			}
			if done {
				break
			}
		}
		view = b.app.GetStoneAge()
	}
	if view.CanArtist {
		stoneAct("cave_artist", "", "")
		view = b.app.GetStoneAge()
	}
	for _, tr := range view.Tribes {
		coord := fmt.Sprintf("%d:%d", tr.Q, tr.R)
		if view.ActiveHunt == nil && view.HuntHelp == 0 && tr.HelpAvailable {
			stoneAct("tribe_hunt_help", coord, "")
			view = b.app.GetStoneAge()
			break
		}
		if !tr.Kin && tr.KinAvailable {
			stoneAct("tribe_kinship", coord, "")
			view = b.app.GetStoneAge()
			break
		}
		if tr.RitualAvailable && tr.Attitude < 65 {
			stoneAct("tribe_ritual", coord, "")
			view = b.app.GetStoneAge()
			break
		}
	}
}

// doBronzeAge — действия бота в Бронзовом веке: таблички, колесницы, смотр,
// караваны. Без них Античность (стадия «Первая держава») не откроется.
func (b *playBot) doBronzeAge() {
	view := b.app.GetBronzeAge()
	if !view.InBronzeAge {
		return
	}
	bronzeAct := func(kind, target, choice string) bool {
		res := b.app.BronzeAction(kind, target, choice)
		if res.OK {
			b.ok("бронзовый век")
			return true
		}
		b.logf("  [день %d] ⚠ Бронзовый век: %s (%s)", b.day, res.Message, kind)
		return false
	}
	for _, t := range view.Tablets {
		if t.CanInscribe {
			bronzeAct("inscribe_tablet", "", t.ID)
			view = b.app.GetBronzeAge()
			break
		}
	}
	if view.CanBuildChariot && view.Chariots < view.ChariotCap && view.Chariots < 4 {
		bronzeAct("build_chariot", "", "")
		view = b.app.GetBronzeAge()
	}
	if view.CanParade {
		bronzeAct("chariot_parade", "", "")
		view = b.app.GetBronzeAge()
	}
	if view.ActiveCaravan == nil {
		for _, t := range view.Targets {
			if t.CanSend {
				bronzeAct("send_caravan", t.ID, "")
				break
			}
		}
	}
}

// doAntiquityAge — действия бота в Античности: философская школа, мраморные
// шедевры, триумфы и великие посольства.
func (b *playBot) doAntiquityAge() {
	view := b.app.GetAntiquityAge()
	if !view.InAntiquity {
		return
	}
	antAct := func(kind, target, choice string) bool {
		res := b.app.AntiquityAction(kind, target, choice)
		if res.OK {
			b.ok("античность")
			return true
		}
		b.logf("  [день %d] ⚠ Античность: %s (%s)", b.day, res.Message, kind)
		return false
	}
	if view.SchoolID == "" {
		for _, s := range view.Schools {
			if s.CanChoose {
				antAct("choose_school", "", s.ID)
				view = b.app.GetAntiquityAge()
				break
			}
		}
	}
	for _, m := range view.Monuments {
		if m.CanCommission {
			antAct("commission_monument", "", m.ID)
			view = b.app.GetAntiquityAge()
			break
		}
	}
	if view.CanTriumph {
		antAct("hold_triumph", "", "")
		view = b.app.GetAntiquityAge()
	}
	if view.ActiveEmbassy == nil {
		for _, t := range view.Targets {
			if t.CanSend {
				antAct("send_embassy", t.ID, "")
				break
			}
		}
	}
}

// doMedievalAge — действия бота в Средневековье: путь короны, твердыни,
// турниры, великие ярмарки и карантин во время Чёрной смерти.
func (b *playBot) doMedievalAge() {
	view := b.app.GetMedievalAge()
	if !view.InMedieval {
		return
	}
	medAct := func(kind, target, choice string) bool {
		res := b.app.MedievalAction(kind, target, choice)
		if res.OK {
			b.ok("средневековье")
			return true
		}
		b.logf("  [день %d] ⚠ Средневековье: %s (%s)", b.day, res.Message, kind)
		return false
	}
	if view.PathID == "" {
		for _, p := range view.Paths {
			if p.CanChoose {
				medAct("choose_path", "", p.ID)
				view = b.app.GetMedievalAge()
				break
			}
		}
	}
	for _, k := range view.Keeps {
		if k.CanCommission {
			medAct("commission_keep", "", k.ID)
			view = b.app.GetMedievalAge()
			break
		}
	}
	if view.CanTournament {
		medAct("hold_tournament", "", "")
		view = b.app.GetMedievalAge()
	}
	if view.ActiveFair == nil {
		for _, t := range view.Targets {
			if t.CanSend {
				medAct("start_fair", t.ID, "")
				break
			}
		}
	}
	if view.CanQuarantine {
		medAct("quarantine", "", "")
	}
}

// doEarlyModernAge — действия бота в Раннем Новом времени: путь развития,
// стойкость к ереси, институты, королевский заём и колониальная экспедиция.
func (b *playBot) doEarlyModernAge() {
	view := b.app.GetEarlyModernAge()
	if !view.InEarlyModern {
		return
	}
	emAct := func(kind, target, choice string) bool {
		res := b.app.EarlyModernAction(kind, target, choice)
		if res.OK {
			b.ok("раннее новое время")
			return true
		}
		b.logf("  [день %d] ⚠ Раннее Новое время: %s (%s)", b.day, res.Message, kind)
		return false
	}
	if view.PathID == "" {
		for _, p := range view.Paths {
			if p.CanChoose {
				emAct("choose_path", "", p.ID)
				view = b.app.GetEarlyModernAge()
				break
			}
		}
	}
	if view.HeresyStanceID == "" {
		preferred := []string{"tolerate", "suppress"}
		for _, want := range preferred {
			for _, s := range view.HeresyStances {
				if s.ID == want && s.CanChoose {
					emAct("choose_heresy", "", s.ID)
					view = b.app.GetEarlyModernAge()
					break
				}
			}
			if view.HeresyStanceID != "" {
				break
			}
		}
		if view.HeresyStanceID == "" {
			for _, s := range view.HeresyStances {
				if s.CanChoose && s.ID != "lead" {
					emAct("choose_heresy", "", s.ID)
					view = b.app.GetEarlyModernAge()
					break
				}
			}
		}
	}
	for _, inst := range view.Institutions {
		if inst.CanCommission {
			emAct("commission_institution", "", inst.ID)
			view = b.app.GetEarlyModernAge()
			break
		}
	}
	if view.ActiveExpedition == nil && view.CanExpedition {
		emAct("start_expedition", "", "")
		view = b.app.GetEarlyModernAge()
	}
	if view.CanLoan && view.Treasury < 150 && view.InstitutionsBuilt < 4 {
		emAct("take_loan", "", "")
	}
}

// doIndustrialAge — действия бота в «Паре и стали»: путь развития, стойкость
// к рабочему движению, предприятия и железные дороги (только по доступным кнопкам).
func (b *playBot) doIndustrialAge() {
	view := b.app.GetIndustrialAge()
	if !view.InIndustrial {
		return
	}
	indAct := func(kind, target, choice string) bool {
		res := b.app.IndustrialAction(kind, target, choice)
		if res.OK {
			b.ok("Пар и сталь")
			return true
		}
		b.logf("  [день %d] ⚠ Пар и сталь: %s (%s)", b.day, res.Message, kind)
		return false
	}
	if view.PathID == "" {
		for _, p := range view.Paths {
			if p.CanChoose {
				indAct("choose_path", "", p.ID)
				view = b.app.GetIndustrialAge()
				break
			}
		}
	}
	if view.LaborStanceID == "" {
		// Строитель договаривается с рабочими, завоеватель и обыватель вводят
		// потогонную систему — так в плейтесте проверяются и трудовые споры.
		preferred := []string{"sweatshop", "partnership", "soviets"}
		if b.style == "builder" {
			preferred = []string{"partnership", "soviets", "sweatshop"}
		}
		for _, want := range preferred {
			for _, s := range view.LaborStances {
				if s.ID == want && s.CanChoose {
					indAct("choose_labor", "", s.ID)
					view = b.app.GetIndustrialAge()
					break
				}
			}
			if view.LaborStanceID != "" {
				break
			}
		}
	}
	for _, ent := range view.Enterprises {
		if ent.CanCommission {
			indAct("commission_enterprise", "", ent.ID)
			view = b.app.GetIndustrialAge()
			break
		}
	}
	if view.ActiveRailway == nil && view.CanRailway {
		indAct("start_railway", "", "")
	}
	if view.NextThreshold > 0 && view.Progress >= view.NextThreshold {
		indAct("advance_stage", "", "")
	}
}

// doAnxiety — действия бота в «Веке тревог»: трудовые споры, пакты с
// движениями, кампании спокойствия, биржевые заверения и городские работы.
// Вызывается каждый день (спор живёт 10 дней), но действия выбирает только
// по доступным кнопкам.
func (b *playBot) doAnxiety() {
	view := b.app.GetAnxiety()
	if !view.Ready {
		return
	}
	act := func(kind, choice string) bool {
		res := b.app.AnxietyAction(kind, "", choice)
		if res.OK {
			b.ok("Век тревог")
			return true
		}
		b.logf("  [день %d] ⚠ Век тревог: %s (%s)", b.day, res.Message, kind)
		return false
	}
	// Активный трудовой спор: стиль определяет, как бот его решает.
	if d := view.Dispute; d != nil {
		order := []string{"dispute_negotiate", "dispute_concede", "dispute_suppress"}
		if b.style == "warrior" {
			// Завоеватель по чётным дням пробует договориться, по нечётным — разгоняет.
			if b.day%2 == 0 {
				order = []string{"dispute_negotiate", "dispute_suppress", "dispute_concede"}
			} else {
				order = []string{"dispute_suppress", "dispute_negotiate", "dispute_concede"}
			}
		} else if b.style == "builder" {
			order = []string{"dispute_concede", "dispute_negotiate", "dispute_suppress"}
		}
		for _, kind := range order {
			ok := (kind == "dispute_negotiate" && d.CanNegotiate) || (kind == "dispute_concede" && d.CanConcede) || (kind == "dispute_suppress" && d.CanSuppress)
			if ok {
				act(kind, "")
				view = b.app.GetAnxiety()
				break
			}
		}
	}
	// Первый пакт с движением — по стилю партии.
	if view.PactID == "" && view.PactCooldown == 0 {
		want := map[string]string{"builder": "reformers", "warrior": "radicals", "curious": "workers"}[b.style]
		for _, m := range view.Movements {
			if m.ID == want && m.CanChoose {
				act("choose_pact", m.ID)
				view = b.app.GetAnxiety()
				break
			}
		}
	}
	// Действия по одному за раз, с перечитыванием вида после каждого.
	byID := map[string]AnxietyActionView{}
	for _, a := range view.Actions {
		byID[a.ID] = a
	}
	if a, ok := byID["campaign"]; ok && a.CanDo && view.Anxiety >= 45 {
		act("campaign", "")
		view = b.app.GetAnxiety()
		byID = map[string]AnxietyActionView{}
		for _, x := range view.Actions {
			byID[x.ID] = x
		}
	}
	if a, ok := byID["bailout_banks"]; ok && a.CanDo && view.Confidence <= 50 && view.Treasury > 350 {
		act("bailout_banks", "")
		view = b.app.GetAnxiety()
		byID = map[string]AnxietyActionView{}
		for _, x := range view.Actions {
			byID[x.ID] = x
		}
	}
	if a, ok := byID["calm_market"]; ok && a.CanDo && view.Confidence <= 72 && view.Treasury > 120 {
		act("calm_market", "")
		view = b.app.GetAnxiety()
		byID = map[string]AnxietyActionView{}
		for _, x := range view.Actions {
			byID[x.ID] = x
		}
	}
	if a, ok := byID["works_big"]; ok && a.CanDo && view.Sanitation < 48 && view.Treasury > 250 {
		act("works_big", "")
		view = b.app.GetAnxiety()
		byID = map[string]AnxietyActionView{}
		for _, x := range view.Actions {
			byID[x.ID] = x
		}
	}
	if a, ok := byID["works_small"]; ok && a.CanDo && view.Sanitation < 60 {
		act("works_small", "")
	}
}

// doArena — действия бота на «Мировой арене»: мирные конференции великой
// державы и заявление сфер влияния (только по доступным кнопкам).
func (b *playBot) doArena() {
	view := b.app.GetArena()
	if !view.Ready || !view.PlayerGreatPower {
		return
	}
	act := func(kind, target, choice string) bool {
		res := b.app.ArenaAction(kind, target, choice)
		if res.OK {
			b.ok("Мировая арена")
			return true
		}
		b.logf("  [день %d] ⚠ Мировая арена: %s (%s)", b.day, res.Message, kind)
		return false
	}
	summit := func(ids ...string) bool {
		for _, id := range ids {
			for _, a := range view.Actions {
				if a.ID == id && a.CanDo {
					choice := strings.TrimPrefix(a.ID, "summit_")
					if act("summit", "", choice) {
						view = b.app.GetArena()
						return true
					}
				}
			}
		}
		return false
	}
	if view.WorldWarActive {
		switch b.style {
		case "warrior":
			if !summit("summit_reparations") {
				summit("summit_white", "summit_disarmament")
			}
		case "builder":
			if !summit("summit_disarmament", "summit_white") {
				summit("summit_reparations")
			}
		default:
			if !summit("summit_white", "summit_disarmament") {
				summit("summit_reparations")
			}
		}
	} else if view.Tension >= 42 {
		summit("summit_disarmament", "summit_white")
	}
	if view.PlayerGreatPower && view.ClaimCooldown == 0 && view.ClaimsByPlayer < view.MaxClaims && view.Treasury >= view.ClaimCost+80 {
		for _, t := range view.Targets {
			if t.CanClaim && view.Treasury >= t.Cost+60 {
				act("claim_sphere", t.ID, "")
				break
			}
		}
	}
}

// doPower — действия бота во «Власти и смуте»: чистка аппарата, подавление
// смуты, амнистия и обращение к народу (только по доступным кнопкам).
func (b *playBot) doPower() {
	view := b.app.GetPower()
	if !view.Ready {
		return
	}
	act := func(kind string) bool {
		res := b.app.PowerAction(kind)
		if res.OK {
			b.ok("власть")
			return true
		}
		b.logf("  [день %d] ⚠ Власть и смута: %s (%s)", b.day, res.Message, kind)
		return false
	}
	for _, a := range view.Actions {
		if !a.CanDo {
			continue
		}
		switch a.ID {
		case "suppress":
			if view.Turmoil >= 45 {
				act("suppress")
				return
			}
		case "purge":
			if view.Corruption >= 35 {
				act("purge")
				return
			}
		case "amnesty":
			if view.Turmoil >= 25 {
				act("amnesty")
				return
			}
		case "speech":
			if view.Turmoil >= 20 {
				act("speech")
				return
			}
		}
	}
}

func (b *playBot) doTribes() {
	// 0.21: «Племена и союзы» — сначала выполняем доступные поручения племён.
	if qv := b.app.GetTribes("quests"); len(qv.Items) > 0 {
		for _, it := range qv.Items {
			if it.Quest == nil || !it.Quest.CanComplete {
				continue
			}
			if res := b.app.TribeAction("quest", it.Q, it.R); res.OK {
				b.ok("племена")
			} else {
				b.logf("  [день %d] ⚠ Поручение племени: %s (%s)", b.day, res.Message, it.Name)
			}
			break
		}
	}
	wm := b.app.GetWorld()
	own := ownTiles(wm, b.id)
	if len(own) == 0 {
		return
	}
	var frontier []WorldTile
	for _, tile := range wm.Tiles {
		if !tile.HasTribe {
			continue
		}
		for _, o := range own {
			if hexDist(tile.Q, tile.R, o.Q, o.R) <= 1 {
				frontier = append(frontier, tile)
				break
			}
		}
	}
	if len(frontier) == 0 {
		return
	}
	dv := b.app.GetDiplomacy()
	// Как живой игрок (и как ИИ): доводим до присоединения одно племя,
	// а не размазываем подарки по всей границе. Для штурма сравниваем
	// ополчение (ArmyStrength, как в бою), а не только полки.
	bestScore, bestKind := -1, ""
	var bestTile WorldTile
	var bestTribe *TribeView
	for _, tile := range frontier {
		if res := b.app.SelectTile(tile.Q, tile.R); !res.OK {
			continue
		}
		st := b.app.GetState()
		if st.Selected == nil || st.Selected.Tribe == nil {
			b.app.ClearTile()
			continue
		}
		tv := st.Selected.Tribe
		kind, score := "", 0
		switch b.style {
		case "warrior":
			switch {
			case tv.CanJoin:
				kind, score = "join", 50
			case tv.ArmyStrength > tv.TribePower*1.25 && tv.ArmyStrength > 0:
				kind, score = "attack", 30
			case tv.CanTrade && !tv.Trade:
				kind, score = "trade", 20
			case tv.CanGift && dv.Treasury > 100:
				kind, score = "gift", 10
			}
		default:
			switch {
			case tv.CanJoin:
				kind, score = "join", 50
			case tv.CanBuyout && dv.Treasury > 220:
				kind, score = "buyout", 40
			case tv.CanTrade && !tv.Trade:
				kind, score = "trade", 20
			case tv.CanGift && dv.Treasury > 120:
				kind, score = "gift", 10
			case tv.ArmyStrength > tv.TribePower*1.5 && tv.ArmyStrength > 0 && b.style == "curious":
				kind, score = "attack", 5
			}
		}
		if kind != "" {
			score = score*1000 + tv.Attitude
			if score > bestScore {
				bestScore, bestKind, bestTile = score, kind, tile
				copyTv := *tv
				bestTribe = &copyTv
			}
		}
		b.app.ClearTile()
	}
	if bestKind == "" || bestTribe == nil {
		return
	}
	tv := bestTribe
	b.logf("  [день %d] 🏕 ПЛЕМЯ «%s» (нас. %d, сила %.0f, отношение %+d, оценка «%s»): действие %s", b.day, tv.Name, tv.Population, tv.TribePower, tv.Attitude, tv.Assessment, bestKind)
	result := b.app.TribeAction(bestKind, bestTile.Q, bestTile.R)
	if result.OK {
		b.ok("племя: " + bestKind)
		b.logf("      → %s", result.Message)
	} else {
		b.fail("племя: "+bestKind, result.Message)
		b.logf("      → ✗ %s", result.Message)
	}
}

// ---------- Законы, привилегии, двор ----------

// doAlmanac — «Век абсурда»: бот разбирает изобретения, устраивает праздники
// и закладывает великие стройки, когда казна позволяет.
func (b *playBot) doAlmanac() {
	al := b.app.GetAlmanac()
	e := b.app.game.Engine
	p := e.Countries[b.id]
	if p == nil {
		return
	}
	// Изобретения: сразу внедряем (или иногда сдаём в архив для разнообразия).
	for _, inv := range al.Inventions {
		if inv.State != "known" {
			continue
		}
		accept := b.pick(4, "inv:"+inv.ID) != 0
		res := b.app.ResolveInvention(inv.ID, accept)
		if res.OK {
			b.ok("изобретение")
			b.logf("  [день %d] 🔬 %s", b.day, res.Message)
		} else {
			b.fail("изобретение", res.Message)
		}
	}
	// Праздник: если казна с запасом и праздников давно не было.
	if p.Festival == "" && p.FestivalCooldown == 0 && p.Treasury > 500 {
		for _, f := range al.Festivals {
			if !f.CanStart || p.Treasury < f.CostTreasury+250 {
				continue
			}
			res := b.app.StartFestival(f.ID)
			if res.OK {
				b.ok("праздник")
				b.logf("  [день %d] 🎉 %s", b.day, res.Message)
			} else {
				b.fail("праздник", res.Message)
			}
			break
		}
	}
	// Великая стройка: если свободно и казна с запасом.
	if al.WonderOrder == nil && p.Treasury > 900 {
		capTile := e.CapitalTile(p)
		if capTile != nil {
			bv := b.app.GetBuild(capTile.Q, capTile.R)
			for _, w := range bv.Wonders {
				if !w.CanBuild {
					continue
				}
				res := b.app.StartWonder(capTile.Q, capTile.R, w.ID)
				if res.OK {
					b.ok("чудо")
					b.logf("  [день %d] 🏛 %s", b.day, res.Message)
				} else {
					b.fail("чудо", res.Message)
				}
				break
			}
		}
	}
}

// doCourt — бот занимает придворные должности свободными кандидатами.
func (b *playBot) doCourt() {
	p := b.app.game.Engine.Countries[b.id]
	if p == nil || p.Treasury < 120 {
		return
	}
	sv := b.app.GetStates()
	if len(sv.Court.Candidates) == 0 {
		return
	}
	for _, slot := range sv.Court.Slots {
		if slot.Courtier != nil {
			continue
		}
		if p.Treasury < 100 {
			break
		}
		ct := sv.Court.Candidates[0]
		if p.Treasury < ct.Salary*20+60 {
			continue
		}
		res := b.app.AppointCourtier(slot.ID, ct.ID)
		if res.OK {
			b.ok("двор")
			b.logf("  [день %d] 🎩 ДВОР: %s", b.day, res.Message)
			sv = b.app.GetStates()
			continue
		}
		b.fail("двор", res.Message)
		break
	}
}

// doExpeditions — бот снаряжает экспедицию, когда есть деньги и resources.
func (b *playBot) doExpeditions() {
	al := b.app.GetAlmanac()
	if al.Expedition != nil {
		return
	}
	p := b.app.game.Engine.Countries[b.id]
	if p == nil {
		return
	}
	for _, ex := range al.Expeditions {
		if !ex.CanStart || p.Treasury < ex.CostTreasury+200 {
			continue
		}
		res := b.app.StartExpedition(ex.ID)
		if res.OK {
			b.ok("экспедиция")
			b.logf("  [день %d] 🧭 ЭКСПЕДИЦИЯ: %s", b.day, res.Message)
		} else {
			b.fail("экспедиция", res.Message)
		}
		return
	}
}

// doEspionage — бот раз в 120 дней проводит одну шпионскую операцию.
func (b *playBot) doEspionage() {
	dv := b.app.GetDiplomacy()
	esp := dv.Espionage
	if esp.Cooldown > 0 || len(esp.Targets) == 0 {
		return
	}
	p := b.app.game.Engine.Countries[b.id]
	if p == nil || p.Treasury < 200 {
		return
	}
	order := []string{"incite_unrest", "steal_research", "steal_gold", "spread_rumor", "steal_goose", "sabotage_wonder"}
	offset := (b.day / 120) % len(order)
	for k := 0; k < len(order); k++ {
		want := order[(offset+k)%len(order)]
		for _, target := range esp.Targets {
			for _, m := range target.Missions {
				if m.ID != want || !m.Available || m.ChancePct < 45 {
					continue
				}
				res := b.app.RunEspionage(target.ID, m.ID)
				if res.OK {
					b.ok("шпионаж")
					b.logf("  [день %d] 🕵 ШПИОНАЖ (%s): %s", b.day, target.Name, res.Message)
				} else {
					b.fail("шпионаж", res.Message)
				}
				return
			}
		}
	}
}

// doBank — банковская политика бота: берёт один пробный кредит, гасит долг
// при появлении денег или перед сроком, чтобы проверить все ветки банка.
func (b *playBot) doBank() {
	p := b.app.game.Engine.Countries[b.id]
	if p == nil {
		return
	}
	mv := b.app.GetMarket()
	bk := mv.Bank
	if p.Loan != nil {
		if p.Treasury > p.Loan.Principal+250 || (p.Loan.DaysLeft <= 25 && p.Treasury >= p.Loan.Principal) {
			amount := p.Loan.Principal
			res := b.app.RepayLoan(amount)
			if res.OK {
				b.ok("кредит погашен")
				b.logf("  [день %d] 🏦 КРЕДИТ: %s", b.day, res.Message)
			} else {
				b.fail("кредит погашен", res.Message)
			}
		}
		return
	}
	// Один показательный кредит в середине партии (если ставка божеская).
	if b.day == 180 && p.Treasury < 2000 && bk.DailyRatePct < 0.25 {
		for _, o := range bk.Offers {
			if o.Amount == 500 && o.CanTake {
				res := b.app.TakeLoan(o.Amount)
				if res.OK {
					b.ok("кредит взят")
					b.logf("  [день %d] 🏦 КРЕДИТ: %s", b.day, res.Message)
				} else {
					b.fail("кредит взят", res.Message)
				}
				break
			}
		}
	}
}

// doTaxes — налоговая политика бота: при пустой казне повышает ставку,
// при большой казне и довольном народе — снижает.
func (b *playBot) doTaxes() {
	e := b.app.game.Engine
	p := e.Countries[b.id]
	if p == nil || p.TaxCooldown > 0 {
		return
	}
	cur := e.TaxRateOf(p).ID
	want := cur
	mood := e.PublicMood(p)
	switch b.style {
	case "warrior":
		switch {
		case p.Treasury < 120 && mood > 38:
			want = simulation.TaxDraconian
		case p.Treasury < 500 && mood > 45 && cur == simulation.TaxNormal:
			want = simulation.TaxHigh
		case p.Treasury > 1500 && mood < 60 && cur != simulation.TaxNormal:
			want = simulation.TaxNormal
		}
	default:
		switch {
		case p.Treasury < 150 && mood > 42 && cur == simulation.TaxNormal:
			want = simulation.TaxHigh
		case p.Treasury < 40 && mood > 48 && cur == simulation.TaxHigh:
			want = simulation.TaxDraconian
		case p.Treasury > 900 && (cur == simulation.TaxHigh || cur == simulation.TaxDraconian) && mood < 65:
			want = simulation.TaxNormal
		case p.Treasury > 2500 && cur == simulation.TaxNormal && mood > 68:
			want = simulation.TaxLow
		}
	}
	if want == cur {
		return
	}
	res := b.app.SetTaxRate(string(want))
	if res.OK {
		b.ok("налоговая ставка")
		b.logf("  [день %d] 💸 НАЛОГИ: %s", b.day, res.Message)
	} else {
		b.fail("налоги", res.Message)
	}
}

func (b *playBot) doLaws() {
	dv := b.app.GetDiplomacy()
	lv := b.app.GetLaws()
	if lv.Enacting == "" {
		activeGroups := map[string]bool{}
		for _, law := range lv.Laws {
			if law.Active {
				activeGroups[law.Group] = true
			}
		}
		for _, law := range lv.Laws {
			if law.Active || !law.Available || activeGroups[law.Group] {
				continue
			}
			// Берём первый доступный закон (по стилю — разные).
			low := strings.ToLower(law.Effects + " " + law.Name)
			if b.style == "warrior" && !strings.Contains(low, "войск") && !strings.Contains(low, "арми") && !strings.Contains(low, "налог") {
				continue
			}
			if b.style == "builder" && (strings.Contains(low, "войн") || strings.Contains(low, "повинност")) && b.day < 300 {
				continue
			}
			res := b.app.EnactLaw(law.ID)
			if res.OK {
				b.ok("закон")
				b.logf("  [день %d] ⚖ ЗАКОН: %s (%d дн.)", b.day, res.Message, law.Days)
			} else {
				b.fail("закон", res.Message)
			}
			break
		}
	}
	sv := b.app.GetStates()
	if sv.Treasury > 230 && len(sv.Privileges) > 0 {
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
			res := b.app.GrantPrivilege(pv.ID)
			if res.OK {
				b.ok("привилегия")
				b.logf("  [день %d] 🎖 ПРИВИЛЕГИЯ: %s (%s)", b.day, res.Message, pv.Mods)
			} else {
				b.fail("привилегия", res.Message)
			}
		}
	}
	// Смена правления — один раз, если разбогатели.
	if b.day == 450 && sv.CanChangeGov && sv.Treasury > 600 {
		for _, g := range sv.Governments {
			if g.Current || !g.Allowed {
				continue
			}
			if b.style == "warrior" && !strings.Contains(g.Mods, "войск") {
				continue
			}
			res := b.app.ChangeGovernment(g.ID)
			if res.OK {
				b.ok("смена правления")
				b.logf("  [день %d] 👑 ПРАВЛЕНИЕ: %s (%s)", b.day, res.Message, g.Mods)
			} else {
				b.fail("смена правления", res.Message)
			}
			break
		}
	}
	// Ярмарка на неспокойном гексе.
	wm := b.app.GetWorld()
	for _, tile := range wm.Tiles {
		if tile.Owner == b.id && tile.Unrest >= 25 {
			res := b.app.HoldFair(tile.Q, tile.R)
			if res.OK {
				b.ok("ярмарка")
				b.logf("  [день %d] 🎪 ЯРМАРКА на (%d,%d) (обида %d): %s", b.day, tile.Q, tile.R, tile.Unrest, res.Message)
			} else {
				b.fail("ярмарка", res.Message)
			}
			break
		}
	}
	_ = dv
}

// ---------- Отчёты ----------

func (b *playBot) report() {
	e := b.app.game.Engine
	p := e.Countries[b.id]
	if p == nil {
		return
	}
	st := b.app.GetState()
	ov := st.Overview
	if ov == nil {
		ov = &OverviewView{}
	}
	mv := b.app.GetMarket()
	cv := b.app.GetChronicle()
	wars := 0
	for _, row := range b.app.GetDiplomacy().Countries {
		if row.AtWar {
			wars++
		}
	}
	b.logf("== ДЕНЬ %d (%s) | %s | казна %.0f | ВВП %.0f | насел. %d | смех %.0f | техн. %d | %s | полки %.0f (%d, лимит %d) | войны %d | пути %d/%d | довольство %.0f",
		st.Day, st.Date, st.Era, p.Treasury, p.GDP, p.Population, p.LaughPoints, len(p.Techs),
		researchLine(st.Research), b.app.GetDiplomacy().Army.Total, len(b.app.GetDiplomacy().Army.Armies), b.app.GetDiplomacy().Army.Limit,
		wars, mv.RouteUsed, mv.RouteCap, ov.Mood)
	var goals []string
	for _, g := range cv.Goals {
		if g.Done {
			goals = append(goals, "✓ "+g.Title)
		} else if g.Target > 0 {
			goals = append(goals, fmt.Sprintf("%s %.0f/%.0f%s", g.Title, g.Current, g.Target, g.Unit))
		}
	}
	b.logf("  Цели: %s", strings.Join(goals, " · "))

	// Цены: показываем отклонения от базовой и товары с движением по путям.
	type dev struct {
		abs  float64
		text string
	}
	var devs []dev
	for _, g := range mv.Goods {
		rel := (g.Price/g.BasePrice - 1) * 100
		if math.Abs(rel) >= 10 || g.RouteVolume > 0.05 || g.Matched > 0.05 {
			extra := ""
			if g.RouteVolume > 0.05 {
				extra = fmt.Sprintf(", путь %.1f", g.RouteVolume)
			}
			if math.Abs(g.Pressure) >= 0.1 {
				extra += fmt.Sprintf(", давление %+.2f", g.Pressure)
			}
			devs = append(devs, dev{abs: math.Abs(rel), text: fmt.Sprintf("%s %.1f (%+.0f%%, спрос %.1f/предл. %.1f%s)", g.Name, g.Price, rel, g.BuyVolume, g.SellVolume, extra)})
		}
	}
	sort.SliceStable(devs, func(i, j int) bool { return devs[i].abs > devs[j].abs })
	if len(devs) > 6 {
		devs = devs[:6]
	}
	var texts []string
	for _, d := range devs {
		texts = append(texts, d.text)
	}
	if len(texts) == 0 {
		b.logf("  Цены: все товары в пределах ±10%% от базовой")
	} else {
		b.logf("  Цены: %s", strings.Join(texts, "; "))
	}
	floorN, ceilN, midN := 0, 0, 0
	sumRatio := 0.0
	for _, g := range mv.Goods {
		r := g.Price / g.BasePrice
		sumRatio += r
		switch {
		case r <= 0.42:
			floorN++
		case r >= 2.4:
			ceilN++
		default:
			midN++
		}
	}
	if len(mv.Goods) > 0 {
		b.logf("  Цены-сводка: на дне %d, в середине %d, на потолке %d, средняя к базе ×%.2f", floorN, midN, ceilN, sumRatio/float64(len(mv.Goods)))
	}
	b.logf("  Рынок за день: оборот %.0f | свопы %.1f | мир: куплено %.1f, продано %.1f | по путям %.1f | сделок в ленте %d | авто вкл. %d/%d",
		mv.TradeValue, sumMatched(mv), sumWorldBought(mv), sumWorldSold(mv), mv.RouteVolume, len(mv.Deals), mv.AutoEnabled, len(mv.Goods))
	if len(mv.TaxOptions) > 0 {
		b.logf("  Бюджет: ставка «%s» | налоги городов +%.1f, подушная +%.1f, договоры +%.1f, законы +%.1f | содержание −%.1f, армия −%.1f | сальдо %+.1f/день | смена через %d дн.",
			mv.TaxTitle, mv.IncomeCity, mv.IncomePoll, mv.IncomePartners, mv.IncomeLaws, mv.AdminCost, mv.ExpenseArmy, mv.NetBudget, mv.TaxCooldown)
	}
	if len(mv.Routes) > 0 {
		var rs []string
		for _, r := range mv.Routes {
			own := ""
			if r.CanCancel {
				if r.Exporting {
					own = " [наша: экспорт]"
				} else {
					own = " [наша: импорт]"
				}
			}
			rs = append(rs, fmt.Sprintf("%s %s → %s (%s): объём %.1f, вчера %.1f по %.2f%s", r.ID, r.FromName, r.ToName, r.GoodName, r.Volume, r.LastQty, r.LastPrice, own))
		}
		b.logf("  Пути: %s", strings.Join(rs, " | "))
	}
	if len(cv.News) > 0 {
		n := len(cv.News)
		if n > 4 {
			n = 4
		}
		b.logf("  📰 Газета: %s", strings.Join(cv.News[:n], " | "))
	}
	if len(ov.ActiveMemes) > 0 {
		b.logf("  Мемы: %s", strings.Join(ov.ActiveMemes, ", "))
	}
	if len(ov.GreatPeople) > 0 {
		b.logf("  Великие люди: %s", strings.Join(ov.GreatPeople, ", "))
	}
	if len(ov.Crises) > 0 {
		b.logf("  Кризисы: %s", strings.Join(ov.Crises, ", "))
	}
}

func researchLine(r ResearchView) string {
	if r.ID == "" {
		return "исследование не выбрано"
	}
	return fmt.Sprintf("иссл. «%s» %d%%", r.Name, r.Percent)
}

func sumMatched(mv MarketView) float64 {
	s := 0.0
	for _, g := range mv.Goods {
		s += g.Matched
	}
	return s
}
func sumWorldBought(mv MarketView) float64 {
	s := 0.0
	for _, g := range mv.Goods {
		s += g.WorldBought
	}
	return s
}
func sumWorldSold(mv MarketView) float64 {
	s := 0.0
	for _, g := range mv.Goods {
		s += g.WorldSold
	}
	return s
}

func (b *playBot) finalReport() {
	e := b.app.game.Engine
	p := e.Countries[b.id]
	st := b.app.GetState()
	b.logf("")
	b.logf("---------------- ИТОГИ СЦЕНАРИЯ «%s» ----------------", b.title)
	if p == nil {
		return
	}
	growth := func(start, end float64) string {
		if start <= 0 {
			return fmt.Sprintf("%.0f", end)
		}
		return fmt.Sprintf("%.0f → %.0f (×%.2f)", start, end, end/start)
	}
	b.logf("День: %d (%s) · эпоха: %s → %s · гексов: %d → %d",
		e.Time, st.Date, b.startEra, p.Era.String(), b.startTiles, len(e.World.TilesByOwner(p.ID)))
	b.logf("ВВП: %s · население: %s · казна: %s · смех: %.0f",
		growth(b.startGDP, p.GDP), growth(float64(b.startPop), float64(p.Population)), growth(b.startTreas, p.Treasury), p.LaughPoints)
	b.logf("Технологий: %d · мутаций: %d · законов: %d · идей: %d · достижений: %d · великих людей: %d · городов: %d",
		len(p.Techs), len(p.Mutations), len(p.Laws), len(p.Ideas), len(p.Achievements), len(p.GreatPeople), countCitiesAt(e.World, p.ID))
	var estParts []string
	for _, st := range p.Estates {
		name := st.ID
		if def, ok := simulation.LookupEstate(st.ID); ok {
			name = def.Name
		}
		estParts = append(estParts, fmt.Sprintf("%s %.0f%%", name, st.Share*100))
	}
	drift := "стоит"
	if _, _, from, to, gap := e.EstateDrift(p); gap >= simulation.EstateMigrateMinGap {
		drift = from + " → " + to
	}
	b.logf("Демография: прирост %.1f/день · за перепись %+d · переехало внутри страны %d · соцлифт: %s",
		e.PopulationGrowthPerDay(p), p.PopGrowthLast, p.PopInternalMoved, drift)
	b.logf("Сословия: %s", strings.Join(estParts, ", "))
	worldWonders := 0
	for _, tile := range e.World.Tiles {
		if tile.Wonder != "" {
			worldWonders++
		}
	}
	al := b.app.GetAlmanac()
	b.logf("Век абсурда: изобретений внедрено %d, в архиве %d, ждут решения %d; праздников устроено %d; чудес у вас %d (в мире %d), строится: %v",
		len(p.Inventions), len(p.ArchivedInventions), len(p.KnownInventions), p.FestivalsHeld,
		e.CountryWonders(p.ID), worldWonders, func() string {
			if al.WonderOrder == nil {
				return "нет"
			}
			return fmt.Sprintf("%s (%d дн.)", al.WonderOrder.Title, al.WonderOrder.DaysLeft)
		}())
	loanInfo := "нет"
	if p.Loan != nil {
		loanInfo = fmt.Sprintf("%.0f казны под %.2f%%/день, %d дн., продлений %d", p.Loan.Principal, p.Loan.DailyRate*100, p.Loan.DaysLeft, p.Loan.Restructured)
	}
	b.logf("Совет и банк: одобрено Советом реформ %d; кредитов взято %d, погашено %d, продлений %d; текущий кредит: %s",
		p.CouncilApproved, p.LoansTaken, p.LoansRepaid, p.LoanDefaults, loanInfo)
	svCourt := b.app.GetStates()
	b.logf("Двор, интриги и экспедиции: должностей %d/%d (жалованье %.2f/день); шпионаж: успехов %d, провалов %d; экспедиций завершено %d, диковин %d/%d",
		svCourt.Court.Filled, svCourt.Court.Total, svCourt.Court.Salary,
		p.SpySuccesses, p.SpyFailures, p.ExpeditionsDone, len(p.Relics), len(simulation.ExpeditionCatalog()))
	if b.firstVictoryDay > 0 {
		b.logf("Первая победа: день %d (%s)", b.firstVictoryDay, b.firstVictoryTxt)
	} else {
		b.logf("Победы за %d дней не случилось", e.Time)
	}
	var ach []string
	for _, id := range p.Achievements {
		ach = append(ach, id)
	}
	var mutations []string
	for _, id := range p.Mutations {
		mutations = append(mutations, id)
	}
	b.logf("Достижения (%d): %s", len(p.Achievements), strings.Join(ach, ", "))
	b.logf("Мутации (%d): %s", len(p.Mutations), strings.Join(mutations, ", "))
	b.logf("Действия игрока:")
	var kinds []string
	for k := range b.actions {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	for _, k := range kinds {
		b.logf("  %-28s %d", k, b.actions[k])
	}
	b.logf("Отказы и ошибки команд:")
	var fails []string
	for k := range b.failures {
		fails = append(fails, k)
	}
	sort.Strings(fails)
	if len(fails) == 0 {
		b.logf("  (нет)")
	}
	for i, k := range fails {
		if i >= 25 {
			b.logf("  … и ещё %d видов", len(fails)-i)
			break
		}
		b.logf("  %-70s %d", k, b.failures[k])
	}
	b.logf("Шум в хронике: записей о других странах %d (в журнал не выводились); кризисных новостей мира %d", b.foreignChronicle, b.crisisNews)
	b.logf("Дилеммы: всего %d, разных %d", sumMap(b.dilemmaCounts), len(b.dilemmaCounts))
	var dNames []string
	for k := range b.dilemmaCounts {
		dNames = append(dNames, k)
	}
	sort.Strings(dNames)
	for _, k := range dNames {
		b.logf("  %-55s ×%d", k, b.dilemmaCounts[k])
	}
}

func countCitiesAt(w *simulation.World, id string) int {
	if w == nil {
		return 0
	}
	n := 0
	for _, t := range w.Tiles {
		if t.Owner == id && t.City > 0 {
			n++
		}
	}
	return n
}

func sumMap(m map[string]int) int {
	s := 0
	for _, v := range m {
		s += v
	}
	return s
}
