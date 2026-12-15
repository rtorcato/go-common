package file_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rtorcato/go-common/file"
)

func ExampleWriteAtomic() {
	dir, _ := os.MkdirTemp("", "example")
	defer func() { _ = os.RemoveAll(dir) }()

	path := filepath.Join(dir, "config.json")
	if err := file.WriteAtomic(path, []byte(`{"ok":true}`), 0o644); err != nil {
		fmt.Println(err)
		return
	}
	data, _ := os.ReadFile(path)
	fmt.Println(string(data))
	// Output: {"ok":true}
}
