package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestApertureUsesActualRowsAndThemePaper(t *testing.T) {
	for _, size := range [][2]int{{1, 1}, {38, 12}, {81, 25}, {122, 42}} {
		for _, palette := range []themeStyles{{}, phosphor} {
			width, height := size[0], size[1]
			input := make([]string, height)
			for y := range input {
				label := fit(fmt.Sprintf("曲 %02d é", y), width)
				input[y] = styled(palette.paper, palette.Accent(label))
			}
			original := slices.Clone(input)
			lastVisible := 0
			lastBeam := 0
			for frame := 1; frame < apertureFrames; frame++ {
				got := apertureLines(input, width, frame, palette)
				if len(got) != height {
					t.Fatalf("frame %d: expected %d rows, got %d", frame, height, len(got))
				}
				visible := 0
				for y, row := range got {
					if textWidth(row) != width {
						t.Fatalf("frame %d at %v, row %d: width %d", frame, size, y, textWidth(row))
					}
					if palette.paper != "" && !strings.Contains(row, "\x1b["+palette.paper+"m") {
						t.Fatalf("frame %d at %v, row %d lost its paper", frame, size, y)
					}
					plain := ansi.Strip(row)
					if palette.paper == "" && row != plain {
						t.Fatalf("monochrome frame %d introduced color", frame)
					}
					if strings.TrimSpace(plain) == "" {
						continue
					}
					if frame <= 3 {
						beam := strings.TrimSpace(plain)
						if y != height/2 || strings.Trim(beam, "•─") != "" || textWidth(beam) < lastBeam {
							t.Fatalf("frame %d: beam out of place: %q", frame, plain)
						}
						lastBeam = textWidth(beam)
					} else if plain != ansi.Strip(input[y]) {
						t.Fatalf("frame %d: content shifted at row %d", frame, y)
					}
					visible++
				}
				if frame == 4 && height >= 12 && (visible == height || strings.TrimSpace(ansi.Strip(got[height/2])) == "") {
					t.Fatalf("expected a center slice at %v", size)
				}
				if frame > 3 && visible < lastVisible {
					t.Fatalf("aperture closed at frame %d", frame)
				}
				lastVisible = visible
			}
			for _, frame := range []int{0, apertureFrames, apertureFrames + 1} {
				if !slices.Equal(apertureLines(input, width, frame, palette), original) {
					t.Fatalf("frame %d did not settle exactly", frame)
				}
			}
			if !slices.Equal(input, original) {
				t.Fatal("transition modified the input view")
			}
		}
	}
}
