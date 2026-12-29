package simulation

import (
	"strings"
	"testing"
)

func setAllEstatesLoyalty(c *Country, v float64) {
	for _, est := range c.Estates {
		if est != nil {
			est.Loyalty = v
		}
	}
}

func proposalByID(c *Country, id string) *CouncilProposal {
	for _, p := range c.CouncilProposals {
		if p != nil && p.ID == id {
			return p
		}
	}
	return nil
}

func TestCouncilPetitionsLifecycle(t *testing.T) {
	e := newTestEngine(t)
	actorID := firstID(e)
	actor := e.Countries[actorID]
	e.PlayerCountry = actorID
	actor.Treasury = 3000
	for _, key := range []string{"wood", "stone", "tools", "paper", "wheat", "iron"} {
		addResource(actor, key, 500)
	}

	// Генерация: до трёх петиций от разных сословий.
	e.EnsureCouncilProposals(actor)
	if len(actor.CouncilProposals) != CouncilProposalSlots {
		t.Fatalf("proposals = %d, want %d", len(actor.CouncilProposals), CouncilProposalSlots)
	}
	seenEstates := map[string]bool{}
	seenIDs := map[string]bool{}
	for _, p := range actor.CouncilProposals {
		if p == nil || p.ID == "" || p.Title == "" || p.Description == "" || p.Effect == "" {
			t.Fatalf("incomplete proposal: %+v", p)
		}
		if p.EstateID == "" || p.EstateName == "" {
			t.Errorf("proposal without estate: %+v", p)
		}
		if seenIDs[p.ID] {
			t.Errorf("duplicate proposal id %q", p.ID)
		}
		seenIDs[p.ID] = true
		if seenEstates[p.EstateID] {
			t.Errorf("two proposals from estate %q in one council", p.EstateID)
		}
		seenEstates[p.EstateID] = true
		switch p.Kind {
		case CouncilProposalBuilding, CouncilProposalUpgrade, CouncilProposalCityBuilding, CouncilProposalProject:
		default:
			t.Errorf("unknown proposal kind %q", p.Kind)
		}
		vote := e.CouncilVoteForProposal(actor, p)
		if vote.Seats != CouncilSeatCount || vote.YesSeats+vote.NoSeats != CouncilSeatCount {
			t.Errorf("vote seats wrong for %q: %+v", p.Title, vote)
		}
		if vote.Summary == "" {
			t.Errorf("vote summary empty for %q", p.Title)
		}
	}
	if len(councilProjectDefs) != 6 {
		t.Errorf("project catalog = %d, want 6", len(councilProjectDefs))
	}
	if CouncilProposalKindTitle(CouncilProposalProject) == "" || CouncilProposalKindTitle(CouncilProposalUpgrade) == "" {
		t.Error("proposal kind titles must not be empty")
	}

	// --- Исполнение петиции-проекта ---
	setAllEstatesLoyalty(actor, 90)
	proj := &CouncilProposal{
		ID: "test-project", EstateID: "burghers", EstateName: "Купцы и горожане",
		Kind: CouncilProposalProject, Title: "Большая городская ярмарка", Description: "Тест", Effect: "Тест",
		CostTreasury: 60, TargetID: "grand_fair",
	}
	actor.CouncilProposals = []*CouncilProposal{proj}
	beforeTreasury := actor.Treasury
	beforeLaugh := actor.LaughPoints
	beforeApproved := actor.CouncilApproved
	vote, err := e.VoteCouncilProposal(actorID, proj.ID)
	if err != nil {
		t.Fatalf("project petition vote: %v (%+v)", err, vote)
	}
	if !vote.Passes {
		t.Errorf("project petition must pass with loyal estates: %+v", vote)
	}
	if actor.Treasury >= beforeTreasury || beforeTreasury-actor.Treasury < 60-1e-6 {
		t.Errorf("project cost not paid: before=%v after=%v", beforeTreasury, actor.Treasury)
	}
	if actor.LaughPoints < beforeLaugh+8-1e-9 {
		t.Errorf("project laugh missing: %v -> %v", beforeLaugh, actor.LaughPoints)
	}
	if actor.CouncilPetitions != 1 || actor.CouncilApproved != beforeApproved+1 {
		t.Errorf("council counters wrong: petitions=%d approved=%d", actor.CouncilPetitions, actor.CouncilApproved)
	}
	if proposalByID(actor, proj.ID) != nil {
		t.Error("executed petition must be removed")
	}
	if len(actor.CouncilProposals) != CouncilProposalSlots {
		// Ensure should refill automatically on next call/Tick.
		e.EnsureCouncilProposals(actor)
		if len(actor.CouncilProposals) != CouncilProposalSlots {
			t.Errorf("council must refill proposals to %d, got %d", CouncilProposalSlots, len(actor.CouncilProposals))
		}
	}

	// --- Петиция-постройка ---
	tile := e.World.TilesByOwner(actorID)[0]
	tile.Buildings = nil
	tile.City = 1
	tile.CityBuilding = ""
	tile.CityBuildings = nil
	farm, ok := LookupBuilding("farm")
	if !ok {
		t.Fatal("farm building not found")
	}
	actor.Construction = nil
	addResource(actor, "wood", 500)
	actor.Treasury = 3000
	buildProp := &CouncilProposal{
		ID: "test-build", EstateID: "peasants", EstateName: "Крестьянство",
		Kind: CouncilProposalBuilding, Title: "Построить «Ферма»", Description: "Тест", Effect: "Тест",
		CostTreasury: e.ConstructionTreasuryCost(farm), CostGoods: farm.Cost, Q: tile.Q, R: tile.R, TargetID: farm.ID,
	}
	actor.CouncilProposals = []*CouncilProposal{buildProp}
	if _, err := e.VoteCouncilProposal(actorID, buildProp.ID); err != nil {
		t.Fatalf("building petition vote: %v", err)
	}
	if len(actor.Construction) != 1 || actor.Construction[0].Building != "farm" || actor.Construction[0].TileQ != tile.Q {
		t.Errorf("building petition must queue construction, got %+v", actor.Construction)
	}
	if actor.CouncilPetitions != 2 {
		t.Errorf("petitions after building = %d, want 2", actor.CouncilPetitions)
	}

	// --- Петиция-улучшение ---
	actor.Era = EraIndustrial
	tile.Buildings = []string{"farm"}
	actor.Construction = nil
	target, ok := LookupBuilding("farm_ii")
	if !ok {
		t.Fatal("farm_ii not found")
	}
	addResource(actor, "wood", 500)
	actor.Treasury = 3000
	upProp := &CouncilProposal{
		ID: "test-upgrade", EstateID: "peasants", EstateName: "Крестьянство",
		Kind: CouncilProposalUpgrade, Title: "Улучшить «Ферма» до «Ферма II»", Description: "Тест", Effect: "Тест",
		CostTreasury: e.ConstructionTreasuryCost(target), CostGoods: target.Cost, Q: tile.Q, R: tile.R, TargetID: target.ID,
	}
	actor.CouncilProposals = []*CouncilProposal{upProp}
	if _, err := e.VoteCouncilProposal(actorID, upProp.ID); err != nil {
		t.Fatalf("upgrade petition vote: %v", err)
	}
	if len(actor.Construction) != 1 || actor.Construction[0].Building != "farm_ii" || actor.Construction[0].UpgradeFrom != "farm" {
		t.Errorf("upgrade petition must queue upgrade, got %+v", actor.Construction)
	}
	if actor.CouncilPetitions != 3 {
		t.Errorf("petitions after upgrade = %d, want 3", actor.CouncilPetitions)
	}

	// --- Петиция-городское здание ---
	tile.City = 1
	tile.CityBuilding = ""
	tile.CityBuildings = nil
	addResource(actor, "wood", 500)
	addResource(actor, "stone", 500)
	actor.Treasury = 3000
	cityProp := &CouncilProposal{
		ID: "test-city", EstateID: "nobility", EstateName: "Дворянство",
		Kind: CouncilProposalCityBuilding, Title: "Построить «Дворянское собрание»", Description: "Тест", Effect: "Тест",
		CostTreasury: 120, CostGoods: map[string]float64{"wood": 20, "stone": 10}, Q: tile.Q, R: tile.R, TargetID: "noble_assembly",
	}
	actor.CouncilProposals = []*CouncilProposal{cityProp}
	if _, err := e.VoteCouncilProposal(actorID, cityProp.ID); err != nil {
		t.Fatalf("city building petition vote: %v", err)
	}
	if tile.CityBuilding != "noble_assembly" || tile.CityBuildingDays <= 0 {
		t.Errorf("city building petition must start building, got %q/%d", tile.CityBuilding, tile.CityBuildingDays)
	}
	if actor.CouncilPetitions != 4 {
		t.Errorf("petitions after city building = %d, want 4", actor.CouncilPetitions)
	}

	// --- Достижение «Совет да любовь» ---
	actor.Achievements = nil
	e.processAchievements(actor)
	if !containsString(actor.Achievements, "council_petitions") {
		t.Errorf("council_petitions achievement must unlock, got %v", actor.Achievements)
	}
	if len(AchievementsCatalog()) != 143 {
		t.Errorf("achievements = %d, want 143", len(AchievementsCatalog()))
	}

	// --- Отклонение Советом: петиция остаётся, казна не тратится ---
	setAllEstatesLoyalty(actor, 5)
	actor.TaxRate = string(TaxDraconian)
	actor.Festival = ""
	actor.FestivalDays = 0
	rejectProp := &CouncilProposal{
		ID: "test-reject", EstateID: "nobility", EstateName: "Дворянство",
		Kind: CouncilProposalProject, Title: "Парад дворянской конницы", Description: "Тест", Effect: "Тест",
		CostTreasury: 50, TargetID: "noble_parade",
	}
	actor.CouncilProposals = []*CouncilProposal{rejectProp}
	beforeTreasury = actor.Treasury
	beforePetitions := actor.CouncilPetitions
	vote, err = e.VoteCouncilProposal(actorID, rejectProp.ID)
	if err == nil || !strings.Contains(err.Error(), "отклонил") {
		t.Fatalf("unpopular petition must be rejected, got err=%v vote=%+v", err, vote)
	}
	if vote.Passes {
		t.Errorf("rejected petition must have Passes=false: %+v", vote)
	}
	if proposalByID(actor, rejectProp.ID) == nil {
		t.Error("rejected petition must stay in the council list")
	}
	if actor.Treasury != beforeTreasury || actor.CouncilPetitions != beforePetitions {
		t.Errorf("rejected petition must not spend treasury or count: treasury %v->%v petitions %d", beforeTreasury, actor.Treasury, actor.CouncilPetitions)
	}

	// --- Отклонение канцелярией ---
	if err := e.DismissCouncilProposal(actorID, rejectProp.ID); err != nil {
		t.Fatalf("DismissCouncilProposal: %v", err)
	}
	if proposalByID(actor, rejectProp.ID) != nil {
		t.Error("dismissed petition must be removed")
	}
	e.EnsureCouncilProposals(actor)
	if len(actor.CouncilProposals) != CouncilProposalSlots {
		t.Errorf("after dismissal proposals = %d, want %d", len(actor.CouncilProposals), CouncilProposalSlots)
	}
	if err := e.DismissCouncilProposal(actorID, "missing-id"); err == nil {
		t.Error("dismissing unknown petition must fail")
	}
	if _, err := e.VoteCouncilProposal(actorID, "missing-id"); err == nil {
		t.Error("voting for unknown petition must fail")
	}
}

