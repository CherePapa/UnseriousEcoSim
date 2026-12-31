package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// AdvisorTipView — подсказка «Гусиного советника» (0.18) в шапке игры.
// Severity: danger | warn | info. Window — окно, которое откроет кнопка.
type AdvisorTipView struct {
	ID       string         `json:"id"`
	Severity string         `json:"severity"`
	Title    string         `json:"title"`
	Text     string         `json:"text"`
	Window   string         `json:"window,omitempty"`
	Action   string         `json:"action,omitempty"`
	Payload  map[string]any `json:"payload,omitempty"` // 0.37: куда вести кнопку (например, гекс для стройки)
	// 0.39: через сколько дней случится угроза (0 — срок не определён).
	DeadlineDays int `json:"deadlineDays,omitempty"`
}

// advisorLocked собирает до трёх самых полезных советов для игрока.
// Советник не управляет страной, а объясняет, что горит и куда нажать.
func (a *App) advisorLocked(player *simulation.Country) []AdvisorTipView {
	e := a.game.Engine
	if e == nil || player == nil {
		return nil
	}
	tips := make([]AdvisorTipView, 0, 4)
	add := func(t AdvisorTipView) {
		if t.Action == "" && t.Window != "" {
			t.Action = "Открыть"
		}
		tips = append(tips, t)
	}

	// 1. Война: самый опасный противник (0.37: совет не повторяется каждый день —
	// опасность раз в 5 дней, спокойное напоминание раз в 15).
	if war := worstWarFor(e, player.ID); war != nil {
		army := e.TotalArmyStrength(player.ID)
		switch {
		case army <= 0:
			if a.advisorSpacingOK("war_no_army", "danger", e.Time) {
				add(AdvisorTipView{
					ID: "war_no_army", Severity: "danger",
					Title:  fmt.Sprintf("Война с «%s» — полков нет", war.enemyName),
					Text:   "Срочно наймите полк в «Дипломатии» → «Войска» или заключите мир, пока враг не занял ваши гексы.",
					Window: "diplomacy", Action: "К дипломатии",
				})
			}
		case war.playerScore < 0:
			if a.advisorSpacingOK("war_losing", "danger", e.Time) {
				add(AdvisorTipView{
					ID: "war_losing", Severity: "danger",
					Title:  fmt.Sprintf("Война с «%s»: враг наступает", war.enemyName),
					Text:   "Ведите полки к занятым гексам или заключите мир в «Дипломатии» (6). На спокойных и обычных нравах враг не отберёт последние два гекса.",
					Window: "diplomacy", Action: "К дипломатии",
				})
			}
		default:
			if a.advisorSpacingOK("war", "warn", e.Time) {
				add(AdvisorTipView{
					ID: "war", Severity: "warn",
					Title:  fmt.Sprintf("Война с «%s» идёт", war.enemyName),
					Text:   "Выберите полк на карте и кликните цель, чтобы вести его в бой. Заключить мир можно в «Дипломатии» (6).",
					Window: "diplomacy", Action: "К дипломатии",
				})
			}
		}
	}

	// 1b. 0.36: полки без снабжения.
	if army0 := e.TotalArmyStrength(player.ID); army0 > 0 && player.ArmyUnsupplied > 0 && a.advisorSpacingOK("army_supply", "danger", e.Time) {
		missing := make([]string, 0, 3)
		for _, l := range e.ArmySupplyLines(player) {
			if !l.OK {
				missing = append(missing, fmt.Sprintf("%s (нужно %.1f в день, есть %.1f)", simulation.ResourceTitle(l.Good), l.Amount, l.Have))
			}
		}
		desertIn := simulation.ArmyUnsuppliedDesertAfter - player.ArmyUnsupplied
		if desertIn < 1 {
			desertIn = 1
		}
		add(AdvisorTipView{
			ID: "army_supply", Severity: "danger",
			Title:  "Полки без снабжения",
			Text:   fmt.Sprintf("Снабжение не поступает: %s. Полки теряют мораль (−5 в день), дерутся втрое хуже (×0.3), не пополняются; через %d дн. начнётся дезертирство. Постройте нужные мастерские (Ферма, Ткацкая мастерская, Мастерская инструментов, Пороховая мельница, Сталелитейный завод) или купите припасы на «Рынке» (4).", strings.Join(missing, "; "), desertIn),
			Window: "diplomacy", Action: "К войскам", DeadlineDays: desertIn,
		})
	}

	// 1c. 0.37: «Смутное время» после свержения власти.
	if player.OverthrowDays > 0 && a.advisorSpacingOK("overthrow", "danger", e.Time) {
		add(AdvisorTipView{
			ID: "overthrow", Severity: "danger",
			Title:  "Смутное время у власти",
			Text:   fmt.Sprintf("Власть свергнута, новая ещё не окрепла: налоги −30%%, наука −25%%, торговля −20%%, армия −20%%. Осталось %d дн. Держите города сытыми и довольными, чтобы не случилось второго переворота.", player.OverthrowDays),
			Window: "power", Action: "Города и власть", DeadlineDays: player.OverthrowDays,
		})
	}

	// 1d. 0.37: бунт или восстание в городе.
	if e.Soften && e.World != nil {
		if tile := worstRebelCity(e, player.ID); tile != nil && a.advisorSpacingOK("city_rebel", "danger", e.Time) {
			name := simulation.CityNameFor(player, tile)
			if name == "" {
				name = fmt.Sprintf("(%d; %d)", tile.Q, tile.R)
			}
			title := fmt.Sprintf("Бунт в городе %s", name)
			text := fmt.Sprintf("Город (%d; %d) бунтует: налоги не идут, мастерские почти стоят. Верность %.0f. Откройте «Города и власть» (F8): хлебные раздачи, уступки, суд или осада.", tile.Q, tile.R, tile.CityLoyalty)
			if tile.CityRebelStage >= 2 {
				title = fmt.Sprintf("Восстание в городе %s", name)
				text = fmt.Sprintf("Город (%d; %d) поднял восстание (мятежников %.0f). Полки рядом подавят его, а если не успеть — город отделится. Откройте «Города и власть» (F8): осада, хлебные раздачи, уступки или суд.", tile.Q, tile.R, tile.CityRebelStrength)
			}
			var deadline int
			if tile.CityRebelStage >= 2 {
				deadline = simulation.CityUprisingSecedeDays - tile.CityRebelDays
			} else {
				deadline = simulation.CityRiotToUprisingDays - tile.CityRebelDays
			}
			if deadline < 1 {
				deadline = 1
			}
			add(AdvisorTipView{ID: "city_rebel", Severity: "danger", Title: title, Text: text, Window: "power", Action: "Города и власть", DeadlineDays: deadline})
		}
	}

	// 1e. 0.37: город на грани бунта (верность < 30, но мятежа ещё нет) —
	// даём шанс вмешаться до дебафов.
	if e.Soften && e.World != nil {
		if tile := mostUnhappyCity(e, player.ID, 30); tile != nil && a.advisorSpacingOK("city_unrest", "warn", e.Time) {
			name := simulation.CityNameFor(player, tile)
			if name == "" {
				name = fmt.Sprintf("(%d; %d)", tile.Q, tile.R)
			}
			text := fmt.Sprintf("Верность города %s — %.0f/100: ещё чуть-чуть, и начнётся бунт (налоги 0, мастерские ×0,25, торговля −5%%). «Хлебные раздачи» +15 верности (15 казны и 15 пшеницы), «Уступки городу» +12 (40 казны) или «Суд над зачинщиками». Откройте «Города и власть» (F8).", name, tile.CityLoyalty)
			deadline := simulation.CityRiotDaysToStart - tile.CityRiotPressure
			if deadline < 1 {
				deadline = 1
			}
			add(AdvisorTipView{ID: "city_unrest", Severity: "warn", Title: fmt.Sprintf("Город %s на грани бунта", name), Text: text, Window: "power", Action: "Города и власть", Payload: map[string]any{"tab": "cities", "q": tile.Q, "r": tile.R}, DeadlineDays: deadline})
		}
	}

	// 1f. 0.39: прогноз запасов — товар тает и кончится в ближайшие дни.
	// Совет показывает срок и ведёт на «Рынок», где виден весь прогноз.
	if e.Soften {
		bestGood, bestDays := "", 0.0
		for _, good := range simulation.Goods() {
			delta := 0.0
			if player.StockDelta != nil {
				delta = player.StockDelta[good.ID]
			}
			if delta >= -0.001 {
				continue
			}
			qty := resourceQuantity(player, good.ID)
			if qty <= 0 {
				continue
			}
			days := qty / (-delta)
			if days <= 7 && (bestGood == "" || days < bestDays) {
				bestGood, bestDays = good.ID, days
			}
		}
		if bestGood != "" {
			daysInt := int(math.Ceil(bestDays))
			if daysInt < 1 {
				daysInt = 1
			}
			sev := "warn"
			if daysInt <= 3 {
				sev = "danger"
			}
			if a.advisorSpacingOK("goods_low_"+bestGood, sev, e.Time) {
				gName := goodName(bestGood)
				delta := -player.StockDelta[bestGood]
				qty := resourceQuantity(player, bestGood)
				text := fmt.Sprintf("Запас товара «%s»: %.0f, тает на %.1f в день — хватит примерно на %d дн. Купите на «Рынке» (4), наладьте выпуск или ограничьте расход, пока полки и горожане не остались без самого нужного.", gName, qty, delta, daysInt)
				add(AdvisorTipView{ID: "goods_low", Severity: sev, Title: fmt.Sprintf("%s кончается: %d дн.", gName, daysInt), Text: text, Window: "market", Action: "Открыть рынок", DeadlineDays: daysInt})
			}
		}
	}

	// 2. Первый шаг: без технологий страна хиреет, а игрок часто просто не
	// замечает, что науку нужно выбрать вручную.
	if len(player.Techs) == 0 && player.Research == "" && player.Era == simulation.EraStone {
		add(AdvisorTipView{
			ID: "first_science", Severity: "warn",
			Title:  "Начните с науки",
			Text:   "Без технологий ополчение слабеет, а соседи уходят вперёд. Откройте «Науку» (3): советник уже подставит первый курс, а вы сможете выбрать свой.",
			Window: "science", Action: "Открыть науку",
		})
	}

	// 2b. Наука: автовыбор выключен, игрок уже выбирал тему сам или советник
	// исчерпал свои стартовые подсказки — дальше выбор за игроком. Этот совет
	// важнее бытовых предупреждений (еда, недовольство), поэтому идёт выше них.
	if player.Research == "" && player.Era == simulation.EraStone && len(player.Techs) > 0 && a.advisorSpacingOK("science_idle", "warn", e.Time) {
		text := "Выберите технологию в «Науке» (3) или включите автовыбор советника в настройках (F10)."
		if e.PlayerAssist {
			text = fmt.Sprintf("Гусиный советник помог с первыми технологиями (до %d) и теперь ждёт вашего выбора. Откройте «Науку» (3) и выберите, что исследовать дальше; автовыбор можно включить заново в настройках (F10).", simulation.AutoResearchMaxPicks)
		}
		add(AdvisorTipView{
			ID: "science_idle", Severity: "warn",
			Title:  "Наука стоит на месте",
			Text:   text,
			Window: "science", Action: "Открыть науку",
		})
	}

	// 2c. 0.37: стройка простаивает — свободна площадка, есть места и доступная
	// постройка. Совет ведёт прямо на гекс (кнопка «Строить»).
	if e.Soften && e.World != nil {
		sites := e.ConstructionSites(player)
		usedSites := 0
		for _, o := range player.Construction {
			if !o.Council {
				usedSites++
			}
		}
		if sites > usedSites && a.advisorSpacingOK("build_idle", "info", e.Time) {
			if cands := e.QuickBuildCandidates(player.ID, 60, true, 1); len(cands) > 0 {
				cand := cands[0]
				capFull := false
				if capTile := e.CapitalTile(player); capTile != nil {
					capFull = e.TileSlotUsage(player, capTile) >= simulation.BuildingSlots(capTile, player.Era)
				}
				title := "Стройка простаивает"
				if capFull {
					title = "Столица забита — свободны другие гексы"
				}
				where := fmt.Sprintf("на (%d; %d)", cand.Q, cand.R)
				if t := e.World.TileAt(cand.Q, cand.R); t != nil && t.City > 0 {
					if n := simulation.CityNameFor(player, t); n != "" {
						where = fmt.Sprintf("в городе %s (%d; %d)", n, cand.Q, cand.R)
					}
				}
				text := fmt.Sprintf("Свободно площадок: %d из %d, а постройки дают доход и снабжение. Можно начать «%s» %s — в окне построек видны и другие ваши гексы со свободными местами.", sites-usedSites, sites, cand.Name, where)
				add(AdvisorTipView{ID: "build_idle", Severity: "info", Title: title, Text: text, Window: "build", Action: "Строить", Payload: map[string]any{"q": cand.Q, "r": cand.R}})
			}
		}
	}

	// 2d. 0.37: как двигать текущую эпоху — очки стадии и окно эпохи.
	if tip, ok := eraStageAdvice(e, player); ok && a.advisorSpacingOK("era_stage", "info", e.Time) {
		add(tip)
	}

	// 2e. 0.37: можно принять закон — Совет одобрит реформу.
	if player.EnactingLaw == "" && player.LawCooldown == 0 && a.advisorSpacingOK("law_ready", "info", e.Time) {
		lv := a.lawsLocked(player)
		var pick *LawCard
		for i := range lv.Laws {
			card := &lv.Laws[i]
			if card.Available && card.CouncilPasses && !card.Active && !card.Enacting {
				pick = card
				break
			}
		}
		if pick != nil {
			add(AdvisorTipView{
				ID: "law_ready", Severity: "info",
				Title:  "Можно принять закон: «" + pick.Name + "»",
				Text:   fmt.Sprintf("Совет сословий одобрит реформу (%d голосов «за» из 100), а закон даст постоянные бонусы. Откройте «Законы» (5) → «Реформы».", pick.CouncilYes),
				Window: "laws", Action: "Законы", Payload: map[string]any{"tab": "reforms"},
			})
		}
	}

	// 2f. 0.37: в Совете ждут решения петиций.
	if n := len(player.CouncilProposals); n > 0 && a.advisorSpacingOK("council_petition", "info", e.Time) {
		add(AdvisorTipView{
			ID: "council_petition", Severity: "info",
			Title:  fmt.Sprintf("В Совете ждут решения петиций: %d", n),
			Text:   "Примите подходящую петицию в «Сословия и власть» (1) → «Совет» или отклоните её — иначе она висит без дела.",
			Window: "states", Action: "Совет", Payload: map[string]any{"tab": "council"},
		})
	}

	// 2g. 0.37: торговые пути простаивают.
	if len(player.TradePartners) > 0 && a.advisorSpacingOK("trade_routes", "info", e.Time) {
		cap := e.TradeRouteCap(player.ID)
		used := 0
		for _, r := range e.TradeRoutes {
			if r != nil && r.Owner == player.ID {
				used++
			}
		}
		if cap > used {
			add(AdvisorTipView{
				ID: "trade_routes", Severity: "info",
				Title:  "Торговые пути простаивают",
				Text:   fmt.Sprintf("С торговыми партнёрами можно открыть ещё %d путей: они везут излишки соседям по 97%% рыночной цены. Откройте «Рынок» (4) → «Торговые пути».", cap-used),
				Window: "market", Action: "Торговые пути", Payload: map[string]any{"tab": "routes"},
			})
		}
	}

	// 3. Претенденты на престол.
	if len(player.Pretenders) > 0 && a.advisorSpacingOK("pretenders", "warn", e.Time) {
		add(AdvisorTipView{
			ID: "pretenders", Severity: "warn",
			Title:  fmt.Sprintf("Претендентов на престол: %d", len(player.Pretenders)),
			Text:   "Назначьте наследника и примите меры в «Короне и крови» (9), пока заговор не перерос в переворот.",
			Window: "dynasty", Action: "Корона и кровь",
		})
	}

	// 4. Самое недовольное сословие.
	if st, title, ok := angriestEstate(player); ok && st.Loyalty < 35 {
		severity := "warn"
		if st.Loyalty < 20 {
			severity = "danger"
		}
		text := "Примите петицию в «Сословиях и власти» (1) или дайте привилегию, иначе будет бунт."
		if len(player.CouncilProposals) > 0 {
			text = fmt.Sprintf("В Совете ждут решения %d петиций. Примите подходящую в «Сословиях и власти» (1) или дайте привилегию, иначе будет бунт.", len(player.CouncilProposals))
			if pr := player.CouncilProposals[0]; pr != nil && pr.Title != "" {
				if pr.Effect != "" {
					text = fmt.Sprintf("В Совете ждут решения %d петиций, например «%s» (%s). Примите подходящую в «Сословиях и власти» (1) или дайте привилегию, иначе будет бунт.", len(player.CouncilProposals), pr.Title, pr.Effect)
				} else {
					text = fmt.Sprintf("В Совете ждут решения %d петиций, например «%s». Примите подходящую в «Сословиях и власти» (1) или дайте привилегию, иначе будет бунт.", len(player.CouncilProposals), pr.Title)
				}
			}
		}
		if a.advisorSpacingOK("unrest", severity, e.Time) {
			add(AdvisorTipView{
				ID: "unrest", Severity: severity,
				Title:  fmt.Sprintf("«%s» недовольно: лояльность %d", title, int(st.Loyalty+0.5)),
				Text:   text,
				Window: "states", Action: "Сословия",
			})
		}
	}

	// 4b. 0.36: горожанам не хватает обязательных товаров.
	if short := e.CityNeedsShortfall(player); len(short) > 0 && a.advisorSpacingOK("city_needs", "warn", e.Time) {
		advice := map[string]string{
			"одежда": "Одежду шьёт Швейная мастерская из тканей (Ткацкая мастерская из шерсти).",
			"еда (пшеница или рыба)": "Постройте Ферму или Рыбацкий стан либо включите автоторговлю в «Рынке» (4).",
		}
		parts := make([]string, 0, len(short))
		for _, s := range short {
			if h, ok := advice[s]; ok {
				parts = append(parts, fmt.Sprintf("не хватает: %s — %s", s, h))
			} else {
				parts = append(parts, "не хватает: "+s)
			}
		}
		add(AdvisorTipView{
			ID: "city_needs", Severity: "warn",
			Title:  "Горожане недовольны",
			Text:   strings.Join(parts, " ") + " Пока дефицит не закрыт, население растёт медленнее, а благоустройство городов тает.",
			Window: "market", Action: "Рынок",
		})
	}

	// 5. Еда и голод.
	wheat := resourceQty(player, "wheat")
	growth := e.PopulationGrowthPerDay(player)
	if wheat < 20 || (growth < 0 && wheat < 60) {
		severity := "warn"
		if wheat < 5 {
			severity = "danger"
		}
		add(AdvisorTipView{
			ID: "food", Severity: severity,
			Title:  "Хлеб на исходе",
			Text:   fmt.Sprintf("Пшеницы %.0f, прирост населения %+.1f в день. Постройте ферму на своём гексе (7) или включите автоторговлю в «Рынке» (4).", wheat, growth),
			Window: "market", Action: "Рынок",
		})
	}

	// 7. Каменный век: что делать до бронзы.
	if player.Era == simulation.EraStone && player.StoneReady {
		if player.StoneStage < 3 {
			progress := e.StoneProgress(player)
			need := simulation.StoneStageThreshold(player.StoneStage + 1)
			if a.advisorSpacingOK("stone_age", "info", e.Time) {
				add(AdvisorTipView{
					ID: "stone_age", Severity: "info",
					Title: fmt.Sprintf("Каменный век: «%s»", simulation.StoneStageTitle(player.StoneStage)),
					Text: fmt.Sprintf("Очков древности %d/%d до стадии «%s». Обряды шамана, охота, наскальные рисунки и союзы с племенами ускоряют переход к бронзе — откройте «Первый огонь» (0).",
						progress, need, simulation.StoneStageTitle(player.StoneStage+1)),
					Window: "stoneage", Action: "Первый огонь",
				})
			}
		} else if !e.HasTech(player.ID, "bronze_working") && a.advisorSpacingOK("bronze_path", "info", e.Time) {
			add(AdvisorTipView{
				ID: "bronze_path", Severity: "info",
				Title:  "Путь к бронзе открыт",
				Text:   "Стадия «Вождество» достигнута. Изучите «Бронзовую обработку» в «Науке» (3) — и откроется Бронзовый век.",
				Window: "science", Action: "Открыть науку",
			})
		}
	}

	// 8. Армия слабее соседей.
	army := e.TotalArmyStrength(player.ID)
	strongestID, strongestPower := "", 0.0
	for _, id := range e.BorderCountries(player.ID) {
		if power := e.TotalArmyStrength(id); power > strongestPower {
			strongestID, strongestPower = id, power
		}
	}
	if strongestID != "" && strongestPower > 0 && army < strongestPower*0.55 && a.advisorSpacingOK("weak_army", func() string {
		if e.Rules.Normalized().Aggression == simulation.AggressionPeaceful {
			return "info"
		}
		return "warn"
	}(), e.Time) {
		severity := "warn"
		peaceful := e.Rules.Normalized().Aggression == simulation.AggressionPeaceful
		if peaceful {
			severity = "info"
		}
		offer := e.ArmyRecruitOffer(player.ID)
		needHint := armyRecruitNeedHint(offer.Reason)
		text := fmt.Sprintf("Ополчение %.0f против %.0f у соседа «%s». Наймите полк в «Дипломатии» (6) → «Войска» или заручитесь союзом.%s", army, strongestPower, countryName(e, strongestID), needHint)
		if peaceful {
			text = fmt.Sprintf("Ополчение %.0f против %.0f у соседа «%s». На спокойных нравах соседи первыми не нападут, но полк пригодится для охоты на племена и защиты.%s", army, strongestPower, countryName(e, strongestID), needHint)
		}
		add(AdvisorTipView{
			ID: "weak_army", Severity: severity,
			Title:  fmt.Sprintf("Сосед «%s» сильнее вашего войска", countryName(e, strongestID)),
			Text:   text,
			Window: "diplomacy", Action: "К войскам",
		})
	}

	// 9. Пустая казна.
	if player.Treasury < 20 {
		add(AdvisorTipView{
			ID: "treasury", Severity: "info",
			Title:  "Казна почти пуста",
			Text:   "Проверьте налоги в «Законах» (5) или продайте излишки на «Рынке» (4).",
			Window: "market", Action: "Рынок",
		})
	}

	// 0.37: советы сортируются по важности «что делать сейчас»: опасности выше,
	// затем наука/стройка/эпоха, затем бытовые предупреждения и шум (война,
	// претенденты, недовольство). Показываем не больше трёх.
	prio := map[string]int{
		"war_no_army": 0, "war_losing": 0, "army_supply": 1, "overthrow": 1, "city_rebel": 1,
		"first_science": 2, "science_idle": 2,
		"build_idle": 3, "bronze_path": 3,
		"era_stage": 4, "stone_age": 4, "city_unrest": 4, "law_ready": 4, "council_petition": 4,
		"weak_army": 5, "city_needs": 5, "food": 5,
		"war": 6, "treasury": 6, "trade_routes": 6,
		"unrest": 7, "pretenders": 8,
	}
	sort.SliceStable(tips, func(i, j int) bool {
		pi, pj := prio[tips[i].ID], prio[tips[j].ID]
		if pi == 0 && tips[i].ID == "" {
			pi = 9
		}
		if pj == 0 && tips[j].ID == "" {
			pj = 9
		}
		return pi < pj
	})
	if len(tips) > 3 {
		tips = tips[:3]
	}
	return tips
}

