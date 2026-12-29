package simulation

import (
	"errors"
	"fmt"
)

// «Власть и смута» (0.27): коррупция аппарата, смута и действия власти,
// направленные на их обуздание. Слой включается через EnsurePower.
const (
	PowerCorruptionBase  = 0.02
	PowerCorruptionWar   = 0.03
	PowerCorruptionHigh  = 0.02
	PowerCorruptionDrac  = 0.04
	PowerCorruptionDecay = 0.03
	PowerCorruptionClean = 0.03 // «Устав о чистоте власти»

	PowerPurgeCost    = 30.0
	PowerPurgeCd      = 30
	PowerPurgeDrop    = 22.0
	PowerSuppressCost = 25.0
	PowerSuppressCd   = 25
	PowerSuppressDrop = 18.0
	PowerAmnestyCost  = 20.0
	PowerAmnestyCd    = 25
	PowerAmnestyDrop  = 8.0
	PowerSpeechCost   = 15.0
	PowerSpeechCd     = 30
	PowerSpeechDrop   = 6.0
)

var turmoilStageTitles = []string{"Спокойствие", "Брожение", "Волнения", "Смута", "Революция"}

// TurmoilStageFor возвращает стадию смуты по шкале 0..100.
func TurmoilStageFor(t float64) int {
	switch {
	case t >= 100:
		return 4
	case t >= 75:
		return 3
	case t >= 50:
		return 2
	case t >= 25:
		return 1
	default:
		return 0
	}
}

// TurmoilStageTitle — название стадии смуты.
func TurmoilStageTitle(stage int) string {
	if stage < 0 {
		stage = 0
	}
	if stage >= len(turmoilStageTitles) {
		stage = len(turmoilStageTitles) - 1
	}
	return turmoilStageTitles[stage]
}

// CorruptionTitle — словесная оценка коррупции для интерфейса.
func CorruptionTitle(corruption float64) string {
	switch {
	case corruption < 15:
		return "Аппарат чист"
	case corruption < 35:
		return "Мелкие взятки"
	case corruption < 60:
		return "Коррупция"
	case corruption < 80:
		return "Повальная коррупция"
	default:
		return "Власть продана с молотка"
	}
}

// CorruptionTaxMultiplier — множитель налоговых сборов из-за коррупции.
func CorruptionTaxMultiplier(c *Country) float64 {
	if c == nil || !c.PowerReady {
		return 1
	}
	return 1 - clampFloat(c.Corruption, 0, 100)/250.0
}

// PowerActionTitle — название действия власти.
func PowerActionTitle(kind string) string {
	switch kind {
	case "purge":
		return "Чистка аппарата"
	case "suppress":
		return "Подавить смуту"
	case "amnesty":
		return "Амнистия и послабления"
	case "speech":
		return "Обращение к народу"
	case "dole", "concession", "trial", "siege":
		return CityActionTitle(kind)
	}
	return kind
}

// PowerActionCost — цена действия власти (казна, пшеница).
func PowerActionCost(kind string) (float64, float64) {
	switch kind {
	case "purge":
		return PowerPurgeCost, 0
	case "suppress":
		return PowerSuppressCost, 10
	case "amnesty":
		return PowerAmnestyCost, 0
	case "speech":
		return PowerSpeechCost, 0
	case "dole":
		return CityDoleCostTreasury, CityDoleCostWheat
	case "concession":
		return CityConcessionCost, 0
	case "trial":
		return CityTrialCost, 0
	case "siege":
		return 0, 0
	}
	return 0, 0
}

// PowerActionCooldownDays — кулдаун действия власти.
func PowerActionCooldownDays(kind string) int {
	switch kind {
	case "purge":
		return PowerPurgeCd
	case "suppress":
		return PowerSuppressCd
	case "amnesty":
		return PowerAmnestyCd
	case "speech":
		return PowerSpeechCd
	case "dole":
		return CityDoleCooldown
	case "concession":
		return CityConcessionCooldown
	case "trial":
		return CityTrialCooldown
	case "siege":
		return CitySiegeCooldown
	}
	return 0
}

