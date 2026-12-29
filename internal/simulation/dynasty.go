package simulation

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// «Корона и кровь» (0.13): династии, наследники, легитимность, регентство,
// заговоры и претенденты. Система включается только в живой партии
// (PlayerCountry != "" и DynastyReady), поэтому старые тесты движка,
// сохранения и точные проверки экономики остаются прежними.
const (
	HeirAdultAge             = 16 // совершеннолетие наследника (лет)
	HeirYearDays             = 30 // дворцовый год: наследники растут быстро
	LegitimacyDefault        = 60 // легитимность старого сейва/нового правителя
	LegitimacyMax            = 100
	DynastyPrestigeMax       = 100
	PlotTrigger              = 70 // с какой шкалы заговора начинается отсчёт до переворота
	PlotDaysToCoup           = 12 // сколько дней заговор на пике зреет до переворота
	CoronationCost           = 80.0
	CoronationCooldownDays   = 45
	CoronationLegitimacyGain = 10
	HeirMarriageNobleCost    = 30.0
	HeirMarriageForeignCost  = 40.0
	ExposePlotCost           = 40.0
	BuyPretenderCost         = 100.0
	TonsureCost              = 20.0
	ExileCost                = 30.0
	ChangeRegentCost         = 30.0
	ElectionDays             = 12
)

// Heir — наследник (или преемник в республике) правящего дома.
type Heir struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Age           int    `json:"age"`
	AgeDays       int    `json:"age_days,omitempty"`
	Upbringing    string `json:"upbringing,omitempty"` // воин / мудрец / купец / гусевод / интриган
	Quirk         string `json:"quirk,omitempty"`      // причуда, с которой взойдёт на трон
	Claim         int    `json:"claim"`                // 0..100 — сила притязаний
	Loyalty       int    `json:"loyalty"`              // 0..100 — лояльность правителю
	Legitimacy    int    `json:"legitimacy"`           // 0..100 — легитимность при восшествии
	Designated    bool   `json:"designated,omitempty"`
	Married       bool   `json:"married,omitempty"`
	Spouse        string `json:"spouse,omitempty"`
	SpouseHouse   string `json:"spouse_house,omitempty"`
	SpouseCountry string `json:"spouse_country,omitempty"`
	Dynasty       string `json:"dynasty,omitempty"`
}

// IsAdult сообщает, достиг ли наследник совершеннолетия.
func (h *Heir) IsAdult() bool {
	return h != nil && h.Age >= HeirAdultAge
}

// DaysToAdult — сколько дней осталось до совершеннолетия (0 — уже взрослый).
func (h *Heir) DaysToAdult() int {
	if h == nil || h.IsAdult() {
		return 0
	}
	return (HeirAdultAge-h.Age)*HeirYearDays - h.AgeDays
}

// UpbringingDef — вариант воспитания наследника.
type UpbringingDef struct {
	ID              string
	Title           string
	Description     string
	Quirk           string
	Cost            float64
	ClaimBonus      int
	LegitimacyBonus int
}

var upbringingDefs = []UpbringingDef{
	{ID: "warrior", Title: "Воин", Description: "Скачет впереди свиты и лично проверяет прочность вражеских стен.", Quirk: "warrior", Cost: 60, ClaimBonus: 5, LegitimacyBonus: 2},
	{ID: "sage", Title: "Мудрец", Description: "Читает книги на ночь и спорит с придворными астрологами до утра.", Quirk: "philosopher", Cost: 60, ClaimBonus: 3, LegitimacyBonus: 5},
	{ID: "merchant", Title: "Купец", Description: "Умеет считать казну и знает, сколько стоит гусь на всех рынках мира.", Quirk: "merchant", Cost: 60, ClaimBonus: 0, LegitimacyBonus: 3},
	{ID: "goose", Title: "Гусевод", Description: "Воспитан на сказках о трофейных гусях и считает их лучшими дипломатами.", Quirk: "goose_lover", Cost: 50, ClaimBonus: 2, LegitimacyBonus: 2},
	{ID: "schemer", Title: "Интриган", Description: "Знает, кто с кем в ссоре, и умеет вовремя шепнуть нужное имя.", Quirk: "eccentric", Cost: 70, ClaimBonus: 8, LegitimacyBonus: 0},
}

// Upbringings возвращает каталог вариантов воспитания.
func Upbringings() []UpbringingDef {
	out := append([]UpbringingDef(nil), upbringingDefs...)
	return out
}

// LookupUpbringing ищет вариант воспитания по ID.
func LookupUpbringing(id string) (UpbringingDef, bool) {
	for _, d := range upbringingDefs {
		if d.ID == id {
			return d, true
		}
	}
	return UpbringingDef{}, false
}

// RegencyState — регентство при малолетнем правителе.
type RegencyState struct {
	RegentName     string `json:"regent_name"`
	RegentRole     string `json:"regent_role,omitempty"` // chancellor/treasurer/marshal/spiritual/noble
	RegentCourtier string `json:"regent_courtier,omitempty"`
	DaysLeft       int    `json:"days_left"`
	UsurpRisk      int    `json:"usurp_risk,omitempty"` // 0..100
	Loyalty        int    `json:"loyalty,omitempty"`    // 0..100 — лояльность регента
}

// ElectionState — выборы правителя в выборной монархии.
type ElectionState struct {
	Candidates []string `json:"candidates"`
	DaysLeft   int      `json:"days_left"`
	Reason     string   `json:"reason,omitempty"`
}

// Pretender — претендент на престол (или политический соперник).
type Pretender struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	House     string `json:"house,omitempty"`
	Origin    string `json:"origin"` // kin, bastard, noble, foreign, regent, displaced
	Claim     int    `json:"claim"`
	Plot      int    `json:"plot"`    // 0..100 — шкала заговора
	Support   int    `json:"support"` // 0..100 — поддержка при дворе
	CountryID string `json:"country_id,omitempty"`
	Status    string `json:"status,omitempty"` // "" — активен; bought, exposed, monastery, exiled, dead, won
	DaysHigh  int    `json:"days_high,omitempty"`
}

// Active сообщает, что претендент всё ещё плетёт интриги.
func (p *Pretender) Active() bool { return p != nil && p.Status == "" }

// PretenderOriginTitle — человекочитаемое происхождение претендента.
func PretenderOriginTitle(origin string) string {
	switch origin {
	case "kin":
		return "Родня правителя"
	case "bastard":
		return "Бастард"
	case "noble":
		return "Обиженный дворянин"
	case "foreign":
		return "Иностранный принц"
	case "regent":
		return "Регент"
	case "displaced":
		return "Свергнутый наследник"
	default:
		return "Претендент"
	}
}

// LegitimacyValue возвращает легитимность правителя (0 в старом сейве = 60).
func (r *Ruler) LegitimacyValue() int {
	if r == nil {
		return 0
	}
	if r.Legitimacy <= 0 {
		return LegitimacyDefault
	}
	if r.Legitimacy > LegitimacyMax {
		return LegitimacyMax
	}
	return r.Legitimacy
}

// LegitimacyValue — удобная обёртка для страны.
func (c *Country) LegitimacyValue() int {
	if c == nil || c.Ruler == nil {
		return 0
	}
	return c.Ruler.LegitimacyValue()
}

