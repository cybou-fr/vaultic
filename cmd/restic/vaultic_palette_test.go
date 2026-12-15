package main

import (
	"image/color"
	"math"
	"testing"
)

func TestVaulticAppearanceResolution(t *testing.T) {
	for _, tc := range []struct {
		mode              string
		systemLight, want bool
	}{
		{"", true, false}, {"unknown", true, false}, {"dark", true, false},
		{"light", false, true}, {"light", true, true},
		{"system", true, true}, {"system", false, false},
	} {
		if got := vaulticAppearanceLight(tc.mode, tc.systemLight); got != tc.want {
			t.Errorf("mode %q system light %t: got %t want %t", tc.mode, tc.systemLight, got, tc.want)
		}
	}
}

func TestVaulticSemanticPaletteContrast(t *testing.T) {
	luminance := func(c color.NRGBA) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
	}
	for _, mode := range []string{"dark", "light"} {
		p := vaulticPaletteFor(mode == "light")
		for _, tc := range []struct {
			name    string
			a, b    color.NRGBA
			minimum float64
		}{
			{"text/background", p.Text, p.Background, 4.5},
			{"text/panel", p.Text, p.Panel, 4.5},
			{"muted/panel", p.Muted, p.Panel, 4.5},
			{"muted/raised", p.Muted, p.Raised, 4.5},
			{"muted/selected", p.Muted, p.Selected, 4.5},
			{"warning/raised", p.Warning, p.Raised, 4.5},
			{"error/raised", p.Error, p.Raised, 4.5},
			{"primary label", p.OnAccent, p.Accent, 4.5},
			{"accent/selected", p.Accent, p.Selected, 4.5},
			{"input border/sidebar", p.InputBorder, p.Sidebar, 3},
			{"input border/raised", p.InputBorder, p.Raised, 3},
		} {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				if tc.a.A != 255 || tc.b.A != 255 {
					t.Fatal("expected opaque palette pair")
				}
				a, b := luminance(tc.a), luminance(tc.b)
				ratio := (max(a, b) + 0.05) / (min(a, b) + 0.05)
				if ratio < tc.minimum {
					t.Fatalf("contrast %.2f below target %.2f", ratio, tc.minimum)
				}
			})
		}
	}
}
