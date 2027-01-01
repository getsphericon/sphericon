package webhookendpoints_test

import (
	"context"
	"testing"

	"go.uber.org/goleak"

	"github.com/getsphericon/sphericon/ent/scoped"
)

// A test that leaves a goroutine running fails the package, so a server or worker that does not
// stop on shutdown shows up here instead of as a slow, flaky suite.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

// noGuard is the Guard of a test of the module alone, which has no observation to drop.
func noGuard(context.Context, *scoped.WorkspaceLocked) error { return nil }
