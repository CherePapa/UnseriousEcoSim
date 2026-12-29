package simulation

import (
	"errors"
	"fmt"
	"sort"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Великие стройки: уникальные чудеса света, которые страна закладывает на
// своём гексе за большие деньги и ресурсы. Пока чудо строится, им нельзя
// пользоваться; после завершения оно навсегда приносит бонусы (пока гекс
// остаётся за страной) и украшает карту.
type WonderOrder struct {
	TileQ    int    `json:"tile_q"`
	TileR    int    `json:"tile_r"`
	Wonder   string `json:"wonder"`
	DaysLeft int    `json:"days_left"`
}

// WonderDef — описание великого чуда.
type WonderDef struct {
	ID           string
	Title        string
	Description  string
	Effect       string
	MinEra       Era
	MinCity      int
	Coastal      bool
	CostTreasury float64
	CostGoods    map[string]float64
	BuildDays    int
	Laugh        float64
	Mods         gamedata.Modifiers
	Apply        func(e *Engine, c *Country)
}

var wonderDefs = []WonderDef{
	{
		ID: "wooden_pyramid", Title: "Пирамида из опилок", MinEra: EraBronze, MinCity: 1,
		Description:  "Огромная пирамида из прессованных опилок. Туристы фотографируются, местные до сих пор ищут в ней смысл, а мыши — вход.",
		Effect:       "Дерево +10%, пшеница +5% (видимо, от вида величия)",
		CostTreasury: 350, CostGoods: map[string]float64{"wood": 150, "stone": 80},
		BuildDays: 45, Laugh: 13,
		Mods: gamedata.Modifiers{Production: map[string]float64{"wood": 0.10, "wheat": 0.05}},
	},
	{
		ID: "hanging_gardens", Title: "Висячие сады в горшках", MinEra: EraAntiquity, MinCity: 2,
		Description:  "Ярусы зелени в горшках, подвешенные на верёвочках. Полив сверху, романтика снизу, горшки — повсюду.",
		Effect:       "Чай +15%, вино +10%",
		CostTreasury: 450, CostGoods: map[string]float64{"wood": 100, "pottery": 60, "cloth": 30},
		BuildDays: 50, Laugh: 13,
		Mods: gamedata.Modifiers{Production: map[string]float64{"tea": 0.15, "wine": 0.10}},
	},
	{
		ID: "clay_colossus", Title: "Колосс на глиняных ногах", MinEra: EraAntiquity, MinCity: 1,
		Description:  "Статуя размером с гору, стоящая на глиняных ногах. Смотрители каждый день молятся, чтобы не пошёл дождь.",
		Effect:       "Сила войска +10%, торговля +5%",
		CostTreasury: 400, CostGoods: map[string]float64{"stone": 120, "iron": 60, "tools": 30},
		BuildDays: 50, Laugh: 13,
		Mods: gamedata.Modifiers{ArmyMult: 0.10, TradeMult: 0.05},
	},
	{
		ID: "lighthouse_cellar", Title: "Маяк с подвалом", MinEra: EraAntiquity, MinCity: 1, Coastal: true,
		Description:  "Маяк, под которым вырыли подвал на случай, если море всё-таки придёт в гости. Светит далеко, хранит надёжно.",
		Effect:       "Торговля +12%, рыба +15%",
		CostTreasury: 380, CostGoods: map[string]float64{"stone": 100, "wood": 80, "glass": 30},
		BuildDays: 45, Laugh: 10,
		Mods: gamedata.Modifiers{TradeMult: 0.12, Production: map[string]float64{"fish": 0.15}},
	},
	{
		ID: "all_gods_temple", Title: "Храм всех богов по записи", MinEra: EraMedieval, MinCity: 2,
		Description:  "Храм, где у каждого бога свой кабинет и очередь по талонам. Духовенство довольно, боги пока не жаловались.",
		Effect:       "Наука +8%, всем сословиям +4 лояльности сразу",
		CostTreasury: 500, CostGoods: map[string]float64{"stone": 150, "paper": 40, "wine": 30},
		BuildDays: 55, Laugh: 15,
		Mods: gamedata.Modifiers{ResearchMult: 0.08},
		Apply: func(e *Engine, c *Country) {
			e.applyLoyaltyShift(c, allEstatesShift(4), 1)
		},
	},
	{
		ID: "unwanted_bridge", Title: "Мост, который никто не просил", MinEra: EraMedieval, MinCity: 1,
		Description:  "Мост через овраг, который соединяет ни с чем. Зато красивый, и теперь через него ходит весь скот.",
		Effect:       "Торговля +10%, камень +10%",
		CostTreasury: 300, CostGoods: map[string]float64{"wood": 120, "stone": 80},
		BuildDays: 40, Laugh: 10,
		Mods: gamedata.Modifiers{TradeMult: 0.10, Production: map[string]float64{"stone": 0.10}},
	},
	{
		ID: "goose_minster", Title: "Гусиный минстер", MinEra: EraMedieval, MinCity: 2,
		Description:  "Собор с витражами, шпилем и хором, который поёт так, что у соседей дрожат подвалы. Строился три поколения, достраивается четвёртое.",
		Effect:       "Наука +7%, торговля +4%, войско +2% (доступно в Средневековье)",
		CostTreasury: 480, CostGoods: map[string]float64{"stone": 170, "tools": 50, "glass": 30},
		BuildDays: 52, Laugh: 18,
		Mods: gamedata.Modifiers{ResearchMult: 0.07, TradeMult: 0.04, ArmyMult: 0.02},
	},
	{
		ID: "goose_citadel", Title: "Замок Гусеград", MinEra: EraMedieval, MinCity: 1,
		Description:  "Замок с башнями, рвом и подъёмным мостом, который застревает ровно на середине. Враги смотрят, восхищаются и предпочитают штурмовать кого-нибудь другого.",
		Effect:       "Войско +10%, пшеница +5% (доступно в Средневековье)",
		CostTreasury: 420, CostGoods: map[string]float64{"stone": 160, "iron": 60, "wood": 70},
		BuildDays: 48, Laugh: 16,
		Mods: gamedata.Modifiers{ArmyMult: 0.10, Production: map[string]float64{"wheat": 0.05}},
	},
	{
		ID: "powder_tower", Title: "Пороховая башня", MinEra: EraEarlyModern, MinCity: 2,
		Description:  "Крепкая башня, где хранят порох, мушкеты и инструкции по технике безопасности (на всякий случай — в другом здании). Войско чувствует себя увереннее.",
		Effect:       "Войско +8%, наука +2% (доступно в Раннем Новом времени)",
		CostTreasury: 520, CostGoods: map[string]float64{"stone": 120, "iron": 100, "gunpowder": 60},
		BuildDays: 50, Laugh: 18,
		Mods: gamedata.Modifiers{ArmyMult: 0.08, ResearchMult: 0.02},
	},
	{
		ID: "goose_exchange", Title: "Гусиная биржа", MinEra: EraEarlyModern, MinCity: 2,
		Description:  "Колоннада, где торгуют акциями, векселями и слухами о будущем урожае. Цены меняются быстрее, чем бьют часы на башне.",
		Effect:       "Торговля +10%, наука +2% (доступно в Раннем Новом времени)",
		CostTreasury: 500, CostGoods: map[string]float64{"stone": 100, "paper": 60, "glass": 30},
		BuildDays: 48, Laugh: 18,
		Mods: gamedata.Modifiers{TradeMult: 0.10, ResearchMult: 0.02},
	},
	{
		ID: "neighbor_wall", Title: "Стена от соседей", MinEra: EraEarlyModern, MinCity: 2,
		Description:  "Великая стена с воротами, которые открываются только по дипломатическому этикету. Соседи в восторге от архитектуры и в ярости от смысла.",
		Effect:       "Сила войска +12%",
		CostTreasury: 550, CostGoods: map[string]float64{"stone": 200, "iron": 80},
		BuildDays: 60, Laugh: 13,
		Mods: gamedata.Modifiers{ArmyMult: 0.12},
	},
	{
		ID: "unknown_goose", Title: "Памятник неизвестному гусю", MinEra: EraEarlyModern, MinCity: 1,
		Description:  "Монумент гусю в позе, которую историки называют спорной. Гуси считают памятник своим и не платят за вход.",
		Effect:       "Наука +6%, торговля +6%, сила войска +5%",
		CostTreasury: 400, CostGoods: map[string]float64{"stone": 100, "iron": 40, "glass": 30},
		BuildDays: 45, Laugh: 20,
		Mods: gamedata.Modifiers{ResearchMult: 0.06, TradeMult: 0.06, ArmyMult: 0.05},
	},
	{
		ID: "steel_giant", Title: "Стальной гигант", MinEra: EraIndustrial, MinCity: 2,
		Description:  "Цех размером с город: домны, краны и конвейер, который не останавливается даже в обед. Говорят, у него есть собственное имя, но его боятся произносить.",
		Effect:       "Войско +8%, производство инструментов +8% (доступно в Индустриальную эру)",
		CostTreasury: 650, CostGoods: map[string]float64{"steel": 100, "iron": 120, "tools": 80, "coal": 60},
		BuildDays: 55, Laugh: 20,
		Mods: gamedata.Modifiers{ArmyMult: 0.08, Production: map[string]float64{"tools": 0.08}},
	},
	{
		ID: "world_exhibition", Title: "Всемирная выставка", MinEra: EraIndustrial, MinCity: 2,
		Description:  "Хрустальный павильон, где страны показывают друг другу паровые машины, новые ткани и достижения науки. Очередь на вход длиннее самой экспозиции.",
		Effect:       "Наука +8%, торговля +6% (доступно в Индустриальную эру)",
		CostTreasury: 620, CostGoods: map[string]float64{"glass": 80, "steel": 80, "stone": 120, "paper": 40},
		BuildDays: 52, Laugh: 20,
		Mods: gamedata.Modifiers{ResearchMult: 0.08, TradeMult: 0.06},
	},
	{
		ID: "garden_city", Title: "Город-сад", MinEra: EraIndustrial, MinCity: 2,
		Description:  "Городские кварталы утопают в зелени: вместо чадящих дворов — бульвары, пруды и скамейки для почтенных гусей. Санитария и настроение горожан резко идут вверх, а тревога отступает.",
		Effect:       "Наука +5%, торговля +4%, тревожность −8 (доступно в Индустриальную эру)",
		CostTreasury: 640, CostGoods: map[string]float64{"stone": 120, "wood": 80, "tools": 50, "glass": 40},
		BuildDays: 54, Laugh: 20,
		Mods: gamedata.Modifiers{ResearchMult: 0.05, TradeMult: 0.04},
	},
	{
		ID: "world_bourse", Title: "Всемирная биржа", MinEra: EraIndustrial, MinCity: 2,
		Description:  "Огромное здание с колоннами, телеграфом и бронзовым гусем на крыше. Здесь торгуют всем — от пшеницы до будущих урожаев и гусиного пуха. Биржевая уверенность чувствует себя как дома.",
		Effect:       "Торговля +8%, наука +3% (доступно в Индустриальную эру)",
		CostTreasury: 680, CostGoods: map[string]float64{"stone": 130, "steel": 70, "glass": 60, "tools": 50},
		BuildDays: 56, Laugh: 20,
		Mods: gamedata.Modifiers{TradeMult: 0.08, ResearchMult: 0.03},
	},
	{
		ID: "great_goose_circle", Title: "Круг Великого Гуся", MinEra: EraStone, MinCity: 1,
		Description:  "Каменный круг, где старейшины считают дни до бронзы, а гуси — до следующего пирога. Древнейшая обсерватория и место встречи племён.",
		Effect:       "Наука +6%, торговля +5%, войско +3% (доступно в Каменном веке)",
		CostTreasury: 200, CostGoods: map[string]float64{"wood": 100, "stone": 40, "tools": 20},
		BuildDays: 28, Laugh: 16,
		Mods: gamedata.Modifiers{ResearchMult: 0.06, TradeMult: 0.05, ArmyMult: 0.03},
	},
	{
		ID: "mammoth_kurgan", Title: "Мамонтов курган", MinEra: EraStone, MinCity: 1,
		Description:  "Огромный холм над могилой великого мамонта (по документам — просто мамонта). Каждый камень здесь помнит великую охоту.",
		Effect:       "Войско +5%, производство пшеницы +6% (доступно в Каменном веке)",
		CostTreasury: 220, CostGoods: map[string]float64{"wood": 80, "wheat": 40, "tools": 20},
		BuildDays: 28, Laugh: 16,
		Mods: gamedata.Modifiers{ArmyMult: 0.05, Production: map[string]float64{"wheat": 0.06}},
	},
	{
		ID: "goose_ziggurat", Title: "Зиккурат Великого Гуся", MinEra: EraBronze, MinCity: 2,
		Description:  "Ступенчатая башня из глины и кирпича, где жрецы считают звёзды, зерно и гусиные пролёты. Наверху — золотой гусь, внизу — очередь желающих прикоснуться.",
		Effect:       "Наука +7%, торговля +5% (доступно в Бронзовом веке)",
		CostTreasury: 320, CostGoods: map[string]float64{"wood": 80, "stone": 100, "pottery": 40},
		BuildDays: 40, Laugh: 16,
		Mods: gamedata.Modifiers{ResearchMult: 0.07, TradeMult: 0.05},
	},
	{
		ID: "sun_chariot", Title: "Колесница Солнца", MinEra: EraBronze, MinCity: 1,
		Description:  "Позолоченная боевая колесница, запряжённая парой самых упрямых коней державы. По легенде, сам бог солнца каждое утро занимает место возницы и требует свежих овсов.",
		Effect:       "Войско +7%, торговля +4% (доступно в Бронзовом веке)",
		CostTreasury: 300, CostGoods: map[string]float64{"wood": 100, "tools": 30, "iron": 40},
		BuildDays: 38, Laugh: 16,
		Mods: gamedata.Modifiers{ArmyMult: 0.07, TradeMult: 0.04},
	},
	{
		ID: "goose_colosseum", Title: "Колизей Гусебей", MinEra: EraAntiquity, MinCity: 2,
		Description:  "Огромный амфитеатр, где гусы участвуют в забегах, гладиаторы спорят о философии, а зрители требуют «Хлеба и гусиных бегов!». Строили всем миром, достраивают до сих пор.",
		Effect:       "Торговля +6%, войско +4% (доступно в Античности)",
		CostTreasury: 450, CostGoods: map[string]float64{"stone": 160, "wood": 40, "tools": 40},
		BuildDays: 48, Laugh: 18,
		Mods: gamedata.Modifiers{TradeMult: 0.06, ArmyMult: 0.04},
	},
	{
		ID: "academy_goose", Title: "Академия Гусей", MinEra: EraAntiquity, MinCity: 2,
		Description:  "Портик, сад и длинные скамьи для споров. Здесь учат риторике, геометрии и искусству вовремя замолчать, когда говорит начальство.",
		Effect:       "Наука +8%, торговля +3% (доступно в Античности)",
		CostTreasury: 420, CostGoods: map[string]float64{"stone": 120, "paper": 60, "tools": 30},
		BuildDays: 45, Laugh: 18,
		Mods: gamedata.Modifiers{ResearchMult: 0.08, TradeMult: 0.03},
	},
}

// WonderCatalog возвращает копию каталога чудес.
func WonderCatalog() []WonderDef {
	return append([]WonderDef(nil), wonderDefs...)
}

// LookupWonder ищет чудо по ID.
func LookupWonder(id string) (WonderDef, bool) {
	for _, def := range wonderDefs {
		if def.ID == id {
			return def, true
		}
	}
	return WonderDef{}, false
}

// WonderStatus сообщает, построено ли чудо (state="built") или строится
// (state="building"), кто владелец/строитель и где. Пустой state — свободно.
func (e *Engine) WonderStatus(wonderID string) (state, ownerID string, q, r, daysLeft int) {
	if e == nil {
		return "", "", 0, 0, 0
	}
	if e.World != nil {
		for _, tile := range e.World.Tiles {
			if tile != nil && tile.Wonder == wonderID {
				return "built", tile.Owner, tile.Q, tile.R, 0
			}
		}
	}
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c != nil && c.WonderOrder != nil && c.WonderOrder.Wonder == wonderID {
			return "building", id, c.WonderOrder.TileQ, c.WonderOrder.TileR, c.WonderOrder.DaysLeft
		}
	}
	return "", "", 0, 0, 0
}

