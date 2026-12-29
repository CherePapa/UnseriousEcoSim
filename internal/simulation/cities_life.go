package simulation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Города и горожане (0.9): у городов появляются имена, благоустройство,
// специализация (устав) и городские здания сословий. Игрок выбирает устав
// и заказывает стройку вручную, ИИ делает то же самое для своих городов.
const (
	CityProsperityDefault = 50
	CityProsperityMin     = 5
	CityProsperityMax     = 100

	CitySpecTrade      = "trade"
	CitySpecCraft      = "craft"
	CitySpecUniversity = "university"
	CitySpecFair       = "fair"
)

// CitySpecialtyDef — устав (специализация) города.
type CitySpecialtyDef struct {
	ID          string
	Title       string
	Description string
	Effect      string
	Estate      string
}

var citySpecialties = []CitySpecialtyDef{
	{
		ID: CitySpecTrade, Title: "Торговый посад", Estate: "burghers",
		Description: "Улицы пахнут пряностями, а каждый второй прохожий что-то продаёт. Даже уличный кот имеет прайс-лист.",
		Effect:      "Городской налог этого города ×1.25; +2% к торговле страны за каждый торговый город (максимум 3 города)",
	},
	{
		ID: CitySpecCraft, Title: "Ремесленная слобода", Estate: "workers",
		Description: "Здесь стучат молотки, визжат пилы и спорят, чей самогонный аппарат лучше. Работа кипит, а иногда и чайник.",
		Effect:      "+3% к производству инструментов, одежды и пива за каждый ремесленный город (максимум 3 города)",
	},
	{
		ID: CitySpecUniversity, Title: "Университетский городок", Estate: "clergy",
		Description: "Профессора спорят о вечном, студенты — о стипендии, а библиотечные мыши уже защитили докторскую.",
		Effect:      "+3% к науке страны за каждый университетский город (максимум 3 города)",
	},
	{
		ID: CitySpecFair, Title: "Ярмарочный город", Estate: "burghers",
		Description: "По праздникам сюда съезжается весь мир: шатры, гуси на вертелах и конкурс на самого громкого зазывалу.",
		Effect:      "+0.2 смеха в день за каждый ярмарочный город (максимум 3 города); +2 к лояльности купцам и горожанам",
	},
}

// CitySpecialtyCatalog возвращает копию каталога уставов.
func CitySpecialtyCatalog() []CitySpecialtyDef {
	return append([]CitySpecialtyDef(nil), citySpecialties...)
}

// LookupCitySpecialty ищет устав по ID.
func LookupCitySpecialty(id string) (CitySpecialtyDef, bool) {
	for _, def := range citySpecialties {
		if def.ID == id {
			return def, true
		}
	}
	return CitySpecialtyDef{}, false
}

// CitySpecialtyTitle — название устава для интерфейса.
func CitySpecialtyTitle(id string) string {
	if def, ok := LookupCitySpecialty(id); ok {
		return def.Title
	}
	return "без устава"
}

// CityBuildingDef — городское здание сословия.
type CityBuildingDef struct {
	ID           string
	Title        string
	Estate       string
	EstateTitle  string
	Description  string
	Effect       string
	CostTreasury float64
	CostGoods    map[string]float64
	Days         int
	Laugh        float64
}

