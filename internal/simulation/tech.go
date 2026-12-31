package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// formatPct округляет долю до сотых процента, чтобы 0.07 не печаталось
// как 7.000000000000001%.
func formatPct(v float64) string {
	return fmt.Sprintf("%+g", math.Round(v*100*100)/100)
}

var (
	techsOnce sync.Once
	techList  []gamedata.Tech
	techIndex map[string]gamedata.Tech
	techErr   error
)

func mustTechs() ([]gamedata.Tech, map[string]gamedata.Tech) {
	techsOnce.Do(func() {
		techList, techErr = gamedata.LoadTechs()
		if techErr != nil {
			return
		}
		techIndex = make(map[string]gamedata.Tech, len(techList))
		for _, tech := range techList {
			techIndex[tech.ID] = tech
		}
	})
	if techErr != nil {
		panic(fmt.Sprintf("simulation: invalid embedded tech data: %v", techErr))
	}
	return techList, techIndex
}

var (
	mutationsOnce sync.Once
	mutationList  []gamedata.Mutation
	mutationIndex map[string]gamedata.Mutation
	mutationsErr  error
)

// hybridMutationDefs — мутации-гибриды: появляются, когда у народа уже есть
// обе родительские мутации. Они не входят в JSON, а добавляются движком.
func hybridMutationDefs() []gamedata.Mutation {
	return []gamedata.Mutation{
		{
			ID: "hybrid_bone_bellows", Name: "Грудная клетка-кузница",
			Description: "Доменные лёгкие и кости из бетона сплавились в единый механизм: грудная клетка качает воздух, как кузнечные меха, а соседи слышат, как внутри что-то куют.",
			Chance:      0,
			Requires:    gamedata.MutationRequirements{Mutations: []string{"iron_lungs", "dense_bones"}},
			Modifiers:   gamedata.Modifiers{Production: map[string]float64{"iron": 0.1, "coal": 0.1}, ArmyMult: 0.05},
		},
		{
			ID: "hybrid_salt_wool", Name: "Рассольный свитер",
			Description: "Кожа-свитер и рассольная кровь дают необычный сплав: солёные нити не гниют, зато вязаные носки так и просятся под квас.",
			Chance:      0,
			Requires:    gamedata.MutationRequirements{Mutations: []string{"wool_skin", "salt_blood"}},
			Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wool": 0.12, "cloth": 0.1}, TradeMult: 0.05},
		},
		{
			ID: "hybrid_iron_hide", Name: "Шкура с прокатом",
			Description: "Роговые чешуйки пропитались железом: такую шкуру не пробить ни копьём, ни стрелой, ни лестными отзывами.",
			Chance:      0,
			Requires:    gamedata.MutationRequirements{Mutations: []string{"wool_skin", "iron_lungs"}},
			Modifiers:   gamedata.Modifiers{ArmyMult: 0.12, Production: map[string]float64{"iron": 0.08}},
		},
		{
			ID: "hybrid_stone_lungs", Name: "Богатырь из-под пресса",
			Description: "Кости из бетона и рассольная кровь дают богатырское сложение: и пахарь, и воин удаются на славу, а дверные проёмы пришлось расширить.",
			Chance:      0,
			Requires:    gamedata.MutationRequirements{Mutations: []string{"dense_bones", "salt_blood"}},
			Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wheat": 0.1, "iron": 0.1}, ArmyMult: 0.05},
		},
	}
}

func mustMutations() ([]gamedata.Mutation, map[string]gamedata.Mutation) {
	mutationsOnce.Do(func() {
		mutationList, mutationsErr = gamedata.LoadMutations()
		if mutationsErr != nil {
			return
		}
		mutationList = append(mutationList, hybridMutationDefs()...)
		mutationIndex = make(map[string]gamedata.Mutation, len(mutationList))
		for _, m := range mutationList {
			mutationIndex[m.ID] = m
		}
	})
	if mutationsErr != nil {
		panic(fmt.Sprintf("simulation: invalid embedded mutation data: %v", mutationsErr))
	}
	return mutationList, mutationIndex
}

// Technologies возвращает копию дерева технологий в порядке из данных.
func Technologies() []gamedata.Tech {
	list, _ := mustTechs()
	return append([]gamedata.Tech(nil), list...)
}

// LookupTech ищет технологию по ID.
func LookupTech(id string) (gamedata.Tech, bool) {
	_, index := mustTechs()
	tech, ok := index[id]
	return tech, ok
}

// Mutations возвращает копию реестра мутаций в порядке из данных.
func Mutations() []gamedata.Mutation {
	list, _ := mustMutations()
	return append([]gamedata.Mutation(nil), list...)
}

