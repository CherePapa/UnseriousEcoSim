package simulation

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// «Мировая арена» (0.32): великие державы, сферы влияния, мировые кризисы,
// мировые войны и мирные конференции. Слой включается через EnsureArena
// (StartGame / LoadGame / EnableGodMode) и не затрагивает старые точные тесты.
const (
	ArenaGreatPowerCount      = 5
	ArenaClaimCost            = 50.0
	ArenaClaimCooldownDays    = 20
	ArenaClaimInfluencePerDay = 0.5
	ArenaClaimMaxPerCountry   = 3
	ArenaCrisisInterval       = 45
	ArenaCrisisDays           = 10
	ArenaCompromiseCost       = 30.0
	ArenaCrisisDefyTension    = 10.0
	ArenaCrisisCompromiseDrop = 6.0
	ArenaCrisisYieldDrop      = 12.0
	ArenaWorldWarTension      = 75.0
	ArenaWorldWarCooldown     = 120
	ArenaSummitCost           = 40.0
	ArenaSummitCooldownDays   = 50
	ArenaSummitTensionDrop    = 15.0
	ArenaWorldWarSummitDrop   = 25.0
)

// ArenaState — состояние слоя «Мировая арена».
type ArenaState struct {
	Enabled         bool             `json:"enabled"`
	Tension         float64          `json:"tension,omitempty"`
	GreatPowers     []string         `json:"great_powers,omitempty"`
	Hegemon         string           `json:"hegemon,omitempty"`
	HegemonDays     int              `json:"hegemon_days,omitempty"`
	NextCrisisDay   int              `json:"next_crisis_day,omitempty"`
	LastCrisisDay   int              `json:"last_crisis_day,omitempty"`
	CrisisSeq       int              `json:"crisis_seq,omitempty"`
	Crises          int              `json:"crises,omitempty"`
	ResolvedCrises  int              `json:"resolved_crises,omitempty"`
	PendingCrisis   *ArenaCrisis     `json:"pending_crisis,omitempty"`
	CrisisHistory   []string         `json:"crisis_history,omitempty"`
	WorldWars       int              `json:"world_wars,omitempty"`
	WorldWarActive  bool             `json:"world_war_active,omitempty"`
	WorldWar        *WorldWarState   `json:"world_war,omitempty"`
	LastWorldWarDay int              `json:"last_world_war_day,omitempty"`
	LastSummitDay   int              `json:"last_summit_day,omitempty"`
	Summits         int              `json:"summits,omitempty"`
	Escalation      int              `json:"escalation,omitempty"`
	Claims          []*ImperialClaim `json:"claims,omitempty"`
	TensionHistory  []float64        `json:"tension_history,omitempty"`
}

// WorldWarState — активная мировая война двух коалиций великих держав.
type WorldWarState struct {
	StartedAt int      `json:"started_at"`
	LeaderA   string   `json:"leader_a"`
	LeaderB   string   `json:"leader_b"`
	CampA     []string `json:"camp_a,omitempty"`
	CampB     []string `json:"camp_b,omitempty"`
}

// ArenaCrisis — мировой кризис, требующий решения игрока.
type ArenaCrisis struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Text        string  `json:"text"`
	Flavor      string  `json:"flavor,omitempty"`
	CountryA    string  `json:"country_a,omitempty"`
	CountryB    string  `json:"country_b,omitempty"`
	TargetID    string  `json:"target_id,omitempty"`
	DaysLeft    int     `json:"days_left"`
	TensionGain float64 `json:"tension_gain"`
	StartedDay  int     `json:"started_day"`
}

// ImperialClaim — сфера влияния великой державы в другой стране.
type ImperialClaim struct {
	OwnerID         string  `json:"owner_id"`
	TargetID        string  `json:"target_id"`
	Since           int     `json:"since"`
	Influence       float64 `json:"influence"`
	Consolidated    bool    `json:"consolidated,omitempty"`
	ConsolidatedDay int     `json:"consolidated_day,omitempty"`
}

// EnsureArena включает «Мировую арену» и великие державы.
// arenaCrisisIntervalForRules — интервал мировых кризисов с учётом частоты
// событий: на «Спокойной» (50%) кризисы реже вдвое, на «Сложной» (150%) чаще.
// При обычных нравах (100%) значения прежние.
func (e *Engine) arenaCrisisIntervalForRules() int {
	rate := e.Rules.Normalized().EventRate
	if rate <= 0 {
		rate = RateNormal
	}
	iv := ArenaCrisisInterval * RateNormal / rate
	if iv < 20 {
		iv = 20
	}
	return iv
}

// arenaCrisisFirstDelay — первый мировой кризис: 40 дней при обычных нравах,
// на «Спокойной» дольше, на «Сложной» раньше.
func (e *Engine) arenaCrisisFirstDelay() int {
	rate := e.Rules.Normalized().EventRate
	if rate <= 0 {
		rate = RateNormal
	}
	d := 40 * RateNormal / rate
	if d < 15 {
		d = 15
	}
	return d
}

