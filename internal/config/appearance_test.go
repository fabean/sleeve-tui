package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppearanceIsIndependentForEachProfile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "work.json")
	credentials := []byte(`{"token":"keep-this"}`)
	if err := os.WriteFile(path, credentials, 0600); err != nil {
		t.Fatal(err)
	}
	defaults := Appearance{Theme: DefaultTheme}
	if actual, err := LoadAppearance(path); err != nil || actual != defaults {
		t.Fatalf("initial appearance %v, %v", actual, err)
	}
	if _, err := os.Stat(path + ".appearance.json"); !os.IsNotExist(err) {
		t.Fatalf("read wrote a file: %v", err)
	}
	prefs := Appearance{Theme: HackerTheme, ReducedMotion: true}
	if err := SaveAppearance(path, prefs); err != nil {
		t.Fatal(err)
	}
	if actual, err := LoadAppearance(path); err != nil || actual != prefs {
		t.Fatalf("saved appearance %v, %v", actual, err)
	}
	if actual, err := LoadAppearance(filepath.Join(dir, "work")); err != nil || actual != defaults {
		t.Fatalf("other appearance %v, %v", actual, err)
	}
	if actual, err := os.ReadFile(path); err != nil || string(actual) != string(credentials) {
		t.Fatalf("connection changed, err = %v", err)
	}
	info, err := os.Stat(path + ".appearance.json")
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("private sidecar %v, %v", info, err)
	}
}

func TestAppearanceFallsBackForUnknownOrUnreadableSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "personal.json")
	for _, tc := range []struct {
		data    string
		wantErr bool
	}{
		{`{"theme":"future"}`, false},
		{`{}`, false},
		{`unexpected`, true},
	} {
		if err := os.WriteFile(path+".appearance.json", []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		prefs, err := LoadAppearance(path)
		if prefs.Theme != DefaultTheme || (err != nil) != tc.wantErr {
			t.Errorf("input %s: got %v, error %v", tc.data, prefs, err)
		}
	}
}
