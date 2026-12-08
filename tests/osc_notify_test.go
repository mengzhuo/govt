package govt_test

import . "github.com/mengzhuo/govt"

import "testing"

func TestOSC9ProgressIgnored(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Notification: func(title, body string) { got = append(got, title+"|"+body) }}})
	term.WriteString("\x1b]9;4;1;50\x1b\\")
	if len(got) != 0 {
		t.Fatalf("notes = %v", got)
	}
}

func TestOSC9Basic(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Notification: func(title, body string) { got = append(got, title+"|"+body) }}})
	term.WriteString("\x1b]9;hello\x1b\\")
	if len(got) != 1 || got[0] != "|hello" {
		t.Fatalf("notes = %v", got)
	}
}

func TestOSC777UTF8(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Notification: func(title, body string) { got = append(got, title+"|"+body) }}})
	term.WriteString("\x1b]777;notify;título;corpo 😀\x1b\\")
	if len(got) != 1 || got[0] != "título|corpo 😀" {
		t.Fatalf("notes = %v", got)
	}
}

func TestOSC777Malformed(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Notification: func(title, body string) { got = append(got, title+"|"+body) }}})
	term.WriteString("\x1b]777;notify;only\x1b\\")
	term.WriteString("\x1b]777;other;a;b\x1b\\")
	if len(got) != 0 {
		t.Fatalf("notes = %v", got)
	}
}

func TestOSC777Empty(t *testing.T) {
	var got []string
	term := New(Options{Cols: 10, Rows: 5, Callbacks: Callbacks{Notification: func(title, body string) { got = append(got, title+"|"+body) }}})
	term.WriteString("\x1b]777;notify;;\x1b\\")
	if len(got) != 1 || got[0] != "|" {
		t.Fatalf("notes = %v", got)
	}
}
