package gui

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/CherePapa/EcoSim/internal/gamedata"
)

// ---------- Состояния и стили узлов древа ----------

type treeNodeState int

const (
	nodeLocked treeNodeState = iota
	nodeAvailable
	nodeCurrent
	nodeLearned
)

type treeNodeRef struct {
	rect  *canvas.Rectangle
	state treeNodeState
	dim   bool
}

type treeEdge struct {
	from, to string
	line     *canvas.Line
	base     color.Color
	width    float32
}

// treeBuild — результат сборки одного древа: контейнер, размеры и ссылки на узлы.
type treeBuild struct {
	content       *fyne.Container
	width, height float32
	refs          map[string]*treeNodeRef
	edges         []treeEdge
	positions     map[string]fyne.Position
	fontSize      float32
	count         int
	matches       int
	scrollHintY   float32
}

// treeTapArea — прозрачная область узла, ловящая клики.
type treeTapArea struct {
	*canvas.Rectangle
	onTap func()
}

func (t *treeTapArea) Tapped(*fyne.PointEvent) {
	if t.onTap != nil {
		t.onTap()
	}
}

type nodeStyleDef struct {
	fill, stroke, text color.NRGBA
	strokeW            float32
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: a}
}

func nodeStyle(state treeNodeState, selected, dim bool) nodeStyleDef {
	var style nodeStyleDef
	switch state {
	case nodeLearned:
		style = nodeStyleDef{
			fill:    color.NRGBA{R: 0x17, G: 0x3d, B: 0x39, A: 0xff},
			stroke:  color.NRGBA{R: 0x3f, G: 0xb6, B: 0xa8, A: 0xff},
			text:    color.NRGBA{R: 0xdc, G: 0xf5, B: 0xf0, A: 0xff},
			strokeW: 1.4,
		}
	case nodeCurrent:
		style = nodeStyleDef{
			fill:    color.NRGBA{R: 0x2b, G: 0x2d, B: 0x22, A: 0xff},
			stroke:  colAccent,
			text:    colAccent,
			strokeW: 2.2,
		}
	case nodeAvailable:
		style = nodeStyleDef{
			fill:    color.NRGBA{R: 0x23, G: 0x39, B: 0x4c, A: 0xff},
			stroke:  color.NRGBA{R: 0x58, G: 0xc9, B: 0xbb, A: 0xff},
			text:    colText,
			strokeW: 1.6,
		}
	default:
		style = nodeStyleDef{
			fill:    color.NRGBA{R: 0x17, G: 0x1f, B: 0x2b, A: 0xff},
			stroke:  color.NRGBA{R: 0x2b, G: 0x39, B: 0x4a, A: 0xff},
			text:    color.NRGBA{R: 0x8a, G: 0x99, B: 0xab, A: 0xff},
			strokeW: 1.0,
		}
	}
	if selected {
		style.stroke = colAccent
		style.strokeW = 2.6
	}
	if dim {
		style.fill = withAlpha(style.fill, 60)
		style.stroke = withAlpha(style.stroke, 50)
		style.text = withAlpha(style.text, 65)
	}
	return style
}

func (b *treeBuild) addNode(id string, x, y, w, h float32, title string, state treeNodeState, selected, dim bool, onSelect func(string)) {
	style := nodeStyle(state, selected, dim)
	rect := canvas.NewRectangle(style.fill)
	rect.CornerRadius = 6
	rect.StrokeColor = style.stroke
	rect.StrokeWidth = style.strokeW
	rect.Resize(fyne.NewSize(w, h))
	rect.Move(fyne.NewPos(x, y))

	fontSize := b.fontSize
	if fontSize == 0 {
		fontSize = 10.5
	}
	txt := canvas.NewText(title, style.text)
	txt.TextSize = fontSize
	txt.TextStyle = fyne.TextStyle{Bold: state != nodeLocked || selected}
	txt.Alignment = fyne.TextAlignCenter
	txt.Resize(fyne.NewSize(w-6, fontSize+3))
	txt.Move(fyne.NewPos(x+3, y+(h-(fontSize+3))/2))

	tap := &treeTapArea{
		Rectangle: canvas.NewRectangle(color.NRGBA{R: 0, G: 0, B: 0, A: 1}),
		onTap: func() {
			if onSelect != nil {
				onSelect(id)
			}
		},
	}
	tap.Resize(fyne.NewSize(w, h))
	tap.Move(fyne.NewPos(x, y))

	b.content.Add(rect)
	b.content.Add(txt)
	b.content.Add(tap)
	b.refs[id] = &treeNodeRef{rect: rect, state: state, dim: dim}
	if b.positions == nil {
		b.positions = make(map[string]fyne.Position)
	}
	b.positions[id] = fyne.NewPos(x, y)
}

