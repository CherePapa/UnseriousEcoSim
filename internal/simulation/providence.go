package simulation

import (
	"fmt"
	"math"
)

// «Знамения небес» (0.29): нейтральный бог в основной игре. Раз в 10–16 дней
// Провидение посылает знамение случайной стране (игроку или ИИ — без
// избирательности) либо всему миру: благословение, кару или мировое событие.
const ProvidenceMaxHistory = 24

// ProvidenceAct — одно знамение небес (для летописи, газеты и окна игрока).
type ProvidenceAct struct {
	Day        int     `json:"day"`
	EventID    string  `json:"event_id,omitempty"`
	Title      string  `json:"title"`
	Kind       string  `json:"kind"` // blessing | curse | world
	TargetID   string  `json:"target_id,omitempty"`
	TargetName string  `json:"target_name,omitempty"`
	Text       string  `json:"text"`
	Effects    string  `json:"effects,omitempty"`
	Flavor     string  `json:"flavor,omitempty"`
	ForPlayer  bool    `json:"for_player,omitempty"`
	Mood       float64 `json:"mood,omitempty"`
}

// ProvidenceState — состояние нейтрального Провидения в сейве.
type ProvidenceState struct {
	Enabled      bool            `json:"enabled"`
	Mood         float64         `json:"mood,omitempty"`
	LastActDay   int             `json:"last_act_day,omitempty"`
	Acts         int             `json:"acts,omitempty"`
	Blessings    int             `json:"blessings,omitempty"`
	Curses       int             `json:"curses,omitempty"`
	WorldActs    int             `json:"world_acts,omitempty"`
	TargetCounts map[string]int  `json:"target_counts,omitempty"`
	History      []ProvidenceAct `json:"history,omitempty"`
	Pending      *ProvidenceAct  `json:"pending,omitempty"`
}

// ProvidenceEventDef — описание знамения небес.
type ProvidenceEventDef struct {
	ID     string
	Title  string
	Kind   string // blessing | curse | world
	Text   string // для стран — формат с %s (название страны); для world — без плейсхолдера
	Flavor string
	Apply  func(e *Engine, c *Country) string
}

func providenceRemoveBuilding(e *Engine, c *Country) string {
	if e == nil || c == nil || e.World == nil {
		return ""
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if len(tile.Buildings) > 0 {
			bid := tile.Buildings[len(tile.Buildings)-1]
			tile.Buildings = tile.Buildings[:len(tile.Buildings)-1]
			if b, ok := LookupBuilding(bid); ok && b.Name != "" {
				return b.Name
			}
			return bid
		}
	}
	return ""
}