func (e *Engine) EnsureArena() {
	if e == nil {
		return
	}
	if e.Arena == nil {
		e.Arena = &ArenaState{
			Enabled: true, Tension: 10, NextCrisisDay: e.Time + e.arenaCrisisFirstDelay(),
			TensionHistory: []float64{10},
		}
	} else {
		e.Arena.Enabled = true
		if e.Arena.Tension <= 0 {
			e.Arena.Tension = 10
		}
		if e.Arena.NextCrisisDay <= 0 {
			e.Arena.NextCrisisDay = e.Time + e.arenaCrisisFirstDelay()
		}
	}
	for _, id := range e.CountryIDs() {
		e.EnsureArenaCountry(e.Countries[id])
	}
	e.updateGreatPowers()
}

// EnsureArenaCountry готовит поля слоя у страны (идемпотентно).
func (e *Engine) EnsureArenaCountry(c *Country) {
	if c == nil {
		return
	}
	c.ArenaReady = true
}

// ---------- Великие державы ----------

// ArenaTensionTitle — словесная оценка мирового напряжения.
func ArenaTensionTitle(t float64) string {
	switch {
	case t < 20:
		return "Тихий мир"
	case t < 40:
		return "Настороженность"
	case t < 60:
		return "Напряжённость"
	case t < 80:
		return "Пороховая бочка"
	default:
		return "Предгрозовье"
	}
}

// GreatPowerScore — вес державы: ВВП, армия, технологии, престиж, чудеса и сферы.
func (e *Engine) GreatPowerScore(c *Country) float64 {
	if c == nil {
		return 0
	}
	score := c.GDP / 1000.0
	score += e.ArmyStrength(c.ID) / 2.0
	score += float64(len(c.Techs)) * 25
	if c.DynastyReady {
		score += float64(c.DynastyPrestige) * 20
	}
	score += float64(e.CountryWonders(c.ID)) * 120
	score += float64(c.ArenaSpheres) * 150
	return score
}

// greatPowerOrder возвращает страны от сильнейшей к слабейшей по весу
// державы. Вес считается один раз на страну (а не в каждой паре сравнения):
// GreatPowerScore тянет за собой ArmyStrength и CountryModifiers, и раньше
// сортировка тратила на это больше половины времени хода.
func (e *Engine) greatPowerOrder() []string {
	ids := e.CountryIDs()
	type entry struct {
		id    string
		score float64
	}
	entries := make([]entry, 0, len(ids))
	for _, id := range ids {
		entries = append(entries, entry{id, e.GreatPowerScore(e.Countries[id])})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if math.Abs(entries[i].score-entries[j].score) > 1e-9 {
			return entries[i].score > entries[j].score
		}
		return entries[i].id < entries[j].id
	})
	out := make([]string, len(entries))
	for i, en := range entries {
		out[i] = en.id
	}
	return out
}

// updateGreatPowers пересчитывает пятёрку великих держав и гегемона.
func (e *Engine) updateGreatPowers() {
	a := e.Arena
	if a == nil || !a.Enabled {
		return
	}
	ids := e.greatPowerOrder()
	n := ArenaGreatPowerCount
	if len(ids) < n {
		n = len(ids)
	}
	top := append([]string(nil), ids[:n]...)
	oldHegemon := a.Hegemon
	a.GreatPowers = top
	if n > 0 {
		a.Hegemon = top[0]
	} else {
		a.Hegemon = ""
	}
	if a.Hegemon != "" && a.Hegemon == oldHegemon {
		a.HegemonDays++
	} else if a.Hegemon != "" {
		a.HegemonDays = 0
		if oldHegemon != "" {
			if c := e.Countries[a.Hegemon]; c != nil {
				e.addWorldNews(fmt.Sprintf("Жёлтая газета: на мировой арене новый гегемон — %s! Соседи спешат переписать поздравления", c.Name))
			}
		}
	}
}

// GreatPowers возвращает список великих держав (от сильнейшей к слабейшей).
func (e *Engine) GreatPowers() []string {
	if e == nil || e.Arena == nil {
		return nil
	}
	return append([]string(nil), e.Arena.GreatPowers...)
}

// IsGreatPower сообщает, входит ли страна в пятёрку великих держав.
func (e *Engine) IsGreatPower(countryID string) bool {
	if e == nil || e.Arena == nil {
		return false
	}
	return containsString(e.Arena.GreatPowers, countryID)
}

// GreatPowerRank — место страны в рейтинге (1 — сильнейшая; 0 — нет данных).
func (e *Engine) GreatPowerRank(countryID string) int {
	if e == nil || e.Countries[countryID] == nil {
		return 0
	}
	for i, id := range e.greatPowerOrder() {
		if id == countryID {
			return i + 1
		}
	}
	return 0
}

// ---------- Сферы влияния ----------

func (e *Engine) arenaClaimCount(ownerID string) int {
	if e == nil || e.Arena == nil {
		return 0
	}
	n := 0
	for _, cl := range e.Arena.Claims {
		if cl != nil && cl.OwnerID == ownerID {
			n++
		}
	}
	return n
}

func (e *Engine) findClaim(ownerID, targetID string) *ImperialClaim {
	if e == nil || e.Arena == nil {
		return nil
	}
	for _, cl := range e.Arena.Claims {
		if cl != nil && cl.OwnerID == ownerID && cl.TargetID == targetID {
			return cl
		}
	}
	return nil
}

// HasClaim сообщает, заявлена ли сфера влияния ownerID в стране targetID.
func (e *Engine) HasClaim(ownerID, targetID string) bool {
	return e.findClaim(ownerID, targetID) != nil
}

