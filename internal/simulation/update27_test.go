package simulation

import (
	"math"
	"strings"
	"testing"
)

func newPowerEngine(t *testing.T) (*Engine, string, *Country) {
	t.Helper()
	e := newTestEngine(t)
	e.PlayerCountry = e.CountryIDs()[0]
	e.EnsureDynasties()
	e.EnsurePowers()
	c := e.Countries[e.PlayerCountry]
	return e, e.PlayerCountry, c
}

func setAllLoyalty(c *Country, loyalty float64) {
	if c == nil {
		return
	}
	for _, st := range c.Estates {
		st.Loyalty = loyalty
	}
}

func TestPowerInitAndIdempotent(t *testing.T) {
	e, _, c := newPowerEngine(t)
	if !c.PowerReady {
		t.Fatal("power layer not initialized")
	}
	if c.Corruption < 10 || c.Corruption >= 20 || c.Turmoil < 5 || c.Turmoil >= 13 {
		t.Errorf("initial corruption/turmoil out of range: %v / %v", c.Corruption, c.Turmoil)
	}
	if c.PowerCooldowns == nil || c.PowerActionsDone == nil {
		t.Errorf("power maps not initialized: cd=%v done=%v", c.PowerCooldowns, c.PowerActionsDone)
	}
	if c.TurmoilStage != TurmoilStageFor(c.Turmoil) {
		t.Errorf("turmoil stage = %d, want %d", c.TurmoilStage, TurmoilStageFor(c.Turmoil))
	}
	c.Corruption = 50
	e.EnsurePower(c)
	if c.Corruption != 50 {
		t.Errorf("EnsurePower must not reset existing corruption, got %v", c.Corruption)
	}
	for _, id := range e.CountryIDs() {
		if !e.Countries[id].PowerReady {
			t.Errorf("country %s power layer not ready", id)
		}
	}
}

func TestPowerCorruptionDriftTaxAndPenalties(t *testing.T) {
	e, _, c := newPowerEngine(t)
	setAllLoyalty(c, 70)
	c.TaxRate = string(TaxNormal)
	c.Corruption = 10
	c.Turmoil = 0
	e.Time = 1
	e.processPower(c)
	if math.Abs(c.Corruption-10.02) > 1e-6 {
		t.Errorf("base corruption drift = %v, want 10.02", c.Corruption)
	}

	// «Устав о чистоте власти» разворачивает коррупцию вспять.
	c.Corruption = 10
	c.Laws = append(c.Laws, "law_clean_hands")
	e.Time = 2
	e.processPower(c)
	if math.Abs(c.Corruption-9.99) > 1e-6 {
		t.Errorf("clean hands corruption drift = %v, want 9.99", c.Corruption)
	}

	// Высокие налоги ускоряют коррупцию.
	c.Laws = nil
	c.TaxRate = string(TaxHigh)
	c.Corruption = 10
	e.Time = 3
	e.processPower(c)
	if math.Abs(c.Corruption-10.04) > 1e-6 {
		t.Errorf("high tax corruption drift = %v, want 10.04", c.Corruption)
	}
	c.TaxRate = string(TaxDraconian)
	c.Corruption = 10
	e.Time = 4
	e.processPower(c)
	if math.Abs(c.Corruption-10.06) > 1e-6 {
		t.Errorf("draconian tax corruption drift = %v, want 10.06", c.Corruption)
	}

	// Коррупция режет подушную подать (до −40% на 100%).
	c.TaxRate = string(TaxNormal)
	c.Population = 100000
	c.Corruption = 0
	taxClean := e.PollTaxDaily(c)
	c.Corruption = 50
	if mult := CorruptionTaxMultiplier(c); math.Abs(mult-0.8) > 1e-9 {
		t.Errorf("corruption tax multiplier at 50 = %v, want 0.8", mult)
	}
	taxCorrupt := e.PollTaxDaily(c)
	if math.Abs(taxCorrupt-taxClean*0.8) > 0.15 {
		t.Errorf("corrupt poll tax = %v, want ~%v", taxCorrupt, taxClean*0.8)
	}

	// Штрафы к модификаторам: коррупция 50% и смута 60 (стадия «Волнения»).
	c.Corruption = 0
	c.Turmoil = 0
	clean := e.CountryModifiers(c)
	c.Corruption = 50
	c.Turmoil = 60
	dirty := e.CountryModifiers(c)
	if got, want := clean.TradeMult-dirty.TradeMult, 0.06*0.5+0.02*2; math.Abs(got-want) > 1e-6 {
		t.Errorf("trade penalty = %v, want %v", got, want)
	}
	if got, want := clean.ResearchMult-dirty.ResearchMult, 0.05*0.5+0.02*2; math.Abs(got-want) > 1e-6 {
		t.Errorf("research penalty = %v, want %v", got, want)
	}
	if got, want := clean.Production["wheat"]-dirty.Production["wheat"], 0.03*2; math.Abs(got-want) > 1e-6 {
		t.Errorf("production penalty = %v, want %v", got, want)
	}
	if got, want := clean.ArmyMult-dirty.ArmyMult, 0.01*2; math.Abs(got-want) > 1e-6 {
		t.Errorf("army penalty = %v, want %v", got, want)
	}
}

