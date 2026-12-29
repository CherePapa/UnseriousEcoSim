package gui

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// mapRenderData — снимок мира для отрисовки карты одним растром.
// Карта из сотен гексов рисуется целиком за один проход по пикселям.
type mapRenderData struct {
	radius  int
	hexSize float32
	originX float32
	originY float32
	width   float32
	height  float32
	colors  map[[2]int]color.NRGBA
	// occupied — гексы под чужой оккупацией (рисуются штриховкой).
	occupied map[[2]int]bool
}

// armyMapMarker — сводка полков на одном гексе для маркера на карте.
type armyMapMarker struct {
	Q, R         int
	Owner        string
	Color        color.NRGBA
	Strength     int
	PlayerArmyID string // полк игрока на этом гексе (если есть)
	Selected     bool
	Moving       bool
}

// armyMarkerSize — размеры плашки-маркера полка относительно гекса.
func armyMarkerSize(hexSize float32) (w, h float32) {
	w = hexSize * 1.55
	if w < 28 {
		w = 28
	}
	if w > 76 {
		w = 76
	}
	h = hexSize * 0.62
	if h < 15 {
		h = 15
	}
	if h > 26 {
		h = 26
	}
	return w, h
}

// collectArmyMarkers группирует живые полки по гексам. Вызывается под RLock
// (или из UI-потока, когда тикер стоит).
func (gui *GUIApp) collectArmyMarkers(engine *simulation.Engine) []armyMapMarker {
	if engine == nil || engine.World == nil {
		return nil
	}
	playerColor := fallbackCountryFill
	if c := engine.Countries[gui.selectedCountry]; c != nil {
		playerColor = parseHexColor(c.Color, fallbackCountryFill)
	}
	index := make(map[[2]int]int, len(engine.Armies))
	markers := make([]armyMapMarker, 0, len(engine.Armies))
	for _, a := range engine.Armies {
		if a == nil || a.Strength < 1 {
			continue
		}
		key := [2]int{a.Q, a.R}
		idx, ok := index[key]
		if !ok {
			col := fallbackCountryFill
			if c := engine.Countries[a.Owner]; c != nil {
				col = parseHexColor(c.Color, fallbackCountryFill)
			}
			idx = len(markers)
			index[key] = idx
			markers = append(markers, armyMapMarker{Q: a.Q, R: a.R, Owner: a.Owner, Color: col})
		}
		m := &markers[idx]
		m.Strength += int(a.Strength + 0.5)
		if a.Owner == gui.selectedCountry {
			m.Owner = a.Owner
			m.Color = playerColor
			if m.PlayerArmyID == "" || a.ID == gui.selectedArmyID {
				m.PlayerArmyID = a.ID
			}
		}
		if a.ID == gui.selectedArmyID {
			m.Selected = true
		}
		if a.Moving {
			m.Moving = true
		}
	}
	return markers
}

// mapHexSize подбирает размер гекса так, чтобы карта радиуса radius
// целиком помещалась в область width × height.
func mapHexSize(radius int, width, height float32) float32 {
	if radius < 1 {
		radius = WorldRadiusFallback
	}
	if width <= 0 || height <= 0 {
		width, height = 600, 530
	}
	sx := (float64(width) - 16) / (2 * math.Sqrt(3) * (float64(radius) + 0.5))
	sy := (float64(height) - 16) / (3*float64(radius) + 2)
	return float32(math.Min(sx, sy))
}

const WorldRadiusFallback = 7

// computeMapSize подбирает размер области карты под размер окна:
// карта занимает почти всю свободную левую часть экрана.
func computeMapSize(windowW, windowH float32) (float32, float32) {
	availW := windowW - 470 // боковая панель и отступы
	availH := windowH - 255 // шапка, статус-бар, отступы и легенда
	if availW < 500 {
		availW = 500
	}
	if availH < 420 {
		availH = 420
	}
	h := availH
	w := h * 600 / 530
	if w > availW {
		w = availW
		h = w * 530 / 600
	}
	if w > 980 {
		w = 980
		h = w * 530 / 600
	}
	return float32(math.Floor(float64(w))), float32(math.Floor(float64(h)))
}

