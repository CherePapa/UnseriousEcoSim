package simulation

import (
	"strings"
	"testing"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// neutralResearchSetup: монархия не даёт бонусов к науке и производству,
// а лояльность сословий при ней держится в нейтральной зоне (не ниже 35).
func neutralResearchSetup(c *Country) {
	c.Government = "monarchy"
	c.Ruler = &Ruler{Name: "Тест", Quirk: "none", TicksLeft: 1 << 30}
	c.Privileges = nil
	c.TribeGifts = nil
}

func hasTech(list []gamedata.Tech, id string) bool {
	for _, tech := range list {
		if tech.ID == id {
			return true
		}
	}
	return false
}

func TestAvailableTechsHidesLocked(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]

	avail := e.AvailableTechs(id)
	// На старте доступны: 2 опорные технологии без предпосылок (Огонь,
	// Каменные орудия) + 15 первых ступеней веток.
	if len(avail) != 17 {
		t.Fatalf("available techs at start = %d, want 17", len(avail))
	}
	for _, want := range []string{"fire", "stone_tools", "b_farming_1", "b_state_1"} {
		if !hasTech(avail, want) {
			t.Errorf("available techs must include %q", want)
		}
	}
	for _, hidden := range []string{"pottery", "bronze_working", "writing", "b_farming_2", "mut_iron_lungs_1"} {
		if hasTech(avail, hidden) {
			t.Errorf("locked tech %q must not be listed as available", hidden)
		}
	}

	// Изучили «Огонь» — он пропал из доступных, а «Гончарное дело» появилось.
	c.Techs = append(c.Techs, "fire")
	avail = e.AvailableTechs(id)
	if hasTech(avail, "fire") {
		t.Error("learned tech must not be available")
	}
	if !hasTech(avail, "pottery") {
		t.Error("pottery must become available after fire")
	}

	// Найденная мутация открывает свои мутированные технологии,
	// но не чужие и не те, что требуют ещё и технологий.
	c.Mutations = append(c.Mutations, "iron_lungs")
	avail = e.AvailableTechs(id)
	if !hasTech(avail, "mut_iron_lungs_1") {
		t.Error("mut_iron_lungs_1 must be available after discovering iron_lungs")
	}
	if hasTech(avail, "mut_iron_lungs_2") {
		t.Error("second stage of a mutated branch must stay locked")
	}
	if hasTech(avail, "weaving") || hasTech(avail, "mut_wool_skin_1") {
		t.Error("techs of other mutations must stay locked")
	}
}

func TestTechLeadsToAndMutationRequirements(t *testing.T) {
	if leads := TechLeadsTo("fire"); !containsString(leads, "pottery") {
		t.Errorf("fire must lead to pottery, got %v", leads)
	}
	bronze := TechLeadsTo("bronze_working")
	for _, want := range []string{"wheel", "bloomery", "weaving"} {
		if !containsString(bronze, want) {
			t.Errorf("bronze_working must lead to %q, got %v", want, bronze)
		}
	}
	if leads := TechLeadsTo("b_farming_1"); !containsString(leads, "b_farming_2") {
		t.Errorf("branch stage must lead to the next stage, got %v", leads)
	}
	if leads := TechLeadsTo("nonexistent"); len(leads) != 0 {
		t.Errorf("unknown tech must not lead anywhere, got %v", leads)
	}
	muts := MutationsRequiringTech("bronze_working")
	for _, want := range []string{"wool_skin", "iron_lungs"} {
		if !containsString(muts, want) {
			t.Errorf("mutations requiring bronze_working must include %q, got %v", want, muts)
		}
	}
}

func almostEqualEps(a, b, eps float64) bool {
	d := a - b
	return d < eps && d > -eps
}

