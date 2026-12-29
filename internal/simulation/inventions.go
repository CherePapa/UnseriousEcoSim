package simulation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Лаборатория абсурда: раз в N очков науки страна изобретает бесполезную,
// но чрезвычайно гордую собой штуку. Игрок решает — внедрить или сдать
// в архив курьёзов; ИИ внедряет всё сразу (он доверчивый).
const (
	InventionPointsThreshold = 90.0
	InventionCooldownDays    = 45
	InventionMaxKnown        = 3
	InventionProgressShare   = 0.2 // доля очков исследования, идущая в очки абсурда
)

// InventionDef — описание безумного изобретения.
type InventionDef struct {
	ID           string
	Title        string
	Description  string
	Quirk        string // смешной побочный эффект / комментарий
	MinEra       Era
	Mods         gamedata.Modifiers
	Bonus        string  // разовый эффект словами (смех, ресурсы и т.п.)
	Laugh        float64 // смех за внедрение
	ArchiveLaugh float64 // смех за отправку в архив
	Apply        func(e *Engine, c *Country)
}

var inventionDefs = []InventionDef{
	{
		ID: "stone_ipod", Title: "Каменный iPod", MinEra: EraStone,
		Description: "Валун с выдолбленным колёсиком. Революция в области переноски музыки: теперь её можно носить с собой, если хватит сил.",
		Quirk:       "Трескается при падении, но лицензия уже продана.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.02, Production: map[string]float64{"stone": -0.05}},
		Laugh:       4, ArchiveLaugh: 2,
	},
	{
		ID: "dinocar", Title: "Доисторичный автомобиль", MinEra: EraStone,
		Description: "Бревно с четырьмя колёсами из цельных пней. Едет медленнее пешехода, зато громче и солиднее.",
		Quirk:       "Вместо сигнала — скрип, который слышно в соседней стране.",
		Mods:        gamedata.Modifiers{TradeMult: 0.03, Production: map[string]float64{"wood": -0.06}},
		Laugh:       4, ArchiveLaugh: 2,
	},
	{
		ID: "model_club", Title: "Дубина модельная", MinEra: EraStone,
		Description: "Обычная дубина, но с резьбой по краям и гордым названием на ценнике. Дипломаты нервничают, но держатся.",
		Quirk:       "Страшно выглядит на переговорах — особенно если переговоры идут в пещере.",
		Mods:        gamedata.Modifiers{ArmyMult: 0.05, Production: map[string]float64{"wood": -0.05}},
		Laugh:       4, ArchiveLaugh: 2,
	},
	{
		ID: "cucumber_lighter", Title: "Спички из огурца", MinEra: EraStone,
		Description: "Сушёный огурец, который загорается при трении о другой сушёный огурец. Горит ровно один раз — как и обещали.",
		Quirk:       "Пахнет салатом, зато тёпло.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.04, Production: map[string]float64{"wheat": -0.04}},
		Laugh:       4, ArchiveLaugh: 2,
	},
	{
		ID: "mammoth_umbrella", Title: "Зонт от мамонта", MinEra: EraStone,
		Description: "Огромный зонт из шерсти и палок. От дождя не спасает, зато мамонт принимает его за родственника и уходит.",
		Quirk:       "Иногда уходит вместе с зонтом.",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"wool": 0.05}},
		Laugh:       4, ArchiveLaugh: 2,
	},
	{
		ID: "bronze_selfie", Title: "Бронзовое селфи", MinEra: EraBronze,
		Description: "Отлитая из бронзы собственная физиономия в натуральную величину. Устанавливается на площади, пугает голубей.",
		Quirk:       "Каждый второй памятник в стране — автопортрет.",
		Mods:        gamedata.Modifiers{TradeMult: 0.04},
		Laugh:       5, ArchiveLaugh: 2,
	},
	{
		ID: "square_wheel", Title: "Квадратное колесо", MinEra: EraBronze,
		Description: "Колесо, которое не катится, зато надёжно стоит на месте. Идеально для тех, кто никуда не собирается.",
		Quirk:       "Не катится — значит, не укатится.",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"stone": 0.06}, TradeMult: -0.03},
		Laugh:       5, ArchiveLaugh: 2,
	},
	{
		ID: "golden_plow", Title: "Золотая соха", MinEra: EraBronze,
		Description: "Соха из золота: пашет хуже железной, зато блестит так, что соседи завидуют и присылают послов.",
		Quirk:       "Дорогая в обслуживании, но очень фотогеничная.",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"wheat": 0.10, "iron": -0.04}},
		Laugh:       5, ArchiveLaugh: 2,
	},
	{
		ID: "cuneiform_wallpaper", Title: "Клинописные обои", MinEra: EraBronze,
		Description: "Стены, исписанные важными указами от пола до потолка. Гости читают вместо разговоров, хозяева гордятся.",
		Quirk:       "Через месяц обои устаревают морально, но не бумажно.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.05, Production: map[string]float64{"paper": 0.04}},
		Laugh:       5, ArchiveLaugh: 2,
	},
	{
		ID: "goose_yoga", Title: "Гусиная йога", MinEra: EraBronze,
		Description: "Комплекс упражнений, повторяющий позы гусей на лужайке. Гуси спокойнее, горожане гибче, нервы — как канаты.",
		Quirk:       "Главное — не пытаться повторить позу «гусь на воротах».",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"tea": 0.05}},
		Laugh:       4, ArchiveLaugh: 2,
	},
	{
		ID: "aqueduct_toy", Title: "Акведук для тараканов", MinEra: EraAntiquity,
		Description: "Миниатюрный акведук, по которому тараканы плавают в баню по расписанию. Санитария выросла, тараканы освоили навигацию.",
		Quirk:       "Питьевую воду теперь предпочитают брать из проверенных источников.",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"fish": 0.06}},
		Laugh:       5, ArchiveLaugh: 2,
	},
	{
		ID: "philosopher_pebble", Title: "Философский камешек", MinEra: EraAntiquity,
		Description: "Обычный голыш, который мудрецы объявили философским камнем. Превращает мысли в деньги, а деньги — в вопросы.",
		Quirk:       "На вопросы «где золото?» отвечает «внутри вас», и это почему-то не помогает.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.06, Production: map[string]float64{"stone": -0.03}},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "marble_ad", Title: "Мраморное объявление", MinEra: EraAntiquity,
		Description: "Глашатая заменили мраморной стелой с надписью «Новости чуть позже». Горожане читают её каждый день и не жалуются.",
		Quirk:       "Глашатай на пенсии, но всё ещё появляется на площади и вещает в пустоту.",
		Mods:        gamedata.Modifiers{TradeMult: 0.06},
		Laugh:       5, ArchiveLaugh: 3,
	},
	{
		ID: "bronze_battery", Title: "Бронзовая батарейка", MinEra: EraAntiquity,
		Description: "Бронзовый цилиндр с оливками внутри. Работает от оливок и пахнет соответственно, но светится в темноте.",
		Quirk:       "Электричество есть, а что с ним делать — придумывают уже третью эпоху.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.06, Production: map[string]float64{"wine": 0.04}},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "gothic_chimney", Title: "Готическая труба", MinEra: EraMedieval,
		Description: "Дымовая труба сложной стрельчатой формы. Дым идёт красиво, но не туда, а архитекторы плачут от счастья.",
		Quirk:       "Соседи думают, что это храм, и приходят молиться.",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"iron": 0.06, "wood": -0.04}},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "paper_armor", Title: "Бумажная броня", MinEra: EraMedieval,
		Description: "Комплект доспехов из прессованной бумаги. Лёгкая, дешёвая, одноразовая — как и большинство обещаний.",
		Quirk:       "Держит удар один раз, зато потом красиво горит.",
		Mods:        gamedata.Modifiers{ArmyMult: 0.04, Production: map[string]float64{"paper": 0.08}},
		Laugh:       5, ArchiveLaugh: 3,
	},
	{
		ID: "mouse_clock", Title: "Мышиные часы", MinEra: EraMedieval,
		Description: "Башенные часы, где вместо кукушки выбегает мышь. Боя нет, зато все смотрят на время и обсуждают мышь.",
		Quirk:       "Кот проверяет часы каждый час — строго по расписанию.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.05, Production: map[string]float64{"tea": 0.04}},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "lying_map", Title: "Карта, которая врёт", MinEra: EraMedieval,
		Description: "Карта с завышенными расстояниями до богатств и заниженными — до дома. Купцы идут за мечтой, караваны возвращаются не все.",
		Quirk:       "На полях приписка: «компас врёт вдвое убедительнее».",
		Mods:        gamedata.Modifiers{TradeMult: 0.08, ArmyMult: -0.04},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "gunpowder_pepper", Title: "Пороховой перец", MinEra: EraEarlyModern,
		Description: "Перец, который хранится в бочках с порохом и перенимает характер. Чихание на поле боя стало тактическим приёмом.",
		Quirk:       "Повара просят не путать. Солдаты уже перепутали.",
		Mods:        gamedata.Modifiers{ArmyMult: 0.06, Production: map[string]float64{"gunpowder": 0.08}},
		Laugh:       7, ArchiveLaugh: 3,
	},
	{
		ID: "gossip_press", Title: "Типография сплетен", MinEra: EraEarlyModern,
		Description: "Печатный станок, который выходит в тираж быстрее, чем происходят новости. В газете уже написали, что вы это прочитали.",
		Quirk:       "Редакция утверждает, что всё совпало случайно.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.05, TradeMult: 0.03},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "coffee_pendulum", Title: "Кофейный маятник", MinEra: EraEarlyModern,
		Description: "Часы, весы которых работают только после чашки кофе. Точность выросла, дрожь в руках — тоже.",
		Quirk:       "Бодрит даже механизмы.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.08, Production: map[string]float64{"tea": 0.04}},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "fly_monocle", Title: "Монокль для мухи", MinEra: EraEarlyModern,
		Description: "Крошечный стеклянный монокль, подвешенный мухе на верёвочке. Муха стала выглядеть учёной и мычит по-латыни.",
		Quirk:       "Практической пользы нет, зато на портретах очень убедительно.",
		Mods:        gamedata.Modifiers{ResearchMult: 0.04, TradeMult: 0.04},
		Laugh:       6, ArchiveLaugh: 3,
	},
	{
		ID: "steam_kettle", Title: "Паровой чайник", MinEra: EraIndustrial,
		Description: "Чайник с паровым двигателем. Свистит громче любого завода и обижается, когда его называют чайником.",
		Quirk:       "Закипает за две секунды и остывает за одну.",
		Mods:        gamedata.Modifiers{Production: map[string]float64{"coal": 0.10, "tea": 0.06}},
		Laugh:       7, ArchiveLaugh: 3,
	},
	{
		ID: "gossip_telegraph", Title: "Телеграф для сплетен", MinEra: EraIndustrial,
		Description: "Телеграф, передающий только сплетни. Новости доходят раньше, чем их придумали, а опровержения — ещё раньше.",
		Quirk:       "Оператор клянётся, что слышал это от телеграфа.",
		Mods:        gamedata.Modifiers{TradeMult: 0.08, ResearchMult: 0.04},
		Laugh:       7, ArchiveLaugh: 3,
	},
}

