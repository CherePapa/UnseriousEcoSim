package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Банки и кредиты: страна может взять один кредит (от 100 до 5000 казны)
// на 240 дней. Проценты списываются каждый день; если казна пуста —
// добавляются к долгу. В конце срока долг надо погасить, иначе банк
// продлевает его на кабальных условиях (+40% к ставке), а кредитная
// история портится (следующие кредиты дороже).
const (
	LoanTermDays        = 240
	LoanMinAmount       = 100.0
	LoanMaxAmount       = 5000.0
	LoanBaseRate        = 0.0011 // 0.11% в день — базовая ставка
	LoanMaxRate         = 0.0045 // 0.45% в день — потолок ставки
	LoanDefaultsPenalty = 0.00025
	LoanRestructureMult = 1.4
)

// LoanStandardAmounts — суммы, предлагаемые в банке (кнопки интерфейса).
var LoanStandardAmounts = []float64{200, 500, 1000, 2000}

// Loan — текущий кредит страны.
type Loan struct {
	Principal      float64 `json:"principal"`                 // остаток долга
	DailyRate      float64 `json:"daily_rate"`                // доля в день (0.0015 = 0.15%/день)
	DaysLeft       int     `json:"days_left"`                 // дней до погашения
	Term           int     `json:"term"`                      // текущий срок
	OriginalAmount float64 `json:"original_amount,omitempty"` // сколько взяли изначально
	Restructured   int     `json:"restructured,omitempty"`    // сколько раз продлевали
}

// LoanDailyRate — ставка по новому кредиту: зависит от эпохи, законов,
// формы правления, торговых партнёров, лояльности горожан и предпринимателей
// и от того, сколько раз страна «продлевала» старые долги.
func (e *Engine) LoanDailyRate(c *Country) float64 {
	if c == nil {
		return LoanBaseRate
	}
	rate := LoanBaseRate
	switch {
	case c.Era >= EraIndustrial:
		rate -= 0.00015
	case c.Era >= EraEarlyModern:
		// нейтрально
	case c.Era >= EraMedieval:
		rate += 0.00015
	case c.Era >= EraAntiquity:
		rate += 0.00030
	case c.Era >= EraBronze:
		rate += 0.00045
	default:
		rate += 0.00060
	}
	if containsString(c.Laws, "law_bank_charter") {
		rate -= 0.00030
	}
	if containsString(c.Laws, "law_free_trade") {
		rate -= 0.00010
	}
	switch c.Government {
	case "republic":
		rate -= 0.00010
	case "oligarchy":
		rate -= 0.00015
	case "military_junta":
		rate += 0.00015
	}
	partners := len(c.TradePartners)
	if partners > 5 {
		partners = 5
	}
	rate -= 0.00003 * float64(partners)
	if st := e.estateState(c, "burghers"); st != nil {
		rate -= (st.Loyalty - 50) * 0.000006
	}
	if st := e.estateState(c, "capitalists"); st != nil {
		rate -= (st.Loyalty - 50) * 0.000004
	}
	rate += float64(c.LoanDefaults) * LoanDefaultsPenalty
	return math.Round(clampFloat(rate, 0.0004, LoanMaxRate)*1e6) / 1e6
}

// LoanTotalDue — сколько останется заплатить, если держать кредит до конца
// срока и исправно платить проценты (без капитализации).
func LoanTotalDue(loan *Loan) float64 {
	if loan == nil {
		return 0
	}
	return loan.Principal + loan.Principal*loan.DailyRate*float64(loan.DaysLeft)
}

