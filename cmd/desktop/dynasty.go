package main

import (
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// ---------- «Корона и кровь» (0.13): представления для интерфейса ----------

type DynastySummaryView struct {
	Dynasty       string `json:"dynasty,omitempty"`
	Legitimacy    int    `json:"legitimacy"`
	Prestige      int    `json:"prestige"`
	HeirName      string `json:"heirName,omitempty"`
	HeirStatus    string `json:"heirStatus,omitempty"`
	HeirAdult     bool   `json:"heirAdult,omitempty"`
	RegencyName   string `json:"regencyName,omitempty"`
	RegencyDays   int    `json:"regencyDays,omitempty"`
	Election      bool   `json:"election,omitempty"`
	PlotRisk      int    `json:"plotRisk,omitempty"`
	Pretenders    int    `json:"pretenders,omitempty"`
	Unions        int    `json:"unions,omitempty"`
	RulerName     string `json:"rulerName,omitempty"`
	RulerAge      int    `json:"rulerAge,omitempty"`
	RulerChanges  int    `json:"rulerChanges,omitempty"`
	PrestigeTitle string `json:"prestigeTitle,omitempty"`
}

type UpbringingView struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	Cost            float64 `json:"cost"`
	ClaimBonus      int     `json:"claimBonus"`
	LegitimacyBonus int     `json:"legitimacyBonus"`
}

type HeirView struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Age               int    `json:"age"`
	Adult             bool   `json:"adult"`
	Status            string `json:"status"`
	Upbringing        string `json:"upbringing,omitempty"`
	UpbringingTitle   string `json:"upbringingTitle,omitempty"`
	Quirk             string `json:"quirk,omitempty"`
	QuirkTitle        string `json:"quirkTitle,omitempty"`
	Claim             int    `json:"claim"`
	Loyalty           int    `json:"loyalty"`
	Legitimacy        int    `json:"legitimacy"`
	Designated        bool   `json:"designated"`
	Married           bool   `json:"married"`
	Spouse            string `json:"spouse,omitempty"`
	SpouseHouse       string `json:"spouseHouse,omitempty"`
	SpouseCountry     string `json:"spouseCountry,omitempty"`
	SpouseCountryName string `json:"spouseCountryName,omitempty"`
	Dynasty           string `json:"dynasty,omitempty"`
	SpouseLine        string `json:"spouseLine,omitempty"`
}

type RegencyView struct {
	RegentName      string `json:"regentName"`
	RegentRole      string `json:"regentRole,omitempty"`
	RegentRoleTitle string `json:"regentRoleTitle"`
	DaysLeft        int    `json:"daysLeft"`
	UsurpRisk       int    `json:"usurpRisk"`
	Loyalty         int    `json:"loyalty"`
	RiskLabel       string `json:"riskLabel"`
}

type ElectionCandidateView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Age        int    `json:"age"`
	Adult      bool   `json:"adult"`
	Claim      int    `json:"claim"`
	Loyalty    int    `json:"loyalty"`
	Legitimacy int    `json:"legitimacy"`
	Upbringing string `json:"upbringingTitle,omitempty"`
	QuirkTitle string `json:"quirkTitle,omitempty"`
	Designated bool   `json:"designated"`
	Status     string `json:"status"`
}

type ElectionView struct {
	DaysLeft   int                     `json:"daysLeft"`
	Candidates []ElectionCandidateView `json:"candidates"`
}

type PretenderView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	House       string `json:"house,omitempty"`
	Origin      string `json:"origin"`
	OriginTitle string `json:"originTitle"`
	Claim       int    `json:"claim"`
	Plot        int    `json:"plot"`
	Support     int    `json:"support"`
	PlotReady   bool   `json:"plotReady"`
	DaysToCoup  int    `json:"daysToCoup,omitempty"`
	SponsorName string `json:"sponsorName,omitempty"`
}