type advisorWar struct {
	enemyID     string
	enemyName   string
	playerScore int
}

// worstWarFor ищет самую тяжёлую для игрока войну.
func worstWarFor(e *simulation.Engine, playerID string) *advisorWar {
	var worst *advisorWar
	for _, w := range e.Wars {
		if w == nil || (w.Attacker != playerID && w.Defender != playerID) {
			continue
		}
		enemyID := w.Defender
		score := w.Score // >0 — перевес игрока; <0 — игрок уступает
		if w.Attacker != playerID {
			enemyID = w.Attacker
			score = -w.Score
		}
		cand := &advisorWar{enemyID: enemyID, enemyName: countryName(e, enemyID), playerScore: score}
		if worst == nil || cand.playerScore < worst.playerScore {
			worst = cand
		}
	}
	return worst
}

// advisorSpacingOK не даёт «шумным» советам повторяться каждый день:
// напоминание показывается с паузой, а опасность (danger) — почти сразу.
func (a *App) advisorSpacingOK(id, severity string, day int) bool {
	cooldown := 12
	switch id {
	case "pretenders":
		cooldown = 28
	case "unrest":
		cooldown = 20
	case "war":
		cooldown = 15
	case "war_no_army", "war_losing":
		cooldown = 5
	case "build_idle":
		cooldown = 12
	case "era_stage":
		cooldown = 15
	case "city_unrest":
		cooldown = 12
	case "law_ready":
		cooldown = 30
	case "council_petition":
		cooldown = 20
	case "trade_routes":
		cooldown = 25
	case "weak_army":
		cooldown = 20
	case "stone_age":
		cooldown = 20
	case "bronze_path", "science_idle":
		cooldown = 10
	case "army_supply":
		cooldown = 5
	case "city_needs":
		cooldown = 12
	case "city_rebel":
		cooldown = 5
	case "overthrow":
		cooldown = 10
	}
	if severity == "danger" {
		cooldown = 5
	}
	if a.advisorShownDay == nil {
		a.advisorShownDay = map[string]int{}
	}
	// Состояние пересчитывается несколько раз за день (тикающий движок,
	// действия игрока, запросы UI). Если совет уже показан сегодня, повторный
	// расчёт в тот же день не должен его прятать — пауза считается по дням.
	if last, ok := a.advisorShownDay[id]; ok {
		if last == day {
			return true
		}
		if day-last < cooldown {
			return false
		}
	}
	a.advisorShownDay[id] = day
	return true
}

