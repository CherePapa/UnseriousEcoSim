package main

import (
	"fmt"
	"math"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- Совет сословий (0.6) ----------

type CouncilEstateView struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Seats   int     `json:"seats"`
	Share   float64 `json:"share"`
	Loyalty float64 `json:"loyalty"`
	Stance  string  `json:"stance"`
}

type CouncilProposalView struct {
	ID           string  `json:"id"`
	EstateID     string  `json:"estateId"`
	EstateName   string  `json:"estateName"`
	Kind         string  `json:"kind"`
	KindTitle    string  `json:"kindTitle"`
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Effect       string  `json:"effect"`
	Location     string  `json:"location"`
	CostTreasury float64 `json:"costTreasury"`
	CostGoods    string  `json:"costGoods,omitempty"`
	Days         int     `json:"days,omitempty"`
	YesSeats     int     `json:"yesSeats"`
	NoSeats      int     `json:"noSeats"`
	SupportPct   int     `json:"supportPct"`
	Forecast     string  `json:"forecast"`
	Passes       bool    `json:"passes"`
	CanVote      bool    `json:"canVote"`
	Reason       string  `json:"reason,omitempty"`
}

type CouncilView struct {
	Seats           int                   `json:"seats"`
	YesThreshold    int                   `json:"yesThreshold"`
	Approved        int                   `json:"approved"`
	PetitionsPassed int                   `json:"petitionsPassed"`
	Mood            float64               `json:"mood"`
	Estates         []CouncilEstateView   `json:"estates"`
	Petitions       []CouncilProposalView `json:"petitions"`
	Hint            string                `json:"hint"`
}

func (a *App) councilView(player *simulation.Country) CouncilView {
	e := a.game.Engine
	cv := CouncilView{
		Seats:           simulation.CouncilSeatCount,
		YesThreshold:    int(simulation.CouncilPassSeats),
		Approved:        player.CouncilApproved,
		PetitionsPassed: player.CouncilPetitions,
		Mood:            e.CouncilLoyaltyMood(player),
		Petitions:       []CouncilProposalView{},
	}
	for _, s := range e.CouncilSeatsFor(player) {
		cv.Estates = append(cv.Estates, CouncilEstateView{
			ID: s.EstateID, Name: s.Name, Seats: s.Seats, Share: s.Share, Loyalty: s.Loyalty,
			Stance: simulation.CouncilEstateStance(s.Loyalty),
		})
	}
	// Петиции сословий: постройки, улучшения, городские здания и проекты.
	e.EnsureCouncilProposals(player)
	for _, p := range player.CouncilProposals {
		if p == nil {
			continue
		}
		vote := e.CouncilVoteForProposal(player, p)
		loc := "Вся страна"
		switch p.Kind {
		case simulation.CouncilProposalBuilding, simulation.CouncilProposalUpgrade:
			loc = fmt.Sprintf("Гекс (%d; %d)", p.Q, p.R)
		case simulation.CouncilProposalCityBuilding:
			if tile := e.World.TileAt(p.Q, p.R); tile != nil {
				loc = fmt.Sprintf("Город %s · гекс (%d; %d)", simulation.CityNameFor(player, tile), p.Q, p.R)
			}
		}
		forecast := "провалится"
		if vote.Passes {
			forecast = "примется"
		}
		pv := CouncilProposalView{
			ID: p.ID, EstateID: p.EstateID, EstateName: p.EstateName, Kind: p.Kind,
			KindTitle: simulation.CouncilProposalKindTitle(p.Kind),
			Title:     p.Title, Description: p.Description, Effect: p.Effect, Location: loc,
			CostTreasury: math.Round(p.CostTreasury*10) / 10,
			CostGoods:    formatCityGoods(p.CostGoods), Days: p.Days,
			YesSeats: vote.YesSeats, NoSeats: vote.NoSeats, SupportPct: vote.YesSeats, Forecast: forecast, Passes: vote.Passes,
		}
		if err := e.CouncilProposalExecutable(player, p); err == nil {
			pv.CanVote = true
		} else {
			pv.Reason = err.Error()
		}
		cv.Petitions = append(cv.Petitions, pv)
	}
	cv.Hint = "Совет из 100 мест голосует по каждой реформе и петиции: для принятия нужно 50 голосов «за». Сословие поддерживает закон или дело, которое сулит ему лояльность, и злится, если это бьёт по нему; мягкие налоги и праздники поднимают настроение совета, драконовские — портят. Закон «Сословное представительство» добавляет 6 голосов «за». Петиции сословий — это постройки, улучшения, городские здания и проекты вроде парада или ярмарки; одобренная петиция сразу оплачивается из казны и ресурсов, а отклонённую канцелярией заменяет новая."
	return cv
}

