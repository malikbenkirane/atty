package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

//go:generate swiftc list_windows.swift -o list_windows
//go:generate swiftc raise_window.swift -o raise_window
//go:generate swiftc close_window.swift -o close_window

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) (err error) {

	flagTty := flag.String("tty", "Alacritty", "tty emulator")
	flagNoClose := flag.Bool("no-close", false, "do not close this window after rising selected window")
	flagInfo := flag.Bool("info", false, "display info and exit")
	flagTitle := flag.String("title", "", "raise the window with this title and exit")
	flagMRU := flag.Bool("mru", false, "raise the most recently used window and exit")
	flagApp := flag.String("app", "", "comma-separated commands for tab views, e.g. vim,bun")

	flag.Parse()

	tty := *flagTty

	var m model

	m.history, err = initCache(ctx)
	if err != nil {
		return fmt.Errorf("init cache: %w", err)
	}
	defer func() {
		err = errors.Join(err, m.history.Close())
	}()

	if *flagInfo {
		fmt.Println("cache:", m.history.Path())
		return nil
	}

	title, err := randomHex()
	if err != nil {
		return fmt.Errorf("randomHex: %w", err)
	}

	title = "atty-" + title

	setTitle(title)

	var selfID uint32
	var haveSelfID bool

	windows, err := listWindows(tty)
	if err != nil {
		return err
	}
	for _, w := range windows {
		if w.title == title {
			selfID, haveSelfID = w.id, true
		}
	}
	windows = filterSelf(windows, title)

	m.windows = windows

	var raise *window
	if *flagTitle != "" {
		wanted := *flagTitle
		for _, w := range m.windows {
			if w.title == wanted {
				w := w
				raise = &w
				break
			}
		}
		if raise == nil {
			return fmt.Errorf("no %s window with title %q", tty, wanted)
		}
	} else if *flagMRU {
		recents, err := m.history.MostRecent(-1)
		if err != nil {
			return fmt.Errorf("history: most recent: %w", err)
		}
		w, ok := pickMRU(m.windows, recents)
		if !ok {
			return fmt.Errorf("no recent %s window still open (history has %d entries)", tty, len(recents))
		}
		raise = &w
	}

	if raise != nil {
		if err := runWindowScript("raise_window", tty, raise.id); err != nil {
			return err
		}
		if err := m.history.Log(raise.title); err != nil {
			return fmt.Errorf("history: log: %w", err)
		}
		dir, _ := os.Getwd()
		setTitle(dir)
		return nil
	}

	recents, err := m.history.MostRecent(len(m.windows))
	if err != nil {
		return fmt.Errorf("history: most recent: %w", err)
	}
	rank := make(map[string]int, len(recents))
	for r, ta := range recents {
		if _, ok := rank[ta.title]; !ok {
			rank[ta.title] = r
		}
	}
	m.accessed = make(map[string]time.Time, len(recents))
	for _, ta := range recents {
		if _, ok := m.accessed[ta.title]; !ok {
			m.accessed[ta.title] = ta.accessedAt
		}
	}
	m.now = time.Now()
	m.windows = sortWindows(m.windows, rank, len(recents))

	m.altIndex = -1
	if len(m.windows) > 0 {
		m.altIndex = secondDistinctIndex(m.windows, m.windows[0].title)
	}

	var apps []string
	if *flagApp != "" {
		apps = strings.Split(*flagApp, ",")
	}
	m.bar = newTabBar(newTabs(m.windows, apps))

	m.filtering = true

	var done bool
	m.done = &done

	m.tty = tty
	m.home, _ = os.UserHomeDir()

	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("tea: run: %w", err)
	}

	if !done || *flagNoClose {
		dir, _ := os.Getwd()
		setTitle(dir)
		return nil
	}

	if haveSelfID {
		if err := runWindowScript("close_window", tty, selfID); err != nil {
			return fmt.Errorf("close_window: %w", err)
		}
	}
	return nil
}

type model struct {
	tty        string
	windows    []window
	bar        *tabBar
	cursor     int
	altIndex   int
	accessed   map[string]time.Time
	now        time.Time
	filtering  bool
	filterText string
	done       *bool
	history    repo
	err        error
	height     int
	home       string
}

