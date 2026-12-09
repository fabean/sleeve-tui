package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
	"sleeve-tui/internal/player"
)

func TestMeasuredLevelsAndHistory(t *testing.T) {
	v := visualizer{mode: modeSpectrum}
	frame := player.VisualFrame{Ready: true, Left: 1}
	frame.Bands[0] = 1
	v.sample(frame)
	lines := v.chart(16, 4, currentStyles())
	for _, line := range lines {
		if ansi.Strip(line) != "█"+strings.Repeat(" ", 15) {
			t.Fatalf("bass column: %q", line)
		}
	}
	frame.Bands[0], frame.Bands[15] = 0, 1
	v.sample(frame)
	v.mode = modeSpectrogram
	lines = v.chart(16, 2, currentStyles())
	if !strings.HasPrefix(ansi.Strip(lines[0]), "█") || !strings.HasSuffix(ansi.Strip(lines[1]), "█") {
		t.Fatal("newest frequency measurement should be on the bottom row")
	}
	for range 100 {
		v.sample(frame)
	}
	if v.count != len(v.history) {
		t.Fatal("unbounded frequency history")
	}
	v.mode = modeStereo
	meters := ansi.Strip(strings.Join(v.chart(16, 2, currentStyles()), "\n"))
	if !strings.Contains(meters, "L ▰") || !strings.Contains(meters, "R ·") {
		t.Fatalf("expected independent left and right levels: %q", meters)
	}
}

func TestPlayerReturnsToLibrarySelection(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	m.view = "album"
	m.album.Songs = make([]navidrome.Song, 120)
	m.selected, m.top = 84, 72
	m.openPanel("details")
	m.openPanel("queue")
	m.closePanel()
	if m.view != "album" || m.selected != 84 || m.top != 72 {
		t.Fatalf("lost album location: %s row %d top %d", m.view, m.selected, m.top)
	}
}
