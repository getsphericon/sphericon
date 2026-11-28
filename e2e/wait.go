//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Timeout bounds every wait for an asynchronous effect: an email, a call to a Hook, a job's result
// read through an API. Asynchronous steps are polled, never slept.
const Timeout = 60 * time.Second

// pollEvery is how often eventually looks again.
const pollEvery = 100 * time.Millisecond

// eventually polls check until it holds, bounded by Timeout, and otherwise fails the test with
// msgAndArgs and the last error check returned. It runs check on the test's own goroutine, so check
// may fail the test itself.
func eventually(tb testing.TB, check func() (bool, error), msgAndArgs ...any) {
	tb.Helper()
	ctx, cancel := context.WithTimeout(tb.Context(), Timeout)
	defer cancel()
	var lastErr error
	for {
		done, err := check()
		if done {
			return
		}
		if err != nil {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			failure := fmt.Sprintf("not done within %s", Timeout)
			if lastErr != nil {
				failure += fmt.Sprintf("; the last check failed: %v", lastErr)
			}
			require.Fail(tb, failure, msgAndArgs...)
		case <-time.After(pollEvery):
		}
	}
}