// ArenaClaimCooldowns — оставшиеся дни до новой сферы влияния.
func (e *Engine) ArenaClaimCooldown(c *Country) int {
	if c == nil {
		return 0
	}
	return c.ArenaClaimCooldown
}

// CanClaimSphere проверяет заявление сферы влияния в стране target.
func (e *Engine) CanClaimSphere(c *Country, targetID string) error {
	if e == nil || c == nil {
		return errors.New("страна не найдена")
	}
	if e.Arena == nil || !e.Arena.Enabled {
		return errors.New("«Мировая арена» ещё не открыта")
	}
	target := e.Countries[targetID]
	if target == nil || target.ID == c.ID {
		return errors.New("выберите другую державу")
	}
	if !c.ArenaReady {
		e.EnsureArenaCountry(c)
	}
	if !e.IsGreatPower(c.ID) {
		return fmt.Errorf("сферы влияния доступны только великим державам (сейчас место %d)", e.GreatPowerRank(c.ID))
	}
	if e.IsGreatPower(target.ID) {
		return errors.New("великая держава не станет чьей-то сферой влияния")
	}
	if target.ID == e.PlayerCountry && c.ID != e.PlayerCountry {
		return errors.New("народ игрока сам выбирает свою судьбу")
	}
	if c.Overlord == target.ID || target.Overlord == c.ID {
		return errors.New("сюзерен и вассал уже связаны присягой")
	}
	if e.IsAtWar(c.ID, target.ID) {
		return errors.New("сначала заключите мир: во время войны сферы не делят")
	}
	if e.findClaim(c.ID, target.ID) != nil {
		return errors.New("сфера влияния в этой стране уже заявлена")
	}
	if e.arenaClaimCount(c.ID) >= ArenaClaimMaxPerCountry {
		return fmt.Errorf("у державы уже %d сферы влияния — больше не положено", ArenaClaimMaxPerCountry)
	}
	if c.ArenaClaimCooldown > 0 {
		return fmt.Errorf("новую сферу можно заявить через %d дн.", c.ArenaClaimCooldown)
	}
	if c.Treasury+1e-9 < ArenaClaimCost {
		return fmt.Errorf("на сферу влияния нужно %.0f казны", ArenaClaimCost)
	}
	return nil
}

// ClaimSphere заявляет сферу влияния: стоимость, рост напряжения, престиж.
func (e *Engine) ClaimSphere(countryID, targetID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanClaimSphere(c, targetID); err != nil {
		return err
	}
	target := e.Countries[targetID]
	c.Treasury -= ArenaClaimCost
	c.ArenaClaimCooldown = ArenaClaimCooldownDays
	c.ArenaClaimsMade++
	e.Arena.Claims = append(e.Arena.Claims, &ImperialClaim{
		OwnerID: c.ID, TargetID: target.ID, Since: e.Time, Influence: 0,
	})
	e.Arena.Tension = clampFloat(e.Arena.Tension+2, 0, 100)
	e.ChangeRelations(c.ID, target.ID, -10)
	if c.DynastyReady {
		e.addDynastyPrestige(c, 3)
	}
	c.LaughPoints += 3
	if target.PowerReady {
		target.Turmoil = clampFloat(target.Turmoil+2, 0, 100)
	}
	e.addPlayersChronicle(fmt.Sprintf("Страна %s заявила сферу влияния в стране %s: послы уже распаковывают чемоданы, а местные газеты спорят о «партнёрстве»", c.Name, target.Name), c.ID, target.ID)
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: %s заявляет сферу влияния в стране %s — рынки сбыта и порты под присмотром", c.Name, target.Name))
	return nil
}

func (e *Engine) consolidateSphere(cl *ImperialClaim) {
	if cl == nil || cl.Consolidated || e.Arena == nil {
		return
	}
	owner, target := e.Countries[cl.OwnerID], e.Countries[cl.TargetID]
	if owner == nil || target == nil {
		return
	}
	cl.Consolidated = true
	cl.ConsolidatedDay = e.Time
	cl.Influence = 100
	owner.ArenaSpheres++
	owner.LaughPoints += 6
	if owner.DynastyReady {
		e.addDynastyPrestige(owner, 4)
	}
	// Контрибуция: часть казны «партнёра» перетекает в метрополию (не более 80).
	tribute := math.Min(80, math.Max(0, target.Treasury)*0.15)
	if tribute > 0 {
		target.Treasury -= tribute
		owner.Treasury += tribute
	}
	e.ChangeRelations(owner.ID, target.ID, -15)
	if target.PowerReady {
		target.Turmoil = clampFloat(target.Turmoil+4, 0, 100)
	}
	if target.AnxietyReady {
		target.SocialAnxiety = clampFloat(target.SocialAnxiety+3, 0, 100)
	}
	e.addPlayersChronicle(fmt.Sprintf("Сфера влияния страны %s в стране %s закреплена: контрибуция %.0f казны, торговля +3%%, наука +1%%, +6 смеха и +4 престижа дома", owner.Name, target.Name, tribute), owner.ID, target.ID)
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: %s окончательно взяла страну %s под своё крыло — местные чиновники перешли на новые бланки", owner.Name, target.Name))
}

