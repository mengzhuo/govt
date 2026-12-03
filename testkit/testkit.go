// Package testkit provides reusable byte fixtures and assertions for tests
// that embed govt. It is not a product test configuration.
package testkit

import (
	"fmt"
	"testing"

	"github.com/mengzhuo/govt"
)

// Common terminal byte streams.
const (
	HelloANSI  = "hello \x1b[1;31mworld\x1b[0m"
	TitleOSC   = "\x1b]0;demo\x07"
	AltScreen  = "\x1b[?1049h"
	MouseOn    = "\x1b[?1000h\x1b[?1006h"
	Bracketed  = "\x1b[?2004h"
	PromptMark = "\x1b]133;A\x07$ "
)

// New returns a terminal with the common test size defaults.
func New(cols, rows int) *govt.Terminal {
	return govt.New(govt.Options{Cols: cols, Rows: rows, MaxScrollback: 100})
}

// Feed writes data and fails the test on a write error.
func Feed(t testing.TB, term *govt.Terminal, data string) {
	t.Helper()
	if err := FeedErr(term, data); err != nil {
		t.Fatal(err)
	}
}

// FeedErr writes data without failing the test.
func FeedErr(term *govt.Terminal, data string) error {
	if term == nil {
		return fmt.Errorf("testkit: nil terminal")
	}
	_, err := term.WriteString(data)
	return err
}

// CheckLine returns an error when a visible line does not match.
func CheckLine(term *govt.Terminal, row int, want string) error {
	if term == nil {
		return fmt.Errorf("testkit: nil terminal")
	}
	if got := term.Screen().Line(row); got != want {
		return fmt.Errorf("line %d = %q, want %q", row, got, want)
	}
	return nil
}

// AssertLine checks a visible line.
func AssertLine(t testing.TB, term *govt.Terminal, row int, want string) {
	t.Helper()
	if err := CheckLine(term, row, want); err != nil {
		t.Fatal(err)
	}
}

// CheckCell returns an error when a cell rune does not match.
func CheckCell(term *govt.Terminal, x, y int, want rune) error {
	if term == nil {
		return fmt.Errorf("testkit: nil terminal")
	}
	if got := term.Cell(x, y).Rune; got != want {
		return fmt.Errorf("cell (%d,%d) = %q, want %q", x, y, got, want)
	}
	return nil
}

// AssertCell checks one visible cell rune.
func AssertCell(t testing.TB, term *govt.Terminal, x, y int, want rune) {
	t.Helper()
	if err := CheckCell(term, x, y, want); err != nil {
		t.Fatal(err)
	}
}

// CheckTitle returns an error when the title does not match.
func CheckTitle(term *govt.Terminal, want string) error {
	if term == nil {
		return fmt.Errorf("testkit: nil terminal")
	}
	if got := term.Title(); got != want {
		return fmt.Errorf("title = %q, want %q", got, want)
	}
	return nil
}

// AssertTitle checks the current title.
func AssertTitle(t testing.TB, term *govt.Terminal, want string) {
	t.Helper()
	if err := CheckTitle(term, want); err != nil {
		t.Fatal(err)
	}
}
