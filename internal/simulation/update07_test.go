package simulation

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

func TestCourtAppointmentsAndModifiers(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	neutralModifiers(c)
	c.Treasury = 100

	e.EnsureCourt(c)
	if len(c.Court) != CourtCandidateCount {
		t.Fatalf("court size = %d, want %d", len(c.Court), CourtCandidateCount)
	}
	seenID, seenTrait, seenName := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, ct := range c.Court {
		if ct == nil || ct.Name == "" || ct.Salary <= 0 || ct.Slot != "" {
			t.Fatalf("bad courtier: %+v", ct)
		}
		if seenID[ct.ID] || seenTrait[ct.Trait] || seenName[ct.Name] {
			t.Errorf("duplicate courtier id, trait or name: %+v", ct)
		}
		seenID[ct.ID], seenTrait[ct.Trait], seenName[ct.Name] = true, true, true
		if _, ok := LookupCourtTrait(ct.Trait); !ok {
			t.Errorf("unknown trait %q", ct.Trait)
		}
	}
	// Детерминированность: повторный вызов не меняет состав.
	firstList := append([]*Courtier(nil), c.Court...)
	e.EnsureCourt(c)
	for i := range firstList {
		if c.Court[i].ID != firstList[i].ID || c.Court[i].Name != firstList[i].Name || c.Court[i].Trait != firstList[i].Trait {
			t.Fatalf("court is not stable on repeated EnsureCourt")
		}
	}

	prevSlot := e.CourtierByID(c, c.Court[0].ID)
	nextSlot := e.CourtierByID(c, c.Court[1].ID)
	baseMods := e.CountryModifiers(c)
	if err := e.AppointCourtier(id, CourtSlotChancellor, prevSlot.ID); err != nil {
		t.Fatalf("AppointCourtier: %v", err)
	}
	if prevSlot.Slot != CourtSlotChancellor {
		t.Errorf("slot = %q, want chancellor", prevSlot.Slot)
	}
	if err := e.AppointCourtier(id, CourtSlotChancellor, nextSlot.ID); err == nil {
		t.Error("occupied slot must reject another appointment")
	}
	if err := e.AppointCourtier(id, "nope", nextSlot.ID); err == nil {
		t.Error("unknown slot must fail")
	}
	if err := e.AppointCourtier(id, CourtSlotMarshal, prevSlot.ID); err == nil {
		t.Error("already appointed courtier must not take a second slot")
	}
	// Модификаторы должности и характера применились.
	mods := e.CountryModifiers(c)
	slotDef, _ := LookupCourtSlot(CourtSlotChancellor)
	traitDef, _ := LookupCourtTrait(prevSlot.Trait)
	wantResearch := baseMods.ResearchMult + slotDef.Modifiers.ResearchMult + traitDef.Modifiers.ResearchMult
	wantTrade := baseMods.TradeMult + slotDef.Modifiers.TradeMult + traitDef.Modifiers.TradeMult
	if math.Abs(mods.ResearchMult-wantResearch) > 1e-9 || math.Abs(mods.TradeMult-wantTrade) > 1e-9 {
		t.Errorf("court modifiers not applied: research=%v want %v, trade=%v want %v", mods.ResearchMult, wantResearch, mods.TradeMult, wantTrade)
	}
	// Жалованье списывается каждый день.
	if got := e.CourtSalary(c); math.Abs(got-prevSlot.Salary) > 1e-9 {
		t.Errorf("CourtSalary = %v, want %v", got, prevSlot.Salary)
	}
	beforeTreasury := c.Treasury
	e.processCourt(c)
	if math.Abs(c.Treasury-(beforeTreasury-prevSlot.Salary)) > 1e-6 {
		t.Errorf("court salary not paid: treasury %v -> %v, salary %v", beforeTreasury, c.Treasury, prevSlot.Salary)
	}
	if err := e.DismissCourtier(id, CourtSlotChancellor); err != nil {
		t.Fatalf("DismissCourtier: %v", err)
	}
	if prevSlot.Slot != "" {
		t.Errorf("dismissed courtier still in slot %q", prevSlot.Slot)
	}
	if err := e.DismissCourtier(id, CourtSlotChancellor); err == nil {
		t.Error("dismissing empty slot must fail")
	}

	// Духовник повышает целевую лояльность сословий на 2.
	c.Estates = initialEstateStates()
	neutralModifiers(c)
	c.Estates = initialEstateStates()
	c.Government = ""
	for _, st := range c.Estates {
		st.Loyalty = 50
	}
	targetBefore := e.estateLoyaltyTarget(c, "peasants")
	var spiritual *Courtier
	for _, ct := range c.Court {
		if ct.Slot == "" {
			spiritual = ct
			break
		}
	}
	if err := e.AppointCourtier(id, CourtSlotSpiritual, spiritual.ID); err != nil {
		t.Fatalf("appoint spiritual: %v", err)
	}
	targetAfter := e.estateLoyaltyTarget(c, "peasants")
	if math.Abs((targetAfter-targetBefore)-2) > 1e-9 {
		t.Errorf("spiritual loyalty bonus = %v, want 2", targetAfter-targetBefore)
	}

	// ИИ назначает придворных, когда есть деньги.
	aiID := secondID(e)
	ai := e.Countries[aiID]
	ai.Treasury = 5000
	e.aiCourt(ai)
	filled := 0
	for _, slot := range CourtSlots() {
		if e.CourtierInSlot(ai, slot.ID) != nil {
			filled++
		}
	}
	if filled == 0 {
		t.Error("AI must appoint at least one courtier")
	}

	// Достижение «Полный двор».
	c.Achievements = nil
	filled = 0
	for _, ct := range c.Court {
		if ct.Slot != "" {
			filled++
		}
	}
	for _, ct := range c.Court {
		if filled >= 4 {
			break
		}
		if ct.Slot != "" {
			continue
		}
		for _, slot := range CourtSlots() {
			if e.CourtierInSlot(c, slot.ID) == nil && e.AppointCourtier(id, slot.ID, ct.ID) == nil {
				filled++
				break
			}
		}
	}
	e.processAchievements(c)
	if !containsString(c.Achievements, "court_full") {
		t.Errorf("court_full achievement must unlock with full court, got %v", c.Achievements)
	}
}

