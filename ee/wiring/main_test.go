package wiring_test

import (
	"os"
	"testing"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The tests start the whole app, whose jobs call real hosts, so no name outside the machine
// resolves.
func TestMain(m *testing.M) {
	testhelper.RefuseOutboundNames()
	os.Exit(m.Run())
}
