package tui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
)

type coverMode uint8

const (
	coverColor coverMode = iota
	coverPhosphor
	coverASCII
)

// A character cell is about twice as tall as it is wide. Fit the whole
// sleeve, including non-square covers, before choosing the sample density.
func renderCover(img image.Image, maxCols, maxRows int, mode coverMode) []string {
	if img == nil || img.Bounds().Empty() || maxCols < 1 || maxRows < 1 {
		return nil
	}
	bounds := img.Bounds()
	// Navidrome thumbnails have at most 256 source pixels on the long edge.
	maxCols, maxRows = min(maxCols, 256), min(maxRows, 128)
	scale := min(float64(maxCols)/float64(bounds.Dx()), 2*float64(maxRows)/float64(bounds.Dy()))
	cols := min(maxCols, max(1, int(math.Round(float64(bounds.Dx())*scale))))
	rows := min(maxRows, max(1, int(math.Round(float64(bounds.Dy())*scale/2))))

	switch mode {
	case coverColor:
		return colorCover(coverSamples(img, cols, rows*2), cols, rows)
	case coverPhosphor:
		return phosphorCover(coverSamples(img, cols*2, rows*4), cols, rows)
	default:
		samples := coverSamples(img, cols, rows)
		tones := coverTones(samples)
		const ramp = " .:-=+*#%@"
		lines := make([]string, rows)
		for y := range rows {
			var line strings.Builder
			line.Grow(cols)
			for _, pixel := range samples[y*cols : (y+1)*cols] {
				line.WriteByte(ramp[(int(tones[coverLightness(pixel)])*(len(ramp)-1)+127)/255])
			}
			lines[y] = line.String()
		}
		return lines
	}
}

// Average the exact area of each destination pixel. Integer overlap weights
// preserve narrow lines that point sampling would miss. RGBA() supplies
// premultiplied channels so hidden colors in transparent pixels never bleed.
func coverSamples(img image.Image, w, h int) []color.RGBA {
	samples := make([]color.RGBA, w*h)
	if solid, ok := img.(*image.Uniform); ok {
		pixel := color.RGBAModel.Convert(solid.C).(color.RGBA)
		for i := range samples {
			samples[i] = pixel
		}
		return samples
	}
	bounds := img.Bounds()
	dx, dy := bounds.Dx(), bounds.Dy()
	area := int64(dx) * int64(dy)
	for y := range h {
		top, bottom := y*dy, (y+1)*dy
		for x := range w {
			left, right := x*dx, (x+1)*dx
			var r, g, b, a int64
			for sy := top / h; sy <= (bottom-1)/h; sy++ {
				wy := min(bottom, (sy+1)*h) - max(top, sy*h)
				for sx := left / w; sx <= (right-1)/w; sx++ {
					wx := min(right, (sx+1)*w) - max(left, sx*w)
					weight := int64(wx) * int64(wy)
					sr, sg, sb, sa := img.At(bounds.Min.X+sx, bounds.Min.Y+sy).RGBA()
					r += int64(sr>>8) * weight
					g += int64(sg>>8) * weight
					b += int64(sb>>8) * weight
					a += int64(sa>>8) * weight
				}
			}
			samples[y*w+x] = color.RGBA{
				R: uint8((r + area/2) / area), G: uint8((g + area/2) / area),
				B: uint8((b + area/2) / area), A: uint8((a + area/2) / area),
			}
		}
	}
	return samples
}

// Give saturated inks some extra exposure when converting to one color.
// Pure red and blue features otherwise fall into the darkest few ink levels.
func coverLightness(c color.RGBA) int {
	luma := (54*int(c.R) + 183*int(c.G) + 19*int(c.B) + 128) >> 8
	return (luma + int(max(c.R, c.G, c.B)) + 1) / 2
}

// Gently spread clustered midtones across the available ink levels. On dark
// photographic sleeves this recovers shapes that would share the same dots
// or ASCII character. Flat colors and very small tonal ranges stay intact.
func coverTones(samples []color.RGBA) [256]uint8 {
	var histogram [256]int
	population, low, high := 0, 255, 0
	for _, pixel := range samples {
		if pixel.A == 0 {
			continue
		}
		light := coverLightness(pixel)
		low, high = min(low, light), max(high, light)
		histogram[light]++
		population++
	}
	var tones [256]uint8
	for i := range tones {
		tones[i] = uint8(i)
	}
	if high-low < 32 {
		return tones
	}
	// Rank by the middle of each bin so a single solid background color
	// cannot occupy half the contrast range just by being common.
	first := histogram[low]
	span := 2*population - histogram[high] - first
	below := 0
	for i := low; i <= high; i++ {
		rank := (2*below + histogram[i] - first) * 255 / span
		tones[i] = uint8((i + max(0, min(255, rank)) + 1) / 2)
		below += histogram[i]
	}
	return tones
}

func colorCover(samples []color.RGBA, cols, rows int) []string {
	lines := make([]string, rows)
	for y := range rows {
		var line strings.Builder
		var prevFG, prevBG color.RGBA
		for x := range cols {
			fg, bg := samples[y*2*cols+x], samples[(y*2+1)*cols+x]
			mark := '▀'
			if fg.A == 0 {
				fg, bg = bg, fg
				mark = '▄'
			}
			if fg.A == 0 {
				mark = ' '
			}
			// A transparent half-cell exposes the terminal's own background.
			if bg.A == 0 && prevBG.A != 0 {
				line.WriteString("\x1b[0m")
				prevFG, prevBG = color.RGBA{}, color.RGBA{}
			}
			if fg != prevFG && fg.A != 0 {
				fmt.Fprintf(&line, "\x1b[38;2;%d;%d;%dm", fg.R, fg.G, fg.B)
				prevFG = fg
			}
			if bg != prevBG && bg.A != 0 {
				fmt.Fprintf(&line, "\x1b[48;2;%d;%d;%dm", bg.R, bg.G, bg.B)
				prevBG = bg
			}
			line.WriteRune(mark)
		}
		if prevFG.A != 0 || prevBG.A != 0 {
			line.WriteString("\x1b[0m")
		}
		lines[y] = line.String()
	}
	return lines
}

// Each Braille dot samples a different piece of the sleeve. The ordered
// screen gives midtones regular print grain while preserving fine highlights.
func phosphorCover(samples []color.RGBA, cols, rows int) []string {
	tones := coverTones(samples)
	bayer := [4][4]int{
		{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5},
	}
	lines := make([]string, rows)
	for y := range rows {
		var line strings.Builder
		lastInk := ""
		for x := range cols {
			var mask uint8
			var sum, count, warmth int
			for sy := range 4 {
				for sx := range 2 {
					px := x*2 + sx
					pixel := samples[(y*4+sy)*cols*2+px]
					light := int(tones[coverLightness(pixel)])
					if light > 8+16*bayer[sy][px%4] {
						mask |= dotBits[sx][sy]
						sum += light
						warmth += min(int(pixel.R), int(pixel.G)) - int(pixel.B)
						count++
					}
				}
			}
			if mask == 0 {
				line.WriteByte(' ')
				continue
			}
			light := sum / count
			ink := crtSea
			switch {
			case light > 150 && warmth > 48*count:
				ink = crtAmber
			case light > 224:
				ink = crtWhite
			case light > 144:
				ink = crtGreen
			}
			if ink != lastInk {
				line.WriteString("\x1b[" + ink + "m")
				lastInk = ink
			}
			line.WriteRune(0x2800 + rune(mask))
		}
		if lastInk != "" {
			line.WriteString("\x1b[0m")
		}
		lines[y] = line.String()
	}
	return lines
}