// InventionCatalog возвращает копию каталога безумных изобретений.
func InventionCatalog() []InventionDef {
	return append([]InventionDef(nil), inventionDefs...)
}

// LookupInvention ищет изобретение по ID.
func LookupInvention(id string) (InventionDef, bool) {
	for _, def := range inventionDefs {
		if def.ID == id {
			return def, true
		}
	}
	return InventionDef{}, false
}

// InventionEffect — человекочитаемое описание эффекта изобретения.
func InventionEffect(def InventionDef) string {
	parts := make([]string, 0, 2)
	if mods := DescribeModifiers(def.Mods); mods != "" {
		parts = append(parts, mods)
	}
	if def.Bonus != "" {
		parts = append(parts, def.Bonus)
	}
	if len(parts) == 0 {
		return "чистое удовольствие"
	}
	return strings.Join(parts, "; ")
}

// processInventions начисляет очки абсурда и открывает новые безумные
// изобретения. Игрок решает судьбу каждого; ИИ внедряет их сразу.
func (e *Engine) processInventions(c *Country) {
	if c == nil || e.PlayerCountry == "" {
		return
	}
	if c.InventionCooldown > 0 {
		c.InventionCooldown--
	}
	c.InventionPoints += e.ResearchPerTick(c) * InventionProgressShare
	if c.InventionCooldown > 0 || c.InventionPoints < InventionPointsThreshold {
		return
	}
	if c.ID == e.PlayerCountry && len(c.KnownInventions) >= InventionMaxKnown {
		return
	}
	candidates := make([]InventionDef, 0, len(inventionDefs))
	for _, def := range inventionDefs {
		if c.Era < def.MinEra {
			continue
		}
		if containsString(c.Inventions, def.ID) || containsString(c.KnownInventions, def.ID) || containsString(c.ArchivedInventions, def.ID) {
			continue
		}
		candidates = append(candidates, def)
	}
	if len(candidates) == 0 {
		return
	}
	def := candidates[e.randIntn(len(candidates))]
	c.InventionPoints -= InventionPointsThreshold
	if c.InventionPoints < 0 {
		c.InventionPoints = 0
	}
	c.InventionCooldown = InventionCooldownDays
	c.KnownInventions = append(c.KnownInventions, def.ID)
	c.LaughPoints += 2
	e.addCountryChronicle(c, fmt.Sprintf("Лаборатория абсурда страны %s изобрела «%s»: %s", c.Name, def.Title, def.Description))
	if c.ID != e.PlayerCountry {
		e.implementInvention(c, def)
	}
}

