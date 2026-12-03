package govt_test

import (
	"fmt"

	"github.com/mengzhuo/govt"
)

func ExampleTerminal() {
	term := govt.New(govt.Options{Cols: 20, Rows: 3})
	_, _ = term.WriteString("hello \x1b[1mworld\x1b[0m")
	fmt.Println(term.Screen().Line(0))
	fmt.Println(term.Screen().Cell(6, 0).Style.Has(govt.AttrBold))
	// Output:
	// hello world
	// true
}

func ExampleTerminal_screen() {
	term := govt.New(govt.Options{Cols: 10, Rows: 2})
	_, _ = term.WriteString("\x1b[31mred\x1b[0m plain")
	cell := term.Screen().Cell(0, 0)
	fmt.Println(term.Screen().Line(0))
	fmt.Println(cell.Style.FG.IsPalette(), cell.Style.FG.PaletteIndex())
	// Output:
	// red plain
	// true 1
}
