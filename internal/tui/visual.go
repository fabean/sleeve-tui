package tui

import (
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/player"
)

const visualInterval = time.Second / 12

const (
	modeTunnel = iota
	modePrism
	modeTerrain
	modeOrbit
	modeLava
	modeSpectrum
	modeSpectrogram
	modeStereo
)

var visualModes = [...]string{"Parallax", "Kaleidoscope", "Ridgeline", "Strange Attractor", "Lava Lamp", "Spectrum", "Spectrogram", "Stereo"}

type visualTick struct{}

type visualizer struct {
	mode      int
	scheduled bool
	phase     float64
	frame     player.VisualFrame
	peaks     [16]float64
	history   [48][16]float64
	next      int
	count     int
}

func (v *visualizer) cycle(delta int) {
	v.mode = (v.mode + len(visualModes) + delta) % len(visualModes)
}

func (v *visualizer) reset() {
	*v = visualizer{mode: v.mode, scheduled: v.scheduled}
}

func (v *visualizer) sample(frame player.VisualFrame) {
	v.frame = frame
	if !frame.Ready {
		return
	}
	peak := max(frame.Left, frame.Right)
	for i, level := range frame.Bands {
		peak = max(peak, level)
		v.peaks[i] = max(level, v.peaks[i]-0.045)
	}
	if peak > .015 {
		v.phase += peak * .20
	}
	v.history[v.next] = frame.Bands
	v.next = (v.next + 1) % len(v.history)
	v.count = min(v.count+1, len(v.history))
}

func (m *Model) animate(cmd tea.Cmd) tea.Cmd {
	if !m.playing || m.paused || m.loading || m.visual.scheduled || m.help || m.coverOpen || m.appearanceOpen || m.view == "settings" || !m.canDisplay() {
		return cmd
	}
	m.visual.scheduled = true
	next := tea.Tick(visualInterval, func(time.Time) tea.Msg { return visualTick{} })
	if cmd == nil {
		return next
	}
	return tea.Batch(cmd, next)
}

func (p themeStyles) colorBand(s string, group int) string {
	switch group {
	case 0:
		return p.MeterLow(s)
	case 1:
		return p.MeterMid(s)
	default:
		return p.MeterHigh(s)
	}
}

// Draw three colored runs per scanline, even on very wide terminals.
func (p themeStyles) bandLine(width int, draw func(band, offset, span int) rune) string {
	var line, run strings.Builder
	group := 0
	for x := range width {
		band := x * 16 / width
		nextGroup := min(2, band*3/16)
		if nextGroup != group {
			line.WriteString(p.colorBand(run.String(), group))
			run.Reset()
			group = nextGroup
		}
		start := (band*width + 15) / 16
		end := ((band+1)*width + 15) / 16
		run.WriteRune(draw(band, x-start, end-start))
	}
	line.WriteString(p.colorBand(run.String(), group))
	return line.String()
}

func (v *visualizer) chart(width, height int, p themeStyles) []string {
	lines := make([]string, height)
	if width < 1 || height < 1 || !v.frame.Ready {
		return lines
	}
	const eighths = " ▁▂▃▄▅▆▇█"
	blocks := []rune(eighths)
	switch v.mode {
	case modeSpectrum:
		for y := range lines {
			floor := height - 1 - y
			lines[y] = p.bandLine(width, func(band, offset, span int) rune {
				if span > 2 && offset == span-1 {
					return ' '
				}
				level := v.frame.Bands[band] * float64(height)
				pixels := min(8, max(0, int(math.Round((level-float64(floor))*8))))
				if pixels == 0 && floor == min(height-1, int(v.peaks[band]*float64(height))) && v.peaks[band] > .06 {
					return '╌'
				}
				return blocks[pixels]
			})
		}
	case modeSpectrogram:
		shades := []rune(" ░▒▓█")
		for y := range lines {
			age := height - 1 - y
			if age >= v.count {
				continue
			}
			row := v.history[(v.next-1-age+len(v.history))%len(v.history)]
			lines[y] = p.bandLine(width, func(band, _, _ int) rune {
				return shades[min(4, max(0, int(math.Ceil(row[band]*4))))]
			})
		}
	case modeStereo:
		if height == 1 {
			half := (width - 1) / 2
			lines[0] = p.stereoMeter("L", v.frame.Left, half) + " " + p.stereoMeter("R", v.frame.Right, half)
		} else {
			gap := min(2, height-1)
			start := (height - gap - 1) / 2
			lines[start] = p.stereoMeter("L", v.frame.Left, width)
			lines[start+gap] = p.stereoMeter("R", v.frame.Right, width)
		}
	default:
		canvas := newDotCanvas(width, height)
		switch v.mode {
		case modeTunnel:
			v.tunnel(canvas)
		case modePrism:
			v.kaleidoscope(canvas)
		case modeTerrain:
			v.terrain(canvas)
		case modeOrbit:
			v.orbit(canvas)
		case modeLava:
			v.lava(canvas)
		}
		return canvas.rows(p)
	}
	return lines
}

func (p themeStyles) stereoMeter(label string, level float64, width int) string {
	size := max(0, width-2)
	n := min(size, max(0, int(math.Round(level*float64(size)))))
	return p.Strong(label) + " " + p.MeterLow(strings.Repeat("▰", n)) + p.Muted(strings.Repeat("·", size-n))
}

// A one-row plot keeps playback visible when the terminal has no room for a side panel.
func (v *visualizer) miniature(width int, p themeStyles) string {
	if !v.frame.Ready || width < 4 {
		return ""
	}
	if v.mode == modeStereo || v.mode == modeSpectrogram {
		return v.chart(width, 1, p)[0]
	}
	blocks := []rune(" ▁▂▃▄▅▆▇█")
	return p.bandLine(width, func(band, _, _ int) rune {
		return blocks[min(8, max(0, int(math.Round(v.frame.Bands[band]*8))))]
	})
}
