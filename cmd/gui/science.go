package gui

import (
	"fmt"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/CherePapa/EcoSim/internal/gamedata"
	"github.com/CherePapa/EcoSim/internal/simulation"
)

// scienceDialogLayout раскладывает окно науки: сверху панель управления,
// под ней древо на всю ширину и панель подробностей поверх правого края.
type scienceDialogLayout struct{}

const scienceDetailsWidth = float32(368)

func (scienceDialogLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 3 {
		return
	}
	top, tree, details := objects[0], objects[1], objects[2]
	topH := top.MinSize().Height
	if topH > size.Height {
		topH = size.Height
	}
	top.Resize(fyne.NewSize(size.Width, topH))
	top.Move(fyne.NewPos(0, 0))
	bodyH := size.Height - topH
	if bodyH < 0 {
		bodyH = 0
	}
	tree.Resize(fyne.NewSize(size.Width, bodyH))
	tree.Move(fyne.NewPos(0, topH))
	details.Resize(fyne.NewSize(scienceDetailsWidth, bodyH))
	details.Move(fyne.NewPos(size.Width-scienceDetailsWidth, topH))
}

func (scienceDialogLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(880, 520)
}

const (
	scienceModeTechTree     = "Древо технологий"
	scienceModeMutationTree = "Древо мутаций"
)

