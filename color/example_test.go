package color_test

import (
	"fmt"

	"github.com/mengzhuo/govt/color"
)

func ExampleParse() {
	c, ok := color.Parse("#ff8800")
	if !ok {
		panic("invalid color")
	}
	r, g, b := c.RGB()
	fmt.Printf("%d %d %d\n", r, g, b)
	// Output:
	// 255 136 0
}

func ExampleDefaultPalette() {
	p := color.DefaultPalette()
	r, g, b := p.Get(1).RGB()
	fmt.Printf("%d %d %d\n", r, g, b)
	// Output:
	// 205 0 0
}
