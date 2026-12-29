package simulation

import (
	"testing"
)

func newDynastyEngine(t *testing.T, seed int64) (*Engine, string) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	return e, e.PlayerCountry
}

func TestDynastyInitAndSuccession(t *testing.T) {
	e, pid := newDynastyEngine(t, 42)
	c := e.Countries[pid]
	if !c.DynastyReady || c.Ruler == nil || c.Ruler.LegitimacyValue() < 1 {
		t.Fatalf("dynasty not initialized: %+v", c.Ruler)
	}
	if len(c.Heirs) == 0 {
		t.Fatal("dynasty must start with at least one heir")
	}
	for _, id := range e.CountryIDs() {
		other := e.Countries[id]
		if !other.DynastyReady || len(other.Heirs) == 0 {
			t.Errorf("country %s has no dynasty state", id)
		}
	}

	// Взрослый наследник наследует корону и сохраняет дом.
	c.Government = "monarchy"
	c.Ruler.Dynasty = "Гусевы"
	c.Ruler.TicksLeft = 1
	heir := c.Heirs[0]
	heir.Age = 20
	heir.AgeDays = 0
	heir.Dynasty = "Гусевы"
	heir.Designated = true
	oldName := c.Ruler.Name
	changes := c.RulerChanges
	e.processRulers(c)
	if c.Ruler.Name == oldName || c.Ruler.Name != heir.Name {
		t.Errorf("heir must inherit throne: old=%q heir=%q ruler=%q", oldName, heir.Name, c.Ruler.Name)
	}
	if RulerDynasty(c.Ruler) != "Гусевы" {
		t.Errorf("dynasty must continue, got %q", RulerDynasty(c.Ruler))
	}
	if c.RulerChanges != changes+1 {
		t.Errorf("ruler changes = %d, want %d", c.RulerChanges, changes+1)
	}
	if HeirByID(c, heir.ID) != nil {
		t.Error("heir who took the throne must leave the heirs list")
	}

	// Малолетний наследник — регентство, затем коронация.
	minors := []*Heir{{
		ID: pid + "-minor", Name: "Юный Гусь", Age: 14, AgeDays: 0, Claim: 80,
		Loyalty: 70, Legitimacy: 70, Designated: true, Dynasty: "Гусевы",
	}}
	c.Heirs = minors
	c.Ruler.TicksLeft = 1
	e.processRulers(c)
	if c.Regency == nil {
		t.Fatal("minor heir must start a regency")
	}
	if c.Regency.DaysLeft != 2*HeirYearDays {
		t.Errorf("regency days = %d, want %d", c.Regency.DaysLeft, 2*HeirYearDays)
	}
	c.Regency.Loyalty = 80
	c.Regency.UsurpRisk = 5
	c.Pretenders = nil
	c.Ruler.Legitimacy = 80
	for i := 0; i < 2*HeirYearDays+2 && c.Regency != nil; i++ {
		e.Time++
		e.processDynasty(c)
	}
	if c.Regency != nil {
		t.Fatalf("regency must end after heir comes of age, left=%d", c.Regency.DaysLeft)
	}
	if c.RegenciesSurvived != 1 || c.Ruler.Name != "Юный Гусь" || c.Ruler.TicksLeft <= 0 {
		t.Errorf("regency end wrong: survived=%d ruler=%+v", c.RegenciesSurvived, c.Ruler)
	}
	if c.Ruler.Age < HeirAdultAge {
		t.Errorf("ruler age %d, want adult", c.Ruler.Age)
	}

	// Выборная монархия: выборы с участием игрока.
	c.Government = ElectiveMonarchyID
	c.Heirs = []*Heir{
		{ID: pid + "-e1", Name: "Кандидат Первый", Age: 25, Claim: 60, Loyalty: 60, Legitimacy: 60, Designated: false, Dynasty: "Гусевы"},
		{ID: pid + "-e2", Name: "Кандидат Второй", Age: 30, Claim: 80, Loyalty: 60, Legitimacy: 65, Designated: true, Dynasty: "Гусевы"},
	}
	c.Ruler.TicksLeft = 1
	e.processRulers(c)
	if c.Election == nil || len(c.Election.Candidates) != 2 {
		t.Fatalf("elective monarchy must start election, got %+v", c.Election)
	}
	if err := e.ElectHeir(pid, pid+"-e1"); err != nil {
		t.Fatalf("ElectHeir: %v", err)
	}
	if c.Election != nil || c.Ruler.Name != "Кандидат Первый" {
		t.Errorf("election result wrong: election=%+v ruler=%+v", c.Election, c.Ruler)
	}

	// Отречение в пользу взрослого наследника.
	c.Heirs = []*Heir{{ID: pid + "-a1", Name: "Наследник Отречения", Age: 22, Claim: 70, Loyalty: 70, Legitimacy: 70, Designated: true, Dynasty: RulerDynasty(c.Ruler)}}
	oldName = c.Ruler.Name
	if err := e.Abdicate(pid); err != nil {
		t.Fatalf("Abdicate: %v", err)
	}
	if c.Ruler.Name == oldName || c.Ruler.Name != "Наследник Отречения" {
		t.Errorf("abdication failed: old=%q new=%q", oldName, c.Ruler.Name)
	}
}

