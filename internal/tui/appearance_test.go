package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
)

func TestAppearancePreviewAndSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "connection.json")
	m := New(t.Context(), path, config.Connection{})
	m.artists = []navidrome.Artist{{Name: "First"}, {Name: "Second"}}
	m.selected = 1
	send := func(key rune) { m.Update(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	send('t')
	send('2')
	if !m.appearanceOpen || !m.hacker() || !m.motionEnabled() {
		t.Fatal("Hacker should preview the default motion")
	}
	for range pageFrames {
		m.Update(motionTick{m.motion.generation})
	}
	all := strings.Join(m.appearanceLines(90, 28), "\n")
	if !strings.Contains(ansi.Strip(all), "Second") {
		t.Fatal("preview should use the selected record")
	}
	send('a')
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.appearanceOpen || m.hacker() || m.selected != 1 {
		t.Fatal("cancel changed theme or library selection")
	}
	if _, err := os.Stat(path + ".appearance.json"); !os.IsNotExist(err) {
		t.Fatalf("cancel persisted preferences: %v", err)
	}
	send('t')
	send('j')
	send('a')
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.appearanceOpen || m.motionEnabled() || m.selected != 1 {
		t.Fatal("save did not commit preview")
	}
	reopened := New(t.Context(), path, config.Connection{})
	if !reopened.hacker() || reopened.motionEnabled() {
		t.Fatal("saved theme and motion were lost")
	}
}

func TestAppearanceLeavesTextEntryAlone(t *testing.T) {
	m := New(t.Context(), "", config.Connection{})
	m.view, m.field = "settings", 2
	send := func(key rune) { m.Update(tea.KeyPressMsg{Code: key, Text: string(key)}) }
	send('t')
	if m.appearanceOpen || m.form[2] != "t" {
		t.Fatal("shortcut intercepted credential input")
	}
	m.Update(tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl})
	if !m.appearanceOpen {
		t.Fatal("Ctrl+T did not open from settings")
	}
	m.Update(tea.PasteMsg{Content: "unsaved"})
	view := strings.Join(m.appearanceLines(60, 20), "\n")
	if strings.Contains(view, "unsaved") || m.form[2] != "t" {
		t.Fatal("picker modified password")
	}
	send('t')
	m.view, m.searching = "artists", true
	send('t')
	if m.appearanceOpen || m.searchInput != "t" {
		t.Fatal("shortcut intercepted search")
	}
}

func TestAppearanceRetryAndSmallScreen(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "missing-directory")
	if err := os.WriteFile(parent, []byte("occupied"), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(parent, "connection")
	m := New(t.Context(), path, config.Connection{})
	m.width, m.height = 38, 12
	m.appearanceOpen = true
	l := pickerLayout(m.width, m.height)
	m.appearanceClick(tea.MouseClickMsg{Button: tea.MouseLeft, X: l.left + 2, Y: l.top + 4})
	m.appearanceKey("enter")
	if !m.appearanceOpen || m.appearanceError == nil {
		t.Fatal("write failure hid the picker")
	}
	lines := m.appearanceLines(m.width, m.height)
	for _, s := range lines {
		if ansi.StringWidth(s) > m.width {
			t.Fatalf("row exceeds narrow screen: %q", s)
		}
	}
	if !strings.Contains(ansi.Strip(strings.Join(lines, "\n")), "Esc Cancel") {
		t.Fatal("save and cancel should remain visible")
	}
	if err := os.Remove(parent); err != nil {
		t.Fatal(err)
	}
	m.appearanceKey("enter")
	if m.appearanceOpen || m.appearanceError != nil {
		t.Fatalf("save retry failed: %v", m.appearanceError)
	}
}

func TestThemeToolbarMatchesHitboxesInEditor(t *testing.T) {
	for _, width := range []int{54, 80, 120} {
		m := New(t.Context(), "", config.Connection{})
		m.width, m.height, m.view, m.field = width, 25, "settings", 2
		m.form[2] = "unsubmitted"
		m.Update(clickOn(t, m, "t Theme"))
		if !m.appearanceOpen || m.form[2] != "unsubmitted" {
			t.Fatalf("theme click at %d affected the editor", width)
		}
	}
}