func clampRange(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func stableHash(parts ...string) uint32 {
	return countryHash(strings.Join(parts, ":"))
}

func isMonarchyLike(gov string) bool {
	return gov == "monarchy" || gov == "theocracy" || gov == "elective_monarchy"
}

func isElectiveMonarchy(gov string) bool { return gov == "elective_monarchy" }

// addLegitimacy меняет легитимность правителя (1..100).
func (e *Engine) addLegitimacy(c *Country, delta int) {
	if c == nil || c.Ruler == nil || delta == 0 {
		return
	}
	c.Ruler.Legitimacy = clampRange(c.Ruler.LegitimacyValue()+delta, 1, LegitimacyMax)
}

// addDynastyPrestige меняет престиж правящего дома (0..100).
func (e *Engine) addDynastyPrestige(c *Country, delta int) {
	if c == nil || delta == 0 {
		return
	}
	c.DynastyPrestige = clampRange(c.DynastyPrestige+delta, 0, DynastyPrestigeMax)
}

func heirNameFor(c *Country, seq int) string {
	if c == nil {
		return "Наследник"
	}
	h := stableHash(c.ID, "heir-name", fmt.Sprintf("%d", seq))
	return rulerFirstNames[int(h%uint32(len(rulerFirstNames)))]
}

func quirkForHeir(c *Country, seq int) string {
	h := stableHash(c.ID, "heir-quirk", fmt.Sprintf("%d", seq))
	// quirkDefs[0] — нейтральная «none», случайно не выпадает.
	return quirkDefs[1+int(h%uint32(len(quirkDefs)-1))].ID
}

func regentNameFor(c *Country, seq int) string {
	h := stableHash(c.ID, "regent-name", fmt.Sprintf("%d", seq))
	name := rulerFirstNames[int(h%uint32(len(rulerFirstNames)))]
	surname := courtSurnames[int((h>>8)%uint32(len(courtSurnames)))]
	return name + " " + surname
}

func rulerTermFor(c *Country, salt string) int {
	h := stableHash(c.ID, "term", salt)
	switch c.Government {
	case "republic", "oligarchy":
		return 90 + int(h%50)
	case "military_junta":
		return 150 + int(h%90)
	default:
		return 190 + int(h%120)
	}
}

func newDeterministicRuler(c *Country, name, dynasty, quirk, salt string) *Ruler {
	if name == "" {
		h := stableHash(c.ID, "ruler-name", salt)
		name = rulerFirstNames[int(h%uint32(len(rulerFirstNames)))]
	}
	if dynasty == "" {
		if isMonarchyLike(c.Government) && c.Ruler != nil {
			dynasty = RulerDynasty(c.Ruler)
		} else {
			dynasty = dynastyForName(name)
		}
	}
	if quirk == "" {
		quirk = quirkForHeir(c, int(stableHash(c.ID, "ruler-quirk", salt)%1000))
	}
	h := stableHash(c.ID, "ruler-meta", salt)
	return &Ruler{
		Name: name, Dynasty: dynasty, Quirk: quirk,
		TicksLeft:  rulerTermFor(c, salt),
		Age:        26 + int(h%28),
		AgeDays:    int((h >> 5) % uint32(HeirYearDays)),
		Legitimacy: 55 + int((h>>10)%21),
	}
}

// ensureRulerMeta заполняет новые поля старого правителя (старые сейвы,
// события вроде кота Барсика или смены правления) без ГПСЧ.
func (e *Engine) ensureRulerMeta(c *Country) {
	if c == nil || c.Ruler == nil {
		return
	}
	r := c.Ruler
	if r.Age <= 0 {
		r.Age = 26 + int(stableHash(c.ID, "age", r.Name)%28)
	}
	if r.Legitimacy <= 0 {
		base := 62 + int(stableHash(c.ID, "leg", r.Name)%12)
		if c.Government == "republic" || c.Government == "oligarchy" {
			base = 60 + int(stableHash(c.ID, "leg", r.Name)%10)
		}
		r.Legitimacy = clampRange(base, 1, LegitimacyMax)
	}
	if c.DynastyPrestige <= 0 {
		c.DynastyPrestige = 35 + int(stableHash(c.ID, "prestige", RulerDynasty(r))%20)
	}
}

func (e *Engine) generateHeir(c *Country, ageMin, ageMax int) *Heir {
	if c == nil || ageMax < ageMin {
		return nil
	}
	c.HeirSeq++
	seq := c.HeirSeq
	h := stableHash(c.ID, "heir", fmt.Sprintf("%d", seq))
	age := ageMin + int(h%uint32(ageMax-ageMin+1))
	dynasty := ""
	if isMonarchyLike(c.Government) && c.Ruler != nil {
		dynasty = RulerDynasty(c.Ruler)
	}
	if dynasty == "" {
		dynasty = RulerDynasty(c.Ruler)
	}
	name := heirNameFor(c, seq)
	if !isMonarchyLike(c.Government) {
		dynasty = dynastyForName(name)
	}
	claim := 55 + int((h>>7)%31)
	legit := 58 + int((h>>12)%23)
	loyalty := 55 + int((h>>17)%31)
	heir := &Heir{
		ID: fmt.Sprintf("%s-h%d", c.ID, seq), Name: name, Age: age,
		AgeDays: int((h >> 21) % uint32(HeirYearDays)), Quirk: quirkForHeir(c, seq),
		Claim: claim, Loyalty: loyalty, Legitimacy: legit, Dynasty: dynasty,
	}
	return heir
}

// EnsureDynasty готовит династические данные страны (идемпотентно, без ГПСЧ).
func (e *Engine) EnsureDynasty(c *Country) {
	if e == nil || c == nil {
		return
	}
	if c.Ruler == nil {
		c.Ruler = newDeterministicRuler(c, "", "", "", "initial")
	}
	e.ensureRulerMeta(c)
	if c.Heirs == nil {
		c.Heirs = []*Heir{}
	}
	if c.Pretenders == nil {
		c.Pretenders = []*Pretender{}
	}
	if c.DynastyReady {
		return
	}
	// Наследники: 1–2 у обычных стран, 2 у выборной монархии.
	heirCount := 1 + int(stableHash(c.ID, "heir-count")%2)
	if isElectiveMonarchy(c.Government) {
		heirCount = 2
	}
	for i := 0; i < heirCount; i++ {
		minAge, maxAge := 14, 19
		if i > 0 {
			minAge, maxAge = 6, 13
		}
		if h := e.generateHeir(c, minAge, maxAge); h != nil {
			if i == 0 {
				h.Designated = true
			}
			c.Heirs = append(c.Heirs, h)
		}
	}
	// У части стран сразу есть недовольный претендент — для интриг.
	if stableHash(c.ID, "initial-pretender")%100 < 55 {
		e.spawnPretender(c, pickPretenderOrigin(c, c.LegitimacyValue()))
	}
	c.DynastyReady = true
}

// EnsureDynasties включает «Корону и кровь» для всех стран живой партии.
func (e *Engine) EnsureDynasties() {
	if e == nil {
		return
	}
	for _, id := range e.CountryIDs() {
		e.EnsureDynasty(e.Countries[id])
	}
}

// SyncDynastyAfterRuleChange обновляет династию после смены правления,
// дворцового переворота или события, заменившего правителя.
func (e *Engine) SyncDynastyAfterRuleChange(c *Country, keepPrestige bool) {
	if e == nil || c == nil || !c.DynastyReady {
		return
	}
	e.ensureRulerMeta(c)
	if !keepPrestige {
		c.DynastyPrestige = 35 + int(stableHash(c.ID, "prestige", RulerDynasty(c.Ruler))%20)
	}
	// Старые наследники от прежней династии теряют статус: формируем новых.
	c.Heirs = c.Heirs[:0]
	c.Election = nil
	c.Regency = nil
	for i := 0; i < 2; i++ {
		minAge, maxAge := 14, 19
		if i > 0 {
			minAge, maxAge = 6, 13
		}
		if h := e.generateHeir(c, minAge, maxAge); h != nil {
			h.Designated = i == 0
			h.Dynasty = RulerDynasty(c.Ruler)
			c.Heirs = append(c.Heirs, h)
		}
	}
}

func pickPretenderOrigin(c *Country, legitimacy int) string {
	h := stableHash(c.ID, "pretender-origin", fmt.Sprintf("%d", eTimeSalt(c)))
	switch {
	case c != nil && c.Regency != nil:
		return "regent"
	case legitimacy < 40:
		if h%2 == 0 {
			return "noble"
		}
		return "foreign"
	case h%3 == 0:
		return "bastard"
	case h%3 == 1:
		return "kin"
	default:
		return "noble"
	}
}

// eTimeSalt не использует время и ГПСЧ — просто стабильная соль для разных
// претендентов одной страны.
func eTimeSalt(c *Country) int {
	if c == nil {
		return 0
	}
	return len(c.Pretenders)*7 + c.PretenderSeq
}

func (e *Engine) spawnPretender(c *Country, origin string) *Pretender {
	if c == nil || c.Ruler == nil {
		return nil
	}
	active := 0
	for _, p := range c.Pretenders {
		if p.Active() {
			active++
		}
	}
	if active >= 3 {
		return nil
	}
	c.PretenderSeq++
	seq := c.PretenderSeq
	h := stableHash(c.ID, "pretender", fmt.Sprintf("%d", seq), origin)
	name := rulerFirstNames[int(h%uint32(len(rulerFirstNames)))]
	house := RulerDynasty(c.Ruler)
	countryID := ""
	switch origin {
	case "bastard":
		house = RulerDynasty(c.Ruler) // кровь та же, но бумаги подкачали
	case "noble":
		house = courtSurnames[int((h>>5)%uint32(len(courtSurnames)))]
	case "foreign":
		// Иностранный принц из страны, с которой есть династический брак.
		if len(c.RoyalTies) > 0 {
			partnerID := c.RoyalTies[int(h%uint32(len(c.RoyalTies)))]
			if partner := e.Countries[partnerID]; partner != nil && partner.Ruler != nil {
				countryID = partnerID
				house = RulerDynasty(partner.Ruler)
			}
		}
		if countryID == "" {
			origin = "noble"
			house = courtSurnames[int((h>>5)%uint32(len(courtSurnames)))]
		}
	case "regent":
		if c.Regency != nil {
			house = dynastyForName(c.Regency.RegentName)
		}
	case "kin":
		house = RulerDynasty(c.Ruler)
	}
	claim := 30 + int((h>>9)%26)
	switch origin {
	case "kin":
		claim += 10
	case "bastard":
		claim += 5
	case "foreign":
		claim += 8
	}
	p := &Pretender{
		ID: fmt.Sprintf("%s-p%d", c.ID, seq), Name: name, House: house, Origin: origin,
		Claim: clampRange(claim, 10, 90), Plot: 10 + int((h>>14)%16), Support: 25 + int((h>>19)%31),
		CountryID: countryID,
	}
	c.Pretenders = append(c.Pretenders, p)
	text := fmt.Sprintf("В стране %s объявился претендент на престол: %s (%s, дом %s). При дворе уже спорят, кого посадить, а кого помазать", c.Name, p.Name, PretenderOriginTitle(p.Origin), p.House)
	e.addCountryChronicle(c, text)
	// В газету — только про страны, где есть игрок, иначе газета утонет в претендентах.
	if c.ID == e.PlayerCountry || origin == "foreign" || len(e.WorldNews) < 40 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
	return p
}

func activePretenders(c *Country) []*Pretender {
	if c == nil {
		return nil
	}
	out := make([]*Pretender, 0, len(c.Pretenders))
	for _, p := range c.Pretenders {
		if p.Active() {
			out = append(out, p)
		}
	}
	return out
}

// ActivePretenders возвращает активных претендентов страны (для интерфейса).
func ActivePretenders(c *Country) []*Pretender { return activePretenders(c) }

// RegentRoleTitle — название роли регента для интерфейса.
func RegentRoleTitle(role string) string {
	if role == "noble" || role == "" {
		return "Знатный регент"
	}
	if slot, ok := LookupCourtSlot(role); ok {
		return slot.Title
	}
	return role
}

// ElectiveMonarchyID — ID выборной монархии (0.13).
const ElectiveMonarchyID = "elective_monarchy"

// PretenderByID ищет претендента страны по ID.
func PretenderByID(c *Country, id string) *Pretender {
	if c == nil {
		return nil
	}
	for _, p := range c.Pretenders {
		if p != nil && p.ID == id {
			return p
		}
	}
	return nil
}

// HeirByID ищет наследника страны по ID.
func HeirByID(c *Country, id string) *Heir {
	if c == nil {
		return nil
	}
	for _, h := range c.Heirs {
		if h != nil && h.ID == id {
			return h
		}
	}
	return nil
}

func designatedHeir(c *Country) *Heir {
	if c == nil {
		return nil
	}
	for _, h := range c.Heirs {
		if h != nil && h.Designated {
			return h
		}
	}
	return nil
}

// HasAdultHeir сообщает, есть ли у страны совершеннолетний наследник.
func (c *Country) HasAdultHeir() bool {
	if c == nil {
		return false
	}
	for _, h := range c.Heirs {
		if h.IsAdult() {
			return true
		}
	}
	return false
}

// bestHeir выбирает наследника для престола: назначенный, затем лучший по притязаниям.
func bestHeir(c *Country) *Heir {
	if c == nil || len(c.Heirs) == 0 {
		return nil
	}
	candidates := make([]*Heir, 0, len(c.Heirs))
	for _, h := range c.Heirs {
		if h != nil {
			candidates = append(candidates, h)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.Designated != b.Designated {
			return a.Designated
		}
		if a.IsAdult() != b.IsAdult() {
			return a.IsAdult()
		}
		sa := a.Claim + a.Legitimacy + a.Loyalty/3
		sb := b.Claim + b.Legitimacy + b.Loyalty/3
		if sa != sb {
			return sa > sb
		}
		return a.ID < b.ID
	})
	return candidates[0]
}

func removeHeir(c *Country, id string) {
	if c == nil {
		return
	}
	kept := c.Heirs[:0]
	for _, h := range c.Heirs {
		if h != nil && h.ID != id {
			kept = append(kept, h)
		}
	}
	c.Heirs = kept
}

func (e *Engine) heirNameForLog(c *Country, fallback string) string {
	if c != nil && c.Ruler != nil {
		return c.Ruler.Name
	}
	return fallback
}

func (e *Engine) pickRegent(c *Country) (name, role, courtierID string, loyalty int) {
	h := stableHash(c.ID, "regent", fmt.Sprintf("%d", e.Time/30))
	roles := []string{CourtSlotChancellor, CourtSlotMarshal, CourtSlotTreasurer, CourtSlotSpiritual}
	for i := 0; i < len(roles); i++ {
		slot := roles[(i+int(h%uint32(len(roles))))%len(roles)]
		if ct := e.CourtierInSlot(c, slot); ct != nil {
			return ct.Name, slot, ct.ID, 45 + int(h%31)
		}
	}
	return regentNameFor(c, int(h%1000)), "noble", "", 42 + int(h%25)
}

func (e *Engine) startRegency(c *Country, days int) {
	if c == nil {
		return
	}
	if days < 1 {
		days = HeirYearDays
	}
	name, role, courtierID, loyalty := e.pickRegent(c)
	leg := c.LegitimacyValue()
	risk := 12 + (LegitimacyMax-leg)/3 + (100-loyalty)/4
	risk = clampRange(risk, 5, 80)
	c.Regency = &RegencyState{
		RegentName: name, RegentRole: role, RegentCourtier: courtierID,
		DaysLeft: days, UsurpRisk: risk, Loyalty: loyalty,
	}
	e.addLegitimacy(c, -10)
	text := fmt.Sprintf("В стране %s — регентство: малолетний правитель %s ещё не правит, а регент %s уже правит вовсю. Срок: %d дн.", c.Name, c.Ruler.Name, name, days)
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
}

func (e *Engine) finishRegency(c *Country) {
	if c == nil || c.Regency == nil {
		return
	}
	regent := c.Regency.RegentName
	c.Regency = nil
	c.RegenciesSurvived++
	if c.Ruler != nil {
		c.Ruler.TicksLeft = rulerTermFor(c, fmt.Sprintf("regency-%d", c.RegenciesSurvived))
	}
	e.addLegitimacy(c, 12)
	c.LaughPoints += 5
	text := fmt.Sprintf("Регентство в стране %s окончено! %s взошёл(шла) на престол, а регент %s получил(а) почётную грамоту и место у окна", c.Name, c.Ruler.Name, regent)
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
}

func (e *Engine) regentUsurp(c *Country) {
	if c == nil || c.Regency == nil || c.Ruler == nil {
		return
	}
	reg := c.Regency
	oldHeirName := c.Ruler.Name
	oldDynasty := RulerDynasty(c.Ruler)
	next := newDeterministicRuler(c, reg.RegentName, dynastyForName(reg.RegentName), "", fmt.Sprintf("usurp-%d", c.Usurpations))
	next.Epithet = "Захвативший трон"
	next.Legitimacy = 35
	c.Ruler = next
	c.Regency = nil
	c.Usurpations++
	c.RulerChanges++
	e.addLegitimacy(c, 0) // фиксируем 35
	e.applyLoyaltyShift(c, map[string]float64{"nobility": -4, "peasants": -3, "clergy": -2}, 1)
	c.LaughPoints += 2
	text := fmt.Sprintf("Регент %s сверг юного правителя страны %s и сам надел корону! Новый государь из дома %s обещает «порядок, дисциплину и никаких гусей по коридорам»", reg.RegentName, c.Name, RulerDynasty(next))
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
	// Свергнутый наследник становится претендентом.
	p := &Pretender{
		ID: fmt.Sprintf("%s-p%d", c.ID, c.PretenderSeq+1), Name: oldHeirName, House: oldDynasty,
		Origin: "displaced", Claim: 62, Plot: 18, Support: 35,
	}
	c.PretenderSeq++
	c.Pretenders = append(c.Pretenders, p)
}

// dynastySuccession обрабатывает смерть/окончание срока правителя в живой партии.
func (e *Engine) dynastySuccession(c *Country) {
	if c == nil || c.Ruler == nil {
		return
	}
	old := c.Ruler
	oldDynasty := RulerDynasty(old)
	if isElectiveMonarchy(c.Government) {
		e.startElection(c)
		return
	}
	heir := bestHeir(c)
	if heir == nil {
		c.RulerChanges++
		next := newDeterministicRuler(c, "", "", "", fmt.Sprintf("fresh-%d", c.RulerChanges))
		next.Dynasty = dynastyForName(next.Name)
		next.Legitimacy = 45
		c.Ruler = next
		e.addLegitimacy(c, 0)
		e.addDynastyPrestige(c, -5)
		text := fmt.Sprintf("В стране %s пресеклась династия: наследников нет, и знать в срочном порядке выбрала %s из дома %s. Легитимность нового правителя, мягко говоря, обсуждается", c.Name, next.Name, RulerDynasty(next))
		e.addPlayersChronicle(text, c.ID)
		e.addWorldNews("Жёлтая газета: " + text)
		e.spawnPretender(c, "noble")
		return
	}
	c.RulerChanges++
	removeHeir(c, heir.ID)
	next := e.rulerFromHeir(c, heir, old)
	c.Ruler = next
	if !heir.IsAdult() {
		e.startRegency(c, heir.DaysToAdult())
	} else {
		e.addDynastyPrestige(c, 2)
		c.LaughPoints += 3
	}
	event := "Новый государь"
	switch c.Government {
	case "republic", "oligarchy":
		event = "Выборы"
	case "military_junta":
		event = "Новый вождь хунты"
	}
	houseNote := ""
	if RulerDynasty(next) == oldDynasty {
		houseNote = "Династия продолжилась — семейные рецепты пирога сохранены."
	} else {
		houseNote = fmt.Sprintf("У власти новый дом %s.", RulerDynasty(next))
	}
	text := fmt.Sprintf("%s в стране %s: %s («%s») принял(а) дела у %s. %s", event, c.Name, next.Name, quirkTitle(next.Quirk), old.Name, houseNote)
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
}

func (e *Engine) rulerFromHeir(c *Country, heir *Heir, old *Ruler) *Ruler {
	dynasty := heir.Dynasty
	if dynasty == "" {
		if isMonarchyLike(c.Government) && old != nil {
			dynasty = RulerDynasty(old)
		} else {
			dynasty = dynastyForName(heir.Name)
		}
	}
	quirk := heir.Quirk
	if quirk == "" {
		quirk = quirkForHeir(c, int(stableHash(c.ID, "heir-quirk-fallback", heir.ID)%1000))
	}
	leg := heir.Legitimacy
	if leg <= 0 {
		leg = 60
	}
	leg = clampRange(leg+c.DynastyPrestige/10, 1, LegitimacyMax)
	if !heir.IsAdult() {
		leg = clampRange(leg-10, 1, LegitimacyMax)
	}
	return &Ruler{
		Name: heir.Name, Dynasty: dynasty, Quirk: quirk,
		TicksLeft: rulerTermFor(c, "heir-"+heir.ID),
		Age:       heir.Age, AgeDays: heir.AgeDays,
		Legitimacy: leg, Spouse: heir.Spouse, SpouseHouse: heir.SpouseHouse, SpouseCountry: heir.SpouseCountry,
		ReignDays: 0,
	}
}

func (e *Engine) electionCandidates(c *Country) []*Heir {
	out := make([]*Heir, 0, len(c.Heirs))
	for _, h := range c.Heirs {
		if h != nil {
			out = append(out, h)
		}
	}
	return out
}

func (e *Engine) electionWinner(c *Country) *Heir {
	cands := e.electionCandidates(c)
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		sa := a.Claim + a.Legitimacy + a.Loyalty/4
		if a.Designated {
			sa += 15
		}
		sb := b.Claim + b.Legitimacy + b.Loyalty/4
		if b.Designated {
			sb += 15
		}
		if sa != sb {
			return sa > sb
		}
		return a.ID < b.ID
	})
	return cands[0]
}

