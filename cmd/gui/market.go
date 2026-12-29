package gui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/gamedata"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

func formatPrice(v float64) string {
	return fmt.Sprintf("%.1f", v)
}

// Категории и фильтры окна «Рынок».
var (
	marketCategories    = []string{"Все", "Еда", "Сырьё", "Роскошь", "Промышленность", "Переработка"}
	marketViews         = []string{"Все товары", "На складе", "Дефицит"}
	marketCategoryOrder = []string{"food", "raw", "luxury", "industrial", "processed"}
)

func marketCategoryTitle(category string) string {
	switch category {
	case "food":
		return "Еда"
	case "raw":
		return "Сырьё"
	case "luxury":
		return "Роскошь"
	case "industrial":
		return "Промышленность"
	case "processed":
		return "Переработка"
	default:
		return "Все"
	}
}

// marketSnapshot — снимок казны, склада и цен для окна «Рынок».
type marketSnapshot struct {
	Treasury    float64
	Stock       map[string]float64
	Prices      map[string]float64
	PriceHist   map[string][]float64
	Delta       map[string]float64
	Positions   int
	MarketValue float64
	SellValue   float64
}

func (gui *GUIApp) marketSnapshot() (marketSnapshot, bool) {
	gui.mu.RLock()
	defer gui.mu.RUnlock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		return marketSnapshot{}, false
	}
	snap := marketSnapshot{
		Treasury:  country.Treasury,
		Stock:     make(map[string]float64),
		Prices:    make(map[string]float64),
		PriceHist: make(map[string][]float64),
		Delta:     make(map[string]float64),
	}
	for _, good := range simulation.Goods() {
		price := engine.PriceOf(good.ID)
		qty := resourceQuantity(country, good.ID)
		snap.Prices[good.ID] = price
		snap.Stock[good.ID] = qty
		snap.PriceHist[good.ID] = engine.PriceHistoryFor(good.ID)
		if country.StockDelta != nil {
			snap.Delta[good.ID] = country.StockDelta[good.ID]
		}
		if qty > 0 {
			snap.Positions++
		}
		snap.MarketValue += qty * price
		snap.SellValue += qty * price * simulation.MarketSellSpread
	}
	return snap, true
}

// showMarketDialog открывает окно «Рынок и склад»: склад со всеми запасами,
// ценами и торговлей.
func (gui *GUIApp) showMarketDialog() {
	if gui.selectedCountry == "" {
		return
	}

	status := "Покупайте дефицит и продавайте излишки: цены зависят от запасов всех стран."
	category := "Все"
	view := "Все товары"
	query := ""
	lot := 10.0

	summaryLabel := widget.NewLabel("")
	summaryLabel.Wrapping = fyne.TextWrapWord
	statusLabel := widget.NewLabel("")
	statusLabel.Wrapping = fyne.TextWrapWord

	var rowsBox *fyne.Container
	var rebuild func()
	rebuild = func() {
		snap, ok := gui.marketSnapshot()
		if !ok {
			return
		}
		summaryLabel.SetText(fmt.Sprintf(
			"Казна: %s   ·   товаров на складе: %d из %d   ·   стоимость запасов: %s   ·   выручка при продаже: %s",
			formatNumber(int(snap.Treasury)), snap.Positions, len(simulation.Goods()),
			formatNumber(int(snap.MarketValue)), formatNumber(int(snap.SellValue))))
		statusLabel.SetText(status)
		rowsBox.Objects = gui.marketRows(snap, &status, category, view, query, lot, rebuild)
		rowsBox.Refresh()
	}

	catSelect := widget.NewSelect(marketCategories, func(value string) {
		category = value
		if rebuild != nil {
			rebuild()
		}
	})
	catSelect.Selected = category
	viewSelect := widget.NewSelect(marketViews, func(value string) {
		view = value
		if rebuild != nil {
			rebuild()
		}
	})
	viewSelect.Selected = view
	lotSelect := widget.NewSelect([]string{"10", "50", "100"}, func(value string) {
		if n, err := strconv.Atoi(value); err == nil && n > 0 {
			lot = float64(n)
			if rebuild != nil {
				rebuild()
			}
		}
	})
	lotSelect.Selected = "10"
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Поиск товара...")
	searchEntry.OnChanged = func(value string) {
		query = value
		if rebuild != nil {
			rebuild()
		}
	}

	topPanel := newStyledPanel(container.NewVBox(
		newText("РЫНОК И СКЛАД", 11, colPrimary, true),
		summaryLabel,
		statusLabel,
	), colSurface, colBorder, 10)
	controls := container.NewHBox(
		newText("Категория:", 12, colMuted, false),
		container.NewGridWrap(fyne.NewSize(168, 36), catSelect),
		gapW(8),
		newText("Показать:", 12, colMuted, false),
		container.NewGridWrap(fyne.NewSize(148, 36), viewSelect),
		gapW(8),
		newText("Партия:", 12, colMuted, false),
		container.NewGridWrap(fyne.NewSize(92, 36), lotSelect),
		gapW(8),
		container.NewGridWrap(fyne.NewSize(210, 36), searchEntry),
	)
	top := container.NewVBox(topPanel, gap(6), controls)

	rowsBox = container.NewVBox()
	content := container.NewBorder(top, nil, nil, nil, container.NewVScroll(rowsBox))
	dlg := dialog.NewCustom("Рынок и склад", "Закрыть", content, gui.window)
	dlg.Resize(fyne.NewSize(980, 740))
	rebuild()
	dlg.Show()
}

