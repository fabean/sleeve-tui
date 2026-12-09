package tui

import (
	"context"
	"image"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/navidrome"
)

type coverTarget struct{ id, title, artist string }

func (m *Model) coverTarget() coverTarget {
	var a navidrome.Album
	switch m.view {
	case "album":
		a = m.album
	case "albums", "artist":
		if m.selected < 0 || m.selected >= len(m.albums) {
			return coverTarget{}
		}
		a = m.albums[m.selected]
	default:
		s, ok := m.currentTrack()
		if m.view == "queue" && m.selected >= 0 && m.selected < len(m.queue) {
			s, ok = m.queue[m.selected], true
		}
		if ok {
			return coverTarget{s.CoverArt, s.Album, s.Artist}
		}
		return coverTarget{}
	}
	id := a.CoverArt
	if id == "" && m.view == "album" && len(a.Songs) > 0 {
		id = a.Songs[0].CoverArt
	}
	return coverTarget{id, a.Name, a.Artist}
}

type coverEntry struct {
	id       string
	img      image.Image
	failedAt time.Time
}
type coverResult struct {
	gen uint64
	id  string
	img image.Image
}
type coverSize struct {
	cols, rows int
	mode       coverMode
}

type coverStore struct {
	client  *navidrome.Client
	id      string
	gen     uint64
	cancel  context.CancelFunc
	entries []coverEntry
	current coverEntry
	size    coverSize
	lines   []string
}

func (s *coverStore) stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

func (m *Model) wantsCover() bool {
	if !m.canDisplay() || m.appearanceOpen || m.help || m.searching || m.view == "settings" {
		return false
	}
	if m.coverOpen {
		return true
	}
	if m.focus {
		return false
	}
	if m.view == "details" {
		l := m.sceneLayout(m.columns().inner, m.bodyHeight())
		return !m.sceneMenu && l.rackWidth > 0 && l.plot > 0 && m.bodyHeight()-l.first-l.visible >= 6
	}
	return m.hasSidebar() && m.bodyHeight() >= 9
}

func (m *Model) syncCover(cmd tea.Cmd) tea.Cmd {
	s := &m.covers
	if s.client != m.client {
		s.stop()
		*s = coverStore{client: m.client, gen: s.gen + 1}
	}
	id := ""
	if m.wantsCover() {
		id = m.coverTarget().id
	}
	if id == s.id {
		return cmd
	}
	s.stop()
	s.id = id
	s.gen++
	s.current = coverEntry{}
	s.lines = nil
	if id == "" || s.client == nil {
		return cmd
	}
	for i, e := range s.entries {
		if e.id != id {
			continue
		}
		s.entries = slices.Delete(s.entries, i, i+1)
		if e.img != nil || time.Since(e.failedAt) < 30*time.Second {
			s.entries = append(s.entries, e)
			s.current = e
			return cmd
		}
		break
	}
	ctx, cancel := context.WithCancel(m.ctx)
	s.cancel = cancel
	client, gen := s.client, s.gen
	return tea.Batch(cmd, func() tea.Msg {
		// Coalesce a burst of cursor movements before starting an HTTP request.
		timer := time.NewTimer(100 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
		}
		img, _ := client.Cover(ctx, id)
		return coverResult{gen, id, img}
	})
}

func (m *Model) receiveCover(r coverResult) {
	s := &m.covers
	if r.gen != s.gen || r.id != s.id {
		return
	}
	s.stop()
	e := coverEntry{id: r.id, img: r.img}
	if r.img == nil {
		e.failedAt = time.Now()
	}
	if len(s.entries) >= 6 {
		s.entries = slices.Delete(s.entries, 0, 1)
	}
	s.entries = append(s.entries, e)
	s.current = e
	s.lines = nil
}

func (m *Model) coverStyle() coverMode {
	if currentStyles().accent == "" {
		return coverASCII
	}
	if m.coverOpen {
		return m.coverViewMode
	}
	if m.hacker() {
		return coverPhosphor
	}
	return coverColor
}
func (m *Model) openCover() {
	m.coverViewMode = m.coverStyle()
	m.coverOpen = true
}

func (m *Model) coverLines(cols, rows int) []string {
	s := &m.covers
	if s.current.img == nil || s.current.id != m.coverTarget().id || cols <= 0 || rows <= 0 {
		return nil
	}
	size := coverSize{cols, rows, m.coverStyle()}
	if s.size != size || s.lines == nil {
		s.size = size
		s.lines = renderCover(s.current.img, cols, rows, size.mode)
	}
	return s.lines
}