func (e *Engine) startElection(c *Country) {
	cands := e.electionCandidates(c)
	if len(cands) == 0 {
		// Наследников нет — как при угасшей династии.
		c.Election = nil
		c.RulerChanges++
		next := newDeterministicRuler(c, "", "", "", fmt.Sprintf("elect-fresh-%d", c.RulerChanges))
		next.Dynasty = dynastyForName(next.Name)
		next.Legitimacy = 45
		c.Ruler = next
		c.LaughPoints += 2
		text := fmt.Sprintf("Выборная монархия в стране %s осталась без кандидатов: Совет знати в панике избрал %s из дома %s и сделал вид, что так и задумано", c.Name, next.Name, RulerDynasty(next))
		e.addPlayersChronicle(text, c.ID)
		e.addWorldNews("Жёлтая газета: " + text)
		e.spawnPretender(c, "noble")
		return
	}
	if len(cands) == 1 || c.ID != e.PlayerCountry {
		winner := e.electionWinner(c)
		e.installElected(c, winner)
		return
	}
	ids := make([]string, 0, len(cands))
	for _, h := range cands {
		ids = append(ids, h.ID)
	}
	c.Election = &ElectionState{Candidates: ids, DaysLeft: ElectionDays}
	text := fmt.Sprintf("В выборной монархии %s начались выборы государя: Совет знати выбирает из %d кандидатов. Через %d дн. гусиный жребий решит, если Совет не решит раньше", c.Name, len(ids), ElectionDays)
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
}

