package simulation

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func giveTestResource(c *Country, key string, amount float64) {
	if c.Resources == nil {
		c.Resources = map[string]*Resource{}
	}
	if res, ok := c.Resources[key]; ok && res != nil {
		res.Quantity = amount
		return
	}
	c.Resources[key] = &Resource{Name: key, Price: 1, Quantity: amount}
}

func tribeTestSetup(t *testing.T, seed int64) (*Engine, *Country) {
	t.Helper()
	e := NewEngine(seed)
	e.EventsByEra = map[Era][]RandomEvent{}
	e.PlayerCountry = e.CountryIDs()[0]
	e.Soften = true
	e.PlayerAssist = true
	e.EnsureStoneAges()
	c := e.Countries[e.PlayerCountry]
	c.StoneStage = 1 // «Родовая община» — стартовый отпор снят
	for _, key := range []string{"wheat", "pottery", "tools", "wool", "iron"} {
		giveTestResource(c, key, 100000)
	}
	return e, c
}

func findTribeTileMatching(e *Engine, match func(*Tribe) bool) *Tile {
	for _, tile := range e.World.Tiles {
		if tile != nil && tile.Tribe != nil && match(tile.Tribe) {
			return tile
		}
	}
	return nil
}

func findAdjacentTribeTile(e *Engine, countryID string, match func(*Tribe) bool) *Tile {
	for _, tile := range e.adjacentTribeTiles(countryID) {
		if tile != nil && tile.Tribe != nil && match(tile.Tribe) {
			return tile
		}
	}
	return nil
}

// TestTribeQuestChainAndPledge (0.21): три ступени поручений, награды,
// финальная клятва дружбы, обычай племени, торговля и сниженный порог
// присоединения для союзного племени.
func TestTribeQuestChainAndPledge(t *testing.T) {
	e, c := tribeTestSetup(t, 42)
	tile := findAdjacentTribeTile(e, c.ID, func(tr *Tribe) bool { return tr.Trait != "warlike" && tr.Trait != "proud" })
	if tile == nil {
		tile = findTribeTileMatching(e, func(tr *Tribe) bool { return tr.Trait != "warlike" && tr.Trait != "proud" })
	}
	if tile == nil {
		t.Fatal("no deliver-type tribe in world")
	}
	tribe := tile.Tribe
	tribe.Attitude[c.ID] = 0
	tribe.QuestDone = nil
	if tribe.Gift == "" {
		tribe.Gift = "forest_ear"
	}
	attBefore := attitudeTo(tribe, c.ID)
	treasuryBefore := c.Treasury
	laughBefore := c.LaughPoints

	var lastDef TribeQuestDef
	for tier := 1; tier <= TribeQuestMaxTier; tier++ {
		def, err := e.TribeQuestFor(c.ID, tile.Q, tile.R)
		if err != nil {
			t.Fatalf("tier %d: TribeQuestFor: %v", tier, err)
		}
		if def.Tier != tier || def.Kind != "deliver" || def.Amount <= 0 || def.Resource == "" {
			t.Fatalf("tier %d: unexpected quest def %+v", tier, def)
		}
		beforeQty := resourceQuantity(c, def.Resource)
		if _, err := e.CanCompleteTribeQuest(c.ID, tile.Q, tile.R); err != nil {
			t.Fatalf("tier %d: CanCompleteTribeQuest: %v", tier, err)
		}
		got, err := e.CompleteTribeQuest(c.ID, tile.Q, tile.R)
		if err != nil {
			t.Fatalf("tier %d: CompleteTribeQuest: %v", tier, err)
		}
		if got.Tier != tier {
			t.Errorf("completed tier = %d, want %d", got.Tier, tier)
		}
		if afterQty := resourceQuantity(c, def.Resource); math.Abs((beforeQty-afterQty)-def.Amount) > 1e-6 {
			t.Errorf("tier %d: resource spent %v, want %v", tier, beforeQty-afterQty, def.Amount)
		}
		if tribe.QuestDone[c.ID] != tier {
			t.Errorf("tier %d: QuestDone = %d", tier, tribe.QuestDone[c.ID])
		}
		lastDef = def
	}
	if c.TribeQuestsDone != TribeQuestMaxTier {
		t.Errorf("TribeQuestsDone = %d, want %d", c.TribeQuestsDone, TribeQuestMaxTier)
	}
	if attNow := attitudeTo(tribe, c.ID); attNow <= attBefore {
		t.Errorf("attitude did not grow: %d -> %d", attBefore, attNow)
	}
	if c.Treasury <= treasuryBefore || c.LaughPoints <= laughBefore {
		t.Errorf("quest rewards missing: treasury %v->%v laugh %v->%v", treasuryBefore, c.Treasury, laughBefore, c.LaughPoints)
	}
	if !TribePledged(tribe, c.ID) || c.TribePledges != 1 {
		t.Errorf("final quest must pledge tribe: pledged=%v count=%d", TribePledged(tribe, c.ID), c.TribePledges)
	}
	if IsGreatTribe(tribe) && c.TribeGreatPledges != 1 {
		t.Errorf("great tribe pledge counter = %d, want 1", c.TribeGreatPledges)
	}
	if !containsString(c.TribeGifts, tribe.Gift) {
		t.Errorf("pledge must share tribe gift %q: %v", tribe.Gift, c.TribeGifts)
	}
	if !tribe.Trade[c.ID] {
		t.Error("pledge must establish trade")
	}
	if attitudeTo(tribe, c.ID) < 80 {
		t.Errorf("pledged attitude = %d, want >= 80", attitudeTo(tribe, c.ID))
	}
	if _, err := e.TribeQuestFor(c.ID, tile.Q, tile.R); err == nil {
		t.Error("all three tiers done: further quests must be unavailable")
	}

	// Союзному племени для присоединения достаточно отношения 50.
	tribe.Attitude[c.ID] = 55
	if err := e.JoinTribe(c.ID, tile.Q, tile.R); err != nil {
		t.Errorf("pledged tribe should join at attitude 55: %v", err)
	}
	if tile.Tribe != nil || tile.Owner != c.ID {
		t.Error("pledged tribe did not join the country")
	}
	if c.TribePledges != 0 {
		t.Errorf("annexing pledged tribe must release pledge credit: %d", c.TribePledges)
	}
	_ = lastDef
}

