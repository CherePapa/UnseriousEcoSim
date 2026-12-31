package main

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/CherePapa/EcoSim/internal/simulation"
)

// WorldMap — статическое описание мира для отрисовки карты (запрашивается
// фронтендом при смене мира: новая игра, загрузка, новый мир).
type WorldMap struct {
	Radius    int                   `json:"radius"`
	Tiles     []WorldTile           `json:"tiles"`
	Countries map[string]MapCountry `json:"countries"`
}

type MapCountry struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Color      string `json:"color"`
	CapitalQ   int    `json:"capitalQ"`
	CapitalR   int    `json:"capitalR"`
	HasCapital bool   `json:"hasCapital"`
	AtWar      bool   `json:"atWar,omitempty"`
}

type WorldTile struct {
	Q                int     `json:"q"`
	R                int     `json:"r"`
	Terrain          string  `json:"terrain"`
	TerrainTitle     string  `json:"terrainTitle"`
	Owner            string  `json:"owner,omitempty"`
	OwnerColor       string  `json:"ownerColor,omitempty"`
	Population       int     `json:"population"`
	City             int     `json:"city"`
	CityName         string  `json:"cityName,omitempty"`
	CityProsperity   int     `json:"cityProsperity,omitempty"`
	CitySpecialty    string  `json:"citySpecialty,omitempty"`
	CityLoyalty      float64 `json:"cityLoyalty,omitempty"`
	CityLoyaltyTitle string  `json:"cityLoyaltyTitle,omitempty"`
	CityRebelStage   int     `json:"cityRebelStage,omitempty"`
	RiverMask        uint8   `json:"riverMask,omitempty"`
	Battle           bool    `json:"battle,omitempty"`
	Wonder           string  `json:"wonder,omitempty"`
	WonderTitle      string  `json:"wonderTitle,omitempty"`
	Capital          bool    `json:"capital"`
	Road             bool    `json:"road"`
	Coastal          bool    `json:"coastal"`
	Occupier         string  `json:"occupier,omitempty"`
	OccupierColor    string  `json:"occupierColor,omitempty"`
	Occupation       int     `json:"occupation,omitempty"`
	OccupationNeed   int     `json:"occupationNeed,omitempty"`
	Unrest           int     `json:"unrest,omitempty"`
	FormerOwner      string  `json:"formerOwner,omitempty"`
	FormerColor      string  `json:"formerColor,omitempty"`
	Landmark         string  `json:"landmark,omitempty"`
	FeatureTitle     string  `json:"featureTitle,omitempty"`
	YieldValue       float64 `json:"yieldValue"`
	HasTribe         bool    `json:"hasTribe,omitempty"`
	TribeName        string  `json:"tribeName,omitempty"`
	TribePop         int     `json:"tribePop,omitempty"`
	DivineHoly       bool    `json:"divineHoly,omitempty"`
	Variant          int     `json:"variant"`
	// 0.39: слой карты «Снабжение» — расстояние до столицы и радиус снабжения.
	SupplyOK    bool `json:"supplyOk,omitempty"`
	SupplyDist  int  `json:"supplyDist,omitempty"`
	SupplyReach int  `json:"supplyReach,omitempty"`
}

func (a *App) worldLocked() WorldMap {
	e := a.game.Engine
	wm := WorldMap{Radius: e.World.Radius, Countries: make(map[string]MapCountry)}
	for _, id := range e.CountryIDs() {
		c := e.Countries[id]
		if c == nil {
			continue
		}
		wm.Countries[id] = MapCountry{
			ID: c.ID, Name: c.Name, Color: c.Color,
			CapitalQ: c.CapitalQ, CapitalR: c.CapitalR, HasCapital: c.HasCapital,
			AtWar: a.playerID != "" && a.playerID != id && e.IsAtWar(a.playerID, id),
		}
	}
	for _, tile := range e.World.Tiles {
		wt := WorldTile{
			Q: tile.Q, R: tile.R, Terrain: string(tile.Terrain), TerrainTitle: tile.Terrain.Title(),
			Owner: tile.Owner, Population: tile.Population, City: tile.City, Road: tile.Road,
			Coastal: e.World.IsCoastal(tile), Unrest: tile.Unrest, Landmark: tile.Landmark, DivineHoly: tile.DivineHoly,
			RiverMask: tile.RiverMask, Battle: e.BattleAt(tile.Q, tile.R) != nil,
			Variant: int(math.Abs(float64(tile.Q*31+tile.R*17))) % 4,
		}
		if owner := e.Countries[tile.Owner]; owner != nil {
			wt.OwnerColor = owner.Color
			wt.Capital = owner.HasCapital && owner.CapitalQ == tile.Q && owner.CapitalR == tile.R
			if tile.Terrain != simulation.TerrainSea {
				dist := e.LogisticsDistance(owner, tile)
				reach := simulation.LogisticsReach(owner)
				wt.SupplyDist, wt.SupplyReach = dist, reach
				wt.SupplyOK = dist <= reach
			}
			if tile.City > 0 {
				wt.CityName = simulation.CityNameFor(owner, tile)
				wt.CityProsperity = tile.CityProsperity
				if wt.CityProsperity <= 0 {
					wt.CityProsperity = simulation.CityProsperityDefault
				}
				wt.CitySpecialty = simulation.CitySpecialtyTitle(tile.CitySpecialty)
				if e.Soften && tile.CityLoyaltyInit {
					wt.CityLoyalty = math.Round(tile.CityLoyalty*10) / 10
					wt.CityLoyaltyTitle = simulation.CityLoyaltyTitle(tile.CityLoyalty, tile.CityRebelStage)
					wt.CityRebelStage = tile.CityRebelStage
				}
			}
		}
		if tile.Occupier != "" && tile.Occupier != tile.Owner {
			wt.Occupier = tile.Occupier
			if occ := e.Countries[tile.Occupier]; occ != nil {
				wt.OccupierColor = occ.Color
			}
			wt.Occupation = tile.Occupation
			wt.OccupationNeed = tile.OccupationNeed
		}
		if tile.FormerOwner != "" && tile.FormerOwner != tile.Owner {
			wt.FormerOwner = tile.FormerOwner
			if f := e.Countries[tile.FormerOwner]; f != nil {
				wt.FormerColor = f.Color
			}
		}
		if tile.Feature != "" {
			if f, ok := simulation.LookupFeature(tile.Feature); ok {
				wt.FeatureTitle = f.Title
			}
		}
		if tile.Wonder != "" {
			wt.Wonder = tile.Wonder
			if w, ok := simulation.LookupWonder(tile.Wonder); ok {
				wt.WonderTitle = w.Title
			}
		}
		for key, amount := range tile.Yield {
			wt.YieldValue += amount * e.PriceOf(key)
		}
		if tile.Tribe != nil {
			wt.HasTribe = true
			wt.TribeName = tile.Tribe.Name
			wt.TribePop = tile.Tribe.Population
		}
		wm.Tiles = append(wm.Tiles, wt)
	}
	return wm
}

// ---------- Дипломатия и войска ----------

type DiplomacyView struct {
	Espionage        EspionageView `json:"espionage"`
	Congress         CongressView  `json:"congress"`
	Treasury         float64       `json:"treasury"`
	Weariness        int           `json:"weariness"`
	Kitchen          string        `json:"kitchen"`
	Aggression       int           `json:"aggression"`
	GooseDays        int           `json:"gooseDays"`
	Chat             []string      `json:"chat"`
	TributesIn       []string      `json:"tributesIn"`
	TributesOut      []string      `json:"tributesOut"`
	TruceNote        string        `json:"truceNote,omitempty"`
	Vassals          []string      `json:"vassals,omitempty"`
	OverlordName     string        `json:"overlordName,omitempty"`
	MarriageCooldown int           `json:"marriageCooldown"`
	Countries        []DiploRow    `json:"countries"`
	Army             ArmyPanelView `json:"army"`
}

