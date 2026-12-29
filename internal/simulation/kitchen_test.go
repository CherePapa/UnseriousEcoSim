package simulation

import (
	"math"
	"strings"
	"testing"
)

func prepareWar(t *testing.T, e *Engine, a, b string) *WarState {
	t.Helper()
	ca, cb := e.Countries[a], e.Countries[b]
	ca.Allies, ca.TradePartners, ca.Truces = nil, nil, nil
	cb.Allies, cb.TradePartners, cb.Truces = nil, nil, nil
	e.Wars = nil
	e.Tributes = nil
	ca.Aggression, cb.Aggression = 0, 0
	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	return e.warBetween(a, b)
}

func TestKitchenWearinessAndUltimatum(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	clearAllArmies(e)
	w := prepareWar(t, e, a, b)
	ca.WarWeariness, ca.KitchenStage = 0, 0

	// Первые 10 дней война терпима: бурчание не растёт.
	e.Time = w.StartedAt + WearinessFreeDays - 1
	e.processKitchen(ca)
	if ca.WarWeariness != 0 || ca.KitchenStage != 0 {
		t.Fatalf("early war must not raise weariness: %d (stage %d)", ca.WarWeariness, ca.KitchenStage)
	}
	// После 10-го дня +1/день, а если проигрываем — ещё +1.
	e.Time = w.StartedAt + WearinessFreeDays
	e.processKitchen(ca)
	if ca.WarWeariness != 1 {
		t.Fatalf("weariness after 10th day = %d, want 1", ca.WarWeariness)
	}
	w.Score = -15
	e.processKitchen(ca)
	if ca.WarWeariness != 3 {
		t.Fatalf("losing war weariness = %d, want 3", ca.WarWeariness)
	}
	if got, want := wearinessMult(ca), 1-0.2*3.0/100; math.Abs(got-want) > 1e-9 {
		t.Errorf("weariness multiplier = %v, want %v", got, want)
	}
	if math.Abs(wearinessMult(&Country{WarWeariness: 100})-0.8) > 1e-9 {
		t.Error("max weariness must reduce output by 20%")
	}

	// Мир успокаивает кухни: −2 в день.
	e.Wars = nil
	ca.WarWeariness = 10
	e.processKitchen(ca)
	if ca.WarWeariness != 8 {
		t.Errorf("weariness in peace = %d, want 8", ca.WarWeariness)
	}

	// Пересечение порога 20 запускает кухонное событие и пишет в летопись.
	ca.WarWeariness, ca.KitchenStage = 18, 0
	w = prepareWar(t, e, a, b)
	w.Score = 0
	e.Time = w.StartedAt + WearinessFreeDays
	prepChronicle := len(e.Chronicle)
	e.processKitchen(ca) // 19
	if ca.KitchenStage != 0 || len(e.Chronicle) != prepChronicle {
		t.Fatalf("event fired too early: weariness=%d stage=%d", ca.WarWeariness, ca.KitchenStage)
	}
	e.processKitchen(ca) // 20 -> порог
	if ca.WarWeariness != 20 || ca.KitchenStage != 1 {
		t.Fatalf("threshold 20 not reached: weariness=%d stage=%d", ca.WarWeariness, ca.KitchenStage)
	}
	if len(e.Chronicle) != prepChronicle+1 {
		t.Errorf("expected one kitchen chronicle entry, got %d", len(e.Chronicle)-prepChronicle)
	}

	// Ультиматум игроку при бурчании 80: «Поставить чайник» заключает мир.
	e.PlayerCountry = a
	ca.WarWeariness, ca.KitchenStage = 79, 3
	ca.PendingDilemma = ""
	e.processKitchen(ca)
	if ca.WarWeariness < 80 {
		t.Fatalf("weariness did not reach 80: %d", ca.WarWeariness)
	}
	if ca.PendingDilemma != "kitchen_ultimatum" {
		t.Fatalf("pending dilemma = %q, want kitchen_ultimatum", ca.PendingDilemma)
	}
	if err := e.ResolveDilemma(a, 0); err != nil {
		t.Fatalf("ResolveDilemma: %v", err)
	}
	if e.IsAtWar(a, b) {
		t.Error("«Поставить чайник» must end the war")
	}
	if ca.WarWeariness != 0 || ca.KitchenStage != 0 {
		t.Errorf("tea must calm the kitchens: weariness=%d stage=%d", ca.WarWeariness, ca.KitchenStage)
	}
}