// sortAdvisorTips (0.39) ставит вперёд самые срочные советы: danger → warn →
// info, внутри уровня — с известным сроком и меньшим сроком раньше.
func sortAdvisorTips(tips []AdvisorTipView) {
	rank := func(sev string) int {
		switch sev {
		case "danger":
			return 0
		case "warn":
			return 1
		default:
			return 2
		}
	}
	sort.SliceStable(tips, func(i, j int) bool {
		ri, rj := rank(tips[i].Severity), rank(tips[j].Severity)
		if ri != rj {
			return ri < rj
		}
		di, dj := tips[i].DeadlineDays, tips[j].DeadlineDays
		if (di > 0) != (dj > 0) {
			return di > 0
		}
		if di != dj {
			return di < dj
		}
		return false
	})
}

func angriestEstate(c *simulation.Country) (*simulation.EstateState, string, bool) {
	var worst *simulation.EstateState
	title := ""
	for _, st := range c.Estates {
		if st == nil {
			continue
		}
		if worst == nil || st.Loyalty < worst.Loyalty {
			worst = st
			title = st.ID
			if def, ok := simulation.LookupEstate(st.ID); ok {
				title = def.Name
			}
		}
	}
	return worst, title, worst != nil
}

// worstRebelCity ищет самый тревожный мятежный город страны (восстание важнее бунта).
func worstRebelCity(e *simulation.Engine, countryID string) *simulation.Tile {
	if e == nil || e.World == nil {
		return nil
	}
	var worst *simulation.Tile
	for _, tile := range e.World.TilesByOwner(countryID) {
		if tile == nil || tile.City <= 0 || tile.CityRebelStage <= 0 {
			continue
		}
		if worst == nil || tile.CityRebelStage > worst.CityRebelStage ||
			(tile.CityRebelStage == worst.CityRebelStage && tile.CityRebelStrength > worst.CityRebelStrength) {
			worst = tile
		}
	}
	return worst
}

