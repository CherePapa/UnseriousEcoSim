package simulation

import "fmt"

// Совет сословий: 100 мест, поделённых по долям сословий. Каждая реформа
// выносится на голосование; сословие поддерживает её тем охотнее, чем
// больше лояльности она ему сулит (и чем выше его нынешняя лояльность).
// Мягкие налоги и праздники поднимают настроение совета, драконовские —
// портят. Закон «Сословное представительство» добавляет 6 голосов «за».
const (
	CouncilSeatCount  = 100
	CouncilPassSeats  = 50.0
	CouncilCharterAdd = 6.0
)

// CouncilSeat — распределение мест одного сословия в Совете.
type CouncilSeat struct {
	EstateID string
	Name     string
	Seats    int
	Share    float64
	Loyalty  float64
}

// CouncilEstateVote — как голосует одно сословие по конкретной реформе.
type CouncilEstateVote struct {
	EstateID string
	Name     string
	Seats    int
	Share    float64
	Loyalty  float64
	Support  float64 // доля мест сословия «за» (0..1)
	For      int
	Against  int
	Stance   string // «за» | «против» | «колеблется»
}

// CouncilVote — итог голосования Совета по реформе.
type CouncilVote struct {
	Seats    int
	Yes      float64
	No       float64
	YesSeats int
	NoSeats  int
	Passes   bool
	ByEstate []CouncilEstateVote
	Summary  string
}

// CouncilSeatsFor распределяет 100 мест Совета между сословиями страны.
func (e *Engine) CouncilSeatsFor(c *Country) []CouncilSeat {
	if c == nil || len(c.Estates) == 0 {
		return nil
	}
	weights := make([]float64, len(c.Estates))
	for i, st := range c.Estates {
		if st != nil && st.Share > 0 {
			weights[i] = st.Share
		}
	}
	alloc := apportionInts(CouncilSeatCount, weights)
	seats := make([]CouncilSeat, 0, len(c.Estates))
	for i, st := range c.Estates {
		if st == nil {
			continue
		}
		name := st.ID
		if def, ok := LookupEstate(st.ID); ok && def.Name != "" {
			name = def.Name
		}
		seats = append(seats, CouncilSeat{
			EstateID: st.ID, Name: name, Seats: alloc[i], Share: st.Share, Loyalty: st.Loyalty,
		})
	}
	return seats
}

// CouncilLoyaltyMood — средняя лояльность Совета (по местам) для интерфейса.
func (e *Engine) CouncilLoyaltyMood(c *Country) float64 {
	seats := e.CouncilSeatsFor(c)
	if len(seats) == 0 {
		return 50
	}
	total, sum := 0.0, 0.0
	for _, s := range seats {
		total += float64(s.Seats)
		sum += s.Loyalty * float64(s.Seats)
	}
	if total <= 0 {
		return 50
	}
	return sum / total
}

// CouncilEstateStance — словесная склонность сословия в Совете.
func CouncilEstateStance(loyalty float64) string {
	switch {
	case loyalty >= 65:
		return "благосклонно"
	case loyalty <= 35:
		return "строптиво"
	default:
		return "по настроению"
	}
}

// CouncilVoteFor рассчитывает голосование Совета сословий по реформе.
func (e *Engine) CouncilVoteFor(c *Country, lawID string) CouncilVote {
	vote := CouncilVote{Seats: CouncilSeatCount}
	if c == nil || len(c.Estates) == 0 {
		vote.Passes = true
		vote.Yes = float64(CouncilSeatCount)
		vote.YesSeats = CouncilSeatCount
		vote.Summary = "Сословий нет — Совет молча одобряет"
		return vote
	}
	law, ok := LookupLaw(lawID)
	if !ok {
		vote.Summary = "Неизвестный закон"
		return vote
	}
	taxLean := 0.0
	switch NormalizeTaxRate(c.TaxRate) {
	case TaxLow:
		taxLean = 2.0
	case TaxHigh:
		taxLean = -2.0
	case TaxDraconian:
		taxLean = -5.0
	}
	festivalLean := 0.0
	if c.Festival != "" && c.FestivalDays > 0 {
		festivalLean = 1.5
	}
	seats := e.CouncilSeatsFor(c)
	yesRaw := 0.0
	for _, s := range seats {
		delta := law.Loyalty[s.EstateID]
		lean := delta*2.0 + (s.Loyalty-50)*0.5 + taxLean + festivalLean
		support := clampFloat(0.5+lean/25.0, 0.08, 0.96)
		forSeats := float64(s.Seats) * support
		yesRaw += forSeats
		stance := "колеблется"
		switch {
		case support >= 0.6:
			stance = "за"
		case support <= 0.4:
			stance = "против"
		}
		vote.ByEstate = append(vote.ByEstate, CouncilEstateVote{
			EstateID: s.EstateID, Name: s.Name, Seats: s.Seats, Share: s.Share, Loyalty: s.Loyalty,
			Support: support, For: int(forSeats + 0.5), Against: s.Seats - int(forSeats+0.5), Stance: stance,
		})
	}
	if containsString(c.Laws, "law_council_charter") {
		yesRaw += CouncilCharterAdd
	}
	if yesRaw < 0 {
		yesRaw = 0
	}
	if yesRaw > float64(CouncilSeatCount) {
		yesRaw = float64(CouncilSeatCount)
	}
	vote.Yes = yesRaw
	vote.No = float64(CouncilSeatCount) - yesRaw
	vote.YesSeats = int(yesRaw + 0.5)
	vote.NoSeats = CouncilSeatCount - vote.YesSeats
	vote.Passes = yesRaw >= CouncilPassSeats
	result := "отклонит"
	if vote.Passes {
		result = "одобрит"
	}
	vote.Summary = fmt.Sprintf("Совет сословий: за %d, против %d из %d — %s", vote.YesSeats, vote.NoSeats, vote.Seats, result)
	return vote
}
