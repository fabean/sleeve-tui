package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Colors refer to the terminal palette so Omarchy owns the visual theme.
func accent(s string) string { return "\x1b[1;36m" + s + "\x1b[0m" }
func strong(s string) string { return "\x1b[1m" + s + "\x1b[0m" }
func fit(s string, width int) string {
	s = ansi.Truncate(s, max(0, width), "…")
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}
func cell(s string, width int) string { return fit(clean(s), width) }
func rule(width int) string           { return strings.Repeat("─", max(0, width)) }
func pair(left, right string, width int) string {
	right = ansi.Truncate(right, width/2, "…")
	return fit(left, width-ansi.StringWidth(right)) + right
}

func (m *Model) View() tea.View {
	width := min(140, max(1, m.width))
	if m.height < 16 || width < 45 {
		v := tea.NewView("Sleeve needs 45 columns × 16 rows.\nPress q or Ctrl+C to quit.")
		v.AltScreen = true
		return v
	}
	inner := width - 4
	tabs := "1 Artists   2 Albums   Tab Queue"
	active := "1 Artists"
	if m.mode == "albums" {
		active = "2 Albums"
	}
	if m.view == "queue" {
		active = "Tab Queue"
	}
	tabs = strings.Replace(tabs, active, accent(active), 1)
	lines := []string{
		pair(strong("SLEEVE")+"   "+tabs, "s Settings  ? Help", inner),
		rule(inner),
		pair(strong(clean(m.heading())), m.counter(), inner),
		m.subtitle(),
		"",
	}
	bodyWidth := inner
	sidebarWidth := 0
	if width >= 110 && !m.help && m.view != "settings" && m.view != "details" {
		sidebarWidth = min(36, inner/3)
		bodyWidth = inner - sidebarWidth - 5
	}
	body := m.body(bodyWidth)
	side := m.sidebar(sidebarWidth)
	for i := range m.rows() + 1 {
		line := ""
		if i < len(body) {
			line = body[i]
		}
		line = fit(line, bodyWidth)
		if sidebarWidth > 0 {
			detail := ""
			if i < len(side) {
				detail = side[i]
			}
			line += "  │  " + fit(detail, sidebarWidth)
		}
		lines = append(lines, line)
	}
	status := clean(m.status)
	if m.busy {
		status = "Loading…"
	}
	if m.searching {
		status = accent("Search / ") + clean(m.searchInput) + "_  ·  Enter search  Esc cancel"
	}
	lines = append(lines, fit(status, inner), rule(inner))
	lines = append(lines, m.playerLines(inner)...)
	lines = append(lines, m.hints())
	for i := range lines {
		lines[i] = strings.Repeat(" ", max(0, (m.width-width)/2)+2) + fit(lines[i], inner) + "  "
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "Sleeve TUI · " + safeURL(m.connection.Server)
	return v
}

func (m *Model) heading() string {
	if m.help {
		return "Keyboard controls"
	}
	switch m.view {
	case "artists":
		return "Artists"
	case "albums":
		return "Albums"
	case "artist":
		return m.artist.Name
	case "album":
		return m.album.Name
	case "queue":
		return "Queue"
	case "details":
		return "Current track"
	case "settings":
		return "Navidrome connection"
	}
	return "Library"
}
func (m *Model) counter() string {
	if m.count() == 0 || m.help {
		return ""
	}
	return fmt.Sprintf("%d–%d / %d", m.top+1, min(m.top+m.rows(), m.count()), m.count())
}
func (m *Model) subtitle() string {
	switch {
	case m.help:
		return "j / k scroll controls · Esc returns to your music"
	case m.view == "artist":
		order := "Oldest first"
		if m.connection.Newest {
			order = "Newest first"
		}
		return fmt.Sprintf("%d albums · %s · o reverse order", len(m.albums), order)
	case m.view == "album":
		return clean(m.album.Artist) + " · " + m.album.Date() + fmt.Sprintf(" · %d tracks", len(m.album.Songs))
	case m.view == "queue":
		return "Albums play in the order you add them"
	case m.view == "settings":
		return "Your password is never saved; only the connection token is stored."
	case m.query != "" && m.view == m.mode:
		return "Results for “" + clean(m.query) + "” · / search again"
	}
	return "Browse your collection · / search"
}
func (m *Model) body(width int) []string {
	if m.help {
		lines := []string{
			strong("Library"), "1 / 2  Artists / Albums · Enter open",
			"p  Play album / artist · a / A queue",
			"/  Search · o reverse release order",
			"j / k  Navigate · PgUp / PgDn scroll",
			"g / G  First / last · [ / ] pages",
			strong("Playback"), "Space pause · n / b next / previous",
			"h / l seek −/+10s · + / − volume",
			"Tab queue · i track details · x stop",
			"d remove / c clear upcoming queue",
			"s settings · Esc return · q quit",
		}
		start := min(m.helpOffset, max(0, len(lines)-(m.rows()+1)))
		return lines[start:]
	}
	if m.view == "settings" {
		lines := []string{"Tab selects a field · Ctrl+S connects", ""}
		for i, label := range []string{"Server URL", "Username", "Password"} {
			value := clean(m.form[i])
			if i == 2 {
				value = strings.Repeat("*", utf8.RuneCountInString(m.form[i]))
			}
			line := cell(label, 12) + cell(value, max(1, width-14))
			if i == m.field {
				line = "\x1b[7m" + fit(line, width) + "\x1b[0m"
			}
			lines = append(lines, line)
		}
		return append(lines, "Enter advances or connects · Esc returns")
	}
	if m.view == "details" {
		if m.queueIndex < 0 || m.queueIndex >= len(m.queue) {
			return []string{"Choose an album to begin listening."}
		}
		s := m.queue[m.queueIndex]
		return []string{strong(clean(s.Title)), clean(s.Artist), clean(s.Album), "",
			fmt.Sprintf("Disc %d · Track %d · %s", max(1, s.Disc), s.Track, clock(s.Duration)),
			fmt.Sprintf("%s · %d kbps · %d", strings.ToUpper(clean(s.Format)), s.Bitrate, s.Year), clean(s.Genre),
			"", "Tab opens your queue"}
	}
	lines := []string{accent(m.tableHeader(width))}
	for i := m.top; i < min(m.count(), m.top+m.rows()); i++ {
		line := "  " + m.tableRow(i, width-2)
		if i == m.selected {
			line = "\x1b[7m" + "> " + m.tableRow(i, width-2) + "\x1b[0m"
		}
		lines = append(lines, fit(line, width))
	}
	if m.count() == 0 {
		message := "No results. Press / to try another search."
		if m.view == "queue" {
			message = "Your queue is empty. Press a on an album to add it."
		}
		if m.busy {
			message = "Loading your library…"
		}
		lines = append(lines, "", cell(message, width))
	}
	return lines
}
func (m *Model) tableHeader(width int) string {
	switch m.view {
	case "artists":
		return "  " + cell("ARTIST", width-12) + "    ALBUMS"
	case "artist", "albums":
		if m.view == "albums" && width-2 >= 75 {
			titleWidth := (width - 16) * 3 / 5
			return "  " + cell("RELEASE", 12) + cell("ALBUM", titleWidth) + "  ARTIST"
		}
		return "  " + cell("RELEASE", 12) + "ALBUM"
	case "album":
		return "  " + cell("TRACK", 7) + cell("TITLE", width-16) + "   TIME"
	case "queue":
		return "  " + cell("#", 5) + cell("TRACK / ARTIST", width-14) + "   TIME"
	}
	return ""
}
func (m *Model) tableRow(i, width int) string {
	switch m.view {
	case "artists":
		a := m.artists[i]
		return cell(a.Name, width-10) + fmt.Sprintf("%10d", a.Count)
	case "artist", "albums":
		a := m.albums[i]
		date := a.Date()
		if date == "" {
			date = "—"
		}
		if m.view == "albums" && width >= 75 {
			titleWidth := (width - 14) * 3 / 5
			return cell(date, 12) + cell(a.Name, titleWidth) + "  " + cell(a.Artist, width-14-titleWidth)
		}
		return cell(date, 12) + cell(a.Name, width-12)
	case "album":
		s := m.album.Songs[i]
		return cell(fmt.Sprintf("%d.%02d", max(1, s.Disc), s.Track), 7) + cell(s.Title, width-14) + fmt.Sprintf("%7s", clock(s.Duration))
	case "queue":
		s := m.queue[i]
		marker := fmt.Sprint(i + 1)
		if i == m.queueIndex {
			marker = "▶"
		}
		return cell(marker, 5) + cell(s.Title+" / "+s.Artist, width-12) + fmt.Sprintf("%7s", clock(s.Duration))
	}
	return ""
}
func (m *Model) sidebar(width int) []string {
	if width == 0 {
		return nil
	}
	lines := []string{accent("Selection"), ""}
	if m.selected < m.count() {
		switch m.view {
		case "artists":
			a := m.artists[m.selected]
			lines = append(lines, strong(cell(a.Name, width)), albumCount(a.Count), "", "Enter  Browse albums", "p      Play full artist", "a      Queue full artist")
		case "artist", "albums":
			a := m.albums[m.selected]
			lines = append(lines, strong(cell(a.Name, width)), cell(a.Artist, width), a.Date(), fmt.Sprintf("%d tracks", a.Count), "", "Enter  Browse tracks", "p      Play full album", "a      Queue album")
		case "album", "queue":
			songs := m.queue
			if m.view == "album" {
				songs = m.album.Songs
			}
			s := songs[m.selected]
			lines = append(lines, strong(cell(s.Title, width)), cell(s.Artist, width), cell(s.Album, width), clock(s.Duration), "", "Enter  Play track", "a      Queue track")
			if m.view == "queue" {
				lines[len(lines)-1] = "d      Remove upcoming track"
			}
		}
	}
	if m.queueIndex >= 0 && m.queueIndex+1 < len(m.queue) {
		lines = append(lines, "", accent("Up next"), "")
		for i := m.queueIndex + 1; i < min(len(m.queue), m.queueIndex+4); i++ {
			lines = append(lines, cell(m.queue[i].Title, width), cell(m.queue[i].Artist, width), "")
		}
	}
	return lines
}
func (m *Model) playerLines(width int) []string {
	if m.queueIndex < 0 || m.queueIndex >= len(m.queue) {
		return []string{strong("Ready to listen"), "Choose an album · p plays it from the beginning"}
	}
	s := m.queue[m.queueIndex]
	state := "Stopped"
	if m.playing {
		state = "Playing"
	}
	if m.paused {
		state = "Paused"
	}
	title := accent(state) + "  " + strong(clean(s.Title)) + " · " + clean(s.Artist)
	title = pair(title, fmt.Sprintf("Vol %d%%  %d/%d", m.volume, m.queueIndex+1, len(m.queue)), width)
	meterWidth := max(5, width-25)
	fraction := 0.0
	if s.Duration > 0 {
		fraction = min(1, max(0, m.position/float64(s.Duration)))
	}
	filled := int(fraction * float64(meterWidth))
	meter := accent(strings.Repeat("━", filled)) + strings.Repeat("─", meterWidth-filled)
	return []string{title, fmt.Sprintf("%5s  %s  %s", clock(int(m.position)), meter, clock(s.Duration))}
}
func (m *Model) hints() string {
	if m.help {
		return "Esc close help · q quit"
	}
	if m.view == "settings" {
		return "Tab next field · Ctrl+S connect · Esc return"
	}
	if m.view == "queue" {
		return "Enter play · d remove · c clear upcoming · Space pause · Tab library"
	}
	if m.view == "details" {
		return "Space pause · Tab queue · Esc library"
	}
	hint := "Enter open · p play album/artist · a queue · / search · Space pause"
	if m.more {
		hint += " · ] next page"
	}
	return hint
}

func albumCount(n int) string {
	if n == 1 {
		return "1 album"
	}
	return fmt.Sprintf("%d albums", n)
}
