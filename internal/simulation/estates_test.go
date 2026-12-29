package simulation

import (
	"math"
	"testing"
)

func TestEstatesInitializedForAllCountries(t *testing.T) {
	e := NewEngine(42)
	estates := Estates()
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if _, ok := LookupGovernment(c.Government); !ok {
			t.Errorf("%s: invalid government %q", id, c.Government)
		}
		if len(c.Estates) != len(estates) {
			t.Fatalf("%s: estates = %d, want %d", id, len(c.Estates), len(estates))
		}
		shareSum, popSum := 0.0, 0.0
		for _, st := range c.Estates {
			if _, ok := LookupEstate(st.ID); !ok {
				t.Errorf("%s: unknown estate %q", id, st.ID)
			}
			if st.Share <= 0 || st.Loyalty < 0 || st.Loyalty > 100 {
				t.Errorf("%s.%s: invalid state share=%v loyalty=%v", id, st.ID, st.Share, st.Loyalty)
			}
			shareSum += st.Share
			popSum += float64(c.Population) * st.Share
		}
		if math.Abs(shareSum-1) > 1e-9 {
			t.Errorf("%s: shares sum to %v, want 1", id, shareSum)
		}
		if math.Abs(popSum-float64(c.Population)) > 1e-6 {
			t.Errorf("%s: estate population sum %v != population %d", id, popSum, c.Population)
		}
	}
}

func TestGovernmentsRandomizedAndValid(t *testing.T) {
	seen := map[string]bool{}
	for seed := int64(1); seed <= 5; seed++ {
		e := NewEngine(seed)
		for _, id := range e.CountryIDs() {
			gov := e.Countries[id].Government
			if _, ok := LookupGovernment(gov); !ok {
				t.Fatalf("seed %d: %s has unknown government %q", seed, id, gov)
			}
			seen[gov] = true
		}
	}
	if len(seen) < 2 {
		t.Errorf("expected randomized governments, got only %v", seen)
	}
}

func TestGrantAndRevokePrivilege(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Government = "republic"

	tradeBefore := e.CountryModifiers(c).TradeMult

	// Привилегия дворянства несовместима с республикой.
	if err := e.GrantPrivilege(id, "noble_lands"); err == nil {
		t.Error("expected error: noble_lands is not allowed under republic")
	}
	if err := e.GrantPrivilege(id, "nope"); err == nil {
		t.Error("expected error for unknown privilege")
	}
	if err := e.GrantPrivilege("XXX", "free_trade"); err == nil {
		t.Error("expected error for unknown country")
	}

	// Свободная торговля доступна при республике и даёт +10% к торговле.
	if err := e.GrantPrivilege(id, "free_trade"); err != nil {
		t.Fatalf("GrantPrivilege: %v", err)
	}
	if !containsString(c.Privileges, "free_trade") {
		t.Fatal("privilege is not stored")
	}
	if got := e.CountryModifiers(c).TradeMult - tradeBefore; math.Abs(got-0.1) > 1e-9 {
		t.Errorf("trade modifier delta = %v, want 0.1", got)
	}
	if err := e.GrantPrivilege(id, "free_trade"); err == nil {
		t.Error("expected error for duplicate privilege")
	}

	if err := e.RevokePrivilege(id, "free_trade"); err != nil {
		t.Fatalf("RevokePrivilege: %v", err)
	}
	if containsString(c.Privileges, "free_trade") {
		t.Error("privilege is still stored after revoke")
	}
	if got := e.CountryModifiers(c).TradeMult - tradeBefore; math.Abs(got) > 1e-9 {
		t.Errorf("trade modifier not restored after revoke: delta %v", got)
	}
	if err := e.RevokePrivilege(id, "free_trade"); err == nil {
		t.Error("expected error when revoking a non-granted privilege")
	}
}

func TestEstateLoyaltyDriftsToTarget(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Government = "republic"
	for _, st := range c.Estates {
		st.Loyalty = 50
	}

	targets := map[string]float64{}
	for _, st := range c.Estates {
		targets[st.ID] = e.estateLoyaltyTarget(c, st.ID)
	}
	for i := 0; i < 200; i++ {
		e.processEstates(c)
	}
	for _, st := range c.Estates {
		if math.Abs(st.Loyalty-targets[st.ID]) > 1 {
			t.Errorf("%s: loyalty %v did not converge to target %v", st.ID, st.Loyalty, targets[st.ID])
		}
	}

	// Выдача привилегии «Общинное землевладение» поднимает цель крестьян
	// (сама привилегия + выполненная хотелка).
	before := e.estateLoyaltyTarget(c, "peasants")
	if err := e.GrantPrivilege(id, "communal_lands"); err != nil {
		t.Fatalf("GrantPrivilege communal_lands: %v", err)
	}
	after := e.estateLoyaltyTarget(c, "peasants")
	if after <= before {
		t.Errorf("peasant loyalty target must rise after communal_lands: %v -> %v", before, after)
	}
}

