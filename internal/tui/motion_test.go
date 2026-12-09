package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
)

func TestConsoleOpeningAndNavigation(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	m.appearance.Theme = config.HackerTheme
	m.motion.powerPending = true
	m.Update(resultMsg{view: "artists", artists: []navidrome.Artist{{Name: "Chromatics"}, {Name: "Lush"}}})
	if m.motion.apertureFrame != 1 || !strings.Contains(ansi.Strip(m.View().Content), "•") {
		t.Fatal("expected startup beam")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if m.selected != 1 || m.motion.apertureFrame != 0 || m.motion.interval != chromeInterval {
		t.Fatal("first input should reveal the index and select the next artist")
	}
	for range 8 {
		m.Update(motionTick{m.motion.generation})
		if !strings.Contains(ansi.Strip(m.rowText(1, 40)), "Lush") {
			t.Fatal("index titles must remain readable")
		}
	}
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	old := m.motion.chromeFrame
	m.Update(motionTick{m.motion.generation})
	if m.motion.interval != 0 || m.motion.chromeFrame != old {
		t.Fatal("decorative clock should stop in search")
	}
}

func TestPageRevealInterruptAndStaleTimer(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	m.appearance.Theme = config.HackerTheme
	m.view = "artist"
	m.Update(resultMsg{view: "album", album: navidrome.Album{Songs: []navidrome.Song{{Title: "Out of Sight"}, {Title: "Still Water"}}}})
	if m.motion.pageFrame != 1 || m.motion.interval != revealInterval {
		t.Fatal("opening an album should decode the track list")
	}
	old := motionTick{m.motion.generation}
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.selected != 1 || m.motion.pageFrame != 0 || m.motion.interval != 0 {
		t.Fatal("wheel should skip and scroll immediately")
	}
	m.Update(old)
	if m.motion.pageFrame != 0 {
		t.Fatal("stale timer woke canceled page")
	}
	m.Update(resultMsg{view: "artist", albums: []navidrome.Album{{Name: "One"}}})
	if m.motion.pageFrame != 0 {
		t.Fatal("back navigation should show the discography immediately")
	}
	m.Update(resultMsg{view: "album", album: navidrome.Album{Songs: []navidrome.Song{{Title: "Still Water"}}}})
	m.Update(old)
	if m.motion.pageFrame != 1 {
		t.Fatal("old timer advanced new album")
	}
	for range pageFrames {
		m.Update(motionTick{m.motion.generation})
	}
	if m.motion.pageFrame != 0 || m.motion.interval != 0 {
		t.Fatal("settled album must release its motion timer")
	}
}

func TestConsoleMotionPreferenceAndPreview(t *testing.T) {
	for _, pref := range []config.Appearance{{Theme: config.DefaultTheme}, {Theme: config.HackerTheme, ReducedMotion: true}} {
		m := New(t.Context(), "", config.Connection{})
		m.appearance = pref
		m.Update(resultMsg{view: "artist", albums: []navidrome.Album{{Name: "Chromatics"}}})
		if m.motion.interval != 0 || m.motion.pageFrame != 0 {
			t.Fatalf("animated with preference %#v", pref)
		}
	}
	m := New(t.Context(), "", config.Connection{})
	m.artists = []navidrome.Artist{{Name: "Yellow Magic Orchestra"}}
	send := func(ch rune) { m.Update(tea.KeyPressMsg{Code: ch, Text: string(ch)}) }
	send('t')
	send('2')
	if m.motion.pageFrame != 1 || strings.Contains(ansi.Strip(m.View().Content), "Yellow Magic Orchestra") {
		t.Fatal("theme preview should demonstrate the reveal")
	}
	send('a')
	if m.motion.interval != 0 || !strings.Contains(ansi.Strip(m.View().Content), "Yellow Magic Orchestra") {
		t.Fatal("motion toggle should settle the preview immediately")
	}
}
