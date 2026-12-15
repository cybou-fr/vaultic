package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Two stable result panes reflow inside the vertically scrolling Restore
// page. The minimum width never requires the two-column presentation.
// Reserve stacked height even in wide mode so a narrow resize cannot
// clip the second list before the parent remeasures the layout.
type vaulticRecoveryPaneLayout struct{}

func (vaulticRecoveryPaneLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	size := fyne.NewSize(0, 0)
	count := 0
	for _, obj := range objects {
		if !obj.Visible() {
			continue
		}
		minimum := obj.MinSize()
		size.Width = max(size.Width, minimum.Width)
		size.Height += minimum.Height
		count++
	}
	if count > 1 {
		size.Height += theme.Padding() * float32(count-1)
	}
	return size
}

func (vaulticRecoveryPaneLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	var visible []fyne.CanvasObject
	for _, obj := range objects {
		if obj.Visible() {
			visible = append(visible, obj)
		}
	}
	switch len(visible) {
	case 0:
		return
	case 1:
		visible[0].Move(fyne.NewPos(0, 0))
		visible[0].Resize(size)
	case 2:
		a, b := visible[0].MinSize(), visible[1].MinSize()
		left, right := vaulticRecoveryGeometry(size.Width, size.Height, theme.Padding(), a.Width, a.Height, b.Width, b.Height)
		for i, rect := range []vaulticPaneRect{left, right} {
			visible[i].Move(fyne.NewPos(rect.X, rect.Y))
			visible[i].Resize(fyne.NewSize(rect.W, rect.H))
		}
	}
}