var cityBuildingDefs = []CityBuildingDef{
	{
		ID: "noble_assembly", Title: "Дворянское собрание", Estate: "nobility", EstateTitle: "Дворянство",
		Description:  "Клуб, где спорят о породе гусей, древности рода и о том, кто в прошлом веке не подал руки соседу.",
		Effect:       "+3 к лояльности дворянству при постройке; городской налог этого города +10%; +4 смеха",
		CostTreasury: 120, CostGoods: map[string]float64{"wood": 20, "stone": 10}, Days: 12, Laugh: 4,
	},
	{
		ID: "parish_school", Title: "Приходская школа", Estate: "clergy", EstateTitle: "Духовенство",
		Description:  "Дети учат грамоту, арифметику и закон божий, а учитель — терпению. Особенно на переменах.",
		Effect:       "+3 к лояльности духовенству при постройке; +3% к науке страны (максимум 3 школы); +4 смеха",
		CostTreasury: 90, CostGoods: map[string]float64{"wood": 15, "paper": 8}, Days: 10, Laugh: 4,
	},
	{
		ID: "merchant_guild", Title: "Купеческая гильдия", Estate: "burghers", EstateTitle: "Купцы и горожане",
		Description:  "Гильдия следит за честностью весов, качеством товара и тем, чтобы сосед не продавал дешевле.",
		Effect:       "+3 к лояльности купцам и горожанам при постройке; +3% к торговле страны (максимум 3 гильдии); +4 смеха",
		CostTreasury: 130, CostGoods: map[string]float64{"wood": 20, "tools": 8}, Days: 12, Laugh: 4,
	},
	{
		ID: "peasant_market", Title: "Крестьянский торг", Estate: "peasants", EstateTitle: "Крестьянство",
		Description:  "Огромный базар, где пшеницу меняют на соль, соль — на квас, а квас — на хорошее настроение.",
		Effect:       "+3 к лояльности крестьянству при постройке; +5% к производству пшеницы (максимум 3 торга); +4 смеха",
		CostTreasury: 100, CostGoods: map[string]float64{"wood": 25, "wheat": 20}, Days: 10, Laugh: 4,
	},
	{
		ID: "craft_sloboda", Title: "Ремесленная слободка", Estate: "workers", EstateTitle: "Рабочие",
		Description:  "Тут и кузнецы, и ткачи, и сапожники. По утрам пахнет свежим хлебом, по вечерам — свежими сапогами.",
		Effect:       "+3 к лояльности рабочим при постройке; +5% к производству инструментов и одежды (максимум 3 слободки); +4 смеха",
		CostTreasury: 120, CostGoods: map[string]float64{"wood": 20, "tools": 10}, Days: 12, Laugh: 4,
	},
	{
		ID: "factory_office", Title: "Мануфактурная контора", Estate: "capitalists", EstateTitle: "Предприниматели",
		Description:  "Стол, стул, счётная доска и портрет основателя с очень уверенным взглядом. Здесь рождаются сделки века.",
		Effect:       "+3 к лояльности предпринимателям при постройке; +3% к торговле и +3% к производству инструментов и одежды (максимум 3 конторы); +5 смеха",
		CostTreasury: 150, CostGoods: map[string]float64{"wood": 15, "paper": 10, "tools": 10}, Days: 14, Laugh: 5,
	},
	{
		ID: "city_watch", Title: "Городская стража", Estate: "", EstateTitle: "Город",
		Description:  "Дюжие молодцы с дубинками и очень серьёзными лицами следят за порядком на площадях и знают всех зачинщиков по имени.",
		Effect:       "+8 к цели верности города; мятежники слабее на 20%, а до отделения восставшего города даётся 5 лишних дней; +5 смеха",
		CostTreasury: 110, CostGoods: map[string]float64{"wood": 20, "tools": 10}, Days: 12, Laugh: 5,
	},
	{
		ID: "granary", Title: "Хлебный амбар", Estate: "", EstateTitle: "Город",
		Description:  "Полные закрома на чёрный день: мыши тоже сыты, довольны и не голосуют на сходках.",
		Effect:       "+6 к цели верности города; нехватка еды бьёт по верности вдвое слабее; +4 смеха",
		CostTreasury: 90, CostGoods: map[string]float64{"wood": 20, "wheat": 15}, Days: 10, Laugh: 4,
	},
}