func TestScienceCatalogConsistency(t *testing.T) {
	goods := Goods()
	knownGoods := map[string]bool{}
	for _, good := range goods {
		knownGoods[good.ID] = true
	}

	techs := Technologies()
	if len(techs) == 0 {
		t.Fatal("tech registry is empty")
	}
	techIDs := map[string]bool{}
	for _, tech := range techs {
		techIDs[tech.ID] = true
	}
	mutations := Mutations()
	if len(mutations) == 0 {
		t.Fatal("mutation registry is empty")
	}
	mutationIDs := map[string]bool{}
	for _, m := range mutations {
		mutationIDs[m.ID] = true
	}

	bronzeTech, industrialTech, requiresMutation := false, false, false
	for _, tech := range techs {
		for _, id := range tech.Requires {
			if !techIDs[id] {
				t.Errorf("tech %s requires unknown tech %q", tech.ID, id)
			}
		}
		for _, id := range tech.RequiresMutations {
			requiresMutation = true
			if !mutationIDs[id] {
				t.Errorf("tech %s requires unknown mutation %q", tech.ID, id)
			}
		}
		if tech.SetsEra != "" {
			if _, ok := ParseEra(tech.SetsEra); !ok {
				t.Errorf("tech %s: unknown sets_era %q", tech.ID, tech.SetsEra)
			}
			if tech.SetsEra == "bronze" {
				bronzeTech = true
			}
			if tech.SetsEra == "industrial" {
				industrialTech = true
			}
		}
		for key := range tech.Modifiers.Production {
			if !knownGoods[key] {
				t.Errorf("tech %s: production modifier for unknown good %q", tech.ID, key)
			}
		}
	}

	mutationUnlocksTech := false
	for _, m := range mutations {
		req := m.Requires
		for _, id := range req.Techs {
			if !techIDs[id] {
				t.Errorf("mutation %s requires unknown tech %q", m.ID, id)
			}
		}
		for _, id := range req.Mutations {
			if !mutationIDs[id] {
				t.Errorf("mutation %s requires unknown mutation %q", m.ID, id)
			}
		}
		for _, id := range req.Buildings {
			if _, ok := LookupBuilding(id); !ok {
				t.Errorf("mutation %s requires unknown building %q", m.ID, id)
			}
		}
		for key := range req.Resources {
			if !knownGoods[key] {
				t.Errorf("mutation %s requires unknown resource %q", m.ID, key)
			}
		}
		if req.Era != "" {
			if _, ok := ParseEra(req.Era); !ok {
				t.Errorf("mutation %s: unknown era %q", m.ID, req.Era)
			}
		}
		for key := range m.Modifiers.Production {
			if !knownGoods[key] {
				t.Errorf("mutation %s: production modifier for unknown good %q", m.ID, key)
			}
		}
		if len(TechsUnlockedByMutation(m.ID)) > 0 {
			mutationUnlocksTech = true
		}
	}

	if !bronzeTech || !industrialTech {
		t.Error("tech tree must contain technologies that advance to bronze and industrial eras")
	}
	if !requiresMutation {
		t.Error("at least one technology must require a mutation")
	}
	if !mutationUnlocksTech {
		t.Error("at least one mutation must unlock a technology")
	}
}

func TestResearchProgressAndCompletion(t *testing.T) {
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]
	c.Population = 12000 // фиксируем население, чтобы скорость науки была ровно 7.0
	neutralResearchSetup(c)

	if got, want := e.ResearchPerTick(c), 7.0; !almostEqualEps(got, want, 1e-9) {
		t.Fatalf("research per tick = %v, want %v", got, want)
	}
	if err := e.SetResearch(firstID(e), "fire"); err != nil {
		t.Fatalf("SetResearch: %v", err)
	}
	for i := 0; i < 3; i++ {
		e.Tick()
	}
	if c.Research != "fire" || !almostEqualEps(c.ResearchPoints, 21, 1e-9) {
		t.Fatalf("after 3 ticks: research=%q points=%v, want fire/21", c.Research, c.ResearchPoints)
	}
	if e.HasTech(firstID(e), "fire") {
		t.Fatal("fire must not be learned before accumulating its cost")
	}

	e.Tick()
	if !e.HasTech(firstID(e), "fire") {
		t.Fatal("fire must be learned after 4 ticks")
	}
	if c.Research != "" || c.ResearchPoints != 0 {
		t.Errorf("after completion: research=%q points=%v, want empty/0", c.Research, c.ResearchPoints)
	}
	// Бонус технологии сразу влияет на скорость исследований: 7 * 1.1 = 7.7.
	if got, want := e.ResearchPerTick(c), 7.7; !almostEqualEps(got, want, 1e-9) {
		t.Errorf("research per tick after fire = %v, want %v", got, want)
	}
}

