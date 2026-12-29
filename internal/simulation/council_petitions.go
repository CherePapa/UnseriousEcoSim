package simulation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// Петиции сословий (0.10): в Совете сословия предлагают не только законы,
// но и конкретные дела — построить здание, улучшить постройку, возвести
// городское здание своего сословия или устроить проект вроде парада или
// ярмарки. Совет из 100 мест голосует; одобренная петиция сразу исполняется
// за счёт казны и ресурсов.
const CouncilProposalSlots = 3

const (
	CouncilProposalBuilding     = "building"
	CouncilProposalUpgrade      = "upgrade"
	CouncilProposalCityBuilding = "city_building"
	CouncilProposalProject      = "project"
)

// CouncilProposal — активная петиция сословия в Совете.
type CouncilProposal struct {
	ID           string             `json:"id"`
	EstateID     string             `json:"estate_id"`
	EstateName   string             `json:"estate_name,omitempty"`
	Kind         string             `json:"kind"`
	Title        string             `json:"title"`
	Description  string             `json:"description"`
	Effect       string             `json:"effect"`
	CostTreasury float64            `json:"cost_treasury,omitempty"`
	CostGoods    map[string]float64 `json:"cost_goods,omitempty"`
	Q            int                `json:"q,omitempty"`
	R            int                `json:"r,omitempty"`
	TargetID     string             `json:"target_id,omitempty"`
	Days         int                `json:"days,omitempty"`
}

type councilProjectDef struct {
	ID           string
	EstateID     string
	Title        string
	Description  string
	Effect       string
	CostTreasury float64
	Loyalty      map[string]float64
	Laugh        float64
}

var councilProjectDefs = []councilProjectDef{
	{
		ID: "noble_parade", EstateID: "nobility", Title: "Парад дворянской конницы",
		Description:  "Дворяне хотят пройтись по главной площади в парадных мундирах. Кони вымыты, плюмажи накрахмалены, а смета уже превысила план в полтора раза.",
		Effect:       "−50 казны; дворянство +3; смех +6",
		CostTreasury: 50, Loyalty: map[string]float64{"nobility": 3}, Laugh: 6,
	},
	{
		ID: "goose_procession", EstateID: "clergy", Title: "Крёстный ход с гусями",
		Description:  "Духовенство предлагает торжественный ход с хоругвями и почётным гусем во главе. Гусь согласился только после третьего обещания зерна.",
		Effect:       "−40 казны; духовенство +3, крестьянство +1; смех +6",
		CostTreasury: 40, Loyalty: map[string]float64{"clergy": 3, "peasants": 1}, Laugh: 6,
	},
	{
		ID: "grand_fair", EstateID: "burghers", Title: "Большая городская ярмарка",
		Description:  "Купцы обещают ярмарку на весь квартал: шатры, лотки, квас рекой и конкурс на самый громкий зазыв. Стража просит считать это не митингом, а торговлей.",
		Effect:       "−60 казны; купцы и горожане +3, рабочие +1; смех +8",
		CostTreasury: 60, Loyalty: map[string]float64{"burghers": 3, "workers": 1}, Laugh: 8,
	},
	{
		ID: "harvest_feast", EstateID: "peasants", Title: "Праздник урожая у околицы",
		Description:  "Крестьяне зовут всю округу на пироги, кашу и хороводы. Обещают не считать съеденное перерасходом, а пересчитать урожаем.",
		Effect:       "−40 казны; крестьянство +3; смех +6",
		CostTreasury: 40, Loyalty: map[string]float64{"peasants": 3}, Laugh: 6,
	},
	{
		ID: "craft_exhibition", EstateID: "workers", Title: "Выставка ремёсел",
		Description:  "Рабочие хотят показать лучшие молотки, сапоги и ткани. Гвоздь программы — гвоздь, вбитый с одного удара и признанный произведением искусства.",
		Effect:       "−50 казны; рабочие +3, купцы и горожане +1; смех +6",
		CostTreasury: 50, Loyalty: map[string]float64{"workers": 3, "burghers": 1}, Laugh: 6,
	},
	{
		ID: "trade_congress", EstateID: "capitalists", Title: "Съезд предпринимателей",
		Description:  "Предприниматели собираются обсудить торговлю, риски и то, почему у соседа всегда длиннее склад. Кофе заказан заранее и уже оплачен сметой.",
		Effect:       "−60 казны; предприниматели +3, купцы и горожане +1; смех +6",
		CostTreasury: 60, Loyalty: map[string]float64{"capitalists": 3, "burghers": 1}, Laugh: 6,
	},
}

