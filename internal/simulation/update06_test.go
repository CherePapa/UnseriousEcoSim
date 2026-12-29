package simulation

import (
	"math"
	"strings"
	"testing"
)

func TestCouncilSeatsAndVote(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Estates = initialEstateStates()
	normalizeShares(c)
	e.PlayerCountry = id

	seats := e.CouncilSeatsFor(c)
	if len(seats) != len(Estates()) {
		t.Fatalf("council estates = %d, want %d", len(seats), len(Estates()))
	}
	totalSeats := 0
	for _, s := range seats {
		totalSeats += s.Seats
		if s.Seats < 0 || s.Name == "" {
			t.Errorf("bad council seat: %+v", s)
		}
	}
	if totalSeats != CouncilSeatCount {
		t.Errorf("council seats = %d, want %d", totalSeats, CouncilSeatCount)
	}
	if mood := e.CouncilLoyaltyMood(c); mood < 0 || mood > 100 {
		t.Errorf("council mood = %v, want 0..100", mood)
	}

	// Совет сословий на старте не пропускает свободную торговлю (её не любят
	// крестьяне), но пропускает сословное представительство.
	freeVote := e.CouncilVoteFor(c, "law_free_trade")
	if freeVote.Passes {
		t.Errorf("free trade must be rejected by the initial council: %s", freeVote.Summary)
	}
	if freeVote.YesSeats+freeVote.NoSeats != CouncilSeatCount || len(freeVote.ByEstate) == 0 {
		t.Errorf("bad vote breakdown: %+v", freeVote)
	}
	charterVote := e.CouncilVoteFor(c, "law_council_charter")
	if !charterVote.Passes {
		t.Errorf("council charter must be approved: %s", charterVote.Summary)
	}

	// Отклонённая реформа не тратит казну и не начинается.
	c.Laws = nil
	c.EnactingLaw = ""
	c.LawCooldown = 0
	c.Treasury = 1000
	if err := e.EnactLaw(id, "law_free_trade"); err == nil || !strings.Contains(err.Error(), "Совет") {
		t.Fatalf("council must reject free trade, got %v", err)
	}
	if c.Treasury != 1000 || c.EnactingLaw != "" || c.CouncilApproved != 0 {
		t.Errorf("rejected law must not change state: treasury=%v enacting=%q approved=%d", c.Treasury, c.EnactingLaw, c.CouncilApproved)
	}

	// Щедрые налоги, праздник и довольные сословия меняют расклад.
	c.TaxRate = string(TaxLow)
	for _, st := range c.Estates {
		st.Loyalty = 80
	}
	freeVote = e.CouncilVoteFor(c, "law_free_trade")
	if !freeVote.Passes {
		t.Fatalf("free trade must pass with happy estates and low taxes: %s", freeVote.Summary)
	}
	if err := e.EnactLaw(id, "law_free_trade"); err != nil {
		t.Fatalf("EnactLaw approved: %v", err)
	}
	if c.EnactingLaw != "law_free_trade" || c.CouncilApproved != 1 || math.Abs(c.Treasury-(1000-120)) > 1e-6 {
		t.Errorf("approved law state wrong: enacting=%q approved=%d treasury=%v", c.EnactingLaw, c.CouncilApproved, c.Treasury)
	}
	foundApprove := false
	for _, entry := range e.ChronicleEntries() {
		if strings.Contains(entry.Text, "Совет сословий одобрил") {
			foundApprove = true
		}
	}
	if !foundApprove {
		t.Error("approved law must be recorded in chronicle")
	}

	// Закон «Сословное представительство» добавляет голоса «за».
	c2 := e.Countries[secondID(e)]
	c2.Estates = initialEstateStates()
	normalizeShares(c2)
	c2.Laws = nil
	c2.TaxRate = ""
	before := e.CouncilVoteFor(c2, "law_war_tax")
	c2.Laws = []string{"law_council_charter"}
	after := e.CouncilVoteFor(c2, "law_war_tax")
	if after.Yes <= before.Yes {
		t.Errorf("council charter must add support: %v -> %v", before.Yes, after.Yes)
	}

	// В тестах без игрока (PlayerCountry == "") голосование не применяется.
	e.PlayerCountry = ""
	c.Laws = nil
	c.EnactingLaw = ""
	c.LawCooldown = 0
	c.Treasury = 1000
	c.TaxRate = ""
	if err := e.EnactLaw(id, "law_free_trade"); err != nil {
		t.Fatalf("law without player must bypass council: %v", err)
	}
	if c.CouncilApproved != 1 {
		t.Errorf("bypassed law must not count as council-approved: %d", c.CouncilApproved)
	}
}

