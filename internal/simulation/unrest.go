package simulation

import (
	"errors"
	"fmt"
	"math"
)

// Параметры «обиды гекса» и ярмарки с шашлыком.
const (
	UnrestMax            = 100
	UnrestCaptureBase    = 55
	UnrestCaptureCapital = 10
	FairTreasuryCost     = 20.0
	FairWheatCost        = 10.0
	FairUnrestRelief     = 25
)

// UnrestMood — словесная подпись обиды гекса.
func UnrestMood(u int) string {
	switch {
	case u <= 0:
		return "Гекс прижился и повесил новые занавески"
	case u < 40:
		return "На старом заборе кто-то написал имя прежней страны"
	case u < 60:
		return "Староста требует вернуть прежнее название улицы"
	case u < 80:
		return "На балконе демонстративно сушат бельё цветов старого флага"
	case u < 100:
		return "Хор ветеранов репетирует старый гимн на мотив «Калинки»"
	default:
		return "Народный сход идёт за вилами"
	}
}

// UnrestIncomeMult — насколько гекс работает спустя рукава (до −50% дохода).
func UnrestIncomeMult(tile *Tile) float64 {
	if tile == nil || tile.Unrest <= 0 {
		return 1
	}
	u := tile.Unrest
	if u > UnrestMax {
		u = UnrestMax
	}
	return 1 - float64(u)/200
}

var unrestEvents = []func(e *Engine, owner *Country, tile *Tile, former *Country) string{
	func(e *Engine, owner *Country, tile *Tile, former *Country) string {
		owner.LaughPoints += 1
		return fmt.Sprintf("На старом заборе на гексе (%d; %d) снова написали имя страны %s", tile.Q, tile.R, former.Name)
	},
	func(e *Engine, owner *Country, tile *Tile, former *Country) string {
		loss := math.Min(2, math.Max(0, owner.Treasury))
		owner.Treasury -= loss
		owner.LaughPoints += 1
		return fmt.Sprintf("Местный кот перекрыл дорогу на гексе (%d; %d) и требует сметану", tile.Q, tile.R)
	},
	func(e *Engine, owner *Country, tile *Tile, former *Country) string {
		owner.LaughPoints += 1
		e.applyLoyaltyShift(owner, map[string]float64{"peasants": -1}, 1)
		return fmt.Sprintf("Хор ветеранов на гексе (%d; %d) спел гимн страны %s на мотив «Калинки»", tile.Q, tile.R, former.Name)
	},
	func(e *Engine, owner *Country, tile *Tile, former *Country) string {
		owner.LaughPoints += 1
		return fmt.Sprintf("Староста гекса (%d; %d) повесил старый портрет страны %s вверх ногами", tile.Q, tile.R, former.Name)
	},
	func(e *Engine, owner *Country, tile *Tile, former *Country) string {
		loss := math.Min(1, math.Max(0, owner.Treasury))
		owner.Treasury -= loss
		owner.LaughPoints += 2
		return fmt.Sprintf("Мэр гекса (%d; %d) объявил независимость на обед: с 12:00 до 13:00 гекс жил своей жизнью", tile.Q, tile.R)
	},
}

func (e *Engine) fireUnrestEvent(owner *Country, tile *Tile, former *Country) {
	if len(unrestEvents) == 0 {
		return
	}
	text := unrestEvents[e.randIntn(len(unrestEvents))](e, owner, tile, former)
	e.addChronicle(text)
}

func unrestStageFor(u int) int {
	switch {
	case u >= 70:
		return 2
	case u >= 40:
		return 1
	default:
		return 0
	}
}

