package env_test

import (
	"fmt"

	"github.com/rtorcato/go-common/env"
)

func ExampleString() {
	addr := env.String("GO_COMMON_EXAMPLE_ADDR", ":8080")
	fmt.Println(addr)
	// Output: :8080
}