func TestCouncilProposalGenerationKinds(t *testing.T) {
	e := newTestEngine(t)
	actorID := firstID(e)
	actor := e.Countries[actorID]
	e.PlayerCountry = actorID
	actor.Treasury = 3000
	for _, key := range []string{"wood", "stone", "tools", "paper", "wheat", "iron"} {
		addResource(actor, key, 500)
	}
	tile := e.World.TilesByOwner(actorID)[0]
	tile.City = 1
	tile.CityBuilding = ""
	tile.CityBuildings = nil
	tile.Population = 3000
	tile.Buildings = []string{"farm"}
	actor.Era = EraIndustrial
	// Для буржуа должны найтись и городское здание, и гильдия/пивоварня, и проект.
	kinds := map[string]bool{}
	for _, p := range e.proposalCandidatesForEstate(actor, "burghers") {
		kinds[p.Kind] = true
	}
	if len(kinds) < 2 {
		t.Errorf("burghers candidates too boring: %v", kinds)
	}
	if !kinds[CouncilProposalProject] {
		t.Errorf("burghers must have a project candidate, got %v", kinds)
	}
	// Без игрока петиции не генерируются и не тратят детерминизм старых тестов.
	e.PlayerCountry = ""
	other := secondCountry(e)
	other.CouncilProposals = nil
	e.processCouncilProposals(other)
	if len(other.CouncilProposals) != 0 {
		t.Errorf("petitions must stay off without a live player: %+v", other.CouncilProposals)
	}
}