var providenceEventDefs = []ProvidenceEventDef{
	// ---------- Благословения ----------
	{
		ID: "manna", Title: "Манна небесная", Kind: "blessing",
		Text:   "Небеса щедро осыпали страну %s зерном: амбары трещат, а мыши объявили выходной.",
		Flavor: "«Хлеб наш насущный даждь нам днесь… и желательно с изюмом».",
		Apply: func(e *Engine, c *Country) string {
			amt := math.Round(60 + float64(c.Population)/400)
			addResource(c, "wheat", amt)
			e.applyLoyaltyShift(c, map[string]float64{"peasants": 4}, 1)
			c.LaughPoints += 4
			return fmt.Sprintf("пшеница +%.0f, крестьяне довольны (+4), смех +4", amt)
		},
	},
	{
		ID: "gentle_rain", Title: "Благодатный дождь", Kind: "blessing",
		Text:   "Тёплый дождь прошёл над страной %s ровно настолько, чтобы поля напились, а дороги остались дорогами.",
		Flavor: "«Дождь по заказу — и без грозы. Небеса стараются».",
		Apply: func(e *Engine, c *Country) string {
			addResource(c, "wheat", 35)
			add := c.Population / 60
			if add < 1 {
				add = 1
			}
			c.Population += add
			e.applyLoyaltyShift(c, map[string]float64{"peasants": 2, "workers": 2}, 1)
			return fmt.Sprintf("пшеница +35, население +%d, крестьяне и рабочие +2", add)
		},
	},
	{
		ID: "bright_thought", Title: "Светлая мысль", Kind: "blessing",
		Text:   "Над учёными страны %s взошла звезда озарения: кто-то внезапно понял, как всё устроено (и почему не работало раньше).",
		Flavor: "«Эврика!» — крикнул летописец и записал это на всякий случай.",
		Apply: func(e *Engine, c *Country) string {
			bonus := ""
			if tech, ok := LookupTech(c.Research); ok && c.Research != "" && tech.Cost > 0 {
				c.ResearchPoints += tech.Cost * 0.25
				bonus = fmt.Sprintf("исследование «%s» продвинулось на 25%%", tech.Name)
			} else {
				c.InventionPoints += 10
				bonus = "изобретательские очки +10"
			}
			c.LaughPoints += 3
			return bonus + ", смех +3"
		},
	},
	{
		ID: "golden_feather", Title: "Золотое перо", Kind: "blessing",
		Text:   "В казну страны %s упало золотое перо: то ли знак свыше, то ли кто-то сверху решил подкинуть монет.",
		Flavor: "«Золото не пахнет, но перо щекочет».",
		Apply: func(e *Engine, c *Country) string {
			c.Treasury += 80
			c.LaughPoints += 3
			return "казна +80, смех +3"
		},
	},
	{
		ID: "quiet_mercy", Title: "Тихое исцеление", Kind: "blessing",
		Text:   "Страну %s накрыла тишина: хвори отступили, эпидемии растаяли, а врачи впервые за долгое время выспались.",
		Flavor: "«Небеса выписали больничный целой стране».",
		Apply: func(e *Engine, c *Country) string {
			c.Crises = nil
			if c.PlagueActive {
				c.PlagueActive = false
				c.PlagueSeen = true
				c.PlagueDays = 0
				c.PlagueQuarantine = 0
			}
			add := c.Population / 60
			if add < 1 {
				add = 1
			}
			c.Population += add
			if len(c.Estates) > 0 {
				e.applyLoyaltyShift(c, allEstatesShift(2), 1)
			}
			c.LaughPoints += 3
			return fmt.Sprintf("кризисы и Чёрная смерть сняты, население +%d, сословия +2, смех +3", add)
		},
	},
	{
		ID: "fertility", Title: "Благословение плодородия", Kind: "blessing",
		Text:   "В стране %s случился демографический бум: аисты сбились с ног, а повитухи просят прибавку.",
		Flavor: "«Плодитесь и размножайтесь, но не забывайте про налоги».",
		Apply: func(e *Engine, c *Country) string {
			add := c.Population / 40
			if add < 2 {
				add = 2
			}
			c.Population += add
			c.LaughPoints += 2
			return fmt.Sprintf("население +%d, смех +2", add)
		},
	},
	// ---------- Кары ----------
	{
		ID: "locusts", Title: "Саранча", Kind: "curse",
		Text:   "На поля страны %s обручилась саранча: ест всё, включая скатерти, и громко требует добавки.",
		Flavor: "«Небеса не злые. Просто у них свои представления о диете».",
		Apply: func(e *Engine, c *Country) string {
			qty := resourceQuantity(c, "wheat")
			loss := math.Round(qty*0.35*10) / 10
			if loss < 1 && qty > 0 {
				loss = qty
			}
			spendResource(c, "wheat", loss)
			e.applyLoyaltyShift(c, map[string]float64{"peasants": -5}, 1)
			c.LaughPoints += 4
			return fmt.Sprintf("пшеница −%.0f, крестьяне в ярости (−5), смех +4", loss)
		},
	},
	{
		ID: "eclipse", Title: "Затмение", Kind: "curse",
		Text:   "Солнце над страной %s погасло средь бела дня: петухи сбились с расписания, а придворные — с толку.",
		Flavor: "«Астрономы обещают, что скоро рассветёт. Когда-нибудь».",
		Apply: func(e *Engine, c *Country) string {
			if len(c.Estates) > 0 {
				e.applyLoyaltyShift(c, allEstatesShift(-3), 1)
			}
			c.LaughPoints += 3
			return "все сословия −3, смех +3"
		},
	},
	{
		ID: "sky_stone", Title: "Небесный камень", Kind: "curse",
		Text:   "В страну %s упал камень с неба (гуси уверяют, что он был похож на гуся). Пострадали люди и одна постройка.",
		Flavor: "«Метеорит — это просто очень быстрый подарок».",
		Apply: func(e *Engine, c *Country) string {
			loss := c.Population / 50
			if loss < 1 {
				loss = 1
			}
			c.Population -= loss
			if c.Population < 1 {
				c.Population = 1
			}
			removed := providenceRemoveBuilding(e, c)
			building := "постройки не пострадали"
			if removed != "" {
				building = "разрушена постройка «" + removed + "»"
			}
			c.LaughPoints += 4
			return fmt.Sprintf("население −%d, %s, смех +4", loss, building)
		},
	},
	{
		ID: "goose_murrain", Title: "Гусиный мор", Kind: "curse",
		Text:   "По стране %s прошла хворь: гуси чихают, врачи разводят крыльями, а народ ищет виноватых.",
		Flavor: "«Эпидемия — это когда все болеют, а виноват всё равно сосед».",
		Apply: func(e *Engine, c *Country) string {
			loss := c.Population * 4 / 100
			if loss < 1 {
				loss = 1
			}
			c.Population -= loss
			if c.Population < 1 {
				c.Population = 1
			}
			if !hasActiveCrisis(c, "epidemic") {
				e.startCrisis(c, "epidemic", 5)
			}
			if len(c.Estates) > 0 {
				e.applyLoyaltyShift(c, allEstatesShift(-4), 1)
			}
			c.LaughPoints += 5
			return fmt.Sprintf("население −%d, эпидемия, сословия −4, смех +5", loss)
		},
	},
	{
		ID: "flood", Title: "Гусевой потоп", Kind: "curse",
		Text:   "Реку в стране %s прорвало: вода смыла часть казны, мосты и веру в надёжность плотин.",
		Flavor: "«Ковчег не предусмотрен, зато предусмотрен большой смех».",
		Apply: func(e *Engine, c *Country) string {
			loss := c.Population / 50
			if loss < 1 {
				loss = 1
			}
			c.Population -= loss
			if c.Population < 1 {
				c.Population = 1
			}
			c.Treasury *= 0.93
			removed := providenceRemoveBuilding(e, c)
			if len(c.Estates) > 0 {
				e.applyLoyaltyShift(c, allEstatesShift(-2), 1)
			}
			c.LaughPoints += 4
			return fmt.Sprintf("население −%d, казна −7%%, смыто: %s, сословия −2, смех +4", loss, func() string {
				if removed == "" {
					return "постройки устояли"
				}
				return "«" + removed + "»"
			}())
		},
	},
	{
		ID: "heavenly_audit", Title: "Небесная ревизия", Kind: "curse",
		Text:   "В страну %s нагрянула ревизия из высшей инстанции: бумаги в порядке, но штраф всё равно выписали.",
		Flavor: "«Проверяющих не любят даже боги».",
		Apply: func(e *Engine, c *Country) string {
			c.Treasury *= 0.85
			e.applyLoyaltyShift(c, map[string]float64{"burghers": -3}, 1)
			c.LaughPoints += 2
			return "казна −15%, горожане −3, смех +2"
		},
	},
	// ---------- Мировые знамения ----------
	{
		ID: "year_of_plenty", Title: "Год изобилия", Kind: "world",
		Text:   "Небеса устроили всем народам год изобилия: амбары полны, казна полна, а гуси на диете.",
		Flavor: "«Пусть у всех будет хлеб. И немного золота на пряники».",
		Apply: func(e *Engine, c *Country) string {
			for _, id := range e.CountryIDs() {
				cc := e.Countries[id]
				if cc == nil {
					continue
				}
				addResource(cc, "wheat", 25)
				cc.Treasury += 20
				cc.LaughPoints += 2
			}
			return "всем странам: пшеница +25, казна +20, смех +2"
		},
	},
	{
		ID: "heavenly_truce", Title: "Небесное перемирие", Kind: "world",
		Text:   "Гром стих, знамёна обвисли, а все армии внезапно вспомнили, что дома ждут дела: войны в мире прекращены.",
		Flavor: "«Мир во всём мире — хотя бы до следующего понедельника».",
		Apply: func(e *Engine, c *Country) string {
			for _, w := range append([]*WarState(nil), e.Wars...) {
				if w != nil {
					e.makePeaceInternal(w)
				}
			}
			for _, id := range e.CountryIDs() {
				cc := e.Countries[id]
				if cc == nil {
					continue
				}
				if len(cc.Estates) > 0 {
					e.applyLoyaltyShift(cc, allEstatesShift(2), 1)
				}
				cc.LaughPoints += 3
			}
			return "все войны окончены, всем странам сословия +2 и смех +3"
		},
	},
	{
		ID: "world_audit", Title: "Всемирная проверка", Kind: "world",
		Text:   "Небесная канцелярия устроила внезапную проверку всем державам: казна похудела, зато чиновники притихли.",
		Flavor: "«Проверяли всех одинаково. Почти».",
		Apply: func(e *Engine, c *Country) string {
			for _, id := range e.CountryIDs() {
				cc := e.Countries[id]
				if cc == nil {
					continue
				}
				cc.Treasury *= 0.9
				if cc.PowerReady {
					cc.Corruption = clampFloat(cc.Corruption-5, 0, 100)
				}
				cc.LaughPoints += 3
			}
			return "всем странам: казна −10%, коррупция −5 (если «Власть и смута» активна), смех +3"
		},
	},
}

