package simulation

import (
	"fmt"
	"math"
	"sort"
)

// ChronicleEntry — запись в летописи мира.
type ChronicleEntry struct {
	Time int    `json:"time"`
	Text string `json:"text"`
}

// maxChronicle — сколько последних записей хранит летопись.
const maxChronicle = 250

// LaughVictoryThreshold — сколько очков смеха нужно для победы
// «Цивилизация юмористов» (свободный курс). 0.35: порог растянут на всю
// партию — смех копится с древности и достигает цели только в конце игры.
const LaughVictoryThreshold = 3500.0

// addPlayersChronicle пишет запись в летопись, только если в ней участвует
// страна игрока (или если игрок ещё не выбран — тогда пишутся все записи,
// как в тестах движка). Мировые события о других странах идут в «Жёлтую
// газету», чтобы летопись игрока не тонула в чужих новостях.
func (e *Engine) addPlayersChronicle(text string, ids ...string) {
	// 0.23: в режиме бога летопись — общая хроника мира, а не одного народа.
	if e.GodMode || e.PlayerCountry == "" {
		e.addChronicle(text)
		return
	}
	for _, id := range ids {
		if id == e.PlayerCountry {
			e.addChronicle(text)
			return
		}
	}
}

// addCountryChronicle — запись о стране c в летопись игрока.
func (e *Engine) addCountryChronicle(c *Country, text string) {
	if c == nil {
		return
	}
	e.addPlayersChronicle(text, c.ID)
}

func (e *Engine) addChronicle(text string) {
	if text == "" {
		return
	}
	e.Chronicle = append(e.Chronicle, ChronicleEntry{Time: e.Time, Text: text})
	if len(e.Chronicle) > maxChronicle {
		e.Chronicle = append([]ChronicleEntry(nil), e.Chronicle[len(e.Chronicle)-maxChronicle:]...)
	}
}

// ChronicleEntries возвращает копию летописи мира.
func (e *Engine) ChronicleEntries() []ChronicleEntry {
	return append([]ChronicleEntry(nil), e.Chronicle...)
}

// WorldNewsItem — короткая новость мира для ленты «Мировые вести».
type WorldNewsItem struct {
	Time int    `json:"time"`
	Text string `json:"text"`
}

const maxWorldNews = 40

// addWorldNews добавляет новость в мировую ленту.
func (e *Engine) addWorldNews(text string) {
	if text == "" {
		return
	}
	e.WorldNews = append(e.WorldNews, WorldNewsItem{Time: e.Time, Text: text})
	if len(e.WorldNews) > maxWorldNews {
		e.WorldNews = append([]WorldNewsItem(nil), e.WorldNews[len(e.WorldNews)-maxWorldNews:]...)
	}
}

// WorldNewsEntries возвращает копию мировой ленты новостей.
func (e *Engine) WorldNewsEntries() []WorldNewsItem {
	return append([]WorldNewsItem(nil), e.WorldNews...)
}

// addLandmark ставит на один из гексов страны памятное место.
func (e *Engine) addLandmark(c *Country, title string) {
	if e.World == nil || c == nil {
		return
	}
	tiles := e.World.TilesByOwner(c.ID)
	if len(tiles) == 0 {
		return
	}
	start := e.randIntn(len(tiles))
	for i := 0; i < len(tiles); i++ {
		tile := tiles[(start+i)%len(tiles)]
		if tile.Landmark == "" {
			tile.Landmark = title
			e.addChronicle(fmt.Sprintf("В стране %s появилось памятное место: «%s»", c.Name, title))
			return
		}
	}
}

// Nickname — народное прозвище страны.
func (e *Engine) Nickname(c *Country) string {
	if c == nil {
		return ""
	}
	if c.LaughPoints >= LaughVictoryThreshold {
		return "Цивилизация юмористов"
	}
	// Сначала ищем гибридную мутацию, затем последнюю найденную.
	for _, id := range c.Mutations {
		if mutation, ok := LookupMutation(id); ok && len(mutation.Requires.Mutations) > 0 {
			return "Народ «" + mutation.Name + "»"
		}
	}
	if len(c.Mutations) > 0 {
		if mutation, ok := LookupMutation(c.Mutations[len(c.Mutations)-1]); ok {
			return "Народ «" + mutation.Name + "»"
		}
	}
	switch c.Government {
	case "monarchy":
		if len(c.Privileges) > 0 {
			return "Царство " + c.Name
		}
	case "republic":
		return "Республика " + c.Name
	case "theocracy":
		return "Теократия " + c.Name
	case "oligarchy":
		return "Олигархия " + c.Name
	case "military_junta":
		return "Диктатура " + c.Name
	}
	return c.Name
}

