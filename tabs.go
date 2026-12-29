package main

import (
	"os"
	"strings"
)

func isPathTitle(title string) bool {
	home, _ := os.UserHomeDir()
	return isPathTitleWith(title, home)
}

func isPathTitleWith(title, home string) bool {
	if title == "" {
		return false
	}
	if strings.ContainsAny(title, " \t") {
		return false
	}
	if statPath(title) {
		return true
	}
	if !strings.HasPrefix(title, "~/") {
		return false
	}
	return statPath(home + title[1:])
}

func statPath(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func firstToken(title string) string {
	f := strings.Fields(title)
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

type tabKind int

const (
	tabAll tabKind = iota
	tabCommand
	tabPath
)

type tab struct {
	kind    tabKind
	command string
}

func (t tab) label() string {
	switch t.kind {
	case tabAll:
		return "ALL"
	case tabPath:
		return "PATH"
	default:
		return t.command
	}
}

func newTabs(windows []window, apps []string) []tab {
	commands := make(map[string]bool)
	var havePath bool
	for _, w := range windows {
		if isPathTitle(w.title) {
			havePath = true
			continue
		}
		commands[firstToken(w.title)] = true
	}

	tabs := []tab{{kind: tabAll}}
	for _, a := range apps {
		if a == "" || !commands[a] {
			continue
		}
		have := false
		for _, t := range tabs {
			have = have || (t.kind == tabCommand && t.command == a)
		}
		if !have {
			tabs = append(tabs, tab{kind: tabCommand, command: a})
		}
	}
	if havePath {
		tabs = append(tabs, tab{kind: tabPath})
	}
	return tabs
}

type tabBar struct {
	tabs   []tab
	pos    int
	cursor map[int]int
}

func newTabBar(tabs []tab) *tabBar {
	return &tabBar{tabs: tabs, cursor: make(map[int]int)}
}

func (b *tabBar) active() tab {
	return b.tabs[b.pos]
}

// advance wraps around the tab list. It stores the cursor of the tab
// being left and reports nothing for the tab being entered.
func (b *tabBar) advance(cursor int) {
	b.cursor[b.pos] = cursor
	b.pos = (b.pos + 1) % len(b.tabs)
}

// retreat wraps backwards through the tab list. It stores the cursor of
// the tab being left, like advance.
func (b *tabBar) retreat(cursor int) {
	b.cursor[b.pos] = cursor
	b.pos = (b.pos - 1 + len(b.tabs)) % len(b.tabs)
}
