package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type aiTrainConfig struct {
	Episodes    int
	Days        int
	WorldSeed   int64
	NetSeed     int64
	Pick        int
	Batch       int
	Every       int
	EveryDays   int
	LR          float64
	CourseLR    float64
	Gamma       float64
	Lambda      float64
	Beta0       float64
	Beta1       float64
	CV          float64
	Clip        float64
	CourseBoost float64
	OutDir      string
}

func nowFunc() time.Time { return time.Now() }

var aiFocusShort = []string{"Нк", "Ст", "Пр", "Дп", "Ар", "Эп", "Зк", "Пл", "Пз"}

func aiOutcomeText(win, timeout bool, kind string) string {
	switch {
	case win:
		if kind == "" {
			return "победа"
		}
		return "победа: " + kind
	case timeout:
		return "не закончена"
	default:
		if kind == "" {
			return "поражение"
		}
		return "поражение: " + kind
	}
}

func aiPctStr(p float64) string {
	return fmt.Sprintf("%.0f%%", p*100)
}

func aiBar(p float64) string {
	n := int(math.Round(p * 10))
	if n < 0 {
		n = 0
	}
	if n > 10 {
		n = 10
	}
	return strings.Repeat("█", n) + strings.Repeat("░", 10-n)
}

func aiFocusBrief(fc [aiFocusCount]int) string {
	parts := make([]string, 0, aiFocusCount)
	for i := 0; i < aiFocusCount; i++ {
		parts = append(parts, fmt.Sprintf("%s:%d", aiFocusShort[i], fc[i]))
	}
	return strings.Join(parts, " ")
}

func aiTopFoci(fc [aiFocusCount]int) string {
	type pair struct {
		n string
		c int
	}
	all := make([]pair, 0, aiFocusCount)
	for i := 0; i < aiFocusCount; i++ {
		all = append(all, pair{aiFocusNames[i], fc[i]})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].c > all[j].c })
	parts := make([]string, 0, 4)
	for _, p := range all {
		if p.c == 0 {
			break
		}
		parts = append(parts, fmt.Sprintf("%s×%d", p.n, p.c))
		if len(parts) >= 4 {
			break
		}
	}
	if len(parts) == 0 {
		return "—"
	}
	return strings.Join(parts, ", ")
}

func aiCourseLine(probs []float64) string {
	parts := make([]string, 0, len(aiCourseTitles))
	for i, t := range aiCourseTitles {
		p := 0.0
		if i < len(probs) {
			p = probs[i]
		}
		parts = append(parts, fmt.Sprintf("%s — %s %s", t, aiPctStr(p), aiBar(p)))
	}
	return strings.Join(parts, " · ")
}

func aiWriteFile(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		panic(err)
	}
}