func TestSetResearchRules(t *testing.T) {
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]

	if err := e.SetResearch(firstID(e), "nope"); err == nil {
		t.Error("expected error for unknown technology")
	}
	if err := e.SetResearch(firstID(e), "pottery"); err == nil {
		t.Error("expected error when prerequisites are not met")
	}
	if err := e.SetResearch("XXX", "fire"); err == nil {
		t.Error("expected error for unknown country")
	}
	if err := e.SetResearch(firstID(e), "fire"); err != nil {
		t.Fatalf("SetResearch fire: %v", err)
	}
	e.Tick()
	if c.ResearchPoints <= 0 {
		t.Fatal("expected research progress after a tick")
	}
	// Смена темы сбрасывает накопленный прогресс.
	if err := e.SetResearch(firstID(e), "stone_tools"); err != nil {
		t.Fatalf("SetResearch stone_tools: %v", err)
	}
	if c.Research != "stone_tools" || c.ResearchPoints != 0 {
		t.Errorf("after switching: research=%q points=%v, want stone_tools/0", c.Research, c.ResearchPoints)
	}
	// Изученную технологию выбрать нельзя.
	c.Techs = append(c.Techs, "fire")
	if err := e.SetResearch(firstID(e), "fire"); err == nil {
		t.Error("expected error when researching an already learned technology")
	}
	// Технология, требующая мутацию, недоступна без неё.
	c.Techs = append(c.Techs, "stone_tools")
	if err := e.SetResearch(firstID(e), "weaving"); err == nil {
		t.Error("expected error for tech requiring a mutation")
	}
	// Мутация есть, но не хватает технологии-предпосылки.
	c.Mutations = append(c.Mutations, "wool_skin")
	c.Techs = []string{"fire"} // убираем stone_tools, bronze_working не изучена
	if err := e.SetResearch(firstID(e), "weaving"); err == nil {
		t.Error("expected error when tech prerequisite is missing")
	}
}

func TestEraAdvancedByTechnology(t *testing.T) {
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]
	c.Population = 12000 // скорость науки 7.0 без бонусов, 7.7 с «Огнём»
	neutralResearchSetup(c)

	// Готовим предпосылки для бронзы.
	c.Techs = []string{"fire", "stone_tools"}
	if err := e.SetResearch(firstID(e), "bronze_working"); err != nil {
		t.Fatalf("SetResearch bronze_working: %v", err)
	}
	for i := 0; i < 9; i++ {
		e.Tick()
	}
	if c.Era != EraStone || c.Research != "bronze_working" {
		t.Fatalf("after 9 ticks: era=%v research=%q, want stone/bronze_working", c.Era, c.Research)
	}
	e.Tick()
	if c.Era != EraBronze {
		t.Fatalf("bronze_working must advance era to bronze, got %v", c.Era)
	}
	if !e.HasTech(firstID(e), "bronze_working") {
		t.Error("bronze_working must be learned")
	}

	// Готовим предпосылки для индустриальной эпохи (включая мутацию).
	c.Techs = append(c.Techs, "writing", "wheel", "printing_press")
	c.Mutations = append(c.Mutations, "iron_lungs")
	if err := e.SetResearch(firstID(e), "steam_engine"); err != nil {
		t.Fatalf("SetResearch steam_engine: %v", err)
	}
	for i := 0; i < 30 && c.Era < EraIndustrial; i++ {
		e.Tick()
	}
	if c.Era != EraIndustrial {
		t.Fatalf("steam_engine must advance era to industrial, got %v", c.Era)
	}

	// Изучение технологий каменного века не откатывает эпоху назад.
	c.Techs = []string{"fire"}
	if err := e.SetResearch(firstID(e), "pottery"); err != nil {
		t.Fatalf("SetResearch pottery: %v", err)
	}
	for i := 0; i < 10; i++ {
		e.Tick()
	}
	if c.Era != EraIndustrial {
		t.Errorf("era must not regress, got %v", c.Era)
	}
}

func TestResearchRateWithModifiers(t *testing.T) {
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]
	c.Population = 12000
	neutralResearchSetup(c)

	if got := e.ResearchPerTick(c); !almostEqualEps(got, 7.0, 1e-9) {
		t.Fatalf("base rate = %v, want 7", got)
	}
	c.Techs = []string{"fire"} // research_mult +0.1
	if got := e.ResearchPerTick(c); !almostEqualEps(got, 7.7, 1e-9) {
		t.Errorf("rate with fire = %v, want 7.7", got)
	}
	c.Mutations = []string{"salt_blood"} // research_mult +0.05
	if got, want := e.ResearchPerTick(c), 7*1.15; !almostEqualEps(got, want, 1e-9) {
		t.Errorf("rate with mutation = %v, want %v", got, want)
	}
}

