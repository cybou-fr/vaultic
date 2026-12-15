package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func TestVaulticThemeUsesReadablePrimaryForeground(t *testing.T) {
	appearance := &vaulticVisualTheme{}
	primary := color.NRGBAModel.Convert(appearance.Color(theme.ColorNamePrimary, theme.VariantDark)).(color.NRGBA)
	foreground := color.NRGBAModel.Convert(appearance.Color(theme.ColorNameForegroundOnPrimary, theme.VariantDark)).(color.NRGBA)
	if primary == foreground {
		t.Fatal("primary action label and background must have different colors")
	}
	if appearance.Size(theme.SizeNameCardRadius) < 10 {
		t.Fatal("cards should preserve the Vaultic rounded-corner design")
	}
}

// Contrast is computed from the actual theme colors, not from a screenshot.
// This checks opaque palette pairs only; native rendering, focus, clipping,
// and disabled controls still need visual acceptance.
func vaulticContrastRatio(a, b color.Color) float64 {
	luminance := func(c color.Color) float64 {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(n.R) + 0.7152*linear(n.G) + 0.0722*linear(n.B)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestVaulticFocusedButtonContrast(t *testing.T) {
	appearance := &vaulticVisualTheme{}
	focus := image.NewUniform(appearance.Color(theme.ColorNameFocus, theme.VariantDark))
	for _, tc := range []struct {
		background, foreground fyne.ThemeColorName
	}{
		{theme.ColorNameButton, theme.ColorNameForeground},
		{theme.ColorNamePrimary, theme.ColorNameForegroundOnPrimary},
	} {
		pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
		pixel.Set(0, 0, appearance.Color(tc.background, theme.VariantDark))
		draw.Draw(pixel, pixel.Bounds(), focus, image.Point{}, draw.Over)
		bg := pixel.At(0, 0)
		if ratio := vaulticContrastRatio(bg, appearance.Color(tc.foreground, theme.VariantDark)); ratio < 4.5 {
			t.Errorf("focused %s text contrast %.2f", tc.background, ratio)
		}
		if ratio := vaulticContrastRatio(bg, vaulticSidebar); ratio < 3 {
			t.Errorf("focused %s sidebar contrast %.2f", tc.background, ratio)
		}
	}
}

func TestVaulticPaletteContrast(t *testing.T) {
	appearance := &vaulticVisualTheme{}
	for _, tc := range []struct {
		name    string
		a, b    color.Color
		minimum float64
	}{
		{"body on background", vaulticText, vaulticBackground, 4.5},
		{"body on panel", vaulticText, vaulticPanel, 4.5},
		{"muted on panel", vaulticMuted, vaulticPanel, 4.5},
		{"muted on raised", vaulticMuted, vaulticPanelRaised, 4.5},
		{"warning on raised", vaulticWarning, vaulticPanelRaised, 4.5},
		{"error on raised", appearance.Color(theme.ColorNameError, theme.VariantDark), vaulticPanelRaised, 4.5},
		{"primary action", appearance.Color(theme.ColorNameForegroundOnPrimary, theme.VariantDark), vaulticAccent, 4.5},
		{"input border on input", appearance.Color(theme.ColorNameInputBorder, theme.VariantDark), vaulticSidebar, 3},
		{"input border on raised", appearance.Color(theme.ColorNameInputBorder, theme.VariantDark), vaulticPanelRaised, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := vaulticContrastRatio(tc.a, tc.b); got < tc.minimum {
				t.Fatalf("contrast %.2f below target %.2f", got, tc.minimum)
			}
		})
	}
}

func TestVaulticThemeUsesSelectedSemanticPalette(t *testing.T) {
	for _, light := range []bool{false, true} {
		appearance := &vaulticVisualTheme{light: light}
		p := vaulticPaletteFor(light)
		for _, variant := range []fyne.ThemeVariant{theme.VariantDark, theme.VariantLight} {
			for _, tc := range []struct {
				name fyne.ThemeColorName
				want color.NRGBA
			}{
				{theme.ColorNameBackground, p.Background},
				{theme.ColorNameForeground, p.Text},
				{theme.ColorNamePrimary, p.Accent},
				{theme.ColorNameForegroundOnPrimary, p.OnAccent},
				{theme.ColorNameWarning, p.Warning},
				{theme.ColorNameError, p.Error},
				{theme.ColorNameInputBorder, p.InputBorder},
			} {
				got := color.NRGBAModel.Convert(appearance.Color(tc.name, variant)).(color.NRGBA)
				if got != tc.want {
					t.Fatalf("selected palette differs for %s: %v != %v", tc.name, got, tc.want)
				}
			}
		}
	}
}