// CityBuildingCatalog возвращает копию каталога городских зданий.
func CityBuildingCatalog() []CityBuildingDef {
	out := make([]CityBuildingDef, len(cityBuildingDefs))
	for i, def := range cityBuildingDefs {
		out[i] = def
		if def.CostGoods != nil {
			out[i].CostGoods = make(map[string]float64, len(def.CostGoods))
			for k, v := range def.CostGoods {
				out[i].CostGoods[k] = v
			}
		}
	}
	return out
}

// LookupCityBuilding ищет городское здание по ID.
func LookupCityBuilding(id string) (CityBuildingDef, bool) {
	for _, def := range cityBuildingDefs {
		if def.ID == id {
			return def, true
		}
	}
	return CityBuildingDef{}, false
}

// CityBuildingTitle — название городского здания.
func CityBuildingTitle(id string) string {
	if def, ok := LookupCityBuilding(id); ok {
		return def.Title
	}
	return id
}

// hasCityBuilding сообщает, построено ли здание в этом городе.
func hasCityBuilding(tile *Tile, id string) bool {
	if tile == nil {
		return false
	}
	for _, built := range tile.CityBuildings {
		if built == id {
			return true
		}
	}
	return false
}

var cityNamePool = []string{
	"Гусеград", "Пельменск", "Квасополь", "Блиновск", "Сметаново",
	"Пряничный", "Сыроград", "Ковроград", "Лаптевск", "Валенск",
	"Самоваров", "Бублинск", "Огурцовск", "Кабачков", "Киселёвск",
	"Компотск", "Тарелково", "Ложкинск", "Чашкин", "Плюшкинград",
	"Ватрушевск", "Баранкин", "Тютелькин", "Сковородск",
}

func cityNameHash(c *Country, tile *Tile) uint32 {
	id := ""
	if c != nil {
		id = c.ID
	}
	key := fmt.Sprintf("%s|%d|%d", id, tile.Q, tile.R)
	h := uint32(2166136261)
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	return h
}

// CityNameFor возвращает имя города (детерминированно по стране и координатам).
func CityNameFor(c *Country, tile *Tile) string {
	if tile == nil {
		return cityNamePool[0]
	}
	if tile.CityName != "" {
		return tile.CityName
	}
	return cityNamePool[int(cityNameHash(c, tile)%uint32(len(cityNamePool)))]
}

// ensureCityIdentity присваивает старому или новому городу имя и стартовое
// благоустройство. Не трогает ГПСЧ, поэтому старые тесты детерминированы.
func ensureCityIdentity(c *Country, tile *Tile) {
	if tile == nil || tile.City <= 0 {
		return
	}
	if tile.CityName == "" {
		tile.CityName = CityNameFor(c, tile)
	}
	if tile.CityProsperity <= 0 {
		tile.CityProsperity = CityProsperityDefault
	}
	if tile.CityProsperity > CityProsperityMax {
		tile.CityProsperity = CityProsperityMax
	}
}

// EnsureCityNames заполняет имена и благоустройство у всех городов мира.
// Вызывается при загрузке старых сейвов и после роста городов.
func (e *Engine) EnsureCityNames() {
	if e == nil || e.World == nil {
		return
	}
	for _, tile := range e.World.Tiles {
		if tile == nil || tile.City <= 0 || tile.Owner == "" {
			continue
		}
		ensureCityIdentity(e.Countries[tile.Owner], tile)
	}
}

// CanChooseCitySpecialty проверяет, можно ли выбрать устав города.
func (e *Engine) CanChooseCitySpecialty(ownerID string, q, r int, spec string) error {
	owner := e.Countries[ownerID]
	if owner == nil {
		return fmt.Errorf("unknown country %q", ownerID)
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return fmt.Errorf("unknown tile (%d; %d)", q, r)
	}
	if tile.Owner != ownerID {
		return errors.New("это не ваш город")
	}
	if tile.City <= 0 {
		return errors.New("устава достоин только город: сначала вырастите население до 2000")
	}
	if tile.Occupier != "" && tile.Occupier != ownerID {
		return errors.New("город под оккупацией — не до уставов")
	}
	if _, ok := LookupCitySpecialty(spec); !ok {
		return fmt.Errorf("unknown city specialty %q", spec)
	}
	if tile.CitySpecialty != "" {
		return errors.New("устав города уже выбран: переписывать грамоты задним числом не принято")
	}
	return nil
}

