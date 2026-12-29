package simulation

import (
	"math"
	"strings"
	"testing"
)

func battleTestSetup(t *testing.T) (*Engine, string, string, *Tile, *Country, *Country) {
	t.Helper()
	e := newTestEngine(t)
	a, b := adjacentPair(t, e)
	ca, cb := e.Countries[a], e.Countries[b]
	neutralModifiers(ca)
	neutralModifiers(cb)
	ensureTwoTiles(t, e, b)
	ca.Population, cb.Population = 20000, 20000
	ca.Treasury, cb.Treasury = 100000, 100000
	ca.Allies, ca.TradePartners, ca.Truces, ca.Relations = nil, nil, nil, nil
	cb.Allies, cb.TradePartners, cb.Truces, cb.Relations = nil, nil, nil, nil
	e.Wars = nil
	clearAllArmies(e)
	_, tb := borderTiles(e, a, b)
	if tb == nil {
		t.Fatal("no border tile")
	}
	if err := e.DeclareWar(a, b); err != nil {
		t.Fatalf("DeclareWar: %v", err)
	}
	return e, a, b, tb, ca, cb
}

func TestBattleTacticModifiers(t *testing.T) {
	plains := &Tile{Terrain: TerrainPlains}
	forest := &Tile{Terrain: TerrainForest}
	line := battleTacticModifiers(BattleTacticLine, BattleTacticLine, plains)
	if line.dealt != 1 || line.taken != 1 || line.morale != 1 {
		t.Errorf("line tactic must be neutral, got %+v", line)
	}
	assault := battleTacticModifiers(BattleTacticAssault, BattleTacticLine, plains)
	if assault.dealt <= 1 || assault.taken <= 1 {
		t.Errorf("assault must hit harder and take more, got %+v", assault)
	}
	entrench := battleTacticModifiers(BattleTacticEntrench, BattleTacticLine, plains)
	if entrench.taken >= 1 || entrench.dealt >= 1 {
		t.Errorf("entrench must defend better and hit weaker, got %+v", entrench)
	}
	// Натиск бьёт Обход, Обход бьёт Окоп, Окоп бьёт Натиск.
	assaultVsFlank := battleTacticModifiers(BattleTacticAssault, BattleTacticFlank, plains)
	assaultVsLine := battleTacticModifiers(BattleTacticAssault, BattleTacticLine, plains)
	if assaultVsFlank.dealt <= assaultVsLine.dealt {
		t.Errorf("assault must counter flank: %v <= %v", assaultVsFlank.dealt, assaultVsLine.dealt)
	}
	flankVsEntrench := battleTacticModifiers(BattleTacticFlank, BattleTacticEntrench, plains)
	flankVsLine := battleTacticModifiers(BattleTacticFlank, BattleTacticLine, plains)
	if flankVsEntrench.morale <= flankVsLine.morale || flankVsEntrench.dealt <= flankVsLine.dealt {
		t.Errorf("flank must counter entrench: vs entrench=%+v vs line=%+v", flankVsEntrench, flankVsLine)
	}
	entrenchVsAssault := battleTacticModifiers(BattleTacticEntrench, BattleTacticAssault, plains)
	entrenchVsLine := battleTacticModifiers(BattleTacticEntrench, BattleTacticLine, plains)
	if entrenchVsAssault.taken >= entrenchVsLine.taken {
		t.Errorf("entrench must counter assault: %v >= %v", entrenchVsAssault.taken, entrenchVsLine.taken)
	}
	flankForest := battleTacticModifiers(BattleTacticFlank, BattleTacticLine, forest)
	if flankForest.dealt >= flankVsLine.dealt || flankForest.morale >= flankVsLine.morale {
		t.Errorf("flank must be weaker in forest: %+v vs %+v", flankForest, flankVsLine)
	}
	if len(BattleTactics()) != 5 {
		t.Errorf("tactics = %d, want 5", len(BattleTactics()))
	}
	for _, id := range []string{BattleTacticLine, BattleTacticAssault, BattleTacticFlank, BattleTacticEntrench, BattleTacticGoose} {
		if _, ok := LookupBattleTactic(id); !ok || BattleTacticTitle(id) == "" {
			t.Errorf("tactic %q missing or has empty title", id)
		}
	}
}