func TestPowerActionsAndRevolution(t *testing.T) {
	e, pid, c := newPowerEngine(t)
	c.Treasury = 100
	addResource(c, "wheat", 100)
	c.Corruption = 40
	c.Turmoil = 60
	setAllLoyalty(c, 50)
	c.LaughPoints = 0
	wheatBeforeActions := resourceQuantity(c, "wheat")
	if c.Ruler != nil {
		c.Ruler.Legitimacy = 50
	}

	// Чистка аппарата.
	if err := e.CanPurgeCorruption(c); err != nil {
		t.Fatalf("CanPurgeCorruption: %v", err)
	}
	if err := e.PurgeCorruption(pid); err != nil {
		t.Fatalf("PurgeCorruption: %v", err)
	}
	if math.Abs(c.Corruption-(40-PowerPurgeDrop)) > 1e-6 || math.Abs(c.Turmoil-(60-4)) > 1e-6 {
		t.Errorf("purge state wrong: corruption=%v turmoil=%v", c.Corruption, c.Turmoil)
	}
	if c.Treasury != 70 || c.PowerCooldowns["purge"] != PowerPurgeCd || c.PowerActionsDone["purge"] != 1 {
		t.Errorf("purge bookkeeping wrong: treasury=%v cd=%d done=%d", c.Treasury, c.PowerCooldowns["purge"], c.PowerActionsDone["purge"])
	}
	if c.LaughPoints != 4 {
		t.Errorf("purge laugh = %v, want 4", c.LaughPoints)
	}
	if err := e.PurgeCorruption(pid); err == nil {
		t.Error("second purge during cooldown must fail")
	}

	// Подавление смуты.
	if err := e.SuppressUnrest(pid); err != nil {
		t.Fatalf("SuppressUnrest: %v", err)
	}
	if math.Abs(c.Turmoil-(56-PowerSuppressDrop)) > 1e-6 {
		t.Errorf("suppress turmoil = %v, want %v", c.Turmoil, 56-PowerSuppressDrop)
	}
	if c.Treasury != 45 || math.Abs(resourceQuantity(c, "wheat")-(wheatBeforeActions-10)) > 1e-6 || c.PowerCooldowns["suppress"] != PowerSuppressCd || c.PowerActionsDone["suppress"] != 1 {
		t.Errorf("suppress bookkeeping wrong: treasury=%v wheat=%v want %v cd=%d", c.Treasury, resourceQuantity(c, "wheat"), wheatBeforeActions-10, c.PowerCooldowns["suppress"])
	}
	if err := e.SuppressUnrest(pid); err == nil {
		t.Error("second suppress during cooldown must fail")
	}

	// Амнистия.
	if err := e.GrantAmnesty(pid); err != nil {
		t.Fatalf("GrantAmnesty: %v", err)
	}
	if math.Abs(c.Turmoil-(38-PowerAmnestyDrop)) > 1e-6 || c.Treasury != 25 || c.PowerActionsDone["amnesty"] != 1 {
		t.Errorf("amnesty state wrong: turmoil=%v treasury=%v done=%d", c.Turmoil, c.Treasury, c.PowerActionsDone["amnesty"])
	}

	// Обращение к народу.
	if err := e.AddressNation(pid); err != nil {
		t.Fatalf("AddressNation: %v", err)
	}
	if math.Abs(c.Turmoil-(30-PowerSpeechDrop)) > 1e-6 || c.Treasury != 10 || c.PowerActionsDone["speech"] != 1 {
		t.Errorf("speech state wrong: turmoil=%v treasury=%v done=%d", c.Turmoil, c.Treasury, c.PowerActionsDone["speech"])
	}
	if err := e.AddressNation(pid); err == nil {
		t.Error("second speech must fail")
	}

	// Кулдауны тикают в processPower.
	c.PowerCooldowns["purge"] = 2
	e.Time = 5
	e.processPower(c)
	if c.PowerCooldowns["purge"] != 1 {
		t.Errorf("cooldown after one tick = %d, want 1", c.PowerCooldowns["purge"])
	}
	e.processPower(c)
	if _, ok := c.PowerCooldowns["purge"]; ok {
		t.Errorf("cooldown must expire after two ticks: %v", c.PowerCooldowns)
	}

	// При низкой смуте действия недоступны.
	e2, pid2, c2 := newPowerEngine(t)
	c2.Corruption = 5
	c2.Turmoil = 5
	c2.Treasury = 500
	addResource(c2, "wheat", 100)
	if err := e2.CanPurgeCorruption(c2); err == nil {
		t.Error("purge at corruption 5 must fail")
	}
	if err := e2.CanSuppressUnrest(c2); err == nil {
		t.Error("suppress at turmoil 5 must fail")
	}
	if err := e2.CanGrantAmnesty(c2); err == nil {
		t.Error("amnesty at turmoil 5 must fail")
	}
	if err := e2.CanAddressNation(c2); err == nil {
		t.Error("speech at turmoil 5 must fail")
	}
	_ = pid2

	// Революция при смуте 100: меняет строй, сбрасывает смуту, бьёт по казне.
	e3, _, c3 := newPowerEngine(t)
	c3.Treasury = 200
	c3.Corruption = 90
	c3.Turmoil = 99.8
	setAllLoyalty(c3, 5)
	if c3.Ruler != nil {
		c3.Ruler.Legitimacy = 5
	}
	oldGov := c3.Government
	revolted := false
	for day := 1; day <= 80; day++ {
		e3.Time++
		e3.processPower(c3)
		if c3.Revolutions > 0 {
			revolted = true
			break
		}
	}
	if !revolted || c3.Revolutions != 1 {
		t.Fatalf("revolution did not happen: revolutions=%d turmoil=%v target=%v", c3.Revolutions, c3.Turmoil, e3.PowerTurmoilTarget(c3))
	}
	if c3.Government == oldGov || (c3.Government != "republic" && c3.Government != "monarchy") {
		t.Errorf("revolution must change government: %q -> %q", oldGov, c3.Government)
	}
	if math.Abs(c3.Turmoil-35) > 1e-6 {
		t.Errorf("post-revolution turmoil = %v, want 35", c3.Turmoil)
	}
	if c3.Treasury > 100+1e-6 {
		t.Errorf("revolution must halve treasury: %v", c3.Treasury)
	}
	if c3.LaughPoints < 25 {
		t.Errorf("revolution must add 25 laugh, got %v", c3.LaughPoints)
	}
	if c3.Ruler != nil && c3.Ruler.Legitimacy != 45 {
		t.Errorf("post-revolution legitimacy = %d, want 45", c3.Ruler.Legitimacy)
	}
	if !strings.Contains(e3.Chronicle[len(e3.Chronicle)-1].Text, "РЕВОЛЮЦИЯ") {
		// последняя запись могла быть новостью о смене стадии — ищем по всем
		found := false
		for _, ch := range e3.Chronicle {
			if strings.Contains(ch.Text, "РЕВОЛЮЦИЯ") {
				found = true
			}
		}
		if !found {
			t.Errorf("revolution must be chronicled, last=%q", e3.Chronicle[len(e3.Chronicle)-1].Text)
		}
	}
}

