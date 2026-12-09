package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/navidrome"
)

func TestPageTitleResolvesTopDownAndHoldsEachLetter(t *testing.T) {
	const name = "AMBIENT MUSIC"
	const rows = 4
	for row := 0; row < rows; row++ {
		previous := ""
		for frame := 1; frame <= pageFrames; frame++ {
			got := pageTitle(name, len(name), row, rows, frame)
			if len(got) != len(name) || got[7] != ' ' {
				t.Fatalf("frame %d changed spacing: %q", frame, got)
			}
			for x := range len(name) {
				if name[x] == ' ' {
					continue
				}
				if frame == 1 && got[x] == name[x] {
					t.Fatal("first frame already resolved a letter")
				}
				if previous != "" && previous[x] == name[x] && got[x] != name[x] {
					t.Fatalf("row %d cell %d scrambled after settling", row, x)
				}
			}
			if frame == pageFrames && got != name {
				t.Fatalf("last frame is %q", got)
			}
			previous = got
		}
	}
	if pageTitle(name, len(name), 0, rows, 5) != name || pageTitle(name, len(name), rows-1, rows, 5) == name {
		t.Fatal("the last row must resolve later than the first")
	}
}

func TestPageTitlePreservesGraphemeCellsAndPadding(t *testing.T) {
	const name = "夜 \x1b👩‍🎤　e\u0301"
	final := cell(name, 16)
	for frame := 0; frame <= pageFrames; frame++ {
		line := pageTitle(name, 16, 1, 3, frame)
		if textWidth(line) != 16 || strings.Contains(line, "\x1b") || !strings.HasSuffix(line, "        ") {
			t.Fatalf("frame %d: %q", frame, line)
		}
		// The full-width space follows the two-cell CJK and emoji glyphs
		// and the intervening single-cell space.
		start, _, found := strings.Cut(line, "　")
		if !found || textWidth(start) != 5 {
			t.Fatalf("misaligned full-width space on frame %d: %q", frame, line)
		}
		if (frame == 0 || frame == pageFrames) && line != final {
			t.Fatalf("changed source text: %q", line)
		}
	}
	if pageTitle(name, 0, 0, 1, 1) != "" || pageTitle(name, 3, 0, 1, pageFrames) != cell(name, 3) {
		t.Fatal("clipped titles do not match settled layout")
	}
}

func TestLibraryRevealUsesVisibleRowsAndKeepsMetadata(t *testing.T) {
	m := &Model{view: "album", queueIndex: -1, top: 20, selected: 20}
	for i := 0; i < 100; i++ {
		m.album.Songs = append(m.album.Songs, navidrome.Song{Title: "Hidden", Track: i + 1, Duration: 125})
	}
	m.album.Songs[20].Title = "First visible"
	m.album.Songs[21].Title = "Second visible"
	m.album.Songs[22].Title = "Last visible"
	m.motion.pageFrame = 5
	lines := m.libraryLines(54, 4)
	if len(lines) != 4 || strings.Contains(ansi.Strip(strings.Join(lines, "\n")), "Hidden") {
		t.Fatal("rendered rows outside the viewport")
	}
	header := ansi.Strip(lines[0])
	first, last := ansi.Strip(lines[1]), ansi.Strip(lines[3])
	if !strings.Contains(header, "Track") || !strings.Contains(first, "First visible") || strings.Contains(last, "Last visible") {
		t.Fatalf("reveal was timed against total collection size instead of viewport: %q", lines)
	}
	if !strings.Contains(last, "23 ") || !strings.HasSuffix(last, "2:05") {
		t.Fatalf("scrambled track metadata: %q", last)
	}
	m.motion.pageFrame = 0
	if !strings.Contains(ansi.Strip(m.libraryLines(54, 4)[3]), "Last visible") {
		t.Fatal("interruption did not restore title immediately")
	}
}
