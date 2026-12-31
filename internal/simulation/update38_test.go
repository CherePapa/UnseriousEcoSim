package simulation

import (
	"math"
	"strings"
	"testing"
)

func god38Engine(t *testing.T, deity string) *Engine {
	t.Helper()
	e := NewEngine(42)
	e.EnableGodMode(deity)
	e.EventsByEra = map[Era][]RandomEvent{}
	e.Divine.Faith = 1000
	e.Divine.FaithEarned = 600 // ранг «Дух» — аватар и «Освятить землю» открыты
	return e
}

func god38FreeLand(e *Engine) *Tile {
	for _, t := range e.World.Tiles {
		if t != nil && t.Terrain != TerrainSea && t.Owner == "" {
			return t
		}
	}
	return nil
}

func god38OwnedTile(e *Engine, c *Country) *Tile {
	if t := e.CapitalTile(c); t != nil {
		return t
	}
	if ts := e.World.TilesByOwner(c.ID); len(ts) > 0 {
		return ts[0]
	}
	return nil
}

func god38SetPiety(e *Engine, v float64) {
	for id := range e.Divine.Piety {
		e.Divine.Piety[id] = v
	}
}

func god38FindOfferTime(e *Engine, countryID, kind string) int {
	for day := 60; day < 2000; day += DivineCovenantOfferSpan {
		e.Time = day
		for _, off := range e.DivineCovenantOffers(countryID) {
			if off.Kind == kind {
				return day
			}
		}
	}
	return -1
}

func TestDivine38Catalog(t *testing.T) {
	if got := len(DivinePowers()); got != 19 {
		t.Errorf("powers = %d, want 19 (17 + create_people + consecrate)", got)
	}
	for _, id := range []string{"create_people", "consecrate"} {
		def, ok := LookupDivinePower(id)
		if !ok || def.Category != "creation" {
			t.Errorf("power %q missing or not in creation category: %+v", id, def)
		}
	}
	if DivineCategoryTitle("creation") != "Творение" {
		t.Errorf("creation category title = %q", DivineCategoryTitle("creation"))
	}
	if got := len(DivineScenarios()); got != 6 {
		t.Errorf("scenarios = %d, want 6", got)
	}
	if _, ok := LookupDivineScenario("second_coming"); !ok {
		t.Error("second_coming scenario missing")
	}
	if got := len(divineFeatDefs); got != 32 {
		t.Errorf("feats = %d, want 32", got)
	}
	if got := len(DivineCovenantDefs()); got != 6 {
		t.Errorf("covenants = %d, want 6", got)
	}
	if got := len(DivineProdigies()); got != 3 {
		t.Errorf("prodigies = %d, want 3", got)
	}
}

func TestDivine38AvatarLifecycle(t *testing.T) {
	e := god38Engine(t, "great_goose")
	d := e.Divine
	c, capTile := divine25FirstCountry(e)
	other := e.Countries[e.CountryIDs()[1]]
	if capTile == nil || other == nil {
		t.Fatal("no countries/capitals")
	}
	// Ранг «Искра» не пускает аватара в мир.
	d.FaithEarned = 0
	if _, reason := e.DivineAvatarAvailable(c.ID); !strings.Contains(reason, "Дух") {
		t.Errorf("rank gate reason = %q, want mention of Дух", reason)
	}
	d.FaithEarned = 600
	if cost := e.DivineAvatarCost(); cost != 60 {
		t.Errorf("great goose avatar cost = %v, want 60", cost)
	}
	d.Piety[c.ID] = 50
	loyaltyBefore := map[string]float64{}
	for _, st := range c.Estates {
		loyaltyBefore[st.ID] = st.Loyalty
	}
	faithBefore := d.Faith
	msg, err := e.DescendAvatar(c.ID)
	if err != nil {
		t.Fatalf("DescendAvatar: %v", err)
	}
	if !strings.Contains(msg, c.Name) {
		t.Errorf("descend message must mention host: %q", msg)
	}
	if !d.AvatarActive || d.AvatarCountryID != c.ID || d.AvatarTileQ != capTile.Q || d.AvatarTileR != capTile.R {
		t.Errorf("avatar state wrong: active=%v host=%q tile=((%d;%d)) want ((%d;%d))", d.AvatarActive, d.AvatarCountryID, d.AvatarTileQ, d.AvatarTileR, capTile.Q, capTile.R)
	}
	// −60 веры за сошествие и +20 за первую заслугу «Ноготочки на земле».
	if d.Faith != faithBefore-60+20 {
		t.Errorf("faith after descent = %v, want %v (cost 60, feat +20)", d.Faith, faithBefore-60+20)
	}
	if !containsString(d.FeatsDone, "first_descent") {
		t.Errorf("first_descent feat not awarded: %v", d.FeatsDone)
	}
	if d.AvatarDescents != 1 || len(d.AvatarVisited) != 1 || d.AvatarVisitedMax != 1 || d.AvatarArrivedDay != e.Time {
		t.Errorf("descent counters wrong: descents=%d visited=%v max=%d arrived=%d time=%d", d.AvatarDescents, d.AvatarVisited, d.AvatarVisitedMax, d.AvatarArrivedDay, e.Time)
	}
	if got, want := d.Piety[c.ID], 52.0; math.Abs(got-want) > 1e-6 {
		t.Errorf("arrival piety = %v, want %v (+2)", got, want)
	}
	for _, st := range c.Estates {
		if math.Abs(st.Loyalty-(loyaltyBefore[st.ID]+2)) > 1e-6 {
			t.Errorf("estate %s loyalty = %v, want %v (+2)", st.ID, st.Loyalty, loyaltyBefore[st.ID]+2)
		}
	}
	// Повторное сошествие невозможно, пока аватар в мире.
	if _, err := e.DescendAvatar(other.ID); err == nil {
		t.Error("second descent must fail while avatar is active")
	}

	// Ручное направление: 20 веры, гостья в другой стране, кулдаун 10 дней.
	d.Faith = 100
	d.Piety[other.ID] = 55
	otherLoyaltyBefore := map[string]float64{}
	for _, st := range other.Estates {
		otherLoyaltyBefore[st.ID] = st.Loyalty
	}
	msg, err = e.MoveAvatarTo(other.ID)
	if err != nil {
		t.Fatalf("MoveAvatarTo: %v", err)
	}
	if d.AvatarCountryID != other.ID || d.Faith != 80 || len(d.AvatarVisited) != 2 || d.AvatarVisitedMax != 2 {
		t.Errorf("direct move state wrong: host=%q faith=%v visited=%v max=%d", d.AvatarCountryID, d.Faith, d.AvatarVisited, d.AvatarVisitedMax)
	}
	if !strings.Contains(msg, other.Name) {
		t.Errorf("move message must mention target: %q", msg)
	}
	if _, err := e.MoveAvatarTo(c.ID); err == nil || !strings.Contains(err.Error(), "недавно") {
		t.Errorf("direct move cooldown not enforced: %v", err)
	}
	if _, err := e.MoveAvatarTo(other.ID); err == nil {
		t.Error("moving avatar to the same country must fail")
	}

	// Автопаломничество: раз в 15 дней к соседу с самым низким благочестием.
	e2 := god38Engine(t, "great_goose")
	d2 := e2.Divine
	host, _ := divine25FirstCountry(e2)
	hostID := host.ID
	d2.Piety[hostID] = 70
	var neigh []string
	for _, id := range e2.neighboursOf(hostID) {
		if e2.Countries[id] != nil && id != hostID {
			neigh = append(neigh, id)
		}
	}
	if len(neigh) == 0 {
		t.Skip("seed has no neighbours")
	}
	for i, id := range neigh {
		d2.Piety[id] = 40 + float64(i*7)
	}
	lowest := neigh[0]
	d2.Piety[lowest] = 30
	e2.Time = 0
	if _, err := e2.DescendAvatar(hostID); err != nil {
		t.Fatalf("descend for pilgrimage: %v", err)
	}
	e2.Time = DivineAvatarMoveEvery
	e2.processDivineAvatar()
	if !d2.AvatarActive {
		t.Fatalf("avatar unexpectedly left during pilgrimage")
	}
	if d2.AvatarCountryID != lowest {
		t.Errorf("auto pilgrimage host = %q, want lowest-piety neighbour %q", d2.AvatarCountryID, lowest)
	}
	if len(d2.AvatarVisited) != 2 || d2.AvatarVisitedMax != 2 {
		t.Errorf("pilgrimage visited = %v max=%d, want 2/2", d2.AvatarVisited, d2.AvatarVisitedMax)
	}

	// Великий Гусь освобождает от налогов? Нет — от лишней веры: возврат и кулдаун.
	e3 := god38Engine(t, "great_goose")
	d3 := e3.Divine
	c3, _ := divine25FirstCountry(e3)
	d3.Piety[c3.ID] = 50
	if _, err := e3.DescendAvatar(c3.ID); err != nil {
		t.Fatalf("descend for ascend: %v", err)
	}
	laughBefore := c3.LaughPoints
	if _, err := e3.AscendAvatar(); err != nil {
		t.Fatalf("AscendAvatar: %v", err)
	}
	if d3.AvatarActive || d3.AvatarCooldown != DivineAvatarAscendCooldown {
		t.Errorf("ascend state: active=%v cooldown=%d", d3.AvatarActive, d3.AvatarCooldown)
	}
	if c3.LaughPoints != laughBefore+3 {
		t.Errorf("ascend laugh = %v, want %v", c3.LaughPoints, laughBefore+3)
	}
	if _, err := e3.DescendAvatar(c3.ID); err == nil || !strings.Contains(err.Error(), "отдыхает") {
		t.Errorf("cooldown after ascend not enforced: %v", err)
	}
	for i := 0; i < DivineAvatarAscendCooldown; i++ {
		e3.processDivineAvatar()
	}
	if d3.AvatarCooldown != 0 {
		t.Errorf("avatar cooldown after %d ticks = %d, want 0", DivineAvatarAscendCooldown, d3.AvatarCooldown)
	}
}

