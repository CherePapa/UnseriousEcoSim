package simulation

import "fmt"

// AchievementDef — достижение страны (коллекция и поводы для смеха).
type AchievementDef struct {
	ID          string
	Title       string
	Description string
	Laugh       float64
	Check       func(e *Engine, c *Country) bool
}

var achievementDefs = []AchievementDef{
	{
		ID: "first_knowledge", Title: "Первые знания", Description: "Изучить первую технологию", Laugh: 2,
		Check: func(e *Engine, c *Country) bool { return len(c.Techs) >= 1 },
	},
	{
		ID: "builder", Title: "Стройка века", Description: "Иметь 5 построек", Laugh: 3,
		Check: func(e *Engine, c *Country) bool { return e.countAllBuildings(c.ID) >= 5 },
	},
	{
		ID: "architect", Title: "Архитектор", Description: "Построить здание III уровня", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return e.hasBuildingLevel(c.ID, 3) },
	},
	{
		ID: "patron_science", Title: "Меценат науки", Description: "Изучить 25 технологий", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return len(c.Techs) >= 25 },
	},
	{
		ID: "mutant", Title: "Народ-мутант", Description: "Найти 5 мутаций", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return len(c.Mutations) >= 5 },
	},
	{
		ID: "collector", Title: "Коллекционер даров", Description: "Перенять все 8 даров племён", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.TribeGifts) >= len(TribeGifts()) },
	},
	{
		ID: "joker", Title: "Шутник", Description: "Набрать 100 очков смеха", Laugh: 2,
		Check: func(e *Engine, c *Country) bool { return c.LaughPoints >= 100 },
	},
	{
		ID: "audience_favorite", Title: "Любимец публики", Description: "Набрать 500 очков смеха", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.LaughPoints >= 500 },
	},
	{
		ID: "lawgiver", Title: "Законодатель", Description: "Принять 5 законов (часть можно заменить)", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return len(c.Laws) >= 5 },
	},
	{
		ID: "diplomat", Title: "Дипломат", Description: "Иметь 5 союзников и торговых партнёров", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return e.diplomaticPartnersCount(c) >= 5 },
	},
	{
		ID: "conqueror", Title: "Завоеватель", Description: "Контролировать 10 гексов", Laugh: 5,
		Check: func(e *Engine, c *Country) bool {
			return e.World != nil && len(e.World.TilesByOwner(c.ID)) >= 10
		},
	},
	{
		ID: "city_builder", Title: "Градоначальник", Description: "Вырастить город III уровня", Laugh: 4,
		Check: func(e *Engine, c *Country) bool {
			if e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile.City >= 3 {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "patron_arts", Title: "Покровитель муз", Description: "Приютить двух великих людей", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return len(c.GreatPeople) >= 2 },
	},
	{
		ID: "crisis_manager", Title: "Кризис-менеджер", Description: "Пережить 3 кризиса", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.CrisesSurvived >= 3 },
	},
	{
		ID: "goose_diplomat", Title: "Гусь мира", Description: "Заключить мир с трофейным гусем", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.GooseDays > 0 },
	},
	{
		ID: "twice_bitten", Title: "Дважды битый", Description: "Пережить унизительный мир с «Доской позора»", Laugh: 4,
		Check: func(e *Engine, c *Country) bool {
			return c.Ruler != nil && c.Ruler.Epithet == "Дважды битый"
		},
	},
	{
		ID: "cat_president", Title: "Кот-президент", Description: "Посадить на трон кота Барсика", Laugh: 5,
		Check: func(e *Engine, c *Country) bool {
			return c.Ruler != nil && c.Ruler.Quirk == "cat_ruler"
		},
	},
	{
		ID: "chat_star", Title: "Душа чата", Description: "Собрать против себя соседский чат из 2+ стран", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return len(e.ChatMembers(c.ID)) >= 2 },
	},
	{
		ID: "tax_dragon", Title: "Дракон казны", Description: "Ввести драконовскую налоговую ставку и накопить 500 казны", Laugh: 5,
		Check: func(e *Engine, c *Country) bool {
			return NormalizeTaxRate(c.TaxRate) == TaxDraconian && c.Treasury >= 500
		},
	},
	{
		ID: "pop_boom", Title: "Демографический бум", Description: "Вырастить население страны до 30 000 душ", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.Population >= 30000 },
	},
	{
		ID: "middle_class", Title: "Средний класс", Description: "Довести долю рабочих и предпринимателей до 25% населения", Laugh: 5,
		Check: func(e *Engine, c *Country) bool {
			if c.Population <= 0 {
				return false
			}
			middle := EstatePopulation(c, "workers") + EstatePopulation(c, "capitalists")
			return middle*4 >= c.Population
		},
	},
	{
		ID: "first_invention", Title: "Безумный изобретатель", Description: "Внедрить первое безумное изобретение", Laugh: 3,
		Check: func(e *Engine, c *Country) bool { return len(c.Inventions) >= 1 },
	},
	{
		ID: "inventor_5", Title: "Кулибин абсурда", Description: "Внедрить 5 безумных изобретений", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return len(c.Inventions) >= 5 },
	},
	{
		ID: "archivist", Title: "Смотритель курьёзов", Description: "Сдать 3 изобретения в архив курьёзов", Laugh: 3,
		Check: func(e *Engine, c *Country) bool { return len(c.ArchivedInventions) >= 3 },
	},
	{
		ID: "festival_lover", Title: "Душа праздника", Description: "Устроить 3 праздника", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.FestivalsHeld >= 3 },
	},
	{
		ID: "wonder_builder", Title: "Строитель чудес", Description: "Достроить великое чудо света", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return e.CountryWonders(c.ID) >= 1 },
	},
	{
		ID: "wonders_3", Title: "Три чуда света", Description: "Построить 3 великих чуда", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return e.CountryWonders(c.ID) >= 3 },
	},
	{
		ID: "councilor", Title: "Парламентарий", Description: "Провести через Совет сословий 3 реформы", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.CouncilApproved >= 3 },
	},
	{
		ID: "first_loan", Title: "Первый кредит", Description: "Взять первый кредит в банке", Laugh: 2,
		Check: func(e *Engine, c *Country) bool { return c.LoansTaken >= 1 },
	},
	{
		ID: "debt_free", Title: "Долг чести", Description: "Полностью погасить кредит", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.LoansRepaid >= 1 },
	},
	{
		ID: "court_full", Title: "Полный двор", Description: "Занять все четыре придворные должности", Laugh: 5,
		Check: func(e *Engine, c *Country) bool {
			filled := 0
			for _, slot := range CourtSlots() {
				if e.CourtierInSlot(c, slot.ID) != nil {
					filled++
				}
			}
			return filled >= len(CourtSlots())
		},
	},
	{
		ID: "spy_first", Title: "Разведчик", Description: "Провести первую успешную шпионскую операцию", Laugh: 3,
		Check: func(e *Engine, c *Country) bool { return c.SpySuccesses >= 1 },
	},
	{
		ID: "spymaster", Title: "Мастер шпионажа", Description: "Провести 5 успешных шпионских операций", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.SpySuccesses >= 5 },
	},
	{
		ID: "first_expedition", Title: "Первооткрыватель", Description: "Завершить первую экспедицию", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.ExpeditionsDone >= 1 },
	},
	{
		ID: "all_relics", Title: "Кунсткамера", Description: "Собрать все 6 диковин из дальних стран", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.Relics) >= len(ExpeditionCatalog()) },
	},
	{
		ID: "first_vassal", Title: "Сюзерен", Description: "Принять присягу первого вассала", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return len(e.vassalsOf(c.ID)) >= 1 },
	},
	{
		ID: "annex_vassal", Title: "Собиратель земель", Description: "Мирно присоединить интегрированного вассала", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.AnnexedVassals >= 1 },
	},
	{
		ID: "royal_marriage", Title: "Династический союз", Description: "Заключить первый династический брак", Laugh: 3,
		Check: func(e *Engine, c *Country) bool { return len(c.RoyalTies) >= 1 },
	},
	{
		ID: "marriage_master", Title: "Сват века", Description: "Породниться с тремя державами", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return len(c.RoyalTies) >= 3 },
	},
	{
		ID: "congress_vote", Title: "Голос в Конгрессе", Description: "Проголосовать на Великом конгрессе", Laugh: 3,
		Check: func(e *Engine, c *Country) bool { return c.CongressVotes >= 1 },
	},
	{
		ID: "congress_wins", Title: "Законодатель мира", Description: "Выиграть 3 голосования на Великом конгрессе", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.CongressWins >= 3 },
	},
	{
		ID: "city_lord", Title: "Градоначальник", Description: "Построить первое городское здание сословия", Laugh: 4,
		Check: func(e *Engine, c *Country) bool {
			if e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile != nil && len(tile.CityBuildings) > 0 {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "city_garden", Title: "Город-сад", Description: "Построить город III уровня с тремя городскими зданиями", Laugh: 6,
		Check: func(e *Engine, c *Country) bool {
			if e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile != nil && tile.City >= 3 && len(tile.CityBuildings) >= 3 {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "all_estates_city", Title: "Все сословия в городе", Description: "Построить городские здания всех шести сословий", Laugh: 6,
		Check: func(e *Engine, c *Country) bool {
			if e.World == nil {
				return false
			}
			estates := map[string]bool{}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile == nil {
					continue
				}
				for _, id := range tile.CityBuildings {
					if def, ok := LookupCityBuilding(id); ok && def.Estate != "" {
						estates[def.Estate] = true
					}
				}
			}
			return len(estates) >= 6
		},
	},
	{
		ID: "council_petitions", Title: "Совет да любовь", Description: "Провести через Совет сословий 3 петиции", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.CouncilPetitions >= 3 },
	},
	{
		ID: "battle_thunder", Title: "Гроза флажков", Description: "Выиграть 3 битвы", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.BattlesWon >= 3 },
	},
	{
		ID: "goose_shout", Title: "Гусиный клич", Description: "Применить «Гусиный клич» в битве", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.GooseShouts >= 1 },
	},
	{
		ID: "pyrrhic", Title: "Пиррова победа", Description: "Победить в битве, потеряв больше половины своих сил", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.PyrrhicWins >= 1 },
	},
	{
		ID: "battle_command", Title: "Полководец", Description: "Победить в битве, где враг был сильнее хотя бы в 1.25 раза", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.OutnumberedWins >= 1 },
	},
	{
		ID: "dynasty_founder", Title: "Основатель династии", Description: "Поднять престиж правящего дома до 70", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.DynastyPrestige >= 70 },
	},
	{
		ID: "blood_on_throne", Title: "Кровь на троне", Description: "Пережить три смены правителя", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.RulerChanges >= 3 },
	},
	{
		ID: "regent_goose", Title: "Регент-гусь", Description: "Успешно пережить регентство при малолетнем правителе", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.RegenciesSurvived >= 1 },
	},
	{
		ID: "first_union", Title: "Две короны", Description: "Заключить первую личную унию", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.UnionsFormed >= 1 },
	},
	{
		ID: "union_master", Title: "Три короны", Description: "Заключить три личные унии", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.UnionsFormed >= 3 },
	},
	{
		ID: "crown_without_blood", Title: "Корона без крови", Description: "Мирно присоединить интегрированную личную унию", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.AnnexedUnions >= 1 },
	},
	{
		ID: "plot_foiler", Title: "Куда смотрит канцелярия", Description: "Раскрыть три заговора претендентов", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.PlotsFoiled >= 3 },
	},
	{
		ID: "heir_educated", Title: "Наследник века", Description: "Дать наследнику воспитание", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.HeirsEducated >= 1 },
	},
	{
		ID: "world_dynasty", Title: "Мировая династия", Description: "Посадить правителей своего дома на троны трёх держав", Laugh: 8,
		Check: func(e *Engine, c *Country) bool {
			if c == nil || c.Ruler == nil {
				return false
			}
			house := RulerDynasty(c.Ruler)
			n := 0
			for _, id := range e.CountryIDs() {
				other := e.Countries[id]
				if other != nil && other.Ruler != nil && RulerDynasty(other.Ruler) == house {
					n++
				}
			}
			return n >= 3
		},
	},
	{
		ID: "stone_first_fire", Title: "Первый огонь", Description: "Довести страну до стадии «Родовая община»", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.StoneReady && (c.StoneStage >= 1 || c.Era > EraStone) },
	},
	{
		ID: "stone_mammoth_tamer", Title: "Укротитель мамонтов", Description: "Добыть бивень мамонта на великой охоте", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return containsString(c.StoneTrophies, "mammoth_tusk") },
	},
	{
		ID: "stone_cave_picasso", Title: "Пещерный Пикассо", Description: "Найти все 8 наскальных рисунков", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.StoneMurals) >= 8 },
	},
	{
		ID: "stone_voice_tribes", Title: "Голос племён", Description: "Породниться с двумя племенами", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.StoneKinTribes >= 2 },
	},
	{
		ID: "stone_chief_chiefs", Title: "Вождь вождей", Description: "Достичь стадии «Вождество»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.StoneReady && (c.StoneStage >= 3 || c.Era > EraStone) },
	},
	{
		ID: "stone_totem_goose", Title: "Тотемный гусь", Description: "Выбрать тотемом Великого Гуся", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.StoneReady && c.StoneTotem == "great_goose" },
	},
	{
		ID: "stone_hearth_keeper", Title: "Хранитель очага", Description: "Провести 5 обрядов шамана", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.StoneRitualsDone >= 5 },
	},
	{
		ID: "stone_legend_camp", Title: "Легенда стойбища", Description: "Успешно завершить 3 великие охоты", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.StoneHuntsDone >= 3 },
	},
	{
		ID: "bronze_first", Title: "Бронзовый век", Description: "Вступить в стадию «Города-государства»", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.BronzeReady && (c.BronzeStage >= 1 || c.Era > EraBronze) },
	},
	{
		ID: "bronze_scribe", Title: "Царский писец", Description: "Вписать 4 клинописные таблички", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return len(c.BronzeTablets) >= 4 },
	},
	{
		ID: "bronze_library", Title: "Дом табличек", Description: "Вписать все 8 клинописных табличек", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.BronzeTablets) >= 8 },
	},
	{
		ID: "bronze_charioteer", Title: "Колесничий", Description: "Построить 3 колесницы", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.BronzeChariots >= 3 },
	},
	{
		ID: "bronze_caravan_master", Title: "Купец дальних дорог", Description: "Успешно провести 3 каравана", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.BronzeCaravansDone >= 3 },
	},
	{
		ID: "bronze_kingdom", Title: "Первая держава", Description: "Достичь стадии «Первая держава»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.BronzeReady && (c.BronzeStage >= 3 || c.Era > EraBronze) },
	},
	{
		ID: "bronze_parade", Title: "Смотр колесниц", Description: "Устроить смотр колесниц", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.BronzeParades >= 1 },
	},
	{
		ID: "bronze_ziggurat", Title: "Строитель зиккурата", Description: "Построить чудо Бронзового века («Зиккурат Великого Гуся» или «Колесницу Солнца»)", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			if e == nil || e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile != nil && (tile.Wonder == "goose_ziggurat" || tile.Wonder == "sun_chariot") {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "antiquity_first", Title: "Античный мир", Description: "Вступить в стадию «Расцвет полисов»", Laugh: 4,
		Check: func(e *Engine, c *Country) bool {
			return c.AntiquityReady && (c.AntiquityStage >= 1 || c.Era > EraAntiquity)
		},
	},
	{
		ID: "antiquity_school", Title: "Любимец философов", Description: "Выбрать философскую школу в Античности", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.AntiquityReady && c.AntiquitySchool != "" },
	},
	{
		ID: "antiquity_patron", Title: "Меценат", Description: "Создать 4 мраморных шедевра", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return len(c.AntiquityMonuments) >= 4 },
	},
	{
		ID: "antiquity_museum", Title: "Музей античности", Description: "Создать все 8 мраморных шедевров", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.AntiquityMonuments) >= 8 },
	},
	{
		ID: "antiquity_empire", Title: "Империя", Description: "Достичь стадии «Империя»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			return c.AntiquityReady && (c.AntiquityStage >= 3 || c.Era > EraAntiquity)
		},
	},
	{
		ID: "antiquity_triumph", Title: "Триумфатор", Description: "Устроить триумф в Античности", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.AntiquityTriumphs >= 1 },
	},
	{
		ID: "antiquity_ambassador", Title: "Великий посол", Description: "Успешно провести 3 великих посольства", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.AntiquityEmbassiesDone >= 3 },
	},
	{
		ID: "antiquity_wonder", Title: "Чудо античности", Description: "Построить «Колизей Гусебей» или «Академию Гусей»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			if e == nil || e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile != nil && (tile.Wonder == "goose_colosseum" || tile.Wonder == "academy_goose") {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "medieval_first", Title: "Средневековый рассвет", Description: "Вступить в стадию «Зрелое Средневековье»", Laugh: 4,
		Check: func(e *Engine, c *Country) bool {
			return c.MedievalReady && (c.MedievalStage >= 1 || c.Era > EraMedieval)
		},
	},
	{
		ID: "medieval_path", Title: "Выбор короны", Description: "Выбрать путь короны в Средневековье", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.MedievalReady && c.MedievalPath != "" },
	},
	{
		ID: "medieval_castellan", Title: "Строитель замков", Description: "Возвести 4 твердыни", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return len(c.MedievalKeeps) >= 4 },
	},
	{
		ID: "medieval_citadel", Title: "Цитадель эпохи", Description: "Возвести все 8 твердынь", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.MedievalKeeps) >= 8 },
	},
	{
		ID: "medieval_late", Title: "Позднее Средневековье", Description: "Достичь стадии «Позднее Средневековье»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			return c.MedievalReady && (c.MedievalStage >= 3 || c.Era > EraMedieval)
		},
	},
	{
		ID: "medieval_tournament", Title: "Победитель турниров", Description: "Провести турнир в Средневековье", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.MedievalTournaments >= 1 },
	},
	{
		ID: "medieval_fair", Title: "Купец-удалец", Description: "Успешно провести 3 великие ярмарки", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.MedievalFairsDone >= 3 },
	},
	{
		ID: "medieval_plague", Title: "Переживший мор", Description: "Пережить эпидемию Чёрной смерти", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.PlagueSurvived >= 1 },
	},
	{
		ID: "earlymodern_first", Title: "Порох и типографии", Description: "Вступить в стадию «Абсолютизм»", Laugh: 4,
		Check: func(e *Engine, c *Country) bool {
			return c.EarlyModernReady && (c.EarlyModernStage >= 1 || c.Era > EraEarlyModern)
		},
	},
	{
		ID: "earlymodern_path", Title: "Путь развития", Description: "Выбрать путь развития в Раннем Новом времени", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.EarlyModernReady && c.EarlyModernPath != "" },
	},
	{
		ID: "earlymodern_heresy", Title: "Вопрос веры", Description: "Выбрать стойкость к ереси", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.EarlyModernReady && c.HeresyStance != "" },
	},
	{
		ID: "earlymodern_inst_4", Title: "Меценат наук", Description: "Учредить 4 института", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return len(c.EarlyModernInstitutions) >= 4 },
	},
	{
		ID: "earlymodern_inst_8", Title: "Эпоха разума", Description: "Учредить все 8 институтов", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.EarlyModernInstitutions) >= 8 },
	},
	{
		ID: "earlymodern_late", Title: "Просвещённый век", Description: "Достичь стадии «Просвещённый век»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			return c.EarlyModernReady && (c.EarlyModernStage >= 3 || c.Era > EraEarlyModern)
		},
	},
	{
		ID: "earlymodern_expedition", Title: "Колумб в перьях", Description: "Провести 3 успешные колониальные экспедиции", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.EarlyModernExpeditionsDone >= 3 },
	},
	{
		ID: "earlymodern_wonder", Title: "Чудо Нового времени", Description: "Построить «Пороховую башню» или «Гусиную биржу»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			if e == nil || e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile != nil && (tile.Wonder == "powder_tower" || tile.Wonder == "goose_exchange") {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "power_first_purge", Title: "Чистые руки", Description: "Провести чистку аппарата", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.PowerActionsDone["purge"] >= 1 },
	},
	{
		ID: "power_transparent", Title: "Прозрачная власть", Description: "Снизить коррупцию до 5% и ниже", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.PowerReady && c.Corruption <= 5 },
	},
	{
		ID: "power_iron_hand", Title: "Твёрдая рука", Description: "Подавить смуту 3 раза", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.PowerActionsDone["suppress"] >= 3 },
	},
	{
		ID: "power_orator", Title: "Златоуст", Description: "Обратиться к народу 5 раз", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.PowerActionsDone["speech"] >= 5 },
	},
	{
		ID: "power_calm", Title: "Тишь да гладь", Description: "К 60-му дню удержать смуту ≤ 1% и коррупцию ≤ 20%", Laugh: 6,
		Check: func(e *Engine, c *Country) bool {
			return c.PowerReady && e != nil && e.Time >= 60 && c.Turmoil <= 1 && c.Corruption <= 20
		},
	},
	{
		ID: "power_revolution", Title: "Пережить революцию", Description: "Пережить революцию в своей стране", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.Revolutions >= 1 },
	},
	{
		ID: "power_lawgiver", Title: "Законодатель власти", Description: "Принять 2 закона из группы «Власть и смута»", Laugh: 6,
		Check: func(e *Engine, c *Country) bool {
			n := 0
			for _, id := range c.Laws {
				if law, ok := LookupLaw(id); ok && law.Group == "power_laws" {
					n++
				}
			}
			return n >= 2
		},
	},
	{
		ID: "power_strong", Title: "Крепкая власть", Description: "К 150-му дню удержать смуту ≤ 10% и коррупцию ≤ 25% без революций", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			return c.PowerReady && e != nil && e.Time >= 150 && c.Turmoil <= 10 && c.Corruption <= 25 && c.Revolutions == 0
		},
	},
	{
		ID: "industrial_first", Title: "Пар и сталь", Description: "Вступить в стадию «Фабричный век»", Laugh: 4,
		Check: func(e *Engine, c *Country) bool {
			return c.IndustrialReady && c.Era >= EraIndustrial && (c.IndustrialStage >= 1)
		},
	},
	{
		ID: "industrial_path", Title: "Промышленный путь", Description: "Выбрать путь развития в Индустриальную эру", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.IndustrialReady && c.IndustrialPath != "" },
	},
	{
		ID: "industrial_labor", Title: "Рабочий вопрос", Description: "Выбрать стойкость к рабочему движению", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.IndustrialReady && c.LaborStance != "" },
	},
	{
		ID: "industrial_ent_4", Title: "Капитал и труд", Description: "Построить 4 предприятия", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return len(c.IndustrialEnterprises) >= 4 },
	},
	{
		ID: "industrial_ent_8", Title: "Индустриальный гигант", Description: "Построить все 8 предприятий", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return len(c.IndustrialEnterprises) >= 8 },
	},
	{
		ID: "industrial_late", Title: "Всемирная мастерская", Description: "Достичь стадии «Всемирная мастерская»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			return c.IndustrialReady && c.Era >= EraIndustrial && c.IndustrialStage >= 3
		},
	},
	{
		ID: "industrial_railways", Title: "Дорога в будущее", Description: "Успешно построить 3 железные дороги", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.IndustrialRailways >= 3 },
	},
	{
		ID: "industrial_wonder", Title: "Чудо индустрии", Description: "Построить «Стального гиганта» или «Всемирную выставку»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			if e == nil || e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile != nil && (tile.Wonder == "steel_giant" || tile.Wonder == "world_exhibition") {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "anxiety_first", Title: "Первая тревога", Description: "Урегулировать первый трудовой спор", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.LaborDisputesResolved >= 1 },
	},
	{
		ID: "anxiety_concessions", Title: "Мастер переговоров", Description: "Решить 3 трудовых спора переговорами или уступками", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.LaborConcessions >= 3 },
	},
	{
		ID: "anxiety_calm", Title: "Тихие улицы", Description: "Снизить общественную тревожность до 20 при рабочем движении 25+", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			return c.AnxietyReady && c.SocialAnxiety <= 20 && c.LaborMovement >= 25
		},
	},
	{
		ID: "anxiety_sanitation", Title: "Чистый город", Description: "Поднять городскую санитарию до 80", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.AnxietyReady && c.Sanitation >= 80 },
	},
	{
		ID: "anxiety_pact", Title: "Партия сказала", Description: "Заключить пакт с политическим движением", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.MovementPact != "" },
	},
	{
		ID: "anxiety_panic", Title: "Пережить панику", Description: "Пережить биржевую панику", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.PanicsSeen >= 1 },
	},
	{
		ID: "anxiety_boom", Title: "На гребне", Description: "Дожить до биржевого бума", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.BoomsSeen >= 1 },
	},
	{
		ID: "anxiety_wonder", Title: "Символ века", Description: "Построить «Город-сад» или «Всемирную биржу»", Laugh: 7,
		Check: func(e *Engine, c *Country) bool {
			if e == nil || e.World == nil {
				return false
			}
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile != nil && (tile.Wonder == "garden_city" || tile.Wonder == "world_bourse") {
					return true
				}
			}
			return false
		},
	},
	{
		ID: "arena_great_power", Title: "Великая держава", Description: "Войти в пятёрку великих держав", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return e != nil && e.IsGreatPower(c.ID) },
	},
	{
		ID: "arena_first_sphere", Title: "Сфера влияния", Description: "Закрепить первую сферу влияния", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.ArenaSpheres >= 1 },
	},
	{
		ID: "arena_three_spheres", Title: "Владыка полумира", Description: "Закрепить 3 сферы влияния", Laugh: 10,
		Check: func(e *Engine, c *Country) bool { return c.ArenaSpheres >= 3 },
	},
	{
		ID: "arena_hardline", Title: "Твёрдое слово", Description: "Ответить на мировой кризис твёрдой позицией", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.ArenaHardline >= 1 },
	},
	{
		ID: "arena_compromise", Title: "Мастер компромиссов", Description: "Решить 3 мировых кризиса компромиссом", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.ArenaCompromises >= 3 },
	},
	{
		ID: "arena_summit", Title: "Миротворец", Description: "Созвать мировую конференцию", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.ArenaSummitsHeld >= 1 },
	},
	{
		ID: "arena_worldwar", Title: "Пережить мировую войну", Description: "Пережить мировую войну", Laugh: 9,
		Check: func(e *Engine, c *Country) bool {
			return e != nil && e.Arena != nil && e.Arena.WorldWars >= 1 && !e.Arena.WorldWarActive
		},
	},
	{
		ID: "arena_hegemon", Title: "Гегемон", Description: "Стать сильнейшей державой мира", Laugh: 10,
		Check: func(e *Engine, c *Country) bool { return e != nil && e.Arena != nil && e.Arena.Hegemon == c.ID },
	},
	{
		ID: "tribe_first_quest", Title: "Первый уговор", Description: "Выполнить первое поручение племени", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.TribeQuestsDone >= 1 },
	},
	{
		ID: "tribe_friend", Title: "Свой у костра", Description: "Выполнить 5 поручений племён", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.TribeQuestsDone >= 5 },
	},
	{
		ID: "tribe_pledge", Title: "Клятва дружбы", Description: "Заключить клятву дружбы с племенем", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.TribePledges >= 1 },
	},
	{
		ID: "tribe_great", Title: "Покровитель великих", Description: "Заключить клятву дружбы с Великим племенем", Laugh: 10,
		Check: func(e *Engine, c *Country) bool { return c.TribeGreatPledges >= 1 },
	},
	{
		ID: "tribe_glory", Title: "Гроза племён", Description: "Победить в трёх битвах с племенами", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.TribeWins >= 3 },
	},
	// 0.37: «Города и власть» — бунты, восстания, свержение власти.
	{
		ID: "city_dole", Title: "Хлеба и зрелищ", Description: "Провести хлебные раздачи горожанам", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.CityDoles >= 1 },
	},
	{
		ID: "city_first_riot", Title: "На баррикадах", Description: "Пережить первый бунт в городе", Laugh: 5,
		Check: func(e *Engine, c *Country) bool { return c.CityRiotsStarted >= 1 },
	},
	{
		ID: "city_first_uprising", Title: "Восстание масс", Description: "Пережить первое городское восстание", Laugh: 6,
		Check: func(e *Engine, c *Country) bool { return c.CityUprisingsStarted >= 1 },
	},
	{
		ID: "city_uprising_suppressed", Title: "Порядок восстановлен", Description: "Подавить городское восстание", Laugh: 8,
		Check: func(e *Engine, c *Country) bool { return c.CityUprisingsSuppressed >= 1 },
	},
	{
		ID: "city_peaceful_riots", Title: "Городской голова", Description: "Погасить 5 бунтов миром (без суда и осады)", Laugh: 9,
		Check: func(e *Engine, c *Country) bool { return c.CityRiotsPeaceful >= 5 },
	},
	{
		ID: "city_free_city", Title: "Вольные города", Description: "Отпустить город в вольные (восстание победило)", Laugh: 4,
		Check: func(e *Engine, c *Country) bool { return c.CitiesSeceded >= 1 },
	},
	{
		ID: "city_overthrown", Title: "Свергнутые", Description: "Пережить свержение власти", Laugh: 7,
		Check: func(e *Engine, c *Country) bool { return c.Overthrows >= 1 },
	},
	{
		ID: "city_smuta_survived", Title: "Смутное время", Description: "Пережить все 90 дней Смутного времени", Laugh: 10,
		Check: func(e *Engine, c *Country) bool { return c.SmutaSurvived >= 1 },
	},
}

