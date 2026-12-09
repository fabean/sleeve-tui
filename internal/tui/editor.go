package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// tail is the number of bytes following the insertion point. Its zero value
// places the caret at the end, including when focusing a prefilled field.
type lineCursor struct{ tail int }

func (c lineCursor) split(value string) (string, string) {
	at := len(value) - min(c.tail, len(value))
	return value[:at], value[at:]
}

// Find the complete grapheme containing byte at. A combining mark, variation
// selector or ZWJ sequence moves and deletes as one visible character.
func clusterBounds(value string, at int) (int, int) {
	for start := 0; start < len(value); {
		cluster, _ := ansi.FirstGraphemeCluster(value[start:], ansi.GraphemeWidth)
		end := start + len(cluster)
		if end > at {
			return start, end
		}
		start = end
	}
	return len(value), len(value)
}

func (c *lineCursor) edit(value *string, key, input string) {
	before, after := c.split(*value)
	switch key {
	case "home", "ctrl+a":
		c.tail = len(*value)
		return
	case "end", "ctrl+e":
		c.tail = 0
		return
	case "left", "backspace":
		if len(before) == 0 {
			return
		}
		start, _ := clusterBounds(before, len(before)-1)
		if key == "left" {
			c.tail = len(*value) - start
			return
		}
		before = before[:start]
	case "right", "delete":
		if len(after) == 0 {
			return
		}
		cluster, _ := ansi.FirstGraphemeCluster(after, ansi.GraphemeWidth)
		after = after[len(cluster):]
		if key == "right" {
			c.tail = len(after)
			return
		}
	case "ctrl+u":
		before = ""
	default:
		text := clean(input)
		if text == "" {
			return
		}
		before += text
	}
	*value = before + after
	c.tail = len(after)
	// An edit can join the two neighboring glyphs into a single grapheme.
	if len(before) > 0 && len(after) > 0 {
		_, boundary := clusterBounds(*value, len(before)-1)
		c.tail = len(*value) - boundary
	}
}

func fieldDisplay(value string, masked bool) string {
	if !masked {
		return clean(value)
	}
	var dots strings.Builder
	for value != "" {
		cluster, _ := ansi.FirstGraphemeCluster(value, ansi.GraphemeWidth)
		dots.WriteRune('•')
		value = value[len(cluster):]
	}
	return dots.String()
}

func (c lineCursor) render(value string, width int, masked bool, p themeStyles) string {
	if width < 1 {
		return ""
	}
	before, after := c.split(value)
	before = fieldDisplay(before, masked)
	after = fieldDisplay(after, masked)

	// Keep a little text after the insertion point in view when editing a long line.
	budget := width - 1 - min(textWidth(after), (width-1)/3)
	leftWidth := textWidth(before)
	if leftWidth > budget {
		for leftWidth > max(0, budget-1) {
			cluster, cells := ansi.FirstGraphemeCluster(before, ansi.GraphemeWidth)
			before = before[len(cluster):]
			leftWidth -= cells
		}
		if budget > 0 {
			before = "…" + before
			leftWidth++
		}
	}
	return before + p.Accent("▏") + clip(after, width-leftWidth-1)
}

func (m *Model) searchText(width int) string {
	return m.editCursor.render(m.searchInput, width, false, m.ink())
}

func (m *Model) settingText(field, width int) string {
	if field == m.field {
		return m.editCursor.render(m.form[field], width, field == 2, m.ink())
	}
	return clip(fieldDisplay(m.form[field], field == 2), width)
}