// EnsurePower готовит слой «Власть и смута» (идемпотентно).
func (e *Engine) EnsurePower(c *Country) {
	if e == nil || c == nil {
		return
	}
	if c.PowerReady {
		if c.PowerCooldowns == nil {
			c.PowerCooldowns = map[string]int{}
		}
		if c.PowerActionsDone == nil {
			c.PowerActionsDone = map[string]int{}
		}
		return
	}
	c.PowerReady = true
	c.Corruption = 10 + float64(stableHash(c.ID, "power-corruption")%10)
	c.Turmoil = 5 + float64(stableHash(c.ID, "power-turmoil")%8)
	c.TurmoilStage = TurmoilStageFor(c.Turmoil)
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	if c.PowerActionsDone == nil {
		c.PowerActionsDone = map[string]int{}
	}
}

// EnsurePowers включает «Власть и смуту» для всех стран живой партии.
func (e *Engine) EnsurePowers() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsurePower(e.Countries[id])
	}
}

func (e *Engine) powerNews(c *Country, text string) {
	if c == nil || text == "" {
		return
	}
	e.addPlayersChronicle(text, c.ID)
	if c.ID == e.PlayerCountry || stableHash(c.ID, text, fmt.Sprintf("%d", e.Time))%4 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

func powerWarCount(e *Engine, c *Country) int {
	if e == nil || c == nil {
		return 0
	}
	n := 0
	for _, w := range e.Wars {
		if w != nil && (w.Attacker == c.ID || w.Defender == c.ID) {
			n++
		}
	}
	return n
}

func powerCooldown(c *Country, kind string) int {
	if c == nil || c.PowerCooldowns == nil {
		return 0
	}
	return c.PowerCooldowns[kind]
}

// CanPurgeCorruption проверяет «Чистку аппарата».
func (e *Engine) CanPurgeCorruption(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.PowerReady {
		e.EnsurePower(c)
	}
	if c.Corruption < 10 {
		return fmt.Errorf("аппарат и так почти чист (коррупция %.0f%%)", c.Corruption)
	}
	if cd := powerCooldown(c, "purge"); cd > 0 {
		return fmt.Errorf("чистка аппарата будет доступна через %d дн.", cd)
	}
	if c.Treasury+1e-9 < PowerPurgeCost {
		return fmt.Errorf("на чистку аппарата нужно %.0f казны", PowerPurgeCost)
	}
	return nil
}

// PurgeCorruption проводит чистку аппарата: коррупция и смута падают, элиты обижены.
func (e *Engine) PurgeCorruption(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanPurgeCorruption(c); err != nil {
		return err
	}
	c.Treasury -= PowerPurgeCost
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["purge"] = PowerPurgeCd
	c.Corruption = clampFloat(c.Corruption-PowerPurgeDrop, 0, 100)
	c.Turmoil = clampFloat(c.Turmoil-4, 0, 100)
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, map[string]float64{"nobility": -2, "burghers": -2, "workers": 1, "peasants": 1}, 1)
	}
	c.LaughPoints += 4
	if c.PowerActionsDone == nil {
		c.PowerActionsDone = map[string]int{}
	}
	c.PowerActionsDone["purge"]++
	text := fmt.Sprintf("Чистка аппарата в стране %s: коррупция −%.0f (теперь %.0f%%), смута −4, знать и горожане обижены, народ аплодирует. +4 смеха", c.Name, PowerPurgeDrop, c.Corruption)
	e.powerNews(c, text)
	return nil
}

// CanSuppressUnrest проверяет «Подавление смуты».
func (e *Engine) CanSuppressUnrest(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.PowerReady {
		e.EnsurePower(c)
	}
	if c.Turmoil < 20 {
		return fmt.Errorf("смута слишком мала для подавления (%.0f%% < 20%%)", c.Turmoil)
	}
	if cd := powerCooldown(c, "suppress"); cd > 0 {
		return fmt.Errorf("подавление смуты будет доступно через %d дн.", cd)
	}
	if c.Treasury+1e-9 < PowerSuppressCost || resourceQuantity(c, "wheat")+1e-9 < 10 {
		return errors.New("на подавление смуты нужно 25 казны и 10 пшеницы")
	}
	return nil
}