func (e *Engine) installElected(c *Country, heir *Heir) {
	if c == nil || heir == nil {
		return
	}
	old := c.Ruler
	c.RulerChanges++
	removeHeir(c, heir.ID)
	next := e.rulerFromHeir(c, heir, old)
	next.Dynasty = RulerDynasty(next)
	c.Ruler = next
	c.Election = nil
	if !heir.IsAdult() {
		e.startRegency(c, heir.DaysToAdult())
	} else {
		e.addDynastyPrestige(c, 2)
		c.LaughPoints += 4
	}
	text := fmt.Sprintf("Совет знати стран %s избрал государем %s («%s»). Инаугурационная речь длилась сорок минут, из них тридцать — благодарности гусям", c.Name, next.Name, quirkTitle(next.Quirk))
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
}

// ElectHeir выбирает победителя выборов (только для игрока).
func (e *Engine) ElectHeir(countryID, heirID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if c.Election == nil {
		return errors.New("сейчас нет выборов государя")
	}
	allowed := false
	for _, id := range c.Election.Candidates {
		if id == heirID {
			allowed = true
			break
		}
	}
	if !allowed {
		return errors.New("этот кандидат не участвует в выборах")
	}
	heir := HeirByID(c, heirID)
	if heir == nil {
		return errors.New("кандидат уже не может быть избран")
	}
	e.installElected(c, heir)
	return nil
}

