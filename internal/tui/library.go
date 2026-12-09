package tui

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"sleeve-tui/internal/navidrome"
)

const indexLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ#"

func artistInitial(name string) int {
	for _, r := range strings.TrimSpace(name) {
		if unicode.IsControl(r) {
			continue
		}
		r = unicode.ToUpper(r)
		if r >= 'A' && r <= 'Z' {
			return int(r - 'A')
		}
		break
	}
	return len(indexLetters) - 1
}

func countArtistInitials(artists []navidrome.Artist) (counts [27]int) {
	for _, artist := range artists {
		counts[artistInitial(artist.Name)]++
	}
	return counts
}

func (m *Model) libraryLines(width, height int) []string {
	p := m.ink()
	lines := []string{p.Muted("  " + m.rowText(-1, width-2))}
	if m.count() == 0 {
		message := "No entries in this collection."
		switch {
		case m.busy:
			message = "Loading…"
		case m.view == "queue":
			message = "Press a on an album or track to queue it."
		case m.query != "":
			message = "No matches. Press / to edit your search."
		}
		return append(lines, "", p.Muted(clip(message, width)))
	}
	end := min(m.count(), m.top+height-1)
	for i := m.top; i < end; i++ {
		row := m.libraryRow(i, width-2, m.top, end-m.top)
		if i == m.selected {
			lines = append(lines, m.selectionRow(row, width))
		} else {
			lines = append(lines, "  "+row)
		}
	}
	return lines
}

// Outside the table, the appearance picker previews at most two rows.
func (m *Model) rowText(index, width int) string {
	first, rows := m.top, m.rows()
	if m.appearanceOpen {
		first, rows = m.selected, 2
	}
	return m.libraryRow(index, width, first, min(rows, m.count()-first))
}

// Each header goes through the same column layout as its rows. Secondary ink
// is only applied to ordinary rows, preserving the theme's selection colors.
func (m *Model) libraryRow(index, width, first, rows int) string {
	p := m.ink()
	header := index < 0
	secondary := func(text string) string {
		if header || index == m.selected {
			return text
		}
		return p.Muted(text)
	}
	titleCell := func(title string, size int) string {
		return pageTitle(title, size, index-first, rows, m.motion.pageFrame)
	}
	switch m.view {
	case "artists":
		initial, title, count := "A–Z", "Artist", "Albums"
		if !header {
			record := m.artists[index]
			group := artistInitial(record.Name)
			initial = ""
			if index == 0 || index == m.top || group != artistInitial(m.artists[index-1].Name) {
				initial = string(indexLetters[group])
			}
			title, count = record.Name, strconv.Itoa(record.Count)
		}
		return secondary(cell(initial, 5)) + titleCell(title, width-12) + secondary(fmt.Sprintf("%7s", count))
	case "artist", "albums":
		date, title, artist, count := "Released", "Album", "Artist", "Tracks"
		if !header {
			record := m.albums[index]
			date, title, artist = record.Date(), record.Name, record.Artist
			if date == "" {
				date = "—"
			}
			count = "—"
			if record.Count > 0 {
				count = strconv.Itoa(record.Count)
			}
		}
		middle := width - 12
		trailing := ""
		if width >= 54 {
			middle -= 7
			trailing = secondary(fmt.Sprintf("%7s", count))
		}
		if m.view == "albums" && width >= 62 {
			artistWidth := (middle - 2) * 2 / 5
			middle -= artistWidth + 2
			trailing = "  " + secondary(cell(artist, artistWidth)) + trailing
		}
		return secondary(cell(date, 12)) + titleCell(title, middle) + trailing
	case "album", "queue":
		num, title, artist, duration := "No.", "Track", "Artist", "Time"
		showLengths := m.view == "album" && width >= 52 && m.longestTrack > 0 && !m.hasSidebar()
		length := "Length"
		if !header {
			var song navidrome.Song
			num = strconv.Itoa(index + 1)
			if m.view == "album" {
				song = m.album.Songs[index]
				if song.Track > 0 {
					num = strconv.Itoa(song.Track)
				}
				if song.Disc > 1 {
					num = fmt.Sprintf("%d.%02d", song.Disc, song.Track)
				}
				if current, ok := m.currentTrack(); ok && current.ID != "" && song.ID == current.ID {
					num = "▶" + num
				}
			} else {
				song = m.queue[index]
				if index == m.queueIndex {
					num = "▶"
				}
			}
			title, artist, duration = song.Title, song.Artist, clock(song.Duration)
			if showLengths && song.Duration > 0 {
				ticks := min(10, max(1, int(float64(song.Duration)/float64(m.longestTrack)*10+.5)))
				length = strings.Repeat("━", ticks)
			} else {
				length = ""
			}
			if m.view == "album" && song.Artist != "" && m.album.Artist != "" && song.Artist != m.album.Artist {
				title = words(title, song.Artist)
			}
		}
		namesWidth := width - 13
		meter := ""
		if showLengths {
			namesWidth -= 12
			meter = "  " + secondary(fit(length, 10))
		}
		trailing := meter + secondary(fmt.Sprintf("%7s", duration))
		if m.view == "queue" && width >= 58 {
			artistWidth := namesWidth / 3
			namesWidth -= artistWidth + 2
			trailing = "  " + secondary(cell(artist, artistWidth)) + trailing
		}
		return secondary(cell(num, 6)) + titleCell(title, namesWidth) + trailing
	}
	return ""
}

