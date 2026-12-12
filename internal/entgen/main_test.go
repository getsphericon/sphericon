package entgen_test

import (
	"os"
	"testing"
	"time"

	"github.com/samber/lo"
)

// TestMain puts back the modification time of this package's directory once the tests ran.
// entc.LoadGraph writes its loader program to .entc in the working directory, this one, and
// removes it (entgo.io/ent/entc/load), which leaves the directory with the time of the run. go
// test keys a cached result by the times of the directories a test reads, this one among them,
// and CI dates the checkout by content before every run (mise/scripts/date-checkout.ts): without
// this, the result saved never matched the next run and the package ran every time. The
// directory holds the same entries before and after, so its earlier time is still true.
func TestMain(m *testing.M) {
	before := lo.Must(os.Stat("."))
	code := m.Run()
	// A zero access time leaves it unchanged.
	lo.Must0(os.Chtimes(".", time.Time{}, before.ModTime()))
	os.Exit(code)
}
