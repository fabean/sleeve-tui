package tui

import (
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

const appMark = "◒ SLEEVE"

// Keep the theme control reachable beside the tabs at common split widths.
func navTools(width int) string {
	space := width - 1
	if width >= 56 {
		space -= textWidth(appMark) + 1
	}
	for _, tab := range navTabs {
		space -= len(tab.key) + len(tab.title) + 3
	}
	for _, tools := range [...]string{"t Theme   s Settings   ? Help", "t Theme  s Setup  ? Help", "t Theme  ? Help", "t Theme"} {
		if len(tools) <= space {
			return tools
		}
	}
	return ""
}

var navTabs = [...]struct{ key, title, view string }{
	{"1", "Artists", "artists"}, {"2", "Albums", "albums"},
	{"3", "Queue", "queue"}, {"4", "Player", "details"},
}

type terminalColumns struct {
	left, inner, body, side int
}

func (m *Model) canDisplay() bool { return m.width >= 38 && m.height >= 12 }

func (m *Model) columns() terminalColumns {
	width := min(152, max(1, m.width))
	margin := 2
	if width < 60 {
		margin = 1
	}
	inner := width - 2*margin
	c := terminalColumns{left: (m.width-width)/2 + margin, inner: inner, body: inner}
	if m.hasSidebar() {
		c.side = min(42, inner/3)
		c.body -= c.side + 5
	}
	return c
}

func progressLabels(position float64, duration, width int) (string, string, int) {
	start, end := clock(int(position)), clock(duration)
	return start, end, max(1, width-len(start)-len(end)-4)
}

func navKeyAt(x, width int) rune {
	start := 0
	if width >= 56 {
		start = textWidth(appMark) + 1
	}
	for _, tab := range navTabs {
		padding := 2
		if width < 40 {
			padding = 1
		}
		end := start + textWidth(tab.key+" "+tab.title) + padding
		if x >= start && x < end {
			return rune(tab.key[0])
		}
		start = end
	}
	tools := navTools(width)
	start = width - textWidth(tools)
	for len(tools) > 0 {
		label, rest, _ := strings.Cut(tools, "  ")
		end := start + len(label)
		if x >= start && x < end {
			return rune(label[0])
		}
		rest = strings.TrimLeft(rest, " ")
		start = width - len(rest)
		tools = rest
	}
	return 0
}

type rowClick struct {
	when       time.Time
	x, y       int
	entry, nav int
	view       string
}

func (m *Model) click(msg tea.MouseClickMsg, now time.Time) tea.Cmd {
	last := m.lastClick
	m.lastClick = rowClick{}
	if m.appearanceOpen && m.canDisplay() {
		return m.appearanceClick(msg)
	}
	if m.coverOpen {
		if msg.Button == tea.MouseLeft && msg.Mod == 0 && msg.Y == m.height-1 {
			switch {
			case msg.X >= m.width-1-len("Esc  Back") && msg.X < m.width-1:
				m.coverOpen = false
			case currentStyles().accent != "" && msg.X >= 1 && msg.X <= len("v  Change style"):
				m.coverViewMode = (m.coverViewMode + 1) % 3
			}
		}
		return nil
	}
	if msg.Button != tea.MouseLeft || msg.Mod != 0 || !m.canDisplay() || m.focus {
		return nil
	}
	layout := m.columns()
	x := msg.X - layout.left
	if x < 0 || x >= layout.inner {
		return nil
	}
	if msg.Y == 0 && navKeyAt(x, layout.inner) == 't' {
		return m.key(tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl})
	}
	if m.help || m.searching || m.view == "settings" {
		return nil
	}
	y := msg.Y - m.headerHeight()
	if m.hasCoverSidebar() && x >= layout.body+5 && y >= 3 && y < 3+len(m.coverThumbnail(layout.side, libraryThumbHeight(m.bodyHeight()))) {
		m.openCover()
		return nil
	}
	if m.view == "details" {
		section := m.sceneLayout(layout.inner, m.bodyHeight())
		artY := section.first + section.visible + 1
		if section.plot > 0 && section.rackWidth > 0 && !m.sceneMenu && x >= section.rackX && y >= artY && m.bodyHeight()-artY >= 5 && y < artY+len(m.coverThumbnail(section.rackWidth, min(12, m.bodyHeight()-artY))) {
			m.openCover()
			return nil
		}
		if i := section.sceneAt(x, msg.Y-m.headerHeight()); i >= 0 {
			m.visual.mode, m.sceneMenu = i, false
			return nil
		}
		if m.sceneMenu {
			return nil
		}
	}
	if msg.Y == 0 {
		if key := navKeyAt(x, layout.inner); key != 0 {
			return m.key(tea.KeyPressMsg{Code: key, Text: string(key)})
		}
		return nil
	}
	if song, ok := m.currentTrack(); ok && song.Duration > 0 && msg.Y == m.height-2 {
		start, _, barWidth := progressLabels(m.position, song.Duration, layout.inner)
		column := x - len(start) - 2
		if column >= 0 && column < barWidth {
			fraction := float64(column) / float64(max(1, barWidth-1))
			return m.seekTo(fraction * float64(song.Duration))
		}
		return nil
	}
	row := msg.Y - m.headerHeight() - 1
	index := m.top + row
	if m.busy || x >= layout.body || row < 0 || row >= m.rows() || index < 0 || index >= m.count() {
		return nil
	}
	m.selected = index
	m.keepVisible()
	if now.Sub(last.when) <= 450*time.Millisecond && last.entry == index && last.view == m.view &&
		last.nav == m.navID && last.y == msg.Y && last.x >= msg.X-1 && last.x <= msg.X+1 {
		return m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
	}
	m.lastClick = rowClick{when: now, view: m.view, x: msg.X, y: msg.Y, entry: index, nav: m.navID}
	return nil
}

func (m *Model) seekTo(seconds float64) tea.Cmd {
	song, ok := m.currentTrack()
	if !ok || m.loading || (!m.playing && !m.paused) {
		return nil
	}
	seconds = math.Max(0, seconds)
	if song.Duration > 0 {
		seconds = math.Min(seconds, float64(song.Duration))
	}
	m.position = seconds
	if m.paused {
		return nil
	}
	engine := m.player
	return func() tea.Msg { return controlMsg{err: engine.SeekTo(seconds)} }
}