func (m model) Init() tea.Cmd {
	return nil
}
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		return m, nil
	case tea.KeyPressMsg:
		if m.filtering {
			return m.updateFilter(msg)
		}
		return m.updateCursor(msg)
	}
	return m, nil
}
func (m model) matchesTab(i int) bool {
	if m.bar == nil {
		return true
	}
	t := m.bar.active()
	title := m.windows[i].title
	switch t.kind {
	case tabCommand:
		return !isPathTitle(title) && firstToken(title) == t.command
	case tabPath:
		return isPathTitle(title)
	default:
		return true
	}
}

func (m model) visibleRows() []int {
	var visible []int
	for i := range len(m.windows) {
		if !m.matchesTab(i) {
			continue
		}
		if m.filterText == "" {
			visible = append(visible, i)
			continue
		}
		title := m.windows[i].title
		if m.home != "" {
			title = collapseHomeWith(title, m.home)
		}
		ok := true
		for s := range strings.SplitSeq(m.filterText, "/") {
			ok = ok && strings.Contains(title, s)
		}
		if ok {
			visible = append(visible, i)
		}
	}
	return visible
}
func (m *model) clampCursor() {

	v := m.visibleRows()

	var found bool
	for _, i := range m.visibleRows() {
		if found = i == m.cursor; found {
			break
		}
	}

	if !found && len(v) > 0 {
		m.cursor = v[0]
	}

}
func (m model) updateCursorDown() (tea.Model, tea.Cmd) {
	for _, i := range m.visibleRows() {
		if i > m.cursor {
			m.cursor = i
			break
		}
	}
	m.clampCursor()
	return m, nil
}
func (m model) updateCursorUp() (tea.Model, tea.Cmd) {
	v := m.visibleRows()
	for i := len(v) - 1; i >= 0; i-- {
		if i < m.cursor {
			m.cursor = i
			break
		}
	}
	m.clampCursor()
	return m, nil
}
func (m *model) switchTab() {
	if len(m.bar.tabs) < 2 {
		return
	}
	m.bar.advance(m.cursor)
	m.restoreCursor()
}

func (m *model) switchTabBack() {
	if len(m.bar.tabs) < 2 {
		return
	}
	m.bar.retreat(m.cursor)
	m.restoreCursor()
}

func (m *model) restoreCursor() {
	if c, ok := m.bar.cursor[m.bar.pos]; ok && m.row(c) >= 0 {
		m.cursor = c
		return
	}
	var first int
	for _, i := range m.visibleRows() {
		first = i
		break
	}
	m.cursor = first
	m.clampCursor()
}

func (m model) row(cursor int) int {
	for _, i := range m.visibleRows() {
		if i == cursor {
			return i
		}
	}
	return -1
}

func (m model) updateCursor(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "q", "ctrl+c", "esc":
		return m, tea.Quit
	case "j", "down", "ctrl+n":
		return m.updateCursorDown()
	case "k", "up", "ctrl+p":
		return m.updateCursorUp()
	case "/":
		m.filtering = true
		return m, nil
	case "tab":
		m.switchTab()
		return m, nil
	case "shift+tab":
		m.switchTabBack()
		return m, nil
	case "enter":
		return m.raiseAndExit()
	case "shift+enter":
		if m.altIndex >= 0 {
			return m.raiseAndExitAt(m.altIndex)
		}
		return m, nil
	}
	return m, nil
}
func (m model) raiseAndExitAt(index int) (tea.Model, tea.Cmd) {
	w := m.windows[index]
	if err := m.history.Log(w.title); err != nil {
		m.err = fmt.Errorf("history: log: %w", err)
		return m, nil
	}
	if err := runWindowScript("raise_window", m.tty, w.id); err != nil {
		m.err = fmt.Errorf("raise_window: %w", err)
		return m, nil
	}
	*m.done = true
	return m, tea.Quit
}

