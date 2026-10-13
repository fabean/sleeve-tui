package navidrome

import (
	"testing"
)

func TestSortAlbums(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		newest bool
		want   []string
	}{
		{name: "oldest", want: []string{"old", "reissue", "new", "undated"}},
		{name: "newest", newest: true, want: []string{"new", "reissue", "old", "undated"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			albums := []Album{{ID: "new", Name: "A", Year: 2020}, {ID: "undated", Name: "First alphabetically"}, {ID: "old", Name: "Z", Year: 1970}, {ID: "reissue", Year: 2024, Original: Date{Year: 1980, Month: 3, Day: 9}}}
			SortAlbums(albums, tc.newest)
			for i, want := range tc.want {
				if albums[i].ID != want {
					t.Fatalf("position %d = %s, want %s", i, albums[i].ID, want)
				}
			}
			if albums[1].Date() != "1980-03-09" {
				t.Fatal("original release date lost")
			}
		})
	}
}
func TestSortSongs(t *testing.T) {
	t.Parallel()
	songs := []Song{{ID: "d2", Disc: 2, Track: 1}, {ID: "t2", Disc: 1, Track: 2}, {ID: "unknown"}, {ID: "t1", Track: 1}}
	SortSongs(songs)
	for i, want := range []string{"t1", "t2", "unknown", "d2"} {
		if songs[i].ID != want {
			t.Fatalf("position %d = %s, want %s", i, songs[i].ID, want)
		}
	}
}
