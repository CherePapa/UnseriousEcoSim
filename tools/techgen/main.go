// Команда techgen генерирует данные дерева технологий и мутаций:
//
//	go run ./tools/techgen
//
// Результат детерминирован и пишется в internal/gamedata/techs/techs.json
// и internal/gamedata/mutations/mutations.json.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// ---------- Описание веток обычных технологий ----------

type branchSpec struct {
	ID       string
	Title    string   // смешное название направления для описаний и интерфейса
	Stages   []string // 15 названий ступеней
	Goods    []string // товары, к добыче которых даётся бонус
	Prod     float64  // бонус к производству за ступень
	Army     float64  // бонус к войску за ступень
	Research float64  // бонус к науке за ступень
}

var branches = []branchSpec{
	{
		ID: "farming", Title: "Огород и лопата", Goods: []string{"wheat"}, Prod: 0.05,
		Stages: []string{
			"Сбор того, что плохо лежит", "Тыканье палкой в землю", "Соха и мозоли", "Полив по расписанию богов",
			"Севооборот: не сажай одно и то же", "Удобрения: пахнет — значит растёт", "Серпы и жатва до заката", "Сватовство лучших колосьев",
			"Амбар от мышей и соседей", "Жатка шумит — народ отдыхает", "Паровые мельницы: мука с паром", "Агрономия: наука о грядках",
			"Химия на грядке", "Теплицы: лето по подписке", "Гидропоника: огород без земли",
		},
	},
	{
		ID: "cattle", Title: "Овцеводство и сыр", Goods: []string{"wool"}, Prod: 0.05,
		Stages: []string{
			"Приручение овец: «бе-е-е»", "Пастбище и пастух с кнутом", "Овца в стойле, хлев в порядке", "Выведение самой пушистой породы",
			"Ветеринария: лечим барана", "Сыр и масло к завтраку", "Корм на зиму: сено в рулонах", "Племенная книга и родословная овцы",
			"Овцеферма: овец больше, чем людей", "Механическая стрижка: овца в шоке", "Молочный завод: сырным духом пахнет", "Кормовые смеси по рецепту бабушки",
			"Искусственное осеменение: сваха из пробирки", "Промышленное ранчо и коровы в ряд", "Генетика пород: овца мечты",
		},
	},
	{
		ID: "forestry", Title: "Лесоповал и опилки", Goods: []string{"wood"}, Prod: 0.05,
		Stages: []string{
			"Сбор валежника: лес сам отдаёт", "Каменный топор — и дерево сдалось", "Лесоповал под гармонь", "Сплав по реке: брёвна плывут сами",
			"Пилорамы: визг на весь лес", "Столярное дело: табуретка без гвоздей", "Клёпка и бочки для кваса", "Лесные угодья: учёт каждого пенька",
			"Бумажные мастерские: пишем на том, что шумело", "Паровые пилорамы: пар над опилками", "Мебельные фабрики: диван с характером", "Лесоустройство: лес по плану",
			"Фанера и шпон: тонко, но прочно", "Лесопильные заводы в три смены", "Лесная наука: как вырастить дерево быстрее",
		},
	},
	{
		ID: "mining", Title: "Рудник и кайло", Goods: []string{"iron", "coal"}, Prod: 0.04,
		Stages: []string{
			"Сбор самородков на удачу", "Каменоломня: камни — почём зря", "Шахтный ствол в неизвестность", "Крепи балки, а то всё упадёт",
			"Рудный промысел с киркой наперевес", "Вагонетки: туда руда, оттуда ругань", "Водоотлив: откачиваем, пока не поздно", "Обогащение руды: грязь — отдельно",
			"Горный компас: буря в стакане", "Паровые насосы: пыхтит — значит качает", "Взрывные работы: «я же говорил отойти!»", "Проходческие машины: крот на жалованье",
			"Вентиляция шахт: дышите глубже", "Механизированные забои: кирка на пенсии", "Горная наука: где копать, а где не стоит",
		},
	},
	{
		ID: "metallurgy", Title: "Кузница и домна", Goods: []string{"iron", "tools"}, Prod: 0.04,
		Stages: []string{
			"Ковка меди: горячо и звонко", "Бронзовое литьё: форма решает", "Сыродутные печи: дым столбом", "Кузнечные меха: дыши, горн, дыши",
			"Закалка стали: горячо и сразу в воду", "Тигельная плавка: ложка для металла", "Чугунное литьё: тяжело и надёжно", "Пудлингование: мешаем прошлым",
			"Волочение проволоки: тоньше волоса", "Доменные печи: дом для руды", "Бессемеровский процесс: воздух в металл", "Мартеновские печи: жарче некуда",
			"Легированные стали: секретный ингредиент", "Прокатные станы: блин, только стальной", "Металлография: металл под микроскопом",
		},
	},
	{
		ID: "tools", Title: "Инструменты и шестерёнки", Goods: []string{"tools"}, Prod: 0.05,
		Stages: []string{
			"Кремнёвые лезвия: режет, пока новое", "Костяные шилья: прокалываем аккуратно", "Медные пилы: пилим с песней", "Токарный станок: крутится — значит работает",
			"Слесарное дело: без молотка никуда", "Измерительные приборы: семь раз отмерь", "Стандартные детали: болт как болт", "Взаимозаменяемость: этот на этот подходит",
			"Сверлильные машины: дырка по плану", "Фрезерные станки: стружка везде", "Шлифовальные станки: гладко и блестяще", "Конвейерная сборка: детали бегут сами",
			"Точная механика: миллиметр — это много", "Станкостроение: станок для станка", "Автоматические линии: шестерёнки правят миром",
		},
	},
	{
		ID: "textile", Title: "Пряжа и ткани", Goods: []string{"cloth"}, Prod: 0.05,
		Stages: []string{
			"Прядение вручную: вечера у прялки", "Веретено и прялка: нить вьётся", "Ткацкий станок: тыр-тыр-тыр", "Вязание: носки всему городу",
			"Красильни: все цвета, включая синий", "Шерстяные мануфактуры: тепло и колюче", "Гребенное чесание: шерсть в порядок", "Кружевное дело: узор на зависть соседям",
			"Ткацкие мастерские: ткань рекой", "Механический ткацкий станок: быстрее бабушки", "Прядильные фабрики: нитки в промышленных масштабах", "Ситец и набивка: цветочки по полю",
			"Швейные машины: иголка с мотором", "Синтетические волокна: ткань из пробирки", "Текстильные комбинаты: одежда для всех",
		},
	},
	{
		ID: "trade", Title: "Торговля и базар", Goods: []string{"tea"}, Prod: 0.04, Research: 0.02,
		Stages: []string{
			"Меновая торговля: меняю топор на каравай", "Базары и рынки: с утра торг, к вечеру торг", "Караванные пути: обозы скрипят", "Монеты: звонкий аргумент",
			"Меры и весы: не обманешь", "Векселя: долговая бумажка", "Банковское дело: деньги любят сейф", "Двойная бухгалтерия: и так, и этак",
			"Торговые дома: семейное дело", "Биржи: крик, гам и котировки", "Страховое дело: на всякий пожарный", "Оптовая торговля: вагонами дешевле",
			"Банковские билеты: бумажки с обещанием", "Акционерные общества: рискуем вместе", "Мировая торговля: ваш товар — наш товар",
		},
	},
	{
		ID: "science", Title: "Наука и любопытство", Research: 0.05,
		Stages: []string{
			"Устный счёт: раз-два-три, а пятый?", "Астрономия: считаем звёзды", "Геометрия: землю мерить", "Алгебра: иксы вместо гусей",
			"Логика: если — то", "Университеты: учёные в мантиях", "Книгопечатание: буквы бегут по бумаге", "Экспериментальный метод: а давайте проверим",
			"Микроскоп: звери в капле воды", "Телескоп: звёзды ближе", "Химия: не лизать!", "Электричество: щиплется",
			"Термодинамика: тепло не бесплатно", "Электромагнетизм: ток и магнит", "Современная физика: кот, который и жив, и нет",
		},
	},
	{
		ID: "military", Title: "Военное ремесло", Goods: []string{"iron"}, Prod: 0.02, Army: 0.04,
		Stages: []string{
			"Дубины и пращи: древнейший аргумент", "Копейный строй: лес копий", "Луки и стрелы: дистанционный спор", "Бронзовая броня: блестит и спасает",
			"Щиты и фаланга: стена с ногами", "Конница: кавалерия на овсянке", "Осадные машины: катапульта с сюрпризом", "Железные мечи: тяжело и убедительно",
			"Стремена и сёдла: держись за гриву", "Арбалеты: болт по расписанию", "Пики и алебарды: длинно и колюче", "Мушкеты: дым, гром и дырка",
			"Линейная тактика: встали ровно — и вперёд", "Нарезные ружья: метимся точнее", "Пулемёты и окопы: лопата — лучший друг",
		},
	},
	{
		ID: "construction", Title: "Стройка и срубы", Goods: []string{"wood"}, Prod: 0.03, Army: 0.01,
		Stages: []string{
			"Землянки и шалаши: уют по-походному", "Срубы: главное — не щели", "Каменная кладка: кирпич к кирпичу", "Арочные своды: красиво и не падает",
			"Дороги: туда-обратно, а не по грязи", "Мосты: над рекой", "Крепостные стены: соседям не пройти", "Акведуки: вода сама приходит",
			"Бетон: на века", "Кирпичные заводы: печь и глина", "Многоэтажки: всё выше и выше", "Металлоконструкции: стальные кости",
			"Железные дороги: чух-чух с ветерком", "Тоннели: копаем насквозь", "Небоскрёбы: до неба и выше",
		},
	},
	{
		ID: "medicine", Title: "Лекари и пиявки", Goods: []string{"tea"}, Prod: 0.02, Research: 0.03,
		Stages: []string{
			"Траволечение: чай из всего", "Кровопускание: пиявки в деле", "Гигиена: мыть руки — не стыдно", "Анатомия: а что внутри?",
			"Хирургия: режем по плану", "Аптекарское дело: порошки и настойки", "Оспопрививание: маленькая болячка", "Анестезия: поспи, пока режут",
			"Асептика: чистота превыше всего", "Бактериология: микробы, будьте добры", "Вакцины: прививка от неприятностей", "Рентген: посмотрим сквозь",
			"Антибиотики: плесень спасает", "Переливание крови: поделиться с другом", "Санитарная служба: порядок в палате",
		},
	},
	{
		ID: "energy", Title: "Топка и электричество", Goods: []string{"coal", "oil"}, Prod: 0.04,
		Stages: []string{
			"Очаг и костёр: тепло без гарантии", "Угольный горн: жарче и дольше", "Водяное колесо: крутится — дело делает", "Ветряные мельницы: ловим ветер",
			"Торф и дрова: пахнет деревней", "Каменноугольное топливо: дым, зато греет", "Газовые фонари: теперь видно, где лужи", "Коксовые печи: уголь без лишнего",
			"Паропроводы: шипение по трубам", "Локомобили: пар на колёсах", "Нефтеперегонка: чёрное золото в банках", "Керосиновые лампы: свет и запах",
			"Электрогенератор: ток из ручки", "Электросети: розеток пока нет", "Нефтепроводы: чёрная река",
		},
	},
	{
		ID: "navigation", Title: "Корабли и паруса", Goods: []string{"tea"}, Prod: 0.03, Research: 0.02,
		Stages: []string{
			"Плоты и челноки: главное — не утонуть", "Долблёные лодки: бревно с амбициями", "Вёсла и паруса: греби и молись", "Килевые суда: держат курс",
			"Навигация по звёздам: небо вместо карты", "Компас: стрелка туда", "Карты и лоции: здесь драконы", "Каравеллы: за горизонт",
			"Порты и доки: пахнет рыбой", "Фрегаты: пушки на борт", "Пароходы: дым из трубы", "Броненосцы: железный утюг",
			"Лайнеры: плавучий дворец", "Радионавигация: «слышу вас»", "Современный флот: всё серьёзно",
		},
	},
	{
		ID: "state", Title: "Государство и чиновники", Research: 0.03, Army: 0.02,
		Stages: []string{
			"Родовой строй: все свои", "Вожди и старейшины: кого слушаем?", "Законы: так написано", "Суд: пусть рассудит",
			"Налоги: с миру по нитке", "Переписи: а сколько вас?", "Чиновники: бумаги важнее людей", "Дипломатия: улыбка и нота",
			"Почта: письмо идёт", "Полиция: не балуй", "Конституции: всё по правилам", "Парламент: поговорим",
			"Реформы: что-то меняем", "Государственные школы: учись, страна", "Статистика: цифры не врут",
		},
	},
}

