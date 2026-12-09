package tui

import (
	"slices"
	"testing"

	"sleeve-tui/internal/player"
)

func TestLavaReactsAcrossTerminalSizes(t *testing.T) {
	for _, size := range [][2]int{{64, 15}, {24, 4}, {10, 1}} {
		var v visualizer
		draw := func() []dotCell {
			c := newDotCanvas(size[0], size[1])
			v.lava(c)
			return c.cells
		}
		empty := draw()
		frame := player.VisualFrame{Ready: true}
		v.sample(frame)
		if !slices.Equal(empty, draw()) {
			t.Fatalf("%v: silence should be blank", size)
		}

		frame.Bands[1], frame.Left = .8, .9
		v.sample(frame)
		left := draw()
		if slices.Equal(empty, left) || !slices.Equal(left, draw()) {
			t.Fatalf("%v: expected a stable, visible bass-driven shape", size)
		}
		v.frame.Left, v.frame.Right = 0, .9
		right := draw()
		if slices.Equal(left, right) {
			t.Fatalf("%v: channel balance should move the liquid", size)
		}
		v.frame.Bands[15] = 1
		if slices.Equal(right, draw()) {
			t.Fatalf("%v: high frequencies should release small beads", size)
		}
	}
}
