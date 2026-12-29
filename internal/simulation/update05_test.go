package simulation

import (
	"math"
	"strings"
	"testing"
)

func TestInventionsLifecycle(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	if len(InventionCatalog()) < 20 {
		t.Fatalf("expected at least 20 absurd inventions, got %d", len(InventionCatalog()))
	}

	// Накапливаем очки абсурда и открываем изобретение.
	c.InventionPoints = InventionPointsThreshold + 1
	c.InventionCooldown = 0
	e.processInventions(c)
	if len(c.KnownInventions) != 1 {
		t.Fatalf("known inventions = %v, want 1", c.KnownInventions)
	}
	def, ok := LookupInvention(c.KnownInventions[0])
	if !ok {
		t.Fatalf("unknown invention discovered: %q", c.KnownInventions[0])
	}
	if c.InventionCooldown != InventionCooldownDays {
		t.Errorf("invention cooldown = %d, want %d", c.InventionCooldown, InventionCooldownDays)
	}
	// Решение игрока: внедрить.
	laughBefore := c.LaughPoints
	if err := e.ResolveInvention(id, def.ID, true); err != nil {
		t.Fatalf("ResolveInvention accept: %v", err)
	}
	if !containsString(c.Inventions, def.ID) || containsString(c.KnownInventions, def.ID) {
		t.Errorf("invention not implemented properly: known=%v done=%v", c.KnownInventions, c.Inventions)
	}
	if c.LaughPoints < laughBefore+def.Laugh {
		t.Errorf("implementing must add laugh: %v -> %v", laughBefore, c.LaughPoints)
	}
	if err := e.ResolveInvention(id, def.ID, false); err == nil {
		t.Error("resolving the same invention twice must fail")
	}
	// Модификатор внедрённого изобретения виден в CountryModifiers.
	neutralModifiers(c)
	mods := e.CountryModifiers(c)
	if def.Mods.ResearchMult != 0 && math.Abs(mods.ResearchMult-def.Mods.ResearchMult) > 1e-9 {
		t.Errorf("research modifier = %v, want %v", mods.ResearchMult, def.Mods.ResearchMult)
	}
	for key, value := range def.Mods.Production {
		if math.Abs(mods.Production[key]-value) > 1e-9 {
			t.Errorf("production[%s] = %v, want %v", key, mods.Production[key], value)
		}
	}
	// Второе изобретение отправляем в архив.
	c.InventionPoints = InventionPointsThreshold + 1
	c.InventionCooldown = 0
	e.processInventions(c)
	if len(c.KnownInventions) == 0 {
		t.Fatal("second invention was not discovered")
	}
	archivedID := c.KnownInventions[0]
	if err := e.ResolveInvention(id, archivedID, false); err != nil {
		t.Fatalf("ResolveInvention archive: %v", err)
	}
	if !containsString(c.ArchivedInventions, archivedID) || containsString(c.Inventions, archivedID) {
		t.Errorf("invention not archived: archived=%v done=%v", c.ArchivedInventions, c.Inventions)
	}
	// ИИ-страна внедряет изобретение сама.
	aiID := secondID(e)
	ai := e.Countries[aiID]
	ai.InventionPoints = InventionPointsThreshold + 1
	ai.InventionCooldown = 0
	e.processInventions(ai)
	if len(ai.Inventions) != 1 || len(ai.KnownInventions) != 0 {
		t.Errorf("AI must implement inventions automatically: known=%v done=%v", ai.KnownInventions, ai.Inventions)
	}
}