type PeaceOptionView struct {
	Term        string `json:"term"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Available   bool   `json:"available"`
	Reason      string `json:"reason,omitempty"`
}

type DiploRow struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Color        string            `json:"color"`
	Archetype    string            `json:"archetype"`
	Era          string            `json:"era"`
	Relation     int               `json:"relation"`
	AtWar        bool              `json:"atWar"`
	Ally         bool              `json:"ally"`
	Partner      bool              `json:"partner"`
	Borders      bool              `json:"borders"`
	Truce        int               `json:"truce"`
	WarScore     int               `json:"warScore"`
	WarDays      int               `json:"warDays"`
	EnemyWear    int               `json:"enemyWear"`
	EnemyKitchen string            `json:"enemyKitchen"`
	GDP          float64           `json:"gdp"`
	Army         float64           `json:"army"`
	CanGift      bool              `json:"canGift"`
	CanTrade     bool              `json:"canTrade"`
	CanAlly      bool              `json:"canAlly"`
	CanWar       bool              `json:"canWar"`
	Peace        []PeaceOptionView `json:"peace,omitempty"`

	// 0.8: династии, браки и вассалитет.
	Dynasty           string  `json:"dynasty,omitempty"`
	OverlordName      string  `json:"overlordName,omitempty"`
	IsVassal          bool    `json:"isVassal,omitempty"`
	IsOverlord        bool    `json:"isOverlord,omitempty"`
	VassalIntegration int     `json:"vassalIntegration,omitempty"`
	VassalTribute     float64 `json:"vassalTribute,omitempty"`
	RoyalTie          bool    `json:"royalTie,omitempty"`
	CanMarry          bool    `json:"canMarry,omitempty"`
	MarriageReason    string  `json:"marriageReason,omitempty"`
	CanVassal         bool    `json:"canVassal,omitempty"`
	VassalReason      string  `json:"vassalReason,omitempty"`
	CanAnnex          bool    `json:"canAnnex,omitempty"`
	AnnexReason       string  `json:"annexReason,omitempty"`

	// 0.13: «Корона и кровь» — личные унии и войны за наследство.
	InUnion          bool    `json:"inUnion,omitempty"`
	UnionSenior      bool    `json:"unionSenior,omitempty"`
	UnionIntegration int     `json:"unionIntegration,omitempty"`
	UnionTribute     float64 `json:"unionTribute,omitempty"`
	CanUnion         bool    `json:"canUnion,omitempty"`
	UnionReason      string  `json:"unionReason,omitempty"`
	CanAnnexUnion    bool    `json:"canAnnexUnion,omitempty"`
	AnnexUnionReason string  `json:"annexUnionReason,omitempty"`
	HasClaim         bool    `json:"hasClaim,omitempty"`
	CanPressClaim    bool    `json:"canPressClaim,omitempty"`
	ClaimReason      string  `json:"claimReason,omitempty"`
	HeirLine         string  `json:"heirLine,omitempty"`
}

type ArmyPanelView struct {
	Treasury float64          `json:"treasury"`
	Total    float64          `json:"total"`
	Limit    int              `json:"limit"`
	Upkeep   float64          `json:"upkeep"`
	Count    int              `json:"count"`
	CanRaise bool             `json:"canRaise"`
	Offer    RecruitOfferView `json:"offer"`
	Armies   []ArmyRow        `json:"armies"`
	// 0.34: подсказка «где взять инструменты» и координаты столицы для кнопки.
	ToolsHint string `json:"toolsHint,omitempty"`
	CapitalQ  int    `json:"capitalQ"`
	CapitalR  int    `json:"capitalR"`
	// 0.36: снабжение полков (провиант, обмундирование, инструменты, порох, сталь).
	SupplyLines    []SupplyLineView `json:"supplyLines,omitempty"`
	Unsupplied     bool             `json:"unsupplied,omitempty"`
	UnsuppliedDays int              `json:"unsuppliedDays,omitempty"`
}

// SupplyLineView — строка дневного снабжения полков для интерфейса.
type SupplyLineView struct {
	Good   string  `json:"good"`
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
	Have   float64 `json:"have"`
	OK     bool    `json:"ok"`
}

type RecruitOfferView struct {
	Size     int     `json:"size"`
	Treasury float64 `json:"treasury"`
	Tools    float64 `json:"tools"`
	Iron     float64 `json:"iron"`
	Cloth    float64 `json:"cloth,omitempty"`
	Reason   string  `json:"reason,omitempty"`
	// 0.39: цена решения — сколько ткани останется и на сколько дней хватит армии.
	ClothNow       float64 `json:"clothNow"`
	ClothAfter     float64 `json:"clothAfter"`
	ClothDaysNow   float64 `json:"clothDaysNow"`
	ClothDaysAfter float64 `json:"clothDaysAfter"`
}

type ArmyRow struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Display   string  `json:"display"`
	Strength  float64 `json:"strength"`
	Max       float64 `json:"max"`
	Morale    float64 `json:"morale"`
	Q         int     `json:"q"`
	R         int     `json:"r"`
	TileOwner string  `json:"tileOwner"`
	OnOwn     bool    `json:"onOwn"`
	Moving    bool    `json:"moving"`
	DaysLeft  int     `json:"daysLeft"`
	DestQ     int     `json:"destQ"`
	DestR     int     `json:"destR"`
	HasDest   bool    `json:"hasDest"`
	InBattle  bool    `json:"inBattle"`
	Occupying bool    `json:"occupying"`
	Selected  bool    `json:"selected"`
	Wins      int     `json:"wins"`

	// 0.11: пополнение, объединение и разделение полков.
	CanReinforce      bool    `json:"canReinforce"`
	ReinforceReason   string  `json:"reinforceReason,omitempty"`
	ReinforceMissing  int     `json:"reinforceMissing,omitempty"`
	ReinforceTreasury float64 `json:"reinforceTreasury,omitempty"`
	ReinforceTools    float64 `json:"reinforceTools,omitempty"`
	ReinforceIron     float64 `json:"reinforceIron,omitempty"`
	ReinforceWheat    float64 `json:"reinforceWheat,omitempty"`
	Unsupplied        bool    `json:"unsupplied,omitempty"`
	CanMerge          bool    `json:"canMerge"`
	MergeCount        int     `json:"mergeCount,omitempty"`
	CanSplit          bool    `json:"canSplit"`
}

func (a *App) armyPanelLocked(player *simulation.Country) ArmyPanelView {
	e := a.game.Engine
	offer := e.ArmyRecruitOffer(player.ID)
	pv := ArmyPanelView{
		Treasury: player.Treasury,
		Total:    e.TotalArmyStrength(player.ID),
		Limit:    e.ArmyLimit(player.ID),
		Count:    len(e.CountryArmies(player.ID)),
		CanRaise: offer.Reason == "",
		Offer: RecruitOfferView{
			Size: offer.Size, Treasury: offer.Treasury, Tools: offer.Tools, Iron: offer.Iron, Cloth: offer.Cloth, Reason: offer.Reason,
		},
		Unsupplied:     player.ArmyUnsupplied > 0,
		UnsuppliedDays: player.ArmyUnsupplied,
	}
	for _, l := range e.ArmySupplyLines(player) {
		pv.SupplyLines = append(pv.SupplyLines, SupplyLineView{
			Good: l.Good, Name: simulation.ResourceTitle(l.Good), Amount: l.Amount, Have: l.Have, OK: l.OK,
		})
	}
	// 0.39: «цена решения» — ткань после найма и на сколько дней её хватит полкам.
	clothNow := resourceQuantity(player, "cloth")
	clothAfter := math.Max(0, clothNow-offer.Cloth)
	pv.Offer.ClothNow = round1(clothNow)
	pv.Offer.ClothAfter = round1(clothAfter)
	if player.Era >= simulation.EraBronze {
		total := e.TotalArmyStrength(player.ID)
		if total > 0 {
			if perDay := total * simulation.ArmySupplyClothPerSoldier; perDay > 0 {
				pv.Offer.ClothDaysNow = round1(clothNow / perDay)
			}
		}
		if perDayAfter := (total + float64(offer.Size)) * simulation.ArmySupplyClothPerSoldier; perDayAfter > 0 {
			pv.Offer.ClothDaysAfter = round1(clothAfter / perDayAfter)
		}
	}
	pv.Upkeep = pv.Total * simulation.ArmyUpkeepPerSoldier
	pv.CapitalQ, pv.CapitalR = player.CapitalQ, player.CapitalR
	if offer.Reason != "" && strings.Contains(offer.Reason, "инструмент") {
		pv.ToolsHint = "Инструменты делает Мастерская инструментов в столице (20 железа и 30 дерева) или продаёт Рынок (4)."
	}
	for _, army := range e.CountryArmies(player.ID) {
		row := ArmyRow{
			ID: army.ID, Name: army.Name, Display: simulation.ArmyTitle(army),
			Strength: army.Strength, Max: army.MaxStrength, Morale: army.Morale,
			Q: army.Q, R: army.R, Moving: army.Moving, DaysLeft: army.MoveDaysLeft,
			Selected: a.selectedArmyID == army.ID, Wins: army.Wins, OnOwn: true,
		}
		if tile := e.World.TileAt(army.Q, army.R); tile != nil {
			row.OnOwn = tile.Owner == player.ID
			row.TileOwner, _ = countryColorName(e, tile.Owner)
			row.Occupying = tile.Occupier == player.ID && tile.Owner != player.ID
		}
		if army.Moving && len(army.Path) > 0 {
			dest := army.Path[len(army.Path)-1]
			row.HasDest = true
			row.DestQ, row.DestR = dest.Q, dest.R
		}
		battle := e.BattleAt(army.Q, army.R)
		if battle != nil {
			row.InBattle = true
		}
		for _, other := range e.Armies {
			if other != nil && other.Strength >= 1 && other.Owner != player.ID &&
				other.Q == army.Q && other.R == army.R && e.IsAtWar(player.ID, other.Owner) {
				row.InBattle = true
				break
			}
		}
		offer := e.ArmyReinforceOffer(player.ID, army.ID)
		row.CanReinforce = offer.Reason == ""
		row.ReinforceReason = offer.Reason
		row.ReinforceMissing = offer.Missing
		row.ReinforceTreasury = offer.Treasury
		row.ReinforceTools = offer.Tools
		row.ReinforceIron = offer.Iron
		row.ReinforceWheat = offer.Wheat
		row.Unsupplied = player.ArmyUnsupplied > 0
		if !army.Moving && battle == nil {
			mergeCount := 0
			for _, other := range e.Armies {
				if other != nil && other.ID != army.ID && other.Owner == player.ID &&
					other.Q == army.Q && other.R == army.R && other.Strength > 0 && !other.Moving {
					mergeCount++
				}
			}
			row.MergeCount = mergeCount
			row.CanMerge = mergeCount > 0
			row.CanSplit = army.Strength >= simulation.ArmyMinSplit
		}
		pv.Armies = append(pv.Armies, row)
	}
	return pv
}

func (a *App) diplomacyLocked(player *simulation.Country) DiplomacyView {
	e := a.game.Engine
	st := a.statsLocked(player)
	dv := DiplomacyView{
		Treasury: player.Treasury, Weariness: st.Weariness, Kitchen: st.Kitchen,
		Aggression: st.Aggression, GooseDays: st.GooseDays, Chat: st.Chat,
		TributesIn: st.TributesIn, TributesOut: st.TributesOut,
		Army:             a.armyPanelLocked(player),
		MarriageCooldown: player.MarriageCooldown,
	}
	if player.Overlord != "" {
		dv.OverlordName = countryName(e, player.Overlord)
	}
	for _, vID := range e.CountryIDs() {
		if vc := e.Countries[vID]; vc != nil && vc.Overlord == player.ID {
			dv.Vassals = append(dv.Vassals, vc.Name)
		}
	}
	for _, id := range e.CountryIDs() {
		if id == player.ID {
			continue
		}
		other := e.Countries[id]
		if other == nil {
			continue
		}
		vassalPair := other.Overlord == player.ID || player.Overlord == id
		row := DiploRow{
			ID: other.ID, Name: other.Name, Color: other.Color, Archetype: other.Archetype, Era: other.Era.String(),
			Relation: e.RelationBetween(player.ID, id),
			AtWar:    e.IsAtWar(player.ID, id),
			Ally:     e.IsAlly(player.ID, id),
			Partner:  e.IsTradePartner(player.ID, id),
			Borders:  e.CountriesBorderWith(player.ID, id),
			Truce:    e.TruceLeft(player.ID, id),
			GDP:      other.GDP, Army: e.TotalArmyStrength(id),
			EnemyWear: other.WarWeariness, EnemyKitchen: simulation.KitchenMoodLabel(other.WarWeariness),
			IsVassal: other.Overlord == player.ID, IsOverlord: player.Overlord == id,
			VassalIntegration: other.VassalIntegration, RoyalTie: e.HasRoyalTie(player.ID, id),
		}
		if other.Ruler != nil {
			row.Dynasty = simulation.RulerDynasty(other.Ruler)
		}
		if other.Overlord != "" && other.Overlord != player.ID {
			row.OverlordName = countryName(e, other.Overlord)
		}
		if err := e.CanArrangeMarriage(player.ID, id); err == nil {
			row.CanMarry = true
		} else {
			row.MarriageReason = err.Error()
		}
		if err := e.CanOfferVassalage(player.ID, id); err == nil {
			row.CanVassal = true
		} else {
			row.VassalReason = err.Error()
		}
		if row.IsVassal {
			row.VassalTribute = math.Round(simulation.VassalTributeDaily(other.GDP)*10) / 10
			if err := e.CanAnnexVassal(player.ID, id); err == nil {
				row.CanAnnex = true
			} else {
				row.AnnexReason = err.Error()
			}
		}
		// 0.13: личные унии и права на корону.
		if u := e.UnionBetween(player.ID, id); u != nil {
			row.InUnion = true
			row.UnionSenior = u.SeniorID == player.ID
			row.UnionIntegration = u.Integration
			row.UnionTribute = math.Round(simulation.UnionTributeDaily(other.GDP)*10) / 10
			if row.UnionSenior {
				if err := e.CanAnnexUnion(player.ID, id); err == nil {
					row.CanAnnexUnion = true
				} else {
					row.AnnexUnionReason = err.Error()
				}
			}
		} else if err := e.CanOfferUnion(player.ID, id); err == nil {
			row.CanUnion = true
		} else {
			row.UnionReason = err.Error()
		}
		if e.ClaimBetween(player.ID, id) != nil {
			row.HasClaim = true
		}
		if err := e.CanPressClaim(player.ID, id); err == nil {
			row.CanPressClaim = true
		} else {
			row.ClaimReason = err.Error()
		}
		if other.Regency != nil {
			row.HeirLine = "Регент: " + other.Regency.RegentName
		} else if other.HasAdultHeir() {
			row.HeirLine = "Есть совершеннолетний наследник"
		} else if len(other.Heirs) > 0 {
			row.HeirLine = "Наследник малолетний"
		}
		if row.AtWar {
			for _, w := range e.Wars {
				if (w.Attacker == player.ID && w.Defender == id) || (w.Attacker == id && w.Defender == player.ID) {
					row.WarScore = e.WarScoreFor(player.ID, id)
					row.WarDays = e.Time - w.StartedAt
					break
				}
			}
			for _, o := range e.PeaceOptions(player.ID, id) {
				row.Peace = append(row.Peace, PeaceOptionView{
					Term: string(o.Term), Title: o.Title, Description: o.Description,
					Available: o.Available, Reason: o.Reason,
				})
			}
		}
		row.CanGift = player.Treasury+1e-9 >= simulation.CountryGiftCost && row.Relation < simulation.CountryRelationMax
		row.CanTrade = !row.Partner && !row.AtWar && row.Relation >= simulation.TradeAgreementMinRelation
		row.CanAlly = !row.Ally && !row.AtWar && row.Relation >= simulation.AllianceMinRelation && !vassalPair
		row.CanWar = !row.AtWar && !row.Ally && row.Truce == 0 && row.Borders && !vassalPair
		dv.Countries = append(dv.Countries, row)
	}
	dv.Espionage = a.espionageView(player)
	dv.Congress = a.congressView(player)
	return dv
}

// ---------- Наука ----------

type ScienceView struct {
	Era       string         `json:"era"`
	Research  string         `json:"research"`
	Rate      float64        `json:"rate"`
	TechCount int            `json:"techCount"`
	TechTotal int            `json:"techTotal"`
	Anchors   []TechNode     `json:"anchors"`
	Branches  []BranchView   `json:"branches"`
	Mutations []MutationCard `json:"mutations"`
	MutFound  int            `json:"mutFound"`
	MutTotal  int            `json:"mutTotal"`

	// 0.5: «Лаборатория абсурда».
	Inventions         []InventionCard `json:"inventions"`
	InventionPoints    float64         `json:"inventionPoints"`
	InventionThreshold float64         `json:"inventionThreshold"`
	InventionCooldown  int             `json:"inventionCooldown"`
	InventionDone      int             `json:"inventionDone"`
	InventionArchived  int             `json:"inventionArchived"`
	InventionKnown     int             `json:"inventionKnown"`

	// 0.34: рекомендация наставника, пока наука не выбрана.
	Recommended *TechNode `json:"recommended,omitempty"`
	// 0.39: очередь исследований (ID технологий по порядку).
	Queue []string `json:"queue,omitempty"`
}

type BranchView struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	Stages []TechNode `json:"stages"`
}

type TechNode struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Era               string   `json:"era"`
	EraKey            string   `json:"eraKey"`
	Cost              float64  `json:"cost"`
	State             string   `json:"state"`
	Mods              string   `json:"mods,omitempty"`
	Requires          []string `json:"requires,omitempty"`
	RequiresMutations []string `json:"requiresMutations,omitempty"`
	LeadsTo           []string `json:"leadsTo,omitempty"`
	Tier              int      `json:"tier,omitempty"`
	SetsEra           string   `json:"setsEra,omitempty"`
	IsMutation        bool     `json:"isMutation,omitempty"`
	Queued            bool     `json:"queued,omitempty"`
}

type MutationCard struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Chance      int        `json:"chance"`
	State       string     `json:"state"` // known | available | locked
	Conditions  string     `json:"conditions"`
	Mods        string     `json:"mods"`
	Stages      []TechNode `json:"stages,omitempty"`
	Parents     []string   `json:"parents,omitempty"`
}

var branchTitles = map[string]string{
	"farming": "Огород и лопата", "cattle": "Овцеводство и сыр", "forestry": "Лесоповал и опилки",
	"mining": "Рудник и кайло", "metallurgy": "Кузница и домна", "tools": "Инструменты и шестерёнки",
	"textile": "Пряжа и ткани", "trade": "Торговля и базар", "science": "Наука и любопытство",
	"military": "Военное ремесло", "construction": "Стройка и срубы", "medicine": "Лекари и пиявки",
	"energy": "Топка и электричество", "navigation": "Корабли и паруса", "state": "Государство и чиновники",
}

var branchOrder = []string{
	"farming", "cattle", "forestry", "mining", "metallurgy", "tools", "textile", "trade",
	"science", "military", "construction", "medicine", "energy", "navigation", "state",
}

var eraTitles = map[string]string{
	"stone": "Каменный век", "bronze": "Бронзовый век", "antiquity": "Античность",
	"medieval": "Средневековье", "early_modern": "Раннее Новое время", "industrial": "Индустриальная эра",
}

func techNode(e *simulation.Engine, c *simulation.Country, techID string) TechNode {
	tech, ok := simulation.LookupTech(techID)
	if !ok {
		return TechNode{ID: techID, Name: techID}
	}
	state := "locked"
	switch {
	case e.HasTech(c.ID, tech.ID):
		state = "known"
	case c.Research == tech.ID:
		state = "research"
	case simulation.TechRequirementsMet(c, tech) && e.StoneResearchBlocked(c, tech) == "" && e.BronzeResearchBlocked(c, tech) == "" && e.AntiquityResearchBlocked(c, tech) == "" && e.MedievalResearchBlocked(c, tech) == "" && e.EarlyModernResearchBlocked(c, tech) == "":
		state = "available"
	}
	eraTitle := eraTitles[tech.Era]
	if eraTitle == "" {
		eraTitle = tech.Era
	}
	node := TechNode{
		ID: tech.ID, Name: tech.Name, Description: tech.Description,
		Era: eraTitle, EraKey: tech.Era, Cost: tech.Cost, State: state,
		Mods:     simulation.DescribeModifiers(tech.Modifiers),
		Requires: tech.Requires, RequiresMutations: tech.RequiresMutations,
		SetsEra: tech.SetsEra, IsMutation: len(tech.RequiresMutations) > 0,
	}
	for _, next := range simulation.TechLeadsTo(tech.ID) {
		if nt, ok := simulation.LookupTech(next); ok {
			node.LeadsTo = append(node.LeadsTo, nt.Name)
		}
	}
	node.Queued = containsStr(c.ResearchQueue, tech.ID)
	return node
}

func (a *App) scienceLocked(player *simulation.Country) ScienceView {
	e := a.game.Engine
	sv := ScienceView{
		Era: player.Era.String(), Research: player.Research, Rate: e.ResearchPerTick(player),
		TechCount: len(player.Techs), TechTotal: len(simulation.Technologies()),
		Inventions:         a.inventionCards(player),
		InventionPoints:    player.InventionPoints,
		InventionThreshold: simulation.InventionPointsThreshold,
		InventionCooldown:  player.InventionCooldown,
		InventionDone:      len(player.Inventions),
		InventionArchived:  len(player.ArchivedInventions),
		InventionKnown:     len(player.KnownInventions),
		Queue:              append([]string(nil), player.ResearchQueue...),
	}
	if player.Research == "" {
		if tech, ok := e.PickAutoResearch(player); ok {
			node := techNode(e, player, tech.ID)
			sv.Recommended = &node
		}
	}
	byBranch := map[string][]TechNode{}
	for _, tech := range simulation.Technologies() {
		if len(tech.RequiresMutations) > 0 {
			continue // мутированные технологии показываются внутри мутаций
		}
		node := techNode(e, player, tech.ID)
		if branch, tier, ok := parseBranchTech(tech.ID); ok {
			node.Tier = tier
			byBranch[branch] = append(byBranch[branch], node)
			continue
		}
		sv.Anchors = append(sv.Anchors, node)
	}
	for _, branch := range branchOrder {
		stages := byBranch[branch]
		for i := 0; i < len(stages); i++ {
			for j := i + 1; j < len(stages); j++ {
				if stages[j].Tier < stages[i].Tier {
					stages[i], stages[j] = stages[j], stages[i]
				}
			}
		}
		sv.Branches = append(sv.Branches, BranchView{ID: branch, Title: branchTitles[branch], Stages: stages})
	}
	for _, m := range simulation.Mutations() {
		card := MutationCard{
			ID: m.ID, Name: m.Name, Description: m.Description, Chance: m.Chance,
			Conditions: simulation.DescribeMutationConditions(m),
			Mods:       simulation.DescribeModifiers(m.Modifiers),
			Parents:    m.Requires.Mutations,
		}
		switch {
		case e.HasMutation(player.ID, m.ID):
			card.State = "known"
			sv.MutFound++
		case e.MutationConditionsMet(player, m):
			card.State = "available"
		default:
			card.State = "locked"
		}
		sv.MutTotal++
		for stage := 1; stage <= 3; stage++ {
			id := mutationStageID(m.ID, stage)
			if _, ok := simulation.LookupTech(id); !ok {
				continue
			}
			node := techNode(e, player, id)
			node.Tier = stage
			card.Stages = append(card.Stages, node)
		}
		if len(m.Requires.Mutations) > 0 {
			// для гибридов условия — уже найденные родительские мутации
			if card.State == "available" {
				card.State = "locked"
			}
		}
		sv.Mutations = append(sv.Mutations, card)
	}
	return sv
}

func mutationStageID(mutationID string, stage int) string {
	return "mut_" + mutationID + "_" + string(rune('0'+stage))
}

func parseBranchTech(id string) (branch string, tier int, ok bool) {
	if len(id) < 4 || id[0] != 'b' || id[1] != '_' {
		return "", 0, false
	}
	last := -1
	for i := len(id) - 1; i >= 0; i-- {
		if id[i] == '_' {
			last = i
			break
		}
	}
	if last <= 1 || last == len(id)-1 {
		return "", 0, false
	}
	branch = id[2:last]
	tier = 0
	for i := last + 1; i < len(id); i++ {
		ch := id[i]
		if ch < '0' || ch > '9' {
			return "", 0, false
		}
		tier = tier*10 + int(ch-'0')
	}
	return branch, tier, true
}

// ---------- Рынок ----------

type MarketView struct {
	Treasury       float64       `json:"treasury"`
	Goods          []GoodCard    `json:"goods"`
	Categories     []string      `json:"categories"`
	TotalValue     float64       `json:"totalValue"`
	TradeValue     float64       `json:"tradeValue"`
	MarketBuy      float64       `json:"marketBuy"`
	MarketSell     float64       `json:"marketSell"`
	RouteVolume    float64       `json:"routeVolume"`
	RouteCap       int           `json:"routeCap"`
	RouteUsed      int           `json:"routeUsed"`
	Routes         []RouteView   `json:"routes"`
	Deals          []DealView    `json:"deals"`
	Partners       []PartnerView `json:"partners"`
	AutoEnabled    int           `json:"autoEnabled"`
	AutoAll        bool          `json:"autoAll"`
	AutoDailyLimit float64       `json:"autoDailyLimit"`
	AutoBuyGoods   []string      `json:"autoBuyGoods,omitempty"`
	AdminCost      float64       `json:"adminCost"`

	// Бюджет и налоги.
	TaxRate        string          `json:"taxRate"`
	TaxTitle       string          `json:"taxTitle"`
	TaxCooldown    int             `json:"taxCooldown"`
	TaxOptions     []TaxOptionView `json:"taxOptions"`
	IncomeCity     float64         `json:"incomeCity"`
	IncomePoll     float64         `json:"incomePoll"`
	IncomePartners float64         `json:"incomePartners"`
	IncomeLaws     float64         `json:"incomeLaws"`
	ExpenseArmy    float64         `json:"expenseArmy"`
	ExpenseCourt   float64         `json:"expenseCourt"`
	ExpenseLoan    float64         `json:"expenseLoan"`
	NetBudget      float64         `json:"netBudget"`

	// Банк и кредиты (0.6).
	Bank BankView `json:"bank"`
}

type TaxOptionView struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Multiplier  float64 `json:"multiplier"`
	LoyaltyStep float64 `json:"loyaltyStep"`
	Current     bool    `json:"current"`
}

type GoodCard struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Category       string    `json:"category"`
	Price          float64   `json:"price"`
	BasePrice      float64   `json:"basePrice"`
	Qty            float64   `json:"qty"`
	RefStock       float64   `json:"refStock"`
	Target         float64   `json:"target"`
	Auto           bool      `json:"auto"`
	AutoWanted     bool      `json:"autoWanted,omitempty"` // 0.37: автоскупка реально докупает в эту эпоху
	Value          float64   `json:"value"`
	Delta          float64   `json:"delta"`
	History        []float64 `json:"history"`
	Trend          string    `json:"trend"`
	CanBuy         bool      `json:"canBuy"`
	CanSell        bool      `json:"canSell"`
	BuyVolume      float64   `json:"buyVolume"`
	SellVolume     float64   `json:"sellVolume"`
	Matched        float64   `json:"matched"`
	WorldBought    float64   `json:"worldBought"`
	WorldSold      float64   `json:"worldSold"`
	RouteVolume    float64   `json:"routeVolume"`
	TradeValue     float64   `json:"tradeValue"`
	Pressure       float64   `json:"pressure"`
	PriceChange    float64   `json:"priceChange"`
	PriceChangePct float64   `json:"priceChangePct"`
	// 0.39: прогноз запаса — на сколько дней хватит при текущем темпе.
	DaysLeft   float64 `json:"daysLeft,omitempty"`
	StockTrend string  `json:"stockTrend,omitempty"`
}

type RouteView struct {
	ID        string  `json:"id"`
	FromID    string  `json:"fromId"`
	FromName  string  `json:"fromName"`
	FromColor string  `json:"fromColor"`
	ToID      string  `json:"toId"`
	ToName    string  `json:"toName"`
	ToColor   string  `json:"toColor"`
	Good      string  `json:"good"`
	GoodName  string  `json:"goodName"`
	Volume    float64 `json:"volume"`
	LastQty   float64 `json:"lastQty"`
	LastPrice float64 `json:"lastPrice"`
	Revenue   float64 `json:"revenue"`
	Days      int     `json:"days"`
	CanCancel bool    `json:"canCancel"`
	Exporting bool    `json:"exporting"`
	Idle      bool    `json:"idle"`
}

type DealView struct {
	Time     int     `json:"time"`
	Date     string  `json:"date"`
	Kind     string  `json:"kind"`
	FromName string  `json:"fromName,omitempty"`
	ToName   string  `json:"toName,omitempty"`
	GoodName string  `json:"goodName"`
	Qty      float64 `json:"qty"`
	Price    float64 `json:"price"`
}

type PartnerView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	Relation int    `json:"relation"`
	Routes   int    `json:"routes"`
}

func (a *App) marketLocked(player *simulation.Country) MarketView {
	e := a.game.Engine
	taxDef := e.TaxRateOf(player)
	mv := MarketView{
		Treasury:       player.Treasury,
		RouteCap:       e.TradeRouteCap(player.ID),
		RouteUsed:      0,
		AdminCost:      e.AdministrationCost(player),
		AutoAll:        e.AutoTradeAllEnabled(player.ID),
		AutoDailyLimit: e.AutoTradeDailyLimit(player),
		AutoBuyGoods:   e.AutoBuyWantedGoods(player.ID),
		TaxRate:        string(taxDef.ID),
		TaxTitle:       taxDef.Title,
		TaxCooldown:    player.TaxCooldown,
		IncomeCity:     e.CityTaxDaily(player),
		IncomePoll:     e.PollTaxDaily(player),
		IncomePartners: e.TradePartnerIncome(player),
		IncomeLaws:     e.LawDailyIncome(player),
		ExpenseArmy:    e.ArmyUpkeepCost(player),
	}
	for _, p := range simulation.TaxPolicies() {
		mv.TaxOptions = append(mv.TaxOptions, TaxOptionView{
			ID: string(p.ID), Title: p.Title, Description: p.Description,
			Multiplier: p.Multiplier, LoyaltyStep: p.LoyaltyStep,
			Current: p.ID == taxDef.ID,
		})
	}
	mv.ExpenseCourt = round2(e.CourtSalary(player))
	if player.Loan != nil {
		mv.ExpenseLoan = round2(player.Loan.Principal * player.Loan.DailyRate)
	}
	mv.NetBudget = mv.IncomeCity + mv.IncomePoll + mv.IncomePartners + mv.IncomeLaws - mv.AdminCost - mv.ExpenseArmy - mv.ExpenseCourt - mv.ExpenseLoan
	mv.Bank = a.bankView(player)
	for _, r := range e.TradeRoutes {
		if r != nil && r.Owner == player.ID {
			mv.RouteUsed++
		}
	}
	catSeen := map[string]bool{}
	for _, good := range simulation.Goods() {
		if good.Category != "" && !catSeen[good.Category] {
			catSeen[good.Category] = true
			mv.Categories = append(mv.Categories, good.Category)
		}
		price := e.PriceOf(good.ID)
		qty := resourceQuantity(player, good.ID)
		delta := 0.0
		if player.StockDelta != nil {
			delta = player.StockDelta[good.ID]
		}
		card := GoodCard{
			ID: good.ID, Name: good.Name, Category: good.Category,
			Price: price, BasePrice: good.Price, Qty: qty, RefStock: good.ReferenceStock,
			Target:     e.TradeTarget(player.ID, good.ID),
			Auto:       e.IsAutoTrade(player.ID, good.ID),
			AutoWanted: e.AutoTradeAllEnabled(player.ID) && e.AutoBuyWanted(player.ID, good.ID),
			Value:      qty * price, Delta: delta, History: e.PriceHistoryFor(good.ID),
		}
		// 0.39: прогноз запаса «на сколько дней хватит» по последнему дню.
		switch {
		case delta < -0.001:
			card.StockTrend = "fall"
			if qty > 0 {
				card.DaysLeft = round1(qty / (-delta))
			}
		case delta > 0.001:
			card.StockTrend = "grow"
		default:
			card.StockTrend = "flat"
		}
		if card.Auto {
			mv.AutoEnabled++
		}
		if st := e.Market[good.ID]; st != nil {
			card.BuyVolume = st.BuyVolume
			card.SellVolume = st.SellVolume
			card.Matched = st.Matched
			card.WorldBought = st.WorldBought
			card.WorldSold = st.WorldSold
			card.RouteVolume = st.RouteVolume
			card.TradeValue = st.TradeValue
			card.Pressure = st.Pressure
			if st.PrevPrice > 0 {
				card.PriceChange = price - st.PrevPrice
				card.PriceChangePct = card.PriceChange / st.PrevPrice * 100
			}
			mv.TradeValue += st.TradeValue
			mv.MarketBuy += st.BuyVolume
			mv.MarketSell += st.SellVolume
			mv.RouteVolume += st.RouteVolume
		}
		if len(card.History) >= 2 {
			last, prev := card.History[len(card.History)-1], card.History[len(card.History)-2]
			switch {
			case last > prev*1.005:
				card.Trend = "up"
			case last < prev*0.995:
				card.Trend = "down"
			default:
				card.Trend = "flat"
			}
		} else {
			card.Trend = "flat"
		}
		card.CanBuy = player.Treasury >= price
		card.CanSell = qty > 0
		mv.TotalValue += card.Value
		mv.Goods = append(mv.Goods, card)
	}

	// Торговые пути: сначала свои, потом остальные.
	for _, pass := range []int{0, 1} {
		for _, r := range e.TradeRoutes {
			if r == nil {
				continue
			}
			related := r.Owner == player.ID || r.From == player.ID || r.To == player.ID
			if (pass == 0) != related {
				continue
			}
			fromName, fromColor := countryColorName(e, r.From)
			toName, toColor := countryColorName(e, r.To)
			mv.Routes = append(mv.Routes, RouteView{
				ID: r.ID, FromID: r.From, FromName: fromName, FromColor: fromColor,
				ToID: r.To, ToName: toName, ToColor: toColor,
				Good: r.Good, GoodName: goodName(r.Good),
				Volume: r.Volume, LastQty: r.LastQty, LastPrice: r.LastPrice,
				Revenue: r.Revenue, Days: r.Days, Idle: r.Volume <= 0,
				CanCancel: related, Exporting: r.From == player.ID,
			})
		}
	}

	// Лента последних сделок (свежие сверху).
	deals := e.TradeDeals
	for i := len(deals) - 1; i >= 0 && len(mv.Deals) < 30; i-- {
		d := deals[i]
		dv := DealView{
			Time: d.Time, Date: formatGameDate(d.Time), Kind: d.Kind,
			GoodName: goodName(d.Good), Qty: d.Qty, Price: d.Price,
		}
		if d.From != "" {
			dv.FromName, _ = countryColorName(e, d.From)
		}
		if d.To != "" {
			dv.ToName, _ = countryColorName(e, d.To)
		}
		mv.Deals = append(mv.Deals, dv)
	}

	// Партнёры по торговым договорам для создания путей.
	for _, id := range e.CountryIDs() {
		if id == player.ID || !e.IsTradePartner(player.ID, id) || e.IsAtWar(player.ID, id) {
			continue
		}
		other := e.Countries[id]
		if other == nil {
			continue
		}
		pv := PartnerView{ID: id, Name: other.Name, Color: other.Color, Relation: e.RelationBetween(player.ID, id)}
		for _, r := range e.TradeRoutes {
			if r == nil {
				continue
			}
			if (r.From == player.ID && r.To == id) || (r.From == id && r.To == player.ID) {
				pv.Routes++
			}
		}
		mv.Partners = append(mv.Partners, pv)
	}
	return mv
}

func resourceQuantity(c *simulation.Country, key string) float64 {
	if c == nil || c.Resources == nil {
		return 0
	}
	if r, ok := c.Resources[key]; ok {
		return r.Quantity
	}
	return 0
}

// ---------- Сословия и власть ----------

type StatesView struct {
	RulerTitle    string            `json:"rulerTitle"`
	RulerQuirk    string            `json:"rulerQuirk"`
	QuirkDesc     string            `json:"quirkDesc"`
	GovernmentID  string            `json:"governmentId"`
	Government    string            `json:"government"`
	GovDesc       string            `json:"govDesc"`
	GovCooldown   int               `json:"govCooldown"`
	ChangeCost    float64           `json:"changeCost"`
	CanChangeGov  bool              `json:"canChangeGov"`
	Governments   []GovCard         `json:"governments"`
	Mood          float64           `json:"mood"`
	Treasury      float64           `json:"treasury"`
	Population    int               `json:"population"`
	PopGrowth     float64           `json:"popGrowth"`
	MigrationHint string            `json:"migrationHint"`
	Estates       []EstateCard      `json:"estates"`
	Privileges    []PrivilegeCard   `json:"privileges"`
	GreatPeople   []GreatPersonView `json:"greatPeople"`
	Crises        []CrisisView      `json:"crises"`
	Memes         []string          `json:"memes"`
	Council       CouncilView       `json:"council"`
	Court         CourtView         `json:"court"`
}

type GovCard struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Mods        string `json:"mods"`
	Current     bool   `json:"current"`
	Allowed     bool   `json:"allowed"`
	Reason      string `json:"reason,omitempty"`
}

type EstateCard struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Loyalty     float64    `json:"loyalty"`
	Share       float64    `json:"share"`
	Population  int        `json:"population"`
	Wants       []WantLine `json:"wants"`
}

type WantLine struct {
	Description string `json:"description"`
	Met         bool   `json:"met"`
}

type PrivilegeCard struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Estate      string             `json:"estate"`
	EstateName  string             `json:"estateName"`
	Active      bool               `json:"active"`
	Allowed     bool               `json:"allowed"`
	Reason      string             `json:"reason,omitempty"`
	Loyalty     map[string]float64 `json:"loyalty,omitempty"`
	Mods        string             `json:"mods,omitempty"`
}

type GreatPersonView struct {
	Name      string `json:"name"`
	Role      string `json:"role"`
	TicksLeft int    `json:"ticksLeft"`
}

type CrisisView struct {
	Title       string `json:"title"`
	Step        int    `json:"step"`
	Steps       int    `json:"steps"`
	Due         int    `json:"due"`
	Description string `json:"description"`
}

func (a *App) statesLocked(player *simulation.Country) StatesView {
	e := a.game.Engine
	sv := StatesView{
		GovernmentID: player.Government,
		Mood:         e.PublicMood(player),
		Treasury:     player.Treasury,
		Population:   player.Population,
		PopGrowth:    e.PopulationGrowthPerDay(player),
		GovCooldown:  player.GovernmentCooldown,
		ChangeCost:   simulation.GovernmentChangeCost,
		// Пустые срезы, а не nil: иначе JSON отдаёт null, и вкладка «Двор»
		// падает на {#each data.greatPeople} до появления великих людей/кризисов.
		GreatPeople: []GreatPersonView{},
		Crises:      []CrisisView{},
		Memes:       []string{},
	}
	if _, _, from, to, gap := e.EstateDrift(player); gap >= simulation.EstateMigrateMinGap {
		sv.MigrationHint = from + " → " + to
	}
	if player.Ruler != nil {
		sv.RulerTitle = simulation.RulerTitle(player.Ruler)
		if q, ok := simulation.LookupQuirk(player.Ruler.Quirk); ok {
			sv.RulerQuirk = q.Title
			sv.QuirkDesc = q.Description
		}
	} else {
		sv.RulerTitle = "нет правителя"
	}
	if gov, ok := simulation.LookupGovernment(player.Government); ok {
		sv.Government, sv.GovDesc = gov.Name, gov.Description
	} else {
		sv.Government = "Племенной строй"
	}
	sv.CanChangeGov = player.GovernmentCooldown == 0 && player.Treasury+1e-9 >= simulation.GovernmentChangeCost
	for _, g := range simulation.Governments() {
		if g.ID == "military_junta" {
			// военная хунта недоступна для обычной смены — как и в Fyne-версии
		}
		card := GovCard{ID: g.ID, Name: g.Name, Description: g.Description, Mods: simulation.DescribeModifiers(g.Modifiers), Current: g.ID == player.Government}
		card.Allowed = !card.Current
		switch {
		case card.Current:
			card.Reason = "действующая форма правления"
		case player.GovernmentCooldown > 0:
			card.Reason = "смена будет доступна через " + itoa(player.GovernmentCooldown) + " дн."
		case player.Treasury+1e-9 < simulation.GovernmentChangeCost:
			card.Reason = "нужно " + itoa(int(simulation.GovernmentChangeCost)) + " казны"
		}
		if card.Allowed && card.Reason != "" {
			card.Allowed = false
		}
		sv.Governments = append(sv.Governments, card)
	}
	for _, st := range player.Estates {
		if st == nil {
			continue
		}
		card := EstateCard{ID: st.ID, Name: st.ID, Loyalty: st.Loyalty, Share: st.Share, Population: simulation.EstatePopulation(player, st.ID)}
		if def, ok := simulation.LookupEstate(st.ID); ok {
			card.Name, card.Description = def.Name, def.Description
		}
		for _, w := range e.EstateWants(player, st.ID) {
			card.Wants = append(card.Wants, WantLine{Description: w.Description, Met: w.Met})
		}
		sv.Estates = append(sv.Estates, card)
	}
	for _, p := range simulation.Privileges() {
		card := PrivilegeCard{
			ID: p.ID, Name: p.Name, Description: p.Description, Estate: p.Estate,
			EstateName: p.Estate, Active: containsStr(player.Privileges, p.ID),
			Loyalty: p.Loyalty, Mods: simulation.DescribeModifiers(p.Modifiers),
		}
		if est, ok := simulation.LookupEstate(p.Estate); ok {
			card.EstateName = est.Name
		}
		switch {
		case card.Active:
			card.Allowed = true
		case !simulation.PrivilegeAllowed(p, player.Government):
			card.Reason = "недоступна при этой форме правления"
		default:
			card.Allowed = true
		}
		sv.Privileges = append(sv.Privileges, card)
	}
	for _, gp := range player.GreatPeople {
		if gp != nil {
			sv.GreatPeople = append(sv.GreatPeople, GreatPersonView{Name: gp.Name, Role: gp.Role, TicksLeft: gp.TicksLeft})
		}
	}
	for _, state := range player.Crises {
		cv := CrisisView{Title: state.ID, Step: state.Step, Steps: 0, Due: 0, Description: ""}
		for _, def := range simulation.CrisesCatalog() {
			if def.ID == state.ID {
				cv.Title, cv.Description, cv.Steps = def.Title, def.Description, len(def.Steps)
				if state.Due > e.Time {
					cv.Due = state.Due - e.Time
				}
				break
			}
		}
		sv.Crises = append(sv.Crises, cv)
	}
	for _, meme := range e.ActiveMemes(player.ID) {
		if def, ok := simulation.LookupMeme(meme.ID); ok {
			sv.Memes = append(sv.Memes, def.Title)
		}
	}
	sv.Council = a.councilView(player)
	sv.Court = a.courtView(player)
	return sv
}

// ---------- Законы ----------

type LawsView struct {
	Laws          []LawCard `json:"laws"`
	ActiveCount   int       `json:"activeCount"`
	Enacting      string    `json:"enacting,omitempty"`
	RecommendedID string    `json:"recommendedId,omitempty"`
}

type LawCard struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Group       string             `json:"group"`
	Cost        float64            `json:"cost"`
	Days        int                `json:"days"`
	Effects     string             `json:"effects"`
	Active      bool               `json:"active"`
	Enacting    bool               `json:"enacting"`
	DaysLeft    int                `json:"daysLeft"`
	Available   bool               `json:"available"`
	Reason      string             `json:"reason,omitempty"`
	Loyalty     map[string]float64 `json:"loyalty,omitempty"`
	RepealCost  float64            `json:"repealCost,omitempty"`

	// 0.6: прогноз голосования Совета сословий по реформе.
	CouncilYes    int    `json:"councilYes"`
	CouncilNo     int    `json:"councilNo"`
	CouncilPasses bool   `json:"councilPasses"`
	CouncilNote   string `json:"councilNote,omitempty"`
	// 0.34: закон, который наставник советует принять первым.
	Recommended bool `json:"recommended,omitempty"`
}

func (a *App) lawsLocked(player *simulation.Country) LawsView {
	e := a.game.Engine
	sv := LawsView{Enacting: player.EnactingLaw}
	activeByGroup := map[string]string{}
	for _, id := range player.Laws {
		if law, ok := simulation.LookupLaw(id); ok && law.Group != "" {
			activeByGroup[law.Group] = law.Name
		}
	}
	for _, law := range simulation.Laws() {
		vote := e.CouncilVoteFor(player, law.ID)
		card := LawCard{
			ID: law.ID, Name: law.Name, Description: law.Description, Group: law.Group,
			Cost: law.Cost, Days: law.Days, Effects: e.LawEffectsFor(player, law),
			Active:     containsStr(player.Laws, law.ID),
			Enacting:   player.EnactingLaw == law.ID,
			DaysLeft:   player.LawDaysLeft,
			Loyalty:    law.Loyalty,
			CouncilYes: vote.YesSeats, CouncilNo: vote.NoSeats, CouncilPasses: vote.Passes, CouncilNote: vote.Summary,
		}
		if card.Active {
			sv.ActiveCount++
			card.Available = true
			card.Reason = ""
		} else {
			card.Available = true
			switch {
			case card.Enacting:
				card.Available = false
				card.Reason = ""
			case !simulation.LawAvailable(law, player.Era):
				card.Available = false
				card.Reason = "недоступно в эту эпоху"
				if law.MinEra != "" {
					if era, ok := simulation.ParseEra(law.MinEra); ok {
						card.Reason = "нужна эпоха: " + era.String()
					}
				}
			case law.RequiresTech != "" && !containsStr(player.Techs, law.RequiresTech):
				card.Available = false
				card.Reason = "нужна технология «" + law.RequiresTech + "»"
				if tech, ok := simulation.LookupTech(law.RequiresTech); ok {
					card.Reason = "нужна технология «" + tech.Name + "»"
				}
			case player.EnactingLaw != "":
				card.Available = false
				card.Reason = "сначала завершите текущую реформу"
			case player.LawCooldown > 0:
				card.Available = false
				card.Reason = "корейм: " + itoa(player.LawCooldown) + " дн."
			case player.Treasury+1e-9 < law.Cost:
				card.Available = false
				card.Reason = "нужно " + itoa(int(law.Cost)) + " казны"
			}
			// В одной группе действует один закон: пока другой закон группы
			// активен, карточка должна быть недоступна, а не падать ошибкой.
			if card.Available {
				if activeName := activeByGroup[law.Group]; activeName != "" {
					card.Available = false
					card.Reason = "противоречит закону «" + activeName + "»: сначала отмените его"
				}
			}
			// Совет сословий: показываем прогноз и не даём вносить заведомо
			// провальную реформу (подсказываем, как переубедить совет).
			if card.Available && !vote.Passes {
				card.Available = false
				card.Reason = "Совет сословий отклонит: за " + itoa(vote.YesSeats) + " из " + itoa(vote.Seats) + " — поднимите лояльность сословий, смягчите налоги или устройте праздник"
			}
		}
		sv.Laws = append(sv.Laws, card)
	}
	// 0.34: если ни одного закона ещё нет, советуем один доступный и проходной
	// Совету сословий — новичку проще нажать одну кнопку, чем выбирать из 52.
	if sv.Enacting == "" && sv.ActiveCount == 0 {
		preferred := []string{"law_religious_tolerance", "law_free_trade", "law_protectionism", "law_war_tax"}
		pick := -1
		for _, id := range preferred {
			for i := range sv.Laws {
				c := &sv.Laws[i]
				if c.ID == id && c.Available && c.CouncilPasses && !c.Active && !c.Enacting {
					pick = i
					break
				}
			}
			if pick >= 0 {
				break
			}
		}
		if pick < 0 {
			for i := range sv.Laws {
				c := &sv.Laws[i]
				if c.Available && c.CouncilPasses && !c.Active && !c.Enacting {
					pick = i
					break
				}
			}
		}
		if pick >= 0 {
			sv.Laws[pick].Recommended = true
			sv.RecommendedID = sv.Laws[pick].ID
		}
	}
	return sv
}

// ---------- Хроника ----------

type ChronicleView struct {
	Nickname     string          `json:"nickname"`
	LaughPoints  float64         `json:"laughPoints"`
	PlayerGoal   string          `json:"playerGoal,omitempty"`
	Goals        []GoalView      `json:"goals"`
	Achievements []AchCard       `json:"achievements"`
	News         []string        `json:"news"`
	WorldNews    []NewsLine      `json:"worldNews"`
	Chronicle    []ChronicleLine `json:"chronicle"`
	Memes        []string        `json:"memes"`
}

type GoalView struct {
	Title   string  `json:"title"`
	Current float64 `json:"current"`
	Target  float64 `json:"target"`
	Unit    string  `json:"unit"`
	Done    bool    `json:"done"`
	Note    string  `json:"note"`
}

type AchCard struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Laugh       float64 `json:"laugh"`
	Earned      bool    `json:"earned"`
}

type NewsLine struct {
	Time int    `json:"time"`
	Text string `json:"text"`
}

type ChronicleLine struct {
	Time int    `json:"time"`
	Text string `json:"text"`
	Date string `json:"date"`
}

func (a *App) chronicleLocked(player *simulation.Country) ChronicleView {
	e := a.game.Engine
	cv := ChronicleView{
		Nickname: e.Nickname(player), LaughPoints: player.LaughPoints,
		PlayerGoal: simulation.NormalizePlayerGoal(e.PlayerGoal),
		News:       e.Newspaper(player),
	}
	for _, g := range e.VictoryGoals(player.ID) {
		cv.Goals = append(cv.Goals, GoalView{Title: g.Title, Current: g.Current, Target: g.Target, Unit: g.Unit, Done: g.Done, Note: g.Note})
	}
	for _, def := range simulation.AchievementsCatalog() {
		cv.Achievements = append(cv.Achievements, AchCard{
			ID: def.ID, Title: def.Title, Description: def.Description, Laugh: def.Laugh,
			Earned: containsStr(player.Achievements, def.ID),
		})
	}
	wn := e.WorldNewsEntries()
	for i := len(wn) - 1; i >= 0; i-- {
		cv.WorldNews = append(cv.WorldNews, NewsLine{Time: wn[i].Time, Text: wn[i].Text})
		if len(cv.WorldNews) >= 40 {
			break
		}
	}
	ch := e.ChronicleEntries()
	for i := len(ch) - 1; i >= 0 && len(cv.Chronicle) < 120; i-- {
		cv.Chronicle = append(cv.Chronicle, ChronicleLine{Time: ch[i].Time, Text: ch[i].Text, Date: formatGameDate(ch[i].Time)})
	}
	for _, meme := range e.ActiveMemes(player.ID) {
		if def, ok := simulation.LookupMeme(meme.ID); ok {
			cv.Memes = append(cv.Memes, def.Title)
		}
	}
	return cv
}

// ---------- Постройки ----------

type BuildView struct {
	Q            int              `json:"q"`
	R            int              `json:"r"`
	CanBuild     bool             `json:"canBuild"`
	Reason       string           `json:"reason,omitempty"`
	Cards        []BuildingCard   `json:"cards"`
	Queue        []QueueLine      `json:"queue"`
	Wonders      []WonderCard     `json:"wonders"`
	WonderOrder  *WonderOrderView `json:"wonderOrder,omitempty"`
	Treasury     float64          `json:"treasury"`
	SlotsUsed    int              `json:"slotsUsed"`
	SlotsMax     int              `json:"slotsMax"`
	SlotsHint    string           `json:"slotsHint,omitempty"`
	TreasuryNote string           `json:"-"`
	// 0.36: сколько построек страна ведёт одновременно (1 + номер эпохи).
	Sites int `json:"sites,omitempty"`
	// 0.37: сколько площадок страны уже занято (без линии Совета).
	SitesUsed int `json:"sitesUsed,omitempty"`
	// 0.37 «Строительный центр»: другие свои гексы со свободными местами.
	OtherTiles []BuildTileLink `json:"otherTiles,omitempty"`
}

type BuildingCard struct {
	ID           string         `json:"id"`
	BaseID       string         `json:"baseId,omitempty"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	Level        int            `json:"level"`
	Cost         []ResourceLine `json:"cost"`
	TreasuryCost float64        `json:"treasuryCost,omitempty"`
	Days         int            `json:"days"`
	Outputs      string         `json:"outputs"`
	Inputs       string         `json:"inputs,omitempty"`
	Upgrade      bool           `json:"upgrade"`
	CanQueue     bool           `json:"canQueue"`
	Reason       string         `json:"reason,omitempty"`
	Hint         string         `json:"hint,omitempty"`
	Recommended  bool           `json:"recommended,omitempty"`
}

