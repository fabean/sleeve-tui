package navidrome

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"sleeve-tui/internal/config"
)

type Date struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

func (d Date) String() string {
	if d.Year <= 0 {
		return ""
	}
	result := fmt.Sprintf("%04d", d.Year)
	if d.Month > 0 && d.Month <= 12 {
		result += fmt.Sprintf("-%02d", d.Month)
		if d.Day > 0 && d.Day <= 31 {
			result += fmt.Sprintf("-%02d", d.Day)
		}
	}
	return result
}

type Artist struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Count  int     `json:"albumCount"`
	Albums []Album `json:"album"`
}
type Album struct {
	CoverArt string `json:"coverArt"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Artist   string `json:"artist"`
	ArtistID string `json:"artistId"`
	Year     int    `json:"year"`
	Original Date   `json:"originalReleaseDate"`
	Release  Date   `json:"releaseDate"`
	Count    int    `json:"songCount"`
	Songs    []Song `json:"song"`
}

func (a Album) Date() string {
	if date := a.Original.String(); date != "" {
		return date
	}
	if date := a.Release.String(); date != "" {
		return date
	}
	if a.Year > 0 {
		return fmt.Sprint(a.Year)
	}
	return ""
}

type Song struct {
	CoverArt string `json:"coverArt"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	AlbumID  string `json:"albumId"`
	ArtistID string `json:"artistId"`
	Track    int    `json:"track"`
	Disc     int    `json:"discNumber"`
	Duration int    `json:"duration"`
	Year     int    `json:"year"`
	Genre    string `json:"genre"`
	Format   string `json:"suffix"`
	Bitrate  int    `json:"bitRate"`
}

func SortAlbums(albums []Album, newest bool) {
	slices.SortStableFunc(albums, func(a, b Album) int {
		ad, bd := a.Date(), b.Date()
		if ad == "" && bd != "" {
			return 1
		}
		if bd == "" && ad != "" {
			return -1
		}
		if ad != bd {
			comparison := strings.Compare(ad, bd)
			if newest {
				return -comparison
			}
			return comparison
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
}
func SortSongs(songs []Song) {
	slices.SortStableFunc(songs, func(a, b Song) int {
		ad, bd := max(1, a.Disc), max(1, b.Disc)
		if ad != bd {
			return ad - bd
		}
		if a.Track <= 0 && b.Track > 0 {
			return 1
		}
		if b.Track <= 0 && a.Track > 0 {
			return -1
		}
		return a.Track - b.Track
	})
}

type Client struct {
	connection config.Connection
	http       *http.Client
}

func New(c config.Connection) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 2
	transport.MaxIdleConnsPerHost = 2
	transport.IdleConnTimeout = 30 * time.Second
	return &Client{connection: c, http: &http.Client{
		Timeout:   20 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			// Navidrome URLs contain auth tokens. A redirected cover or API
			// request must not forward the original URL as its referrer.
			req.Header.Del("Referer")
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}}
}
func (c *Client) Close() { c.http.CloseIdleConnections() }
func (c *Client) URL(method string, params url.Values) string {
	u, err := url.Parse(c.connection.Server)
	if err != nil {
		return ""
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/rest/" + method + ".view"
	q := url.Values{"u": {c.connection.User}, "t": {c.connection.Token}, "s": {c.connection.Salt}, "v": {"1.16.1"}, "c": {"sleeve-tui"}, "f": {"json"}}
	for key, values := range params {
		q[key] = values
	}
	u.RawQuery = q.Encode()
	return u.String()
}
func (c *Client) Stream(id string) string {
	return c.URL("stream", url.Values{"id": {id}, "format": {"raw"}})
}

type response struct {
	Status string `json:"status"`
	Error  struct {
		Code int `json:"code"`
	} `json:"error"`
	Artists struct {
		Index []struct {
			Artist []Artist `json:"artist"`
		} `json:"index"`
	} `json:"artists"`
	Artist    Artist `json:"artist"`
	Album     Album  `json:"album"`
	AlbumList struct {
		Albums []Album `json:"album"`
	} `json:"albumList2"`
	Search struct {
		Artists []Artist `json:"artist"`
		Albums  []Album  `json:"album"`
	} `json:"searchResult3"`
}

func (c *Client) get(ctx context.Context, method string, params url.Values) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL(method, params), nil)
	if err != nil {
		return nil, errors.New("invalid server URL; check Settings")
	}
	result, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("cannot reach Navidrome; check the server URL, connection, and certificate")
	}
	if result.StatusCode != http.StatusOK {
		result.Body.Close()
		return nil, fmt.Errorf("Navidrome returned HTTP %d", result.StatusCode)
	}
	return result, nil
}