func TestFestivalsLifecycle(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	neutralModifiers(c)
	c.Estates = initialEstateStates()
	for _, st := range c.Estates {
		st.Loyalty = 50
	}
	c.Treasury = 1000
	setRes(c, "wood", 200)
	tile := e.ownedLandTiles(c)[0]
	rateBefore := e.TilePopulationGrowthRate(c, tile)
	laughBefore := c.LaughPoints
	def, ok := LookupFestival("laugh_fair")
	if !ok {
		t.Fatal("laugh_fair festival missing")
	}
	if err := e.StartFestival(id, def.ID); err != nil {
		t.Fatalf("StartFestival: %v", err)
	}
	if c.Festival != def.ID || c.FestivalDays != def.DurationDays || c.FestivalCooldown != def.CooldownDays {
		t.Errorf("festival state wrong: id=%q days=%d cooldown=%d", c.Festival, c.FestivalDays, c.FestivalCooldown)
	}
	if c.Treasury > 1000-def.CostTreasury+1e-6 || resourceQuantity(c, "wood") > 200-def.CostGoods["wood"]+1e-6 {
		t.Errorf("festival cost not paid: treasury=%v wood=%v", c.Treasury, resourceQuantity(c, "wood"))
	}
	if c.FestivalsHeld != 1 || c.LaughPoints < laughBefore+def.Laugh {
		t.Errorf("festival rewards missing: held=%d laugh=%v", c.FestivalsHeld, c.LaughPoints)
	}
	for _, st := range c.Estates {
		if st.Loyalty < 52.9 {
			t.Errorf("estate %s loyalty = %v, want ~53 after +3 shift", st.ID, st.Loyalty)
		}
	}
	if got := e.CountryModifiers(c).TradeMult; math.Abs(got-def.Mods.TradeMult) > 1e-9 {
		t.Errorf("festival trade modifier = %v, want %v", got, def.Mods.TradeMult)
	}
	rateDuring := e.TilePopulationGrowthRate(c, tile)
	if rateDuring <= rateBefore*1.05 {
		t.Errorf("festival must boost growth: %v -> %v", rateBefore, rateDuring)
	}
	if err := e.StartFestival(id, def.ID); err == nil {
		t.Error("second festival must be forbidden while one is active")
	}
	// Праздник заканчивается, начинается кулдаун.
	for i := 0; i < def.DurationDays+1; i++ {
		e.processFestivals(c)
	}
	if c.Festival != "" || c.FestivalDays != 0 {
		t.Errorf("festival must end after duration: id=%q days=%d", c.Festival, c.FestivalDays)
	}
	if err := e.StartFestival(id, def.ID); err == nil || !strings.Contains(err.Error(), "через") {
		t.Errorf("cooldown must block a new festival, got %v", err)
	}
	// Не хватает ресурсов — понятная ошибка.
	c.FestivalCooldown = 0
	c.Treasury = 0
	if err := e.StartFestival(id, def.ID); err == nil || !strings.Contains(err.Error(), "казн") {
		t.Errorf("empty treasury must block festival, got %v", err)
	}
	if c.Treasury < 0 {
		t.Errorf("treasury must not go negative: %v", c.Treasury)
	}
}