// TestTribeQuestLockedAndTrial: обиженное племя не даёт поручений, а
// воинственное предлагает испытание силы и награждает за ополчение.
func TestTribeQuestLockedAndTrial(t *testing.T) {
	e, c := tribeTestSetup(t, 43)
	deliver := findTribeTileMatching(e, func(tr *Tribe) bool { return tr.Trait != "warlike" && tr.Trait != "proud" })
	if deliver == nil {
		t.Fatal("no deliver tribe")
	}
	deliver.Tribe.Attitude[c.ID] = -50
	deliver.Tribe.QuestDone = nil
	if _, err := e.TribeQuestFor(c.ID, deliver.Q, deliver.R); err == nil || !strings.Contains(err.Error(), "обижено") {
		t.Errorf("offended tribe must lock quests: err=%v", err)
	}

	trial := findTribeTileMatching(e, func(tr *Tribe) bool { return tr.Trait == "warlike" || tr.Trait == "proud" })
	if trial == nil {
		t.Fatal("no trial tribe")
	}
	trialTribe := trial.Tribe
	trialTribe.Attitude[c.ID] = 10
	trialTribe.QuestDone = nil
	// Сначала страна слабая: мало людей и никаких инструментов.
	c.Population = 1000
	giveTestResource(c, "tools", 0)
	def, err := e.TribeQuestFor(c.ID, trial.Q, trial.R)
	if err != nil {
		t.Fatalf("trial quest: %v", err)
	}
	if def.Kind != "trial" || def.NeedArmy <= 0 {
		t.Fatalf("unexpected trial quest: %+v", def)
	}
	if _, err := e.CanCompleteTribeQuest(c.ID, trial.Q, trial.R); err == nil {
		t.Error("weak country must not pass the trial")
	}
	// Поднимаем ополчение выше требуемого и проходим испытание.
	c.Population = int(def.NeedArmy/0.06) + 20000
	if _, err := e.CanCompleteTribeQuest(c.ID, trial.Q, trial.R); err != nil {
		t.Fatalf("strong country must pass trial: %v", err)
	}
	attBefore := attitudeTo(trialTribe, c.ID)
	if _, err := e.CompleteTribeQuest(c.ID, trial.Q, trial.R); err != nil {
		t.Fatalf("CompleteTribeQuest trial: %v", err)
	}
	if attitudeTo(trialTribe, c.ID) != attBefore+def.RewardAttitude {
		t.Errorf("trial attitude = %d, want %d", attitudeTo(trialTribe, c.ID), attBefore+def.RewardAttitude)
	}
	if c.TribeQuestsDone != 1 {
		t.Errorf("TribeQuestsDone = %d, want 1", c.TribeQuestsDone)
	}
}