func TestProductionModifiersApplied(t *testing.T) {
	e := newTestEngine(t)

	// Базовая добыча: технология fire даёт +10% к пшенице.
	plain := &Country{Resources: map[string]*Resource{"wheat": {Name: "Пшеница", Price: 10, Quantity: 100}}}
	withFire := &Country{Resources: map[string]*Resource{"wheat": {Name: "Пшеница", Price: 10, Quantity: 100}}, Techs: []string{"fire"}}
	e.updateCountry(plain)
	e.updateCountry(withFire)
	if !almostEqualEps(plain.Resources["wheat"].Quantity, 109, 1e-9) {
		t.Errorf("plain wheat = %v, want 109", plain.Resources["wheat"].Quantity)
	}
	if !almostEqualEps(withFire.Resources["wheat"].Quantity, 110, 1e-9) {
		t.Errorf("wheat with fire = %v, want 110", withFire.Resources["wheat"].Quantity)
	}

	// Постройки: ферма +5, с fire +10% = 5.5.
	c := e.Countries[firstID(e)]
	neutralModifiers(c)
	tile := ownedTile(e, firstID(e))
	tile.Buildings = []string{"farm"}
	before := resourceQuantity(c, "wheat")
	e.processBuildings(c)
	if got := resourceQuantity(c, "wheat") - before; !almostEqualEps(got, 5, 1e-9) {
		t.Errorf("farm output = %v, want 5", got)
	}
	c.Techs = []string{"fire"}
	before = resourceQuantity(c, "wheat")
	e.processBuildings(c)
	if got := resourceQuantity(c, "wheat") - before; !almostEqualEps(got, 5.5, 1e-9) {
		t.Errorf("farm output with fire = %v, want 5.5", got)
	}

	// Доходы гексов: пшеница +10%, остальные без изменений (по всем гексам страны).
	c.Techs = []string{"fire"}
	wantYields := map[string]float64{}
	for _, owned := range e.World.TilesByOwner(firstID(e)) {
		for key, amount := range owned.Yield {
			wantYields[key] += amount
		}
	}
	beforeYields := map[string]float64{}
	for key := range wantYields {
		beforeYields[key] = resourceQuantity(c, key)
	}
	e.applyTileYields(c)
	for key, amount := range wantYields {
		want := amount
		if key == "wheat" {
			want = amount * 1.1
		}
		if got := resourceQuantity(c, key) - beforeYields[key]; !almostEqualEps(got, want, 1e-9) {
			t.Errorf("tile yield %s = %v, want %v", key, got, want)
		}
	}
}

func TestArmyBonusFromTechnology(t *testing.T) {
	e := NewEngine(42)
	c := e.Countries[firstID(e)]
	neutralModifiers(c)
	base := e.ArmyStrength(firstID(e))
	c.Techs = []string{"stone_tools"} // army_mult +0.1
	if got, want := e.ArmyStrength(firstID(e)), base*1.1; !almostEqualEps(got, want, 1e-9) {
		t.Errorf("army with stone_tools = %v, want %v", got, want)
	}
}

func TestMutationDiscovery(t *testing.T) {
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]
	neutralModifiers(c)
	ironLungs, ok := LookupMutation("iron_lungs")
	if !ok {
		t.Fatal("iron_lungs mutation not found")
	}

	// Без условий мутации не появляются.
	for i := 0; i < 200; i++ {
		e.processMutations(c)
	}
	if len(c.Mutations) != 0 {
		t.Fatalf("mutations appeared without conditions: %v", c.Mutations)
	}

	// Выполняем условия iron_lungs: технология + постройка + запас угля.
	c.Techs = []string{"bronze_working"}
	tile := ownedTile(e, firstID(e))
	tile.Buildings = append(tile.Buildings, "coal_mine")
	c.Resources["coal"].Quantity = 100
	if !e.MutationConditionsMet(c, ironLungs) {
		t.Fatal("conditions for iron_lungs must be met")
	}

	discovered := false
	for i := 0; i < 2000; i++ {
		e.processMutations(c)
		if e.HasMutation(firstID(e), "iron_lungs") {
			discovered = true
			break
		}
	}
	if !discovered {
		t.Fatal("iron_lungs was not discovered within 2000 attempts")
	}

	// Повторно мутация не добавляется.
	for i := 0; i < 100; i++ {
		e.processMutations(c)
	}
	count := 0
	for _, id := range c.Mutations {
		if id == "iron_lungs" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("iron_lungs occurs %d times, want 1", count)
	}

	// Бонусы мутации и технологии суммируются: уголь 0.15, железо 0.15+0.05.
	mods := e.CountryModifiers(c)
	if !almostEqualEps(mods.Production["coal"], 0.15, 1e-9) {
		t.Errorf("coal modifier = %v, want 0.15", mods.Production["coal"])
	}
	if !almostEqualEps(mods.Production["iron"], 0.20, 1e-9) {
		t.Errorf("iron modifier = %v, want 0.20", mods.Production["iron"])
	}
}