func TestEspionageUnrestPersists(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	tiles := e.ownedLandTiles(c)
	if len(tiles) == 0 {
		t.Fatal("country has no land tiles")
	}
	tile := tiles[0]
	// Смута, посеянная шпионами, не имеет FormerOwner — она должна жить и
	// затухать, а не обнуляться на следующем тике.
	tile.FormerOwner = ""
	tile.Unrest = 28
	tile.UnrestStage = 0
	c.Estates = initialEstateStates()
	for _, st := range c.Estates {
		st.Loyalty = 60
	}
	e.processUnrest()
	if tile.Unrest <= 0 || tile.Unrest >= 28 {
		t.Fatalf("spy unrest must persist and decay, got %d", tile.Unrest)
	}
	// Без прежнего владельца смута не поднимает народный сход и не меняет
	// владельца гекса, даже на пике.
	tile.Unrest = UnrestMax
	ownerBefore := tile.Owner
	e.processUnrest()
	if tile.Owner != ownerBefore {
		t.Errorf("rumor unrest must not change owner: %q -> %q", ownerBefore, tile.Owner)
	}
	if tile.Unrest >= UnrestMax || tile.Unrest < 80 {
		t.Errorf("rumor unrest at cap must decay below max, got %d", tile.Unrest)
	}
}

