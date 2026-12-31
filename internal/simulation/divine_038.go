package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// 0.38 «Бог во плоти»: аватар, заветы, творение, небесный суд и лжепророк
// соперника. Всё живёт только в отдельном режиме бога и не трогает обычные
// партии: поля DivineState опциональны и в старых сейвах просто пусты.

const (
	DivineAvatarMoveEvery        = 15
	DivineAvatarDirectCost       = 20.0
	DivineAvatarDirectCooldown   = 10
	DivineAvatarAscendCooldown   = 15
	DivineAvatarMartyrCooldown   = 15
	DivineAvatarPersecuteCD      = 10
	DivineAvatarPersecuteBelow   = 8.0
	DivineAvatarBlessingDiscount = 0.8

	DivineCreatorMaxPeoples  = 3
	DivineConsecrateMax      = 12
	DivineCreatorPeopleCost  = 150.0
	DivineConsecrateCost     = 35.0
	DivineCreatePeopleCD     = 20
	DivineConsecrateCD       = 15
	DivineRenameCost         = 15.0
	DivineRenameCooldown     = 10
	DivineCreatorMaxNameRune = 24

	DivineCovenantCost      = 20.0
	DivineCovenantDays      = 60
	DivineCovenantMaxActive = 2
	DivineCovenantCooldown  = 30
	DivineCovenantMinPiety  = 20.0
	DivineCovenantOfferSpan = 15

	DivineRivalChampionDays     = 70
	DivineRivalChampionCooldown = 45
	DivineRivalChampionMinDay   = 35
	DivineRivalChampionMinFavor = 10.0

	DivineProdigySage    = "sage"
	DivineProdigyProphet = "prophet"
	DivineProdigyWarrior = "warrior"
)

// DivineCovenant — активный завет (договор бога со страной, 0.38).
type DivineCovenant struct {
	ID           string   `json:"id"`
	CountryID    string   `json:"country_id"`
	Kind         string   `json:"kind"`
	StartedDay   int      `json:"started_day"`
	EndsDay      int      `json:"ends_day"`
	WarsSnapshot []string `json:"wars_snapshot,omitempty"`
	TechsAtStart int      `json:"techs_at_start,omitempty"`
}

// DivineCovenantDef — описание вида завета.
type DivineCovenantDef struct {
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Condition   string `json:"condition"`
	Description string `json:"description"`
}

var divineCovenantDefs = []DivineCovenantDef{
	{Kind: "peace", Title: "Завет мира", Condition: "Не начинать новых войн 60 дней",
		Description: "Народ клянётся не поднимать меч на соседей — правитель даже подписывает бумагу (и делает вид, что не читает мелкий шрифт)."},
	{Kind: "contentment", Title: "Завет довольства", Condition: "Все сословия к концу срока ≥ 45",
		Description: "Никто не должен уйти обиженным: крестьяне, горожане, знать и духовенство."},
	{Kind: "wisdom", Title: "Завет мудрости", Condition: "Исследовать хотя бы одну технологию",
		Description: "Народ обещает поумнеть хотя бы на одну идею. Учёные уже делают умные лица."},
	{Kind: "order", Title: "Завет порядка", Condition: "Коррупция к концу срока ≤ 25",
		Description: "Чиновники клянутся не брать взятки... по крайней мере до конца срока."},
	{Kind: "loyalty", Title: "Завет верности городов", Condition: "Минимальная верность городов ≥ 45",
		Description: "Города обещают не бунтовать, а магистраты — не поднимать налоги без причины."},
	{Kind: "abundance", Title: "Завет изобилия", Condition: "Запас пшеницы к концу срока ≥ 100",
		Description: "Амбары должны ломиться от зерна, а не от сквозняка."},
}

// DivineCovenantDefs возвращает копию каталога заветов.
func DivineCovenantDefs() []DivineCovenantDef {
	return append([]DivineCovenantDef(nil), divineCovenantDefs...)
}

// LookupDivineCovenantDef ищет описание завета по виду.
func LookupDivineCovenantDef(kind string) (DivineCovenantDef, bool) {
	for _, def := range divineCovenantDefs {
		if def.Kind == kind {
			return def, true
		}
	}
	return DivineCovenantDef{}, false
}

// DivineCovenantTitle — название завета по виду.
func DivineCovenantTitle(kind string) string {
	if def, ok := LookupDivineCovenantDef(kind); ok {
		return def.Title
	}
	return kind
}

const (
	divineCovenantRewardText  = "+30 веры, +10 благочестия стране, +5 смеха"
	divineCovenantFailureText = "благочестие стране −8, ропот +3"
)

// DivineCovenantRewardText — подпись награды за исполненный завет.
func DivineCovenantRewardText() string { return divineCovenantRewardText }

// DivineCovenantFailureText — подпись кары за нарушенный завет.
func DivineCovenantFailureText() string { return divineCovenantFailureText }

// DivineCovenantOffer — предложение завета стране (для интерфейса).
type DivineCovenantOffer struct {
	Kind      string  `json:"kind"`
	Title     string  `json:"title"`
	Condition string  `json:"condition"`
	Reward    string  `json:"reward"`
	CostFaith float64 `json:"costFaith"`
	CanSeal   bool    `json:"canSeal"`
	Reason    string  `json:"reason,omitempty"`
}

// DivineCovenantView — активный завет с прогрессом (для интерфейса).
type DivineCovenantView struct {
	ID           string `json:"id"`
	CountryID    string `json:"countryId"`
	CountryName  string `json:"countryName"`
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	Condition    string `json:"condition"`
	ProgressText string `json:"progressText"`
	DaysLeft     int    `json:"daysLeft"`
	OnTrack      bool   `json:"onTrack"`
}

// DivineAvatarInfo — краткая сводка об аватаре для интерфейса.
type DivineAvatarInfo struct {
	Active       bool     `json:"active"`
	CountryID    string   `json:"countryId,omitempty"`
	CountryName  string   `json:"countryName,omitempty"`
	Q            int      `json:"q"`
	R            int      `json:"r"`
	Visited      int      `json:"visited"`
	VisitedMax   int      `json:"visitedMax"`
	DaysInWorld  int      `json:"daysInWorld"`
	DaysToMove   int      `json:"daysToMove"`
	DirectLeft   int      `json:"directLeft"`
	Cooldown     int      `json:"cooldown"`
	Cost         float64  `json:"cost"`
	Descents     int      `json:"descents,omitempty"`
	Miracles     int      `json:"miracles,omitempty"`
	Martyrdom    int      `json:"martyrdom,omitempty"`
	Persecutions int      `json:"persecutions,omitempty"`
	VisitedNames []string `json:"visitedNames,omitempty"`
}

// ---------- Аватар «Гусь во плоти» ----------

// DivineAvatarCost — цена сошествия в мир (Великому Гусю дешевле).
func (e *Engine) DivineAvatarCost() float64 {
	if e != nil && e.Divine != nil && e.Divine.Deity == "great_goose" {
		return 60
	}
	return 80
}

// DivineAvatarAvailable проверяет, можно ли сойти в мир в выбранной стране.
func (e *Engine) DivineAvatarAvailable(countryID string) (float64, string) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return 0, "режим бога не активен"
	}
	d := e.Divine
	cost := e.DivineAvatarCost()
	if d.Ending != "" {
		return cost, "финал уже состоялся — закройте его и продолжайте песочницу"
	}
	if d.AvatarActive {
		return cost, "аватар уже в мире — сначала вознеситесь или направьте его в другую страну"
	}
	if d.AvatarCooldown > 0 {
		return cost, fmt.Sprintf("аватар отдыхает на небесах: ещё %d дн.", d.AvatarCooldown)
	}
	if d.Rank() < 1 {
		return cost, fmt.Sprintf("откроется на ранге «%s»", DivineRankTitle(1))
	}
	if countryID == "" || e.Countries[countryID] == nil {
		return cost, "выберите страну на карте — аватар сойдёт в её столицу"
	}
	if d.Piety[countryID] < DivineAvatarPersecuteBelow {
		return cost, fmt.Sprintf("народ глух к чуду: благочестие %.0f ниже %.0f — аватара изгонят гонения", d.Piety[countryID], DivineAvatarPersecuteBelow)
	}
	if d.Faith+1e-9 < cost {
		return cost, fmt.Sprintf("не хватает веры: нужно %.0f, есть %.0f", cost, d.Faith)
	}
	return cost, ""
}

