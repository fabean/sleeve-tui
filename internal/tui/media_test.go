package tui

import (
	"testing"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/media"
	"sleeve-tui/internal/navidrome"
)

func TestMediaKeysDuringSearch(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	d := &DesktopPlayer{Model: m}
	m.searching = true
	m.searchInput = "Query"
	m.queue = []navidrome.Song{{ID: "a", Title: "First"}, {ID: "b", Title: "Second"}}
	m.playing = true
	m.paused = true
	m.queueIndex = 0

	_, cmd := d.Update(media.Command{Action: "Next"})
	if cmd != nil || m.playing && !m.paused || m.queueIndex != 1 || m.player.PID() != 0 {
		t.Fatal("skipping a paused song started or changed the decoder")
	}
	if s := d.MediaState(); s.Status != "Paused" || s.Track.Title != "Second" || !s.CanPrevious || s.CanNext {
		t.Fatalf("incorrect media state: %+v", s)
	}
	_, cmd = d.Update(media.Command{Action: "Pause"})
	if cmd != nil {
		t.Fatal("pausing a paused track should do nothing")
	}
	_, cmd = d.Update(media.Command{Action: "Play"})
	if cmd == nil || !m.playing || m.paused {
		t.Fatal("media key did not resume playback")
	}
	if !m.searching || m.searchInput != "Query" {
		t.Fatal("transport key changed search input")
	}
}

func TestMediaPausePublishesFinalPosition(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	defer m.Close()
	m.queue = []navidrome.Song{{ID: "track"}}
	m.queueIndex, m.playing, m.position = 0, true, 3
	d := &DesktopPlayer{Model: m}
	d.Update(media.Command{Action: "Pause"})
	if d.MediaState().Status != "Playing" || m.playbackState() != "Pausing" {
		t.Fatal("pause was reported complete before the decoder returned its playhead")
	}
	d.Update(pauseMsg{generation: m.generation, position: 3.75})
	if s := d.MediaState(); s.Status != "Paused" || s.Position != 3_750_000 {
		t.Fatalf("expected final paused position, got %+v", s)
	}
}