// CanStartWonder проверяет возможность заложить чудо на гексе страны.
func (e *Engine) CanStartWonder(countryID string, q, r int, wonderID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if e.World == nil {
		return errors.New("мир ещё не создан")
	}
	def, ok := LookupWonder(wonderID)
	if !ok {
		return fmt.Errorf("unknown wonder %q", wonderID)
	}
	tile := e.World.TileAt(q, r)
	if tile == nil {
		return errors.New("гекс не найден")
	}
	if tile.Owner != c.ID || tile.Tribe != nil || tile.Terrain == TerrainSea {
		return errors.New("чудо строят только на своей земле без племени")
	}
	if tile.Wonder != "" {
		name := tile.Wonder
		if existing, ok := LookupWonder(tile.Wonder); ok {
			name = existing.Title
		}
		return fmt.Errorf("на гексе уже стоит чудо «%s»", name)
	}
	if c.WonderOrder != nil {
		name := c.WonderOrder.Wonder
		if active, ok := LookupWonder(c.WonderOrder.Wonder); ok {
			name = active.Title
		}
		return fmt.Errorf("страна уже строит чудо «%s» (осталось %d дн.)", name, c.WonderOrder.DaysLeft)
	}
	if state, ownerID, _, _, _ := e.WonderStatus(wonderID); state != "" {
		ownerName := ownerID
		if other := e.Countries[ownerID]; other != nil {
			ownerName = other.Name
		}
		if state == "built" {
			return fmt.Errorf("чудо «%s» уже построено в стране %s", def.Title, ownerName)
		}
		return fmt.Errorf("чудо «%s» уже строит страна %s", def.Title, ownerName)
	}
	if c.Era < def.MinEra {
		return fmt.Errorf("чудо откроется в эпоху «%s»", def.MinEra.String())
	}
	if tile.City < def.MinCity {
		return fmt.Errorf("нужен город уровня %d на гексе (сейчас %d)", def.MinCity, tile.City)
	}
	if def.Coastal && !e.World.IsCoastal(tile) {
		return errors.New("чудо можно строить только на берегу моря")
	}
	if c.Treasury+1e-9 < def.CostTreasury {
		return fmt.Errorf("не хватает казны: нужно %.0f", def.CostTreasury)
	}
	keys := make([]string, 0, len(def.CostGoods))
	for key := range def.CostGoods {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		need := def.CostGoods[key]
		if need > 0 && resourceQuantity(c, key)+1e-9 < need {
			return fmt.Errorf("не хватает ресурса «%s»: нужно %.0f", ResourceTitle(key), need)
		}
	}
	return nil
}

