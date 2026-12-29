package simulation

import (
	"strings"
	"testing"
)

// TestPresetWorldRules: пресеты сложности 0.18 корректны и нормализуются.
func TestPresetWorldRules(t *testing.T) {
	calm, ok := PresetWorldRules("calm")
	if !ok {
		t.Fatal("calm preset missing")
	}
	if got := calm.Normalized(); got != calm {
		t.Errorf("calm preset not normalized: %+v", got)
	}
	if calm.Aggression != AggressionPeaceful || calm.EventRate != 50 || calm.DilemmaRate != 50 || calm.ResearchRate != 150 {
		t.Errorf("calm preset values wrong: %+v", calm)
	}
	normal, ok := PresetWorldRules("normal")
	if !ok || normal != DefaultWorldRules() {
		t.Errorf("normal preset = %+v, want defaults", normal)
	}
	hard, ok := PresetWorldRules("hard")
	if !ok || hard.Aggression != AggressionAggressive || hard.EventRate != 150 || hard.DilemmaRate != 150 || hard.ResearchRate != 75 {
		t.Errorf("hard preset values wrong: %+v", hard)
	}
	if _, ok := PresetWorldRules("nonsense"); ok {
		t.Error("unknown preset must not resolve")
	}
}

// TestSoftenPlayerMercyRules: на спокойных нравах ИИ не нападает на игрока
// первым, на обычных — не раньше 60-го дня и не больше одной войны разом.
func TestSoftenPlayerMercyRules(t *testing.T) {
	peaceful := WorldRules{Aggression: AggressionPeaceful}.Normalized()
	if peaceful.aiAttacksPlayerAt(999) {
		t.Error("peaceful AI must never start a war against the player")
	}
	if peaceful.aiPlayerWarLimit() != 0 {
		t.Errorf("peaceful war limit = %d, want 0", peaceful.aiPlayerWarLimit())
	}
	normal := DefaultWorldRules()
	if normal.aiAttacksPlayerAt(59) {
		t.Error("normal AI must not attack the player before day 60")
	}
	if !normal.aiAttacksPlayerAt(60) {
		t.Error("normal AI should be allowed to attack after day 60")
	}
	if normal.aiPlayerWarLimit() != 1 {
		t.Errorf("normal war limit = %d, want 1", normal.aiPlayerWarLimit())
	}
	for _, level := range []string{AggressionAggressive, AggressionRuthless} {
		r := WorldRules{Aggression: level}.Normalized()
		if !r.aiAttacksPlayerAt(1) || r.aiPlayerWarLimit() != 0 {
			t.Errorf("%s: expected no mercy, got attacks=%v limit=%d", level, r.aiAttacksPlayerAt(1), r.aiPlayerWarLimit())
		}
	}

	e := NewEngine(42)
	ids := e.CountryIDs()
	playerID, aiID := ids[0], ids[1]
	e.PlayerCountry = playerID

	// Без Soften — прежнее поведение (старые точные тесты движка).
	e.Time = 10
	if !e.aiMayDeclareWarOnPlayer(normal) {
		t.Error("without Soften AI must keep old behaviour")
	}

	// С Soften — льготный период, лимит войн и мирные гуси.
	e.Soften = true
	if e.aiMayDeclareWarOnPlayer(normal) {
		t.Error("soften: AI must not attack player before day 60")
	}
	e.Time = 60
	if !e.aiMayDeclareWarOnPlayer(normal) {
		t.Error("soften: AI should be allowed to attack player after day 60")
	}
	e.Wars = append(e.Wars, &WarState{Attacker: playerID, Defender: aiID, StartedAt: 1, EndsAt: 121})
	if e.aiMayDeclareWarOnPlayer(normal) {
		t.Error("soften: second simultaneous AI war against player must be blocked on normal rules")
	}
	if !e.aiMayDeclareWarOnPlayer(WorldRules{Aggression: AggressionAggressive}.Normalized()) {
		t.Error("soften: aggressive rules must allow a second war")
	}
	e.Wars = nil
	if e.aiMayDeclareWarOnPlayer(peaceful) {
		t.Error("soften: peaceful AI must never declare war on player")
	}
}

// TestPlayerAssistAutoResearch: «Гусиный советник» выбирает науку, только
// когда включён и игрок сам ещё ничего не выбрал; выбор детерминирован.
func TestPlayerAssistAutoResearch(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	player := e.Countries[e.CountryIDs()[0]]
	e.PlayerCountry = player.ID
	for i := 0; i < 5; i++ {
		e.Tick()
	}
	if player.Research != "" || len(player.Techs) != 0 {
		t.Fatalf("without assist player must stay idle: research=%q techs=%v", player.Research, player.Techs)
	}

	e.PlayerAssist = true
	e.Tick()
	if player.Research == "" {
		t.Fatal("assist must pick research when player has none")
	}
	tech, ok := LookupTech(player.Research)
	if !ok || len(tech.RequiresMutations) > 0 {
		t.Errorf("assist picked invalid tech %q: %+v", player.Research, tech)
	}
	foundNote := false
	for _, entry := range e.Chronicle {
		if strings.Contains(entry.Text, "Гусиный советник выбрал исследование") {
			foundNote = true
			break
		}
	}
	if !foundNote {
		t.Error("assist must mention its pick in the chronicle")
	}

	for i := 0; i < 120; i++ {
		e.Tick()
		if player.Research == "" && len(e.AvailableTechs(player.ID)) > 0 {
			t.Fatalf("tick %d: assist left research empty while techs are available", i)
		}
	}
	if len(player.Techs) < 3 {
		t.Errorf("assist must keep science moving: learned %d techs in 125 ticks", len(player.Techs))
	}

	// Детерминизм: два одинаковых прогона дают одинаковую науку.
	run := func() (string, int) {
		eng := NewEngine(77)
		eng.EventsByEra = map[Era][]RandomEvent{}
		eng.PlayerCountry = eng.CountryIDs()[0]
		eng.PlayerAssist = true
		for i := 0; i < 60; i++ {
			eng.Tick()
		}
		p := eng.Countries[eng.PlayerCountry]
		return p.Research, len(p.Techs)
	}
	r1, n1 := run()
	r2, n2 := run()
	if r1 != r2 || n1 != n2 {
		t.Errorf("assist research not deterministic: %q/%d vs %q/%d", r1, n1, r2, n2)
	}
}