// processUnrest двигает «обиду гексов»: события на порогах 40/70, подавление
// гарнизоном и народный сход при обиде 100.
func (e *Engine) processUnrest() {
	if e.World == nil {
		return
	}
	for _, tile := range e.World.Tiles {
		if tile.Terrain == TerrainSea {
			if tile.Unrest != 0 || tile.FormerOwner != "" {
				tile.Unrest, tile.UnrestStage, tile.FormerOwner = 0, 0, ""
			}
			continue
		}
		if tile.Owner == "" {
			if tile.Unrest != 0 || tile.FormerOwner != "" {
				tile.Unrest, tile.UnrestStage, tile.FormerOwner = 0, 0, ""
			}
			continue
		}
		if tile.Unrest <= 0 {
			tile.Unrest = 0
			tile.UnrestStage = 0
			// Обида прошла — гекс забывает прежнего владельца.
			tile.FormerOwner = ""
			continue
		}
		owner := e.Countries[tile.Owner]
		if owner == nil {
			tile.Unrest, tile.UnrestStage, tile.FormerOwner = 0, 0, ""
			continue
		}
		former := e.Countries[tile.FormerOwner]
		hasFormer := former != nil && tile.FormerOwner != "" && tile.FormerOwner != tile.Owner
		if !hasFormer && tile.FormerOwner != "" {
			// Прежний владелец больше не существует — забываем его, но смуту
			// не обнуляем: она могла быть посеяна шпионами.
			tile.FormerOwner = ""
			former = nil
		}

		garrison := e.armiesOnTile(owner.ID, tile.Q, tile.R)
		if tile.Unrest >= UnrestMax {
			if hasFormer {
				e.resolveTileUprising(owner, former, tile, len(garrison) > 0)
			} else {
				// Смута без прежнего владельца не поднимает народный сход:
				// слухи просто утихают.
				tile.Unrest = UnrestMax - 1
			}
			continue
		}

		delta := -1 // слухи без прежнего владельца рассеиваются сами
		if hasFormer {
			if e.IsAtWar(owner.ID, former.ID) {
				delta = 1
			} else {
				delta = -1
			}
		}
		if len(garrison) > 0 {
			delta -= 2 // гарнизон пьёт чай со старостой
		}
		if e.PublicMood(owner) < 35 {
			delta++ // «в столице тоже бардак»
		}
		tile.Unrest += delta
		if tile.Unrest < 0 {
			tile.Unrest = 0
		}
		if tile.Unrest > UnrestMax {
			tile.Unrest = UnrestMax
		}
		if tile.Unrest == 0 {
			tile.UnrestStage = 0
			tile.FormerOwner = ""
			continue
		}

		if !hasFormer {
			// У смуты без прежнего владельца нет пороговых событий и
			// народного схода — только тихое затухание (или ярмарка/гарнизон).
			tile.UnrestStage = 0
			continue
		}
		stage := unrestStageFor(tile.Unrest)
		for tile.UnrestStage < stage {
			tile.UnrestStage++
			e.fireUnrestEvent(owner, tile, former)
		}
		if tile.UnrestStage > stage {
			tile.UnrestStage = stage
		}
		if tile.Unrest >= UnrestMax {
			e.resolveTileUprising(owner, former, tile, len(garrison) > 0)
		}
	}
}

// resolveTileUprising разбирает «народный сход» на гексе с обидой 100:
// гарнизон снимает старый флаг, а без гарнизона гекс возвращается прежнему владельцу.
func (e *Engine) resolveTileUprising(owner, former *Country, tile *Tile, hasGarrison bool) {
	if hasGarrison {
		tile.Unrest = 70
		tile.UnrestStage = 2
		owner.LaughPoints += 2
		e.addChronicle(fmt.Sprintf("Гарнизон страны %s снял старый флаг на гексе (%d; %d), отвлёкшись от домино", owner.Name, tile.Q, tile.R))
		return
	}
	if len(e.World.TilesByOwner(owner.ID)) <= 1 {
		// Последний гекс страны не отдаём.
		tile.Unrest = UnrestMax - 1
		return
	}
	tile.Owner = former.ID
	tile.Unrest = 0
	tile.UnrestStage = 0
	tile.FormerOwner = ""
	e.clearOccupation(tile)
	e.World.InvalidateIndex()
	former.LaughPoints += 5
	e.relocateCapital(owner)
	e.addChronicle(fmt.Sprintf("Народный сход: гекс (%d; %d) вернулся к стране %s. Старую вывеску повесили обратно, новую отдали на дрова", tile.Q, tile.R, former.Name))
	e.addWorldNews(fmt.Sprintf("Жёлтая газета: гекс (%d; %d) вернулся к стране %s под аплодисменты местных жителей", tile.Q, tile.R, former.Name))
}

// HoldFair устраивает «ярмарку с шашлыком»: обида гекса тает, староста обещает подумать.
func (e *Engine) HoldFair(countryID string, q, r int) error {
	c := e.Countries[countryID]
	if c == nil {
		return fmt.Errorf("unknown country %q", countryID)
	}
	if e.World == nil {
		return errors.New("world is not generated")
	}
	tile := e.World.TileAt(q, r)
	if tile == nil || tile.Owner != countryID {
		return errors.New("ярмарку устраивают только на своей земле")
	}
	if tile.Unrest <= 0 {
		return errors.New("гекс и так не обижается")
	}
	if c.Treasury+1e-9 < FairTreasuryCost {
		return fmt.Errorf("на ярмарку нужно %d казны", int(FairTreasuryCost))
	}
	if resourceQuantity(c, "wheat")+1e-9 < FairWheatCost {
		return fmt.Errorf("на шашлык нужно %d пшеницы", int(FairWheatCost))
	}
	c.Treasury -= FairTreasuryCost
	spendResource(c, "wheat", FairWheatCost)
	tile.Unrest -= FairUnrestRelief
	if tile.Unrest < 0 {
		tile.Unrest = 0
	}
	if tile.Unrest == 0 {
		tile.FormerOwner = ""
		tile.UnrestStage = 0
	} else {
		tile.UnrestStage = unrestStageFor(tile.Unrest)
	}
	c.LaughPoints += 2
	e.addChronicle(fmt.Sprintf("Страна %s устроила ярмарку с шашлыком на гексе (%d; %d): староста обещал подумать до пятницы", c.Name, q, r))
	return nil
}
