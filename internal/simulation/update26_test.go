package simulation

import (
	"math"
	"strings"
	"testing"
)

func newEarlyModernEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsureStoneAges()
	e.EnsureBronzeAges()
	e.EnsureAntiquityAges()
	e.EnsureMedievalAges()
	e.EnsureEarlyModernAges()
	c := e.Countries[e.PlayerCountry]
	c.Era = EraEarlyModern
	e.EnsureEarlyModernAge(c)
	return e, e.PlayerCountry, c
}

func earlyModernGrant(c *Country) {
	c.Treasury = 5000
	for _, good := range []string{"wheat", "wood", "tools", "wool", "pottery", "stone", "iron", "paper", "glass", "gunpowder", "cloth", "tea", "salt", "wine"} {
		addResource(c, good, 800)
	}
}

func TestEarlyModernInitPathStageAndGate(t *testing.T) {
	e, pid, c := newEarlyModernEngine(t)
	if !c.EarlyModernReady || c.Era != EraEarlyModern || c.EarlyModernStage != 0 {
		t.Fatalf("early modern layer not initialized: ready=%v era=%v stage=%d", c.EarlyModernReady, c.Era, c.EarlyModernStage)
	}
	if c.EarlyModernPath != "" {
		t.Errorf("player must choose path themselves, got %q", c.EarlyModernPath)
	}
	var aiID string
	for _, id := range e.CountryIDs() {
		if id != pid {
			aiID = id
			break
		}
	}
	ai := e.Countries[aiID]
	ai.Era = EraEarlyModern
	e.EnsureEarlyModernAge(ai)
	if ai.EarlyModernPath == "" {
		t.Error("AI country in Early Modern must get a development path automatically")
	}
	if len(EarlyModernPaths()) != 4 || len(EarlyModernInstitutions()) != 8 || len(HeresyStances()) != 3 {
		t.Errorf("early modern catalog sizes wrong: paths=%d institutions=%d stances=%d",
			len(EarlyModernPaths()), len(EarlyModernInstitutions()), len(HeresyStances()))
	}

	// Первый выбор пути бесплатный, смена — 80 казны и 10 смеха.
	c.Treasury, c.LaughPoints = 500, 100
	if err := e.ChooseEarlyModernPath(pid, "mercantilism"); err != nil {
		t.Fatalf("ChooseEarlyModernPath first: %v", err)
	}
	if c.EarlyModernPath != "mercantilism" || EarlyModernPathTitle(c.EarlyModernPath) != "Меркантилизм" {
		t.Errorf("path not applied: %q", c.EarlyModernPath)
	}
	if err := e.ChooseEarlyModernPath(pid, "mercantilism"); err == nil {
		t.Error("same path must fail")
	}
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseEarlyModernPath(pid, "absolutism"); err != nil {
		t.Fatalf("ChooseEarlyModernPath change: %v", err)
	}
	if c.Treasury != treasuryBefore-EarlyModernPathChangeCost {
		t.Errorf("path change treasury = %v, want %v", c.Treasury, treasuryBefore-EarlyModernPathChangeCost)
	}
	if c.LaughPoints < laughBefore-EarlyModernPathChangeLaugh {
		t.Errorf("path change must spend laugh")
	}
	if mods := e.CountryModifiers(c); mods.ArmyMult < 0.05 || mods.Production["wheat"] < 0.05 {
		t.Errorf("absolutism path must add ArmyMult and wheat, got %+v", mods)
	}

	// Индустриальная эра закрыта до стадии «Просвещённый век».
	c.Techs = append(c.Techs, "wheel", "writing", "printing_press")
	c.Mutations = append(c.Mutations, "iron_lungs")
	steam := mustTech(t, "steam_engine")
	if reason := e.EarlyModernResearchBlocked(c, steam); reason == "" {
		t.Fatal("industrial era must be blocked before early modern stage 3")
	}
	if err := e.SetResearch(pid, "steam_engine"); err == nil {
		t.Fatal("SetResearch steam_engine must fail before stage 3")
	}
	for _, tech := range e.AvailableTechs(pid) {
		if tech.ID == "steam_engine" {
			t.Error("steam_engine must not be available before stage 3")
		}
	}
	c.EarlyModernPoints += 400
	e.processEarlyModernAge(c)
	if c.EarlyModernStage != 1 {
		t.Fatalf("stage after one day = %d, want 1", c.EarlyModernStage)
	}
	for i := 0; i < 5 && c.EarlyModernStage < 3; i++ {
		e.Time++
		e.processEarlyModernAge(c)
	}
	if c.EarlyModernStage != 3 {
		t.Fatalf("stage after days = %d, want 3", c.EarlyModernStage)
	}
	if reason := e.EarlyModernResearchBlocked(c, steam); reason != "" {
		t.Errorf("industrial era must unlock at stage 3: %s", reason)
	}
	if err := e.SetResearch(pid, "steam_engine"); err != nil {
		t.Fatalf("SetResearch steam_engine at stage 3: %v", err)
	}
	plain := newTestEngine(t)
	pc := plain.Countries[firstID(plain)]
	pc.Techs = []string{"wheel", "writing", "printing_press"}
	pc.Mutations = []string{"iron_lungs"}
	if plain.EarlyModernResearchBlocked(pc, steam) != "" {
		t.Error("legacy engine without EarlyModernReady must not be gated")
	}
}

