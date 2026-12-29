package simulation

import (
	"strings"
	"testing"
)

func TestDilemmasCatalogHealth(t *testing.T) {
	if len(dilemmaDefs) < 50 {
		t.Fatalf("expected at least 50 dilemmas, got %d", len(dilemmaDefs))
	}
	seen := map[string]bool{}
	for _, def := range dilemmaDefs {
		if def.ID == "" || def.Title == "" || def.Text == "" {
			t.Errorf("dilemma has empty id/title/text: %+v", def)
		}
		if seen[def.ID] {
			t.Errorf("duplicate dilemma id %q", def.ID)
		}
		seen[def.ID] = true
		if def.Chance < 1 || def.Chance > 100 {
			t.Errorf("dilemma %s: chance %d out of range", def.ID, def.Chance)
		}
		if def.Trigger == nil {
			t.Errorf("dilemma %s: trigger is nil", def.ID)
		}
		if len(def.Options) < 2 || len(def.Options) > 3 {
			t.Errorf("dilemma %s: %d options, want 2..3", def.ID, len(def.Options))
		}
		for i, opt := range def.Options {
			if strings.TrimSpace(opt.Text) == "" {
				t.Errorf("dilemma %s option %d: empty text", def.ID, i)
			}
			if opt.Apply == nil {
				t.Errorf("dilemma %s option %d: apply is nil", def.ID, i)
			}
		}
	}
	if _, ok := LookupDilemma("peasant_land"); !ok {
		t.Error("classic dilemma peasant_land must remain")
	}
}

func TestEchoesCatalogHealth(t *testing.T) {
	if len(echoDefs) < 10 {
		t.Fatalf("expected at least 10 echoes, got %d", len(echoDefs))
	}
	seen := map[string]bool{}
	for _, def := range echoDefs {
		if def.ID == "" || def.Title == "" || def.Apply == nil {
			t.Errorf("invalid echo: %+v", def)
		}
		if seen[def.ID] {
			t.Errorf("duplicate echo id %q", def.ID)
		}
		seen[def.ID] = true
	}
	for _, id := range []string{"trade_boom", "railway_boom", "museum_glory", "poem_fame"} {
		if _, ok := lookupEchoDef(id); !ok {
			t.Errorf("echo %q not found", id)
		}
	}
}

// TestAllDilemmaOptionsApply проверяет, что каждый вариант каждой дилеммы
// не паникует и оставляет страну в разумном состоянии.
func TestAllDilemmaOptionsApply(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]

	for _, def := range dilemmaDefs {
		for optIdx := range def.Options {
			// Чистое состояние страны перед каждым вариантом.
			c.Era = EraIndustrial
			c.Government = "monarchy"
			c.Ruler = &Ruler{Name: "Тест", Quirk: "none", TicksLeft: 1 << 30}
			c.Privileges = nil
			c.Estates = initialEstateStates()
			c.Laws = nil
			c.EnactingLaw = ""
			c.LawDaysLeft = 0
			c.LawCooldown = 0
			c.Ideas = nil
			c.GreatPeople = nil
			c.Crises = nil
			c.Achievements = nil
			c.PendingEchoes = nil
			c.PendingDilemma = def.ID
			c.PendingIdea = ""
			c.LaughPoints = 0
			c.Treasury = 10000
			c.Population = 20000
			c.Research = "fire"
			c.ResearchPoints = 0
			c.Techs = []string{"fire", "writing"}
			c.Allies = nil
			c.TradePartners = nil
			c.Construction = nil
			e.Memes = nil
			for _, res := range c.Resources {
				res.Quantity = 10000
			}

			if err := e.ResolveDilemma(id, optIdx); err != nil {
				t.Errorf("dilemma %s option %d: ResolveDilemma: %v", def.ID, optIdx, err)
				continue
			}
			if c.PendingDilemma != "" {
				t.Errorf("dilemma %s option %d: pending dilemma not cleared", def.ID, optIdx)
			}
			if c.Population < 1 {
				t.Errorf("dilemma %s option %d: population dropped to %d", def.ID, optIdx, c.Population)
			}
			if c.Treasury < 0 {
				t.Errorf("dilemma %s option %d: treasury became negative (%v)", def.ID, optIdx, c.Treasury)
			}
			for key, res := range c.Resources {
				if res.Quantity < 0 {
					t.Errorf("dilemma %s option %d: %s quantity negative (%v)", def.ID, optIdx, key, res.Quantity)
				}
			}
			if c.DilemmaCooldown != DilemmaCooldownDays {
				t.Errorf("dilemma %s option %d: cooldown = %d", def.ID, optIdx, c.DilemmaCooldown)
			}
		}
	}
}

func TestDilemmasHaveVariedTriggers(t *testing.T) {
	e := newTestEngine(t)
	id := firstID(e)
	c := e.Countries[id]
	c.Era = EraIndustrial
	c.Government = "monarchy"
	c.Ruler = &Ruler{Name: "Тест", Quirk: "none", TicksLeft: 100}
	c.Estates = initialEstateStates()
	c.Treasury = 1000
	c.Population = 20000
	c.LaughPoints = 0
	c.Techs = []string{"fire", "writing"}
	c.Research = "fire"
	c.ResearchPoints = 0
	for _, res := range c.Resources {
		res.Quantity = 100
	}
	triggered := 0
	for _, def := range dilemmaDefs {
		if def.Trigger(e, c) {
			triggered++
		}
	}
	if triggered < 5 || triggered >= len(dilemmaDefs) {
		t.Errorf("expected a varied subset of dilemmas to be triggerable, got %d of %d", triggered, len(dilemmaDefs))
	}
}