// LookupMutation ищет мутацию по ID.
func LookupMutation(id string) (gamedata.Mutation, bool) {
	_, index := mustMutations()
	mutation, ok := index[id]
	return mutation, ok
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// HasTech сообщает, изучена ли технология страной.
func (e *Engine) HasTech(countryID, techID string) bool {
	country, ok := e.Countries[countryID]
	if !ok {
		return false
	}
	return containsString(country.Techs, techID)
}

// HasMutation сообщает, найдена ли мутация у страны.
func (e *Engine) HasMutation(countryID, mutationID string) bool {
	country, ok := e.Countries[countryID]
	if !ok {
		return false
	}
	return containsString(country.Mutations, mutationID)
}

// TechRequirementsMet проверяет предпосылки технологии: изученные технологии
// и найденные мутации. Само наличие технологии не проверяется.
func TechRequirementsMet(c *Country, tech gamedata.Tech) bool {
	if c == nil {
		return false
	}
	for _, id := range tech.Requires {
		if !containsString(c.Techs, id) {
			return false
		}
	}
	for _, id := range tech.RequiresMutations {
		if !containsString(c.Mutations, id) {
			return false
		}
	}
	return true
}

// ResearchQueueMax — сколько технологий можно поставить в очередь после текущей.
const ResearchQueueMax = 8

// researchStartError проверяет, можно ли прямо сейчас начать изучение
// технологии (условия, эпоха, эпохальные стадии).
func (e *Engine) researchStartError(country *Country, tech gamedata.Tech) error {
	if containsString(country.Techs, tech.ID) {
		return errors.New("технология уже изучена")
	}
	if !TechRequirementsMet(country, tech) {
		return errors.New("не выполнены условия для изучения технологии")
	}
	if reason := e.stoneResearchBlocked(country, tech); reason != "" {
		return errors.New(reason)
	}
	if reason := e.bronzeResearchBlocked(country, tech); reason != "" {
		return errors.New(reason)
	}
	if reason := e.antiquityResearchBlocked(country, tech); reason != "" {
		return errors.New(reason)
	}
	if reason := e.medievalResearchBlocked(country, tech); reason != "" {
		return errors.New(reason)
	}
	if reason := e.earlyModernResearchBlocked(country, tech); reason != "" {
		return errors.New(reason)
	}
	return nil
}

// SetResearch выбирает технологию для исследования. При смене темы
// накопленные очки сбрасываются.
func (e *Engine) SetResearch(countryID, techID string) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	tech, ok := LookupTech(techID)
	if !ok {
		return fmt.Errorf("unknown technology %q", techID)
	}
	if err := e.researchStartError(country, tech); err != nil {
		return err
	}
	if country.Research != techID {
		country.Research = techID
		country.ResearchPoints = 0
	}
	// Если технология стояла в очереди, она теперь текущая — убираем дубль.
	e.removeFromResearchQueue(country, techID)
	// В живой партии первый ручной выбор игрока отключает стартовую
	// автоподсказку: дальше он сам ведёт науку (или включает автовыбор заново).
	if e.Soften && !e.GodMode && countryID == e.PlayerCountry {
		country.PlayerResearchManual = true
	}
	return nil
}

func (e *Engine) removeFromResearchQueue(c *Country, techID string) {
	if c == nil {
		return
	}
	for i, id := range c.ResearchQueue {
		if id == techID {
			c.ResearchQueue = append(c.ResearchQueue[:i], c.ResearchQueue[i+1:]...)
			break
		}
	}
	if len(c.ResearchQueue) == 0 {
		c.ResearchQueue = nil
	}
}

// QueueResearch (0.39) ставит технологию в очередь исследований. Если наука
// простаивает, технология сразу становится текущей. Требования к технологиям
// в очереди проверяются с учётом текущей и уже запланированных технологий.
func (e *Engine) QueueResearch(countryID, techID string) error {
	c, ok := e.Countries[countryID]
	if !ok || c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	tech, ok := LookupTech(techID)
	if !ok {
		return fmt.Errorf("unknown technology %q", techID)
	}
	if containsString(c.Techs, techID) {
		return errors.New("технология уже изучена")
	}
	if c.Research == techID {
		return errors.New("технология уже исследуется")
	}
	if containsString(c.ResearchQueue, techID) {
		return errors.New("технология уже в очереди")
	}
	if len(c.ResearchQueue) >= ResearchQueueMax {
		return fmt.Errorf("очередь исследований заполнена (не больше %d технологий)", ResearchQueueMax)
	}
	planned := map[string]bool{}
	if c.Research != "" {
		planned[c.Research] = true
	}
	for _, id := range c.ResearchQueue {
		planned[id] = true
	}
	for _, req := range tech.Requires {
		if containsString(c.Techs, req) || planned[req] {
			continue
		}
		name := req
		if rt, ok := LookupTech(req); ok {
			name = rt.Name
		}
		return fmt.Errorf("сначала изучите «%s» (или поставьте её в очередь раньше)", name)
	}
	for _, mid := range tech.RequiresMutations {
		if containsString(c.Mutations, mid) {
			continue
		}
		name := mid
		if m, ok := LookupMutation(mid); ok {
			name = m.Name
		}
		return fmt.Errorf("нужна мутация «%s»", name)
	}
	if c.Research == "" {
		// Наука простаивает — сразу начинаем изучать.
		if err := e.researchStartError(c, tech); err != nil {
			return err
		}
		c.Research = tech.ID
		c.ResearchPoints = 0
	} else {
		c.ResearchQueue = append(c.ResearchQueue, tech.ID)
	}
	if e.Soften && !e.GodMode && countryID == e.PlayerCountry {
		c.PlayerResearchManual = true
	}
	return nil
}