// BuildTileLink — свой гекс со свободными местами под застройку (для перехода
// из окна построек, когда текущий гекс забит).
type BuildTileLink struct {
	Q          int    `json:"q"`
	R          int    `json:"r"`
	City       int    `json:"city,omitempty"`
	CityName   string `json:"cityName,omitempty"`
	FreeSlots  int    `json:"freeSlots"`
	TotalSlots int    `json:"totalSlots"`
	Queue      int    `json:"queue,omitempty"`
}

type QueueLine struct {
	Index    int    `json:"index"`
	Building string `json:"building"`
	Q        int    `json:"q"`
	R        int    `json:"r"`
	DaysLeft int    `json:"daysLeft"`
	Council  bool   `json:"council,omitempty"`
}

func goodsMapString(m map[string]float64) string {
	if len(m) == 0 {
		return ""
	}
	return formatYieldList(m)
}

func (a *App) buildLocked(player *simulation.Country, q, r int) BuildView {
	e := a.game.Engine
	usedSites := 0
	for _, order := range player.Construction {
		if !order.Council {
			usedSites++
		}
	}
	bv := BuildView{Q: q, R: r, Treasury: player.Treasury, Sites: e.ConstructionSites(player), SitesUsed: usedSites}
	tile := e.World.TileAt(q, r)
	if tile == nil || tile.Owner != player.ID || tile.Tribe != nil || tile.Terrain == simulation.TerrainSea {
		bv.Reason = "строить можно только на своей земле без племени"
		return bv
	}
	bv.CanBuild = true
	bv.SlotsMax = simulation.BuildingSlots(tile, player.Era)
	bv.SlotsUsed = e.TileSlotUsage(player, tile)
	slotsFull := bv.SlotsUsed >= bv.SlotsMax
	if slotsFull {
		bv.SlotsHint = slotsHintText(player, tile, bv.SlotsUsed, bv.SlotsMax)
	}
	// 0.34: карточки, которые сейчас рекомендует наставник, помечаем и
	// поднимаем выше остальных — новичку проще выбрать следующую постройку.
	mentorGoals := map[string]bool{}
	for _, t := range e.MentorTasks(player) {
		if t.Done {
			continue
		}
		switch t.ID {
		case "sawmill":
			mentorGoals["logging"] = true
		case "farm":
			mentorGoals["farm"] = true
		case "toolsmith":
			mentorGoals["toolsmith"] = true
		}
	}
	have := map[string]bool{}
	for _, id := range tile.Buildings {
		have[id] = true
	}
	for _, b := range simulation.Buildings() {
		candidate := false
		baseID := b.ID
		upgrade := false
		if b.Level <= 1 {
			if have[b.ID] {
				continue
			}
			candidate = true
		} else {
			// улучшение доступно, если на гексе есть предыдущий уровень
			for _, existing := range tile.Buildings {
				if eb, ok := simulation.LookupBuilding(existing); ok && eb.UpgradeTo == b.ID {
					candidate = true
					baseID = existing
					upgrade = true
					break
				}
			}
		}
		if !candidate {
			continue
		}
		tc := e.ConstructionTreasuryCost(b)
		card := BuildingCard{
			ID: b.ID, BaseID: baseID, Name: b.Name, Description: b.Description, Level: b.Level,
			TreasuryCost: tc, Days: b.BuildDays, Outputs: goodsMapString(b.Outputs), Inputs: goodsMapString(b.Inputs),
			Upgrade: upgrade, CanQueue: true,
		}
		if !upgrade && mentorGoals[b.ID] {
			card.Recommended = true
		}
		missing := make([]string, 0, len(b.Cost))
		missingHints := make([]string, 0, 2)
		for _, key := range sortedMapKeys(b.Cost) {
			name := simulation.ResourceTitle(key)
			card.Cost = append(card.Cost, ResourceLine{Key: key, Name: name, Qty: b.Cost[key]})
			have := resourceQty(player, key)
			if have+1e-9 < b.Cost[key] {
				card.CanQueue = false
				// 0.32.1: называем конкретный ресурс и количества, а не общее
				// «не хватает ресурсов» — иначе новичок не понимает, что копить.
				missing = append(missing, fmt.Sprintf("%s (есть %.0f, нужно %.0f)", name, have, b.Cost[key]))
				if h := resourceSourceHint(key); h != "" && len(missingHints) < 2 {
					missingHints = append(missingHints, h)
				}
			}
		}
		if len(missingHints) > 0 {
			card.Hint = strings.Join(missingHints, "; ")
		}
		if len(card.Cost) == 0 {
			card.Cost = append(card.Cost, ResourceLine{Key: "free", Name: "Бесплатно", Qty: 0})
		}
		switch {
		case !simulation.BuildingAvailable(b, player.Era):
			card.CanQueue = false
			card.Reason = "недоступно в эту эпоху"
		case b.ID == "port" && !e.World.IsCoastal(tile):
			card.CanQueue = false
			card.Reason = "порт можно строить только на берегу моря"
		case !upgrade && slotsFull:
			card.CanQueue = false
			card.Reason = fmt.Sprintf("нет свободных мест под застройку (%d/%d): растите город, меняйте эпоху или занимайте новые земли", bv.SlotsUsed, bv.SlotsMax)
			card.Hint = bv.SlotsHint
		case tc > 0 && player.Treasury+1e-9 < tc:
			card.CanQueue = false
			card.Reason = fmt.Sprintf("не хватает казны на подрядчиков: нужно %.0f", tc)
		case len(card.Reason) == 0 && !card.CanQueue:
			if len(missing) > 0 {
				card.Reason = "не хватает: " + strings.Join(missing, ", ")
			} else {
				card.Reason = "не хватает ресурсов на складе"
			}
		}
		bv.Cards = append(bv.Cards, card)
	}
	for i, order := range player.Construction {
		name := order.Building
		if b, ok := simulation.LookupBuilding(order.Building); ok {
			name = b.Name
		}
		line := QueueLine{Index: i, Building: name, Q: order.TileQ, R: order.TileR, DaysLeft: order.DaysLeft, Council: order.Council}
		bv.Queue = append(bv.Queue, line)
	}
	// 0.37: другие свои гексы со свободными местами — чтобы при забитом
	// городе можно было в один клик перейти строить на другой гекс.
	if e.World != nil {
		for _, tl := range e.World.TilesByOwner(player.ID) {
			if tl == nil || tl == tile || tl.Terrain == simulation.TerrainSea || tl.Tribe != nil {
				continue
			}
			maxSlots := simulation.BuildingSlots(tl, player.Era)
			usedSlots := e.TileSlotUsage(player, tl)
			free := maxSlots - usedSlots
			if free <= 0 {
				continue
			}
			link := BuildTileLink{Q: tl.Q, R: tl.R, City: tl.City, FreeSlots: free, TotalSlots: maxSlots}
			if tl.City > 0 {
				link.CityName = simulation.CityNameFor(player, tl)
			}
			for _, o := range player.Construction {
				if o.TileQ == tl.Q && o.TileR == tl.R {
					link.Queue++
				}
			}
			bv.OtherTiles = append(bv.OtherTiles, link)
		}
		sort.SliceStable(bv.OtherTiles, func(i, j int) bool {
			if bv.OtherTiles[i].FreeSlots != bv.OtherTiles[j].FreeSlots {
				return bv.OtherTiles[i].FreeSlots > bv.OtherTiles[j].FreeSlots
			}
			if bv.OtherTiles[i].City != bv.OtherTiles[j].City {
				return bv.OtherTiles[i].City > bv.OtherTiles[j].City
			}
			if bv.OtherTiles[i].Q != bv.OtherTiles[j].Q {
				return bv.OtherTiles[i].Q < bv.OtherTiles[j].Q
			}
			return bv.OtherTiles[i].R < bv.OtherTiles[j].R
		})
	}
	// Карточки наставника — первыми, чтобы новичок видел следующий шаг.
	if len(mentorGoals) > 0 {
		sort.SliceStable(bv.Cards, func(i, j int) bool {
			return bv.Cards[i].Recommended && !bv.Cards[j].Recommended
		})
	}
	bv.Wonders = a.wonderCards(player, tile)
	bv.WonderOrder = wonderOrderView(e, player)
	return bv
}

