package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestThemeUsesOmarchyPaletteSlots(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("XDG_STATE_HOME", dir)
	path := filepath.Join(dir, "omarchy", "current", "theme")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	const colors = `accent = "#aabbcc"
red = "#010203"
blue = "#AABBCC"
background = "#223344"
selection_background = "#aabbcc"
selection_foreground = "#223344"
`
	if err := os.WriteFile(filepath.Join(path, "colors.toml"), []byte(colors), 0600); err != nil {
		t.Fatal(err)
	}
	palette := terminalStyles()
	if palette.accent != "1;34" || palette.selected != "30;44" {
		t.Fatalf("unexpected palette slots: accent=%q selected=%q", palette.accent, palette.selected)
	}
	t.Setenv("NO_COLOR", "1")
	if got := styled(terminalStyles().accent, "Sleeve"); got != "Sleeve" {
		t.Fatalf("NO_COLOR produced %q", got)
	}
}

func TestStyledTextFitsInTerminalCells(t *testing.T) {
	const name = "👩‍🎤 音楽"
	highlight := styled("1;36", name)
	got := fit(highlight, 4)
	if textWidth(got) != 4 || ansi.Strip(got) != "👩‍🎤 …" {
		t.Fatalf("incorrect grapheme truncation: %q", got)
	}
	padded := fit(styled("1", "e\u0301"), 3)
	if textWidth(padded) != 3 || !strings.HasSuffix(padded, "  ") {
		t.Fatalf("incorrect combining-character width: %q", padded)
	}
	if fit(highlight, 0) != "" || pair("artist", "count", -1) != "" {
		t.Fatal("zero-width layout displayed content")
	}
}
