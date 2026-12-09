package tui

import (
	"slices"
	"testing"

	"sleeve-tui/internal/player"
)

func TestTerrainKeepsTransientsBetweenRidges(t *testing.T) {
	var v visualizer
	quiet := player.VisualFrame{Ready: true}
	hit := quiet
	hit.Bands[7] = 1
	draw := func() []dotCell {
		canvas := newDotCanvas(42, 10)
		v.terrain(canvas)
		return canvas.cells
	}
	empty := draw()
	v.sample(quiet)
	v.sample(hit)
	front := draw()
	for range 17 {
		v.sample(quiet)
	}
	distant := draw()
	if slices.Equal(empty, distant) || slices.Equal(front, distant) {
		t.Fatal("a brief attack should travel from the foreground toward the horizon")
	}
	for range len(v.history) - 17 {
		v.sample(quiet)
	}
	if !slices.Equal(empty, draw()) {
		t.Fatal("the attack should leave the landscape when its measurement expires")
	}
}

func TestOrbitFollowsStereoAndMeasuredEnergy(t *testing.T) {
	var v visualizer
	draw := func() []dotCell {
		canvas := newDotCanvas(32, 6)
		v.orbit(canvas)
		return canvas.cells
	}
	empty := draw()
	frame := player.VisualFrame{Ready: true, Left: .9}
	frame.Bands[1], frame.Bands[14] = .7, .4
	v.sample(frame)
	left := draw()
	if slices.Equal(empty, left) || !slices.Equal(left, draw()) {
		t.Fatal("a measured frame should produce stable visible trajectories")
	}
	v.frame.Left, v.frame.Right = v.frame.Right, v.frame.Left
	right := draw()
	if slices.Equal(left, right) {
		t.Fatal("stereo balance should steer the particles")
	}
	for range 6 {
		v.sample(v.frame)
	}
	if slices.Equal(right, draw()) {
		t.Fatal("new audible samples should advance the particles")
	}
	v.sample(player.VisualFrame{Ready: true})
	if !slices.Equal(empty, draw()) {
		t.Fatal("silence should have no active particles")
	}
}