// showScienceDialog открывает окно «Наука и мутации» с настоящим древом:
// слева — граф технологий или мутаций, справа — карточка выбранного узла.
func (gui *GUIApp) showScienceDialog() {
	if gui.selectedCountry == "" {
		return
	}

	mode := scienceModeTechTree
	query := ""
	selected := ""
	branchFilter := "Все ветки"
	compact := false

	treeScroll := container.NewScroll(container.NewWithoutLayout())
	detailsBox := container.NewVBox()
	detailsScroll := container.NewVScroll(detailsBox)
	detailsAction := container.NewVBox()

	researchBar := widget.NewProgressBar()
	researchBar.Min = 0
	researchBar.Max = 1
	researchLabel := widget.NewLabel("")
	rateLabel := newText("", 12, colMuted, false)
	infoLabel := newText("", 12, colMuted, false)

	var current treeBuild
	var rebuildTree func()
	var rebuildDetails func()

	onResearch := func(id, name string) {
		gui.mu.Lock()
		err := gui.game.Engine.SetResearch(gui.selectedCountry, id)
		gui.mu.Unlock()
		if err != nil {
			gui.hexFeedback = "! " + err.Error()
			gui.showToast("! " + err.Error())
		} else {
			gui.hexFeedback = "✓ Начато исследование: " + name
			gui.showToast("✓ Начато исследование: " + name)
		}
		gui.refreshDynamic()
		selected = id
		if rebuildTree != nil {
			rebuildTree()
		}
	}

	selectNode := func(id string) {
		if id == selected {
			return
		}
		oldID := selected
		selected = id
		current.setSelected(oldID, selected)
		if rebuildDetails != nil {
			rebuildDetails()
		}
	}

	modeSelect := widget.NewSelect([]string{scienceModeTechTree, scienceModeMutationTree}, func(value string) {
		mode = value
		selected = ""
		if rebuildTree != nil {
			rebuildTree()
		}
	})
	modeSelect.Selected = mode

	branchOptions := []string{"Все ветки"}
	for _, br := range techBranches {
		branchOptions = append(branchOptions, br.Title)
	}
	branchSelect := widget.NewSelect(branchOptions, func(value string) {
		branchFilter = value
		if rebuildTree != nil {
			rebuildTree()
		}
	})
	branchSelect.Selected = branchFilter
	compactSelect := widget.NewSelect([]string{"Обычный", "Компактный"}, func(value string) {
		compact = value == "Компактный"
		if rebuildTree != nil {
			rebuildTree()
		}
	})
	compactSelect.Selected = "Обычный"

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Поиск по названию или описанию...")
	searchEntry.OnChanged = func(value string) {
		// Очистка поля сразу возвращает всё древо; для нового запроса — Enter или «Найти».
		if strings.TrimSpace(value) == "" && query != "" {
			query = ""
			if rebuildTree != nil {
				rebuildTree()
			}
		}
	}
	applySearch := func() {
		query = searchEntry.Text
		if rebuildTree != nil {
			rebuildTree()
		}
	}
	searchEntry.OnSubmitted = func(string) { applySearch() }
	findBtn := widget.NewButton("Найти", applySearch)

	rebuildDetails = func() {
		rows, action := gui.techDetailsRows(selected, onResearch)
		detailsBox.Objects = rows
		detailsBox.Refresh()
		detailsScroll.ScrollToTop()
		detailsAction.Objects = nil
		if action != nil {
			detailsAction.Objects = []fyne.CanvasObject{action}
		}
		detailsAction.Refresh()
	}

	rebuildTree = func() {
		state, ok := gui.techTreeSnapshot()
		if !ok {
			return
		}
		if selected == "" || !state.nodeExists(mode, selected) {
			selected = state.defaultSelection(mode)
		}
		if mode == scienceModeMutationTree {
			current = buildMutationTree(state, selected, query, selectNode)
		} else {
			current = buildTechTree(state, selected, query, branchFilter, compact, selectNode)
		}
		treeScroll.Content = container.NewGridWrap(fyne.NewSize(current.width, current.height), current.content)
		treeScroll.Refresh()
		if current.scrollHintY > 0 {
			treeScroll.ScrollToOffset(fyne.NewPos(0, current.scrollHintY))
		}

		progress, rate := gui.researchStatus()
		researchLabel.SetText(progress)
		researchLabel.Wrapping = fyne.TextWrapWord
		rateLabel.Text = rate
		rateLabel.Refresh()
		researchBar.SetValue(gui.researchProgressValue())

		info := fmt.Sprintf("Узлов: %d", current.count)
		switch {
		case strings.TrimSpace(query) != "":
			info += fmt.Sprintf(" · найдено: %d", current.matches)
		case mode == scienceModeMutationTree:
			ready := 0
			for _, ok := range state.mutReady {
				if ok {
					ready++
				}
			}
			info += fmt.Sprintf(" · мутаций готово: %d", ready)
		case branchFilter != "" && branchFilter != "Все ветки":
			info += fmt.Sprintf(" · в ветке: %d", current.matches)
		default:
			info += fmt.Sprintf(" · доступно: %d", state.availableCount())
		}
		infoLabel.Text = info
		infoLabel.Refresh()
		rebuildDetails()
	}

	jumpBtn := widget.NewButton("◎ К исследованию", func() {
		st, ok := gui.techTreeSnapshot()
		if !ok {
			return
		}
		if st.current == "" {
			gui.showToast("Исследование ещё не выбрано — кликните доступный узел на древе")
			return
		}
		wantMode := scienceModeTechTree
		if strings.HasPrefix(st.current, "mut_") {
			wantMode = scienceModeMutationTree
		}
		if mode != wantMode {
			mode = wantMode
			modeSelect.Selected = mode
			modeSelect.Refresh()
		}
		selected = st.current
		if rebuildTree != nil {
			rebuildTree()
		}
		if pos, ok := current.positions[selected]; ok {
			x := pos.X - 260
			if x < 0 {
				x = 0
			}
			y := pos.Y - 140
			if y < 0 {
				y = 0
			}
			treeScroll.ScrollToOffset(fyne.NewPos(x, y))
		}
	})

	top := container.NewVBox(
		container.NewBorder(
			newText("ТЕКУЩЕЕ ИССЛЕДОВАНИЕ", 11, colPrimary, true),
			nil, nil,
			rateLabel,
			researchLabel,
		),
		container.NewGridWrap(fyne.NewSize(820, 18), researchBar),
		gap(2),
		container.NewHBox(
			newText("Раздел:", 12, colMuted, false),
			container.NewGridWrap(fyne.NewSize(196, 36), modeSelect),
			gapW(6),
			newText("Ветка:", 12, colMuted, false),
			container.NewGridWrap(fyne.NewSize(168, 36), branchSelect),
			gapW(6),
			newText("Вид:", 12, colMuted, false),
			container.NewGridWrap(fyne.NewSize(128, 36), compactSelect),
			gapW(6),
			container.NewGridWrap(fyne.NewSize(214, 36), searchEntry),
			container.NewGridWrap(fyne.NewSize(72, 36), findBtn),
			gapW(8),
			infoLabel,
		),
		container.NewHBox(techLegendRow(), layout.NewSpacer(), jumpBtn),
	)

	// Древо прокручивается в обе стороны, а панель подробностей лежит поверх
	// правого края: так скрытые за вьюпортом узлы не перехватывают клики.
	detailsBG := canvas.NewRectangle(colBackground)
	detailsBG.StrokeColor = colBorder
	detailsBG.StrokeWidth = 1
	// Невидимая область перехватывает клики на пустых местах панели, чтобы
	// они не проваливались в скрытые под панелью узлы древа.
	detailsBlocker := &treeTapArea{
		Rectangle: canvas.NewRectangle(colBackground),
		onTap:     func() {},
	}
	detailsInner := container.NewBorder(nil, container.NewPadded(detailsAction), nil, nil, container.NewPadded(detailsScroll))
	detailsPanel := container.NewStack(detailsBG, detailsBlocker, detailsInner)
	body := container.New(scienceDialogLayout{}, top, treeScroll, detailsPanel)

	dlg := dialog.NewCustom("Наука и мутации · древо", "Закрыть", body, gui.window)
	dlg.Resize(fyne.NewSize(1240, 770))
	rebuildTree()
	dlg.Show()
}

