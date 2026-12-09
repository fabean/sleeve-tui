package tui

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func TestRenderCoverFits(t *testing.T) {
	for _, tc := range []struct {
		name               string
		source             image.Rectangle
		width, height      int
		wantCols, wantRows int
	}{
		{"landscape", image.Rect(0, 0, 80, 20), 20, 20, 20, 3},
		{"portrait", image.Rect(1, 3, 21, 83), 20, 20, 10, 20},
		{"square", image.Rect(0, 0, 5, 5), 27, 9, 18, 9},
		{"odd bounds", image.Rect(-4, 8, 5, 15), 7, 3, 7, 3},
		{"one cell", image.Rect(0, 0, 1, 30), 1, 1, 1, 1},
		{"oversized pane", image.Rect(0, 0, 3, 3), 10000, 10000, 256, 128},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := image.NewGray(tc.source)
			for _, mode := range []coverMode{coverColor, coverPhosphor, coverASCII} {
				lines := renderCover(img, tc.width, tc.height, mode)
				if len(lines) != tc.wantRows {
					t.Fatalf("mode %d: got %d rows, want %d", mode, len(lines), tc.wantRows)
				}
				for y, line := range lines {
					if width := ansi.StringWidth(line); width != tc.wantCols || !utf8.ValidString(line) {
						t.Fatalf("mode %d: invalid row %d, width %d, want %d", mode, y, width, tc.wantCols)
					}
				}
			}
		})
	}
	blank := image.NewUniform(color.White)
	for _, lines := range [][]string{renderCover(nil, 10, 5, coverColor), renderCover(image.NewRGBA(image.Rectangle{}), 10, 5, coverColor), renderCover(blank, 0, 10, coverASCII), renderCover(blank, 10, -1, coverPhosphor)} {
		if len(lines) != 0 {
			t.Errorf("unusable pane or cover returned %q", lines)
		}
	}
}

func TestCoverSamplesPreserveFineLines(t *testing.T) {
	// The middle white pixel occupies 1/5 of both target samples.
	img := image.NewGray(image.Rect(7, -1, 12, 0))
	img.SetGray(9, -1, color.Gray{Y: 255})
	for _, sample := range coverSamples(img, 2, 1) {
		if want := (color.RGBA{51, 51, 51, 255}); sample != want {
			t.Fatalf("got %v, want %v", sample, want)
		}
	}
}

func TestCoverTonesRecoverMidtones(t *testing.T) {
	var samples []color.RGBA
	for light := uint8(60); light <= 120; light++ {
		samples = append(samples, color.RGBA{light, light, light, 255})
	}
	tones := coverTones(samples)
	for i := 61; i <= 120; i++ {
		if tones[i] < tones[i-1] {
			t.Fatalf("tonal order reversed at %d", i)
		}
	}
	if spread := int(tones[120]) - int(tones[60]); spread < 120 {
		t.Errorf("source range of 60 still fills only %d ink levels", spread)
	}
	if withHoles := coverTones(append(samples, color.RGBA{})); withHoles != tones {
		t.Error("transparent margins changed the print exposure")
	}
}

func TestColorCoverHalfCellsAndTransparency(t *testing.T) {
	img := image.NewPaletted(image.Rect(2, 3, 6, 5), color.Palette{
		color.NRGBA{255, 0, 255, 0}, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255},
	})
	for _, x := range []int{2, 3} {
		img.SetColorIndex(x, 3, 1)
		img.SetColorIndex(x, 4, 2)
	}
	img.SetColorIndex(4, 4, 2)
	got := renderCover(img, 4, 1, coverColor)[0]
	want := "\x1b[38;2;255;0;0m\x1b[48;2;0;0;255m▀▀\x1b[0m\x1b[38;2;0;0;255m▄ \x1b[0m"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCoverASCIIAndPhosphor(t *testing.T) {
	for _, tc := range []struct {
		name               string
		pixel              color.Color
		ascii, glyphs, ink string
	}{
		{"black", color.Black, "  ", "  ", ""},
		{"white", color.White, "@@", "⣿⣿", crtWhite},
		{"gray", color.Gray{Y: 128}, "++", "⢕⢕", crtSea},
	} {
		t.Run(tc.name, func(t *testing.T) {
			solid := image.NewUniform(tc.pixel)
			ascii := renderCover(solid, 2, 1, coverASCII)[0]
			if ascii != tc.ascii {
				t.Errorf("ASCII got %q, want %q", ascii, tc.ascii)
			}
			line := renderCover(solid, 2, 1, coverPhosphor)[0]
			if glyphs := ansi.Strip(line); glyphs != tc.glyphs {
				t.Errorf("phosphor got %q, want %q", glyphs, tc.glyphs)
			}
			if tc.ink != "" && !strings.HasPrefix(line, "\x1b["+tc.ink+"m") {
				t.Errorf("phosphor ink %q missing from %q", tc.ink, line)
			}
		})
	}
	warm := renderCover(image.NewUniform(color.RGBA{255, 211, 0, 255}), 2, 1, coverPhosphor)[0]
	if !strings.HasPrefix(warm, "\x1b["+crtAmber+"m") {
		t.Errorf("warm highlights lost: %q", warm)
	}
}

func TestPhosphorCoverDotOrientation(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 2, 4))
	img.SetGray(0, 0, color.Gray{Y: 255})
	img.SetGray(1, 3, color.Gray{Y: 255})
	got := ansi.Strip(renderCover(img, 1, 1, coverPhosphor)[0])
	if got != "⢁" {
		t.Errorf("expected top-left and bottom-right dots, got %q", got)
	}
}