// setSelected перекрашивает старый и новый выбранный узел и подсвечивает
// путь предпосылок к выбранному узлу.
func (b *treeBuild) setSelected(oldID, newID string) {
	recolor := func(id string, selected bool) {
		ref := b.refs[id]
		if ref == nil || ref.rect == nil {
			return
		}
		style := nodeStyle(ref.state, selected, ref.dim)
		ref.rect.StrokeColor = style.stroke
		ref.rect.StrokeWidth = style.strokeW
		ref.rect.Refresh()
	}
	if oldID != "" && oldID != newID {
		recolor(oldID, false)
	}
	if newID != "" {
		recolor(newID, true)
	}

	// Все рёбра-предки выбранного узла.
	inPath := make(map[[2]string]bool)
	visited := make(map[string]bool)
	var walk func(id string)
	walk = func(id string) {
		if id == "" || visited[id] {
			return
		}
		visited[id] = true
		for _, e := range b.edges {
			if e.to != id {
				continue
			}
			key := [2]string{e.from, e.to}
			if inPath[key] {
				continue
			}
			inPath[key] = true
			walk(e.from)
		}
	}
	walk(newID)

	highlight := color.NRGBA{R: 0xe8, G: 0xb2, B: 0x4a, A: 235}
	for i := range b.edges {
		e := &b.edges[i]
		if inPath[[2]string{e.from, e.to}] {
			e.line.StrokeColor = highlight
			e.line.StrokeWidth = 2.6
		} else {
			e.line.StrokeColor = e.base
			e.line.StrokeWidth = e.width
		}
		e.line.Refresh()
	}
}

func (b *treeBuild) addEdge(from, to string, x1, y1, x2, y2 float32, col color.Color, width float32) {
	line := canvas.NewLine(col)
	line.StrokeWidth = width
	line.Position1 = fyne.NewPos(x1, y1)
	line.Position2 = fyne.NewPos(x2, y2)
	b.content.Add(line)
	b.edges = append(b.edges, treeEdge{from: from, to: to, line: line, base: col, width: width})
}

func (b *treeBuild) addBand(x, y, w, h float32, fill color.Color) {
	rect := canvas.NewRectangle(fill)
	rect.Resize(fyne.NewSize(w, h))
	rect.Move(fyne.NewPos(x, y))
	b.content.Add(rect)
}

func (b *treeBuild) addLabel(text string, x, y, w float32, col color.Color, size float32, bold bool, align fyne.TextAlign) {
	txt := canvas.NewText(text, col)
	txt.TextSize = size
	txt.TextStyle = fyne.TextStyle{Bold: bold}
	txt.Alignment = align
	txt.Resize(fyne.NewSize(w, size+4))
	txt.Move(fyne.NewPos(x, y))
	b.content.Add(txt)
}

func edgeColor(targetState treeNodeState, dim bool) color.NRGBA {
	var col color.NRGBA
	switch targetState {
	case nodeLearned:
		col = color.NRGBA{R: 0x3f, G: 0xb6, B: 0xa8, A: 150}
	case nodeCurrent, nodeAvailable:
		col = color.NRGBA{R: 0x58, G: 0xc9, B: 0xbb, A: 110}
	default:
		col = color.NRGBA{R: 0x2b, G: 0x39, B: 0x4a, A: 255}
	}
	if dim {
		col = withAlpha(col, 35)
	}
	return col
}

func matchesQuery(query, text string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(text), query)
}

// ---------- Основное древо технологий ----------

