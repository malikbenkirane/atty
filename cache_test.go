package main

import (
	"context"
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