func TestDynastyActionsPlotsAndCoup(t *testing.T) {
	e, pid := newDynastyEngine(t, 7)
	c := e.Countries[pid]
	c.Treasury = 2000
	c.Ruler.Legitimacy = 50

	// Воспитание наследника.
	h := c.Heirs[0]
	if err := e.EducateHeir(pid, h.ID, "sage"); err != nil {
		t.Fatalf("EducateHeir: %v", err)
	}
	if h.Upbringing != "sage" || h.Quirk != "philosopher" || c.HeirsEducated != 1 {
		t.Errorf("education wrong: %+v educated=%d", h, c.HeirsEducated)
	}
	if err := e.EducateHeir(pid, h.ID, "warrior"); err == nil {
		t.Error("second upbringing must fail")
	}
	// Назначение наследника.
	if err := e.DesignateHeir(pid, h.ID); err != nil {
		t.Fatalf("DesignateHeir: %v", err)
	}
	if !h.Designated {
		t.Error("heir must be designated")
	}
	// Брак со знатью и иностранный брак.
	if err := e.MarryHeir(pid, h.ID, "noble"); err != nil {
		t.Fatalf("MarryHeir noble: %v", err)
	}
	if !h.Married || h.Spouse == "" {
		t.Errorf("noble marriage not applied: %+v", h)
	}
	h2 := e.generateHeir(c, 18, 24)
	c.Heirs = append(c.Heirs, h2)
	tiesBefore := len(c.RoyalTies)
	if err := e.MarryHeir(pid, h2.ID, "foreign"); err != nil {
		t.Fatalf("MarryHeir foreign: %v", err)
	}
	if !h2.Married || h2.SpouseCountry == "" || len(c.RoyalTies) != tiesBefore+1 {
		t.Errorf("foreign marriage not applied: %+v ties=%v", h2, c.RoyalTies)
	}
	// Коронация.
	legBefore := c.Ruler.LegitimacyValue()
	if err := e.HoldCoronation(pid); err != nil {
		t.Fatalf("HoldCoronation: %v", err)
	}
	if c.Ruler.LegitimacyValue() != legBefore+CoronationLegitimacyGain {
		t.Errorf("legitimacy after coronation = %d, want %d", c.Ruler.LegitimacyValue(), legBefore+CoronationLegitimacyGain)
	}
	if err := e.HoldCoronation(pid); err == nil {
		t.Error("coronation cooldown must block repeat")
	}

	// Заговоры: раскрытие, покупка, монастырь, ссылка, казнь.
	c.Treasury = 5000
	c.Pretenders = nil
	p1 := e.spawnPretender(c, "noble")
	if p1 == nil {
		t.Fatal("spawnPretender p1 returned nil")
	}
	if err := e.ExposePlot(pid, p1.ID); err != nil {
		t.Fatalf("ExposePlot: %v", err)
	}
	if p1.Status != "exposed" || c.PlotsFoiled != 1 {
		t.Errorf("expose wrong: %+v foiled=%d", p1, c.PlotsFoiled)
	}
	c.Pretenders = nil
	p2 := e.spawnPretender(c, "kin")
	if err := e.BuyPretender(pid, p2.ID); err != nil {
		t.Fatalf("BuyPretender: %v", err)
	}
	if p2.Status != "bought" {
		t.Errorf("buy wrong: %+v", p2)
	}
	c.Pretenders = nil
	p3 := e.spawnPretender(c, "bastard")
	if err := e.TonsurePretender(pid, p3.ID); err != nil {
		t.Fatalf("TonsurePretender: %v", err)
	}
	c.Pretenders = nil
	p4 := e.spawnPretender(c, "foreign")
	if err := e.ExilePretender(pid, p4.ID); err != nil {
		t.Fatalf("ExilePretender: %v", err)
	}
	c.Pretenders = nil
	p5 := e.spawnPretender(c, "noble")
	if err := e.ExecutePretender(pid, p5.ID); err != nil {
		t.Fatalf("ExecutePretender: %v", err)
	}
	for _, p := range []*Pretender{p3, p4, p5} {
		if p.Active() {
			t.Errorf("pretender %s must be neutralized, status=%q", p.ID, p.Status)
		}
	}

	// Заговор при слабой легитимности растёт и приводит к перевороту.
	c.Ruler.Legitimacy = 20
	c.Pretenders = nil
	c.Treasury = 0
	c.Heirs = nil
	plotter := e.spawnPretender(c, "bastard")
	plotter.Plot = 10
	for i := 0; i < 5; i++ {
		e.Time++
		e.processDynasty(c)
	}
	if plotter.Plot <= 10 {
		t.Errorf("plot must grow under low legitimacy, got %d", plotter.Plot)
	}
	plotter.Plot = PlotTrigger
	plotter.DaysHigh = PlotDaysToCoup - 1
	oldName := c.Ruler.Name
	usurpBefore := c.Usurpations
	e.Time++
	e.processDynasty(c)
	if c.Usurpations != usurpBefore+1 {
		t.Errorf("coup must happen: usurpations=%d", c.Usurpations)
	}
	if c.Ruler.Name != plotter.Name || c.Ruler.Name == oldName {
		t.Errorf("plotter must take throne: ruler=%q plotter=%q", c.Ruler.Name, plotter.Name)
	}
	if c.Ruler.LegitimacyValue() != 35 {
		t.Errorf("usurper legitimacy = %d, want 35", c.Ruler.LegitimacyValue())
	}

	// Регент может узурпировать трон.
	c.Regency = &RegencyState{RegentName: "Регент Злодей", DaysLeft: 50, UsurpRisk: 99, Loyalty: 10}
	regName := c.Regency.RegentName
	c.Regency.UsurpRisk = 99
	c.Ruler.Legitimacy = 30
	e.Time++
	e.processDynasty(c)
	if c.Regency != nil || c.Ruler.Name != regName {
		t.Errorf("regent must usurp at full risk: regency=%+v ruler=%q", c.Regency, c.Ruler.Name)
	}
}

