package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// TestSettledHeadlessPlaytest — «новичок, который уже немного освоился»:
// второй-третий вечер в Unserious EcoSim. Основы он понимает — наука,
// стройка, законы, полки, дипломатия, цели и окна эпох, — но в сложные
// системы (торговые пути, биржа, шпионаж, придворные должности, тонкости
// мировой арены) пока не лезет.
//
// Отличие от чистого новичка (TestNewbieHeadlessPlaytest):
//   - сам выбирает курс державы осознанно, глядя на все пять карточек,
//     и не боится военного или индустриального пути;
//   - проходит окна эпох (обряды, таблички, колесницы, школы, турниры,
//     институты) — так открываются следующие эпохи;
//   - принимает законы и привилегии, голосует за петиции, назначает
//     наследника, коронуется и пресекает заговор;
//   - строит охотнее, покупает инструменты на рынке, держит полки,
//     а для военного курса — воюет и берёт земли.
//
// Запуск:
//
//	$env:ECOSIM_SETTLED_PLAYTEST='1'; go test ./cmd/desktop -run TestSettledHeadlessPlaytest -v
//
// Отчёт пишется в %TEMP%/settled_playtest_report.txt (или ECOSIM_SETTLED_OUT).
func TestSettledHeadlessPlaytest(t *testing.T) {
	if os.Getenv("ECOSIM_SETTLED_PLAYTEST") == "" {
		t.Skip("set ECOSIM_SETTLED_PLAYTEST=1 to run the settled playtest")
	}
	days := 720
	if v := strings.TrimSpace(os.Getenv("ECOSIM_SETTLED_DAYS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	outPath := os.Getenv("ECOSIM_SETTLED_OUT")
	if outPath == "" {
		outPath = filepath.Join(os.TempDir(), "settled_playtest_report.txt")
	}
	pickIdx := 0
	if v := strings.TrimSpace(os.Getenv("ECOSIM_SETTLED_PICK")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			pickIdx = n
		}
	}
	b := &settledBot{
		t: t, days: days, pickIdx: pickIdx,
		failures:       map[string]int{},
		tipsSeen:       map[string]int{},
		tipCounts:      map[string]int{},
		buildNames:     map[string]int{},
		dilemmaChoices: map[string]int{},
		seenEraActions: map[string]bool{},
		seenMarket:     map[string]bool{},
	}
	b.run()
	if err := os.WriteFile(outPath, []byte(b.log.String()), 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}
	t.Logf("settled playtest report written to %s (%d bytes)", outPath, b.log.Len())
	if len(b.failures) > 0 {
		t.Errorf("settled playtest got unexpected command failures: %s", failureSummary(b.failures))
	}
}

// settledPickCourse — осознанный выбор курса «игроком, который уже немного
// освоился»: он знает, что полки можно нанимать, а за «Паровым двигателем»
// стоит потерпеть до Нового времени, поэтому рассматривает все пять путей
// и выбирает тот, что идёт его стране.
func settledPickCourse(card CountryCard) newbieCourseChoice {
	switch card.Archetype {
	case "Торговцы":
		return newbieCourseChoice{simulation.VictoryDiplomacy, "Дипломатическая победа",
			"торговцы умеют договариваться: буду дарить подарки и заключать торговые договоры и союзы, пока не объединю мир"}
	case "Мореходы":
		return newbieCourseChoice{simulation.VictoryScience, "Научная гегемония",
			"мореходам нужны звёзды, карты и компас — поведу страну в учёные"}
	case "Мастера":
		return newbieCourseChoice{simulation.VictoryIndustrial, "Индустриальная держава",
			"мастера уже мечтают о паровом двигателе — дотянусь до Нового времени, а там и до первого места по ВВП"}
	case "Рудокопы":
		return newbieCourseChoice{simulation.VictoryMilitary, "Военная гегемония",
			"у меня железо и уголь, а нанимать полки я уже умею — возьму четверть мира"}
	case "Кочевники":
		return newbieCourseChoice{simulation.VictoryMilitary, "Военная гегемония",
			"вольные наездники и большие города — соберу полки и пойду за землями"}
	case "Лесорубы":
		return newbieCourseChoice{simulation.VictoryIndustrial, "Индустриальная держава",
			"лес — топливо для машин: дожму науку до парового двигателя"}
	default: // Земледельцы и все, кого игрок не распознал
		return newbieCourseChoice{simulation.VictoryLaugh, "Цивилизация юмористов",
			"сытые и довольные люди чаще смеются — устрою праздники и ярмарки"}
	}
}

type settledBot struct {
	t       *testing.T
	app     *App
	days    int
	pickIdx int

	day        int
	pid        string
	card       CountryCard
	course     newbieCourseChoice
	capQ, capR int

	log        strings.Builder
	failures   map[string]int
	milestones []string
	lastEra    string
	eraStart   string

	tipsSeen       map[string]int
	tipCounts      map[string]int
	tipLog         []string
	firstTipDay    int
	advisorIdle    int
	totalTipsShown int

	buildAttempts, buildSuccess int
	buildNames                  map[string]int
	firstBuildDay               int
	lastBuildDay                int

	armyAttempts, armyRaised  int
	warsDeclared, warsEnded   int
	battlesFought, battlesWon int
	firstArmyDay              int
	seenMarket                map[string]bool
	toolsBoughtViaMarket      bool
	lastWarDeclareDay         int
	warLog                    []string

	scienceManualPicks, scienceStallDays, lastScienceHelpDay int
	lastMentorActionDay                                      int
	dilemmas, ideas, allyCalls, signs, crises                int
	firstDilemmaDay, firstSignDay, firstCrisisDay            int
	dilemmaChoices                                           map[string]int
	lawsEnacted, privilegesGranted, petitionsVoted           int
	dynastyActions, eraActions                               int
	seenEraActions                                           map[string]bool
	lastLawDay, lastPrivDay, lastDynastyDay                  int
	lowTreasuryDays                                          int
	zeroIncomeShown                                          bool
	gameOver                                                 bool
	finalView                                                *GameOverView
	diploPartnerRowsStart                                    int
}

func (b *settledBot) logf(format string, args ...any) {
	b.log.WriteString(fmt.Sprintf(format, args...))
	b.log.WriteByte('\n')
}

func (b *settledBot) fail(kind, msg string) {
	b.failures[kind+": "+msg]++
	b.logf("  ⚠ [ОШИБКА КОМАНДЫ] %s: %s", kind, msg)
}

func (b *settledBot) milestone(day int, text string) {
	b.milestones = append(b.milestones, fmt.Sprintf("день %d: %s", day, text))
}

func (b *settledBot) state() State { return b.app.GetState() }

func (b *settledBot) mentorTaskPending(id string) bool {
	st := b.app.GetState()
	if st.Mentor.Total == 0 {
		return false
	}
	for _, mt := range st.Mentor.Tasks {
		if mt.ID == id && !mt.Done {
			return true
		}
	}
	return false
}

func (b *settledBot) run() {
	t := b.t
	app := NewApp(t.TempDir(), 42, "")
	b.app = app
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	b.logf("======================================================================")
	b.logf("ТЕСТОВЫЙ РАН «НОВИЧКА, КОТОРЫЙ УЖЕ НЕМНОГО ОСВОИЛСЯ»: «второй вечер в Unserious EcoSim»")
	b.logf("Старт: экран выбора страны, сложность по умолчанию «Спокойная» (рекомендуется),")
	b.logf("нравы: ИИ %s, события %d%%, дилеммы %d%%, наука %d%%, стран %d, seed %d",
		st.Settings.Aggression, st.Settings.EventRate, st.Settings.DilemmaRate, st.Settings.ResearchRate, len(st.Countries), st.Seed)
	if len(st.Countries) == 0 {
		t.Fatal("no countries on selection screen")
	}
	if b.pickIdx >= len(st.Countries) {
		b.pickIdx = 0
	}
	card := st.Countries[b.pickIdx]
	b.card = card
	b.course = settledPickCourse(card)
	b.logf("Выбор страны: карточка №%d «%s» — %s, население %d, ВВП %.0f, казна %.0f, эпоха «%s».",
		b.pickIdx+1, card.Name, card.Archetype, card.Population, card.GDP, card.Treasury, card.Era)
	b.logf("Мысль игрока: «Первый вечер я разобрался, что к чему: наука (3), стройка, законы (5), полки в „Дипломатии“ (6), цели в „Хронике“ (2). Теперь попробую осознанно».")
	b.logf("Курс державы (выберу сам, когда наставник откроет «Цели»): %s — «%s».", b.course.Title, b.course.Reason)
	if res := app.StartGame(card.ID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	b.pid = card.ID
	st = app.GetState()
	if st.Welcome {
		b.logf("\n[День 0] Приветственное окно с первыми шагами показано (Welcome=true) — закрываю, я это уже видел.")
		app.DismissWelcome()
		st = app.GetState()
	}
	app.mu.Lock()
	player := app.game.Engine.Countries[b.pid]
	b.capQ, b.capR = player.CapitalQ, player.CapitalR
	app.mu.Unlock()
	for _, row := range app.GetDiplomacy().Countries {
		if row.Partner || row.Ally {
			b.diploPartnerRowsStart++
		}
	}
	b.eraStart = st.Era
	b.lastEra = st.Era
	b.logf("Столица на карте: гекс (%d; %d). В шапке: эпоха «%s», день %d, казна %.0f, смех %.0f.",
		b.capQ, b.capR, st.Era, st.Day, st.Stats.Treasury, st.Stats.Laugh)
	b.logf("Автовыбор науки: %v; советы при старте: %v.", st.Settings.AutoResearch, st.Settings.ShowTips)
	b.logf("Мысль игрока: «Меню „Эпохи“ открывает окна веков — заглядываю туда, когда советник зовёт. В придворные должности и шпионаж пока не лезу».")

	// День 0: выбираем первую технологию, как в прошлый раз.
	b.doResearchDay0(st)
	b.logf("Мысль игрока: «Стройка, законы, полки — знакомо; теперь не забрасываю их после первого раза».")

	// ===== Основной цикл по дням =====
	stageSig := func(s State) string {
		return fmt.Sprintf("%d-%d-%d-%d-%d-%d", s.Stone.Stage, s.Bronze.Stage, s.Antiquity.Stage, s.Medieval.Stage, s.EarlyModern.Stage, s.Industrial.Stage)
	}
	lastStages := stageSig(st)
	for day := 1; day <= b.days; day++ {
		b.day = day
		app.game.Tick()
		b.handlePending()
		st = app.GetState()
		if sig := stageSig(st); sig != lastStages {
			b.logf("  [день %d] 🏛 Стадии эпох (кам-брон-ант-сред-рн-инд): %s", day, sig)
			lastStages = sig
		}
		if b.finalView != nil {
			b.logFinal(day)
			break
		}
		if st.GameOver != nil {
			g := *st.GameOver
			b.finalView = &g
			b.logFinal(day)
			break
		}
		b.observeAdvisor(st)
		b.doBattles()
		b.doMentor(st)
		b.doScience(st)
		if day%5 == 0 {
			b.doEra()
			b.doArmy()
			b.doCouncil()
			b.doDiplomacy()
		}
		if day%10 == 0 {
			b.doBuild()
		}
		if day%30 == 0 {
			b.doLaws()
			b.doDynasty()
			b.doMarket()
		}
		if st.Era != b.lastEra {
			b.milestone(day, fmt.Sprintf("эпоха сменилась: «%s» → «%s»", b.lastEra, st.Era))
			b.logf("  [день %d] 🕰 Эпоха сменилась: «%s» → «%s»!", day, b.lastEra, st.Era)
			b.lastEra = st.Era
		}
		if st.Stats.Treasury < 30 {
			b.lowTreasuryDays++
			if !b.zeroIncomeShown && b.lowTreasuryDays >= 5 {
				b.zeroIncomeShown = true
				b.logf("  [день %d] 💸 Казна почти пуста (%.1f) уже несколько дней. Советник: %s", day, st.Stats.Treasury, advisorTitles(st.Advisor))
			}
		}
		if day%30 == 0 {
			sv := app.GetScience()
			bv := app.GetBuild(b.capQ, b.capR)
			b.logf("  ---- [день %d] %s | эпоха: %s | казна %.0f | смех %.0f | ВВП %.0f | население %d | наука: %s (%d%%) | технологии %d/%d | полков %d | войны %d | стройка в столице: %d в очереди | советов сегодня %d",
				day, st.Date, st.Era, st.Stats.Treasury, st.Stats.Laugh, st.Stats.GDP, st.Stats.Population,
				researchName(st), st.Research.Percent, sv.TechCount, sv.TechTotal, st.Stats.ArmyCount, st.Stats.WarCount, len(bv.Queue), len(st.Advisor))
		}
		// Действия внутри дня тоже могут принести победу; stateLocked
		// «защёлкивает» финал при первом emit, поэтому проверяем напрямую.
		if b.finalView == nil {
			app.mu.Lock()
			wID, wKind := app.game.Engine.Victory()
			if wID != "" && !app.continueAfterVictory {
				b.finalView = app.gameOverLocked(player, wID, wKind)
			}
			app.mu.Unlock()
		}
		if b.finalView != nil {
			b.logFinal(day)
			break
		}
	}
	b.report()
}

func (b *settledBot) logFinal(day int) {
	if b.finalView == nil {
		return
	}
	b.gameOver = true
	g := b.finalView
	b.logf("\n🏁 [день %d] ФИНАЛ: %s — %s", day, g.Title, g.Subtitle)
	b.logf("      Итоги: дней %d, эпоха %s, гексов %d, население %d, ВВП %.0f, казна %.0f, технологий %d/%d, законов %d, идей %d, достижений %d/%d",
		g.Days, g.Era, g.Tiles, g.Population, g.GDP, g.Treasury, g.Techs, g.TechsTotal, g.Laws, g.Ideas, g.Achievements, g.AchievementsTotal)
	b.milestone(day, "финал: "+g.Title+" ("+g.Kind+")")
}

// doResearchDay0 — как в первый вечер: открыть «Науку» и взять первую
// доступную тему, если автовыбор ещё не выбрал сам.
func (b *settledBot) doResearchDay0(st State) {
	if st.Research.ID != "" {
		b.logf("\n[Наука] Игра сама выбрала исследование «%s» (автовыбор включён).", st.Research.Name)
		return
	}
	sv := b.app.GetScience()
	var pick *TechNode
	if sv.Recommended != nil {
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
		b.logf("\n[Наука] Открыл древо: доступных технологий почему-то нет.")
		return
	}
	res := b.app.SetResearch(pick.ID)
	if !res.OK {
		b.fail("наука", res.Message)
		return
	}
	b.scienceManualPicks++
	b.lastScienceHelpDay = 0
	b.logf("\n[Наука] Открыл древо (3): советник рекомендует «%s» (стоимость %.0f) — беру в один клик. %s", pick.Name, pick.Cost, pick.Description)
}

func (b *settledBot) handlePending() {
	for iter := 0; iter < 8; iter++ {
		st := b.app.GetState()
		if st.GameOver != nil {
			g := *st.GameOver
			b.finalView = &g
			return
		}
		if st.Arena.PendingCrisis != nil {
			cr := st.Arena.PendingCrisis
			b.crises++
			if b.firstCrisisDay == 0 {
				b.firstCrisisDay = b.day
			}
			choice, choiceText := "yield", "уступить (страшно, но спокойнее)"
			if cr.CanCompromise && st.Stats.Treasury >= simulationCrisisCost() {
				choice, choiceText = "compromise", "предложить компромисс (заплатить 30 казны и договориться)"
			}
			b.logf("  [день %d] 🌍 МИРОВОЙ КРИЗИС «%s»: %s", b.day, cr.Title, cr.Text)
			b.logf("      Игрок: «Помню, что компромисс за 30 казны — самый безопасный; выбираю: %s».", choiceText)
			res := b.app.ArenaAction("crisis", "", choice)
			if !res.OK {
				res2 := b.app.ArenaAction("crisis", "", "yield")
				if !res2.OK {
					b.fail("мировой кризис", res.Message)
				}
			} else {
				b.logf("      → %s", res.Message)
			}
			continue
		}
		if st.Providence != nil && st.Providence.Pending != nil {
			p := st.Providence.Pending
			b.signs++
			if b.firstSignDay == 0 {
				b.firstSignDay = b.day
			}
			b.logf("  [день %d] ✨ ЗНАМЕНИЕ НЕБЕС «%s» (%s): %s — %s", b.day, p.Title, p.TargetName, p.Text, p.Effects)
			b.logf("      Игрок: «Небеса что-то посылают — принимаю волю небес». Нажимаю «Принять волю небес».")
			if res := b.app.AcknowledgeProvidence(); !res.OK {
				b.fail("знамение", res.Message)
			}
			continue
		}
		if st.PendingDilemma != nil {
			d := st.PendingDilemma
			b.dilemmas++
			if b.firstDilemmaDay == 0 {
				b.firstDilemmaDay = b.day
			}
			idx := settledChoice(d.Options)
			chosen := ""
			if idx >= 0 && idx < len(d.Options) {
				chosen = d.Options[idx]
			}
			b.logf("  [день %d] ❓ ДИЛЕММА «%s»: %s", b.day, d.Title, d.Text)
			for i, o := range d.Options {
				b.logf("      %d) %s", i+1, o)
			}
			b.logf("      Игрок: «Выбираю вариант, где обещают что-то хорошее и не пугают войной» → %d) %s", idx+1, chosen)
			b.dilemmaChoices[d.Title]++
			if res := b.app.ResolveDilemma(idx); !res.OK {
				b.fail("дилемма", res.Message)
			} else {
				b.logf("      → %s", res.Message)
			}
			continue
		}
		if st.PendingIdea != nil {
			p := st.PendingIdea
			b.ideas++
			names := make([]string, 0, len(p.Ideas))
			for _, it := range p.Ideas {
				names = append(names, it.Name)
			}
			idx := b.pickIdea(p.Ideas)
			name, desc := "", ""
			if idx >= 0 && idx < len(p.Ideas) {
				name, desc = p.Ideas[idx].Name, firstLineText(p.Ideas[idx].Description, 80)
			}
			b.logf("  [день %d] 💡 ВЫБОР НАЦИОНАЛЬНОЙ ИДЕИ (%s): %s", b.day, p.Era, strings.Join(names, " | "))
			b.logf("      Игрок: «Теперь читаю описание и беру идею под свой курс: „%s“ — %s».", name, desc)
			if res := b.app.ChooseIdea(idx); !res.OK {
				b.fail("идея", res.Message)
			} else {
				b.logf("      → %s", res.Message)
			}
			continue
		}
		if st.AllyCall != nil {
			c := st.AllyCall
			b.allyCalls++
			b.logf("  [день %d] 🤝 СОЮЗНИК ПРОСИТ ПОМОЩИ: %s напала на %s", b.day, c.AttackerName, c.DefenderName)
			b.logf("      Игрок: «За чужие интересы воевать пока не готов — вежливо отказываюсь (гусь мира)».")
			if res := b.app.ResolveAllyCall(false); !res.OK {
				b.fail("союзник", res.Message)
			} else {
				b.logf("      → %s", res.Message)
			}
			continue
		}
		break
	}
}

func settledChoice(options []string) int {
	good := []string{"наука", "казн", "постро", "довольств", "лояльн", "смех", "мир", "пшениц", "ресурс", "торгов", "город", "чайник", "пирог", "школ", "лекар", "исслед"}
	bad := []string{"наглост", "штраф", "убыт", "разрух", "бунт", "войн", "арест", "отдать", "уступить", "извин", "потер", "голод"}
	best, bestScore := 0, 0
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
		if i == 0 || score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}

// pickIdea — идея под выбранный курс: «освоившийся» игрок читает описание,
// а не берёт первую попавшуюся.
func (b *settledBot) pickIdea(ideas []IdeaCard) int {
	if len(ideas) == 0 {
		return 0
	}
	pref := map[string][]string{
		simulation.VictoryLaugh:      {"смех", "праздн", "ярмарк", "весел", "шут", "балагур"},
		simulation.VictoryScience:    {"наук", "исслед", "школ", "знани", "универс", "академ"},
		simulation.VictoryDiplomacy:  {"торгов", "мир", "союз", "договор", "посол", "диплом"},
		simulation.VictoryMilitary:   {"войск", "арми", "полк", "оруж", "завоев", "воин", "конниц"},
		simulation.VictoryIndustrial: {"мастер", "мануфактур", "промышл", "ремесл", "инструм", "пар", "завод"},
	}
	words := append(append([]string{}, pref[b.course.Key]...), "казн", "ввп", "доход", "производ", "лояльн", "довольств")
	best, bestScore := 0, -1
	for i, it := range ideas {
		low := strings.ToLower(it.Name + " " + it.Description)
		score := 0
		for _, w := range words {
			if strings.Contains(low, w) {
				score += 2
			}
		}
		for _, w := range []string{"штраф", "бунт", "голод", "убыт", "потер"} {
			if strings.Contains(low, w) {
				score--
			}
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}

func firstLineText(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	rs := []rune(s)
	if len(rs) > max {
		return string(rs[:max]) + "…"
	}
	return s
}

func (b *settledBot) observeAdvisor(st State) {
	shown := len(st.Advisor)
	b.totalTipsShown += shown
	if shown == 0 {
		b.advisorIdle++
	}
	for _, tip := range st.Advisor {
		b.tipCounts[tip.ID]++
		if _, ok := b.tipsSeen[tip.ID]; !ok {
			b.tipsSeen[tip.ID] = b.day
			if b.firstTipDay == 0 {
				b.firstTipDay = b.day
			}
			b.tipLog = append(b.tipLog, fmt.Sprintf("день %d [%s] «%s»: %s (кнопка «%s» → окно %s)", b.day, tip.Severity, tip.Title, tip.Text, tip.Action, tip.Window))
			b.logf("  [день %d] 🧭 Советник: «%s» — %s [кнопка: %s]", b.day, tip.Title, tip.Text, tip.Action)
			b.milestone(b.day, "первый совет: «"+tip.Title+"»")
		}
	}
}

// doMentor — «Наставник» ведёт и освоившегося игрока: курс, тотем, первый
// закон. Остальные шаги (стройка, полк, наука) закрываются сами собой.
func (b *settledBot) doMentor(st State) {
	if st.Mentor.Total == 0 || b.day-b.lastMentorActionDay < 3 {
		return
	}
	var currentTask *MentorTaskView
	for i := range st.Mentor.Tasks {
		if !st.Mentor.Tasks[i].Done {
			currentTask = &st.Mentor.Tasks[i]
			break
		}
	}
	if currentTask == nil {
		return
	}
	switch currentTask.ID {
	case "choose_goal":
		res := b.app.SetPlayerGoal(b.course.Key)
		if !res.OK {
			b.fail("курс", res.Message)
			return
		}
		b.lastMentorActionDay = b.day
		b.milestone(b.day, "выбран курс державы: «"+b.course.Title+"»")
		b.logf("  [день %d] 🎯 Наставник предлагает выбрать курс — открыл «Хронику» (2) → «Цели». Читаю пять карточек уже осознанно: «Военная гегемония» — полки я нанимать умею; «Индустриальная держава» — за «Паровым двигателем» придётся потерпеть до Нового времени. Моя страна «%s»: %s. Выбираю «%s» — победа только этим путём. %s",
			b.day, b.card.Archetype, b.course.Reason, b.course.Title, res.Message)
	case "totem":
		sav := b.app.GetStoneAge()
		var tp *StoneTotemView
		for i := range sav.Totems {
			if sav.Totems[i].Recommended && sav.Totems[i].CanChoose {
				tp = &sav.Totems[i]
				break
			}
		}
		if tp == nil {
			for i := range sav.Totems {
				if sav.Totems[i].CanChoose && !sav.Totems[i].Selected {
					tp = &sav.Totems[i]
					break
				}
			}
		}
		if tp == nil {
			return
		}
		res := b.app.StoneAgeAction("choose_totem", "", tp.ID)
		if !res.OK {
			b.fail("тотем", res.Message)
			return
		}
		b.lastMentorActionDay = b.day
		b.milestone(b.day, "выбран тотем по совету наставника: «"+tp.Title+"»")
		b.logf("  [день %d] 🪶 Наставник советует тотем — открыл «Первый огонь» (0), там подсвечен «%s» с бейджем «Совет наставника», выбрал его. %s", b.day, tp.Title, res.Message)
	case "first_law":
		lv := b.app.GetLaws()
		var pick *LawCard
		for i := range lv.Laws {
			if lv.Laws[i].Recommended && lv.Laws[i].Available && lv.Laws[i].CouncilPasses {
				pick = &lv.Laws[i]
				break
			}
		}
		if pick == nil {
			for i := range lv.Laws {
				c := &lv.Laws[i]
				if c.Available && c.CouncilPasses && !c.Active && !c.Enacting {
					pick = c
					break
				}
			}
		}
		if pick == nil {
			return
		}
		res := b.app.EnactLaw(pick.ID)
		if !res.OK {
			b.fail("закон", res.Message)
			return
		}
		b.lastMentorActionDay = b.day
		b.lastLawDay = b.day
		b.lawsEnacted++
		b.milestone(b.day, "первый закон по совету наставника: «"+pick.Name+"»")
		b.logf("  [день %d] 📜 Наставник советует первый закон — открыл «Законы» (5), там вкладка «Реформы» с баннером «%s», нажал «Внести в Совет». %s", b.day, pick.Name, res.Message)
	}
}

// doScience — «освоившийся» игрок не даёт науке простаивать: берёт
// рекомендованную технологию в один клик, а на индустриальном курсе —
// прицельно тянется к «Паровому двигателю».
func (b *settledBot) doScience(st State) {
	if !st.Research.Idle {
		return
	}
	b.scienceStallDays++
	if b.day-b.lastScienceHelpDay < 2 {
		return
	}
	sv := b.app.GetScience()
	var pick *TechNode
	if b.course.Key == simulation.VictoryIndustrial {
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
		return
	}
	res := b.app.SetResearch(pick.ID)
	if !res.OK {
		b.fail("наука", res.Message)
		return
	}
	b.scienceManualPicks++
	b.lastScienceHelpDay = b.day
	if sv.Recommended != nil && pick.ID == sv.Recommended.ID {
		b.logf("  [день %d] 🔬 Наука простаивает — советник рекомендует «%s», беру в один клик.", b.day, pick.Name)
	} else {
		b.logf("  [день %d] 🔬 Наука простаивает — открыл «Науку» (3) и выбрал «%s».", b.day, pick.Name)
	}
}

// doBuild — строит в столице, когда очередь пуста: сначала рекомендованное
// наставником, потом первое доступное базовое здание, потом улучшение.
func (b *settledBot) doBuild() {
	app := b.app
	app.SelectTile(b.capQ, b.capR)
	view := app.GetBuild(b.capQ, b.capR)
	if len(view.Queue) > 0 || view.Treasury < 40 {
		return
	}
	if b.day-b.lastBuildDay < 10 {
		return
	}
	b.buildAttempts++
	var pick *BuildingCard
	for i := range view.Cards {
		c := &view.Cards[i]
		if c.CanQueue && c.Recommended {
			pick = c
			break
		}
	}
	if pick == nil {
		for i := range view.Cards {
			c := &view.Cards[i]
			if c.CanQueue && !c.Upgrade {
				pick = c
				break
			}
		}
	}
	if pick == nil && view.Treasury > 300 {
		for i := range view.Cards {
			c := &view.Cards[i]
			if c.CanQueue && c.Upgrade {
				pick = c
				break
			}
		}
	}
	if pick == nil {
		return
	}
	var res CommandResult
	if pick.Upgrade {
		res = app.QueueUpgrade(b.capQ, b.capR, pick.ID)
	} else {
		res = app.QueueBuilding(b.capQ, b.capR, pick.ID)
	}
	if !res.OK {
		b.fail("стройка", res.Message)
		return
	}
	b.buildSuccess++
	b.buildNames[pick.Name]++
	b.lastBuildDay = b.day
	if b.firstBuildDay == 0 {
		b.firstBuildDay = b.day
	}
	b.logf("  [день %d] 🏗 Стройка: «%s» (%d дн., %.0f казны). %s", b.day, pick.Name, pick.Days, pick.TreasuryCost, res.Message)
	b.milestone(b.day, "стройка: «"+pick.Name+"»")
}

// ---------- Эпохи ----------

func (b *settledBot) noteEra(key, msg string) {
	b.eraActions++
	if !b.seenEraActions[key] {
		b.seenEraActions[key] = true
		b.logf("  [день %d] 🏛 %s", b.day, msg)
		b.milestone(b.day, msg)
	}
}

func (b *settledBot) doEra() {
	b.doStoneEra()
	b.doBronzeEra()
	b.doAntiquityEra()
	b.doMedievalEra()
	b.doEarlyModernEra()
	b.doIndustrialEra()
}

func (b *settledBot) doStoneEra() {
	view := b.app.GetStoneAge()
	if !view.InStoneAge {
		return
	}
	act := func(kind, target, choice, label string) bool {
		res := b.app.StoneAgeAction(kind, target, choice)
		if res.OK {
			b.noteEra("stone:"+kind, "Первый огонь — "+label+": "+res.Message)
			return true
		}
		b.fail("каменный век", res.Message)
		return false
	}
	if view.TotemID == "" {
		return // тотем выберет наставник
	}
	if view.RitualCooldown == 0 {
		for _, pref := range []string{"goose", "rain", "hunt", "spirits"} {
			done := false
			for _, r := range view.Rituals {
				if r.ID == pref && r.Available {
					done = act("ritual", "", r.ID, "обряд «"+r.Title+"»")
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
					done = act("start_hunt", "", h.ID, "охота «"+h.Title+"»")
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
		act("cave_artist", "", "", "наскальный художник")
		view = b.app.GetStoneAge()
	}
	for _, tr := range view.Tribes {
		coord := fmt.Sprintf("%d:%d", tr.Q, tr.R)
		if view.ActiveHunt == nil && view.HuntHelp == 0 && tr.HelpAvailable {
			act("tribe_hunt_help", coord, "", "помощь племени «"+tr.Name+"» на охоте")
			break
		}
		if !tr.Kin && tr.KinAvailable {
			act("tribe_kinship", coord, "", "родство с племенем «"+tr.Name+"»")
			break
		}
		if tr.RitualAvailable && tr.Attitude < 65 {
			act("tribe_ritual", coord, "", "обряд с племенем «"+tr.Name+"»")
			break
		}
	}
}

func (b *settledBot) doBronzeEra() {
	view := b.app.GetBronzeAge()
	if !view.InBronzeAge {
		return
	}
	act := func(kind, target, choice, label string) bool {
		res := b.app.BronzeAction(kind, target, choice)
		if res.OK {
			b.noteEra("bronze:"+kind, "Бронза и клинопись — "+label+": "+res.Message)
			return true
		}
		b.fail("бронзовый век", res.Message)
		return false
	}
	for _, t := range view.Tablets {
		if t.CanInscribe {
			act("inscribe_tablet", "", t.ID, "табличка «"+t.Title+"»")
			view = b.app.GetBronzeAge()
			break
		}
	}
	if view.CanBuildChariot && view.Chariots < view.ChariotCap && view.Chariots < 4 {
		act("build_chariot", "", "", "колесница")
		view = b.app.GetBronzeAge()
	}
	if view.CanParade {
		act("chariot_parade", "", "", "смотр колесниц")
		view = b.app.GetBronzeAge()
	}
	if view.ActiveCaravan == nil {
		for _, t := range view.Targets {
			if t.CanSend {
				act("send_caravan", t.ID, "", "караван в «"+t.Name+"»")
				break
			}
		}
	}
}

func (b *settledBot) doAntiquityEra() {
	view := b.app.GetAntiquityAge()
	if !view.InAntiquity {
		return
	}
	act := func(kind, target, choice, label string) bool {
		res := b.app.AntiquityAction(kind, target, choice)
		if res.OK {
			b.noteEra("antiquity:"+kind, "Античность — "+label+": "+res.Message)
			return true
		}
		b.fail("античность", res.Message)
		return false
	}
	if view.SchoolID == "" {
		for _, s := range view.Schools {
			if s.CanChoose {
				act("choose_school", "", s.ID, "школа «"+s.Title+"»")
				view = b.app.GetAntiquityAge()
				break
			}
		}
	}
	for _, m := range view.Monuments {
		if m.CanCommission {
			act("commission_monument", "", m.ID, "шедевр «"+m.Title+"»")
			view = b.app.GetAntiquityAge()
			break
		}
	}
	if view.CanTriumph {
		act("hold_triumph", "", "", "триумф")
		view = b.app.GetAntiquityAge()
	}
	if view.ActiveEmbassy == nil {
		for _, t := range view.Targets {
			if t.CanSend {
				act("send_embassy", t.ID, "", "посольство в «"+t.Name+"»")
				break
			}
		}
	}
}

func (b *settledBot) doMedievalEra() {
	view := b.app.GetMedievalAge()
	if !view.InMedieval {
		return
	}
	act := func(kind, target, choice, label string) bool {
		res := b.app.MedievalAction(kind, target, choice)
		if res.OK {
			b.noteEra("medieval:"+kind, "Средневековье — "+label+": "+res.Message)
			return true
		}
		b.fail("средневековье", res.Message)
		return false
	}
	if view.PathID == "" {
		for _, p := range view.Paths {
			if p.CanChoose {
				act("choose_path", "", p.ID, "путь «"+p.Title+"»")
				view = b.app.GetMedievalAge()
				break
			}
		}
	}
	for _, k := range view.Keeps {
		if k.CanCommission {
			act("commission_keep", "", k.ID, "твердыня «"+k.Title+"»")
			view = b.app.GetMedievalAge()
			break
		}
	}
	if view.CanTournament {
		act("hold_tournament", "", "", "турнир")
		view = b.app.GetMedievalAge()
	}
	if view.ActiveFair == nil {
		for _, t := range view.Targets {
			if t.CanSend {
				act("start_fair", t.ID, "", "ярмарка в «"+t.Name+"»")
				break
			}
		}
	}
	if view.CanQuarantine {
		act("quarantine", "", "", "карантин")
	}
}

func (b *settledBot) doEarlyModernEra() {
	view := b.app.GetEarlyModernAge()
	if !view.InEarlyModern {
		return
	}
	act := func(kind, target, choice, label string) bool {
		res := b.app.EarlyModernAction(kind, target, choice)
		if res.OK {
			b.noteEra("earlymodern:"+kind, "Раннее Новое время — "+label+": "+res.Message)
			return true
		}
		b.fail("раннее новое время", res.Message)
		return false
	}
	if view.PathID == "" {
		for _, p := range view.Paths {
			if p.CanChoose {
				act("choose_path", "", p.ID, "путь «"+p.Title+"»")
				view = b.app.GetEarlyModernAge()
				break
			}
		}
	}
	if view.HeresyStanceID == "" {
		for _, want := range []string{"tolerate", "suppress"} {
			for _, s := range view.HeresyStances {
				if s.ID == want && s.CanChoose {
					act("choose_heresy", "", s.ID, "ересь: "+s.Title)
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
					act("choose_heresy", "", s.ID, "ересь: "+s.Title)
					view = b.app.GetEarlyModernAge()
					break
				}
			}
		}
	}
	for _, inst := range view.Institutions {
		if inst.CanCommission {
			act("commission_institution", "", inst.ID, "институт «"+inst.Title+"»")
			view = b.app.GetEarlyModernAge()
			break
		}
	}
	if view.ActiveExpedition == nil && view.CanExpedition {
		act("start_expedition", "", "", "экспедиция")
		view = b.app.GetEarlyModernAge()
	}
	if view.CanLoan && view.Treasury < 150 && view.InstitutionsBuilt < 4 {
		act("take_loan", "", "", "королевский заём")
	}
}

func (b *settledBot) doIndustrialEra() {
	view := b.app.GetIndustrialAge()
	if !view.InIndustrial {
		return
	}
	act := func(kind, target, choice, label string) bool {
		res := b.app.IndustrialAction(kind, target, choice)
		if res.OK {
			b.noteEra("industrial:"+kind, "Пар и сталь — "+label+": "+res.Message)
			return true
		}
		b.fail("промышленная эра", res.Message)
		return false
	}
	if view.PathID == "" {
		for _, p := range view.Paths {
			if p.CanChoose {
				act("choose_path", "", p.ID, "путь «"+p.Title+"»")
				view = b.app.GetIndustrialAge()
				break
			}
		}
	}
	if view.LaborStanceID == "" {
		for _, want := range []string{"partnership", "soviets", "sweatshop"} {
			for _, s := range view.LaborStances {
				if s.ID == want && s.CanChoose {
					act("choose_labor", "", s.ID, "труд: "+s.Title)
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
			act("commission_enterprise", "", ent.ID, "предприятие «"+ent.Title+"»")
			view = b.app.GetIndustrialAge()
			break
		}
	}
	if view.ActiveRailway == nil && view.CanRailway {
		act("start_railway", "", "", "железная дорога")
	}
	if view.NextThreshold > 0 && view.Progress >= view.NextThreshold {
		act("advance_stage", "", "", "новая стадия")
	}
}

// ---------- Армия и война ----------

func (b *settledBot) doBattles() {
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
		b.battlesFought++
		b.logf("  [день %d] ⚔ Битва (%d; %d): %s", b.day, bt.Q, bt.R, res.Message)
	} else {
		b.fail("битва: тактика", res.Message)
	}
}

func (b *settledBot) doArmy() {
	app := b.app
	dv := app.GetDiplomacy()
	army := dv.Army
	military := b.course.Key == simulation.VictoryMilitary

	// Собираем полки в один и пополняем потрёпанные.
	for _, a := range army.Armies {
		if a.InBattle || a.Moving {
			continue
		}
		if a.CanMerge {
			if res := app.MergeArmies(a.ID); res.OK {
				b.logf("  [день %d] 🛡 Объединил полки: %s", b.day, res.Message)
			} else {
				b.fail("объединение полков", res.Message)
			}
			return
		}
	}
	for _, a := range army.Armies {
		if a.InBattle || a.Moving {
			continue
		}
		if a.CanReinforce && dv.Treasury > a.ReinforceTreasury+150 {
			if res := app.ReinforceArmy(a.ID); res.OK {
				b.logf("  [день %d] 🛡 Пополнил полк: %s", b.day, res.Message)
			} else {
				b.fail("пополнение полка", res.Message)
			}
			return
		}
	}

	var atWar bool
	var enemyRow DiploRow
	for _, row := range dv.Countries {
		if row.AtWar {
			atWar = true
			enemyRow = row
			break
		}
	}
	maxArmies := 1
	floor := 150.0
	if military {
		maxArmies = 3
		floor = 30
		if atWar {
			maxArmies = 6
		}
	}
	// Задачу наставника «Наймите первый полк» закрываем, даже если один полк
	// уже подарила идея или событие.
	needMentorRegiment := b.mentorTaskPending("regiment")
	if army.CanRaise && dv.Treasury > floor && (army.Count < maxArmies || needMentorRegiment) {
		b.armyAttempts++
		if res := app.RaiseArmy(); res.OK {
			b.armyRaised++
			if b.firstArmyDay == 0 {
				b.firstArmyDay = b.day
			}
			b.logf("  [день %d] ⚔ Нанял полк (всего %d): %s", b.day, b.armyRaised, res.Message)
			b.milestone(b.day, fmt.Sprintf("нанят полк №%d", b.armyRaised))
		} else {
			b.fail("армия", res.Message)
		}
	} else if military && army.Count < maxArmies && !army.CanRaise && dv.Treasury > 100 && b.day-b.lastBuildDay >= 5 {
		b.buyArmyTools(dv)
	}

	if !atWar {
		if !military {
			for _, a := range army.Armies {
				if !a.OnOwn && !a.Moving && !a.InBattle {
					if res := app.OrderArmyHome(a.ID); res.OK {
						b.logf("  [день %d] 🏠 Полк возвращается домой: %s", b.day, res.Message)
					}
				}
			}
			return
		}
		// Военный курс: ищем соседа послабее.
		if b.day >= 15 && b.day-b.lastWarDeclareDay >= 20 && army.Count > 0 {
			b.tryDeclareWar(dv)
		}
		return
	}

	// Война.
	if !military {
		// Мирный игрок при первой же возможности мирится на статус-кво.
		b.proposeStatusQuo(enemyRow)
		return
	}
	if enemyRow.WarScore <= -25 {
		// Проигрываем — миримся, чтобы не потерять армию и казну.
		b.proposeStatusQuo(enemyRow)
		return
	}
	b.orderArmiesToEnemy(enemyRow)
}

func (b *settledBot) tryDeclareWar(dv DiplomacyView) {
	myPower := dv.Army.Total
	var target *DiploRow
	for i := range dv.Countries {
		row := &dv.Countries[i]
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
	if target == nil {
		return
	}
	b.lastWarDeclareDay = b.day
	res := b.app.DiplomacyAction("war", target.ID)
	if !res.OK {
		b.fail("война", res.Message)
		return
	}
	b.warsDeclared++
	b.warLog = append(b.warLog, fmt.Sprintf("день %d: война с «%s» (наша армия %.0f против %.0f)", b.day, target.Name, myPower, target.Army))
	b.milestone(b.day, "объявлена война «"+target.Name+"»")
	b.logf("  [день %d] ⚔ ОБЪЯВЛЕНА ВОЙНА: %s (наша армия %.0f против %.0f)", b.day, res.Message, myPower, target.Army)
}

func (b *settledBot) proposeStatusQuo(row DiploRow) {
	for _, opt := range row.Peace {
		if opt.Term == "status_quo" && opt.Available {
			res := b.app.ProposePeace(row.ID, "status_quo")
			if res.OK {
				b.warsEnded++
				b.warLog = append(b.warLog, fmt.Sprintf("день %d: мир со «%s» (статус-кво, перевес был %+d)", b.day, row.Name, row.WarScore))
				b.milestone(b.day, "мир со «"+row.Name+"» (статус-кво)")
				b.logf("  [день %d] 🕊 Мир с «%s» на статус-кво: %s", b.day, row.Name, res.Message)
			} else {
				b.fail("мир", res.Message)
			}
			return
		}
	}
}

func (b *settledBot) orderArmiesToEnemy(enemyRow DiploRow) {
	app := b.app
	army := app.GetDiplomacy().Army
	wm := app.GetWorld()
	enemyCap, hasEnemyCap := wm.Countries[enemyRow.ID]
	for _, a := range army.Armies {
		if a.Moving || a.InBattle || a.Occupying {
			continue
		}
		targetQ, targetR := 0, 0
		ok := false
		if hasEnemyCap {
			if r := app.SelectArmy(a.ID); r.OK {
				if r2 := app.OrderSelectedArmy(enemyCap.CapitalQ, enemyCap.CapitalR); r2.OK {
					targetQ, targetR, ok = enemyCap.CapitalQ, enemyCap.CapitalR, true
				}
			}
		}
		if !ok {
			for _, tile := range wm.Tiles {
				if tile.Owner != enemyRow.ID {
					continue
				}
				if r := app.SelectArmy(a.ID); r.OK {
					if r2 := app.OrderSelectedArmy(tile.Q, tile.R); r2.OK {
						targetQ, targetR, ok = tile.Q, tile.R, true
						break
					}
				}
			}
		}
		app.ClearArmySelection()
		if ok {
			b.logf("  [день %d] ⚔ Приказ: полк «%s» (%.0f солдат) идёт на (%d;%d), враг «%s» (перевес %+d)",
				b.day, a.Name, a.Strength, targetQ, targetR, enemyRow.Name, enemyRow.WarScore)
		}
	}
}

func (b *settledBot) buyArmyTools(dv DiplomacyView) {
	if b.day-b.lastBuildDay < 5 {
		return
	}
	reason := dv.Army.Offer.Reason
	if !strings.Contains(reason, "инструмент") && !strings.Contains(reason, "Инструмент") {
		return
	}
	need := dv.Army.Offer.Tools - resourceQuantityView(b.app, b.pid, "tools")
	if need <= 0 {
		return
	}
	mv := b.app.GetMarket()
	var card *GoodCard
	for i := range mv.Goods {
		if mv.Goods[i].ID == "tools" {
			card = &mv.Goods[i]
			break
		}
	}
	if card == nil || !card.CanBuy {
		return
	}
	qty := math.Ceil(need)
	cost := qty * card.Price
	if mv.Treasury < cost*1.15 {
		return
	}
	res := b.app.Buy("tools", qty)
	if !res.OK {
		b.fail("рынок", res.Message)
		return
	}
	b.toolsBoughtViaMarket = true
	b.lastBuildDay = b.day
	b.logf("  [день %d] 🛒 Купил инструменты на Рынке (4) для полка: %s (цена %.1f за шт.)", b.day, res.Message, card.Price)
	b.milestone(b.day, "купил инструменты на Рынке")
}

func (b *settledBot) doMarket() {
	dv := b.app.GetDiplomacy()
	if dv.Army.Count < 2 || dv.Treasury > 200 {
		b.buyArmyTools(dv)
	}
}

// ---------- Совет, законы, двор ----------

func (b *settledBot) doCouncil() {
	sv := b.app.GetStates()
	for _, p := range sv.Council.Petitions {
		if p.CanVote && p.Passes && sv.Treasury >= p.CostTreasury+50 {
			res := b.app.VoteCouncilProposal(p.ID)
			if res.OK {
				b.petitionsVoted++
				b.logf("  [день %d] 🏛 Совет: петиция «%s» (%s) — %s", b.day, p.Title, p.EstateName, res.Message)
				b.milestone(b.day, "петиция принята: «"+p.Title+"»")
			} else {
				b.fail("совет", res.Message)
			}
			return
		}
	}
}

func (b *settledBot) lawWords() []string {
	switch b.course.Key {
	case simulation.VictoryLaugh:
		return []string{"смех", "праздн", "довольств", "лояльн", "ярмарк"}
	case simulation.VictoryScience:
		return []string{"наук", "исслед", "школ", "знани"}
	case simulation.VictoryDiplomacy:
		return []string{"торгов", "пошлин", "купц", "мир", "посол", "диплом", "договор"}
	case simulation.VictoryMilitary:
		return []string{"войск", "арми", "полк", "оруж", "рекрут", "воин", "набор"}
	case simulation.VictoryIndustrial:
		return []string{"мастер", "мануфактур", "ремесл", "промышл", "производ", "инструм", "торгов"}
	default:
		return []string{"казн", "торгов", "лояльн"}
	}
}

func (b *settledBot) doLaws() {
	sv := b.app.GetStates()
	lv := b.app.GetLaws()
	if lv.Enacting == "" && b.day-b.lastLawDay >= 30 && sv.Treasury > 60 {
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
			words := b.lawWords()
			bestScore := -1
			for i := range lv.Laws {
				l := &lv.Laws[i]
				if !l.Available || !l.CouncilPasses || l.Active || l.Enacting || activeGroups[l.Group] {
					continue
				}
				low := strings.ToLower(l.Name + " " + l.Effects + " " + l.Description)
				score := 0
				for _, w := range words {
					if strings.Contains(low, w) {
						score += 2
					}
				}
				for _, w := range []string{"штраф", "бунт", "голод", "убыт", "разрух"} {
					if strings.Contains(low, w) {
						score--
					}
				}
				if score > bestScore {
					bestScore = score
					pick = l
				}
			}
		}
		if pick != nil && sv.Treasury >= pick.Cost+20 {
			res := b.app.EnactLaw(pick.ID)
			if res.OK {
				b.lawsEnacted++
				b.lastLawDay = b.day
				b.logf("  [день %d] ⚖ Закон: «%s» (%d дн., %.0f казны) — %s", b.day, pick.Name, pick.Days, pick.Cost, res.Message)
				b.milestone(b.day, "принят закон «"+pick.Name+"»")
			} else {
				b.fail("закон", res.Message)
			}
		}
	}
	if b.day-b.lastPrivDay >= 60 && sv.Treasury > 260 && len(sv.Privileges) > 0 {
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
				b.privilegesGranted++
				b.lastPrivDay = b.day
				b.logf("  [день %d] 🎖 Привилегия: «%s» (%s) — %s", b.day, pv.Name, pv.EstateName, res.Message)
				b.milestone(b.day, "дана привилегия «"+pv.Name+"»")
			} else {
				b.fail("привилегия", res.Message)
			}
		}
	}
}

func (b *settledBot) doDynasty() {
	if b.day-b.lastDynastyDay < 30 {
		return
	}
	b.lastDynastyDay = b.day
	dv := b.app.GetDynasty()
	acted := false
	if dv.CanCoronation {
		if res := b.app.DynastyAction("coronation", "", ""); res.OK {
			b.dynastyActions++
			acted = true
			b.logf("  [день %d] 👑 Коронация: %s", b.day, res.Message)
			b.milestone(b.day, "коронация")
		} else {
			b.fail("коронация", res.Message)
		}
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
		if res := b.app.DynastyAction("designate", best.ID, ""); res.OK {
			b.dynastyActions++
			acted = true
			b.logf("  [день %d] 👑 Наследник назначен: %s — %s", b.day, best.Name, res.Message)
			b.milestone(b.day, "назначен наследник: "+best.Name)
		} else {
			b.fail("наследник", res.Message)
		}
	}
	// Воспитание несовершеннолетнего наследника.
	if !acted && dv.Treasury > 150 && len(dv.Upbringings) > 0 {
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
			if res := b.app.DynastyAction("educate", h.ID, up.ID); res.OK {
				b.dynastyActions++
				b.logf("  [день %d] 🎓 Наследник %s воспитан: «%s» — %s", b.day, h.Name, up.Title, res.Message)
			} else {
				b.fail("воспитание наследника", res.Message)
			}
			acted = true
			break
		}
	}
	// Заговор претендента: раскрываем, если хватает казны.
	if !acted && len(dv.Pretenders) > 0 && dv.Treasury > dv.ExposeCost*1.5 {
		p := dv.Pretenders[0]
		for _, pr := range dv.Pretenders[1:] {
			if pr.Plot > p.Plot {
				p = pr
			}
		}
		if p.PlotReady || p.Plot >= 35 {
			if res := b.app.DynastyAction("expose", p.ID, ""); res.OK {
				b.dynastyActions++
				b.logf("  [день %d] 🕵 Раскрыт заговор претендента %s: %s", b.day, p.Name, res.Message)
				b.milestone(b.day, "раскрыт заговор: "+p.Name)
			} else {
				b.fail("заговор", res.Message)
			}
		}
	}
}

// ---------- Дипломатия ----------

func (b *settledBot) doDiplomacy() {
	if b.course.Key == simulation.VictoryDiplomacy {
		b.diplomacyDrive()
		return
	}
	if b.course.Key == simulation.VictoryMilitary || b.day%20 != 0 {
		return
	}
	dip := b.app.GetDiplomacy()
	rows := append([]DiploRow(nil), dip.Countries...)
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Borders != rows[j].Borders {
			return rows[i].Borders
		}
		return rows[i].Relation > rows[j].Relation
	})
	for _, row := range rows {
		if row.AtWar || !row.Borders {
			continue
		}
		if row.CanTrade && !row.Partner && !row.Ally {
			res := b.app.DiplomacyAction("trade", row.ID)
			if res.OK {
				b.logf("  [день %d] 🤝 Торговый договор с «%s»: %s", b.day, row.Name, res.Message)
				b.milestone(b.day, "торговый договор с «"+row.Name+"»")
			} else {
				b.fail("дипломатия", res.Message)
			}
			return
		}
	}
	if dip.Treasury > 400 {
		for _, row := range rows {
			if row.AtWar || row.Ally || row.Partner || !row.CanGift || row.Relation >= 50 {
				continue
			}
			if res := b.app.DiplomacyAction("gift", row.ID); res.OK {
				b.logf("  [день %d] 🎁 Подарок «%s»: %s", b.day, row.Name, res.Message)
			} else {
				b.fail("дипломатия", res.Message)
			}
			return
		}
	}
}

func (b *settledBot) diplomacyDrive() {
	dip := b.app.GetDiplomacy()
	rows := append([]DiploRow(nil), dip.Countries...)
	// 0.35: дипломатическая победа теперь по союзам, а не по торговым
	// договорам: идём по самым тёплым странам, дарим до отношений 60 и
	// заключаем союз; попутно можно заключить торговый договор.
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Ally != rows[j].Ally {
			return !rows[i].Ally
		}
		if rows[i].AtWar != rows[j].AtWar {
			return !rows[i].AtWar
		}
		return rows[i].Relation > rows[j].Relation
	})
	for _, row := range rows {
		if row.AtWar {
			continue
		}
		if row.CanAlly {
			res := b.app.DiplomacyAction("ally", row.ID)
			if res.OK {
				b.milestone(b.day, "союз с «"+row.Name+"»")
				b.logf("  [день %d] 🤝 Дипломатия: союз с «%s». %s", b.day, row.Name, res.Message)
			} else {
				b.fail("дипломатия", res.Message)
			}
			return
		}
	}
	// Подарки самому тёплому из ещё не союзников.
	if dip.Treasury > 100 {
		for i := range rows {
			row := &rows[i]
			if row.AtWar || row.Ally || !row.CanGift || row.Relation >= simulation.AllianceMinRelation {
				continue
			}
			res := b.app.DiplomacyAction("gift", row.ID)
			if res.OK {
				b.logf("  [день %d] 🎁 Дипломатия: подарок «%s» (отношение %+d). %s", b.day, row.Name, row.Relation, res.Message)
			} else {
				b.fail("дипломатия", res.Message)
			}
			return
		}
	}
	// Торговые договоры с теми, с кем ещё нет союза (доход и +1 к отношениям).
	if dip.Treasury > 120 {
		for i := range rows {
			row := &rows[i]
			if row.AtWar || row.Ally {
				continue
			}
			if row.CanTrade && !row.Partner {
				res := b.app.DiplomacyAction("trade", row.ID)
				if res.OK {
					b.milestone(b.day, "торговый договор с «"+row.Name+"»")
					b.logf("  [день %d] 🤝 Дипломатия: торговый договор с «%s». %s", b.day, row.Name, res.Message)
				} else {
					b.fail("дипломатия", res.Message)
				}
				return
			}
		}
	}
}

// ---------- Отчёт ----------

func (b *settledBot) report() {
	app := b.app
	st := app.GetState()
	sv := app.GetScience()
	lv := app.GetLaws()
	cv := app.GetChronicle()
	b.logf("\n======================================================================")
	b.logf("ИТОГИ РАНА «ОСВОИВШЕГОСЯ» (день %d из %d, сложность «Спокойная», автовыбор науки: %v, курс выбрал сам: %s)",
		st.Day, b.days, st.Settings.AutoResearch, b.course.Title)
	if b.gameOver && b.finalView != nil {
		g := b.finalView
		b.logf("Финал: %s — %s (дней %d, эпоха %s, ВВП %.0f, казна %.0f, технологий %d/%d, достижений %d/%d)",
			g.Title, g.Subtitle, g.Days, g.Era, g.GDP, g.Treasury, g.Techs, g.TechsTotal, g.Achievements, g.AchievementsTotal)
	} else {
		b.logf("Партия не закончена — игрок продолжает.")
	}
	b.logf("Старт → сейчас: эпоха «%s» → «%s»; казна %.0f → %.0f; ВВП %.0f → %.0f; население %d → %d; смех %.0f; технологии %d/%d; законы: активных %d; полков %d; войны %d; гексов %d.",
		b.eraStart, st.Era, b.card.Treasury, st.Stats.Treasury, b.card.GDP, st.Stats.GDP, b.card.Population, st.Stats.Population, st.Stats.Laugh, sv.TechCount, sv.TechTotal, lv.ActiveCount, st.Stats.ArmyCount, st.Stats.WarCount, len(app.game.Engine.World.TilesByOwner(b.pid)))
	b.logf("Стройка: попыток %d, успешных %d, построено: %s. Первая стройка — день %d.", b.buildAttempts, b.buildSuccess, mapSummary(b.buildNames), b.firstBuildDay)
	b.logf("Армия и войны: попыток найма %d, нанято полков %d (первый — день %d), объявлено войн %d, завершено миром %d, битв/смен тактики %d.",
		b.armyAttempts, b.armyRaised, b.firstArmyDay, b.warsDeclared, b.warsEnded, b.battlesFought)
	for _, w := range b.warLog {
		b.logf("  • %s", w)
	}
	b.logf("Наука: технологий изучено %d, вручную выбрано %d, дней с пустой наукой %d.", sv.TechCount, b.scienceManualPicks, b.scienceStallDays)
	b.logf("Право и двор: законов принято %d, привилегий %d, петиций проведено %d, действий двора %d; действий в окнах эпох %d.",
		b.lawsEnacted, b.privilegesGranted, b.petitionsVoted, b.dynastyActions, b.eraActions)
	if app.game != nil && app.game.Engine != nil {
		app.mu.Lock()
		e := app.game.Engine
		if c := e.Countries[b.pid]; c != nil {
			b.logf("Эпохи: стадии (кам/брон/ант/сред/рн/инд) = %d/%d/%d/%d/%d/%d; изучено технологий Индустриальной эры: %d; союзов: %d.",
				c.StoneStage, c.BronzeStage, c.AntiquityStage, c.MedievalStage, c.EarlyModernStage, c.IndustrialStage,
				e.IndustrialTechsLearned(c), e.DiplomaticAlliesCount(b.pid))
		}
		app.mu.Unlock()
	}
	{
		done, total, claimed := st.Mentor.Done, st.Mentor.Total, 0
		pending := make([]string, 0)
		for _, mt := range st.Mentor.Tasks {
			if !mt.Done {
				pending = append(pending, mt.Title)
			}
			if mt.Claimed {
				claimed++
			}
		}
		b.logf("Наставник: выполнено %d из %d (награды за %d); остались: %s.", done, total, claimed, strings.Join(pending, "; "))
	}
	b.logf("Решения: дилемм %d (первая — день %d), идей %d, знамений %d (первое — день %d), мировых кризисов %d (первый — день %d), зовов союзников %d.",
		b.dilemmas, b.firstDilemmaDay, b.ideas, b.signs, b.firstSignDay, b.crises, b.firstCrisisDay, b.allyCalls)
	b.logf("Советник: всего показов %d, разных советов %d, дней без советов %d, первый совет — день %d. Частота по ID: %s",
		b.totalTipsShown, len(b.tipsSeen), b.advisorIdle, b.firstTipDay, mapSummary(b.tipCounts))
	partnerRows := 0
	for _, row := range app.GetDiplomacy().Countries {
		if row.Partner || row.Ally {
			partnerRows++
		}
	}
	b.logf("Дипломатия: партнёров и союзников %d (на старте %d, курс: %s).", partnerRows, b.diploPartnerRowsStart, b.course.Title)
	for _, g := range cv.Goals {
		b.logf("  Цель «%s»: %.0f / %.0f %s%s", g.Title, g.Current, g.Target, g.Unit, map[bool]string{true: " — выполнено", false: ""}[g.Done])
	}
	b.logf("\nХРОНОЛОГИЯ ГЛАЗАМИ ИГРОКА:")
	for _, m := range b.milestones {
		b.logf("  • %s", m)
	}
	b.logf("\nСОВЕТЫ, КОТОРЫЕ УВИДЕЛ ИГРОК:")
	for _, s := range b.tipLog {
		b.logf("  • %s", s)
	}
	b.logf("\nНАБЛЮДЕНИЯ:")
	b.logf("  1. Курс державы игрок выбрал сам, уже с оглядкой на все пять путей: страна «%s» («%s») → «%s». Победа засчитывается только этим путём.", b.card.Name, b.card.Archetype, b.course.Title)
	b.logf("  2. Эпохи: старт «%s» → финиш «%s»; действий в окнах эпох %d. Окна эпох — главный «недостающий мостик» между новичком и освоившимся игроком.", b.eraStart, st.Era, b.eraActions)
	b.logf("  3. Законы и двор: принято законов %d, привилегий %d, петиций %d, действий двора %d; советов «недовольно сословие» — %d, «претенденты» — %d.",
		b.lawsEnacted, b.privilegesGranted, b.petitionsVoted, b.dynastyActions, b.tipCounts["unrest"], b.tipCounts["pretenders"])
	b.logf("  4. Стройка: построено %d зданий (%s); рекомендованные наставником постройки шли первыми.", b.buildSuccess, mapSummary(b.buildNames))
	if b.course.Key == simulation.VictoryMilitary {
		b.logf("  5. Война: нанято полков %d, объявлено войн %d, завершено миром %d, битв %d; гексов %d.", b.armyRaised, b.warsDeclared, b.warsEnded, b.battlesFought, len(app.game.Engine.World.TilesByOwner(b.pid)))
	} else {
		b.logf("  5. Армия: нанято полков %d (первый — день %d), %s.", b.armyRaised, b.firstArmyDay, map[bool]string{true: "инструменты докупались на Рынке", false: "инструменты на Рынке не понадобились"}[b.toolsBoughtViaMarket])
	}
	b.logf("  6. Наука: вручную выбрано %d технологий, изучено %d из %d; исход: %s.", b.scienceManualPicks, sv.TechCount, sv.TechTotal, playthroughOutcome(b.gameOver))
	b.logf("  7. Ошибок команд: %d. %s", totalFailures(b.failures), failureSummary(b.failures))
}
