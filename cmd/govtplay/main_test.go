package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mengzhuo/govt"
)

func demoTerm(t *testing.T) *govt.Terminal {
	t.Helper()
	term := govt.New(govt.Options{Cols: 10, Rows: 3, MaxScrollback: 10})
	if _, err := term.WriteString("\x1b]2;Demo\x07\x1b[1;31mR\x1b[0m 你\r\nline2\r\nline3\r\nline4"); err != nil {
		t.Fatal(err)
	}
	return term
}

func TestRunPlainStdin(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"-cols", "20", "-rows", "3"}, strings.NewReader("hello"), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "hello") {
		t.Fatalf("stdout = %q", out.String())
	}
	if !strings.Contains(errOut.String(), "size=20x3") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestRunPlainFileAndNoStats(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.ansi")
	if err := os.WriteFile(path, []byte("file-input"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"-stats=false", path}, strings.NewReader("ignored"), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(out.String(), "file-input") {
		t.Fatalf("stdout = %q", out.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestRunHistoryAndANSI(t *testing.T) {
	input := "one\r\ntwo\r\nthree\r\nfour"
	var out, errOut bytes.Buffer
	code := run([]string{"-cols", "10", "-rows", "2", "-history"}, strings.NewReader(input), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(out.String(), "one") {
		t.Fatalf("history output = %q", out.String())
	}

	out.Reset()
	code = run([]string{"-cols", "10", "-rows", "2", "-ansi", "-stats=false"}, strings.NewReader("\x1b[31mred\x1b[0m"), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(out.String(), "\x1b[2J") || !strings.Contains(out.String(), "red") {
		t.Fatalf("ansi output = %q", out.String())
	}
}

func TestRunHTMLSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "snapshot.html")
	var out, errOut bytes.Buffer
	code := run([]string{"-cols", "10", "-rows", "3", "-html", path, "-history"}, strings.NewReader("\x1b]2;Snap\x07hi\r\nnext\r\nthird\r\nfourth"), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errOut.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, want := range []string{"<title>Snap</title>", "class=\"hist\"", "<span", "background:#"} {
		if !strings.Contains(html, want) {
			t.Fatalf("html missing %q", want)
		}
	}
}

func TestRunErrors(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-nope"}, strings.NewReader(""), &out, &errOut); code != 2 {
		t.Fatalf("bad flag code = %d", code)
	}
	errOut.Reset()
	if code := run([]string{"missing-file-for-govtplay"}, strings.NewReader(""), &out, &errOut); code != 1 {
		t.Fatalf("missing file code = %d", code)
	}
}

func TestRenderHelpers(t *testing.T) {
	term := demoTerm(t)
	var b strings.Builder
	renderANSI(&b, term)
	if !strings.Contains(b.String(), "\x1b[2J") || !strings.Contains(b.String(), "line2") {
		t.Fatalf("ansi = %q", b.String())
	}
	b.Reset()
	renderHistory(&b, term)
	if !strings.Contains(b.String(), "R") {
		t.Fatalf("history = %q", b.String())
	}
}

func TestCellCSSAndColorCSS(t *testing.T) {
	term := demoTerm(t)
	st := govt.Style{
		FG:    govt.PaletteColor(1),
		BG:    govt.RGBColor(2, 3, 4),
		Attrs: govt.AttrBold | govt.AttrFaint | govt.AttrItalic | govt.AttrStrike,
	}
	st.SetUnderline(govt.UnderlineSingle)
	css := cellCSS(term, st)
	for _, want := range []string{"font-weight:700", "opacity:.65", "font-style:italic", "text-decoration:underline line-through"} {
		if !strings.Contains(css, want) {
			t.Fatalf("css missing %q: %q", want, css)
		}
	}
	rev := cellCSS(term, govt.Style{Attrs: govt.AttrReverse | govt.AttrConceal})
	if !strings.Contains(rev, "color:") {
		t.Fatalf("reverse css = %q", rev)
	}
	if got := colorCSS(term, govt.ColorDefault, false); !strings.HasPrefix(got, "#") {
		t.Fatalf("default fg = %q", got)
	}
	if got := colorCSS(term, govt.ColorDefault, true); !strings.HasPrefix(got, "#") {
		t.Fatalf("default bg = %q", got)
	}
	if got := colorCSS(term, govt.PaletteColor(200), false); !strings.HasPrefix(got, "#") {
		t.Fatalf("palette = %q", got)
	}
}
