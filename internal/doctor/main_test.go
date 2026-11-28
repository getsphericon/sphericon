package doctor_test

import (
	"testing"

	"go.uber.org/goleak"
)

// A test that leaves a goroutine running fails the package, so a check that does not return
// shows up here instead of as a slow, flaky suite.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
