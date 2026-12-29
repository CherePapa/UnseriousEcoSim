package simulation

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func divine25Engine(t *testing.T, deity string) *Engine {
	t.Helper()
	e := NewEngine(42)
	e.EnableGodMode(deity)
	e.EventsByEra = map[Era][]RandomEvent{}
	e.Divine.Faith = 1000
	e.Divine.FaithEarned = 0
	return e
}

func divine25FirstCountry(e *Engine) (*Country, *Tile) {
	id := e.CountryIDs()[0]
	c := e.Countries[id]
	return c, e.CapitalTile(c)
}

func divine25MakeNeedy(e *Engine) {
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		if c.Resources["wheat"] == nil {
			c.Resources["wheat"] = &Resource{Name: "Пшеница", Price: 1}
		}
		c.Resources["wheat"].Quantity = 0
		c.Treasury = 0
		if c.Population < 5000 {
			c.Population = 5000
		}
	}
}

func TestDivine25DeityPassives(t *testing.T) {
	// Великий Гусь: благословение даёт +2 благочестия сверх эффекта,
	// а благочестие остывает вдвое медленнее.
	e := divine25Engine(t, "great_goose")
	c, tile := divine25FirstCountry(e)
	e.Divine.Piety[c.ID] = 20
	pietyBefore := e.Divine.Piety[c.ID]
	if _, err := e.CastDivinePower("harvest", tile.Q, tile.R); err != nil {
		t.Fatalf("goose harvest: %v", err)
	}
	if got, want := e.Divine.Piety[c.ID], pietyBefore+8+2; math.Abs(got-want) > 1e-6 {
		t.Errorf("great goose blessing piety = %v, want %v (+8 harvest, +2 passive)", got, want)
	}
	e.Divine.Piety[c.ID] = 50
	e.Time = 10
	e.processDivine()
	if got := e.Divine.Piety[c.ID]; math.Abs(got-(50-0.25)) > 1e-6 {
		t.Errorf("great goose piety cooling = %v, want %v", got, 50-0.25)
	}

	// Громовержец: штраф благочестия от кар вдвое слабее, ропот от кар ×0.75.
	te := divine25Engine(t, "thunderer")
	tc, ttile := divine25FirstCountry(te)
	te.Divine.Piety[tc.ID] = 50
	if _, err := te.CastDivinePower("eclipse", ttile.Q, ttile.R); err != nil {
		t.Fatalf("thunderer eclipse: %v", err)
	}
	if got, want := te.Divine.Piety[tc.ID], 50-8*0.5; math.Abs(got-want) > 1e-6 {
		t.Errorf("thunderer curse piety = %v, want %v", got, want)
	}
	if got, want := te.Divine.Wrath, 8*0.75; math.Abs(got-want) > 1e-6 {
		t.Errorf("thunderer wrath delta = %v, want %v", got, want)
	}
	// Обычный бог получает полный штраф и полный ропот.
	ge := divine25Engine(t, "great_goose")
	gc, gtile := divine25FirstCountry(ge)
	ge.Divine.Piety[gc.ID] = 50
	if _, err := ge.CastDivinePower("eclipse", gtile.Q, gtile.R); err != nil {
		t.Fatalf("goose eclipse: %v", err)
	}
	if got := ge.Divine.Piety[gc.ID]; math.Abs(got-(50-8)) > 1e-6 {
		t.Errorf("regular curse piety = %v, want 42", got)
	}
	if got, want := ge.Divine.Wrath, 8.0; math.Abs(got-want) > 1e-6 {
		t.Errorf("regular wrath delta = %v, want %v", got, want)
	}

	// Древний: пророчества дешевле (а не дороже), благочестие сильнее влияет
	// на доход веры, а штрафы благочестия на 20% слабее.
	ae := divine25Engine(t, "ancient")
	prophet := mustPower(t, "prophet")
	if cost := ae.DivinePowerCost(prophet); cost >= prophet.Cost {
		t.Errorf("ancient prophet cost = %v, want cheaper than %v", cost, prophet.Cost)
	}
	ac, atile := divine25FirstCountry(ae)
	ae.Divine.Piety[ac.ID] = 50
	if _, err := ae.CastDivinePower("eclipse", atile.Q, atile.R); err != nil {
		t.Fatalf("ancient eclipse: %v", err)
	}
	if got, want := ae.Divine.Piety[ac.ID], 50-8*0.8; math.Abs(got-want) > 1e-6 {
		t.Errorf("ancient curse piety = %v, want %v", got, want)
	}
	// Древний: рост благочестия с 10 до 100 даёт больший прирост веры, чем у Громовержца.
	delta := func(deity string) float64 {
		eng := divine25Engine(t, deity)
		for id := range eng.Divine.Piety {
			eng.Divine.Piety[id] = 10
		}
		eng.Time = 7
		lo := eng.DivineFaithPerDay()
		for id := range eng.Divine.Piety {
			eng.Divine.Piety[id] = 100
		}
		hi := eng.DivineFaithPerDay()
		return hi - lo
	}
	if dAncient, dThunder := delta("ancient"), delta("thunderer"); dAncient <= dThunder*1.5 {
		t.Errorf("ancient piety weight: delta=%v, thunderer delta=%v, want ~2x or more", dAncient, dThunder)
	}

	// Бог случайностей: доход веры за день колеблется (±25%) и после чуда
	// случается маленькая случайность.
	ce := divine25Engine(t, "chaos")
	cc, ctile := divine25FirstCountry(ce)
	seen := map[float64]bool{}
	for day := 1; day <= 12; day++ {
		ce.Time = day
		seen[ce.DivineFaithPerDay()] = true
	}
	if len(seen) < 2 {
		t.Errorf("chaos faith income must vary day to day, got %v", seen)
	}
	msg, err := ce.CastDivinePower("harvest", ctile.Q, ctile.R)
	if err != nil {
		t.Fatalf("chaos harvest: %v", err)
	}
	if !strings.Contains(msg, "Случайность") {
		t.Errorf("chaos quirk missing from message: %q (country %s)", msg, cc.Name)
	}
}