// Newspaper — свежие заголовки «Вестника державы» по состоянию страны.
func (e *Engine) Newspaper(c *Country) []string {
	if c == nil {
		return nil
	}
	var headlines []string

	if c.Ruler != nil {
		headlines = append(headlines, "Во дворце: "+RulerTitle(c.Ruler))
	}

	// Жёлтая газета: война, кухни, чат и обиженные гексы.
	if c.WarWeariness >= 20 {
		headlines = append(headlines, fmt.Sprintf("На кухнях бурчат (%d/100): %s", c.WarWeariness, KitchenMoodLabel(c.WarWeariness)))
	}
	if c.GooseDays > 0 {
		headlines = append(headlines, fmt.Sprintf("Трофейный гусь чувствует себя хорошо и ждёт кваса (ещё %d дн.)", c.GooseDays))
	}
	if members := e.ChatMembers(c.ID); len(members) > 0 {
		headlines = append(headlines, fmt.Sprintf("Соседский чат против страны: %s (99+ сообщений)", e.countryNames(members)))
	}
	for _, enemyID := range e.enemyCountries(c.ID) {
		if enemy := e.Countries[enemyID]; enemy != nil {
			days := 0
			if w := e.warBetween(c.ID, enemyID); w != nil {
				days = e.Time - w.StartedAt
			}
			headlines = append(headlines, fmt.Sprintf("Жёлтая газета: война со страной «%s» идёт %d дн. Обе стороны утверждают, что победили", enemy.Name, days))
			break
		}
	}
	if incoming, outgoing := e.tributesFor(c.ID); len(incoming) > 0 || len(outgoing) > 0 {
		if len(incoming) > 0 {
			headlines = append(headlines, fmt.Sprintf("Квас и пельмени по четвергам: страна %s платит вам дань %.1f казны/день (ещё %d дн.)", e.countriesName(incoming[0].From), incoming[0].Daily, incoming[0].DaysLeft))
		} else {
			headlines = append(headlines, fmt.Sprintf("Дань квасом: вы платите стране %s %.1f казны/день (ещё %d дн.)", e.countriesName(outgoing[0].To), outgoing[0].Daily, outgoing[0].DaysLeft))
		}
	}
	if e.World != nil {
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if tile.Unrest >= 40 {
				headlines = append(headlines, fmt.Sprintf("Гекс (%d; %d) обиделся: %s", tile.Q, tile.R, UnrestMood(tile.Unrest)))
				break
			}
		}
	}

	// Самое недовольное сословие.
	worstID, worstLoyalty, allHappy := "", 101.0, true
	for _, st := range c.Estates {
		if st.Loyalty < worstLoyalty {
			worstID, worstLoyalty = st.ID, st.Loyalty
		}
		if st.Loyalty < 75 {
			allHappy = false
		}
	}
	if worstID != "" && worstLoyalty < 45 {
		name := worstID
		if est, ok := LookupEstate(worstID); ok {
			name = est.Name
		}
		headlines = append(headlines, fmt.Sprintf("«%s» недовольны: лояльность %d/100", name, int(worstLoyalty+0.5)))
	} else if worstID != "" && allHappy {
		headlines = append(headlines, "В стране царит всеобщее довольство")
	}

	if c.Treasury < 100 {
		headlines = append(headlines, "Казна пуста: чиновники просят жалованье вперёд")
	} else if c.Treasury >= 5000 {
		headlines = append(headlines, "Казна ломится от золота: купцы советуют второй сейф и охрану")
	}
	if admin := e.AdministrationCost(c); admin >= 15 {
		headlines = append(headlines, fmt.Sprintf("Содержание державы: %.1f казны в день — чиновники просят ещё писцов", admin))
	}
	if c.Loan != nil {
		headlines = append(headlines, fmt.Sprintf("Банковская сводка: долг %.0f казны, проценты %.0f%% в день, до срока %d дн.", c.Loan.Principal, c.Loan.DailyRate*100, c.Loan.DaysLeft))
	}
	if c.CouncilApproved > 0 {
		headlines = append(headlines, fmt.Sprintf("Совет сословий одобрил уже %d реформ — депутаты требуют именные кресла", c.CouncilApproved))
	}

	// Рыночные новости: до двух товаров с самым заметным движением цены
	// за последние дни (по истории цен). Застывшие на дне или потолке цены
	// не повторяют один и тот же заголовок каждый день.
	type priceMove struct {
		abs  float64
		text string
	}
	var moves []priceMove
	for _, good := range Goods() {
		price := e.PriceOf(good.ID)
		hist := e.PriceHistoryFor(good.ID)
		if len(hist) < 2 {
			continue
		}
		prev := hist[len(hist)-2]
		if prev <= 0 {
			continue
		}
		change := (price - prev) / prev * 100
		switch {
		case change >= 2:
			moves = append(moves, priceMove{abs: change, text: fmt.Sprintf("На рынке дорожает «%s»: %.1f за единицу (+%.0f%%)", good.Name, price, change)})
		case change <= -2:
			moves = append(moves, priceMove{abs: -change, text: fmt.Sprintf("«%s» дешевеет: %.1f за единицу (+%.0f%%) — рынок затоварен", good.Name, price, change)})
		}
	}
	sort.SliceStable(moves, func(i, j int) bool { return moves[i].abs > moves[j].abs })
	for i := 0; i < len(moves) && i < 2; i++ {
		headlines = append(headlines, moves[i].text)
	}

	if c.Research != "" {
		if tech, ok := LookupTech(c.Research); ok && tech.Cost > 0 {
			progress := int(c.ResearchPoints / tech.Cost * 100)
			if progress > 100 {
				progress = 100
			}
			headlines = append(headlines, fmt.Sprintf("Учёные бьются над «%s»: готово %d%%", tech.Name, progress))
		}
	}

	for _, meme := range e.ActiveMemes(c.ID) {
		if def, ok := LookupMeme(meme.ID); ok {
			headlines = append(headlines, fmt.Sprintf("В стране бум: «%s»", def.Title))
			break
		}
	}

	if e.World != nil {
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if tile.Feature == "" {
				continue
			}
			if f, ok := LookupFeature(tile.Feature); ok {
				headlines = append(headlines, "Чудо света: «"+f.Title+"»")
				break
			}
		}
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if tile.Landmark != "" {
				headlines = append(headlines, "Паломники тянутся к месту «"+tile.Landmark+"»")
				break
			}
		}
	}

	for _, state := range c.Crises {
		if def, ok := lookupCrisisDef(state.ID); ok {
			headlines = append(headlines, "Кризис: «"+def.Title+"» — "+def.Description)
			break
		}
	}
	if len(c.GreatPeople) > 0 && c.GreatPeople[0] != nil {
		gp := c.GreatPeople[0]
		headlines = append(headlines, fmt.Sprintf("В стране гостит %s %s", gp.Role, gp.Name))
	}
	if c.EnactingLaw != "" {
		if law, ok := LookupLaw(c.EnactingLaw); ok {
			headlines = append(headlines, fmt.Sprintf("Реформа «%s»: осталось %d дн.", law.Name, c.LawDaysLeft))
		}
	}
	if len(headlines) == 0 {
		headlines = append(headlines, "В стране всё спокойно")
	}
	if len(headlines) > 10 {
		headlines = headlines[:10]
	}
	return headlines
}