func (m *Model) retryCover() {
	s := &m.covers
	if s.current.failedAt.IsZero() {
		return
	}
	s.entries = slices.DeleteFunc(s.entries, func(e coverEntry) bool { return e.id == s.id })
	s.id = ""
}

func (m *Model) largeCover() []string {
	p := m.ink()
	target := m.coverTarget()
	w, h := m.width, m.height
	lines := make([]string, h)
	mode := m.coverStyle()
	style := [...]string{coverColor: "Color", coverPhosphor: "Phosphor", coverASCII: "ASCII"}[mode]
	title := clean(target.title)
	if title == "" {
		title = "Album art"
	}
	lines[0] = " " + pair(p.Strong(title), p.Accent(style), w-2)
	lines[1] = " " + p.Muted(clip(clean(target.artist), w-2))
	rows := m.coverLines(min(180, w-4), min(90, h-5))
	if len(rows) > 0 {
		top := 3 + (h-5-len(rows))/2
		margin := strings.Repeat(" ", max(0, (w-textWidth(rows[0]))/2))
		for i, line := range rows {
			lines[top+i] = margin + line
		}
	} else {
		msg := "Loading cover…"
		switch {
		case target.id == "" && target.title == "":
			msg = "Choose an album to see its cover."
		case target.id == "":
			msg = "No cover art for this album."
		case m.covers.current.id == target.id && !m.covers.current.failedAt.IsZero():
			msg = "Cover unavailable. Press r to retry."
		}
		lines[h/2] = centered(p.Muted(msg), w)
	}
	hint := "v  Change style"
	if currentStyles().accent == "" {
		hint = "ASCII cover"
	}
	lines[h-1] = " " + pair(p.Muted(hint), p.Muted("Esc  Back"), w-2)
	return lines
}

// The thumbnail is drawn above its caption so the image and expand action
// share a predictable hit area in both the player and library.
func (m *Model) coverThumbnail(width, height int) []string {
	rows := m.coverLines(width, height-1)
	if len(rows) == 0 {
		return nil
	}
	lines := make([]string, 0, len(rows)+1)
	for _, row := range rows {
		lines = append(lines, centered(row, width))
	}
	return append(lines, centered(m.ink().Muted("z  Enlarge"), width))
}

func (m *Model) hasCoverSidebar() bool {
	return m.hasSidebar() && m.bodyHeight() >= 9 && m.covers.current.img != nil && m.covers.current.id == m.coverTarget().id
}

func libraryThumbHeight(height int) int { return min(15, max(4, (height+1)/2)) }

func (m *Model) artSidebar(width, height int) []string {
	p := m.ink()
	album := m.coverTarget()
	subtitle := album.artist
	switch m.view {
	case "album":
		subtitle = words(subtitle, m.album.Date())
	case "albums", "artist":
		subtitle = words(subtitle, m.albums[m.selected].Date())
	}
	lines := []string{p.Strong(clean(album.title)), p.Muted(clean(subtitle)), ""}
	lines = append(lines, m.coverThumbnail(width, libraryThumbHeight(height))...)
	left := height - len(lines) - 1
	if left < 2 {
		return lines
	}
	lines = append(lines, "")
	if song, ok := m.currentTrack(); ok && (m.playing || m.paused) {
		lines = append(lines, pair(p.Accent(m.playbackState()), p.Muted(visualModes[m.visual.mode]), width), p.Strong(clean(song.Title)))
		if graphRows := min(10, left-2); graphRows > 0 {
			lines = append(lines, m.visual.chart(width, graphRows, p)...)
		}
		return lines
	}
	switch m.view {
	case "album":
		lines = append(lines, pair(p.Strong("Tracks"), p.Muted(clock(m.albumSeconds)+" total"), width))
		if left >= 8 {
			lines = append(lines, m.recordProfile("Track lengths", width, len(m.album.Songs), clock, func(i int) int { return m.album.Songs[i].Duration })...)
		} else if m.selected >= 0 && m.selected < len(m.album.Songs) {
			s := m.album.Songs[m.selected]
			lines = append(lines, pair(clean(s.Title), p.Muted(clock(s.Duration)), width))
		}
	case "artist", "albums":
		a := m.albums[m.selected]
		if a.Count > 0 {
			lines = append(lines, p.Muted(quantity(a.Count, "track")))
		}
		lines = append(lines, p.Accent("Enter")+" Browse tracks")
	}
	return lines
}