func TestDivine38AvatarPersecutionMartyrAndBonuses(t *testing.T) {
	// Гонения при благочестии ниже порога (8).
	e := god38Engine(t, "great_goose")
	d := e.Divine
	c, _ := divine25FirstCountry(e)
	d.Piety[c.ID] = 50
	if _, err := e.DescendAvatar(c.ID); err != nil {
		t.Fatalf("descend: %v", err)
	}
	d.Piety[c.ID] = 7
	wrathBefore := d.Wrath
	e.processDivineAvatar()
	if d.AvatarActive || d.AvatarCooldown != DivineAvatarPersecuteCD || d.AvatarPersecutions != 1 {
		t.Errorf("persecution state: active=%v cooldown=%d persecutions=%d", d.AvatarActive, d.AvatarCooldown, d.AvatarPersecutions)
	}
	if got := d.Piety[c.ID]; math.Abs(got-2) > 1e-6 {
		t.Errorf("persecution piety = %v, want 2 (7-5)", got)
	}
	if d.Wrath <= wrathBefore {
		t.Errorf("persecution must raise wrath: %v -> %v", wrathBefore, d.Wrath)
	}

	// Мученичество при потере столицы.
	e2 := god38Engine(t, "great_goose")
	d2 := e2.Divine
	c2, _ := divine25FirstCountry(e2)
	d2.Piety[c2.ID] = 50
	if _, err := e2.DescendAvatar(c2.ID); err != nil {
		t.Fatalf("descend martyr: %v", err)
	}
	d2.RivalFavor = 60 // чтобы −5 не задело заслугу «Победитель в споре»
	faithBefore := d2.Faith
	laughBefore := c2.LaughPoints
	pietyBefore := d2.Piety[c2.ID]
	capTile := e2.CapitalTile(c2)
	if capTile == nil {
		t.Fatal("no capital tile for martyrdom test")
	}
	other := e2.Countries[e2.CountryIDs()[1]]
	capTile.Owner = other.ID // столица захвачена врагом
	e2.World.InvalidateIndex()
	e2.relocateCapital(c2)
	e2.processDivineAvatar()
	if d2.AvatarActive || d2.AvatarCooldown != DivineAvatarMartyrCooldown || d2.AvatarMartyrdom != 1 {
		t.Errorf("martyrdom state: active=%v cooldown=%d martyrdom=%d", d2.AvatarActive, d2.AvatarCooldown, d2.AvatarMartyrdom)
	}
	// +30 за мученичество и +40 за заслугу «Мученик».
	if d2.Faith != faithBefore+30+40 {
		t.Errorf("martyrdom faith = %v, want %v (+30 martyrdom, +40 feat)", d2.Faith, faithBefore+30+40)
	}
	if c2.LaughPoints != laughBefore+15 {
		t.Errorf("martyrdom laugh = %v, want %v", c2.LaughPoints, laughBefore+15)
	}
	if got, want := d2.Piety[c2.ID], pietyBefore+8; math.Abs(got-want) > 1e-6 {
		t.Errorf("martyrdom piety = %v, want %v", got, want)
	}

	// Добровольный перенос столицы (гекс не потерян) не убивает аватара.
	eRel := god38Engine(t, "great_goose")
	dRel := eRel.Divine
	cRel, _ := divine25FirstCountry(eRel)
	dRel.Piety[cRel.ID] = 50
	if _, err := eRel.DescendAvatar(cRel.ID); err != nil {
		t.Fatalf("descend relocation: %v", err)
	}
	var secondTile *Tile
	for _, tl := range eRel.World.TilesByOwner(cRel.ID) {
		if tl != nil && (tl.Q != cRel.CapitalQ || tl.R != cRel.CapitalR) {
			secondTile = tl
			break
		}
	}
	if secondTile != nil {
		cRel.CapitalQ, cRel.CapitalR = secondTile.Q, secondTile.R
		eRel.processDivineAvatar()
		if !dRel.AvatarActive {
			t.Error("voluntary capital relocation must not martyr the avatar")
		}
	}

	// Благословения рядом с аватаром: скидка 20% и +1 благочестия.
	e3 := god38Engine(t, "great_goose")
	d3 := e3.Divine
	c3, tile3 := divine25FirstCountry(e3)
	d3.Piety[c3.ID] = 30
	if _, err := e3.DescendAvatar(c3.ID); err != nil {
		t.Fatalf("descend bless: %v", err)
	}
	// Заранее закрываем первую заповедь и первую заслугу, чтобы не мешали замеру.
	d3.MiraclesCast = 1
	e3.updateDivineCommandments()
	e3.updateDivineFeats()
	d3.Faith = 1000
	d3.Piety[c3.ID] = 30
	harvest, _ := LookupDivinePower("harvest")
	costFor := e3.DivinePowerCostFor(harvest, tile3.Q, tile3.R)
	baseCost := e3.DivinePowerCost(harvest)
	if costFor >= baseCost || costFor != math.Round(baseCost*0.8) {
		t.Errorf("avatar blessing cost = %v, want 80%% of base %v", costFor, baseCost)
	}
	faithBefore3 := d3.Faith
	msg, err := e3.CastDivinePower("harvest", tile3.Q, tile3.R)
	if err != nil {
		t.Fatalf("cast harvest near avatar: %v", err)
	}
	if d3.Faith != faithBefore3-costFor {
		t.Errorf("faith spent = %v, want discounted %v (base %v)", faithBefore3-d3.Faith, costFor, baseCost)
	}
	// +8 от «Хлеба насущного», +2 пассивка Великого Гуся, +1 аватар рядом.
	if got, want := d3.Piety[c3.ID], 41.0; math.Abs(got-want) > 1e-6 {
		t.Errorf("piety near avatar = %v, want %v", got, want)
	}
	if d3.AvatarMiracles != 1 || !strings.Contains(msg, "Аватар рядом") {
		t.Errorf("avatar miracles = %d msg=%q", d3.AvatarMiracles, msg)
	}
	// Обычное благословение в другой стране без скидки.
	other3 := e3.Countries[e3.CountryIDs()[1]]
	d3.Cooldowns = map[string]int{}
	otherTile := e3.CapitalTile(other3)
	if got := e3.DivinePowerCostFor(harvest, otherTile.Q, otherTile.R); got != baseCost {
		t.Errorf("blessing outside avatar host = %v, want base %v", got, baseCost)
	}

	// Соперник не шепчет стране, где стоит аватар.
	e4 := god38Engine(t, "great_goose")
	d4 := e4.Divine
	c4, _ := divine25FirstCountry(e4)
	d4.Piety[c4.ID] = 60
	if _, err := e4.DescendAvatar(c4.ID); err != nil {
		t.Fatalf("descend rival: %v", err)
	}
	pietyBefore4 := d4.Piety[c4.ID]
	e4.rivalAct(d4)
	if math.Abs(d4.Piety[c4.ID]-pietyBefore4) > 1e-9 {
		t.Errorf("rival whispered avatar host: piety %v -> %v", pietyBefore4, d4.Piety[c4.ID])
	}

	// Конец света возвращает аватара на небеса.
	e5 := god38Engine(t, "great_goose")
	d5 := e5.Divine
	c5, _ := divine25FirstCountry(e5)
	d5.Piety[c5.ID] = 50
	if _, err := e5.DescendAvatar(c5.ID); err != nil {
		t.Fatalf("descend ending: %v", err)
	}
	d5.Faith = 10000
	d5.FaithEarned = 5000
	if _, err := e5.CastDivinePower("apocalypse", 0, 0); err != nil {
		t.Fatalf("apocalypse: %v", err)
	}
	if d5.AvatarActive {
		t.Error("ending must return the avatar to heaven")
	}
}

