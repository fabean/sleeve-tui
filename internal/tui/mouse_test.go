package tui

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
)

func clickOn(t *testing.T, m *Model, target string) tea.MouseClickMsg {
	t.Helper()
	for y, row := range strings.Split(ansi.Strip(m.View().Content), "\n") {
		if index := strings.Index(row, target); index >= 0 {
			x := textWidth(row[:index]) + textWidth(target)/2
			return tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}
		}
	}
	t.Fatalf("target %q missing from view", target)
	return tea.MouseClickMsg{}
}

func TestMouseUsesVisibleRowsAndTabs(t *testing.T) {
	for _, size := range [][2]int{{45, 16}, {80, 24}, {120, 32}, {200, 60}} {
		t.Run(fmt.Sprint(size[0]), func(t *testing.T) {
			m := New(t.Context(), "", config.Connection{})
			m.width, m.height, m.view = size[0], size[1], "album"
			for i := range 100 {
				m.album.Songs = append(m.album.Songs, navidrome.Song{
					ID: fmt.Sprint(i), Title: fmt.Sprintf("Song %02d", i),
				})
			}
			m.selected, m.top = 23, 20
			target := clickOn(t, m, "Song 21")
			now := time.Now()
			if cmd := m.click(target, now); cmd != nil || m.selected != 21 || len(m.queue) > 0 {
				t.Fatal("single click must select the visible row")
			}
			if cmd := m.click(target, now.Add(500*time.Millisecond)); cmd != nil || len(m.queue) > 0 {
				t.Fatal("two slow clicks must not open the row")
			}
			if cmd := m.click(target, now.Add(600*time.Millisecond)); cmd == nil || m.queue[0].ID != "21" {
				t.Fatal("double click must play the selected track")
			}
			m.Update(playbackMsg{generation: m.generation})
			m.Update(clickOn(t, m, "3 Queue"))
			if m.view != "queue" {
				t.Fatal("queue tab did not open")
			}
			m.Update(clickOn(t, m, "4 Player"))
			if m.view != "details" {
				t.Fatal("player tab did not open")
			}
			m.Update(clickOn(t, m, "2 Albums"))
			if m.mode != "albums" || !m.busy {
				t.Fatal("album tab did not browse Albums")
			}
		})
	}
}

func TestMouseSeekUsesOnlyTheRenderedBar(t *testing.T) {
	for _, width := range []int{45, 80, 120, 200} {
		m := New(t.Context(), "", config.Connection{})
		m.width, m.height = width, 27
		m.queue = []navidrome.Song{{ID: "one", Duration: 721}}
		m.queueIndex, m.position, m.playing, m.paused = 0, 12, true, true

		for _, tc := range []struct {
			point   string
			seconds float64
		}{{"before", 12}, {"start", 0}, {"end", 721}, {"after", 721}, {"mid", 0}} {
			// The elapsed label can gain a digit after a seek, moving both
			// endpoints. Hit the current frame, as a terminal user would.
			msg := clickOn(t, m, "12:01")
			line := strings.Split(ansi.Strip(m.View().Content), "\n")[msg.Y]
			left := textWidth(line[:strings.IndexAny(line, "━─")])
			right := textWidth(line[:strings.LastIndex(line, "  12:01")]) - 1
			switch tc.point {
			case "before":
				msg.X = left - 1
			case "start":
				msg.X = left
			case "end":
				msg.X = right
			case "after":
				msg.X = right + 1
			case "mid":
				m.paused = false
				msg.X = left + (right-left)/2
				tc.seconds = 721 * float64(msg.X-left) / float64(right-left)
			}
			_, cmd := m.Update(msg)
			if math.Abs(m.position-tc.seconds) > 0.001 || (cmd == nil) != m.paused || m.player.PID() != 0 {
				t.Fatalf("width %d, %s: seek moved to %v, want %v", width, tc.point, m.position, tc.seconds)
			}
		}
	}
}

func TestMouseIgnoresModalViewsAndSidebar(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	m.width, m.height = 180, 32
	m.artists = []navidrome.Artist{{Name: "Alpha"}, {Name: "Beta"}}
	m.selected = 1
	now := time.Now()
	row := clickOn(t, m, "Alpha")
	side := clickOn(t, m, "Artists by initial")
	side.Y = row.Y
	if cmd := m.click(side, now); m.selected != 1 || cmd != nil {
		t.Fatal("sidebar changed the library selection")
	}
	queue := clickOn(t, m, "3 Queue")
	m.help = true
	m.click(queue, now)
	m.click(row, now)
	m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.helpOffset == 0 {
		t.Fatal("wheel did not scroll help")
	}
	if m.view != "artists" || m.selected != 1 || !m.help {
		t.Fatal("click escaped help")
	}
	m.help, m.searching = false, true
	m.click(queue, now)
	if m.view != "artists" || !m.searching {
		t.Fatal("click escaped search input")
	}
	m.searching, m.view = false, "settings"
	m.click(queue, now)
	if m.view != "settings" {
		t.Fatal("click escaped connection form")
	}
}