func (e *Engine) aiClaimSphere(c *Country) {
	a := e.Arena
	if a == nil || c == nil || c.ID == e.PlayerCountry || !e.IsGreatPower(c.ID) {
		return
	}
	if e.arenaClaimCount(c.ID) >= 2 || c.ArenaClaimCooldown > 0 || c.Treasury < ArenaClaimCost+100 {
		return
	}
	// ИИ не трогает страну игрока и уже занятые своими сферы цели.
	var candidates []string
	for _, id := range e.CountryIDs() {
		t := e.Countries[id]
		if t == nil || id == c.ID || id == e.PlayerCountry || e.IsGreatPower(id) {
			continue
		}
		if e.findClaim(c.ID, id) != nil || e.IsAtWar(c.ID, id) || c.Overlord == id || t.Overlord == c.ID {
			continue
		}
		if t.Overlord != "" && t.Overlord != c.ID {
			continue // уже чья-то марионетка
		}
		candidates = append(candidates, id)
	}
	if len(candidates) == 0 {
		return
	}
	pick := candidates[int(stableHash(c.ID, "arena-ai-claim", fmt.Sprintf("%d", e.Time/10))%uint32(len(candidates)))]
	_ = e.ClaimSphere(c.ID, pick)
}

// ---------- Мировые кризисы ----------

// ArenaCrisisOptionCost — цена выбранного варианта решения кризиса.
func ArenaCrisisOptionCost(option string) float64 {
	if option == "compromise" {
		return ArenaCompromiseCost
	}
	return 0
}

// ArenaCrisisOptionTitle — название варианта решения кризиса.
func ArenaCrisisOptionTitle(option string) string {
	switch option {
	case "yield":
		return "Уступить"
	case "compromise":
		return "Компромисс"
	case "defy":
		return "Твёрдо стоять"
	}
	return option
}

func (e *Engine) spawnArenaCrisis() {
	a := e.Arena
	if a == nil || !a.Enabled || a.PendingCrisis != nil || a.WorldWarActive {
		return
	}
	gps := append([]string(nil), a.GreatPowers...)
	if len(gps) < 2 {
		return
	}
	h := stableHash("arena-crisis", fmt.Sprintf("%d", e.Time), fmt.Sprintf("%d", a.CrisisSeq))
	// Если есть конкурирующие сферы — кризис прежде всего вокруг них.
	var target, ca, cb string
	var overlapping []*ImperialClaim
	for i, cl := range a.Claims {
		if cl == nil || cl.Consolidated {
			continue
		}
		for j := i + 1; j < len(a.Claims); j++ {
			other := a.Claims[j]
			if other != nil && !other.Consolidated && other.TargetID == cl.TargetID && other.OwnerID != cl.OwnerID {
				overlapping = append(overlapping, cl)
				break
			}
		}
	}
	if len(overlapping) > 0 {
		cl := overlapping[int(h)%len(overlapping)]
		ca, cb = cl.OwnerID, ""
		for _, other := range a.Claims {
			if other != nil && other.OwnerID != ca && other.TargetID == cl.TargetID {
				cb = other.OwnerID
				break
			}
		}
		target = cl.TargetID
		if cb == "" {
			cb = gps[0]
			if cb == ca {
				cb = gps[1]
			}
		}
	} else {
		ia := int(h % uint32(len(gps)))
		ib := (ia + 1 + int((h>>8)%uint32(len(gps)-1))) % len(gps)
		ca, cb = gps[ia], gps[ib]
		// Цель — не великая держава и не игрок (если есть из кого выбрать).
		var cands []string
		for _, id := range e.CountryIDs() {
			if !containsString(gps, id) && id != e.PlayerCountry {
				cands = append(cands, id)
			}
		}
		if len(cands) > 0 {
			target = cands[int((h>>16)%uint32(len(cands)))]
		}
	}
	name := func(id string) string {
		if c := e.Countries[id]; c != nil {
			return c.Name
		}
		return id
	}
	targetName := "нейтральных землях"
	if target != "" && e.Countries[target] != nil {
		targetName = "стране " + e.Countries[target].Name
	}
	title, text, flavor := "", "", ""
	switch int((h >> 24) % 4) {
	case 0:
		title = "Спор за рынки"
		text = fmt.Sprintf("%s и %s делят рынки и порты в %s. Послы уже пишут гневные ноты, а газеты — ещё более гневные передовицы.", name(ca), name(cb), targetName)
		flavor = "«Это не конфликт, а очень громкие торговые переговоры»"
	case 1:
		title = "Таможенная война"
		text = fmt.Sprintf("%s обвиняет %s в демпинге гусиного пуха и грозит пошлинами на всё, включая дипломатические ноты.", name(ca), name(cb))
		flavor = "«Пошлина — это налог на чужую наглость»"
	case 2:
		title = "Гусиный пролив"
		text = fmt.Sprintf("%s и %s не поделили морской пролив: корабли обоих флотов демонстративно плавают кругами и сигналят друг другу.", name(ca), name(cb))
		flavor = "«Свобода судоходства — для своих, ограничения — для остальных»"
	default:
		title = "Наследный вопрос"
		text = fmt.Sprintf("В %s объявился претендент с родословной длиной в три тома. %s поддерживает одного, %s — другого, а сам претендент пока поддерживает себя.", targetName, name(ca), name(cb))
		flavor = "«Корона — дело семейное. Жаль, что семей у нас много»"
	}
	a.CrisisSeq++
	a.Crises++
	a.LastCrisisDay = e.Time
	cr := &ArenaCrisis{
		ID:          fmt.Sprintf("crisis-%d", a.CrisisSeq),
		Title:       title,
		Text:        text,
		Flavor:      flavor,
		CountryA:    ca,
		CountryB:    cb,
		TargetID:    target,
		DaysLeft:    ArenaCrisisDays,
		TensionGain: ArenaCrisisDefyTension,
		StartedDay:  e.Time,
	}
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: мировой кризис — «%s». %s", title, text))
	a.PendingCrisis = cr
	// Следующий кризис — не раньше чем через 45–65 дней.
	a.NextCrisisDay = e.Time + e.arenaCrisisIntervalForRules() + int((h>>4)%20)
	// В режиме бога и в тестовых партиях без игрока кризис разрешается сам.
	if e.GodMode || e.PlayerCountry == "" {
		opt := []string{"compromise", "yield", "defy"}[int(h>>28)%3]
		e.applyArenaCrisisOption(opt)
	}
}

