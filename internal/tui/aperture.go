package tui

import "strings"

const apertureFrames = 11

// Open the existing screen in place. Only the mask and its stationary beam are
// drawn here; content keeps its final coordinates throughout the transition.
func apertureLines(lines []string, width, frame int, p themeStyles) []string {
	if frame <= 0 || frame >= apertureFrames || width < 1 || len(lines) == 0 {
		return lines
	}
	height := len(lines)
	out := make([]string, height)
	blank := styled(p.paper, strings.Repeat(" ", width))
	for y := range out {
		out[y] = blank
	}
	center := height / 2
	if frame <= 3 {
		span := [...]int{1, min(8, max(1, width/4)), max(1, width-4)}[frame-1]
		glyph := "─"
		if span == 1 {
			glyph = "•"
		}
		left := (width - span) / 2
		beam := p.Strong(strings.Repeat(glyph, span))
		out[center] = styled(p.paper, strings.Repeat(" ", left)+beam+strings.Repeat(" ", width-left-span))
		return out
	}

	visible := height
	if frame <= 8 {
		percent := [...]int{8, 20, 39, 63, 87}[frame-4]
		visible = max(1, height*percent/100)
	}
	top := center - visible/2
	for y := top; y < top+visible; y++ {
		line := lines[y]
		// Monochrome views may omit trailing spaces.
		if p.paper == "" {
			line = fit(line, width)
		} else if (frame == 9 && y == height*2/3) || (frame == 10 && y == height*5/6) {
			line = styled("2", line)
		}
		out[y] = line
	}
	return out
}