func TestDivine38Covenants(t *testing.T) {
	e := god38Engine(t, "great_goose")
	d := e.Divine
	ids := e.CountryIDs()
	if len(ids) < 3 {
		t.Fatal("need at least 3 countries")
	}
	c1, c2, c3 := e.Countries[ids[0]], e.Countries[ids[1]], e.Countries[ids[2]]
	god38SetPiety(e, 50)

	// Предложения: 3 штуки, детерминированы в пределах 15-дневного окна.
	e.Time = 60
	offersA := e.DivineCovenantOffers(c1.ID)
	offersB := e.DivineCovenantOffers(c1.ID)
	if len(offersA) == 0 || len(offersA) > 3 {
		t.Fatalf("offers count = %d, want 1..3", len(offersA))
	}
	for i := range offersA {
		if offersA[i].Kind != offersB[i].Kind {
			t.Errorf("offers not deterministic: %v vs %v", offersA[i].Kind, offersB[i].Kind)
		}
		if offersA[i].Title == "" || offersA[i].Condition == "" || offersA[i].Reward == "" {
			t.Errorf("offer missing text: %+v", offersA[i])
		}
	}
	// Завет верности городов не предлагается стране без городов (в начале партии их нет).
	hasCity := false
	for _, tile := range e.World.TilesByOwner(c1.ID) {
		if tile.City > 0 && tile.CityLoyaltyInit {
			hasCity = true
		}
	}
	if !hasCity {
		for _, off := range offersA {
			if off.Kind == "loyalty" {
				t.Errorf("loyalty covenant offered to a country without cities: %+v", off)
			}
		}
	}

	// Низкое благочестие не даёт заключить завет.
	lowPiety := e.Countries[ids[len(ids)-1]]
	d.Piety[lowPiety.ID] = 5
	d.Faith = 100
	e.Time = 60
	for _, off := range e.DivineCovenantOffers(lowPiety.ID) {
		if off.CanSeal || !strings.Contains(off.Reason, "глух") {
			t.Errorf("low piety offer must be locked with reason, got %+v", off)
		}
	}
	if _, err := e.SealDivineCovenant(lowPiety.ID, e.DivineCovenantOffers(lowPiety.ID)[0].Kind); err == nil {
		t.Error("sealing with low piety must fail")
	}

	// Заключаем первый завет.
	e.Time = 60
	d.Faith = 500
	offers := e.DivineCovenantOffers(c1.ID)
	if len(offers) == 0 {
		t.Fatal("no offers for c1")
	}
	kind := offers[0].Kind
	msg, err := e.SealDivineCovenant(c1.ID, kind)
	if err != nil {
		t.Fatalf("SealDivineCovenant: %v", err)
	}
	if !strings.Contains(msg, DivineCovenantTitle(kind)) {
		t.Errorf("seal message missing title: %q", msg)
	}
	if len(d.Covenants) != 1 || d.Covenants[0].CountryID != c1.ID || d.Covenants[0].Kind != kind {
		t.Errorf("covenant not stored: %+v", d.Covenants)
	}
	if d.Covenants[0].EndsDay != e.Time+DivineCovenantDays {
		t.Errorf("covenant end day = %d, want %d", d.Covenants[0].EndsDay, e.Time+DivineCovenantDays)
	}
	if d.CovenantsSealed != 1 || d.Faith != 480 {
		t.Errorf("sealed=%d faith=%v, want 1 and 480", d.CovenantsSealed, d.Faith)
	}
	if _, err := e.SealDivineCovenant(c1.ID, kind); err == nil {
		t.Error("second active covenant for the same country must fail")
	}
	// Второй завет со второй страной.
	offers2 := e.DivineCovenantOffers(c2.ID)
	if _, err := e.SealDivineCovenant(c2.ID, offers2[0].Kind); err != nil {
		t.Fatalf("second covenant: %v", err)
	}
	// Третий активный завет запрещён.
	offers3 := e.DivineCovenantOffers(c3.ID)
	if len(offers3) > 0 && offers3[0].CanSeal {
		t.Errorf("third covenant must be locked by active limit: %+v", offers3[0])
	}
	if _, err := e.SealDivineCovenant(c3.ID, offers3[0].Kind); err == nil || !strings.Contains(err.Error(), "завета") {
		t.Errorf("third covenant error = %v, want active limit", err)
	}
	// 0.38 fix: даже если условие уже выполнено/провалено, завет ждёт конца срока.
	e.processDivineCovenants()
	if len(d.Covenants) != 2 || d.CovenantsFulfilled != 0 || d.CovenantsBroken != 0 {
		t.Errorf("covenants must stay active until day 60: active=%d fulfilled=%d broken=%d", len(d.Covenants), d.CovenantsFulfilled, d.CovenantsBroken)
	}
	views := e.DivineCovenantViews()
	if len(views) != 2 || views[0].Title == "" || !views[0].OnTrack {
		t.Errorf("covenant views wrong: %+v", views)
	}

	// Исполненный завет мудрости: +30 веры, +10 благочестия, +5 смеха.
	e2 := god38Engine(t, "great_goose")
	d2 := e2.Divine
	cw := e2.Countries[e2.CountryIDs()[0]]
	d2.Piety[cw.ID] = 40
	d2.Faith = 100
	d2.Covenants = []*DivineCovenant{{ID: "t_wis", CountryID: cw.ID, Kind: "wisdom", StartedDay: 0, EndsDay: 60, TechsAtStart: len(cw.Techs)}}
	cw.Techs = append(cw.Techs, "fire")
	cw.LaughPoints = 0
	e2.Time = 30
	e2.processDivineCovenants()
	if len(d2.Covenants) != 1 || d2.CovenantsFulfilled != 0 {
		t.Errorf("wisdom covenant must not resolve on day 30: active=%d fulfilled=%d", len(d2.Covenants), d2.CovenantsFulfilled)
	}
	e2.Time = 60
	e2.processDivineCovenants()
	if d2.CovenantsFulfilled != 1 || len(d2.Covenants) != 0 {
		t.Errorf("wisdom covenant not resolved: fulfilled=%d active=%d", d2.CovenantsFulfilled, len(d2.Covenants))
	}
	if d2.Faith != 130 || math.Abs(d2.Piety[cw.ID]-50) > 1e-6 || cw.LaughPoints != 5 {
		t.Errorf("wisdom reward wrong: faith=%v piety=%v laugh=%v", d2.Faith, d2.Piety[cw.ID], cw.LaughPoints)
	}
	if d2.Cooldowns["covenant:"+cw.ID] != DivineCovenantCooldown {
		t.Errorf("covenant cooldown = %d, want %d", d2.Cooldowns["covenant:"+cw.ID], DivineCovenantCooldown)
	}

	// Нарушенный завет довольства: благочестие −8, ропот +3.
	e3 := god38Engine(t, "great_goose")
	d3 := e3.Divine
	cb := e3.Countries[e3.CountryIDs()[0]]
	d3.Piety[cb.ID] = 40
	for _, st := range cb.Estates {
		st.Loyalty = 30
	}
	d3.Covenants = []*DivineCovenant{{ID: "t_con", CountryID: cb.ID, Kind: "contentment", StartedDay: 0, EndsDay: 60}}
	e3.Time = 60
	e3.processDivineCovenants()
	if d3.CovenantsBroken != 1 || len(d3.Covenants) != 0 {
		t.Errorf("contentment covenant not broken: broken=%d active=%d", d3.CovenantsBroken, len(d3.Covenants))
	}
	if math.Abs(d3.Piety[cb.ID]-32) > 1e-6 || math.Abs(d3.Wrath-3) > 1e-6 {
		t.Errorf("broken covenant penalty: piety=%v wrath=%v, want 32 and 3", d3.Piety[cb.ID], d3.Wrath)
	}

	// Завет мира: новая война ломает его досрочно, а сам завет блокирует войны ИИ.
	e4 := god38Engine(t, "great_goose")
	d4 := e4.Divine
	cp, enemy := e4.Countries[e4.CountryIDs()[0]], e4.Countries[e4.CountryIDs()[1]]
	d4.Piety[cp.ID] = 40
	d4.Covenants = []*DivineCovenant{{ID: "t_peace", CountryID: cp.ID, Kind: "peace", StartedDay: e4.Time, EndsDay: e4.Time + 60, WarsSnapshot: e4.covenantWarTokens(cp.ID)}}
	if !e4.divineCovenantBlocksWar(cp.ID) {
		t.Fatal("peace covenant must block AI wars")
	}
	if e4.divineCovenantBlocksWar(enemy.ID) {
		t.Error("peace covenant must not block other countries")
	}
	if err := e4.declareWarInternal(cp.ID, enemy.ID, true); err != nil {
		t.Fatalf("declare war: %v", err)
	}
	e4.Time = 10
	e4.processDivineCovenants()
	if d4.CovenantsBroken != 1 || len(d4.Covenants) != 0 {
		t.Errorf("peace covenant must break on a new war: broken=%d active=%d", d4.CovenantsBroken, len(d4.Covenants))
	}
	// Мирный завет без новых войн исполняется в срок.
	e5 := god38Engine(t, "great_goose")
	d5 := e5.Divine
	cp5 := e5.Countries[e5.CountryIDs()[0]]
	d5.Piety[cp5.ID] = 40
	d5.Covenants = []*DivineCovenant{{ID: "t_peace2", CountryID: cp5.ID, Kind: "peace", StartedDay: 0, EndsDay: 60, WarsSnapshot: e5.covenantWarTokens(cp5.ID)}}
	e5.Time = 10
	e5.processDivineCovenants()
	if len(d5.Covenants) != 1 || d5.CovenantsFulfilled != 0 {
		t.Errorf("peace covenant must not resolve on day 10: active=%d fulfilled=%d", len(d5.Covenants), d5.CovenantsFulfilled)
	}
	e5.Time = 60
	e5.processDivineCovenants()
	if d5.CovenantsFulfilled != 1 || len(d5.Covenants) != 0 {
		t.Errorf("peace covenant must be fulfilled: fulfilled=%d active=%d", d5.CovenantsFulfilled, len(d5.Covenants))
	}
}