func aiWriteMethodDoc(cfg aiTrainConfig, net *aiNet) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Нейросеть-ученик Unserious EcoSim: как она устроена и учится\n\n")
	fmt.Fprintf(&sb, "Это отчёт об эксперименте: небольшая нейросеть играет в Unserious EcoSim через тот же движок и те же команды, что и живой игрок (headless, без окна), и учится на своих партиях. Ниже — что именно она решает, что делает «тело» игрока по её команде, как считается награда и как сеть обновляется.\n\n")

	fmt.Fprintf(&sb, "## 1. Сеть\n\n")
	fmt.Fprintf(&sb, "- Тип: нейросеть с общим скрытым слоем и тремя головами.\n")
	fmt.Fprintf(&sb, "- Вход: %d признаков состояния (нормированы в 0..1–3).\n", aiFeatureCount)
	fmt.Fprintf(&sb, "- Скрытый слой: %d нейронов, активация tanh.\n", aiHidden)
	fmt.Fprintf(&sb, "- Головы: фокус (%d действий) и ценность состояния V(s) — со скрытого слоя; курс державы (%d путей) — отдельная линейная голова прямо от признаков (курс выбирается один раз за партию, поэтому не зависит от дрейфа скрытого слоя).\n", aiFocusCount, len(aiCourseKeys))
	fmt.Fprintf(&sb, "- Параметров всего: %d. Никаких внешних библиотек: чистый Go.\n\n", len(net.params))

	fmt.Fprintf(&sb, "Признаки состояния: день/горизонт; эпоха (ранг/5); казна/2000; доход/доход лидера; смех/3000; технологии/100; союзы/10; активные законы/8; идёт ли война; гексы/нужные для военной победы; население/20000; армия/средняя армия соседей; простаивает ли наука; тревожность/100; пройденные стадии эпох/15; постройки/(6 + 2×эпоха); минимальная верность города/100; голодные полки или мятеж в городе (0/1); one-hot выбранного курса (5 бит). При выборе курса биты курса нулевые.\n\n")
	fmt.Fprintf(&sb, "Правила победы 0.35 («эпохи как в Civ V»): партия растянута на все эпохи, а победа любого курса открывается только в последней, Индустриальной эре. Финальные цели: смех — 3000 (курс) / 3500 (свободный курс); наука — 8 / 9 технологий Индустриальной эры (у ИИ 9; считаются только «настоящие» технологии эпохи, без ветвевых b_*_14/15); дипломатия — 12 / 14 союзов без войн (у ИИ 16; торговые договоры сами по себе не считаются); военная гегемония — 20%% / 30%% земель мира с учётом земель вассалов (у ИИ 35%%); индустрия — «Паровой двигатель» и первое место по доходу (у ИИ ещё 8 технологий Индустриальной эры). Очки стадий в живой партии идут на 20%% медленнее, а награда за стадию растёт с эпохой.\n\n")

	cadence := "каждый день"
	if cfg.EveryDays > 1 {
		cadence = fmt.Sprintf("раз в %d дней", cfg.EveryDays)
	}
	fmt.Fprintf(&sb, "## 2. Что решает сеть, а что — «рефлексы тела»\n\n")
	fmt.Fprintf(&sb, "Сеть принимает решение %s (и в день 0): тело собирает список доступных сейчас макро-действий («фокусов») и отдаёт его сети. Сеть оценивает каждое и выбирает одно (при обучении — сэмплированием из softmax, при жадной проверке — argmax). На старте партии сеть так же выбирает курс державы. Ход каждый день — как у живого игрока: за 900 дней партии сеть делает до 900 выборов, и чтобы дойти до Индустриальной эры, ей приходится тратить ходы на эпохи, стройку, законы и племена, а не только на науку.\n\n", cadence)
	for i, name := range aiFocusNames {
		desc := ""
		switch i {
		case aiFocusResearch:
			desc = "взять рекомендованную технологию (на индустриальном курсе — прицельно «Паровой двигатель» и его предпосылки), если наука простаивает"
		case aiFocusBuild:
			desc = "как обычный игрок, поставить доступную постройку на любом своём гексе и свободной площадке (сначала мастерские снабжения при голодных полках, затем Угольная копь под «Доменные лёгкие», затем первые доступные карточки и улучшения при запасе казны); выбрав «Стройку», тело занимает все свободные площадки страны"
		case aiFocusFestival:
			desc = "запустить доступный праздник из Альманаха (смех, довольство)"
		case aiFocusDiplomacy:
			desc = "заключить союз (если отношения уже позволяют), иначе — торговый договор и подарки к отношениям 60 (дипломатическая победа теперь по союзам)"
		case aiFocusArmy:
			desc = "объединить/пополнить полки, нанять новый полк, купить инструменты на Рынке, вернуть полк домой; на военном курсе — объявить войну более слабому соседу или мириться при проигрыше"
		case aiFocusEra:
			desc = "одно действие текущей эпохи: тотем, обряды и охота, таблички/колесницы/караваны, школы и шедевры, турниры и ярмарки, институты и экспедиции, предприятия и железные дороги"
		case aiFocusLaw:
			desc = "принять доступный закон (рекомендованный или первый проходной), провести петицию Совета, дать привилегию, короноваться, назначить/воспитать наследника, раскрыть заговор претендента"
		case aiFocusTribe:
			desc = "племя на границе: присоединить (при высоком отношении), завоевать (если ополчение с полками сильнее племени), выкупить или задарить; полки, стоящие рядом с племенем, усиливают удар"
		case aiFocusWait:
			desc = "ничего не делать (пауза); доступна всегда"
		}
		fmt.Fprintf(&sb, "%d. **%s** — %s.\n", i+1, name, desc)
	}
	fmt.Fprintf(&sb, "\nРефлексы (не обучаются, одинаковы для всех партий): дилеммы — выбор варианта по ключевым словам («наука, казна, довольство…» против «штраф, бунт, война…»); национальные идеи — первая идея, где встречаются «наука/казна/смех/порядок…»; мировые кризисы — компромисс за 30 казны, если казна есть, иначе уступка; знамения — принять; зов союзника — вежливо отказаться; битвы — тактика по соотношению сил; на военном курсе при войне полки ежедневно идут на столицу врага; при голодных полках — покупка недостающего пайка на рынке (если есть казна); при бунте или восстании города — хлебные раздачи, осада (если полк рядом), суд над зачинщиками или уступки городу.\n\n")
	fmt.Fprintf(&sb, "Чего «тело» не делает (сеть этому пока не учится): торговые пути, биржа и займы (кроме королевского займа в окне эпохи), придворные должности, шпионаж, смена правления, выбор уставов городов, чудеса света, тонкости мировой арены (сферы, конференции), налоги.\n\n")

	fmt.Fprintf(&sb, "## 3. Награда\n\n")
	fmt.Fprintf(&sb, "Награда начисляется на каждом шаге (%s) за прогресс с прошлого шага:\n\n", cadence)
	fmt.Fprintf(&sb, "- +1.0 × Δтехнологий/100\n- +1.0 × Δсмеха/3000\n- +0.5 × относительный прирост дохода (Δдохода/доход)\n- +0.15 × Δпартнёров/10 (торговые договоры и союзы)\n- +0.5 × Δсоюзов/10 (союз — финал дипломатии)\n- +0.05 × Δактивных законов\n- +0.5 × Δгексов/нужные для военной победы (свои земли и земли вассалов)\n- +0.6 × Δпройденных стадий эпох\n- +0.01 × Δпобед над племенами\n\n")
	fmt.Fprintf(&sb, "0.37 «Города и власть»: доход больше не растёт из воздуха («бесплатная» добыча обнулена), поэтому стройка стала основой экономики; у городов появилась верность, бунты, восстания, а свержение власти включает «Смутное время». Сеть получила три новых признака (постройки, верность городов, голод/мятеж), а тело — стройку на всех свободных площадках, закупку пайка и тушение бунтов. Веса нормированы под растянутые цели 0.35: смех копится всю партию, наука — это технологии последней эпохи, дипломатия — союзы, военная гегемония — земли и вассалы, а эпохи — хребет партии. В первом эксперименте (0.35a) вес партнёров 0.8 уводил сеть в спам дипломатии, а военная ветка и эпохи не получали сигнала вовсе. Во втором (0.35b, 100 заходов по 900 дней) вес племён 0.05 заставлял сеть скупать племена сотнями (до +20 награды за партию), она забывала двигать эпохи и проигрывала научной гонке ИИ на ~850-й день; поэтому вес племён снижен до 0.01, гексов — до 0.5, законов — до 0.05, а награда за стадии эпох (0.6) осталась главным «хребтом» обучения.\n\n")
	fmt.Fprintf(&sb, "Финал: победа — +10 и премия за скорость до +12 × (горизонт − день)/горизонт (итого +10…+22); поражение (победа ИИ-страны) — −6; если партия не закончилась за горизонт — −1. Выбор «паузы», когда были другие доступные действия, стоит −0.02: время — ресурс.\n\n")

	fmt.Fprintf(&sb, "## 4. Алгоритм обучения\n\n")
	fmt.Fprintf(&sb, "Policy gradient с двумя механизмами преимущества. Для шагов-фокусов — GAE(λ = %.2f): δ_t = r_t + γV(s_{t+1}) − V(s_t), A_t = δ_t + γλA_{t+1}, нормировка на std; value-голова учится предсказывать дисконтированный возврат G_t (MSE, коэффициент %.2f). Для выбора курса (один шаг на партию) — контекстный бандит: преимущество A_курса = (G_0 − среднее по батчу) / std по батчу; при батче из одной партии — по скользящим EMA возврата и его разброса (обновление 0.9/0.1). В функцию потерь входит бонус энтропии (β от %.3f к %.3f), чтобы сеть не переставала пробовать. Оптимизатор Adam: lr = %.4f для скрытого слоя и головы фокуса, %.4f для головы курса; глобальный клиппинг нормы градиента = %.1f. Эпизоды батча (размер %d) собираются параллельно одной политикой, затем каждый эпизод даёт свой шаг Adam (число обновлений = числу эпизодов). Градиент шага курса дополнительно усилен ×%.1f.\n\n", cfg.Lambda, cfg.CV, cfg.Beta0, cfg.Beta1, cfg.LR, cfg.CourseLR, cfg.Clip, cfg.Batch, cfg.CourseBoost)
	fmt.Fprintf(&sb, "Серия: %d заходов по %d дней, мир seed=%d, стартовая страна — карточка №%d, seed инициализации сети и сэмплирования = %d. Все заходы обучения идут в одном и том же мире (одинаковые стартовые условия), чтобы сравнивать стратегии честно; отличается только случайность действий сети.\n\n", cfg.Episodes, cfg.Days, cfg.WorldSeed, cfg.Pick+1, cfg.NetSeed)
	fmt.Fprintf(&sb, "Отчёты: этот файл, `run_001.md`, `run_010.md`, … (контрольные заходы 1, 10, 20, …), `final_summary.md` (итог), `training_log.csv` и `eval_log.csv` (все числа).\n")
	aiWriteFile(filepath.Join(cfg.OutDir, "00_metod.md"), sb.String())
}

