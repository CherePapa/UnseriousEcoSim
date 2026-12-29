package simulation

import (
	"errors"
	"fmt"
	"math"
)

// «Племена и союзы» (0.21): поручения племён, клятвы дружбы, Великие племена,
// медленный рост, набеги враждебных племён и дары союзников.
const (
	GreatTribePopulation    = 25000 // с этого населения племя считается Великим
	TribeQuestMaxTier       = 3     // сколько поручений можно выполнить с одним племенем
	TribePledgeJoinAttitude = 50    // союзному племени достаточно отношения 50 для присоединения
	tribeLifeInterval       = 30    // раз в сколько дней растут племена и шлют дары союзники
	tribeRaidDayOffset      = 15    // набеги — в середине месяца, чтобы не сливаться с ростом
	tribeRaidAttitudeLimit  = -15   // набегают только на тех, кого уже сильно обидели
)

// IsGreatTribe сообщает, является ли племя Великим (0.21).
func IsGreatTribe(t *Tribe) bool {
	return t != nil && t.Population >= GreatTribePopulation
}

// TribePledged сообщает, присягало ли племя стране (клятва дружбы, 0.21).
func TribePledged(t *Tribe, countryID string) bool {
	return t != nil && containsString(t.Pledged, countryID)
}

// TribeQuestDef — очередное поручение племени стране (0.21).
type TribeQuestDef struct {
	ID             string  `json:"id"`
	Tier           int     `json:"tier"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	Kind           string  `json:"kind"` // deliver | trial
	Resource       string  `json:"resource,omitempty"`
	Amount         float64 `json:"amount,omitempty"`
	NeedRatio      float64 `json:"needRatio,omitempty"`
	NeedArmy       float64 `json:"needArmy,omitempty"`
	RewardAttitude int     `json:"rewardAttitude"`
	RewardLaugh    int     `json:"rewardLaugh"`
	RewardTreasury float64 `json:"rewardTreasury,omitempty"`
	RewardPoints   int     `json:"rewardPoints,omitempty"`
	Final          bool    `json:"final,omitempty"`
}

// buildTribeQuest собирает поручение по характеру племени и номеру ступени.
func (e *Engine) buildTribeQuest(c *Country, tile *Tile, tribe *Tribe, tier int) (TribeQuestDef, bool) {
	if c == nil || tile == nil || tribe == nil || tier < 0 || tier >= TribeQuestMaxTier {
		return TribeQuestDef{}, false
	}
	def := TribeQuestDef{Tier: tier + 1, Final: tier == TribeQuestMaxTier-1}
	pop := float64(tribe.Population)

	switch tribe.Trait {
	case "warlike", "proud":
		def.Kind = "trial"
		def.NeedRatio = []float64{0.6, 0.8, 1.0}[tier]
		def.NeedArmy = math.Ceil(e.TribePowerFor(c.ID, tribe, tile.Terrain) * def.NeedRatio)
		def.ID = fmt.Sprintf("trial_%d", tier+1)
		def.Title = []string{"Испытание вождя", "Спор силачей", "Клятва у костра"}[tier]
		def.Description = []string{
			"Вождь смотрит на ваших воинов с сомнением: докажите, что ополчение не разбежится от одного вида его дубины.",
			"Силачи племени вызывают вашу дружину на честный поединок — без кровопролития, но с громким хохотом.",
			"Вождь готов назвать вас братом по оружию, если ваше войско не уступает силе племени. Слабых у костра не держат.",
		}[tier]
		def.RewardAttitude = []int{14, 20, 28}[tier]
		def.RewardLaugh = []int{6, 10, 15}[tier]
		def.RewardPoints = []int{3, 5, 8}[tier]
	default:
		def.Kind = "deliver"
		var resource string
		var amounts [3]float64
		var titles, descs [3]string
		var att, laugh, pts [3]int
		var treasury [3]float64

		switch tribe.Trait {
		case "traders":
			resource = "pottery"
			amounts = [3]float64{6 + pop/4000, 12 + pop/2500, 20 + pop/1500}
			titles = [3]string{"Посуда для ярмарки", "Купеческий заказ", "Горшок дружбы"}
			descs = [3]string{
				"К ярмарке не хватает посуды: привезите горшки, и племя отблагодарит звонкой монетой.",
				"Купеческий заказ: племя берётся продать вашу посуду соседям, если вы её доставите.",
				"Горшок дружбы — не метафора: племя хочет обменяться с вами посудой и клятвой навек.",
			}
			att = [3]int{13, 19, 26}
			laugh = [3]int{5, 8, 12}
			treasury = [3]float64{30, 60, 100}
			pts = [3]int{3, 5, 8}
		case "craftsmen":
			resource = "tools"
			amounts = [3]float64{3 + pop/6000, 6 + pop/4000, 10 + pop/2500}
			titles = [3]string{"Инструменты для мастеров", "Кузница на колёсах", "Набор Большого Гуся"}
			descs = [3]string{
				"Мастерам нужны инструменты: без них даже ложки выходят кривыми.",
				"Кузница на колёсах: племя обещает научить вас паре хитростей за хороший набор инструментов.",
				"Набор Большого Гуся: лучшие инструменты — в обмен на верную дружбу и место у костра.",
			}
			att = [3]int{14, 20, 27}
			laugh = [3]int{5, 8, 12}
			treasury = [3]float64{20, 40, 70}
			pts = [3]int{3, 5, 8}
		case "nomads":
			resource = "wool"
			amounts = [3]float64{12 + pop/2500, 24 + pop/1500, 40 + pop/1000}
			titles = [3]string{"Тёплые кошмы", "Шерстяной караван", "Овечья дипломатия"}
			descs = [3]string{
				"Ночи холодные, а кошмы старые: племя просит шерсти на тёплые подстилки.",
				"Шерстяной караван: племя хочет удивить соседей добротной шерстью и поделиться с вами.",
				"Овечья дипломатия: тёплые одеяла и крепкая дружба — что ещё нужно в степи?",
			}
			att = [3]int{12, 18, 25}
			laugh = [3]int{5, 8, 12}
			treasury = [3]float64{15, 30, 50}
			pts = [3]int{3, 5, 8}
		default: // мирные, земледельцы и все остальные
			resource = "wheat"
			amounts = [3]float64{30 + pop/600, 60 + pop/350, 100 + pop/250}
			titles = [3]string{"Хлебный оброк", "Пир на всё племя", "Амбар дружбы"}
			descs = [3]string{
				"Племя просит зерна к общему котлу: урожай был скудным, а гостей много.",
				"К празднику урожая нужно больше муки — племя обещает вспомнить вас добрым словом (и не только словом).",
				"Амбар дружбы: племя хочет засыпать зерно на зиму и предлагает скрепить союз навеки.",
			}
			att = [3]int{12, 18, 25}
			laugh = [3]int{5, 8, 12}
			treasury = [3]float64{15, 30, 50}
			pts = [3]int{3, 5, 8}
		}

		def.ID = fmt.Sprintf("%s_%d", resource, tier+1)
		def.Resource = resource
		def.Amount = math.Round(amounts[tier]*10) / 10
		if def.Amount < 1 {
			def.Amount = 1
		}
		def.Title = titles[tier]
		def.Description = descs[tier]
		def.RewardAttitude = att[tier]
		def.RewardLaugh = laugh[tier]
		def.RewardTreasury = treasury[tier]
		def.RewardPoints = pts[tier]
	}

	if IsGreatTribe(tribe) {
		def.RewardAttitude += 4 * (tier + 1)
		def.RewardLaugh += 2 * (tier + 1)
		if def.RewardTreasury > 0 {
			def.RewardTreasury = math.Round(def.RewardTreasury*1.5*10) / 10
		}
		def.RewardPoints += tier + 1
		def.Description += " Великое племя ценит дружбу щедрее."
	}
	return def, true
}

// TribeQuestFor возвращает текущее доступное поручение племени стране.
// Если племя обижено или все три поручения выполнены — возвращает ошибку.
func (e *Engine) TribeQuestFor(countryID string, q, r int) (TribeQuestDef, error) {
	c, tile, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return TribeQuestDef{}, err
	}
	tier := 0
	if tribe.QuestDone != nil {
		tier = tribe.QuestDone[countryID]
	}
	if tier >= TribeQuestMaxTier {
		return TribeQuestDef{}, errors.New("племя уже считает вас лучшими друзьями")
	}
	if attitudeTo(tribe, countryID) < -10 {
		return TribeQuestDef{}, errors.New("племя обижено: сначала поднимите отношение до −10 подарками или обрядом")
	}
	def, ok := e.buildTribeQuest(c, tile, tribe, tier)
	if !ok {
		return TribeQuestDef{}, errors.New("поручений больше нет")
	}
	return def, nil
}

// CanCompleteTribeQuest проверяет, можно ли сейчас выполнить текущее поручение.
func (e *Engine) CanCompleteTribeQuest(countryID string, q, r int) (TribeQuestDef, error) {
	def, err := e.TribeQuestFor(countryID, q, r)
	if err != nil {
		return def, err
	}
	c, _, _, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return def, err
	}
	if def.Kind == "trial" {
		army := e.ArmyStrength(countryID)
		if army+1e-9 < def.NeedArmy {
			return def, fmt.Errorf("нужно ополчение не меньше %d (сейчас %d)", int(math.Ceil(def.NeedArmy)), int(army))
		}
		return def, nil
	}
	have := resourceQuantity(c, def.Resource)
	if have+1e-9 < def.Amount {
		return def, fmt.Errorf("нужно %s: %d (на складе %d)", ResourceTitle(def.Resource), int(math.Ceil(def.Amount)), int(have))
	}
	return def, nil
}

// CompleteTribeQuest выполняет поручение племени: ресурсы (или испытание силы)
// обмениваются на отношение, смех, казну и очки древности. На третьей ступени
// племя присягает стране, делится обычаем и начинает слать дары.
func (e *Engine) CompleteTribeQuest(countryID string, q, r int) (TribeQuestDef, error) {
	def, err := e.CanCompleteTribeQuest(countryID, q, r)
	if err != nil {
		return def, err
	}
	c, _, tribe, err := e.tribeContext(countryID, q, r)
	if err != nil {
		return def, err
	}
	if def.Kind == "deliver" {
		spendResource(c, def.Resource, def.Amount)
	}
	c.TribeQuestsDone++
	if tribe.QuestDone == nil {
		tribe.QuestDone = make(map[string]int)
	}
	tribe.QuestDone[countryID] = def.Tier

	if tribe.Attitude == nil {
		tribe.Attitude = make(map[string]int)
	}
	next := clampRange(attitudeTo(tribe, countryID)+def.RewardAttitude, MinAttitude, MaxAttitude)
	tribe.Attitude[countryID] = next
	c.LaughPoints += float64(def.RewardLaugh)
	if def.RewardTreasury > 0 {
		c.Treasury += def.RewardTreasury
	}
	if def.RewardPoints > 0 {
		c.StonePoints += def.RewardPoints
	}

	text := fmt.Sprintf("Страна %s выполнила поручение племени «%s»: «%s». Отношение +%d", c.Name, tribe.Name, def.Title, def.RewardAttitude)
	if def.Final {
		if e.pledgeTribe(c, tribe) {
			e.acquireTribeGift(c, tribe)
			c.LaughPoints += 6
			giftTitle := tribe.Gift
			if gift, ok := LookupTribeGift(tribe.Gift); ok {
				giftTitle = gift.Title
			}
			text += fmt.Sprintf(". Племя присягнуло стране: клятва дружбы, обычай «%s» и дары каждые %d дней!", giftTitle, tribeLifeInterval)
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: племя «%s» присягнуло стране %s", tribe.Name, c.Name))
		}
	}
	e.addCountryChronicle(c, text)
	return def, nil
}

// pledgeTribe заключает клятву дружбы: племя становится союзником страны.
func (e *Engine) pledgeTribe(c *Country, tribe *Tribe) bool {
	if c == nil || tribe == nil || containsString(tribe.Pledged, c.ID) {
		return false
	}
	tribe.Pledged = append(tribe.Pledged, c.ID)
	c.TribePledges++
	if IsGreatTribe(tribe) {
		c.TribeGreatPledges++
	}
	if tribe.Trade == nil {
		tribe.Trade = make(map[string]bool)
	}
	tribe.Trade[c.ID] = true
	if attitudeTo(tribe, c.ID) < 80 {
		if tribe.Attitude == nil {
			tribe.Attitude = make(map[string]int)
		}
		tribe.Attitude[c.ID] = 80
	}
	return true
}

// breakTribePledge разрывает клятву страны с племенем (например, если страна
// первой напала на союзника).
func (e *Engine) breakTribePledge(c *Country, tribe *Tribe) {
	if c == nil || tribe == nil || !containsString(tribe.Pledged, c.ID) {
		return
	}
	tribe.Pledged = removeString(tribe.Pledged, c.ID)
	if c.TribePledges > 0 {
		c.TribePledges--
	}
	if IsGreatTribe(tribe) && c.TribeGreatPledges > 0 {
		c.TribeGreatPledges--
	}
}

// releaseTribePledges снимает все клятвы с племени (его присоединили или
// уничтожили как независимую силу) и возвращает кредиты странам.
func (e *Engine) releaseTribePledges(tribe *Tribe) {
	if tribe == nil || len(tribe.Pledged) == 0 {
		return
	}
	great := IsGreatTribe(tribe)
	for _, cid := range tribe.Pledged {
		c := e.Countries[cid]
		if c == nil {
			continue
		}
		if c.TribePledges > 0 {
			c.TribePledges--
		}
		if great && c.TribeGreatPledges > 0 {
			c.TribeGreatPledges--
		}
	}
	tribe.Pledged = nil
}

// processTribes — ежедневный (по расписанию) тик жизни племён (0.21):
// рост, дары союзников и набеги враждебных племён. Работает только в живой
// партии (Soften), чтобы старые точные тесты движка оставались прежними.
func (e *Engine) processTribes() {
	if e.World == nil || !e.Soften || e.Time <= 0 {
		return
	}
	if e.Time%tribeLifeInterval == 0 {
		e.growTribes()
		e.sendPledgeGifts()
	}
	if e.Time%tribeLifeInterval == tribeRaidDayOffset {
		e.tribeRaids()
	}
}

// growTribes — медленный прирост населения племён; переход порога Великого
// племени объявляется, если племя граничит со страной игрока.
func (e *Engine) growTribes() {
	for _, tile := range e.World.Tiles {
		if tile == nil || tile.Tribe == nil {
			continue
		}
		t := tile.Tribe
		if t.Population >= 120000 {
			continue
		}
		wasGreat := IsGreatTribe(t)
		inc := int(float64(t.Population) * 0.01)
		if inc < 1 {
			inc = 1
		}
		t.Population += inc
		tile.Population = t.Population
		if !wasGreat && IsGreatTribe(t) && e.PlayerCountry != "" && e.tribeBordersCountry(tile, e.PlayerCountry) {
			e.addPlayersChronicle(fmt.Sprintf("Племя «%s» разрослось до Великого племени (%d жителей)!", t.Name, t.Population), e.PlayerCountry)
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: племя «%s» стало Великим — теперь с ним шутки плохи", t.Name))
		}
	}
}

// sendPledgeGifts — присягнувшие племена раз в 30 дней присылают небольшой дар.
func (e *Engine) sendPledgeGifts() {
	for _, tile := range e.World.Tiles {
		if tile == nil || tile.Tribe == nil {
			continue
		}
		t := tile.Tribe
		if len(t.Pledged) == 0 {
			continue
		}
		pop := float64(t.Population)
		for _, cid := range t.Pledged {
			c := e.Countries[cid]
			if c == nil {
				continue
			}
			switch t.Trait {
			case "traders":
				addResource(c, "pottery", 3+pop/4000)
			case "craftsmen":
				addResource(c, "tools", 1+pop/15000)
			case "nomads":
				addResource(c, "wool", 5+pop/2500)
			case "warlike", "proud":
				addResource(c, "iron", 1+pop/10000)
			default:
				addResource(c, "wheat", 10+pop/1000)
			}
			c.LaughPoints += 2
		}
	}
}

// tribeBordersCountry сообщает, граничит ли племенной гекс со страной.
func (e *Engine) tribeBordersCountry(tile *Tile, countryID string) bool {
	if e.World == nil || tile == nil || countryID == "" {
		return false
	}
	for _, d := range axialDirections {
		nt := e.World.TileAt(tile.Q+d[0], tile.R+d[1])
		if nt != nil && nt.Owner == countryID {
			return true
		}
	}
	return false
}

// tribeRaids — враждебные племена (особенно воинственные и гордые) раз в
// месяц грабят соседние страны, которые их обидели (отношение ≤ -15).
// Набег отнимает немного пшеницы и казны; подарок, обряд или клятва его отменяют.
func (e *Engine) tribeRaids() {
	for _, tile := range e.World.Tiles {
		if tile == nil || tile.Tribe == nil {
			continue
		}
		t := tile.Tribe
		if len(t.Pledged) > 0 {
			continue
		}
		aggressive := t.Trait == "warlike" || t.Trait == "proud"
		for _, cid := range e.CountryIDs() {
			if !e.tribeBordersCountry(tile, cid) {
				continue
			}
			att := attitudeTo(t, cid)
			if att > tribeRaidAttitudeLimit {
				continue
			}
			chance := 25
			if aggressive {
				chance = 55
			}
			if att <= -50 {
				chance += 15
			}
			h := stableHash(t.ID, "raid", cid, fmt.Sprintf("%d", e.Time/tribeLifeInterval))
			if int(h%100) >= chance {
				continue
			}
			c := e.Countries[cid]
			if c == nil {
				continue
			}
			wheat := math.Min(resourceQuantity(c, "wheat")*0.15, 8+float64(t.Population)/1500)
			if wheat < 1 {
				wheat = 0
			}
			gold := math.Min(math.Max(c.Treasury, 0)*0.05, 4+float64(t.Population)/5000)
			if gold < 0.5 {
				gold = 0
			}
			if wheat <= 0 && gold <= 0 {
				continue
			}
			if wheat > 0 {
				spendResource(c, "wheat", wheat)
			}
			c.Treasury -= gold
			if c.Treasury < 0 {
				c.Treasury = 0
			}
			c.LaughPoints += 1
			if t.Attitude == nil {
				t.Attitude = make(map[string]int)
			}
			t.Attitude[cid] = clampRange(att-2, MinAttitude, MaxAttitude)
			text := fmt.Sprintf("Племя «%s» совершило набег на страну %s: унесло %.0f пшеницы и %.0f казны. Подарок, обряд или клятва дружбы помирят соседей", t.Name, c.Name, wheat, gold)
			e.addCountryChronicle(c, text)
		}
	}
}