func TestDivine38Creator(t *testing.T) {
	e := god38Engine(t, "great_goose")
	d := e.Divine
	d.FaithEarned = 2000 // «Божок»: открыто «Сотворить народ»
	d.Faith = 5000
	free := god38FreeLand(e)
	if free == nil {
		t.Skip("no free land in seed")
	}
	before := len(e.Countries)
	tribePop := 0
	if free.Tribe != nil {
		tribePop = free.Tribe.Population
	}
	msg, err := e.CastDivinePower("create_people", free.Q, free.R)
	if err != nil {
		t.Fatalf("create_people: %v", err)
	}
	if len(e.Countries) != before+1 {
		t.Fatalf("countries = %d, want %d", len(e.Countries), before+1)
	}
	if free.Owner == "" || free.City <= 0 || free.CityName == "" {
		t.Errorf("new people tile not settled: owner=%q city=%d name=%q", free.Owner, free.City, free.CityName)
	}
	nc := e.Countries[free.Owner]
	if nc == nil {
		t.Fatal("new country missing")
	}
	if nc.Population != 2500+tribePop || nc.CapitalQ != free.Q || nc.CapitalR != free.R || !nc.HasCapital {
		t.Errorf("new country stats wrong: pop=%d (want %d) capital=%d;%d (want %d;%d) has=%v", nc.Population, 2500+tribePop, nc.CapitalQ, nc.CapitalR, free.Q, free.R, nc.HasCapital)
	}
	if free.Tribe != nil {
		t.Errorf("tribe must join the new people: %+v", free.Tribe)
	}
	if len(nc.Estates) == 0 || nc.Ruler == nil || len(e.World.TilesByOwner(nc.ID)) != 1 {
		t.Errorf("new country incomplete: estates=%d ruler=%v tiles=%d", len(nc.Estates), nc.Ruler != nil, len(e.World.TilesByOwner(nc.ID)))
	}
	if math.Abs(d.Piety[nc.ID]-65) > 1e-6 || d.PeoplesCreated != 1 {
		t.Errorf("new people piety=%v created=%d, want 65 and 1", d.Piety[nc.ID], d.PeoplesCreated)
	}
	if !strings.Contains(msg, nc.Name) {
		t.Errorf("create message missing name: %q", msg)
	}
	// На занятой земле — отказ.
	d.Cooldowns = map[string]int{}
	if _, err := e.CastDivinePower("create_people", free.Q, free.R); err == nil {
		t.Error("creating a people on an owned tile must fail")
	}
	// Предел — 3 народа.
	for i := 0; i < 2; i++ {
		next := god38FreeLand(e)
		if next == nil {
			t.Skip("no more free land")
		}
		d.Cooldowns = map[string]int{}
		if _, err := e.CastDivinePower("create_people", next.Q, next.R); err != nil {
			t.Fatalf("create_people #%d: %v", i+2, err)
		}
	}
	if d.PeoplesCreated != 3 {
		t.Fatalf("PeoplesCreated = %d, want 3", d.PeoplesCreated)
	}
	extra := god38FreeLand(e)
	if extra != nil {
		d.Cooldowns = map[string]int{}
		if _, err := e.CastDivinePower("create_people", extra.Q, extra.R); err == nil || !strings.Contains(err.Error(), "3 народов") {
			t.Errorf("fourth people must hit limit, got %v", err)
		}
	}

	// Освящение земли.
	e2 := god38Engine(t, "great_goose")
	d2 := e2.Divine
	c2, tile2 := divine25FirstCountry(e2)
	owned := god38OwnedTile(e2, c2)
	if owned == nil || tile2 == nil {
		t.Fatal("no owned tile")
	}
	d2.Piety[c2.ID] = 40
	faithRateBefore := e2.DivineFaithPerDay()
	laughBefore := c2.LaughPoints
	msg, err = e2.CastDivinePower("consecrate", owned.Q, owned.R)
	if err != nil {
		t.Fatalf("consecrate: %v", err)
	}
	if !owned.DivineHoly || d2.LandConsecrated != 1 {
		t.Errorf("holy state wrong: holy=%v count=%d", owned.DivineHoly, d2.LandConsecrated)
	}
	if math.Abs(d2.Piety[c2.ID]-48) > 1e-6 || c2.LaughPoints != laughBefore+3 {
		t.Errorf("consecrate reward wrong: piety=%v laugh=%v", d2.Piety[c2.ID], c2.LaughPoints)
	}
	if got := e2.DivineFaithPerDay(); got <= faithRateBefore {
		t.Errorf("holy site must boost faith income: %v -> %v", faithRateBefore, got)
	}
	if !strings.Contains(msg, "освящена") {
		t.Errorf("consecrate message = %q", msg)
	}
	d2.Cooldowns = map[string]int{}
	if _, err := e2.CastDivinePower("consecrate", owned.Q, owned.R); err == nil || !strings.Contains(err.Error(), "уже святая") {
		t.Errorf("double consecrate error = %v", err)
	}
	// Предел 12 святых земель.
	placed := 0
	for _, tl := range e2.World.Tiles {
		if tl == nil || tl.Terrain == TerrainSea || tl.DivineHoly {
			continue
		}
		tl.DivineHoly = true
		placed++
		if placed >= DivineConsecrateMax-1 {
			break
		}
	}
	d2.Cooldowns = map[string]int{}
	var extraTile *Tile
	for _, tl := range e2.World.Tiles {
		if tl != nil && tl.Terrain != TerrainSea && !tl.DivineHoly {
			extraTile = tl
			break
		}
	}
	if extraTile != nil {
		if _, err := e2.CastDivinePower("consecrate", extraTile.Q, extraTile.R); err == nil || !strings.Contains(err.Error(), "12") {
			t.Errorf("consecrate limit error = %v", err)
		}
	}

	// Наречение.
	e3 := god38Engine(t, "great_goose")
	d3 := e3.Divine
	c3 := e3.Countries[e3.CountryIDs()[0]]
	d3.Faith = 100
	oldName := c3.Name
	msg, err = e3.RenameDivineCountry(c3.ID, "  Новая   Гусяндия ")
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	// −15 веры за наречение и +20 за заслугу «Нарекатель».
	if c3.Name != "Новая Гусяндия" || d3.RenamesDone != 1 || d3.Faith != 105 {
		t.Errorf("rename result: name=%q renames=%d faith=%v, want 105", c3.Name, d3.RenamesDone, d3.Faith)
	}
	if !containsString(d3.FeatsDone, "namer") {
		t.Errorf("namer feat not awarded: %v", d3.FeatsDone)
	}
	if !strings.Contains(msg, oldName) || !strings.Contains(msg, "Новая Гусяндия") {
		t.Errorf("rename message = %q", msg)
	}
	if _, err := e3.RenameDivineCountry(c3.ID, "Другое имя"); err == nil || !strings.Contains(err.Error(), "канцелярия") {
		t.Errorf("rename cooldown not enforced: %v", err)
	}
	d3.Cooldowns = map[string]int{}
	if _, err := e3.RenameDivineCountry(c3.ID, "Я"); err == nil {
		t.Error("too short name must fail")
	}
	if _, err := e3.RenameDivineCountry(c3.ID, "Очень-очень-очень-длинное-имя-страны"); err == nil {
		t.Error("too long name must fail")
	}
	if _, err := e3.RenameDivineCountry(c3.ID, "Новая Гусяндия"); err == nil {
		t.Error("same name must fail")
	}
}

