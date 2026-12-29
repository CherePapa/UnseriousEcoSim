package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Палитра игры: тёмный «стратегический» фон, золотой акцент, бирюзовый primary.
var (
	colBackground = color.NRGBA{R: 0x0f, G: 0x14, B: 0x1c, A: 0xff}
	colSurface    = color.NRGBA{R: 0x17, G: 0x1f, B: 0x2b, A: 0xff}
	colSurfaceHi  = color.NRGBA{R: 0x1d, G: 0x29, B: 0x38, A: 0xff}
	colBorder     = color.NRGBA{R: 0x2b, G: 0x39, B: 0x4a, A: 0xff}
	colText       = color.NRGBA{R: 0xe8, G: 0xee, B: 0xf4, A: 0xff}
	colMuted      = color.NRGBA{R: 0x8a, G: 0x99, B: 0xab, A: 0xff}
	colAccent     = color.NRGBA{R: 0xe8, G: 0xb2, B: 0x4a, A: 0xff}
	colPrimary    = color.NRGBA{R: 0x3f, G: 0xb6, B: 0xa8, A: 0xff}
	colPrimaryHi  = color.NRGBA{R: 0x58, G: 0xc9, B: 0xbb, A: 0xff}
	colDanger     = color.NRGBA{R: 0xe0, G: 0x5a, B: 0x5a, A: 0xff}
	colButton     = color.NRGBA{R: 0x22, G: 0x2e, B: 0x3e, A: 0xff}
	colButtonHi   = color.NRGBA{R: 0x2d, G: 0x3d, B: 0x52, A: 0xff}
	colButtonDown = color.NRGBA{R: 0x1a, G: 0x24, B: 0x31, A: 0xff}
	colOverlay    = color.NRGBA{R: 0x0f, G: 0x14, B: 0x1c, A: 0x88}
)

// ecoTheme — тёмная тема Fyne в цветах игры.
type ecoTheme struct{}

var _ fyne.Theme = (*ecoTheme)(nil)

func (ecoTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return colBackground
	case theme.ColorNameInputBackground, theme.ColorNameMenuBackground,
		theme.ColorNameOverlayBackground, theme.ColorNameHeaderBackground:
		return colBackground
	case theme.ColorNameButton:
		return colButton
	case theme.ColorNameDisabledButton:
		return colSurface
	case theme.ColorNameDisabled:
		return colMuted
	case theme.ColorNameSeparator:
		return colBorder
	case theme.ColorNameForeground:
		return colText
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnSuccess,
		theme.ColorNameForegroundOnError, theme.ColorNameForegroundOnWarning:
		return colBackground
	case theme.ColorNamePlaceHolder:
		return colMuted
	case theme.ColorNamePrimary:
		return colPrimary
	case theme.ColorNameFocus:
		return colAccent
	case theme.ColorNameSelection:
		return color.NRGBA{R: 0x3f, G: 0xb6, B: 0xa8, A: 0x55}
	case theme.ColorNameHover:
		return colButtonHi
	case theme.ColorNamePressed:
		return colButtonDown
	case theme.ColorNameScrollBar:
		return colBorder
	case theme.ColorNameScrollBarBackground:
		return colSurface
	case theme.ColorNameError:
		return colDanger
	case theme.ColorNameSuccess:
		return colPrimary
	case theme.ColorNameWarning, theme.ColorNameHyperlink:
		return colAccent
	case theme.ColorNameShadow:
		return color.NRGBA{A: 0x90}
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

func (ecoTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (ecoTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (ecoTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 24
	case theme.SizeNameSubHeadingText:
		return 18
	case theme.SizeNameCaptionText:
		return 11
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameInlineIcon:
		return 20
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameInputRadius:
		return 8
	case theme.SizeNameSelectionRadius:
		return 8
	}
	return theme.DefaultTheme().Size(name)
}
