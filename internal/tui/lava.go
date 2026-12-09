package tui

import "math"

type lavaDrop struct {
	x, y           float64
	invRX2, invRY2 float64
	left, right    int
}

// A drop has finite support. Only its bounding box contributes to the field,
// and only two scanlines are needed to shade the surface.
func newLavaDrop(x, y, rx, ry float64, width int) lavaDrop {
	return lavaDrop{
		x: x, y: y,
		invRX2: 1 / (rx * rx), invRY2: 1 / (ry * ry),
		left: max(0, int(math.Ceil(x-rx))), right: min(width-1, int(x+rx)),
	}
}

func (v *visualizer) lava(c *dotCanvas) {
	bass, mids, air := v.fieldBands()
	energy := max(bass, mids, air, v.frame.Left, v.frame.Right)
	if !v.frame.Ready || energy < .02 || c.width == 0 || c.height == 0 {
		return
	}

	w, h := float64(c.width), float64(c.height)
	pan := .075 * (v.frame.Right - v.frame.Left)
	drops := make([]lavaDrop, 0, 13)
	add := func(x, y, rx, ry float64) {
		drops = append(drops, newLavaDrop((x+pan)*w, y*h, max(2, rx), max(2, ry), c.width))
	}

	// Two reservoirs give passing globules a surface to join and peel away from.
	add(.34+.08*math.Sin(v.phase*.23), 1.10, w*.47, h*(.30+.22*bass))
	add(.73+.06*math.Cos(v.phase*.17), -.14, w*.34, h*(.27+.15*mids))

	n := min(7, max(3, int(w/h)+2))
	spacing := w / float64(n)
	for i := range n {
		offset := float64(i) * 2.39996 // golden angle keeps neighboring drops out of step
		t := v.phase*(.26+.035*float64(i%3)) + offset
		x := (float64(i)+.5)/float64(n) + (.045+.05*mids)*math.Sin(t*.73+offset)
		y := .52 + (.32+.09*bass)*math.Sin(t)
		level := v.frame.Bands[i*len(v.frame.Bands)/n]
		radius := min(h*(.32+.20*level), spacing*(.75+.45*bass))
		add(x, y, radius*(1+.15*math.Cos(t)), radius*(.94+.20*math.Sin(t)))
		if i%2 == 0 && air > .14 {
			// Treble pulls small beads away from the larger rising masses.
			r := radius * (.18 + .28*air)
			add(x+.058*math.Cos(t), y-.25-.10*air, r, r)
		}
	}

	line, previous := make([]float64, c.width), make([]float64, c.width)
	// Stable, screen-anchored halftones keep the interior quiet as its edge moves.
	dither := [4][4]int{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}
	for y := range c.height {
		clear(line)
		for _, drop := range drops {
			dy := float64(y) - drop.y
			rowWeight := 1 - dy*dy*drop.invRY2
			if rowWeight <= 0 {
				continue
			}
			for x := drop.left; x <= drop.right; x++ {
				dx := float64(x) - drop.x
				if f := rowWeight - dx*dx*drop.invRX2; f > 0 {
					line[x] += f * f
				}
			}
		}
		for x, f := range line {
			if f < .31 {
				continue
			}
			// Light from above left produces one continuous highlight across
			// a merged pair. The darker side keeps a rim against the void.
			dx := f - line[max(0, x-1)]
			dy := f - previous[x]
			if y == 0 {
				dy = 0
			}
			light := (dx*.72 + dy) * min(h*.36, spacing)
			ink, coverage := 3, 9
			switch {
			case light > .90:
				ink, coverage = 4, 16
			case f < .43:
				ink, coverage = 2, 14
			case light < -.65:
				ink, coverage = 2, 5
			case light > .35:
				coverage = 13
			}
			if dither[y%4][x%4] < coverage {
				c.dot(x, y, ink)
			}
		}
		previous, line = line, previous
	}
}