// triggerCoup свергает правителя в пользу заговорщика.
func (e *Engine) triggerCoup(c *Country, p *Pretender) {
	if c == nil || p == nil || c.Ruler == nil {
		return
	}
	old := c.Ruler
	oldDynasty := RulerDynasty(old)
	next := newDeterministicRuler(c, p.Name, p.House, "", fmt.Sprintf("coup-%d", c.Usurpations))
	if next.Dynasty == "" {
		next.Dynasty = p.House
	}
	next.Epithet = "Узурпатор"
	next.Legitimacy = 35
	next.Dynasty = p.House
	c.Ruler = next
	c.Regency = nil
	c.Election = nil
	p.Status = "won"
	c.Usurpations++
	c.RulerChanges++
	e.addLegitimacy(c, 0)
	c.DynastyPrestige = clampRange(c.DynastyPrestige-10, 0, DynastyPrestigeMax)
	e.applyLoyaltyShift(c, map[string]float64{"nobility": -5, "peasants": -3, "workers": -2}, 1)
	c.LaughPoints += 2
	text := fmt.Sprintf("Переворот в стране %s! %s (%s) сверг(ла) правителя %s и занял(а) трон под шумок и звон бокалов. Новый государь обещает «сильную руку и никаких заговоров, кроме одобренных лично»", c.Name, p.Name, PretenderOriginTitle(p.Origin), old.Name)
	if e.Soften && e.startOverthrowSmuta(c) {
		text += fmt.Sprintf(". Свержение власти: Смутное время (%d дн.) — налоги −30%%, наука −25%%, торговля −20%%, армия −20%%", OverthrowDaysDuration)
	}
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
	// Старый наследник/правитель становится претендентом.
	if len(c.Heirs) > 0 {
		h := c.Heirs[0]
		np := &Pretender{
			ID: fmt.Sprintf("%s-p%d", c.ID, c.PretenderSeq+1), Name: h.Name, House: oldDynasty,
			Origin: "displaced", Claim: 58, Plot: 15, Support: 30,
		}
		c.PretenderSeq++
		c.Pretenders = append(c.Pretenders, np)
	}
	if oldDynasty == p.House {
		// Курьёз на память: узурпатор из того же дома — «наша семейная разборка».
		c.LaughPoints += 2
	}
}

// processDynasty — ежедневный тик «Короны и крови»: взросление, легитимность,
// регентство, заговоры, выборы и ИИ-решения.
func (e *Engine) processDynasty(c *Country) {
	if c == nil || e.PlayerCountry == "" || !c.DynastyReady {
		return
	}
	e.ensureRulerMeta(c)
	if c.Ruler == nil {
		return
	}
	// Взросление правителя и наследников.
	c.Ruler.ReignDays++
	c.Ruler.AgeDays++
	if c.Ruler.AgeDays >= HeirYearDays {
		c.Ruler.AgeDays = 0
		c.Ruler.Age++
	}
	for _, h := range c.Heirs {
		if h == nil || h.IsAdult() {
			continue
		}
		h.AgeDays++
		if h.AgeDays >= HeirYearDays {
			h.AgeDays = 0
			h.Age++
			if h.Age == HeirAdultAge {
				text := fmt.Sprintf("Наследник страны %s — %s — достиг совершеннолетия. Теперь он имеет право портить отношения с соседями лично", c.Name, h.Name)
				e.addPlayersChronicle(text, c.ID)
				e.addWorldNews("Жёлтая газета: " + text)
				e.addLegitimacy(c, 1)
			}
		}
	}

	// Выборы в выборной монархии.
	if c.Election != nil {
		c.Election.DaysLeft--
		if c.Election.DaysLeft <= 0 {
			winner := e.electionWinner(c)
			if winner != nil {
				e.installElected(c, winner)
			} else {
				c.Election = nil
				e.dynastySuccession(c)
			}
		}
		return
	}

	// Регентство.
	if c.Regency != nil {
		reg := c.Regency
		reg.DaysLeft--
		// Риск узурпации растёт при слабой легитимности и нелояльном регенте.
		if e.Time%5 == 0 {
			e.addLegitimacy(c, -1)
		}
		if c.Ruler.LegitimacyValue() < 45 || reg.Loyalty < 45 {
			reg.UsurpRisk += 1
		}
		if reg.DaysLeft%10 == 0 && reg.UsurpRisk > 5 {
			reg.UsurpRisk--
		}
		reg.UsurpRisk = clampRange(reg.UsurpRisk, 0, 100)
		if reg.UsurpRisk >= 100 {
			e.regentUsurp(c)
			return
		}
		if reg.DaysLeft <= 0 {
			e.finishRegency(c)
		}
	}

	// Легитимность: мягко восстанавливается при порядке и падает в смуте.
	leg := c.Ruler.LegitimacyValue()
	if c.Regency == nil {
		switch {
		case c.Treasury+1e-9 < 0 && e.Time%10 == 0:
			e.addLegitimacy(c, -1)
		case e.Time%30 == 0 && c.Treasury > 0 && leg < LegitimacyMax:
			e.addLegitimacy(c, 1)
		}
		if c.WarWeariness >= 60 && e.Time%15 == 0 {
			e.addLegitimacy(c, -1)
		}
	}

	// Если наследников нет, рано или поздно родится новый.
	if len(c.Heirs) == 0 && c.Regency == nil && c.Election == nil && e.Time%45 == 0 {
		if h := e.generateHeir(c, 1, 5); h != nil {
			if isMonarchyLike(c.Government) {
				h.Dynasty = RulerDynasty(c.Ruler)
			}
			c.Heirs = append(c.Heirs, h)
			text := fmt.Sprintf("У правителя страны %s родился наследник %s — двор уже делит обязанности нянек и наставников", c.Name, h.Name)
			e.addPlayersChronicle(text, c.ID)
			e.addWorldNews("Жёлтая газета: " + text)
		}
	}

	// Новый претендент при слабой легитимности/регентстве/отсутствии наследников.
	active := activePretenders(c)
	leg = c.Ruler.LegitimacyValue()
	if len(active) == 0 && (leg < 45 || (c.Regency != nil && leg < 55) || len(c.Heirs) == 0) {
		period := 20
		if e.Time%period == int(stableHash(c.ID, "spawn-day")%uint32(period)) {
			e.spawnPretender(c, pickPretenderOrigin(c, leg))
		}
	}

	// Заговоры: шкала растёт только при реальных поводах.
	for _, p := range activePretenders(c) {
		gain := 0
		if leg < 45 {
			gain++
		}
		if c.Regency != nil && leg < 55 {
			gain++
		}
		if c.Treasury+1e-9 < 0 {
			gain++
		}
		if len(c.Heirs) == 0 {
			gain++
		}
		if len(e.enemyCountries(c.ID)) > 0 && leg < 55 {
			gain++
		}
		before := p.Plot
		if gain > 0 {
			p.Plot = clampRange(p.Plot+gain, 0, 100)
		} else if e.Time%15 == 0 && p.Plot > 0 {
			p.Plot--
		}
		if before < 50 && p.Plot >= 50 {
			text := fmt.Sprintf("Слухи в стране %s: претендент %s (%s) собирает недовольных в подвале под предлогом «дегустации кваса»", c.Name, p.Name, PretenderOriginTitle(p.Origin))
			e.addPlayersChronicle(text, c.ID)
		}
		if p.Plot >= PlotTrigger {
			if p.DaysHigh == 0 {
				text := fmt.Sprintf("Заговор в стране %s на грани! %s готовится «восстановить справедливость» — у вас %d дн., чтобы раскрыть или купить заговорщиков", c.Name, p.Name, PlotDaysToCoup)
				e.addPlayersChronicle(text, c.ID)
			}
			p.DaysHigh++
			if p.DaysHigh >= PlotDaysToCoup {
				e.triggerCoup(c, p)
				return
			}
		} else {
			p.DaysHigh = 0
		}
	}

	// Придворные вести раз в дворцовый сезон (30 дней): без ГПСЧ, чтобы не
	// сдвигать последовательность случайных событий движка.
	if e.Time > 0 && e.Time%30 == 0 {
		season := e.Time/30 + int(stableHash(c.ID, "dynasty-season")%3)
		if season%3 == 0 {
			e.fireDynastyFlavorEvent(c)
		}
	}

	if c.ID != e.PlayerCountry {
		e.aiDynasty(c)
	}
}

