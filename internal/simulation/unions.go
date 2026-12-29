package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Личные унии и войны за наследство (0.13, «Корона и кровь»).
const (
	UnionIntegrationDays = 90
	UnionMinRelation     = 65
	UnionCost            = 40.0
	UnionTributeBase     = 0.3
	UnionTributeGDP      = 0.000001
	UnionTributeMax      = 4.0
	ClaimThroneCost      = 50.0
	ClaimWarScoreNeeded  = 40
)

// PersonalUnion — личная уния двух корон: младшая страна под старшей.
type PersonalUnion struct {
	ID          string  `json:"id"`
	SeniorID    string  `json:"senior_id"`
	JuniorID    string  `json:"junior_id"`
	Since       int     `json:"since"`
	Integration int     `json:"integration,omitempty"` // дни интеграции, 0..UnionIntegrationDays
	Tribute     float64 `json:"tribute,omitempty"`     // дань младшей короны в день (для интерфейса)
}

// ThroneClaim — предъявленные права на корону: война за наследство.
type ThroneClaim struct {
	Claimant string `json:"claimant"`
	Target   string `json:"target"`
	Since    int    `json:"since"`
}

// UnionTributeDaily — сколько казны младшая корона платит старшей в день.
func UnionTributeDaily(gdp float64) float64 {
	if gdp < 0 {
		gdp = 0
	}
	t := UnionTributeBase + gdp*UnionTributeGDP
	if t > UnionTributeMax {
		t = UnionTributeMax
	}
	return math.Round(t*10) / 10
}

// UnionOf возвращает унию, в которой состоит страна, или nil.
func (e *Engine) UnionOf(countryID string) *PersonalUnion {
	if e == nil || countryID == "" {
		return nil
	}
	for _, u := range e.Unions {
		if u != nil && (u.SeniorID == countryID || u.JuniorID == countryID) {
			return u
		}
	}
	return nil
}

// UnionBetween ищет унию между двумя странами.
func (e *Engine) UnionBetween(a, b string) *PersonalUnion {
	if e == nil {
		return nil
	}
	for _, u := range e.Unions {
		if u == nil {
			continue
		}
		if (u.SeniorID == a && u.JuniorID == b) || (u.SeniorID == b && u.JuniorID == a) {
			return u
		}
	}
	return nil
}

// InUnion сообщает, связаны ли две страны личной унией.
func (e *Engine) InUnion(a, b string) bool { return e.UnionBetween(a, b) != nil }

// unionsOf возвращает унии, где страна старшая или младшая, в стабильном порядке.
func (e *Engine) unionsOf(countryID string) []*PersonalUnion {
	var out []*PersonalUnion
	for _, u := range e.Unions {
		if u != nil && (u.SeniorID == countryID || u.JuniorID == countryID) {
			out = append(out, u)
		}
	}
	return out
}

// ClaimBetween ищет активные права на корону.
func (e *Engine) ClaimBetween(claimant, target string) *ThroneClaim {
	for _, c := range e.ThroneClaims {
		if c != nil && c.Claimant == claimant && c.Target == target {
			return c
		}
	}
	return nil
}

// HasClaimOn сообщает, предъявляет ли страна права на корону другой.
func (e *Engine) HasClaimOn(claimant, target string) bool {
	return e.ClaimBetween(claimant, target) != nil
}