// techViewState — снимок изученного и доступного для отрисовки древа.
type techViewState struct {
	techs     map[string]bool
	mutations map[string]bool
	current   string
	available map[string]bool
	mutReady  map[string]bool
	techOrder []gamedata.Tech
	mutOrder  []gamedata.Mutation
}

func (s techViewState) availableCount() int {
	count := 0
	for _, ok := range s.available {
		if ok {
			count++
		}
	}
	return count
}

func (s techViewState) nodeExists(mode, id string) bool {
	if mode == scienceModeMutationTree {
		if _, ok := simulation.LookupMutation(id); ok {
			return true
		}
		tech, ok := simulation.LookupTech(id)
		return ok && strings.HasPrefix(tech.ID, "mut_")
	}
	if _, ok := simulation.LookupTech(id); ok {
		return !strings.HasPrefix(id, "mut_")
	}
	return false
}

// defaultSelection выбирает полезный по умолчанию узел: текущее исследование,
// затем первую доступную технологию/мутацию, затем первый узел древа.
func (s techViewState) defaultSelection(mode string) string {
	if mode == scienceModeMutationTree {
		if s.current != "" && strings.HasPrefix(s.current, "mut_") {
			return s.current
		}
		for _, m := range s.mutOrder {
			if s.mutReady[m.ID] && !s.mutations[m.ID] {
				return m.ID
			}
		}
		for _, m := range s.mutOrder {
			if s.mutations[m.ID] {
				return m.ID
			}
		}
		if len(s.mutOrder) > 0 {
			return s.mutOrder[0].ID
		}
		return ""
	}
	if s.current != "" && !strings.HasPrefix(s.current, "mut_") {
		return s.current
	}
	for _, tech := range s.techOrder {
		if strings.HasPrefix(tech.ID, "mut_") {
			continue
		}
		if s.available[tech.ID] {
			return tech.ID
		}
	}
	return "fire"
}

// techTreeSnapshot собирает состояние древа под RLock.
func (gui *GUIApp) techTreeSnapshot() (techViewState, bool) {
	gui.mu.RLock()
	defer gui.mu.RUnlock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		return techViewState{}, false
	}
	state := techViewState{
		techs:     make(map[string]bool, len(country.Techs)),
		mutations: make(map[string]bool, len(country.Mutations)),
		current:   country.Research,
		available: make(map[string]bool),
		mutReady:  make(map[string]bool),
	}
	for _, id := range country.Techs {
		state.techs[id] = true
	}
	for _, id := range country.Mutations {
		state.mutations[id] = true
	}
	for _, tech := range simulation.Technologies() {
		if !state.techs[tech.ID] && simulation.TechRequirementsMet(country, tech) {
			state.available[tech.ID] = true
		}
	}
	for _, mutation := range simulation.Mutations() {
		if !state.mutations[mutation.ID] && mutation.Chance > 0 && engine.MutationConditionsMet(country, mutation) {
			state.mutReady[mutation.ID] = true
		}
	}
	state.techOrder = simulation.Technologies()
	state.mutOrder = simulation.Mutations()
	return state, true
}

// researchProgressValue — доля готовности текущего исследования (0..1).
func (gui *GUIApp) researchProgressValue() float64 {
	gui.mu.RLock()
	defer gui.mu.RUnlock()
	country := gui.game.Engine.Countries[gui.selectedCountry]
	if country == nil || country.Research == "" {
		return 0
	}
	tech, ok := simulation.LookupTech(country.Research)
	if !ok || tech.Cost <= 0 {
		return 0
	}
	progress := country.ResearchPoints / tech.Cost
	if progress > 1 {
		progress = 1
	}
	if progress < 0 {
		progress = 0
	}
	return progress
}