// DescendAvatar — «Сойти в мир»: аватар воплощается в выбранной стране.
func (e *Engine) DescendAvatar(countryID string) (string, error) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return "", errors.New("режим бога не активен")
	}
	cost, reason := e.DivineAvatarAvailable(countryID)
	if reason != "" {
		return "", errors.New(reason)
	}
	host := e.Countries[countryID]
	d := e.Divine
	d.Faith -= cost
	if d.Faith < 0 {
		d.Faith = 0
	}
	d.AvatarActive = true
	d.AvatarCountryID = ""
	d.AvatarArrivedDay = e.Time
	d.AvatarLastMoveDay = e.Time
	d.AvatarLastDirectDay = e.Time - DivineAvatarDirectCooldown
	d.AvatarVisited = nil
	d.AvatarDescents++
	msg := "Воплощение! " + e.avatarArrive(host)
	e.recordDivineAct("avatar_descend", "Воплощение", msg)
	return msg, nil
}

// AscendAvatar — «Вознестись»: добровольный возврат аватара на небеса.
func (e *Engine) AscendAvatar() (string, error) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return "", errors.New("режим бога не активен")
	}
	d := e.Divine
	if !d.AvatarActive {
		return "", errors.New("аватар сейчас не в мире")
	}
	hostName := "смертных"
	host := e.Countries[d.AvatarCountryID]
	if host != nil {
		host.LaughPoints += 3
		hostName = host.Name
	}
	e.endAvatar(DivineAvatarAscendCooldown)
	msg := fmt.Sprintf("Аватар вознёсся на небеса из страны %s: смертные проводили его светлой улыбкой (+3 смеха). Возвращение в мир — через %d дн.", hostName, DivineAvatarAscendCooldown)
	e.recordDivineAct("avatar_ascend", "Вознесение", msg)
	return msg, nil
}

// DivineAvatarMoveAvailable проверяет, можно ли направить аватара в страну.
func (e *Engine) DivineAvatarMoveAvailable(countryID string) (float64, string) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return 0, "режим бога не активен"
	}
	d := e.Divine
	if d.Ending != "" {
		return DivineAvatarDirectCost, "финал уже состоялся — закройте его и продолжайте песочницу"
	}
	if !d.AvatarActive {
		return DivineAvatarDirectCost, "аватар сейчас не в мире — сначала сойдите в мир"
	}
	host := e.Countries[countryID]
	if host == nil {
		return DivineAvatarDirectCost, "выберите страну на карте"
	}
	if host.ID == d.AvatarCountryID {
		return DivineAvatarDirectCost, "аватар уже в этой стране"
	}
	if d.Piety[host.ID] < DivineAvatarPersecuteBelow {
		return DivineAvatarDirectCost, fmt.Sprintf("народ глух к чуду: благочестие %.0f ниже %.0f — аватара там изгонят гонения", d.Piety[host.ID], DivineAvatarPersecuteBelow)
	}
	if left := DivineAvatarDirectCooldown - (e.Time - d.AvatarLastDirectDay); left > 0 {
		return DivineAvatarDirectCost, fmt.Sprintf("аватар недавно перешёл: ещё %d дн.", left)
	}
	if d.Faith+1e-9 < DivineAvatarDirectCost {
		return DivineAvatarDirectCost, fmt.Sprintf("не хватает веры: нужно %.0f, есть %.0f", DivineAvatarDirectCost, d.Faith)
	}
	return DivineAvatarDirectCost, ""
}

// MoveAvatarTo — «Направить аватара»: перенести аватара в выбранную страну.
func (e *Engine) MoveAvatarTo(countryID string) (string, error) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return "", errors.New("режим бога не активен")
	}
	if _, reason := e.DivineAvatarMoveAvailable(countryID); reason != "" {
		return "", errors.New(reason)
	}
	d := e.Divine
	host := e.Countries[countryID]
	d.Faith -= DivineAvatarDirectCost
	if d.Faith < 0 {
		d.Faith = 0
	}
	d.AvatarLastDirectDay = e.Time
	d.AvatarLastMoveDay = e.Time
	msg := e.avatarArrive(host)
	e.recordDivineAct("avatar_travel", "Странствие аватара", msg)
	return msg, nil
}

// avatarPlace ставит аватар на столичный (или первый свой) гекс страны.
func (e *Engine) avatarPlace(host *Country) {
	if e == nil || e.Divine == nil || host == nil || e.World == nil {
		return
	}
	d := e.Divine
	var tile *Tile
	if cap := e.CapitalTile(host); cap != nil {
		tile = cap
	} else {
		for _, t := range e.World.TilesByOwner(host.ID) {
			if t != nil {
				tile = t
				break
			}
		}
	}
	if tile != nil {
		d.AvatarTileQ, d.AvatarTileR = tile.Q, tile.R
	} else {
		d.AvatarTileQ, d.AvatarTileR = 0, 0
	}
	d.AvatarCapitalQ, d.AvatarCapitalR = host.CapitalQ, host.CapitalR
	d.AvatarAnchorValid = host.HasCapital
}

// avatarArrive переносит аватара в страну: явление, лояльность, благочестие,
// учёт посещённых стран и встреча с лжепророком соперника.
func (e *Engine) avatarArrive(host *Country) string {
	if e == nil || e.Divine == nil || host == nil {
		return ""
	}
	d := e.Divine
	d.AvatarCountryID = host.ID
	e.avatarPlace(host)
	if !containsString(d.AvatarVisited, host.ID) {
		d.AvatarVisited = append(d.AvatarVisited, host.ID)
	}
	if len(d.AvatarVisited) > d.AvatarVisitedMax {
		d.AvatarVisitedMax = len(d.AvatarVisited)
	}
	e.applyLoyaltyShift(host, allEstatesShift(2), 1)
	e.addDivinePiety(host, 2)
	msg := fmt.Sprintf("Аватар явился в страну %s: сословия +2 лояльности, благочестие +2.", host.Name)
	if d.RivalChampionCountryID == host.ID {
		if extra := e.exposeChampion(host, "аватар"); extra != "" {
			msg += " " + extra
		}
	}
	return msg
}

// endAvatar убирает аватара из мира и ставит кулдаун возврата.
func (e *Engine) endAvatar(cooldown int) {
	d := e.Divine
	if d == nil {
		return
	}
	d.AvatarActive = false
	d.AvatarCountryID = ""
	d.AvatarTileQ, d.AvatarTileR = 0, 0
	d.AvatarCapitalQ, d.AvatarCapitalR = 0, 0
	d.AvatarAnchorValid = false
	d.AvatarCooldown = cooldown
	d.AvatarVisited = nil
}

// avatarPersecute — гонители изгнали аватара из страны с низким благочестием.
func (e *Engine) avatarPersecute(host *Country, name string) {
	d := e.Divine
	e.endAvatar(DivineAvatarPersecuteCD)
	d.AvatarPersecutions++
	if host != nil {
		e.addPiety(host.ID, -5)
		host.LaughPoints += 4
	}
	d.Wrath = clampFloat(d.Wrath+5, 0, 100)
	if d.WrathPeak < int(math.Round(d.Wrath)) {
		d.WrathPeak = int(math.Round(d.Wrath))
	}
	msg := fmt.Sprintf("Гонители изгнали аватара из страны %s: «Самозванец!» Благочестие −5, ропот +5, +4 смеха. Аватар вернулся на небеса (возврат через %d дн.)", name, DivineAvatarPersecuteCD)
	e.recordDivineAct("avatar_persecuted", "Гонения на аватара", msg)
}

