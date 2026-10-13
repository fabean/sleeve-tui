package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSavePrivateToken(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config", "connection.json")
	c, err := Authenticate("https://music.example.com", "listener", "secret password")
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(bytes), "secret password") {
		t.Fatal("password persisted")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("connection mode %o", info.Mode().Perm())
	}
	loaded, err := Load(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Token != c.Token || loaded.Salt != c.Salt {
		t.Fatal("token roundtrip")
	}
	c.User = "updated"
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	loaded, err = Load(path, false)
	if err != nil || loaded.User != "updated" {
		t.Fatal("atomic update failed")
	}
}
func TestImportDesktopReadOnly(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("XDG_DATA_HOME", directory)
	original := filepath.Join(directory, "Sleeve", "sleeve", "connection.json")
	c := Connection{Server: "https://music.example.com", User: "listener", Token: "token", Salt: "salt", Mode: "artists"}
	if err := Save(original, c); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	own := filepath.Join(t.TempDir(), "new", "connection.json")
	imported, err := Load(own, true)
	if err != nil {
		t.Fatal(err)
	}
	if imported.Token != "token" {
		t.Fatal("desktop connection not found")
	}
	after, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("desktop connection modified")
	}
	if _, err := os.Stat(own); !os.IsNotExist(err) {
		t.Fatal("import unexpectedly wrote a new connection")
	}
}
