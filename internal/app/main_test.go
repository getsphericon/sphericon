package app_test

import (
	"testing"

	"go.uber.org/goleak"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A test that leaves a goroutine running fails the package, so a server or worker that does not
// stop on shutdown shows up here instead of as a slow, flaky suite. The tests start the whole app,
// whose jobs call real hosts, so no name outside the machine resolves.
func TestMain(m *testing.M) {
	testhelper.RefuseOutboundNames()
	goleak.VerifyTestMain(m)
}
