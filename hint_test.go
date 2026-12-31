package main

import (
	"strings"
	"testing"
	"time"
)

func TestLastAccessedHint(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		accessed time.Time
		want     string
	}{
		{time.Time{}, ""},
		{now.Add(-5 * time.Second), "last accessed now"},
		{now.Add(-24 * time.Minute), "last accessed 24m ago"},
		{now.Add(-3 * time.Hour), "last accessed 3h ago"},
		{now.Add(-2 * 24 * time.Hour), "last accessed 2d ago"},
		{now.Add(-7*24*time.Hour + time.Minute), "last accessed 7d ago"},
		{now.Add(-8 * 24 * time.Hour), "last accessed Dec 23"},
	}
	for _, c := range cases {
		got := lastAccessedHint(now, c.accessed)
		if got != c.want {
			t.Fatalf("lastAccessedHint(now, %v) = %q, want %q", c.accessed, got, c.want)
		}
	}
}

func TestLastAccessedHintNoNegative(t *testing.T) {
	got := lastAccessedHint(time.Now(), time.Now().Add(time.Hour))
	if strings.HasPrefix(got, "last accessed -") {
		t.Fatalf("clock skew produced negative ladder: %q", got)
	}
}
