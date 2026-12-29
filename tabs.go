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