func TestEspionageMissions(t *testing.T) {
	e := newTestEngine(t)
	actorID, targetID := firstID(e), secondID(e)
	actor, target := e.Countries[actorID], e.Countries[targetID]
	e.PlayerCountry = actorID
	neutralModifiers(actor)
	neutralModifiers(target)
	actor.Treasury = 1000
	target.Treasury = 500
	target.WonderOrder = &WonderOrder{TileQ: 1, TileR: 1, Wonder: "wooden_pyramid", DaysLeft: 30}
	target.GooseDays = 30
	target.Estates = initialEstateStates()
	target.Research = "fire"
	target.ResearchPoints = 50

	if _, err := e.RunEspionageMission(actorID, actorID, "steal_gold"); err == nil {
		t.Error("mission against self must fail")
	}
	if _, err := e.RunEspionageMission(actorID, targetID, "nope"); err == nil {
		t.Error("unknown mission must fail")
	}
	actor.Treasury = 0
	if _, err := e.RunEspionageMission(actorID, targetID, "steal_gold"); err == nil || !strings.Contains(err.Error(), "казн") {
		t.Errorf("empty treasury must block mission, got %v", err)
	}
	actor.Treasury = 1000
	if err := e.CanRunEspionage(actorID, targetID, "sabotage_wonder"); err != nil {
		t.Errorf("sabotage_wonder should be available: %v", err)
	}
	if err := e.CanRunEspionage(actorID, targetID, "steal_goose"); err != nil {
		t.Errorf("steal_goose should be available: %v", err)
	}
	target.WonderOrder = nil
	if err := e.CanRunEspionage(actorID, targetID, "sabotage_wonder"); err == nil {
		t.Error("sabotage_wonder without target wonder must fail")
	}
	target.WonderOrder = &WonderOrder{TileQ: 1, TileR: 1, Wonder: "wooden_pyramid", DaysLeft: 30}

	// Ищем детерминированные сиды для успеха и провала (обе ветки).
	seenSuccess, seenFail := false, false
	for seed := int64(1); seed <= 60 && (!seenSuccess || !seenFail); seed++ {
		actor.SpyCooldown = 0
		actor.Treasury = 1000
		target.Treasury = 500
		target.WonderOrder = &WonderOrder{TileQ: 1, TileR: 1, Wonder: "wooden_pyramid", DaysLeft: 30}
		target.GooseDays = 30
		target.Relations = map[string]int{actorID: 0}
		e.rng = rand.New(rand.NewSource(seed))
		before := actor.Treasury
		out, err := e.RunEspionageMission(actorID, targetID, "sabotage_wonder")
		if err != nil {
			t.Fatalf("RunEspionageMission: %v", err)
		}
		if out.Message == "" {
			t.Fatal("mission must return a message")
		}
		if actor.SpyCooldown != EspionageCooldownDays {
			t.Errorf("cooldown = %d, want %d", actor.SpyCooldown, EspionageCooldownDays)
		}
		if math.Abs(actor.Treasury-(before-90)) > 1e-6 {
			t.Errorf("mission cost not deducted: %v -> %v", before, actor.Treasury)
		}
		if _, err := e.RunEspionageMission(actorID, targetID, "steal_gold"); err == nil || !strings.Contains(err.Error(), "осталось") {
			t.Errorf("cooldown must block next mission, got %v", err)
		}
		if out.Success {
			seenSuccess = true
			if target.WonderOrder == nil || target.WonderOrder.DaysLeft != 55 {
				t.Errorf("sabotage success must delay wonder to 55 days, got %+v", target.WonderOrder)
			}
			if actor.SpySuccesses == 0 {
				t.Error("SpySuccesses must grow")
			}
		} else {
			seenFail = true
			if actor.SpyFailures == 0 {
				t.Error("SpyFailures must grow")
			}
		}
	}
	if !seenSuccess || !seenFail {
		t.Errorf("expected both success and failure branches, success=%v fail=%v", seenSuccess, seenFail)
	}

	// Кража гуся: успех переносит трофей, провал бьёт по отношениям.
	actor.SpyCooldown = 0
	actor.Treasury = 1000
	actor.GooseDays = 0
	target.GooseDays = 35
	target.Relations = map[string]int{actorID: 0}
	e.rng = rand.New(rand.NewSource(1))
	out, err := e.RunEspionageMission(actorID, targetID, "steal_goose")
	if err != nil {
		t.Fatalf("steal_goose: %v", err)
	}
	if out.Success {
		if target.GooseDays != 0 || actor.GooseDays < 40 {
			t.Errorf("goose not stolen: actor=%d target=%d", actor.GooseDays, target.GooseDays)
		}
	} else if target.GooseDays != 35 {
		t.Errorf("failed steal_goose must not change goose: %d", target.GooseDays)
	}
	target.GooseDays = 0
	if err := e.CanRunEspionage(actorID, targetID, "steal_goose"); err == nil {
		t.Error("steal_goose without goose must fail")
	}
}