// CanOfferUnion проверяет, можно ли предложить стране личную унию.
func (e *Engine) CanOfferUnion(actorID, targetID string) error {
	actor := e.Countries[actorID]
	if actor == nil {
		return fmt.Errorf("unknown country %q", actorID)
	}
	target := e.Countries[targetID]
	if target == nil {
		return fmt.Errorf("unknown country %q", targetID)
	}
	if actorID == targetID {
		return errors.New("страна не может заключить унию сама с собой")
	}
	if actor.Overlord != "" || target.Overlord != "" {
		return errors.New("вассалы и сюзерены в личные унии не вступают: у них и так одна корона на двоих")
	}
	if e.UnionOf(actorID) != nil {
		return errors.New("у вашей страны уже есть личная уния")
	}
	if e.UnionOf(targetID) != nil {
		return errors.New("у этой страны уже есть личная уния")
	}
	if e.IsAtWar(actorID, targetID) {
		return errors.New("сначала мир, потом свадьбы и короны")
	}
	if targetID == e.PlayerCountry && actorID != e.PlayerCountry {
		return errors.New("чужой дом не может навязать унию игроку")
	}
	e.EnsureDynasty(actor)
	e.EnsureDynasty(target)
	sameHouse := actor.Ruler != nil && target.Ruler != nil && RulerDynasty(actor.Ruler) == RulerDynasty(target.Ruler)
	if !e.HasRoyalTie(actorID, targetID) && !sameHouse {
		return errors.New("нужен династический брак или общий правящий дом")
	}
	if e.RelationBetween(actorID, targetID) < UnionMinRelation {
		return fmt.Errorf("для унии нужны отношения не ниже %d", UnionMinRelation)
	}
	if !actor.HasAdultHeir() && target.HasAdultHeir() {
		return errors.New("у вашей страны нет совершеннолетнего наследника, чтобы принять чужую корону")
	}
	if target.HasAdultHeir() && target.Regency == nil && actor.DynastyPrestige+10 < target.DynastyPrestige {
		return errors.New("престиж вашего дома должен быть не ниже престижа второй короны (или у неё должен быть малолетний наследник)")
	}
	if actor.Treasury+1e-9 < UnionCost {
		return fmt.Errorf("на коронационные хлопоты нужно %.0f казны", UnionCost)
	}
	return nil
}

func (e *Engine) installUnion(seniorID, juniorID, cause string) *PersonalUnion {
	senior, junior := e.Countries[seniorID], e.Countries[juniorID]
	if senior == nil || junior == nil {
		return nil
	}
	if e.UnionBetween(seniorID, juniorID) != nil {
		return e.UnionBetween(seniorID, juniorID)
	}
	e.UnionSeq++
	u := &PersonalUnion{
		ID: fmt.Sprintf("U%d", e.UnionSeq), SeniorID: seniorID, JuniorID: juniorID,
		Since: e.Time, Tribute: UnionTributeDaily(junior.GDP),
	}
	e.Unions = append(e.Unions, u)
	e.setRelation(seniorID, juniorID, maxInt(e.RelationBetween(seniorID, juniorID), 75))
	senior.UnionsFormed++
	senior.LaughPoints += 6
	e.addDynastyPrestige(senior, 6)
	if cause == "claim" {
		senior.LaughPoints += 4
		e.addDynastyPrestige(senior, 4)
	}
	text := fmt.Sprintf("Личная уния: короны стран %s и %s соединились под одной короной! Младшая корона платит %.1f казны в день, а герольды уже придумывают общий девиз про гусей", senior.Name, junior.Name, u.Tribute)
	if cause == "claim" {
		text = fmt.Sprintf("Война за наследство выиграна: страна %s посадила своего принца на престол страны %s и заключила личную унию! Младшая корона платит %.1f казны в день", senior.Name, junior.Name, u.Tribute)
	}
	e.addPlayersChronicle(text, seniorID, juniorID)
	e.addWorldNews("Жёлтая газета: " + text)
	return u
}

// OfferUnion заключает личную унию: актор становится старшей короной.
func (e *Engine) OfferUnion(actorID, targetID string) error {
	if err := e.CanOfferUnion(actorID, targetID); err != nil {
		return err
	}
	actor := e.Countries[actorID]
	actor.Treasury -= UnionCost
	e.installUnion(actorID, targetID, "offer")
	return nil
}

// CanAnnexUnion проверяет, можно ли мирно присоединить младшую корону.
func (e *Engine) CanAnnexUnion(seniorID, juniorID string) error {
	u := e.UnionBetween(seniorID, juniorID)
	if u == nil || u.SeniorID != seniorID {
		return errors.New("эта страна не является вашей младшей короной по унии")
	}
	if juniorID == e.PlayerCountry {
		return errors.New("нельзя присоединить страну игрока")
	}
	if u.Integration < UnionIntegrationDays {
		return fmt.Errorf("уния ещё не интегрирована: %d из %d дн.", u.Integration, UnionIntegrationDays)
	}
	return nil
}

