package main

import (
	"os"
	"path/filepath"
	"reflect"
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

func TestNewTabs(t *testing.T) {
	bin := t.TempDir()
	hx := filepath.Join(bin, "hx")
	os.WriteFile(hx, nil, 0o600)

	ws := []window{
		{id: 1, title: "hx " + bin},
		{id: 2, title: "bun run build"},
		{id: 3, title: "bun run dev"},
		{id: 4, title: hx},
	}

	got := labelOf(newTabs(ws, []string{"bun", "hx", "bun", "junk"}))
	want := []string{"ALL", "bun", "hx", "PATH"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("newTabs = %v, want %v", got, want)
	}

	got = labelOf(newTabs(ws, nil))
	want = []string{"ALL", "PATH"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("newTabs default = %v, want %v", got, want)
	}

	none := []window{{id: 1, title: "zsh"}}
	got = labelOf(newTabs(none, nil))
	want = []string{"ALL"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("newTabs command-only = %v, want %v", got, want)
	}
}

func labelOf(tabs []tab) []string {
	labels := make([]string, len(tabs))
	for i, t := range tabs {
		labels[i] = t.label()
	}
	return labels
}