func lookupCouncilProject(id string) (councilProjectDef, bool) {
	for _, def := range councilProjectDefs {
		if def.ID == id {
			return def, true
		}
	}
	return councilProjectDef{}, false
}

var councilEstateOrder = []string{"nobility", "clergy", "burghers", "peasants", "workers", "capitalists"}

var estateBuildingPrefs = map[string][]string{
	"nobility":    {"ranch", "winery", "port"},
	"clergy":      {"paper_mill", "apothecary", "brewery"},
	"burghers":    {"brewery", "tailor", "pottery_works", "winery"},
	"peasants":    {"farm", "ranch", "logging"},
	"workers":     {"toolsmith", "weaver", "quarry", "mine"},
	"capitalists": {"machine_works", "steel_mill", "glassworks", "oil_derrick", "coal_mine"},
}

var estateCityBuildingIDs = map[string]string{
	"nobility":    "noble_assembly",
	"clergy":      "parish_school",
	"burghers":    "merchant_guild",
	"peasants":    "peasant_market",
	"workers":     "craft_sloboda",
	"capitalists": "factory_office",
}

func estateNameOr(id string) string {
	if def, ok := LookupEstate(id); ok && def.Name != "" {
		return def.Name
	}
	return id
}

func cityKindTitle(kind string) string {
	switch kind {
	case CouncilProposalBuilding:
		return "Постройка"
	case CouncilProposalUpgrade:
		return "Улучшение"
	case CouncilProposalCityBuilding:
		return "Городское здание"
	case CouncilProposalProject:
		return "Проект сословия"
	default:
		return kind
	}
}

// CouncilProposalKindTitle — русское название вида петиции для интерфейса.
func CouncilProposalKindTitle(kind string) string { return cityKindTitle(kind) }

func formatProposalGoods(cost map[string]float64) string {
	if len(cost) == 0 {
		return ""
	}
	parts := make([]string, 0, len(cost))
	for _, key := range sortedKeys(cost) {
		parts = append(parts, fmt.Sprintf("%s %.0f", ResourceTitle(key), cost[key]))
	}
	return strings.Join(parts, ", ")
}

func (e *Engine) queueBuildingBlockReason(c *Country, tile *Tile, b gamedata.Building) error {
	if c == nil || tile == nil {
		return errors.New("нет подходящего гекса")
	}
	if tile.Owner != c.ID {
		return errors.New("гекс уже не ваш")
	}
	if building, ok := LookupBuilding(b.ID); !ok {
		return fmt.Errorf("неизвестная постройка %q", b.ID)
	} else if building.Level > 1 {
		return errors.New("это улучшение, а не новая постройка")
	}
	if !BuildingAvailable(b, c.Era) {
		return fmt.Errorf("постройка откроется в эпоху «%s»", BuildingMinEra(b).String())
	}
	if b.ID == "port" && !e.World.IsCoastal(tile) {
		return errors.New("порт можно строить только на берегу моря")
	}
	if slots := BuildingSlots(tile, c.Era); e.TileSlotUsage(c, tile) >= slots {
		return fmt.Errorf("на гексе нет свободных мест под застройку (%d/%d)", e.TileSlotUsage(c, tile), slots)
	}
	if tc := e.ConstructionTreasuryCost(b); tc > 0 && c.Treasury+1e-9 < tc {
		return fmt.Errorf("не хватает казны на подрядчиков: нужно %.0f", tc)
	}
	for _, key := range sortedKeys(b.Cost) {
		if resourceQuantity(c, key)+1e-9 < b.Cost[key] {
			return fmt.Errorf("не хватает ресурса: %s (нужно %g)", ResourceTitle(key), b.Cost[key])
		}
	}
	return nil
}

func (e *Engine) canQueueBuildingProposal(c *Country, tile *Tile, b gamedata.Building) bool {
	return e.queueBuildingBlockReason(c, tile, b) == nil
}

