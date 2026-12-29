package simulation

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// AllyCallState — союзник просит игрока вступиться за него.
type AllyCallState struct {
	Defender string `json:"defender"`
	Attacker string `json:"attacker"`
}

// ChatMembers возвращает участников «соседского чата» против страны-наглеца.
func (e *Engine) ChatMembers(aggressorID string) []string {
	aggressor := e.Countries[aggressorID]
	if aggressor == nil || e.World == nil || aggressor.Aggression < ChatThreshold {
		return nil
	}
	var members []string
	for _, id := range e.CountryIDs() {
		if id == aggressorID {
			continue
		}
		other := e.Countries[id]
		if other == nil {
			continue
		}
		if e.IsAlly(id, aggressorID) || e.IsAtWar(id, aggressorID) || e.TruceLeft(id, aggressorID) > 0 {
			continue
		}
		if !e.countriesBorderWith(id, aggressorID) {
			continue
		}
		if e.RelationBetween(id, aggressorID) > 0 {
			continue
		}
		members = append(members, id)
	}
	return members
}

// ChatLeader — «админ» чата: самый обиженный сосед (при равенстве — сильнейший).
func (e *Engine) ChatLeader(aggressorID string) string {
	members := e.ChatMembers(aggressorID)
	leader := ""
	bestRel := 0
	bestPower := -1.0
	for _, id := range members {
		if id == e.PlayerCountry {
			continue
		}
		rel := e.RelationBetween(id, aggressorID)
		power := e.TotalArmyStrength(id)
		if leader == "" || rel < bestRel || (rel == bestRel && power > bestPower) {
			leader, bestRel, bestPower = id, rel, power
		}
	}
	return leader
}

func (e *Engine) countryNames(ids []string) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if c := e.Countries[id]; c != nil {
			names = append(names, c.Name)
		} else {
			names = append(names, id)
		}
	}
	return strings.Join(names, ", ")
}

// processCoalitions ведёт «соседский чат»: оповещает о создании и распаде,
// а при большой наглости соседи «выходят во двор» и объявляют войну.
func (e *Engine) processCoalitions() {
	if e.World == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		members := e.ChatMembers(id)
		sig := strings.Join(members, ",")
		if sig != c.ChatSig {
			switch {
			case sig != "" && c.ChatSig == "":
				e.addCountryChronicle(c, fmt.Sprintf("Соседский чат против страны %s создан: %s (99+ сообщений)", c.Name, e.countryNames(members)))
				e.addWorldNews(fmt.Sprintf("Жёлтая газета: соседи страны %s создали чат «Все против %s»: %s", c.Name, c.Name, e.countryNames(members)))
				if len(members) > 1 {
					first := e.countriesName(members[0])
					e.addChronicle(fmt.Sprintf("%s отправил(а) голосовое сообщение на 12 минут. Никто не дослушал", first))
				}
			case sig == "" && c.ChatSig != "":
				e.addCountryChronicle(c, fmt.Sprintf("Чат против страны %s распущен: все внезапно вышли в офлайн", c.Name))
				if c.Aggression < ChatThreshold {
					c.LaughPoints += 5
				}
			}
			c.ChatSig = sig
		}
		if c.Aggression < ChatWarThreshold || len(members) == 0 {
			continue
		}
		// Админ закрепляет сообщение «Выходим во двор»: не каждый день, но настойчиво.
		// Частота зависит от нравов мира; мирные гуси чаты не воюют вовсе.
		warChance := e.Rules.Normalized().coalitionWarChance()
		if warChance <= 0 || e.randIntn(100) >= warChance {
			continue
		}
		leader := e.ChatLeader(id)
		if leader == "" {
			continue
		}
		declared := make([]string, 0, len(members))
		for _, member := range members {
			if member == e.PlayerCountry {
				continue // игрок сам решает, вступать ли в драку
			}
			if err := e.declareWarInternal(member, id, false); err == nil {
				declared = append(declared, member)
			}
		}
		if len(declared) == 0 {
			continue
		}
		c.ChatSig = ""
		e.addCountryChronicle(c, fmt.Sprintf("Сходка соседей: админ чата страны %s закрепил сообщение «Выходим во двор» и объявил войну стране %s", e.countriesName(leader), c.Name))
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: соседский чат страны %s вышел во двор — войну объявили: %s", c.Name, e.countryNames(declared)))
	}
}

// countriesName возвращает имя страны по ID (или сам ID).
func (e *Engine) countriesName(id string) string {
	if c := e.Countries[id]; c != nil {
		return c.Name
	}
	return id
}

