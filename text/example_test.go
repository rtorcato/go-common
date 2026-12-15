package text_test

import (
	"fmt"

	"github.com/rtorcato/go-common/text"
)

func ExampleTruncate() {
	fmt.Println(text.Truncate("héllo wörld", 8))
	// Output: héllo w…
}

func ExamplePrintable() {
	fmt.Println(text.Printable("\x1b[31mred\x1b[0m\n"))
	// Output: [31mred[0m
}

func ExamplePlural() {
	for _, n := range []int{1, 2} {
		fmt.Printf("%d %s\n", n, text.Plural(n, "host", ""))
	}
	fmt.Printf("2 %s\n", text.Plural(2, "child", "children"))
	// Output:
	// 1 host
	// 2 hosts
	// 2 children
}