func TestDivine25RankPerks(t *testing.T) {
	e := divine25Engine(t, "great_goose")
	harvest := mustPower(t, "harvest")
	meteor := mustPower(t, "meteor")

	e.Divine.FaithEarned = 0
	if cd := e.DivineCooldown(harvest); cd != 20 {
		t.Errorf("rank 0 harvest cooldown = %d, want 20", cd)
	}
	if slots := e.DivinePrayerSlots(); slots != 3 {
		t.Errorf("rank 0 prayer slots = %d, want 3", slots)
	}

	e.Divine.FaithEarned = 150 // Дух
	if cd := e.DivineCooldown(harvest); cd != 18 {
		t.Errorf("rank 1 harvest cooldown = %d, want 18", cd)
	}
	if e.DivinePrayerSlots() != 3 {
		t.Errorf("rank 1 prayer slots = %d, want 3", e.DivinePrayerSlots())
	}
	if cd := e.DivineCooldown(meteor); cd != 31 {
		t.Errorf("rank 1 meteor cooldown = %d, want 31", cd)
	}

	e.Divine.FaithEarned = 500 // Божок
	if slots := e.DivinePrayerSlots(); slots != 4 {
		t.Errorf("rank 2 prayer slots = %d, want 4", slots)
	}
	e.Time = 11
	incomeRank2 := e.DivineFaithPerDay()

	e.Divine.FaithEarned = 1500 // Творец
	incomeRank3 := e.DivineFaithPerDay()
	if incomeRank3 <= incomeRank2*1.05 {
		t.Errorf("rank 3 faith bonus: rank2=%v rank3=%v", incomeRank2, incomeRank3)
	}

	e.Divine.FaithEarned = 4000 // Абсолют
	incomeRank4 := e.DivineFaithPerDay()
	if incomeRank4 <= incomeRank3*1.02 {
		t.Errorf("rank 4 faith bonus: rank3=%v rank4=%v", incomeRank3, incomeRank4)
	}
	if cd := e.DivineCooldown(meteor); cd != 15 {
		t.Errorf("rank 4 meteor cooldown = %d, want 15", cd)
	}
	if cd := e.DivineCooldown(harvest); cd != 18 {
		t.Errorf("rank 4 harvest cooldown = %d, want 18", cd)
	}
	for r := 0; r < 5; r++ {
		if DivineRankPerk(r) == "" {
			t.Errorf("rank %d perk text is empty", r)
		}
	}
	if DivineNextRankPerk(4) != "" {
		t.Error("no next perk after Absolute")
	}
	if !strings.Contains(DivineRankPerk(4), "Абсолют") {
		t.Errorf("rank 4 perk should mention Absolute: %q", DivineRankPerk(4))
	}
}