// ChooseCitySpecialty закрепляет устав города (выбор игрока или ИИ).
func (e *Engine) ChooseCitySpecialty(ownerID string, q, r int, spec string) error {
	if err := e.CanChooseCitySpecialty(ownerID, q, r, spec); err != nil {
		return err
	}
	owner := e.Countries[ownerID]
	tile := e.World.TileAt(q, r)
	def, _ := LookupCitySpecialty(spec)
	tile.CitySpecialty = spec
	ensureCityIdentity(owner, tile)
	shifts := map[string]float64{def.Estate: 2}
	if spec == CitySpecFair {
		shifts["peasants"] = 1
	}
	e.applyLoyaltyShift(owner, shifts, 1)
	owner.LaughPoints += 3
	text := fmt.Sprintf("Город %s получил устав «%s»: %s", CityNameFor(owner, tile), def.Title, def.Description)
	e.addCountryChronicle(owner, text)
	if owner.ID == e.PlayerCountry {
		e.addWorldNews("Жёлтая газета: " + text)
	}
	return nil
}

// CanStartCityBuilding проверяет возможность заложить городское здание.
func (e *Engine) CanStartCityBuilding(ownerID string, q, r int, buildingID string) error {
	owner := e.Countries[ownerID]
	if owner == nil {
		return fmt.Errorf("unknown country %q", ownerID)
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return fmt.Errorf("unknown tile (%d; %d)", q, r)
	}
	if tile.Owner != ownerID {
		return errors.New("строить можно только в своём городе")
	}
	if tile.City <= 0 {
		return errors.New("для городского здания нужен город: вырастите население до 2000")
	}
	if tile.Occupier != "" && tile.Occupier != ownerID {
		return errors.New("город под оккупацией: строители прячутся по подвалам")
	}
	def, ok := LookupCityBuilding(buildingID)
	if !ok {
		return fmt.Errorf("unknown city building %q", buildingID)
	}
	if hasCityBuilding(tile, buildingID) {
		return fmt.Errorf("«%s» в этом городе уже есть", def.Title)
	}
	if tile.CityBuilding != "" {
		return fmt.Errorf("в городе уже идёт стройка: %s (осталось %d дн.)", CityBuildingTitle(tile.CityBuilding), tile.CityBuildingDays)
	}
	if owner.Treasury+1e-9 < def.CostTreasury {
		return fmt.Errorf("на «%s» нужно %.0f казны", def.Title, def.CostTreasury)
	}
	for good, need := range def.CostGoods {
		if resourceQuantity(owner, good) < need {
			return fmt.Errorf("на «%s» не хватает ресурса %s: нужно %.0f", def.Title, goodsTitleOr(good), need)
		}
	}
	return nil
}

// GoodTitle — русское название товара для подсказок интерфейса.
func GoodTitle(id string) string { return goodsTitleOr(id) }

func goodsTitleOr(id string) string {
	if def, ok := lookupGood(id); ok {
		return def.Name
	}
	return id
}

// StartCityBuilding списывает казну и ресурсы и начинает стройку в городе.
func (e *Engine) StartCityBuilding(ownerID string, q, r int, buildingID string) error {
	if err := e.CanStartCityBuilding(ownerID, q, r, buildingID); err != nil {
		return err
	}
	owner := e.Countries[ownerID]
	tile := e.World.TileAt(q, r)
	def, _ := LookupCityBuilding(buildingID)
	owner.Treasury -= def.CostTreasury
	for good, need := range def.CostGoods {
		spendResource(owner, good, need)
	}
	tile.CityBuilding = def.ID
	tile.CityBuildingDays = def.Days
	text := fmt.Sprintf("В городе %s заложено «%s» (%s): строители обещают успеть за %d дн. и не потерять ни одного гуся", CityNameFor(owner, tile), def.Title, def.EstateTitle, def.Days)
	e.addCountryChronicle(owner, text)
	if owner.ID == e.PlayerCountry {
		e.addWorldNews("Жёлтая газета: " + text)
	}
	return nil
}

