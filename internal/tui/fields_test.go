package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/player"
)

func TestFieldScenesFollowTheMusic(t *testing.T) {
	for _, mode := range []int{modeTunnel, modePrism} {
		t.Run(visualModes[mode], func(t *testing.T) {
			v := visualizer{mode: mode}
			frame := player.VisualFrame{Ready: true, Left: .7, Right: .7}
			frame.Bands[2] = .9
			v.sample(frame)
			draw := func() string {
				return ansi.Strip(strings.Join(v.chart(64, 14, currentStyles()), "\n"))
			}
			bass := draw()
			if strings.TrimSpace(bass) == "" || draw() != bass {
				t.Fatal("an audible frame should draw a stable scene between samples")
			}
			// Keep phase and broadband energy identical; the frequency mix
			// alone should reshape the monochrome geometry.
			v.frame.Bands[2], v.frame.Bands[13] = 0, .9
			treble := draw()
			if bass == treble {
				t.Fatal("changing the band mix did not change the shape")
			}
			for range 10 {
				v.sample(v.frame)
			}
			if draw() == treble {
				t.Fatal("the scene did not move during a sustained note")
			}

			phase := v.phase
			v.sample(player.VisualFrame{Ready: true})
			if strings.TrimSpace(draw()) != "" || phase != v.phase {
				t.Fatal("silence should clear and settle the scene")
			}
		})
	}
}

func TestFieldScenesFitTheirViewport(t *testing.T) {
	v := visualizer{frame: player.VisualFrame{Ready: true, Left: 1, Right: .4}}
	v.frame.Bands[8] = .8
	for _, mode := range []int{modeTunnel, modePrism} {
		v.mode = mode
		for _, size := range [][2]int{{1, 1}, {23, 5}, {96, 18}, {152, 3}} {
			width, height := size[0], size[1]
			lines := v.chart(width, height, currentStyles())
			if len(lines) != height || slices.ContainsFunc(lines, func(s string) bool {
				return ansi.StringWidth(s) != width
			}) {
				t.Fatalf("%s did not fit %d×%d", visualModes[mode], width, height)
			}
		}
	}
}