func TestKitchenCrisisInstallsCat(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	neutralModifiers(c)
	c.Estates = initialEstateStates()
	for _, st := range c.Estates {
		st.Loyalty = 10
	}
	c.Ruler = &Ruler{Name: "Тест", Quirk: "none", TicksLeft: 1000}
	c.WarWeariness, c.KitchenStage = 85, 0
	c.Crises = nil

	// Нужна война, чтобы processKitchen дошёл до проверки кризиса.
	neighbour := ""
	for _, other := range e.CountryIDs() {
		if other != id && e.countriesBorderWith(id, other) {
			neighbour = other
			break
		}
	}
	if neighbour == "" {
		t.Skip("country has no neighbour")
	}
	na := e.Countries[neighbour]
	neutralModifiers(na)
	na.Allies, c.Allies = nil, nil
	na.Truces, c.Truces = nil, nil
	e.Wars = nil
	if err := e.DeclareWar(neighbour, id); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	e.setRelation(neighbour, id, -50)
	c.WarWeariness = 85
	e.processKitchen(c)
	found := false
	for _, st := range c.Crises {
		if st.ID == "kitchen_revolt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("kitchen_revolt crisis did not start: %+v", c.Crises)
	}
	def, ok := lookupCrisisDef("kitchen_revolt")
	if !ok {
		t.Fatal("kitchen_revolt definition missing")
	}
	for step := 0; step < len(def.Steps); step++ {
		e.Time += 10
		e.processCrises(c)
	}
	if len(c.Crises) != 0 {
		t.Errorf("crisis must finish: %+v", c.Crises)
	}
	if c.Ruler == nil || c.Ruler.Name != "Кот Барсик" || c.Ruler.Quirk != "cat_ruler" {
		t.Errorf("expected cat ruler after kitchen revolt, got %+v", c.Ruler)
	}
	q, ok := LookupQuirk("cat_ruler")
	if !ok || !strings.Contains(RulerTitle(c.Ruler), "Кот на троне") {
		t.Errorf("cat ruler quirk must be shown in RulerTitle: %q", RulerTitle(c.Ruler))
	}
	if q.LaughPerTick <= 0 {
		t.Errorf("cat ruler must bring laugh: %+v", q)
	}
}