// UnqueueResearch убирает технологию из очереди исследований.
func (e *Engine) UnqueueResearch(countryID, techID string) error {
	c, ok := e.Countries[countryID]
	if !ok || c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	for i, id := range c.ResearchQueue {
		if id == techID {
			c.ResearchQueue = append(c.ResearchQueue[:i], c.ResearchQueue[i+1:]...)
			if len(c.ResearchQueue) == 0 {
				c.ResearchQueue = nil
			}
			return nil
		}
	}
	return errors.New("технологии нет в очереди исследований")
}

// startNextQueuedResearch запускает следующую технологию из очереди после
// завершения текущей; недоступные технологии пропускаются с записью в летопись.
func (e *Engine) startNextQueuedResearch(c *Country) {
	if c == nil {
		return
	}
	for len(c.ResearchQueue) > 0 && c.Research == "" {
		id := c.ResearchQueue[0]
		c.ResearchQueue = c.ResearchQueue[1:]
		if containsString(c.Techs, id) {
			continue
		}
		tech, ok := LookupTech(id)
		if !ok {
			continue
		}
		if err := e.researchStartError(c, tech); err != nil {
			e.addCountryChronicle(c, fmt.Sprintf("Технология «%s» пропущена в очереди исследований: %s", tech.Name, err.Error()))
			continue
		}
		c.Research = tech.ID
		c.ResearchPoints = 0
	}
	if len(c.ResearchQueue) == 0 {
		c.ResearchQueue = nil
	}
}