// AreCrisisOptions — доступные решения кризиса для страны (yield всегда, compromise при казне, defy всегда).
func (e *Engine) CanArenaCrisisOption(c *Country, option string) error {
	if c == nil {
		return errors.New("страна не найдена")
	}
	switch option {
	case "yield", "defy":
		return nil
	case "compromise":
		if c.Treasury+1e-9 < ArenaCompromiseCost {
			return fmt.Errorf("на компромисс нужно %.0f казны", ArenaCompromiseCost)
		}
		return nil
	}
	return fmt.Errorf("неизвестный вариант решения кризиса: %s", option)
}

// ArenaCrisisAction разрешает активный мировой кризис: yield, compromise или defy.
func (e *Engine) ArenaCrisisAction(countryID, option string) error {
	a := e.Arena
	if a == nil || !a.Enabled {
		return errors.New("«Мировая арена» ещё не открыта")
	}
	if a.PendingCrisis == nil {
		return errors.New("сейчас нет активного мирового кризиса")
	}
	actor := e.Countries[countryID]
	if actor == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if err := e.CanArenaCrisisOption(actor, option); err != nil {
		return err
	}
	e.applyArenaCrisisOption(option)
	return nil
}

func (e *Engine) applyArenaCrisisOption(option string) {
	a := e.Arena
	if a == nil || a.PendingCrisis == nil {
		return
	}
	cr := a.PendingCrisis
	a.PendingCrisis = nil
	a.ResolvedCrises++
	actor := e.Countries[e.PlayerCountry]
	if e.GodMode {
		actor = nil
	}
	if actor == nil && len(a.GreatPowers) > 0 {
		actor = e.Countries[a.GreatPowers[0]]
	}
	switch option {
	case "yield":
		a.Tension = clampFloat(a.Tension-ArenaCrisisYieldDrop, 0, 100)
		a.Escalation -= 2
		if a.Escalation < 0 {
			a.Escalation = 0
		}
		if actor != nil {
			actor.ArenaCrisesHandled++
			actor.LaughPoints += 2
			if actor.DynastyReady {
				e.addLegitimacy(actor, -2)
			}
		}
		e.ChangeRelations(cr.CountryA, cr.CountryB, 5)
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: кризис «%s» улажен уступками — стороны делают вид, что так и планировали", cr.Title))
		a.CrisisHistory = appendCrisisHistory(a.CrisisHistory, fmt.Sprintf("День %d: «%s» — уступили (напряжение −%.0f)", e.Time, cr.Title, ArenaCrisisYieldDrop))
	case "compromise":
		a.Tension = clampFloat(a.Tension-ArenaCrisisCompromiseDrop, 0, 100)
		if a.Escalation > 0 {
			a.Escalation--
		}
		if actor != nil && !e.GodMode {
			actor.Treasury -= ArenaCompromiseCost
			actor.ArenaCrisesHandled++
			actor.ArenaCompromises++
			actor.LaughPoints += 4
			if actor.DynastyReady {
				e.addDynastyPrestige(actor, 1)
			}
		}
		e.ChangeRelations(cr.CountryA, cr.CountryB, 12)
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: кризис «%s» разрешён компромиссом — дипломаты пьют чай и подписывают протокол", cr.Title))
		a.CrisisHistory = appendCrisisHistory(a.CrisisHistory, fmt.Sprintf("День %d: «%s» — компромисс (напряжение −%.0f)", e.Time, cr.Title, ArenaCrisisCompromiseDrop))
	case "defy":
		gain := cr.TensionGain
		if gain <= 0 {
			gain = ArenaCrisisDefyTension
		}
		a.Tension = clampFloat(a.Tension+gain, 0, 100)
		a.Escalation++
		if a.Escalation > 12 {
			a.Escalation = 12
		}
		if actor != nil {
			actor.ArenaCrisesHandled++
			actor.ArenaHardline++
			actor.LaughPoints += 5
			if actor.DynastyReady {
				e.addDynastyPrestige(actor, 5)
			}
		}
		e.ChangeRelations(cr.CountryA, cr.CountryB, -20)
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: кризис «%s» — державы заняли твёрдую позицию, порох на складах снова пересчитали", cr.Title))
		a.CrisisHistory = appendCrisisHistory(a.CrisisHistory, fmt.Sprintf("День %d: «%s» — твёрдая позиция (напряжение +%.0f)", e.Time, cr.Title, gain))
	}
	e.maybeTriggerWorldWar()
}