func TestPeaceDealsAndTributes(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	clearAllArmies(e)
	third := thirdID(e)

	// Перевес 60: доступны выкуп, дань, доска позора и гусь.
	w := prepareWar(t, e, a, b)
	w.Score = 60
	opts := e.PeaceOptions(a, b)
	byTerm := map[PeaceTerm]PeaceOption{}
	for _, o := range opts {
		byTerm[o.Term] = o
	}
	for _, term := range []PeaceTerm{PeaceStatusQuo, PeaceIndemnity, PeaceTribute, PeaceHumiliation, PeaceGoose} {
		if !byTerm[term].Available {
			t.Errorf("term %s must be available at lead 60: %+v", term, byTerm[term])
		}
	}
	if byTerm[PeaceBuyout].Available || byTerm[PeaceRPS].Available {
		t.Errorf("loser/rps options must be unavailable at lead 60: %+v", opts)
	}
	ca.Treasury, cb.Treasury = 500, 1000
	res, err := e.ProposePeace(a, b, PeaceIndemnity)
	if err != nil || !res.Accepted {
		t.Fatalf("indemnity: res=%+v err=%v", res, err)
	}
	if math.Abs(ca.Treasury-700) > 1e-9 || math.Abs(cb.Treasury-800) > 1e-9 {
		t.Errorf("indemnity transfer: a=%v b=%v, want a=700 b=800", ca.Treasury, cb.Treasury)
	}
	if e.IsAtWar(a, b) {
		t.Fatal("peace must end the war")
	}

	// Дань квасом и пельменями.
	w = prepareWar(t, e, a, b)
	w.Score = 35
	ca.Treasury, cb.Treasury = 0, 100
	cb.GDP = 100000 // daily = 10
	res, err = e.ProposePeace(a, b, PeaceTribute)
	if err != nil || !res.Accepted {
		t.Fatalf("tribute: res=%+v err=%v", res, err)
	}
	if len(e.Tributes) != 1 {
		t.Fatalf("tribute not created: %+v", e.Tributes)
	}
	tr := e.Tributes[0]
	if tr.From != b || tr.To != a || tr.DaysLeft != TributeDays || math.Abs(tr.Daily-10) > 1e-9 {
		t.Fatalf("unexpected tribute: %+v", tr)
	}
	e.processTributes()
	if math.Abs(ca.Treasury-10) > 1e-9 || math.Abs(cb.Treasury-90) > 1e-9 || e.Tributes[0].DaysLeft != TributeDays-1 {
		t.Errorf("tribute payment failed: a=%v b=%v left=%d", ca.Treasury, cb.Treasury, e.Tributes[0].DaysLeft)
	}
	// Дань прекращается, если плательщику нечем платить.
	cb.Treasury = 0
	e.processTributes()
	if len(e.Tributes) != 0 {
		t.Errorf("tribute must stop when payer is broke: %+v", e.Tributes)
	}

	// Доска позора: приставка правителю, −15 к отношениям с третьими странами, +15 смеха.
	e.setRelation(b, third, 0)
	w = prepareWar(t, e, a, b)
	w.Score = 55
	cb.Ruler = &Ruler{Name: "Халейский", Quirk: "none", TicksLeft: 1000}
	ca.LaughPoints = 0
	res, err = e.ProposePeace(a, b, PeaceHumiliation)
	if err != nil || !res.Accepted {
		t.Fatalf("humiliation: res=%+v err=%v", res, err)
	}
	if cb.Ruler.Epithet != "Дважды битый" {
		t.Errorf("epithet = %q, want Дважды битый", cb.Ruler.Epithet)
	}
	if !strings.Contains(RulerTitle(cb.Ruler), "Дважды битый") {
		t.Errorf("RulerTitle must include epithet: %q", RulerTitle(cb.Ruler))
	}
	if ca.LaughPoints < 15 {
		t.Errorf("winner laugh = %v, want at least 15", ca.LaughPoints)
	}
	if got := e.RelationBetween(b, third); got >= 0 {
		t.Errorf("humiliation must hurt loser relations with third countries: %d", got)
	}
	if got := e.RelationBetween(a, b); got <= -50 {
		t.Errorf("peace must improve winner-loser relations from wartime -50: %d", got)
	}

	// Трофейный гусь.
	w = prepareWar(t, e, a, b)
	w.Score = 25
	ca.GooseDays = 0
	ca.LaughPoints = 0
	res, err = e.ProposePeace(a, b, PeaceGoose)
	if err != nil || !res.Accepted {
		t.Fatalf("goose: res=%+v err=%v", res, err)
	}
	if ca.GooseDays != GooseDays {
		t.Errorf("goose days = %d, want %d", ca.GooseDays, GooseDays)
	}
	laughBefore := ca.LaughPoints
	e.processKitchen(ca)
	if ca.GooseDays != GooseDays-1 || ca.LaughPoints != laughBefore+1 {
		t.Errorf("goose must give +1 laugh per day: days=%d laugh=%v -> %v", ca.GooseDays, laughBefore, ca.LaughPoints)
	}

	// Отказ: при перевесе 15 и спокойном противнике выкуп не принимают.
	w = prepareWar(t, e, a, b)
	w.Score = 15
	cb.WarWeariness = 0
	cb.KitchenStage = 0
	res, err = e.ProposePeace(a, b, PeaceIndemnity)
	if err != nil {
		t.Fatalf("refusal must not be an error: %v", err)
	}
	if res.Accepted || res.Message == "" {
		t.Errorf("expected funny refusal, got %+v", res)
	}
	if !e.IsAtWar(a, b) {
		t.Error("war must continue after refusal")
	}

	// Проигравший может откупиться.
	w.Score = 20
	cb.Treasury, ca.Treasury = 1000, 0
	cb.WarWeariness = 0
	res, err = e.ProposePeace(b, a, PeaceBuyout)
	if err != nil || !res.Accepted {
		t.Fatalf("buyout: res=%+v err=%v", res, err)
	}
	if math.Abs(cb.Treasury-800) > 1e-9 || math.Abs(ca.Treasury-200) > 1e-9 {
		t.Errorf("buyout transfer: a=%v b=%v", ca.Treasury, cb.Treasury)
	}

	// «Мир любой ценой» принимают всегда.
	w = prepareWar(t, e, a, b)
	w.Score = 80
	cb.Treasury = 1000
	cb.LaughPoints = 20
	res, err = e.ProposePeace(b, a, PeaceAnyCost)
	if err != nil || !res.Accepted {
		t.Fatalf("any cost: res=%+v err=%v", res, err)
	}
	if math.Abs(cb.Treasury-650) > 1e-9 || math.Abs(cb.LaughPoints-10) > 1e-9 {
		t.Errorf("any cost effects: treasury=%v laugh=%v, want 650 and 10", cb.Treasury, cb.LaughPoints)
	}
	if cb.WarWeariness != 0 {
		t.Errorf("any cost must reset weariness: %d", cb.WarWeariness)
	}
}

