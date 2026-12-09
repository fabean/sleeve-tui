package tui

import (
	"fmt"
	"math"
	"strings"

	"sleeve-tui/internal/navidrome"
)

// These captions describe the inputs or axes the listener is actually seeing.
var sceneCaptions = [...]string{
	"Bass depth   ·   Treble glints", "Sixfold mirrors   ·   Stereo spread",
	"Frequency →   ·   History ↑", "Spectral trails   ·   Stereo tilt",
	"Bass swell   ·   Stereo drift",
}

func (m *Model) visualLegend(width int) string {
	p := m.ink()
	switch m.visual.mode {
	case modeSpectrum, modeSpectrogram:
		return p.Muted(pair("40 Hz", "13.5 kHz", width))
	case modeStereo:
		return p.Muted(pair("Left / right", "RMS", width))
	default:
		return p.Muted(clip(sceneCaptions[m.visual.mode], width))
	}
}

type sceneLayout struct{ plot, rackX, rackWidth, first, top, visible int }

func (m *Model) sceneLayout(width, height int) sceneLayout {
	l := sceneLayout{plot: width}
	switch {
	case width >= 85 && height >= 10:
		l.rackWidth = 23
		l.plot = width - l.rackWidth - 4
		l.rackX = l.plot + 4
	case m.sceneMenu:
		l.rackWidth = width
		l.plot = 0
	default:
		return l
	}
	l.first = min(2, max(0, height-1))
	l.visible = min(len(visualModes), height-l.first)
	l.top = min(max(0, m.visual.mode-l.visible/2), len(visualModes)-l.visible)
	return l
}

func (l sceneLayout) sceneAt(x, y int) int {
	if l.rackWidth == 0 || x < l.rackX || x >= l.rackX+l.rackWidth || y < l.first || y >= l.first+l.visible {
		return -1
	}
	return y - l.first + l.top
}

func (m *Model) sceneRack(layout sceneLayout, height int) []string {
	p := m.ink()
	width := layout.rackWidth
	lines := make([]string, height)
	label := "Visualizers"
	if m.sceneMenu {
		label = "Choose a visualizer"
	}
	lines[0] = p.Strong(label)
	for row := 0; row < layout.visible; row++ {
		i := row + layout.top
		number := fmt.Sprintf("%02d", i+1)
		title := visualModes[i]
		entry := p.Muted("  "+number+"  ") + title
		if i == m.visual.mode {
			entry = m.selectionRow(number+"  "+title, width)
		}
		lines[layout.first+row] = entry
	}
	y := layout.first + layout.visible + 1
	if !m.sceneMenu && layout.plot > 0 && height-y >= 5 {
		thumb := m.coverThumbnail(width, min(12, height-y))
		copy(lines[y:], thumb)
		y += len(thumb)
	}
	if height >= y+4 {
		lines[y+1] = p.Muted("Output")
		lines[y+2] = p.stereoMeter("L", m.visual.frame.Left, width)
		lines[y+3] = p.stereoMeter("R", m.visual.frame.Right, width)
	}
	return lines
}

func centered(s string, width int) string {
	s = clip(s, width)
	return strings.Repeat(" ", max(0, (width-textWidth(s))/2)) + s
}

func (m *Model) plot(width, height int) []string {
	p := m.ink()
	if m.visual.frame.Ready {
		return m.visual.chart(width, height, p)
	}
	lines := make([]string, height)
	if height < 1 {
		return lines
	}
	msg := "Choose a track to start listening."
	if _, ok := m.currentTrack(); ok {
		msg = "Play to see the visualizer."
		if m.playing && !m.paused {
			msg = "Waiting for audio…"
		}
	}
	if height >= 8 {
		// A stationary record identifies the idle deck, even without a theme.
		c := newDotCanvas(width, height-2)
		r := float64(min(c.height, c.width)) * .44
		cx, cy := float64(c.width-1)/2, float64(c.height-1)/2
		for i, ratio := range [...]float64{1, .93, .80, .70, .37, .10} {
			steps := max(16, int(2*math.Pi*r*ratio))
			for j := range steps {
				a := 2 * math.Pi * float64(j) / float64(steps)
				s, co := math.Sincos(a)
				ink := 0
				if i == 0 || i == 4 {
					ink = 2
				}
				if i == 5 {
					ink = 4
				}
				c.dot(int(math.Round(cx+r*ratio*co)), int(math.Round(cy+r*ratio*s)), ink)
			}
		}
		copy(lines, c.rows(p))
		lines[height-1] = centered(p.Muted(msg), width)
	} else {
		lines[height/2] = centered(p.Muted(msg), width)
	}
	return lines
}

