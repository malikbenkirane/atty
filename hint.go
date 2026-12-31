package main

import (
	"fmt"
	"math"
	"time"
)

const recencyHorizon = 7 * 24 * time.Hour

// lastAccessedHint renders the human recency ladder for an access time,
// or "" when there is no access data (unranked window).
func lastAccessedHint(now, accessed time.Time) string {
	if accessed.IsZero() {
		return ""
	}
	d := now.Sub(accessed)
	if d <= 0 {
		return "last accessed 0s ago"
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("last accessed %ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("last accessed %dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("last accessed %dh ago", int(d.Hours()))
	case d <= recencyHorizon:
		return fmt.Sprintf("last accessed %dd ago", int(math.Round(d.Hours()/24)))
	default:
		return "last accessed " + accessed.Format("Jan 2")
	}
}

// rowHint returns the dimmed hint text for list row i, shown when row i's
// title is the cursor row's title (the cursor row itself and every visible
// same-title duplicate), or "".
func (m model) rowHint(i int) string {
	if i < 0 || i >= len(m.windows) {
		return ""
	}
	title := m.windows[i].title
	if title != m.windows[m.cursor].title {
		return ""
	}
	return lastAccessedHint(m.now, m.accessed[title])
}