// avatarMartyr — аватар пострадал при падении столицы (или гибели народа).
func (e *Engine) avatarMartyr(host *Country, name string) {
	d := e.Divine
	e.endAvatar(DivineAvatarMartyrCooldown)
	d.AvatarMartyrdom++
	if host != nil {
		e.addDivinePiety(host, 8)
		host.LaughPoints += 15
	}
	d.Faith += 30
	d.FaithEarned += 30
	d.RivalFavor = clampFloat(d.RivalFavor-5, 0, 100)
	msg := fmt.Sprintf("Аватар пострадал в стране %s: столица пала, но мученичество обратило сердца! +30 веры, стране +8 благочестия и +15 смеха, соперник −5 влияния. Аватар вознёсся (возврат через %d дн.)", name, DivineAvatarMartyrCooldown)
	e.recordDivineAct("avatar_martyr", "Мученичество аватара", msg)
}

// avatarAutoPilgrimage — раз в 15 дней аватар сам идёт к соседу с самым
// низким благочестием.
func (e *Engine) avatarAutoPilgrimage(host *Country) {
	d := e.Divine
	d.AvatarLastMoveDay = e.Time
	ids := e.neighboursOf(host.ID)
	var best *Country
	for _, id := range ids {
		c := e.Countries[id]
		if c == nil || d.Piety[id] < DivineAvatarPersecuteBelow {
			continue
		}
		if best == nil || d.Piety[id] < d.Piety[best.ID] {
			best = c
		}
	}
	if best == nil {
		return
	}
	from := host.Name
	msg := fmt.Sprintf("Аватар отправился в паломничество из страны %s в страну %s — туда, где веры не хватает сильнее всего. %s", from, best.Name, e.avatarArrive(best))
	e.recordDivineAct("avatar_travel", "Странствие аватара", msg)
}

// processDivineAvatar — ежедневный тик аватара: кулдаун, мученичество,
// гонения, благословения каждые 10 дней, паломничество и удержание гекса.
func (e *Engine) processDivineAvatar() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	if d.AvatarCooldown > 0 {
		d.AvatarCooldown--
	}
	if !d.AvatarActive {
		return
	}
	host := e.Countries[d.AvatarCountryID]
	if host == nil {
		e.avatarMartyr(nil, "исчезнувшего народа")
		return
	}
	hostName := host.Name
	// Потеря столицы (или всех земель) — мученичество. Проверяем именно гекс
	// прежней столицы: добровольный перенос столицы не должен «убивать» аватара.
	capitalLost := false
	if d.AvatarAnchorValid {
		if !host.HasCapital {
			capitalLost = true
		} else if e.World != nil {
			if capTile := e.World.TileAt(d.AvatarCapitalQ, d.AvatarCapitalR); capTile == nil || capTile.Owner != host.ID {
				capitalLost = true
			}
		}
	}
	if capitalLost || (e.World != nil && len(e.World.TilesByOwner(host.ID)) == 0) {
		e.avatarMartyr(host, hostName)
		return
	}
	// Гонения при благочестии ниже порога.
	if d.Piety[host.ID] < DivineAvatarPersecuteBelow {
		e.avatarPersecute(host, hostName)
		return
	}
	// Каждые 10 дней — «Явление» и молва о чудесах.
	if e.Time%10 == 0 {
		e.addPiety(host.ID, 2)
		host.LaughPoints += 2
		e.applyLoyaltyShift(host, allEstatesShift(1), 1)
		for id := range d.Piety {
			if id == host.ID || e.Countries[id] == nil {
				continue
			}
			if d.Piety[id] >= 30 {
				d.Piety[id] = clampFloat(d.Piety[id]+0.2, 0, 100)
			}
		}
	}
	// Паломничество к соседу с самым низким благочестием.
	if e.Time-d.AvatarLastMoveDay >= DivineAvatarMoveEvery {
		e.avatarAutoPilgrimage(host)
		return
	}
	// Аватар всегда стоит на земле своей страны (например, после переноса столицы).
	if e.World != nil {
		if t := e.World.TileAt(d.AvatarTileQ, d.AvatarTileR); t == nil || t.Owner != host.ID {
			e.avatarPlace(host)
		}
	}
}

// DivineAvatarInfo собирает сводку об аватаре для окна канцелярии.
func (e *Engine) DivineAvatarInfo() DivineAvatarInfo {
	if e == nil || e.Divine == nil {
		return DivineAvatarInfo{}
	}
	d := e.Divine
	info := DivineAvatarInfo{
		Active:       d.AvatarActive,
		CountryID:    d.AvatarCountryID,
		Q:            d.AvatarTileQ,
		R:            d.AvatarTileR,
		Visited:      len(d.AvatarVisited),
		VisitedMax:   d.AvatarVisitedMax,
		Cooldown:     d.AvatarCooldown,
		Cost:         e.DivineAvatarCost(),
		Descents:     d.AvatarDescents,
		Miracles:     d.AvatarMiracles,
		Martyrdom:    d.AvatarMartyrdom,
		Persecutions: d.AvatarPersecutions,
	}
	if d.AvatarActive {
		if host := e.Countries[d.AvatarCountryID]; host != nil {
			info.CountryName = host.Name
		}
		info.DaysInWorld = e.Time - d.AvatarArrivedDay
		if left := DivineAvatarMoveEvery - (e.Time - d.AvatarLastMoveDay); left > 0 {
			info.DaysToMove = left
		}
		if left := DivineAvatarDirectCooldown - (e.Time - d.AvatarLastDirectDay); left > 0 {
			info.DirectLeft = left
		}
		for _, id := range d.AvatarVisited {
			if c := e.Countries[id]; c != nil {
				info.VisitedNames = append(info.VisitedNames, c.Name)
			}
		}
	}
	return info
}

// avatarBlessingDiscount применяет скидку на благословения стране, где стоит аватар.
func (e *Engine) avatarBlessingDiscount(def DivinePowerDef, c *Country) float64 {
	if e == nil || e.Divine == nil || c == nil {
		return 1
	}
	d := e.Divine
	if d.AvatarActive && d.AvatarCountryID == c.ID && def.Category == "blessing" {
		return DivineAvatarBlessingDiscount
	}
	return 1
}

// DivinePowerCostFor — цена силы с учётом цели (скидка аватара на благословения).
func (e *Engine) DivinePowerCostFor(def DivinePowerDef, q, r int) float64 {
	cost := e.DivinePowerCost(def)
	if def.Category == "final" || e == nil || e.Divine == nil || !e.Divine.AvatarActive {
		return cost
	}
	c, _, _ := divineTargetInfo(e, def, q, r)
	cost *= e.avatarBlessingDiscount(def, c)
	return math.Round(cost)
}

// ---------- Заветы ----------

func countryCityLoyaltyMin(e *Engine, c *Country) (float64, bool) {
	if e == nil || e.World == nil || c == nil {
		return 0, false
	}
	minV := 0.0
	found := false
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.City <= 0 || !tile.CityLoyaltyInit {
			continue
		}
		if !found || tile.CityLoyalty < minV {
			minV = tile.CityLoyalty
			found = true
		}
	}
	return minV, found
}

func countryEstatesLoyaltyMin(c *Country) (float64, bool) {
	if c == nil || len(c.Estates) == 0 {
		return 0, false
	}
	minV := 100.0
	for _, st := range c.Estates {
		if st == nil {
			continue
		}
		if st.Loyalty < minV {
			minV = st.Loyalty
		}
	}
	return minV, true
}