type DynastyUnionView struct {
	ID              string  `json:"id"`
	SeniorID        string  `json:"seniorId"`
	SeniorName      string  `json:"seniorName"`
	JuniorID        string  `json:"juniorId"`
	JuniorName      string  `json:"juniorName"`
	OtherID         string  `json:"otherId"`
	OtherName       string  `json:"otherName"`
	IsSenior        bool    `json:"isSenior"`
	Since           int     `json:"since"`
	Integration     int     `json:"integration"`
	IntegrationDays int     `json:"integrationDays"`
	Tribute         float64 `json:"tribute"`
	Ready           bool    `json:"ready"`
	CanAnnex        bool    `json:"canAnnex"`
	AnnexReason     string  `json:"annexReason,omitempty"`
}

type DynastyClaimView struct {
	OtherID   string `json:"otherId"`
	OtherName string `json:"otherName"`
	Direction string `json:"direction"` // "our" | "their"
	Since     int    `json:"since"`
	WarScore  int    `json:"warScore"`
	Needed    int    `json:"needed"`
}

type RegentRoleView struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Name      string `json:"name,omitempty"`
	Available bool   `json:"available"`
}

type DynastyView struct {
	RulerName          string  `json:"rulerName"`
	RulerTitle         string  `json:"rulerTitle"`
	RulerQuirk         string  `json:"rulerQuirk"`
	RulerQuirkDesc     string  `json:"rulerQuirkDesc"`
	RulerAge           int     `json:"rulerAge"`
	RulerReignDays     int     `json:"rulerReignDays"`
	Dynasty            string  `json:"dynasty"`
	Legitimacy         int     `json:"legitimacy"`
	Prestige           int     `json:"prestige"`
	PrestigeTitle      string  `json:"prestigeTitle"`
	Government         string  `json:"government"`
	GovernmentID       string  `json:"governmentId"`
	IsElective         bool    `json:"isElective"`
	IsMonarchy         bool    `json:"isMonarchy"`
	Treasury           float64 `json:"treasury"`
	AdultAge           int     `json:"adultAge"`
	PlotTrigger        int     `json:"plotTrigger"`
	PlotDaysToCoup     int     `json:"plotDaysToCoup"`
	CoronationCooldown int     `json:"coronationCooldown"`
	CoronationCost     float64 `json:"coronationCost"`
	CanCoronation      bool    `json:"canCoronation"`
	CoronationReason   string  `json:"coronationReason,omitempty"`
	CanAbdicate        bool    `json:"canAbdicate"`
	AbdicateReason     string  `json:"abdicateReason,omitempty"`

	Heirs       []HeirView         `json:"heirs"`
	Upbringings []UpbringingView   `json:"upbringings"`
	Regency     *RegencyView       `json:"regency,omitempty"`
	Election    *ElectionView      `json:"election,omitempty"`
	Pretenders  []PretenderView    `json:"pretenders"`
	Unions      []DynastyUnionView `json:"unions"`
	Claims      []DynastyClaimView `json:"claims"`
	RegentRoles []RegentRoleView   `json:"regentRoles"`

	// Стоимости действий (для подписей и блокировки кнопок).
	ExposeCost       float64 `json:"exposeCost"`
	BuyPretenderCost float64 `json:"buyPretenderCost"`
	TonsureCost      float64 `json:"tonsureCost"`
	ExileCost        float64 `json:"exileCost"`
	ChangeRegentCost float64 `json:"changeRegentCost"`
	MarryNobleCost   float64 `json:"marryNobleCost"`
	MarryForeignCost float64 `json:"marryForeignCost"`
	UnionCost        float64 `json:"unionCost"`
	ClaimCost        float64 `json:"claimCost"`

	RulerChanges      int `json:"rulerChanges"`
	RegenciesSurvived int `json:"regenciesSurvived"`
	PlotsFoiled       int `json:"plotsFoiled"`
	HeirsEducated     int `json:"heirsEducated"`
	UnionsFormed      int `json:"unionsFormed"`
	AnnexedUnions     int `json:"annexedUnions"`
	Usurpations       int `json:"usurpations"`
}