func TestDivine25PrayersLifecycle(t *testing.T) {
	e := divine25Engine(t, "great_goose")
	divine25MakeNeedy(e)
	d := e.Divine
	d.FaithEarned = 150 // ранг «Дух»: открыты целительные и торговые силы

	e.Time = 5
	e.processDivine()
	if len(d.Prayers) != 3 {
		t.Fatalf("prayers generated = %d, want 3", len(d.Prayers))
	}
	if d.LastPrayerDay != 5 {
		t.Errorf("lastPrayerDay = %d, want 5", d.LastPrayerDay)
	}
	ids := map[string]bool{}
	var harvest *DivinePrayer
	for i := range d.Prayers {
		p := &d.Prayers[i]
		if p.ID == "" || p.Title == "" || p.Text == "" || p.CountryName == "" || ids[p.ID] {
			t.Errorf("malformed prayer: %+v", *p)
		}
		ids[p.ID] = true
		if p.RewardFaith <= 0 || p.PenaltyPiety <= 0 || p.ExpiresDay != 5+DivinePrayerTTL {
			t.Errorf("prayer numbers wrong: %+v", *p)
		}
		if _, ok := LookupDivinePower(p.PowerID); !ok {
			t.Errorf("prayer power %q unknown", p.PowerID)
		}
		if p.PowerID == "harvest" && harvest == nil {
			harvest = p
		}
	}
	if harvest == nil {
		t.Fatalf("needy world must produce a harvest prayer: %+v", d.Prayers)
	}
	harvestID := harvest.ID
	harvestCountryID := harvest.CountryID
	prayerReward := harvest.RewardFaith

	// Ответ на молитву: чудо применяется, начисляются вера и благочестие, ропот падает.
	req := e.Countries[harvestCountryID]
	wheatBefore := resourceQuantity(req, "wheat")
	e.Divine.Piety[req.ID] = 20
	e.Divine.Wrath = 30
	d.Faith = 1000
	earnedBefore := d.FaithEarned
	msg, err := e.AnswerDivinePrayer(harvestID)
	if err != nil {
		t.Fatalf("AnswerDivinePrayer: %v", err)
	}
	if !strings.Contains(msg, "Молитва услышана") {
		t.Errorf("answer message = %q", msg)
	}
	if len(d.Prayers) != 2 || d.PrayersAnswered != 1 {
		t.Errorf("prayer not consumed: left=%d answered=%d", len(d.Prayers), d.PrayersAnswered)
	}
	if resourceQuantity(req, "wheat") <= wheatBefore {
		t.Errorf("harvest prayer did not add wheat: %v -> %v", wheatBefore, resourceQuantity(req, "wheat"))
	}
	// +8 от «Хлеба насущного», +2 от «Гусиной благодати», +4 за услышанную молитву.
	if got, want := d.Piety[req.ID], 34.0; math.Abs(got-want) > 1e-6 {
		t.Errorf("requester piety after prayer reward = %v, want %v", got, want)
	}
	if !(d.FaithEarned-earnedBefore >= prayerReward) {
		t.Errorf("prayer reward not credited: earned +%v, want >= %v", d.FaithEarned-earnedBefore, prayerReward)
	}
	if got, want := d.Wrath, 30.0-3-6; math.Abs(got-want) > 1e-6 {
		t.Errorf("wrath after answered harvest prayer = %v, want %v", got, want)
	}

	// Повторный ответ на ту же молитву и неизвестная молитва — ошибки.
	if _, err := e.AnswerDivinePrayer(harvestID); err == nil {
		t.Error("answering consumed prayer must fail")
	}
	if _, err := e.AnswerDivinePrayer("nope"); err == nil {
		t.Error("unknown prayer must fail")
	}

	// Нехватка веры блокирует ответ.
	next := d.Prayers[0]
	d.Faith = 0
	if _, _, _, _, reason := e.DivinePrayerAvailable(next.ID); !strings.Contains(reason, "не хватает веры") {
		t.Errorf("faith shortage reason = %q", reason)
	}
	if _, err := e.AnswerDivinePrayer(next.ID); err == nil {
		t.Error("answer without faith must fail")
	}

	// Просроченная молитва списывается как проигнорированная и бьёт по благочестию.
	expired := d.Prayers[0]
	pid := expired.CountryID
	d.Piety[pid] = 50
	beforeIgnored := d.PrayersIgnored
	d.Prayers[1].ExpiresDay = expired.ExpiresDay + 100 // вторая молитва ещё ждёт
	e.Time = expired.ExpiresDay + 1
	e.expireDivinePrayers()
	if containsPrayerID(d.Prayers, expired.ID) {
		t.Error("expired prayer must be removed")
	}
	if d.PrayersIgnored != beforeIgnored+1 {
		t.Errorf("ignored counter = %d, want %d", d.PrayersIgnored, beforeIgnored+1)
	}
	if got, want := d.Piety[pid], 50-expired.PenaltyPiety; math.Abs(got-want) > 1e-6 {
		t.Errorf("expired prayer piety = %v, want %v", got, want)
	}

	// На ранге «Божок» слотов четыре.
	e2 := divine25Engine(t, "great_goose")
	divine25MakeNeedy(e2)
	e2.Divine.FaithEarned = 600
	e2.Time = 5
	e2.processDivine()
	if len(e2.Divine.Prayers) != 4 {
		t.Errorf("rank 2 prayer slots: generated %d, want 4", len(e2.Divine.Prayers))
	}

	// Детерминизм: два одинаковых мира получают одинаковые молитвы.
	run := func() []byte {
		eng := divine25Engine(t, "great_goose")
		divine25MakeNeedy(eng)
		for day := 1; day <= 12; day++ {
			eng.Time = day
			eng.processDivine()
		}
		data, err := json.Marshal(eng.Divine.Prayers)
		if err != nil {
			t.Fatalf("marshal prayers: %v", err)
		}
		return data
	}
	if a, b := run(), run(); string(a) != string(b) {
		t.Errorf("prayer generation must be deterministic:\n%s\n%s", a, b)
	}
}