// CountryModifiers суммирует бонусы всех изученных технологий и найденных мутаций.
func (e *Engine) CountryModifiers(c *Country) gamedata.Modifiers {
	mods := gamedata.Modifiers{Production: make(map[string]float64)}
	if c == nil {
		return mods
	}
	add := func(m gamedata.Modifiers) {
		for key, value := range m.Production {
			mods.Production[key] += value
		}
		mods.ArmyMult += m.ArmyMult
		mods.ResearchMult += m.ResearchMult
		mods.TradeMult += m.TradeMult
	}
	for _, id := range c.Techs {
		if tech, ok := LookupTech(id); ok {
			add(tech.Modifiers)
		}
	}
	for _, id := range c.Mutations {
		if mutation, ok := LookupMutation(id); ok {
			add(mutation.Modifiers)
		}
	}
	// Причуда правителя.
	if c.Ruler != nil {
		if quirk, ok := LookupQuirk(c.Ruler.Quirk); ok {
			add(quirk.Modifiers)
		}
	}
	// Перенятые дары племён.
	for _, giftID := range c.TribeGifts {
		if gift, ok := LookupTribeGift(giftID); ok {
			add(gift.Modifiers)
		}
	}
	// Принятые законы (0.35: в живой партии эффекты усилены, см. LawModifiersFor).
	for _, lawID := range c.Laws {
		if law, ok := LookupLaw(lawID); ok {
			add(e.LawModifiersFor(c, law))
		}
	}
	// Национальные идеи.
	for _, ideaID := range c.Ideas {
		if idea, ok := LookupIdea(ideaID); ok {
			add(idea.Modifiers)
		}
	}
	// Великие люди.
	for _, gpMods := range e.greatPersonModifiers(c) {
		add(gpMods)
	}
	// Дипломатия: торговые партнёры и союзники.
	for _, partnerID := range c.TradePartners {
		if partner := e.Countries[partnerID]; partner != nil && !e.IsAtWar(c.ID, partnerID) {
			add(gamedata.Modifiers{TradeMult: 0.05})
		}
	}
	for _, allyID := range c.Allies {
		if ally := e.Countries[allyID]; ally != nil {
			add(gamedata.Modifiers{ArmyMult: 0.05, ResearchMult: 0.05})
		}
	}
	// Порты: каждый уровень порта даёт +3% к торговле.
	if e.World != nil {
		portBonus := 0.0
		for _, tile := range e.World.TilesByOwner(c.ID) {
			for _, buildingID := range tile.Buildings {
				if buildingID != "port" && !strings.HasPrefix(buildingID, "port_") {
					continue
				}
				if building, ok := LookupBuilding(buildingID); ok {
					level := building.Level
					if level < 1 {
						level = 1
					}
					portBonus += 0.03 * float64(level)
				}
			}
			// Построенные на гексах великие чудеса света.
			if tile.Wonder != "" {
				if wonder, ok := LookupWonder(tile.Wonder); ok {
					add(wonder.Mods)
				}
			}
		}
		if portBonus > 0 {
			add(gamedata.Modifiers{TradeMult: portBonus})
		}
	}
	// Активные веяния (мемы).
	for _, memeMods := range e.activeMemeModifiers(c.ID) {
		add(memeMods)
	}
	// Внедрённые безумные изобретения.
	for _, invID := range c.Inventions {
		if def, ok := LookupInvention(invID); ok {
			add(def.Mods)
		}
	}
	// Активный праздник.
	if c.Festival != "" && c.FestivalDays > 0 {
		if def, ok := LookupFestival(c.Festival); ok {
			add(def.Mods)
		}
	}
	// Назначенные придворные и их должности.
	for _, cm := range e.courtModifiers(c) {
		add(cm)
	}
	// Привезённые экспедициями диковины.
	for _, relicID := range c.Relics {
		if def, ok := LookupRelicDef(relicID); ok {
			add(def.Relic.Modifiers)
		}
	}
	// Династические браки.
	for _, mm := range e.royalMarriageModifiers(c) {
		add(mm)
	}
	// Действующие резолюции Великого конгресса.
	for _, cm := range e.congressModifiers() {
		add(cm)
	}
	// Уставы городов и городские здания сословий (0.9).
	for _, cm := range e.citySpecialtyModifiers(c) {
		add(cm)
	}
	for _, cm := range e.cityBuildingModifiers(c) {
		add(cm)
	}
	// Форма правления и выданные привилегии.
	if gov, ok := LookupGovernment(c.Government); ok {
		add(gov.Modifiers)
	}
	for _, privilegeID := range c.Privileges {
		if privilege, ok := LookupPrivilege(privilegeID); ok {
			add(privilege.Modifiers)
		}
	}
	// Народное довольство: высокое даёт бонус, низкое — штраф.
	if len(c.Estates) > 0 {
		mood := e.PublicMood(c)
		switch {
		case mood >= moodHighThreshold:
			for _, good := range Goods() {
				mods.Production[good.ID] += moodBonus
			}
			mods.ResearchMult += moodBonus
		case mood <= moodLowThreshold:
			for _, good := range Goods() {
				mods.Production[good.ID] -= moodPenalty
			}
			mods.ResearchMult -= moodPenalty
			mods.ArmyMult -= moodPenalty
		}
	}
	// 0.13: легитимность и регентство (только в живой партии с династией).
	if c.DynastyReady {
		switch leg := c.LegitimacyValue(); {
		case leg >= 75:
			add(gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03, ArmyMult: 0.03})
		case leg > 0 && leg < 35:
			add(gamedata.Modifiers{ResearchMult: -0.05, TradeMult: -0.05, ArmyMult: -0.05})
		}
		if c.Regency != nil {
			add(gamedata.Modifiers{ResearchMult: -0.03, TradeMult: -0.03, ArmyMult: -0.03})
		}
	}
	// 0.14: «Первый огонь» — тотем, трофеи, наскальные рисунки и стадии Каменного века.
	if c.StoneReady {
		if totem, ok := LookupStoneTotem(c.StoneTotem); ok {
			add(totem.Mods)
		}
		if n := len(c.StoneTrophies); n > 0 {
			add(gamedata.Modifiers{ArmyMult: 0.01 * float64(n)})
		}
		if n := len(c.StoneMurals); n > 0 {
			add(gamedata.Modifiers{ResearchMult: 0.005 * float64(n)})
		}
		if c.Era == EraStone {
			switch {
			case c.StoneStage >= 3:
				add(gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03, ArmyMult: 0.02})
			case c.StoneStage >= 2:
				add(gamedata.Modifiers{ResearchMult: 0.02, TradeMult: 0.01})
			case c.StoneStage >= 1:
				add(gamedata.Modifiers{ResearchMult: 0.01})
			}
		}
	}
	// 0.15: «Бронза и клинопись» — писец, таблички, колесницы и стадии Бронзы.
	if c.BronzeReady && c.Era >= EraBronze {
		if c.BronzeScribe != nil {
			add(bronzeScribeTrait(c.BronzeScribe.Trait).Mods)
		}
		for _, tid := range c.BronzeTablets {
			if def, ok := LookupBronzeTablet(tid); ok {
				add(def.Mods)
			}
		}
		if c.BronzeChariots > 0 {
			add(gamedata.Modifiers{ArmyMult: 0.04 * float64(c.BronzeChariots)})
		}
		if c.Era == EraBronze {
			switch {
			case c.BronzeStage >= 3:
				add(gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03, ArmyMult: 0.02})
			case c.BronzeStage >= 2:
				add(gamedata.Modifiers{ResearchMult: 0.02, TradeMult: 0.01})
			case c.BronzeStage >= 1:
				add(gamedata.Modifiers{ResearchMult: 0.01})
			}
		}
	}
	// 0.16: «Мрамор и форум» — философская школа, шедевры и стадии Античности.
	if c.AntiquityReady && c.Era >= EraAntiquity {
		if c.AntiquitySchool != "" {
			if s, ok := LookupAntiquitySchool(c.AntiquitySchool); ok {
				add(s.Mods)
			}
		}
		for _, mid := range c.AntiquityMonuments {
			if def, ok := LookupAntiquityMonument(mid); ok {
				add(def.Mods)
			}
		}
		if c.Era == EraAntiquity {
			switch {
			case c.AntiquityStage >= 3:
				add(gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03, ArmyMult: 0.02})
			case c.AntiquityStage >= 2:
				add(gamedata.Modifiers{ResearchMult: 0.02, TradeMult: 0.01})
			case c.AntiquityStage >= 1:
				add(gamedata.Modifiers{ResearchMult: 0.01})
			}
		}
	}
	// 0.24: «Крест, замок и чума» — путь короны, твердыни и стадии Средневековья.
	if c.MedievalReady && c.Era >= EraMedieval {
		if c.MedievalPath != "" {
			if p, ok := LookupMedievalPath(c.MedievalPath); ok {
				add(p.Mods)
			}
		}
		for _, kid := range c.MedievalKeeps {
			if def, ok := LookupMedievalKeep(kid); ok {
				add(def.Mods)
			}
		}
		if c.Era == EraMedieval {
			switch {
			case c.MedievalStage >= 3:
				add(gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03, ArmyMult: 0.02})
			case c.MedievalStage >= 2:
				add(gamedata.Modifiers{ResearchMult: 0.02, TradeMult: 0.01})
			case c.MedievalStage >= 1:
				add(gamedata.Modifiers{ResearchMult: 0.01})
			}
		}
	}
	// 0.26: «Порох и типографии» — путь развития, институты, стадии и стойкость к ереси.
	if c.EarlyModernReady && c.Era >= EraEarlyModern {
		if c.EarlyModernPath != "" {
			if p, ok := LookupEarlyModernPath(c.EarlyModernPath); ok {
				add(p.Mods)
			}
		}
		for _, iid := range c.EarlyModernInstitutions {
			if def, ok := LookupEarlyModernInstitution(iid); ok {
				add(def.Mods)
			}
		}
		if c.HeresyStance != "" {
			if s, ok := LookupHeresyStance(c.HeresyStance); ok {
				add(s.Mods)
			}
		}
		if c.Era == EraEarlyModern {
			switch {
			case c.EarlyModernStage >= 3:
				add(gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03, ArmyMult: 0.02})
			case c.EarlyModernStage >= 2:
				add(gamedata.Modifiers{ResearchMult: 0.02, TradeMult: 0.01})
			case c.EarlyModernStage >= 1:
				add(gamedata.Modifiers{ResearchMult: 0.01})
			}
		}
	}
	// 0.30: «Пар и сталь» — путь развития, предприятия, стадии и рабочее движение.
	if c.IndustrialReady && c.Era >= EraIndustrial {
		if c.IndustrialPath != "" {
			if p, ok := LookupIndustrialPath(c.IndustrialPath); ok {
				add(p.Mods)
			}
		}
		for _, eid := range c.IndustrialEnterprises {
			if def, ok := LookupIndustrialEnterprise(eid); ok {
				add(def.Mods)
			}
		}
		if c.LaborStance != "" {
			if s, ok := LookupIndustrialLaborStance(c.LaborStance); ok {
				add(s.Mods)
			}
		}
		if rails := c.IndustrialRailways; rails > 0 {
			if rails > IndustrialRailwayMaxTrade {
				rails = IndustrialRailwayMaxTrade
			}
			add(gamedata.Modifiers{TradeMult: IndustrialRailwayTradeBonus * float64(rails)})
		}
		switch {
		case c.IndustrialStage >= 3:
			add(gamedata.Modifiers{ResearchMult: 0.03, TradeMult: 0.03, ArmyMult: 0.02})
		case c.IndustrialStage >= 2:
			add(gamedata.Modifiers{ResearchMult: 0.02, TradeMult: 0.01})
		case c.IndustrialStage >= 1:
			add(gamedata.Modifiers{ResearchMult: 0.01})
		}
	}
	// 0.27: «Власть и смута» — коррупция и смута бьют по экономике и науке.
	if c.PowerReady {
		corr := clampFloat(c.Corruption, 0, 100) / 100.0
		add(gamedata.Modifiers{
			TradeMult:    -0.06 * corr,
			ResearchMult: -0.05 * corr,
		})
		if stage := TurmoilStageFor(c.Turmoil); stage >= 1 {
			k := float64(stage)
			add(gamedata.Modifiers{
				Production: map[string]float64{
					"wheat": -0.03 * k,
					"tools": -0.03 * k,
				},
				TradeMult:    -0.02 * k,
				ResearchMult: -0.02 * k,
				ArmyMult:     -0.01 * k,
			})
		}
	}
	// 0.31: «Век тревог» — экономический цикл, пакты с движениями, тревожность и санитария.
	if c.AnxietyReady && e.Anxiety != nil && e.Anxiety.Enabled {
		if phase, ok := LookupEconomyPhase(e.Anxiety.CyclePhase); ok {
			add(gamedata.Modifiers{TradeMult: phase.TradeMult, ResearchMult: phase.ResearchMult})
		}
		if c.MovementPact != "" {
			if pact, ok := LookupMovementPact(c.MovementPact); ok {
				add(pact.Mods)
			}
		}
		switch {
		case c.SocialAnxiety >= 75:
			add(gamedata.Modifiers{TradeMult: -0.04, ResearchMult: -0.04})
		case c.SocialAnxiety >= 50:
			add(gamedata.Modifiers{TradeMult: -0.02, ResearchMult: -0.02})
		}
		if c.Sanitation >= 75 {
			add(gamedata.Modifiers{ResearchMult: 0.01, TradeMult: 0.01})
		}
	}
	// 0.32: «Мировая арена» — сферы влияния и нервы перед большой войной.
	if c.ArenaReady && e.Arena != nil && e.Arena.Enabled {
		if c.ArenaSpheres > 0 {
			spheres := c.ArenaSpheres
			if spheres > ArenaClaimMaxPerCountry {
				spheres = ArenaClaimMaxPerCountry
			}
			add(gamedata.Modifiers{
				TradeMult:    0.03 * float64(spheres),
				ResearchMult: 0.01 * float64(spheres),
			})
		}
		switch {
		case e.Arena.Tension >= 75:
			add(gamedata.Modifiers{TradeMult: -0.02, ResearchMult: -0.02})
		case e.Arena.Tension <= 20:
			add(gamedata.Modifiers{TradeMult: 0.01})
		}
	}
	// 0.35: «эпохи — источник силы». Каждая пройденная стадия эпохи даёт
	// стране постоянный бонус к науке, торговле и армии. Только в живой
	// партии (Soften): в точных тестах движка поведение прежнее.
	if e.Soften {
		if stages := eraStagesDone(c); stages > 0 {
			k := float64(stages)
			add(gamedata.Modifiers{ResearchMult: 0.015 * k, TradeMult: 0.015 * k, ArmyMult: 0.008 * k})
		}
		// 0.37: «Смутное время» после свержения власти и мятежные города.
		if c.OverthrowDays > 0 {
			add(gamedata.Modifiers{TradeMult: -OverthrowTradePen, ResearchMult: -OverthrowResearchPen, ArmyMult: -OverthrowArmyPen})
		}
		if pen := e.CityRebelTradePenalty(c); pen > 0 {
			add(gamedata.Modifiers{TradeMult: -pen})
		}
	}
	return mods
}