// fireDynastyFlavorEvent — небольшие династические происшествия для летописи
// и газеты: выбираются детерминированно по хешу страны и номеру сезона.
func (e *Engine) fireDynastyFlavorEvent(c *Country) {
	if c == nil || c.Ruler == nil {
		return
	}
	roll := int(stableHash(c.ID, "dynasty-flavor", fmt.Sprintf("%d", e.Time/30)) % 100)
	text := ""
	switch {
	case roll < 18 && len(activePretenders(c)) < 2:
		e.spawnPretender(c, "bastard")
		return
	case roll < 34:
		text = fmt.Sprintf("При дворе страны %s объявился бастард: претендует на фамильное серебро и место за столом. Правитель %s делает вид, что не замечает", c.Name, c.Ruler.Name)
		e.addLegitimacy(c, -1)
	case roll < 50:
		text = fmt.Sprintf("Королевская свадьба века в стране %s: танцевали до утра, съели гору пирогов, а один гусь получил титул барона", c.Name)
		e.addDynastyPrestige(c, 2)
		c.LaughPoints += 3
	case roll < 64:
		text = fmt.Sprintf("Придворный астролог страны %s предсказал переворот. Проверили — перепутал с расписанием смены караула", c.Name)
		c.LaughPoints += 4
	case roll < 78:
		c.LaughPoints += 3
		text = fmt.Sprintf("Гусь украл корону страны %s и три дня считался законным правителем. Корона возвращена, гусь повышен до советника", c.Name)
	case roll < 90:
		text = fmt.Sprintf("Двойник правителя страны %s раздавал подданным указы «на счастье». Народ в восторге, казна в недоумении", c.Name)
		c.LaughPoints += 2
		e.addDynastyPrestige(c, 1)
	default:
		if reg := c.Regency; reg != nil {
			text = fmt.Sprintf("В стране %s регент %s пообещал «править по совести и по расписанию». Совет знати уже ищет расписание", c.Name, reg.RegentName)
			reg.UsurpRisk = clampRange(reg.UsurpRisk-3, 0, 100)
		} else {
			text = fmt.Sprintf("Казначей страны %s нашёл в подвалах старый сундук с гербом и запиской «не открывать при государе»", c.Name)
			c.LaughPoints += 3
		}
	}
	if text == "" {
		return
	}
	if c.ID == e.PlayerCountry {
		e.addCountryChronicle(c, text)
	}
	if c.ID == e.PlayerCountry || len(e.WorldNews) < 80 || roll%2 == 0 {
		e.addWorldNews("Жёлтая газета: " + text)
	}
}

// aiDynasty — ИИ-страны сами воспитывают наследников, коронуются и давят заговоры.
// Действия детерминированы (без ГПСЧ) и ограничены казной, чтобы ИИ не стал
// непобедимым.
func (e *Engine) aiDynasty(c *Country) {
	if c == nil || c.ID == e.PlayerCountry || e.PlayerCountry == "" || !c.DynastyReady {
		return
	}
	if c.ID != e.PlayerCountry && (e.Time/AIInterval+countryStagger(c.ID))%7 != 0 {
		return
	}
	// Коронация при просевшей легитимности.
	if c.CoronationCooldown == 0 && c.Ruler.LegitimacyValue() < 55 && c.Treasury >= CoronationCost+80 {
		_ = e.HoldCoronation(c.ID)
	}
	// Воспитание назначенного наследника.
	if h := designatedHeir(c); h != nil && h.Upbringing == "" && c.Treasury >= 100 {
		// выбор наклонности зависит от характера страны
		ids := []string{"warrior", "sage", "merchant", "goose", "schemer"}
		idx := int(stableHash(c.ID, "ai-upbringing", h.ID)) % len(ids)
		_ = e.EducateHeir(c.ID, h.ID, ids[idx])
	}
	// Заговоры: покупаем, постригаем или раскрываем.
	for _, p := range activePretenders(c) {
		if p.Plot >= 45 {
			switch {
			case c.Treasury >= BuyPretenderCost+80 && p.Plot >= 65:
				_ = e.BuyPretender(c.ID, p.ID)
			case c.Treasury >= ExposePlotCost+50:
				_ = e.ExposePlot(c.ID, p.ID)
			case p.Plot >= PlotTrigger:
				_ = e.ExilePretender(c.ID, p.ID)
			}
		}
	}
	// Регент: при высокой угрозе меняем на придворного.
	if c.Regency != nil && c.Regency.UsurpRisk >= 60 && c.Treasury >= ChangeRegentCost+60 {
		roles := []string{CourtSlotChancellor, CourtSlotMarshal, CourtSlotTreasurer, CourtSlotSpiritual}
		for _, role := range roles {
			if e.CourtierInSlot(c, role) != nil {
				_ = e.ChangeRegent(c.ID, role)
				break
			}
		}
	}
}

// HeirTitle — подпись наследника для интерфейса и летописи.
func HeirTitle(h *Heir) string {
	if h == nil {
		return "нет наследника"
	}
	status := ""
	if h.IsAdult() {
		status = "совершеннолетний"
	} else {
		status = fmt.Sprintf("через %d дн. совершеннолетие", h.DaysToAdult())
	}
	return fmt.Sprintf("%s, %d лет (%s)", h.Name, h.Age, status)
}

// ---------- Действия игрока ----------

func (e *Engine) dynastyCountry(countryID string) (*Country, error) {
	c := e.Countries[countryID]
	if c == nil {
		return nil, fmt.Errorf("unknown country %q", countryID)
	}
	if !c.DynastyReady {
		e.EnsureDynasty(c)
	}
	if c.Ruler == nil {
		return nil, errors.New("у страны нет правителя")
	}
	e.ensureRulerMeta(c)
	return c, nil
}

// EducateHeir даёт наследнику воспитание и характер.
func (e *Engine) EducateHeir(countryID, heirID, upbringingID string) error {
	c, err := e.dynastyCountry(countryID)
	if err != nil {
		return err
	}
	heir := HeirByID(c, heirID)
	if heir == nil {
		return errors.New("наследник не найден")
	}
	if heir.Upbringing != "" {
		return errors.New("этот наследник уже получил воспитание")
	}
	def, ok := LookupUpbringing(upbringingID)
	if !ok {
		return errors.New("неизвестный вариант воспитания")
	}
	if c.Treasury+1e-9 < def.Cost {
		return fmt.Errorf("на воспитание нужно %.0f казны", def.Cost)
	}
	c.Treasury -= def.Cost
	heir.Upbringing = def.ID
	heir.Quirk = def.Quirk
	heir.Claim = clampRange(heir.Claim+def.ClaimBonus, 0, 100)
	heir.Legitimacy = clampRange(heir.Legitimacy+def.LegitimacyBonus, 0, 100)
	c.HeirsEducated++
	e.addDynastyPrestige(c, 3)
	c.LaughPoints += 3
	text := fmt.Sprintf("Наследник страны %s — %s — прошёл(ла) курс «%s». Двор делает ставки, что из этого вырастет", c.Name, heir.Name, def.Title)
	e.addCountryChronicle(c, text)
	return nil
}