func (e *Engine) covenantHasEligibleStructure(kind, countryID string) bool {
	c := e.Countries[countryID]
	if c == nil {
		return false
	}
	if kind == "loyalty" {
		_, ok := countryCityLoyaltyMin(e, c)
		return ok
	}
	return true
}

// covenantWarTokens — текущие войны страны в виде «враг:день начала».
func (e *Engine) covenantWarTokens(countryID string) []string {
	var out []string
	for _, w := range e.Wars {
		if w == nil {
			continue
		}
		var other string
		if w.Attacker == countryID {
			other = w.Defender
		} else if w.Defender == countryID {
			other = w.Attacker
		} else {
			continue
		}
		out = append(out, fmt.Sprintf("%s:%d", other, w.StartedAt))
	}
	sort.Strings(out)
	return out
}

// divineCovenantBlocksWar (0.38): страна с активным «Заветом мира» не начинает войн.
func (e *Engine) divineCovenantBlocksWar(countryID string) bool {
	if e == nil || !e.GodMode || e.Divine == nil || countryID == "" {
		return false
	}
	for _, cov := range e.Divine.Covenants {
		if cov != nil && cov.CountryID == countryID && cov.Kind == "peace" {
			return true
		}
	}
	return false
}

// covenantCheck оценивает условие завета и возвращает прогресс для интерфейса.
func (e *Engine) covenantCheck(kind string, c *Country, cov *DivineCovenant) (bool, string) {
	if c == nil {
		return false, "страна исчезла"
	}
	switch kind {
	case "peace":
		cur := e.covenantWarTokens(c.ID)
		for _, tok := range cur {
			if cov != nil && containsString(cov.WarsSnapshot, tok) {
				continue
			}
			enemyID := strings.SplitN(tok, ":", 2)[0]
			enemyName := "соседом"
			if other := e.Countries[enemyID]; other != nil {
				enemyName = other.Name
			}
			return false, "нарушен: новая война с " + enemyName
		}
		return true, "новых войн не начато"
	case "contentment":
		minV, ok := countryEstatesLoyaltyMin(c)
		if !ok {
			return false, "сословия ещё не проснулись"
		}
		return minV >= 45, fmt.Sprintf("мин. лояльность сословий %.0f / 45", minV)
	case "wisdom":
		start := 0
		if cov != nil {
			start = cov.TechsAtStart
		}
		grew := len(c.Techs) - start
		if grew < 0 {
			grew = 0
		}
		return grew >= 1, fmt.Sprintf("новых технологий: %d / 1", grew)
	case "order":
		return c.Corruption <= 25, fmt.Sprintf("коррупция %.0f / 25 (не выше)", c.Corruption)
	case "loyalty":
		minV, ok := countryCityLoyaltyMin(e, c)
		if !ok {
			return false, "в стране нет городов"
		}
		return minV >= 45, fmt.Sprintf("мин. верность городов %.0f / 45", minV)
	case "abundance":
		qty := resourceQuantity(c, "wheat")
		return qty >= 100, fmt.Sprintf("пшеница %.0f / 100", qty)
	}
	return false, ""
}

// DivineCovenantOffers подбирает три предложения завета для страны. Набор
// детерминированно меняется раз в 15 дней.
func (e *Engine) DivineCovenantOffers(countryID string) []DivineCovenantOffer {
	if e == nil || !e.GodMode || e.Divine == nil {
		return nil
	}
	c := e.Countries[countryID]
	if c == nil {
		return nil
	}
	type candidate struct {
		def  DivineCovenantDef
		hash uint32
	}
	var cands []candidate
	for _, def := range divineCovenantDefs {
		if !e.covenantHasEligibleStructure(def.Kind, countryID) {
			continue
		}
		h := stableHash(fmt.Sprintf("%s|%d|%s", countryID, e.Time/DivineCovenantOfferSpan, def.Kind), "covenant-offer")
		cands = append(cands, candidate{def: def, hash: h})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].hash != cands[j].hash {
			return cands[i].hash < cands[j].hash
		}
		return cands[i].def.Kind < cands[j].def.Kind
	})
	if len(cands) > 3 {
		cands = cands[:3]
	}
	offers := make([]DivineCovenantOffer, 0, len(cands))
	for _, cd := range cands {
		reason := e.covenantSealReason(c, cd.def.Kind)
		offers = append(offers, DivineCovenantOffer{
			Kind: cd.def.Kind, Title: cd.def.Title, Condition: cd.def.Condition,
			Reward: divineCovenantRewardText, CostFaith: DivineCovenantCost,
			CanSeal: reason == "", Reason: reason,
		})
	}
	return offers
}

// covenantSealReason проверяет, можно ли заключить завет со страной сейчас.
func (e *Engine) covenantSealReason(c *Country, kind string) string {
	if e == nil || e.Divine == nil || c == nil {
		return "некого одаривать заветом"
	}
	d := e.Divine
	if d.Ending != "" {
		return "финал уже состоялся — закройте его и продолжайте песочницу"
	}
	if d.Piety[c.ID] < DivineCovenantMinPiety {
		return fmt.Sprintf("народ глух к заветам: благочестие %.0f, нужно %.0f", d.Piety[c.ID], DivineCovenantMinPiety)
	}
	if d.Cooldowns["covenant:"+c.ID] > 0 {
		return fmt.Sprintf("народ ещё не готов к новому завету: %d дн.", d.Cooldowns["covenant:"+c.ID])
	}
	active := 0
	for _, cov := range d.Covenants {
		if cov == nil {
			continue
		}
		active++
		if cov.CountryID == c.ID {
			return "у страны уже есть активный завет"
		}
	}
	if active >= DivineCovenantMaxActive {
		return fmt.Sprintf("небеса уже ведут %d завета — больше не удержат", DivineCovenantMaxActive)
	}
	if d.Faith+1e-9 < DivineCovenantCost {
		return fmt.Sprintf("не хватает веры на печать завета: нужно %.0f, есть %.0f", DivineCovenantCost, d.Faith)
	}
	return ""
}

// SealDivineCovenant заключает завет со страной (стоимость — 20 веры).
func (e *Engine) SealDivineCovenant(countryID, kind string) (string, error) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return "", errors.New("режим бога не активен")
	}
	c := e.Countries[countryID]
	if c == nil {
		return "", errors.New("выберите страну на карте")
	}
	def, ok := LookupDivineCovenantDef(kind)
	if !ok {
		return "", errors.New("неизвестный завет")
	}
	// Заключить можно только тот завет, который сейчас предложен стране.
	offered := false
	for _, off := range e.DivineCovenantOffers(countryID) {
		if off.Kind == kind {
			offered = true
			break
		}
	}
	if !offered {
		return "", errors.New("этот завет сейчас не предложен народу — выберите один из предложенных")
	}
	if reason := e.covenantSealReason(c, kind); reason != "" {
		return "", errors.New(reason)
	}
	d := e.Divine
	d.Faith -= DivineCovenantCost
	if d.Faith < 0 {
		d.Faith = 0
	}
	cov := &DivineCovenant{
		ID:         fmt.Sprintf("cov_%s_%d", c.ID, e.Time),
		CountryID:  c.ID,
		Kind:       kind,
		StartedDay: e.Time,
		EndsDay:    e.Time + DivineCovenantDays,
	}
	if kind == "peace" {
		cov.WarsSnapshot = e.covenantWarTokens(c.ID)
	}
	if kind == "wisdom" {
		cov.TechsAtStart = len(c.Techs)
	}
	d.Covenants = append(d.Covenants, cov)
	d.CovenantsSealed++
	msg := fmt.Sprintf("Завет заключён: страна %s поклялась «%s» (%s). Срок — %d дней; за исполнение: %s, за нарушение: %s.", c.Name, def.Title, def.Condition, DivineCovenantDays, divineCovenantRewardText, divineCovenantFailureText)
	e.recordDivineAct("covenant_"+kind, "Завет: "+c.Name, msg)
	return msg, nil
}

