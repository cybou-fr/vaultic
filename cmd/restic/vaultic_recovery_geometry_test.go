package main

import "testing"

func TestVaulticRecoveryGeometry(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		width, height, leftMin float32
		rightMin               float32
		wide                   bool
	}{
		{"narrow", 400, 408, 180, 240, false},
		{"below breakpoint", 759, 408, 180, 240, false},
		{"breakpoint", 760, 408, 180, 240, true},
		{"wide", 1100, 600, 180, 240, true},
		{"long label", 800, 408, 450, 450, false},
		{"left minimum", 800, 408, 420, 240, true},
		{"right minimum", 800, 408, 180, 520, true},
		{"short intermediate pass", 400, 100, 180, 240, false},
		{"empty intermediate pass", 0, 0, 180, 240, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := vaulticRecoveryGeometry(tc.width, tc.height, 8, tc.leftMin, 180, tc.rightMin, 220)
			for _, r := range []vaulticPaneRect{a, b} {
				if r.X < 0 || r.Y < 0 || r.W < 0 || r.H < 0 || r.X+r.W > tc.width+0.001 || r.Y+r.H > tc.height+0.001 {
					t.Fatalf("rectangle outside available area: %+v", r)
				}
			}
			if tc.wide {
				if b.Y != 0 || b.X < a.X+a.W || a.W < tc.leftMin || b.W < tc.rightMin {
					t.Fatalf("invalid side-by-side panes: %+v %+v", a, b)
				}
			} else if b.X != 0 || b.Y < a.Y+a.H {
				t.Fatalf("invalid stacked panes: %+v %+v", a, b)
			}
		})
	}
}
