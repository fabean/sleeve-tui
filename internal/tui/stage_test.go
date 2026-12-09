package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
)

func TestSceneSelectionAndFocusKeepLibraryPosition(t *testing.T) {
	for _, size := range [][2]int{{38, 12}, {80, 24}, {120, 32}} {
		m := New(t.Context(), "", config.Connection{})
		m.width, m.height = size[0], size[1]
		m.view, m.status = "album", ""
		m.album.Songs = make([]navidrome.Song, 30)
		m.selected, m.top = 18, 17
		m.queue, m.queueIndex = m.album.Songs[:1], 0
		send := func(r rune) { m.Update(tea.KeyPressMsg{Code: r, Text: string(r)}) }
		send('m')
		if !m.sceneMenu || m.view != "details" {
			t.Fatal("choose from the library")
		}
		send('8')
		if m.sceneMenu || m.visual.mode != modeStereo || m.view != "details" {
			t.Fatal("choose the last scene directly")
		}
		send('v')
		send('V')
		if m.visual.mode != modeStereo {
			t.Fatal("cycle across the ends of the list")
		}
		send('f')
		if !m.focus {
			t.Fatal("focus did not open")
		}
		lines := strings.Split(ansi.Strip(m.View().Content), "\n")
		if len(lines) != m.height {
			t.Fatalf("focus at %v used %d rows", size, len(lines))
		}
		for _, line := range lines {
			if textWidth(line) > m.width {
				t.Fatalf("line overflowed %v", size)
			}
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.focus || m.view != "details" {
			t.Fatal("first escape returns to deck")
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.view != "album" || m.selected != 18 {
			t.Fatal("second escape restores library selection")
		}
	}
}

func TestClickVisibleSceneAtBothSizes(t *testing.T) {
	for _, width := range []int{45, 120} {
		m := New(t.Context(), "", config.Connection{})
		m.width, m.height, m.view, m.status = width, 28, "details", ""
		if width < 85 {
			m.sceneMenu = true
		}
		m.Update(clickOn(t, m, "Strange Attractor"))
		if m.visual.mode != modeOrbit || m.sceneMenu || m.view != "details" {
			t.Fatal("click missed scene")
		}
	}
}
