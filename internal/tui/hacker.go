package tui

import (
	"fmt"
	"strings"
)

// Hacker is painted only inside the alternate-screen view. These RGB inks
// leave the terminal palette available to other applications and the shell.
const (
	crtGround   = "48;2;10;19;16"
	crtText     = "38;2;197;219;193"
	crtWhite    = "38;2;229;250;212"
	crtGreen    = "38;2;166;255;120"
	crtSea      = "38;2;100;203;145"
	crtAmber    = "38;2;255;198;107"
	crtQuiet    = "38;2;131;169;145"
	crtTrace    = "38;2;64;108;82"
	crtFocusBG  = "48;2;29;66;44"
	crtActiveBG = "48;2;166;255;120"
)

var phosphor = themeStyles{
	paper: crtGround + ";" + crtText, strong: "1;" + crtWhite, muted: crtQuiet,
	accent: "1;" + crtGreen, selected: crtWhite + ";" + crtFocusBG,
	onAccent: "1;38;2;10;19;16;" + crtActiveBG,
	low:      crtSea, mid: crtGreen, high: crtAmber,
}

func (m *Model) ink() themeStyles {
	defaults := currentStyles()
	if m.hacker() && defaults.accent != "" {
		return phosphor
	}
	return defaults
}

func (m *Model) selectionRow(text string, width int) string {
	p := m.ink()
	if m.hacker() {
		return p.MeterHigh("▌") + p.Selected(fit(" "+text, width-1))
	}
	return p.Selected(fit("› "+text, width))
}

func (m *Model) hasSleeveMark() bool {
	if !m.hacker() || m.height < 24 || m.help || m.searching {
		return false
	}
	switch m.view {
	case "artists", "albums", "artist", "album", "queue":
		return true
	}
	return false
}

// The jacket and exposed record occupy the same cells throughout the reveal.
// The slow diagonal glint leaves the adjacent artist or album name untouched.
func (m *Model) phosphorMark(row string, y int, boot bool) string {
	p := m.ink()
	if !m.chromeVisible() || m.motion.pageFrame > 0 || m.motion.apertureFrame > 0 {
		return p.MeterHigh(row)
	}
	step := m.motion.chromeFrame
	head := (step / 2) % 24
	const grain = "01:+="
	var b strings.Builder
	for x, ch := range []rune(row) {
		switch {
		case ch == ' ':
			b.WriteByte(' ')
		case boot && step < 7 && x > step:
			b.WriteString(p.MeterLow(string(grain[(x+3*y+step)%len(grain)])))
		case x+y == head:
			b.WriteString(p.Strong(string(ch)))
		case x+y == head-1:
			b.WriteString(p.MeterLow(string(ch)))
		default:
			b.WriteString(p.MeterHigh(string(ch)))
		}
	}
	return b.String()
}

func (m *Model) sleeveHeading(width int) []string {
	jacket := [...]string{"▛▀▀▀▀▜▄▖", "▌ ╱  ▐•▐", "▙▄▄▄▄▟▀▘"}
	gutter := textWidth(jacket[0]) + 2
	return []string{
		m.phosphorMark(jacket[0], 0, true),
		m.phosphorMark(jacket[1], 1, true) + "  " + m.headingLine(width-gutter),
		m.phosphorMark(jacket[2], 2, true) + "  " + m.subtitle(width-gutter),
		"",
	}
}

func (m *Model) upperRule(width int) string {
	p := m.ink()
	if !m.hacker() {
		return p.Muted(rule(width))
	}
	current, count, unit := m.selected, m.count(), "ROW"
	if m.view == "details" {
		current, count, unit = m.visual.mode, len(visualModes), "VIS"
	}
	if m.searching || m.help || m.view == "settings" || count < 1 {
		return m.lowerRule(width)
	}
	label := fmt.Sprintf("  %s  %02d/%02d", unit, current+1, count)
	span := max(1, width-len(label))
	line := m.lowerRule(span)
	head := (m.motion.chromeFrame*2)%(span+16) - 8
	if m.chromeVisible() && m.motion.apertureFrame == 0 && m.motion.pageFrame == 0 && head >= 0 && head < span {
		tail := min(2, head)
		line = m.lowerRule(head-tail) + p.Muted(rule(tail)) + p.MeterLow("╸") + m.lowerRule(span-head-1)
	}
	return line + p.Muted(label)
}

func (m *Model) lowerRule(width int) string {
	p := m.ink()
	if m.hacker() && p.paper != "" {
		return styled(crtTrace, rule(width))
	}
	return p.Muted(rule(width))
}

func (m *Model) promptTitle(title string) string {
	p := m.ink()
	title = clean(title)
	if !m.hacker() {
		return p.Strong(title)
	}
	path := "~/"
	switch m.view {
	case "album":
		path += "albums/"
	case "artist":
		path += "artists/"
	case "settings":
		path += "config/"
	}
	if m.searching {
		path = "find/"
		title = m.mode
	}
	if m.help {
		path = "~/help/"
	}
	return p.Muted(path) + p.Strong(title)
}