// techDetailsRows собирает правую панель: прокручиваемое содержимое и
// закреплённую внизу кнопку действия (например, «Исследовать»).
func (gui *GUIApp) techDetailsRows(selectedID string, onResearch func(id, name string)) ([]fyne.CanvasObject, fyne.CanvasObject) {
	if selectedID == "" {
		return []fyne.CanvasObject{newText("Выберите узел на древе", 14, colMuted, false)}, nil
	}

	tech, isTech := simulation.LookupTech(selectedID)
	mutation, isMutation := simulation.LookupMutation(selectedID)

	gui.mu.RLock()
	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		gui.mu.RUnlock()
		return nil, nil
	}
	learned := hasString(country.Techs, selectedID)
	current := country.Research == selectedID
	points := country.ResearchPoints
	mutFound := hasString(country.Mutations, selectedID)
	techAvailable := isTech && !learned && !current && simulation.TechRequirementsMet(country, tech)
	mutReady := isMutation && !mutFound && mutation.Chance > 0 && engine.MutationConditionsMet(country, mutation)
	immediateLines := []string(nil)
	if isTech && !learned {
		immediateLines = immediateUnlockLines(country, tech)
	}
	gui.mu.RUnlock()

	rows := make([]fyne.CanvasObject, 0, 24)

	if isTech {
		available := techAvailable
		rows = append(rows,
			newText("ТЕХНОЛОГИЯ", 11, colPrimary, true),
			newText(truncateText(tech.Name, 30), 18, colText, true),
			newText(fmt.Sprintf("%s · %g очков", techEraTitle(tech), tech.Cost), 12, colMuted, false),
		)
		switch {
		case learned:
			rows = append(rows, newText("✓ Изучено", 13, colPrimary, true))
		case current:
			rows = append(rows, newText(fmt.Sprintf("⏳ Исследуется: %d / %g очков", int(points), tech.Cost), 13, colAccent, true))
		case available:
			rows = append(rows, newText("● Доступно для изучения", 13, colPrimaryHi, true))
		default:
			rows = append(rows, newText("○ Закрыто: не выполнены предпосылки", 12, colMuted, true))
		}
		rows = append(rows,
			gap(6),
			wrappedLabel(tech.Description),
			gap(8),
			detailBlock("ЧТО ДАЁТ ТЕХНОЛОГИЯ", modifierEffectLines(tech.Modifiers)),
			gap(8),
			detailBlock("ТРЕБУЕТСЯ", techRequirementLines(tech)),
			gap(8),
			detailBlock("ВЕДЁТ К", techLeadsLines(tech.ID)),
			gap(8),
		)
		if !learned {
			block := immediateLines
			if len(block) == 0 {
				block = []string{"Пока ничего — сначала нужны другие предпосылки"}
			}
			rows = append(rows, detailBlock("СРАЗУ ОТКРОЕТ", block), gap(10))
		} else {
			rows = append(rows, gap(2))
		}
		btnLabel := "Недоступно"
		enabled := false
		switch {
		case learned:
			btnLabel = "Изучено ✓"
		case current:
			btnLabel = "Исследуется…"
		case available:
			btnLabel = "Исследовать"
			enabled = true
		}
		btn := widget.NewButton(btnLabel, func() {
			if enabled && onResearch != nil {
				onResearch(tech.ID, tech.Name)
			}
		})
		if enabled {
			btn.Importance = widget.HighImportance
		} else {
			btn.Disable()
		}
		return rows, container.NewGridWrap(fyne.NewSize(310, 42), btn)
	}

	if isMutation {
		hybrid := mutation.Chance <= 0
		ready := mutReady
		rows = append(rows,
			newText("МУТАЦИЯ", 11, colPrimary, true),
			newText(truncateText(mutation.Name, 30), 18, colText, true),
		)
		switch {
		case mutFound:
			rows = append(rows, newText("✓ Найдена", 13, colPrimary, true))
		case hybrid:
			rows = append(rows, newText("Гибрид: появляется из двух родительских мутаций", 12, colAccent, true))
		case ready:
			rows = append(rows, newText(fmt.Sprintf("● Условия выполнены · шанс %d%% в день", mutation.Chance), 13, colPrimaryHi, true))
		default:
			rows = append(rows, newText(fmt.Sprintf("○ Условия не выполнены · шанс %d%% в день", mutation.Chance), 12, colMuted, true))
		}
		rows = append(rows,
			gap(6),
			wrappedLabel(mutation.Description),
			gap(8),
			detailBlock("ЧТО ДАЁТ МУТАЦИЯ", modifierEffectLines(mutation.Modifiers)),
			gap(8),
			detailBlock("УСЛОВИЯ ПОЯВЛЕНИЯ", mutationConditionLines(mutation)),
			gap(8),
			detailBlock("ОТКРЫВАЕТ ТЕХНОЛОГИИ", mutationUnlockLines(mutation.ID)),
		)
		return rows, nil
	}

	return append(rows, newText("Неизвестный узел", 13, colMuted, false)), nil
}

