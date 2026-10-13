package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
)

func TestArtistNavigationAndBoundedRender(t *testing.T) {
	m := New(t.Context(), filepath.Join(t.TempDir(), "connection.json"), config.Connection{Mode: "artists"})
	m.height = 24
	m.width = 80
	for i := range 10000 {
		m.artists = append(m.artists, navidrome.Artist{Name: fmt.Sprintf("Artist %05d", i)})
	}
	for range 50 {
		m.Update(tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	}
	if m.selected != 150 {
		t.Fatalf("wheel selection %d", m.selected)
	}
	view := m.View().Content
	if strings.Contains(view, "Artist 00000") || !strings.Contains(view, "Artist 00150") {
		t.Fatal("visible rows don't follow selection")
	}
	if len(view) > 5000 {
		t.Fatalf("rendered full library: %d bytes", len(view))
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if m.selected != 9999 {
		t.Fatal("End didn't reach last artist")
	}
}
func TestAlbumAndQueueKeys(t *testing.T) {
	m := New(t.Context(), filepath.Join(t.TempDir(), "connection.json"), config.Connection{Mode: "artists"})
	m.view = "album"
	m.album = navidrome.Album{Songs: []navidrome.Song{{ID: "first", Title: "First"}, {ID: "second", Title: "Second"}}}
	m.selected = 1
	m.key(tea.KeyPressMsg{Code: 'p', Text: "p"})
	if len(m.queue) != 2 || m.queue[0].ID != "first" {
		t.Fatal("p didn't play full album from beginning")
	}
	m.Update(playbackMsg{generation: m.generation})
	m.key(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if len(m.queue) != 3 || m.queue[2].ID != "second" || m.queueIndex != 0 {
		t.Fatal("a didn't append selected song without replacing playback")
	}
	m.key(tea.KeyPressMsg{Code: 'A', Text: "A"})
	if len(m.queue) != 5 || m.queue[3].ID != "first" {
		t.Fatal("A didn't queue whole album")
	}
	m.view = "queue"
	m.selected = 4
	m.key(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if len(m.queue) != 4 {
		t.Fatal("queue entry not removed")
	}
	m.key(tea.KeyPressMsg{Code: 'c', Text: "c"})
	if len(m.queue) != 1 || m.queue[0].ID != "first" {
		t.Fatal("clearing upcoming disturbed current track")
	}
}
func TestPasswordsAndTerminalControlsAreNotRendered(t *testing.T) {
	m := New(t.Context(), filepath.Join(t.TempDir(), "connection.json"), config.Connection{})
	m.view = "settings"
	m.form[2] = "super secret"
	if strings.Contains(m.View().Content, "super secret") {
		t.Fatal("password rendered")
	}
	m.view = "artists"
	m.artists = []navidrome.Artist{{Name: "evil\x1b]52;c;clipboard\a"}}
	if strings.Contains(m.View().Content, "\x1b]") {
		t.Fatal("metadata terminal escape rendered")
	}
}
func TestPlaybackChangesDoNotInvalidateAlbumQueueRequests(t *testing.T) {
	m := New(t.Context(), filepath.Join(t.TempDir(), "connection.json"), config.Connection{})
	request := m.beginQueueFetch("Loading album")
	m.generation = 3
	m.Update(songsMsg{generation: request, append: true, songs: []navidrome.Song{{ID: "queued"}}})
	if len(m.queue) != 1 || m.busy {
		t.Fatal("track generation invalidated unrelated queue request")
	}
}

func TestPauseReleasesDecoderAndPreservesPosition(t *testing.T) {
	m := New(t.Context(), filepath.Join(t.TempDir(), "connection.json"), config.Connection{})
	m.queue = []navidrome.Song{{ID: "song", Title: "An album track", Duration: 120}}
	m.queueIndex = 0
	m.playing = true
	m.position = 23.5
	m.generation = 1
	command := m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	if command == nil {
		t.Fatal("pause command missing")
	}
	m.Update(command())
	if m.player.PID() != 0 {
		t.Fatal("pause retained decoder")
	}
	if !strings.Contains(m.View().Content, "Paused") || !strings.Contains(m.View().Content, "0:23") {
		t.Fatal("pause position not visible")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeySpace})
	if m.paused || m.position != 23.5 || m.queueIndex != 0 {
		t.Fatal("resume lost track or playback position")
	}
}

func TestLayoutFitsTerminalAcrossViews(t *testing.T) {
	for _, size := range [][2]int{{45, 16}, {80, 24}, {120, 32}, {200, 60}} {
		for _, view := range []string{"artists", "albums", "artist", "album", "queue", "settings", "details"} {
			t.Run(fmt.Sprintf("%s/%dx%d", view, size[0], size[1]), func(t *testing.T) {
				m := New(t.Context(), "", config.Connection{})
				m.width, m.height, m.view = size[0], size[1], view
				long := strings.Repeat("音楽 A very long title ", 30)
				m.artists = []navidrome.Artist{{Name: long, Count: 15}}
				m.albums = []navidrome.Album{{Name: long, Artist: long, Year: 2001}}
				m.album = navidrome.Album{Name: long, Artist: long, Songs: []navidrome.Song{{Title: long, Artist: long}}}
				m.queue = m.album.Songs
				m.queueIndex = 0
				for _, line := range strings.Split(m.View().Content, "\n") {
					if ansi.StringWidth(line) > m.width {
						t.Fatalf("line exceeds terminal: %d", ansi.StringWidth(line))
					}
				}
				if n := len(strings.Split(m.View().Content, "\n")); n > m.height {
					t.Fatalf("%d lines exceed %d", n, m.height)
				}
			})
		}
	}
}

func TestSmallTerminalKeepsSettingsAndHelpReachable(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	m.width, m.height, m.view, m.field = 45, 16, "settings", 2
	if !strings.Contains(m.View().Content, "Password") {
		t.Fatal("focused password field hidden")
	}
	m.help = true
	for range 20 {
		m.key(tea.KeyPressMsg{Code: 'j', Text: "j"})
	}
	if !strings.Contains(m.View().Content, "q quit") {
		t.Fatal("cannot reach final help controls")
	}
}