// productionMultiplier — множитель добычи товара с учётом технологий и мутаций.
func (e *Engine) productionMultiplier(c *Country, good string) float64 {
	return 1 + e.CountryModifiers(c).Production[good]
}

// ResearchPerTick — сколько очков исследования страна получает за тик:
// 1 + население/2000, умноженное на бонусы технологий и мутаций.
func (e *Engine) ResearchPerTick(c *Country) float64 {
	if c == nil {
		return 0
	}
	base := 1 + float64(c.Population)/2000
	return base * (1 + e.CountryModifiers(c).ResearchMult)
}

// processResearch начисляет очки и завершает текущее исследование.
func (e *Engine) processResearch(c *Country) {
	if c.Research == "" {
		return
	}
	tech, ok := LookupTech(c.Research)
	if !ok {
		c.Research = ""
		c.ResearchPoints = 0
		return
	}
	points := e.ResearchPerTick(c)
	if c.WarWeariness > 0 {
		points *= wearinessMult(c) // на кухнях бурчат — наука идёт медленнее
	}
	if rate := e.Rules.Normalized().ResearchRate; rate != RateNormal {
		points *= float64(rate) / float64(RateNormal) // нравы мира: темп науки
	}
	// 0.19: множитель «сообразительности» ИИ по сложности. На спокойных нравах
	// ИИ думает медленнее (даже с учётом общей скорости науки), на высокой —
	// быстрее игрока; игроку множитель не применяется.
	if e.Soften && c.ID != e.PlayerCountry {
		points *= e.aiProfile().ResearchFactor
	}
	c.ResearchPoints += points
	if c.ResearchPoints+1e-9 < tech.Cost {
		return
	}
	c.Techs = append(c.Techs, tech.ID)
	c.Research = ""
	c.ResearchPoints = 0
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s изучена технология «%s»", c.Name, tech.Name))

	if tech.SetsEra != "" {
		if era, ok := ParseEra(tech.SetsEra); ok && era > c.Era {
			c.Era = era
			e.addCountryChronicle(c, fmt.Sprintf("Страна %s вступила в новую эпоху: %s", c.Name, era.String()))
			e.onEraAdvanced(c, era)
		}
	}
	// 0.39: если у страны есть очередь исследований, сразу берём следующую.
	e.startNextQueuedResearch(c)
}