// ---------- Банк и кредиты (0.6) ----------

type LoanOfferView struct {
	Amount        float64 `json:"amount"`
	DailyInterest float64 `json:"dailyInterest"`
	TotalInterest float64 `json:"totalInterest"`
	TotalDue      float64 `json:"totalDue"`
	TermDays      int     `json:"termDays"`
	CanTake       bool    `json:"canTake"`
	Reason        string  `json:"reason,omitempty"`
}

type LoanView struct {
	Principal     float64 `json:"principal"`
	DailyRate     float64 `json:"dailyRate"` // доля в день
	DailyRatePct  float64 `json:"dailyRatePct"`
	DailyInterest float64 `json:"dailyInterest"`
	TotalDue      float64 `json:"totalDue"`
	DaysLeft      int     `json:"daysLeft"`
	Term          int     `json:"term"`
	Restructured  int     `json:"restructured"`
	CanRepay      bool    `json:"canRepay"`
	CanRepayFull  bool    `json:"canRepayFull"`
	MaxRepay      float64 `json:"maxRepay"`
}

type BankView struct {
	Treasury     float64         `json:"treasury"`
	DailyRate    float64         `json:"dailyRate"`
	DailyRatePct float64         `json:"dailyRatePct"`
	TermDays     int             `json:"termDays"`
	Offers       []LoanOfferView `json:"offers"`
	Loan         *LoanView       `json:"loan,omitempty"`
	Defaults     int             `json:"defaults"`
	LoansTaken   int             `json:"loansTaken"`
	LoansRepaid  int             `json:"loansRepaid"`
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func (a *App) bankView(player *simulation.Country) BankView {
	e := a.game.Engine
	rate := e.LoanDailyRate(player)
	bv := BankView{
		Treasury:     player.Treasury,
		DailyRate:    rate,
		DailyRatePct: math.Round(rate*10000) / 100, // проценты в день с двумя знаками
		TermDays:     simulation.LoanTermDays,
		Defaults:     player.LoanDefaults,
		LoansTaken:   player.LoansTaken,
		LoansRepaid:  player.LoansRepaid,
	}
	for _, amount := range simulation.LoanStandardAmounts {
		offer := LoanOfferView{
			Amount:        amount,
			DailyInterest: round2(amount * rate),
			TotalInterest: round2(amount * rate * float64(simulation.LoanTermDays)),
			TotalDue:      round2(amount + amount*rate*float64(simulation.LoanTermDays)),
			TermDays:      simulation.LoanTermDays,
			CanTake:       true,
		}
		if player.Loan != nil {
			offer.CanTake = false
			offer.Reason = "сначала погасите текущий кредит"
		}
		bv.Offers = append(bv.Offers, offer)
	}
	if player.Loan != nil {
		loan := player.Loan
		lv := &LoanView{
			Principal:     loan.Principal,
			DailyRate:     loan.DailyRate,
			DailyRatePct:  math.Round(loan.DailyRate*10000) / 100,
			DailyInterest: round2(loan.Principal * loan.DailyRate),
			TotalDue:      round2(simulation.LoanTotalDue(loan)),
			DaysLeft:      loan.DaysLeft,
			Term:          loan.Term,
			Restructured:  loan.Restructured,
		}
		if player.Treasury > 0 {
			lv.CanRepay = true
			lv.MaxRepay = round2(math.Min(player.Treasury, loan.Principal))
		}
		lv.CanRepayFull = player.Treasury+1e-9 >= loan.Principal
		bv.Loan = lv
	}
	return bv
}