var techBranches = []struct {
	ID    string
	Title string
}{
	{"farming", "Огород и лопата"},
	{"cattle", "Овцеводство и сыр"},
	{"forestry", "Лесоповал и опилки"},
	{"mining", "Рудник и кайло"},
	{"metallurgy", "Кузница и домна"},
	{"tools", "Инструменты и шестерёнки"},
	{"textile", "Пряжа и ткани"},
	{"trade", "Торговля и базар"},
	{"science", "Наука и любопытство"},
	{"military", "Военное ремесло"},
	{"construction", "Стройка и срубы"},
	{"medicine", "Лекари и пиявки"},
	{"energy", "Топка и электричество"},
	{"navigation", "Корабли и паруса"},
	{"state", "Государство и чиновники"},
}

var techEraSpans = []struct {
	From, To int
	Title    string
}{
	{0, 2, "КАМЕННЫЙ ВЕК"},
	{3, 5, "БРОНЗА"},
	{6, 8, "АНТИЧНОСТЬ"},
	{9, 10, "СРЕДНЕВЕКОВЬЕ"},
	{11, 12, "РАННЕЕ НОВОЕ ВРЕМЯ"},
	{13, 14, "ИНДУСТРИЯ"},
}

func parseBranchTech(id string) (branch string, tier int, ok bool) {
	if !strings.HasPrefix(id, "b_") {
		return "", 0, false
	}
	rest := id[2:]
	idx := strings.LastIndex(rest, "_")
	if idx <= 0 || idx+1 >= len(rest) {
		return "", 0, false
	}
	branch = rest[:idx]
	n, err := strconv.Atoi(rest[idx+1:])
	if err != nil || n < 1 {
		return "", 0, false
	}
	return branch, n, true
}

type treeBox struct {
	x, y, w, h float32
	state      treeNodeState
	title      string
}

// techTreeMetrics — размеры древа для обычного и компактного вида.
type techTreeMetrics struct {
	left, nodeW, nodeH, stepX, stepY float32
	anchorW, anchorH, anchorStepY    float32
	titleFont, nodeFont, branchFont  float32
	trunc                            int
}

func techMetrics(compact bool) techTreeMetrics {
	if compact {
		return techTreeMetrics{
			left: 116, nodeW: 96, nodeH: 27, stepX: 104, stepY: 35,
			anchorW: 102, anchorH: 25, anchorStepY: 31,
			titleFont: 9.5, nodeFont: 8.5, branchFont: 10, trunc: 13,
		}
	}
	return techTreeMetrics{
		left: 150, nodeW: 112, nodeH: 34, stepX: 126, stepY: 46,
		anchorW: 120, anchorH: 32, anchorStepY: 40,
		titleFont: 10.5, nodeFont: 10.5, branchFont: 11.5, trunc: 17,
	}
}