// TestTribePledgeGiftsAndBreak: союзное племя шлёт дары, клятва рвётся при
// нападении, а при присоединении освобождает счётчик союзов.
func TestTribePledgeGiftsAndBreak(t *testing.T) {
	e, c := tribeTestSetup(t, 44)
	tile := findTribeTileMatching(e, func(tr *Tribe) bool { return tr.Trait != "warlike" && tr.Trait != "proud" })
	if tile == nil {
		t.Fatal("no deliver tribe")
	}
	tribe := tile.Tribe
	if !e.pledgeTribe(c, tribe) {
		t.Fatal("pledgeTribe returned false")
	}
	if !TribePledged(tribe, c.ID) || c.TribePledges != 1 || !tribe.Trade[c.ID] {
		t.Fatalf("pledge state wrong: pledged=%v count=%d trade=%v", TribePledged(tribe, c.ID), c.TribePledges, tribe.Trade[c.ID])
	}
	if attitudeTo(tribe, c.ID) < 80 {
		t.Errorf("pledged attitude = %d, want >= 80", attitudeTo(tribe, c.ID))
	}

	// Дары союзника раз в 30 дней.
	wheatBefore := resourceQuantity(c, "wheat")
	laughBefore := c.LaughPoints
	e.Time = 30
	e.processTribes()
	if resourceQuantity(c, "wheat") <= wheatBefore {
		t.Errorf("pledged tribe did not send a gift: wheat %v -> %v", wheatBefore, resourceQuantity(c, "wheat"))
	}
	if c.LaughPoints <= laughBefore {
		t.Errorf("pledged gift did not add laugh: %v -> %v", laughBefore, c.LaughPoints)
	}

	// Атака на союзника разрывает клятву.
	e.breakTribePledge(c, tribe)
	if TribePledged(tribe, c.ID) || c.TribePledges != 0 {
		t.Errorf("breakTribePledge left state: pledged=%v count=%d", TribePledged(tribe, c.ID), c.TribePledges)
	}
	// Без клятвы отношения 55 недостаточно для присоединения.
	tribe.Attitude[c.ID] = 55
	if err := e.JoinTribe(c.ID, tile.Q, tile.R); err == nil {
		t.Error("non-pledged tribe must not join at attitude 55")
	}
	// Вернули клятву — теперь можно.
	e.pledgeTribe(c, tribe)
	tribe.Attitude[c.ID] = 55
	if err := e.JoinTribe(c.ID, tile.Q, tile.R); err != nil {
		t.Fatalf("pledged JoinTribe at 55: %v", err)
	}
	if c.TribePledges != 0 {
		t.Errorf("join must release pledge credit: %d", c.TribePledges)
	}
}

