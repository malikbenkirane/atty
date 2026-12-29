package main

import (
	"os"
	"strings"
)

func isPathTitle(title string) bool {
	if title == "" {
		return false
	}
	if strings.ContainsAny(title, " \t") {
		return false
	}
	_, err := os.Stat(title)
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