// countBuildings считает постройки указанного типа по всем гексам страны.
// buildingCountsAs — считается ли постройка id той же самой, что и want:
// улучшенная Угольная копь II — всё ещё угольная копь (иначе условия мутаций
// и бонусы «за постройку» ломались после улучшения).
func buildingCountsAs(id, want string) bool {
	if id == want {
		return true
	}
	cur, ok := LookupBuilding(want)
	for ok && cur.UpgradeTo != "" {
		if cur.UpgradeTo == id {
			return true
		}
		cur, ok = LookupBuilding(cur.UpgradeTo)
	}
	return false
}

func (e *Engine) countBuildings(countryID, buildingID string) int {
	if e.World == nil {
		return 0
	}
	count := 0
	for _, tile := range e.World.TilesByOwner(countryID) {
		for _, id := range tile.Buildings {
			if buildingCountsAs(id, buildingID) {
				count++
			}
		}
	}
	return count
}

// MutationConditionsMet проверяет, выполнены ли условия для проявления мутации.
func (e *Engine) MutationConditionsMet(c *Country, m gamedata.Mutation) bool {
	if c == nil {
		return false
	}
	req := m.Requires
	for _, id := range req.Techs {
		if !containsString(c.Techs, id) {
			return false
		}
	}
	for _, id := range req.Mutations {
		if !containsString(c.Mutations, id) {
			return false
		}
	}
	for _, id := range req.Buildings {
		if e.countBuildings(c.ID, id) == 0 {
			return false
		}
	}
	// 0.35: «Доменные лёгкие» — ключ к «Паровому двигателю» и последней эпохе.
	// В живой партии (Soften) они открываются, как только изучена Бронзовая
	// обработка и построена Угольная копь: города съедают весь уголь, и запас
	// в 50 мог не набраться за всю партию — тогда до Индустриальной эры было
	// не добраться. Технология и постройка уже проверены выше.
	if e.Soften && m.ID == "iron_lungs" {
		return true
	}
	for key, amount := range req.Resources {
		if resourceQuantity(c, key)+1e-9 < amount {
			return false
		}
	}
	if req.MinPopulation > 0 && c.Population < req.MinPopulation {
		return false
	}
	if req.Era != "" {
		era, ok := ParseEra(req.Era)
		if !ok || c.Era < era {
			return false
		}
	}
	return true
}