// Режимы раскраски карты.
const (
	mapModeCountries  = "Страны"
	mapModeTerrain    = "Рельеф"
	mapModePopulation = "Население"
	mapModeIncome     = "Доход"
)

var mapModes = []string{mapModeCountries, mapModeTerrain, mapModePopulation, mapModeIncome}

func mapLegendForMode(mode string) string {
	switch mode {
	case mapModeTerrain:
		return "Цвет гекса — местность · синий — море"
	case mapModePopulation:
		return "Население гекса: синий — мало · жёлтый — средне · красный — много"
	case mapModeIncome:
		return "Доход с гекса: синий — низкий · жёлтый — средний · красный — высокий"
	default:
		return "Цвет гекса — страна · штриховка — оккупация · фиолетовый — племя · плашка с числом — полк"
	}
}

// heatColor — градиент «синий → жёлтый → красный» для тепловых карт.
func heatColor(t float64) color.NRGBA {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	low := color.NRGBA{R: 0x1b, G: 0x3a, B: 0x5c, A: 0xff}
	mid := color.NRGBA{R: 0xe0, G: 0xa2, B: 0x3a, A: 0xff}
	high := color.NRGBA{R: 0xe0, G: 0x5a, B: 0x5a, A: 0xff}
	a, b, k := low, mid, t/0.5
	if t > 0.5 {
		a, b, k = mid, high, (t-0.5)/0.5
	}
	lerp := func(x, y uint8) uint8 {
		return uint8(float64(x)*(1-k) + float64(y)*k + 0.5)
	}
	return color.NRGBA{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: 0xff}
}

func buildMapRenderData(engine *simulation.Engine, selected *simulation.Tile, width, height float32, zoom, panX, panY float32, mode string) *mapRenderData {
	radius := WorldRadiusFallback
	if engine.World != nil {
		radius = engine.World.Radius
	}
	if zoom <= 0 {
		zoom = 1
	}
	data := &mapRenderData{
		radius:   radius,
		hexSize:  mapHexSize(radius, width, height) * zoom,
		originX:  width/2 + panX,
		originY:  height/2 + panY,
		width:    width,
		height:   height,
		colors:   make(map[[2]int]color.NRGBA),
		occupied: make(map[[2]int]bool),
	}
	if engine.World == nil {
		return data
	}
	seaFill := mixColors(colSurface, terrainFillColor(simulation.TerrainSea), 0.8)
	for _, tile := range engine.World.Tiles {
		terrainColor := terrainFillColor(tile.Terrain)
		occupied := tile.Occupier != "" && tile.Occupier != tile.Owner && tile.Owner != "" && tile.Terrain != simulation.TerrainSea
		if occupied {
			data.occupied[[2]int{tile.Q, tile.R}] = true
		}
		var fill color.NRGBA
		switch mode {
		case mapModeTerrain:
			if tile.Terrain == simulation.TerrainSea {
				fill = seaFill
			} else {
				fill = terrainColor
			}
		case mapModePopulation:
			if tile.Terrain == simulation.TerrainSea {
				fill = seaFill
			} else {
				pop := float64(tile.Population)
				if pop < 100 {
					pop = 100
				}
				t := (math.Log10(pop) - 2.5) / (math.Log10(200000) - 2.5)
				fill = heatColor(t)
			}
		case mapModeIncome:
			if tile.Terrain == simulation.TerrainSea {
				fill = seaFill
			} else {
				value := 0.0
				for key, amount := range tile.Yield {
					value += amount * engine.PriceOf(key)
				}
				t := math.Log10(1+value) / math.Log10(1+220)
				fill = heatColor(t)
			}
		default:
			switch {
			case tile.Owner != "":
				// Оккупированный гекс подкрашивается цветом оккупанта и штрихуется.
				ownerID := tile.Owner
				if occupied {
					ownerID = tile.Occupier
				}
				ownerColor := fallbackCountryFill
				if country, ok := engine.Countries[ownerID]; ok {
					ownerColor = parseHexColor(country.Color, fallbackCountryFill)
				}
				fill = mixColors(ownerColor, terrainColor, 0.25)
			case tile.Tribe != nil:
				base := mixColors(colSurface, terrainColor, 0.5)
				fill = mixColors(base, tribeTint, tribeTintStrength(tile.Tribe.Population))
			case tile.Terrain == simulation.TerrainSea:
				fill = seaFill
			default:
				fill = mixColors(colSurface, terrainColor, 0.5)
			}
		}
		if tile == selected {
			fill = lighten(fill, 0.3)
		}
		data.colors[[2]int{tile.Q, tile.R}] = fill
	}
	return data
}