func prestigeTitle(v int) string {
	switch {
	case v >= 85:
		return "Легендарный дом"
	case v >= 70:
		return "Великий дом"
	case v >= 50:
		return "Почтенный дом"
	case v >= 30:
		return "Крепкий дом"
	default:
		return "Скромный дом"
	}
}

func regencyRiskLabel(v int) string {
	switch {
	case v >= 80:
		return "Регент уже примеряет корону"
	case v >= 55:
		return "При дворе шёпот и странные взгляды"
	case v >= 30:
		return "Регент посматривает на трон"
	default:
		return "Регент пока верен присяге"
	}
}

func (a *App) dynastySummaryLocked(player *simulation.Country) DynastySummaryView {
	if player == nil || !player.DynastyReady || player.Ruler == nil {
		return DynastySummaryView{}
	}
	e := a.game.Engine
	sum := DynastySummaryView{
		Dynasty:       simulation.RulerDynasty(player.Ruler),
		Legitimacy:    player.Ruler.LegitimacyValue(),
		Prestige:      player.DynastyPrestige,
		PrestigeTitle: prestigeTitle(player.DynastyPrestige),
		RulerName:     player.Ruler.Name,
		RulerAge:      player.Ruler.Age,
		RulerChanges:  player.RulerChanges,
	}
	if h := designatedHeirForView(player); h != nil {
		sum.HeirName = h.Name
		sum.HeirStatus = simulation.HeirStatusLabel(h)
		sum.HeirAdult = h.IsAdult()
	} else if len(player.Heirs) > 0 {
		h := player.Heirs[0]
		if h != nil {
			sum.HeirName = h.Name
			sum.HeirStatus = simulation.HeirStatusLabel(h)
			sum.HeirAdult = h.IsAdult()
		}
	}
	if player.Regency != nil {
		sum.RegencyName = player.Regency.RegentName
		sum.RegencyDays = player.Regency.DaysLeft
	}
	if player.Election != nil {
		sum.Election = true
	}
	for _, p := range simulation.ActivePretenders(player) {
		sum.Pretenders++
		if p.Plot > sum.PlotRisk {
			sum.PlotRisk = p.Plot
		}
	}
	if e.UnionOf(player.ID) != nil {
		sum.Unions = 1
	}
	return sum
}

func designatedHeirForView(c *simulation.Country) *simulation.Heir {
	if c == nil {
		return nil
	}
	for _, h := range c.Heirs {
		if h != nil && h.Designated {
			return h
		}
	}
	return nil
}

func heirViewFor(e *simulation.Engine, h *simulation.Heir) HeirView {
	hv := HeirView{
		ID: h.ID, Name: h.Name, Age: h.Age, Adult: h.IsAdult(),
		Status: simulation.HeirStatusLabel(h), Upbringing: h.Upbringing,
		Quirk: h.Quirk, Claim: h.Claim, Loyalty: h.Loyalty, Legitimacy: h.Legitimacy,
		Designated: h.Designated, Married: h.Married, Spouse: h.Spouse, SpouseHouse: h.SpouseHouse,
		SpouseCountry: h.SpouseCountry, Dynasty: h.Dynasty,
	}
	if up, ok := simulation.LookupUpbringing(h.Upbringing); ok {
		hv.UpbringingTitle = up.Title
	}
	if q, ok := simulation.LookupQuirk(h.Quirk); ok {
		hv.QuirkTitle = q.Title
	}
	if h.SpouseCountry != "" {
		hv.SpouseCountryName = countryName(e, h.SpouseCountry)
	}
	if h.Married {
		hv.SpouseLine = "В браке"
		if h.Spouse != "" {
			hv.SpouseLine = "В браке: " + h.Spouse
			if h.SpouseHouse != "" {
				hv.SpouseLine += " (дом " + h.SpouseHouse + ")"
			}
			if hv.SpouseCountryName != "" {
				hv.SpouseLine += " · " + hv.SpouseCountryName
			}
		}
	}
	return hv
}