// DesignateHeir назначает наследника престола.
func (e *Engine) DesignateHeir(countryID, heirID string) error {
	c, err := e.dynastyCountry(countryID)
	if err != nil {
		return err
	}
	heir := HeirByID(c, heirID)
	if heir == nil {
		return errors.New("наследник не найден")
	}
	for _, h := range c.Heirs {
		if h != nil {
			h.Designated = h.ID == heirID
			if h.ID != heirID && h.Claim > 5 {
				h.Claim -= 2
			}
		}
	}
	heir.Claim = clampRange(heir.Claim+3, 0, 100)
	e.addLegitimacy(c, 1)
	text := fmt.Sprintf("В стране %s официальным наследником объявлен(а) %s. Остальная родня уже пишет завещания и письма протеста", c.Name, heir.Name)
	e.addCountryChronicle(c, text)
	return nil
}

// MarryHeir устраивает брак наследника: с местной знатью или с иностранным домом.
func (e *Engine) MarryHeir(countryID, heirID, mode string) error {
	c, err := e.dynastyCountry(countryID)
	if err != nil {
		return err
	}
	heir := HeirByID(c, heirID)
	if heir == nil {
		return errors.New("наследник не найден")
	}
	if heir.Married {
		return errors.New("этот наследник уже в браке")
	}
	switch mode {
	case "noble":
		if c.Treasury+1e-9 < HeirMarriageNobleCost {
			return fmt.Errorf("на свадьбу со знатью нужно %.0f казны", HeirMarriageNobleCost)
		}
		c.Treasury -= HeirMarriageNobleCost
		h := stableHash(c.ID, "noble-spouse", heir.ID)
		spouse := rulerFirstNames[int(h%uint32(len(rulerFirstNames)))] + " " + courtSurnames[int((h>>7)%uint32(len(courtSurnames)))]
		heir.Married = true
		heir.Spouse = spouse
		heir.SpouseHouse = courtSurnames[int((h>>7)%uint32(len(courtSurnames)))]
		heir.Claim = clampRange(heir.Claim+5, 0, 100)
		heir.Legitimacy = clampRange(heir.Legitimacy+4, 0, 100)
		e.addLegitimacy(c, 2)
		e.addDynastyPrestige(c, 4)
		e.applyLoyaltyShift(c, map[string]float64{"nobility": 4}, 1)
		c.LaughPoints += 3
		text := fmt.Sprintf("Наследник страны %s %s женился/вышла замуж за %s из местного знатного дома: свадьбу гуляли три дня, гусь был почётным гостем", c.Name, heir.Name, spouse)
		e.addCountryChronicle(c, text)
		return nil
	case "foreign":
		if c.Treasury+1e-9 < HeirMarriageForeignCost {
			return fmt.Errorf("на иностранный брак нужно %.0f казны", HeirMarriageForeignCost)
		}
		// Лучший партнёр: сначала уже связанный браком, затем самые тёплые отношения.
		bestID := ""
		bestScore := -1 << 30
		alreadyTied := map[string]bool{}
		for _, id := range c.RoyalTies {
			alreadyTied[id] = true
		}
		for _, id := range e.CountryIDs() {
			if id == c.ID || e.IsAtWar(c.ID, id) {
				continue
			}
			other := e.Countries[id]
			if other == nil {
				continue
			}
			score := e.RelationBetween(c.ID, id)
			if alreadyTied[id] {
				score += 100
			}
			if other.Overlord == c.ID || c.Overlord == id {
				score -= 100
			}
			if score > bestScore {
				bestID, bestScore = id, score
			}
		}
		if bestID == "" || bestScore < -50 {
			return errors.New("не нашлось достойной иностранной партии: все соседи либо воюют, либо дуются")
		}
		partner := e.Countries[bestID]
		if partner == nil {
			return errors.New("иностранная держава не найдена")
		}
		c.Treasury -= HeirMarriageForeignCost
		h := stableHash(c.ID, "foreign-spouse", heir.ID, bestID)
		spouse := rulerFirstNames[int(h%uint32(len(rulerFirstNames)))] + " " + RulerDynasty(partner.Ruler)
		heir.Married = true
		heir.Spouse = spouse
		heir.SpouseHouse = RulerDynasty(partner.Ruler)
		heir.SpouseCountry = bestID
		heir.Claim = clampRange(heir.Claim+3, 0, 100)
		heir.Legitimacy = clampRange(heir.Legitimacy+3, 0, 100)
		if !containsString(c.RoyalTies, bestID) {
			c.RoyalTies = append(c.RoyalTies, bestID)
		}
		if !containsString(partner.RoyalTies, c.ID) {
			partner.RoyalTies = append(partner.RoyalTies, c.ID)
		}
		e.ChangeRelations(c.ID, bestID, 15)
		if e.RelationBetween(c.ID, bestID) < 55 {
			e.setRelation(c.ID, bestID, 55)
		}
		e.addDynastyPrestige(c, 6)
		e.addLegitimacy(c, 2)
		c.LaughPoints += 4
		text := fmt.Sprintf("Династический брак: наследник страны %s %s породнился/породнилась с домом %s (страна %s). На свадьбе съели трёх гусей, четвёртый получил дворянство", c.Name, heir.Name, RulerDynasty(partner.Ruler), partner.Name)
		e.addPlayersChronicle(text, c.ID, bestID)
		e.addWorldNews("Жёлтая газета: " + text)
		return nil
	default:
		return errors.New("неизвестный вид брака")
	}
}

