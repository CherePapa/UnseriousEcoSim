package simulation

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

func borderNeighbours(e *Engine, id string) []string {
	var out []string
	for _, nid := range e.CountryIDs() {
		if nid != id && e.countriesBorderWith(id, nid) {
			out = append(out, nid)
		}
	}
	return out
}

func findOverlordWithNeighbours(e *Engine, need int) (string, []string) {
	for _, id := range e.CountryIDs() {
		nb := borderNeighbours(e, id)
		if len(nb) >= need {
			return id, nb
		}
	}
	return "", nil
}

func TestVassalageLifecycle(t *testing.T) {
	e := newTestEngine(t)
	actorID, neighbours := findOverlordWithNeighbours(e, 2)
	if actorID == "" {
		t.Fatal("no country with two neighbours")
	}
	vassalID, vassal2ID := neighbours[0], neighbours[1]
	var farID string
	for _, id := range e.CountryIDs() {
		if id != actorID && !e.countriesBorderWith(actorID, id) {
			farID = id
			break
		}
	}
	actor, vassal := e.Countries[actorID], e.Countries[vassalID]
	e.PlayerCountry = actorID
	actor.GDP = 2_000_000
	vassal.GDP = 200_000
	actor.Treasury = 100
	vassal.Treasury = 100
	e.setRelation(actorID, vassalID, 60)

	// Присягнуть можно и не соседу, но только при отношении не ниже 25
	// и достаточном перевесе сил.
	if farID != "" {
		far := e.Countries[farID]
		if far != nil {
			far.GDP = 100_000
			far.Treasury = 0
			e.setRelation(actorID, farID, VassalMinRelation-1)
			if err := e.CanOfferVassalage(actorID, farID); err == nil || !strings.Contains(err.Error(), "ниже 25") {
				t.Errorf("low-relation vassalage must fail with relation reason, got %v", err)
			}
			e.setRelation(actorID, farID, VassalMinRelation)
			if err := e.CanOfferVassalage(actorID, farID); err != nil {
				t.Errorf("non-neighbour vassalage with good relations must pass, got %v", err)
			}
		}
	}
	if err := e.CanOfferVassalage(actorID, vassalID); err != nil {
		t.Fatalf("CanOfferVassalage: %v", err)
	}
	// Слишком слабый сюзерен не может взять вассала.
	e.setRelation(vassalID, actorID, 60)
	if e.countriesBorderWith(vassalID, actorID) {
		if err := e.CanOfferVassalage(vassalID, actorID); err == nil {
			t.Error("weak country must not vassalize strong one")
		}
	}
	laughBefore := actor.LaughPoints
	if err := e.OfferVassalage(actorID, vassalID); err != nil {
		t.Fatalf("OfferVassalage: %v", err)
	}
	if vassal.Overlord != actorID || !e.IsVassalOf(vassalID, actorID) {
		t.Errorf("vassal state wrong: %+v", vassal.Overlord)
	}
	if actor.LaughPoints <= laughBefore {
		t.Error("vassalage must give laugh")
	}
	if len(e.vassalsOf(actorID)) != 1 {
		t.Errorf("vassals = %d, want 1", len(e.vassalsOf(actorID)))
	}
	// Вассал не может завести своего вассала и не воюет с сюзереном.
	if err := e.CanOfferVassalage(vassalID, vassal2ID); err == nil {
		t.Error("vassal must not take own vassals")
	}
	if err := e.DeclareWar(vassalID, actorID); err == nil {
		t.Error("vassal must not declare war on overlord")
	}
	if err := e.ProposeAlliance(actorID, vassalID); err == nil {
		t.Error("overlord and vassal need no alliance")
	}

	// Дань и интеграция.
	if got := VassalTributeDaily(-5000); math.Abs(got-VassalTributeBase) > 1e-9 {
		t.Errorf("negative GDP tribute = %v, want base %v", got, VassalTributeBase)
	}
	if got := VassalTributeDaily(1e12); math.Abs(got-VassalTributeMax) > 1e-9 {
		t.Errorf("huge GDP tribute = %v, want max %v", got, VassalTributeMax)
	}
	vassal.Treasury = 50
	actor.Treasury = 100
	e.processVassals(vassal)
	if vassal.Treasury >= 50 || actor.Treasury <= 100 {
		t.Errorf("tribute not transferred: vassal=%v actor=%v", vassal.Treasury, actor.Treasury)
	}
	if vassal.VassalIntegration != 1 {
		t.Errorf("integration = %d, want 1", vassal.VassalIntegration)
	}
	// Долг вассала не превращает дань в подарок от сюзерена.
	vassal.Treasury = -5
	actor.Treasury = 40
	e.processVassals(vassal)
	if vassal.Treasury != -5 || actor.Treasury != 40 {
		t.Errorf("debtor vassal must not receive reverse tribute: vassal=%v actor=%v", vassal.Treasury, actor.Treasury)
	}
	// Вассал вступает в войну сюзерена.
	warTargetID := farID
	if warTargetID == "" {
		warTargetID = vassal2ID
	}
	e.Wars = append(e.Wars, &WarState{Attacker: actorID, Defender: warTargetID, StartedAt: e.Time, EndsAt: e.Time + 100})
	e.processVassals(vassal)
	if !e.IsAtWar(vassalID, warTargetID) {
		t.Error("vassal must join overlord's war")
	}
	e.Wars = nil

	// Присоединение защищено от игрока-вассала и требует интеграции.
	e.PlayerCountry = vassalID
	if err := e.CanAnnexVassal(actorID, vassalID); err == nil {
		t.Error("player vassal must not be annexable")
	}
	e.PlayerCountry = actorID
	if err := e.AnnexVassal(actorID, vassalID); err == nil || !strings.Contains(err.Error(), "интеграц") {
		t.Errorf("early annex must fail, got %v", err)
	}
	vassal.VassalIntegration = VassalIntegrationDays
	vassalTiles := len(e.World.TilesByOwner(vassalID))
	actorTiles := len(e.World.TilesByOwner(actorID))
	popBefore := actor.Population
	if err := e.AnnexVassal(actorID, vassalID); err != nil {
		t.Fatalf("AnnexVassal: %v", err)
	}
	if e.Countries[vassalID] != nil {
		t.Error("annexed vassal must leave the map of countries")
	}
	if got := len(e.World.TilesByOwner(actorID)); got != actorTiles+vassalTiles {
		t.Errorf("overlord tiles = %d, want %d", got, actorTiles+vassalTiles)
	}
	if actor.Population <= popBefore || actor.AnnexedVassals != 1 {
		t.Errorf("annex rewards missing: pop=%d->%d annexed=%d", popBefore, actor.Population, actor.AnnexedVassals)
	}
	actor.Achievements = nil
	e.processAchievements(actor)
	if !containsString(actor.Achievements, "annex_vassal") {
		t.Errorf("annex_vassal achievement must unlock, got %v", actor.Achievements)
	}
	// Восстание вассала при плохих отношениях.
	vassal2 := e.Countries[vassal2ID]
	actor.GDP = 5_000_000
	vassal2.GDP = 100_000
	for _, w := range e.Wars {
		if w != nil && (w.Attacker == actorID || w.Defender == actorID) && (w.Attacker == vassal2ID || w.Defender == vassal2ID) {
			t.Fatalf("unexpected leftover war between actor and second vassal: %+v", w)
		}
	}
	e.setRelation(actorID, vassal2ID, 50)
	if err := e.OfferVassalage(actorID, vassal2ID); err != nil {
		t.Fatalf("second vassal: %v", err)
	}
	e.setRelation(actorID, vassal2ID, -30)
	e.processVassals(vassal2)
	if vassal2.Overlord != "" {
		t.Errorf("unhappy vassal must rebel, overlord=%q", vassal2.Overlord)
	}
}