func TestPublicMoodModifiers(t *testing.T) {
	e := NewEngine(42)
	c := &Country{Estates: []*EstateState{{ID: "peasants", Share: 1, Loyalty: 80}}}

	mods := e.CountryModifiers(c)
	if math.Abs(mods.ResearchMult-0.05) > 1e-9 || math.Abs(mods.Production["wheat"]-0.05) > 1e-9 {
		t.Errorf("high mood must give +5%%: research=%v wheat=%v", mods.ResearchMult, mods.Production["wheat"])
	}
	if mods.ArmyMult != 0 {
		t.Errorf("high mood must not change army: %v", mods.ArmyMult)
	}

	c.Estates[0].Loyalty = 20
	mods = e.CountryModifiers(c)
	if math.Abs(mods.ResearchMult+0.10) > 1e-9 || math.Abs(mods.Production["wheat"]+0.10) > 1e-9 || math.Abs(mods.ArmyMult+0.10) > 1e-9 {
		t.Errorf("low mood must give -10%%: research=%v wheat=%v army=%v", mods.ResearchMult, mods.Production["wheat"], mods.ArmyMult)
	}

	c.Estates[0].Loyalty = 50
	mods = e.CountryModifiers(c)
	if mods.ResearchMult != 0 || mods.Production["wheat"] != 0 || mods.ArmyMult != 0 {
		t.Errorf("neutral mood must give no modifiers: %+v", mods)
	}
}

func TestChangeGovernment(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Government = "monarchy"
	c.Treasury = 1000
	c.GovernmentCooldown = 0
	c.Privileges = nil
	// Две привилегии: одна переживёт смену власти, другая — нет.
	if err := e.GrantPrivilege(id, "noble_lands"); err != nil {
		t.Fatalf("GrantPrivilege noble_lands: %v", err)
	}
	if err := e.GrantPrivilege(id, "church_schools"); err != nil {
		t.Fatalf("GrantPrivilege church_schools: %v", err)
	}

	if err := e.ChangeGovernment(id, "nope"); err == nil {
		t.Error("expected error for unknown government")
	}
	if err := e.ChangeGovernment(id, "monarchy"); err == nil {
		t.Error("expected error for the same government")
	}

	burghersBefore := e.EstateLoyalty(c, "burghers")
	nobilityBefore := e.EstateLoyalty(c, "nobility")
	if err := e.ChangeGovernment(id, "republic"); err != nil {
		t.Fatalf("ChangeGovernment republic: %v", err)
	}
	if c.Government != "republic" {
		t.Errorf("government = %q, want republic", c.Government)
	}
	if math.Abs(c.Treasury-600) > 1e-9 {
		t.Errorf("treasury = %v, want 600", c.Treasury)
	}
	if c.GovernmentCooldown != GovernmentChangeCooldown {
		t.Errorf("cooldown = %d, want %d", c.GovernmentCooldown, GovernmentChangeCooldown)
	}
	if e.EstateLoyalty(c, "burghers") <= burghersBefore {
		t.Errorf("burghers must be happier under republic: %v -> %v", burghersBefore, e.EstateLoyalty(c, "burghers"))
	}
	if e.EstateLoyalty(c, "nobility") >= nobilityBefore {
		t.Errorf("nobility must be less happy under republic: %v -> %v", nobilityBefore, e.EstateLoyalty(c, "nobility"))
	}
	if containsString(c.Privileges, "noble_lands") {
		t.Error("noble_lands must be revoked under republic")
	}
	if !containsString(c.Privileges, "church_schools") {
		t.Error("church_schools must remain (allowed under any government)")
	}

	// Во время перезарядки менять правление нельзя.
	c.Treasury = 1000
	if err := e.ChangeGovernment(id, "oligarchy"); err == nil {
		t.Error("expected cooldown error")
	}
	for i := 0; i < GovernmentChangeCooldown; i++ {
		e.processEstates(c)
	}
	if c.GovernmentCooldown != 0 {
		t.Errorf("cooldown did not expire: %d", c.GovernmentCooldown)
	}
	// Теперь можно, если хватает казны.
	c.Treasury = 100
	if err := e.ChangeGovernment(id, "oligarchy"); err == nil {
		t.Error("expected insufficient treasury error")
	}
	c.Treasury = 1000
	if err := e.ChangeGovernment(id, "oligarchy"); err != nil {
		t.Fatalf("ChangeGovernment oligarchy: %v", err)
	}
	if c.Government != "oligarchy" {
		t.Errorf("government = %q, want oligarchy", c.Government)
	}
}