func TestMutationConditions(t *testing.T) {
	e := newTestEngine(t)
	c := e.Countries[firstID(e)]
	woolSkin, ok := LookupMutation("wool_skin")
	if !ok {
		t.Fatal("wool_skin mutation not found")
	}
	c.Resources["wool"] = &Resource{Name: "Шерсть", Price: 20, Quantity: 0}
	if e.MutationConditionsMet(c, woolSkin) {
		t.Fatal("conditions must not be met at start")
	}
	c.Techs = []string{"bronze_working"}
	if e.MutationConditionsMet(c, woolSkin) {
		t.Fatal("building and resource are still missing")
	}
	tile := ownedTile(e, firstID(e))
	tile.Buildings = append(tile.Buildings, "ranch")
	if e.MutationConditionsMet(c, woolSkin) {
		t.Fatal("wool stock is still missing")
	}
	c.Resources["wool"] = &Resource{Name: "Шерсть", Price: 20, Quantity: 40}
	if !e.MutationConditionsMet(c, woolSkin) {
		t.Fatal("all conditions for wool_skin are met now")
	}
	// Постройка у чужой страны не считается.
	other := e.Countries[secondID(e)]
	if other == nil {
		t.Fatal("USA not found")
	}
	other.Techs = []string{"bronze_working"}
	other.Resources["wool"] = &Resource{Name: "Шерсть", Price: 20, Quantity: 100}
	if e.MutationConditionsMet(other, woolSkin) {
		t.Error("ranch of another country must not satisfy wool_skin")
	}
}

func TestDescribeHelpers(t *testing.T) {
	fire, ok := LookupTech("fire")
	if !ok {
		t.Fatal("fire tech not found")
	}
	mods := DescribeModifiers(fire.Modifiers)
	if !strings.Contains(mods, "Пшеница +10%") || !strings.Contains(mods, "Наука +10%") {
		t.Errorf("DescribeModifiers(fire) = %q", mods)
	}

	stoneTools, ok := LookupTech("stone_tools")
	if !ok {
		t.Fatal("stone_tools tech not found")
	}
	tools := DescribeModifiers(stoneTools.Modifiers)
	if strings.Index(tools, "Дерево") > strings.Index(tools, "Железо") {
		t.Errorf("production modifiers must follow goods order: %q", tools)
	}
	if !strings.Contains(tools, "Войско +10%") {
		t.Errorf("DescribeModifiers(stone_tools) = %q", tools)
	}

	ironLungs, ok := LookupMutation("iron_lungs")
	if !ok {
		t.Fatal("iron_lungs mutation not found")
	}
	cond := DescribeMutationConditions(ironLungs)
	for _, part := range []string{"Бронзовая обработка", "Угольная копь", "Уголь ≥ 50"} {
		if !strings.Contains(cond, part) {
			t.Errorf("DescribeMutationConditions(iron_lungs) = %q, missing %q", cond, part)
		}
	}

	unlocked := TechsUnlockedByMutation("iron_lungs")
	if !containsString(unlocked, "steam_engine") || !containsString(unlocked, "steel") {
		t.Errorf("iron_lungs must unlock steam_engine and steel, got %v", unlocked)
	}
	if unlocked := TechsUnlockedByMutation("dense_bones"); !containsString(unlocked, "mut_dense_bones_1") {
		t.Errorf("dense_bones must unlock its mutated techs, got %v", unlocked)
	}
}

func TestTechGraphAcyclicAndComplete(t *testing.T) {
	requires := map[string][]string{}
	for _, tech := range Technologies() {
		requires[tech.ID] = tech.Requires
	}
	// Все предпосылки существуют.
	for id, reqs := range requires {
		for _, req := range reqs {
			if _, ok := requires[req]; !ok {
				t.Errorf("tech %s requires unknown tech %q", id, req)
			}
		}
	}
	// Поиск циклов в графе предпосылок (DFS с цветами).
	state := map[string]int{} // 0 — не посещён, 1 — в стеке, 2 — готов
	var visit func(id string) bool
	visit = func(id string) bool {
		switch state[id] {
		case 1:
			return false // цикл
		case 2:
			return true
		}
		state[id] = 1
		for _, req := range requires[id] {
			if _, ok := requires[req]; !ok {
				continue
			}
			if !visit(req) {
				return false
			}
		}
		state[id] = 2
		return true
	}
	for id := range requires {
		if !visit(id) {
			t.Fatalf("cycle detected in technology graph at %q", id)
		}
	}
	// Каждая обычная (не гибридная) мутация должна открывать хотя бы одну технологию.
	for _, mutation := range Mutations() {
		if isHybridMutation(mutation) {
			continue
		}
		if len(TechsUnlockedByMutation(mutation.ID)) == 0 {
			t.Errorf("mutation %s unlocks no technologies", mutation.ID)
		}
	}
}