// TestAutoResearchPrefersEraTech: доступная веха смены эпохи важнее дешёвых
// технологий веток.
func TestAutoResearchPrefersEraTech(t *testing.T) {
	e := NewEngine(42)
	e.EventsByEra = map[Era][]RandomEvent{}
	player := e.Countries[e.CountryIDs()[0]]
	e.PlayerCountry = player.ID
	e.EnsureStoneAges()
	player.StoneReady = true
	player.StoneStage = 3
	player.Techs = []string{"fire", "stone_tools"}
	tech, ok := e.PickAutoResearch(player)
	if !ok {
		t.Fatal("expected an auto-research pick")
	}
	if tech.ID != "bronze_working" {
		t.Errorf("auto-research picked %q (cost %g), want era tech bronze_working", tech.ID, tech.Cost)
	}
}

// TestSoftenEventCooldown: повторное событие не спамит; кулдаун зависит от
// частоты событий, а без Soften поведение прежнее.
func TestSoftenEventCooldown(t *testing.T) {
	run := func(rate int, soften bool, days int) int {
		e := NewEngine(42)
		c := e.Countries[e.CountryIDs()[0]]
		e.EventsByEra = map[Era][]RandomEvent{}
		e.Soften = soften
		e.Rules = WorldRules{Aggression: AggressionNormal, EventRate: rate, DilemmaRate: 100, ResearchRate: 100}
		fired := 0
		e.EventsByEra[c.Era] = []RandomEvent{{
			Name:    "Тестовый спам",
			Chance:  100,
			Trigger: func(*Country, *Engine) bool { return true },
			Effect:  func(*Country, *Engine) { fired++ },
		}}
		for i := 0; i < days; i++ {
			e.Time++
			e.triggerEvent(c)
		}
		return fired
	}
	if got := run(100, false, 120); got != 120 {
		t.Errorf("without Soften event fired %d times, want 120", got)
	}
	rare, normal, chaos := run(50, true, 160), run(100, true, 160), run(250, true, 160)
	t.Logf("soften event cooldown: rare=%d normal=%d chaos=%d", rare, normal, chaos)
	if normal >= 10 {
		t.Errorf("normal event spam not cooled down: %d fires in 160 days", normal)
	}
	if !(rare < normal && normal < chaos) {
		t.Errorf("event rate ordering broken with cooldown: rare=%d normal=%d chaos=%d", rare, normal, chaos)
	}
}

// TestSoftenMercyPeace: ИИ-агрессор на обычных нравах мирится с игроком,
// если уже побеждает и у игрока осталось два гекса; на бешеных — добивает.
func TestSoftenMercyPeace(t *testing.T) {
	setup := func(soften bool, aggression string) *Engine {
		e := NewEngine(42)
		e.EventsByEra = map[Era][]RandomEvent{}
		ids := e.CountryIDs()
		playerID, aiID := ids[0], ids[1]
		e.PlayerCountry = playerID
		e.Soften = soften
		e.Rules = WorldRules{Aggression: aggression, EventRate: 100, DilemmaRate: 100, ResearchRate: 100}
		tiles := e.World.TilesByOwner(playerID)
		for i := 2; i < len(tiles); i++ {
			tiles[i].Owner = aiID
		}
		e.World.InvalidateIndex()
		e.Wars = []*WarState{{
			Attacker: aiID, Defender: playerID, StartedAt: e.Time - 12, EndsAt: e.Time + WarMaxDays, Score: 25,
		}}
		return e
	}
	e := setup(true, AggressionNormal)
	aiID := e.CountryIDs()[1]
	playerID := e.CountryIDs()[0]
	e.aiDiplomacy(e.Countries[aiID])
	if e.IsAtWar(aiID, playerID) {
		t.Error("soften: AI aggressor must sign status-quo peace when player has two tiles")
	}
	if e.TruceLeft(aiID, playerID) <= 0 {
		t.Error("soften: peace after mercy must leave a truce")
	}

	old := setup(false, AggressionNormal)
	old.aiDiplomacy(old.Countries[aiID])
	if !old.IsAtWar(aiID, playerID) {
		t.Error("without Soften the old war behaviour must stay")
	}

	ruthless := setup(true, AggressionRuthless)
	ruthless.aiDiplomacy(ruthless.Countries[aiID])
	if !ruthless.IsAtWar(aiID, playerID) {
		t.Error("soften: ruthless ganders must still finish the war")
	}
}