func (m model) raiseAndExit() (tea.Model, tea.Cmd) {
	return m.raiseAndExitAt(m.cursor)
}
func (m model) updateFilter(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch s := k.String(); s {
	case "esc":
		m.filtering = false
		m.filterText = ""
		m.cursor = 0
	case "ctrl+c":
		m.filtering = false
	case "enter":
		return m.raiseAndExit()
	case "shift+enter":
		if m.altIndex >= 0 {
			return m.raiseAndExitAt(m.altIndex)
		}
		return m, nil
	case "down", "ctrl+n":
		return m.updateCursorDown()
	case "up", "ctrl+p":
		return m.updateCursorUp()
	case "backspace":
		if len(m.filterText) > 0 {
			m.filterText = m.filterText[:len(m.filterText)-1]
		}
		m.clampCursor()
	case "tab":
		m.switchTab()
	case "shift+tab":
		m.switchTabBack()
	case "space":
		m.filterText += "/"
	default:
		r := []rune(s)
		if len(r) == 1 && unicode.IsPrint(r[0]) {
			m.filterText += s
			m.clampCursor()
		}
	}
	return m, nil
}
func (m model) View() tea.View {

	// Render header into a separate buffer so we can measure its line count.
	var header strings.Builder
	fmt.Fprintln(&header, banner)
	fmt.Fprintln(&header) // blank separator, as before
	m.renderTabs(&header)
	if m.bar != nil && len(m.bar.tabs) > 1 {
		fmt.Fprintln(&header) // blank separator after the tab row
	}

	// Render footer into a separate buffer so we can measure its line count.
	var footer strings.Builder
	fmt.Fprintln(&footer) // blank separator, as before
	m.renderFooter(&footer)

	// Compact header without the tab row, for the degenerate too-short frame.
	var compactHeader strings.Builder
	fmt.Fprintln(&compactHeader, banner)
	fmt.Fprintln(&compactHeader)

	headerLines := countLines(header.String())
	footerLines := countLines(footer.String())

	v := m.visibleRows()

	budget := m.height - headerLines - footerLines

	if m.height == 0 {
		// No size message yet (first frame fallback): render everything.
		budget = len(v)
	}

	b := new(strings.Builder)

	if budget < 1 {
		fmt.Fprint(b, compactHeader.String())
		fmt.Fprintln(b, "window not tall enough")
		fmt.Fprint(b, footer.String())
		return tea.NewView(b.String())
	}

	fmt.Fprint(b, header.String())

	// Reserve lines for truncation indicators (up to 2: above + below).
	listHeight := budget
	if len(v) > budget {
		listHeight = budget - 2
	}

	if listHeight < 1 {
		fmt.Fprintln(b, "window not tall enough")
		fmt.Fprint(b, footer.String())
		return tea.NewView(b.String())
	}

	start, end := visibleWindow(v, m.cursor, listHeight)

	if start > 0 {
		fmt.Fprintf(b, "… %d above\n", start)
	}

	for _, i := range v[start:end] {
		if m.cursor == i {
			fmt.Fprint(b, "> ")
		} else {
			fmt.Fprint(b, "  ")
		}
		line := collapseHome(m.windows[i].title)
		if hint := m.rowHint(i); hint != "" {
			line += " \x1b[2m" + hint + "\x1b[0m"
		}
		fmt.Fprintln(b, line)
	}

	if end < len(v) {
		fmt.Fprintf(b, "… %d below\n", len(v)-end)
	}

	if len(v) == 0 {
		fmt.Fprintln(b, "No matching result")
	}

	used := 0
	if start > 0 {
		used++
	}
	used += end - start
	if end < len(v) {
		used++
	}
	if len(v) == 0 {
		used++
	}
	for i := 0; i < listHeight-used; i++ {
		fmt.Fprintln(b)
	}

	fmt.Fprint(b, footer.String())

	return tea.NewView(b.String())

}

func (m model) renderTabs(b *strings.Builder) {
	if m.bar == nil || len(m.bar.tabs) <= 1 {
		return
	}
	if m.bar.pos != 0 {
		fmt.Fprint(b, " ")
	}
	for i, t := range m.bar.tabs {
		if i > 0 {
			fmt.Fprint(b, " | ")
		}
		if i == m.bar.pos {
			fmt.Fprint(b, "▸ ")
			fmt.Fprint(b, t.label())
			continue
		}
		fmt.Fprint(b, "\x1b[2m")
		fmt.Fprint(b, t.label())
		fmt.Fprint(b, "\x1b[0m")
	}
	fmt.Fprintln(b)
}

func (m model) renderFooter(b *strings.Builder) {
	if !m.filtering {
		fmt.Fprintln(b, "/ filter  tab/shift+tab view  enter select  shift+enter penultimate  q quit")
		return
	}
	fmt.Fprintf(b, "filter: ")
	fields := strings.Split(m.filterText, "/")
	for i, f := range fields {
		fields[i] = fmt.Sprintf("%q", f)
	}
	fmt.Fprint(b, strings.Join(fields, " and "))
	fmt.Fprintln(b, "\nenter select  shift+enter penultimate  esc or ctrl+c cancel  / or space combine filters  tab/shift+tab view")
}

func randomHex() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("rand: read: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func setTitle(title string) {
	fmt.Printf("\033]0;%s\007", title)
}
