package simulation

import (
	"errors"
	"fmt"
	"math"
)

// PeaceTerm — термин «мировой на троих».
type PeaceTerm string

const (
	PeaceStatusQuo   PeaceTerm = "status_quo"  // «Разошлись как в море корабли»
	PeaceIndemnity   PeaceTerm = "indemnity"   // «Компенсация за вытоптанный огород»
	PeaceTribute     PeaceTerm = "tribute"     // «Дань квасом и пельменями»
	PeaceHumiliation PeaceTerm = "humiliation" // «Доска позора»
	PeaceGoose       PeaceTerm = "goose"       // «Трофейный гусь»
	PeaceRPS         PeaceTerm = "rps"         // «Решить спор по-человечески»
	PeaceBuyout      PeaceTerm = "buyout"      // «Откупиться»
	PeaceAnyCost     PeaceTerm = "any_cost"    // «Мир любой ценой»
)

const (
	IndemnityShare  = 0.20
	BuyoutShare     = 0.20
	AnyCostShare    = 0.35
	HumiliationDays = 60
)

// PeaceOption — вариант мира с точки зрения инициатора.
type PeaceOption struct {
	Term        PeaceTerm
	Title       string
	Description string
	Available   bool
	Reason      string
}

// PeaceResult — итог предложения мира.
type PeaceResult struct {
	Accepted bool
	Term     PeaceTerm
	Message  string
}

// scoreForCountry переводит перевес войны в перспективу страны: >0 — страна ведёт.
func (e *Engine) scoreForCountry(w *WarState, countryID string) int {
	if w == nil {
		return 0
	}
	if w.Attacker == countryID {
		return w.Score
	}
	return -w.Score
}

// WarScoreFor — перевес страны в войне с другой страной: >0 — страна ведёт.
func (e *Engine) WarScoreFor(countryID, otherID string) int {
	w := e.warBetween(countryID, otherID)
	if w == nil {
		return 0
	}
	return e.scoreForCountry(w, countryID)
}

// PeaceOptions возвращает варианты «мировой на троих» для инициатора.
func (e *Engine) PeaceOptions(countryID, otherID string) []PeaceOption {
	var result []PeaceOption
	w := e.warBetween(countryID, otherID)
	if w == nil {
		return result
	}
	me, other := e.Countries[countryID], e.Countries[otherID]
	if me == nil || other == nil {
		return result
	}
	lead := e.scoreForCountry(w, countryID)

	result = append(result, PeaceOption{
		Term: PeaceStatusQuo, Title: "Разошлись как в море корабли",
		Description: "Статус-кво: незакреплённые оккупации снимаются, полки идут по домам, перемирие 120 дней.",
		Available:   true,
	})

	need := func(term PeaceTerm, title, desc string, minLead int) {
		opt := PeaceOption{Term: term, Title: title, Description: desc}
		if lead >= minLead {
			opt.Available = true
		} else {
			opt.Reason = fmt.Sprintf("нужен перевес ≥ %d (сейчас %+d)", minLead, lead)
		}
		result = append(result, opt)
	}

	need(PeaceIndemnity, "Компенсация за вытоптанный огород",
		fmt.Sprintf("Проигравший отдаёт %d%% казны победителю. Стороны обмениваются понимающими взглядами.", int(IndemnityShare*100)), 15)
	need(PeaceTribute, "Дань квасом и пельменями",
		fmt.Sprintf("Проигравший %d дн. платит победителю долю дохода (до 12 казны/день). Квас — по четвергам.", TributeDays), 25)
	need(PeaceHumiliation, "Доска позора",
		"Правитель проигравшего получает приставку «Дважды битый», страна — −15 к отношениям со всеми на 60 дней. Победителю +15 смеха.", 45)
	need(PeaceGoose, "Трофейный гусь",
		fmt.Sprintf("Победитель забирает гуся: %d дн. +5%% к силе полков и +1 смех в день. Гусь будет не в восторге.", GooseDays), 15)

	// Если инициатор проигрывает — варианты откупиться.
	buyout := PeaceOption{
		Term: PeaceBuyout, Title: "Откупиться",
		Description: fmt.Sprintf("Отдать %d%% казны и разойтись. Соперник принимает, если не уверен в победе или устал.", int(BuyoutShare*100)),
	}
	if lead <= -15 {
		buyout.Available = true
	} else {
		buyout.Reason = fmt.Sprintf("доступно, когда вы отстаёте на 15 и больше (сейчас %+d)", lead)
	}
	result = append(result, buyout)

	result = append(result, PeaceOption{
		Term: PeaceAnyCost, Title: "Мир любой ценой",
		Description: "Отдать 35% казны и 10 смеха. Соперник соглашается всегда: «Посол подписал всё, что подсунули. Подсунули гуся».",
		Available:   true,
	})

	rps := PeaceOption{
		Term: PeaceRPS, Title: "Решить спор по-человечески",
		Description: "Камень-ножницы-бумага, 3 раунда. Победитель получает +10 смеха, проигравший — приставку «Проигравший в камне-ножницы-бумаге» и −5 смеха.",
	}
	if absInt(lead) > 15 {
		rps.Reason = fmt.Sprintf("доступно при перевесе в пределах ±15 (сейчас %+d)", lead)
	} else if me.WarWeariness < 40 && other.WarWeariness < 40 {
		rps.Reason = "нужно бурчание хотя бы у одной стороны ≥ 40"
	} else {
		rps.Available = true
	}
	result = append(result, rps)
	return result
}

