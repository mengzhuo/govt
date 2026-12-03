package testkit

import (
	"testing"

	"github.com/mengzhuo/govt"
)

func TestFixturesAndAssertions(t *testing.T) {
	term := New(12, 2)
	Feed(t, term, HelloANSI)
	AssertLine(t, term, 0, "hello world")
	AssertCell(t, term, 0, 0, 'h')
	Feed(t, term, TitleOSC)
	AssertTitle(t, term, "demo")
	Feed(t, term, AltScreen)
	if !term.UsingAltScreen() {
		t.Fatal("alt screen fixture did not enable alternate screen")
	}
	Feed(t, term, MouseOn)
	if !term.SGRMouse() {
		t.Fatal("mouse fixture did not enable SGR mouse")
	}
	if term := govt.New(govt.Options{Cols: 1, Rows: 1}); term == nil {
		t.Fatal("govt.New returned nil")
	}
}

func TestChecks(t *testing.T) {
	term := New(12, 2)
	if err := FeedErr(nil, "x"); err == nil {
		t.Fatal("nil feed error")
	}
	if err := FeedErr(term, "hello"); err != nil {
		t.Fatal(err)
	}
	if err := CheckLine(term, 0, "hello"); err != nil {
		t.Fatal(err)
	}
	if err := CheckLine(term, 0, "nope"); err == nil {
		t.Fatal("line mismatch accepted")
	}
	if err := CheckCell(term, 0, 0, 'h'); err != nil {
		t.Fatal(err)
	}
	if err := CheckCell(term, 0, 0, 'x'); err == nil {
		t.Fatal("cell mismatch accepted")
	}
	if err := CheckTitle(term, ""); err != nil {
		t.Fatal(err)
	}
	if err := CheckTitle(term, "x"); err == nil {
		t.Fatal("title mismatch accepted")
	}
	for _, fn := range []func(*govt.Terminal) error{
		func(x *govt.Terminal) error { return CheckLine(x, 0, "hello") },
		func(x *govt.Terminal) error { return CheckCell(x, 0, 0, 'h') },
		func(x *govt.Terminal) error { return CheckTitle(x, "") },
	} {
		if err := fn(nil); err == nil {
			t.Fatal("nil check accepted")
		}
	}
}
