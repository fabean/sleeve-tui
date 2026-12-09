package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"sleeve-tui/internal/config"
)

func TestEditingSearchAndSettings(t *testing.T) {
	m := New(t.Context(), "", config.Connection{Server: "https://music"})
	m.key(tea.KeyPressMsg{Code: '/', Text: "/"})
	m.Update(tea.PasteMsg{Content: "A👩‍🎤e\u0301Z"})
	m.key(tea.KeyPressMsg{Code: tea.KeyLeft})
	m.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.searchInput != "A👩‍🎤Z" {
		t.Fatalf("combining character deletion: %q", m.searchInput)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyLeft})
	m.key(tea.KeyPressMsg{Code: tea.KeyDelete})
	m.Update(tea.PasteMsg{Content: "猫"})
	if m.searchInput != "A猫Z" || ansi.Strip(m.searchText(20)) != "A猫▏Z" {
		t.Fatalf("mid-line paste: %q", m.searchText(20))
	}
	m.key(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	if m.searchInput != "Z" {
		t.Fatalf("Ctrl+U: %q", m.searchInput)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.key(tea.KeyPressMsg{Code: 's', Text: "s"})
	if !strings.HasSuffix(ansi.Strip(m.settingText(0, 8)), "music▏") {
		t.Fatalf("long URL hid caret: %q", m.settingText(0, 8))
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyHome})
	m.key(tea.KeyPressMsg{Code: tea.KeyTab})
	m.key(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Update(tea.PasteMsg{Content: "秘密👩‍🎤"})
	m.key(tea.KeyPressMsg{Code: tea.KeyLeft})
	if got := ansi.Strip(m.settingText(2, 10)); got != "••▏•" {
		t.Fatalf("masked field displayed %q", got)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
	m.key(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if m.form[2] != "秘密" {
		t.Fatal("backspace split a grapheme in the password")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyTab})
	if got := m.settingText(2, 10); got != "••" {
		t.Fatal("inactive password did not stay masked")
	}
}

func TestEditViewportKeepsCaretAtEveryWidth(t *testing.T) {
	var c lineCursor
	value := strings.Repeat("音楽👩‍🎤", 6)
	for range 7 {
		for w := 1; w < 17; w++ {
			got := ansi.Strip(c.render(value, w, false, currentStyles()))
			if textWidth(got) > w || !strings.Contains(got, "▏") {
				t.Fatalf("width %d rendered %q", w, got)
			}
		}
		c.edit(&value, "left", "")
	}
}
