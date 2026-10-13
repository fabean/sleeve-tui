//go:build integration

package player

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDecoderPlaybackAndCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p := New(ctx)
	t.Cleanup(func() {
		if err := p.Stop(); err != nil {
			t.Errorf("stop: %v", err)
		}
	})
	if p.PID() != 0 {
		t.Fatal("decoder started while idle")
	}
	path := filepath.Join(t.TempDir(), "silence.wav")
	length := 16000
	wave := make([]byte, 44+length)
	copy(wave, "RIFF")
	binary.LittleEndian.PutUint32(wave[4:], uint32(36+length))
	copy(wave[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wave[16:], 16)
	binary.LittleEndian.PutUint16(wave[20:], 1)
	binary.LittleEndian.PutUint16(wave[22:], 1)
	binary.LittleEndian.PutUint32(wave[24:], 8000)
	binary.LittleEndian.PutUint32(wave[28:], 16000)
	binary.LittleEndian.PutUint16(wave[32:], 2)
	binary.LittleEndian.PutUint16(wave[34:], 16)
	copy(wave[36:], "data")
	binary.LittleEndian.PutUint32(wave[40:], uint32(length))
	if err := os.WriteFile(path, wave, 0600); err != nil {
		t.Fatal(err)
	}
	if err := p.Load(path, 9); err != nil {
		t.Fatal(err)
	}
	if p.PID() == 0 {
		t.Fatal("decoder didn't start")
	}
	if err := p.Volume(0); err != nil {
		t.Fatal(err)
	}
	if err := p.Pause(true); err != nil {
		t.Fatal(err)
	}
	if err := p.Pause(false); err != nil {
		t.Fatal(err)
	}
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case event := <-p.Events():
		if event.Generation != 9 || event.Reason != "eof" {
			t.Fatalf("end event: %+v", event)
		}
	case <-timer.C:
		t.Fatal("playback didn't complete")
	}
	if err := p.Stop(); err != nil {
		t.Fatal(err)
	}
	if p.PID() != 0 {
		t.Fatal("decoder survived stop")
	}
	if err := p.LoadAt(path, 10, 0.25); err != nil {
		t.Fatal("decoder didn't restart:", err)
	}
}
