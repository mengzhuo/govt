// Package govt implements a VT-series terminal emulator in pure Go.
//
// It is an independent implementation of the DEC ANSI parser and terminal
// model popularized by Ghostty, xterm and other modern emulators. It does not
// contain or link any Ghostty code.
//
// The package is intended to be embedded in terminal applications and other
// terminal libraries: feed bytes with Terminal.Write, then read the resulting
// state through Terminal.Screen, Terminal.Cursor and the mode accessors.
//
//	term := govt.New(govt.Options{Cols: 80, Rows: 24})
//	term.WriteString("hello \x1b[1;31mworld\x1b[0m")
//	fmt.Println(term.Screen().Line(0))
//
// The color subpackage provides palettes, color parsing and RGBA blending
// utilities for renderers.
//
// Terminal and its Screen values are safe for concurrent use: exported
// methods synchronize on a lock shared by the terminal and its screens. One
// call is atomic; a sequence of calls is not a transaction. Use
// Terminal.WithReadView (or AcquireReadView/Release) for a consistent view
// across several read accessors; render.Capture uses that path. Callbacks,
// ResponseWriter, and WithHistoryRow callbacks run while the lock is held and
// must not call back into the Terminal or Screen. Borrowed views returned by
// HistoryRowRef and Screen.Row remain caller-serialized; prefer
// WithHistoryRow or HistoryRow. Use Session when an entire session and its
// redraw frames need to be serialized together.
package govt