func TestEarlyModernInstitutionsLoanAndExpedition(t *testing.T) {
	e, pid, c := newEarlyModernEngine(t)
	earlyModernGrant(c)

	// «Научный метод» снижает цену институтов на 15%.
	def, _ := LookupEarlyModernInstitution("stock_exchange")
	baseCost, _ := EarlyModernInstitutionCost(c, def)
	c.Techs = append(c.Techs, "scientific_method")
	discountCost, _ := EarlyModernInstitutionCost(c, def)
	if discountCost >= baseCost || math.Abs(discountCost-100*0.85) > 1e-6 {
		t.Errorf("scientific method discount wrong: %v -> %v", baseCost, discountCost)
	}

	// Восемь институтов.
	for i, inst := range EarlyModernInstitutions() {
		if err := e.CanCommissionInstitution(c, inst.ID); err != nil {
			t.Fatalf("CanCommissionInstitution %s: %v", inst.ID, err)
		}
		if err := e.CommissionInstitution(pid, inst.ID); err != nil {
			t.Fatalf("CommissionInstitution #%d %s: %v", i+1, inst.ID, err)
		}
	}
	if len(c.EarlyModernInstitutions) != 8 || c.EarlyModernPoints < 8*EarlyModernInstitutionPoints {
		t.Errorf("institutions not created: %d points=%d", len(c.EarlyModernInstitutions), c.EarlyModernPoints)
	}
	if err := e.CommissionInstitution(pid, "stock_exchange"); err == nil {
		t.Error("duplicate institution must fail")
	}
	if mods := e.CountryModifiers(c); mods.ResearchMult < 0.15 || mods.TradeMult < 0.15 || mods.ArmyMult < 0.05 {
		t.Errorf("institutions must add modifiers, got %+v", mods)
	}

	// Королевский заём: казна растёт, кулдаун и счётчики работают.
	if err := e.ChooseEarlyModernPath(pid, "mercantilism"); err != nil {
		t.Fatalf("ChooseEarlyModernPath: %v", err)
	}
	treasuryBefore := c.Treasury
	if err := e.TakeRoyalLoan(pid); err != nil {
		t.Fatalf("TakeRoyalLoan: %v", err)
	}
	if got, want := c.Treasury, treasuryBefore+EarlyModernLoanBase; math.Abs(got-want) > 1e-6 {
		t.Errorf("loan treasury = %v, want %v", got, want)
	}
	if c.EarlyModernLoanCooldown != EarlyModernLoanCooldownDays || c.EarlyModernLoans != 1 {
		t.Errorf("loan state wrong: cooldown=%d loans=%d", c.EarlyModernLoanCooldown, c.EarlyModernLoans)
	}
	if err := e.TakeRoyalLoan(pid); err == nil {
		t.Error("second loan during cooldown must fail")
	}

	// Абсолютизм даёт больший заём.
	e2, pid2, c2 := newEarlyModernEngine(t)
	earlyModernGrant(c2)
	if err := e2.ChooseEarlyModernPath(pid2, "absolutism"); err != nil {
		t.Fatalf("absolutism path: %v", err)
	}
	before2 := c2.Treasury
	if err := e2.TakeRoyalLoan(pid2); err != nil {
		t.Fatalf("TakeRoyalLoan absolutism: %v", err)
	}
	if got, want := c2.Treasury, before2+EarlyModernLoanBase+EarlyModernLoanAbsolutism; math.Abs(got-want) > 1e-6 {
		t.Errorf("absolutism loan = %v, want %v", got, want)
	}

	// Экспедиция: успех и провал (на свежих движках).
	for _, wantSuccess := range []bool{true, false} {
		fe, fpid, fc := newEarlyModernEngine(t)
		earlyModernGrant(fc)
		if err := fe.ChooseEarlyModernPath(fpid, "mercantilism"); err != nil {
			t.Fatalf("ChooseEarlyModernPath mercantilism: %v", err)
		}
		if err := fe.CanStartEarlyModernExpedition(fc); err != nil {
			t.Fatalf("CanStartEarlyModernExpedition: %v", err)
		}
		success := EarlyModernExpeditionSuccess(fe, fc)
		if success < 15 || success > 95 {
			t.Errorf("expedition success out of range: %d", success)
		}
		treasuryBefore := fc.Treasury
		if err := fe.StartEarlyModernExpedition(fpid); err != nil {
			t.Fatalf("StartEarlyModernExpedition: %v", err)
		}
		if fc.EarlyModernExpedition == nil || fc.EarlyModernExpedition.DaysLeft <= 0 {
			t.Fatalf("active expedition missing: %+v", fc.EarlyModernExpedition)
		}
		if err := fe.StartEarlyModernExpedition(fpid); err == nil {
			t.Error("second expedition while active must fail")
		}
		if wantSuccess {
			fc.EarlyModernExpedition.Success = 100
		} else {
			fc.EarlyModernExpedition.Success = 0
		}
		for i := 0; i < 20 && fc.EarlyModernExpedition != nil; i++ {
			fe.Time++
			fe.processEarlyModernAge(fc)
		}
		if fc.EarlyModernExpedition != nil {
			t.Fatalf("expedition did not resolve: %+v", fc.EarlyModernExpedition)
		}
		if wantSuccess {
			if fc.EarlyModernExpeditionsDone != 1 || fc.EarlyModernExpeditionsFailed != 0 {
				t.Errorf("successful expedition counts wrong: %d/%d", fc.EarlyModernExpeditionsDone, fc.EarlyModernExpeditionsFailed)
			}
			if got, want := fc.Treasury, treasuryBefore-EarlyModernExpeditionCost+160; math.Abs(got-want) > 1e-6 {
				t.Errorf("successful expedition treasury = %v, want %v", got, want)
			}
			if resourceQuantity(fc, "tea") < 825 || resourceQuantity(fc, "salt") < 825 {
				t.Errorf("expedition must bring colonial goods: tea=%v salt=%v", resourceQuantity(fc, "tea"), resourceQuantity(fc, "salt"))
			}
		} else if fc.EarlyModernExpeditionsFailed != 1 || fc.EarlyModernExpeditionsDone != 0 {
			t.Errorf("failed expedition counts wrong: %d/%d", fc.EarlyModernExpeditionsDone, fc.EarlyModernExpeditionsFailed)
		}
	}
}