// marketRows собирает отфильтрованный и сгруппированный по категориям склад.
func (gui *GUIApp) marketRows(snap marketSnapshot, status *string, category, view, query string, lot float64, rebuild func()) []fyne.CanvasObject {
	q := strings.ToLower(strings.TrimSpace(query))
	byCategory := make(map[string][]gamedata.Good)
	shown := 0
	for _, good := range simulation.Goods() {
		if category != "Все" && marketCategoryTitle(good.Category) != category {
			continue
		}
		qty := snap.Stock[good.ID]
		switch view {
		case "На складе":
			if qty < 1 {
				continue
			}
		case "Дефицит":
			if qty >= good.ReferenceStock*0.25 {
				continue
			}
		}
		if q != "" && !strings.Contains(strings.ToLower(good.Name+" "+good.Category+" "+good.ID), q) {
			continue
		}
		byCategory[good.Category] = append(byCategory[good.Category], good)
		shown++
	}

	rows := make([]fyne.CanvasObject, 0, 32)
	if shown == 0 {
		rows = append(rows, newText("По этим условиям товаров нет — измените фильтр или поиск.", 13, colMuted, false))
		return rows
	}
	for _, cat := range marketCategoryOrder {
		goods := byCategory[cat]
		if len(goods) == 0 {
			continue
		}
		rows = append(rows, newText(strings.ToUpper(marketCategoryTitle(cat))+" · "+strconv.Itoa(len(goods)), 11, colPrimary, true), gap(4))
		for _, good := range goods {
			rows = append(rows, gui.marketGoodCard(snap, good, lot, status, rebuild), gap(6))
		}
		rows = append(rows, gap(4))
	}
	return rows
}

