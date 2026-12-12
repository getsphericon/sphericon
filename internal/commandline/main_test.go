package commandline_test

import (
	"fmt"
	"os"
	"testing"
)

// binaryDir holds the CLI binary the staff integration tests run, built once for the package.
var binaryDir string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "sphericon-cli-")
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()
	binaryDir = dir
	return m.Run()
}
