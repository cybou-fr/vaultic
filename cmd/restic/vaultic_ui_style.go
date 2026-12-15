package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Vaultic's visual language: midnight surfaces, restrained aqua accent,
// high-contrast typography and rounded cards. All controls stay native Fyne.
var (
	vaulticColors      = vaulticPaletteFor(false)
	vaulticBackground  = vaulticColors.Background
	vaulticSidebar     = vaulticColors.Sidebar
	vaulticPanel       = vaulticColors.Panel
	vaulticPanelRaised = vaulticColors.Raised
	vaulticStroke      = vaulticColors.Stroke
	vaulticInputBorder = vaulticColors.InputBorder
	vaulticAccent      = vaulticColors.Accent
	vaulticText        = vaulticColors.Text
	vaulticMuted       = vaulticColors.Muted
	vaulticWarning     = vaulticColors.Warning
	vaulticError       = vaulticColors.Error
)

// Select the palette once, before creating any widgets or background
// workers. Restarting applies changes without leaving stale canvas colors.
func vaulticUsePalette(light bool) {
	p := vaulticPaletteFor(light)
	vaulticColors = p
	vaulticBackground, vaulticSidebar, vaulticPanel, vaulticPanelRaised = p.Background, p.Sidebar, p.Panel, p.Raised
	vaulticStroke, vaulticInputBorder, vaulticAccent = p.Stroke, p.InputBorder, p.Accent
	vaulticText, vaulticMuted, vaulticWarning, vaulticError = p.Text, p.Muted, p.Warning, p.Error
}

type vaulticVisualTheme struct{ light bool }

var _ fyne.Theme = (*vaulticVisualTheme)(nil)

func (t *vaulticVisualTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	p := vaulticPaletteFor(t.light)
	switch name {
	case theme.ColorNameBackground:
		return p.Background
	case theme.ColorNameForeground:
		return p.Text
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return p.Accent
	case theme.ColorNameFocus:
		return p.Focus
	case theme.ColorNameButton:
		return p.Raised
	case theme.ColorNameDisabledButton:
		return p.Sidebar
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnSuccess:
		return p.OnAccent
	case theme.ColorNameHeaderBackground:
		return p.Panel
	case theme.ColorNameInputBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return p.Sidebar
	case theme.ColorNameInputBorder:
		return p.InputBorder
	case theme.ColorNameSeparator:
		return p.Stroke
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return p.Muted
	case theme.ColorNameHover, theme.ColorNameSelection:
		return p.Hover
	case theme.ColorNamePressed:
		return p.Pressed
	case theme.ColorNameSuccess:
		return p.Accent
	case theme.ColorNameWarning:
		return p.Warning
	case theme.ColorNameError:
		return p.Error
	}
	resolved := theme.VariantDark
	if t.light {
		resolved = theme.VariantLight
	}
	return theme.DefaultTheme().Color(name, resolved)
}