func buildTechTree(state techViewState, selected, query, branchFilter string, compact bool, onSelect func(string)) treeBuild {
	m := techMetrics(compact)
	b := treeBuild{
		content:   container.NewWithoutLayout(),
		refs:      make(map[string]*treeNodeRef),
		positions: make(map[string]fyne.Position),
		fontSize:  m.nodeFont,
	}
	q := strings.ToLower(strings.TrimSpace(query))

	techByID := make(map[string]gamedata.Tech, len(state.techOrder))
	for _, tech := range state.techOrder {
		techByID[tech.ID] = tech
	}
	stateFor := func(tech gamedata.Tech) treeNodeState {
		switch {
		case state.techs[tech.ID]:
			return nodeLearned
		case state.current == tech.ID:
			return nodeCurrent
		case state.available[tech.ID]:
			return nodeAvailable
		default:
			return nodeLocked
		}
	}

	// Разбираем технологии на опорные вехи и ветки.
	var anchors []gamedata.Tech
	anchorSet := make(map[string]bool)
	branchByTier := make(map[string]map[int]gamedata.Tech)
	for _, tech := range state.techOrder {
		if strings.HasPrefix(tech.ID, "mut_") {
			continue
		}
		if branch, tier, ok := parseBranchTech(tech.ID); ok {
			if branchByTier[branch] == nil {
				branchByTier[branch] = make(map[int]gamedata.Tech)
			}
			branchByTier[branch][tier] = tech
			continue
		}
		anchors = append(anchors, tech)
		anchorSet[tech.ID] = true
	}

	// Глубина опорных вех (длина цепочки предпосылок).
	depths := make(map[string]int)
	var depth func(id string) int
	depth = func(id string) int {
		if d, ok := depths[id]; ok {
			return d
		}
		d := 0
		if tech, ok := techByID[id]; ok {
			for _, req := range tech.Requires {
				if anchorSet[req] && req != id {
					if cand := depth(req) + 1; cand > d {
						d = cand
					}
				}
			}
		}
		depths[id] = d
		return d
	}
	maxDepth := 0
	for _, tech := range anchors {
		if d := depth(tech.ID); d > maxDepth {
			maxDepth = d
		}
	}
	byDepth := make(map[int][]gamedata.Tech)
	for _, tech := range anchors {
		d := depths[tech.ID]
		byDepth[d] = append(byDepth[d], tech)
	}
	anchorRows := 1
	for _, list := range byDepth {
		if len(list) > anchorRows {
			anchorRows = len(list)
		}
	}

	const anchorTop = float32(34)
	const anchorHeaderH = float32(16)
	anchorBottom := anchorTop + anchorHeaderH + float32(anchorRows)*m.anchorStepY
	branchStartY := anchorBottom + 10
	totalHeight := branchStartY + float32(len(techBranches))*m.stepY + 18
	totalWidth := m.left + 15*m.stepX + 14
	if totalWidth < m.left+float32(maxDepth+1)*m.stepX+m.anchorW+14 {
		totalWidth = m.left + float32(maxDepth+1)*m.stepX + m.anchorW + 14
	}

	// Фильтр по ветке.
	branchFilter = strings.TrimSpace(branchFilter)
	branchActive := branchFilter != "" && branchFilter != "Все ветки"
	selectedBranchRow := -1
	if branchActive {
		for i, br := range techBranches {
			if br.Title == branchFilter {
				selectedBranchRow = i
				break
			}
		}
		branchActive = selectedBranchRow >= 0
	}
	if branchActive {
		b.scrollHintY = branchStartY + float32(selectedBranchRow)*m.stepY - 30
		if b.scrollHintY < 0 {
			b.scrollHintY = 0
		}
	}

	// Фон эпох и заголовки.
	for i, span := range techEraSpans {
		fill := color.NRGBA{R: 0x15, G: 0x1d, B: 0x29, A: 0xff}
		if i%2 == 1 {
			fill = color.NRGBA{R: 0x12, G: 0x19, B: 0x23, A: 0xff}
		}
		x0 := m.left + float32(span.From)*m.stepX - 6
		x1 := m.left + float32(span.To)*m.stepX + m.nodeW + 6
		b.addBand(x0, 0, x1-x0, totalHeight, fill)
		b.addLabel(span.Title, x0, 7, x1-x0, colMuted, 10, true, fyne.TextAlignCenter)
	}

	// Позиции узлов.
	boxes := make(map[string]treeBox)
	inBranch := make(map[string]bool)
	for d := 0; d <= maxDepth; d++ {
		for row, tech := range byDepth[d] {
			x := m.left + float32(d)*m.stepX - (m.anchorW-m.nodeW)/2
			y := anchorTop + anchorHeaderH + float32(row)*m.anchorStepY
			st := stateFor(tech)
			boxes[tech.ID] = treeBox{
				x: x, y: y, w: m.anchorW, h: m.anchorH, state: st,
				title: truncateText(tech.Name, m.trunc+1),
			}
		}
	}
	for i, br := range techBranches {
		for tier := 1; tier <= 15; tier++ {
			tech, ok := branchByTier[br.ID][tier]
			if !ok {
				continue
			}
			x := m.left + float32(tier-1)*m.stepX
			y := branchStartY + float32(i)*m.stepY
			st := stateFor(tech)
			boxes[tech.ID] = treeBox{
				x: x, y: y, w: m.nodeW, h: m.nodeH, state: st,
				title: truncateText(tech.Name, m.trunc),
			}
			if branchActive && i == selectedBranchRow {
				inBranch[tech.ID] = true
			}
		}
	}
	b.count = len(boxes)

	// Подсчёт совпадений поиска и приглушение.
	match := make(map[string]bool, len(boxes))
	nodeDim := make(map[string]bool, len(boxes))
	for id := range boxes {
		tech := techByID[id]
		ok := q == "" || matchesQuery(q, tech.Name+" "+tech.Description)
		match[id] = ok
		dim := (q != "" && !ok) || (branchActive && !inBranch[id])
		nodeDim[id] = dim
		if !dim && (q != "" || branchActive) {
			b.matches++
		}
	}
	if q == "" && !branchActive {
		b.matches = b.count
	}

	// Заголовок секции опорных вех и подписи веток.
	b.addLabel("ОПОРНЫЕ ВЕХИ", 8, anchorTop+2, m.left-12, colPrimary, 10, true, fyne.TextAlignLeading)
	for i, br := range techBranches {
		y := branchStartY + float32(i)*m.stepY
		col := colText
		if branchActive && i != selectedBranchRow {
			col = withAlpha(colMuted, 120)
		}
		b.addLabel(br.Title, 8, y+(m.nodeH-14)/2, m.left-12, col, m.branchFont, true, fyne.TextAlignLeading)
	}

	// Рёбра (позади узлов).
	type edgeKey struct{ from, to string }
	drawn := make(map[edgeKey]bool)
	for _, tech := range state.techOrder {
		dst, ok := boxes[tech.ID]
		if !ok {
			continue
		}
		for _, req := range tech.Requires {
			src, ok := boxes[req]
			if !ok {
				continue
			}
			key := edgeKey{req, tech.ID}
			if drawn[key] {
				continue
			}
			drawn[key] = true
			dim := nodeDim[req] || nodeDim[tech.ID]
			width := float32(1.4)
			if src.y == dst.y {
				width = 1.8
			}
			b.addEdge(req, tech.ID, src.x+src.w, src.y+src.h/2, dst.x, dst.y+dst.h/2, edgeColor(dst.state, dim), width)
		}
	}

	// Узлы: сначала опорные вехи, затем ветки.
	for _, tech := range anchors {
		box := boxes[tech.ID]
		b.addNode(tech.ID, box.x, box.y, box.w, box.h, box.title, box.state, tech.ID == selected, nodeDim[tech.ID], onSelect)
	}
	for _, br := range techBranches {
		for tier := 1; tier <= 15; tier++ {
			tech, ok := branchByTier[br.ID][tier]
			if !ok {
				continue
			}
			box := boxes[tech.ID]
			b.addNode(tech.ID, box.x, box.y, box.w, box.h, box.title, box.state, tech.ID == selected, nodeDim[tech.ID], onSelect)
		}
	}

	b.width = totalWidth
	b.height = totalHeight
	return b
}