// processCityBuildings двигает стройки городских зданий и завершает их.
func (e *Engine) processCityBuildings(c *Country) {
	if c == nil || e.World == nil {
		return
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.CityBuilding == "" {
			continue
		}
		if tile.CityBuildingDays > 0 {
			tile.CityBuildingDays--
		}
		if tile.CityBuildingDays > 0 {
			continue
		}
		def, ok := LookupCityBuilding(tile.CityBuilding)
		id := tile.CityBuilding
		tile.CityBuilding = ""
		tile.CityBuildingDays = 0
		if !ok {
			continue
		}
		if !hasCityBuilding(tile, id) {
			tile.CityBuildings = append(tile.CityBuildings, id)
		}
		if def.Estate != "" {
			e.applyLoyaltyShift(c, map[string]float64{def.Estate: 3}, 1)
		}
		c.LaughPoints += def.Laugh
		text := fmt.Sprintf("В городе %s открылось «%s» (%s): %s", CityNameFor(c, tile), def.Title, def.EstateTitle, def.Description)
		e.addCountryChronicle(c, text)
		if c.ID == e.PlayerCountry {
			e.addWorldNews("Жёлтая газета: " + text)
		}
	}
}

// updateCityProsperity плавно двигает благоустройство города к цели.
// Вызывается только в живой партии (PlayerCountry != ""), чтобы не менять
// точные старые тесты экономики.
func (e *Engine) updateCityProsperity(c *Country, tile *Tile, happyGoods int) {
	if tile == nil || tile.City <= 0 {
		return
	}
	ensureCityIdentity(c, tile)
	target := 30 + happyGoods*15 // 30..90
	if tile.Unrest > 0 {
		target -= tile.Unrest / 2
	}
	if tile.Occupier != "" && tile.Occupier != c.ID {
		target -= 25
	}
	if e.countryAtWar(c) {
		target -= 10
	}
	// 0.36: городам не хватает обязательных товаров — благоустройство тает.
	if e.Soften && c.CityNeedsDeficit > 0 {
		target -= 25
	}
	// 0.37: бунтующий или восставший город пустеет и разрушается.
	if e.Soften && tile.CityRebelStage > 0 {
		target -= 30
	}
	if target < CityProsperityMin {
		target = CityProsperityMin
	}
	if target > CityProsperityMax {
		target = CityProsperityMax
	}
	p := tile.CityProsperity
	if p < target {
		p += 2
	} else if p > target {
		p -= 2
	}
	if p < CityProsperityMin {
		p = CityProsperityMin
	}
	if p > CityProsperityMax {
		p = CityProsperityMax
	}
	tile.CityProsperity = p
}

// citySpecialtyModifiers суммирует бонусы уставов городов страны.
func (e *Engine) citySpecialtyModifiers(c *Country) []gamedata.Modifiers {
	if c == nil || e.World == nil {
		return nil
	}
	trade, craft, uni := 0, 0, 0
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.City <= 0 {
			continue
		}
		switch tile.CitySpecialty {
		case CitySpecTrade:
			if trade < 3 {
				trade++
			}
		case CitySpecCraft:
			if craft < 3 {
				craft++
			}
		case CitySpecUniversity:
			if uni < 3 {
				uni++
			}
		}
	}
	var result []gamedata.Modifiers
	if trade > 0 {
		result = append(result, gamedata.Modifiers{TradeMult: 0.02 * float64(trade)})
	}
	if craft > 0 {
		result = append(result, gamedata.Modifiers{Production: map[string]float64{
			"tools": 0.03 * float64(craft), "clothes": 0.03 * float64(craft), "beer": 0.03 * float64(craft),
		}})
	}
	if uni > 0 {
		result = append(result, gamedata.Modifiers{ResearchMult: 0.03 * float64(uni)})
	}
	return result
}