func (*vaulticVisualTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (*vaulticVisualTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (*vaulticVisualTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameInnerPadding:
		return 10
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius:
		return 10
	case theme.SizeNameCardRadius:
		return 16
	}
	return theme.DefaultTheme().Size(name)
}

func vaulticSurface(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(vaulticPanel)
	bg.CornerRadius = 16
	bg.StrokeColor = vaulticStroke
	bg.StrokeWidth = 1
	return container.NewStack(bg, container.NewPadded(container.NewPadded(content)))
}

func vaulticHeading(text string, size float32) *canvas.Text {
	result := canvas.NewText(text, vaulticText)
	result.TextSize = size
	result.TextStyle = fyne.TextStyle{Bold: true}
	return result
}

func vaulticCaption(text string) *canvas.Text {
	result := canvas.NewText(text, vaulticMuted)
	result.TextSize = 12
	return result
}

// Let a previously wide row shrink back to the width of its widest button.
type vaulticActionLayout struct{ wrap fyne.Layout }

func (l vaulticActionLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	l.wrap.Layout(objects, size)
}

func (l vaulticActionLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	size := l.wrap.MinSize(objects)
	size.Width = 0
	for _, o := range objects {
		if o.Visible() {
			size.Width = max(size.Width, o.MinSize().Width)
		}
	}
	return size
}

func vaulticActions(buttons ...fyne.CanvasObject) *fyne.Container {
	return container.New(vaulticActionLayout{layout.NewRowWrapLayout()}, buttons...)
}

func vaulticPageHeading(title, description string) fyne.CanvasObject {
	return container.NewVBox(
		vaulticHeading(title, 26),
		vaulticWrappedLabel(description),
	)
}

func vaulticStatCard(title string, value fyne.CanvasObject) fyne.CanvasObject {
	caption := vaulticWrappedLabel(title)
	caption.Importance = widget.LowImportance
	return vaulticSurface(container.NewVBox(caption, value))
}

// Secondary text must wrap like body text rather than forcing the window
// wider through an unwrapped canvas.Text.
func vaulticMutedLabel(text string) *widget.Label {
	label := vaulticWrappedLabel(text)
	label.Importance = widget.LowImportance
	return label
}

func vaulticWrappedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

// Keep several selectable rows visible even inside a scrolling page.
func vaulticListViewport(objects ...fyne.CanvasObject) fyne.CanvasObject {
	bounds := canvas.NewRectangle(color.Transparent)
	bounds.SetMinSize(fyne.NewSize(0, 144))
	return container.NewStack(append([]fyne.CanvasObject{bounds}, objects...)...)
}

func vaulticEmptyState(label *widget.Label) *fyne.Container {
	label.Alignment = fyne.TextAlignCenter
	return container.NewVBox(layout.NewSpacer(), label, layout.NewSpacer())
}

func vaulticListLabel() fyne.CanvasObject {
	label := widget.NewLabel("")
	label.Truncation = fyne.TextTruncateEllipsis
	return label
}

func vaulticSetButtonEnabled(button *widget.Button, enabled bool) {
	if button.Disabled() == !enabled {
		return
	}
	if enabled {
		button.Enable()
	} else {
		button.Disable()
	}
}

// vaulticPrepareWindow gives the window its minimum size without showing it.
func vaulticPrepareWindow(window fyne.Window, minimum fyne.Size) {
	bounds := canvas.NewRectangle(color.Transparent)
	bounds.SetMinSize(minimum)
	window.SetContent(container.NewStack(bounds, window.Content()))
	window.Resize(minimum)
}

func vaulticShowWindow(window fyne.Window, preferred, minimum fyne.Size) {
	vaulticPrepareWindow(window, minimum)
	window.CenterOnScreen()
	window.Show()

	// Fyne detects the display scale when the native window is created.
	scale := max(1, window.Canvas().Scale())
	window.Resize(fyne.NewSize(max(minimum.Width, preferred.Width/scale), max(minimum.Height, preferred.Height/scale)))
	window.CenterOnScreen()
}

// vaulticSurfaceRaised is a lighter, borderless panel used for sub-sections
// nested inside a surface (for instance the before/after headers).
func vaulticSurfaceRaised(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(vaulticPanelRaised)
	bg.CornerRadius = 12
	return container.NewStack(bg, container.NewPadded(content))
}

// Apply the semantic state consistently without encoding meaning in color alone.
func vaulticApplyProtectionStatus(label *widget.Label, state vaulticProtectionState) {
	label.Importance = widget.MediumImportance
	switch state {
	case vaulticProtectionRecorded:
		label.Importance = widget.SuccessImportance
	case vaulticProtectionFailed:
		label.Importance = widget.DangerImportance
	case vaulticProtectionStale, vaulticProtectionUncertain, vaulticProtectionWaiting:
		label.Importance = widget.WarningImportance
	}
	label.SetText(state.label())
	label.Refresh()
}
