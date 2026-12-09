//go:build integration

package navidrome

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sleeve-tui/internal/config"
)

func TestCoverFetchesAndBoundsThumbnail(t *testing.T) {
	const id = "al-雪 +&/?"
	img := image.NewRGBA(image.Rect(0, 0, 512, 256))
	for y := range 256 {
		for x := range 512 {
			c := color.RGBA{R: 255, A: 255}
			if x%2 == 1 {
				c = color.RGBA{B: 255, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	imageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Referer() != "" {
			t.Error("redirect forwarded an authenticated URL")
		}
		w.Write(data.Bytes())
	}))
	defer imageServer.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/music/rest/getCoverArt.view" || q.Get("id") != id || q.Get("size") != "256" ||
			q.Get("u") != "listener" || q.Get("t") != "private-token" || q.Get("s") != "salt" {
			t.Error("incorrect authenticated cover request")
		}
		http.Redirect(w, r, imageServer.URL, http.StatusFound)
	}))
	defer server.Close()
	client := New(config.Connection{Server: server.URL + "/music", User: "listener", Token: "private-token", Salt: "salt"})
	defer client.Close()
	got, err := client.Cover(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds() != image.Rect(0, 0, 256, 128) {
		t.Fatalf("unexpected thumbnail bounds %v", got.Bounds())
	}
	if pixel := color.RGBAModel.Convert(got.At(0, 0)).(color.RGBA); pixel != (color.RGBA{R: 127, B: 127, A: 255}) {
		t.Errorf("thumbnail lost fine image detail: %v", pixel)
	}
}

func TestCoverFormatsAndInvalidResponses(t *testing.T) {
	var pngData, jpegData, gifData bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	if err := png.Encode(&pngData, img); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&jpegData, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&gifData, img, nil); err != nil {
		t.Fatal(err)
	}
	// DecodeConfig reads the patched IHDR before the decoder encounters the
	// original pixel data, so a dimension rejection proves the preflight ran.
	huge := bytes.Clone(pngData.Bytes())
	binary.BigEndian.PutUint32(huge[16:20], 3000)
	binary.BigEndian.PutUint32(huge[20:24], 3000)
	binary.BigEndian.PutUint32(huge[29:33], crc32.ChecksumIEEE(huge[12:29]))
	files := map[string][]byte{"png": pngData.Bytes(), "gif": gifData.Bytes(), "jpeg": jpegData.Bytes(), "bad": []byte(`{"error":"private-token"}`), "huge": huge}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if id == "chunked" {
			w.(http.Flusher).Flush()
			var chunk [65536]byte
			for i := 0; i <= maxCoverBytes; i += len(chunk) {
				if _, err := w.Write(chunk[:]); err != nil {
					return
				}
			}
			return
		}
		if data, ok := files[id]; ok {
			w.Write(data)
			return
		}
		http.Error(w, "private-token", http.StatusNotFound)
	}))
	defer server.Close()
	client := New(config.Connection{Server: server.URL, Token: "private-token"})
	defer client.Close()
	for _, id := range []string{"png", "jpeg", "gif"} {
		got, err := client.Cover(t.Context(), id)
		if err != nil || got.Bounds() != img.Bounds() {
			t.Fatalf("could not load %s cover: %v", id, err)
		}
	}
	for id, want := range map[string]string{"": "no cover", "bad": "invalid cover", "huge": "dimensions", "chunked": "too large", "absent": "404"} {
		got, err := client.Cover(t.Context(), id)
		if got != nil || err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "private-token") {
			t.Fatalf("expected safe diagnostic for %q: %v", id, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.Cover(ctx, "png"); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled cover request: %v", err)
	}
}