// marketGoodCard — карточка одного товара: запас, стоимость, цена и кнопки сделки.
func (gui *GUIApp) marketGoodCard(snap marketSnapshot, good gamedata.Good, lot float64, status *string, rebuild func()) fyne.CanvasObject {
	g := good
	price := snap.Prices[g.ID]
	qty := snap.Stock[g.ID]
	lotInt := int(lot)
	canBuy := snap.Treasury >= price*simulation.MarketBuySpread*lot
	canSell := qty >= lot
	refStock := g.ReferenceStock
	if refStock <= 0 {
		refStock = 100
	}
	needToNorm := refStock - qty
	if needToNorm < 0 {
		needToNorm = 0
	}
	canBuyToNorm := needToNorm >= 1 && snap.Treasury >= price*simulation.MarketBuySpread*needToNorm

	doTrade := func(fn func() (float64, error), okFmt string) {
		gui.mu.Lock()
		amount, err := fn()
		gui.mu.Unlock()
		if err != nil {
			*status = "! " + err.Error()
		} else {
			*status = okFmt
			_ = amount
		}
		gui.refreshDynamic()
		if rebuild != nil {
			rebuild()
		}
	}

	buyBtn := widget.NewButton(fmt.Sprintf("Купить %d", lotInt), func() {
		gui.mu.Lock()
		cost, err := gui.game.Engine.BuyGood(gui.selectedCountry, g.ID, lot)
		gui.mu.Unlock()
		if err != nil {
			*status = "! " + err.Error()
		} else {
			*status = fmt.Sprintf("✓ Куплено: %s ×%d за %s", g.Name, lotInt, formatNumber(int(math.Ceil(cost))))
		}
		gui.refreshDynamic()
		if rebuild != nil {
			rebuild()
		}
	})
	sellBtn := widget.NewButton(fmt.Sprintf("Продать %d", lotInt), func() {
		gui.mu.Lock()
		revenue, err := gui.game.Engine.SellGood(gui.selectedCountry, g.ID, lot)
		gui.mu.Unlock()
		if err != nil {
			*status = "! " + err.Error()
		} else {
			*status = fmt.Sprintf("✓ Продано: %s ×%d за %s", g.Name, lotInt, formatNumber(int(revenue)))
		}
		gui.refreshDynamic()
		if rebuild != nil {
			rebuild()
		}
	})
	buyNormBtn := widget.NewButton("До нормы", func() {
		amount := refStock - qty
		if amount < 1 {
			return
		}
		gui.mu.Lock()
		cost, err := gui.game.Engine.BuyGood(gui.selectedCountry, g.ID, amount)
		gui.mu.Unlock()
		if err != nil {
			*status = "! " + err.Error()
		} else {
			*status = fmt.Sprintf("✓ Докуплено до нормы: %s ×%d за %s", g.Name, int(math.Ceil(amount)), formatNumber(int(math.Ceil(cost))))
		}
		gui.refreshDynamic()
		if rebuild != nil {
			rebuild()
		}
	})
	sellAllBtn := widget.NewButton("Продать всё", func() {
		if qty <= 0 {
			return
		}
		gui.mu.Lock()
		revenue, err := gui.game.Engine.SellGood(gui.selectedCountry, g.ID, qty)
		gui.mu.Unlock()
		if err != nil {
			*status = "! " + err.Error()
		} else {
			*status = fmt.Sprintf("✓ Продано всё: %s ×%d за %s", g.Name, int(qty+0.5), formatNumber(int(revenue)))
		}
		gui.refreshDynamic()
		if rebuild != nil {
			rebuild()
		}
	})
	_ = doTrade
	if canBuy {
		buyBtn.Importance = widget.HighImportance
	} else {
		buyBtn.Disable()
	}
	if !canSell {
		sellBtn.Disable()
	}
	if canBuyToNorm {
		buyNormBtn.Importance = widget.HighImportance
	} else {
		buyNormBtn.Disable()
	}
	if qty >= 1 {
		sellAllBtn.Importance = widget.MediumImportance
	} else {
		sellAllBtn.Disable()
	}

	// Насколько текущая цена отличается от базовой.
	delta := 0
	if g.Price > 0 {
		delta = int(math.Round((price/g.Price - 1) * 100))
	}
	trendColor := colMuted
	trendText := "цена как обычно"
	switch {
	case delta >= 5:
		trendColor = colDanger
		trendText = fmt.Sprintf("дорого: +%d%% к базовой", delta)
	case delta <= -5:
		trendColor = colPrimary
		trendText = fmt.Sprintf("дёшево: %d%% к базовой", delta)
	}

	qtyColor := colDanger
	if qty > 0 {
		qtyColor = colPrimary
	}

	// Изменение запаса за день и история цены.
	dayDelta := snap.Delta[g.ID]
	deltaText := "за день: без изменений"
	deltaColor := colMuted
	switch {
	case dayDelta > 0.05:
		deltaColor = colPrimary
		deltaText = fmt.Sprintf("за день: %+.1f", dayDelta)
	case dayDelta < -0.05:
		deltaColor = colDanger
		deltaText = fmt.Sprintf("за день: %+.1f", dayDelta)
	}
	hist := snap.PriceHist[g.ID]
	spark := "история цен копится"
	sparkColor := colMuted
	if len(hist) >= 2 {
		spark = "цена: " + sparklineFloat(hist)
		sparkColor = colAccent
	}

	left := container.NewVBox(
		container.NewHBox(
			newText(g.Name, 16, colText, true),
			gapW(8),
			newText(marketCategoryTitle(g.Category), 10, colMuted, true),
		),
		container.NewHBox(
			newText("На складе: "+formatNumber(int(qty)), 15, qtyColor, true),
			gapW(14),
			newText("Стоимость запаса: "+formatNumber(int(qty*price)), 12, colMuted, false),
			gapW(10),
			newText(deltaText, 12, deltaColor, true),
		),
		container.NewHBox(
			newText(fmt.Sprintf("Цена: %s · покупка %s · продажа %s · ",
				formatPrice(price),
				formatPrice(price*simulation.MarketBuySpread),
				formatPrice(price*simulation.MarketSellSpread)), 11, colMuted, false),
			newText(trendText, 11, trendColor, false),
		),
		newText(spark, 13, sparkColor, false),
	)
	buttons := container.NewGridWithColumns(2,
		container.NewGridWrap(fyne.NewSize(116, 32), buyBtn),
		container.NewGridWrap(fyne.NewSize(116, 32), sellBtn),
		container.NewGridWrap(fyne.NewSize(116, 32), buyNormBtn),
		container.NewGridWrap(fyne.NewSize(116, 32), sellAllBtn),
	)
	row := container.NewBorder(nil, nil, nil, container.NewCenter(buttons), left)
	return newStyledPanel(row, colBackground, colBorder, 10)
}

// resourceQuantity — сколько товара на складе страны (0, если записи нет).
func resourceQuantity(country *simulation.Country, key string) float64 {
	if res, ok := country.Resources[key]; ok {
		return res.Quantity
	}
	return 0
}
