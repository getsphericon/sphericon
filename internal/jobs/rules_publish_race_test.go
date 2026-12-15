package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Publish that has moved the Rule's row but not yet committed holds a Firing's share lock until it
// commits. The Firing picked the version that was live before; once the lock is granted it reads
// whether that version is still live by a statement of its own, finds it superseded and fires
// nothing (ADR 0065). A subquery in the locking read would have kept its snapshot from before the
// wait and fired on the superseded version.
func TestAFiringThatWaitedForAPublishFiresNothingOnTheSupersededVersion(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	m := rules.New(e.env.Cipher, e.env.Bus, testhelper.Module[*contacts.Module](e.env), testhelper.Module[*knownhosts.Module](e.env), testhelper.Module[*notifies.Module](e.env), nil, time.Now)
	probe := e.env.SQLDB
	waiters := func(n int, msg string) {
		t.Helper()
		require.Eventually(t, func() bool {
			waiting, err := testhelper.LockWaiters(ctx, probe)
			return err == nil && waiting >= n
		}, 10*time.Second, 5*time.Millisecond, msg)
	}
	revision := e.env.RuleRevision(ctx, t, fixtures.RuleTagClickedID)
	// The hold lets the Publish write the Rule's row and stops it at its versions.
	release := testhelper.HoldInTransaction(t, probe, "LOCK TABLE rule_versions IN SHARE MODE")

	published := make(chan error, 1)
	go func() {
		// test writes: the Publish holding its uncommitted row is the writer the Firing waits on: the test asserts the Firing fires nothing on the superseded version
		_, err := m.Publish(ctx, e.scoped, fixtures.RuleTagClickedID, revision)
		published <- err
	}()
	waiters(1, "the Publish holds the Rule's row and waits to move its versions")
	type evaluation struct {
		fired []int64
		err   error
	}
	evaluated := make(chan evaluation, 1)
	go func() {
		// test writes: the evaluation that waits for the Publish is the operation under test: it must fire nothing on the version the Publish superseded
		fired, err := m.Evaluate(ctx, e.scoped, rules.Event{ContactID: fixtures.ContactBobID, Action: "rule_click", SourceID: "evt-publish-race", RecordedAt: time.Now()})
		evaluated <- evaluation{fired: fired, err: err}
	}()
	waiters(2, "the Firing picked the live version and waits for the Publish's lock on the Rule")
	release()

	publishErr := testhelper.Receive(t, published, "the Publish commits")
	require.NoError(t, publishErr)
	got := testhelper.Receive(t, evaluated, "the Event is evaluated")
	require.NoError(t, got.err)
	assert.Empty(t, got.fired, "the version it picked was superseded while it waited")
}