// processDivineCovenants — ежедневная проверка активных заветов.
func (e *Engine) processDivineCovenants() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	if len(d.Covenants) == 0 {
		return
	}
	kept := make([]*DivineCovenant, 0, len(d.Covenants))
	for _, cov := range d.Covenants {
		if cov == nil {
			continue
		}
		c := e.Countries[cov.CountryID]
		if c == nil {
			e.addChronicle(fmt.Sprintf("Завет со страной %s расторгнут: страны больше нет", cov.CountryID))
			continue
		}
		ok, progress := e.covenantCheck(cov.Kind, c, cov)
		expired := e.Time >= cov.EndsDay
		// Досрочно разбираем только нарушенный «Завет мира»; остальные заветы
		// ждут конца 60-дневного срока, даже если условие уже выполнено.
		if !expired && !(cov.Kind == "peace" && !ok) {
			kept = append(kept, cov)
			continue
		}
		title := DivineCovenantTitle(cov.Kind)
		if ok {
			d.Faith += 30
			d.FaithEarned += 30
			e.addDivinePiety(c, 10)
			c.LaughPoints += 5
			d.CovenantsFulfilled++
			e.setCovenantCooldown(c.ID)
			msg := fmt.Sprintf("Завет исполнен! Страна %s сдержала слово («%s»: %s). Награда: +30 веры, +10 благочестия, +5 смеха.", c.Name, title, progress)
			e.recordDivineAct("covenant_done_"+cov.Kind, "Завет исполнен: "+c.Name, msg)
		} else {
			e.addPiety(c.ID, -8)
			d.Wrath = clampFloat(d.Wrath+3, 0, 100)
			if d.WrathPeak < int(math.Round(d.Wrath)) {
				d.WrathPeak = int(math.Round(d.Wrath))
			}
			d.CovenantsBroken++
			e.setCovenantCooldown(c.ID)
			msg := fmt.Sprintf("Завет нарушен! Страна %s не сдержала слово («%s»: %s). Кара: благочестие −8, ропот +3.", c.Name, title, progress)
			e.recordDivineAct("covenant_broken_"+cov.Kind, "Завет нарушен: "+c.Name, msg)
		}
	}
	d.Covenants = kept
}

func (e *Engine) setCovenantCooldown(countryID string) {
	d := e.Divine
	if d.Cooldowns == nil {
		d.Cooldowns = map[string]int{}
	}
	d.Cooldowns["covenant:"+countryID] = DivineCovenantCooldown
}

// DivineCovenantViews возвращает активные заветы с прогрессом.
func (e *Engine) DivineCovenantViews() []DivineCovenantView {
	if e == nil || e.Divine == nil {
		return nil
	}
	view := func(cov *DivineCovenant) *DivineCovenantView {
		if cov == nil {
			return nil
		}
		c := e.Countries[cov.CountryID]
		if c == nil {
			return nil
		}
		def, _ := LookupDivineCovenantDef(cov.Kind)
		ok, progress := e.covenantCheck(cov.Kind, c, cov)
		days := cov.EndsDay - e.Time
		if days < 0 {
			days = 0
		}
		return &DivineCovenantView{
			ID: cov.ID, CountryID: c.ID, CountryName: c.Name, Kind: cov.Kind,
			Title: def.Title, Condition: def.Condition, ProgressText: progress,
			DaysLeft: days, OnTrack: ok,
		}
	}
	out := make([]DivineCovenantView, 0, len(e.Divine.Covenants))
	for _, cov := range e.Divine.Covenants {
		if v := view(cov); v != nil {
			out = append(out, *v)
		}
	}
	return out
}

// ---------- Творение: новый народ, святая земля, наречение ----------

var divinePeopleNames = []string{
	"Народ Тёплого Пера",
	"Гусиная Заря",
	"Республика Крылатых",
	"Орден Пушистого Клюва",
	"Хлебное Королевство",
	"Сырые Курганы",
	"Великое Гоготание",
	"Земля Мягких Лапок",
	"Перьевая Лига",
	"Княжество Тихого Кряка",
	"Вольные Щипачи",
	"Парное Болото",
}

// creatorCreatePeopleAvailable проверяет дополнительные условия «Сотворить народ».
func (e *Engine) creatorCreatePeopleAvailable(tile *Tile) string {
	if e == nil || e.Divine == nil {
		return "режим бога не активен"
	}
	if e.Divine.PeoplesCreated >= DivineCreatorMaxPeoples {
		return fmt.Sprintf("создано уже %d народов — больше нельзя", DivineCreatorMaxPeoples)
	}
	if tile == nil {
		return "выберите гекс на карте"
	}
	if tile.Terrain == TerrainSea {
		return "народы не живут в море — выберите землю"
	}
	if tile.Owner != "" {
		return "эта земля уже принадлежит стране — выберите ничейный гекс"
	}
	return ""
}

// creatorConsecrateAvailable проверяет дополнительные условия «Освятить землю».
func (e *Engine) creatorConsecrateAvailable(tile *Tile) string {
	if e == nil || e.Divine == nil {
		return "режим бога не активен"
	}
	if tile == nil {
		return "выберите гекс на карте"
	}
	if tile.Terrain == TerrainSea {
		return "море не освящают — выберите землю"
	}
	if tile.DivineHoly {
		return "здесь уже святая земля"
	}
	count := 0
	if e.World != nil {
		for _, t := range e.World.Tiles {
			if t != nil && t.DivineHoly {
				count++
			}
		}
	}
	if count >= DivineConsecrateMax {
		return fmt.Sprintf("святых земель уже %d — больше небеса не освятят", DivineConsecrateMax)
	}
	return ""
}

// applyCreatePeople создаёт новый народ на ничейном гексе.
func (e *Engine) applyCreatePeople(tile *Tile) (string, error) {
	if reason := e.creatorCreatePeopleAvailable(tile); reason != "" {
		return "", errors.New(reason)
	}
	d := e.Divine
	id := fmt.Sprintf("divine_%d_%d", tile.Q, tile.R)
	for n := 2; e.Countries[id] != nil; n++ {
		id = fmt.Sprintf("divine_%d_%d_%d", tile.Q, tile.R, n)
	}
	h := stableHash(id, fmt.Sprintf("divine-people-name-%d", e.Time))
	name := divinePeopleNames[int(h%uint32(len(divinePeopleNames)))]
	era := EraStone
	for _, oid := range e.CountryIDs() {
		if c := e.Countries[oid]; c != nil && c.Era > era {
			era = c.Era
		}
	}
	idx := 100 + int(stableHash(id, "divine-people-color")%500)
	newPop := 2500
	tribeNote := ""
	if tribe := tile.Tribe; tribe != nil {
		newPop += tribe.Population
		tribeNote = fmt.Sprintf(" Племя «%s» (%d жителей) вошло в новый народ и уже придумывает себе герб.", tribe.Name, tribe.Population)
		e.releaseTribePledges(tribe)
		tile.Tribe = nil
	}
	nc := &Country{
		ID:         id,
		Name:       name,
		Color:      countryColor(idx),
		Archetype:  "горожане",
		Government: "republic",
		Era:        era,
		Treasury:   150,
		Population: newPop,
		Resources:  map[string]*Resource{},
		Estates:    initialEstateStates(),
		CapitalQ:   tile.Q,
		CapitalR:   tile.R,
		HasCapital: true,
		TaxRate:    string(TaxNormal),
		Relations:  map[string]int{},
		Truces:     map[string]int{},
	}
	normalizeShares(nc)
	for _, key := range []string{"wheat", "wood", "iron"} {
		qty := map[string]float64{"wheat": 100, "wood": 25, "iron": 12}[key]
		addResource(nc, key, qty)
	}
	nc.Ruler = newDeterministicRuler(nc, "Вождь", "", "", "divine-"+id)
	e.Countries[id] = nc
	e.EnsurePower(nc)
	tile.Owner = id
	tile.FormerOwner = ""
	tile.Unrest = 0
	tile.UnrestStage = 0
	tile.Population = newPop
	if tile.City <= 0 {
		tile.City = 1
	}
	tile.CityName = ""
	tile.CityProsperity = 0
	ensureCityIdentity(nc, tile)
	tile.CityLoyaltyInit = true
	tile.CityLoyalty = 70
	tile.CityRiotPressure = 0
	tile.CityRebelStage = 0
	tile.CityRebelDays = 0
	tile.CityRebelStrength = 0
	if e.World != nil {
		e.World.InvalidateIndex()
	}
	d.Piety[id] = 65
	d.PeoplesCreated++
	msg := fmt.Sprintf("Сотворён новый народ — «%s»! На земле (%d; %d) вырос город %s с %d жителями, благочестие нового народа 65.%s Всего сотворено народов: %d.", name, tile.Q, tile.R, CityNameFor(nc, tile), newPop, tribeNote, d.PeoplesCreated)
	return msg, nil
}

