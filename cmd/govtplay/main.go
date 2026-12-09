// Command govtplay feeds terminal output through the govt emulator and prints
// the resulting screen as plain text, ANSI, or an HTML snapshot.
//
// Usage:
//
//	govtplay [flags] [file]
//	cat session.log | govtplay -cols 120 -rows 40
package main

import (
	"flag"
	"fmt"
	"html"
	"io"
	"os"
	"strings"

	"github.com/mengzhuo/govt"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run executes govtplay and returns a process exit code. It is separated from
// main so the command can be tested without spawning a process.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("govtplay", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		cols       = fs.Int("cols", 80, "screen width in cells")
		rows       = fs.Int("rows", 24, "screen height in cells")
		scrollback = fs.Int("scrollback", 1000, "scrollback rows")
		ansiOut    = fs.Bool("ansi", false, "re-emit the final screen as ANSI")
		htmlOut    = fs.String("html", "", "write an HTML snapshot to this file")
		history    = fs.Bool("history", false, "include scrollback in plain/HTML output")
		stats      = fs.Bool("stats", true, "print screen statistics to stderr")
	)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: govtplay [flags] [file]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}

	var (
		data []byte
		err  error
	)
	if fs.NArg() > 0 {
		data, err = os.ReadFile(fs.Arg(0))
	} else {
		data, err = io.ReadAll(stdin)
	}
	if err != nil {
		fmt.Fprintln(stderr, "govtplay:", err)
		return 1
	}

	term := govt.New(govt.Options{
		Cols:          *cols,
		Rows:          *rows,
		MaxScrollback: *scrollback,
	})
	if _, err := term.Write(data); err != nil {
		fmt.Fprintln(stderr, "govtplay:", err)
		return 1
	}

	switch {
	case *htmlOut != "":
		if err := writeHTML(term, *htmlOut, *history); err != nil {
			fmt.Fprintln(stderr, "govtplay:", err)
			return 1
		}
	case *ansiOut:
		renderANSI(stdout, term)
	default:
		if *history {
			renderHistory(stdout, term)
		} else {
			fmt.Fprintln(stdout, term.PlainText())
		}
	}

	if *stats {
		c := term.Cursor()
		resp := term.TakeResponses()
		fmt.Fprintf(stderr, "size=%dx%d cursor=%d,%d title=%q scrollback=%d alt=%v responses=%q\n",
			term.Screen().Cols(), term.Screen().Rows(), c.X, c.Y, term.Title(),
			term.ScrollbackLen(), term.UsingAltScreen(), resp)
	}
	return 0
}

func renderHistory(w io.Writer, term *govt.Terminal) {
	s := term.Screen()
	for i := 0; i < s.HistoryLen(); i++ {
		fmt.Fprintln(w, s.HistoryLine(i))
	}
}

func renderANSI(w io.Writer, term *govt.Terminal) {
	s := term.Screen()
	var b strings.Builder
	b.WriteString("\x1b[2J\x1b[H")
	for y := 0; y < s.Rows(); y++ {
		var current govt.Style
		for x := 0; x < s.Cols(); x++ {
			c := s.Cell(x, y)
			if c.Cont {
				continue
			}
			if c.Style != current {
				b.WriteString("\x1b[")
				b.WriteString(c.Style.SGR())
				current = c.Style
			}
			b.WriteString(c.Text())
		}
		b.WriteString("\x1b[0m")
		if y < s.Rows()-1 {
			b.WriteString("\r\n")
		}
	}
	fmt.Fprint(w, b.String())
}

func writeHTML(term *govt.Terminal, path string, includeHistory bool) error {
	s := term.Screen()
	cursor := term.Cursor()
	title := term.Title()
	if title == "" {
		title = "govtplay snapshot"
	}

	var b strings.Builder
	b.WriteString("<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\">")
	b.WriteString("<title>")
	b.WriteString(html.EscapeString(title))
	b.WriteString("</title><style>")
	b.WriteString("body{margin:16px;background:#101014;color:#e5e5e5;")
	b.WriteString("font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}")
	b.WriteString(".govt{white-space:pre;line-height:1.25;font-size:14px}")
	b.WriteString(".row{white-space:pre}")
	b.WriteString(".cursor{outline:1px solid #c8c8c8;outline-offset:-1px}")
	b.WriteString(".hist{opacity:.8;border-bottom:1px solid #333;margin-bottom:10px;padding-bottom:10px}")
	b.WriteString("</style></head><body><div class=\"govt\">\n")

	if includeHistory && s.ScrollbackLen() > 0 {
		b.WriteString("<div class=\"hist\">\n")
		for y := 0; y < s.ScrollbackLen(); y++ {
			row := y
			writeHTMLRow(&b, term, s.Cols(), func(x int) govt.Cell { return s.ScrollbackCell(row, x) }, -1, govt.Cursor{})
		}
		b.WriteString("</div>\n")
	}
	for y := 0; y < s.Rows(); y++ {
		row := y
		writeHTMLRow(&b, term, s.Cols(), func(x int) govt.Cell { return s.Cell(x, row) }, y, cursor)
	}
	b.WriteString("</div></body></html>\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func writeHTMLRow(b *strings.Builder, term *govt.Terminal, cols int, cell func(int) govt.Cell, y int, cursor govt.Cursor) {
	b.WriteString("<div class=\"row\">")
	for x := 0; x < cols; x++ {
		c := cell(x)
		if c.Cont {
			continue
		}
		text := c.Text()
		if text == "" {
			text = " "
		}
		b.WriteString("<span")
		if y >= 0 && cursor.Visible && x == cursor.X && y == cursor.Y {
			b.WriteString(" class=\"cursor\"")
		}
		b.WriteString(" style=\"")
		b.WriteString(cellCSS(term, c.Style))
		b.WriteString("\">")
		b.WriteString(html.EscapeString(text))
		b.WriteString("</span>")
	}
	b.WriteString("</div>\n")
}

func cellCSS(term *govt.Terminal, st govt.Style) string {
	fg := colorCSS(term, st.FG, false)
	bg := colorCSS(term, st.BG, true)
	if st.Attrs&govt.AttrReverse != 0 {
		fg, bg = bg, fg
	}
	if st.Attrs&govt.AttrConceal != 0 {
		fg = bg
	}

	var b strings.Builder
	b.WriteString("color:")
	b.WriteString(fg)
	b.WriteString(";background:")
	b.WriteString(bg)
	if st.Attrs&govt.AttrBold != 0 {
		b.WriteString(";font-weight:700")
	}
	if st.Attrs&govt.AttrFaint != 0 {
		b.WriteString(";opacity:.65")
	}
	if st.Attrs&govt.AttrItalic != 0 {
		b.WriteString(";font-style:italic")
	}
	deco := make([]string, 0, 3)
	if st.Underline() != govt.UnderlineNone {
		deco = append(deco, "underline")
	}
	if st.Attrs&govt.AttrStrike != 0 {
		deco = append(deco, "line-through")
	}
	if len(deco) > 0 {
		b.WriteString(";text-decoration:")
		b.WriteString(strings.Join(deco, " "))
	}
	return b.String()
}

func colorCSS(term *govt.Terminal, c govt.Color, background bool) string {
	if c.IsDefault() {
		if background {
			c = term.DefaultBackground()
		} else {
			c = term.DefaultForeground()
		}
	}
	r, g, b := term.ResolveColor(c)
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}
