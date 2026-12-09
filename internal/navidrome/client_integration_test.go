//go:build integration

package navidrome

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sleeve-tui/internal/config"
)

func TestClientLibraryAndAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("u") != "a+b & c" {
			t.Errorf("username encoding: %q", r.URL.Query().Get("u"))
		}
		if r.URL.Query().Has("p") {
			t.Error("password in query")
		}
		response := map[string]any{"status": "ok"}
		switch r.URL.Path {
		case "/music/rest/ping.view":
		case "/music/rest/getArtist.view":
			response["artist"] = Artist{ID: "artist", Albums: []Album{{ID: "new", Year: 2020}, {ID: "old", Year: 1970}}}
		case "/music/rest/getAlbum.view":
			id := r.URL.Query().Get("id")
			response["album"] = Album{ID: id, Name: id, Artist: "An Artist", CoverArt: id + "-cover", Songs: []Song{{ID: id + "-2", Track: 2, CoverArt: "single"}, {ID: id + "-1", Track: 1}}}
		case "/music/rest/search3.view":
			if r.URL.Query().Get("songCount") != "0" || r.URL.Query().Get("albumOffset") != "100" {
				t.Error("search pagination parameters")
			}
			response["searchResult3"] = map[string]any{"album": []Album{{ID: "match"}}}
		default:
			response["status"] = "failed"
			response["error"] = map[string]int{"code": 40}
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"subsonic-response": response}); err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	defer server.Close()
	client := New(config.Connection{Server: server.URL + "/music/", User: "a+b & c", Token: "token", Salt: "salt"})
	defer client.Close()
	if err := client.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	artist, err := client.Artist(t.Context(), "artist", false)
	if err != nil {
		t.Fatal(err)
	}
	songs, err := client.ArtistSongs(t.Context(), artist.Albums)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"old-1", "old-2", "new-1", "new-2"} {
		if songs[i].ID != want {
			t.Fatalf("artist playback index %d: %s", i, songs[i].ID)
		}
	}
	if songs[0].AlbumID != "old" || songs[0].Artist != "An Artist" {
		t.Fatal("missing track detail fallback")
	}
	if songs[0].CoverArt != "old-cover" || songs[1].CoverArt != "single" {
		t.Fatal("missing album artwork fallback or overwritten song artwork")
	}
	_, albums, err := client.Search(t.Context(), "AC/DC", "albums", 100)
	if err != nil || len(albums) != 1 {
		t.Fatalf("search: %v %v", albums, err)
	}
	_, err = client.request(context.Background(), "denied", nil)
	if err == nil || !strings.Contains(err.Error(), "sign-in failed") {
		t.Fatalf("auth error: %v", err)
	}
	if strings.Contains(err.Error(), "token") {
		t.Fatal("credentials in error")
	}
}
