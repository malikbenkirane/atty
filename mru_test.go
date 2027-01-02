package main

import "testing"

func recentsOf(titles ...string) []titleAccess {
	out := make([]titleAccess, 0, len(titles))
	for _, t := range titles {
		out = append(out, titleAccess{title: t})
	}
	return out
}

func TestPickMRUPicksNewestLive(t *testing.T) {
	windows := []window{
		{id: 2, title: "old"},
		{id: 1, title: "new"},
	}
	w, ok := pickMRU(windows, recentsOf("gone", "new", "old"))
	if !ok || w != (window{id: 1, title: "new"}) {
		t.Fatalf("pickMRU = %d %v %q, want id=1", w.id, ok, w.title)
	}
}

func TestPickMRUSkipsStale(t *testing.T) {
	windows := []window{{id: 7, title: "old"}}
	w, ok := pickMRU(windows, recentsOf("gone", "old"))
	if !ok || w != (window{id: 7, title: "old"}) {
		t.Fatalf("pickMRU = %d %v %q, want stale skipped", w.id, ok, w.title)
	}
}

func TestPickMRUNoLiveMatch(t *testing.T) {
	windows := []window{{id: 7, title: "old"}}
	if _, ok := pickMRU(windows, recentsOf("stale-one", "stale-two")); ok {
		t.Fatal("pickMRU ok with no live match, want !ok")
	}
}

func TestPickMRUEmpty(t *testing.T) {
	if _, ok := pickMRU(nil, nil); ok {
		t.Fatal("pickMRU ok with empty history, want !ok")
	}
}