func TestBattleLifecycleAndTactics(t *testing.T) {
	e, a, b, tb, ca, _ := battleTestSetup(t)
	e.PlayerCountry = a
	ca.GooseDays = 5
	for i := 0; i < 5; i++ {
		e.addArmy(a, "Атакующие", tb.Q, tb.R, 300, 100)
	}
	for i := 0; i < 4; i++ {
		e.addArmy(b, "Защитники", tb.Q, tb.R, 250, 100)
	}
	e.processArmies()
	if len(e.Battles) != 1 {
		t.Fatalf("battles = %d, want 1", len(e.Battles))
	}
	battle := e.BattleAt(tb.Q, tb.R)
	if battle == nil || battle.AttackerID != a || battle.DefenderID != b || battle.MaxDays != BattleMaxDays {
		t.Fatalf("battle not initialized: %+v", battle)
	}
	if len(battle.Log) == 0 || battle.StartAttackerSize <= 0 || battle.StartDefenderSize <= 0 {
		t.Errorf("battle start log/sizes missing: %+v", battle)
	}
	frontage := e.BattleFrontage(battle)
	if frontage < 1 || frontage > BattleFrontageOpen+1 {
		t.Errorf("frontage out of range: %d", frontage)
	}
	front, reserve := e.BattleSideArmies(battle, a)
	if len(front) != frontage || len(front)+len(reserve) != 5 {
		t.Errorf("front/reserve split wrong: front=%d reserve=%d frontage=%d", len(front), len(reserve), frontage)
	}
	if e.BattleSidePower(battle, a) <= 0 || e.BattleSidePower(battle, b) <= 0 {
		t.Errorf("side powers must be positive")
	}

	// Гусиный клич: один раз за битву, доступен при трофейном гусе.
	if !e.BattleGooseAvailable(ca) {
		t.Fatal("goose shout must be available with GooseDays > 0")
	}
	if err := e.SetBattleTactic(a, battle.ID, BattleTacticGoose); err != nil {
		t.Fatalf("SetBattleTactic goose: %v", err)
	}
	if !battle.AttackerGooseUsed || ca.GooseShouts != 1 || !strings.Contains(strings.Join(battle.Log, "\n"), "Гусиный клич") {
		t.Errorf("goose shout not applied: used=%v shouts=%d log=%v", battle.AttackerGooseUsed, ca.GooseShouts, battle.Log)
	}
	if err := e.SetBattleTactic(a, battle.ID, BattleTacticGoose); err == nil || !strings.Contains(err.Error(), "уже") {
		t.Errorf("second goose shout must fail, got %v", err)
	}
	if err := e.SetBattleTactic(a, battle.ID, BattleTacticAssault); err != nil {
		t.Fatalf("change tactic: %v", err)
	}
	if battle.AttackerTactic != BattleTacticAssault {
		t.Errorf("tactic not changed: %q", battle.AttackerTactic)
	}
	if err := e.SetBattleTactic(a, battle.ID, "dance"); err == nil {
		t.Error("unknown tactic must fail")
	}
	if err := e.SetBattleTactic("no-such-country", battle.ID, BattleTacticLine); err == nil {
		t.Error("foreign country must not set tactic")
	}

	// Битва идёт по дням и заканчивается не мгновенно.
	if len(e.Battles) != 1 {
		t.Fatal("battle must not resolve on creation day")
	}
	ended := false
	for day := 0; day < BattleMaxDays+3; day++ {
		e.Time++
		e.processArmies()
		if e.BattleByID(battle.ID) == nil {
			ended = true
			break
		}
	}
	if !ended {
		t.Fatalf("battle did not end in %d days: %+v", BattleMaxDays+3, battle)
	}
	if battle.Days < 1 || battle.Days > BattleMaxDays {
		t.Errorf("battle days = %d, want 1..%d", battle.Days, BattleMaxDays)
	}
	if ca.BattlesWon == 0 && e.Countries[b].BattlesWon == 0 {
		t.Errorf("one side must get battle win credit: a=%d b=%d", ca.BattlesWon, e.Countries[b].BattlesWon)
	}
	var lines []string
	for _, entry := range e.ChronicleEntries() {
		lines = append(lines, entry.Text)
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "Бой за гекс") {
		t.Errorf("battle result must be chronicled, got %q", joined)
	}
}