// applyConsecrate освящает гекс: постоянная святыня на карте.
func (e *Engine) applyConsecrate(tile *Tile) (string, error) {
	if reason := e.creatorConsecrateAvailable(tile); reason != "" {
		return "", errors.New(reason)
	}
	d := e.Divine
	tile.DivineHoly = true
	d.LandConsecrated++
	if tile.Owner != "" {
		if c := e.Countries[tile.Owner]; c != nil {
			e.addDivinePiety(c, 8)
			c.LaughPoints += 3
			return fmt.Sprintf("Земля (%d; %d) освящена! Страна %s получила +8 благочестия и +3 смеха; святыня будет вечно подпитывать веру и благочестие.", tile.Q, tile.R, c.Name), nil
		}
	}
	return fmt.Sprintf("Земля (%d; %d) освящена! Святыня будет подпитывать веру и благочестие того, кто владеет этой землёй.", tile.Q, tile.R), nil
}

// RenameDivineCountry — «Наречь»: дать стране новое имя (15 веры).
func (e *Engine) RenameDivineCountry(countryID, name string) (string, error) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return "", errors.New("режим бога не активен")
	}
	d := e.Divine
	if d.Ending != "" {
		return "", errors.New("финал уже состоялся — закройте его и продолжайте песочницу")
	}
	c := e.Countries[countryID]
	if c == nil {
		return "", errors.New("выберите страну на карте")
	}
	if d.Cooldowns["rename"] > 0 {
		return "", fmt.Errorf("небесная канцелярия ещё переписывает документы: %d дн.", d.Cooldowns["rename"])
	}
	clean := strings.Join(strings.Fields(strings.TrimSpace(name)), " ")
	if clean == "" {
		return "", errors.New("введите новое имя страны")
	}
	n := utf8.RuneCountInString(clean)
	if n < 2 {
		return "", errors.New("имя слишком короткое: нужно хотя бы 2 символа")
	}
	if n > DivineCreatorMaxNameRune {
		return "", fmt.Errorf("имя слишком длинное: не больше %d символов", DivineCreatorMaxNameRune)
	}
	for _, r := range clean {
		if r < 32 {
			return "", errors.New("в имени есть непечатные символы")
		}
	}
	if clean == c.Name {
		return "", errors.New("у страны уже такое имя")
	}
	if d.Faith+1e-9 < DivineRenameCost {
		return "", fmt.Errorf("не хватает веры: нужно %.0f, есть %.0f", DivineRenameCost, d.Faith)
	}
	old := c.Name
	d.Faith -= DivineRenameCost
	if d.Faith < 0 {
		d.Faith = 0
	}
	c.Name = clean
	d.RenamesDone++
	d.Cooldowns["rename"] = DivineRenameCooldown
	msg := fmt.Sprintf("Наречение: страна %s отныне зовётся «%s». Жители привыкают, чиновники переписывают печати, гусыни одобряют.", old, clean)
	e.recordDivineAct("rename", "Наречение", msg)
	return msg, nil
}

// ---------- Небесный суд: души и великие люди ----------

// DivineProdigyDef — вид великого человека, посылаемого Небесным судом.
type DivineProdigyDef struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	EffectText  string  `json:"effectText"`
	Cost        float64 `json:"cost"`
	Cooldown    int     `json:"cooldown"`
}

var divineProdigyDefs = []DivineProdigyDef{
	{ID: DivineProdigySage, Title: "Мудрец", Cost: 20, Cooldown: 20,
		Description: "Великий учёный, который дочитает летопись до конца и ещё попросит продолжение.",
		EffectText:  "+35% к текущему исследованию, +6 смеха, благочестие +6"},
	{ID: DivineProdigyProphet, Title: "Пророк", Cost: 20, Cooldown: 20,
		Description: "Праведник, который напомнит смертным, кто их создал (и попросит не забывать по выходным).",
		EffectText:  "благочестие +12, +3 лояльности сословий, +5 легитимности, +5 смеха"},
	{ID: DivineProdigyWarrior, Title: "Воитель", Cost: 25, Cooldown: 25,
		Description: "Полководец, который выигрывает битвы ещё до завтрака.",
		EffectText:  "полки +10% силы, боевой дух 100, +3 смеха, благочестие +3"},
}

// DivineProdigies возвращает копию каталога великих людей.
func DivineProdigies() []DivineProdigyDef {
	return append([]DivineProdigyDef(nil), divineProdigyDefs...)
}

// LookupDivineProdigy ищет вид великого человека по ID.
func LookupDivineProdigy(id string) (DivineProdigyDef, bool) {
	for _, def := range divineProdigyDefs {
		if def.ID == id {
			return def, true
		}
	}
	return DivineProdigyDef{}, false
}

var divineProdigyFirstNames = []string{
	"Гурий", "Фома", "Аристарх", "Варфоломей", "Клавдия", "Евлампий", "Пелагея", "Святозар",
	"Агафон", "Феофан", "Устинья", "Пантелей", "Серафима", "Гаврила", "Милица", "Добрыня",
}

var divineProdigyEpithets = []string{
	"Пернатый", "Тихий", "Мудрый", "Кривой Клюв", "Громогласный", "Пушистый", "Неунывающий",
	"Дальновидный", "Сытый", "Быстрый", "Задумчивый", "Величавый",
}

// DivineSoulsPerDay — сколько душ смертных собирает Небесный суд за день.
func (e *Engine) DivineSoulsPerDay() float64 {
	if e == nil || e.Divine == nil || !e.GodMode {
		return 0
	}
	pop, plague := 0, 0
	for _, c := range e.Countries {
		if c != nil {
			pop += c.Population
			if c.PlagueActive {
				plague++
			}
		}
	}
	gain := 0.5 + float64(pop)/40000.0 + 0.5*float64(plague) + 0.15*float64(len(e.Wars))
	return math.Round(gain*100) / 100
}

func (e *Engine) processDivineSouls() {
	if e == nil || e.Divine == nil {
		return
	}
	gain := e.DivineSoulsPerDay()
	if gain <= 0 {
		return
	}
	e.Divine.Souls += gain
	e.Divine.SoulsEarned += gain
}

