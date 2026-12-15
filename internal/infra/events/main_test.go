package events_test

import (
	"testing"

	"go.uber.org/goleak"

	"github.com/getsphericon/sphericon/internal/app"
)

// registry is the core's, built by the function the composition root calls (ADR 0263).
var registry = app.EventRegistry()

// A test that leaves a goroutine running fails the package, so a server or worker that does not
// stop on shutdown shows up here instead of as a slow, flaky suite.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