// ---------- Опорные технологии (ручные вехи) ----------

func anchorTechs() []gamedata.Tech {
	return []gamedata.Tech{
		{
			ID: "fire", Name: "Огонь",
			Description: "Тепло, свет и горячая пища: люди перестали есть сырое и начали сплетничать у костра.",
			Era:         "stone", Cost: 25,
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"wheat": 0.1}, ResearchMult: 0.1},
		},
		{
			ID: "stone_tools", Name: "Каменные орудия",
			Description: "Топоры, кирки и наконечники: работа спорится, а ополчение вооружается тем, что под руку попалось.",
			Era:         "stone", Cost: 30,
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"wood": 0.1, "iron": 0.1}, ArmyMult: 0.1},
		},
		{
			ID: "pottery", Name: "Гончарное дело",
			Description: "Горшки, миски и запас зерна в обожжённой глине: мыши в ярости, голод отступает.",
			Era:         "stone", Cost: 40, Requires: []string{"fire"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"wheat": 0.1}, ResearchMult: 0.1},
		},
		// «Первый огонь» (0.14): каменные технологии, раскрывающие древние занятия.
		{
			ID: "dog_taming", Name: "Приручение собаки",
			Description: "Волк пришёл к костру, получил кость и остался. Теперь он охраняет стойбище и помогает на охоте.",
			Era:         "stone", Cost: 35, Requires: []string{"fire"},
			Modifiers: gamedata.Modifiers{ArmyMult: 0.03},
		},
		{
			ID: "totem_lore", Name: "Тотемная мудрость",
			Description: "Старейшины учатся слушать духов и объяснять чудеса погодой. Тотем становится ближе и понятнее.",
			Era:         "stone", Cost: 40, Requires: []string{"fire"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.03},
		},
		{
			ID: "cave_painting", Name: "Наскальная живопись",
			Description: "Уголь, охра и стена пещеры — первый холст человечества. Рисунки переживут империи и налоговые проверки.",
			Era:         "stone", Cost: 35, Requires: []string{"fire"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.03},
		},
		{
			ID: "clan_order", Name: "Родовой строй",
			Description: "Старшие решают, младшие слушаются, а спорные вопросы выносит на круг. Порядок держится на родстве и уважении.",
			Era:         "stone", Cost: 45, Requires: []string{"stone_tools"},
			Modifiers: gamedata.Modifiers{TradeMult: 0.03, ArmyMult: 0.02},
		},
		{
			ID: "dugout_canoe", Name: "Долблёнка-плот",
			Description: "Выдолбленное бревно плывёт туда, куда его толкают. Рыбаки в восторге, а торговцы уже считают барыши.",
			Era:         "stone", Cost: 40, Requires: []string{"stone_tools"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"fish": 0.08}, TradeMult: 0.04},
		},
		{
			ID: "great_hunt", Name: "Великая охота",
			Description: "Загон, яма, копья и слаженный крик. Охотники учатся действовать вместе — и мамонты начинают нервничать.",
			Era:         "stone", Cost: 45, Requires: []string{"stone_tools"},
			Modifiers: gamedata.Modifiers{ArmyMult: 0.04},
		},
		{
			ID: "flint_craft", Name: "Кремнёвое мастерство",
			Description: "Кремень скалывается с прямой спиной и острым краем. Инструменты становятся тоньше и полезнее.",
			Era:         "stone", Cost: 35, Requires: []string{"stone_tools"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"tools": 0.06, "stone": 0.04}},
		},
		{
			ID: "shaman_ways", Name: "Шаманские обряды",
			Description: "Бубны, дым и заученные слова складываются в стройную систему. Шаман теперь не просто чудак, а специалист.",
			Era:         "stone", Cost: 45, Requires: []string{"pottery"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.03},
		},
		{
			ID: "bronze_working", Name: "Бронзовая обработка",
			Description: "Сплав меди и олова открывает бронзовый век: тяжёлые мечи, красивые пряжки и первые понты.",
			Era:         "stone", Cost: 70, Requires: []string{"fire", "stone_tools"},
			SetsEra:   "bronze",
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"iron": 0.15}, ArmyMult: 0.15},
		},
		{
			ID: "writing", Name: "Письменность",
			Description: "Знания больше не умирают вместе со стариками: теперь их можно записать и потерять.",
			Era:         "bronze", Cost: 80, Requires: []string{"pottery"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.25},
		},
		{
			ID: "wheel", Name: "Колесо",
			Description: "Круглая штука, которая катится. Повозки и тачки ускоряют стройку, а изобретатели требуют патент.",
			Era:         "bronze", Cost: 90, Requires: []string{"bronze_working"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"wood": 0.1}, ArmyMult: 0.1},
		},
		{
			ID: "bloomery", Name: "Сыродутное железо",
			Description: "Первые печи дают железо прочнее бронзы и дым, от которого кашляет вся округа.",
			Era:         "bronze", Cost: 100, Requires: []string{"bronze_working"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"iron": 0.2}},
		},
		{
			ID: "weaving", Name: "Ткацкое дело",
			Description: "Станки и прялки превращают шерсть в настоящие ткани, а овец — в источник вдохновения.",
			Era:         "bronze", Cost: 110, Requires: []string{"bronze_working"},
			RequiresMutations: []string{"wool_skin"},
			Modifiers:         gamedata.Modifiers{Production: map[string]float64{"wool": 0.15, "cloth": 0.2}, ResearchMult: 0.15},
		},
		// «Бронза и клинопись» (0.15): технологии Бронзового века.
		{
			ID: "cuneiform", Name: "Клинопись",
			Description: "Тростниковая палочка, глина и тысячи значков. Теперь договоры, налоги и жалобы можно записать — и потерять уже официально.",
			Era:         "bronze", Cost: 85, Requires: []string{"writing"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.05},
		},
		{
			ID: "chariotry", Name: "Колесничное дело",
			Description: "Лёгкая повозка, два коня и возница с железными нервами. Предел колесниц растёт с 5 до 8, а войско получает +6%.",
			Era:         "bronze", Cost: 95, Requires: []string{"wheel"},
			Modifiers: gamedata.Modifiers{ArmyMult: 0.06},
		},
		{
			ID: "bronze_code", Name: "Бронзовый кодекс",
			Description: "Законы высечены на бронзовой плите и выставлены на площади. Спорить с плитой бесполезно, но можно долго.",
			Era:         "bronze", Cost: 90, Requires: []string{"writing"},
			Modifiers: gamedata.Modifiers{TradeMult: 0.05, ResearchMult: 0.02},
		},
		{
			ID: "canal_irrigation", Name: "Поливные каналы",
			Description: "Вода идёт туда, где растёт пшеница, а не туда, где обычно разливалась. Урожаи растут, лягушки переезжают.",
			Era:         "bronze", Cost: 85, Requires: []string{"bronze_working"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"wheat": 0.08}},
		},
		{
			ID: "potter_wheel", Name: "Гончарный круг",
			Description: "Круг вертится, горшки формуются ровнее и быстрее. Гончары довольны, покупатели проверяют дно на прочность.",
			Era:         "bronze", Cost: 80, Requires: []string{"pottery"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"pottery": 0.10}, TradeMult: 0.03},
		},
		{
			ID: "bronze_armor", Name: "Бронзовые доспехи",
			Description: "Пластины, шлемы и наплечники из бронзы. Дорого, тяжело, зато стрелы обидно отскакивают.",
			Era:         "bronze", Cost: 95, Requires: []string{"bronze_working"},
			Modifiers: gamedata.Modifiers{ArmyMult: 0.08},
		},
		{
			ID: "caravan_roads", Name: "Караванные дороги",
			Description: "Колодцы, стоянки и столбы с указателями на пути караванов. Купцы ездят чаще, а разбойники жалуются на конкуренцию.",
			Era:         "bronze", Cost: 90, Requires: []string{"wheel"},
			Modifiers: gamedata.Modifiers{TradeMult: 0.06},
		},
		{
			ID: "star_calendar", Name: "Звёздный календарь",
			Description: "Писцы и жрецы следят за светилами и назначают даты разливов, посевов и праздников. Караваны выходят быстрее, учёные довольны.",
			Era:         "bronze", Cost: 85, Requires: []string{"writing"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.05},
		},
		{
			ID: "ancient_civilization", Name: "Античная цивилизация",
			Description: "Города, законы, бани и философские школы открывают античную эпоху: главное — успеть поспорить на форуме.",
			Era:         "bronze", Cost: 120, Requires: []string{"bronze_working", "writing"},
			SetsEra:   "antiquity",
			Modifiers: gamedata.Modifiers{ResearchMult: 0.12, ArmyMult: 0.1},
		},
		{
			ID: "feudal_order", Name: "Феодальный строй",
			Description: "Замки, рыцари и вассальные клятвы сменяют античные полисы: у каждого сеньора свой замок и свои обиды.",
			Era:         "antiquity", Cost: 200, Requires: []string{"ancient_civilization", "bloomery"},
			SetsEra:   "medieval",
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"wheat": 0.06}, ArmyMult: 0.12},
		},
		// «Мрамор и форум» (0.16): технологии Античности.
		{
			ID: "rhetoric", Name: "Риторика",
			Description: "Искусство говорить красиво, долго и убедительно. Послы получают +8% к успеху, а научные споры — новых участников.",
			Era:         "antiquity", Cost: 130, Requires: []string{"ancient_civilization", "writing"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.05},
		},
		{
			ID: "philosophy", Name: "Философия",
			Description: "Любовь к мудрости и привычка задавать неудобные вопросы. Философские школы получают признание, наука — +6%.",
			Era:         "antiquity", Cost: 140, Requires: []string{"ancient_civilization"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.06},
		},
		{
			ID: "civil_architecture", Name: "Гражданская архитектура",
			Description: "Колонны, арки и чувство меры. Мраморные шедевры обходятся на 15% дешевле, а каменотёсы работают ровнее.",
			Era:         "antiquity", Cost: 140, Requires: []string{"ancient_civilization", "bronze_working"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"stone": 0.05, "tools": 0.05}},
		},
		{
			ID: "aqueducts", Name: "Акведуки",
			Description: "Вода по каменным аркадам приходит в город сама. Поля напоены, города растут, водовозы ищут новую работу.",
			Era:         "antiquity", Cost: 140, Requires: []string{"ancient_civilization"},
			Modifiers: gamedata.Modifiers{Production: map[string]float64{"wheat": 0.08}},
		},
		{
			ID: "republican_law", Name: "Республиканское право",
			Description: "Законы пишут на бронзовых таблицах и вывешивают на форуме. Великие посольства идут на 2 дня быстрее, торговля и наука крепнут.",
			Era:         "antiquity", Cost: 130, Requires: []string{"ancient_civilization", "writing"},
			Modifiers: gamedata.Modifiers{TradeMult: 0.05, ResearchMult: 0.02},
		},
		{
			ID: "sea_trade", Name: "Морская торговля",
			Description: "Галеры везут вино, масло, зерно и слухи. Торговля +6%, рыбный промысел +8%.",
			Era:         "antiquity", Cost: 130, Requires: []string{"ancient_civilization"},
			Modifiers: gamedata.Modifiers{TradeMult: 0.06, Production: map[string]float64{"fish": 0.08}},
		},
		{
			ID: "triumphal_art", Name: "Триумфальное искусство",
			Description: "Арки, статуи и фрески в честь побед. Войско +6%, торговля +2% — слава привлекает и союзников, и покупателей.",
			Era:         "antiquity", Cost: 130, Requires: []string{"ancient_civilization"},
			Modifiers: gamedata.Modifiers{ArmyMult: 0.06, TradeMult: 0.02},
		},
		{
			ID: "geometry", Name: "Геометрия",
			Description: "Пифагор, циркуль и теорема, которую все учат, но не все помнят. Наука +5%, каменотёсы точнее обрабатывают камень.",
			Era:         "antiquity", Cost: 130, Requires: []string{"ancient_civilization"},
			Modifiers: gamedata.Modifiers{ResearchMult: 0.05, Production: map[string]float64{"stone": 0.04}},
		},
		{
			ID: "printing_press", Name: "Книгопечатание",
			Description: "Типографский станок разносит знания (и сплетни) по стране, открывая раннее Новое время.",
			Era:         "medieval", Cost: 300, Requires: []string{"feudal_order", "writing"},
			SetsEra:   "early_modern",
			Modifiers: gamedata.Modifiers{ResearchMult: 0.2, TradeMult: 0.04},
		},
		{
			ID: "machine_tools", Name: "Механические станки",
			Description: "Водяные и ручные приводы ускоряют обработку дерева и тканей: шестерёнки крутятся, стружка летит.",
			Era:         "early_modern", Cost: 150, Requires: []string{"weaving"},
			RequiresMutations: []string{"wool_skin"},
			Modifiers:         gamedata.Modifiers{Production: map[string]float64{"cloth": 0.25, "wood": 0.1}, ResearchMult: 0.1},
		},
		{
			ID: "steam_engine", Name: "Паровой двигатель",
			Description: "Пар пыхтит, колёса крутятся, трубы дымят — и открывается индустриальная эра.",
			Era:         "early_modern", Cost: 160, Requires: []string{"wheel", "writing", "printing_press"},
			RequiresMutations: []string{"iron_lungs"},
			SetsEra:           "industrial",
			Modifiers:         gamedata.Modifiers{Production: map[string]float64{"coal": 0.2}, ResearchMult: 0.2},
		},
		{
			ID: "steel", Name: "Сталеварение",
			Description: "Сталь прочнее железа: оружие, инструменты и рельсы нового века. Главное — не обжечься.",
			Era:         "industrial", Cost: 180, Requires: []string{"bloomery", "weaving"},
			RequiresMutations: []string{"iron_lungs"},
			Modifiers:         gamedata.Modifiers{Production: map[string]float64{"iron": 0.25, "tools": 0.15}, ArmyMult: 0.2},
		},
	}
}