func TestDivine38SoulsAndProdigies(t *testing.T) {
	e := god38Engine(t, "great_goose")
	d := e.Divine
	rate := e.DivineSoulsPerDay()
	if rate < 0.5 {
		t.Errorf("souls per day = %v, want >= 0.5", rate)
	}
	e.processDivineSouls()
	if math.Abs(d.Souls-rate) > 1e-9 || math.Abs(d.SoulsEarned-rate) > 1e-9 {
		t.Errorf("souls accumulation = %v / %v, want %v", d.Souls, d.SoulsEarned, rate)
	}
	d.Souls = 0
	c := e.Countries[e.CountryIDs()[0]]
	if _, err := e.SendDivineProdigy(DivineProdigySage, c.ID); err == nil || !strings.Contains(err.Error(), "душ") {
		t.Errorf("no souls error = %v", err)
	}
	d.Souls = 100
	// Мудрец: исследование/изобретения, смех, благочестие, кулдаун.
	c.Research = ""
	c.InventionPoints = 0
	c.LaughPoints = 0
	d.Piety[c.ID] = 30
	msg, err := e.SendDivineProdigy(DivineProdigySage, c.ID)
	if err != nil {
		t.Fatalf("sage: %v", err)
	}
	if d.Souls != 80 || d.ProdigiesSent != 1 || c.InventionPoints != 15 || c.LaughPoints != 6 || math.Abs(d.Piety[c.ID]-36) > 1e-6 {
		t.Errorf("sage effects wrong: souls=%v sent=%d invent=%v laugh=%v piety=%v", d.Souls, d.ProdigiesSent, c.InventionPoints, c.LaughPoints, d.Piety[c.ID])
	}
	if d.Cooldowns["prodigy_sage"] != 20 {
		t.Errorf("sage cooldown = %d, want 20", d.Cooldowns["prodigy_sage"])
	}
	if !strings.Contains(msg, "Мудрец") || !strings.Contains(msg, c.Name) {
		t.Errorf("sage message = %q", msg)
	}
	if _, err := e.SendDivineProdigy(DivineProdigySage, c.ID); err == nil || !strings.Contains(err.Error(), "решение") {
		t.Errorf("prodigy cooldown error = %v", err)
	}
	d.Cooldowns = map[string]int{}
	// Пророк: благочестие +12, сословия +3, смех +5.
	d.Piety[c.ID] = 30
	c.LaughPoints = 0
	loyaltyBefore := map[string]float64{}
	for _, st := range c.Estates {
		st.Loyalty = 40
		loyaltyBefore[st.ID] = st.Loyalty
	}
	if _, err := e.SendDivineProdigy(DivineProdigyProphet, c.ID); err != nil {
		t.Fatalf("prophet: %v", err)
	}
	if math.Abs(d.Piety[c.ID]-42) > 1e-6 || c.LaughPoints != 5 {
		t.Errorf("prophet effects: piety=%v laugh=%v, want 42 and 5", d.Piety[c.ID], c.LaughPoints)
	}
	for _, st := range c.Estates {
		if math.Abs(st.Loyalty-(loyaltyBefore[st.ID]+3)) > 1e-6 {
			t.Errorf("prophet estate %s loyalty = %v, want %v", st.ID, st.Loyalty, loyaltyBefore[st.ID]+3)
		}
	}
	d.Cooldowns = map[string]int{}
	// Воитель: смех +3, благочестие +3.
	d.Piety[c.ID] = 30
	c.LaughPoints = 0
	if _, err := e.SendDivineProdigy(DivineProdigyWarrior, c.ID); err != nil {
		t.Fatalf("warrior: %v", err)
	}
	if math.Abs(d.Piety[c.ID]-33) > 1e-6 || c.LaughPoints != 3 {
		t.Errorf("warrior effects: piety=%v laugh=%v, want 33 and 3", d.Piety[c.ID], c.LaughPoints)
	}
	// Неизвестный вид и отсутствие страны.
	if _, err := e.SendDivineProdigy("nobody", c.ID); err == nil {
		t.Error("unknown prodigy must fail")
	}
	d.Cooldowns = map[string]int{}
	if _, err := e.SendDivineProdigy(DivineProdigySage, ""); err == nil {
		t.Error("prodigy without country must fail")
	}
}