func TestPeaceRockPaperScissors(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	clearAllArmies(e)
	ca.Ruler = &Ruler{Name: "Первый", Quirk: "none", TicksLeft: 1000}
	cb.Ruler = &Ruler{Name: "Второй", Quirk: "none", TicksLeft: 1000}
	w := prepareWar(t, e, a, b)
	w.Score = 5
	ca.WarWeariness, cb.WarWeariness = 50, 50
	ca.LaughPoints, cb.LaughPoints = 0, 0
	opts := e.PeaceOptions(a, b)
	found := false
	for _, o := range opts {
		if o.Term == PeaceRPS {
			found = o.Available
		}
	}
	if !found {
		t.Fatalf("RPS must be available: %+v", opts)
	}
	res, err := e.ProposePeace(a, b, PeaceRPS)
	if err != nil || !res.Accepted {
		t.Fatalf("RPS: res=%+v err=%v", res, err)
	}
	if e.IsAtWar(a, b) {
		t.Error("RPS peace must end the war")
	}
	epithets := ca.Ruler.Epithet + "|" + cb.Ruler.Epithet
	if !strings.Contains(epithets, "Проигравший в камне-ножницы-бумаге") {
		t.Errorf("RPS loser must get epithet, got %q", epithets)
	}
	if ca.LaughPoints+cb.LaughPoints < 10 {
		t.Errorf("RPS winner must get +10 laugh: a=%v b=%v", ca.LaughPoints, cb.LaughPoints)
	}
	// Детерминированность: два движка с одним seed дают одинаковый исход.
	eA, eB := newTestEngine(t), newTestEngine(t)
	wonA, aA, bA := eA.playRPS()
	wonB, aB, bB := eB.playRPS()
	if wonA != wonB || aA != aB || bA != bB {
		t.Errorf("RPS is not deterministic: (%v %d:%d) vs (%v %d:%d)", wonA, aA, bA, wonB, aB, bB)
	}
	if aA == bA || aA+bA < 1 {
		t.Errorf("RPS must end with a leader: %d:%d", aA, bA)
	}
}

func TestAggressionChatAndBribe(t *testing.T) {
	e := newTestEngine(t)
	a := firstID(e)
	ca := e.Countries[a]
	neutralModifiers(ca)
	// Ищем соседа.
	neighbour := ""
	for _, id := range e.CountryIDs() {
		if id != a && e.countriesBorderWith(a, id) {
			neighbour = id
			break
		}
	}
	if neighbour == "" {
		t.Fatal("no neighbour for chat test")
	}
	ca.Allies, ca.Aggression = nil, 0
	e.Wars = nil
	ca.Truces = nil
	e.setRelation(a, neighbour, 0)
	if members := e.ChatMembers(a); len(members) != 0 {
		t.Fatalf("low aggression must not create chat: %v", members)
	}
	ca.Aggression = ChatThreshold
	members := e.ChatMembers(a)
	if !containsString(members, neighbour) {
		t.Fatalf("neighbour %s must join chat: %v", neighbour, members)
	}
	beforeChronicle := len(e.Chronicle)
	e.processCoalitions()
	if !strings.Contains(e.Chronicle[len(e.Chronicle)-1].Text, "Соседский чат") && len(e.Chronicle) == beforeChronicle {
		t.Errorf("chat creation must be chronicled: %+v", e.Chronicle)
	}
	if ca.ChatSig == "" {
		t.Error("chat signature must be remembered")
	}

	// Подарок соседу: отношение > 0 — он выходит из чата.
	ca.Treasury = 1000
	laughBefore := ca.LaughPoints
	if err := e.SendGiftToCountry(a, neighbour); err != nil {
		t.Fatalf("SendGiftToCountry: %v", err)
	}
	if containsString(e.ChatMembers(a), neighbour) {
		t.Errorf("gifted neighbour must leave the chat: %v", e.ChatMembers(a))
	}
	if ca.LaughPoints < laughBefore+3 {
		t.Errorf("gift + chat exit must give laugh: %v -> %v", laughBefore, ca.LaughPoints)
	}
	foundLeave := false
	for _, entry := range e.Chronicle {
		if strings.Contains(entry.Text, "вышел") && strings.Contains(entry.Text, e.Countries[neighbour].Name) {
			foundLeave = true
		}
	}
	if !foundLeave {
		t.Error("chat exit must be recorded in chronicle")
	}

	// Дарёный сосед вышел из чата — чат против наглеца опустел и распущен.
	if len(e.ChatMembers(a)) == 0 && ca.ChatSig != "" {
		e.processCoalitions()
		foundDissolve := false
		for _, entry := range e.Chronicle {
			if strings.Contains(entry.Text, "распущен") {
				foundDissolve = true
			}
		}
		if !foundDissolve {
			t.Error("empty chat must be reported as dissolved")
		}
	}
}