// SuppressUnrest подавляет смуту силой: порядок возвращается, низы ворчат.
func (e *Engine) SuppressUnrest(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanSuppressUnrest(c); err != nil {
		return err
	}
	c.Treasury -= PowerSuppressCost
	spendResource(c, "wheat", 10)
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["suppress"] = PowerSuppressCd
	c.Turmoil = clampFloat(c.Turmoil-PowerSuppressDrop, 0, 100)
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, map[string]float64{"workers": -3, "peasants": -3, "burghers": -1}, 1)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 2)
	}
	if c.PowerActionsDone == nil {
		c.PowerActionsDone = map[string]int{}
	}
	c.PowerActionsDone["suppress"]++
	text := fmt.Sprintf("Смута в стране %s подавлена: порядок восстановлен, смута −%.0f (теперь %.0f%%), рабочие и крестьяне ворчат, легитимность +2", c.Name, PowerSuppressDrop, c.Turmoil)
	e.powerNews(c, text)
	return nil
}

// CanGrantAmnesty проверяет «Амнистию и послабления».
func (e *Engine) CanGrantAmnesty(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.PowerReady {
		e.EnsurePower(c)
	}
	if c.Turmoil < 10 {
		return fmt.Errorf("смута слишком мала для амнистии (%.0f%% < 10%%)", c.Turmoil)
	}
	if cd := powerCooldown(c, "amnesty"); cd > 0 {
		return fmt.Errorf("амнистия будет доступна через %d дн.", cd)
	}
	if c.Treasury+1e-9 < PowerAmnestyCost {
		return fmt.Errorf("на амнистию нужно %.0f казны", PowerAmnestyCost)
	}
	return nil
}

// GrantAmnesty смягчает нравы: смута падает, народ доволен, знать ворчит.
func (e *Engine) GrantAmnesty(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanGrantAmnesty(c); err != nil {
		return err
	}
	c.Treasury -= PowerAmnestyCost
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["amnesty"] = PowerAmnestyCd
	c.Turmoil = clampFloat(c.Turmoil-PowerAmnestyDrop, 0, 100)
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, map[string]float64{"workers": 2, "peasants": 2, "burghers": 1, "nobility": -1}, 1)
	}
	c.LaughPoints += 4
	if c.PowerActionsDone == nil {
		c.PowerActionsDone = map[string]int{}
	}
	c.PowerActionsDone["amnesty"]++
	text := fmt.Sprintf("Амнистия и послабления в стране %s: смута −%.0f (теперь %.0f%%), рабочие и крестьяне довольны, знать ворчит. +4 смеха", c.Name, PowerAmnestyDrop, c.Turmoil)
	e.powerNews(c, text)
	return nil
}

// CanAddressNation проверяет «Обращение к народу».
func (e *Engine) CanAddressNation(c *Country) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	if !c.PowerReady {
		e.EnsurePower(c)
	}
	if c.Turmoil < 10 {
		return fmt.Errorf("смута слишком мала для обращения (%.0f%% < 10%%)", c.Turmoil)
	}
	if cd := powerCooldown(c, "speech"); cd > 0 {
		return fmt.Errorf("обращение будет доступно через %d дн.", cd)
	}
	if c.Treasury+1e-9 < PowerSpeechCost {
		return fmt.Errorf("на обращение нужно %.0f казны", PowerSpeechCost)
	}
	return nil
}

// AddressNation — речь правителя перед народом: легитимность и доверие растут.
func (e *Engine) AddressNation(countryID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanAddressNation(c); err != nil {
		return err
	}
	c.Treasury -= PowerSpeechCost
	if c.PowerCooldowns == nil {
		c.PowerCooldowns = map[string]int{}
	}
	c.PowerCooldowns["speech"] = PowerSpeechCd
	c.Turmoil = clampFloat(c.Turmoil-PowerSpeechDrop, 0, 100)
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, allEstatesShift(2), 1)
	}
	if c.DynastyReady {
		e.addLegitimacy(c, 3)
	}
	c.LaughPoints += 3
	if c.PowerActionsDone == nil {
		c.PowerActionsDone = map[string]int{}
	}
	c.PowerActionsDone["speech"]++
	text := fmt.Sprintf("Обращение к народу в стране %s: смута −%.0f (теперь %.0f%%), сословия +2, легитимность +3, +3 смеха. Толпа кричала «Ещё!», но свита уже увела правителя", c.Name, PowerSpeechDrop, c.Turmoil)
	e.powerNews(c, text)
	return nil
}

