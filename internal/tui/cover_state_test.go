package tui

import (
	"image"
	"strconv"
	"testing"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
)

func TestCoverSelectionAndConnectionChanges(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	defer m.Close()
	m.width, m.height, m.view = 120, 36, "albums"
	m.albums = []navidrome.Album{{Name: "First", CoverArt: "a"}, {Name: "Second", CoverArt: "b"}}
	first := m.syncCover(nil)
	s := &m.covers
	if first == nil || s.id != "a" || m.syncCover(nil) != nil {
		t.Fatal("expected one thumbnail request for the selected album")
	}
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	late := coverResult{s.gen, "a", img}
	m.selected = 1
	if m.syncCover(nil) == nil || first() != nil {
		t.Fatal("selection should cancel a pending request before its debounce finishes")
	}
	m.receiveCover(late)
	if s.current.img != nil || len(s.entries) != 0 {
		t.Fatal("a stale response supplied the new selection with the previous cover")
	}
	m.receiveCover(coverResult{s.gen, "b", img})
	lines := m.coverLines(20, 10)
	if len(lines) == 0 || &lines[0] != &m.coverLines(20, 10)[0] {
		t.Fatal("repainting the same thumbnail repeated the conversion")
	}
	m.width = 80
	m.syncCover(nil)
	if s.id != "" || s.cancel != nil || len(m.coverLines(20, 10)) != 0 {
		t.Fatal("hidden sidebar kept the cover active")
	}
	m.width = 120
	if m.syncCover(nil) != nil || s.current.img != img {
		t.Fatal("returning to the sidebar should reuse the cached cover")
	}
	m.client.Close()
	m.client = navidrome.New(config.Connection{})
	if m.syncCover(nil) == nil || s.current.img != nil || len(s.entries) != 0 {
		t.Fatal("a different connection must fetch its own cover, even for the same ID")
	}
}

func TestCoverCacheBoundAndRetry(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	defer m.Close()
	m.view, m.coverOpen = "album", true
	img := image.NewGray(image.Rect(0, 0, 2, 2))
	s := &m.covers
	for i := range 7 {
		m.album.CoverArt = strconv.Itoa(i)
		m.syncCover(nil)
		m.receiveCover(coverResult{s.gen, s.id, img})
	}
	if len(s.entries) != 6 || s.entries[0].id != "1" {
		t.Fatal("oldest cover was not evicted")
	}
	m.album.CoverArt = "1"
	if m.syncCover(nil) != nil || s.entries[5].id != "1" {
		t.Fatal("returning to an album did not refresh its cache entry")
	}
	m.album.CoverArt = "missing"
	m.syncCover(nil)
	m.receiveCover(coverResult{s.gen, s.id, nil})
	m.coverOpen = false
	m.syncCover(nil)
	m.coverOpen = true
	if m.syncCover(nil) != nil || s.current.failedAt.IsZero() {
		t.Fatal("reopening a failed cover immediately should reuse its failure state")
	}
	m.retryCover()
	if m.syncCover(nil) == nil || !s.current.failedAt.IsZero() {
		t.Fatal("manual retry did not schedule a fresh request")
	}
}

func TestQueueCoverMatchesEnlargedCover(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	defer m.Close()
	m.width, m.height, m.view = 120, 36, "queue"
	m.queue = []navidrome.Song{{Album: "Playing", CoverArt: "a"}, {Album: "Selected", CoverArt: "b"}}
	m.queueIndex, m.selected = 0, 1
	if got := m.coverTarget().id; got != "b" {
		t.Fatalf("queue thumbnail shows %q, want selected b", got)
	}
	m.Update(tea.KeyPressMsg{Code: 'z', Text: "z"})
	if !m.coverOpen || m.coverTarget().id != "b" {
		t.Fatal("zoom opened a different cover")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.coverOpen || m.selected != 1 {
		t.Fatal("closing zoom lost the queue selection")
	}
	m.view, m.focus = "details", true
	m.Update(tea.KeyPressMsg{Code: 'z', Text: "z"})
	if !m.coverOpen || m.coverTarget().id != "a" {
		t.Fatal("player zoom should follow the playing track")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.focus || m.coverOpen || m.wantsCover() {
		t.Fatal("closing player zoom should restore the focused visualizer")
	}
}
