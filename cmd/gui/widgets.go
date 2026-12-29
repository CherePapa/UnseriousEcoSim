package gui

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// newPanel — карточка с закруглёнными углами, фоном и тонкой рамкой.
func newPanel(content fyne.CanvasObject) *fyne.Container {
	return newStyledPanel(content, colSurface, colBorder, 14)
}

func newStyledPanel(content fyne.CanvasObject, bgColor, borderColor color.Color, radius float32) *fyne.Container {
	bg := canvas.NewRectangle(bgColor)
	bg.CornerRadius = radius
	if borderColor != nil {
		bg.StrokeColor = borderColor
		bg.StrokeWidth = 1
	}
	return container.NewStack(bg, container.NewPadded(content))
}

// newText — стилизованный текст для заголовков и подписей.
func newText(text string, size float32, col color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(text, col)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Bold: bold}
	return t
}

// gap — вертикальный отступ заданной высоты.
func gap(height float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(1, height))
	return r
}

// gapW — горизонтальный отступ заданной ширины.
func gapW(width float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(width, 1))
	return r
}

// formatNumber форматирует целое с пробелами между разрядами: 50 000 000.
func formatNumber(n int) string {
	neg := n < 0
	s := strconv.Itoa(n)
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// formatCompact сокращает большие числа для подписей на карте:
// 850 → "850", 5200 → "5.2k", 12000 → "12k", 200000 → "200k".
func formatCompact(n int) string {
	switch {
	case n >= 1_000_000:
		return strings.TrimSuffix(strconv.FormatFloat(float64(n)/1_000_000, 'f', 1, 64), ".0") + "M"
	case n >= 10_000:
		return strconv.Itoa(n/1000) + "k"
	case n >= 1000:
		return strings.TrimSuffix(strconv.FormatFloat(float64(n)/1000, 'f', 1, 64), ".0") + "k"
	default:
		return strconv.Itoa(n)
	}
}

// firstLetter возвращает первую букву строки (в верхнем регистре) для бейджа.
func firstLetter(s string) string {
	for _, r := range s {
		if r == ' ' {
			continue
		}
		return strings.ToUpper(string(r))
	}
	return "?"
}