func TestBattleVictoryCaptureAndAchievements(t *testing.T) {
	e, a, b, tb, ca, _ := battleTestSetup(t)
	e.PlayerCountry = a
	ca.GooseDays = 3
	e.addArmy(a, "Богатыри", tb.Q, tb.R, 1400, 100)
	e.addArmy(b, "Селяне", tb.Q, tb.R, 250, 100)
	e.processArmies()
	battle := e.BattleAt(tb.Q, tb.R)
	if battle == nil {
		t.Fatal("battle not started")
	}
	if err := e.SetBattleTactic(a, battle.ID, BattleTacticGoose); err != nil {
		t.Fatalf("goose: %v", err)
	}
	for day := 0; day < BattleMaxDays+4 && e.BattleByID(battle.ID) != nil; day++ {
		e.Time++
		e.processArmies()
	}
	if e.BattleByID(battle.ID) != nil {
		t.Fatal("battle should have ended")
	}
	if ca.BattlesWon == 0 {
		t.Fatalf("stronger attacker must win the battle: %+v", battle)
	}
	// После победы атакующий занимает гекс.
	captured := false
	for day := 0; day < 12; day++ {
		e.Time++
		e.processArmies()
		if tb.Owner == a {
			captured = true
			break
		}
	}
	if !captured {
		t.Errorf("winner must capture tile after battle: owner=%q occupier=%q occ=%d/%d", tb.Owner, tb.Occupier, tb.Occupation, tb.OccupationNeed)
	}
	// Достижения за битвы.
	ca.BattlesWon = 3
	ca.PyrrhicWins = 1
	ca.OutnumberedWins = 1
	ca.Achievements = nil
	e.processAchievements(ca)
	for _, ach := range []string{"battle_thunder", "goose_shout", "pyrrhic", "battle_command"} {
		if !containsString(ca.Achievements, ach) {
			t.Errorf("achievement %q must unlock, got %v", ach, ca.Achievements)
		}
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}
}

func TestBattleRetreatAndAI(t *testing.T) {
	e, a, b, tb, _, cb := battleTestSetup(t)
	e.PlayerCountry = ""
	e.addArmy(a, "Атакующие", tb.Q, tb.R, 500, 100)
	e.addArmy(b, "Защитники", tb.Q, tb.R, 500, 100)
	e.processArmies()
	battle := e.BattleAt(tb.Q, tb.R)
	if battle == nil {
		t.Fatal("battle not started")
	}
	// ИИ сам выбирает тактики.
	if _, ok := LookupBattleTactic(battle.AttackerTactic); !ok {
		t.Errorf("AI attacker tactic invalid: %q", battle.AttackerTactic)
	}
	if _, ok := LookupBattleTactic(battle.DefenderTactic); !ok {
		t.Errorf("AI defender tactic invalid: %q", battle.DefenderTactic)
	}
	// ИИ-страны воюют автоматически, без участия игрока.
	for day := 0; day < BattleMaxDays+3 && e.BattleByID(battle.ID) != nil; day++ {
		e.Time++
		e.processArmies()
	}
	if e.BattleByID(battle.ID) != nil {
		t.Fatal("AI vs AI battle did not resolve")
	}
	if cb.BattlesWon == 0 && e.Countries[a].BattlesWon == 0 {
		t.Error("AI battle must credit a winner")
	}
	// Отступление игрока: битва сразу заканчивается победой врага.
	e.Battles = nil
	e.Armies = nil
	e.addArmy(a, "Мои", tb.Q, tb.R, 400, 100)
	e.addArmy(b, "Чужие", tb.Q, tb.R, 400, 100)
	e.PlayerCountry = a
	e.processArmies()
	battle = e.BattleAt(tb.Q, tb.R)
	if battle == nil {
		t.Fatal("second battle not started")
	}
	if err := e.RetreatFromBattle(a, battle.ID); err != nil {
		t.Fatalf("RetreatFromBattle: %v", err)
	}
	if e.BattleByID(battle.ID) != nil {
		t.Error("retreat must end the battle")
	}
	if cb.BattlesWon == 0 {
		t.Error("retreating side's opponent must get the win")
	}
	if err := e.RetreatFromBattle(a, battle.ID); err == nil {
		t.Error("retreat from finished battle must fail")
	}
}