func TestEarlyModernHeresyStances(t *testing.T) {
	e, pid, c := newEarlyModernEngine(t)
	earlyModernGrant(c)
	c.LaughPoints = 100
	c.Heresy = 10

	// Возглавить ересь при ереси 10 нельзя.
	if err := e.CanChooseHeresyStance(c, "lead"); err == nil || !strings.Contains(err.Error(), "не ниже 30") {
		t.Errorf("lead stance must require heresy >= 30, got %v", err)
	}
	// Первая стойкость бесплатна.
	modsBase := e.CountryModifiers(c)
	treasuryBefore := c.Treasury
	if err := e.ChooseHeresyStance(pid, "tolerate"); err != nil {
		t.Fatalf("ChooseHeresyStance tolerate: %v", err)
	}
	if c.HeresyStance != "tolerate" || HeresyStanceTitle(c.HeresyStance) != "Веротерпимость" {
		t.Errorf("stance not applied: %q", c.HeresyStance)
	}
	if c.Treasury != treasuryBefore {
		t.Errorf("first stance must be free: treasury %v -> %v", treasuryBefore, c.Treasury)
	}
	modsTol := e.CountryModifiers(c)
	if modsTol.ResearchMult-modsBase.ResearchMult < 0.03-1e-9 || modsTol.TradeMult-modsBase.TradeMult < 0.02-1e-9 {
		t.Errorf("tolerance must add research/trade: base=%+v tol=%+v", modsBase, modsTol)
	}
	if err := e.ChooseHeresyStance(pid, "tolerate"); err == nil {
		t.Error("same stance must fail")
	}

	// Смена стойкости стоит 60 казны и 8 смеха; «Костёр инквизиции» выжигает ересь.
	c.Heresy = 80
	treasuryBefore, laughBefore := c.Treasury, c.LaughPoints
	if err := e.ChooseHeresyStance(pid, "suppress"); err != nil {
		t.Fatalf("ChooseHeresyStance suppress: %v", err)
	}
	if got, want := c.Treasury, treasuryBefore-EarlyModernHeresyCost; math.Abs(got-want) > 1e-6 {
		t.Errorf("stance change treasury = %v, want %v", got, want)
	}
	if c.LaughPoints < laughBefore-EarlyModernHeresyLaugh {
		t.Errorf("stance change must spend laugh")
	}
	if got, want := c.Heresy, 80.0-45; math.Abs(got-want) > 1e-6 {
		t.Errorf("suppress heresy = %v, want %v", got, want)
	}
	modsSupp := e.CountryModifiers(c)
	if modsSupp.ArmyMult-modsTol.ArmyMult < 0.02-1e-9 || modsSupp.ResearchMult-modsTol.ResearchMult > -0.05+1e-9 {
		t.Errorf("suppress modifiers wrong: tol=%+v suppress=%+v", modsTol, modsSupp)
	}

	// «Своя церковь»: требует ереси 30+, ставит 8, бьёт по легитимности и даёт науку/торговлю.
	c.Heresy = 50
	legitBefore := c.Ruler.Legitimacy
	if err := e.ChooseHeresyStance(pid, "lead"); err != nil {
		t.Fatalf("ChooseHeresyStance lead: %v", err)
	}
	if got, want := c.Heresy, 8.0; math.Abs(got-want) > 1e-6 {
		t.Errorf("lead heresy = %v, want %v", got, want)
	}
	if c.DynastyReady && c.Ruler.Legitimacy != legitBefore-5 {
		t.Errorf("lead legitimacy = %d, want %d", c.Ruler.Legitimacy, legitBefore-5)
	}
	modsLead := e.CountryModifiers(c)
	if modsLead.ResearchMult-modsSupp.ResearchMult < 0.07-1e-9 || modsLead.TradeMult-modsSupp.TradeMult < 0.03-1e-9 {
		t.Errorf("lead stance modifiers wrong: suppress=%+v lead=%+v", modsSupp, modsLead)
	}

	// Ересь расползается медленнее с Реформацией и «Своей церковью», быстрее с веротерпимостью.
	spreadOn := func(path, stance string) float64 {
		eng, _, ec := newEarlyModernEngine(t)
		ec.EarlyModernPath = path
		ec.HeresyStance = stance
		ec.Heresy = 0
		eng.Time = 1
		eng.processEarlyModernAge(ec)
		return ec.Heresy
	}
	base := spreadOn("mercantilism", "")
	ref := spreadOn("reformation", "")
	tol := spreadOn("mercantilism", "tolerate")
	if !(ref < base && base < tol) {
		t.Errorf("heresy spread wrong: base=%v reformation=%v tolerate=%v", base, ref, tol)
	}

	// Религиозные волнения при ереси 60+ (если не терпят и не возглавляют).
	eng, _, ec := newEarlyModernEngine(t)
	ec.EarlyModernPath = ""
	ec.HeresyStance = ""
	ec.Heresy = 70
	ec.LaughPoints = 0
	eng.Time = 30
	eng.processEarlyModernAge(ec)
	if ec.LaughPoints != 2 {
		t.Errorf("heresy unrest laugh = %v, want 2", ec.LaughPoints)
	}
	if !strings.Contains(eng.Chronicle[len(eng.Chronicle)-1].Text, "Религиозные волнения") {
		t.Errorf("heresy unrest must be chronicled: %q", eng.Chronicle[len(eng.Chronicle)-1].Text)
	}
	// Веротерпимость не даёт волнений.
	eng2, _, ec2 := newEarlyModernEngine(t)
	ec2.HeresyStance = "tolerate"
	ec2.Heresy = 70
	ec2.LaughPoints = 0
	eng2.Time = 30
	eng2.processEarlyModernAge(ec2)
	if ec2.LaughPoints >= 1 {
		t.Errorf("tolerant country must not get heresy unrest (+2 laugh), laugh=%v", ec2.LaughPoints)
	}
	if len(eng2.Chronicle) > 0 && strings.Contains(eng2.Chronicle[len(eng2.Chronicle)-1].Text, "Религиозные волнения") {
		t.Errorf("tolerant country must not get heresy unrest chronicle: %q", eng2.Chronicle[len(eng2.Chronicle)-1].Text)
	}
	// За пределами Раннего Нового времени ересь не растёт.
	ec.Heresy = 40
	ec.Era = EraIndustrial
	eng.Time = 31
	eng.processEarlyModernAge(ec)
	if ec.Heresy != 40 {
		t.Errorf("heresy must stop growing after early modern era, got %v", ec.Heresy)
	}
}

