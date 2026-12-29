package simulation

import (
	"errors"
	"fmt"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// IdeaDef — национальная идея, которую страна выбирает при смене эпохи.
type IdeaDef struct {
	ID          string
	Name        string
	Description string
	Era         Era
	Modifiers   gamedata.Modifiers
}

var ideaDefs = []IdeaDef{
	// Бронзовый век.
	{
		ID: "bronze_arms", Name: "Бронзовое ополчение", Era: EraBronze,
		Description: "Каждый воин получает бронзовый шлем и меч: ополчение блестит на солнце и внушает соседям уважение пополам с завистью.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.12},
	},
	{
		ID: "bronze_irrigation", Name: "Ирригация", Era: EraBronze,
		Description: "Каналы и плотины отводят воду на поля: пшеница растёт как на дрожжах, а лягушки получают прописку.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"wheat": 0.12}},
	},
	{
		ID: "bronze_caravans", Name: "Караванные тропы", Era: EraBronze,
		Description: "Купеческие караваны связывают города: торговля и наука идут рука об руку, а верблюды жалуются на график.",
		Modifiers:   gamedata.Modifiers{TradeMult: 0.08, ResearchMult: 0.04},
	},
	// Античность.
	{
		ID: "antiquity_philosophy", Name: "Любовь к мудрости", Era: EraAntiquity,
		Description: "Философские школы и библиотеки превращают страну в центр учёности: спорят обо всём, включая, почему в таверне дорого пиво.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.12},
	},
	{
		ID: "antiquity_legions", Name: "Легионы", Era: EraAntiquity,
		Description: "Стройная пехота с щитами и железной дисциплиной: шаг в ногу, обед по команде, жалобы — только в письменном виде.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.15},
	},
	{
		ID: "antiquity_aqueducts", Name: "Акведуки", Era: EraAntiquity,
		Description: "Каменные водоводы поят города и мастерские: вода приходит сама, а камень и железо заметно дешевеют.",
		Modifiers:   gamedata.Modifiers{Production: map[string]float64{"stone": 0.1, "iron": 0.06}},
	},
	// Средневековье.
	{
		ID: "medieval_chivalry", Name: "Рыцарство", Era: EraMedieval,
		Description: "Тяжёлая конница и кодекс чести: войско крепче, знать довольна, а рыцари требуют, чтобы им открывали двери конюшен.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.12},
	},
	{
		ID: "medieval_guilds", Name: "Цеховые братства", Era: EraMedieval,
		Description: "Мастера объединяются в цехи: инструменты, ткани и торговля процветают, а секреты ремесла охраняются строже казны.",
		Modifiers: gamedata.Modifiers{
			Production: map[string]float64{"tools": 0.1, "cloth": 0.1},
			TradeMult:  0.04,
		},
	},
	{
		ID: "medieval_monasteries", Name: "Монастырская наука", Era: EraMedieval,
		Description: "Монахи переписывают книги и ведут хроники: знания не умирают, хотя почерк местами внушает опасения.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.12},
	},
	// Раннее Новое время.
	{
		ID: "early_mercantilism", Name: "Меркантилизм", Era: EraEarlyModern,
		Description: "Государство считает каждую монету, а потом пересчитывает ещё раз: торговля растёт, рудники работают на казну.",
		Modifiers: gamedata.Modifiers{
			TradeMult:  0.12,
			Production: map[string]float64{"iron": 0.05, "coal": 0.05},
		},
	},
	{
		ID: "early_artillery", Name: "Артиллерия", Era: EraEarlyModern,
		Description: "Пушки и мушкеты делают ополчение грозной силой: враг слышит салют раньше, чем видит знамёна.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.18},
	},
	{
		ID: "early_printing", Name: "Книжный бум", Era: EraEarlyModern,
		Description: "Типографии печатают книги для всех: грамотность и наука растут стремительно, а сплетни — ещё быстрее.",
		Modifiers:   gamedata.Modifiers{ResearchMult: 0.15},
	},
	// Индустриальная эра.
	{
		ID: "industrial_steam", Name: "Паровая держава", Era: EraIndustrial,
		Description: "Паровые машины в шахтах и цехах: уголь, сталь и машины — всему голова, а дым — всему одеяло.",
		Modifiers: gamedata.Modifiers{
			Production: map[string]float64{"coal": 0.12, "steel": 0.12, "machinery": 0.12},
			ArmyMult:   0.05,
		},
	},
	{
		ID: "industrial_banks", Name: "Промышленные банки", Era: EraIndustrial,
		Description: "Банки дают деньги заводам и купцам: торговля и наука ускоряются, а кредиторы вежливо напоминают о долге.",
		Modifiers:   gamedata.Modifiers{TradeMult: 0.12, ResearchMult: 0.05},
	},
	{
		ID: "industrial_staff", Name: "Генеральный штаб", Era: EraIndustrial,
		Description: "Планы кампаний, карты, железные дороги и запас сухарей для войск: армия становится сильнее и пунктуальнее.",
		Modifiers:   gamedata.Modifiers{ArmyMult: 0.2},
	},
}

// IdeaCatalog возвращает копию каталога национальных идей.
func IdeaCatalog() []IdeaDef {
	return append([]IdeaDef(nil), ideaDefs...)
}

// LookupIdea ищет идею по ID.
func LookupIdea(id string) (IdeaDef, bool) {
	for _, idea := range ideaDefs {
		if idea.ID == id {
			return idea, true
		}
	}
	return IdeaDef{}, false
}

// IdeasForEra возвращает варианты национальных идей для эпохи.
func IdeasForEra(era Era) []IdeaDef {
	var result []IdeaDef
	for _, idea := range ideaDefs {
		if idea.Era == era {
			result = append(result, idea)
		}
	}
	return result
}

// onEraAdvanced вызывается при переходе страны в новую эпоху: даёт выбор
// национальной идеи (игроку — через окно, ИИ — автоматически).
func (e *Engine) onEraAdvanced(c *Country, era Era) {
	if c == nil || len(IdeasForEra(era)) == 0 {
		return
	}
	// Если предыдущий выбор ещё не сделан, ИИ-страна (или старая эпоха)
	// не должна блокировать новый: сохраняем последнюю эпоху.
	c.PendingIdea = era.Key()
	e.addWorldNews(fmt.Sprintf("Страна %s вступает в новую эпоху: %s", c.Name, era.String()))
}

// PendingIdeaOptions возвращает варианты идеи для ожидающего выбора страны.
func (e *Engine) PendingIdeaOptions(countryID string) []IdeaDef {
	c, ok := e.Countries[countryID]
	if !ok || c.PendingIdea == "" {
		return nil
	}
	era, ok := ParseEra(c.PendingIdea)
	if !ok {
		return nil
	}
	return IdeasForEra(era)
}

// ChooseIdea выбирает национальную идею (индекс среди вариантов эпохи).
func (e *Engine) ChooseIdea(countryID string, index int) error {
	country, ok := e.Countries[countryID]
	if !ok {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if country.PendingIdea == "" {
		return errors.New("сейчас не нужно выбирать национальную идею")
	}
	era, ok := ParseEra(country.PendingIdea)
	if !ok {
		country.PendingIdea = ""
		return errors.New("неизвестная эпоха идеи")
	}
	options := IdeasForEra(era)
	if index < 0 || index >= len(options) {
		return errors.New("неверный вариант идеи")
	}
	idea := options[index]
	if !containsString(country.Ideas, idea.ID) {
		country.Ideas = append(country.Ideas, idea.ID)
	}
	country.PendingIdea = ""
	country.LaughPoints += 5
	e.addCountryChronicle(country, fmt.Sprintf("В стране %s выбрана национальная идея «%s»", country.Name, idea.Name))
	return nil
}

// processPendingIdeas: ИИ выбирает первую идею сам; игрок ждёт окна выбора.
func (e *Engine) processPendingIdeas(c *Country) {
	if c == nil || c.PendingIdea == "" || c.ID == e.PlayerCountry {
		return
	}
	if len(e.PendingIdeaOptions(c.ID)) == 0 {
		c.PendingIdea = ""
		return
	}
	_ = e.ChooseIdea(c.ID, 0)
}
