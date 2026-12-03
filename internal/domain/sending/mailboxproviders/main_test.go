package mailboxproviders_test

import (
	"testing"

	"go.uber.org/goleak"
)

// The lookup resolves domains in goroutines of its own: a test that leaves one running fails the
// package.
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}