// PowerTurmoilTarget — к чему стремится смута при текущем состоянии страны.
func (e *Engine) PowerTurmoilTarget(c *Country) float64 {
	if e == nil || c == nil {
		return 0
	}
	mood := e.PublicMood(c)
	legit := 50.0
	if c.DynastyReady && c.Ruler != nil {
		legit = float64(c.LegitimacyValue())
	}
	target := (58-mood)*1.2 + (55-legit)*0.8 + (c.Corruption-20)*0.6
	target += float64(powerWarCount(e, c)) * 8
	switch NormalizeTaxRate(c.TaxRate) {
	case TaxDraconian:
		target += 14
	case TaxHigh:
		target += 6
	case TaxLow:
		target -= 4
	}
	if c.PlagueActive {
		target += 10
	}
	if len(c.Crises) > 0 {
		target += float64(len(c.Crises)) * 4
	}
	if lawActive(c, "law_police_state") {
		target -= 10
	}
	if lawActive(c, "law_press_censorship") {
		target -= 7
	}
	if lawActive(c, "law_charter_of_liberties") {
		target -= 6
	}
	// 0.37: мятежные города и «Смутное время» поднимают смуту.
	if e.Soften {
		target += e.CityRebelTurmoilAdd(c)
		if c.OverthrowDays > 0 {
			target += OverthrowTurmoilTargetAdd
		}
		// 0.37: после свержения новая власть 365 дней «наводит порядок»: цель
		// смуты ниже, и страна не проваливается в череду переворотов.
		if c.OverthrowCooldown > 0 {
			target -= OverthrowConsolidationDrop
		}
		if lawActive(c, "law_petition_right") {
			target -= 4
		}
	}
	return clampFloat(target, 0, 100)
}

// startOverthrowSmuta (0.37) включает «Смутное время» после свержения власти,
// если страна не переживает его прямо сейчас и не действует годичная
// передышка нового режима. Счётчик свержений растёт всегда.
func (e *Engine) startOverthrowSmuta(c *Country) bool {
	if c == nil {
		return false
	}
	c.Overthrows++
	c.LastOverthrowDay = e.Time
	if c.OverthrowDays > 0 || c.OverthrowCooldown > 0 {
		return false
	}
	c.OverthrowDays = OverthrowDaysDuration
	c.OverthrowCooldown = OverthrowConsolidationDays
	return true
}

func (e *Engine) triggerRevolution(c *Country) {
	if c == nil {
		return
	}
	c.Revolutions++
	c.LastRevolutionDay = e.Time
	c.Turmoil = 35
	c.TurmoilStage = TurmoilStageFor(c.Turmoil)
	c.Corruption = clampFloat(c.Corruption-15, 0, 100)
	c.Treasury *= 0.5
	c.LaughPoints += 25
	oldName := c.Government
	newGov := "republic"
	if oldName == "republic" {
		newGov = "monarchy"
	}
	c.Government = newGov
	govName := newGov
	if gov, ok := LookupGovernment(newGov); ok && gov.Name != "" {
		govName = gov.Name
	}
	if c.DynastyReady && c.Ruler != nil {
		c.Ruler.Legitimacy = 45
	}
	if len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, map[string]float64{"nobility": -3, "clergy": -2, "workers": 3, "peasants": 3, "burghers": 2}, 1)
	}
	text := fmt.Sprintf("РЕВОЛЮЦИЯ в стране %s! Старый порядок пал, новая форма правления — «%s», казна уполовинена, смута спала до 35, коррупция −15. +25 смеха", c.Name, govName)
	if e != nil && e.Soften {
		if e.startOverthrowSmuta(c) {
			text = fmt.Sprintf("СВЕРЖЕНИЕ ВЛАСТИ в стране %s! Старый порядок пал, новая форма правления — «%s», казна уполовинена, смута спала до 35, коррупция −15. Началось Смутное время (%d дн.): налоги −30%%, наука −25%%, торговля −20%%, армия −20%%. +25 смеха", c.Name, govName, OverthrowDaysDuration)
		}
	}
	e.powerNews(c, text)
	e.addWorldNews("Жёлтая газета: " + text)
}