// AnnexUnion мирно присоединяет интегрированную младшую корону к старшей.
func (e *Engine) AnnexUnion(seniorID, juniorID string) error {
	if err := e.CanAnnexUnion(seniorID, juniorID); err != nil {
		return err
	}
	senior := e.Countries[seniorID]
	junior := e.Countries[juniorID]
	if senior == nil || junior == nil {
		return errors.New("одна из стран унии уже исчезла")
	}
	// Переносим земли, население, казну, ресурсы и полки (как при вассальной интеграции).
	if e.World != nil {
		for _, tile := range e.World.TilesByOwner(junior.ID) {
			tile.Owner = senior.ID
			tile.Occupier = ""
			tile.Occupation = 0
			tile.OccupationNeed = 0
			tile.FormerOwner = ""
			tile.Unrest += 10
			if tile.Unrest > UnrestMax {
				tile.Unrest = UnrestMax
			}
			tile.UnrestStage = 0
		}
	}
	senior.Population += junior.Population
	senior.Treasury += junior.Treasury
	senior.LaughPoints += 8
	senior.AnnexedUnions++
	e.addDynastyPrestige(senior, 10)
	for key, res := range junior.Resources {
		if res != nil && res.Quantity > 0 {
			addResource(senior, key, res.Quantity)
		}
	}
	for _, army := range e.Armies {
		if army != nil && army.Owner == junior.ID {
			army.Owner = senior.ID
		}
	}
	// Чистим ссылки на исчезнувшую страну.
	for _, id := range e.CountryIDs() {
		if id == juniorID {
			continue
		}
		c := e.Countries[id]
		if c == nil {
			continue
		}
		c.Allies = removeString(c.Allies, juniorID)
		c.TradePartners = removeString(c.TradePartners, juniorID)
		c.RoyalTies = removeString(c.RoyalTies, juniorID)
		delete(c.Relations, juniorID)
		delete(c.Truces, juniorID)
	}
	keptWars := e.Wars[:0]
	for _, w := range e.Wars {
		if w == nil || w.Attacker == juniorID || w.Defender == juniorID {
			continue
		}
		keptWars = append(keptWars, w)
	}
	e.Wars = keptWars
	keptTributes := e.Tributes[:0]
	for _, tr := range e.Tributes {
		if tr == nil || tr.From == juniorID || tr.To == juniorID {
			continue
		}
		keptTributes = append(keptTributes, tr)
	}
	e.Tributes = keptTributes
	keptRoutes := e.TradeRoutes[:0]
	for _, r := range e.TradeRoutes {
		if r == nil || r.From == juniorID || r.To == juniorID {
			continue
		}
		keptRoutes = append(keptRoutes, r)
	}
	e.TradeRoutes = keptRoutes
	e.removeUnionWith(juniorID)
	e.removeClaimsWith(juniorID)
	delete(e.Countries, juniorID)
	if e.World != nil {
		e.World.InvalidateIndex()
	}
	e.EnsureCapitals()
	text := fmt.Sprintf("Личная уния стала единой державой: страна %s окончательно вошла в состав страны %s. Общий герб поделили поровну, а младшую корону повесили над камином", junior.Name, senior.Name)
	e.addPlayersChronicle(text, seniorID, juniorID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

func (e *Engine) removeUnionWith(countryID string) {
	kept := e.Unions[:0]
	for _, u := range e.Unions {
		if u == nil || u.SeniorID == countryID || u.JuniorID == countryID {
			continue
		}
		kept = append(kept, u)
	}
	e.Unions = kept
}

func (e *Engine) removeClaimsWith(countryID string) {
	kept := e.ThroneClaims[:0]
	for _, c := range e.ThroneClaims {
		if c == nil || c.Claimant == countryID || c.Target == countryID {
			continue
		}
		kept = append(kept, c)
	}
	e.ThroneClaims = kept
}

// DissolveUnion расторгает личную унию (по инициативе старшей короны).
func (e *Engine) DissolveUnion(seniorID, juniorID string) error {
	u := e.UnionBetween(seniorID, juniorID)
	if u == nil || u.SeniorID != seniorID {
		return errors.New("такой личной унии нет или вы не старшая корона")
	}
	e.removeUnionWith(juniorID)
	e.ChangeRelations(seniorID, juniorID, -15)
	text := fmt.Sprintf("Личная уния стран %s и %s расторгнута: короны снова сами по себе, а общий герб распилили на сувениры", countryNameOr(e, seniorID), countryNameOr(e, juniorID))
	e.addPlayersChronicle(text, seniorID, juniorID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// CanPressClaim проверяет, можно ли предъявить права на корону другой страны.
func (e *Engine) CanPressClaim(actorID, targetID string) error {
	actor := e.Countries[actorID]
	if actor == nil {
		return fmt.Errorf("unknown country %q", actorID)
	}
	target := e.Countries[targetID]
	if target == nil {
		return fmt.Errorf("unknown country %q", targetID)
	}
	if actorID == targetID {
		return errors.New("своя корона и так ваша")
	}
	if targetID == e.PlayerCountry {
		return errors.New("игрок сам решает, кому достанется его корона")
	}
	if e.IsAtWar(actorID, targetID) {
		return errors.New("война уже идёт — сначала закончите эту")
	}
	if actor.Overlord != "" || target.Overlord != "" {
		return errors.New("у вассалов и сюзеренов свои наследственные правила")
	}
	if e.InUnion(actorID, targetID) {
		return errors.New("короны уже соединены личной унией")
	}
	if e.ClaimBetween(actorID, targetID) != nil {
		return errors.New("права на эту корону уже предъявлены")
	}
	e.EnsureDynasty(actor)
	e.EnsureDynasty(target)
	sameHouse := actor.Ruler != nil && target.Ruler != nil && RulerDynasty(actor.Ruler) == RulerDynasty(target.Ruler)
	if !e.HasRoyalTie(actorID, targetID) && !sameHouse {
		return errors.New("нужен династический брак или общий дом, чтобы претендовать на корону")
	}
	if !actor.HasAdultHeir() {
		return errors.New("у вас нет совершеннолетнего наследника, которого можно посадить на чужой трон")
	}
	if target.HasAdultHeir() && target.Regency == nil && target.LegitimacyValue() >= 35 {
		return errors.New("у цели есть взрослый наследник и твёрдая легитимность — война за наследство пока не имеет законных оснований")
	}
	if actor.Treasury+1e-9 < ClaimThroneCost {
		return fmt.Errorf("на подготовку притязаний нужно %.0f казны", ClaimThroneCost)
	}
	return nil
}

// PressClaim предъявляет права на корону и начинает войну за наследство.
func (e *Engine) PressClaim(actorID, targetID string) error {
	if err := e.CanPressClaim(actorID, targetID); err != nil {
		return err
	}
	actor, target := e.Countries[actorID], e.Countries[targetID]
	actor.Treasury -= ClaimThroneCost
	if err := e.declareWarInternal(actorID, targetID, false); err != nil {
		actor.Treasury += ClaimThroneCost
		return err
	}
	e.ThroneClaims = append(e.ThroneClaims, &ThroneClaim{Claimant: actorID, Target: targetID, Since: e.Time})
	actor.LaughPoints += 3
	e.addDynastyPrestige(actor, 3)
	text := fmt.Sprintf("Страна %s предъявила права на корону страны %s: началась война за наследство! Геральдическая комиссия уже считает, чей герб старше на одну гусиную лапку", actor.Name, target.Name)
	e.addPlayersChronicle(text, actorID, targetID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// processUnions двигает личные унии: дань, интеграция, участие в войнах,
// расторжение при смуте — и завершает войны за наследство.
func (e *Engine) processUnions() {
	if e == nil || e.PlayerCountry == "" {
		return
	}
	if len(e.Unions) > 0 {
		kept := make([]*PersonalUnion, 0, len(e.Unions))
		for _, u := range e.Unions {
			if u == nil {
				continue
			}
			senior, junior := e.Countries[u.SeniorID], e.Countries[u.JuniorID]
			if senior == nil || junior == nil {
				e.removeUnionWith(u.JuniorID)
				continue
			}
			if e.IsAtWar(u.SeniorID, u.JuniorID) || e.RelationBetween(u.SeniorID, u.JuniorID) < 25 {
				text := fmt.Sprintf("Личная уния стран %s и %s распалась: короны не поделили гуся на общем обеде", senior.Name, junior.Name)
				e.addPlayersChronicle(text, u.SeniorID, u.JuniorID)
				e.addWorldNews("Жёлтая газета: " + text)
				continue
			}
			// Дань младшей короны.
			tribute := UnionTributeDaily(junior.GDP)
			u.Tribute = tribute
			paid := math.Min(math.Max(junior.Treasury, 0), tribute)
			if paid > 0 {
				junior.Treasury -= paid
				senior.Treasury += paid
			}
			// Интеграция идёт при нормальных отношениях.
			if e.RelationBetween(u.SeniorID, u.JuniorID) >= 40 && u.Integration < UnionIntegrationDays {
				u.Integration++
				if u.Integration == UnionIntegrationDays {
					text := fmt.Sprintf("Личная уния стран %s и %s полностью интегрирована: теперь старшая корона может мирно присоединить младшую", senior.Name, junior.Name)
					e.addPlayersChronicle(text, u.SeniorID, u.JuniorID)
				}
			}
			// Младшая корона вступает в войны старшей.
			wars := append([]*WarState(nil), e.Wars...)
			for _, w := range wars {
				if w == nil {
					continue
				}
				enemyID := ""
				if w.Attacker == senior.ID {
					enemyID = w.Defender
				} else if w.Defender == senior.ID {
					enemyID = w.Attacker
				}
				if enemyID == "" || enemyID == junior.ID || e.Countries[enemyID] == nil {
					continue
				}
				if e.InUnion(junior.ID, enemyID) {
					continue
				}
				if !e.IsAtWar(junior.ID, enemyID) {
					_ = e.declareWarInternal(junior.ID, enemyID, false)
				}
			}
			kept = append(kept, u)
		}
		e.Unions = kept
	}

	if len(e.ThroneClaims) > 0 {
		keptClaims := make([]*ThroneClaim, 0, len(e.ThroneClaims))
		for _, claim := range e.ThroneClaims {
			if claim == nil {
				continue
			}
			claimant, target := e.Countries[claim.Claimant], e.Countries[claim.Target]
			if claimant == nil || target == nil {
				continue
			}
			// Ищем войну за наследство.
			var war *WarState
			for _, w := range e.Wars {
				if w != nil && w.Attacker == claim.Claimant && w.Defender == claim.Target {
					war = w
					break
				}
			}
			if war == nil {
				// Мир без победы: притязание сгорело.
				continue
			}
			if e.WarScoreFor(claim.Claimant, claim.Target) < ClaimWarScoreNeeded {
				keptClaims = append(keptClaims, claim)
				continue
			}
			// Победа в войне за наследство: корона переходит под унию.
			if target.Overlord == "" && claimant.Overlord == "" && e.UnionOf(claim.Claimant) == nil && e.UnionOf(claim.Target) == nil && !e.InUnion(claim.Claimant, claim.Target) {
				e.makePeaceInternal(war)
				e.installUnion(claim.Claimant, claim.Target, "claim")
			} else {
				e.makePeaceInternal(war)
			}
		}
		e.ThroneClaims = keptClaims
	}

	e.aiUnions()
}

// aiUnions: ИИ-страны сами присоединяют интегрированные унии и изредка
// заключают унии между собой (игроку унии не навязываются).
func (e *Engine) aiUnions() {
	if e.PlayerCountry == "" || e.Time < 360 {
		return
	}
	for _, id := range append([]string(nil), e.CountryIDs()...) {
		c := e.Countries[id]
		if c == nil || id == e.PlayerCountry {
			continue
		}
		// Присоединение интегрированной младшей короны.
		for _, u := range e.unionsOf(id) {
			if u.SeniorID == id && u.JuniorID != e.PlayerCountry && e.CanAnnexUnion(id, u.JuniorID) == nil {
				if e.AnnexUnion(id, u.JuniorID) == nil {
					break
				}
			}
		}
		if c = e.Countries[id]; c == nil || c.Overlord != "" || e.UnionOf(id) != nil {
			continue
		}
		if (e.Time/AIInterval+countryStagger(id))%90 != 0 {
			continue
		}
		// Ищем пару для унии среди стран с династическим браком.
		for _, otherID := range c.RoyalTies {
			if otherID == e.PlayerCountry || otherID == id {
				continue
			}
			if e.CanOfferUnion(id, otherID) == nil && e.OfferUnion(id, otherID) == nil {
				break
			}
		}
	}
}
