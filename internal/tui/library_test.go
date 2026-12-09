package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/navidrome"
)

func TestLibraryProfilesFollowSelection(t *testing.T) {
	m := &Model{view: "artists", queueIndex: -1}
	m.artists = []navidrome.Artist{{Name: "Arc"}, {Name: " aurora"}, {Name: "夜"}}
	m.indexCounts = countArtistInitials(m.artists)
	if m.indexCounts[0] != 2 || m.indexCounts[26] != 1 {
		t.Fatalf("artist index counts %v", m.indexCounts)
	}
	m.selected = 2
	lines := m.sidebar(35, 20)
	for i, line := range lines {
		if ansi.Strip(line) == indexLetters {
			if marker := ansi.Strip(lines[i-1]); strings.Index(marker, "▴") != len(indexLetters)-1 {
				t.Fatalf("expected a marker over #, got %q", marker)
			}
			break
		}
		if i == len(lines)-1 {
			t.Fatal("artist index axis is missing")
		}
	}
	m.selected = 90
	var calls []int
	lines = m.recordProfile("Track lengths", 36, 100, clock, func(i int) int {
		calls = append(calls, i)
		return i + 1
	})
	if len(calls) != 18 || calls[0] != 81 || calls[17] != 98 {
		t.Fatalf("expected a bounded window around track 91, got %v", calls)
	}
	marker := ansi.Strip(lines[len(lines)-3])
	if strings.Index(marker, "▴") != (m.selected-calls[0])*2 {
		t.Fatalf("marker points to the wrong track: %q", marker)
	}
	for _, line := range lines {
		if textWidth(line) > 36 {
			t.Fatalf("profile exceeded its column: %q", line)
		}
	}
}