func aiMean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

var aiFocusCSV = []string{"f_research", "f_build", "f_festival", "f_diplomacy", "f_army", "f_era", "f_law", "f_tribe", "f_wait"}

func aiFocusCells(fc [aiFocusCount]int) []string {
	out := make([]string, 0, aiFocusCount)
	for i := 0; i < aiFocusCount; i++ {
		out = append(out, strconv.Itoa(fc[i]))
	}
	return out
}

func aiWriteTrainingCSV(outDir string, records []aiEpisodeRecord, evals []aiEvalRecord) {
	f, err := os.Create(filepath.Join(outDir, "training_log.csv"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	head := []string{"episode", "reward", "win", "timeout", "kind", "day", "course", "courseTitle", "techs", "laugh", "gdp", "pop", "partners", "tiles", "laws", "era", "mentor", "wars", "actions", "failed"}
	head = append(head, aiFocusCSV...)
	_ = w.Write(head)
	for _, r := range records {
		row := []string{
			strconv.Itoa(r.Ep), fmt.Sprintf("%.4f", r.Reward), strconv.FormatBool(r.Win), strconv.FormatBool(r.Timeout), r.Kind, strconv.Itoa(r.Day),
			strconv.Itoa(r.Course), aiCourseTitles[r.Course], strconv.Itoa(r.Techs), fmt.Sprintf("%.1f", r.Laugh), fmt.Sprintf("%.1f", r.GDP),
			strconv.Itoa(r.Pop), strconv.Itoa(r.Partners), strconv.Itoa(r.Tiles), strconv.Itoa(r.Laws), r.Era, strconv.Itoa(r.Mentor), strconv.Itoa(r.Wars),
			strconv.Itoa(r.Actions), strconv.Itoa(r.Failed),
		}
		row = append(row, aiFocusCells(r.FocusCounts)...)
		_ = w.Write(row)
	}
	w.Flush()
	fe, err := os.Create(filepath.Join(outDir, "eval_log.csv"))
	if err != nil {
		panic(err)
	}
	defer fe.Close()
	we := csv.NewWriter(fe)
	ehead := []string{"episode", "win", "timeout", "kind", "day", "course", "courseTitle", "techs", "laugh", "gdp", "partners", "tiles", "era", "mentor", "reward", "failed"}
	ehead = append(ehead, aiFocusCSV...)
	_ = we.Write(ehead)
	for _, r := range evals {
		course := r.Course
		ct := ""
		if course >= 0 && course < len(aiCourseTitles) {
			ct = aiCourseTitles[course]
		}
		row := []string{
			strconv.Itoa(r.Ep), strconv.FormatBool(r.Win), strconv.FormatBool(r.Timeout), r.Kind, strconv.Itoa(r.Day), strconv.Itoa(course), ct,
			strconv.Itoa(r.Techs), fmt.Sprintf("%.1f", r.Laugh), fmt.Sprintf("%.1f", r.GDP), strconv.Itoa(r.Partners), strconv.Itoa(r.Tiles), r.Era,
			strconv.Itoa(r.Mentor), fmt.Sprintf("%.4f", r.Reward), strconv.Itoa(r.Failed),
		}
		row = append(row, aiFocusCells(r.FocusCounts)...)
		_ = we.Write(row)
	}
	we.Flush()
}

func aiWriteWeights(outDir string, net *aiNet) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Параметры сети: %d\n\n", len(net.params))
	norm := func(off, n int) float64 {
		s := 0.0
		for i := 0; i < n; i++ {
			s += net.params[off+i] * net.params[off+i]
		}
		return math.Sqrt(s)
	}
	fmt.Fprintf(&sb, "Норма W1 (скрытый слой): %.4f\n", norm(net.oW1, net.hid*net.in))
	fmt.Fprintf(&sb, "Норма Wf (голова фокуса): %.4f\n", norm(net.oWF, net.nFocus*net.hid))
	fmt.Fprintf(&sb, "Норма Wc (голова курса, напрямую от признаков): %.4f\n", norm(net.oWC, net.nCourse*net.in))
	fmt.Fprintf(&sb, "Норма Wv (ценность): %.4f, bv=%.4f\n", norm(net.oWV, net.hid), net.params[net.oBV])
	fmt.Fprintf(&sb, "\nЛогиты головы курса на «пустом» состоянии (все признаки 0.5, курс не выбран):\n")
	x := make([]float64, aiFeatureCount)
	for i := range x {
		x[i] = 0.5
	}
	_, _, lc, val := net.forward(x)
	for i, t := range aiCourseTitles {
		fmt.Fprintf(&sb, "  %-25s logit=%+.3f\n", t, lc[i])
	}
	fmt.Fprintf(&sb, "  V(s) = %.3f\n", val)
	aiWriteFile(filepath.Join(outDir, "weights.txt"), sb.String())
}

func aiCheckpointTable(records []aiEpisodeRecord, upto int) string {
	var sb strings.Builder
	sb.WriteString("| Заход | Награда | Итог | День | Курс | Тех | Смех | Партн. | Действия (Нк/Ст/Пр/Дп/Ар/Эп/Зк/Пз) |\n")
	sb.WriteString("|---:|---:|---|---:|---|---:|---:|---:|---|\n")
	for _, r := range records {
		if r.Ep > upto {
			break
		}
		fmt.Fprintf(&sb, "| %d | %.2f | %s | %d | %s | %d | %.0f | %d | %s |\n",
			r.Ep, r.Reward, aiOutcomeText(r.Win, r.Timeout, r.Kind), r.Day, aiCourseTitles[r.Course], r.Techs, r.Laugh, r.Partners, aiFocusBrief(r.FocusCounts))
	}
	return sb.String()
}

// aiInsights строит текстовые выводы по накопленным данным.
func aiInsights(records []aiEpisodeRecord, evals []aiEvalRecord, finalNetProbs []float64, finalCourse int, upto int) []string {
	var out []string
	recs := make([]aiEpisodeRecord, 0, len(records))
	for _, r := range records {
		if r.Ep <= upto {
			recs = append(recs, r)
		}
	}
	if len(recs) == 0 {
		return out
	}
	wins := 0
	winByCourse := map[int]int{}
	playByCourse := map[int]int{}
	bestDay := 0
	bestCourse := -1
	for _, r := range recs {
		playByCourse[r.Course]++
		if r.Win {
			wins++
			winByCourse[r.Course]++
			if bestDay == 0 || r.Day < bestDay {
				bestDay = r.Day
				bestCourse = r.Course
			}
		}
	}
	bestLine := "пока нет"
	if wins > 0 && bestCourse >= 0 {
		bestLine = fmt.Sprintf("победа — «%s» (день %d)", aiCourseTitles[bestCourse], bestDay)
	}
	out = append(out, fmt.Sprintf("Побед за %d заходов(а): %d. Лучший результат: %s.", len(recs), wins, bestLine))
	if wins > 0 {
		parts := make([]string, 0, 5)
		for i, t := range aiCourseTitles {
			parts = append(parts, fmt.Sprintf("%s: %d побед из %d", t, winByCourse[i], playByCourse[i]))
		}
		out = append(out, "По курсам (обучение): "+strings.Join(parts, "; ")+".")
	}
	if len(finalNetProbs) > 0 {
		out = append(out, fmt.Sprintf("Текущий выбор сети на старте (жадно): «%s»; вероятности: %s.",
			aiCourseTitles[finalCourse], aiCourseLine(finalNetProbs)))
	}
	// Любимые действия за последние 10 заходов.
	last := recs
	if len(last) > 10 {
		last = last[len(last)-10:]
	}
	avg := [aiFocusCount]float64{}
	for _, r := range last {
		for f := 0; f < aiFocusCount; f++ {
			avg[f] += float64(r.FocusCounts[f])
		}
	}
	for f := range avg {
		avg[f] /= float64(len(last))
	}
	parts := make([]string, 0, aiFocusCount)
	for f := 0; f < aiFocusCount; f++ {
		parts = append(parts, fmt.Sprintf("%s %.1f", aiFocusNames[f], avg[f]))
	}
	out = append(out, fmt.Sprintf("Среднее число действий за заход (последние %d): %s.", len(last), strings.Join(parts, ", ")))

	// Победная статистика последних 10 заходов (как сеть играет сейчас).
	{
		w10, sumDay := 0, 0
		for _, r := range last {
			if r.Win {
				w10++
				sumDay += r.Day
			}
		}
		if w10 > 0 {
			out = append(out, fmt.Sprintf("В последних %d заходах побед %d, средний день победы — %.0f.", len(last), w10, float64(sumDay)/float64(w10)))
		} else {
			out = append(out, fmt.Sprintf("В последних %d заходах побед пока нет.", len(last)))
		}
	}
	// Динамика профиля действий: последние 10 против первых 10.
	if len(recs) >= 6 {
		first := recs
		if len(first) > 10 {
			first = first[:10]
		}
		fAvg, lAvg := [aiFocusCount]float64{}, [aiFocusCount]float64{}
		for _, r := range first {
			for f := 0; f < aiFocusCount; f++ {
				fAvg[f] += float64(r.FocusCounts[f])
			}
		}
		for _, r := range last {
			for f := 0; f < aiFocusCount; f++ {
				lAvg[f] += float64(r.FocusCounts[f])
			}
		}
		type diff struct {
			f int
			d float64
		}
		diffs := make([]diff, 0, aiFocusCount)
		for f := 0; f < aiFocusCount; f++ {
			diffs = append(diffs, diff{f, lAvg[f]/float64(len(last)) - fAvg[f]/float64(len(first))})
		}
		sort.SliceStable(diffs, func(i, j int) bool { return diffs[i].d > diffs[j].d })
		up, down := make([]string, 0, 3), make([]string, 0, 3)
		for _, d := range diffs {
			if d.d > 1.5 && len(up) < 3 {
				up = append(up, fmt.Sprintf("«%s» (+%.1f)", aiFocusNames[d.f], d.d))
			}
			if d.d < -1.5 && len(down) < 3 {
				down = append(down, fmt.Sprintf("«%s» (%.1f)", aiFocusNames[d.f], d.d))
			}
		}
		if len(up) > 0 {
			out = append(out, fmt.Sprintf("Профиль действий сместился (последние %d против первых %d): чаще — %s.", len(last), len(first), strings.Join(up, ", ")))
		}
		if len(down) > 0 {
			out = append(out, "Реже — "+strings.Join(down, ", ")+".")
		}
	}
	// Курсы, которые сеть выбирала, но ни разу не выиграла.
	neverWon := make([]string, 0)
	for i, t := range aiCourseTitles {
		if playByCourse[i] > 0 && winByCourse[i] == 0 {
			neverWon = append(neverWon, fmt.Sprintf("«%s» (выбран %d раз)", t, playByCourse[i]))
		}
	}
	if len(neverWon) > 0 {
		out = append(out, "Курсы, которые сеть пробовала, но пока не довела до победы: "+strings.Join(neverWon, "; ")+".")
	}
	return out
}

func aiWriteCheckpointReport(outDir string, ep int, cfg aiTrainConfig, records []aiEpisodeRecord, evals []aiEvalRecord, net *aiNet, firsts map[string]string) {
	var lastRec *aiEpisodeRecord
	for i := range records {
		if records[i].Ep == ep {
			lastRec = &records[i]
		}
	}
	var lastEval *aiEvalRecord
	for i := range evals {
		if evals[i].Ep == ep {
			lastEval = &evals[i]
		}
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Заход №%d: отчёт нейросети-ученика\n\n", ep)
	fmt.Fprintf(&sb, "Обучение идёт с фиксированным миром (seed %d, страна «карточка №%d»), по %d дней на заход. Сеть: %d признаков состояния → скрытый слой (%d, tanh) → голова фокуса (%d действий) и голова ценности V(s); голова курса (%d путей) — отдельная линейная прямо от признаков. Обучение — policy gradient (GAE для фокуса, бандит с EMA-baseline для курса, бонус энтропии). Подробности — в `00_metod.md`.\n\n",
		cfg.WorldSeed, cfg.Pick+1, cfg.Days, aiFeatureCount, aiHidden, aiFocusCount, len(aiCourseKeys))

	fmt.Fprintf(&sb, "## Коротко\n\n")
	if lastRec != nil {
		fmt.Fprintf(&sb, "- **Заход %d:** награда %.2f; итог — %s; день %d; курс «%s»; технологии %d, смех %.0f, доход %.0f, партнёров %d, гексов %d, законов %d, эпоха «%s». Действия: %s.\n",
			lastRec.Ep, lastRec.Reward, aiOutcomeText(lastRec.Win, lastRec.Timeout, lastRec.Kind), lastRec.Day, aiCourseTitles[lastRec.Course],
			lastRec.Techs, lastRec.Laugh, lastRec.GDP, lastRec.Partners, lastRec.Tiles, lastRec.Laws, lastRec.Era, aiTopFoci(lastRec.FocusCounts))
	}
	if lastEval != nil {
		fmt.Fprintf(&sb, "- **Жадная проверка (сеть без случайности):** %s; день %d; курс «%s»; технологии %d, смех %.0f, партнёров %d, эпоха «%s». Действия: %s.\n",
			aiOutcomeText(lastEval.Win, lastEval.Timeout, lastEval.Kind), lastEval.Day, aiCourseTitles[lastEval.Course], lastEval.Techs, lastEval.Laugh, lastEval.Partners, lastEval.Era, aiTopFoci(lastEval.FocusCounts))
		fmt.Fprintf(&sb, "- **Выбор курса на старте (вероятности сети):** %s.\n", aiCourseLine(lastEval.CourseProbs))
	}
	// Средняя награда последних 10.
	win := 0
	for _, r := range records {
		if r.Ep <= ep && r.Win {
			win++
		}
	}
	var recent []float64
	for _, r := range records {
		if r.Ep <= ep && r.Ep > ep-10 {
			recent = append(recent, r.Reward)
		}
	}
	fmt.Fprintf(&sb, "- Всего за %d заходов: побед %d; средняя награда за последние %d — %.2f.\n\n", ep, win, len(recent), aiMean(recent))

	fmt.Fprintf(&sb, "## Что произошло в заходе %d\n\n", ep)
	if lastRec != nil {
		fmt.Fprintf(&sb, "Сеть сгенерировала партию: стартовый курс «%s», за партию сделано %d действий (неудачных — %d), объявлено войн — %d. Раскладка фокусов: %s.\n\n",
			aiCourseTitles[lastRec.Course], lastRec.Actions, lastRec.Failed, lastRec.Wars, aiFocusBrief(lastRec.FocusCounts))
		fmt.Fprintf(&sb, "Итог: **%s** на %d-й день. Технологий %d, смех %.0f, доход %.0f, население %d, партнёров %d, гексов %d, законов %d, наставник %d/9, эпоха «%s».\n\n",
			aiOutcomeText(lastRec.Win, lastRec.Timeout, lastRec.Kind), lastRec.Day, lastRec.Techs, lastRec.Laugh, lastRec.GDP, lastRec.Pop, lastRec.Partners, lastRec.Tiles, lastRec.Laws, lastRec.Mentor, lastRec.Era)
	}
	if lastEval != nil {
		fmt.Fprintf(&sb, "## Жадная проверка (что сеть усвоила к этому моменту)\n\n")
		fmt.Fprintf(&sb, "Без случайности сеть выбрала курс «%s» (вероятности — выше) и дошла до исхода «%s» на %d-й день. Фокус-профиль: %s.\n\n",
			aiCourseTitles[lastEval.Course], aiOutcomeText(lastEval.Win, lastEval.Timeout, lastEval.Kind), lastEval.Day, aiFocusBrief(lastEval.FocusCounts))
		fmt.Fprintf(&sb, "Важно: жадный argmax — это не то же самое, что обученная стохастическая политика. Сеть распределяет вероятность между несколькими действиями, и если argmax залипает на одном, это может играть хуже. Как сеть играет «в среднем» — видно по последним заходам обучения в таблице ниже.\n\n")
		fmt.Fprintf(&sb, "Первые действия жадной политики:\n\n")
		limit := 16
		if len(lastEval.Actions) < limit {
			limit = len(lastEval.Actions)
		}
		for i := 0; i < limit; i++ {
			fmt.Fprintf(&sb, "- %s\n", lastEval.Actions[i])
		}
		fmt.Fprintf(&sb, "\n")
	}

	fmt.Fprintf(&sb, "## Кривая обучения\n\n")
	sb.WriteString(aiCheckpointTable(records, ep))
	fmt.Fprintf(&sb, "\nОбозначения действий: Нк — наука, Ст — стройка, Пр — праздник, Дп — дипломатия, Ар — армия, Эп — эпоха, Зк — законы и двор, Пл — племена и походы, Пз — пауза.\n")
	fmt.Fprintf(&sb, "\n## Выводы на этот момент\n\n")
	for _, line := range aiInsights(records, evals, lastEvalProbs(lastEval), lastEvalCourse(lastEval), ep) {
		fmt.Fprintf(&sb, "- %s\n", line)
	}
	if len(firsts) > 0 {
		keys := make([]string, 0, len(firsts))
		for k := range firsts {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(&sb, "\n## Первые открытия\n\n")
		for _, k := range keys {
			fmt.Fprintf(&sb, "- %s\n", firsts[k])
		}
	}
	aiWriteFile(filepath.Join(outDir, fmt.Sprintf("run_%03d.md", ep)), sb.String())
}

func lastEvalProbs(ev *aiEvalRecord) []float64 {
	if ev == nil {
		return nil
	}
	return ev.CourseProbs
}

func lastEvalCourse(ev *aiEvalRecord) int {
	if ev == nil {
		return 0
	}
	return ev.Course
}

// aiWriteFinalReport — итоговый отчёт: что сеть выбрала, как училась,
// что обнаружила, и проверка на других странах.
func aiWriteFinalReport(outDir string, cfg aiTrainConfig, records []aiEpisodeRecord, evals []aiEvalRecord, net *aiNet, firsts map[string]string) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Итоговый отчёт: нейросеть-ученик после %d заходов\n\n", cfg.Episodes)
	fmt.Fprintf(&sb, "Игра: Unserious EcoSim, движок и команды настоящие (headless). Мир seed=%d, стартовая страна — карточка №%d, горизонт %d дней. Сеть: %d признаков → скрытый слой (%d, tanh) → голова фокуса (%d) и ценности; голова курса (%d) — напрямую от признаков; всего %d параметров. Обучение: policy gradient (GAE λ=%.2f для фокуса, контекстный бандит с EMA-baseline для курса), γ=%.3f, Adam lr=%.4f (курс — %.4f), энтропия β %.3f→%.3f, батч %d. Всё описано в `00_metod.md`.\n\n",
		cfg.WorldSeed, cfg.Pick+1, cfg.Days, aiFeatureCount, aiHidden, aiFocusCount, len(aiCourseKeys), len(net.params), cfg.Lambda, cfg.Gamma, cfg.LR, cfg.CourseLR, cfg.Beta0, cfg.Beta1, cfg.Batch)

	var finalEval *aiEvalRecord
	if len(evals) > 0 {
		finalEval = &evals[len(evals)-1]
	}

	// 1. Что получилось.
	fmt.Fprintf(&sb, "## 1. К чему пришла сеть\n\n")
	if finalEval != nil {
		fmt.Fprintf(&sb, "- **Итоговая жадная политика (без случайности):** %s на %d-й день.\n", aiOutcomeText(finalEval.Win, finalEval.Timeout, finalEval.Kind), finalEval.Day)
		fmt.Fprintf(&sb, "- **Курс державы:** «%s». Вероятности на старте: %s.\n", aiCourseTitles[finalEval.Course], aiCourseLine(finalEval.CourseProbs))
		fmt.Fprintf(&sb, "- **Профиль действий:** %s (всего %d действий, неудачных %d).\n", aiTopFoci(finalEval.FocusCounts), len(finalEval.Actions)-1, finalEval.Failed)
		fmt.Fprintf(&sb, "- **Итоговые цифры:** технологии %d, смех %.0f, доход %.0f, партнёров %d, гексов %d, эпоха «%s», наставник %d/9.\n", finalEval.Techs, finalEval.Laugh, finalEval.GDP, finalEval.Partners, finalEval.Tiles, finalEval.Era, finalEval.Mentor)
	}
	// Сводка обучения: победы и распределение курсов.
	wins := 0
	byCoursePlay := map[int]int{}
	byCourseWin := map[int]int{}
	bestDay := 0
	for _, r := range records {
		byCoursePlay[r.Course]++
		if r.Win {
			wins++
			byCourseWin[r.Course]++
			if bestDay == 0 || r.Day < bestDay {
				bestDay = r.Day
			}
		}
	}
	// Как сеть играет на самом деле: последние 10 заходов обучения (со сэмплированием).
	{
		tail := records
		if len(tail) > 10 {
			tail = tail[len(tail)-10:]
		}
		w10, sumDay := 0, 0
		avgF := [aiFocusCount]float64{}
		courseCnt := map[int]int{}
		for _, r := range tail {
			courseCnt[r.Course]++
			for f := 0; f < aiFocusCount; f++ {
				avgF[f] += float64(r.FocusCounts[f])
			}
			if r.Win {
				w10++
				sumDay += r.Day
			}
		}
		prof := make([]string, 0, aiFocusCount)
		for f := 0; f < aiFocusCount; f++ {
			prof = append(prof, fmt.Sprintf("%s %.1f", aiFocusNames[f], avgF[f]/float64(len(tail))))
		}
		topCourse := 0
		for i := 1; i < len(aiCourseTitles); i++ {
			if courseCnt[i] > courseCnt[topCourse] {
				topCourse = i
			}
		}
		avgDay := 0.0
		if w10 > 0 {
			avgDay = float64(sumDay) / float64(w10)
		}
		fmt.Fprintf(&sb, "- **Как сеть играет на самом деле (последние %d заходов обучения, со сэмплированием):** побед %d из %d", len(tail), w10, len(tail))
		if w10 > 0 {
			fmt.Fprintf(&sb, ", средний день победы — %.0f", avgDay)
		}
		fmt.Fprintf(&sb, "; чаще всего выбирает курс «%s» (%d из %d); средний профиль действий за заход: %s.\n", aiCourseTitles[topCourse], courseCnt[topCourse], len(tail), strings.Join(prof, ", "))
	}
	fmt.Fprintf(&sb, "- **За всё обучение:** побед %d из %d; лучший день победы — %d.\n\n", wins, len(records), bestDay)
	fmt.Fprintf(&sb, "Выбор курса по заходам обучения: ")
	cparts := make([]string, 0, 5)
	for i, t := range aiCourseTitles {
		cparts = append(cparts, fmt.Sprintf("«%s» — %d (побед %d)", t, byCoursePlay[i], byCourseWin[i]))
	}
	fmt.Fprintf(&sb, "%s.\n\n", strings.Join(cparts, "; "))

	// 2. Как училась.
	fmt.Fprintf(&sb, "## 2. Как она училась\n\n")
	fmt.Fprintf(&sb, "Кривая обучения по заходам (награда = прогресс за партию + финальный бонус; победа даёт +10…+22 в зависимости от скорости, поражение −6, незаконченная партия −1, паузы — по −0.02):\n\n")
	// Таблица по заходам, каждые N записей (или все, если мало).
	step := 1
	if len(records) > 40 {
		step = 5
	}
	sb.WriteString("| Заход | Награда | Итог | День | Курс | Тех | Смех | Фокусы (Нк/Ст/Пр/Дп/Ар/Эп/Зк/Пл/Пз) |\n|---:|---:|---|---:|---|---:|---:|---|\n")
	for i, r := range records {
		if step > 1 && i%step != 0 && i != len(records)-1 {
			continue
		}
		fmt.Fprintf(&sb, "| %d | %.2f | %s | %d | %s | %d | %.0f | %s |\n", r.Ep, r.Reward, aiOutcomeText(r.Win, r.Timeout, r.Kind), r.Day, aiCourseTitles[r.Course], r.Techs, r.Laugh, aiFocusBrief(r.FocusCounts))
	}
	fmt.Fprintf(&sb, "\nОбозначения действий: Нк — наука, Ст — стройка, Пр — праздник, Дп — дипломатия, Ар — армия, Эп — эпоха, Зк — законы и двор, Пл — племена и походы, Пз — пауза.\n\n")
	fmt.Fprintf(&sb, "Контрольные точки (жадная политика после обучения на шагах 1..N):\n\n")
	sb.WriteString("| Заход | Жадный итог | День | Курс (argmax) | Вероятности курсов на старте | Тех | Смех | Фокусы |\n|---:|---|---:|---|---|---:|---:|---|\n")
	for _, e := range evals {
		probParts := make([]string, 0, len(aiCourseTitles))
		for i, t := range aiCourseTitles {
			p := 0.0
			if i < len(e.CourseProbs) {
				p = e.CourseProbs[i]
			}
			probParts = append(probParts, fmt.Sprintf("%s %s", aiShortCourse(t), aiPctStr(p)))
		}
		fmt.Fprintf(&sb, "| %d | %s | %d | %s | %s | %d | %.0f | %s |\n", e.Ep, aiOutcomeText(e.Win, e.Timeout, e.Kind), e.Day, aiCourseTitles[e.Course], strings.Join(probParts, " · "), e.Techs, e.Laugh, aiFocusBrief(e.FocusCounts))
	}
	fmt.Fprintf(&sb, "\n")

	// Сопоставление первых и последних заходов.
	nWin10, nLast := 10, 10
	if len(records) < nWin10 {
		nWin10 = len(records)
	}
	if len(records) < nLast {
		nLast = len(records)
	}
	first10, last10 := records[:nWin10], records[len(records)-nLast:]
	avgR := func(rs []aiEpisodeRecord) float64 {
		xs := make([]float64, 0, len(rs))
		for _, r := range rs {
			xs = append(xs, r.Reward)
		}
		return aiMean(xs)
	}
	fmt.Fprintf(&sb, "Средняя награда: первые %d заходов — %.2f, последние %d — %.2f. Побед в первых %d: %d, в последних %d: %d.\n\n",
		len(first10), avgR(first10), len(last10), avgR(last10), len(first10), aiCountWins(first10), len(last10), aiCountWins(last10))
	focusProfile := func(rs []aiEpisodeRecord) string {
		avg := [aiFocusCount]float64{}
		for _, r := range rs {
			for f := 0; f < aiFocusCount; f++ {
				avg[f] += float64(r.FocusCounts[f])
			}
		}
		parts := make([]string, 0, aiFocusCount)
		for f := 0; f < aiFocusCount; f++ {
			parts = append(parts, fmt.Sprintf("%s %.1f", aiFocusNames[f], avg[f]/float64(len(rs))))
		}
		return strings.Join(parts, ", ")
	}
	fmt.Fprintf(&sb, "Профиль действий в среднем за заход — первые %d: %s.\n\nПоследние %d: %s.\n\n", len(first10), focusProfile(first10), len(last10), focusProfile(last10))

	// Что менялось по курсам: первые/последние.
	courseDist := func(rs []aiEpisodeRecord) string {
		cnt := map[int]int{}
		for _, r := range rs {
			cnt[r.Course]++
		}
		parts := make([]string, 0, 5)
		for i, t := range aiCourseTitles {
			parts = append(parts, fmt.Sprintf("%s %d", aiShortCourse(t), cnt[i]))
		}
		return strings.Join(parts, ", ")
	}
	fmt.Fprintf(&sb, "Выбор курса на старте (обучение, со сэмплированием): первые %d — %s; последние %d — %s.\n\n", len(first10), courseDist(first10), len(last10), courseDist(last10))

	// 3. Что обнаружила.
	fmt.Fprintf(&sb, "## 3. Что она обнаружила\n\n")
	insights := aiInsights(records, evals, lastEvalProbs(finalEval), lastEvalCourse(finalEval), cfg.Episodes)
	for _, line := range insights {
		fmt.Fprintf(&sb, "- %s\n", line)
	}
	fmt.Fprintf(&sb, "\nЧто важно в этих числах:\n\n")
	fmt.Fprintf(&sb, "- Сеть не программировали на конкретный курс или тактику: стартовая политика почти равномерна. Всё, что она делает, — сдвигает вероятности действий в сторону тех, после которых возврат оказался выше среднего. Если в отчёте выбор курса сместился к одному-двум путям, это результат градиента, а не правила.\n")
	if finalEval != nil && finalEval.Win {
		line := fmt.Sprintf("- Жадная (argmax) политика на финале доходит до победы путём «%s» на %d-й день", finalEval.Kind, finalEval.Day)
		tail := records
		if len(tail) > 10 {
			tail = tail[len(tail)-10:]
		}
		w10, sumDay := 0, 0
		for _, r := range tail {
			if r.Win {
				w10++
				sumDay += r.Day
			}
		}
		if w10 > 0 {
			line += fmt.Sprintf("; рабочая стохастическая политика в последних 10 заходах выигрывает %d из 10 в среднем за %.0f дней и делает ставку на «%s»", w10, float64(sumDay)/float64(w10), aiCourseTitles[finalEval.Course])
		}
		line += ". Это и есть «к чему она пришла» в данной серии: курс, профиль действий и время.\n"
		fmt.Fprintf(&sb, "%s", line)
	} else if finalEval != nil {
		tail := records
		if len(tail) > 10 {
			tail = tail[len(tail)-10:]
		}
		w10, sumDay := 0, 0
		for _, r := range tail {
			if r.Win {
				w10++
				sumDay += r.Day
			}
		}
		line := fmt.Sprintf("- Жадный argmax на финале не выигрывает (итог: %s): он застревает на одном всегда доступном действии (чаще всего «Эпоха» или «Наука») и не доходит до Индустриальной эры — ту самую ловушку и закрывает эра-гейт", aiOutcomeText(finalEval.Win, finalEval.Timeout, finalEval.Kind))
		if w10 > 0 {
			line += fmt.Sprintf(". А вот обученная стохастическая политика (как в заходах обучения) в последних 10 заходах выигрывает %d из 10 в среднем за %.0f дней: она распределяет ходы между наукой, эпохами, стройкой, законами, дипломатией и племенами", w10, float64(sumDay)/float64(w10))
		}
		line += ". Именно она — итог обучения; жадная проверка полезна как стресс-тест, а не как оценка силы сети.\n"
		fmt.Fprintf(&sb, "%s", line)
	}
	fmt.Fprintf(&sb, "- «Тело» владеет микро-решениями (какую именно технологию/постройку/закон выбрать), поэтому сеть учится не нажимать кнопки, а распределять внимание между наукой, стройкой, праздниками, дипломатией, армией, эпохами, законами и племенами — и выбирать курс державы.\n\n")

	if len(firsts) > 0 {
		keys := make([]string, 0, len(firsts))
		for k := range firsts {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		fmt.Fprintf(&sb, "## 4. Первые открытия (хронология)\n\n")
		for _, k := range keys {
			fmt.Fprintf(&sb, "- %s\n", firsts[k])
		}
		fmt.Fprintf(&sb, "\n")
	}

	// 5. Проверка на других странах (обобщение финальной сети).
	type genRow struct {
		pick int
		card CountryCard
		res  *aiBot
	}
	genPicks := []int{0, 2, 3, 4, 6, 9}
	seen := map[int]bool{}
	genRows := make([]genRow, 0, len(genPicks))
	for _, pk := range genPicks {
		if seen[pk] || pk == cfg.Pick {
			continue
		}
		seen[pk] = true
		// Как в обучении — со сэмплированием (argmax-проверка видна в таблице контрольных точек выше).
		ev := &aiBot{net: net, rng: rand.New(rand.NewSource(int64(1000 + pk))), greedy: false, seed: cfg.WorldSeed, pick: pk, days: cfg.Days, every: cfg.EveryDays}
		ev.run()
		genRows = append(genRows, genRow{pk, ev.card, ev})
	}
	if len(genRows) > 0 {
		fmt.Fprintf(&sb, "## 5. Проверка на других странах (та же сеть, без дообучения)\n\n")
		fmt.Fprintf(&sb, "Сеть обучалась только на одной стартовой стране. Вот что она выбирает и к чему приходит на пяти других карточках того же мира (со сэмплированием, как в обучении, %d дней):\n\n", cfg.Days)
		sb.WriteString("| Страна | Архетип | Курс | Вероятность | Итог | День | Тех | Смех | Наставник |\n|---|---|---|---:|---|---:|---:|---:|---:|\n")
		for _, g := range genRows {
			p := 0.0
			if g.res.courseIdx < len(g.res.courseProbs) {
				p = g.res.courseProbs[g.res.courseIdx]
			}
			fmt.Fprintf(&sb, "| %s | %s | %s | %s | %s | %d | %d | %.0f | %d/9 |\n", g.card.Name, g.card.Archetype, g.res.courseTitle, aiPctStr(p),
				aiOutcomeText(g.res.win, g.res.timeout, g.res.finalKind), g.res.finalDay, g.res.techs, g.res.laugh, g.res.mentorDone)
		}
		fmt.Fprintf(&sb, "\n")
	}

	aiWriteFile(filepath.Join(outDir, "final_summary.md"), sb.String())
}

func aiShortCourse(t string) string {
	switch t {
	case "Цивилизация юмористов":
		return "Смех"
	case "Научная гегемония":
		return "Наука"
	case "Дипломатическая победа":
		return "Дипломатия"
	case "Военная гегемония":
		return "Военная"
	case "Индустриальная держава":
		return "Индустрия"
	}
	return t
}

func aiCountWins(rs []aiEpisodeRecord) int {
	n := 0
	for _, r := range rs {
		if r.Win {
			n++
		}
	}
	return n
}