func TestDivine38RivalChampion(t *testing.T) {
	e := god38Engine(t, "thunderer")
	d := e.Divine
	d.FaithEarned = 600
	d.RivalFavor = 20
	god38SetPiety(e, 55)
	lowest := e.Countries[e.CountryIDs()[2]]
	d.Piety[lowest.ID] = 25
	e.Time = DivineRivalChampionMinDay
	e.processDivineRivalChampion()
	if d.RivalChampionCountryID == "" || d.RivalChampionName == "" || d.RivalChampionDaysLeft != DivineRivalChampionDays {
		t.Fatalf("champion not spawned: country=%q name=%q days=%d", d.RivalChampionCountryID, d.RivalChampionName, d.RivalChampionDaysLeft)
	}
	if d.RivalChampionCountryID != lowest.ID {
		t.Errorf("champion country = %q, want lowest-piety %q", d.RivalChampionCountryID, lowest.ID)
	}
	info := e.DivineRivalChampionInfo()
	if !info.Active || info.Name != d.RivalChampionName || info.CountryName != lowest.Name {
		t.Errorf("champion info wrong: %+v", info)
	}
	// Каждые 10 дней: благочестие −2, влияние +1.
	e.Time = 40
	pietyBefore, favorBefore := d.Piety[lowest.ID], d.RivalFavor
	e.processDivineRivalChampion()
	if math.Abs(d.Piety[lowest.ID]-(pietyBefore-2)) > 1e-6 || math.Abs(d.RivalFavor-(favorBefore+1)) > 1e-6 {
		t.Errorf("champion drain wrong: piety %v -> %v, favor %v -> %v", pietyBefore, d.Piety[lowest.ID], favorBefore, d.RivalFavor)
	}
	// Аватар изобличает лжепророка при входе в его страну.
	d.Piety[lowest.ID] = 45
	host := e.Countries[e.CountryIDs()[0]]
	d.Piety[host.ID] = 60
	if _, err := e.DescendAvatar(host.ID); err != nil {
		t.Fatalf("descend to expose: %v", err)
	}
	d.Faith = 200
	d.AvatarLastDirectDay = -100
	d.Cooldowns = map[string]int{}
	if _, err := e.MoveAvatarTo(lowest.ID); err != nil {
		t.Fatalf("move avatar to champion country: %v", err)
	}
	if d.RivalChampionCountryID != "" || d.RivalChampionsExposed != 1 {
		t.Errorf("avatar must expose champion: country=%q exposed=%d", d.RivalChampionCountryID, d.RivalChampionsExposed)
	}
	if d.Piety[lowest.ID] < 50 {
		t.Errorf("exposed country piety = %v, want arrival +2 and exposure +5", d.Piety[lowest.ID])
	}

	// «Божественный диспут» тоже изобличает лжепророка.
	e2 := god38Engine(t, "thunderer")
	d2 := e2.Divine
	d2.FaithEarned = 600
	d2.Faith = 1000
	d2.RivalFavor = 30
	host2 := e2.Countries[e2.CountryIDs()[1]]
	d2.RivalChampionCountryID = host2.ID
	d2.RivalChampionName = "Фома Лжесвет"
	d2.RivalChampionDaysLeft = 40
	pietyBefore2 := d2.Piety[host2.ID]
	msg, err := e2.CastDivinePower("dispute", 0, 0)
	if err != nil {
		t.Fatalf("dispute: %v", err)
	}
	if d2.RivalChampionCountryID != "" || d2.RivalChampionsExposed != 1 {
		t.Errorf("dispute must expose champion: exposed=%d", d2.RivalChampionsExposed)
	}
	if !strings.Contains(msg, "Лжепророк") || !strings.Contains(msg, "изобличён") {
		t.Errorf("dispute message must mention exposed champion: %q", msg)
	}
	if got := d2.Piety[host2.ID]; got <= pietyBefore2 {
		t.Errorf("dispute exposure must raise host piety: %v -> %v", pietyBefore2, got)
	}

	// Истечение срока и кулдаун.
	e3 := god38Engine(t, "thunderer")
	d3 := e3.Divine
	c3 := e3.Countries[e3.CountryIDs()[0]]
	d3.Piety[c3.ID] = 20
	d3.RivalChampionCountryID = c3.ID
	d3.RivalChampionName = "Гурий Тёмный"
	d3.RivalChampionDaysLeft = 1
	d3.RivalFavor = 30
	e3.Time = 101
	e3.processDivineRivalChampion()
	if d3.RivalChampionCountryID != "" || d3.RivalChampionCooldown != DivineRivalChampionCooldown {
		t.Errorf("expired champion: country=%q cooldown=%d", d3.RivalChampionCountryID, d3.RivalChampionCooldown)
	}
	if d3.RivalFavor != 35 {
		t.Errorf("low piety host must feed rival favor to 35, got %v", d3.RivalFavor)
	}
}