func (a *App) dynastyViewLocked(player *simulation.Country) DynastyView {
	e := a.game.Engine
	e.EnsureDynasty(player)
	dv := DynastyView{
		Dynasty:            simulation.RulerDynasty(player.Ruler),
		Legitimacy:         player.Ruler.LegitimacyValue(),
		Prestige:           player.DynastyPrestige,
		PrestigeTitle:      prestigeTitle(player.DynastyPrestige),
		GovernmentID:       player.Government,
		IsElective:         player.Government == simulation.ElectiveMonarchyID,
		IsMonarchy:         player.Government == "monarchy" || player.Government == "theocracy" || player.Government == simulation.ElectiveMonarchyID,
		Treasury:           player.Treasury,
		AdultAge:           simulation.HeirAdultAge,
		PlotTrigger:        simulation.PlotTrigger,
		PlotDaysToCoup:     simulation.PlotDaysToCoup,
		CoronationCooldown: player.CoronationCooldown,
		CoronationCost:     simulation.CoronationCost,
		ExposeCost:         simulation.ExposePlotCost,
		BuyPretenderCost:   simulation.BuyPretenderCost,
		TonsureCost:        simulation.TonsureCost,
		ExileCost:          simulation.ExileCost,
		ChangeRegentCost:   simulation.ChangeRegentCost,
		MarryNobleCost:     simulation.HeirMarriageNobleCost,
		MarryForeignCost:   simulation.HeirMarriageForeignCost,
		UnionCost:          simulation.UnionCost,
		ClaimCost:          simulation.ClaimThroneCost,
		Heirs:              []HeirView{},
		Upbringings:        []UpbringingView{},
		Pretenders:         []PretenderView{},
		Unions:             []DynastyUnionView{},
		Claims:             []DynastyClaimView{},
		RegentRoles:        []RegentRoleView{},
		RulerName:          player.Ruler.Name,
		RulerTitle:         simulation.RulerTitle(player.Ruler),
		RulerQuirk:         player.Ruler.Quirk,
		RulerAge:           player.Ruler.Age,
		RulerReignDays:     player.Ruler.ReignDays,
		RulerChanges:       player.RulerChanges,
		RegenciesSurvived:  player.RegenciesSurvived,
		PlotsFoiled:        player.PlotsFoiled,
		HeirsEducated:      player.HeirsEducated,
		UnionsFormed:       player.UnionsFormed,
		AnnexedUnions:      player.AnnexedUnions,
		Usurpations:        player.Usurpations,
	}
	if gov, ok := simulation.LookupGovernment(player.Government); ok {
		dv.Government = gov.Name
	} else {
		dv.Government = "Племенной строй"
	}
	if q, ok := simulation.LookupQuirk(player.Ruler.Quirk); ok {
		dv.RulerQuirk = q.Title
		dv.RulerQuirkDesc = q.Description
	}
	// Коронация.
	if player.Regency != nil {
		dv.CoronationReason = "пока идёт регентство, короновать некого"
	} else if player.CoronationCooldown > 0 {
		dv.CoronationReason = fmt.Sprintf("следующая коронация через %d дн.", player.CoronationCooldown)
	} else if player.Treasury+1e-9 < simulation.CoronationCost {
		dv.CoronationReason = fmt.Sprintf("нужно %.0f казны", simulation.CoronationCost)
	} else {
		dv.CanCoronation = true
	}
	// Отречение.
	adultHeir := false
	for _, h := range player.Heirs {
		if h != nil && h.IsAdult() {
			adultHeir = true
			break
		}
	}
	switch {
	case player.Regency != nil:
		dv.AbdicateReason = "идёт регентство"
	case player.Election != nil:
		dv.AbdicateReason = "сначала завершите выборы"
	case !adultHeir:
		dv.AbdicateReason = "нет совершеннолетнего наследника"
	default:
		dv.CanAbdicate = true
	}
	for _, h := range player.Heirs {
		if h != nil {
			dv.Heirs = append(dv.Heirs, heirViewFor(e, h))
		}
	}
	for _, up := range simulation.Upbringings() {
		dv.Upbringings = append(dv.Upbringings, UpbringingView{
			ID: up.ID, Title: up.Title, Description: up.Description, Cost: up.Cost,
			ClaimBonus: up.ClaimBonus, LegitimacyBonus: up.LegitimacyBonus,
		})
	}
	if player.Regency != nil {
		reg := player.Regency
		dv.Regency = &RegencyView{
			RegentName: reg.RegentName, RegentRole: reg.RegentRole,
			RegentRoleTitle: simulation.RegentRoleTitle(reg.RegentRole),
			DaysLeft:        reg.DaysLeft, UsurpRisk: reg.UsurpRisk, Loyalty: reg.Loyalty,
			RiskLabel: regencyRiskLabel(reg.UsurpRisk),
		}
		for _, slot := range simulation.CourtSlots() {
			role := RegentRoleView{ID: slot.ID, Title: slot.Title}
			if ct := e.CourtierInSlot(player, slot.ID); ct != nil {
				role.Name = ct.Name
				role.Available = true
			}
			dv.RegentRoles = append(dv.RegentRoles, role)
		}
		dv.RegentRoles = append(dv.RegentRoles, RegentRoleView{ID: "noble", Title: "Новый знатный регент", Name: "Кандидат от знати", Available: true})
	}
	if player.Election != nil {
		el := &ElectionView{DaysLeft: player.Election.DaysLeft, Candidates: []ElectionCandidateView{}}
		for _, id := range player.Election.Candidates {
			if h := simulation.HeirByID(player, id); h != nil {
				hv := heirViewFor(e, h)
				el.Candidates = append(el.Candidates, ElectionCandidateView{
					ID: h.ID, Name: h.Name, Age: h.Age, Adult: h.IsAdult(), Claim: h.Claim,
					Loyalty: h.Loyalty, Legitimacy: h.Legitimacy, Designated: h.Designated,
					Upbringing: hv.UpbringingTitle, QuirkTitle: hv.QuirkTitle, Status: hv.Status,
				})
			}
		}
		dv.Election = el
	}
	for _, p := range simulation.ActivePretenders(player) {
		pv := PretenderView{
			ID: p.ID, Name: p.Name, House: p.House, Origin: p.Origin,
			OriginTitle: simulation.PretenderOriginTitle(p.Origin),
			Claim:       p.Claim, Plot: p.Plot, Support: p.Support,
			PlotReady: p.Plot >= simulation.PlotTrigger,
		}
		if p.CountryID != "" {
			pv.SponsorName = countryName(e, p.CountryID)
		}
		if pv.PlotReady {
			days := simulation.PlotDaysToCoup - p.DaysHigh
			if days < 0 {
				days = 0
			}
			pv.DaysToCoup = days
		}
		dv.Pretenders = append(dv.Pretenders, pv)
	}
	for _, u := range e.Unions {
		if u == nil || (u.SeniorID != player.ID && u.JuniorID != player.ID) {
			continue
		}
		uv := DynastyUnionView{
			ID: u.ID, SeniorID: u.SeniorID, SeniorName: countryName(e, u.SeniorID),
			JuniorID: u.JuniorID, JuniorName: countryName(e, u.JuniorID),
			Since: u.Since, Integration: u.Integration, IntegrationDays: simulation.UnionIntegrationDays,
			Tribute:  simulation.UnionTributeDaily(e.Countries[u.JuniorID].GDP),
			Ready:    u.Integration >= simulation.UnionIntegrationDays,
			IsSenior: u.SeniorID == player.ID,
		}
		if uv.IsSenior {
			uv.OtherID, uv.OtherName = u.JuniorID, uv.JuniorName
			if err := e.CanAnnexUnion(player.ID, u.JuniorID); err == nil {
				uv.CanAnnex = true
			} else {
				uv.AnnexReason = err.Error()
			}
		} else {
			uv.OtherID, uv.OtherName = u.SeniorID, uv.SeniorName
		}
		dv.Unions = append(dv.Unions, uv)
	}
	for _, cl := range e.ThroneClaims {
		if cl == nil || (cl.Claimant != player.ID && cl.Target != player.ID) {
			continue
		}
		cv := DynastyClaimView{Since: cl.Since, Needed: simulation.ClaimWarScoreNeeded}
		if cl.Claimant == player.ID {
			cv.Direction = "our"
			cv.OtherID, cv.OtherName = cl.Target, countryName(e, cl.Target)
		} else {
			cv.Direction = "their"
			cv.OtherID, cv.OtherName = cl.Claimant, countryName(e, cl.Claimant)
		}
		if e.IsAtWar(cl.Claimant, cl.Target) {
			cv.WarScore = e.WarScoreFor(player.ID, cv.OtherID)
		}
		dv.Claims = append(dv.Claims, cv)
	}
	return dv
}