// CountryWonders считает построенные чудеса на гексах страны.
func (e *Engine) CountryWonders(countryID string) int {
	if e == nil || e.World == nil {
		return 0
	}
	n := 0
	for _, tile := range e.World.TilesByOwner(countryID) {
		if tile != nil && tile.Wonder != "" {
			n++
		}
	}
	return n
}

// AchievementsCatalog возвращает копию каталога достижений.
func AchievementsCatalog() []AchievementDef {
	return append([]AchievementDef(nil), achievementDefs...)
}

// LookupAchievement ищет достижение по ID.
func LookupAchievement(id string) (AchievementDef, bool) {
	for _, def := range achievementDefs {
		if def.ID == id {
			return def, true
		}
	}
	return AchievementDef{}, false
}

func (e *Engine) countAllBuildings(countryID string) int {
	if e.World == nil {
		return 0
	}
	count := 0
	for _, tile := range e.World.TilesByOwner(countryID) {
		count += len(tile.Buildings)
	}
	return count
}

func (e *Engine) hasBuildingLevel(countryID string, level int) bool {
	if e.World == nil {
		return false
	}
	for _, tile := range e.World.TilesByOwner(countryID) {
		for _, id := range tile.Buildings {
			if b, ok := LookupBuilding(id); ok && b.Level >= level {
				return true
			}
		}
	}
	return false
}

// processAchievements проверяет и выдаёт новые достижения страны.
func (e *Engine) processAchievements(c *Country) {
	if c == nil {
		return
	}
	for _, def := range achievementDefs {
		if containsString(c.Achievements, def.ID) {
			continue
		}
		if def.Check == nil || !def.Check(e, c) {
			continue
		}
		c.Achievements = append(c.Achievements, def.ID)
		c.LaughPoints += def.Laugh
		e.addCountryChronicle(c, fmt.Sprintf("Достижение страны %s: «%s»", c.Name, def.Title))
	}
}
