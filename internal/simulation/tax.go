package simulation

import (
	"errors"
	"fmt"
	"math"
)

// TaxRate — налоговая политика страны (строковый ID для сейва и интерфейса).
type TaxRate string

const (
	TaxLow       TaxRate = "low"
	TaxNormal    TaxRate = "normal"
	TaxHigh      TaxRate = "high"
	TaxDraconian TaxRate = "draconian"
)

// TaxLoyaltyInterval — раз в сколько дней налоговая ставка сдвигает
// лояльность сословий.
const TaxLoyaltyInterval = 15

// TaxChangeCooldownDays — как часто можно менять налоговую ставку.
const TaxChangeCooldownDays = 30

// TaxPolicyDef — описание налоговой ставки для движка и интерфейса.
type TaxPolicyDef struct {
	ID          TaxRate
	Title       string
	Description string
	Multiplier  float64 // множитель подушной подати и городских налогов
	LoyaltyStep float64 // сдвиг лояльности всех сословий раз в 15 дней
}

var taxPolicies = []TaxPolicyDef{
	{
		ID: TaxLow, Title: "Льготная", Multiplier: 0.6, LoyaltyStep: 1,
		Description: "Подати ниже обычных: казна худеет, зато сословия добреют и не вспоминают про вилы.",
	},
	{
		ID: TaxNormal, Title: "Обычная", Multiplier: 1.0, LoyaltyStep: 0,
		Description: "Стандартные подати с городов и с души. Никого не злит, но и сейф не распирает.",
	},
	{
		ID: TaxHigh, Title: "Повышенная", Multiplier: 1.5, LoyaltyStep: -1.5,
		Description: "Собираем в полтора раза больше с городов и жителей, но каждые 15 дней все сословия теряют по 1.5 лояльности.",
	},
	{
		ID: TaxDraconian, Title: "Драконовская", Multiplier: 2.1, LoyaltyStep: -3,
		Description: "Казна трещит от золота, а народ — от возмущения: каждый 15-й день все сословия теряют по 3 лояльности.",
	},
}

// TaxPolicies возвращает копию каталога налоговых ставок.
func TaxPolicies() []TaxPolicyDef {
	return append([]TaxPolicyDef(nil), taxPolicies...)
}

// NormalizeTaxRate приводит строку к допустимой ставке ("" и неизвестные
// значения считаются обычной).
func NormalizeTaxRate(rate string) TaxRate {
	switch TaxRate(rate) {
	case TaxLow, TaxHigh, TaxDraconian:
		return TaxRate(rate)
	default:
		return TaxNormal
	}
}

// LookupTaxPolicy ищет налоговую политику по ставке.
func LookupTaxPolicy(rate TaxRate) (TaxPolicyDef, bool) {
	norm := NormalizeTaxRate(string(rate))
	for _, p := range taxPolicies {
		if p.ID == norm {
			return p, true
		}
	}
	return TaxPolicyDef{}, false
}

// TaxRateOf возвращает действующую налоговую политику страны.
func (e *Engine) TaxRateOf(c *Country) TaxPolicyDef {
	if c == nil {
		return taxPolicies[1]
	}
	def, ok := LookupTaxPolicy(NormalizeTaxRate(c.TaxRate))
	if !ok {
		return taxPolicies[1]
	}
	return def
}

// SetTaxRate меняет налоговую ставку страны. Слишком частые перемены
// запрещены (корейм TaxChangeCooldownDays), чтобы нельзя было жонглировать
// лояльностью.
func (e *Engine) SetTaxRate(countryID, rate string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	norm := NormalizeTaxRate(rate)
	if NormalizeTaxRate(c.TaxRate) == norm {
		return errors.New("такая налоговая ставка уже действует")
	}
	if c.TaxCooldown > 0 {
		return fmt.Errorf("налоговую ставку можно менять раз в %d дней (осталось %d)", TaxChangeCooldownDays, c.TaxCooldown)
	}
	c.TaxRate = string(norm)
	c.TaxCooldown = TaxChangeCooldownDays
	return nil
}