func (e *Engine) queueUpgradeBlockReason(c *Country, tile *Tile, target gamedata.Building) error {
	if c == nil || tile == nil {
		return errors.New("нет подходящего гекса")
	}
	if tile.Owner != c.ID {
		return errors.New("гекс уже не ваш")
	}
	if target.Level <= 1 {
		return errors.New("это не улучшение")
	}
	found := false
	for _, id := range tile.Buildings {
		if cur, ok := LookupBuilding(id); ok && cur.UpgradeTo == target.ID {
			found = true
			break
		}
	}
	if !found {
		return errors.New("на гексе нет подходящей постройки для улучшения")
	}
	for _, order := range c.Construction {
		if order.TileQ == tile.Q && order.TileR == tile.R && order.Building == target.ID {
			return errors.New("это улучшение уже в очереди стройки")
		}
	}
	if !BuildingAvailable(target, c.Era) {
		return fmt.Errorf("улучшение откроется в эпоху «%s»", BuildingMinEra(target).String())
	}
	if tc := e.ConstructionTreasuryCost(target); tc > 0 && c.Treasury+1e-9 < tc {
		return fmt.Errorf("не хватает казны на подрядчиков: нужно %.0f", tc)
	}
	for _, key := range sortedKeys(target.Cost) {
		if resourceQuantity(c, key)+1e-9 < target.Cost[key] {
			return fmt.Errorf("не хватает ресурса: %s (нужно %g)", ResourceTitle(key), target.Cost[key])
		}
	}
	return nil
}

func (e *Engine) canQueueUpgradeProposal(c *Country, tile *Tile, target gamedata.Building) bool {
	return e.queueUpgradeBlockReason(c, tile, target) == nil
}

func proposalBuildingDescription(estate, title, place string) string {
	switch estate {
	case "nobility":
		return fmt.Sprintf("Дворянство просит построить «%s» (%s): дело чести рода, а то соседи опять посмотрят свысока.", title, place)
	case "clergy":
		return fmt.Sprintf("Духовенство ратует за «%s» (%s): без неё, по их словам, в душах и амбарах воцарится сквозняк.", title, place)
	case "burghers":
		return fmt.Sprintf("Купцы и горожане зовут строить «%s» (%s): обещают оборот, прибыль и очередь покупателей до самой околицы.", title, place)
	case "peasants":
		return fmt.Sprintf("Крестьянство просит «%s» (%s): земля ждёт, руки чешутся, а телега уже стоит у ворот.", title, place)
	case "workers":
		return fmt.Sprintf("Рабочие предлагают «%s» (%s): молотки наточены, инструмент разложен, дело за малым — начать.", title, place)
	case "capitalists":
		return fmt.Sprintf("Предприниматели настаивают на «%s» (%s): проект сулит прибыль, а риск, как водится, общий.", title, place)
	default:
		return fmt.Sprintf("Сословие просит построить «%s» (%s): дело нужное, спорить некогда.", title, place)
	}
}

func proposalUpgradeDescription(estate, fromTitle, targetTitle, place string) string {
	switch estate {
	case "nobility":
		return fmt.Sprintf("Дворянство считает «%s» (%s) устаревшей и требует улучшить до «%s»: предки бы не одобрили нынешний вид.", fromTitle, place, targetTitle)
	case "clergy":
		return fmt.Sprintf("Духовенство просит обновить «%s» (%s) до «%s»: старая постройка уже скрипит громче проповеди.", fromTitle, place, targetTitle)
	case "burghers":
		return fmt.Sprintf("Купцы и горожане хотят улучшить «%s» (%s) до «%s»: в тесноте — не обида, а упущенная прибыль.", fromTitle, place, targetTitle)
	case "peasants":
		return fmt.Sprintf("Крестьянство просит улучшить «%s» (%s) до «%s»: без обновления урожай придётся уговаривать.", fromTitle, place, targetTitle)
	case "workers":
		return fmt.Sprintf("Рабочие предлагают улучшить «%s» (%s) до «%s»: руки скучают по настоящему делу.", fromTitle, place, targetTitle)
	case "capitalists":
		return fmt.Sprintf("Предприниматели хотят улучшить «%s» (%s) до «%s»: вложения должны работать, а не пылиться.", fromTitle, place, targetTitle)
	default:
		return fmt.Sprintf("Сословие просит улучшить «%s» (%s) до «%s».", fromTitle, place, targetTitle)
	}
}

