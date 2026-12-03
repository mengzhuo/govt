package govt

import "testing"

func TestGhosttyTerminalTitleCallbackOnce(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Title: func(s string) { got = append(got, s) }}})
	term.WriteString("\x1b]0;title\x1b\\")
	term.WriteString("\x1b]0;title\x1b\\")
	if len(got) != 1 || got[0] != "title" {
		t.Fatalf("callbacks = %v", got)
	}
}

func TestGhosttyTerminalTitleCallbackChange(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Title: func(s string) { got = append(got, s) }}})
	term.WriteString("\x1b]0;a\x1b\\\x1b]0;b\x1b\\\x1b]0;\x1b\\")
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "" {
		t.Fatalf("callbacks = %v", got)
	}
}

func TestGhosttyTerminalIconTitleCallback(t *testing.T) {
	var titles, icons []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{
		Title:     func(s string) { titles = append(titles, s) },
		IconTitle: func(s string) { icons = append(icons, s) },
	}})
	term.WriteString("\x1b]1;icon\x1b\\")
	if len(icons) != 1 || icons[0] != "icon" {
		t.Fatalf("icons = %v", icons)
	}
	if len(titles) != 0 {
		t.Fatalf("titles = %v", titles)
	}
}

func TestGhosttyTerminalTitleUTF8(t *testing.T) {
	term := New(Options{Cols: 10, Rows: 5})
	term.WriteString("\x1b]0;título 😀\x1b\\")
	if got := term.Title(); got != "título 😀" {
		t.Fatalf("title = %q", got)
	}
}

func TestGhosttyTerminalOSC0BothTitles(t *testing.T) {
	var titles, icons []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{
		Title:     func(s string) { titles = append(titles, s) },
		IconTitle: func(s string) { icons = append(icons, s) },
	}})
	term.WriteString("\x1b]0;both\x1b\\")
	if len(titles) != 1 || titles[0] != "both" {
		t.Fatalf("titles = %v", titles)
	}
	if len(icons) != 1 || icons[0] != "both" {
		t.Fatalf("icons = %v", icons)
	}
}

func TestGhosttyTerminalOSC2NoIcon(t *testing.T) {
	var icons []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{IconTitle: func(s string) { icons = append(icons, s) }}})
	term.WriteString("\x1b]2;title\x1b\\")
	if len(icons) != 0 {
		t.Fatalf("icons = %v", icons)
	}
}

func TestGhosttyTerminalIconTitleUTF8(t *testing.T) {
	var icons []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{IconTitle: func(s string) { icons = append(icons, s) }}})
	term.WriteString("\x1b]1;ícone\x1b\\")
	if len(icons) != 1 || icons[0] != "ícone" {
		t.Fatalf("icons = %v", icons)
	}
}

func TestGhosttyTerminalOSC0Empty(t *testing.T) {
	var titles, icons []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{
		Title:     func(s string) { titles = append(titles, s) },
		IconTitle: func(s string) { icons = append(icons, s) },
	}})
	term.WriteString("\x1b]0;both\x1b\\\x1b]0;\x1b\\")
	if len(titles) != 2 || titles[1] != "" {
		t.Fatalf("titles = %v", titles)
	}
	if len(icons) != 2 || icons[1] != "" {
		t.Fatalf("icons = %v", icons)
	}
}

func TestGhosttyTerminalOSC0EmptyTwice(t *testing.T) {
	var titles, icons []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{
		Title:     func(s string) { titles = append(titles, s) },
		IconTitle: func(s string) { icons = append(icons, s) },
	}})
	term.WriteString("\x1b]0;\x1b\\\x1b]0;\x1b\\")
	if len(titles) != 0 {
		t.Fatalf("titles = %v", titles)
	}
	if len(icons) != 0 {
		t.Fatalf("icons = %v", icons)
	}
}

func TestGhosttyTerminalIconTitleTwice(t *testing.T) {
	var icons []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{IconTitle: func(s string) { icons = append(icons, s) }}})
	term.WriteString("\x1b]1;icon\x1b\\\x1b]1;icon\x1b\\")
	if len(icons) != 1 || icons[0] != "icon" {
		t.Fatalf("icons = %v", icons)
	}
}
