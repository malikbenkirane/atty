package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseWindows(t *testing.T) {
	data := []byte(`[{"id":24,"title":"hx /Users/malik/24"},{"id":3,"title":""}]`)
	ws, err := parseWindows(data)
	if err != nil {
		t.Fatalf("parseWindows: %v", err)
	}
	want := []window{{id: 24, title: "hx /Users/malik/24"}, {id: 3, title: ""}}
	if !reflect.DeepEqual(ws, want) {
		t.Fatalf("parseWindows = %+v, want %+v", ws, want)
	}
}

func TestParseWindowsEmpty(t *testing.T) {
	ws, err := parseWindows([]byte("[]"))
	if err != nil {
		t.Fatalf("parseWindows: %v", err)
	}
	if len(ws) != 0 {
		t.Fatalf("len = %d, want 0", len(ws))
	}
}

func TestParseWindowsInvalid(t *testing.T) {
	if _, err := parseWindows([]byte("Windows of Ghostty")); err == nil {
		t.Fatal("want error for non-JSON output")
	}
}

func TestFilterSelf(t *testing.T) {
	ws := []window{
		{id: 1, title: "atty-deadbeef"},
		{id: 2, title: "hx"},
		{id: 3, title: ""},
		{id: 2, title: "hx"},
	}
	got := filterSelf(ws, "atty-deadbeef")
	want := []window{{id: 2, title: "hx"}, {id: 2, title: "hx"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("filterSelf = %+v, want %+v", got, want)
	}
}

func TestSortByRank(t *testing.T) {
	ws := []window{
		{id: 1, title: "c"},
		{id: 2, title: "b"},
		{id: 3, title: "a"},
	}
	got := sortWindows(ws, map[string]int{"a": 0, "b": 1}, 2)
	want := []window{
		{id: 3, title: "a"},
		{id: 2, title: "b"},
		{id: 1, title: "c"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sortWindows = %+v, want %+v", got, want)
	}
}

func TestSortUnrankedScanOrder(t *testing.T) {
	ws := []window{
		{id: 1, title: "d"},
		{id: 2, title: "a"},
		{id: 3, title: "c"},
		{id: 4, title: "b"},
	}
	got := sortWindows(ws, map[string]int{"a": 0, "b": 1}, 2)
	want := []window{
		{id: 2, title: "a"},
		{id: 4, title: "b"},
		{id: 1, title: "d"},
		{id: 3, title: "c"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("sortWindows = %+v, want %+v (unranked must keep scan order, not alphabetical)", got, want)
	}
}

func TestSecondDistinctIndex(t *testing.T) {
	ws := []window{
		{id: 1, title: "b"},
		{id: 2, title: "b"},
		{id: 3, title: "a"},
		{id: 4, title: "c"},
	}
	if got := secondDistinctIndex(ws, ws[0].title); got != 2 {
		t.Fatalf("secondDistinctIndex = %d, want 2 (first row with a title != %q)", got, ws[0].title)
	}
}

func TestSecondDistinctIndexMissing(t *testing.T) {
	if got := secondDistinctIndex([]window{{id: 1, title: "a"}}, "a"); got != -1 {
		t.Fatalf("single-row list: got %d, want -1", got)
	}
	if got := secondDistinctIndex(nil, "a"); got != -1 {
		t.Fatalf("empty list: got %d, want -1", got)
	}
}

func TestScriptPathRejected(t *testing.T) {
	_, err := scriptPath(t.TempDir(), "list_windows")
	if err == nil {
		t.Fatal("want error for missing script")
	}
	if want := "run go generate ./..."; !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q: want it to contain %q", err, want)
	}
}