// armyRecruitNeedHint (0.37) подсказывает, где взять именно тот ресурс,
// которого не хватает для найма полка (а не всегда инструменты).
func armyRecruitNeedHint(reason string) string {
	if reason == "" {
		return ""
	}
	low := strings.ToLower(reason)
	switch {
	case strings.Contains(low, "ткан"):
		return fmt.Sprintf(" Сейчас полк недоступен: %s. Ткани делают в «Ткацкой мастерской» (нужна шерсть с овчарни) или покупают на «Рынке» (4).", reason)
	case strings.Contains(low, "инструмент"):
		return fmt.Sprintf(" Сейчас полк недоступен: %s. Инструменты делают в «Мастерской инструментов» (нужны железо и дерево) или покупают на «Рынке» (4).", reason)
	case strings.Contains(low, "желез"):
		return fmt.Sprintf(" Сейчас полк недоступен: %s. Железо даёт «Железный рудник» или «Рынок» (4).", reason)
	case strings.Contains(low, "казн"):
		return fmt.Sprintf(" Сейчас полк недоступен: %s. Продайте излишки на «Рынке» (4) или проверьте налоги (5).", reason)
	case strings.Contains(low, "снабжен"):
		return fmt.Sprintf(" Сейчас полк недоступен: %s. Сначала наладьте снабжение (Ферма, Ткацкая мастерская, Мастерская инструментов) или купите паёк на «Рынке» (4).", reason)
	default:
		return " Сейчас полк недоступен: " + reason + "."
	}
}

