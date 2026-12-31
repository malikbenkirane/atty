package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type window struct {
	id    uint32
	title string
}

func parseWindows(data []byte) ([]window, error) {
	type jsonWindow struct {
		ID    uint32 `json:"id"`
		Title string `json:"title"`
	}
	var js []jsonWindow
	if err := json.Unmarshal(data, &js); err != nil {
		return nil, fmt.Errorf("list_windows: parse: %w", err)
	}
	ws := make([]window, len(js))
	for i, j := range js {
		ws[i] = window{id: j.ID, title: j.Title}
	}
	return ws, nil
}

func filterSelf(windows []window, self string) []window {
	var out []window
	for _, w := range windows {
		if w.title == self || w.title == "" {
			continue
		}
		out = append(out, w)
	}
	return out
}

func sortWindows(windows []window, rank map[string]int, unranked int) []window {
	out := slices.Clone(windows)
	slices.SortStableFunc(out, func(a, b window) int {
		ra, okA := rank[a.title]
		if !okA {
			ra = unranked
		}
		rb, okB := rank[b.title]
		if !okB {
			rb = unranked
		}
		return cmp.Compare(ra, rb)
	})
	return out
}

func secondDistinctIndex(windows []window, first string) int {
	for i, w := range windows {
		if w.title != first {
			return i
		}
	}
	return -1
}

func lookupDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("executable: %w", err)
	}
	return filepath.Dir(exe), nil
}

func scriptPath(dir, name string) (string, error) {
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("%s not found next to the atty binary: run go generate ./..., then rebuild", name)
	}
	return path, nil
}

func scriptError(name string, err error, stderr string) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 3 {
		return fmt.Errorf("%s: accessibility permission denied: grant it to the compiled scripts in System Settings → Privacy & Security → Accessibility\n%s", name, stderr)
	}
	return fmt.Errorf("%s: %w\n%s", name, err, strings.TrimSpace(stderr))
}

func runWindowScript(script, app string, id uint32) error {
	dir, err := lookupDir()
	if err != nil {
		return err
	}
	path, err := scriptPath(dir, script)
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd := exec.Command(path, app, strconv.FormatUint(uint64(id), 10))
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return scriptError(script, err, stderr.String())
	}
	return nil
}

func listWindows(app string) ([]window, error) {
	dir, err := lookupDir()
	if err != nil {
		return nil, err
	}
	path, err := scriptPath(dir, "list_windows")
	if err != nil {
		return nil, err
	}
	buf, errBuf := new(bytes.Buffer), new(bytes.Buffer)
	cmd := exec.Command(path, app)
	cmd.Stdout = buf
	cmd.Stderr = errBuf
	if err := cmd.Run(); err != nil {
		return nil, scriptError("list_windows", err, errBuf.String())
	}
	return parseWindows(buf.Bytes())
}