// TestGreatTribeAndGrowth: Великое племя (от 25 тыс.) крепче на 10%, а рост
// племён переводит их через порог и синхронизирует население гекса.
func TestGreatTribeAndGrowth(t *testing.T) {
	e, c := tribeTestSetup(t, 45)
	small := &Tribe{ID: "t-small", Population: GreatTribePopulation - 1, Trait: "peaceful"}
	great := &Tribe{ID: "t-great", Population: GreatTribePopulation, Trait: "peaceful"}
	if IsGreatTribe(small) || !IsGreatTribe(great) || IsGreatTribe(nil) {
		t.Fatal("IsGreatTribe threshold wrong")
	}
	smallPower := e.TribePowerFor(c.ID, small, TerrainPlains)
	// Сравниваем при одинаковой базовой силе: у great население на 1 больше,
	// поэтому его сила должна быть заметно выше, чем +1% от населения.
	greatPower := e.TribePowerFor(c.ID, great, TerrainPlains)
	if greatPower <= smallPower*1.09 {
		t.Errorf("great tribe must be at least 10%% stronger: %v vs %v", greatPower, smallPower)
	}

	tile := findTribeTileMatching(e, func(tr *Tribe) bool { return !IsGreatTribe(tr) })
	if tile == nil {
		t.Skip("no non-great tribe to grow")
	}
	tile.Tribe.Population = GreatTribePopulation - 5
	tile.Population = tile.Tribe.Population
	e.Time = 30
	e.processTribes()
	if tile.Tribe.Population <= GreatTribePopulation-5 {
		t.Errorf("tribe did not grow: %d", tile.Tribe.Population)
	}
	if tile.Population != tile.Tribe.Population {
		t.Errorf("tile population not synced: %d vs %d", tile.Population, tile.Tribe.Population)
	}
	if !IsGreatTribe(tile.Tribe) {
		t.Errorf("tribe above threshold must be Great: %d", tile.Tribe.Population)
	}
}

// TestTribeRaids: обиженное воинственное племя набегает на соседа, забирает
// часть пшеницы и казны, а присягнувшее племя и Soften=false не набегают.
func TestTribeRaids(t *testing.T) {
	e, c := tribeTestSetup(t, 46)
	tile := findAdjacentTribeTile(e, c.ID, func(tr *Tribe) bool { return true })
	if tile == nil {
		t.Skip("no adjacent tribe")
	}
	tribe := tile.Tribe
	tribe.Trait = "warlike"
	tribe.Pledged = nil
	tribe.QuestDone = nil
	// Ищем день, в который детерминированный жребий разрешит набег.
	raidTime := -1
	for k := 0; k < 12; k++ {
		day := tribeRaidDayOffset + k*tribeLifeInterval
		if int(stableHash(tribe.ID, "raid", c.ID, fmt.Sprintf("%d", day/tribeLifeInterval))%100) < 55 {
			raidTime = day
			break
		}
	}
	if raidTime < 0 {
		t.Skip("no raid day for this tribe")
	}
	tribe.Attitude[c.ID] = -60
	giveTestResource(c, "wheat", 200)
	c.Treasury = 200
	treasuryBefore := c.Treasury
	e.Time = raidTime
	e.tribeRaids()
	if resourceQuantity(c, "wheat") >= 200 {
		t.Errorf("raid did not take wheat: %v", resourceQuantity(c, "wheat"))
	}
	if c.Treasury >= treasuryBefore {
		t.Errorf("raid did not take treasury: %v >= %v", c.Treasury, treasuryBefore)
	}
	if tribe.Attitude[c.ID] != -62 {
		t.Errorf("raid attitude = %d, want -62", tribe.Attitude[c.ID])
	}
	found := false
	for _, entry := range e.Chronicle {
		if strings.Contains(entry.Text, "совершило набег") {
			found = true
			break
		}
	}
	if !found {
		t.Error("raid not mentioned in chronicle")
	}

	// Присягнувшее племя не набегает даже при плохом отношении.
	e.pledgeTribe(c, tribe)
	tribe.Attitude[c.ID] = -60
	// Клятва ставит отношение 80 — вернём враждебность для проверки флага Pledged.
	wheatBefore := resourceQuantity(c, "wheat")
	e.tribeRaids()
	if resourceQuantity(c, "wheat") < wheatBefore {
		t.Error("pledged tribe must not raid")
	}

	// Без Soften (старые точные тесты движка) тик племён ничего не делает.
	e2 := NewEngine(46)
	e2.PlayerCountry = e2.CountryIDs()[0]
	tile2 := e2.adjacentTribeTiles(e2.PlayerCountry)[0]
	tile2.Tribe.Attitude[e2.PlayerCountry] = -80
	c2 := e2.Countries[e2.PlayerCountry]
	c2.Treasury = 200
	giveTestResource(c2, "wheat", 200)
	e2.Time = 30
	e2.processTribes()
	if c2.Treasury != 200 || resourceQuantity(c2, "wheat") != 200 || tile2.Tribe.Population == 0 {
		t.Error("processTribes must be a no-op without Soften")
	}
}
