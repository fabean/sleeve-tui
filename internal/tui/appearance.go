package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/config"
)

func (m *Model) hacker() bool {
	return m.appearance.Theme == config.HackerTheme
}

func (m *Model) motionEnabled() bool {
	return m.hacker() && !m.appearance.ReducedMotion
}

func (m *Model) appearanceKey(key string) tea.Cmd {
	switch key {
	case "esc", "t", "ctrl+t":
		m.appearance = m.previousAppearance
		m.appearanceOpen = false
	case "1", "up", "k":
		m.appearance.Theme = config.DefaultTheme
	case "2", "down", "j":
		m.appearance.Theme = config.HackerTheme
	case "a":
		if m.hacker() {
			m.appearance.ReducedMotion = !m.appearance.ReducedMotion
		}
	case "enter":
		if m.appearance != m.previousAppearance || m.appearanceError != nil {
			m.appearanceError = config.SaveAppearance(m.path, m.appearance)
			if m.appearanceError != nil {
				return nil
			}
		}
		m.appearanceOpen = false
	}
	return nil
}

type appearanceLayout struct {
	left, width, top, footer int
	preview                  bool
}

func pickerLayout(width, height int) appearanceLayout {
	widthInside := max(1, min(56, width-4))
	lines := 10
	preview := height >= 18
	if preview {
		lines = 16
	}
	top := max(0, (height-lines)/2)
	return appearanceLayout{
		left: max(0, (width-widthInside)/2), width: widthInside, top: top,
		footer: min(height-1, top+lines-1), preview: preview,
	}
}

const (
	hintGap    = "  "
	chooseHint = "↑↓ Choose" + hintGap
	saveHint   = "Enter Save"
	cancelHint = hintGap + "Esc Cancel"
)

func (m *Model) appearanceLines(width, height int) []string {
	l := pickerLayout(width, height)
	p := m.ink()
	lines := make([]string, height)
	indent := strings.Repeat(" ", l.left)
	put := func(y int, s string) {
		if y >= 0 && y < height {
			lines[y] = indent + clip(s, l.width)
		}
	}
	title := "Appearance"
	if m.hacker() {
		title = "appearance/"
	}
	put(l.top, p.Strong(title))
	put(l.top+1, p.Muted(rule(l.width)))
	for i, choice := range [...]struct{ name, caption string }{
		{"1  Default", "Terminal palette"}, {"2  Hacker", "Phosphor console"},
	} {
		active := (i == 1) == m.hacker()
		row := pair("  "+choice.name, p.Muted(choice.caption), l.width)
		if active {
			row = p.Selected(pair("› "+choice.name, choice.caption, l.width))
		}
		put(l.top+3+i, row)
	}
	if m.hacker() {
		state := "On"
		if m.appearance.ReducedMotion {
			state = "Off"
		}
		put(l.top+6, pair(p.Accent("a")+"  Navigation animation", p.Strong(state), l.width))
	}
	if l.preview {
		preview := m.appearancePreview(l.width)
		for i, s := range preview {
			put(l.top+8+i, s)
		}
	}
	if m.appearanceError != nil {
		put(l.footer-1, p.Strong(clean(m.appearanceError.Error())))
	}
	put(l.footer, p.Muted(chooseHint)+p.Strong(saveHint)+p.Muted(cancelHint))
	return lines
}

func (m *Model) appearancePreview(width int) []string {
	p := m.ink()
	title := "Preview"
	if m.hacker() {
		title = "preview/"
	}
	lines := []string{p.Muted(title), ""}
	if song, ok := m.currentTrack(); ok && (m.view == "details" || m.count() == 0) {
		return append(lines, p.Strong(strings.TrimRight(pageTitle(song.Title, width, 0, 1, m.motion.pageFrame), " ")), p.Muted(words(song.Artist, song.Album)))
	}
	if m.selected >= 0 && m.selected < m.count() {
		lines = append(lines, m.selectionRow(m.rowText(m.selected, width-2), width))
		if m.selected+1 < m.count() {
			lines = append(lines, "  "+m.rowText(m.selected+1, width-2))
		}
		return lines
	}
	// The first-run form has no library data yet. Its sample uses the real tabs.
	return append(lines, m.nav(width))
}

func (m *Model) appearanceClick(msg tea.MouseClickMsg) tea.Cmd {
	if msg.Button != tea.MouseLeft || msg.Mod != 0 || !m.canDisplay() {
		return nil
	}
	l := pickerLayout(m.width, m.height)
	x := msg.X - l.left
	if x < 0 || x >= l.width {
		return nil
	}
	switch msg.Y {
	case l.top + 3:
		return m.appearanceKey("1")
	case l.top + 4:
		return m.appearanceKey("2")
	case l.top + 6:
		return m.appearanceKey("a")
	case l.footer:
		saveStart := textWidth(chooseHint)
		cancelStart := saveStart + textWidth(saveHint+hintGap)
		if x >= saveStart && x < saveStart+textWidth(saveHint) {
			return m.appearanceKey("enter")
		}
		if x >= cancelStart && x < textWidth(chooseHint+saveHint+cancelHint) {
			return m.appearanceKey("esc")
		}
	}
	return nil
}