// GetDynasty возвращает данные окна «Корона и кровь».
func (a *App) GetDynasty() DynastyView {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.screen != "game" {
		return DynastyView{}
	}
	player := a.game.Engine.Countries[a.playerID]
	if player == nil {
		return DynastyView{}
	}
	return a.dynastyViewLocked(player)
}

// DynastyAction выполняет действие из окна «Корона и кровь».
func (a *App) DynastyAction(kind, target, choice string) CommandResult {
	a.mu.Lock()
	if a.screen != "game" {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Нет активной игры"}
	}
	e := a.game.Engine
	pid := a.playerID
	if e.Countries[pid] == nil {
		a.mu.Unlock()
		return CommandResult{OK: false, Message: "! Страна игрока не найдена"}
	}
	kind = strings.TrimSpace(kind)
	var err error
	okMsg := "Двор в восторге"
	refreshWorld := false
	switch kind {
	case "educate":
		err = e.EducateHeir(pid, target, choice)
		okMsg = "Наследник получил воспитание"
	case "designate":
		err = e.DesignateHeir(pid, target)
		okMsg = "Наследник назначен"
	case "marry_noble":
		err = e.MarryHeir(pid, target, "noble")
		okMsg = "Свадьба со знатью сыграна"
	case "marry_foreign":
		err = e.MarryHeir(pid, target, "foreign")
		okMsg = "Династический брак заключён"
	case "coronation":
		err = e.HoldCoronation(pid)
		okMsg = "Коронация и пир прошли с блеском"
	case "expose":
		err = e.ExposePlot(pid, target)
		okMsg = "Заговор раскрыт"
	case "buy_pretender":
		err = e.BuyPretender(pid, target)
		okMsg = "Претендент куплен с потрохами и поместьем"
	case "tonsure":
		err = e.TonsurePretender(pid, target)
		okMsg = "Претендент пострижен в монахи"
	case "exile":
		err = e.ExilePretender(pid, target)
		okMsg = "Претендент сослан в дальние губернии"
	case "execute":
		err = e.ExecutePretender(pid, target)
		okMsg = "Приговор приведён в исполнение. Придворные притихли"
	case "abdicate":
		err = e.Abdicate(pid)
		okMsg = "Корона передана наследнику"
	case "elect":
		err = e.ElectHeir(pid, target)
		okMsg = "Совет знати избрал нового государя"
	case "change_regent":
		err = e.ChangeRegent(pid, choice)
		okMsg = "Регент сменён"
	case "offer_union":
		err = e.OfferUnion(pid, target)
		okMsg = "Личная уния заключена"
	case "annex_union":
		err = e.AnnexUnion(pid, target)
		okMsg = "Младшая корона мирно вошла в состав вашей державы"
		refreshWorld = true
	case "press_claim":
		err = e.PressClaim(pid, target)
		okMsg = "Права на корону предъявлены — война за наследство началась"
	case "dissolve_union":
		err = e.DissolveUnion(pid, target)
		okMsg = "Личная уния расторгнута"
	default:
		err = fmt.Errorf("неизвестное действие двора: %s", kind)
	}
	if err != nil {
		res := a.resultLocked(err, "")
		st := a.stateLocked()
		a.mu.Unlock()
		a.emitState(st)
		return res
	}
	if refreshWorld {
		a.worldSeq++
	}
	res := a.resultLocked(nil, okMsg)
	st := a.stateLocked()
	a.mu.Unlock()
	a.emitState(st)
	return res
}
