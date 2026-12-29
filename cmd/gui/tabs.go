package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// tabSpec — одна вкладка: заголовок и функция сборки содержимого.
type tabSpec struct {
	Title string
	Build func() []fyne.CanvasObject
}

// tabView — простой набор вкладок в стиле игры: ряд кнопок сверху и
// прокручиваемое содержимое активной вкладки.
type tabView struct {
	specs   []tabSpec
	active  int
	buttons []*widget.Button
	content *fyne.Container
	scroll  *container.Scroll
	root    fyne.CanvasObject
}

func newTabView(specs []tabSpec) *tabView {
	tv := &tabView{specs: specs}
	buttons := make([]fyne.CanvasObject, 0, len(specs))
	for i, spec := range specs {
		idx := i
		btn := widget.NewButton(spec.Title, func() {
			tv.setActive(idx)
		})
		tv.buttons = append(tv.buttons, btn)
		buttons = append(buttons, btn)
	}
	tv.content = container.NewVBox()
	tv.scroll = container.NewVScroll(tv.content)
	bar := container.NewHBox(buttons...)
	tv.root = container.NewBorder(container.NewPadded(bar), nil, nil, nil, tv.scroll)
	tv.setActive(0)
	return tv
}

func (tv *tabView) setActive(index int) {
	if index < 0 || index >= len(tv.specs) {
		return
	}
	tv.active = index
	for i, btn := range tv.buttons {
		if i == index {
			btn.Importance = widget.HighImportance
		} else {
			btn.Importance = widget.MediumImportance
		}
		btn.Refresh()
	}
	tv.Rebuild()
	if tv.scroll != nil {
		tv.scroll.ScrollToTop()
	}
}

// Rebuild перестраивает содержимое активной вкладки.
func (tv *tabView) Rebuild() {
	if tv.active < 0 || tv.active >= len(tv.specs) {
		return
	}
	build := tv.specs[tv.active].Build
	if build == nil {
		tv.content.Objects = nil
	} else {
		tv.content.Objects = build()
	}
	tv.content.Refresh()
	if tv.scroll != nil {
		tv.scroll.Refresh()
	}
}

// Canvas возвращает корневой объект для вставки в диалог.
func (tv *tabView) Canvas() fyne.CanvasObject {
	return tv.root
}
