package config

import (
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

type Connection struct {
	Server string `json:"server"`
	User   string `json:"user"`
	Token  string `json:"token,omitempty"`
	Salt   string `json:"salt,omitempty"`
	Mode   string `json:"mode"`
	Newest bool   `json:"newestFirst"`
}

func DefaultPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find config directory: %w", err)
	}
	return filepath.Join(root, "sleeve-tui", "connection.json"), nil
}

func Load(path string, importDesktop bool) (Connection, error) {
	c, err := read(path)
	if err == nil {
		return c, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return c, err
	}
	if !importDesktop {
		return Connection{Mode: "artists"}, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return c, fmt.Errorf("find home directory: %w", err)
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(home, ".local", "share")
	}
	c, err = read(filepath.Join(data, "Sleeve", "sleeve", "connection.json"))
	if errors.Is(err, os.ErrNotExist) {
		return Connection{Mode: "artists"}, nil
	}
	return c, err
}

func read(path string) (Connection, error) {
	f, err := os.Open(path)
	if err != nil {
		return Connection{}, fmt.Errorf("open connection: %w", err)
	}
	defer f.Close()
	var c Connection
	if err := json.NewDecoder(f).Decode(&c); err != nil {
		return c, fmt.Errorf("read connection: %w", err)
	}
	if c.Mode != "albums" {
		c.Mode = "artists"
	}
	return c, nil
}

func Authenticate(server, user, password string) (Connection, error) {
	u, err := url.Parse(server)
	if err != nil {
		return Connection{}, errors.New("enter a valid server URL")
	}
	validScheme := u.Scheme == "https" || u.Scheme == "http"
	hasExtra := u.User != nil || u.RawQuery != "" || u.Fragment != ""
	if !validScheme || u.Host == "" || hasExtra {
		return Connection{}, errors.New("enter the base HTTP or HTTPS URL without credentials or a query")
	}
	if user == "" || password == "" {
		return Connection{}, errors.New("enter a username and password")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return Connection{}, fmt.Errorf("generate authentication salt: %w", err)
	}
	c := Connection{Server: server, User: user, Salt: hex.EncodeToString(salt), Mode: "artists"}
	// Subsonic requires its MD5 challenge token; the password is never persisted.
	sum := md5.Sum([]byte(password + c.Salt))
	c.Token = hex.EncodeToString(sum[:])
	return c, nil
}

func Save(path string, c Connection) error {
	if err := saveJSON(path, c); err != nil {
		return fmt.Errorf("save connection: %w", err)
	}
	return nil
}

func saveJSON(path string, value any) (err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".sleeve-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	temporary := f.Name()
	defer func() {
		closeErr := f.Close()
		removeErr := os.Remove(temporary)
		if !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
		if !errors.Is(closeErr, os.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}()
	if err := json.NewEncoder(f).Encode(value); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("sync config: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close config: %w", err)
	}
	if err := os.Rename(temporary, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}
