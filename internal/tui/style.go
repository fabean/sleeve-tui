package tui

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi"
)

// Store ANSI palette slots so open terminals can repaint the UI when their
// Omarchy palette changes. No terminal palette entries are modified by Sleeve.
type themeStyles struct {
	accent, muted, selected, onAccent string
	low, mid, high, strong            string
	paper                             string
}

var currentStyles = sync.OnceValue(terminalStyles)

func terminalStyles() themeStyles {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return themeStyles{}
	}

	home, _ := os.UserHomeDir()
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		state = filepath.Join(home, ".local", "state")
	}
	config, _ := os.UserConfigDir()
	for _, base := range []string{state, config} {
		f, err := os.Open(filepath.Join(base, "omarchy", "current", "theme", "colors.toml"))
		if err != nil {
			continue
		}
		colors := make(map[string]string)
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			key, value, ok := strings.Cut(scanner.Text(), "=")
			if !ok {
				continue
			}
			// Accept only a quoted six-digit hex color; theme text never enters a control sequence.
			value = strings.TrimSpace(value)
			if len(value) < 9 || value[0] != value[8] || (value[0] != '"' && value[0] != '\'') || value[1] != '#' {
				continue
			}
			if _, err := strconv.ParseUint(value[2:8], 16, 24); err == nil {
				colors[strings.TrimSpace(key)] = strings.ToLower(value[1:8])
			}
		}
		f.Close()
		if len(colors) > 0 {
			return paletteStyles(colors)
		}
	}
	return paletteStyles(nil)
}

func paletteStyles(colors map[string]string) themeStyles {
	names := [...]string{
		"background", "red", "green", "yellow", "blue", "magenta", "cyan", "foreground",
		"muted", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_foreground",
	}
	var slots [16]string
	for i, name := range names {
		slots[i] = colors[name]
		if slots[i] == "" {
			slots[i] = colors["color"+strconv.Itoa(i)]
		}
	}
	slot := func(key string, fallback int) int {
		if color := colors[key]; color != "" {
			for i, value := range slots {
				if value == color {
					return i
				}
			}
		}
		return fallback
	}
	fg := func(i int) string {
		if i >= 8 {
			return strconv.Itoa(90 + i - 8)
		}
		return strconv.Itoa(30 + i)
	}
	bg := func(i int) string {
		if i >= 8 {
			return strconv.Itoa(100 + i - 8)
		}
		return strconv.Itoa(40 + i)
	}
	accentSlot := slot("accent", -1)
	if accentSlot < 0 {
		accentSlot = closestSlot(colors["accent"], slots)
	}
	accent := fg(accentSlot)
	// Reverse video uses the terminal's default background as the ink.
	// When Omarchy specifies both selection slots, use that tested pair.
	selection := "7"
	background := slot("selection_background", slot("selection", -1))
	foreground := slot("selection_foreground", -1)
	if background >= 0 && foreground >= 0 && background != foreground {
		selection = fg(foreground) + ";" + bg(background)
	}
	return themeStyles{
		accent:   "1;" + accent,
		muted:    "2",
		selected: selection,
		onAccent: "7;" + accent,
		strong:   "1",
		low:      fg(slot("cyan", 6)),
		mid:      accent,
		high:     fg(slot("magenta", 5)),
	}
}

// A custom accent can fall between the terminal's sixteen colors. Use the
// closest slot rather than replacing the terminal's palette with fixed RGB.
func closestSlot(color string, slots [16]string) int {
	nearest := 6
	if len(color) != 7 {
		return nearest
	}
	target, _ := strconv.ParseInt(color[1:], 16, 32)
	bestDistance := 3*255*255 + 1
	for i, value := range slots {
		if len(value) != 7 {
			continue
		}
		rgb, _ := strconv.ParseInt(value[1:], 16, 32)
		var distance int
		for _, shift := range []uint{0, 8, 16} {
			delta := int((target>>shift)&255) - int((rgb>>shift)&255)
			distance += delta * delta
		}
		if distance < bestDistance {
			bestDistance, nearest = distance, i
		}
	}
	return nearest
}

func styled(codes, s string) string {
	if codes == "" || s == "" {
		return s
	}
	open := "\x1b[" + codes + "m"
	// Resume the enclosing style after a nested span closes.
	return open + strings.ReplaceAll(s, "\x1b[0m", "\x1b[0m"+open) + "\x1b[0m"
}

func (p themeStyles) Accent(s string) string    { return styled(p.accent, s) }
func (p themeStyles) Strong(s string) string    { return styled(p.strong, s) }
func (p themeStyles) Muted(s string) string     { return styled(p.muted, s) }
func (p themeStyles) Selected(s string) string  { return styled(p.selected, s) }
func (p themeStyles) OnAccent(s string) string  { return styled(p.onAccent, s) }
func (p themeStyles) MeterLow(s string) string  { return styled(p.low, s) }
func (p themeStyles) MeterMid(s string) string  { return styled(p.mid, s) }
func (p themeStyles) MeterHigh(s string) string { return styled(p.high, s) }

func textWidth(s string) int { return ansi.StringWidth(s) }

func clip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(s, width, "…")
}

func fit(s string, width int) string {
	s = clip(s, width)
	return s + strings.Repeat(" ", max(0, width-textWidth(s)))
}

func cell(s string, width int) string { return fit(clean(s), width) }
func rule(width int) string           { return strings.Repeat("─", max(0, width)) }

func pair(left, right string, width int) string {
	right = clip(right, width/2)
	return fit(left, width-textWidth(right)) + right
}
