package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsPathTitle(t *testing.T) {
	existing := filepath.Join(t.TempDir(), "proj")
	if err := os.WriteFile(existing, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "absent")

	tests := []struct {
		title string
		want  bool
	}{
		{existing, true},
		{missing, false},
		{"vim /tmp", false},
		{"", false},
		{"/ tmp", false},
	}
	for _, tt := range tests {
		if got := isPathTitle(tt.title); got != tt.want {
			t.Errorf("isPathTitle(%q) = %v, want %v", tt.title, got, tt.want)
		}
	}
}

func TestFirstToken(t *testing.T) {
	tests := []struct {
		title string
		want  string
	}{
		{"vim main.go", "vim"},
		{"zsh", "zsh"},
		{"  hx  /tmp", "hx"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := firstToken(tt.title); got != tt.want {
			t.Errorf("firstToken(%q) = %q, want %q", tt.title, got, tt.want)
		}
	}
}
