package testhelper

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
)

// HoldOpen runs write in a transaction of the bus over the scope s and, once write returns, holds
// the transaction open and uncommitted until the returned release is called, which commits it. A
// reader meanwhile sees the database without it, as it does while a write is in flight. An error of
// write ends the test. The release runs at cleanup if the test does not call it.
func (env *TestEnv) HoldOpen(tb testing.TB, s *scoped.Scoped, write func(ts *scoped.Scoped) error) (release func()) {
	tb.Helper()
	env.requireCommitted(tb, "HoldOpen")
	return holdTx(tb, "the held transaction's write", func(held func() error) error {
		return env.Bus.WithinScopedTx(context.WithoutCancel(tb.Context()), s, func(ts *scoped.Scoped) error {
			if err := write(ts); err != nil {
				return err
			}
			return held()
		})
	})
}

// holdTx runs run on a goroutine of its own until run calls held, which blocks until the returned
// release; the release then waits for run to end and fails the test on its error, as does an error
// of run before it held (named by what). The release runs at cleanup if the test does not call it.
func holdTx(tb testing.TB, what string, run func(held func() error) error) (release func()) {
	tb.Helper()
	holding, let := make(chan struct{}), make(chan struct{})
	ended := make(chan error, 1)
	go func() {
		ended <- run(func() error {
			close(holding)
			<-let
			return nil
		})
	}()
	select {
	case <-holding:
	case err := <-ended:
		require.NoError(tb, err, what)
		tb.Fatalf("%s: ended without holding", what)
	}
	release = sync.OnceFunc(func() {
		close(let)
		require.NoError(tb, <-ended, what)
	})
	tb.Cleanup(release)
	return release
}

// requireCommitted fails the test at once on a rolled-back env, whose one connection the held
// transaction would keep from every other query.
func (env *TestEnv) requireCommitted(tb testing.TB, what string) {
	tb.Helper()
	if !env.committed {
		tb.Fatalf("testhelper: %s needs transactions that meet, on an env built with Setup(t, testhelper.Committed())", what)
	}
}