// renderMapImage рисует все гексы в одно изображение: для каждого пикселя
// вычисляются аксиальные координаты гекса и берётся его цвет.
func renderMapImage(data *mapRenderData) image.Image {
	w, h := int(data.width), int(data.height)
	if w <= 0 || h <= 0 {
		w, h = 600, 530
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	s := float64(data.hexSize)
	ox, oy := float64(data.originX), float64(data.originY)
	sqrt3 := math.Sqrt(3)
	// Вспомогательная функция координат гекса для пикселя (со сдвигом).
	cellAt := func(px, py int, offX, offY float64) (int, int) {
		dx := float64(px) + 0.5 + offX - ox
		dy := float64(py) + 0.5 + offY - oy
		rf := dy / (1.5 * s)
		qf := dx/(sqrt3*s) - rf/2
		return simulation.AxialRound(qf, rf)
	}
	shade := func(v uint8) uint8 { return uint8(float64(v) * 0.64) }

	for py := 0; py < h; py++ {
		row := img.Pix[py*img.Stride : py*img.Stride+w*4]
		for px := 0; px < w; px++ {
			q, r := cellAt(px, py, 0, 0)
			fill, ok := data.colors[[2]int{q, r}]
			if !ok {
				continue
			}
			// Тонкая тёмная сетка по границам гексов: если соседний пиксель
			// справа, снизу или по диагонали относится к другому гексу.
			edge := false
			for _, off := range [][2]float64{{2, 0}, {0, 2}, {1.5, 1.5}} {
				q2, r2 := cellAt(px, py, off[0], off[1])
				if q2 != q || r2 != r {
					edge = true
					break
				}
			}
			switch {
			case edge:
				row[px*4] = shade(fill.R)
				row[px*4+1] = shade(fill.G)
				row[px*4+2] = shade(fill.B)
			case data.occupied[[2]int{q, r}] && ((px+py)/6)%2 == 0:
				// Диагональная штриховка оккупированного гекса.
				row[px*4] = uint8(float64(fill.R) * 0.45)
				row[px*4+1] = uint8(float64(fill.G) * 0.45)
				row[px*4+2] = uint8(float64(fill.B) * 0.45)
			default:
				row[px*4] = fill.R
				row[px*4+1] = fill.G
				row[px*4+2] = fill.B
			}
			row[px*4+3] = 255
		}
	}
	return img
}

func mapTileScreenPos(data *mapRenderData, q, r int) (float32, float32) {
	x := data.originX + data.hexSize*float32(math.Sqrt(3))*(float32(q)+float32(r)/2)
	y := data.originY + data.hexSize*1.5*float32(r)
	return x, y
}

// mapClickArea — прозрачная область карты, ловящая клики и перетаскивание.
type mapClickArea struct {
	*canvas.Rectangle
	onTap     func(pos fyne.Position)
	onDrag    func(dx, dy float32)
	onDragEnd func()
}

func (m *mapClickArea) Tapped(ev *fyne.PointEvent) {
	if m.onTap != nil {
		m.onTap(ev.Position)
	}
}

func (m *mapClickArea) Dragged(ev *fyne.DragEvent) {
	if m.onDrag != nil {
		m.onDrag(ev.Dragged.DX, ev.Dragged.DY)
	}
}

func (m *mapClickArea) DragEnd() {
	if m.onDragEnd != nil {
		m.onDragEnd()
	}
}

// mapTransform возвращает текущий масштаб гекса и центр проекции карты.
func (gui *GUIApp) mapTransform(radius int) (hexSize, originX, originY float32) {
	mapW, mapH := gui.mapDimensions()
	zoom := gui.mapZoom
	if zoom <= 0 {
		zoom = 1
	}
	hexSize = mapHexSize(radius, mapW, mapH) * float32(zoom)
	originX = mapW/2 + gui.mapPanX
	originY = mapH/2 + gui.mapPanY
	return hexSize, originX, originY
}

// zoomMap меняет масштаб карты (delta > 0 — приблизить).
func (gui *GUIApp) zoomMap(delta float64) {
	if gui.mapZoom <= 0 {
		gui.mapZoom = 1
	}
	if delta > 0 {
		gui.mapZoom *= 1.2
	} else {
		gui.mapZoom /= 1.2
	}
	if gui.mapZoom < 0.6 {
		gui.mapZoom = 0.6
	}
	if gui.mapZoom > 2.8 {
		gui.mapZoom = 2.8
	}
	gui.rebuildHexMap()
}

// resetMapView сбрасывает масштаб и сдвиг карты.
func (gui *GUIApp) resetMapView() {
	gui.mapZoom = 1
	gui.mapPanX = 0
	gui.mapPanY = 0
	gui.rebuildHexMap()
}

// onMapDrag сдвигает карту при перетаскивании мышью.
func (gui *GUIApp) onMapDrag(dx, dy float32) {
	if dx == 0 && dy == 0 {
		return
	}
	gui.mapDragMoved = true
	gui.mapPanX += dx
	gui.mapPanY += dy
	mapW, mapH := gui.mapDimensions()
	zoom := float32(gui.mapZoom)
	if zoom < 1 {
		zoom = 1
	}
	limX := mapW * zoom * 0.6
	limY := mapH * zoom * 0.6
	if gui.mapPanX > limX {
		gui.mapPanX = limX
	}
	if gui.mapPanX < -limX {
		gui.mapPanX = -limX
	}
	if gui.mapPanY > limY {
		gui.mapPanY = limY
	}
	if gui.mapPanY < -limY {
		gui.mapPanY = -limY
	}
	gui.rebuildHexMap()
}

func (gui *GUIApp) onMapDragEnd() {
	time.AfterFunc(150*time.Millisecond, func() {
		fyne.Do(func() { gui.mapDragMoved = false })
	})
}

// updateMapLegend обновляет подпись легенды под выбранный режим карты.
func (gui *GUIApp) updateMapLegend() {
	if gui.mapLegendText != nil {
		gui.mapLegendText.Text = mapLegendForMode(gui.mapMode)
		gui.mapLegendText.Refresh()
	}
}

// rebuildHexMap пересобирает карту: один растр на все гексы + обводка
// выбранного гекса + область клика.
func (gui *GUIApp) rebuildHexMap() {
	if gui.hexMapBox == nil {
		return
	}

	mapW, mapH := gui.mapDimensions()
	if gui.mapMode == "" {
		gui.mapMode = mapModeCountries
	}
	if gui.mapZoom <= 0 {
		gui.mapZoom = 1
	}
	gui.mu.RLock()
	engine := gui.game.Engine
	data := buildMapRenderData(engine, gui.selectedTile, mapW, mapH,
		float32(gui.mapZoom), gui.mapPanX, gui.mapPanY, gui.mapMode)
	gui.mapSig = worldSignature(engine)
	var sel *simulation.Tile
	if gui.selectedTile != nil {
		sel = gui.selectedTile
	}
	selPop := 0
	if sel != nil {
		selPop = sel.Population
	}
	markers := gui.collectArmyMarkers(engine)
	gui.mapMarkers = markers
	var selPath []simulation.TileCoord
	hasSelArmy := false
	selArmyQ, selArmyR := 0, 0
	if gui.selectedArmyID != "" {
		if a := engine.LookupArmy(gui.selectedArmyID); a != nil && a.Owner == gui.selectedCountry && a.Strength >= 1 {
			hasSelArmy = true
			selArmyQ, selArmyR = a.Q, a.R
			if len(a.Path) > 0 {
				selPath = append([]simulation.TileCoord(nil), a.Path...)
			}
		}
	}
	gui.mu.RUnlock()

	objects := make([]fyne.CanvasObject, 0, 10)

	raster := canvas.NewRaster(func(w, h int) image.Image { return renderMapImage(data) })
	raster.Resize(fyne.NewSize(mapW, mapH))
	objects = append(objects, raster)

	// Погодные пятна (дождь и засуха) — двигаются в updateWeatherOverlay.
	gui.weatherRain = canvas.NewCircle(color.NRGBA{R: 0x46, G: 0x9c, B: 0xff, A: 64})
	gui.weatherRain.StrokeColor = color.NRGBA{R: 0x7a, G: 0xc4, B: 0xff, A: 210}
	gui.weatherRain.StrokeWidth = 2
	gui.weatherDrought = canvas.NewCircle(color.NRGBA{R: 0xff, G: 0x8f, B: 0x3a, A: 58})
	gui.weatherDrought.StrokeColor = color.NRGBA{R: 0xff, G: 0xb0, B: 0x6a, A: 210}
	gui.weatherDrought.StrokeWidth = 2
	objects = append(objects, gui.weatherRain, gui.weatherDrought)

	if sel != nil {
		x, y := mapTileScreenPos(data, sel.Q, sel.R)
		objects = append(objects, hexLines(x, y, data.hexSize, 2.5, selectedStrokeColor)...)
		if selPop > 0 {
			fill := data.colors[[2]int{sel.Q, sel.R}]
			txt := newText(formatCompact(selPop), float32(math.Max(9, float64(data.hexSize)*0.55)), contrastTextColor(fill), true)
			txt.Alignment = fyne.TextAlignCenter
			hexW := data.hexSize * float32(math.Sqrt(3))
			txt.Resize(fyne.NewSize(hexW, 12))
			txt.Move(fyne.NewPos(x-hexW/2, y-6))
			objects = append(objects, txt)
		}
	}

	click := &mapClickArea{
		Rectangle: canvas.NewRectangle(color.NRGBA{R: 0, G: 0, B: 0, A: 1}),
		onTap:     gui.onMapTap,
		onDrag:    gui.onMapDrag,
		onDragEnd: gui.onMapDragEnd,
	}
	click.Resize(fyne.NewSize(mapW, mapH))
	click.Move(fyne.NewPos(0, 0))
	objects = append(objects, click)

	// Выбранный полк: золотой контур гекса и пунктир маршрута по будущим шагам.
	if hasSelArmy {
		x, y := mapTileScreenPos(data, selArmyQ, selArmyR)
		objects = append(objects, hexLines(x, y, data.hexSize*0.96, 2.6, colAccent)...)
		for _, step := range selPath {
			sx, sy := mapTileScreenPos(data, step.Q, step.R)
			objects = append(objects, hexLines(sx, sy, data.hexSize*0.8, 1.8, colAccent)...)
		}
	}

	// Маркеры полков: плашка цвета страны с численностью. Клики по ним
	// обрабатывает onMapTap (сами плашки не перехватывают нажатия).
	mw, mh := armyMarkerSize(data.hexSize)
	fontSize := float32(mh * 0.66)
	if fontSize < 9 {
		fontSize = 9
	}
	if fontSize > 13 {
		fontSize = 13
	}
	for _, m := range markers {
		x, y := mapTileScreenPos(data, m.Q, m.R)
		y += data.hexSize * 0.34
		rect := canvas.NewRectangle(m.Color)
		rect.CornerRadius = mh / 2
		rect.StrokeColor = color.NRGBA{R: 0x0f, G: 0x14, B: 0x1c, A: 0xff}
		rect.StrokeWidth = 1.5
		if m.Selected {
			rect.StrokeColor = colAccent
			rect.StrokeWidth = 2.6
		}
		rect.Resize(fyne.NewSize(mw, mh))
		rect.Move(fyne.NewPos(x-mw/2, y-mh/2))
		txt := newText(formatCompact(m.Strength), fontSize, contrastTextColor(m.Color), true)
		txt.Alignment = fyne.TextAlignCenter
		txt.Resize(fyne.NewSize(mw, mh))
		txt.Move(fyne.NewPos(x-mw/2, y-mh/2+(mh-fontSize)*0.38))
		objects = append(objects, rect, txt)
	}

	gui.hexMapBox.Resize(fyne.NewSize(mapW, mapH))
	gui.hexMapBox.Objects = objects
	gui.hexMapBox.Refresh()
	gui.updateWeatherOverlay()
	if gui.mapZoomLabel != nil {
		gui.mapZoomLabel.Text = formatMapZoom(gui.mapZoom)
		gui.mapZoomLabel.Refresh()
	}
	gui.updateMapLegend()
}

func formatMapZoom(zoom float64) string {
	if zoom <= 0 {
		zoom = 1
	}
	return strconv.Itoa(int(zoom*100+0.5)) + "%"
}

// mapDimensions — размер области карты (по умолчанию 600×530).
func (gui *GUIApp) mapDimensions() (float32, float32) {
	if gui.mapW <= 0 || gui.mapH <= 0 {
		return 600, 530
	}
	return gui.mapW, gui.mapH
}

// updateWeatherOverlay двигает полупрозрачные круги дождя и засухи по карте.
func (gui *GUIApp) updateWeatherOverlay() {
	if gui.weatherRain == nil || gui.weatherDrought == nil || gui.hexMapBox == nil {
		return
	}
	gui.mu.RLock()
	engine := gui.game.Engine
	if engine == nil || engine.World == nil {
		gui.mu.RUnlock()
		return
	}
	radius := engine.World.Radius
	cells := engine.WeatherCells()
	gui.mu.RUnlock()

	mapW, mapH := gui.mapDimensions()
	hexSize, originX, originY := gui.mapTransform(radius)
	// Радиус пятна — один гекс и соседи: диаметр около пяти гексов.
	size := hexSize * 5.0
	data := &mapRenderData{radius: radius, hexSize: hexSize, originX: originX, originY: originY, width: mapW, height: mapH}
	place := func(circle *canvas.Circle, kind string) {
		for _, cell := range cells {
			if cell.Kind != kind {
				continue
			}
			x, y := mapTileScreenPos(data, cell.Q, cell.R)
			circle.Resize(fyne.NewSize(size, size))
			circle.Move(fyne.NewPos(x-size/2, y-size/2))
			circle.Refresh()
		}
	}
	place(gui.weatherRain, "rain")
	place(gui.weatherDrought, "drought")
}

// onMapTap переводит точку клика в аксиальные координаты гекса и выбирает его.
func (gui *GUIApp) onMapTap(pos fyne.Position) {
	if gui.mapDragMoved {
		return
	}
	gui.mu.RLock()
	engine := gui.game.Engine
	radius := WorldRadiusFallback
	if engine.World != nil {
		radius = engine.World.Radius
	}
	gui.mu.RUnlock()

	hexSize, originX, originY := gui.mapTransform(radius)
	s := float64(hexSize)
	dx := float64(pos.X) - float64(originX)
	dy := float64(pos.Y) - float64(originY)
	rf := dy / (1.5 * s)
	qf := dx/(math.Sqrt(3)*s) - rf/2
	q, r := simulation.AxialRound(qf, rf)

	// Попадание в маркер полка: свой маркер выбирает полк, повторный клик по
	// выбранному — снимает выбор; маркер врага при выбранном полке — приказ идти туда.
	data := &mapRenderData{radius: radius, hexSize: hexSize, originX: originX, originY: originY}
	mw, mh := armyMarkerSize(hexSize)
	for _, m := range gui.mapMarkers {
		mx, my := mapTileScreenPos(data, m.Q, m.R)
		my += hexSize * 0.34
		if pos.X < mx-mw/2 || pos.X > mx+mw/2 || pos.Y < my-mh/2 || pos.Y > my+mh/2 {
			continue
		}
		if m.Selected {
			gui.clearArmySelection("Выбор полка снят")
			return
		}
		if m.PlayerArmyID != "" && m.PlayerArmyID != gui.selectedArmyID {
			gui.selectArmy(m.PlayerArmyID)
			return
		}
		if gui.selectedArmyID == "" {
			break // маркер врага без выбранного полка — просто открываем гекс
		}
		break // маркер врага при выбранном полке — приказ идти на гекс
	}

	gui.mu.RLock()
	tile := engine.World.TileAt(q, r)
	gui.mu.RUnlock()
	if tile == nil {
		return
	}
	if gui.selectedArmyID != "" {
		gui.orderSelectedArmy(q, r)
		return
	}

	gui.selectedTile = tile
	gui.hexFeedback = ""
	gui.updateHexInfo()
	gui.rebuildHexMap()
}

// worldSignature — быстрый отпечаток владения и населения гексов:
// если он изменился (ИИ присоединил племя, прошла война), карту перерисовываем.
func worldSignature(engine *simulation.Engine) uint64 {
	if engine == nil || engine.World == nil {
		return 0
	}
	const (
		offset64 = 1469598103934665603
		prime64  = 1099511628211
	)
	h := uint64(offset64)
	for _, tile := range engine.World.Tiles {
		for i := 0; i < len(tile.Owner); i++ {
			h ^= uint64(tile.Owner[i])
			h *= prime64
		}
		h ^= uint64(tile.Population)
		h *= prime64
		if tile.Tribe != nil {
			h ^= uint64(tile.Tribe.Population)
			h *= prime64
		}
		h ^= uint64(len(tile.Buildings))
		h *= prime64
		if tile.Road {
			h ^= 0x9e3779b97f4a7c15
			h *= prime64
		}
		h ^= uint64(tile.City)
		h *= prime64
		for i := 0; i < len(tile.Occupier); i++ {
			h ^= uint64(tile.Occupier[i])
			h *= prime64
		}
		h ^= uint64(tile.Occupation)<<8 | uint64(tile.OccupationNeed)
		h *= prime64
	}
	for _, a := range engine.Armies {
		if a == nil {
			continue
		}
		for i := 0; i < len(a.ID); i++ {
			h ^= uint64(a.ID[i])
			h *= prime64
		}
		for i := 0; i < len(a.Owner); i++ {
			h ^= uint64(a.Owner[i])
			h *= prime64
		}
		h ^= uint64(a.Q) + 131*uint64(a.R) + 65537*uint64(a.Strength+0.5)
		h *= prime64
		h ^= uint64(a.Morale + 0.5)
		h *= prime64
		if a.Moving {
			h ^= 0x517cc1b727220a95
			h *= prime64
		}
		h ^= uint64(len(a.Path))<<4 | uint64(a.MoveDaysLeft)
		h *= prime64
	}
	return h
}
