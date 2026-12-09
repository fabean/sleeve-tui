package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const pageFrames = 10

// Like the journal's article reveal, each glyph has a fixed settling frame.
// Delay follows the row's position *in the viewport*, with a little stagger
// along the row. A resolved glyph stays still as the wave moves down.
func pageTitle(title string, width, row, rows, frame int) string {
	if frame <= 0 || frame >= pageFrames || row < 0 || row >= rows {
		return cell(title, width)
	}
	text := clip(clean(title), width)
	start := 2 + row*(pageFrames-4)/max(1, rows-1)
	const symbols = "01:+=/\\<>[]{}"
	var out strings.Builder
	x := 0
	for text != "" {
		glyph, cells := ansi.FirstGraphemeCluster(text, ansi.GraphemeWidth)
		settle := start + (x*17+row*29)%3
		if frame >= settle || cells == 0 || strings.TrimSpace(glyph) == "" {
			out.WriteString(glyph)
		} else {
			for dx := range cells {
				out.WriteByte(symbols[(x*3+row*7+frame*5+dx)%len(symbols)])
			}
		}
		text = text[len(glyph):]
		x += cells
	}
	out.WriteString(strings.Repeat(" ", max(0, width-x)))
	return out.String()
}