// ProvidenceEvents возвращает копию каталога знамений небес.
func ProvidenceEvents() []ProvidenceEventDef {
	return append([]ProvidenceEventDef(nil), providenceEventDefs...)
}

// LookupProvidenceEvent ищет знамение по ID.
func LookupProvidenceEvent(id string) (ProvidenceEventDef, bool) {
	for _, d := range providenceEventDefs {
		if d.ID == id {
			return d, true
		}
	}
	return ProvidenceEventDef{}, false
}

// EnsureProvidence включает нейтральное Провидение в живой партии.
// В режиме бога оно не нужно: там бог — сам игрок.
func (e *Engine) EnsureProvidence() {
	if e == nil || e.GodMode {
		return
	}
	if e.Providence == nil {
		e.Providence = &ProvidenceState{Enabled: true, Mood: ProvidenceStartMood, TargetCounts: map[string]int{}}
		return
	}
	e.Providence.Enabled = true
	if e.Providence.Mood == 0 {
		e.Providence.Mood = ProvidenceStartMood
	}
	if e.Providence.TargetCounts == nil {
		e.Providence.TargetCounts = map[string]int{}
	}
}

// AcknowledgeProvidence закрывает окно знамения у игрока.
func (e *Engine) AcknowledgeProvidence() {
	if e == nil || e.Providence == nil {
		return
	}
	e.Providence.Pending = nil
}