// ProposePeace предлагает мир на условиях term. При отказе война продолжается.
func (e *Engine) ProposePeace(countryID, otherID string, term PeaceTerm) (PeaceResult, error) {
	if _, _, err := e.countryPair(countryID, otherID); err != nil {
		return PeaceResult{}, err
	}
	w := e.warBetween(countryID, otherID)
	if w == nil {
		return PeaceResult{}, errors.New("страны не воюют")
	}
	var opt *PeaceOption
	for _, o := range e.PeaceOptions(countryID, otherID) {
		if o.Term == term {
			cp := o
			opt = &cp
			break
		}
	}
	if opt == nil {
		return PeaceResult{}, errors.New("неизвестные условия мира")
	}
	if !opt.Available {
		return PeaceResult{Accepted: false, Term: term, Message: opt.Reason}, nil
	}

	me, other := e.Countries[countryID], e.Countries[otherID]
	lead := e.scoreForCountry(w, countryID)
	oppWear := other.WarWeariness

	// Согласится ли соперник.
	accept := false
	switch term {
	case PeaceStatusQuo, PeaceAnyCost:
		accept = true
	case PeaceIndemnity:
		accept = lead >= 20 || (lead >= 15 && oppWear >= 40) || oppWear >= 65
	case PeaceTribute:
		accept = lead >= 30 || (lead >= 25 && oppWear >= 50) || oppWear >= 70
	case PeaceHumiliation:
		accept = lead >= 50 || oppWear >= 70
	case PeaceGoose:
		accept = lead >= 20 || oppWear >= 40
	case PeaceBuyout:
		accept = -lead <= 35 || oppWear >= 50
	case PeaceRPS:
		accept = oppWear >= 40
	}
	if !accept {
		refusals := map[PeaceTerm]string{
			PeaceIndemnity:   "Посол противника швырнул в вашего посла гуся. Гусь признан веским аргументом: «После такого?»",
			PeaceTribute:     "Противник попробовал квас, поморщился и заявил, что пельмени у него свои",
			PeaceHumiliation: "На «Доску позора» противник ответил: «Я больше не буду... но только после реванша»",
			PeaceGoose:       "Противник спрятал гуся в подвал и делает вид, что не знает, о чём речь",
			PeaceBuyout:      "Противник посчитал ваши деньги, ухмыльнулся и решил, что победит и без выкупа",
			PeaceRPS:         "Соперник ещё не готов играть в камень-ножницы-бумагу: он считает, что выигрывает по очкам",
		}
		msg := refusals[term]
		if msg == "" {
			msg = "Противник отказался подписывать такое"
		}
		return PeaceResult{Accepted: false, Term: term, Message: msg}, nil
	}

	msg := ""
	switch term {
	case PeaceStatusQuo:
		msg = "Мир подписан на условиях статус-кво: разошлись как в море корабли"
	case PeaceIndemnity:
		loser, winner := other, me
		if lead < 0 {
			loser, winner = me, other
		}
		amount := loser.Treasury * IndemnityShare
		loser.Treasury -= amount
		winner.Treasury += amount
		msg = fmt.Sprintf("Компенсация за вытоптанный огород: страна %s получила %.0f казны", winner.Name, amount)
		e.addChronicle(msg)
		e.addWorldNews("Жёлтая газета: " + msg)
	case PeaceTribute:
		loser, winner := other, me
		if lead < 0 {
			loser, winner = me, other
		}
		daily := math.Min(12, math.Max(1, loser.GDP*0.0001))
		daily = math.Round(daily*10) / 10
		e.Tributes = append(e.Tributes, &Tribute{From: loser.ID, To: winner.ID, Daily: daily, DaysLeft: TributeDays})
		msg = fmt.Sprintf("Страна %s обязалась %d дн. поставлять стране %s квас и пельмени (%.1f казны/день)", loser.Name, TributeDays, winner.Name, daily)
		e.addChronicle(msg)
		e.addWorldNews("Жёлтая газета: " + msg)
	case PeaceHumiliation:
		loser, winner := other, me
		if lead < 0 {
			loser, winner = me, other
		}
		if loser.Ruler == nil {
			loser.Ruler = newRuler(e.ensureRng(), loser.Government)
		}
		loser.Ruler.Epithet = "Дважды битый"
		winner.LaughPoints += 15
		winner.Aggression = clampAggression(winner.Aggression + 6)
		for _, id := range e.CountryIDs() {
			if id == loser.ID || id == winner.ID {
				continue
			}
			e.ChangeRelations(loser.ID, id, -15)
		}
		msg = fmt.Sprintf("Доска позора: правитель страны %s отныне «Дважды битый», а страна %s получила почётную грамоту „Я больше не буду“", loser.Name, winner.Name)
		e.addChronicle(msg)
		e.addWorldNews("Жёлтая газета: " + msg)
	case PeaceGoose:
		winner, loser := me, other
		if lead < 0 {
			winner, loser = other, me
		}
		winner.GooseDays = GooseDays
		winner.LaughPoints += 3
		loser.LaughPoints += 1
		msg = fmt.Sprintf("Трофейный гусь доставлен в столицу страны %s. Гусь не в восторге, но уже клюёт врагов", winner.Name)
		e.addChronicle(msg)
		e.addWorldNews("Жёлтая газета: " + msg)
	case PeaceBuyout:
		payer, receiver := me, other
		amount := payer.Treasury * BuyoutShare
		if amount > 0 {
			payer.Treasury -= amount
			receiver.Treasury += amount
		}
		msg = fmt.Sprintf("Страна %s откупилась от страны %s за %.0f казны. Соперник доволен, пока считает", payer.Name, receiver.Name, amount)
		e.addChronicle(msg)
		e.addWorldNews("Жёлтая газета: " + msg)
	case PeaceAnyCost:
		payer, receiver := me, other
		amount := payer.Treasury * AnyCostShare
		if amount > 0 {
			payer.Treasury -= amount
			receiver.Treasury += amount
		}
		payer.LaughPoints -= 10
		if payer.LaughPoints < 0 {
			payer.LaughPoints = 0
		}
		payer.WarWeariness = 0
		payer.KitchenStage = 0
		msg = fmt.Sprintf("Посол страны %s подписал всё, что подсунули. Подсунули гуся и %.0f казны", payer.Name, amount)
		e.addChronicle(msg)
		e.addWorldNews("Жёлтая газета: " + msg)
	case PeaceRPS:
		meWon, a, b := e.playRPS()
		winner, loser := me, other
		if !meWon {
			winner, loser = other, me
		}
		winner.LaughPoints += 10
		loser.LaughPoints -= 5
		if loser.LaughPoints < 0 {
			loser.LaughPoints = 0
		}
		if loser.Ruler == nil {
			loser.Ruler = newRuler(e.ensureRng(), loser.Government)
		}
		loser.Ruler.Epithet = "Проигравший в камне-ножницы-бумаге"
		msg = fmt.Sprintf("Камень-ножницы-бумага: %d:%d в пользу страны %s", a, b, winner.Name)
		if !meWon {
			msg = fmt.Sprintf("Камень-ножницы-бумага: %d:%d в пользу страны %s. Посол противника требует переигровку, ссылаясь на ветер", b, a, winner.Name)
		}
		e.addChronicle(msg)
		e.addWorldNews("Жёлтая газета: " + msg)
	}

	e.makePeaceInternal(w)
	return PeaceResult{Accepted: true, Term: term, Message: msg}, nil
}

// playRPS играет в камень-ножницы-бумагу: 3 раунда, при равенстве — до победы.
func (e *Engine) playRPS() (firstWon bool, a, b int) {
	rounds := 0
	for rounds < 8 {
		ra := e.randIntn(3)
		rb := e.randIntn(3)
		if ra != rb {
			if (ra-rb+3)%3 == 1 {
				a++
			} else {
				b++
			}
		}
		rounds++
		if rounds >= 3 && a != b {
			break
		}
	}
	if a == b {
		if e.randIntn(2) == 0 {
			a++
		} else {
			b++
		}
	}
	return a > b, a, b
}

func clampAggression(v int) int {
	if v < 0 {
		return 0
	}
	if v > AggressionMax {
		return AggressionMax
	}
	return v
}
