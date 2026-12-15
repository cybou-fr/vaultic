package main

import "image/color"

// Opaque semantic colors are shared by native widgets and custom renderers.
// The app icon retains its own brand artwork.
type vaulticPalette struct {
	Background, Sidebar, Panel, Raised color.NRGBA
	Stroke, InputBorder                color.NRGBA
	Accent, Text, Muted                color.NRGBA
	Warning, Error, OnAccent           color.NRGBA
	Selected, Focus, Hover, Pressed    color.NRGBA
}

func vaulticRGB(r, g, b uint8) color.NRGBA {
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

func vaulticPaletteFor(light bool) vaulticPalette {
	if light {
		return vaulticPalette{
			Background: vaulticRGB(244, 246, 249), Sidebar: vaulticRGB(232, 238, 244),
			Panel: vaulticRGB(255, 255, 255), Raised: vaulticRGB(237, 242, 247),
			Stroke: vaulticRGB(204, 214, 225), InputBorder: vaulticRGB(112, 132, 152),
			Accent: vaulticRGB(8, 112, 94), Text: vaulticRGB(23, 38, 56), Muted: vaulticRGB(73, 91, 110),
			Warning: vaulticRGB(133, 77, 14), Error: vaulticRGB(174, 33, 54),
			OnAccent: vaulticRGB(255, 255, 255), Selected: vaulticRGB(216, 240, 233),
			Focus:   color.NRGBA{R: 18, G: 67, B: 143, A: 55},
			Hover:   color.NRGBA{R: 8, G: 112, B: 94, A: 30},
			Pressed: color.NRGBA{R: 8, G: 112, B: 94, A: 55},
		}
	}
	return vaulticPalette{
		Background: vaulticRGB(10, 17, 29), Sidebar: vaulticRGB(13, 23, 39),
		Panel: vaulticRGB(20, 32, 51), Raised: vaulticRGB(26, 41, 64),
		Stroke: vaulticRGB(48, 66, 88), InputBorder: vaulticRGB(96, 120, 146),
		Accent: vaulticRGB(81, 227, 193), Text: vaulticRGB(239, 246, 253), Muted: vaulticRGB(153, 171, 192),
		Warning: vaulticRGB(255, 196, 111), Error: vaulticRGB(255, 117, 136),
		OnAccent: vaulticRGB(10, 17, 29), Selected: vaulticRGB(29, 61, 64),
		Focus:   color.NRGBA{R: 65, G: 143, B: 255, A: 170},
		Hover:   color.NRGBA{R: 81, G: 227, B: 193, A: 45},
		Pressed: color.NRGBA{R: 81, G: 227, B: 193, A: 75},
	}
}

// An absent or unknown preference keeps the historical dark appearance.
func vaulticNormalizeAppearance(mode string) string {
	switch mode {
	case "light", "system":
		return mode
	default:
		return "dark"
	}
}

func vaulticAppearanceLight(mode string, systemLight bool) bool {
	switch vaulticNormalizeAppearance(mode) {
	case "light":
		return true
	case "system":
		return systemLight
	default:
		return false
	}
}