func containsPrayerID(list []DivinePrayer, id string) bool {
	for _, p := range list {
		if p.ID == id {
			return true
		}
	}
	return false
}

func TestDivine25WrathAndFeats(t *testing.T) {
	e := divine25Engine(t, "great_goose")
	c, tile := divine25FirstCountry(e)
	d := e.Divine

	// Кары поднимают ропот, благословения опускают.
	if _, err := e.CastDivinePower("locusts", tile.Q, tile.R); err != nil {
		t.Fatalf("locusts: %v", err)
	}
	if math.Abs(d.Wrath-12) > 1e-6 {
		t.Errorf("wrath after locusts = %v, want 12", d.Wrath)
	}
	if _, err := e.CastDivinePower("eclipse", tile.Q, tile.R); err != nil {
		t.Fatalf("eclipse: %v", err)
	}
	if math.Abs(d.Wrath-20) > 1e-6 {
		t.Errorf("wrath after eclipse = %v, want 20", d.Wrath)
	}
	if _, err := e.CastDivinePower("harvest", tile.Q, tile.R); err != nil {
		t.Fatalf("harvest: %v", err)
	}
	if math.Abs(d.Wrath-17) > 1e-6 {
		t.Errorf("wrath after harvest = %v, want 17", d.Wrath)
	}

	// Ропот снижает доход веры и даёт словесную оценку.
	e.Time = 21
	d.Wrath = 0
	incomeLow := e.DivineFaithPerDay()
	d.Wrath = 100
	incomeHigh := e.DivineFaithPerDay()
	if math.Abs(incomeHigh-incomeLow*0.6) > 0.02 {
		t.Errorf("wrath 100 income = %v, want 0.6 * %v", incomeHigh, incomeLow)
	}
	if got := DivineWrathTitle(100); got != "Богохульная неделя" {
		t.Errorf("wrath title at 100 = %q", got)
	}
	if got := DivineWrathTitle(0); got != "Смертные довольны" {
		t.Errorf("wrath title at 0 = %q", got)
	}

	// Ропот спадает на 0.4 в день.
	d.Wrath = 10
	e.Time = 1
	e.processDivine()
	if math.Abs(d.Wrath-(10-DivineWrathDecay)) > 1e-6 {
		t.Errorf("wrath decay = %v, want %v", d.Wrath, 10-DivineWrathDecay)
	}

	// Высокий ропот ускоряет остывание благочестия.
	d.Piety[c.ID] = 50
	d.Wrath = 80
	e.Time = 10
	e.processDivine()
	if got, want := d.Piety[c.ID], 50-0.25-0.5; math.Abs(got-want) > 1e-6 {
		t.Errorf("high wrath piety drift = %v, want %v", got, want)
	}

	// Заслуги: первое деяние уже получено, проверяем остальные условия.
	if !containsString(d.FeatsDone, "first_miracle") {
		t.Errorf("first_miracle feat missing after casts: %v", d.FeatsDone)
	}
	if len(e.DivineFeatInfos()) != len(divineFeatDefs) {
		t.Errorf("feats catalog = %d, want %d", len(e.DivineFeatInfos()), len(divineFeatDefs))
	}
	featsBefore := len(d.FeatsDone)
	for _, def := range divinePowerDefs {
		if def.Category != "final" {
			d.UsedPowers[def.ID] = true
		}
	}
	d.MiraclesCast = 100
	d.PrayersAnswered = 10
	d.WarsEnded = 5
	d.CursesCast = 10
	d.PlaguesHealed = 3
	d.WrathPeak = 60
	d.Wrath = 5
	d.FaithEarned = 5000
	for id := range d.Piety {
		d.Piety[id] = 85
	}
	d.CommandmentsDone = make([]string, 0, len(divineCommandmentDefs))
	for _, cmd := range divineCommandmentDefs {
		d.CommandmentsDone = append(d.CommandmentsDone, cmd.ID)
	}
	d.EndingsSeen = []string{"golden_age", "apocalypse"}
	// 0.28: заслуги пантеона.
	d.PowerCasts["dispute"] = 1
	d.RivalFavor = 5
	d.ChosenPeopleEnabled = true
	d.ChosenCountryID = e.CountryIDs()[0]
	d.Piety[d.ChosenCountryID] = 95
	d.Scenario = "golden_path"
	d.ScenarioResult = "won"
	// 0.38: заслуги аватара, заветов, творения, лжепророков и Небесного суда.
	d.AvatarDescents = 3
	d.AvatarVisitedMax = 5
	d.AvatarMiracles = 10
	d.AvatarMartyrdom = 1
	d.CovenantsFulfilled = 3
	d.PeoplesCreated = 3
	d.LandConsecrated = 5
	d.RenamesDone = 1
	d.RivalChampionsExposed = 3
	d.ProdigiesSent = 5
	e.updateDivineFeats()
	infos := e.DivineFeatInfos()
	doneCount := 0
	for _, f := range infos {
		if f.Done {
			doneCount++
		}
	}
	if doneCount != len(infos) {
		var missing []string
		for _, f := range infos {
			if !f.Done {
				missing = append(missing, f.ID)
			}
		}
		t.Errorf("all feats must unlock in loaded state, missing %v (done=%d)", missing, doneCount)
	}
	if len(d.FeatsDone) <= featsBefore {
		t.Errorf("feats rewards not recorded: before=%d after=%d", featsBefore, len(d.FeatsDone))
	}
}