// ---------- Мутации и мутированные технологии ----------

type mutationFamily struct {
	ID       string
	Name     string
	Desc     string
	Goods    []string // товары для бонусов производства
	Army     bool
	Research bool
	Stages   [3]string // названия трёх мутированных технологий
	baseEra  string
	// Для ручных опорных мутаций (заданы готовые условия):
	anchor       *gamedata.MutationRequirements
	anchorMods   gamedata.Modifiers
	anchorChance int
	// Для генерируемых: из каких технологий и ресурсов складываются условия
	branchA, branchB string
	tierA, tierB     int
	resource         string
	amount           [2]float64
}

var anchorFamilies = []mutationFamily{
	{
		ID: "dense_bones", Name: "Кости из бетона",
		Desc:  "От тяжёлого труда и железа в рационе скелет народа твердеет: переломы лечатся исключительно кувалдой, зато ополчение невозможно согнуть.",
		Goods: []string{"iron"}, Army: true, baseEra: "stone",
		Stages:       [3]string{"Крепкий скелет", "Костяные пластины", "Несущие стены"},
		anchor:       &gamedata.MutationRequirements{Techs: []string{"stone_tools"}, Resources: map[string]float64{"iron": 80}},
		anchorMods:   gamedata.Modifiers{ArmyMult: 0.15, Production: map[string]float64{"iron": 0.05}},
		anchorChance: 10,
	},
	{
		ID: "wool_skin", Name: "Кожа-свитер",
		Desc:  "В холодном климате народ обзаводится шерстяным покровом: шапка больше не нужна, но в бане душно.",
		Goods: []string{"wool", "cloth"}, baseEra: "bronze",
		Stages:       [3]string{"Тёплая кровь", "Роговой свитер", "Шерстяные пряди"},
		anchor:       &gamedata.MutationRequirements{Techs: []string{"bronze_working"}, Buildings: []string{"ranch"}, Resources: map[string]float64{"wool": 40}},
		anchorMods:   gamedata.Modifiers{Production: map[string]float64{"wool": 0.15}},
		anchorChance: 10,
	},
	{
		ID: "iron_lungs", Name: "Доменные лёгкие",
		Desc:  "Угольная пыль и жар плавилен превращают дыхание народа в кузнечные меха: дышит — искры летят.",
		Goods: []string{"coal", "iron"}, baseEra: "bronze",
		Stages:       [3]string{"Первое дыхание", "Кузнечные меха", "Доменный дух"},
		anchor:       &gamedata.MutationRequirements{Techs: []string{"bronze_working"}, Buildings: []string{"coal_mine"}, Resources: map[string]float64{"coal": 50}},
		anchorMods:   gamedata.Modifiers{Production: map[string]float64{"coal": 0.15, "iron": 0.05}},
		anchorChance: 8,
	},
	{
		ID: "salt_blood", Name: "Рассольная кровь",
		Desc:  "Солёная пища и обожжённая посуда меняют кровь: теперь она хранит воду, как рассол хранит огурец.",
		Goods: []string{"wheat"}, Research: true, baseEra: "stone",
		Stages:       [3]string{"Солёный вкус", "Кровяные соли", "Рассольная стойкость"},
		anchor:       &gamedata.MutationRequirements{Techs: []string{"pottery"}, Resources: map[string]float64{"wheat": 150}},
		anchorMods:   gamedata.Modifiers{Production: map[string]float64{"wheat": 0.15}, ResearchMult: 0.05},
		anchorChance: 6,
	},
}