// cityBuildingModifiers суммирует постоянные бонусы городских зданий сословий.
func (e *Engine) cityBuildingModifiers(c *Country) []gamedata.Modifiers {
	if c == nil || e.World == nil {
		return nil
	}
	counts := map[string]int{}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.City <= 0 {
			continue
		}
		for _, id := range tile.CityBuildings {
			counts[id]++
		}
	}
	capCount := func(n int) float64 {
		if n > 3 {
			n = 3
		}
		return float64(n)
	}
	var result []gamedata.Modifiers
	if n := capCount(counts["parish_school"]); n > 0 {
		result = append(result, gamedata.Modifiers{ResearchMult: 0.03 * n})
	}
	if n := capCount(counts["merchant_guild"]); n > 0 {
		result = append(result, gamedata.Modifiers{TradeMult: 0.03 * n})
	}
	if n := capCount(counts["peasant_market"]); n > 0 {
		result = append(result, gamedata.Modifiers{Production: map[string]float64{"wheat": 0.05 * n}})
	}
	if n := capCount(counts["craft_sloboda"]); n > 0 {
		result = append(result, gamedata.Modifiers{Production: map[string]float64{"tools": 0.05 * n, "clothes": 0.05 * n}})
	}
	if n := capCount(counts["factory_office"]); n > 0 {
		result = append(result, gamedata.Modifiers{
			TradeMult:  0.03 * n,
			Production: map[string]float64{"tools": 0.03 * n, "clothes": 0.03 * n},
		})
	}
	return result
}

// countryHasCity сообщает, есть ли у страны хотя бы один город.
func (e *Engine) countryHasCity(c *Country) bool {
	if c == nil || e.World == nil {
		return false
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile != nil && tile.City > 0 {
			return true
		}
	}
	return false
}

// aiCities — ИИ выбирает уставы своим городам и иногда закладывает
// городские здания сословий, если казна позволяет.
func (e *Engine) aiCities(c *Country) {
	if c == nil || e.World == nil || e.PlayerCountry == "" || c.ID == e.PlayerCountry {
		return
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.City <= 0 || tile.CitySpecialty != "" {
			continue
		}
		spec := aiPickCitySpecialty(c, tile)
		if e.ChooseCitySpecialty(c.ID, tile.Q, tile.R, spec) == nil {
			return
		}
	}
	if e.Time < 90 {
		return
	}
	if (e.Time/AIInterval+countryStagger(c.ID))%18 != 0 {
		return
	}
	if c.Treasury < 260 {
		return
	}
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.City <= 0 || tile.CityBuilding != "" {
			continue
		}
		for _, def := range cityBuildingDefs {
			if e.CanStartCityBuilding(c.ID, tile.Q, tile.R, def.ID) == nil {
				_ = e.StartCityBuilding(c.ID, tile.Q, tile.R, def.ID)
				return
			}
		}
	}
}

func aiPickCitySpecialty(c *Country, tile *Tile) string {
	if c != nil {
		archetype := strings.ToLower(c.Archetype)
		switch {
		case strings.Contains(archetype, "торгов") || strings.Contains(archetype, "мореход"):
			return CitySpecTrade
		case strings.Contains(archetype, "мастер"):
			return CitySpecCraft
		case strings.Contains(archetype, "земледел"):
			return CitySpecFair
		}
	}
	return citySpecialties[int(cityNameHash(c, tile)%uint32(len(citySpecialties)))].ID
}