func (e *Engine) proposalCandidatesForEstate(c *Country, estateID string) []*CouncilProposal {
	var out []*CouncilProposal
	if c == nil || e.World == nil {
		return out
	}
	estName := estateNameOr(estateID)

	// 1. Проект сословия (парад, ярмарка, крестный ход и т.п.).
	for _, def := range councilProjectDefs {
		if def.EstateID == estateID && c.Treasury+1e-9 >= def.CostTreasury {
			out = append(out, &CouncilProposal{
				EstateID: estateID, EstateName: estName, Kind: CouncilProposalProject,
				Title: def.Title, Description: def.Description, Effect: def.Effect,
				CostTreasury: def.CostTreasury, TargetID: def.ID,
			})
		}
	}

	// 2. Городское здание сословия.
	if cbID := estateCityBuildingIDs[estateID]; cbID != "" {
		if cbDef, ok := LookupCityBuilding(cbID); ok {
			for _, tile := range e.World.TilesByOwner(c.ID) {
				if tile == nil || tile.City <= 0 {
					continue
				}
				if e.CanStartCityBuilding(c.ID, tile.Q, tile.R, cbID) == nil {
					place := fmt.Sprintf("город %s", CityNameFor(c, tile))
					out = append(out, &CouncilProposal{
						EstateID: estateID, EstateName: estName, Kind: CouncilProposalCityBuilding,
						Title:       fmt.Sprintf("Построить «%s» в городе %s", cbDef.Title, CityNameFor(c, tile)),
						Description: fmt.Sprintf("%s (%s) просят возвести «%s»: %s", estName, place, cbDef.Title, cbDef.Description),
						Effect:      cbDef.Effect, CostTreasury: cbDef.CostTreasury, CostGoods: copyCostMap(cbDef.CostGoods),
						Q: tile.Q, R: tile.R, TargetID: cbDef.ID, Days: cbDef.Days,
					})
				}
			}
		}
	}

	// 3. Новая постройка из предпочтений сословия.
	for _, bID := range estateBuildingPrefs[estateID] {
		b, ok := LookupBuilding(bID)
		if !ok || b.Level > 1 {
			continue
		}
		for _, tile := range e.World.TilesByOwner(c.ID) {
			if tile == nil || tile.Terrain == TerrainSea || tile.Tribe != nil {
				continue
			}
			has := false
			for _, existing := range tile.Buildings {
				if existing == bID {
					has = true
					break
				}
			}
			if has || !e.canQueueBuildingProposal(c, tile, b) {
				continue
			}
			place := fmt.Sprintf("гекс (%d; %d)", tile.Q, tile.R)
			cost := b.Cost
			out = append(out, &CouncilProposal{
				EstateID: estateID, EstateName: estName, Kind: CouncilProposalBuilding,
				Title:        fmt.Sprintf("Построить «%s»", b.Name),
				Description:  proposalBuildingDescription(estateID, b.Name, place),
				Effect:       fmt.Sprintf("Постройка «%s» (%d дн.); казна %.0f; %s", b.Name, b.BuildDays, e.ConstructionTreasuryCost(b), formatProposalGoods(cost)),
				CostTreasury: e.ConstructionTreasuryCost(b), CostGoods: copyCostMap(cost),
				Q: tile.Q, R: tile.R, TargetID: b.ID, Days: b.BuildDays,
			})
			if len(out) > 40 {
				break
			}
		}
		if len(out) > 40 {
			break
		}
	}

	// 4. Улучшение существующей постройки (сначала «своих» для сословия).
	prefs := map[string]bool{}
	for _, id := range estateBuildingPrefs[estateID] {
		prefs[id] = true
	}
	var prefUpgrades, otherUpgrades []*CouncilProposal
	for _, tile := range e.World.TilesByOwner(c.ID) {
		if tile == nil || tile.Terrain == TerrainSea {
			continue
		}
		for _, curID := range tile.Buildings {
			cur, ok := LookupBuilding(curID)
			if !ok || cur.UpgradeTo == "" {
				continue
			}
			target, ok := LookupBuilding(cur.UpgradeTo)
			if !ok || !e.canQueueUpgradeProposal(c, tile, target) {
				continue
			}
			place := fmt.Sprintf("гекс (%d; %d)", tile.Q, tile.R)
			prop := &CouncilProposal{
				EstateID: estateID, EstateName: estName, Kind: CouncilProposalUpgrade,
				Title:        fmt.Sprintf("Улучшить «%s» до «%s»", cur.Name, target.Name),
				Description:  proposalUpgradeDescription(estateID, cur.Name, target.Name, place),
				Effect:       fmt.Sprintf("Улучшение «%s» (%d дн.); казна %.0f; %s", target.Name, target.BuildDays, e.ConstructionTreasuryCost(target), formatProposalGoods(target.Cost)),
				CostTreasury: e.ConstructionTreasuryCost(target), CostGoods: copyCostMap(target.Cost),
				Q: tile.Q, R: tile.R, TargetID: target.ID, Days: target.BuildDays,
			}
			if prefs[curID] {
				prefUpgrades = append(prefUpgrades, prop)
			} else {
				otherUpgrades = append(otherUpgrades, prop)
			}
		}
	}
	if len(prefUpgrades) > 0 {
		out = append(out, prefUpgrades...)
	} else {
		out = append(out, otherUpgrades...)
	}
	return out
}

