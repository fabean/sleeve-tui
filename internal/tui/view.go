package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/navidrome"
)

func (m *Model) currentTrack() (navidrome.Song, bool) {
	if m.queueIndex >= 0 && m.queueIndex < len(m.queue) {
		return m.queue[m.queueIndex], true
	}
	return navidrome.Song{}, false
}

func (m *Model) playbackState() string {
	switch {
	case m.paused && m.loading:
		return "Pausing"
	case m.paused:
		return "Paused"
	case m.loading && m.playing:
		return "Opening"
	case m.playing:
		return "Playing"
	default:
		return "Stopped"
	}
}

func words(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, s := range parts {
		if s = strings.TrimSpace(clean(s)); s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, "  ·  ")
}

func quantity(n int, unit string) string {
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", n, unit)
}

func (m *Model) hasSidebar() bool {
	return m.width >= 110 && !m.help && m.view != "settings" && m.view != "details"
}

func (m *Model) headerHeight() int {
	if m.height >= 24 {
		return 6
	}
	return 4
}

func (m *Model) bodyHeight() int {
	h := m.height - m.headerHeight() - 2 // bottom rule and keyboard hints
	if _, ok := m.currentTrack(); ok && !m.help && m.view != "settings" {
		h -= 2
	}
	if m.status != "" || m.busy {
		h--
	}
	return max(1, h)
}

func (m *Model) rows() int { return max(1, m.bodyHeight()-1) }

func (m *Model) View() tea.View {
	p := m.ink()
	layout := m.columns()
	if !m.canDisplay() {
		width := min(152, max(1, m.width))
		v := tea.NewView(fit("Resize to 38 × 12", width) + "\n" + clip("Ctrl+C  Quit", width))
		v.AltScreen = true
		return v
	}
	if m.appearanceOpen {
		return m.terminalView(m.appearanceLines(m.width, m.height), 0, m.width)
	}
	if m.coverOpen {
		return m.terminalView(m.largeCover(), 0, m.width)
	}
	if m.focus {
		return m.terminalView(m.focusLines(), 0, m.width)
	}
	inner := layout.inner
	nav := m.nav(inner)
	lines := []string{nav, m.upperRule(inner)}
	if song, ok := m.currentTrack(); ok && m.view == "details" && !m.help && !m.searching && m.height >= 24 {
		lines = append(lines, m.trackHeading(song, inner)...)
	} else if m.hasSleeveMark() {
		lines = append(lines, m.sleeveHeading(inner)...)
	} else {
		if m.height >= 24 {
			lines = append(lines, "")
		}
		lines = append(lines, m.headingLine(inner), m.subtitle(inner))
		if m.height >= 24 {
			lines = append(lines, "")
		}
	}

	bodyWidth, sideWidth := layout.body, layout.side
	height := m.bodyHeight()
	body := m.content(bodyWidth, height)
	var side []string
	if sideWidth > 0 {
		side = m.sidebar(sideWidth, height)
	}
	for y := range height {
		line := ""
		if y < len(body) {
			line = body[y]
		}
		if sideWidth > 0 {
			right := ""
			if y < len(side) {
				right = side[y]
			}
			line = fit(line, bodyWidth) + p.Muted("  │  ") + right
		}
		lines = append(lines, line)
	}
	if m.busy || m.status != "" {
		status := clean(m.status)
		if status == "" {
			status = "Loading…"
		}
		lines = append(lines, clip(status, inner))
	}
	lines = append(lines, m.lowerRule(inner))
	if song, ok := m.currentTrack(); ok && !m.help && m.view != "settings" {
		lines = append(lines, m.transport(song, inner)...)
	}
	lines = append(lines, m.hints(inner))
	return m.terminalView(lines, layout.left, inner)
}