func (m *Model) playerView(width, height int) []string {
	p := m.ink()
	l := m.sceneLayout(width, height)
	if l.plot == 0 {
		return m.sceneRack(l, height)
	}
	plotWidth := l.plot
	lines := make([]string, height)
	name := visualModes[m.visual.mode]
	id := fmt.Sprintf("%02d / %02d", m.visual.mode+1, len(visualModes))
	lines[0] = pair(p.Accent("◈ ")+p.Strong(name), p.Muted(id), plotWidth)
	if height > 1 {
		chartRows := height - 1
		if height > 4 {
			chartRows--
		}
		copy(lines[1:], m.plot(plotWidth, chartRows))
		if height > 4 {
			lines[height-1] = m.visualLegend(plotWidth)
		}
	}
	if l.rackWidth > 0 {
		rack := m.sceneRack(l, height)
		for i := range lines {
			lines[i] = fit(lines[i], plotWidth) + p.Muted("  │ ") + rack[i]
		}
	}
	return lines
}

func (m *Model) focusLines() []string {
	p := m.ink()
	width := m.width
	song, ok := m.currentTrack()
	title := "Player"
	if ok {
		title = words(song.Title, song.Artist)
	}
	scene := visualModes[m.visual.mode]
	lines := []string{" " + pair(p.Strong(title), p.Accent(scene), width-2)}
	lines = append(lines, m.plot(width, m.height-2)...)
	right := "f / Esc  Back"
	left := p.Muted("v/V  Scene")
	if ok {
		left = p.Accent(m.playbackState()) + p.Muted("  "+clock(int(m.position))+" / "+clock(song.Duration))
		right = "v/V  Scene   f  Back"
	}
	if m.status != "" {
		left = p.Muted(clean(m.status))
	}
	return append(lines, " "+pair(left, p.Muted(right), width-2))
}

// Three-cell numerals give the track number a separate typographic scale while
// leaving titles and artist names in the terminal's native Unicode font.
var displayDigits = [...][3]string{
	{"█▀█", "█ █", "▀▀▀"}, {" ▄█", "  █", "  ▀"}, {"▀▀█", "█▀▀", "▀▀▀"},
	{"▀▀█", " ▀█", "▀▀▀"}, {"█ █", "▀▀█", "  ▀"}, {"█▀▀", "▀▀█", "▀▀▀"},
	{"█▀▀", "█▀█", "▀▀▀"}, {"▀▀█", "  █", "  ▀"}, {"█▀█", "█▀█", "▀▀▀"},
	{"█▀█", "▀▀█", "  ▀"},
}

func (m *Model) trackHeading(song navidrome.Song, width int) []string {
	p := m.ink()
	var numerals [3]string
	if song.Track > 0 && width >= 52 {
		for _, d := range fmt.Sprintf("%02d", song.Track) {
			for y, glyph := range displayDigits[d-'0'] {
				numerals[y] += glyph + " "
			}
		}
	}
	state := m.playbackState()
	if m.paused {
		state = "Ⅱ " + state
	} else if m.playing && !m.loading {
		state = "▶ " + state
	}
	details := song
	if numerals[0] != "" {
		details.Track = 0
	}
	return []string{
		pair(p.MeterMid(numerals[0])+" "+p.Strong(clean(song.Title)), p.Accent(state), width),
		p.MeterMid(numerals[1]) + " " + words(song.Artist, song.Album),
		p.MeterMid(numerals[2]) + " " + p.Muted(trackInfo(details)),
		"",
	}
}
