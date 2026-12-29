package simulation

import (
	"fmt"
	"sync"

	"github.com/CherePapa/EcoSim/internal/gamedata"
)

var (
	goodsOnce  sync.Once
	goodsList  []gamedata.Good
	goodsIndex map[string]gamedata.Good
	goodsErr   error
)

func mustGoods() ([]gamedata.Good, map[string]gamedata.Good) {
	goodsOnce.Do(func() {
		goodsList, goodsErr = gamedata.LoadGoods()
		if goodsErr != nil {
			return
		}
		goodsIndex = make(map[string]gamedata.Good, len(goodsList))
		for _, good := range goodsList {
			goodsIndex[good.ID] = good
		}
	})
	if goodsErr != nil {
		panic(fmt.Sprintf("simulation: invalid embedded goods data: %v", goodsErr))
	}
	return goodsList, goodsIndex
}

func lookupGood(id string) (gamedata.Good, bool) {
	_, index := mustGoods()
	good, ok := index[id]
	return good, ok
}

// Goods возвращает копию реестра товаров в порядке отображения.
func Goods() []gamedata.Good {
	list, _ := mustGoods()
	return append([]gamedata.Good(nil), list...)
}

// ResourceKeys возвращает ключи всех товаров в порядке отображения.
func ResourceKeys() []string {
	list, _ := mustGoods()
	keys := make([]string, len(list))
	for i, good := range list {
		keys[i] = good.ID
	}
	return keys
}

// ResourceTitle возвращает русское название товара по его ключу.
func ResourceTitle(key string) string {
	if good, ok := lookupGood(key); ok {
		return good.Name
	}
	return key
}

// ResourcePrice возвращает базовую цену товара.
func ResourcePrice(key string) float64 {
	if good, ok := lookupGood(key); ok {
		return good.Price
	}
	return 0
}
