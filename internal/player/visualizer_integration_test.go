//go:build integration

package player

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestVisualsFollowDecodedStereoAudio(t *testing.T) {
	p := New(t.Context())
	t.Cleanup(func() { _ = p.Stop() })
	if err := p.start(); err != nil {
		t.Fatal(err)
	}
	if err := p.Volume(0); err != nil {
		t.Fatal(err)
	}

	for i, test := range []struct {
		name        string
		frequency   int
		left, right float64
		wantBand    int
	}{
		{name: "bass in opposite phase", frequency: 128, left: 0.5, right: -0.5, wantBand: 3},
		{name: "treble in left channel", frequency: 9165, left: 0.5, wantBand: 14},
		{name: "digital silence", wantBand: -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := stereoTone(t, test.frequency, test.left, test.right)
			if err := p.Load(path, i+1); err != nil {
				t.Fatal(err)
			}
			var got VisualFrame
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				got = p.VisualFrame()
				if got.Ready {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if !got.Ready {
				t.Fatal("mpv produced no audio analysis")
			}
			peak := slices.Max(got.Bands[:])
			if test.wantBand < 0 {
				if peak != 0 || got.Left != 0 || got.Right != 0 {
					t.Errorf("silence produced levels: %+v", got)
				}
				return
			}
			if band := slices.Index(got.Bands[:], peak); band != test.wantBand || peak < 0.7 {
				t.Errorf("%d Hz peaked at band %d (%.2f), want %d", test.frequency, band, peak, test.wantBand)
			}
			if got.Left < 0.7 || (test.right == 0 && got.Right != 0) || (test.right != 0 && got.Right < 0.7) {
				t.Errorf("unexpected stereo levels: L %.2f, R %.2f", got.Left, got.Right)
			}
		})
	}
}

func stereoTone(t *testing.T, frequency int, left, right float64) string {
	t.Helper()
	const rate = 44100
	const bytesPerFrame = 4
	const frames = rate
	wave := make([]byte, 44+frames*bytesPerFrame)
	copy(wave, "RIFF")
	binary.LittleEndian.PutUint32(wave[4:], uint32(len(wave)-8))
	copy(wave[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wave[16:], 16)
	binary.LittleEndian.PutUint16(wave[20:], 1)
	binary.LittleEndian.PutUint16(wave[22:], 2)
	binary.LittleEndian.PutUint32(wave[24:], rate)
	binary.LittleEndian.PutUint32(wave[28:], rate*bytesPerFrame)
	binary.LittleEndian.PutUint16(wave[32:], bytesPerFrame)
	binary.LittleEndian.PutUint16(wave[34:], 16)
	copy(wave[36:], "data")
	binary.LittleEndian.PutUint32(wave[40:], frames*bytesPerFrame)
	for i := range frames {
		value := 32767 * math.Sin(2*math.Pi*float64(frequency*i)/rate)
		offset := 44 + i*bytesPerFrame
		binary.LittleEndian.PutUint16(wave[offset:], uint16(int16(left*value)))
		binary.LittleEndian.PutUint16(wave[offset+2:], uint16(int16(right*value)))
	}
	path := filepath.Join(t.TempDir(), "tone.wav")
	if err := os.WriteFile(path, wave, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