// eraStageAdvice (0.37) подсказывает, как набрать очки текущей стадии эпохи
// и какое окно для этого открыть.
func eraStageAdvice(e *simulation.Engine, c *simulation.Country) (AdvisorTipView, bool) {
	if e == nil || c == nil {
		return AdvisorTipView{}, false
	}
	var eraTitle, stageTitle, nextTitle, hint, window, action, hotkey string
	var have, need int
	switch c.Era {
	case simulation.EraBronze:
		if !c.BronzeReady || c.BronzeStage >= 3 {
			return AdvisorTipView{}, false
		}
		have = e.BronzeProgress(c)
		need = simulation.BronzeStageThreshold(c.BronzeStage + 1)
		eraTitle, stageTitle, nextTitle = "Бронзовый век", simulation.BronzeStageTitle(c.BronzeStage), simulation.BronzeStageTitle(c.BronzeStage+1)
		hint = "Очки стадии дают клинописные таблички писца, колесницы, караваны, торговые пути, постройки Бронзы и бронзовые законы"
		window, action, hotkey = "bronze", "Бронза и клинопись", "F2"
	case simulation.EraAntiquity:
		if !c.AntiquityReady || c.AntiquityStage >= 3 {
			return AdvisorTipView{}, false
		}
		have = e.AntiquityProgress(c)
		need = simulation.AntiquityStageThreshold(c.AntiquityStage + 1)
		eraTitle, stageTitle, nextTitle = "Античность", simulation.AntiquityStageTitle(c.AntiquityStage), simulation.AntiquityStageTitle(c.AntiquityStage+1)
		hint = "Очки стадии дают философская школа, мраморные шедевры, триумфы, великие посольства, постройки Античности и античные законы"
		window, action, hotkey = "antiquity", "Мрамор и форум", "F3"
	case simulation.EraMedieval:
		if !c.MedievalReady || c.MedievalStage >= 3 {
			return AdvisorTipView{}, false
		}
		have = e.MedievalProgress(c)
		need = simulation.MedievalStageThreshold(c.MedievalStage + 1)
		eraTitle, stageTitle, nextTitle = "Средневековье", simulation.MedievalStageTitle(c.MedievalStage), simulation.MedievalStageTitle(c.MedievalStage+1)
		hint = "Очки стадии дают твердыни, турниры, ярмарки, законы Средневековья и его технологии"
		window, action, hotkey = "medieval", "Крест, замок и чума", "F6"
	case simulation.EraEarlyModern:
		if !c.EarlyModernReady || c.EarlyModernStage >= 3 {
			return AdvisorTipView{}, false
		}
		have = e.EarlyModernProgress(c)
		need = simulation.EarlyModernNextThreshold(c)
		eraTitle, stageTitle, nextTitle = "Раннее Новое время", simulation.EarlyModernStageTitle(c.EarlyModernStage), simulation.EarlyModernStageTitle(c.EarlyModernStage+1)
		hint = "Очки стадии дают институты, экспедиции, королевские займы, законы и путь развития"
		window, action, hotkey = "earlymodern", "Порох и типографии", "F7"
	case simulation.EraIndustrial:
		if !c.IndustrialReady || c.IndustrialStage >= 3 {
			return AdvisorTipView{}, false
		}
		have = e.IndustrialProgress(c)
		need = simulation.IndustrialNextThreshold(c)
		eraTitle, stageTitle, nextTitle = "Индустриальная эра", simulation.IndustrialStageTitle(c.IndustrialStage), simulation.IndustrialStageTitle(c.IndustrialStage+1)
		hint = "Очки стадии дают предприятия, железные дороги, стойкости, законы и путь развития"
		window, action, hotkey = "industrial", "Пар и сталь", "F9"
	default:
		return AdvisorTipView{}, false
	}
	if need <= 0 || have >= need {
		return AdvisorTipView{}, false
	}
	return AdvisorTipView{
		ID: "era_stage", Severity: "info",
		Title:  fmt.Sprintf("Эпоха «%s»: стадия «%s»", eraTitle, stageTitle),
		Text:   fmt.Sprintf("Очков стадии %d/%d до «%s». %s — откройте «%s» (%s).", have, need, nextTitle, hint, action, hotkey),
		Window: window, Action: action,
	}, true
}

// mostUnhappyCity (0.37) ищет самый недовольный город без мятежа: верность
// ниже порога, шкала заведена и мятежа ещё нет.
func mostUnhappyCity(e *simulation.Engine, countryID string, threshold float64) *simulation.Tile {
	if e == nil || e.World == nil {
		return nil
	}
	var worst *simulation.Tile
	for _, tile := range e.World.TilesByOwner(countryID) {
		if tile == nil || tile.City <= 0 || tile.CityRebelStage > 0 || !tile.CityLoyaltyInit {
			continue
		}
		if tile.CityLoyalty >= threshold {
			continue
		}
		if worst == nil || tile.CityLoyalty < worst.CityLoyalty {
			worst = tile
		}
	}
	return worst
}
