package events_test

import (
	"testing"

	"go.uber.org/goleak"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// A test that leaves a goroutine running fails the package, so a server or worker that does not
// stop on shutdown shows up here instead of as a slow, flaky suite.
func TestMain(m *testing.M) {
	// The registry of the application, built by the function the composition root calls (ADR 0263).
	events.Install(app.EventRegistry())
	goleak.VerifyTestMain(m)
}
