package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const (
	DefaultTheme = "default"
	HackerTheme  = "hacker"
)

type Appearance struct {
	Theme         string `json:"theme"`
	ReducedMotion bool   `json:"reducedMotion,omitempty"`
}

// Appending to the complete profile name keeps custom connection files in the
// same directory independent, including profiles with different extensions.
func LoadAppearance(connectionPath string) (Appearance, error) {
	fallback := Appearance{Theme: DefaultTheme}
	if connectionPath == "" {
		return fallback, nil
	}
	data, err := os.ReadFile(connectionPath + ".appearance.json")
	if errors.Is(err, os.ErrNotExist) {
		return fallback, nil
	}
	if err != nil {
		return fallback, fmt.Errorf("read appearance: %w", err)
	}
	var a Appearance
	if err := json.Unmarshal(data, &a); err != nil {
		return fallback, fmt.Errorf("read appearance: %w", err)
	}
	if a.Theme != HackerTheme {
		a.Theme = DefaultTheme
	}
	return a, nil
}

func SaveAppearance(connectionPath string, appearance Appearance) error {
	if connectionPath == "" {
		return errors.New("missing connection profile path")
	}
	if err := saveJSON(connectionPath+".appearance.json", appearance); err != nil {
		return fmt.Errorf("save appearance: %w", err)
	}
	return nil
}