func TestBanksAndLoans(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	neutralModifiers(c)
	c.Estates = initialEstateStates()
	c.Era = EraStone
	c.Treasury = 100
	c.Loan = nil
	c.LoanDefaults = 0
	c.LoansTaken = 0
	c.LoansRepaid = 0

	rate := e.LoanDailyRate(c)
	if rate <= 0 || rate >= 0.0045 {
		t.Fatalf("loan rate = %v out of range", rate)
	}
	for _, bad := range []float64{0, -100, 50, 99999, math.NaN(), math.Inf(1)} {
		if err := e.TakeLoan(id, bad); err == nil {
			t.Errorf("TakeLoan(%v) must fail", bad)
		}
	}
	if c.Treasury != 100 || c.Loan != nil {
		t.Fatalf("failed loans must not change state: treasury=%v loan=%+v", c.Treasury, c.Loan)
	}
	if err := e.RepayLoan(id, 10); err == nil {
		t.Error("RepayLoan without loan must fail")
	}
	if err := e.TakeLoan(id, 500); err != nil {
		t.Fatalf("TakeLoan: %v", err)
	}
	if c.Loan == nil || c.Loan.Principal != 500 || c.Loan.Term != LoanTermDays || c.Loan.DaysLeft != LoanTermDays {
		t.Fatalf("loan state wrong: %+v", c.Loan)
	}
	if math.Abs(c.Loan.DailyRate-rate) > 1e-9 {
		t.Errorf("loan rate = %v, want %v", c.Loan.DailyRate, rate)
	}
	if math.Abs(c.Treasury-600) > 1e-6 || c.LoansTaken != 1 {
		t.Errorf("after loan: treasury=%v taken=%d", c.Treasury, c.LoansTaken)
	}
	if err := e.TakeLoan(id, 200); err == nil || !strings.Contains(err.Error(), "уже есть") {
		t.Errorf("second loan must fail, got %v", err)
	}

	// Проценты списываются каждый день и уменьшают срок.
	treasuryBefore := c.Treasury
	interest := c.Loan.Principal * c.Loan.DailyRate
	e.processLoans(c)
	if c.Loan == nil || c.Loan.DaysLeft != LoanTermDays-1 {
		t.Fatalf("loan after one day: %+v", c.Loan)
	}
	if math.Abs(c.Treasury-(treasuryBefore-interest)) > 1e-6 {
		t.Errorf("treasury after interest = %v, want %v", c.Treasury, treasuryBefore-interest)
	}

	// При пустой казне проценты добавляются к долгу.
	c.Treasury = 0
	principalBefore := c.Loan.Principal
	e.processLoans(c)
	if c.Treasury != 0 || c.Loan.Principal <= principalBefore {
		t.Errorf("unpaid interest must capitalise: treasury=%v principal %v -> %v", c.Treasury, principalBefore, c.Loan.Principal)
	}

	// Частичное и полное досрочное погашение.
	c.Treasury = 1000
	principal := c.Loan.Principal
	if err := e.RepayLoan(id, 200); err != nil {
		t.Fatalf("RepayLoan partial: %v", err)
	}
	if c.Loan == nil || math.Abs(c.Loan.Principal-(principal-200)) > 1e-6 || math.Abs(c.Treasury-800) > 1e-6 {
		t.Errorf("after partial repay: loan=%+v treasury=%v", c.Loan, c.Treasury)
	}
	if err := e.RepayLoan(id, c.Loan.Principal+1000); err != nil {
		t.Fatalf("RepayLoan full: %v", err)
	}
	if c.Loan != nil || c.LoansRepaid != 1 {
		t.Errorf("loan must be closed: %+v repaid=%d", c.Loan, c.LoansRepaid)
	}
	if err := e.RepayLoan(id, 1); err == nil {
		t.Error("repay after closing must fail")
	}

	// В конце срока при нехватке казны кредит продлевается на кабальных условиях.
	c.Treasury = 0
	if err := e.TakeLoan(id, 300); err != nil {
		t.Fatalf("TakeLoan again: %v", err)
	}
	c.Treasury = 0
	c.Loan.DaysLeft = 1
	oldRate := c.Loan.DailyRate
	oldTerm := c.Loan.Term
	for _, st := range c.Estates {
		st.Loyalty = 50
	}
	e.processLoans(c)
	if c.Loan == nil || c.Loan.Restructured != 1 || c.LoanDefaults != 1 {
		t.Fatalf("loan must be restructured: %+v defaults=%d", c.Loan, c.LoanDefaults)
	}
	if c.Loan.DailyRate <= oldRate || c.Loan.DaysLeft < 60 || c.Loan.Term > oldTerm {
		t.Errorf("restructured loan terms wrong: %+v", c.Loan)
	}
	if st := e.estateState(c, "burghers"); st == nil || st.Loyalty >= 50 {
		t.Errorf("restructuring must upset burghers: %+v", st)
	}

	// При достаточной казне кредит в конце срока закрывается сам.
	c.Loan = nil
	c.LoansRepaid = 0
	c.LoansTaken = 0
	if err := e.TakeLoan(id, 200); err != nil {
		t.Fatalf("TakeLoan for autopay: %v", err)
	}
	c.Treasury = 1000
	c.Loan.DaysLeft = 1
	principal = c.Loan.Principal
	rate = c.Loan.DailyRate
	e.processLoans(c)
	if c.Loan != nil || c.LoansRepaid != 1 {
		t.Fatalf("loan must be auto-repaid at term: %+v repaid=%d", c.Loan, c.LoansRepaid)
	}
	want := 1000 - principal*rate - principal
	if math.Abs(c.Treasury-want) > 1e-6 {
		t.Errorf("treasury after auto-repay = %v, want %v", c.Treasury, want)
	}

	// Банковский устав снижает ставку.
	rateBefore := e.LoanDailyRate(c)
	c.Laws = []string{"law_bank_charter"}
	rateAfter := e.LoanDailyRate(c)
	if rateAfter >= rateBefore {
		t.Errorf("bank charter must lower rate: %v -> %v", rateBefore, rateAfter)
	}
}

func TestCouncilAndBankAchievements(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Achievements = nil
	c.CouncilApproved = 3
	c.LoansTaken = 1
	c.LoansRepaid = 1
	e.processAchievements(c)
	for _, ach := range []string{"councilor", "first_loan", "debt_free"} {
		if !containsString(c.Achievements, ach) {
			t.Errorf("achievement %q must unlock, got %v", ach, c.Achievements)
		}
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
}