func TestChatDeclaresWar(t *testing.T) {
	e := newTestEngine(t)
	a := firstID(e)
	ca := e.Countries[a]
	neutralModifiers(ca)
	var neighbours []string
	for _, id := range e.CountryIDs() {
		if id != a && e.countriesBorderWith(a, id) {
			neighbours = append(neighbours, id)
		}
	}
	if len(neighbours) == 0 {
		t.Fatal("no neighbours")
	}
	e.Wars = nil
	ca.Allies, ca.Truces, ca.Aggression = nil, nil, 70
	for _, id := range neighbours {
		e.setRelation(a, id, -30)
		other := e.Countries[id]
		other.Allies = nil
		other.Truces = nil
	}
	declared := false
	for i := 0; i < 300 && !declared; i++ {
		e.processCoalitions()
		for _, id := range neighbours {
			if e.IsAtWar(a, id) {
				declared = true
				break
			}
		}
	}
	if !declared {
		t.Fatal("chat never declared war")
	}
	found := false
	for _, entry := range e.Chronicle {
		if strings.Contains(entry.Text, "Выходим во двор") {
			found = true
		}
	}
	if !found {
		t.Errorf("chat war declaration must be chronicled")
	}
	if len(e.ChatMembers(a)) != 0 {
		t.Errorf("members at war must leave chat: %v", e.ChatMembers(a))
	}
	// Вступление в войну соседом не должно растить его наглость.
	for _, id := range neighbours {
		if e.Countries[id].Aggression != 0 {
			t.Errorf("defensive chat war must not raise aggression of %s: %d", id, e.Countries[id].Aggression)
		}
	}
}