// DivineProdigyAvailable проверяет, можно ли послать великого человека.
func (e *Engine) DivineProdigyAvailable(kind, countryID string) (float64, string) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return 0, "режим бога не активен"
	}
	d := e.Divine
	def, ok := LookupDivineProdigy(kind)
	if !ok {
		return 0, "неизвестный вид великого человека"
	}
	if d.Ending != "" {
		return def.Cost, "финал уже состоялся — закройте его и продолжайте песочницу"
	}
	if left := d.Cooldowns["prodigy_"+def.ID]; left > 0 {
		return def.Cost, fmt.Sprintf("Небесный суд вынес решение недавно: ещё %d дн.", left)
	}
	if countryID == "" || e.Countries[countryID] == nil {
		return def.Cost, "выберите страну на карте — там родится великий человек"
	}
	if d.Souls+1e-9 < def.Cost {
		return def.Cost, fmt.Sprintf("не хватает душ: нужно %.0f, собрано %.0f", def.Cost, d.Souls)
	}
	return def.Cost, ""
}

// SendDivineProdigy — «Небесный суд»: послать стране великого человека.
func (e *Engine) SendDivineProdigy(kind, countryID string) (string, error) {
	if e == nil || !e.GodMode || e.Divine == nil {
		return "", errors.New("режим бога не активен")
	}
	cost, reason := e.DivineProdigyAvailable(kind, countryID)
	if reason != "" {
		return "", errors.New(reason)
	}
	def, _ := LookupDivineProdigy(kind)
	c := e.Countries[countryID]
	d := e.Divine
	d.Souls -= cost
	if d.Souls < 0 {
		d.Souls = 0
	}
	d.Cooldowns["prodigy_"+def.ID] = def.Cooldown
	d.ProdigiesSent++
	// Имя великого человека детерминировано.
	fh := stableHash(fmt.Sprintf("%s|%s|%d|%d", kind, c.ID, e.Time, d.ProdigiesSent), "prodigy-name")
	first := divineProdigyFirstNames[int(fh%uint32(len(divineProdigyFirstNames)))]
	epithet := divineProdigyEpithets[int((fh/7)%uint32(len(divineProdigyEpithets)))]
	personName := first + " " + epithet
	var effect string
	switch kind {
	case DivineProdigySage:
		if tech, ok := LookupTech(c.Research); ok && c.Research != "" && tech.Cost > 0 {
			c.ResearchPoints += tech.Cost * 0.35
		} else {
			c.InventionPoints += 15
		}
		c.LaughPoints += 6
		e.addDivinePiety(c, 6)
		effect = "учёные в восторге: +35% к текущему исследованию, +6 смеха, благочестие +6"
	case DivineProdigyProphet:
		e.addDivinePiety(c, 12)
		e.applyLoyaltyShift(c, allEstatesShift(3), 1)
		if c.DynastyReady {
			e.addLegitimacy(c, 5)
		}
		c.LaughPoints += 5
		effect = "сословия +3 лояльности, +5 легитимности, +5 смеха, благочестие +12"
	case DivineProdigyWarrior:
		count := 0
		for _, a := range e.CountryArmies(c.ID) {
			a.Morale = 100
			a.Strength *= 1.10
			if a.Strength > a.MaxStrength {
				a.MaxStrength = a.Strength
			}
			count++
		}
		c.Aggression = clampRange(c.Aggression+5, 0, 100)
		c.LaughPoints += 3
		e.addDivinePiety(c, 3)
		effect = fmt.Sprintf("полки усилены на 10%% (%d), боевой дух 100, +3 смеха, благочестие +3", count)
	default:
		return "", errors.New("неизвестный вид великого человека")
	}
	msg := fmt.Sprintf("Небесный суд: в стране %s родился %s %s — %s.", c.Name, def.Title, personName, effect)
	e.recordDivineAct("prodigy_"+def.ID, "Небесный суд: "+def.Title, msg)
	return msg, nil
}

// ---------- Пантеон 2.0: лжепророк соперника ----------

var divineChampionFirstNames = []string{
	"Гурий", "Фома", "Аристарх", "Варфоломей", "Клавдия", "Евлампий", "Пелагея", "Святозар",
	"Агафон", "Феофан", "Устинья", "Пантелей", "Серафима", "Гаврила", "Милица", "Добрыня",
}

var divineChampionTitles = []string{
	"Лжесвет", "Кривой Клюв", "Тёмный", "Путаник", "Смутьян", "Тихий Губитель", "Затмённый",
	"Лжепернатый", "Сомневающийся", "Великий Намёк",
}

func (e *Engine) clearRivalChampion(cooldown int) {
	d := e.Divine
	if d == nil {
		return
	}
	d.RivalChampionName = ""
	d.RivalChampionCountryID = ""
	d.RivalChampionDaysLeft = 0
	d.RivalChampionCooldown = cooldown
}

// exposeChampion изобличает лжепророка соперника (аватаром или диспутом).
func (e *Engine) exposeChampion(host *Country, by string) string {
	d := e.Divine
	if d.RivalChampionCountryID == "" {
		return ""
	}
	name := d.RivalChampionName
	hostID := d.RivalChampionCountryID
	if host == nil && hostID != "" {
		host = e.Countries[hostID]
	}
	e.clearRivalChampion(DivineRivalChampionCooldown)
	d.RivalChampionsExposed++
	d.RivalFavor = clampFloat(d.RivalFavor-6, 0, 100)
	d.Faith += 15
	d.FaithEarned += 15
	hostName := "паствы"
	if host != nil {
		host.LaughPoints += 5
		e.addDivinePiety(host, 5)
		hostName = host.Name
	}
	if d.FaithEarned < 0 {
		d.FaithEarned = 0
	}
	return fmt.Sprintf("Лжепророк %s изобличён (%s) в стране %s и с позором бежал: +15 веры, стране +5 благочестия и +5 смеха, соперник −6 влияния.", name, by, hostName)
}

// DivineRivalChampionInfo — сводка о лжепророке для интерфейса.
type DivineRivalChampionInfo struct {
	Active      bool   `json:"active"`
	Name        string `json:"name,omitempty"`
	CountryID   string `json:"countryId,omitempty"`
	CountryName string `json:"countryName,omitempty"`
	DaysLeft    int    `json:"daysLeft,omitempty"`
	Cooldown    int    `json:"cooldown,omitempty"`
	Exposed     int    `json:"exposed,omitempty"`
}

// DivineRivalChampionInfo собирает сводку о лжепророке.
func (e *Engine) DivineRivalChampionInfo() DivineRivalChampionInfo {
	if e == nil || e.Divine == nil {
		return DivineRivalChampionInfo{}
	}
	d := e.Divine
	info := DivineRivalChampionInfo{Exposed: d.RivalChampionsExposed, Cooldown: d.RivalChampionCooldown}
	if d.RivalChampionCountryID != "" {
		info.Active = true
		info.Name = d.RivalChampionName
		info.CountryID = d.RivalChampionCountryID
		info.DaysLeft = d.RivalChampionDaysLeft
		if c := e.Countries[d.RivalChampionCountryID]; c != nil {
			info.CountryName = c.Name
		}
	}
	return info
}