// ---------- Древо мутаций ----------

func buildMutationTree(state techViewState, selected, query string, onSelect func(string)) treeBuild {
	b := treeBuild{
		content:   container.NewWithoutLayout(),
		refs:      make(map[string]*treeNodeRef),
		positions: make(map[string]fyne.Position),
	}
	q := strings.ToLower(strings.TrimSpace(query))
	const (
		mutX      = float32(10)
		mutW      = float32(205)
		mutH      = float32(34)
		stageX0   = float32(238)
		stageStep = float32(130)
		stageW    = float32(116)
		rowH      = float32(42)
		top       = float32(48)
	)
	rows := len(state.mutOrder)
	totalWidth := stageX0 + 3*stageStep + 12
	totalHeight := top + float32(rows)*rowH + 16
	if totalHeight < 260 {
		totalHeight = 260
	}

	b.addBand(0, 0, totalWidth, top-4, color.NRGBA{R: 0x15, G: 0x1d, B: 0x29, A: 0xff})
	b.addLabel("МУТАЦИЯ", mutX+4, 16, mutW, colPrimary, 10, true, fyne.TextAlignLeading)
	for s := 0; s < 3; s++ {
		b.addLabel("СТУПЕНЬ "+[]string{"I", "II", "III"}[s], stageX0+float32(s)*stageStep, 16, stageW, colPrimary, 10, true, fyne.TextAlignCenter)
	}

	type mutRow struct {
		id       string
		y        float32
		mutState treeNodeState
		mutMatch bool
		title    string
		stages   []string
		stageBox []treeBox
		stageHit []bool
	}
	mutRows := make([]mutRow, 0, rows)
	matchCount := 0
	total := 0
	techByID := make(map[string]gamedata.Tech, len(state.techOrder))
	for _, tech := range state.techOrder {
		techByID[tech.ID] = tech
	}

	for i, m := range state.mutOrder {
		y := top + float32(i)*rowH
		row := mutRow{id: m.ID, y: y, title: truncateText(m.Name, 29)}
		switch {
		case state.mutations[m.ID]:
			row.mutState = nodeLearned
		case m.Chance <= 0:
			row.mutState = nodeLocked
		case state.mutReady[m.ID]:
			row.mutState = nodeAvailable
		default:
			row.mutState = nodeLocked
		}
		row.mutMatch = matchesQuery(q, m.Name+" "+m.Description)
		total++
		if row.mutMatch {
			matchCount++
		}
		for s := 1; s <= 3; s++ {
			id := "mut_" + m.ID + "_" + strconv.Itoa(s)
			tech, ok := techByID[id]
			if !ok {
				row.stages = append(row.stages, "")
				continue
			}
			total++
			text := tech.Name
			if idx := strings.Index(text, ": "); idx >= 0 {
				text = text[idx+2:]
			}
			st := nodeLocked
			switch {
			case state.techs[id]:
				st = nodeLearned
			case state.current == id:
				st = nodeCurrent
			case state.available[id]:
				st = nodeAvailable
			}
			row.stages = append(row.stages, id)
			row.stageBox = append(row.stageBox, treeBox{
				x: stageX0 + float32(s-1)*stageStep, y: y, w: stageW, h: mutH,
				state: st, title: truncateText(text, 17),
			})
			hit := matchesQuery(q, tech.Name+" "+tech.Description)
			row.stageHit = append(row.stageHit, hit)
			if hit {
				matchCount++
			}
		}
		mutRows = append(mutRows, row)
	}
	b.count = total
	b.matches = matchCount
	if q == "" {
		b.matches = total
	}

	// Рёбра: мутация → ступень I → II → III.
	for _, row := range mutRows {
		dimMut := q != "" && !row.mutMatch
		prevX := mutX + mutW
		prevY := row.y + mutH/2
		prevID := row.id
		for idx, box := range row.stageBox {
			stageDim := dimMut
			if len(row.stageHit) > idx {
				stageDim = q != "" && !row.stageHit[idx] && !row.mutMatch
			}
			b.addEdge(prevID, row.stages[idx], prevX, prevY, box.x, box.y+box.h/2, edgeColor(box.state, stageDim), 1.7)
			prevX = box.x + box.w
			prevY = box.y + box.h/2
			prevID = row.stages[idx]
		}
	}

	// Узлы мутаций и их ступеней.
	for _, row := range mutRows {
		dim := q != "" && !row.mutMatch
		b.addNode(row.id, mutX, row.y, mutW, mutH, row.title, row.mutState, row.id == selected, dim, onSelect)
		for idx, box := range row.stageBox {
			id := row.stages[idx]
			dimStage := dim
			if len(row.stageHit) > idx {
				dimStage = q != "" && !row.stageHit[idx] && !row.mutMatch
			}
			b.addNode(id, box.x, box.y, box.w, box.h, box.title, box.state, id == selected, dimStage, onSelect)
		}
		if len(row.stageBox) == 0 {
			b.addLabel("гибрид · технологий нет", stageX0+2, row.y+9, 200, colMuted, 11, false, fyne.TextAlignLeading)
		}
	}

	b.width = totalWidth
	b.height = totalHeight
	return b
}

// ---------- Легенда древа ----------

func techLegendItem(fill, stroke color.Color, label string) fyne.CanvasObject {
	swatch := canvas.NewRectangle(fill)
	swatch.CornerRadius = 3
	swatch.StrokeColor = stroke
	swatch.StrokeWidth = 1.2
	return container.NewHBox(
		container.NewCenter(container.NewGridWrap(fyne.NewSize(13, 13), swatch)),
		newText(label, 11, colMuted, false),
	)
}

func techLegendRow() fyne.CanvasObject {
	learned := nodeStyle(nodeLearned, false, false)
	available := nodeStyle(nodeAvailable, false, false)
	current := nodeStyle(nodeCurrent, false, false)
	locked := nodeStyle(nodeLocked, false, false)
	return container.NewHBox(
		techLegendItem(learned.fill, learned.stroke, "Изучено"),
		gapW(10),
		techLegendItem(available.fill, available.stroke, "Доступно"),
		gapW(10),
		techLegendItem(current.fill, current.stroke, "Исследуется"),
		gapW(10),
		techLegendItem(locked.fill, locked.stroke, "Закрыто"),
		gapW(12),
		newText("Клик — подробности и путь предпосылок · колесо — прокрутка", 11, colMuted, false),
	)
}