func (m *Model) terminalView(lines []string, margin, inner int) tea.View {
	p := m.ink()
	left := strings.Repeat(" ", margin)
	for i, line := range lines {
		lines[i] = left + clip(line, inner)
		if p.paper != "" {
			// Fill even the outer margins, and restore the local paper after
			// nested highlights so the canvas is continuous behind the text.
			lines[i] = styled(p.paper, fit(lines[i], m.width))
		}
	}
	if m.motion.apertureFrame > 0 {
		lines = apertureLines(lines, m.width, m.motion.apertureFrame, p)
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "Sleeve TUI"
	return v
}

func (m *Model) nav(width int) string {
	p := m.ink()
	active := m.mode
	if m.view == "queue" || m.view == "details" || m.view == "settings" {
		active = m.view
	}
	var nav []string
	if width >= 56 {
		mark := p.Strong(appMark)
		if m.hacker() {
			mark = p.MeterHigh("sleeve:~")
			if !m.hasSleeveMark() {
				mark = m.phosphorMark("sleeve:~", 0, false)
			}
		}
		nav = append(nav, mark+" ")
	}
	for _, t := range navTabs {
		label := t.title
		if m.hacker() {
			label = strings.ToUpper(label)
		}
		title := t.key + " " + label
		if width < 40 {
			if active == t.view && !m.help {
				nav = append(nav, p.OnAccent(t.key)+" "+p.Strong(label)+" ")
			} else {
				nav = append(nav, p.Muted(t.key)+" "+label+" ")
			}
			continue
		}
		if active == t.view && !m.help {
			tab := p.OnAccent(" " + title + " ")
			if p.onAccent == "" {
				tab = "[" + title + "]"
			}
			nav = append(nav, tab)
		} else {
			nav = append(nav, " "+p.Muted(t.key)+" "+label+" ")
		}
	}
	line := strings.Join(nav, "")
	if tools := navTools(width); tools != "" {
		line = pair(line, p.Muted(tools), width)
	}
	return line
}

func (m *Model) headingLine(width int) string {
	p := m.ink()
	title, count := "", ""
	switch {
	case m.help:
		title = "Keyboard shortcuts"
	case m.searching:
		title = "Search " + m.mode
	case m.view == "settings":
		title = "Navidrome connection"
	case m.view == "details":
		if s, ok := m.currentTrack(); ok {
			title = s.Title
			count = m.playbackState()
		} else {
			title = "Now playing"
		}
	case m.view == "queue":
		title, count = "Queue", quantity(len(m.queue), "track")
	case m.view == "album":
		title, count = m.album.Name, quantity(len(m.album.Songs), "track")
	case m.view == "artist":
		title, count = m.artist.Name, quantity(len(m.albums), "release")
	case m.mode == "albums":
		title, count = "Albums", quantity(len(m.albums), "album")
	default:
		title, count = "Artists", quantity(len(m.artists), "artist")
	}
	if m.more && m.view == m.mode {
		count = fmt.Sprintf("%d–%d  ›", m.offset+1, m.offset+m.count())
	}
	return pair(m.promptTitle(title), p.Muted(count), width)
}

func (m *Model) subtitle(width int) string {
	p := m.ink()
	if m.help {
		return p.Muted("j / k  Scroll     Esc  Close")
	}
	if m.searching {
		prompt := "/ "
		if m.hacker() {
			prompt = "find> "
		}
		return p.Accent(prompt) + m.searchText(width-textWidth(prompt))
	}
	switch m.view {
	case "details":
		if song, ok := m.currentTrack(); ok {
			return p.Muted(words(song.Artist, song.Album))
		}
	case "settings":
		return p.Muted("Connect to your Navidrome server")
	case "queue":
		if m.queueIndex >= 0 {
			return p.Muted(fmt.Sprintf("Track %d of %d", m.queueIndex+1, len(m.queue)))
		}
	case "artist":
		order := "Oldest first"
		if m.connection.Newest {
			order = "Newest first"
		}
		return p.Muted(order + "   ·   o  Reverse order")
	case "album":
		return p.Muted(words(m.album.Artist, m.album.Date()))
	default:
		if m.query != "" {
			return p.Muted("Results for “" + clean(m.query) + "”")
		}
		host := safeURL(m.connection.Server)
		if host != "" {
			return p.Muted(clean(host))
		}
	}
	return ""
}

func (m *Model) content(width, height int) []string {
	switch {
	case m.help:
		lines := m.helpLines()
		start := min(m.helpOffset, max(0, len(lines)-height))
		return lines[start:]
	case m.view == "settings":
		return m.connectionForm(width, height)
	case m.view == "details":
		return m.playerView(width, height)
	}
	return m.libraryLines(width, height)
}

func trackInfo(s navidrome.Song) string {
	var info []string
	if s.Disc > 1 {
		info = append(info, fmt.Sprintf("Disc %d", s.Disc))
	}
	if s.Track > 0 {
		info = append(info, fmt.Sprintf("Track %d", s.Track))
	}
	info = append(info, strings.ToUpper(s.Format))
	if s.Bitrate > 0 {
		info = append(info, fmt.Sprintf("%d kbps", s.Bitrate))
	}
	if s.Year > 0 {
		info = append(info, fmt.Sprint(s.Year))
	}
	info = append(info, s.Genre)
	return words(info...)
}

func (m *Model) transport(s navidrome.Song, width int) []string {
	p := m.ink()
	title := p.Strong(clean(s.Title)) + p.Muted("  ·  "+clean(s.Artist))
	info := p.Accent(m.playbackState()) + "   " + title
	right := fmt.Sprintf("Vol %d%%", m.volume)
	if m.view == "details" {
		info = fmt.Sprintf("Queue %d / %d", m.queueIndex+1, len(m.queue))
	} else if m.hasSidebar() && !m.hasCoverSidebar() {
		info = p.Accent(m.playbackState()) + fmt.Sprintf("   Queue %d / %d", m.queueIndex+1, len(m.queue))
	} else {
		mini := m.visual.miniature(min(20, width/5), p)
		if mini != "" && m.playing && !m.paused {
			right = mini + "   " + right
		}
	}
	start, end, barWidth := progressLabels(m.position, s.Duration, width)
	filled := 0
	if s.Duration > 0 {
		filled = min(barWidth, max(0, int(m.position/float64(s.Duration)*float64(barWidth))))
	}
	bar := p.Accent(strings.Repeat("━", filled)) + p.Muted(strings.Repeat("─", barWidth-filled))
	if m.hacker() && filled > 0 && filled < barWidth {
		bar = p.MeterLow(strings.Repeat("━", filled-1)) + p.Strong("╸") + m.lowerRule(barWidth-filled)
	}
	return []string{pair(info, right, width), p.Muted(start) + "  " + bar + "  " + p.Muted(end)}
}

func (m *Model) hints(width int) string {
	p := m.ink()
	if m.help {
		return p.Muted("Esc close help   ·   q quit")
	}
	if m.view == "settings" {
		if m.connection.Token == "" && width >= 44 {
			return p.Muted("Tab  Next field    Ctrl+S  Connect    Ctrl+C  Quit")
		}
		return p.Muted("Tab  Next field    Ctrl+S  Connect")
	}
	if m.searching {
		return p.Muted("Enter  Search    Esc  Cancel")
	}
	var actions []string
	switch m.view {
	case "details":
		if m.sceneMenu {
			actions = []string{fmt.Sprintf("1–%d  Choose", len(visualModes)), "↑/↓  Preview", "Esc  Close"}
		} else {
			actions = []string{"v/V  Scene", "m  Choose", "f  Focus", "Space  Pause/play", "Esc  Back"}
		}
	case "queue":
		actions = []string{"↵  Play", "d  Remove", "c  Clear upcoming", "Tab  Back"}
	case "album":
		actions = []string{"↵  Play track", "a  Queue", "p  Play album", "Esc  Back"}
	default:
		actions = []string{"↵  Open", "/  Search", "p  Play", "a  Queue"}
	}
	if !m.sceneMenu && m.coverTarget().title != "" {
		actions = slices.Insert(actions, min(1, len(actions)), "z  Cover")
	}
	if navTools(width) == "" && m.view != "details" && len(actions) > 2 {
		actions = slices.Insert(actions, 2, "t  Theme")
	}
	if m.more {
		actions = append([]string{"[ ]  Page"}, actions...)
	}
	if width >= 57 {
		actions = append(actions, "?  Keys")
	}
	var visible []string
	for _, a := range actions {
		if textWidth(strings.Join(append(visible, a), "    ")) > width {
			break
		}
		visible = append(visible, a)
	}
	if m.hacker() {
		for i, a := range visible {
			key, label, ok := strings.Cut(a, "  ")
			if ok {
				visible[i] = p.Accent(key) + p.Muted("  "+label)
			} else {
				visible[i] = p.Muted(a)
			}
		}
		return strings.Join(visible, "    ")
	}
	return p.Muted(strings.Join(visible, "    "))
}

func (m *Model) connectionForm(width, height int) []string {
	p := m.ink()
	fieldWidth := min(width-13, 58)
	lines := []string{}
	for i, label := range []string{"Server URL", "Username", "Password"} {
		value := m.settingText(i, fieldWidth)
		if i == m.field {
			lines = append(lines, p.Accent("› ")+p.Strong(fit(label, 11))+value)
		} else {
			lines = append(lines, "  "+p.Muted(fit(label, 11))+value)
		}
		if height >= 8 {
			lines = append(lines, "")
		}
	}
	if height >= 7 {
		lines = append(lines, p.Muted("A sign-in token is saved on this computer."))
	}
	return lines
}

func (m *Model) helpLines() []string {
	p := m.ink()
	return []string{
		p.Accent("Library"), "1 / 2       Artists / Albums", "j / k       Down / up", "g / G       First / last entry",
		"PgUp/PgDn   Scroll a page", "[ / ]       Previous / next result page", "/, Ctrl+F   Search collection",
		"Enter       Open selection or play track", "p           Play full album or artist", "a / A       Queue selection / whole release", "o           Reverse release order", "",
		p.Accent("Playback"), "Space       Pause / resume", "n / b       Next / previous", "h / l       Seek back / forward 10 seconds",
		"+ / -       Volume", "x           Stop decoder", "4, i        Full-screen player and track info", "v / V       Next / previous visualizer", "m           Choose a visualizer by number", "f           Toggle edge-to-edge visualizer", "z           Open album cover; v changes its style", "",
		p.Accent("Queue"), "3, Tab      Open queue", "d / c       Remove selected / clear upcoming", "Esc, Tab    Return to the library", "",
		"t, Ctrl+T   Appearance and text motion", "s           Connection settings", "?           Close help", "q quit",
	}
}