// processDivineRivalChampion — соперник посылает лжепророка, который раз в
// 10 дней подтачивает благочестие страны и копит влияние соперника.
func (e *Engine) processDivineRivalChampion() {
	if e == nil || e.Divine == nil {
		return
	}
	d := e.Divine
	if d.RivalChampionCooldown > 0 {
		d.RivalChampionCooldown--
	}
	if d.RivalChampionCountryID != "" {
		host := e.Countries[d.RivalChampionCountryID]
		if host == nil {
			e.clearRivalChampion(DivineRivalChampionCooldown)
			return
		}
		d.RivalChampionDaysLeft--
		if e.Time%10 == 0 {
			e.addPiety(host.ID, -2)
			d.RivalFavor = clampFloat(d.RivalFavor+1, 0, 100)
		}
		if d.RivalChampionDaysLeft <= 0 {
			name, hostName := d.RivalChampionName, host.Name
			lowPiety := d.Piety[host.ID] < 30
			e.clearRivalChampion(DivineRivalChampionCooldown)
			if lowPiety {
				d.RivalFavor = clampFloat(d.RivalFavor+5, 0, 100)
			}
			text := fmt.Sprintf("Лжепророк %s завершил проповедь в стране %s и вознёсся к сопернику", name, hostName)
			if lowPiety {
				text += fmt.Sprintf(": народ всё ещё под очарованием лжеучения (влияние соперника +5, теперь %.0f%%)", d.RivalFavor)
			}
			e.addChronicle(text)
			e.addWorldNews("Жёлтая газета: " + text)
		}
		return
	}
	if e.Time < DivineRivalChampionMinDay || d.RivalChampionCooldown > 0 || d.RivalFavor < DivineRivalChampionMinFavor {
		return
	}
	var best *Country
	bestKey := ""
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		if id == d.ChosenCountryID || (d.AvatarActive && id == d.AvatarCountryID) {
			continue
		}
		key := fmt.Sprintf("%06.2f|%d|%s", d.Piety[id], stableHash(fmt.Sprintf("%s|%d", id, e.Time), "champion-pick")%1000, id)
		if best == nil || key < bestKey {
			best, bestKey = c, key
		}
	}
	if best == nil {
		return
	}
	h := stableHash(fmt.Sprintf("%s|%d", best.ID, e.Time), "champion-name")
	first := divineChampionFirstNames[int(h%uint32(len(divineChampionFirstNames)))]
	title := divineChampionTitles[int((h/7)%uint32(len(divineChampionTitles)))]
	d.RivalChampionName = first + " " + title
	d.RivalChampionCountryID = best.ID
	d.RivalChampionDaysLeft = DivineRivalChampionDays
	rival := LookupDeity(d.RivalDeity)
	text := fmt.Sprintf("Лжепророк %s (соперник «%s») явился в стране %s и смущает умы: каждые 10 дней благочестие −2, влияние соперника +1. Изобличьте его аватаром или «Божественным диспутом»!", d.RivalChampionName, rival.Title, best.Name)
	e.addChronicle(text)
	e.addWorldNews("Жёлтая газета: " + text)
}

// ---------- Летопись деяний ----------

// recordDivineAct добавляет деяние в историю канцелярии, летопись и газету.
func (e *Engine) recordDivineAct(powerID, title, text string) {
	if e == nil || e.Divine == nil || text == "" {
		return
	}
	d := e.Divine
	d.History = append(d.History, DivineAct{Day: e.Time, PowerID: powerID, Title: title, Text: text})
	if len(d.History) > DivineMaxHistory {
		d.History = append([]DivineAct(nil), d.History[len(d.History)-DivineMaxHistory:]...)
	}
	e.addChronicle("Божественное деяние: " + text)
	e.addWorldNews("Жёлтая газета: " + text)
	e.updateDivineCommandments()
	e.updateDivineFeats()
	e.updateDivineScenario()
}

// clearAvatarOnEnding возвращает аватара на небеса при финале.
func (e *Engine) clearAvatarOnEnding() {
	if e == nil || e.Divine == nil {
		return
	}
	e.endAvatar(0)
}

// ---------- Заслуги 0.38 и сценарий ----------

func init() {
	// «Полный реестр сил» теперь считает и новые силы творения.
	for i := range divineFeatDefs {
		if divineFeatDefs[i].ID == "full_registry" {
			divineFeatDefs[i].Description = "Использовать все обычные силы"
		}
	}
	divineFeatDefs = append(divineFeatDefs,
		divineFeatDef{ID: "first_descent", Title: "Ноготочки на земле", Description: "Впервые сойти в мир аватаром", RewardFaith: 20,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.AvatarDescents, 1), 1, fmt.Sprintf("%d / 1", minInt(d.AvatarDescents, 1))
			}},
		divineFeatDef{ID: "wandering_goose", Title: "Странствующий гусь", Description: "Посетить 5 стран за одно воплощение", RewardFaith: 50,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.AvatarVisitedMax, 5), 5, fmt.Sprintf("стран за воплощение: %d / 5", minInt(d.AvatarVisitedMax, 5))
			}},
		divineFeatDef{ID: "embodied_miracles", Title: "Чудотворец во плоти", Description: "Сотворить 10 благословений, пока аватар в мире", RewardFaith: 50,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.AvatarMiracles, 10), 10, fmt.Sprintf("%d / 10", minInt(d.AvatarMiracles, 10))
			}},
		divineFeatDef{ID: "avatar_martyr", Title: "Мученик", Description: "Пострадать аватаром при падении столицы", RewardFaith: 40,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.AvatarMartyrdom, 1), 1, fmt.Sprintf("%d / 1", minInt(d.AvatarMartyrdom, 1))
			}},
		divineFeatDef{ID: "second_coming", Title: "Второе пришествие", Description: "Сойти в мир 3 раза", RewardFaith: 60,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.AvatarDescents, 3), 3, fmt.Sprintf("%d / 3", minInt(d.AvatarDescents, 3))
			}},
		divineFeatDef{ID: "covenant_keeper", Title: "Верный завету", Description: "Исполнить 3 завета со странами", RewardFaith: 60,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.CovenantsFulfilled, 3), 3, fmt.Sprintf("%d / 3", minInt(d.CovenantsFulfilled, 3))
			}},
		divineFeatDef{ID: "creator_people", Title: "Демиург", Description: "Сотворить новый народ", RewardFaith: 60,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.PeoplesCreated, 1), 1, fmt.Sprintf("%d / 1", minInt(d.PeoplesCreated, 1))
			}},
		divineFeatDef{ID: "creator_three", Title: "Крёстный отец народов", Description: "Сотворить 3 народа", RewardFaith: 100,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.PeoplesCreated, 3), 3, fmt.Sprintf("%d / 3", minInt(d.PeoplesCreated, 3))
			}},
		divineFeatDef{ID: "consecrator", Title: "Освятитель", Description: "Освятить 5 земель", RewardFaith: 50,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.LandConsecrated, 5), 5, fmt.Sprintf("%d / 5", minInt(d.LandConsecrated, 5))
			}},
		divineFeatDef{ID: "namer", Title: "Нарекатель", Description: "Дать народу новое имя", RewardFaith: 20,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.RenamesDone, 1), 1, fmt.Sprintf("%d / 1", minInt(d.RenamesDone, 1))
			}},
		divineFeatDef{ID: "first_expose", Title: "Слово против слова", Description: "Изобличить лжепророка соперника", RewardFaith: 30,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.RivalChampionsExposed, 1), 1, fmt.Sprintf("%d / 1", minInt(d.RivalChampionsExposed, 1))
			}},
		divineFeatDef{ID: "exposer_three", Title: "Гроза лжепророков", Description: "Изобличить 3 лжепророков", RewardFaith: 60,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.RivalChampionsExposed, 3), 3, fmt.Sprintf("%d / 3", minInt(d.RivalChampionsExposed, 3))
			}},
		divineFeatDef{ID: "first_prodigy", Title: "Небесный суд", Description: "Послать в мир первого великого человека", RewardFaith: 30,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.ProdigiesSent, 1), 1, fmt.Sprintf("%d / 1", minInt(d.ProdigiesSent, 1))
			}},
		divineFeatDef{ID: "prodigy_five", Title: "Плеяда гениев", Description: "Послать в мир 5 великих людей", RewardFaith: 70,
			Progress: func(e *Engine, d *DivineState) (int, int, string) {
				return minInt(d.ProdigiesSent, 5), 5, fmt.Sprintf("%d / 5", minInt(d.ProdigiesSent, 5))
			}},
	)
}