// enemyCountries — ID стран, с которыми страна сейчас воюет (в стабильном порядке).
func (e *Engine) enemyCountries(countryID string) []string {
	var result []string
	for _, w := range e.Wars {
		switch {
		case w.Attacker == countryID:
			result = append(result, w.Defender)
		case w.Defender == countryID:
			result = append(result, w.Attacker)
		}
	}
	return result
}

// ---------- Погода ----------

// WeatherCell — погодное пятно на карте: дождь или засуха.
type WeatherCell struct {
	Q, R int
	Kind string // "rain" | "drought"
}

const weatherRadius = 1

// WeatherCells возвращает текущие погодные пятна. Они медленно ползут по
// карте детерминированно от номера дня, поэтому не требуют сохранения.
func (e *Engine) WeatherCells() []WeatherCell {
	if e.World == nil || e.World.Radius <= 0 {
		return nil
	}
	spread := float64(e.World.Radius) * 0.55
	t := float64(e.Time)

	cell := func(angle float64) (int, int) {
		px, py := spread*math.Cos(angle), spread*math.Sin(angle)
		rf := py / 1.5
		qf := px/math.Sqrt(3) - rf/2
		return axialRound(qf, rf)
	}
	rq, rr := cell(t * 0.035)
	dq, dr := cell(-t*0.028 + 2.1)
	return []WeatherCell{
		{Q: rq, R: rr, Kind: "rain"},
		{Q: dq, R: dr, Kind: "drought"},
	}
}

func weatherMultiplier(cells []WeatherCell, q, r int) float64 {
	mult := 1.0
	for _, cell := range cells {
		if axialDistance(q, r, cell.Q, cell.R) <= weatherRadius {
			switch cell.Kind {
			case "rain":
				mult *= 1.15
			case "drought":
				mult *= 0.85
			}
		}
	}
	return mult
}

// TileWeather — словесное описание погоды на гексе для интерфейса.
func (e *Engine) TileWeather(q, r int) string {
	var kinds []string
	for _, cell := range e.WeatherCells() {
		if axialDistance(q, r, cell.Q, cell.R) <= weatherRadius {
			switch cell.Kind {
			case "rain":
				kinds = append(kinds, "дождь (+15% к урожаю)")
			case "drought":
				kinds = append(kinds, "засуха (−15% к урожаю)")
			}
		}
	}
	if len(kinds) == 0 {
		return ""
	}
	out := kinds[0]
	for _, extra := range kinds[1:] {
		out += ", " + extra
	}
	return out
}
