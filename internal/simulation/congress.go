package simulation

import (
	"errors"
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Великий конгресс (0.8): раз в 240 дней страны собираются и голосуют по
// резолюции. Голоса взвешены по ВВП, армии и союзам; игрок может голосовать
// и агитировать в кулуарах. Принятая резолюция действует на весь мир.
const (
	CongressFirstDay     = 120
	CongressIntervalDays = 240
	CongressSessionDays  = 12
	CongressLobbyCost    = 60.0
	CongressMaxLobby     = 2
)

// CongressState — текущая сессия Великого конгресса.
type CongressState struct {
	Number      int    `json:"number"`
	Topic       string `json:"topic"`
	DaysLeft    int    `json:"days_left"`
	PlayerVote  int    `json:"player_vote,omitempty"` // -1 против, 0 воздержался/не голосовал, 1 за
	PlayerVoted bool   `json:"player_voted,omitempty"`
	Lobby       int    `json:"lobby,omitempty"`
}

// CongressTopicDef — резолюция, выносимая на Конгресс.
type CongressTopicDef struct {
	ID             string
	Title          string
	Description    string
	Effect         string
	PassText       string
	FailText       string
	Duration       int
	ImmediateLaugh float64
}

var congressTopics = []CongressTopicDef{
	{
		ID: "peace_truce", Title: "Всеобщее перемирие",
		Description:    "Предложение всем воюющим сторонам немедленно прекратить огонь и обменяться гусями мира. Генералы обещают не плакать, а дипломаты — не говорить «я же говорил».",
		Effect:         "Все текущие войны заканчиваются статус-кво, перемирие на 120 дней; всем странам +5 смеха",
		PassText:       "Войны прекращены, гуси мира разлетелись по столицам. Пугала на огородах впервые за год выдохнули спокойно",
		FailText:       "Перемирие провалилось: генералы уже достали карты и делают вид, что ничего не слышали",
		ImmediateLaugh: 5,
	},
	{
		ID: "free_trade_pact", Title: "Пакт свободной торговли",
		Description: "Границы открываются для товаров, а таможенники получают отпуск за свой счёт. Купцы обещают честно торговать, но в глазах у них что-то подозрительное.",
		Effect:      "На 180 дней все страны получают +6% к торговле",
		PassText:    "Пакт подписан: караваны двинулись, таможенники ушли в отпуск и теперь торгуют сувенирами",
		FailText:    "Пакт утонул в бумагах: купцы вздохнули, таможенники выдохнули",
		Duration:    180,
	},
	{
		ID: "culture_fund", Title: "Всемирный фонд культуры",
		Description:    "Общий фонд для театров, поэтов и памятников неизвестному гусю. Скептики спрашивают, где деньги, оптимисты — где сцена.",
		Effect:         "Всем странам +10 смеха сразу и +5% к науке на 180 дней",
		PassText:       "Фонд учреждён: поэты получили гранты, гуси — памятники, а критики — творческий отпуск",
		FailText:       "Фонд отклонили: поэты пишут сонеты о несправедливости, гуси — о своём",
		Duration:       180,
		ImmediateLaugh: 10,
	},
	{
		ID: "anti_spy_pact", Title: "Конвенция о честных шпионах",
		Description:    "Запрет тайных операций на 240 дней. Шпионы сдают отмычки в камеру хранения и получают путёвки на курсы честного садоводства.",
		Effect:         "На 240 дней шпионские операции запрещены для всех; всем странам +5 смеха",
		PassText:       "Конвенция подписана! Все шпионы официально ушли в отпуск и теперь вяжут шарфы",
		FailText:       "Конвенцию отклонили: разведки уже готовят отчёт «как мы провели лето»",
		Duration:       240,
		ImmediateLaugh: 5,
	},
	{
		ID: "goose_cup", Title: "Кубок мира по гусям",
		Description:    "Всеобщий турнир по гусиному бегу, гоготанью и синхронному плаванию. Призовой фонд — почёт, уважение и большой каравай.",
		Effect:         "Всем странам +12 смеха сразу и +2% к торговле и науке на 120 дней",
		PassText:       "Кубок разыгран! Гуси-победители получили ленты, проигравшие — утешительный корм",
		FailText:       "Кубок сорвался: гуси объявили забастовку и потребовали пересмотра правил",
		Duration:       120,
		ImmediateLaugh: 12,
	},
}

// CongressTopics возвращает копию каталога резолюций.
func CongressTopics() []CongressTopicDef {
	return append([]CongressTopicDef(nil), congressTopics...)
}

// LookupCongressTopic ищет резолюцию по ID.
func LookupCongressTopic(id string) (CongressTopicDef, bool) {
	for _, def := range congressTopics {
		if def.ID == id {
			return def, true
		}
	}
	return CongressTopicDef{}, false
}

// CongressWeight — вес голоса страны на Конгрессе.
func (e *Engine) CongressWeight(c *Country) float64 {
	if c == nil {
		return 0
	}
	w := 1.0 + math.Min(4.0, c.GDP/500000.0) + math.Min(2.0, e.TotalArmyStrength(c.ID)/1500.0)
	for _, allyID := range c.Allies {
		if ally := e.Countries[allyID]; ally != nil && !e.IsAtWar(c.ID, allyID) {
			w += 0.5
		}
	}
	return clampFloat(w, 0.5, 8.0)
}

// CongressStance — как страна склонна голосовать по резолюции: +1 за,
// -1 против, 0 воздержаться.
func (e *Engine) CongressStance(c *Country, topicID string) int {
	if c == nil {
		return 0
	}
	switch topicID {
	case "peace_truce":
		if e.countryAtWar(c) {
			return 1
		}
		if c.Government == "military_junta" || c.Aggression >= 50 {
			return -1
		}
		return 1
	case "free_trade_pact":
		if containsString(c.Laws, "law_protectionism") {
			return -1
		}
		if containsString(c.Laws, "law_free_trade") || len(c.TradePartners) >= 1 {
			return 1
		}
		return 0
	case "culture_fund":
		if c.Government == "military_junta" {
			return -1
		}
		return 1
	case "anti_spy_pact":
		if c.SpySuccesses >= 3 {
			return -1
		}
		if c.SpySuccesses == 0 {
			return 1
		}
		return 0
	case "goose_cup":
		return 1
	}
	return 0
}

// CongressTally суммирует голоса всех стран, кроме страны игрока (её голос
// добавляется отдельно при подведении итогов и в прогнозе интерфейса).
func (e *Engine) CongressTally(topicID string) (forW, againstW float64) {
	for _, id := range e.CountryIDs() {
		if id == e.PlayerCountry {
			continue
		}
		c := e.Countries[id]
		if c == nil {
			continue
		}
		w := e.CongressWeight(c)
		switch e.CongressStance(c, topicID) {
		case 1:
			forW += w
		case -1:
			againstW += w
		}
	}
	return forW, againstW
}

func (e *Engine) openCongress() {
	e.CongressNumber++
	topic := congressTopics[(e.CongressNumber-1)%len(congressTopics)]
	e.Congress = &CongressState{Number: e.CongressNumber, Topic: topic.ID, DaysLeft: CongressSessionDays}
	text := fmt.Sprintf("Великий конгресс №%d: на голосовании резолюция «%s» — %s", e.CongressNumber, topic.Title, topic.Description)
	e.addChronicle(text)
	e.addWorldNews("Жёлтая газета: " + text)
}

// VoteCongress — голос игрока на текущей сессии Конгресса.
func (e *Engine) VoteCongress(vote int) error {
	if e.Congress == nil {
		return errors.New("Великий конгресс сейчас не заседает")
	}
	if e.PlayerCountry == "" {
		return errors.New("нет страны игрока для голосования")
	}
	if vote < -1 || vote > 1 {
		return errors.New("голос должен быть: 1 — за, -1 — против, 0 — воздержаться")
	}
	p := e.Countries[e.PlayerCountry]
	if p == nil {
		return errors.New("страна игрока не найдена")
	}
	if e.Congress.PlayerVoted && e.Congress.PlayerVote == vote {
		return errors.New("вы уже так голосовали — передумать можно, выбрав другой вариант")
	}
	changed := e.Congress.PlayerVoted
	e.Congress.PlayerVote = vote
	if !e.Congress.PlayerVoted {
		e.Congress.PlayerVoted = true
		p.CongressVotes++
	}
	label := "воздержалась"
	switch vote {
	case 1:
		label = "за"
	case -1:
		label = "против"
	}
	if changed {
		e.addCountryChronicle(p, fmt.Sprintf("Страна %s переменила голос на Великом конгрессе №%d: теперь %s (делегаты пересчитали печенье)", p.Name, e.Congress.Number, label))
	} else {
		e.addCountryChronicle(p, fmt.Sprintf("Голос страны %s на Великом конгрессе №%d: %s", p.Name, e.Congress.Number, label))
	}
	return nil
}

// LobbyCongress — агитация в кулуарах: платим за чай и печенье делегатам,
// усиливая свою сторону (или сторону «за», если ещё не голосовали).
func (e *Engine) LobbyCongress() error {
	if e.Congress == nil {
		return errors.New("Великий конгресс сейчас не заседает")
	}
	if e.PlayerCountry == "" {
		return errors.New("нет страны игрока для агитации")
	}
	if e.Congress.Lobby >= CongressMaxLobby {
		return fmt.Errorf("делегаты уже объелись печеньем: больше %d раз за сессию агитировать нельзя", CongressMaxLobby)
	}
	p := e.Countries[e.PlayerCountry]
	if p == nil {
		return errors.New("страна игрока не найдена")
	}
	if p.Treasury+1e-9 < CongressLobbyCost {
		return fmt.Errorf("на чай и печенье делегатам нужно %.0f казны", CongressLobbyCost)
	}
	p.Treasury -= CongressLobbyCost
	e.Congress.Lobby++
	e.addCountryChronicle(p, fmt.Sprintf("Агитация в кулуарах Конгресса №%d: −%.0f казны на чай и печенье для делегатов", e.Congress.Number, CongressLobbyCost))
	return nil
}

func (e *Engine) resolveCongress() {
	st := e.Congress
	e.Congress = nil
	e.CongressNext = e.Time + CongressIntervalDays
	if st == nil {
		return
	}
	def, ok := LookupCongressTopic(st.Topic)
	if !ok {
		return
	}
	if e.CongressResolutions == nil {
		e.CongressResolutions = map[string]int{}
	}
	forW, againstW := e.CongressTally(st.Topic)
	var player *Country
	if e.PlayerCountry != "" {
		player = e.Countries[e.PlayerCountry]
	}
	if player != nil {
		w := e.CongressWeight(player)
		bonus := w * 0.35 * float64(st.Lobby)
		switch {
		case st.PlayerVote > 0:
			forW += w + bonus
		case st.PlayerVote < 0:
			againstW += w + bonus
		case st.Lobby > 0:
			forW += bonus
		}
	}
	passed := forW > againstW
	if passed {
		if def.Duration > 0 {
			e.CongressResolutions[def.ID] = def.Duration
		}
		switch def.ID {
		case "peace_truce":
			wars := append([]*WarState(nil), e.Wars...)
			for _, w := range wars {
				e.makePeaceInternal(w)
			}
		}
		if def.ImmediateLaugh > 0 {
			for _, id := range e.CountryIDs() {
				if c := e.Countries[id]; c != nil {
					c.LaughPoints += def.ImmediateLaugh
				}
			}
		}
	}
	if player != nil {
		if (passed && st.PlayerVote > 0) || (!passed && st.PlayerVote < 0) {
			player.CongressWins++
		}
	}
	result := "отклонена"
	body := def.FailText
	if passed {
		result = "принята"
		body = def.PassText
	}
	text := fmt.Sprintf("Великий конгресс №%d: резолюция «%s» %s (за %.1f, против %.1f). %s", st.Number, def.Title, result, forW, againstW, body)
	e.CongressHistory = append(e.CongressHistory, text)
	if len(e.CongressHistory) > 8 {
		e.CongressHistory = append([]string(nil), e.CongressHistory[len(e.CongressHistory)-8:]...)
	}
	e.addChronicle(text)
	e.addWorldNews("Жёлтая газета: " + text)
}

// processCongress вызывается раз за тик: тикает резолюции, сессии и открывает
// новый Конгресс по расписанию.
func (e *Engine) processCongress() {
	if e.CongressResolutions == nil {
		e.CongressResolutions = map[string]int{}
	}
	for id, days := range e.CongressResolutions {
		days--
		if days <= 0 {
			delete(e.CongressResolutions, id)
		} else {
			e.CongressResolutions[id] = days
		}
	}
	if e.Congress != nil {
		if e.Congress.DaysLeft > 0 {
			e.Congress.DaysLeft--
		}
		if e.Congress.DaysLeft <= 0 {
			e.resolveCongress()
		}
		return
	}
	if e.CongressNext <= 0 {
		e.CongressNext = CongressFirstDay
	}
	if e.Time >= e.CongressNext {
		e.openCongress()
	}
}

// congressModifiers — постоянные бонусы от действующих резолюций Конгресса.
func (e *Engine) congressModifiers() []gamedata.Modifiers {
	if e == nil || len(e.CongressResolutions) == 0 {
		return nil
	}
	var result []gamedata.Modifiers
	if e.CongressResolutions["free_trade_pact"] > 0 {
		result = append(result, gamedata.Modifiers{TradeMult: 0.06})
	}
	if e.CongressResolutions["culture_fund"] > 0 {
		result = append(result, gamedata.Modifiers{ResearchMult: 0.05})
	}
	if e.CongressResolutions["goose_cup"] > 0 {
		result = append(result, gamedata.Modifiers{TradeMult: 0.02, ResearchMult: 0.02})
	}
	return result
}