// callAlliesToWar призывает союзников защитника вступиться за него.
func (e *Engine) callAlliesToWar(attackerID, defenderID string) {
	defender := e.Countries[defenderID]
	if defender == nil || len(defender.Allies) == 0 {
		return
	}
	allies := append([]string(nil), defender.Allies...)
	sort.Strings(allies)
	for _, allyID := range allies {
		if allyID == attackerID || allyID == defenderID || !e.IsAlly(allyID, defenderID) {
			continue
		}
		if e.Countries[allyID] == nil || e.IsAtWar(allyID, attackerID) {
			continue
		}
		if allyID == e.PlayerCountry {
			player := e.Countries[allyID]
			player.PendingCall = &AllyCallState{Defender: defenderID, Attacker: attackerID}
			e.addChronicle(fmt.Sprintf("Союзник %s просит страну %s вступиться за него", e.countriesName(defenderID), player.Name))
			continue
		}
		e.resolveAllyCallAI(allyID, defenderID, attackerID)
	}
}

func (e *Engine) resolveAllyCallAI(allyID, defenderID, attackerID string) {
	ally, defender, attacker := e.Countries[allyID], e.Countries[defenderID], e.Countries[attackerID]
	if ally == nil || defender == nil || attacker == nil {
		return
	}
	if e.IsAtWar(allyID, attackerID) {
		return
	}
	if e.TruceLeft(allyID, attackerID) > 0 {
		e.allyRefuse(allyID, defenderID, 0)
		return
	}
	chance := 40 + (e.RelationBetween(allyID, defenderID) - 60) + attacker.Aggression/5 + e.Rules.Normalized().allyCallBonus()
	if chance < 15 {
		chance = 15
	}
	if chance > 90 {
		chance = 90
	}
	if e.randIntn(100) < chance {
		if err := e.declareWarInternal(allyID, attackerID, false); err == nil {
			e.addChronicle(fmt.Sprintf("Союзник %s вступился за %s и объявил войну стране %s: «Вступаюсь!»", ally.Name, defender.Name, attacker.Name))
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: союзник %s вступился за %s", ally.Name, defender.Name))
		}
		return
	}
	e.allyRefuse(allyID, defenderID, e.randIntn(3))
}

// allyRefuse — союзник отказался воевать: гусь мира, открытка с котиком или рецепт обороны.
func (e *Engine) allyRefuse(allyID, defenderID string, variant int) {
	ally, defender := e.Countries[allyID], e.Countries[defenderID]
	if ally == nil || defender == nil {
		return
	}
	switch variant {
	case 0:
		e.removeAlly(allyID, defenderID)
		e.ChangeRelations(allyID, defenderID, -20)
		defender.LaughPoints += 2
		e.addChronicle(fmt.Sprintf("Союзник %s прислал стране %s гуся мира вместо полка. Союз расторгнут", ally.Name, defender.Name))
	case 1:
		defender.LaughPoints += 1
		e.addChronicle(fmt.Sprintf("Союзник %s прислал стране %s открытку с котиком. Моральная поддержка засчитана", ally.Name, defender.Name))
	default:
		defender.LaughPoints += 1
		e.addChronicle(fmt.Sprintf("Союзник %s прислал стране %s рецепт обороны из кабачков. Союз сохранён", ally.Name, defender.Name))
	}
}

// ResolveAllyCall — решение игрока по призыву союзника: вступиться или откупиться гусем.
func (e *Engine) ResolveAllyCall(countryID string, join bool) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	call := c.PendingCall
	if call == nil {
		return errors.New("союзник не просит помощи")
	}
	c.PendingCall = nil
	ally, defender, attacker := e.Countries[countryID], e.Countries[call.Defender], e.Countries[call.Attacker]
	if ally == nil || defender == nil || attacker == nil {
		return nil
	}
	if join {
		if e.IsAtWar(countryID, call.Attacker) {
			return nil
		}
		if err := e.declareWarInternal(countryID, call.Attacker, false); err != nil {
			return err
		}
		e.addChronicle(fmt.Sprintf("Страна %s вступилась за союзника %s и объявила войну стране %s", ally.Name, defender.Name, attacker.Name))
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: %s вступилась за %s", ally.Name, defender.Name))
		return nil
	}
	// Отказ игрока — это гусь мира: союз расторгается, союзник получает смех.
	e.allyRefuse(countryID, call.Defender, 0)
	return nil
}

// chatLeftAfterGift проверяет, вышел ли получатель подарка из чата против дарителя.
func (e *Engine) chatLeftAfterGift(fromID, toID string, wasMember bool) {
	if !wasMember {
		return
	}
	from, to := e.Countries[fromID], e.Countries[toID]
	if from == nil || to == nil {
		return
	}
	after := e.ChatMembers(fromID)
	if containsString(after, toID) {
		return
	}
	from.LaughPoints += 2
	from.ChatSig = strings.Join(after, ",")
	e.addChronicle(fmt.Sprintf("%s взял(а) подарок и вышел(а) из чата против страны %s: «Я тут ни при чём»", to.Name, from.Name))
}

func (e *Engine) isChatMember(aggressorID, memberID string) bool {
	return containsString(e.ChatMembers(aggressorID), memberID)
}
