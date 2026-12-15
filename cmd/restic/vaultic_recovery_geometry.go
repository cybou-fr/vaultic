package main

// Use a content-width breakpoint, not a physical screen width. Respect
// both pane minima, including the longer labels in either language.
const vaulticRecoveryWideWidth float32 = 760

type vaulticPaneRect struct {
	X, Y, W, H float32
}

// The available height is independent of the width mode. A scrolling
// parent can measure a safe minimum without a resize/refresh feedback
// loop. Wide windows use the reserved height for taller result lists.
func vaulticRecoveryGeometry(width, height, gap, leftWidth, leftHeight, rightWidth, rightHeight float32) (vaulticPaneRect, vaulticPaneRect) {
	width, height, gap = max(0, width), max(0, height), max(0, gap)
	if width >= max(vaulticRecoveryWideWidth, leftWidth+rightWidth+gap) {
		usable := width - gap
		left := min(usable-rightWidth, max(leftWidth, usable*0.42))
		return vaulticPaneRect{W: left, H: height},
			vaulticPaneRect{X: left + gap, W: usable - left, H: height}
	}
	// The parent normally supplies the stacked minimum height. Clamp
	// defensively if a layout pass is temporarily smaller.
	gap = min(gap, height)
	usable := height - gap
	extra := max(0, usable-leftHeight-rightHeight)
	top := min(usable, leftHeight+extra/2)
	return vaulticPaneRect{W: width, H: top},
		vaulticPaneRect{Y: top + gap, W: width, H: usable - top}
}
