package simulation

import (
	"fmt"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// ---------- Чудеса и аномалии на гексах ----------

// FeatureDef — редкое чудо природы на гексе.
type FeatureDef struct {
	ID           string
	Title        string
	Description  string
	YieldBonus   map[string]float64
	LaughPerTick float64
}

var featureDefs = []FeatureDef{
	{
		ID: "cat_mountain", Title: "Гора, похожая на кота",
		Description:  "Местные клянутся, что гора мурлычет в непогоду.",
		YieldBonus:   map[string]float64{"wool": 1},
		LaughPerTick: 0.05,
	},
	{
		ID: "singing_cave", Title: "Поющая пещера",
		Description:  "Эхо в пещере складывается в мелодию — учёные и поэты в восторге.",
		LaughPerTick: 0.12,
	},
	{
		ID: "eternal_rain", Title: "Поле вечного дождя",
		Description:  "Здесь всегда моросит, и пшеница растёт как на дрожжах.",
		YieldBonus:   map[string]float64{"wheat": 2},
		LaughPerTick: 0.03,
	},
	{
		ID: "honey_spring", Title: "Медовый источник",
		Description:  "Из-под земли бьёт сладкая вода.",
		YieldBonus:   map[string]float64{"tea": 1, "wheat": 1},
		LaughPerTick: 0.06,
	},
	{
		ID: "ringing_iron", Title: "Звенящая руда",
		Description:  "Руда здесь звенит под киркой — кузнецы счастливы.",
		YieldBonus:   map[string]float64{"iron": 1},
		LaughPerTick: 0.04,
	},
	{
		ID: "whispering_forest", Title: "Шепчущий лес",
		Description:  "Деревья перешёптываются, и лесорубы не решаются рубить лишнего.",
		YieldBonus:   map[string]float64{"wood": 1, "wool": 1},
		LaughPerTick: 0.05,
	},
	{
		ID: "laughing_geyser", Title: "Хохочущий гейзер",
		Description:  "Гейзер фыркает так, что нельзя не засмеяться.",
		LaughPerTick: 0.2,
	},
	{
		ID: "dancing_stones", Title: "Пляшущие камни",
		Description:  "Камни качаются на ветру и будто показывают, где рыть уголь.",
		YieldBonus:   map[string]float64{"coal": 1},
		LaughPerTick: 0.04,
	},
}

// Features возвращает копию каталога чудес природы.
func Features() []FeatureDef {
	return append([]FeatureDef(nil), featureDefs...)
}

// LookupFeature ищет чудо природы по ID.
func LookupFeature(id string) (FeatureDef, bool) {
	for _, f := range featureDefs {
		if f.ID == id {
			return f, true
		}
	}
	return FeatureDef{}, false
}

// ---------- Дары племён ----------

// TribeGiftDef — особенность племени, которую страна перенимает,
// присоединив его (или долго торгуя с ним).
type TribeGiftDef struct {
	ID          string
	Title       string
	Description string
	Modifiers   gamedata.Modifiers
}

var tribeGiftDefs = []TribeGiftDef{
	{
		ID: "steppe_wind", Title: "Степной ветер",
		Description: "Кони и простор научили народ выносливости.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wool": 0.06}, ArmyMult: 0.03},
	},
	{
		ID: "forest_ear", Title: "Лесное чутьё",
		Description: "Лесники слышат, где дерево суше и крепче.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wood": 0.08}},
	},
	{
		ID: "river_fishers", Title: "Речные рыбаки",
		Description: "Знают каждый омут и каждую отмель.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wheat": 0.05, "tea": 0.05}},
	},
	{
		ID: "stone_blood", Title: "Каменная кровь",
		Description: "Рудокопы с молоком матери впитали любовь к железу.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"iron": 0.06}},
	},
	{
		ID: "fire_dancers", Title: "Огненные пляски",
		Description: "Праздники у костра объединяют народ и дарят смех.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.03, Production: map[string]float64{"beer": 0.05}},
	},
	{
		ID: "night_riders", Title: "Ночные наездники",
		Description: "Умеют воевать в темноте и не боятся засад.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.08},
	},
	{
		ID: "herb_healers", Title: "Травники",
		Description: "Знают, какой отвар лечит, а какой веселит.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.05, Production: map[string]float64{"medicine": 0.06}},
	},
	{
		ID: "stargazers", Title: "Звездочёты",
		Description: "Читают по звёздам и любят задавать вопросы.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.06},
	},
	{
		ID: "clay_masters", Title: "Гончары-самоучки",
		Description: "Лепить горшки умеют даже гуси — главное, не спрашивать, откуда глина.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"pottery": 0.08}},
	},
	{
		ID: "bone_carvers", Title: "Резчики по кости",
		Description: "Из кости, дерева и упрямства выходит отличный инструмент.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"tools": 0.06}},
	},
	{
		ID: "beast_tamers", Title: "Укротители зверей",
		Description: "Их овцы идут в бой строем, а гуси — так и вовсе с песней.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wool": 0.07}, ArmyMult: 0.02},
	},
	{
		ID: "smoke_priests", Title: "Дымные жрецы",
		Description: "Смотрят на огонь и видят то, что не снилось даже писцам.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.04, Production: map[string]float64{"beer": 0.05}},
	},
}

// TribeGifts возвращает копию каталога даров племён.
func TribeGifts() []TribeGiftDef {
	return append([]TribeGiftDef(nil), tribeGiftDefs...)
}

// LookupTribeGift ищет дар племени по ID.
func LookupTribeGift(id string) (TribeGiftDef, bool) {
	for _, g := range tribeGiftDefs {
		if g.ID == id {
			return g, true
		}
	}
	return TribeGiftDef{}, false
}

// acquireTribeGift: страна перенимает особенность присоединённого племени.
func (e *Engine) acquireTribeGift(country *Country, tribe *Tribe) {
	if country == nil || tribe == nil || tribe.Gift == "" {
		return
	}
	if containsString(country.TribeGifts, tribe.Gift) {
		return
	}
	gift, ok := LookupTribeGift(tribe.Gift)
	if !ok {
		return
	}
	country.TribeGifts = append(country.TribeGifts, tribe.Gift)
	country.LaughPoints += 4
	e.addChronicle(fmt.Sprintf("Страна %s переняла обычай племени «%s»: %s", country.Name, tribe.Name, gift.Title))
}