func TestWondersLifecycle(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	neutralModifiers(c)
	c.Era = EraBronze
	c.Treasury = 10000
	tile := e.ownedLandTiles(c)[0]
	tile.City = 2
	def, ok := LookupWonder("wooden_pyramid")
	if !ok {
		t.Fatal("wooden_pyramid wonder missing")
	}
	for key := range def.CostGoods {
		setRes(c, key, 10000)
	}
	for _, wd := range WonderCatalog() {
		for key := range wd.CostGoods {
			setRes(c, key, 10000)
		}
	}
	if len(WonderCatalog()) != 22 {
		t.Fatalf("wonders = %d, want 22", len(WonderCatalog()))
	}
	// Нельзя строить без города нужного уровня.
	tile.City = 0
	if err := e.StartWonder(id, tile.Q, tile.R, def.ID); err == nil || !strings.Contains(err.Error(), "город") {
		t.Errorf("wonder without city must fail, got %v", err)
	}
	tile.City = 2
	laughBefore := c.LaughPoints
	treasuryBefore := c.Treasury
	if err := e.StartWonder(id, tile.Q, tile.R, def.ID); err != nil {
		t.Fatalf("StartWonder: %v", err)
	}
	if c.WonderOrder == nil || c.WonderOrder.Wonder != def.ID || c.WonderOrder.DaysLeft != def.BuildDays {
		t.Fatalf("wonder order wrong: %+v", c.WonderOrder)
	}
	if !almostEqualEps(c.Treasury, treasuryBefore-def.CostTreasury, 1e-6) {
		t.Errorf("treasury after wonder start = %v, want %v", c.Treasury, treasuryBefore-def.CostTreasury)
	}
	// Чудо уникально в мире: другая страна не может начать то же самое.
	otherID := secondID(e)
	other := e.Countries[otherID]
	other.Era = EraBronze
	otherTile := e.ownedLandTiles(other)[0]
	otherTile.City = 2
	other.Treasury = 10000
	for _, wd := range WonderCatalog() {
		for key := range wd.CostGoods {
			setRes(other, key, 10000)
		}
	}
	if err := e.StartWonder(otherID, otherTile.Q, otherTile.R, def.ID); err == nil || !strings.Contains(err.Error(), "строит") {
		t.Errorf("duplicate in-progress wonder must fail, got %v", err)
	}
	// Вторая стройка страны запрещена.
	tile2 := e.ownedLandTiles(c)
	if len(tile2) > 1 {
		if err := e.StartWonder(id, tile2[1].Q, tile2[1].R, "clay_colossus"); err == nil {
			t.Error("second wonder order in one country must fail")
		}
	}
	for i := 0; i < def.BuildDays; i++ {
		e.processWonders(c)
	}
	if c.WonderOrder != nil || tile.Wonder != def.ID {
		t.Fatalf("wonder not completed: order=%+v tileWonder=%q", c.WonderOrder, tile.Wonder)
	}
	if c.LaughPoints < laughBefore+def.Laugh {
		t.Errorf("completed wonder must give laugh: %v -> %v", laughBefore, c.LaughPoints)
	}
	if got := e.CountryModifiers(c).Production["wood"]; math.Abs(got-def.Mods.Production["wood"]) > 1e-9 {
		t.Errorf("wonder production wood = %v, want %v", got, def.Mods.Production["wood"])
	}
	if state, owner, _, _, _ := e.WonderStatus(def.ID); state != "built" || owner != id {
		t.Errorf("WonderStatus = %q/%q, want built/%s", state, owner, id)
	}
	// Ещё раз то же чудо построить нельзя.
	if err := e.StartWonder(otherID, otherTile.Q, otherTile.R, def.ID); err == nil || !strings.Contains(err.Error(), "построено") {
		t.Errorf("duplicate built wonder must fail, got %v", err)
	}
	// Приморское чудо требует берега.
	coastalDef, _ := LookupWonder("lighthouse_cellar")
	other.Era = EraAntiquity
	coastalTile := e.ownedLandTiles(other)[0]
	coastalTile.City = 2
	if !e.World.IsCoastal(coastalTile) {
		if err := e.StartWonder(otherID, coastalTile.Q, coastalTile.R, coastalDef.ID); err == nil || !strings.Contains(err.Error(), "берег") {
			t.Errorf("inland lighthouse must fail with coast error, got %v", err)
		}
	}
}

func TestNewContentCatalogs(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	e.PlayerCountry = id
	c.Achievements = nil
	c.Inventions = []string{"stone_ipod", "dinocar", "model_club"}
	c.ArchivedInventions = []string{"cucumber_lighter", "mammoth_umbrella", "bronze_selfie"}
	c.FestivalsHeld = 3
	tile := e.ownedLandTiles(c)[0]
	tile.Wonder = "wooden_pyramid"
	e.processAchievements(c)
	for _, ach := range []string{"first_invention", "archivist", "festival_lover", "wonder_builder"} {
		if !containsString(c.Achievements, ach) {
			t.Errorf("achievement %q must unlock, got %v", ach, c.Achievements)
		}
	}
	if containsString(c.Achievements, "inventor_5") {
		t.Error("inventor_5 must require 5 implemented inventions")
	}
	c.Inventions = append(c.Inventions, "square_wheel", "golden_plow")
	c.ArchivedInventions = nil
	e.processAchievements(c)
	if !containsString(c.Achievements, "inventor_5") {
		t.Errorf("inventor_5 must unlock with 5 inventions, got %v", c.Achievements)
	}
	if len(dilemmaDefs) < 70 {
		t.Errorf("dilemmas = %d, want >= 70 after 0.5", len(dilemmaDefs))
	}
	if len(Events) < 28 {
		t.Errorf("events = %d, want >= 28 after 0.5", len(Events))
	}
}
