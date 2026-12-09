package tui

import (
	"math"
	"slices"
)

func (v *visualizer) fieldBands() (bass, middle, treble float64) {
	bands := v.frame.Bands[:]
	return slices.Max(bands[:4]), slices.Max(bands[4:10]), slices.Max(bands[10:])
}

type fieldPoint struct{ x, y float64 }

func (p fieldPoint) radial(angle, radius float64) fieldPoint {
	sine, cosine := math.Sincos(angle)
	return fieldPoint{p.x + radius*cosine, p.y + radius*sine}
}

func fieldEdge(c *dotCanvas, a, b fieldPoint, ink int) {
	c.line(
		int(math.Round(a.x)),
		int(math.Round(a.y)),
		int(math.Round(b.x)),
		int(math.Round(b.y)),
		ink,
	)
}

// Logarithmic spacing makes foreground rings approach faster than distant ones.
func (v *visualizer) tunnel(c *dotCanvas) {
	bass, mids, air := v.fieldBands()
	if max(bass, mids, air, v.frame.Left, v.frame.Right) < .02 {
		return
	}
	w, h := float64(c.width-1), float64(c.height-1)
	layers := min(10, max(5, c.height/8+3))
	advance := v.phase * .9
	fraction := advance - math.Floor(advance)
	// Ring centers follow a bending axis, with stereo panning the far end.
	bendX := .12*math.Sin(v.phase*.41) + .11*(v.frame.Right-v.frame.Left)
	bendY := (.06 + .1*mids) * math.Sin(v.phase*.53)
	const sides = 8
	var previous [sides]fieldPoint
	for layer := range layers + 1 {
		z := (float64(layer) + fraction) / float64(layers)
		scale := .045 * math.Exp(3.87*z)
		pivot := fieldPoint{
			w * (.5 + bendX*(1-z)),
			h * (.5 + bendY*(1-z)),
		}
		roll := math.Pi/8 + z*(1.5+mids*2.6) + .3*math.Sin(v.phase*.38)
		var ring [sides]fieldPoint
		for side := range ring {
			angle := roll + float64(side)*2*math.Pi/sides
			sine, cosine := math.Sincos(angle)
			ring[side] = fieldPoint{
				pivot.x + w*.53*scale*cosine,
				pivot.y + h*(.51+.08*bass)*scale*sine,
			}
		}

		ink := 1
		if z > .52 {
			ink = 2
		}
		for side, point := range ring {
			next := ring[(side+1)%sides]
			fieldEdge(c, point, next, ink)
			if layer == 0 {
				continue
			}
			fieldEdge(c, previous[side], point, 0)
			// Bright high bands light short runners along the outer rails.
			shimmer := v.frame.Bands[8+side]
			if shimmer > .16 && z > .43 {
				t := .10 + .35*shimmer
				fieldEdge(c, point, fieldPoint{
					point.x + (previous[side].x-point.x)*t,
					point.y + (previous[side].y-point.y)*t,
				}, 3)
			}
		}
		previous = ring
	}
}

// A single shard is reflected about its spine, then repeated six times.
// A staggered lattice repeats the reflection out to the edges of wide stages.
func (v *visualizer) kaleidoscope(c *dotCanvas) {
	root, body, high := v.fieldBands()
	if max(root, body, high, v.frame.Left, v.frame.Right) < .02 {
		return
	}
	w, h := float64(c.width-1), float64(c.height-1)
	center := fieldPoint{w / 2, h / 2}
	radius := min(w*.48, h*.53)
	spin := math.Pi/6 + v.phase*.18
	drawRosette(c, center, radius, spin, root, body, high)

	// Alternating columns interlock above and below the central axis.
	// Stop once the next column would be entirely outside the viewport.
	spacing := radius * 1.12
	if radius < 8 {
		return
	}
	for column := 1; float64(column)*spacing < w/2+radius*.7; column++ {
		for side, level := range [2]float64{v.frame.Left, v.frame.Right} {
			direction := float64(side*2 - 1)
			x := center.x + direction*float64(column)*spacing
			size := radius * (.49 + .20*level)
			if column%2 == 0 {
				drawRosette(c, fieldPoint{x, center.y}, size, spin, high, body, root)
				continue
			}
			for _, sign := range [2]float64{-1, 1} {
				point := fieldPoint{x, center.y + sign*radius*.77}
				drawRosette(c, point, size, -spin, high, body, root)
			}
		}
	}
}

func drawRosette(c *dotCanvas, center fieldPoint, r, spin, bass, mids, air float64) {
	const sector = math.Pi / 3
	shoulderAngle := sector * (.16 + .22*mids)
	for face := range 6 {
		axis := spin + float64(face)*sector
		root := center.radial(axis, r*(.13+.10*bass))
		tip := center.radial(axis, r*(.68+.30*bass))
		seat := center.radial(axis, r*(.32+.12*mids))
		fieldEdge(c, root, tip, 2)
		for _, mirror := range [2]float64{-1, 1} {
			shoulder := center.radial(axis+mirror*shoulderAngle, r*(.42+.11*mids))
			gap := center.radial(axis+mirror*sector/2, r*(.19+.12*air))
			fieldEdge(c, root, gap, 1)
			fieldEdge(c, gap, shoulder, 1)
			fieldEdge(c, shoulder, tip, 3)
			if r > 10 {
				fieldEdge(c, shoulder, seat, 1)
			}
			if air > .22 && r > 9 {
				// A second crown grows into the spaces between the long blades.
				spike := center.radial(axis+mirror*sector/2, r*(.45+.34*air))
				fieldEdge(c, shoulder, spike, 2)
			}
		}
	}
}
