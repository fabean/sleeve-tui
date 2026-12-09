package player

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

const bandCount = 16

// VisualFrame contains logarithmic levels in the range [0, 1], measured from
// decoded audio. Ready distinguishes a silent passage from an absent signal.
type VisualFrame struct {
	Ready       bool
	Bands       [bandCount]float64
	Left, Right float64
}

var bandCenters = [bandCount]int{
	40, 59, 87, 128, 189, 279, 411, 605,
	893, 1316, 1940, 2860, 4217, 6217, 9165, 13512,
}

func visualFilter(generation int) string {
	// Only the analysis branch is converted to stereo, split into bands, and
	// measured. The original channels and sample rate go straight to [out].
	var graph strings.Builder
	graph.WriteString("lavfi=[asplit[out][tap];[tap]")
	graph.WriteString("aformat=sample_rates=48000:sample_fmts=fltp:channel_layouts=stereo,")
	fmt.Fprintf(&graph, "asetnsamples=n=2400:p=0,asplit=%d[stereo]", 1+bandCount)
	for i := range bandCenters {
		fmt.Fprintf(&graph, "[tap%d]", i)
	}
	for i, hz := range bandCenters {
		fmt.Fprintf(&graph, ";[tap%d]bandpass=f=%d:width_type=o:w=0.56[band%d]", i, hz, i)
	}
	graph.WriteString(";[stereo]")
	for i := range bandCenters {
		fmt.Fprintf(&graph, "[band%d]", i)
	}
	// astats reports broadband L/R first, then an L/R pair per band. Keeping
	// the channels separate retains energy from out-of-phase stereo recordings.
	fmt.Fprintf(&graph, "amerge=inputs=%d,ametadata=mode=delete,", 1+bandCount)
	graph.WriteString("astats=metadata=1:reset=1:measure_perchannel=RMS_level:measure_overall=none,")
	fmt.Fprintf(&graph, "ametadata=mode=add:key=sleeve.generation:value=%d,", generation)
	graph.WriteString("ametadata=mode=print:file=/dev/fd/1:direct=1,anullsink]:o=[threads=1]")
	return graph.String()
}

func (p *Player) readVisuals(reader io.Reader) {
	scanner := bufio.NewScanner(reader)
	var frame VisualFrame
	for scanner.Scan() {
		line := scanner.Text()
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			frame = VisualFrame{}
			continue
		}
		if key == "sleeve.generation" {
			generation, err := strconv.Atoi(value)
			if err == nil && frame.Ready {
				p.storeFrame(frame, generation)
			}
			continue
		}
		index, found := strings.CutPrefix(key, "lavfi.astats.")
		index, ok = strings.CutSuffix(index, ".RMS_level")
		if !found || !ok {
			continue
		}
		channel, err := strconv.Atoi(index)
		if err != nil || channel < 1 || channel > (1+bandCount)*2 {
			continue
		}
		db, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsNaN(db) {
			continue
		}
		level := min(1, max(0, (db+60)/60))
		switch channel {
		case 1:
			frame.Left = level
		case 2:
			frame.Right = level
		default:
			band := (channel - 3) / 2
			frame.Bands[band] = max(frame.Bands[band], level)
		}
		frame.Ready = true
	}
}

func (p *Player) storeFrame(frame VisualFrame, generation int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if generation != p.generation || p.stopping {
		return
	}
	// Fast attack and a short release keep individual beats readable.
	if p.visual.Ready {
		for i, level := range frame.Bands {
			frame.Bands[i] = max(level, p.visual.Bands[i]-0.13)
		}
	}
	p.visual = frame
	p.visualAt = time.Now()
}

// VisualFrame returns the latest measurement without sending IPC or waiting
// for audio. A stalled stream stops lighting up the display.
func (p *Player) VisualFrame() VisualFrame {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopping || p.conn == nil || time.Since(p.visualAt) > 500*time.Millisecond {
		return VisualFrame{}
	}
	return p.visual
}
