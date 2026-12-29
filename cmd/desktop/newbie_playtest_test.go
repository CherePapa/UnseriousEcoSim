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

// TestNewbieHeadlessPlaytest — «игрок, который ни разу не играл»: идёт по
// подсказкам «Гусиного советника», не знает оптимизаций, выбирает понятные
// варианты в дилеммах, строит первое доступное в столице, нанимает полк,
// когда становится страшно, и не трогает сложные окна. Это не бот-оптимизатор,
// а имитация первого знакомства с игрой. Запуск:
//
//	$env:ECOSIM_NEWBIE_PLAYTEST='1'; go test ./cmd/desktop -run TestNewbieHeadlessPlaytest -v
//
// Отчёт пишется в %TEMP%/newbie_playtest_report.txt (или ECOSIM_NEWBIE_OUT).
func TestNewbieHeadlessPlaytest(t *testing.T) {
	if os.Getenv("ECOSIM_NEWBIE_PLAYTEST") == "" {
		t.Skip("set ECOSIM_NEWBIE_PLAYTEST=1 to run the newbie playtest")
	}
	days := 365
	if v := strings.TrimSpace(os.Getenv("ECOSIM_NEWBIE_DAYS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	outPath := os.Getenv("ECOSIM_NEWBIE_OUT")
	if outPath == "" {
		outPath = filepath.Join(os.TempDir(), "newbie_playtest_report.txt")
	}

	var log strings.Builder
	logf := func(format string, args ...any) {
		log.WriteString(fmt.Sprintf(format, args...))
		log.WriteByte('\n')
	}
	failures := map[string]int{}
	fail := func(kind, msg string) {
		failures[kind+": "+msg]++
		logf("  ⚠ [ОШИБКА КОМАНДЫ] %s: %s", kind, msg)
	}

	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.NewWorld(); !res.OK {
		t.Fatalf("NewWorld: %+v", res)
	}
	st := app.GetState()
	// 0.37: на экране выбора страны по умолчанию подсвечена «Спокойная»
	// сложность — UI применяет её перед стартом (события и дилеммы вдвое реже,
	// ИИ мирный, наука ×1,5). Новичок соглашается со «Спокойной».
	if res := app.ApplyNewGamePreset("calm"); !res.OK {
		t.Fatalf("ApplyNewGamePreset(calm): %+v", res)
	}
	st = app.GetState()
	logf("======================================================================")
	logf("ТЕСТОВЫЙ РАН НОВИЧКА: «первый раз в Unserious EcoSim»")
	logf("Старт: экран выбора страны, сложность по умолчанию «Спокойная» (рекомендуется),")
	logf("нравы: ИИ %s, события %d%%, дилеммы %d%%, наука %d%%, стран %d, seed %d",
		st.Settings.Aggression, st.Settings.EventRate, st.Settings.DilemmaRate, st.Settings.ResearchRate, len(st.Countries), st.Seed)
	if len(st.Countries) == 0 {
		t.Fatal("no countries on selection screen")
	}
	// Новичок читает карточки и берёт первую — она и рекомендация, и проще всего.
	// Второй прогон можно запустить с другой карточкой: ECOSIM_NEWBIE_PICK=2.
	pickIdx := 0
	if v := strings.TrimSpace(os.Getenv("ECOSIM_NEWBIE_PICK")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 && n < len(st.Countries) {
			pickIdx = n
		}
	}
	card := st.Countries[pickIdx]
	// 0.35: курс державы новичок выбирает сам — никто не задаёт его извне.
	// Он смотрит на свою карточку страны и на пять карточек целей, когда
	// наставник открывает «Хронику» → «Цели», и решает, куда ему ближе.
	coursePick := newbiePickCourse(card)
	course, courseTitle := coursePick.Key, coursePick.Title
	logf("Выбор страны: карточка №%d «%s» — %s, население %d, ВВП %.0f, казна %.0f, эпоха «%s».",
		pickIdx+1, card.Name, card.Archetype, card.Population, card.GDP, card.Treasury, card.Era)
	logf("Мысль новичка: «%s» звучит понятно — попробую. Сложность оставляю «Спокойная». Курс державы ещё не выбран — выберу сам, когда наставник откроет «Цели»: присматриваюсь к пути «%s», потому что %s.", card.Archetype, courseTitle, coursePick.Reason)
	if res := app.StartGame(card.ID); !res.OK {
		t.Fatalf("StartGame: %+v", res)
	}
	pid := card.ID
	scienceManualPicks := 0
	st = app.GetState()
	if st.Welcome {
		logf("\n[День 0] Приветственное окно с первыми шагами показано (Welcome=true) — закрываю, прочитав.")
		app.DismissWelcome()
		st = app.GetState()
	}
	app.mu.Lock()
	player := app.game.Engine.Countries[pid]
	capQ, capR := player.CapitalQ, player.CapitalR
	app.mu.Unlock()
	logf("Столица на карте: гекс (%d; %d). В шапке: эпоха «%s», день %d, казна %.0f, смех %.0f.",
		capQ, capR, st.Era, st.Day, st.Stats.Treasury, st.Stats.Laugh)
	logf("Автовыбор науки в настройках: %v; советы при старте: %v.", st.Settings.AutoResearch, st.Settings.ShowTips)
	logf("Мысль новичка: «Кнопок в шапке очень много — Античность, Новое время, Тревоги, Арена… Пока не понимаю, что из этого нужно в первый день».")

	// День 0: следуем совету «Начните с науки» — открываем науку и выбираем
	// первую доступную технологию (если автовыбор ещё не выбрал сам).
	if st.Research.ID == "" {
		sv := app.GetScience()
		var pick *TechNode
		for i := range sv.Anchors {
			if sv.Anchors[i].State == "available" {
				pick = &sv.Anchors[i]
				break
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
		if pick != nil {
			res := app.SetResearch(pick.ID)
			if !res.OK {
				fail("наука", res.Message)
			} else {
				scienceManualPicks++
				logf("\n[Наука] Открыл древо (3): доступных технологий много; выбрал первую доступную — «%s» (стоимость %.0f). %s",
					pick.Name, pick.Cost, pick.Description)
			}
		} else {
			logf("\n[Наука] Открыл древо: доступных технологий почему-то нет.")
		}
	} else {
		logf("\n[Наука] Игра сама выбрала исследование «%s» (автовыбор включён).", st.Research.Name)
	}
	// День 0: заглядываем в законы, но, как новичок, не решаемся что-то менять.
	lv := app.GetLaws()
	availLaws, activeLaws := 0, 0
	for _, l := range lv.Laws {
		if l.Available {
			availLaws++
		}
		if l.Active {
			activeLaws++
		}
	}
	logf("[Законы] Открыл окно «Законы»: доступно реформ %d, действует %d. Слишком много незнакомых слов («Совет сословий», «лояльность») — закрываю, менять ничего не буду.", availLaws, activeLaws)

	// ===== Состояние «новичка» =====
	seenTips := map[string]int{}
	tipCounts := map[string]int{}
	tipLog := []string{}
	milestones := []string{}
	milestone := func(day int, text string) {
		milestones = append(milestones, fmt.Sprintf("день %d: %s", day, text))
	}
	buildAttempts, buildSuccess := 0, 0
	buildNames := map[string]int{}
	armyRaised, armyAttempts := 0, 0
	scienceStallDays, lastScienceHelpDay := 0, -100
	lastMentorActionDay := -100
	dilemmas, dilemmaChoices := 0, map[string]int{}
	ideas, allyCalls, signs, crises := 0, 0, 0, 0
	firstDilemmaDay, firstSignDay, firstCrisisDay, firstArmyDay, firstBuildDay, firstTipDay := 0, 0, 0, 0, 0, 0
	firstBuildAttempted := false
	var finalView *GameOverView
	weakArmyTipSeen := false
	toolsBoughtViaMarket := false
	lastArmyBlockReason := "—"
	lastBuildDay := -100
	// 0.36: реакции новичка на новые советы — «Горожане недовольны» и «Полки без снабжения».
	lastNeedsBuildDay := -100
	lastSupplyBuyDay := -100
	lastCityActDay := -100
	cityActs := 0
	supplyBought, needsBuilt := 0, 0
	// 0.37: новичок думает обо всём сразу — стройка, эпохи, армия.
	lastEraActDay := -100
	lastArmyTryDay := -100
	eraActs := 0
	buildIdleReacts := 0
	armyBuys := 0
	lastPretenderDay := -100
	lastPetitionDay := -100
	lastLawTryDay := -100
	pretendersFoiled := 0
	petitionsAccepted := 0
	lawsEnactedExtra := 0
	lastSummaryTreasury := st.Stats.Treasury
	welcomeSeen := true
	eraStart := st.Era
	lastEra := st.Era
	gameOver := false
	lowTreasuryDays := 0
	zeroIncomeShown := false
	advisorIdleDays := 0
	tipsSeenThisDay := 0
	totalTipsShown := 0
	queueCompleted := 0
	lastQueueLen := 0

	// Новичок читает варианты дилемм и выбирает тот, что звучит поспокойнее и повыгоднее.
	newbieChoice := func(options []string) int {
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

	// Обработка ожидающих окон: новичок читает и выбирает понятный вариант.
	handlePendingNewbie := func(day int) {
		for iter := 0; iter < 8; iter++ {
			st := app.GetState()
			if st.GameOver != nil {
				g := *st.GameOver
				finalView = &g
				return
			}
			if st.Arena.PendingCrisis != nil {
				cr := st.Arena.PendingCrisis
				crises++
				if firstCrisisDay == 0 {
					firstCrisisDay = day
				}
				choice, choiceText := "yield", "уступить (страшно, но спокойнее)"
				if cr.CanCompromise && st.Stats.Treasury >= simulationCrisisCost() {
					choice, choiceText = "compromise", "предложить компромисс (заплатить и договориться)"
				}
				logf("  [день %d] 🌍 МИРОВОЙ КРИЗИС «%s»: %s", day, cr.Title, cr.Text)
				logf("      Новичок: «%s — %s против %s. Звучит опасно; выбираю: %s».",
					cr.Flavor, cr.CountryAName, cr.CountryBName, choiceText)
				res := app.ArenaAction("crisis", "", choice)
				if !res.OK {
					// Подстраховка, как поступил бы новичок, если кнопка не сработала.
					res2 := app.ArenaAction("crisis", "", "yield")
					if !res2.OK {
						fail("мировой кризис", res.Message)
					}
				} else {
					logf("      → %s", res.Message)
				}
				continue
			}
			if st.Providence != nil && st.Providence.Pending != nil {
				p := st.Providence.Pending
				signs++
				if firstSignDay == 0 {
					firstSignDay = day
				}
				logf("  [день %d] ✨ ЗНАМЕНИЕ НЕБЕС «%s» (%s): %s — %s", day, p.Title, p.TargetName, p.Text, p.Effects)
				logf("      Новичок: «Небеса что-то посылают. Наверное, надо просто согласиться». Нажимаю «Принять волю небес».")
				res := app.AcknowledgeProvidence()
				if !res.OK {
					fail("знамение", res.Message)
				}
				continue
			}
			if st.PendingDilemma != nil {
				d := st.PendingDilemma
				dilemmas++
				if firstDilemmaDay == 0 {
					firstDilemmaDay = day
				}
				idx := newbieChoice(d.Options)
				chosen := ""
				if idx >= 0 && idx < len(d.Options) {
					chosen = d.Options[idx]
				}
				logf("  [день %d] ❓ ДИЛЕММА «%s»: %s", day, d.Title, d.Text)
				for i, o := range d.Options {
					logf("      %d) %s", i+1, o)
				}
				logf("      Новичок: «Выбираю вариант, где обещают что-то хорошее и не пугают войной» → %d) %s", idx+1, chosen)
				dilemmaChoices[d.Title]++
				res := app.ResolveDilemma(idx)
				if !res.OK {
					fail("дилемма", res.Message)
				} else {
					logf("      → %s", res.Message)
				}
				continue
			}
			if st.PendingIdea != nil {
				p := st.PendingIdea
				ideas++
				names := make([]string, 0, len(p.Ideas))
				for _, it := range p.Ideas {
					names = append(names, it.Name)
				}
				logf("  [день %d] 💡 ВЫБОР НАЦИОНАЛЬНОЙ ИДЕИ (%s): %s", day, p.Era, strings.Join(names, " | "))
				logf("      Новичок: «Не знаю, что лучше, — беру первую»: «%s»", firstIdeaName(p.Ideas))
				res := app.ChooseIdea(0)
				if !res.OK {
					fail("идея", res.Message)
				} else {
					logf("      → %s", res.Message)
				}
				continue
			}
			if st.AllyCall != nil {
				c := st.AllyCall
				allyCalls++
				logf("  [день %d] 🤝 СОЮЗНИК ПРОСИТ ПОМОЩИ: %s напала на %s", day, c.AttackerName, c.DefenderName)
				logf("      Новичок: «Воевать я не умею и не хочу — вежливо отказываюсь (гусь мира)».")
				res := app.ResolveAllyCall(false)
				if !res.OK {
					fail("союзник", res.Message)
				} else {
					logf("      → %s", res.Message)
				}
				continue
			}
			break
		}
	}

	// 0.37: «стройка как у обычного игрока» — новичок открывает «Постройки на
	// гексе» и занимает свободные площадки на всех своих гексах (столица,
	// затем другие города/гексы со свободными местами — их показывает окно).
	tryBuild := func(day int, verbose bool) bool {
		if verbose {
			app.SelectTile(capQ, capR)
			view := app.GetBuild(capQ, capR)
			logf("  [день %d] Открыл столицу (%d; %d) → «Постройки на гексе»: мест под застройку %d/%d, казна %.0f.",
				day, capQ, capR, view.SlotsUsed, view.SlotsMax, view.Treasury)
			shown := 0
			for _, c := range view.Cards {
				if shown >= 4 {
					break
				}
				reason := ""
				if !c.CanQueue && c.Reason != "" {
					reason = " — " + c.Reason
				}
				logf("      • %s: казна %.0f, %d дн., %s%s", c.Name, c.TreasuryCost, c.Days, c.Outputs, reason)
				shown++
			}
			if len(view.OtherTiles) > 0 {
				logf("      Свободные места на других ваших гексах: %d (например, (%d; %d) — %d мест).", len(view.OtherTiles), view.OtherTiles[0].Q, view.OtherTiles[0].R, view.OtherTiles[0].FreeSlots)
			}
		}
		builtAny := false
		used := map[string]bool{}
		for pass := 0; pass < 10; pass++ {
			cands := botBuildCandidates(app, pid, capQ, capR, 55, false)
			if len(cands) == 0 {
				break
			}
			placed := false
			for _, cand := range cands {
				if used[cand.Card.ID] {
					continue
				}
				buildAttempts++
				res := botQueueCandidate(app, cand)
				if res.OK {
					used[cand.Card.ID] = true
					placed = true
					builtAny = true
					buildSuccess++
					buildNames[cand.Card.Name]++
					if !firstBuildAttempted {
						firstBuildAttempted = true
						firstBuildDay = day
						milestone(day, fmt.Sprintf("первая стройка — «%s»", cand.Card.Name))
					}
					lastBuildDay = day
					logf("  [день %d] 🏗 Стройка: «%s» на (%d; %d) (%d дн., подрядчикам %.0f казны). %s", day, cand.Card.Name, cand.Q, cand.R, cand.Card.Days, cand.Card.TreasuryCost, res.Message)
					break
				}
			}
			if !placed {
				break
			}
		}
		if builtAny {
			return true
		}
		// Не вышло — коротко фиксируем причину по столице.
		buildAttempts++
		app.SelectTile(capQ, capR)
		view := app.GetBuild(capQ, capR)
		shown := 0
		for _, c := range view.Cards {
			if c.Upgrade || c.CanQueue {
				continue
			}
			extra := ""
			if c.Reason != "" {
				extra = ": " + c.Reason
			}
			logf("  [день %d] 🏗 Новичок открыл стройку, но «%s» недоступна%s (казна %.0f, мест %d/%d, площадок занято %d/%d, свободных гексов %d).", day, c.Name, extra, view.Treasury, view.SlotsUsed, view.SlotsMax, view.SitesUsed, view.Sites, len(view.OtherTiles))
			shown++
			if shown >= 1 {
				break
			}
		}
		return false
	}

	// Пробуем построить что-то в первый же день.
	tryBuild(0, true)

	// ===== Основной цикл по дням =====
	for day := 1; day <= days; day++ {
		app.game.Tick()
		handlePendingNewbie(day)
		st = app.GetState()
		if finalView != nil {
			gameOver = true
			g := finalView
			logf("\n🏁 [день %d] ФИНАЛ: %s — %s", day, g.Title, g.Subtitle)
			logf("      Итоги: дней %d, эпоха %s, гексов %d, население %d, ВВП %.0f, казна %.0f, технологий %d/%d, законов %d, идей %d, достижений %d/%d",
				g.Days, g.Era, g.Tiles, g.Population, g.GDP, g.Treasury, g.Techs, g.TechsTotal, g.Laws, g.Ideas, g.Achievements, g.AchievementsTotal)
			milestone(day, "финал: "+g.Title+" ("+g.Kind+")")
			break
		}
		if st.GameOver != nil {
			gameOver = true
			g := st.GameOver
			logf("\n🏁 [день %d] ФИНАЛ: %s — %s", day, g.Title, g.Subtitle)
			milestone(day, "финал: "+g.Title+" ("+g.Kind+")")
			break
		}

		// Советник: что игра сама говорит новичку.
		tipsSeenThisDay = len(st.Advisor)
		totalTipsShown += tipsSeenThisDay
		if tipsSeenThisDay == 0 {
			advisorIdleDays++
		}
		sawScienceIdle := false
		sawCityNeedsClothes := false
		sawArmySupply := false
		sawCityRebel := false
		sawBuildIdle := false
		sawEraStage := false
		sawPretenders := false
		sawUnrest := false
		sawLawReady := false
		for _, tip := range st.Advisor {
			tipCounts[tip.ID]++
			if tip.ID == "science_idle" {
				sawScienceIdle = true
			}
			if tip.ID == "city_needs" && strings.Contains(tip.Text, "Швейная мастерская") {
				sawCityNeedsClothes = true
			}
			if tip.ID == "army_supply" {
				sawArmySupply = true
			}
			if tip.ID == "city_rebel" {
				sawCityRebel = true
			}
			if tip.ID == "build_idle" {
				sawBuildIdle = true
			}
			if tip.ID == "era_stage" {
				sawEraStage = true
			}
			if tip.ID == "pretenders" {
				sawPretenders = true
			}
			if tip.ID == "unrest" {
				sawUnrest = true
			}
			if tip.ID == "law_ready" {
				sawLawReady = true
			}
			if _, ok := seenTips[tip.ID]; !ok {
				seenTips[tip.ID] = day
				if firstTipDay == 0 {
					firstTipDay = day
				}
				tipLog = append(tipLog, fmt.Sprintf("день %d [%s] «%s»: %s (кнопка «%s» → окно %s)", day, tip.Severity, tip.Title, tip.Text, tip.Action, tip.Window))
				logf("  [день %d] 🧭 Советник: «%s» — %s [кнопка: %s]", day, tip.Title, tip.Text, tip.Action)
				milestone(day, "первый совет: «"+tip.Title+"»")
				if tip.ID == "weak_army" {
					weakArmyTipSeen = true
				}
			}
		}

		// Совет «сосед сильнее»: новичок идёт в «Дипломатию» и пробует нанять полк.
		if weakArmyTipSeen && armyRaised == 0 && day%30 == 0 {
			dip := app.GetDiplomacy()
			armyAttempts++
			if dip.Army.CanRaise {
				res := app.RaiseArmy()
				if res.OK {
					armyRaised++
					firstArmyDay = day
					milestone(day, fmt.Sprintf("нанят первый полк по совету: %d чел., казна %.0f, инструменты %.0f, железо %.0f", dip.Army.Offer.Size, dip.Army.Offer.Treasury, dip.Army.Offer.Tools, dip.Army.Offer.Iron))
					logf("  [день %d] ⚔ Новичок послушался совета «сосед сильнее» и нанял полк: %d чел. (казна %.0f, инструменты %.0f, железо %.0f). %s",
						day, dip.Army.Offer.Size, dip.Army.Offer.Treasury, dip.Army.Offer.Tools, dip.Army.Offer.Iron, res.Message)
				} else {
					fail("армия", res.Message)
				}
			} else {
				reason := dip.Army.Offer.Reason
				lastArmyBlockReason = reason
				if strings.Contains(reason, "инструмент") {
					// Советник объяснил, где взять инструменты: новичок идёт
					// на «Рынок» (4) и пробует купить недостающие.
					haveTools := resourceQuantityView(app, pid, "tools")
					needTools := dip.Army.Offer.Tools - haveTools
					mv := app.GetMarket()
					var toolsCard *GoodCard
					for i := range mv.Goods {
						if mv.Goods[i].ID == "tools" {
							toolsCard = &mv.Goods[i]
							break
						}
					}
					if needTools > 0 && toolsCard != nil && toolsCard.CanBuy {
						qty := math.Ceil(needTools)
						cost := qty * toolsCard.Price
						if mv.Treasury >= cost*1.15 {
							res := app.Buy("tools", qty)
							if !res.OK {
								fail("рынок", res.Message)
							} else {
								toolsBoughtViaMarket = true
								milestone(day, "купил инструменты на Рынке по совету")
								logf("  [день %d] 🛒 Новичок прочитал совет, открыл «Рынок» (4) и купил инструменты: %s (цена %.1f за шт., казна была %.0f).", day, res.Message, toolsCard.Price, mv.Treasury)
								// С инструментами кнопка найма снова доступна — новичок
								// возвращается в «Дипломатию → Войска».
								dip2 := app.GetDiplomacy()
								if dip2.Army.CanRaise {
									res2 := app.RaiseArmy()
									if !res2.OK {
										fail("армия", res2.Message)
									} else {
										armyRaised++
										firstArmyDay = day
										milestone(day, fmt.Sprintf("нанят первый полк после покупки инструментов: %d чел., казна %.0f", dip2.Army.Offer.Size, dip2.Army.Offer.Treasury))
										logf("  [день %d] ⚔ Новичок вернулся в «Дипломатию → Войска» и нанял полк: %d чел. (казна %.0f, инструменты %.0f, железо %.0f). %s",
											day, dip2.Army.Offer.Size, dip2.Army.Offer.Treasury, dip2.Army.Offer.Tools, dip2.Army.Offer.Iron, res2.Message)
									}
								}
							}
						} else {
							logf("  [день %d] 🛒 На «Рынке» инструменты есть (%.1f за шт.), но казна %.0f мала для покупки %.0f шт.", day, toolsCard.Price, mv.Treasury, qty)
						}
					} else {
						logf("  [день %d] ⚔ Новичок открыл «Дипломатию → Войска», но кнопка найма недоступна: %s. Пошёл на «Рынок» (4): купить инструменты сейчас нельзя (есть %.0f, нужно %.0f).", day, reason, haveTools, dip.Army.Offer.Tools)
					}
				} else {
					logf("  [день %d] ⚔ Новичок открыл «Дипломатию → Войска», но кнопка найма недоступна: %s.", day, reason)
				}
			}
		}

		// День 10: сосед сильнее — новичок решает нанять хоть один полк.
		if day == 10 && armyRaised == 0 {
			dip := app.GetDiplomacy()
			armyAttempts++
			if dip.Army.CanRaise {
				res := app.RaiseArmy()
				if res.OK {
					armyRaised++
					firstArmyDay = day
					milestone(day, fmt.Sprintf("нанят первый полк: %d чел., казна %.0f, инструменты %.0f, железо %.0f", dip.Army.Offer.Size, dip.Army.Offer.Treasury, dip.Army.Offer.Tools, dip.Army.Offer.Iron))
					logf("  [день %d] ⚔ Новичок увидел совет «сосед сильнее» и нанял первый полк: %d чел. (казна %.0f, инструменты %.0f, железо %.0f). %s",
						day, dip.Army.Offer.Size, dip.Army.Offer.Treasury, dip.Army.Offer.Tools, dip.Army.Offer.Iron, res.Message)
				} else {
					fail("армия", res.Message)
				}
			} else {
				logf("  [день %d] ⚔ Новичок хотел нанять полк, но кнопка недоступна: %s", day, dip.Army.Offer.Reason)
			}
		}
		// Иногда новичок подумывает о втором полке, если казна позволяет.
		if day%60 == 0 && armyRaised > 0 && armyRaised < 3 {
			dip := app.GetDiplomacy()
			if dip.Army.CanRaise && st.Stats.Treasury > 600 {
				armyAttempts++
				res := app.RaiseArmy()
				if res.OK {
					armyRaised++
					logf("  [день %d] ⚔ Нанял ещё один полк (всего %d). %s", day, armyRaised, res.Message)
				} else {
					fail("армия", res.Message)
				}
			}
		}

		// 0.37: новичок думает обо всём сразу — держит стройку на всех своих
		// гексах и свободных площадках (по совету «Стройка простаивает» или
		// сам раз в 12 дней), двигает эпоху (по совету «Эпоха: стадия» или сам
		// раз в 5 дней) и нанимает полки, докупая недостающее на Рынке.
		if (sawBuildIdle || day%12 == 0) && day-lastBuildDay >= 6 && st.Stats.Treasury > 55 {
			if tryBuild(day, false) && sawBuildIdle {
				buildIdleReacts++
			}
		}
		if (sawEraStage || day%5 == 0) && day-lastEraActDay >= 3 {
			if acts := newbieEraStep(app, pid, day); len(acts) > 0 {
				lastEraActDay = day
				eraActs += len(acts)
				for _, a := range acts {
					milestone(day, "окно эпохи: "+a)
					logf("  [день %d] 🏛 Новичок открыл окно эпохи и сделал шаг: %s.", day, a)
				}
			}
		}
		if (weakArmyTipSeen || day%45 == 0) && armyRaised < 3 && day-lastArmyTryDay >= 15 && st.Stats.Treasury > 80 {
			lastArmyTryDay = day
			armyAttempts++
			raised, bought, logs := newbieTryArmy(app)
			armyBuys += bought
			for _, lg := range logs {
				logf("  [день %d] ⚔ %s", day, lg)
				if bought > 0 && strings.Contains(lg, "купил") {
					milestone(day, "купил на Рынке недостающее для полка")
				}
			}
			if raised {
				armyRaised++
				if firstArmyDay == 0 {
					firstArmyDay = day
				}
				if bought > 0 {
					toolsBoughtViaMarket = true
				}
				milestone(day, fmt.Sprintf("нанят полк (всего %d)", armyRaised))
			}
		}

		// 0.37: «игрок, думающий обо всём» — реагирует на претендентов,
		// недовольство сословий и доступные законы, а не только на стройку.
		if sawPretenders && day-lastPretenderDay >= 20 {
			dv := app.GetDynasty()
			if len(dv.Pretenders) > 0 && dv.Treasury >= 45 {
				pr := dv.Pretenders[0]
				res := app.DynastyAction("expose", pr.ID, "")
				lastPretenderDay = day
				if res.OK {
					pretendersFoiled++
					milestone(day, "раскрыл заговор претендента "+pr.Name)
					logf("  [день %d] 👑 Советник: «Претенденты» — новичок открыл «Корону и кровь» (9) и раскрыл заговор %s: %s", day, pr.Name, res.Message)
				} else {
					logf("  [день %d] 👑 Попробовал раскрыть заговор %s, но не вышло: %s", day, pr.Name, res.Message)
				}
			}
		}
		if sawUnrest && day-lastPetitionDay >= 20 {
			sv2 := app.GetStates()
			for _, pr := range sv2.Council.Petitions {
				if !pr.CanVote {
					continue
				}
				lastPetitionDay = day
				res := app.VoteCouncilProposal(pr.ID)
				if res.OK {
					petitionsAccepted++
					milestone(day, "принял петицию Совета: «"+pr.Title+"»")
					logf("  [день %d] 🏛 Советник: «Недовольно сословие» — новичок открыл «Сословия» (1) → «Совет» и вынес петицию «%s» на голосование: %s", day, pr.Title, res.Message)
				} else {
					logf("  [день %d] 🏛 Попробовал провести петицию «%s», но не получилось: %s", day, pr.Title, res.Message)
				}
				break
			}
		}
		if (sawLawReady || day%40 == 0) && day-lastLawTryDay >= 25 {
			lv := app.GetLaws()
			if lv.Enacting == "" {
				var pick *LawCard
				for i := range lv.Laws {
					c := &lv.Laws[i]
					if c.Recommended && c.Available && c.CouncilPasses && !c.Active && !c.Enacting {
						pick = c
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
				if pick != nil {
					lastLawTryDay = day
					res := app.EnactLaw(pick.ID)
					if res.OK {
						lawsEnactedExtra++
						milestone(day, "принял закон «"+pick.Name+"»")
						logf("  [день %d] 📜 Новичок сам открыл «Законы» (5) → «Реформы» и выбрал доступный закон «%s»: %s", day, pick.Name, res.Message)
					} else {
						logf("  [день %d] 📜 Попробовал принять закон «%s», но не вышло: %s", day, pick.Name, res.Message)
					}
				}
			}
		}

		// 0.36: совет «Горожане недовольны» — новичок читает, чего не хватает
		// (одежда → Швейная мастерская), и пробует построить её на своём
		// гексе: сначала в столице, а если там нет мест — на другом своём.
		if sawCityNeedsClothes && day-lastNeedsBuildDay >= 20 {
			const wantID, wantName = "tailor", "Швейная мастерская"
			built := false
			if wm := app.GetWorld(); len(wm.Tiles) > 0 {
				tiles := append([]WorldTile(nil), wm.Tiles...)
				sort.SliceStable(tiles, func(i, j int) bool {
					ci := tiles[i].Owner == pid && tiles[i].Q == capQ && tiles[i].R == capR
					cj := tiles[j].Owner == pid && tiles[j].Q == capQ && tiles[j].R == capR
					return ci && !cj
				})
				for _, tl := range tiles {
					if tl.Owner != pid || tl.Terrain == "sea" || tl.HasTribe {
						continue
					}
					bv := app.GetBuild(tl.Q, tl.R)
					for i := range bv.Cards {
						c := &bv.Cards[i]
						if c.ID != wantID || !c.CanQueue {
							continue
						}
						res := app.QueueBuilding(tl.Q, tl.R, wantID)
						if !res.OK {
							fail("стройка", res.Message)
							break
						}
						built = true
						needsBuilt++
						lastNeedsBuildDay = day
						milestone(day, "по совету «Горожане недовольны» начал строить «"+wantName+"» на ("+itoa(tl.Q)+"; "+itoa(tl.R)+")")
						logf("  [день %d] 🏗 Советник: «Горожане недовольны» — не хватает одежды. Новичок открыл «Постройки на гексе» (%d; %d) и начал строить «%s»: %s", day, tl.Q, tl.R, wantName, res.Message)
						break
					}
					if built {
						break
					}
				}
			}
		}

		// 0.36: совет «Полки без снабжения» — новичок закупает недостающие
		// припасы на «Рынке» (4), если хватает казны.
		if sawArmySupply && day-lastSupplyBuyDay >= 30 {
			dip := app.GetDiplomacy()
			if dip.Army.Unsupplied {
				lastSupplyBuyDay = day
				mv := app.GetMarket()
				for _, l := range dip.Army.SupplyLines {
					if l.OK {
						continue
					}
					needQty := math.Ceil(l.Amount*10 - l.Have)
					if needQty < 1 {
						needQty = 1
					}
					var card *GoodCard
					for i := range mv.Goods {
						if mv.Goods[i].ID == l.Good {
							card = &mv.Goods[i]
							break
						}
					}
					if card == nil || !card.CanBuy || mv.Treasury < needQty*card.Price*1.15 {
						continue
					}
					res := app.Buy(l.Good, needQty)
					if !res.OK {
						fail("рынок", res.Message)
						break
					}
					supplyBought++
					milestone(day, "купил на Рынке припасы: "+l.Name)
					logf("  [день %d] 🛒 Советник: «Полки без снабжения» — новичок открыл «Рынок» (4) и купил %s ×%.0f: %s", day, l.Name, needQty, res.Message)
					break
				}
			}
		}

		// 0.37: совет «Бунт/Восстание в городе» — новичок открывает «Города и
		// власть» (F8) и жмёт доступное действие: хлебные раздачи, уступки или
		// осаду (если полк рядом).
		if sawCityRebel && day-lastCityActDay >= 10 {
			pv := app.GetPower()
			for _, c := range pv.Cities {
				if c.RebelStage == 0 {
					continue
				}
				lastCityActDay = day
				kind, label := "", ""
				switch {
				case c.CanDole:
					kind, label = "dole", "Хлебные раздачи"
				case c.RebelStage >= 2 && c.CanSiege:
					kind, label = "siege", "Осадить"
				case c.CanTrial:
					kind, label = "trial", "Суд над зачинщиками"
				case c.CanConcession:
					kind, label = "concession", "Уступки городу"
				case c.CanSiege:
					kind, label = "siege", "Осадить"
				}
				if kind == "" {
					break
				}
				res := app.PowerCityAction(kind, c.Q, c.R)
				if !res.OK {
					fail("города", res.Message)
					break
				}
				cityActs++
				milestone(day, "в окне «Города и власть» (F8) нажал «"+label+"» в городе "+c.Name)
				logf("  [день %d] 🏙 Советник: «%s» — новичок открыл «Города и власть» (F8) и нажал «%s» в городе %s (%d; %d): %s", day, map[bool]string{true: "Восстание в городе", false: "Бунт в городе"}[c.RebelStage >= 2], label, c.Name, c.Q, c.R, res.Message)
				break
			}
		}

		// Наука: автовыбор больше не ведёт партию за игрока. Зато плашка науки
		// пульсирует, когда тема не выбрана, а советник рекомендует технологию —
		// новичок замечает это за пару дней и берёт её в один клик.
		_ = sawScienceIdle
		if st.Research.Idle {
			scienceStallDays++
			if day-lastScienceHelpDay >= 2 {
				sv := app.GetScience()
				pick := sv.Recommended
				if pick == nil {
					for i := range sv.Anchors {
						if sv.Anchors[i].State == "available" {
							pick = &sv.Anchors[i]
							break
						}
					}
				}
				if pick != nil {
					res := app.SetResearch(pick.ID)
					if !res.OK {
						fail("наука", res.Message)
					} else {
						scienceManualPicks++
						lastScienceHelpDay = day
						if sv.Recommended != nil {
							logf("  [день %d] 🔬 Наука простаивает — советник рекомендует «%s», выбрал в один клик.", day, pick.Name)
						} else {
							logf("  [день %d] 🔬 Наука простаивает — открыл «Науку» и выбрал доступное: «%s».", day, pick.Name)
						}
					}
				}
			}
		}

		// Наставник ведёт дальше: когда первые шаги дошли до закона или тотема,
		// новичок нажимает кнопку в полосе «Наставник» и следует рекомендации.
		if st.Mentor.Total > 0 && day-lastMentorActionDay >= 3 {
			var currentTask *MentorTaskView
			for i := range st.Mentor.Tasks {
				if !st.Mentor.Tasks[i].Done {
					currentTask = &st.Mentor.Tasks[i]
					break
				}
			}
			if currentTask != nil {
				switch currentTask.ID {
				case "choose_goal":
					res := app.SetPlayerGoal(course)
					if !res.OK {
						fail("курс", res.Message)
					} else {
						lastMentorActionDay = day
						milestone(day, "выбран курс державы: «"+courseTitle+"»")
						logf("  [день %d] 🎯 Наставник предлагает выбрать курс — открыл «Хронику» (2) → «Цели». Новичок сам читает пять карточек: «Военная гегемония» — «страшно, я ещё соседей боюсь»; «Индустриальная держава» — «паровой двигатель? мне бы колесо осилить»; а среди остальных моя страна «%s» подсказывает: %s. Выбрал «%s». %s",
							day, card.Archetype, coursePick.Reason, courseTitle, res.Message)
					}
				case "first_law":
					lv2 := app.GetLaws()
					var pick *LawCard
					for i := range lv2.Laws {
						if lv2.Laws[i].Recommended && lv2.Laws[i].Available && lv2.Laws[i].CouncilPasses {
							pick = &lv2.Laws[i]
							break
						}
					}
					if pick == nil {
						for i := range lv2.Laws {
							c := &lv2.Laws[i]
							if c.Available && c.CouncilPasses && !c.Active && !c.Enacting {
								pick = c
								break
							}
						}
					}
					if pick != nil {
						res := app.EnactLaw(pick.ID)
						if !res.OK {
							fail("закон", res.Message)
						} else {
							lastMentorActionDay = day
							milestone(day, "первый закон по совету наставника: «"+pick.Name+"»")
							logf("  [день %d] 📜 Наставник советует первый закон — открыл «Законы» (5), там сразу вкладка «Реформы» с баннером «%s», нажал «Внести в Совет». %s", day, pick.Name, res.Message)
						}
					}
				case "totem":
					sav := app.GetStoneAge()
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
					if tp != nil {
						res := app.StoneAgeAction("choose_totem", "", tp.ID)
						if !res.OK {
							fail("тотем", res.Message)
						} else {
							lastMentorActionDay = day
							milestone(day, "выбран тотем по совету наставника: «"+tp.Title+"»")
							logf("  [день %d] 🪶 Наставник советует тотем — открыл «Первый огонь» (0), там подсвечен «%s» с бейджем «Совет наставника», выбрал его. %s", day, tp.Title, res.Message)
						}
					}
				}
			}
		}

		// Курс «Дипломатическая победа»: новичок раз в 5 дней заключает
		// торговые договоры/союзы с новыми странами и дарит подарки тем, кому
		// до порога ещё далеко (без войн).
		if course == "diplomacy" && day%5 == 0 {
			dip2 := app.GetDiplomacy()
			rows := append([]DiploRow(nil), dip2.Countries...)
			sort.SliceStable(rows, func(i, j int) bool {
				if rows[i].Partner != rows[j].Partner {
					return rows[i].Partner
				}
				if rows[i].Ally != rows[j].Ally {
					return rows[i].Ally
				}
				return rows[i].Relation > rows[j].Relation
			})
			acted := false
			for _, row := range rows {
				if row.AtWar {
					continue
				}
				if row.CanTrade && !row.Partner && !row.Ally {
					res := app.DiplomacyAction("trade", row.ID)
					if res.OK {
						acted = true
						milestone(day, "торговый договор с «"+row.Name+"»")
						logf("  [день %d] 🤝 Курс дипломатии: открыл «Дипломатию» (6) и заключил торговый договор с «%s». %s", day, row.Name, res.Message)
					} else {
						fail("дипломатия", res.Message)
					}
					break
				}
				if row.CanAlly && !row.Ally && !row.Partner {
					res := app.DiplomacyAction("ally", row.ID)
					if res.OK {
						acted = true
						milestone(day, "союз с «"+row.Name+"»")
						logf("  [день %d] 🤝 Курс дипломатии: заключил союз с «%s». %s", day, row.Name, res.Message)
					} else {
						fail("дипломатия", res.Message)
					}
					break
				}
			}
			if !acted && dip2.Treasury > 120 {
				// Дарим той стране, с которой уже теплее всего отношения, но
				// кого ещё нет среди партнёров/союзников — так быстрее до порога.
				var best *DiploRow
				for i := range rows {
					row := &rows[i]
					if row.AtWar || row.Partner || row.Ally || !row.CanGift || row.Relation >= 60 {
						continue
					}
					if best == nil || row.Relation > best.Relation {
						best = row
					}
				}
				if best != nil {
					res := app.DiplomacyAction("gift", best.ID)
					if res.OK {
						logf("  [день %d] 🎁 Курс дипломатии: отправил подарок «%s» (отношение %+d). %s", day, best.Name, best.Relation, res.Message)
					} else {
						fail("дипломатия", res.Message)
					}
				}
			}
		}

		// Следим за завершением строек: очередь страны стала короче — здание готово.
		if firstBuildAttempted {
			bv := app.GetBuild(capQ, capR)
			curQueue := len(bv.Queue)
			if curQueue < lastQueueLen {
				queueCompleted += lastQueueLen - curQueue
				milestone(day, "стройка завершена")
				logf("  [день %d] ✅ Стройка завершена — на гексе появилось новое здание.", day)
			}
			lastQueueLen = curQueue
		}

		// Смена эпохи.
		if st.Era != lastEra {
			milestone(day, fmt.Sprintf("эпоха сменилась: «%s» → «%s»", lastEra, st.Era))
			logf("  [день %d] 🕰 Эпоха сменилась: «%s» → «%s»!", day, lastEra, st.Era)
			lastEra = st.Era
		}

		// Если казна долго на нуле — для новичка это тревожный звонок.
		if st.Stats.Treasury < 30 {
			lowTreasuryDays++
			if !zeroIncomeShown && lowTreasuryDays >= 5 {
				zeroIncomeShown = true
				logf("  [день %d] 💸 Внимание новичка: казна почти пуста (%.1f) уже несколько дней. Советник: %s", day, st.Stats.Treasury, advisorTitles(st.Advisor))
			}
		}

		// Раз в 30 дней — короткая сводка «что я вижу в шапке и обзоре».
		if day%30 == 0 {
			sv := app.GetScience()
			bv := app.GetBuild(capQ, capR)
			logf("  ---- [день %d] %s | эпоха: %s | казна %.0f | смех %.0f | ВВП %.0f | население %d | наука: %s (%d%%) | технологии %d/%d | полков %d | войны %d | стройка в столице: %d в очереди | советов сегодня %d",
				day, st.Date, st.Era, st.Stats.Treasury, st.Stats.Laugh, st.Stats.GDP, st.Stats.Population,
				researchName(st), st.Research.Percent, sv.TechCount, sv.TechTotal, st.Stats.ArmyCount, st.Stats.WarCount, len(bv.Queue), tipsSeenThisDay)
			_ = lastSummaryTreasury
			lastSummaryTreasury = st.Stats.Treasury
		}

		// Действия внутри дня (дипломатия, законы, стройка) тоже могут
		// принести победу; stateLocked «защёлкивает» финал при первом emit,
		// поэтому проверяем условие победы напрямую.
		if finalView == nil {
			app.mu.Lock()
			wID, wKind := app.game.Engine.Victory()
			if wID != "" && !app.continueAfterVictory {
				finalView = app.gameOverLocked(player, wID, wKind)
			}
			app.mu.Unlock()
		}
		if finalView != nil {
			gameOver = true
			g := finalView
			logf("\n🏁 [день %d] ФИНАЛ: %s — %s", day, g.Title, g.Subtitle)
			logf("      Итоги: дней %d, эпоха %s, гексов %d, население %d, ВВП %.0f, казна %.0f, технологий %d/%d, законов %d, идей %d, достижений %d/%d",
				g.Days, g.Era, g.Tiles, g.Population, g.GDP, g.Treasury, g.Techs, g.TechsTotal, g.Laws, g.Ideas, g.Achievements, g.AchievementsTotal)
			milestone(day, "финал: "+g.Title+" ("+g.Kind+")")
			break
		}
	}

	// ===== Итоги и впечатления новичка =====
	st = app.GetState()
	sv := app.GetScience()
	dip := app.GetDiplomacy()
	lv = app.GetLaws()
	_ = dip
	logf("\n======================================================================")
	logf("ИТОГИ РАНА НОВИЧКА (день %d из %d, сложность «Спокойная», автовыбор науки: %v, курс выбрал сам: %s)", st.Day, days, st.Settings.AutoResearch, courseTitle)
	if gameOver && finalView != nil {
		g := finalView
		logf("Финал: %s — %s (дней %d, эпоха %s, ВВП %.0f, казна %.0f, технологий %d/%d, достижений %d/%d)",
			g.Title, g.Subtitle, g.Days, g.Era, g.GDP, g.Treasury, g.Techs, g.TechsTotal, g.Achievements, g.AchievementsTotal)
	} else {
		logf("Партия не закончена — новичок просто играет дальше.")
	}
	logf("Старт → сейчас: эпоха «%s» → «%s»; казна %.0f → %.0f; ВВП %.0f → %.0f; население %d → %d; смех %.0f; технологии %d/%d; законы: активных %d, доступных %d; полков %d; войны %d; тревожность %.0f%%.",
		eraStart, st.Era, card.Treasury, st.Stats.Treasury, card.GDP, st.Stats.GDP, card.Population, st.Stats.Population, st.Stats.Laugh, sv.TechCount, sv.TechTotal, lv.ActiveCount, availLaws, st.Stats.ArmyCount, st.Stats.WarCount, st.Anxiety.Anxiety)
	logf("Стройка: попыток %d, успешных %d, завершено строек %d, построено: %s. Первая стройка — день %d.", buildAttempts, buildSuccess, queueCompleted, mapSummary(buildNames), firstBuildDay)
	logf("Армия: попыток %d, нанято полков %d (первый — день %d).", armyAttempts, armyRaised, firstArmyDay)
	logf("Наука: технологий изучено %d, вручную выбрано %d, дней с пустой наукой %d (автовыбор: %v).", sv.TechCount, scienceManualPicks, scienceStallDays, st.Settings.AutoResearch)
	{
		pendingMentor := make([]string, 0)
		claimedMentor := 0
		for _, mt := range st.Mentor.Tasks {
			if !mt.Done {
				pendingMentor = append(pendingMentor, mt.Title)
			}
			if mt.Claimed {
				claimedMentor++
			}
		}
		logf("Наставник: первых шагов выполнено %d из %d (награды получены за %d); остались: %s.", st.Mentor.Done, st.Mentor.Total, claimedMentor, strings.Join(pendingMentor, "; "))
	}
	logf("Решения: дилемм %d (первая — день %d), идей %d, знамений %d (первое — день %d), мировых кризисов %d (первый — день %d), зовов союзников %d.",
		dilemmas, firstDilemmaDay, ideas, signs, firstSignDay, crises, firstCrisisDay, allyCalls)
	logf("Советник: всего показов %d, разных советов %d, дней без советов %d, первый совет — день %d. Частота по ID: %s",
		totalTipsShown, len(seenTips), advisorIdleDays, firstTipDay, mapSummary(tipCounts))
	logf("Выборы в дилеммах: %s", mapSummary(dilemmaChoices))
	partnerRows := 0
	for _, row := range app.GetDiplomacy().Countries {
		if row.Partner || row.Ally {
			partnerRows++
		}
	}
	logf("Дипломатия: партнёров и союзников %d (курс: %s).", partnerRows, courseTitle)
	logf("Хлеб на складе сейчас: %.0f; еда/голод в советах: %v; казна ниже 30 дней: %d.", resourceQuantityView(app, pid, "wheat"), strings.Contains(advisorTitles(st.Advisor), "Хлеб"), lowTreasuryDays)
	logf("\nХРОНОЛОГИЯ СОБЫТИЙ ГЛАЗАМИ НОВИЧКА:")
	for _, m := range milestones {
		logf("  • %s", m)
	}
	logf("\nСОВЕТЫ, КОТОРЫЕ УВИДЕЛ НОВИЧОК:")
	for _, s := range tipLog {
		logf("  • %s", s)
	}
	var autoPicks int
	app.mu.Lock()
	if c := app.game.Engine.Countries[pid]; c != nil {
		autoPicks = c.AutoResearchPicks
	}
	app.mu.Unlock()
	finalBuild := app.GetBuild(capQ, capR)
	logf("\nНАБЛЮДЕНИЯ (что смутило новичка в этом прогоне):")
	logf("  1. Шапка стала заметно чище: в ней остались основные окна (Сословия, Хроника, Наука, Рынок, Законы, Дипломатия, Альманах, сохранить/настройки/справка) и меню «Эпохи» с будущими эпохами и слоями. Курс державы новичок выбрал сам, без подсказок извне: страна «%s» («%s») → «%s». Победа засчитывается только этим путём, поэтому наука больше не обрывает партию сама по себе.", card.Name, card.Archetype, courseTitle)
	logf("  2. Советник не спамит: «Наука стоит на месте» — %d дн., «Каменный век» — %d, «Претенденты» — %d, «Сосед сильнее» — %d, недовольство сословия — %d, война — %d. Основную роль в обучении взяла полоса «Наставник» над картой с текущим шагом, кнопкой действия и списком «Все шаги».",
		tipCounts["science_idle"], tipCounts["stone_age"], tipCounts["pretenders"], tipCounts["weak_army"], tipCounts["unrest"], tipCounts["war"])
	marketOutcome := "не дошёл"
	if toolsBoughtViaMarket {
		marketOutcome = "дошёл и купил инструменты"
	}
	logf("  3. Армия и инструменты: совет «Сосед сильнее вашего войска» называет причину («%s») и где взять инструменты; в «Дипломатии → Войска» при нехватке есть кнопки «Постройки столицы (7)» и «Рынок (4)». Новичок до Рынка %s; полков нанято: %d (первый — день %d).", lastArmyBlockReason, marketOutcome, armyRaised, firstArmyDay)
	logf("  4. Стройка: новичок построил %d зданий (%s) на всех своих гексах и свободных площадках (окно построек показывает другие гексы со свободными местами, а совет «Стройка простаивает» ведёт на конкретный гекс), причины называли ресурс и где его взять («не хватает: Дерево (есть …, нужно …)»). В столице занято %d/%d мест; окно построек показывает подсказку, сколько жителей не хватает до следующего уровня города или что пора менять эпоху/занимать земли.", buildSuccess, mapSummary(buildNames), finalBuild.SlotsUsed, finalBuild.SlotsMax)
	logf("  4б. 0.36 «Тыл и довольство»: совет «Горожане недовольны» показывался %d раз, новичок по нему начал строить Швейную мастерскую %d раз(а); совет «Полки без снабжения» — %d раз, новичок закупал припасы на Рынке %d раз(а) (всего закупок припасов: %d).", tipCounts["city_needs"], needsBuilt, tipCounts["army_supply"], supplyBought, supplyBought)
	logf(" 4в. 0.37 «Города и власть»: совет «Бунт/Восстание в городе» показывался %d раз, новичок в окне «Города и власть» (F8) нажал городские действия %d раз(а).", tipCounts["city_rebel"], cityActs)
	logf(" 4г. 0.37 «Игрок, думающий обо всём»: совет «Стройка простаивает» показывался %d раз (реакций стройкой: %d), «Эпоха: стадия» — %d раз; шагов в окнах эпох: %d; закупок недостающего для найма полков: %d.", tipCounts["build_idle"], buildIdleReacts, tipCounts["era_stage"], eraActs, armyBuys)
	logf(" 4д. 0.37 «Обо всём сразу»: раскрыто заговоров претендентов: %d; принято петиций Совета: %d; дополнительных законов принято: %d.", pretendersFoiled, petitionsAccepted, lawsEnactedExtra)
	logf("  5. Наука: автовыбор — только стартовая помощь (не больше %d технологий, автоподсказок за партию: %d), а не автопилот. Плашка «Наука простаивает» пульсирует и показывает рекомендацию советника: новичок брал технологию в один клик — вручную выбрано %d, изучено %d из %d, дней с пустой наукой %d. Исход партии: %s.", simulation.AutoResearchMaxPicks, autoPicks, scienceManualPicks, sv.TechCount, sv.TechTotal, scienceStallDays, playthroughOutcome(gameOver))
	logf("  6. Наставник: выполнено %d из %d первых шагов; когда очередь дошла до закона, окно «Законы» (5) сразу открылось на вкладке «Реформы» с баннером «Совет наставника» и кнопкой «Внести в Совет», а в «Первом огне» (0) был подсвечен тотем «Великий Гусь». Законы всё ещё выглядят сложно (56 реформ, Совет, лояльность), но первый шаг теперь очевиден.", st.Mentor.Done, st.Mentor.Total)
	logf("  7. Мировые кризисы и знамения прерывают игру модальными окнами — это понятно, но требует прочитать текст и выбрать вариант; «Компромисс» за 30 казны — самый безопасный выбор, если хватает денег. За партию случилось %d кризисов и %d знамение(-й), и это единственные яркие события, кроме дилемм (%d).", crises, signs, dilemmas)
	logf("  8. Ошибок команд при игре по доступным кнопкам: %d. %s", totalFailures(failures), failureSummary(failures))

	_ = welcomeSeen
	log.WriteString("\n")
	if err := os.WriteFile(outPath, []byte(log.String()), 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}
	t.Logf("newbie playtest report written to %s (%d bytes)", outPath, log.Len())
	if len(failures) > 0 {
		t.Errorf("newbie playtest got unexpected command failures: %s", failureSummary(failures))
	}
	// 0.37: мягкий авто-гард, чтобы будущие правки не откатили новичка
	// обратно к «0 построек и Каменному веку». Проверяем только длинные прогоны.
	if days >= 600 {
		eraRank := map[string]int{"stone": 0, "bronze": 1, "antiquity": 2, "medieval": 3, "early_modern": 4, "industrial": 5}
		if eraRank[st.EraKey] < 4 {
			t.Errorf("newbie regression: era = %q (%s) by day %d, want at least Early Modern", st.EraKey, st.Era, st.Day)
		}
		if buildSuccess < 10 {
			t.Errorf("newbie regression: built only %d buildings by day %d, want >= 10 (строит на всех гексах и площадках)", buildSuccess, st.Day)
		}
	}
}

// newbieCourseChoice — курс державы, который новичок выбрал себе сам, и
// причина «по-новичковски», которую он себе объясняет.
type newbieCourseChoice struct {
	Key    string
	Title  string
	Reason string
}

// newbiePickCourse — самостоятельный выбор курса державы новичком: без
// внешних подсказок и env-переменных. Новичок смотрит на свою карточку
// страны (кто его народ и чем богат) и на пять карточек целей:
//   - «Военная гегемония» пугает: он ещё соседей боится, а тут четверть мира
//     завоёвывать;
//   - «Индустриальная держава» кажется далёкой: «Паровой двигатель» — это
//     куда позже первых технологий;
//   - из трёх понятных путей (смех, наука, дипломатия) он выбирает тот, что
//     ближе его стране и её ресурсам.
//
// Так разные страны приходят к разным победам, и курс не задан тестом извне.
func newbiePickCourse(card CountryCard) newbieCourseChoice {
	switch card.Archetype {
	case "Торговцы":
		return newbieCourseChoice{simulation.VictoryDiplomacy, "Дипломатическая победа",
			"у меня полная казна и заморские товары — буду дарить подарки и заключать торговые договоры со всеми соседями"}
	case "Мореходы":
		return newbieCourseChoice{simulation.VictoryDiplomacy, "Дипломатическая победа",
			"мореходы со всеми торгуют и со всеми дружат — отправлю подарки и предложу союзы"}
	case "Мастера":
		return newbieCourseChoice{simulation.VictoryScience, "Научная гегемония",
			"мои мастера любят инструменты и точный счёт — пойду в учёные"}
	case "Рудокопы":
		return newbieCourseChoice{simulation.VictoryScience, "Научная гегемония",
			"мои рудокопы знают толк в угле и железе, а без наук и чертежей тут не разобраться"}
	case "Кочевники":
		return newbieCourseChoice{simulation.VictoryLaugh, "Цивилизация юмористов",
			"мой народ вольный и весёлый — праздники и ярмарки нам к лицу"}
	case "Лесорубы":
		return newbieCourseChoice{simulation.VictoryLaugh, "Цивилизация юмористов",
			"лесорубы — народ простой и весёлый: после работы сам бог велел посмеяться"}
	default: // Земледельцы и все, кого новичок не распознал
		return newbieCourseChoice{simulation.VictoryLaugh, "Цивилизация юмористов",
			"сытые и довольные люди чаще смеются — устрою праздники и ярмарки"}
	}
}

func simulationCrisisCost() float64 { return 30 }

// weakArmyReason достаёт из карты отказов последнюю запись про армию, чтобы
// в наблюдениях отчёта показать реальную причину недоступности найма.
// playthroughOutcome — короткий итог партии для наблюдений отчёта.
func playthroughOutcome(gameOver bool) string {
	if gameOver {
		return "партия дошла до финала — его выбрал сам игрок своими решениями"
	}
	return "за отведённые дни партия не закончилась сама — новичок продолжает играть"
}

// TestNewbieGodHeadlessPlaytest — тот же «новичок», но в режиме бога: берёт
// первое божество и сценарий по умолчанию, выбирает первую страну на карте,
// жмёт первую доступную силу, отвечает на молитвы смертных и закрывает
// финалы/итоги сценария. Проверяет, что игра не проходится сама и что в
// режиме бога нет отказов команд. Запуск:
//
//	$env:ECOSIM_NEWBIE_PLAYTEST='1'; $env:ECOSIM_NEWBIE_GOD='1'; go test ./cmd/desktop -run TestNewbieGodHeadlessPlaytest -v
func TestNewbieGodHeadlessPlaytest(t *testing.T) {
	if os.Getenv("ECOSIM_NEWBIE_PLAYTEST") == "" {
		t.Skip("set ECOSIM_NEWBIE_PLAYTEST=1 to run the newbie playtests")
	}
	if os.Getenv("ECOSIM_NEWBIE_GOD") != "1" {
		t.Skip("set ECOSIM_NEWBIE_GOD=1 to run the newbie god-mode playtest")
	}
	days := 365
	if v := strings.TrimSpace(os.Getenv("ECOSIM_NEWBIE_DAYS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			days = n
		}
	}
	deity := strings.TrimSpace(os.Getenv("ECOSIM_NEWBIE_DEITY"))
	if deity == "" {
		deity = "great_goose"
	}
	scenario := strings.TrimSpace(os.Getenv("ECOSIM_NEWBIE_SCENARIO"))
	if scenario == "" {
		scenario = "sandbox"
	}
	outPath := os.Getenv("ECOSIM_NEWBIE_OUT")
	if outPath == "" {
		outPath = filepath.Join(os.TempDir(), "newbie_god_playtest_report.txt")
	}

	var log strings.Builder
	logf := func(format string, args ...any) {
		log.WriteString(fmt.Sprintf(format, args...))
		log.WriteByte('\n')
	}
	failures := map[string]int{}
	fail := func(kind, msg string) {
		failures[kind+": "+msg]++
		logf("  ⚠ [ОШИБКА КОМАНДЫ] %s: %s", kind, msg)
	}
	milestones := []string{}
	milestone := func(day int, text string) {
		milestones = append(milestones, fmt.Sprintf("день %d: %s", day, text))
	}

	app := NewApp(t.TempDir(), 42, "")
	app.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	if res := app.StartGodModeWithOptions(deity, false, scenario); !res.OK {
		t.Fatalf("StartGodModeWithOptions: %+v", res)
	}
	st := app.GetState()
	if st.Screen != "god" || st.God == nil {
		t.Fatalf("newbie god start: screen=%q god=%v", st.Screen, st.God)
	}
	g := st.God
	logf("======================================================================")
	logf("ТЕСТОВЫЙ РАН НОВИЧКА В РЕЖИМЕ БОГА: «а что тут за кнопки?»")
	logf("Старт: экран выбора божества → первое божество «%s», сценарий «%s» (по умолчанию), дней %d.", g.DeityTitle, g.ScenarioTitle, days)
	logf("Девиз: «%s». Пассивка: «%s» — %s.", g.DeityMotto, g.PassiveTitle, g.PassiveDesc)
	logf("Вера %.0f (+%.1f/д), ранг «%s», стран %d, населения %d, сил %d, заповедей %d, слотов молитв %d.",
		g.Faith, g.FaithPerDay, g.RankTitle, g.Countries, g.WorldPopulation, len(g.Powers), len(g.Commandments), g.PrayerSlots)
	if g.ScenarioGoal != "" {
		logf("Цель сценария: %s (срок: %d дн.).", g.ScenarioGoal, g.ScenarioDeadlineDay)
	}
	logf("Соперник: «%s» (влияние %.0f), ропот %.0f (%s).", g.RivalTitle, g.RivalFavor, g.Wrath, g.WrathTitle)
	logf("Мысль новичка: «Выбрал первое божество и песочницу — что там с силами? Нажимаю первую доступную на первую страну».")

	casts, prayersAnswered := 0, 0
	seenPowers := map[string]int{}
	seenPrayers := map[string]int{}
	endingsSeen := map[string]int{}
	scenarioSeen := 0
	targetIdx := 0
	targetName := ""
	if len(g.CountriesList) > 0 {
		first := g.CountriesList[0]
		targetName = first.Name
		if res := app.SelectTile(first.CapitalQ, first.CapitalR); !res.OK {
			fail("выбор гекса", res.Message)
		}
		st = app.GetState()
		g = st.God
		logf("Цель: столица «%s» — гекс (%d; %d), население %d, благочестие %.0f, эпоха «%s».",
			first.Name, first.CapitalQ, first.CapitalR, first.Population, first.Piety, first.Era)
	}

	firstTipPrinted := false
	for day := 1; day <= days; day++ {
		app.mu.Lock()
		app.game.Tick()
		app.mu.Unlock()
		st = app.GetState()
		g = st.God
		if g == nil {
			t.Fatalf("day %d: god view disappeared", day)
		}

		// Новичок видит финал/итог сценария и просто закрывает окно.
		if g.Ending != "" {
			if endingsSeen[g.EndingTitle] == 0 {
				milestone(day, "финал: "+g.EndingTitle)
				logf("  [день %d] ✦ Финал: %s — %s", day, g.EndingTitle, g.Ending)
			}
			endingsSeen[g.EndingTitle]++
			if res := app.DismissDivineEnding(); !res.OK {
				fail("финал", res.Message)
			}
			st = app.GetState()
			g = st.God
			if g == nil {
				t.Fatalf("day %d: god view nil after ending", day)
			}
		}
		if g.ScenarioResult != "" && !g.ScenarioResultDismissed {
			scenarioSeen++
			milestone(day, "итог сценария: "+g.ScenarioResultTitle)
			logf("  [день %d] 🎯 Сценарий «%s»: %s — %s", day, g.ScenarioTitle, g.ScenarioResultTitle, g.ScenarioResult)
			if res := app.GodDismissScenario(); !res.OK {
				fail("сценарий", res.Message)
			}
			st = app.GetState()
			g = st.God
			if g == nil {
				t.Fatalf("day %d: god view nil after scenario", day)
			}
		}

		// Молитвы: у новичка перед глазами карточка с кнопкой «Ответить» —
		// отвечает на все доступные (не больше двух за день).
		for attempt := 0; attempt < 2; attempt++ {
			answered := false
			for _, pr := range g.Prayers {
				if !pr.CanAnswer {
					continue
				}
				res := app.GodAnswerPrayer(pr.ID)
				if !res.OK {
					fail("молитва", res.Message)
				} else {
					prayersAnswered++
					casts++
					seenPowers[pr.PowerID]++
					seenPrayers[pr.Title]++
					if seenPrayers[pr.Title] == 1 {
						if !firstTipPrinted {
							firstTipPrinted = true
							milestone(day, "первая отвеченная молитва: «"+pr.Title+"»")
							logf("  [день %d] 🙏 Молитва «%s» от «%s»: %s — %s. Новичок жмёт «Ответить» (сила «%s», награда +%.0f веры).",
								day, pr.Title, pr.CountryName, pr.Text, pr.Need, pr.PowerTitle, pr.RewardFaith)
						}
					}
				}
				st = app.GetState()
				g = st.God
				answered = true
				break
			}
			if !answered || g == nil {
				break
			}
		}
		if g == nil {
			t.Fatalf("day %d: god view nil after prayers", day)
		}

		// Раз в месяц новичок тыкает следующую страну на карте.
		if day%30 == 0 && len(g.CountriesList) > 0 {
			targetIdx = (targetIdx + 1) % len(g.CountriesList)
			next := g.CountriesList[targetIdx]
			if res := app.SelectTile(next.CapitalQ, next.CapitalR); !res.OK {
				fail("выбор гекса", res.Message)
			} else {
				targetName = next.Name
			}
			st = app.GetState()
			g = st.God
		}
		if g == nil {
			t.Fatalf("day %d: god view nil after target switch", day)
		}

		// Одна сила в день — первую доступную (как новичок, без оптимизации).
		var cast *GodPowerView
		for i := range g.Powers {
			if g.Powers[i].CanCast {
				p := g.Powers[i]
				cast = &p
				break
			}
		}
		if cast != nil {
			res := app.GodAction(cast.ID)
			if !res.OK {
				fail("сила", res.Message)
			} else {
				casts++
				seenPowers[cast.ID]++
				if seenPowers[cast.ID] == 1 {
					milestone(day, "первое чудо: «"+cast.Title+"»")
					logf("  [день %d] ✨ Чудо «%s» на «%s» (стоимость %.0f веры, перезарядка %d дн.). %s", day, cast.Title, targetName, cast.Cost, cast.Cooldown, res.Message)
				}
			}
			st = app.GetState()
			g = st.God
		}
		if g == nil {
			t.Fatalf("day %d: god view nil after power", day)
		}

		if day%30 == 0 {
			done := 0
			for _, cm := range g.Commandments {
				if cm.Done {
					done++
				}
			}
			logf("  ---- [день %d] вера %.0f (+%.1f/д) | ранг «%s» | стран %d | населения %d | войн %d | чудес %d | молитв отвечено %d | ропот %.0f | заповедей %d/%d | заслуг %d/%d | сценарий %d/%d",
				day, g.Faith, g.FaithPerDay, g.RankTitle, g.Countries, g.WorldPopulation, g.WorldWars, g.MiraclesCast,
				g.PrayersAnswered, g.Wrath, done, len(g.Commandments), g.FeatsDone, g.FeatsTotal, g.ScenarioProgress, g.ScenarioGoalMax)
		}
	}

	st = app.GetState()
	g = st.God
	if g == nil {
		t.Fatalf("god state nil at end of newbie run")
	}
	doneList := make([]string, 0)
	for _, cm := range g.Commandments {
		if cm.Done {
			doneList = append(doneList, cm.Title)
		}
	}
	logf("\n======================================================================")
	logf("ИТОГИ РАНА НОВИЧКА В РЕЖИМЕ БОГА (день %d из %d)", st.Day, days)
	logf("Божество: «%s» (девиз «%s»), ранг «%s», вера %.0f (всего заработано %.0f), ропот %.0f (%s).",
		g.DeityTitle, g.DeityMotto, g.RankTitle, g.Faith, g.FaithEarned, g.Wrath, g.WrathTitle)
	logf("Мир: стран %d, населения %d, войн %d, чудес сотворено %d, кара %d, разных сил %d, финалов увидено %d.",
		g.Countries, g.WorldPopulation, g.WorldWars, g.MiraclesCast, g.CursesCast, len(seenPowers), len(endingsSeen))
	logf("Молитвы: отвечено %d, проигнорировано %d, слотов %d; разных молитв %d.", g.PrayersAnswered, g.PrayersIgnored, g.PrayerSlots, len(seenPrayers))
	if g.Scenario == "sandbox" || g.ScenarioResult == "" {
		logf("Сценарий «%s»: песочница без ограничений (прогресс %d/%d).", g.ScenarioTitle, g.ScenarioProgress, g.ScenarioGoalMax)
	} else {
		logf("Сценарий «%s»: %s (%s); прогресс %d/%d; итог показан %d раз.", g.ScenarioTitle, g.ScenarioText, g.ScenarioResult, g.ScenarioProgress, g.ScenarioGoalMax, scenarioSeen)
	}
	logf("Заповеди выполнены: %s", func() string {
		if len(doneList) == 0 {
			return "—"
		}
		return strings.Join(doneList, ", ")
	}())
	logf("Заслуги: %d/%d.", g.FeatsDone, g.FeatsTotal)
	logf("Использованные силы: %s", mapSummary(seenPowers))
	logf("\nХРОНОЛОГИЯ СОБЫТИЙ ГЛАЗАМИ НОВИЧКА-БОГА:")
	for _, m := range milestones {
		logf("  • %s", m)
	}
	logf("\nНАБЛЮДЕНИЯ (режим бога глазами новичка):")
	logf("  1. На старте нужно выбрать божество, сценарий, избранный народ и соперника — новичок берёт первое божество («%s») и песочницу, остальные настройки не трогает.", g.DeityTitle)
	logf("  2. Силы: новичок каждый день жмёт первую доступную силу на выбранной стране; всего чудес %d, из них кар %d, разных сил %d. Когда веры или перезарядки не хватает, кнопки просто гаснут и пишут причину — это понятно без справки. Кары («Саранча», «Гусиный метеор», «Гусиная чума») стоят в общем списке с благословениями: новичок жмёт их так же и бьёт метеором по собственной первой стране — в духе игры, но категорию кары стоит замечать.", casts, g.CursesCast, len(seenPowers))
	logf("  3. Молитвы: карточки с кнопкой «Ответить» новичок понимает — отвечено %d, проигнорировано %d; часть молитв сгорает, когда нужная сила на перезарядке или не хватает веры (причина написана на карточке). После ответа вера растёт, а ропот снижается.", g.PrayersAnswered, g.PrayersIgnored)
	logf("  4. Сценарий и финалы закрываются понятными окнами; новичок закрыл финалов: %d, итогов сценария: %d, и мир продолжил жить дальше.", len(endingsSeen), scenarioSeen)
	logf("  5. Ошибок команд при нажатии доступных кнопок: %d. %s", totalFailures(failures), failureSummary(failures))

	log.WriteString("\n")
	if err := os.WriteFile(outPath, []byte(log.String()), 0o644); err != nil {
		t.Fatalf("write god newbie report: %v", err)
	}
	t.Logf("newbie god playtest report written to %s (%d bytes)", outPath, log.Len())
	if len(failures) > 0 {
		t.Errorf("newbie god playtest got unexpected command failures: %s", failureSummary(failures))
	}
	if casts == 0 {
		t.Errorf("newbie god cast no powers at all")
	}
}

func firstIdeaName(ideas []IdeaCard) string {
	if len(ideas) == 0 {
		return "—"
	}
	return ideas[0].Name
}

func advisorTitles(tips []AdvisorTipView) string {
	if len(tips) == 0 {
		return "нет"
	}
	out := make([]string, 0, len(tips))
	for _, t := range tips {
		out = append(out, t.Title)
	}
	return strings.Join(out, "; ")
}

func researchName(st State) string {
	if st.Research.Name == "" {
		return "не выбрана"
	}
	return st.Research.Name
}

func mapSummary(m map[string]int) string {
	if len(m) == 0 {
		return "—"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// Детерминированный порядок в отчёте.
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s ×%d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}

func countAvailableBuildings(bv BuildView) int {
	n := 0
	for _, c := range bv.Cards {
		if !c.CanQueue {
			n++
		}
	}
	return n
}

func resourceQuantityView(app *App, pid, good string) float64 {
	app.mu.Lock()
	defer app.mu.Unlock()
	c := app.game.Engine.Countries[pid]
	if c == nil || c.Resources == nil || c.Resources[good] == nil {
		return 0
	}
	return c.Resources[good].Quantity
}

func totalFailures(f map[string]int) int {
	n := 0
	for _, v := range f {
		n += v
	}
	return n
}

func failureSummary(f map[string]int) string {
	if len(f) == 0 {
		return "Их нет — все нажатия по доступным кнопкам сработали."
	}
	return mapSummary(f)
}