// isHybridMutation — гибрид из двух мутаций (не выдаётся случайным броском).
func isHybridMutation(m gamedata.Mutation) bool {
	req := m.Requires
	return len(req.Mutations) > 0 && len(req.Techs) == 0 && len(req.Buildings) == 0 &&
		len(req.Resources) == 0 && req.MinPopulation == 0 && req.Era == ""
}

// processMutations бросает ещё не найденные мутации, чьи условия выполнены,
// и составляет гибридные мутации из уже найденных.
func (e *Engine) processMutations(c *Country) {
	for _, mutation := range Mutations() {
		if isHybridMutation(mutation) {
			continue // гибриды обрабатываются ниже
		}
		if containsString(c.Mutations, mutation.ID) {
			continue
		}
		if !e.MutationConditionsMet(c, mutation) {
			continue
		}
		chance := mutation.Chance
		// 0.35: «Доменные лёгкие» — ключ к «Паровому двигателю» и последней
		// эпохе, поэтому в живой партии (Soften) они открываются гарантированно,
		// как только выполнены условия: раньше 8%-й бросок мог не сработать
		// всю партию, и до Индустриальной эры было не добраться.
		if e.Soften && mutation.ID == "iron_lungs" {
			chance = 100
		}
		if e.randIntn(100) < chance {
			c.Mutations = append(c.Mutations, mutation.ID)
			c.LaughPoints += 5
			e.addCountryChronicle(c, fmt.Sprintf("В стране %s проявилась мутация «%s»", c.Name, mutation.Name))
		}
	}

	// Гибридные мутации: нужны обе родительские.
	for _, hybrid := range hybridMutationDefs() {
		if containsString(c.Mutations, hybrid.ID) {
			continue
		}
		allPresent := true
		for _, parent := range hybrid.Requires.Mutations {
			if !containsString(c.Mutations, parent) {
				allPresent = false
				break
			}
		}
		if !allPresent {
			continue
		}
		c.Mutations = append(c.Mutations, hybrid.ID)
		c.LaughPoints += 10
		e.addCountryChronicle(c, fmt.Sprintf("В стране %s проявилась гибридная мутация «%s»", c.Name, hybrid.Name))
	}
}

// AvailableTechs возвращает технологии, доступные стране для исследования:
// ещё не изученные и с выполненными предпосылками (технологии и мутации).
func (e *Engine) AvailableTechs(countryID string) []gamedata.Tech {
	country, ok := e.Countries[countryID]
	if !ok {
		return nil
	}
	var result []gamedata.Tech
	for _, tech := range Technologies() {
		if containsString(country.Techs, tech.ID) {
			continue
		}
		if !TechRequirementsMet(country, tech) {
			continue
		}
		if e.stoneResearchBlocked(country, tech) != "" {
			continue
		}
		if e.bronzeResearchBlocked(country, tech) != "" {
			continue
		}
		if e.antiquityResearchBlocked(country, tech) != "" {
			continue
		}
		if e.medievalResearchBlocked(country, tech) != "" {
			continue
		}
		if e.earlyModernResearchBlocked(country, tech) != "" {
			continue
		}
		result = append(result, tech)
	}
	return result
}

// Обратные связи дерева (кто открывается после технологии / мутации) строятся
// один раз: раньше каждый узел интерфейса науки перебирал и копировал всё
// дерево, и экран науки съедал заметную часть времени ИИ-ученика.
var (
	techReverseOnce sync.Once
	techLeadsToMap  map[string][]string
	mutNeedsTechMap map[string][]string
	techNeedsMutMap map[string][]string
)