func (m *Model) sidebar(width, height int) []string {
	if m.hasCoverSidebar() {
		return m.artSidebar(width, height)
	}
	p := m.ink()
	if song, ok := m.currentTrack(); ok {
		return m.listeningPanel(song, width, height)
	}
	if m.selected < 0 || m.selected >= m.count() {
		return nil
	}
	var lines []string
	switch m.view {
	case "artists":
		artist := m.artists[m.selected]
		lines = []string{p.Muted("Artist"), p.Strong(clean(artist.Name)), p.Muted(quantity(artist.Count, "album")), ""}
		group := artistInitial(artist.Name)
		index := string(indexLetters[group])
		lines = append(lines, pair(p.Strong("Artists by initial"), p.Muted(index+" · "+strconv.Itoa(m.indexCounts[group])), width))
		lines = append(lines, p.profileChart(m.indexCounts[:], group, len(indexLetters), 3)...)
		lines = append(lines, p.Muted(indexLetters), "", p.Accent("Enter")+" Browse releases")
	case "artist", "albums":
		album := m.albums[m.selected]
		count := ""
		if album.Count > 0 {
			count = quantity(album.Count, "track")
		}
		lines = []string{p.Muted("Release"), p.Strong(clean(album.Name)), clean(album.Artist), p.Muted(words(album.Date(), count)), ""}
		if len(m.albums) > 1 {
			lines = append(lines, m.recordProfile("Tracks per release", width, len(m.albums), strconv.Itoa, func(i int) int {
				return m.albums[i].Count
			})...)
		}
		lines = append(lines, p.Accent("Enter")+" Browse tracks")
	case "album":
		song := m.album.Songs[m.selected]
		runtime := ""
		if m.albumSeconds > 0 {
			runtime = clock(m.albumSeconds) + " total"
		}
		lines = []string{pair(p.Muted("Album"), p.Muted(runtime), width)}
		lines = append(lines, m.recordProfile("Track lengths", width, len(m.album.Songs), clock, func(i int) int {
			return m.album.Songs[i].Duration
		})...)
		track := fmt.Sprintf("Track %d", m.selected+1)
		if song.Track > 0 {
			track = fmt.Sprintf("Track %d", song.Track)
		}
		if song.Disc > 1 {
			track = fmt.Sprintf("Disc %d  ·  %s", song.Disc, track)
		}
		lines = append(lines, pair(p.Muted(track), p.Muted(clock(song.Duration)), width), p.Strong(clean(song.Title)), clean(song.Artist))
		var bitrate, year string
		if song.Bitrate > 0 {
			bitrate = fmt.Sprintf("%d kbps", song.Bitrate)
		}
		if song.Year > 0 {
			year = strconv.Itoa(song.Year)
		}
		for _, line := range []string{words(strings.ToUpper(song.Format), bitrate), words(song.Genre, year)} {
			if line != "" {
				lines = append(lines, p.Muted(line))
			}
		}
		lines = append(lines, "", p.Accent("Enter")+" Play from here")
	}
	return lines
}