func appendCrisisHistory(hist []string, entry string) []string {
	hist = append(hist, entry)
	if len(hist) > 12 {
		hist = append([]string(nil), hist[len(hist)-12:]...)
	}
	return hist
}

// ---------- Мировая война ----------

// CanConveneSummit проверяет созыв мирной конференции / конференции о разоружении.
func (e *Engine) CanConveneSummit(c *Country, choice string) error {
	if e == nil || c == nil {
		return errors.New("страна не найдена")
	}
	a := e.Arena
	if a == nil || !a.Enabled {
		return errors.New("«Мировая арена» ещё не открыта")
	}
	if choice == "" {
		choice = "white"
	}
	switch choice {
	case "white", "reparations", "disarmament":
	default:
		return fmt.Errorf("неизвестный вариант конференции: %s", choice)
	}
	if !e.IsGreatPower(c.ID) {
		return fmt.Errorf("созывать мировые конференции могут только великие державы (сейчас место %d)", e.GreatPowerRank(c.ID))
	}
	if c.ArenaSummitCooldown > 0 {
		return fmt.Errorf("новая конференция будет доступна через %d дн.", c.ArenaSummitCooldown)
	}
	if c.Treasury+1e-9 < ArenaSummitCost {
		return fmt.Errorf("на конференцию нужно %.0f казны", ArenaSummitCost)
	}
	if a.WorldWarActive {
		if choice == "reparations" && a.WorldWar != nil && !containsString(a.WorldWar.CampA, c.ID) && !containsString(a.WorldWar.CampB, c.ID) {
			return errors.New("ваша держава не участвует в этой войне — контрибуции требовать не с кого")
		}
		return nil
	}
	if a.Tension < 30 {
		return fmt.Errorf("напряжение и так низкое (%.0f%%) — конференция подождёт", a.Tension)
	}
	if choice == "reparations" {
		return errors.New("контрибуции требуют только после победы в мировой войне")
	}
	return nil
}

// ConveneSummit созывает мировую конференцию: white, reparations или disarmament.
func (e *Engine) ConveneSummit(countryID, choice string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if choice == "" {
		choice = "white"
	}
	if err := e.CanConveneSummit(c, choice); err != nil {
		return err
	}
	a := e.Arena
	c.Treasury -= ArenaSummitCost
	c.ArenaSummitCooldown = ArenaSummitCooldownDays
	c.ArenaSummitsHeld++
	a.Summits++
	a.LastSummitDay = e.Time
	c.LaughPoints += 4
	if c.DynastyReady {
		e.addDynastyPrestige(c, 3)
	}
	if a.WorldWarActive {
		leaderA, leaderB := "", ""
		playerCamp := "A"
		if a.WorldWar != nil {
			leaderA, leaderB = a.WorldWar.LeaderA, a.WorldWar.LeaderB
			if containsString(a.WorldWar.CampB, c.ID) {
				playerCamp = "B"
			}
		}
		reduction := ArenaWorldWarSummitDrop
		if choice == "reparations" {
			opponentID := leaderB
			if playerCamp == "B" {
				opponentID = leaderA
			}
			if opp := e.Countries[opponentID]; opp != nil && opp.ID != c.ID {
				reparations := math.Min(150, math.Max(0, opp.Treasury)*0.15)
				if reparations > 0 {
					opp.Treasury -= reparations
					c.Treasury += reparations
				}
				e.ChangeRelations(c.ID, opponentID, -15)
				if c.DynastyReady {
					e.addDynastyPrestige(c, 4)
				}
				if opp.DynastyReady {
					e.addDynastyPrestige(opp, -3)
				}
				e.addWorldNews(fmt.Sprintf("Жёлтая газета: мирная конференция завершилась! %s получает контрибуцию %.0f казны, а %s обещает «в следующий раз всё пересчитать»", c.Name, reparations, opp.Name))
			}
			reduction = 20
		} else if choice == "disarmament" {
			reduction = 35
			if c.DynastyReady {
				e.addDynastyPrestige(c, 2)
			}
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: %s созвала конференцию о разоружении — пушки сдают на металлолом, а дипломаты получают медали", c.Name))
		} else {
			c.LaughPoints += 2
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: %s созвала мирную конференцию — белый мир подписан, границы остаются как были", c.Name))
		}
		a.Tension = clampFloat(a.Tension-reduction, 0, 100)
		e.endWorldWar(0)
		e.addPlayersChronicle(fmt.Sprintf("Страна %s провела мировую конференцию: война окончена, напряжение −%.0f, +4 смеха и +3 престижа дома", c.Name, reduction), c.ID)
	} else {
		a.Tension = clampFloat(a.Tension-ArenaSummitTensionDrop, 0, 100)
		if c.DynastyReady {
			e.addLegitimacy(c, 2)
		}
		e.addWorldNews(fmt.Sprintf("Жёлтая газета: %s провела конференцию о разоружении — напряжение в мире спало на %.0f", c.Name, ArenaSummitTensionDrop))
		e.addPlayersChronicle(fmt.Sprintf("Страна %s провела конференцию о разоружении: напряжение −%.0f, +4 смеха, легитимность +2", c.Name, ArenaSummitTensionDrop), c.ID)
	}
	return nil
}