// processPower — ежедневный тик «Власти и смуты».
func (e *Engine) processPower(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.PowerReady {
		return
	}
	if c.PowerCooldowns != nil {
		for k, v := range c.PowerCooldowns {
			if v <= 1 {
				delete(c.PowerCooldowns, k)
			} else {
				c.PowerCooldowns[k] = v - 1
			}
		}
	}
	// 0.37: «Смутное время» тает на день; когда оно заканчивается — власть окрепла.
	if e.Soften {
		if c.OverthrowCooldown > 0 {
			c.OverthrowCooldown--
		}
		if c.OverthrowDays > 0 {
			c.OverthrowDays--
			if c.OverthrowDays == 0 {
				c.SmutaSurvived++
				e.powerNews(c, fmt.Sprintf("Смутное время в стране %s закончилось: новая власть устояла, чиновники перестали прятать указы под сукно", c.Name))
			}
		}
	}
	// Коррупция: растёт от войн и высоких налогов, тает от «Устава о чистоте власти».
	delta := PowerCorruptionBase
	if powerWarCount(e, c) > 0 {
		delta += PowerCorruptionWar
	}
	switch NormalizeTaxRate(c.TaxRate) {
	case TaxDraconian:
		delta += PowerCorruptionDrac
	case TaxHigh:
		delta += PowerCorruptionHigh
	}
	if lawActive(c, "law_clean_hands") {
		delta -= PowerCorruptionClean
	}
	c.Corruption = clampFloat(c.Corruption+delta, 0, 100)

	// Смута плавно движется к цели, зависящей от довольства, легитимности, коррупции и войн.
	target := e.PowerTurmoilTarget(c)
	c.Turmoil = clampFloat(c.Turmoil+(target-c.Turmoil)*0.02, 0, 100)
	if c.Turmoil < 0.01 {
		c.Turmoil = 0
	}
	// 0.37: пока идёт «Смутное время» или действует передышка после свержения,
	// новая революция от смуты не вспыхивает (переворот возможен только через
	// восстание в столице или заговор).
	if c.Turmoil >= 99.5 && target >= 99.5 {
		if e.Soften && (c.OverthrowDays > 0 || c.OverthrowCooldown > 0) {
			c.Turmoil = 99
		} else {
			c.Turmoil = 100
			e.triggerRevolution(c)
			return
		}
	}
	// Объявления о смене стадии смуты.
	stage := TurmoilStageFor(c.Turmoil)
	if stage > c.TurmoilStage && stage <= 3 {
		c.TurmoilStage = stage
		text := fmt.Sprintf("В стране %s нарастает смута: «%s» (смута %.0f%%, коррупция %.0f%%)", c.Name, TurmoilStageTitle(stage), c.Turmoil, c.Corruption)
		e.powerNews(c, text)
	} else if stage < c.TurmoilStage {
		c.TurmoilStage = stage
	}

	// ИИ сам тушит пожары: подавляет смуту, чистит аппарат, милостиво правит.
	if c.ID != e.PlayerCountry && e.Time%5 == int(stableHash(c.ID, "power-ai")%5) {
		switch {
		case c.Turmoil >= 50 && e.CanSuppressUnrest(c) == nil:
			_ = e.SuppressUnrest(c.ID)
		case c.Turmoil >= 25 && e.CanGrantAmnesty(c) == nil && c.Treasury > 60:
			_ = e.GrantAmnesty(c.ID)
		case c.Corruption >= 45 && e.CanPurgeCorruption(c) == nil:
			_ = e.PurgeCorruption(c.ID)
		}
	}
}