func TestEarlyModernContentCatalog(t *testing.T) {
	for _, id := range []string{"gunpowder", "scientific_method", "joint_stock", "cartography", "banking_house", "navigation_act", "absolutist_state", "natural_philosophy"} {
		tech, ok := LookupTech(id)
		if !ok {
			t.Errorf("early modern tech %q missing", id)
			continue
		}
		if tech.Era != "early_modern" || tech.SetsEra != "" {
			t.Errorf("tech %q era=%q sets_era=%q, want early_modern non-era-setter", id, tech.Era, tech.SetsEra)
		}
	}
	steam := mustTech(t, "steam_engine")
	if steam.SetsEra != "industrial" {
		t.Errorf("steam_engine sets_era = %q, want industrial", steam.SetsEra)
	}
	for _, id := range []string{"law_powder_monopoly", "law_edict_toleration", "law_navigation_act", "law_enlightened_absolutism"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("early modern law %q missing", id)
			continue
		}
		if law.MinEra != "early_modern" {
			t.Errorf("law %q min era = %q, want early_modern", id, law.MinEra)
		}
	}
	for _, id := range []string{"powder_tower", "goose_exchange"} {
		w, ok := LookupWonder(id)
		if !ok || w.MinEra != EraEarlyModern {
			t.Errorf("early modern wonder %q missing or wrong era: %+v", id, w)
		}
	}
	if len(WonderCatalog()) != 22 {
		t.Errorf("wonders = %d, want 22", len(WonderCatalog()))
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
	if len(Laws()) != 56 {
		t.Errorf("laws = %d, want 56", len(Laws()))
	}
	if len(Technologies()) != 437 {
		t.Errorf("technologies = %d, want 437", len(Technologies()))
	}
	wantAch := map[string]bool{
		"earlymodern_first": true, "earlymodern_path": true, "earlymodern_heresy": true, "earlymodern_inst_4": true,
		"earlymodern_inst_8": true, "earlymodern_late": true, "earlymodern_expedition": true, "earlymodern_wonder": true,
	}
	for _, a := range AchievementsCatalog() {
		delete(wantAch, a.ID)
	}
	if len(wantAch) > 0 {
		t.Errorf("early modern achievements missing: %v", wantAch)
	}
	c := &Country{EarlyModernReady: true, EarlyModernStage: 3, EarlyModernPath: "mercantilism", HeresyStance: "tolerate",
		EarlyModernExpeditionsDone: 3, EarlyModernInstitutions: []string{"stock_exchange", "observatory", "academy", "customs_house"}}
	for _, a := range AchievementsCatalog() {
		switch a.ID {
		case "earlymodern_first", "earlymodern_path", "earlymodern_heresy", "earlymodern_late", "earlymodern_expedition":
			if !a.Check(nil, c) {
				t.Errorf("achievement %q must unlock for a developed early modern country", a.ID)
			}
		case "earlymodern_inst_4":
			if !a.Check(nil, c) {
				t.Errorf("achievement earlymodern_inst_4 must unlock with 4 institutions")
			}
		case "earlymodern_inst_8":
			if a.Check(nil, c) {
				t.Errorf("achievement earlymodern_inst_8 must not unlock with only 4 institutions")
			}
		}
	}
}