func (e *Engine) maybeTriggerWorldWar() {
	a := e.Arena
	if a == nil || !a.Enabled || a.WorldWarActive || a.PendingCrisis != nil {
		return
	}
	if a.Tension < ArenaWorldWarTension || len(a.GreatPowers) < 2 {
		return
	}
	if e.Time < a.LastWorldWarDay+ArenaWorldWarCooldown && a.WorldWars > 0 {
		return
	}
	e.triggerWorldWar()
}

func (e *Engine) triggerWorldWar() {
	a := e.Arena
	if a == nil || a.WorldWarActive || len(a.GreatPowers) < 2 {
		return
	}
	leaderA := a.GreatPowers[0]
	leaderB := a.GreatPowers[1]
	worst := 1 << 30
	for _, id := range a.GreatPowers[1:] {
		rel := e.RelationBetween(leaderA, id)
		if rel < worst {
			worst = rel
			leaderB = id
		}
	}
	campA, campB := []string{leaderA}, []string{leaderB}
	for _, id := range e.CountryIDs() {
		if id == leaderA || id == leaderB || e.Countries[id] == nil {
			continue
		}
		ra, rb := e.RelationBetween(id, leaderA), e.RelationBetween(id, leaderB)
		if ra > rb || (ra == rb && stableHash("arena-camp", id, fmt.Sprintf("%d", e.Time))%2 == 0) {
			campA = append(campA, id)
		} else {
			campB = append(campB, id)
		}
	}
	clearTruce := func(x, y string) {
		if cx := e.Countries[x]; cx != nil && cx.Truces != nil {
			delete(cx.Truces, y)
		}
		if cy := e.Countries[y]; cy != nil && cy.Truces != nil {
			delete(cy.Truces, x)
		}
	}
	startWar := func(x, y string) {
		if x == "" || y == "" || x == y || e.Countries[x] == nil || e.Countries[y] == nil {
			return
		}
		if e.IsAtWar(x, y) {
			return
		}
		e.removeAlly(x, y)
		clearTruce(x, y)
		_ = e.declareWarInternal(x, y, false)
	}
	startWar(leaderA, leaderB)
	for _, x := range campA {
		if x != leaderA {
			startWar(x, leaderB)
		}
	}
	for _, y := range campB {
		if y != leaderB {
			startWar(y, leaderA)
		}
	}
	a.WorldWarActive = true
	a.WorldWar = &WorldWarState{StartedAt: e.Time, LeaderA: leaderA, LeaderB: leaderB, CampA: campA, CampB: campB}
	a.WorldWars++
	a.LastWorldWarDay = e.Time
	a.Tension = clampFloat(math.Max(a.Tension, 90)+5, 0, 100)
	na, nb := leaderA, leaderB
	if ca, cb := e.Countries[leaderA], e.Countries[leaderB]; ca != nil && cb != nil {
		na, nb = ca.Name, cb.Name
	}
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: МИРОВАЯ ВОЙНА! %s и союзники против %s и их лагеря. Мобилизация объявлена, биржи закрыты, гуси призваны в действующую армию", na, nb))
	e.addPlayersChronicle(fmt.Sprintf("Началась мировая война: %s (лагерь А) против %s (лагерь Б). В лагере А — %d стран, в лагере Б — %d", na, nb, len(campA), len(campB)), leaderA, leaderB)
	a.CrisisHistory = appendCrisisHistory(a.CrisisHistory, fmt.Sprintf("День %d: началась мировая война (%s против %s)", e.Time, na, nb))
}

// endWorldWar завершает мировую войну и все порождённые ею конфликты.
func (e *Engine) endWorldWar(tensionDrop float64) {
	a := e.Arena
	if a == nil || !a.WorldWarActive {
		return
	}
	ww := a.WorldWar
	if ww != nil {
		for _, x := range ww.CampA {
			for _, y := range ww.CampB {
				if w := e.warBetween(x, y); w != nil {
					e.makePeaceInternal(w)
				}
			}
		}
	}
	a.WorldWarActive = false
	a.WorldWar = nil
	a.LastWorldWarDay = e.Time
	a.Tension = clampFloat(a.Tension-tensionDrop, 0, 100)
}

func (e *Engine) arenaActiveWarsBetweenCamps(ww *WorldWarState) int {
	if ww == nil {
		return 0
	}
	n := 0
	for _, x := range ww.CampA {
		for _, y := range ww.CampB {
			if e.warBetween(x, y) != nil {
				n++
			}
		}
	}
	return n
}

// ---------- Ежедневный тик ----------

func (e *Engine) arenaTensionTarget() float64 {
	a := e.Arena
	if a == nil {
		return 0
	}
	target := 8.0
	wars := len(e.Wars)
	if wars > 0 {
		target += math.Min(25, float64(wars)*1.5)
	}
	claims := len(a.Claims)
	if claims > 0 {
		target += math.Min(20, float64(claims)*1.2)
	}
	// Конкурирующие сферы в одной стране добавляют жару.
	rival := 0
	for i, cl := range a.Claims {
		if cl == nil || cl.Consolidated {
			continue
		}
		for j := i + 1; j < len(a.Claims); j++ {
			o := a.Claims[j]
			if o != nil && o.OwnerID != cl.OwnerID && o.TargetID == cl.TargetID {
				rival++
			}
		}
	}
	if rival > 0 {
		target += math.Min(24, float64(rival)*6)
	}
	if a.WorldWarActive {
		target += 25
	}
	if a.PendingCrisis != nil {
		target += 10
	}
	// Твёрдая позиция в кризисах оставляет след: каждый нерешённый мирным
	// путём кризис (Escalation) поднимает цель напряжения до +45.
	if a.Escalation > 0 {
		target += math.Min(45, float64(a.Escalation)*7)
	}
	return clampFloat(target, 0, 100)
}