// Large box sets and release lists show a window around the selection. Each
// column is a real record, and the labels give its position in the whole list.
func (m *Model) recordProfile(label string, width, count int, format func(int) string, value func(int) int) []string {
	p := m.ink()
	if count < 2 {
		return nil
	}
	window := min(count, max(1, width/2))
	first := min(max(0, m.selected-window/2), count-window)
	values := make([]int, window)
	peak := 0
	for i := range values {
		values[i] = max(0, value(first+i))
		peak = max(peak, values[i])
	}
	if peak == 0 {
		return nil
	}
	lines := []string{pair(p.Strong(label), p.Muted("max "+format(peak)), width)}
	lines = append(lines, p.profileChart(values, m.selected-first, width, 4)...)
	var axis strings.Builder
	for i := range values {
		span := (i+1)*width/window - i*width/window
		number := strconv.Itoa(first + i + 1)
		if window > 8 && i != 0 && i != window-1 || len(number) > span {
			number = ""
		}
		axis.WriteString(fit(strings.Repeat(" ", (span-len(number))/2)+number, span))
	}
	return append(lines, p.Muted(axis.String()), "")
}

func (p themeStyles) profileChart(values []int, focus, width, height int) []string {
	const levels = " ▁▂▃▄▅▆▇█"
	blocks := []rune(levels)
	peak := 1
	for _, value := range values {
		peak = max(peak, value)
	}
	lines := make([]string, 0, height+1)
	center := 0
	for y := height - 1; y >= 0; y-- {
		var before, focused, after strings.Builder
		for i, value := range values {
			left, right := i*width/len(values), (i+1)*width/len(values)
			span := right - left
			fill := max(1, min(4, span-1))
			pad := (span - fill) / 2
			level := min(8, max(0, int(float64(value)/float64(peak)*float64(8*height)+0.5)-8*y))
			run := &before
			switch {
			case i == focus:
				center = left + (span-1)/2
				run = &focused
			case i > focus:
				run = &after
			}
			run.WriteString(strings.Repeat(" ", pad))
			run.WriteString(strings.Repeat(string(blocks[level]), fill))
			run.WriteString(strings.Repeat(" ", span-fill-pad))
		}
		lines = append(lines, p.MeterLow(before.String())+p.Accent(focused.String())+p.MeterLow(after.String()))
	}
	return append(lines, strings.Repeat(" ", center)+p.Accent("▴"))
}

func (m *Model) listeningPanel(song navidrome.Song, width, height int) []string {
	p := m.ink()
	position := fmt.Sprintf("%d / %d", m.queueIndex+1, len(m.queue))
	lines := []string{pair(p.Accent(m.playbackState()), p.Muted(position), width),
		p.Strong(clean(song.Title)), p.Muted(words(song.Artist, song.Album)), "",
		pair(p.Strong(visualModes[m.visual.mode]), p.Muted("v  Change"), width)}
	upNext := min(3, len(m.queue)-m.queueIndex-1)
	reserve := 6
	if upNext > 0 {
		reserve += 2 + upNext
	}
	graphRows := min(12, max(2, height-reserve))
	lines = append(lines, m.plot(width, graphRows)...)
	lines = append(lines, m.visualLegend(width))
	if upNext > 0 {
		lines = append(lines, "", p.Muted("Up next"))
		for i := 1; i <= upNext; i++ {
			s := m.queue[m.queueIndex+i]
			lines = append(lines, pair(clean(s.Title), p.Muted(clock(s.Duration)), width))
		}
	}
	return lines
}