// detailBlock — отдельная визуальная плашка с заголовком и списком строк,
// чтобы эффекты технологии не сливались с описанием и требованиями.
func detailBlock(title string, lines []string) fyne.CanvasObject {
	content := make([]fyne.CanvasObject, 0, len(lines)+2)
	content = append(content, newText(title, 10, colPrimary, true), gap(2))
	for _, line := range lines {
		content = append(content, wrappedLabel("• "+line))
	}
	return newStyledPanel(container.NewVBox(content...), colSurface, colBorder, 8)
}

// modifierEffectLines разбирает модификаторы на отдельные строки-эффекты.
func modifierEffectLines(m gamedata.Modifiers) []string {
	var lines []string
	seen := map[string]bool{}
	for _, key := range simulation.ResourceKeys() {
		if value, ok := m.Production[key]; ok && value != 0 {
			seen[key] = true
			lines = append(lines, fmt.Sprintf("Производство: %s %+g%%", simulation.ResourceTitle(key), value*100))
		}
	}
	var rest []string
	for key, value := range m.Production {
		if !seen[key] && value != 0 {
			rest = append(rest, key)
		}
	}
	sort.Strings(rest)
	for _, key := range rest {
		lines = append(lines, fmt.Sprintf("Производство: %s %+g%%", simulation.ResourceTitle(key), m.Production[key]*100))
	}
	if m.ResearchMult != 0 {
		lines = append(lines, fmt.Sprintf("Наука: %+g%%", m.ResearchMult*100))
	}
	if m.ArmyMult != 0 {
		lines = append(lines, fmt.Sprintf("Войско: %+g%%", m.ArmyMult*100))
	}
	if m.TradeMult != 0 {
		lines = append(lines, fmt.Sprintf("Торговля: %+g%%", m.TradeMult*100))
	}
	if len(lines) == 0 {
		lines = []string{"Нет постоянных бонусов"}
	}
	return lines
}

// techRequirementLines — список технологий и мутаций-предпосылок.
func techRequirementLines(tech gamedata.Tech) []string {
	var lines []string
	for _, id := range tech.Requires {
		name := id
		if other, ok := simulation.LookupTech(id); ok {
			name = other.Name
		}
		lines = append(lines, "Технология «"+name+"»")
	}
	for _, id := range tech.RequiresMutations {
		name := id
		if other, ok := simulation.LookupMutation(id); ok {
			name = other.Name
		}
		lines = append(lines, "Мутация «"+name+"»")
	}
	if len(lines) == 0 {
		lines = []string{"Ничего — можно изучать сразу"}
	}
	return lines
}

// techLeadsLines — что открывает технология.
func techLeadsLines(techID string) []string {
	var lines []string
	for _, nextID := range simulation.TechLeadsTo(techID) {
		name := nextID
		if tech, ok := simulation.LookupTech(nextID); ok {
			name = tech.Name
		}
		lines = append(lines, "Технология «"+name+"»")
	}
	for _, mutationID := range simulation.MutationsRequiringTech(techID) {
		name := mutationID
		if mutation, ok := simulation.LookupMutation(mutationID); ok {
			name = mutation.Name
		}
		lines = append(lines, "Открывает мутацию «"+name+"»")
	}
	if len(lines) == 0 {
		lines = []string{"Вершина ветки — дальше технологий нет"}
	}
	return lines
}