func (e *Engine) processArenaCountry(c *Country) {
	if c == nil || e.Arena == nil || !e.Arena.Enabled || !c.ArenaReady {
		return
	}
	if c.ArenaClaimCooldown > 0 {
		c.ArenaClaimCooldown--
	}
	if c.ArenaSummitCooldown > 0 {
		c.ArenaSummitCooldown--
	}
	if c.ID != e.PlayerCountry && e.Time%5 == int(stableHash(c.ID, "arena-ai")%5) {
		e.aiClaimSphere(c)
	}
}

func (e *Engine) processArena() {
	a := e.Arena
	if a == nil || !a.Enabled {
		return
	}
	// Великие державы и их смена.
	e.updateGreatPowers()
	if a.WorldWarActive && a.WorldWar != nil && e.arenaActiveWarsBetweenCamps(a.WorldWar) == 0 {
		// Все войны коалиций закончились сами — мировая война угасает.
		a.WorldWarActive = false
		a.WorldWar = nil
		a.LastWorldWarDay = e.Time
		e.addWorldNews("Жёлтая газета: мировая война угасла сама собой — армии разошлись, а дипломаты делают вид, что так и задумывали")
	}
	// Напряжение уже на пределе — война может начаться до плавного спада.
	e.maybeTriggerWorldWar()
	// Сферы влияния растут.
	for _, cl := range a.Claims {
		if cl == nil || cl.Consolidated {
			continue
		}
		owner, target := e.Countries[cl.OwnerID], e.Countries[cl.TargetID]
		if owner == nil || target == nil {
			continue
		}
		if e.IsAtWar(cl.OwnerID, cl.TargetID) {
			continue
		}
		rate := ArenaClaimInfluencePerDay
		if e.IsTradePartner(cl.OwnerID, cl.TargetID) || e.IsAlly(cl.OwnerID, cl.TargetID) {
			rate += 0.25
		}
		if e.arenaPoliticalTies(cl.OwnerID) {
			rate += 0.1
		}
		cl.Influence = clampFloat(cl.Influence+rate, 0, 100)
		if cl.Influence >= 100 {
			e.consolidateSphere(cl)
		}
	}
	// Активный кризис: если игрок молчит, он разрешается уступкой.
	if a.PendingCrisis != nil {
		a.PendingCrisis.DaysLeft--
		if a.PendingCrisis.DaysLeft <= 0 {
			e.addWorldNews(fmt.Sprintf("Жёлтая газета: кризис «%s» угас сам — никто не решился на твёрдое слово, и все облегчённо выдохнули", a.PendingCrisis.Title))
			e.applyArenaCrisisOption("yield")
		}
	}
	// Напряжение плавно движется к цели.
	target := e.arenaTensionTarget()
	a.Tension = clampFloat(a.Tension+(target-a.Tension)*0.05, 0, 100)
	if e.Time > 0 && e.Time%5 == 0 {
		a.TensionHistory = append(a.TensionHistory, math.Round(a.Tension*10)/10)
		if len(a.TensionHistory) > 36 {
			a.TensionHistory = append([]float64(nil), a.TensionHistory[len(a.TensionHistory)-36:]...)
		}
	}
	// Новый кризис по расписанию.
	if a.PendingCrisis == nil && !a.WorldWarActive && e.Time >= a.NextCrisisDay {
		e.spawnArenaCrisis()
		if a.NextCrisisDay <= e.Time {
			a.NextCrisisDay = e.Time + e.arenaCrisisIntervalForRules() + int(stableHash("arena-next-crisis", fmt.Sprintf("%d", e.Time))%20)
		}
	}
	e.maybeTriggerWorldWar()
}

func (e *Engine) arenaPoliticalTies(ownerID string) bool {
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil || !containsString(c.Laws, "law_arbitration") {
			continue
		}
		if c.ID == ownerID {
			return true
		}
	}
	return false
}

// ArenaAction — единая точка входа для действий слоя:
// claim_sphere (target), crisis (choice), summit (choice).
func (e *Engine) ArenaAction(countryID, kind, target, choice string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	switch kind {
	case "claim_sphere":
		return e.ClaimSphere(countryID, target)
	case "crisis":
		return e.ArenaCrisisAction(countryID, choice)
	case "summit":
		return e.ConveneSummit(countryID, choice)
	}
	return fmt.Errorf("неизвестное действие «Мировой арены»: %s", kind)
}

// ArenaSphereCount — число закреплённых сфер влияния страны.
func (e *Engine) ArenaSphereCount(countryID string) int {
	if c := e.Countries[countryID]; c != nil {
		return c.ArenaSpheres
	}
	return 0
}

// ArenaTensionTarget — публичная цель мирового напряжения (для интерфейса).
func (e *Engine) ArenaTensionTarget() float64 {
	return e.arenaTensionTarget()
}

// ArenaClaimCount — сколько сфер (заявленных или закреплённых) у державы.
func (e *Engine) ArenaClaimCount(ownerID string) int {
	return e.arenaClaimCount(ownerID)
}