func TestDivine25MedievalIntegration(t *testing.T) {
	e := divine25Engine(t, "great_goose")
	c, tile := divine25FirstCountry(e)
	d := e.Divine
	d.FaithEarned = 150 // ранг «Дух»: открыто «Исцеление»
	c.Era = EraMedieval
	e.EnsureMedievalAge(c)
	c.MedievalStage = 3

	// «Исцеление» изгоняет средневековую Чёрную смерть и засчитывает её.
	c.PlagueActive = true
	c.PlagueDays = 12
	c.PlagueQuarantine = 4
	c.PlagueSeen = false
	d.Piety[c.ID] = 20
	e.Divine.Faith = 1000
	msg, err := e.CastDivinePower("heal", tile.Q, tile.R)
	if err != nil {
		t.Fatalf("heal: %v", err)
	}
	if c.PlagueActive || !c.PlagueSeen || c.PlagueQuarantine != 0 || c.PlagueDays != 0 {
		t.Errorf("heal must cure medieval plague: active=%v seen=%v q=%d days=%d", c.PlagueActive, c.PlagueSeen, c.PlagueQuarantine, c.PlagueDays)
	}
	if d.PlaguesHealed != 1 {
		t.Errorf("plagues healed = %d, want 1", d.PlaguesHealed)
	}
	if !strings.Contains(msg, "Чёрной смерти") {
		t.Errorf("heal message should mention plague cure: %q", msg)
	}

	// «Гусиная чума» запускает настоящую средневековую эпидемию.
	e2 := divine25Engine(t, "great_goose")
	c2, tile2 := divine25FirstCountry(e2)
	c2.Era = EraMedieval
	e2.EnsureMedievalAge(c2)
	c2.MedievalStage = 3
	c2.PlagueSeen = true // даже если страна уже переживала чуму, кара возвращает её
	d2 := e2.Divine
	d2.FaithEarned = 1000 // ранг «Божок» — открыта «Гусиная чума»
	msg, err = e2.CastDivinePower("plague", tile2.Q, tile2.R)
	if err != nil {
		t.Fatalf("plague cast: %v", err)
	}
	if !c2.PlagueActive || c2.PlagueDays != 0 || c2.PlagueQuarantined {
		t.Errorf("divine plague must start medieval plague: %+v", c2.PlagueActive)
	}
	if !strings.Contains(msg, "Чёрная смерть") {
		t.Errorf("plague message should mention Черная смерть: %q", msg)
	}

	// «Золотой век» изгоняет чуму и обнуляет ропот.
	d2.Faith = 5000
	d2.FaithEarned = 5000
	d2.Wrath = 55
	if _, err := e2.CastDivinePower("golden_age", -500, -500); err != nil {
		t.Fatalf("golden_age: %v", err)
	}
	if c2.PlagueActive {
		t.Error("golden age must end medieval plague")
	}
	if d2.Wrath != 0 {
		t.Errorf("golden age must reset wrath, got %v", d2.Wrath)
	}
	if !containsString(d2.EndingsSeen, "golden_age") {
		t.Errorf("golden_age must be recorded in EndingsSeen: %v", d2.EndingsSeen)
	}
	e2.DismissDivineEnding()

	// «Конец света» рушит последнюю твердыню и поднимает ропот до 100.
	c2.MedievalKeeps = []string{"goose_castle", "st_goose_cathedral", "wine_cellar"}
	d2.Faith = 5000
	if _, err := e2.CastDivinePower("apocalypse", -500, -500); err != nil {
		t.Fatalf("apocalypse: %v", err)
	}
	if len(c2.MedievalKeeps) != 2 {
		t.Errorf("apocalypse must destroy last keep, kept %v", c2.MedievalKeeps)
	}
	if d2.Wrath != 100 {
		t.Errorf("apocalypse wrath = %v, want 100", d2.Wrath)
	}
	if !containsString(d2.EndingsSeen, "apocalypse") {
		t.Errorf("apocalypse must be recorded in EndingsSeen: %v", d2.EndingsSeen)
	}

	// Святыни, монастыри и чума подпитывают благочестие.
	e3 := divine25Engine(t, "great_goose")
	c3, _ := divine25FirstCountry(e3)
	c3.Era = EraMedieval
	e3.EnsureMedievalAge(c3)
	c3.MedievalPath = "monks"
	c3.MedievalKeeps = []string{"st_goose_cathedral", "university"}
	c3.PlagueActive = true
	e3.Divine.Piety[c3.ID] = 30
	e3.Divine.LastPrayerDay = 8 // чтобы не генерировать молитвы в этот тик
	e3.Time = 10
	e3.processDivine()
	// 30 + 0.4 (монахи) + 0.3 (собор) + 0.15 (университет) + 0.5 (чума) − 0.25 (остывание Гуся) = 31.1
	if got := e3.Divine.Piety[c3.ID]; math.Abs(got-31.1) > 1e-6 {
		t.Errorf("pious medieval country piety = %v, want 31.1", got)
	}
	// Во время чумы должны появляться молитвы об исцелении: делаем
	// единственной нуждающейся страной ту, что поражена Чёрной смертью.
	for _, id := range e3.CountryIDs() {
		cc := e3.Countries[id]
		if cc == nil {
			continue
		}
		cc.Population = 1000
		cc.Treasury = 100
		if cc.Resources["wheat"] == nil {
			cc.Resources["wheat"] = &Resource{Name: "Пшеница", Price: 1}
		}
		cc.Resources["wheat"].Quantity = 500
	}
	c3.Population = 1000
	c3.Treasury = 100
	c3.Resources["wheat"].Quantity = 500
	e3.Divine.Prayers = nil
	e3.Divine.LastPrayerDay = 0
	e3.Time = 20
	e3.processDivine()
	foundHeal := false
	for _, p := range e3.Divine.Prayers {
		if p.Need == "heal" && p.CountryID == c3.ID {
			foundHeal = true
		}
	}
	if !foundHeal {
		t.Errorf("plague-ridden country should ask for healing: %+v", e3.Divine.Prayers)
	}
}