// proposalPickIndex детерминированно выбирает вариант петиции, не трогая
// основной ГПСЧ мира (чтобы старые партии и тесты не сдвигались).
func proposalPickIndex(c *Country, n int) int {
	if n <= 1 || c == nil {
		return 0
	}
	key := fmt.Sprintf("%s|%d", c.ID, c.CouncilProposalSeq)
	h := uint32(2166136261)
	for i := 0; i < len(key); i++ {
		h ^= uint32(key[i])
		h *= 16777619
	}
	return int(h % uint32(n))
}

func copyCostMap(src map[string]float64) map[string]float64 {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]float64, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// EnsureCouncilProposals добирает активные петиции сословий до трёх.
// Вызывается для страны игрока в живой партии; без игрока не работает,
// поэтому старые headless-тесты остаются детерминированными.
func (e *Engine) EnsureCouncilProposals(c *Country) {
	if c == nil || e.World == nil {
		return
	}
	// Убираем петиции, чьи гексы уже потеряны.
	if len(c.CouncilProposals) > 0 {
		kept := c.CouncilProposals[:0]
		for _, p := range c.CouncilProposals {
			if p == nil {
				continue
			}
			if p.Kind != CouncilProposalProject {
				tile := e.World.TileAt(p.Q, p.R)
				if tile == nil || tile.Owner != c.ID {
					continue
				}
			}
			kept = append(kept, p)
		}
		c.CouncilProposals = kept
	}
	// Какие сословия уже имеют активные петиции.
	has := map[string]bool{}
	for _, p := range c.CouncilProposals {
		if p != nil {
			has[p.EstateID] = true
		}
	}
	attempts := 0
	for len(c.CouncilProposals) < CouncilProposalSlots && attempts < len(councilEstateOrder)*2 {
		attempts++
		estateID := ""
		for i := 0; i < len(councilEstateOrder); i++ {
			cand := councilEstateOrder[(c.CouncilProposalSeq+i)%len(councilEstateOrder)]
			if has[cand] {
				continue
			}
			// Если у страны нет такого сословия (тесты/особые случаи) — пропускаем.
			found := false
			for _, est := range c.Estates {
				if est != nil && est.ID == cand {
					found = true
					break
				}
			}
			if !found {
				continue
			}
			estateID = cand
			break
		}
		if estateID == "" {
			break
		}
		candidates := e.proposalCandidatesForEstate(c, estateID)
		if len(candidates) == 0 {
			has[estateID] = true
			continue
		}
		pick := candidates[proposalPickIndex(c, len(candidates))]
		c.CouncilProposalSeq++
		pick.ID = fmt.Sprintf("pet-%d", c.CouncilProposalSeq)
		pick.EstateName = estateNameOr(estateID)
		c.CouncilProposals = append(c.CouncilProposals, pick)
		has[estateID] = true
	}
}

// processCouncilProposals вызывается в Tick для страны игрока.
func (e *Engine) processCouncilProposals(c *Country) {
	if e.PlayerCountry == "" || c == nil || c.ID != e.PlayerCountry {
		return
	}
	e.EnsureCouncilProposals(c)
}