func TestArmyReinforceMergeSplit(t *testing.T) {
	e := newTestEngine(t)
	e.PlayerCountry = ""
	clearAllArmies(e)
	a := firstID(e)
	ca := e.Countries[a]
	neutralModifiers(ca)
	ca.Treasury = 1000
	ca.Population = 30000
	addResource(ca, "tools", 500)
	addResource(ca, "iron", 500)
	tile := e.World.TilesByOwner(a)[0]
	tile.City = 1
	tile.Population = 30000
	army := e.addArmy(a, "Первый", tile.Q, tile.R, 300, 60)
	army.MaxStrength = 500

	offer := e.ArmyReinforceOffer(a, army.ID)
	if offer.Reason != "" || offer.Missing != 200 || offer.Treasury != 10 || offer.Tools != 2 || offer.Iron != 1 {
		t.Fatalf("reinforce offer wrong: %+v", offer)
	}
	beforeTreasury := ca.Treasury
	if err := e.ReinforceArmy(a, army.ID); err != nil {
		t.Fatalf("ReinforceArmy: %v", err)
	}
	if math.Abs(army.Strength-500) > 1e-9 || army.Morale <= 60 {
		t.Errorf("army after reinforce: strength=%v morale=%v", army.Strength, army.Morale)
	}
	if math.Abs(ca.Treasury-(beforeTreasury-10)) > 1e-9 || ca.Population != 29800 {
		t.Errorf("reinforce costs wrong: treasury=%v pop=%d", ca.Treasury, ca.Population)
	}
	if err := e.ReinforceArmy(a, army.ID); err == nil || !strings.Contains(err.Error(), "укомплектован") {
		t.Errorf("full army reinforce must fail, got %v", err)
	}
	// На чужой земле пополнять нельзя.
	army.Strength = 300
	var foreign *Tile
	for _, tl := range e.World.Tiles {
		if tl.Owner != a && tl.Terrain != TerrainSea {
			foreign = tl
			break
		}
	}
	if foreign != nil {
		army.Q, army.R = foreign.Q, foreign.R
		if err := e.ReinforceArmy(a, army.ID); err == nil || !strings.Contains(err.Error(), "своей земле") {
			t.Errorf("reinforce on foreign tile must fail with land reason, got %v", err)
		}
		army.Q, army.R = tile.Q, tile.R
	}

	// Объединение.
	second := e.addArmy(a, "Второй", tile.Q, tile.R, 250, 80)
	second.MaxStrength = 400
	if err := e.MergeArmies(a, army.ID); err != nil {
		t.Fatalf("MergeArmies: %v", err)
	}
	if len(e.Armies) != 1 || e.LookupArmy(second.ID) != nil {
		t.Fatalf("merge must leave one army, got %d", len(e.Armies))
	}
	if math.Abs(army.Strength-550) > 1e-9 || math.Abs(army.MaxStrength-900) > 1e-9 {
		t.Errorf("merged army stats wrong: strength=%v max=%v", army.Strength, army.MaxStrength)
	}
	if err := e.MergeArmies(a, army.ID); err == nil {
		t.Error("merge without other armies must fail")
	}

	// Разделение.
	if err := e.SplitArmy(a, army.ID); err != nil {
		t.Fatalf("SplitArmy: %v", err)
	}
	if len(e.Armies) != 2 {
		t.Fatalf("split must create second army, got %d", len(e.Armies))
	}
	sum := 0.0
	for _, cur := range e.Armies {
		if cur.Owner == a {
			sum += cur.Strength
		}
	}
	if math.Abs(sum-550) > 1e-9 {
		t.Errorf("split must preserve total strength, got %v", sum)
	}
	// В пути и в бою объединять/делить/пополнять нельзя.
	army.Moving = true
	if err := e.SplitArmy(a, army.ID); err == nil {
		t.Error("split moving army must fail")
	}
	if err := e.MergeArmies(a, army.ID); err == nil {
		t.Error("merge moving army must fail")
	}
	army.Moving = false
	army.Strength = 50
	if err := e.SplitArmy(a, army.ID); err == nil || !strings.Contains(err.Error(), "хотя бы") {
		t.Errorf("small army split must fail, got %v", err)
	}
}