func TestRoyalMarriageLifecycle(t *testing.T) {
	e := newTestEngine(t)
	actorID, targetID := firstID(e), secondID(e)
	actor, target := e.Countries[actorID], e.Countries[targetID]
	e.PlayerCountry = actorID
	neutralModifiers(actor)
	neutralModifiers(target)
	actor.Treasury = 500
	target.Treasury = 500
	e.setRelation(actorID, targetID, 5)
	if err := e.CanArrangeMarriage(actorID, targetID); err == nil || !strings.Contains(err.Error(), "отнош") {
		t.Errorf("low-relation marriage must fail with relation reason, got %v", err)
	}
	e.setRelation(actorID, targetID, MarriageMinRelation)
	base := e.CountryModifiers(actor)
	if err := e.CanArrangeMarriage(actorID, targetID); err != nil {
		t.Fatalf("CanArrangeMarriage: %v", err)
	}
	if err := e.ArrangeMarriage(actorID, targetID); err != nil {
		t.Fatalf("ArrangeMarriage: %v", err)
	}
	if !e.HasRoyalTie(actorID, targetID) || !e.HasRoyalTie(targetID, actorID) {
		t.Error("royal tie must be mutual")
	}
	if math.Abs(actor.Treasury-(500-RoyalMarriageCost)) > 1e-6 {
		t.Errorf("marriage cost wrong: treasury=%v", actor.Treasury)
	}
	if actor.MarriageCooldown != MarriageCooldownDays {
		t.Errorf("marriage cooldown = %d, want %d", actor.MarriageCooldown, MarriageCooldownDays)
	}
	if e.RelationBetween(actorID, targetID) < 60 {
		t.Errorf("marriage must improve relations: %d", e.RelationBetween(actorID, targetID))
	}
	if err := e.CanArrangeMarriage(actorID, targetID); err == nil {
		t.Error("duplicate marriage must fail")
	}
	mods := e.CountryModifiers(actor)
	if math.Abs((mods.TradeMult-base.TradeMult)-0.03) > 1e-9 || math.Abs((mods.ResearchMult-base.ResearchMult)-0.02) > 1e-9 {
		t.Errorf("marriage modifiers not applied: trade %v->%v research %v->%v", base.TradeMult, mods.TradeMult, base.ResearchMult, mods.ResearchMult)
	}
	// Бонусы дают максимум три брака, остальные — просто родня.
	var others []string
	for _, id := range e.CountryIDs() {
		if id != actorID {
			others = append(others, id)
		}
	}
	if len(others) < 5 {
		t.Fatalf("not enough countries for cap test: %d", len(others))
	}
	actor.RoyalTies = nil
	neutralModifiers(actor)
	capBase := e.CountryModifiers(actor)
	actor.RoyalTies = append([]string(nil), others[:5]...)
	capMods := e.CountryModifiers(actor)
	if math.Abs((capMods.TradeMult-capBase.TradeMult)-0.09) > 1e-9 || math.Abs((capMods.ResearchMult-capBase.ResearchMult)-0.06) > 1e-9 {
		t.Errorf("marriage modifier cap not applied: trade %v->%v research %v->%v", capBase.TradeMult, capMods.TradeMult, capBase.ResearchMult, capMods.ResearchMult)
	}
	// Династические браки избавляют от «Династического кризиса».
	if len(actor.RoyalTies) == 0 {
		t.Fatal("royal ties must be set")
	}
	for _, ev := range Events {
		if ev.Name == "Династический кризис" && ev.Trigger != nil {
			actor.Ruler = &Ruler{Name: "Тест", Dynasty: "Тестовы", Quirk: "none", TicksLeft: 100}
			actor.Government = "monarchy"
			if ev.Trigger(actor, e) {
				t.Error("country with royal marriage must be immune to dynastic crisis")
			}
		}
	}
	e.processRoyalMarriages(actor)
	if actor.MarriageCooldown != MarriageCooldownDays-1 {
		t.Errorf("marriage cooldown did not tick: %d", actor.MarriageCooldown)
	}
	// Правитель получает династию, а старые сохранения — запасной вариант.
	if RulerDynasty(&Ruler{Name: "Тест"}) == "" || RulerDynasty(nil) == "" {
		t.Error("RulerDynasty must never be empty")
	}
	// Достижения за браки.
	actor.Achievements = nil
	actor.RoyalTies = []string{"A", "B", "C"}
	e.processAchievements(actor)
	for _, ach := range []string{"royal_marriage", "marriage_master"} {
		if !containsString(actor.Achievements, ach) {
			t.Errorf("achievement %q must unlock, got %v", ach, actor.Achievements)
		}
	}
}