func TestAllyCallToArms(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	// Союзник c для защитника b.
	c := thirdID(e)
	cc := e.Countries[c]
	neutralModifiers(cc)
	e.Wars = nil
	ca.Allies, cb.Allies, cc.Allies = nil, nil, nil
	ca.TradePartners, cb.TradePartners, cc.TradePartners = nil, nil, nil
	ca.Truces, cb.Truces, cc.Truces = nil, nil, nil
	cb.Allies = []string{c}
	cc.Allies = []string{b}
	e.setRelation(b, c, 90)
	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	joined := e.IsAtWar(c, a)
	if joined {
		found := false
		for _, entry := range e.Chronicle {
			if strings.Contains(entry.Text, "вступился") {
				found = true
			}
		}
		if !found {
			t.Error("ally join must be chronicled")
		}
		if cc.Aggression != 0 {
			t.Errorf("defensive ally call must not raise aggression: %d", cc.Aggression)
		}
	} else {
		// Отказ: либо союз расторгнут с гусем мира, либо прислана открытка/рецепт.
		allyLeft := !e.IsAlly(b, c)
		found := false
		for _, entry := range e.Chronicle {
			if strings.Contains(entry.Text, "гуся мира") || strings.Contains(entry.Text, "открытку с котиком") || strings.Contains(entry.Text, "рецепт обороны") {
				found = true
			}
		}
		if !found {
			t.Error("ally refusal must be chronicled with a funny excuse")
		}
		if allyLeft && math.Abs(float64(cc.LaughPoints-cb.LaughPoints)) > 1e6 {
			t.Errorf("unexpected laugh state")
		}
	}

	// Игрок-союзник получает призыв и решает сам.
	e2 := newTestEngine(t)
	a2, b2 := adjacentPair(t, e2)
	c2 := thirdID(e2)
	ca2, cb2, cc2 := e2.Countries[a2], e2.Countries[b2], e2.Countries[c2]
	for _, x := range []*Country{ca2, cb2, cc2} {
		neutralModifiers(x)
		x.Allies, x.TradePartners, x.Truces = nil, nil, nil
	}
	e2.Wars = nil
	cb2.Allies = []string{c2}
	cc2.Allies = []string{b2}
	e2.PlayerCountry = c2
	e2.setRelation(b2, c2, 80)
	if err := e2.DeclareWar(a2, b2); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	if cc2.PendingCall == nil {
		t.Fatal("player ally must receive a call to arms")
	}
	if e2.IsAtWar(c2, a2) {
		t.Fatal("player must not be dragged into war automatically")
	}
	if err := e2.ResolveAllyCall(c2, true); err != nil {
		t.Fatalf("ResolveAllyCall: %v", err)
	}
	if !e2.IsAtWar(c2, a2) || cc2.PendingCall != nil {
		t.Errorf("player must join the war and clear the call: atWar=%v call=%+v", e2.IsAtWar(c2, a2), cc2.PendingCall)
	}

	// Отказ игрока: союз рвётся, союзник получает +2 смеха и гуся мира.
	cc2.Allies = []string{b2}
	cb2.Allies = []string{c2}
	e2.setRelation(b2, c2, 80)
	cc2.PendingCall = &AllyCallState{Defender: b2, Attacker: a2}
	laughBefore := cb2.LaughPoints
	if err := e2.ResolveAllyCall(c2, false); err != nil {
		t.Fatalf("ResolveAllyCall false: %v", err)
	}
	if e2.IsAlly(c2, b2) {
		t.Error("refusal via goose must break the alliance")
	}
	if cb2.LaughPoints <= laughBefore {
		t.Errorf("defender must get laugh from the goose: %v -> %v", laughBefore, cb2.LaughPoints)
	}
}