func TestExpeditionsLifecycle(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	neutralModifiers(c)
	c.Era = EraBronze
	c.Treasury = 0
	if err := e.StartExpedition(id, "spice_isles"); err == nil || !strings.Contains(err.Error(), "казн") {
		t.Errorf("empty treasury must block expedition, got %v", err)
	}
	if len(ExpeditionCatalog()) != 6 {
		t.Fatalf("expeditions = %d, want 6", len(ExpeditionCatalog()))
	}
	c.Treasury = 5000
	for _, def := range ExpeditionCatalog() {
		for key := range def.CostGoods {
			setRes(c, key, 1000)
		}
	}
	def, _ := LookupExpedition("spice_isles")
	if err := e.StartExpedition(id, def.ID); err != nil {
		t.Fatalf("StartExpedition: %v", err)
	}
	if c.Expedition == nil || c.Expedition.Destination != def.ID || c.Expedition.DaysLeft != def.Days {
		t.Fatalf("expedition state wrong: %+v", c.Expedition)
	}
	if err := e.StartExpedition(id, "cactus_country"); err == nil || !strings.Contains(err.Error(), "пути") {
		t.Errorf("second expedition while one active must fail, got %v", err)
	}
	laughBefore := c.LaughPoints
	teaBefore := resourceQuantity(c, "tea")
	for i := 0; i < def.Days; i++ {
		e.processExpeditions(c)
	}
	if c.Expedition != nil || c.ExpeditionsDone != 1 {
		t.Fatalf("expedition not completed: %+v done=%d", c.Expedition, c.ExpeditionsDone)
	}
	if !containsString(c.Relics, def.Relic.ID) {
		t.Errorf("relic not added: %v", c.Relics)
	}
	if c.LaughPoints < laughBefore+def.Laugh {
		t.Errorf("expedition laugh reward missing: %v -> %v", laughBefore, c.LaughPoints)
	}
	if resourceQuantity(c, "tea") <= teaBefore {
		t.Errorf("expedition loot missing: tea %v -> %v", teaBefore, resourceQuantity(c, "tea"))
	}
	if got := e.CountryModifiers(c).Production["tea"]; math.Abs(got-def.Relic.Modifiers.Production["tea"]) > 1e-9 {
		t.Errorf("relic modifier tea = %v, want %v", got, def.Relic.Modifiers.Production["tea"])
	}
	if err := e.StartExpedition(id, def.ID); err == nil || !strings.Contains(err.Error(), "уже привезена") {
		t.Errorf("repeat expedition must fail, got %v", err)
	}
	// Все диковины → достижение «Кунсткамера».
	c.Achievements = nil
	c.Relics = nil
	for _, ex := range ExpeditionCatalog() {
		c.Relics = append(c.Relics, ex.Relic.ID)
	}
	e.processAchievements(c)
	for _, ach := range []string{"first_expedition", "all_relics"} {
		if !containsString(c.Achievements, ach) {
			t.Errorf("achievement %q must unlock, got %v", ach, c.Achievements)
		}
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
}