// StartWonder закладывает великую стройку: списывает плату и ставит чудо
// в национальную очередь (одна стройка на страну).
func (e *Engine) StartWonder(countryID string, q, r int, wonderID string) error {
	if err := e.CanStartWonder(countryID, q, r, wonderID); err != nil {
		return err
	}
	c := e.Countries[countryID]
	def, _ := LookupWonder(wonderID)
	c.Treasury -= def.CostTreasury
	for key, need := range def.CostGoods {
		if need > 0 {
			spendResource(c, key, need)
		}
	}
	c.WonderOrder = &WonderOrder{TileQ: q, TileR: r, Wonder: wonderID, DaysLeft: def.BuildDays}
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s заложено великое чудо «%s» на гексе (%d; %d) — работа займёт %d дн.", c.Name, def.Title, q, r, def.BuildDays))
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: страна %s начала великую стройку — «%s»", c.Name, def.Title))
	return nil
}

// processWonders продвигает великую стройку страны.
func (e *Engine) processWonders(c *Country) {
	if c == nil || c.WonderOrder == nil {
		return
	}
	order := c.WonderOrder
	order.DaysLeft--
	if order.DaysLeft > 0 {
		return
	}
	def, ok := LookupWonder(order.Wonder)
	c.WonderOrder = nil
	if !ok {
		return
	}
	var tile *Tile
	if e.World != nil {
		tile = e.World.TileAt(order.TileQ, order.TileR)
	}
	if tile == nil || tile.Owner != c.ID || tile.Terrain == TerrainSea || tile.Tribe != nil {
		e.addCountryChronicle(c, fmt.Sprintf("Стройка века в стране %s провалилась: гекс (%d; %d) потерян, а вместе с ним — и чертежи", c.Name, order.TileQ, order.TileR))
		return
	}
	tile.Wonder = def.ID
	if def.Apply != nil {
		def.Apply(e, c)
	}
	c.LaughPoints += def.Laugh
	e.addCountryChronicle(c, fmt.Sprintf("Чудо света «%s» достроено в стране %s! %s", def.Title, c.Name, def.Description))
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: в стране %s достроено великое чудо «%s» — соседи спешат на экскурсию", c.Name, def.Title))
}

// aiWonders — ИИ закладывает чудеса, когда разбогател и дорос до эпохи.
func (e *Engine) aiWonders(c *Country) {
	if c == nil || c.ID == e.PlayerCountry || c.WonderOrder != nil || e.World == nil {
		return
	}
	if (e.Time/AIInterval+countryStagger(c.ID))%5 != 0 {
		return
	}
	for _, def := range wonderDefs {
		if c.Era < def.MinEra || c.Treasury < def.CostTreasury+350 {
			continue
		}
		for _, tile := range e.ownedLandTiles(c) {
			if tile.City < def.MinCity {
				continue
			}
			if e.StartWonder(c.ID, tile.Q, tile.R, def.ID) == nil {
				return
			}
		}
	}
}