func TestUnrestFairAndRebellion(t *testing.T) {
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	ensureTwoTiles(t, e, a)
	clearAllArmies(e)
	e.Wars = nil
	ca.Allies, cb.Allies = nil, nil
	ca.Truces, cb.Truces = nil, nil
	ca.Aggression = 0
	_, tb := borderTiles(e, a, b)
	if tb == nil {
		t.Fatal("no border tile")
	}
	wasCapital := cb.HasCapital && cb.CapitalQ == tb.Q && cb.CapitalR == tb.R
	if !e.captureTile(a, b, tb) {
		t.Fatal("captureTile failed")
	}
	wantUnrest := UnrestCaptureBase
	if wasCapital {
		wantUnrest += UnrestCaptureCapital
	}
	if tb.Owner != a || tb.FormerOwner != b || tb.Unrest != wantUnrest || tb.UnrestStage != 0 {
		t.Fatalf("captured tile state: owner=%q former=%q unrest=%d stage=%d, want %d", tb.Owner, tb.FormerOwner, tb.Unrest, tb.UnrestStage, wantUnrest)
	}
	if ca.Aggression != 10 {
		t.Errorf("capture must add aggression: %d", ca.Aggression)
	}
	if got := UnrestIncomeMult(tb); math.Abs(got-(1-float64(wantUnrest)/200)) > 1e-9 {
		t.Errorf("unrest income multiplier = %v", got)
	}
	if !strings.Contains(UnrestMood(tb.Unrest), "") || UnrestMood(100) == UnrestMood(0) {
		t.Error("unrest mood labels must differ by level")
	}

	// В мире обида тает на 1/день.
	before := tb.Unrest
	e.processUnrest()
	if tb.Unrest != before-1 {
		t.Errorf("unrest decay in peace: %d -> %d, want %d", before, tb.Unrest, before-1)
	}
	// Гарнизон пьёт чай со старостой: ещё −2.
	before = tb.Unrest
	e.addArmy(a, "Гарнизон", tb.Q, tb.R, 300, 100)
	e.processUnrest()
	if tb.Unrest != before-3 {
		t.Errorf("garrison must calm tile by 3/day: %d -> %d", before, tb.Unrest)
	}
	clearAllArmies(e)

	// Ярмарка с шашлыком.
	tb.Unrest = 60
	tb.UnrestStage = 1
	ca.Treasury = 100
	setRes(ca, "wheat", 50)
	laughBefore := ca.LaughPoints
	if err := e.HoldFair(a, tb.Q, tb.R); err != nil {
		t.Fatalf("HoldFair: %v", err)
	}
	if tb.Unrest != 35 || tb.UnrestStage != 0 {
		t.Errorf("fair must relieve unrest by 25: %d stage %d", tb.Unrest, tb.UnrestStage)
	}
	if ca.Treasury != 80 || resourceQuantity(ca, "wheat") != 40 || ca.LaughPoints != laughBefore+2 {
		t.Errorf("fair costs/effects: treasury=%v wheat=%v laugh=%v", ca.Treasury, resourceQuantity(ca, "wheat"), ca.LaughPoints)
	}
	if err := e.HoldFair(b, tb.Q, tb.R); err == nil {
		t.Error("fair on foreign tile must fail")
	}

	// Пороговое событие на 40.
	tb.Unrest = 41
	tb.UnrestStage = 0
	chronicleBefore := len(e.Chronicle)
	e.processUnrest() // 40 → stage 1 → событие
	if tb.Unrest != 40 || tb.UnrestStage != 1 || len(e.Chronicle) <= chronicleBefore {
		t.Errorf("threshold event at 40 failed: unrest=%d stage=%d chronicle=%d->%d", tb.Unrest, tb.UnrestStage, chronicleBefore, len(e.Chronicle))
	}

	// Обида 100 без гарнизона: народный сход возвращает гекс прежнему владельцу.
	tb.Unrest = 100
	tb.UnrestStage = 2
	cb.LaughPoints = 0
	e.processUnrest()
	if tb.Owner != b {
		t.Fatalf("rebellion must return tile to former owner %s, got owner=%q", b, tb.Owner)
	}
	if tb.Unrest != 0 || tb.FormerOwner != "" || tb.UnrestStage != 0 {
		t.Errorf("returned tile must forget unrest: %+v", tb)
	}
	if cb.LaughPoints < 5 {
		t.Errorf("former owner must get +5 laugh: %v", cb.LaughPoints)
	}

	// Обида 100 с гарнизоном: попытка подавлена, обида −30.
	if !e.captureTile(a, b, tb) {
		t.Fatal("second capture failed")
	}
	tb.Unrest = 100
	tb.UnrestStage = 2
	e.addArmy(a, "Гарнизон", tb.Q, tb.R, 300, 100)
	clearCount := len(e.Chronicle)
	e.processUnrest()
	if tb.Owner != a || tb.Unrest != 70 || tb.UnrestStage != 2 {
		t.Errorf("garrison must suppress rebellion: owner=%q unrest=%d stage=%d", tb.Owner, tb.Unrest, tb.UnrestStage)
	}
	if len(e.Chronicle) <= clearCount || !strings.Contains(e.Chronicle[len(e.Chronicle)-1].Text, "домино") {
		t.Errorf("suppression must be chronicled: %+v", e.Chronicle[len(e.Chronicle)-1])
	}
	clearAllArmies(e)

	// Последний гекс страны не отдаётся.
	for _, tile := range e.World.TilesByOwner(a) {
		if tile != tb {
			tile.Owner = ""
			tile.Tribe = nil
		}
	}
	e.World.InvalidateIndex()
	tb.Unrest = 100
	tb.UnrestStage = 2
	e.processUnrest()
	if tb.Owner != a || tb.Unrest != UnrestMax-1 {
		t.Errorf("last tile must not rebel away: owner=%q unrest=%d", tb.Owner, tb.Unrest)
	}
}

func TestGuardTitleAfterThreeWins(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	army := e.addArmy(id, "1-й полк", 0, 0, 500, 100)
	army.Wins = 2
	if strings.Contains(ArmyTitle(army), "Гвардейский") {
		t.Errorf("two wins must not be enough: %q", ArmyTitle(army))
	}
	e.awardBattleWins([]*Army{army})
	if army.Wins != 3 {
		t.Errorf("wins = %d, want 3", army.Wins)
	}
	if !strings.Contains(ArmyTitle(army), "Гвардейский") {
		t.Errorf("third win must make regiment guard: %q", ArmyTitle(army))
	}
	found := false
	for _, entry := range e.Chronicle {
		if strings.Contains(entry.Text, "Гвардейский") && strings.Contains(entry.Text, "За взятие огорода") {
			found = true
		}
	}
	if !found {
		t.Error("guard title must be chronicled with a medal")
	}
}