func (e *Engine) implementInvention(c *Country, def InventionDef) {
	c.KnownInventions = removeString(c.KnownInventions, def.ID)
	if !containsString(c.Inventions, def.ID) {
		c.Inventions = append(c.Inventions, def.ID)
	}
	if def.Apply != nil {
		def.Apply(e, c)
	}
	c.LaughPoints += def.Laugh
	e.addCountryChronicle(c, fmt.Sprintf("В стране %s внедрено изобретение «%s» (%s)", c.Name, def.Title, def.Quirk))
}

func (e *Engine) archiveInvention(c *Country, def InventionDef) {
	c.KnownInventions = removeString(c.KnownInventions, def.ID)
	if !containsString(c.ArchivedInventions, def.ID) {
		c.ArchivedInventions = append(c.ArchivedInventions, def.ID)
	}
	laugh := def.ArchiveLaugh
	if laugh <= 0 {
		laugh = 2
	}
	c.LaughPoints += laugh
	e.addCountryChronicle(c, fmt.Sprintf("Изобретение «%s» в стране %s сдано в архив курьёзов: %s", def.Title, c.Name, def.Quirk))
}

// ResolveInvention — решение игрока по изобретению: внедрить (accept=true)
// или сдать в архив курьёзов.
func (e *Engine) ResolveInvention(countryID, inventionID string, accept bool) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	def, ok := LookupInvention(inventionID)
	if !ok {
		return fmt.Errorf("unknown invention %q", inventionID)
	}
	if !containsString(c.KnownInventions, inventionID) {
		return errors.New("это изобретение не ждёт решения")
	}
	if accept {
		e.implementInvention(c, def)
	} else {
		e.archiveInvention(c, def)
	}
	return nil
}