// PollTaxDaily — подушная подать (налог с жителей) с учётом ставки, казны в день.
func (e *Engine) PollTaxDaily(c *Country) float64 {
	if c == nil {
		return 0
	}
	base := 0.5 + float64(c.Population)*0.0005
	return math.Round(base*e.TaxRateOf(c).Multiplier*CorruptionTaxMultiplier(c)*e.LiveTaxMultiplier(c)*10) / 10
}

// CityTaxDaily — городской налог с учётом ставки и торговых бонусов, казны в день.
func (e *Engine) CityTaxDaily(c *Country) float64 {
	if c == nil || e.World == nil {
		return 0
	}
	mods := e.CountryModifiers(c)
	mult := e.TaxRateOf(c).Multiplier * CorruptionTaxMultiplier(c) * e.LiveTaxMultiplier(c)
	sum := 0.0
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile.City > 0 && !(e.Soften && tile.CityRebelStage > 0) {
			sum += float64(tile.City) * cityTaxPerLevel * (1 + mods.TradeMult) * mult
		}
	}
	return sum
}

// TradePartnerIncome — дневная прибыль от торговых договоров (без войн).
func (e *Engine) TradePartnerIncome(c *Country) float64 {
	if c == nil {
		return 0
	}
	total := 0.0
	for _, partnerID := range c.TradePartners {
		partner := e.Countries[partnerID]
		if partner == nil || e.IsAtWar(c.ID, partnerID) {
			continue
		}
		total += 0.15 + 0.000003*(c.GDP+partner.GDP)
	}
	return total
}

// LawDailyIncome — доход в казну от принятых законов (treasury_per_tick).
func (e *Engine) LawDailyIncome(c *Country) float64 {
	if c == nil {
		return 0
	}
	total := 0.0
	for _, id := range c.Laws {
		if law, ok := LookupLaw(id); ok {
			total += law.TreasuryPerTick
		}
	}
	return total
}

// processTaxation собирает подушную подать, ведёт корейм смены ставки и
// применяет налоговую ставку к настроению сословий. Как и содержание
// державы, работает только в живой партии с игроком, чтобы точные тесты
// чистой экономики оставались детерминированными.
func (e *Engine) processTaxation(c *Country) {
	if c == nil || e.PlayerCountry == "" {
		return
	}
	if c.TaxCooldown > 0 {
		c.TaxCooldown--
	}
	if c.TaxRate != "" && NormalizeTaxRate(c.TaxRate) == TaxNormal {
		c.TaxRate = string(TaxNormal)
	}
	def := e.TaxRateOf(c)
	if poll := e.PollTaxDaily(c); poll > 0 {
		c.Treasury += poll
	}
	if def.LoyaltyStep != 0 && e.Time > 0 && e.Time%TaxLoyaltyInterval == 0 && len(c.Estates) > 0 {
		e.applyLoyaltyShift(c, allEstatesShift(def.LoyaltyStep), 1)
	}
}

// aiTaxes — простая налоговая политика ИИ: при пустой казне повышает ставку,
// при большой казне и довольном народе — снижает; при бунтующем народе
// возвращает обычную.
func (e *Engine) aiTaxes(c *Country) {
	if c == nil || c.ID == e.PlayerCountry || c.TaxCooldown > 0 {
		return
	}
	cur := NormalizeTaxRate(c.TaxRate)
	mood := e.PublicMood(c)
	want := cur
	switch {
	case mood <= 30 && (cur == TaxHigh || cur == TaxDraconian):
		want = TaxNormal
	case c.Treasury < 25 && cur != TaxHigh && cur != TaxDraconian && mood > 38:
		want = TaxHigh
	case c.Treasury < 5 && cur == TaxHigh && mood > 45:
		want = TaxDraconian
	case c.Treasury > 1200 && (cur == TaxHigh || cur == TaxDraconian) && mood < 60:
		want = TaxNormal
	case c.Treasury > 2500 && cur == TaxNormal && mood > 65:
		want = TaxLow
	}
	if want != cur {
		if err := e.SetTaxRate(c.ID, string(want)); err == nil && c.ID == e.PlayerCountry {
			e.addCountryChronicle(c, fmt.Sprintf("В стране %s сменили налоговую ставку: «%s»", c.Name, e.TaxRateOf(c).Title))
		}
	}
}