// immediateUnlockLines — какие технологии откроются сразу после изучения
// выбранной (все их остальные предпосылки уже выполнены).
func immediateUnlockLines(country *simulation.Country, tech gamedata.Tech) []string {
	if country == nil {
		return nil
	}
	var lines []string
	for _, candidate := range simulation.Technologies() {
		if candidate.ID == tech.ID || hasString(country.Techs, candidate.ID) {
			continue
		}
		if !hasString(candidate.Requires, tech.ID) {
			continue
		}
		ok := true
		for _, req := range candidate.Requires {
			if req != tech.ID && !hasString(country.Techs, req) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		for _, mutationID := range candidate.RequiresMutations {
			if !hasString(country.Mutations, mutationID) {
				ok = false
				break
			}
		}
		if ok {
			lines = append(lines, "Технология «"+candidate.Name+"»")
		}
	}
	return lines
}

// mutationConditionLines — условия появления мутации отдельными строками.
func mutationConditionLines(m gamedata.Mutation) []string {
	if m.Chance <= 0 {
		return []string{"Гибрид: появляется автоматически при наличии обеих родительских мутаций"}
	}
	lines := []string{fmt.Sprintf("Шанс в день: %d%%", m.Chance)}
	cond := simulation.DescribeMutationConditions(m)
	if cond == "всегда" {
		return append(lines, "Дополнительных условий нет")
	}
	for _, part := range strings.Split(cond, ", ") {
		if part = strings.TrimSpace(part); part != "" {
			lines = append(lines, part)
		}
	}
	return lines
}

// mutationUnlockLines — какие технологии открывает мутация.
func mutationUnlockLines(mutationID string) []string {
	unlocked := simulation.TechsUnlockedByMutation(mutationID)
	if len(unlocked) == 0 {
		return []string{"Нет технологий — только постоянные бонусы"}
	}
	lines := make([]string, 0, len(unlocked))
	for _, id := range unlocked {
		name := id
		if tech, ok := simulation.LookupTech(id); ok {
			name = tech.Name
		}
		lines = append(lines, "Технология «"+name+"»")
	}
	return lines
}

// wrappedLabel — переносимый текст для правой панели подробностей.
func wrappedLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// truncateText обрезает слишком длинную строку (canvas.Text не переносит строки).
func truncateText(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes-1]) + "…"
}

func hasString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// researchStatus возвращает две строки для шапки окна науки.
func (gui *GUIApp) researchStatus() (progressLine, rateLine string) {
	gui.mu.RLock()
	defer gui.mu.RUnlock()

	engine := gui.game.Engine
	country := engine.Countries[gui.selectedCountry]
	if country == nil {
		return "Исследование не выбрано.", ""
	}

	progressLine = "Исследование не выбрано — выберите технологию на древе."
	if country.Research != "" {
		if tech, ok := simulation.LookupTech(country.Research); ok {
			progressLine = fmt.Sprintf("Исследуется: %s — %d / %g очков", tech.Name, int(country.ResearchPoints), tech.Cost)
		}
	}
	rateLine = fmt.Sprintf("Очки исследования: %.1f в день · эпоха: %s", engine.ResearchPerTick(country), country.Era.String())
	return progressLine, rateLine
}

// leadsText описывает, какие технологии и мутации открывает эта технология.
func leadsText(techID string) string {
	var parts []string
	for _, nextID := range simulation.TechLeadsTo(techID) {
		name := nextID
		if tech, ok := simulation.LookupTech(nextID); ok {
			name = tech.Name
		}
		parts = append(parts, "«"+name+"»")
	}
	var muts []string
	for _, mutationID := range simulation.MutationsRequiringTech(techID) {
		name := mutationID
		if mutation, ok := simulation.LookupMutation(mutationID); ok {
			name = mutation.Name
		}
		muts = append(muts, "мутация «"+name+"»")
	}
	if len(parts) == 0 && len(muts) == 0 {
		return "вершина этой ветки"
	}
	if len(muts) > 0 {
		return strings.Join(parts, ", ") + " · " + strings.Join(muts, ", ")
	}
	return strings.Join(parts, ", ")
}

func unlockedTechsText(mutationID string) string {
	unlocked := simulation.TechsUnlockedByMutation(mutationID)
	if len(unlocked) == 0 {
		return "нет"
	}
	names := make([]string, 0, len(unlocked))
	for _, id := range unlocked {
		name := id
		if tech, ok := simulation.LookupTech(id); ok {
			name = tech.Name
		}
		names = append(names, "«"+name+"»")
	}
	return strings.Join(names, ", ")
}

// techEraTitle — название эпохи технологии для отображения.
func techEraTitle(t gamedata.Tech) string {
	if era, ok := simulation.ParseEra(t.Era); ok {
		return era.String()
	}
	return t.Era
}