func TestPowerLawsAndCatalog(t *testing.T) {
	for _, id := range []string{"law_press_censorship", "law_police_state", "law_charter_of_liberties", "law_clean_hands"} {
		law, ok := LookupLaw(id)
		if !ok {
			t.Errorf("power law %q missing", id)
			continue
		}
		if law.Group != "power_laws" {
			t.Errorf("law %q group = %q, want power_laws", id, law.Group)
		}
	}
	if len(Laws()) != 56 {
		t.Errorf("laws = %d, want 56", len(Laws()))
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
	wantAch := map[string]bool{
		"power_first_purge": true, "power_transparent": true, "power_iron_hand": true, "power_orator": true,
		"power_calm": true, "power_revolution": true, "power_lawgiver": true, "power_strong": true,
	}
	for _, a := range AchievementsCatalog() {
		delete(wantAch, a.ID)
	}
	if len(wantAch) > 0 {
		t.Errorf("power achievements missing: %v", wantAch)
	}

	// Законы власти снижают цель смуты.
	e, _, c := newPowerEngine(t)
	setAllLoyalty(c, 40)
	if c.Ruler != nil {
		c.Ruler.Legitimacy = 30
	}
	c.Corruption = 60
	c.Turmoil = 30
	base := e.PowerTurmoilTarget(c)
	if base < 30 {
		t.Fatalf("test setup: base turmoil target too low: %v", base)
	}
	c.Laws = []string{"law_press_censorship"}
	if got := e.PowerTurmoilTarget(c); math.Abs(got-(base-7)) > 1e-6 {
		t.Errorf("press censorship target = %v, want %v", got, base-7)
	}
	c.Laws = []string{"law_police_state"}
	if got := e.PowerTurmoilTarget(c); math.Abs(got-(base-10)) > 1e-6 {
		t.Errorf("police state target = %v, want %v", got, base-10)
	}
	c.Laws = []string{"law_charter_of_liberties"}
	if got := e.PowerTurmoilTarget(c); math.Abs(got-(base-6)) > 1e-6 {
		t.Errorf("charter target = %v, want %v", got, base-6)
	}

	// Проверяем условия достижений власти.
	c.PowerActionsDone = map[string]int{"purge": 1, "suppress": 3, "speech": 5}
	c.Corruption = 4
	c.Turmoil = 0
	e.Time = 160
	c.Revolutions = 0
	c.Laws = []string{"law_press_censorship", "law_clean_hands"}
	for _, a := range AchievementsCatalog() {
		switch a.ID {
		case "power_first_purge", "power_transparent", "power_iron_hand", "power_orator", "power_calm", "power_lawgiver", "power_strong":
			if !a.Check(e, c) {
				t.Errorf("achievement %q must unlock for a well-governed country", a.ID)
			}
		case "power_revolution":
			if a.Check(e, c) {
				t.Errorf("achievement power_revolution must not unlock without revolution")
			}
		}
	}
	c.Revolutions = 1
	for _, a := range AchievementsCatalog() {
		if a.ID == "power_revolution" && !a.Check(e, c) {
			t.Error("achievement power_revolution must unlock after revolution")
		}
	}
}