func TestUnionsAndClaims(t *testing.T) {
	e, aID := newDynastyEngine(t, 99)
	a := e.Countries[aID]
	bID := e.CountryIDs()[1]
	b := e.Countries[bID]
	a.Treasury, b.Treasury = 1000, 1000
	a.DynastyPrestige, b.DynastyPrestige = 70, 50
	e.setRelation(aID, bID, 80)
	a.RoyalTies = append(a.RoyalTies, bID)
	b.RoyalTies = append(b.RoyalTies, aID)
	for _, h := range a.Heirs {
		h.Age = 20
	}
	for _, h := range b.Heirs {
		h.Age = 20
	}
	if err := e.CanOfferUnion(aID, bID); err != nil {
		t.Fatalf("CanOfferUnion: %v", err)
	}
	if err := e.OfferUnion(aID, bID); err != nil {
		t.Fatalf("OfferUnion: %v", err)
	}
	u := e.UnionBetween(aID, bID)
	if u == nil || u.SeniorID != aID || u.JuniorID != bID {
		t.Fatalf("union wrong: %+v", u)
	}
	if a.UnionsFormed != 1 {
		t.Errorf("unions formed = %d, want 1", a.UnionsFormed)
	}
	if err := e.declareWarInternal(aID, bID, false); err == nil {
		t.Error("union members must not be able to declare war on each other")
	}
	// Интеграция и присоединение.
	aCash, bCash := a.Treasury, b.Treasury
	e.Time = 200
	for i := 0; i < UnionIntegrationDays; i++ {
		e.Time++
		e.processUnions()
	}
	if u.Integration < UnionIntegrationDays {
		t.Fatalf("union integration = %d, want %d", u.Integration, UnionIntegrationDays)
	}
	if !(b.Treasury < bCash && a.Treasury > aCash) {
		t.Errorf("union tribute must move money from junior to senior: senior %v->%v junior %v->%v", aCash, a.Treasury, bCash, b.Treasury)
	}
	if err := e.CanAnnexUnion(aID, bID); err != nil {
		t.Fatalf("CanAnnexUnion: %v", err)
	}
	tilesBefore := len(e.World.TilesByOwner(aID)) + len(e.World.TilesByOwner(bID))
	if err := e.AnnexUnion(aID, bID); err != nil {
		t.Fatalf("AnnexUnion: %v", err)
	}
	if e.Countries[bID] != nil || e.UnionBetween(aID, bID) != nil {
		t.Error("junior must be annexed and union removed")
	}
	if a.AnnexedUnions != 1 {
		t.Errorf("annexed unions = %d, want 1", a.AnnexedUnions)
	}
	if got := len(e.World.TilesByOwner(aID)); got != tilesBefore {
		t.Errorf("annexed tiles = %d, want %d", got, tilesBefore)
	}

	// Война за наследство.
	cID, dID := e.CountryIDs()[2], e.CountryIDs()[3]
	c, d := e.Countries[cID], e.Countries[dID]
	c.Treasury = 1000
	c.RoyalTies = append(c.RoyalTies, dID)
	d.RoyalTies = append(d.RoyalTies, cID)
	for _, h := range c.Heirs {
		h.Age = 20
	}
	for _, h := range d.Heirs {
		h.Age = 10
		h.AgeDays = 0
	}
	d.Ruler.Legitimacy = 50
	if err := e.CanPressClaim(cID, dID); err != nil {
		t.Fatalf("CanPressClaim: %v", err)
	}
	if err := e.PressClaim(cID, dID); err != nil {
		t.Fatalf("PressClaim: %v", err)
	}
	if !e.HasClaimOn(cID, dID) || !e.IsAtWar(cID, dID) {
		t.Fatalf("press claim must start war: claim=%v war=%v", e.HasClaimOn(cID, dID), e.IsAtWar(cID, dID))
	}
	var war *WarState
	for _, w := range e.Wars {
		if w.Attacker == cID && w.Defender == dID {
			war = w
			break
		}
	}
	if war == nil {
		t.Fatal("claim war not found")
	}
	war.Score = ClaimWarScoreNeeded
	e.Time++
	e.processUnions()
	if u2 := e.UnionBetween(cID, dID); u2 == nil || u2.SeniorID != cID {
		t.Fatalf("won claim war must create union: %+v", u2)
	}
	if e.IsAtWar(cID, dID) || e.HasClaimOn(cID, dID) {
		t.Error("claim war must end and claim be removed after victory")
	}
}