func TestGovernmentModifiersApplied(t *testing.T) {
	e := NewEngine(42)
	c := &Country{Government: "military_junta"}

	mods := e.CountryModifiers(c)
	if math.Abs(mods.ArmyMult-0.25) > 1e-9 || math.Abs(mods.ResearchMult+0.10) > 1e-9 || math.Abs(mods.TradeMult+0.10) > 1e-9 {
		t.Errorf("military junta modifiers = %+v", mods)
	}
	c.Government = "republic"
	mods = e.CountryModifiers(c)
	if math.Abs(mods.ResearchMult-0.10) > 1e-9 || mods.ArmyMult != 0 {
		t.Errorf("republic modifiers = %+v", mods)
	}
}

func TestAIEstatesGrantsPrivileges(t *testing.T) {
	e, _, aiID := isolateAI(t)
	ai := e.Countries[aiID]
	ai.Government = "republic"
	ai.Privileges = nil
	for _, st := range ai.Estates {
		st.Loyalty = 10
	}
	e.Time = AIInterval - 1
	e.Tick()

	if len(ai.Privileges) == 0 {
		t.Fatal("AI must grant a privilege to an unhappy estate")
	}
	for _, pid := range ai.Privileges {
		p, ok := LookupPrivilege(pid)
		if !ok || !PrivilegeAllowed(p, ai.Government) {
			t.Errorf("AI granted an incompatible privilege %q under %q", pid, ai.Government)
		}
	}
}

func TestUnrestEventsRequireLowLoyalty(t *testing.T) {
	e := NewEngine(42)
	find := func(name string) RandomEvent {
		for _, ev := range Events {
			if ev.Name == name {
				return ev
			}
		}
		t.Fatalf("event %q not found", name)
		return RandomEvent{}
	}

	peasantRiot := find("Крестьянский бунт")
	c := &Country{
		Treasury: 100,
		Estates:  []*EstateState{{ID: "peasants", Share: 1, Loyalty: 50}},
		Resources: map[string]*Resource{
			"wheat": {Name: "Пшеница", Price: 10, Quantity: 100},
		},
	}
	if peasantRiot.Trigger(c, e) {
		t.Error("peasant riot must not trigger with loyal peasants")
	}
	c.Estates[0].Loyalty = 10
	if !peasantRiot.Trigger(c, e) {
		t.Error("peasant riot must trigger with angry peasants and wheat")
	}

	strike := find("Стачка мастеровых")
	c.Estates = []*EstateState{{ID: "workers", Share: 1, Loyalty: 10}}
	if !strike.Trigger(c, e) {
		t.Error("strike must trigger with angry workers and treasury")
	}
	c.Treasury = 0
	if strike.Trigger(c, e) {
		t.Error("strike must not trigger without treasury")
	}

	plot := find("Дворянский заговор")
	c.Treasury = 100
	c.Estates = []*EstateState{{ID: "nobility", Share: 1, Loyalty: 10}}
	if !plot.Trigger(c, e) {
		t.Error("noble plot must trigger with angry nobility and treasury")
	}
	c.Estates[0].Loyalty = 60
	if plot.Trigger(c, e) {
		t.Error("noble plot must not trigger with loyal nobility")
	}
}

func TestEstatesModifiersAffectProduction(t *testing.T) {
	// Страна с одной фермой и высокой лояльностью производит больше,
	// чем та же страна с низкой лояльностью.
	high := NewEngine(42)
	low := NewEngine(42)
	for _, eng := range []*Engine{high, low} {
		eng.EventsByEra = map[Era][]RandomEvent{}
	}
	id := firstID(high)
	ch := high.Countries[id]
	cl := low.Countries[id]
	for _, c := range []*Country{ch, cl} {
		neutralModifiers(c)
		c.Techs = nil
		c.Mutations = nil
		c.Estates = initialEstateStates()
	}
	tileHigh := ownedTile(high, id)
	tileHigh.Buildings = []string{"farm"}
	// у второй страны тот же гекс по координатам
	tileLow := low.World.TileAt(tileHigh.Q, tileHigh.R)
	tileLow.Buildings = []string{"farm"}

	for _, st := range ch.Estates {
		st.Loyalty = 85
	}
	for _, st := range cl.Estates {
		st.Loyalty = 15
	}
	beforeHigh := resourceQuantity(ch, "wheat")
	beforeLow := resourceQuantity(cl, "wheat")
	high.processBuildings(ch)
	low.processBuildings(cl)
	gotHigh := resourceQuantity(ch, "wheat") - beforeHigh
	gotLow := resourceQuantity(cl, "wheat") - beforeLow
	if !almostEqualEps(gotHigh, 5*1.05, 1e-9) {
		t.Errorf("high loyalty farm output = %v, want 5.25", gotHigh)
	}
	if !almostEqualEps(gotLow, 5*0.9, 1e-9) {
		t.Errorf("low loyalty farm output = %v, want 4.5", gotLow)
	}
}