// slotsHintText объясняет, как открыть новые места под застройку.
func slotsHintText(player *simulation.Country, tile *simulation.Tile, used, max int) string {
	maxCity := 1
	switch {
	case player.Era >= simulation.EraAntiquity:
		maxCity = 3
	case player.Era >= simulation.EraBronze:
		maxCity = 2
	}
	if tile != nil && tile.City < maxCity {
		nextPop := 2000
		if tile.City == 1 {
			nextPop = 5000
		} else if tile.City >= 2 {
			nextPop = 12000
		}
		need := nextPop - tile.Population
		if need < 1 {
			need = 1
		}
		return fmt.Sprintf("Мест нет (%d/%d). Ближайший способ: вырастите город — до следующего уровня не хватает %d жителей (сейчас %d на гексе). Также помогут новая эпоха и другие ваши гексы.", used, max, need, tile.Population)
	}
	return fmt.Sprintf("Мест нет (%d/%d). Город в эту эпоху уже максимального уровня: смените эпоху или займите новые земли (постройте полк и завоюйте соседа или племя). Можно строить и на других своих гексах.", used, max)
}

// resourceSourceHint подсказывает, где взять недостающий ресурс.
func resourceSourceHint(key string) string {
	switch key {
	case "wood":
		return "Дерево даёт Лесопилка или Рынок (4)"
	case "stone":
		return "Камень даёт Каменоломня или Рынок (4)"
	case "iron":
		return "Железо даёт Железный рудник или Рынок (4)"
	case "coal":
		return "Уголь даёт Угольная копь или Рынок (4)"
	case "tools":
		return "Инструменты делает Мастерская инструментов (железо + дерево) или продаёт Рынок (4)"
	case "wheat":
		return "Пшеницу даёт Ферма или Рынок (4)"
	case "wool":
		return "Шерсть даёт Овчарня или Рынок (4)"
	case "fish":
		return "Рыбу даёт Рыбацкий стан или Рынок (4)"
	case "salt":
		return "Соль дают Соляные варницы или Рынок (4)"
	case "oil":
		return "Нефть даёт Нефтяная вышка или Рынок (4)"
	}
	return ""
}

func sortedMapKeys(m map[string]float64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

func resourceQty(c *simulation.Country, key string) float64 {
	if c == nil || c.Resources == nil {
		return 0
	}
	if r, ok := c.Resources[key]; ok {
		return r.Quantity
	}
	return 0
}

func containsStr(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