func TestDivine38ScenarioSecondComing(t *testing.T) {
	e := god38Engine(t, "great_goose")
	d := e.Divine
	d.Scenario = "second_coming"
	d.AvatarDescents = 3
	ids := e.CountryIDs()
	god38SetPiety(e, 30)
	for i := 0; i < 3 && i < len(ids); i++ {
		d.Piety[ids[i]] = 85
	}
	cur, goal, text := DivineScenarioProgress(e, d)
	if cur != 6 || goal != 6 {
		t.Fatalf("second_coming progress = %d/%d (%s), want 6/6", cur, goal, text)
	}
	if !strings.Contains(text, "3/3") {
		t.Errorf("second_coming text = %q, want 3/3 mentions", text)
	}
	e.updateDivineScenario()
	if d.ScenarioResult != "won" {
		t.Errorf("second_coming result = %q, want won", d.ScenarioResult)
	}
	title, body := DivineScenarioResultInfo("second_coming", "won")
	if title == "" || body == "" {
		t.Error("second_coming result info missing")
	}
	// Провал: не хватает воплощений.
	e2 := god38Engine(t, "great_goose")
	d2 := e2.Divine
	d2.Scenario = "second_coming"
	d2.AvatarDescents = 2
	ids2 := e2.CountryIDs()
	god38SetPiety(e2, 30)
	for i := 0; i < 3 && i < len(ids2); i++ {
		d2.Piety[ids2[i]] = 85
	}
	if cur, goal, _ := DivineScenarioProgress(e2, d2); cur != 5 || goal != 6 {
		t.Errorf("second_coming partial progress = %d/%d, want 5/6", cur, goal)
	}
}

