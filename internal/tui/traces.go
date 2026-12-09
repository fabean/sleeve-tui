package tui

import "math"

// Each ridge traces one short interval of spectrum history. New ridges enter in the foreground and recede
// toward a narrower, off-center horizon as their samples age.
func (v *visualizer) terrain(c *dotCanvas) {
	if v.count == 0 || c.width == 0 || c.height == 0 {
		return
	}

	// Both strides divide the history length so the scroll stays continuous
	// when the ring buffer wraps. Short plots need fewer ridges.
	stride := 4
	if c.height < 36 {
		stride = 8
	}
	horizon := make([]int, c.width)
	for x := range horizon {
		horizon[x] = c.height
	}
	front := (v.next - 1 + len(v.history)) % len(v.history)
	draw := func(age, end int) {
		// Preserve attacks between ridges by retaining each band's loudest
		// measurement in the time interval represented by this contour.
		var row [16]float64
		var loudest float64
		for i := age; i < min(end, v.count); i++ {
			sample := &v.history[(front-i+len(v.history))%len(v.history)]
			for band, level := range sample {
				row[band] = max(row[band], level)
				loudest = max(loudest, level)
			}
		}
		if loudest < .01 {
			return
		}

		depth := float64(age) / float64(len(v.history)-1)
		depth = 1 - (1-depth)*(1-depth)
		width, height := float64(c.width-1), float64(c.height-1)
		left := int(math.Round(width * (.015 + .25*depth)))
		right := int(math.Round(width * (.985 - .13*depth)))
		ink := 1
		if depth > .72 {
			ink = 0
		} else if depth > .33 {
			ink = 2
		}

		var previous int
		for x := left; x <= right; x++ {
			u := float64(x-left) / float64(max(1, right-left))
			band := u * float64(len(row)-1)
			i := int(band)
			t := band - float64(i)
			t = t * t * (3 - 2*t)
			level := row[i] + t*(row[min(i+1, len(row)-1)]-row[i])
			// Foreshorten both the baseline and the vertical relief. Tapering
			// the two ends leaves the sloped footprint of the landscape visible.
			base := .97 - .61*depth - (.10-.065*depth)*u
			relief := (.70 - .38*depth) * (.25 + .75*math.Sin(math.Pi*u))
			y := max(0, int(math.Round(height*(base-level*relief))))
			if x == left {
				previous = y
			}

			// The nearer ridges mask portions of this one in each dot column.
			start := previous
			if previous < y {
				start++
			} else if previous > y {
				start--
			}
			stop := min(max(y, start), horizon[x]-1)
			for yy := min(y, start); yy <= stop; yy++ {
				c.dot(x, yy, ink)
			}
			horizon[x] = min(horizon[x], y)
			previous = y
		}
	}

	first := front%stride + 1
	draw(0, first)
	for age := first; age < v.count; age += stride {
		draw(age, age+stride)
	}
}

type orbitPoint struct{ x, y, z float64 }

// A bounded path through a Lorenz attractor. Particles share this immutable
// geometry; playback controls their position, projection, and trail length.
const orbitPeriod = 2048

var orbitPath = func() [orbitPeriod]orbitPoint {
	derivative := func(p orbitPoint) orbitPoint {
		return orbitPoint{
			x: 10 * (p.y - p.x),
			y: p.x*(28-p.z) - p.y,
			z: p.x*p.y - (8.0/3.0)*p.z,
		}
	}
	var path [orbitPeriod]orbitPoint
	p := orbitPoint{x: 1, y: 1, z: 1}
	const dt = .01
	for i := -3500; i < len(path); i++ {
		k := derivative(p)
		middle := orbitPoint{p.x + .5*dt*k.x, p.y + .5*dt*k.y, p.z + .5*dt*k.z}
		slope := derivative(middle)
		p.x += dt * slope.x
		p.y += dt * slope.y
		p.z += dt * slope.z
		if i >= 0 {
			path[i] = orbitPoint{p.x / 18, p.y / 24, (p.z - 26) / 23}
		}
	}
	return path
}()

func (v *visualizer) orbit(c *dotCanvas) {
	if !v.frame.Ready || c.width == 0 || c.height == 0 {
		return
	}
	bands := v.frame.Bands
	bass := (bands[0] + bands[1] + bands[2] + bands[3]) / 4
	air := (bands[12] + bands[13] + bands[14] + bands[15]) / 4
	pan := v.frame.Right - v.frame.Left
	width, height := float64(c.width-1), float64(c.height-1)
	center := .50 + .075*pan
	spread, rise := .38+.095*bass, .38+.10*air
	sin, cos := math.Sincos(.16*math.Sin(v.phase*.12) + .36*pan)
	project := func(p orbitPoint, wing float64) (int, int) {
		x := wing * (p.x*cos + p.y*sin)
		y := p.z + .17*pan*wing*p.x
		return int(math.Round(width * (center + spread*x))),
			int(math.Round(height * (.51 - rise*y)))
	}

	copies := min(4, max(1, (c.width+c.height)/50))
	for band, level := range bands {
		if level < .02 {
			continue
		}
		ink := [...]int{1, 2, 3}[band*3/len(bands)]
		for particle := range copies {
			// Prime offsets distribute trails along the two lobes. Each band
			// traces its own trajectory even when a single instrument is audible.
			wing := 1.0
			if (band+particle)%2 == 1 {
				// The Lorenz equations are symmetric about the z-axis.
				wing = -1
			}
			head := (int(v.phase*45) + band*389 + particle*797) % len(orbitPath)
			tail := max(0, head-int(2+15*level+5*air))
			x0, y0 := project(orbitPath[tail], wing)
			for i := tail + 1; i <= head; i++ {
				x, y := project(orbitPath[i], wing)
				if x != x0 || y != y0 {
					stroke := ink
					if i-tail < (head-tail)/3 {
						stroke = 0
					}
					c.line(x0, y0, x, y, stroke)
					x0, y0 = x, y
				}
			}
			c.dot(x0, y0, 4)
			if level > .60 && c.height > 8 {
				c.dot(x0+1, y0, ink)
				c.dot(x0, y0-1, ink)
			}
		}
	}
}