var generatedFamilies = []mutationFamily{
	{
		ID: "stone_skin", Name: "Кожа-булыжник",
		Desc:  "Труд в каменоломнях и пыль строек делают кожу твёрдой: обниматься больно, зато комары в панике.",
		Goods: []string{"wood", "iron"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Плотный эпидермис", "Кремнёвые чешуйки", "Гранитный загар"},
		branchA: "mining", branchB: "construction", tierA: 3, tierB: 3, resource: "iron", amount: [2]float64{60, 140},
	},
	{
		ID: "night_eyes", Name: "Глаза как у филина",
		Desc:  "Долгие наблюдения за звёздами и ночные вахты расширяют зрачки: народ видит в темноте, кто не донёс ложку.",
		Goods: []string{"tea"}, Research: true, baseEra: "stone",
		Stages:  [3]string{"Расширенные зрачки", "Совы очи", "Тьма как день"},
		branchA: "science", branchB: "navigation", tierA: 2, tierB: 3, resource: "tea", amount: [2]float64{40, 100},
	},
	{
		ID: "deep_lungs", Name: "Лёгкие-насосы",
		Desc:  "Ныряльщики и кочегары обзаводятся грудью как у бочки: дышат глубже, а храп слышен с соседнего гекса.",
		Goods: []string{"coal", "oil"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Объёмная грудь", "Дыхание глубины", "Подводный кузнец"},
		branchA: "navigation", branchB: "energy", tierA: 3, tierB: 3, resource: "coal", amount: [2]float64{80, 180},
	},
	{
		ID: "iron_grip", Name: "Хватка-клещи",
		Desc:  "Кузнецы и инструментальщики передают потомкам пальцы-клещи: монету из рук не вырвешь, дверь открыть не сможешь.",
		Goods: []string{"tools"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Крепкие пальцы", "Хватка клеща", "Стальные сухожилия"},
		branchA: "tools", branchB: "metallurgy", tierA: 3, tierB: 3, resource: "iron", amount: [2]float64{70, 150},
	},
	{
		ID: "fast_blood", Name: "Кровь с двойной порцией кофе",
		Desc:  "Военные походы и сытный скотный двор разгоняют кровь: в бою она кипит, а раны затягиваются раньше, чем успеешь пожаловаться.",
		Goods: []string{"wool"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Ускоренный пульс", "Гормональный всплеск", "Боевой транс"},
		branchA: "military", branchB: "cattle", tierA: 3, tierB: 3, resource: "wheat", amount: [2]float64{100, 220},
	},
	{
		ID: "strong_heart", Name: "Сердце-мотор",
		Desc:  "Тяжёлые стройки и марши закаляют сердце: бьётся реже, но громче — слышно на весь гекс.",
		Goods: []string{"wood"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Выносливое сердце", "Двойной удар", "Неутомимость"},
		branchA: "military", branchB: "construction", tierA: 2, tierB: 3, resource: "wood", amount: [2]float64{60, 140},
	},
	{
		ID: "keen_hearing", Name: "Уши-локаторы",
		Desc:  "Охотники и часовые слышат шаги, шёпот и приближение бури, а также кто съел последний пирог.",
		Goods: []string{"iron"}, Research: true, Army: true, baseEra: "stone",
		Stages:  [3]string{"Острый слух", "Локаторы", "Эхолокация"},
		branchA: "science", branchB: "military", tierA: 2, tierB: 2, resource: "wheat", amount: [2]float64{90, 200},
	},
	{
		ID: "green_skin", Name: "Фотосинтезирующая кожа",
		Desc:  "Жизнь среди полей и лесов заводит в коже пигмент: народ подзаряжается на солнце, но в пасмурный день ворчит.",
		Goods: []string{"wheat", "wood"}, baseEra: "stone",
		Stages:  [3]string{"Хлорофилл в коже", "Фотосинтез", "Солнечная пища"},
		branchA: "farming", branchB: "forestry", tierA: 3, tierB: 3, resource: "wheat", amount: [2]float64{120, 240},
	},
	{
		ID: "honey_blood", Name: "Кровь-медовик",
		Desc:  "Молочные реки и торговые караваны делают кровь сладкой: пахнет медовиком, раны обеззараживаются, а мухи в восторге.",
		Goods: []string{"wool", "tea"}, Research: true, baseEra: "stone",
		Stages:  [3]string{"Сладкий запах", "Антисептик", "Живая кровь"},
		branchA: "cattle", branchB: "trade", tierA: 3, tierB: 3, resource: "wool", amount: [2]float64{50, 120},
	},
	{
		ID: "iron_stomach", Name: "Желудок-домна",
		Desc:  "Скудная рудничная похлёбка и угольная пыль делают желудок всеядным: переваривает всё, кроме чужих советов.",
		Goods: []string{"iron", "coal"}, baseEra: "stone",
		Stages:  [3]string{"Крепкий желудок", "Переваривание руды", "Металлическая желчь"},
		branchA: "farming", branchB: "metallurgy", tierA: 3, tierB: 3, resource: "iron", amount: [2]float64{80, 170},
	},
	{
		ID: "long_life", Name: "Долголетие с запасом",
		Desc:  "Лекари и писцы продлевают жизнь старейшин: народ живёт дольше и накапливает больше сплетен и знаний.",
		Goods: []string{"tea"}, Research: true, baseEra: "stone",
		Stages:  [3]string{"Замедленное старение", "Долгие годы", "Почти бессмертие"},
		branchA: "medicine", branchB: "state", tierA: 3, tierB: 3, resource: "wheat", amount: [2]float64{100, 220},
	},
	{
		ID: "strong_immune", Name: "Иммунитет-невидимка",
		Desc:  "Молочные кухни и лечебные травы дают стойкость к хворям: болезни обходят народ стороной и обижаются.",
		Goods: []string{"wool"}, Research: true, baseEra: "stone",
		Stages:  [3]string{"Сопротивляемость", "Живая защита", "Неуязвимость к хвори"},
		branchA: "medicine", branchB: "cattle", tierA: 2, tierB: 3, resource: "wool", amount: [2]float64{40, 100},
	},
	{
		ID: "clotting", Name: "Кровь-самозаклейка",
		Desc:  "Раны и отвары закаляют кровь: царапины затягиваются быстрее, чем заканчивается спор о том, кто виноват.",
		Goods: []string{"wheat"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Плотная кровь", "Мгновенные рубцы", "Живучесть"},
		branchA: "medicine", branchB: "military", tierA: 3, tierB: 2, resource: "wheat", amount: [2]float64{90, 200},
	},
	{
		ID: "heat_resist", Name: "Кожа-чугунок",
		Desc:  "Жар горнов и угольных топок закаляет кожу: можно жарить блины прямо на ладони.",
		Goods: []string{"coal", "iron"}, baseEra: "stone",
		Stages:  [3]string{"Закалённая кожа", "Огнеупорность", "Плоть горна"},
		branchA: "energy", branchB: "metallurgy", tierA: 3, tierB: 3, resource: "coal", amount: [2]float64{70, 160},
	},
	{
		ID: "cold_resist", Name: "Моржовая закалка",
		Desc:  "Студёные зимы и морские ветра выращивают под кожей жировой слой: народ купается в проруби и не замечает.",
		Goods: []string{"wood"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Жировая прослойка", "Моржовая кожа", "Северная кровь"},
		branchA: "forestry", branchB: "navigation", tierA: 3, tierB: 2, resource: "wood", amount: [2]float64{60, 140},
	},
	{
		ID: "thorn_hair", Name: "Причёска-ежовик",
		Desc:  "Грубая шерсть и боевые сходки превращают волосы в иглы: причёска сама защищает голову.",
		Goods: []string{"cloth"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Жёсткий волос", "Иглы", "Шипастый покров"},
		branchA: "textile", branchB: "military", tierA: 3, tierB: 3, resource: "wool", amount: [2]float64{50, 120},
	},
	{
		ID: "silk_glands", Name: "Живой шелкопряд",
		Desc:  "Тонкая работа ткачей и уход за овцами заставляют кожу плести нити: ткань растёт прямо на народе.",
		Goods: []string{"cloth", "wool"}, baseEra: "stone",
		Stages:  [3]string{"Тонкие нити", "Шелкопряды", "Живой шёлк"},
		branchA: "textile", branchB: "cattle", tierA: 3, tierB: 3, resource: "wool", amount: [2]float64{60, 130},
	},
	{
		ID: "magnetic_sense", Name: "Компас в голове",
		Desc:  "Рудознатцы и учёные замечают: народ чувствует железо под землёй, а по утрам — север.",
		Goods: []string{"iron"}, Research: true, baseEra: "stone",
		Stages:  [3]string{"Чувство руды", "Компас в голове", "Магнитные линии"},
		branchA: "science", branchB: "mining", tierA: 3, tierB: 3, resource: "iron", amount: [2]float64{80, 170},
	},
	{
		ID: "echo_memory", Name: "Память-чердак",
		Desc:  "Школы и переписи учат народ помнить почти всё: включая, какой сосед когда-то занял соль.",
		Goods: []string{"tea"}, Research: true, baseEra: "stone",
		Stages:  [3]string{"Цепкая память", "Мнемоника", "Коллективная память"},
		branchA: "science", branchB: "state", tierA: 3, tierB: 3, resource: "wheat", amount: [2]float64{110, 230},
	},
	{
		ID: "swift_legs", Name: "Ноги-курьер",
		Desc:  "Караванные тропы и походы делают ноги лёгкими: гонцы обгоняют ветер и не успевают проголодаться.",
		Goods: []string{"tea"}, Army: true, baseEra: "stone",
		Stages:  [3]string{"Лёгкая походка", "Бегуны", "Ветер в ногах"},
		branchA: "trade", branchB: "military", tierA: 2, tierB: 3, resource: "wheat", amount: [2]float64{80, 180},
	},
	{
		ID: "golden_hands", Name: "Руки-мастерская",
		Desc:  "Мастеровые и торговые дома растят умельцев: пальцы творят чудеса с любым материалом, даже с чужими нервами.",
		Goods: []string{"tools", "wood"}, baseEra: "stone",
		Stages:  [3]string{"Ловкие пальцы", "Мастерство", "Идеальный инструмент"},
		branchA: "tools", branchB: "trade", tierA: 3, tierB: 3, resource: "wood", amount: [2]float64{60, 140},
	},
	{
		ID: "deep_roots", Name: "Корни-фундамент",
		Desc:  "Лесные угодья и пашни учат народ чувствовать землю: под кожей растут корни, добывающие влагу и пищу без огорода.",
		Goods: []string{"wood", "wheat"}, baseEra: "stone",
		Stages:  [3]string{"Цепкие корни", "Подземные побеги", "Лесная сеть"},
		branchA: "forestry", branchB: "farming", tierA: 3, tierB: 3, resource: "wood", amount: [2]float64{70, 150},
	},
	{
		ID: "spark_eyes", Name: "Глаза-разряд",
		Desc:  "Топки, грозы и электрические опыты насыщают тело статикой: в глазах сверкает, а причёска стоит сама.",
		Goods: []string{"coal"}, Research: true, baseEra: "stone",
		Stages:  [3]string{"Статический заряд", "Электрический разряд", "Гроза в крови"},
		branchA: "energy", branchB: "science", tierA: 3, tierB: 3, resource: "coal", amount: [2]float64{80, 170},
	},
}

func stageTechID(branch string, tier int) string {
	return fmt.Sprintf("b_%s_%d", branch, tier)
}

func round05(v float64) float64 {
	return math.Round(v*100) / 100
}

func tierCost(tier int) float64 {
	cost := 20 + 6*math.Pow(float64(tier), 1.55)
	return float64(int(math.Round(cost/5)) * 5)
}

func tierEra(tier int) string {
	switch {
	case tier <= 3:
		return "stone"
	case tier <= 6:
		return "bronze"
	case tier <= 9:
		return "antiquity"
	case tier <= 11:
		return "medieval"
	case tier <= 13:
		return "early_modern"
	default:
		return "industrial"
	}
}

func generatedTechs() []gamedata.Tech {
	var result []gamedata.Tech
	for bi, branch := range branches {
		if len(branch.Stages) != 15 {
			panic("branch " + branch.ID + " must have 15 stages")
		}
		for tier := 1; tier <= 15; tier++ {
			tech := gamedata.Tech{
				ID:          stageTechID(branch.ID, tier),
				Name:        branch.Stages[tier-1],
				Era:         tierEra(tier),
				Cost:        tierCost(tier),
				Description: fmt.Sprintf(stageDescriptionTemplates[(bi+tier)%len(stageDescriptionTemplates)], branchTitle(branch.ID), tier),
			}
			if tier > 1 {
				tech.Requires = append(tech.Requires, stageTechID(branch.ID, tier-1))
			}
			// Межветвевые связи: на «рубежных» ступенях нужна технология
			// другой ветки на 3 ступени ниже (граф остаётся ациклическим).
			if tier == 5 || tier == 9 || tier == 13 {
				other := branches[(bi+3)%len(branches)]
				tech.Requires = append(tech.Requires, stageTechID(other.ID, tier-3))
			}
			mods := gamedata.Modifiers{}
			if len(branch.Goods) > 0 && branch.Prod > 0 {
				mods.Production = make(map[string]float64, len(branch.Goods))
				for _, good := range branch.Goods {
					mods.Production[good] = branch.Prod
				}
			}
			mods.ArmyMult = branch.Army
			mods.ResearchMult = branch.Research
			tech.Modifiers = mods
			result = append(result, tech)
		}
	}
	return result
}

func branchTitle(id string) string {
	for _, b := range branches {
		if b.ID == id {
			if b.Title != "" {
				return b.Title
			}
			if len(b.Stages) > 0 {
				return b.Stages[0]
			}
		}
	}
	return id
}

// stageDescriptionTemplates — смешные описания ступеней обычных технологий.
var stageDescriptionTemplates = []string{
	"Направление «%s», ступень %d: учёные уверяют, что так и задумано, а соседские гуси уже нервно гогочут.",
	"Направление «%s», ступень %d: ещё чуть-чуть, и это начнёт работать. Наверное.",
	"Направление «%s», ступень %d: народ осваивает новое, бабушки уже обсуждают.",
	"Направление «%s», ступень %d: серьёзная наука с лёгким привкусом абсурда.",
	"Направление «%s», ступень %d: главное — вовремя записать, а то забудем.",
}

// mutationTechDescriptionTemplates — описания мутированных технологий.
var mutationTechDescriptionTemplates = []string{
	"Мутированная технология народа-мутанта «%s», ступень %d («%s»): природа подумала и решила, что так будет смешнее.",
	"«%s», ступень %d: %s — теперь официально часть рациона, обороны и предмет гордости.",
	"Продолжение мутации «%s», ступень %d: %s. Соседи смотрят с опаской, лекари — с блокнотом.",
}

type mutationMeta struct {
	Mutation gamedata.Mutation
	Stages   [3]string
	Goods    []string
	Army     bool
	Research bool
	BaseEra  string
	Chance   int
}

// buildMutations собирает реестр мутаций и метаданные для генерации
// мутированных технологий.
func buildMutations() []mutationMeta {
	var metas []mutationMeta

	for _, fam := range anchorFamilies {
		metas = append(metas, mutationMeta{
			Mutation: gamedata.Mutation{
				ID:          fam.ID,
				Name:        fam.Name,
				Description: fam.Desc,
				Chance:      fam.anchorChance,
				Requires:    *fam.anchor,
				Modifiers:   fam.anchorMods,
			},
			Stages:   fam.Stages,
			Goods:    fam.Goods,
			Army:     fam.Army,
			Research: fam.Research,
			BaseEra:  fam.baseEra,
			Chance:   fam.anchorChance,
		})
	}

	for _, fam := range generatedFamilies {
		for variant := 0; variant < 2; variant++ {
			id := fam.ID
			name := fam.Name
			chance := 10
			if variant == 1 {
				id = fam.ID + "_ii"
				name = fam.Name + " II"
				chance = 8
			}
			prod := 0.08
			extra := 0.05
			if variant == 1 {
				prod = 0.12
				extra = 0.08
			}
			mods := gamedata.Modifiers{Production: map[string]float64{}}
			for _, good := range fam.Goods {
				mods.Production[good] = prod
			}
			if fam.Army {
				mods.ArmyMult = extra
			}
			if fam.Research {
				mods.ResearchMult = extra
			}
			// Мутация рождается из соединения двух технологий разных веток
			// и накопленного запаса ресурса.
			reqs := &gamedata.MutationRequirements{
				Techs: []string{
					stageTechID(fam.branchA, fam.tierA),
					stageTechID(fam.branchB, fam.tierB),
				},
				Resources: map[string]float64{fam.resource: fam.amount[variant]},
			}
			metas = append(metas, mutationMeta{
				Mutation: gamedata.Mutation{
					ID:          id,
					Name:        name,
					Description: fam.Desc,
					Chance:      chance,
					Requires:    *reqs,
					Modifiers:   mods,
				},
				Stages:   fam.Stages,
				Goods:    fam.Goods,
				Army:     fam.Army,
				Research: fam.Research,
				BaseEra:  fam.baseEra,
				Chance:   chance,
			})
		}
	}
	return metas
}

func eraRank(era string) int {
	switch era {
	case "bronze":
		return 1
	case "antiquity":
		return 2
	case "medieval":
		return 3
	case "early_modern":
		return 4
	case "industrial":
		return 5
	}
	return 0
}

func eraByRank(rank int) string {
	switch {
	case rank >= 5:
		return "industrial"
	case rank == 4:
		return "early_modern"
	case rank == 3:
		return "medieval"
	case rank == 2:
		return "antiquity"
	case rank == 1:
		return "bronze"
	default:
		return "stone"
	}
}

func mutatedTechs(metas []mutationMeta) []gamedata.Tech {
	stagesCost := [3]float64{70, 150, 320}
	stageEraBoost := [3]int{0, 1, 2}
	var result []gamedata.Tech
	for _, meta := range metas {
		baseRank := eraRank(meta.BaseEra)
		var prevID string
		for stage := 0; stage < 3; stage++ {
			id := fmt.Sprintf("mut_%s_%d", meta.Mutation.ID, stage+1)
			rank := baseRank
			if rank+stageEraBoost[stage] > rank {
				rank += stageEraBoost[stage]
			}
			if rank > 5 {
				rank = 5
			}
			tech := gamedata.Tech{
				ID:                id,
				Name:              meta.Mutation.Name + ": " + meta.Stages[stage],
				Description:       fmt.Sprintf(mutationTechDescriptionTemplates[stage%len(mutationTechDescriptionTemplates)], meta.Mutation.Name, stage+1, meta.Stages[stage]),
				Era:               eraByRank(rank),
				Cost:              stagesCost[stage],
				RequiresMutations: []string{meta.Mutation.ID},
			}
			if prevID != "" {
				tech.Requires = []string{prevID}
			}
			mult := float64(stage + 1)
			mods := gamedata.Modifiers{}
			if len(meta.Goods) > 0 {
				mods.Production = make(map[string]float64, len(meta.Goods))
				for _, good := range meta.Goods {
					mods.Production[good] = round05(0.08 * mult)
				}
			}
			if meta.Army {
				mods.ArmyMult = round05(0.05 * mult)
			}
			if meta.Research {
				mods.ResearchMult = round05(0.05 * mult)
			}
			tech.Modifiers = mods
			result = append(result, tech)
			prevID = id
		}
	}
	return result
}

// ---------- Постройки и их улучшения ----------

type baseBuilding struct {
	ID          string
	Name        string
	Description string
	Era         string
	Cost        map[string]float64
	Inputs      map[string]float64
	Outputs     map[string]float64
	Days        int
}

var baseBuildings = []baseBuilding{
	{
		ID: "logging", Name: "Лесопилка", Description: "Валит лес и пилит доски — основа любой стройки.",
		Cost: map[string]float64{"iron": 10}, Outputs: map[string]float64{"wood": 3}, Days: 10,
	},
	{
		ID: "farm", Name: "Ферма", Description: "Растит пшеницу для растущего населения.",
		Cost: map[string]float64{"wood": 15}, Outputs: map[string]float64{"wheat": 5}, Days: 10,
	},
	{
		ID: "ranch", Name: "Овчарня", Description: "Даёт шерсть для тканей.",
		Cost: map[string]float64{"wood": 15}, Outputs: map[string]float64{"wool": 3}, Days: 10,
	},
	{
		ID: "mine", Name: "Железный рудник", Description: "Добывает железо из недр гекса.",
		Cost: map[string]float64{"wood": 25}, Outputs: map[string]float64{"iron": 2}, Days: 14,
	},
	{
		ID: "coal_mine", Name: "Угольная копь", Description: "Добывает уголь для ремёсел и топки.",
		Cost: map[string]float64{"wood": 25, "iron": 10}, Outputs: map[string]float64{"coal": 4}, Days: 14,
	},
	{
		ID: "quarry", Name: "Каменоломня", Description: "Рубит камень для строек и стекольных мастерских.",
		Cost: map[string]float64{"wood": 15}, Outputs: map[string]float64{"stone": 2}, Days: 10,
	},
	{
		ID: "fishery", Name: "Рыбацкий стан", Description: "Ловит рыбу — сытный приварок к хлебу.",
		Cost: map[string]float64{"wood": 20}, Outputs: map[string]float64{"fish": 3}, Days: 10,
	},
	{
		ID: "salt_pans", Name: "Соляные варницы", Description: "Выпаривает соль для кухни и пороховых дел.",
		Cost: map[string]float64{"wood": 20}, Outputs: map[string]float64{"salt": 1}, Days: 10,
	},
	{
		ID: "weaver", Name: "Ткацкая мастерская", Description: "Превращает шерсть в ткани.",
		Cost: map[string]float64{"wood": 25, "iron": 10}, Inputs: map[string]float64{"wool": 2}, Outputs: map[string]float64{"cloth": 1}, Days: 18,
	},
	{
		ID: "toolsmith", Name: "Мастерская инструментов", Description: "Делает инструменты из железа и дерева.",
		Cost: map[string]float64{"wood": 30, "iron": 20}, Inputs: map[string]float64{"iron": 2, "wood": 1}, Outputs: map[string]float64{"tools": 1}, Days: 20,
	},
	{
		ID: "pottery_works", Name: "Гончарная мастерская", Description: "Обжигает посуду из дерева и угля.",
		Cost: map[string]float64{"wood": 20}, Inputs: map[string]float64{"wood": 1, "coal": 1}, Outputs: map[string]float64{"pottery": 2}, Days: 10,
	},
	{
		ID: "brewery", Name: "Пивоварня", Description: "Варит пиво из пшеницы — народу веселее.",
		Cost: map[string]float64{"wood": 20, "iron": 5}, Inputs: map[string]float64{"wheat": 3}, Outputs: map[string]float64{"beer": 2}, Days: 10,
	},

	{
		ID: "winery", Name: "Винодельня", Description: "Гонит вино из зерна по старинному рецепту.",
		Era: "bronze", Cost: map[string]float64{"wood": 20, "iron": 5}, Inputs: map[string]float64{"wheat": 2}, Outputs: map[string]float64{"wine": 1}, Days: 14,
	},
	{
		ID: "paper_mill", Name: "Бумажная мастерская", Description: "Делает бумагу из дерева для писарей и учёных.",
		Era: "bronze", Cost: map[string]float64{"wood": 25, "iron": 10}, Inputs: map[string]float64{"wood": 2}, Outputs: map[string]float64{"paper": 1}, Days: 16,
	},
	{
		ID: "glassworks", Name: "Стекольная мастерская", Description: "Варит стекло из камня и угля.",
		Era: "bronze", Cost: map[string]float64{"wood": 25, "iron": 10}, Inputs: map[string]float64{"coal": 1, "stone": 1}, Outputs: map[string]float64{"glass": 1}, Days: 16,
	},
	{
		ID: "tailor", Name: "Швейная мастерская", Description: "Шьёт одежду из тканей.",
		Era: "bronze", Cost: map[string]float64{"wood": 20, "iron": 10}, Inputs: map[string]float64{"cloth": 2}, Outputs: map[string]float64{"clothes": 1}, Days: 16,
	},
	{
		ID: "apothecary", Name: "Аптекарская мастерская", Description: "Готовит лекарства из трав и шерсти.",
		Era: "bronze", Cost: map[string]float64{"wood": 25, "iron": 10}, Inputs: map[string]float64{"tea": 1, "wool": 1}, Outputs: map[string]float64{"medicine": 1}, Days: 16,
	},
	{
		ID: "powder_mill", Name: "Пороховая мельница", Description: "Мелет порох из угля и соли. Бронзовый век.",
		Era: "bronze", Cost: map[string]float64{"wood": 25, "iron": 10}, Inputs: map[string]float64{"coal": 1, "salt": 1}, Outputs: map[string]float64{"gunpowder": 1}, Days: 18,
	},
	{
		ID: "oil_derrick", Name: "Нефтяная вышка", Description: "Качает нефть. Открывается в бронзовом веке.",
		Era: "bronze", Cost: map[string]float64{"wood": 40, "iron": 30}, Outputs: map[string]float64{"oil": 2}, Days: 24,
	},
	{
		ID: "steel_mill", Name: "Сталелитейный завод", Description: "Переплавляет железо с углём в сталь. Индустриальная эра.",
		Era: "industrial", Cost: map[string]float64{"wood": 35, "iron": 25}, Inputs: map[string]float64{"iron": 3, "coal": 2}, Outputs: map[string]float64{"steel": 1}, Days: 20,
	},
	{
		ID: "machine_works", Name: "Машиностроительный завод", Description: "Собирает машины из стали и инструментов. Индустриальная эра.",
		Era: "industrial", Cost: map[string]float64{"wood": 40, "iron": 30, "tools": 10}, Inputs: map[string]float64{"steel": 1, "tools": 1}, Outputs: map[string]float64{"machinery": 1}, Days: 24,
	},
	{
		ID: "port", Name: "Порт", Description: "Морские ворота страны: ловит рыбу и оживляет торговлю. Строится только на берегу моря.",
		Era: "bronze", Cost: map[string]float64{"wood": 25, "iron": 8}, Inputs: map[string]float64{"wood": 1}, Outputs: map[string]float64{"fish": 2}, Days: 14,
	},
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func scaleMap(src map[string]float64, mult float64) map[string]float64 {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]float64, len(src))
	for key, value := range src {
		dst[key] = round2(value * mult)
	}
	return dst
}

func scaleCost(src map[string]float64, mult float64) map[string]float64 {
	dst := make(map[string]float64, len(src))
	for key, value := range src {
		scaled := math.Ceil(value * mult)
		if scaled < 1 {
			scaled = 1
		}
		dst[key] = scaled
	}
	return dst
}

// generateBuildings строит для каждой базовой постройки три уровня:
// базовый, «II» (бронзовый век) и «III» (индустриальная эра).
func generateBuildings() []gamedata.Building {
	var result []gamedata.Building
	for _, base := range baseBuildings {
		baseEra := base.Era
		if baseEra == "" {
			baseEra = "stone"
		}
		level2Era := eraByRank(maxInt(eraRank(baseEra), 1))
		b1 := gamedata.Building{
			ID: base.ID, Name: base.Name, Description: base.Description,
			Era: baseEra, Level: 1, UpgradeTo: base.ID + "_ii",
			Cost: base.Cost, BuildDays: base.Days, Inputs: base.Inputs, Outputs: base.Outputs,
		}
		b2 := gamedata.Building{
			ID: base.ID + "_ii", Name: base.Name + " II",
			Description: base.Description + " Улучшенная постройка: больше продукции и выше запросы.",
			Era:         level2Era, Level: 2, UpgradeTo: base.ID + "_iii",
			Cost: scaleCost(base.Cost, 2), BuildDays: base.Days + 8,
			Inputs: scaleMap(base.Inputs, 1.5), Outputs: scaleMap(base.Outputs, 1.8),
		}
		b3 := gamedata.Building{
			ID: base.ID + "_iii", Name: base.Name + " III",
			Description: base.Description + " Передовая постройка эпохи пара: максимальная отдача.",
			Era:         "industrial", Level: 3,
			Cost: scaleCost(base.Cost, 3.5), BuildDays: base.Days + 16,
			Inputs: scaleMap(base.Inputs, 2.2), Outputs: scaleMap(base.Outputs, 3.0),
		}
		result = append(result, b1, b2, b3)
	}
	return result
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func writeJSON(path string, value any) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		panic(err)
	}
}

func main() {
	anchors := anchorTechs()
	regular := generatedTechs()
	metas := buildMutations()
	mutated := mutatedTechs(metas)

	techs := make([]gamedata.Tech, 0, len(anchors)+len(regular)+len(mutated))
	techs = append(techs, anchors...)
	techs = append(techs, regular...)
	techs = append(techs, mutated...)

	mutations := make([]gamedata.Mutation, 0, len(metas))
	for _, meta := range metas {
		mutations = append(mutations, meta.Mutation)
	}

	writeJSON(filepath.Join("internal", "gamedata", "techs", "techs.json"), struct {
		Technologies []gamedata.Tech `json:"technologies"`
	}{Technologies: techs})
	writeJSON(filepath.Join("internal", "gamedata", "mutations", "mutations.json"), struct {
		Mutations []gamedata.Mutation `json:"mutations"`
	}{Mutations: mutations})

	buildings := generateBuildings()
	writeJSON(filepath.Join("internal", "gamedata", "buildings", "buildings.json"), struct {
		Buildings []gamedata.Building `json:"buildings"`
	}{Buildings: buildings})

	regularCount, mutatedCount := len(anchors)+len(regular), len(mutated)
	fmt.Printf("techgen: обычных технологий %d (опорных %d + ветки %d), мутированных %d, мутаций %d, построек %d (%d базовых × 3 уровня)\n",
		regularCount, len(anchors), len(regular), mutatedCount, len(mutations), len(buildings), len(baseBuildings))
}