func TestDivine38AvatarLowPietyGuardAndPilgrimage(t *testing.T) {
	// Сошествие и ручное направление в страну с благочестием ниже порога (8) запрещены:
	// иначе аватара изгоняют гонения на следующий же день.
	e := god38Engine(t, "great_goose")
	d := e.Divine
	c, _ := divine25FirstCountry(e)
	d.Piety[c.ID] = 5
	if _, reason := e.DivineAvatarAvailable(c.ID); !strings.Contains(reason, "гонения") {
		t.Errorf("low-piety descent reason = %q, want mention of гонения", reason)
	}
	if _, err := e.DescendAvatar(c.ID); err == nil {
		t.Error("descent into a country with piety below the persecution threshold must be blocked")
	}

	// Автопаломничество не идёт к соседу, где аватара изгонят.
	e2 := god38Engine(t, "great_goose")
	d2 := e2.Divine
	host, _ := divine25FirstCountry(e2)
	hostID := host.ID
	neigh := e2.neighboursOf(hostID)
	if len(neigh) == 0 {
		t.Skip("seed has no neighbours")
	}
	d2.Piety[hostID] = 60
	for _, id := range neigh {
		d2.Piety[id] = 6
	}
	safe := neigh[len(neigh)-1]
	d2.Piety[safe] = 30
	e2.Time = 0
	if _, err := e2.DescendAvatar(hostID); err != nil {
		t.Fatalf("descend host: %v", err)
	}
	// Ручное направление к соседу с благочестием 6 запрещено.
	if len(neigh) > 1 {
		low := neigh[0]
		if low == safe {
			low = neigh[1]
		}
		if _, err := e2.MoveAvatarTo(low); err == nil || !strings.Contains(err.Error(), "гонения") {
			t.Errorf("move into low-piety neighbour error = %v, want гонения", err)
		}
	}
	e2.Time = DivineAvatarMoveEvery
	e2.processDivineAvatar()
	if !d2.AvatarActive || d2.AvatarCountryID != safe {
		t.Errorf("auto pilgrimage host = %q active=%v, want safe neighbour %q", d2.AvatarCountryID, d2.AvatarActive, safe)
	}
}

func TestReligionHeresyLiveThresholdsAndGodPiety(t *testing.T) {
	// 1. Ересь за разумное время доходит до «Своей церкви» (30+).
	e, pid, c := newEarlyModernEngine(t)
	c.EarlyModernPath = "mercantilism"
	c.Heresy = 0
	for day := 1; day <= 125; day++ {
		e.Time = day
		e.processEarlyModernAge(c)
	}
	if c.Heresy < 30 {
		t.Errorf("heresy after 125 early-modern days = %.2f, want >= 30 (lead stance must be reachable)", c.Heresy)
	}
	if err := e.CanChooseHeresyStance(c, "lead"); err != nil {
		t.Errorf("lead stance must be available after 125 days, got %v (heresy=%.1f, pid=%s)", err, c.Heresy, pid)
	}

	// 2. ИИ-страна при ереси 25+ сама выбирает стойкость (в режиме бога).
	eg := god38Engine(t, "great_goose")
	cg := eg.Countries[eg.CountryIDs()[0]]
	eg.EnsureEarlyModernAge(cg)
	cg.Era = EraEarlyModern
	cg.EarlyModernPath = "mercantilism"
	cg.Heresy = 24
	cg.HeresyStance = ""
	for day := 1; day <= 10 && cg.HeresyStance == ""; day++ {
		eg.Time = day
		eg.processEarlyModernAge(cg)
	}
	if cg.HeresyStance != "suppress" {
		t.Errorf("AI stance = %q (heresy=%.1f), want suppress", cg.HeresyStance, cg.Heresy)
	}

	// 3. Религиозные законы влияют на темп ереси.
	spreadWith := func(laws []string) float64 {
		eng, _, cc := newEarlyModernEngine(t)
		cc.EarlyModernPath = "mercantilism"
		cc.Laws = append(cc.Laws, laws...)
		cc.Heresy = 0
		eng.Time = 1
		eng.processEarlyModernAge(cc)
		return cc.Heresy
	}
	base := spreadWith(nil)
	tolLaw := spreadWith([]string{"law_edict_toleration"})
	churchLaw := spreadWith([]string{"law_state_church"})
	if !(tolLaw > base && base > churchLaw) {
		t.Errorf("faith laws must change heresy spread: base=%v tolerate=%v state_church=%v", base, tolLaw, churchLaw)
	}

	// 4. В режиме бога «Своя церковь» и высокая ересь уменьшают прирост благочестия,
	//    «Костёр инквизиции» — увеличивает.
	godPietyAfter := func(stance string, heresy float64) float64 {
		eng := god38Engine(t, "great_goose")
		cc, _ := divine25FirstCountry(eng)
		eng.EnsureEarlyModernAge(cc)
		cc.HeresyStance = stance
		cc.Heresy = heresy
		eng.Divine.Piety[cc.ID] = 50
		eng.Time = 10
		eng.processDivine()
		return eng.Divine.Piety[cc.ID]
	}
	neutral := godPietyAfter("", 0)
	lead := godPietyAfter("lead", 0)
	suppress := godPietyAfter("suppress", 0)
	heretic := godPietyAfter("", 50)
	if !(lead < neutral && neutral < suppress) {
		t.Errorf("god piety by stance wrong: lead=%v neutral=%v suppress=%v", lead, neutral, suppress)
	}
	if heretic >= neutral {
		t.Errorf("high heresy must lower god piety growth: heretic=%v neutral=%v", heretic, neutral)
	}
}