func TestCongressLifecycle(t *testing.T) {
	e := newTestEngine(t)
	actorID := firstID(e)
	actor := e.Countries[actorID]
	e.PlayerCountry = actorID
	actor.Treasury = 500
	actor.LaughPoints = 0
	if len(CongressTopics()) != 5 {
		t.Fatalf("congress topics = %d, want 5", len(CongressTopics()))
	}
	e.Time = 1
	e.CongressNext = 1
	e.processCongress()
	if e.Congress == nil || e.Congress.Number != 1 || e.Congress.DaysLeft != CongressSessionDays {
		t.Fatalf("congress session not opened: %+v", e.Congress)
	}
	if e.Congress.Topic != "peace_truce" {
		t.Errorf("first topic = %q, want peace_truce", e.Congress.Topic)
	}
	if err := e.VoteCongress(1); err != nil {
		t.Fatalf("VoteCongress: %v", err)
	}
	if actor.CongressVotes != 1 || e.Congress.PlayerVote != 1 || !e.Congress.PlayerVoted {
		t.Errorf("player vote not recorded: votes=%d state=%+v", actor.CongressVotes, e.Congress)
	}
	if err := e.VoteCongress(1); err == nil || !strings.Contains(err.Error(), "уже так голосовали") {
		t.Errorf("duplicate same vote must fail with hint, got %v", err)
	}
	// Голос можно переменить, но счётчик голосов не растёт.
	if err := e.VoteCongress(-1); err != nil {
		t.Fatalf("change vote: %v", err)
	}
	if e.Congress.PlayerVote != -1 || actor.CongressVotes != 1 {
		t.Errorf("changed vote state wrong: votes=%d state=%+v", actor.CongressVotes, e.Congress)
	}
	if err := e.VoteCongress(1); err != nil {
		t.Fatalf("change vote back: %v", err)
	}
	if e.Congress.PlayerVote != 1 || actor.CongressVotes != 1 {
		t.Errorf("restored vote state wrong: votes=%d state=%+v", actor.CongressVotes, e.Congress)
	}
	if err := e.VoteCongress(5); err == nil {
		t.Error("invalid vote must fail")
	}
	if err := e.LobbyCongress(); err != nil {
		t.Fatalf("LobbyCongress: %v", err)
	}
	if err := e.LobbyCongress(); err != nil {
		t.Fatalf("second LobbyCongress: %v", err)
	}
	if err := e.LobbyCongress(); err == nil {
		t.Error("third lobby in one session must fail")
	}
	if e.Congress.Lobby != CongressMaxLobby || math.Abs(actor.Treasury-(500-2*CongressLobbyCost)) > 1e-6 {
		t.Errorf("lobby state wrong: lobby=%d treasury=%v", e.Congress.Lobby, actor.Treasury)
	}
	// Резолюция принимается (игрок и большинство — за перемирие).
	laughBefore := actor.LaughPoints
	e.Congress.DaysLeft = 1
	e.processCongress()
	if e.Congress != nil {
		t.Error("congress must resolve after the session ends")
	}
	if e.CongressNext != e.Time+CongressIntervalDays {
		t.Errorf("next congress = %d, want %d", e.CongressNext, e.Time+CongressIntervalDays)
	}
	if len(e.CongressHistory) != 1 || !strings.Contains(e.CongressHistory[0], "принята") {
		t.Fatalf("congress history = %v, want accepted resolution", e.CongressHistory)
	}
	if actor.CongressWins != 1 {
		t.Errorf("CongressWins = %d, want 1", actor.CongressWins)
	}
	if actor.LaughPoints <= laughBefore {
		t.Errorf("accepted resolution must give laugh: %v -> %v", laughBefore, actor.LaughPoints)
	}

	// Действующие резолюции дают модификаторы и тикают.
	e.CongressNext = 99999
	e.CongressResolutions = map[string]int{"free_trade_pact": 2, "culture_fund": 2, "anti_spy_pact": 2}
	neutralModifiers(actor)
	mods := e.CountryModifiers(actor)
	if mods.TradeMult < 0.06-1e-9 || mods.ResearchMult < 0.05-1e-9 {
		t.Errorf("congress resolution modifiers missing: trade=%v research=%v", mods.TradeMult, mods.ResearchMult)
	}
	if err := e.CanRunEspionage(actorID, secondID(e), "steal_gold"); err == nil || !strings.Contains(err.Error(), "конвенц") {
		t.Errorf("anti_spy_pact must block espionage, got %v", err)
	}
	e.processCongress()
	if e.CongressResolutions["free_trade_pact"] != 1 {
		t.Errorf("resolution days must tick: %v", e.CongressResolutions)
	}
	e.processCongress()
	if len(e.CongressResolutions) != 0 {
		t.Errorf("resolutions must expire: %v", e.CongressResolutions)
	}
	if err := e.CanRunEspionage(actorID, secondID(e), "steal_gold"); err != nil {
		t.Errorf("espionage must work after pact expiry: %v", err)
	}
	// Вес голоса и склонности.
	if w := e.CongressWeight(actor); w <= 0 {
		t.Errorf("CongressWeight = %v", w)
	}
	for _, topic := range CongressTopics() {
		forW, againstW := e.CongressTally(topic.ID)
		if forW < 0 || againstW < 0 {
			t.Errorf("tally negative for %s: %v/%v", topic.ID, forW, againstW)
		}
	}
	// Достижения Конгресса.
	actor.Achievements = nil
	actor.CongressVotes = 1
	actor.CongressWins = 3
	e.processAchievements(actor)
	for _, ach := range []string{"congress_vote", "congress_wins"} {
		if !containsString(actor.Achievements, ach) {
			t.Errorf("achievement %q must unlock, got %v", ach, actor.Achievements)
		}
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
	if len(dilemmaDefs) < 74 || len(Events) < 32 {
		t.Errorf("content counts: dilemmas=%d events=%d, want >=74/32", len(dilemmaDefs), len(Events))
	}
}

func TestSuccessorRulerDynasty(t *testing.T) {
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]
	c.Government = "monarchy"
	c.Ruler = &Ruler{Name: "Старый Государь", Dynasty: "Тестовы", Quirk: "none", TicksLeft: 5}
	e.rng = rand.New(rand.NewSource(7))
	heirs, fresh := 0, 0
	for i := 0; i < 300; i++ {
		next, heir := e.successorRuler(c)
		if next == nil || next.Dynasty == "" {
			t.Fatalf("successor without dynasty: %+v", next)
		}
		if heir {
			heirs++
			if RulerDynasty(next) != "Тестовы" {
				t.Errorf("heir dynasty = %q, want Тестовы", RulerDynasty(next))
			}
		} else {
			fresh++
		}
	}
	if heirs == 0 || fresh == 0 {
		t.Fatalf("expected both inheritance and new dynasty, got heirs=%d fresh=%d", heirs, fresh)
	}
	c.Government = "republic"
	for i := 0; i < 50; i++ {
		next, heir := e.successorRuler(c)
		if heir {
			t.Errorf("republic must not inherit throne: %+v", next)
		}
	}

	// Хроника смены правителя: наследник, новая династия и подтверждение браков.
	c.Government = "monarchy"
	c.Ruler = &Ruler{Name: "Старый Государь", Dynasty: "Тестовы", Quirk: "none", TicksLeft: 1}
	for _, id := range e.CountryIDs() {
		if id != c.ID {
			c.RoyalTies = []string{id}
			break
		}
	}
	e.rng = rand.New(rand.NewSource(11))
	sawHeir, sawNewHouse, sawTies := false, false, false
	for i := 0; i < 200 && !(sawHeir && sawNewHouse && sawTies); i++ {
		c.Ruler.TicksLeft = 1
		c.Ruler.Dynasty = "Тестовы"
		before := len(e.Chronicle)
		e.processRulers(c)
		if len(e.Chronicle) <= before {
			continue
		}
		entry := e.Chronicle[len(e.Chronicle)-1].Text
		if strings.Contains(entry, "принял(а) корону") {
			sawHeir = true
		}
		if strings.Contains(entry, "сменил(а)") && strings.Contains(entry, "из дома") {
			sawNewHouse = true
		}
		if strings.Contains(entry, "династические браки подтверждены") {
			sawTies = true
		}
	}
	if !sawHeir || !sawNewHouse || !sawTies {
		t.Errorf("ruler change chronicle missing jokes: heir=%v newHouse=%v ties=%v", sawHeir, sawNewHouse, sawTies)
	}
}
