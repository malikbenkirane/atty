package main

import (
	"context"
	"reflect"
	"testing"
)

func TestInitCacheWith(t *testing.T) {
	r, err := initCacheWith(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("initCacheWith: %v", err)
	}
	defer r.Close()
	if err := r.Log("one"); err != nil {
		t.Fatalf("Log: %v", err)
	}
	got, err := r.MostRecent(10)
	if err != nil {
		t.Fatalf("MostRecent: %v", err)
	}
	want := []titleAccess{{title: "one"}}
	if len(got) != 1 || got[0].title != want[0].title {
		t.Fatalf("MostRecent = %+v, want %+v", got, want)
	}
}

func TestMostRecentSameSecond(t *testing.T) {
	r, err := initCacheWith(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("initCacheWith: %v", err)
	}
	defer r.Close()
	for _, title := range []string{"a", "b", "c"} {
		if err := r.Log(title); err != nil {
			t.Fatalf("Log(%s): %v", title, err)
		}
	}
	got, err := r.MostRecent(10)
	if err != nil {
		t.Fatalf("MostRecent: %v", err)
	}
	titles := make([]string, 0, len(got))
	for _, ta := range got {
		titles = append(titles, ta.title)
	}
	want := []string{"c", "b", "a"}
	if !reflect.DeepEqual(titles, want) {
		t.Fatalf("got %v, want %v (same-second accesses must order by insert sequence)", titles, want)
	}
}

func TestMostRecentAllRows(t *testing.T) {
	r, err := initCacheWith(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("initCacheWith: %v", err)
	}
	defer r.Close()
	for _, title := range []string{"a", "b", "c"} {
		if err := r.Log(title); err != nil {
			t.Fatalf("Log(%s): %v", title, err)
		}
	}
	got, err := r.MostRecent(-1)
	if err != nil {
		t.Fatalf("MostRecent(-1): %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("MostRecent(-1) len = %d, want 3", len(got))
	}
	want := []string{"c", "b", "a"}
	for i, ta := range got {
		if ta.title != want[i] {
			t.Fatalf("MostRecent(-1)[%d].title = %q, want %q", i, ta.title, want[i])
		}
	}
}