// proposalLoyaltyDeltas — как петиция влияет на лояльность сословий.
func proposalLoyaltyDeltas(p *CouncilProposal) map[string]float64 {
	if p == nil {
		return nil
	}
	switch p.Kind {
	case CouncilProposalProject:
		if def, ok := lookupCouncilProject(p.TargetID); ok {
			return def.Loyalty
		}
	case CouncilProposalCityBuilding:
		if def, ok := LookupCityBuilding(p.TargetID); ok {
			return map[string]float64{def.Estate: 1}
		}
	}
	return map[string]float64{p.EstateID: 1}
}

// CouncilVoteForProposal — прогноз голосования Совета по петиции.
func (e *Engine) CouncilVoteForProposal(c *Country, p *CouncilProposal) CouncilVote {
	vote := CouncilVote{Seats: CouncilSeatCount}
	if c == nil || len(c.Estates) == 0 {
		vote.Passes = true
		vote.Yes = float64(CouncilSeatCount)
		vote.YesSeats = CouncilSeatCount
		vote.Summary = "Совет пуст — петиция принята волей канцелярии"
		return vote
	}
	if p == nil {
		vote.Summary = "Петиция не найдена"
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
	deltas := proposalLoyaltyDeltas(p)
	seats := e.CouncilSeatsFor(c)
	yesRaw := 0.0
	for _, s := range seats {
		delta := deltas[s.EstateID]
		if s.EstateID == p.EstateID {
			delta += 1.5 // инициатор петиции особенно рьян
		}
		lean := delta*2.0 + (s.Loyalty-50)*0.5 + taxLean + festivalLean
		support := clampFloat(0.5+lean/25.0, 0.08, 0.96)
		forSeats := float64(s.Seats) * support
		yesRaw += forSeats
		stance := "Воздержались"
		switch {
		case support >= 0.6:
			stance = "За"
		case support <= 0.4:
			stance = "Против"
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
	result := "отклонена"
	if vote.Passes {
		result = "принята"
	}
	vote.Summary = fmt.Sprintf("Совет сословий: за %d, против %d из %d — петиция %s", vote.YesSeats, vote.NoSeats, vote.Seats, result)
	return vote
}

// councilProposalExecutable проверяет, можно ли исполнить петицию прямо сейчас.
func (e *Engine) councilProposalExecutable(c *Country, p *CouncilProposal) error {
	if c == nil || p == nil {
		return errors.New("петиция не найдена")
	}
	switch p.Kind {
	case CouncilProposalBuilding:
		tile := e.World.TileAt(p.Q, p.R)
		b, ok := LookupBuilding(p.TargetID)
		if !ok {
			return fmt.Errorf("неизвестная постройка %q", p.TargetID)
		}
		if err := e.queueBuildingBlockReason(c, tile, b); err != nil {
			return fmt.Errorf("«%s» сейчас не по карману: %v", p.Title, err)
		}
	case CouncilProposalUpgrade:
		tile := e.World.TileAt(p.Q, p.R)
		target, ok := LookupBuilding(p.TargetID)
		if !ok {
			return fmt.Errorf("неизвестное улучшение %q", p.TargetID)
		}
		if err := e.queueUpgradeBlockReason(c, tile, target); err != nil {
			return fmt.Errorf("«%s» сейчас не по карману: %v", p.Title, err)
		}
	case CouncilProposalCityBuilding:
		if err := e.CanStartCityBuilding(c.ID, p.Q, p.R, p.TargetID); err != nil {
			return fmt.Errorf("«%s» сейчас не по карману: %v", p.Title, err)
		}
	case CouncilProposalProject:
		def, ok := lookupCouncilProject(p.TargetID)
		if !ok {
			return fmt.Errorf("неизвестный проект %q", p.TargetID)
		}
		if c.Treasury+1e-9 < def.CostTreasury {
			return fmt.Errorf("на «%s» нужно %.0f казны", p.Title, def.CostTreasury)
		}
	default:
		return errors.New("неизвестный вид петиции")
	}
	return nil
}

func (e *Engine) executeCouncilProposal(c *Country, p *CouncilProposal) error {
	switch p.Kind {
	case CouncilProposalBuilding:
		// 0.36: в живой партии постройка Совета идёт своей отдельной линией
		// и не занимает площадки страны; без Soften — как раньше, в общую очередь.
		return e.queueBuildingEx(c.ID, p.Q, p.R, p.TargetID, e.Soften)
	case CouncilProposalUpgrade:
		return e.queueUpgradeEx(c.ID, p.Q, p.R, p.TargetID, e.Soften)
	case CouncilProposalCityBuilding:
		return e.StartCityBuilding(c.ID, p.Q, p.R, p.TargetID)
	case CouncilProposalProject:
		def, ok := lookupCouncilProject(p.TargetID)
		if !ok {
			return fmt.Errorf("неизвестный проект %q", p.TargetID)
		}
		if c.Treasury+1e-9 < def.CostTreasury {
			return fmt.Errorf("на «%s» нужно %.0f казны", p.Title, def.CostTreasury)
		}
		c.Treasury -= def.CostTreasury
		e.applyLoyaltyShift(c, def.Loyalty, 1)
		c.LaughPoints += def.Laugh
		return nil
	}
	return errors.New("неизвестный вид петиции")
}

// CouncilProposalExecutable — можно ли прямо сейчас оплатить и исполнить
// петицию (используется интерфейсом и ботом для подсказок и прогноза).
func (e *Engine) CouncilProposalExecutable(c *Country, p *CouncilProposal) error {
	return e.councilProposalExecutable(c, p)
}

// VoteCouncilProposal выносит петицию сословия на голосование Совета.
// При одобрении петиция сразу исполняется; при отказе остаётся в списке.
func (e *Engine) VoteCouncilProposal(countryID, proposalID string) (CouncilVote, error) {
	c := e.Countries[countryID]
	if c == nil {
		return CouncilVote{}, fmt.Errorf("unknown country %q", countryID)
	}
	e.EnsureCouncilProposals(c)
	var prop *CouncilProposal
	for _, p := range c.CouncilProposals {
		if p != nil && p.ID == proposalID {
			prop = p
			break
		}
	}
	if prop == nil {
		return CouncilVote{}, errors.New("такая петиция уже не рассматривается")
	}
	if err := e.councilProposalExecutable(c, prop); err != nil {
		return CouncilVote{}, err
	}
	vote := e.CouncilVoteForProposal(c, prop)
	if !vote.Passes {
		text := fmt.Sprintf("Совет сословий отклонил петицию «%s» (%s): за %d, против %d из %d", prop.Title, prop.EstateName, vote.YesSeats, vote.NoSeats, vote.Seats)
		e.addCountryChronicle(c, text)
		if c.ID == e.PlayerCountry {
			e.addWorldNews("Жёлтая газета: " + text)
		}
		return vote, fmt.Errorf("Совет сословий отклонил петицию «%s» (за %d, против %d из %d) — поднимите лояльность сословий, смягчите налоги или устройте праздник",
			prop.Title, vote.YesSeats, vote.NoSeats, vote.Seats)
	}
	if err := e.executeCouncilProposal(c, prop); err != nil {
		return vote, err
	}
	// Убираем исполненную петицию.
	kept := c.CouncilProposals[:0]
	for _, p := range c.CouncilProposals {
		if p != nil && p.ID != proposalID {
			kept = append(kept, p)
		}
	}
	c.CouncilProposals = kept
	c.CouncilApproved++
	c.CouncilPetitions++
	text := fmt.Sprintf("Совет сословий одобрил петицию «%s» (%s): за %d, против %d из %d. %s", prop.Title, prop.EstateName, vote.YesSeats, vote.NoSeats, vote.Seats, prop.Effect)
	e.addCountryChronicle(c, text)
	if c.ID == e.PlayerCountry {
		e.addWorldNews("Жёлтая газета: " + text)
	}
	return vote, nil
}

// DismissCouncilProposal отклоняет петицию канцелярией без голосования:
// сословие ворчит, но место в Совете освобождается для нового предложения.
func (e *Engine) DismissCouncilProposal(countryID, proposalID string) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if len(c.CouncilProposals) == 0 {
		return errors.New("активных петиций нет")
	}
	found := false
	kept := c.CouncilProposals[:0]
	var dismissed *CouncilProposal
	for _, p := range c.CouncilProposals {
		if p != nil && p.ID == proposalID {
			found = true
			dismissed = p
			continue
		}
		if p != nil {
			kept = append(kept, p)
		}
	}
	if !found {
		return errors.New("такая петиция уже не рассматривается")
	}
	c.CouncilProposals = kept
	text := fmt.Sprintf("Канцелярия отклонила петицию «%s» (%s): сословие надулось, но промолчало", dismissed.Title, dismissed.EstateName)
	e.addCountryChronicle(c, text)
	return nil
}