func (c *Client) request(ctx context.Context, method string, params url.Values) (response, error) {
	result, err := c.get(ctx, method, params)
	if err != nil {
		return response{}, err
	}
	defer result.Body.Close()
	var envelope struct {
		Response response `json:"subsonic-response"`
	}
	// Decode only the library metadata the TUI uses.
	if err := json.NewDecoder(io.LimitReader(result.Body, 16<<20)).Decode(&envelope); err != nil {
		return response{}, errors.New("server returned an invalid or oversized Navidrome response")
	}
	r := envelope.Response
	if r.Status != "ok" {
		if r.Error.Code == 40 || r.Error.Code == 41 {
			return r, errors.New("sign-in failed; check your username and password in Settings")
		}
		return r, errors.New("Navidrome rejected the request; check account permissions")
	}
	return r, nil
}
func (c *Client) Ping(ctx context.Context) error { _, err := c.request(ctx, "ping", nil); return err }
func (c *Client) Artists(ctx context.Context) ([]Artist, error) {
	r, err := c.request(ctx, "getArtists", nil)
	if err != nil {
		return nil, err
	}
	artists := []Artist{}
	for _, index := range r.Artists.Index {
		artists = append(artists, index.Artist...)
	}
	slices.SortStableFunc(artists, func(a, b Artist) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return artists, nil
}
func (c *Client) Artist(ctx context.Context, id string, newest bool) (Artist, error) {
	r, err := c.request(ctx, "getArtist", url.Values{"id": {id}})
	SortAlbums(r.Artist.Albums, newest)
	return r.Artist, err
}
func (c *Client) Album(ctx context.Context, id string) (Album, error) {
	r, err := c.request(ctx, "getAlbum", url.Values{"id": {id}})
	SortSongs(r.Album.Songs)
	for i := range r.Album.Songs {
		s := &r.Album.Songs[i]
		if s.CoverArt == "" {
			s.CoverArt = r.Album.CoverArt
		}
		if s.Album == "" {
			s.Album = r.Album.Name
		}
		if s.AlbumID == "" {
			s.AlbumID = r.Album.ID
		}
		if s.Artist == "" {
			s.Artist = r.Album.Artist
		}
		if s.ArtistID == "" {
			s.ArtistID = r.Album.ArtistID
		}
	}
	return r.Album, err
}
func (c *Client) Albums(ctx context.Context, offset int) ([]Album, error) {
	r, err := c.request(ctx, "getAlbumList2", url.Values{"type": {"alphabeticalByArtist"}, "size": {"100"}, "offset": {fmt.Sprint(offset)}})
	return r.AlbumList.Albums, err
}
func (c *Client) Search(ctx context.Context, query, mode string, offset int) ([]Artist, []Album, error) {
	ac, bc := "0", "100"
	if mode == "artists" {
		ac, bc = "100", "0"
	}
	r, err := c.request(ctx, "search3", url.Values{"query": {query}, "artistCount": {ac}, "albumCount": {bc}, "songCount": {"0"}, "artistOffset": {fmt.Sprint(offset)}, "albumOffset": {fmt.Sprint(offset)}})
	return r.Search.Artists, r.Search.Albums, err
}
func (c *Client) ArtistSongs(ctx context.Context, albums []Album) ([]Song, error) {
	songs := []Song{}
	for _, album := range albums {
		full, err := c.Album(ctx, album.ID)
		if err != nil {
			return nil, err
		}
		songs = append(songs, full.Songs...)
	}
	return songs, nil
}
