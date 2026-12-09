package tui

import "strings"

// A Braille cell holds two columns of four dots. Its foreground is shared by
// all eight dots, so bright strokes win where differently colored traces meet.
type dotCell struct{ mask, ink uint8 }
type dotCanvas struct {
	width, height int
	cells         []dotCell
}

func newDotCanvas(cols, rows int) *dotCanvas {
	return &dotCanvas{width: 2 * cols, height: 4 * rows, cells: make([]dotCell, cols*rows)}
}

var dotBits = [2][4]uint8{{1, 2, 4, 64}, {8, 16, 32, 128}}

func (c *dotCanvas) dot(x, y, ink int) {
	if x < 0 || x >= c.width || y < 0 || y >= c.height {
		return
	}
	p := &c.cells[(y/4)*(c.width/2)+x/2]
	p.mask |= dotBits[x%2][y%4]
	p.ink = max(p.ink, uint8(ink))
}

func (c *dotCanvas) line(x0, y0, x1, y1, ink int) {
	if max(x0, x1) < 0 || min(x0, x1) >= c.width || max(y0, y1) < 0 || min(y0, y1) >= c.height {
		return
	}
	dx, dy := max(x1-x0, x0-x1), -max(y1-y0, y0-y1)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		c.dot(x0, y0, ink)
		if x0 == x1 && y0 == y1 {
			break
		}
		e := 2 * err
		if e >= dy {
			err += dy
			x0 += sx
		}
		if e <= dx {
			err += dx
			y0 += sy
		}
	}
}

func (c *dotCanvas) rows(palette themeStyles) []string {
	w := c.width / 2
	rows := make([]string, c.height/4)
	inks := [...]string{palette.muted, palette.low, palette.mid, palette.high, palette.strong}
	for y := range rows {
		row := c.cells[y*w : (y+1)*w]
		var b strings.Builder
		b.Grow(w * 4)
		last := ""
		for _, cell := range row {
			if cell.mask == 0 {
				b.WriteByte(' ')
				continue
			}
			color := inks[cell.ink]
			if color != last {
				if last != "" {
					b.WriteString("\x1b[0m")
				}
				if color != "" {
					b.WriteString("\x1b[")
					b.WriteString(color)
					b.WriteByte('m')
				}
				last = color
			}
			b.WriteRune(0x2800 + rune(cell.mask))
		}
		if last != "" {
			b.WriteString("\x1b[0m")
		}
		rows[y] = b.String()
	}
	return rows
}
