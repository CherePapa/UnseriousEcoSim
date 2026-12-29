package simulation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Династические браки (0.8): rulers get dynasties; two countries can tie
// their houses with a marriage, gaining relations, trade/research bonuses,
// peace of mind and plenty of reasons for jokes in the chronicle.
const (
	RoyalMarriageCost    = 60.0
	MarriageCooldownDays = 90
	MarriageMinRelation  = 10
	// Бонусы дают не больше трёх браков: остальная родня только шумит
	// за столом и требует добавки.
	MarriageModifierCap = 3
)

// dynastyForName детерминированно подбирает название дома по имени
// правителя (без ГПСЧ, чтобы не менять генерацию мира).
func dynastyForName(name string) string {
	if name == "" {
		return "Безымянный"
	}
	sum := 0
	for i := 0; i < len(name); i++ {
		sum = (sum*131 + int(name[i])) % 100000
	}
	return courtSurnames[sum%len(courtSurnames)]
}

// RulerDynasty возвращает название дома правителя (с запасным вариантом
// для старых сохранений и тестовых правителей).
func RulerDynasty(r *Ruler) string {
	if r == nil {
		return "Безымянный"
	}
	if strings.TrimSpace(r.Dynasty) != "" {
		return r.Dynasty
	}
	return dynastyForName(r.Name)
}

// HasRoyalTie сообщает, связаны ли страны династическим браком.
func (e *Engine) HasRoyalTie(a, b string) bool {
	c := e.Countries[a]
	return c != nil && containsString(c.RoyalTies, b)
}

// CanArrangeMarriage проверяет возможность династического брака.
func (e *Engine) CanArrangeMarriage(actorID, targetID string) error {
	actor := e.Countries[actorID]
	if actor == nil {
		return fmt.Errorf("unknown country %q", actorID)
	}
	target := e.Countries[targetID]
	if target == nil {
		return fmt.Errorf("unknown country %q", targetID)
	}
	if actorID == targetID {
		return errors.New("правитель не может жениться на собственной державе")
	}
	if e.IsAtWar(actorID, targetID) {
		return errors.New("во время войны браки не заключаются: родственники по разные стороны окопов")
	}
	if e.RelationBetween(actorID, targetID) < MarriageMinRelation {
		return fmt.Errorf("сватать стоит при отношении не ниже %d: иначе сваху просто спустят с лестницы", MarriageMinRelation)
	}
	if e.HasRoyalTie(actorID, targetID) {
		return errors.New("между странами уже заключён династический брак")
	}
	if actor.Overlord == targetID || target.Overlord == actorID {
		return errors.New("сюзерен и вассал и так слишком близки — брак тут лишний")
	}
	if actor.MarriageCooldown > 0 {
		return fmt.Errorf("сваха просит подождать: следующий брак через %d дн.", actor.MarriageCooldown)
	}
	if actor.Treasury+1e-9 < RoyalMarriageCost {
		return fmt.Errorf("на свадьбу нужно %.0f казны", RoyalMarriageCost)
	}
	return nil
}

// ArrangeMarriage заключает династический брак и скрепляет его гусиным
// пирогом (в летописи — точно).
func (e *Engine) ArrangeMarriage(actorID, targetID string) error {
	if err := e.CanArrangeMarriage(actorID, targetID); err != nil {
		return err
	}
	actor, target := e.Countries[actorID], e.Countries[targetID]
	actor.Treasury -= RoyalMarriageCost
	actor.RoyalTies = append(actor.RoyalTies, targetID)
	target.RoyalTies = append(target.RoyalTies, actorID)
	actor.MarriageCooldown = MarriageCooldownDays
	e.setRelation(actorID, targetID, maxInt(e.RelationBetween(actorID, targetID), 60))
	if len(actor.Estates) > 0 {
		e.applyLoyaltyShift(actor, map[string]float64{"nobility": 2}, 1)
	}
	if len(target.Estates) > 0 {
		e.applyLoyaltyShift(target, map[string]float64{"nobility": 2}, 1)
	}
	actor.LaughPoints += 4
	houseA, houseB := "Старинный род", "Старинный род"
	if actor.Ruler != nil {
		houseA = RulerDynasty(actor.Ruler)
	}
	if target.Ruler != nil {
		houseB = RulerDynasty(target.Ruler)
	}
	templates := []string{
		"Династический брак: дома %s и %s породнились. На свадьбе съели три гуся, а четвёртый получил дворянство и теперь заседает в Совете",
		"Дома %s и %s скрепили союз браком: молодожёнам подарили полцарства на бумаге и сертификат на бесплатный квас",
		"Сваха сработала виртуозно: дома %s и %s породнились, а приданое перепутали и привезли дважды",
	}
	text := fmt.Sprintf(templates[e.randIntn(len(templates))], houseA, houseB)
	e.addPlayersChronicle(fmt.Sprintf("%s (страны %s и %s)", text, actor.Name, target.Name), actorID, targetID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// processRoyalMarriages тикает свадебный корейм и чистит исчезнувшие связи.
func (e *Engine) processRoyalMarriages(c *Country) {
	if c == nil {
		return
	}
	if c.MarriageCooldown > 0 {
		c.MarriageCooldown--
	}
	if len(c.RoyalTies) == 0 {
		return
	}
	kept := c.RoyalTies[:0]
	for _, id := range c.RoyalTies {
		if id != "" && id != c.ID && e.Countries[id] != nil {
			kept = append(kept, id)
		}
	}
	c.RoyalTies = kept
}

// royalMarriageModifiers — бонусы от активных династических браков.
func (e *Engine) royalMarriageModifiers(c *Country) []gamedata.Modifiers {
	if c == nil || len(c.RoyalTies) == 0 {
		return nil
	}
	var result []gamedata.Modifiers
	for _, partnerID := range c.RoyalTies {
		if len(result) >= MarriageModifierCap {
			break
		}
		partner := e.Countries[partnerID]
		if partner == nil || e.IsAtWar(c.ID, partnerID) {
			continue
		}
		result = append(result, gamedata.Modifiers{TradeMult: 0.03, ResearchMult: 0.02})
	}
	return result
}