// ResolveProvidenceAct немедленно выполняет одно знамение (для тестов и инструментов).
func (e *Engine) ResolveProvidenceAct() *ProvidenceAct {
	if e == nil || e.Providence == nil || e.GodMode {
		return nil
	}
	return e.performProvidenceAct()
}

// processProvidence — ежедневный тик нейтрального Провидения.
func (e *Engine) processProvidence() {
	if e == nil || e.Providence == nil || !e.Providence.Enabled || e.GodMode {
		return
	}
	s := e.Providence
	if s.Pending != nil {
		return
	}
	interval := 10 + int(stableHash("providence-interval", fmt.Sprintf("%d", e.Time))%7) // 10..16 дней
	if e.Time < 10 || (s.LastActDay > 0 && e.Time-s.LastActDay < interval) {
		return
	}
	s.LastActDay = e.Time
	e.performProvidenceAct()
}

func (e *Engine) performProvidenceAct() *ProvidenceAct {
	s := e.Providence
	if s == nil {
		return nil
	}
	day := e.Time
	if s.Mood == 0 {
		s.Mood = ProvidenceStartMood
	}
	// 0.29: настроение меняет нейросеть, затем сеть знамений выбирает
	// лучшую пару «цель + событие» (мир или страна — по одним признакам).
	e.updateProvidenceMood(s)
	target, idx := e.providenceNNChoose(s)
	if idx < 0 || idx >= len(providenceEventDefs) {
		idx = int(stableHash("providence-event", fmt.Sprintf("%d", day)) % uint32(len(providenceEventDefs)))
	}
	def := providenceEventDefs[idx]
	if def.Kind == "world" {
		target = nil
	} else if target == nil {
		// Сеть/резерв вернули не мировое событие без страны — берём первую страну.
		ids := e.CountryIDs()
		if len(ids) == 0 {
			return nil
		}
		target = e.Countries[ids[0]]
		if target == nil {
			return nil
		}
	}
	var targetID, targetName, narrative, summary string
	if def.Kind == "world" {
		targetName = "Весь мир"
		narrative = def.Text
		summary = def.Apply(e, nil)
	} else {
		targetID = target.ID
		targetName = target.Name
		if s.TargetCounts == nil {
			s.TargetCounts = map[string]int{}
		}
		s.TargetCounts[target.ID]++
		narrative = fmt.Sprintf(def.Text, target.Name)
		summary = def.Apply(e, target)
	}
	act := ProvidenceAct{
		Day: day, EventID: def.ID, Title: def.Title, Kind: def.Kind,
		TargetID: targetID, TargetName: targetName,
		Text: narrative, Effects: summary, Flavor: def.Flavor,
		ForPlayer: def.Kind == "world" || (target != nil && target.ID == e.PlayerCountry),
		Mood:      math.Round(s.Mood*10) / 10,
	}
	s.Acts++
	switch def.Kind {
	case "blessing":
		s.Blessings++
	case "curse":
		s.Curses++
	case "world":
		s.WorldActs++
	}
	s.History = append(s.History, act)
	if len(s.History) > ProvidenceMaxHistory {
		s.History = append([]ProvidenceAct(nil), s.History[len(s.History)-ProvidenceMaxHistory:]...)
	}
	full := "Знамение небес: " + narrative + " " + summary
	if def.Kind == "world" {
		if p := e.Countries[e.PlayerCountry]; p != nil {
			e.addPlayersChronicle(full, p.ID)
		}
	} else if targetID != "" {
		e.addPlayersChronicle(full, targetID)
	}
	e.addWorldNews(full)
	if act.ForPlayer {
		copyAct := act
		copyAct.Effects = summary
		s.Pending = &copyAct
	}
	return &act
}