// HoldCoronation устраивает коронацию и пир: легитимность, престиж и смех.
func (e *Engine) HoldCoronation(countryID string) error {
	c, err := e.dynastyCountry(countryID)
	if err != nil {
		return err
	}
	if c.Regency != nil {
		return errors.New("пока идёт регентство, короновать некого: наследник ещё мал")
	}
	if c.CoronationCooldown > 0 {
		return fmt.Errorf("следующая коронация будет доступна через %d дн.", c.CoronationCooldown)
	}
	if c.Treasury+1e-9 < CoronationCost {
		return fmt.Errorf("на коронацию и пир нужно %.0f казны", CoronationCost)
	}
	c.Treasury -= CoronationCost
	c.CoronationCooldown = CoronationCooldownDays
	e.addLegitimacy(c, CoronationLegitimacyGain)
	e.addDynastyPrestige(c, 5)
	c.LaughPoints += 5
	e.applyLoyaltyShift(c, map[string]float64{"nobility": 2, "clergy": 2, "peasants": 1}, 1)
	text := fmt.Sprintf("Коронация в стране %s: %s снова помазан(а) на царство, а на пиру съедено столько, что гуси подали жалобу в Совет", c.Name, c.Ruler.Name)
	e.addCountryChronicle(c, text)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// ChangeRegent меняет регента при малолетнем правителе.
func (e *Engine) ChangeRegent(countryID, role string) error {
	c, err := e.dynastyCountry(countryID)
	if err != nil {
		return err
	}
	if c.Regency == nil {
		return errors.New("регентства сейчас нет")
	}
	if c.Treasury+1e-9 < ChangeRegentCost {
		return fmt.Errorf("на смену регента нужно %.0f казны", ChangeRegentCost)
	}
	role = strings.TrimSpace(role)
	if role == "" || role == "noble" {
		name, _, cid, loyalty := e.pickRegent(c)
		c.Treasury -= ChangeRegentCost
		c.Regency.RegentName = name
		c.Regency.RegentRole = "noble"
		c.Regency.RegentCourtier = cid
		c.Regency.Loyalty = clampRange(loyalty+10, 0, 100)
		c.Regency.UsurpRisk = clampRange(c.Regency.UsurpRisk-15, 0, 100)
		e.addLegitimacy(c, 2)
		text := fmt.Sprintf("В стране %s сменился регент: теперь при малолетнем правителе заправляет %s. Старый регент уехал «писать мемуары»", c.Name, name)
		e.addCountryChronicle(c, text)
		return nil
	}
	if _, ok := LookupCourtSlot(role); !ok {
		return errors.New("неизвестная должность регента")
	}
	ct := e.CourtierInSlot(c, role)
	if ct == nil {
		return errors.New("на этой должности нет придворного")
	}
	c.Treasury -= ChangeRegentCost
	c.Regency.RegentName = ct.Name
	c.Regency.RegentRole = role
	c.Regency.RegentCourtier = ct.ID
	c.Regency.Loyalty = 60 + int(stableHash(c.ID, "regent-loyalty", ct.ID)%21)
	c.Regency.UsurpRisk = clampRange(c.Regency.UsurpRisk-15, 0, 100)
	e.addLegitimacy(c, 2)
	text := fmt.Sprintf("В стране %s регентом назначен(а) %s с должности «%s»: при малолетнем правителе теперь пригляд и порядок", c.Name, ct.Name, role)
	e.addCountryChronicle(c, text)
	return nil
}

func (e *Engine) activePretender(countryID, pretenderID string) (*Country, *Pretender, error) {
	c, err := e.dynastyCountry(countryID)
	if err != nil {
		return nil, nil, err
	}
	p := PretenderByID(c, pretenderID)
	if p == nil {
		return nil, nil, errors.New("претендент не найден")
	}
	if !p.Active() {
		return nil, nil, errors.New("этот претендент уже не опасен")
	}
	return c, p, nil
}

// ExposePlot раскрывает заговор и обнуляет его шкалу.
func (e *Engine) ExposePlot(countryID, pretenderID string) error {
	c, p, err := e.activePretender(countryID, pretenderID)
	if err != nil {
		return err
	}
	if c.Treasury+1e-9 < ExposePlotCost {
		return fmt.Errorf("на розыск и перевербовку свидетелей нужно %.0f казны", ExposePlotCost)
	}
	c.Treasury -= ExposePlotCost
	p.Status = "exposed"
	p.Plot = 0
	p.DaysHigh = 0
	c.PlotsFoiled++
	e.addLegitimacy(c, 3)
	e.addDynastyPrestige(c, 2)
	c.LaughPoints += 4
	text := fmt.Sprintf("Тайная канцелярия страны %s раскрыла заговор %s (%s): заговорщики опознаны по гусиному перу в петлице и приговорены к общественным работам", c.Name, p.Name, PretenderOriginTitle(p.Origin))
	e.addCountryChronicle(c, text)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// BuyPretender покупает лояльность претендента.
func (e *Engine) BuyPretender(countryID, pretenderID string) error {
	c, p, err := e.activePretender(countryID, pretenderID)
	if err != nil {
		return err
	}
	if c.Treasury+1e-9 < BuyPretenderCost {
		return fmt.Errorf("на выкуп претендента нужно %.0f казны", BuyPretenderCost)
	}
	c.Treasury -= BuyPretenderCost
	p.Status = "bought"
	p.Plot = 0
	p.DaysHigh = 0
	e.addLegitimacy(c, 5)
	e.addDynastyPrestige(c, 2)
	c.LaughPoints += 3
	text := fmt.Sprintf("Претендент %s из страны %s получил(а) тёплое место, поместье с гусями и пенсию — и внезапно разлюбил(а) трон", p.Name, c.Name)
	e.addCountryChronicle(c, text)
	return nil
}

// TonsurePretender постригает претендента в монахи.
func (e *Engine) TonsurePretender(countryID, pretenderID string) error {
	c, p, err := e.activePretender(countryID, pretenderID)
	if err != nil {
		return err
	}
	if c.Treasury+1e-9 < TonsureCost {
		return fmt.Errorf("на монастырь и свечи нужно %.0f казны", TonsureCost)
	}
	c.Treasury -= TonsureCost
	p.Status = "monastery"
	p.Plot = 0
	p.DaysHigh = 0
	e.addLegitimacy(c, -3)
	e.applyLoyaltyShift(c, map[string]float64{"clergy": 4, "nobility": -2}, 1)
	c.LaughPoints += 2
	text := fmt.Sprintf("Претендент %s из страны %s пострижен(а) в монахи: теперь он(а) клянётся в верности только уставу монастыря и каше по четвергам", p.Name, c.Name)
	e.addCountryChronicle(c, text)
	return nil
}

// ExilePretender ссылает претендента в дальние края.
func (e *Engine) ExilePretender(countryID, pretenderID string) error {
	c, p, err := e.activePretender(countryID, pretenderID)
	if err != nil {
		return err
	}
	if c.Treasury+1e-9 < ExileCost {
		return fmt.Errorf("на ссылку и тёплую дорогу нужно %.0f казны", ExileCost)
	}
	c.Treasury -= ExileCost
	p.Status = "exiled"
	p.Plot = 0
	p.DaysHigh = 0
	e.addLegitimacy(c, -2)
	e.applyLoyaltyShift(c, map[string]float64{"nobility": -3}, 1)
	c.LaughPoints += 1
	text := fmt.Sprintf("Претендент %s из страны %s сослан(а) в дальние губернии с почётным титулом «Смотритель тамошних гусей»", p.Name, c.Name)
	e.addCountryChronicle(c, text)
	return nil
}

// ExecutePretender казнит претендента: страх, слёзы знати и минус легитимность.
func (e *Engine) ExecutePretender(countryID, pretenderID string) error {
	c, p, err := e.activePretender(countryID, pretenderID)
	if err != nil {
		return err
	}
	p.Status = "dead"
	p.Plot = 0
	p.DaysHigh = 0
	e.addLegitimacy(c, -8)
	e.addDynastyPrestige(c, -5)
	e.applyLoyaltyShift(c, map[string]float64{"nobility": -8, "peasants": -3, "clergy": -2, "workers": -2}, 1)
	for _, other := range activePretenders(c) {
		other.Plot = clampRange(other.Plot+15, 0, 100)
	}
	c.LaughPoints += 3
	text := fmt.Sprintf("Претендент %s из страны %s казнён(а). Придворные притихли, а в подвалах уже точат следующие вилы", p.Name, c.Name)
	e.addCountryChronicle(c, text)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// Abdicate отрекается в пользу выбранного совершеннолетнего наследника.
func (e *Engine) Abdicate(countryID string) error {
	c, err := e.dynastyCountry(countryID)
	if err != nil {
		return err
	}
	if c.Regency != nil {
		return errors.New("идёт регентство: отрекаться пока не от кого")
	}
	if c.Election != nil {
		return errors.New("сначала завершите выборы")
	}
	heir := designatedHeir(c)
	if heir == nil || !heir.IsAdult() {
		heir = nil
		for _, h := range c.Heirs {
			if h.IsAdult() && (heir == nil || h.Claim > heir.Claim) {
				heir = h
			}
		}
	}
	if heir == nil {
		return errors.New("нет совершеннолетнего наследника, кому передать корону")
	}
	old := c.Ruler
	c.RulerChanges++
	removeHeir(c, heir.ID)
	next := e.rulerFromHeir(c, heir, old)
	c.Ruler = next
	next.Legitimacy = clampRange(heir.Legitimacy+10+c.DynastyPrestige/10, 1, LegitimacyMax)
	c.LaughPoints += 4
	text := fmt.Sprintf("Правитель страны %s %s отрёкся/отреклась от престола в пользу %s («%s»). Бывший государь уходит в почётные садоводы и обещает не вмешиваться", c.Name, old.Name, next.Name, quirkTitle(next.Quirk))
	e.addPlayersChronicle(text, c.ID)
	e.addWorldNews("Жёлтая газета: " + text)
	return nil
}

// DynastyChangesFor display helpers.

// HeirStatusLabel — краткая подпись для UI.
func HeirStatusLabel(h *Heir) string {
	if h == nil {
		return ""
	}
	if h.IsAdult() {
		return "совершеннолетний"
	}
	return fmt.Sprintf("малолетний · до совершеннолетия %d дн.", h.DaysToAdult())
}