// TakeLoan берёт кредит: деньги сразу поступают в казну, а долг растёт.
func (e *Engine) TakeLoan(countryID string, amount float64) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < LoanMinAmount || amount > LoanMaxAmount {
		return fmt.Errorf("сумма кредита должна быть от %.0f до %.0f казны", LoanMinAmount, LoanMaxAmount)
	}
	if c.Loan != nil {
		return fmt.Errorf("у страны уже есть непогашенный кредит: осталось %.0f казны и %d дн.", c.Loan.Principal, c.Loan.DaysLeft)
	}
	rate := e.LoanDailyRate(c)
	c.Loan = &Loan{
		Principal: amount, DailyRate: rate, DaysLeft: LoanTermDays, Term: LoanTermDays, OriginalAmount: amount,
	}
	c.Treasury += amount
	c.LoansTaken++
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s взят кредит: %.0f казны под %.2f%% в день на %d дн.", c.Name, amount, rate*100, LoanTermDays))
	return nil
}

// RepayLoan досрочно гасит часть долга (или весь долг) из казны.
func (e *Engine) RepayLoan(countryID string, amount float64) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if c.Loan == nil {
		return errors.New("у страны нет непогашенного кредита")
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return errors.New("сумма погашения должна быть положительной")
	}
	pay := math.Min(amount, c.Loan.Principal)
	if c.Treasury+1e-9 < pay {
		return fmt.Errorf("не хватает казны на погашение: нужно %.0f", pay)
	}
	c.Treasury -= pay
	c.Loan.Principal -= pay
	if c.Loan.Principal <= 0.5 {
		c.Loan = nil
		c.LoansRepaid++
		e.addCountryChronicle(c, fmt.Sprintf("В стране %s кредит полностью погашен — банкиры впервые улыбнулись искренне.", c.Name))
		return nil
	}
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s частично погашен кредит: осталось %.0f казны.", c.Name, c.Loan.Principal))
	return nil
}

// processLoans начисляет и списывает ежедневные проценты, а в конце срока
// либо закрывает кредит из казны, либо продлевает его на кабальных условиях.
func (e *Engine) processLoans(c *Country) {
	if c == nil || c.Loan == nil {
		return
	}
	loan := c.Loan
	interest := loan.Principal * loan.DailyRate
	if interest > 0 {
		if c.Treasury+1e-9 >= interest {
			c.Treasury -= interest
		} else {
			unpaid := interest - c.Treasury
			c.Treasury = 0
			loan.Principal += unpaid
		}
	}
	loan.DaysLeft--
	if loan.DaysLeft > 0 {
		return
	}
	if c.Treasury+1e-9 >= loan.Principal {
		paid := loan.Principal
		c.Treasury -= paid
		c.Loan = nil
		c.LoansRepaid++
		e.addCountryChronicle(c, fmt.Sprintf("В стране %s кредит выплачен в срок (%.0f казны).", c.Name, paid))
		return
	}
	c.LoanDefaults++
	loan.Restructured++
	loan.DailyRate = math.Min(loan.DailyRate*LoanRestructureMult, LoanMaxRate)
	newTerm := loan.Term / 2
	if newTerm < 60 {
		newTerm = 60
	}
	if newTerm > 180 {
		newTerm = 180
	}
	loan.Term = newTerm
	loan.DaysLeft = newTerm
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, map[string]float64{"burghers": -2, "capitalists": -3}, 1)
	}
	e.addCountryChronicle(c, fmt.Sprintf("Кредит страны %s не выплачен: банк продлил долг %.0f казны на %d дн. под %.2f%% в день. Горожане и предприниматели ворчат.", c.Name, loan.Principal, newTerm, loan.DailyRate*100))
}

// aiBank — осторожная банковская политика ИИ: занимает при нужде (в войну
// или при пустой казне), а при появлении денег гасит долг.
func (e *Engine) aiBank(c *Country) {
	if c == nil || c.ID == e.PlayerCountry {
		return
	}
	if c.Loan != nil {
		if c.Treasury > c.Loan.Principal+200 {
			_ = e.RepayLoan(c.ID, c.Loan.Principal)
		}
		return
	}
	atWar := e.countryAtWar(c)
	need := (atWar && c.Treasury < 100) || (!atWar && c.Treasury < 30)
	if !need {
		return
	}
	if c.Era < EraBronze || e.LoanDailyRate(c) > 0.0030 {
		return
	}
	_ = e.TakeLoan(c.ID, 500)
}