func buildTechReverseIndex() {
	list, _ := mustTechs()
	mutList, _ := mustMutations()
	techLeadsToMap = make(map[string][]string)
	mutNeedsTechMap = make(map[string][]string)
	techNeedsMutMap = make(map[string][]string)
	for _, tech := range list {
		for _, req := range tech.Requires {
			techLeadsToMap[req] = append(techLeadsToMap[req], tech.ID)
		}
		for _, mut := range tech.RequiresMutations {
			techNeedsMutMap[mut] = append(techNeedsMutMap[mut], tech.ID)
		}
	}
	for _, m := range mutList {
		for _, req := range m.Requires.Techs {
			mutNeedsTechMap[req] = append(mutNeedsTechMap[req], m.ID)
		}
	}
}

// TechLeadsTo возвращает ID технологий, для которых эта технология —
// прямая предпосылка (что она открывает дальше).
func TechLeadsTo(techID string) []string {
	techReverseOnce.Do(buildTechReverseIndex)
	return append([]string(nil), techLeadsToMap[techID]...)
}

// MutationsRequiringTech возвращает ID мутаций, в условиях которых есть технология.
func MutationsRequiringTech(techID string) []string {
	techReverseOnce.Do(buildTechReverseIndex)
	return append([]string(nil), mutNeedsTechMap[techID]...)
}

// TechsUnlockedByMutation возвращает ID технологий, которым нужна эта мутация.
func TechsUnlockedByMutation(mutationID string) []string {
	techReverseOnce.Do(buildTechReverseIndex)
	return append([]string(nil), techNeedsMutMap[mutationID]...)
}

// DescribeModifiers — человекочитаемое описание бонусов.
func DescribeModifiers(m gamedata.Modifiers) string {
	var parts []string

	if len(m.Production) > 0 {
		seen := map[string]bool{}
		var items []string
		add := func(key string) {
			if seen[key] {
				return
			}
			seen[key] = true
			if value, ok := m.Production[key]; ok && value != 0 {
				items = append(items, fmt.Sprintf("%s %s%%", ResourceTitle(key), formatPct(value)))
			}
		}
		for _, key := range ResourceKeys() {
			add(key)
		}
		var rest []string
		for key := range m.Production {
			if !seen[key] {
				rest = append(rest, key)
			}
		}
		sort.Strings(rest)
		for _, key := range rest {
			add(key)
		}
		if len(items) > 0 {
			parts = append(parts, "Производство: "+strings.Join(items, ", "))
		}
	}
	if m.ResearchMult != 0 {
		parts = append(parts, fmt.Sprintf("Наука %s%%", formatPct(m.ResearchMult)))
	}
	if m.ArmyMult != 0 {
		parts = append(parts, fmt.Sprintf("Войско %s%%", formatPct(m.ArmyMult)))
	}
	if m.TradeMult != 0 {
		parts = append(parts, fmt.Sprintf("Торговля %s%%", formatPct(m.TradeMult)))
	}
	return strings.Join(parts, " · ")
}

// DescribeMutationConditions — человекочитаемые условия проявления мутации.
func DescribeMutationConditions(m gamedata.Mutation) string {
	req := m.Requires
	var parts []string

	for _, id := range req.Techs {
		name := id
		if tech, ok := LookupTech(id); ok {
			name = tech.Name
		}
		parts = append(parts, "технология «"+name+"»")
	}
	for _, id := range req.Mutations {
		name := id
		if other, ok := LookupMutation(id); ok {
			name = other.Name
		}
		parts = append(parts, "мутация «"+name+"»")
	}
	for _, id := range req.Buildings {
		name := id
		if building, ok := LookupBuilding(id); ok {
			name = building.Name
		}
		parts = append(parts, "постройка «"+name+"»")
	}
	if len(req.Resources) > 0 {
		seen := map[string]bool{}
		var resParts []string
		for _, key := range ResourceKeys() {
			if amount, ok := req.Resources[key]; ok {
				seen[key] = true
				resParts = append(resParts, fmt.Sprintf("%s ≥ %g", ResourceTitle(key), amount))
			}
		}
		var rest []string
		for key := range req.Resources {
			if !seen[key] {
				rest = append(rest, key)
			}
		}
		sort.Strings(rest)
		for _, key := range rest {
			resParts = append(resParts, fmt.Sprintf("%s ≥ %g", ResourceTitle(key), req.Resources[key]))
		}
		parts = append(parts, strings.Join(resParts, ", "))
	}
	if req.MinPopulation > 0 {
		parts = append(parts, fmt.Sprintf("население ≥ %d", req.MinPopulation))
	}
	if req.Era != "" {
		if era, ok := ParseEra(req.Era); ok {
			parts = append(parts, "эпоха «"+era.String()+"»")
		}
	}
	if len(parts) == 0 {
		return "всегда"
	}
	return strings.Join(parts, ", ")
}
