package external_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/hook"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// backfillLimited is an Instance that runs running batches of history of a Workspace at once, over a
// database of its own, so that two requests meet.
func backfillLimited(t *testing.T, running int) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.Committed(), testhelper.WithRateLimits(config.RateLimits{Backfills: running}))
}

// loader is a client that writes with bearer and keeps the headers of its last answer.
func loader(t *testing.T, env *testhelper.TestEnv, bearer string) (*externalapi.Client, *http.Header) {
	t.Helper()
	headers := &http.Header{}
	return env.ExternalVia(t, bearer, answered(headers)), headers
}

// acmeBearer writes both the Events and the Contacts of Acme.
func acmeBearer() string {
	return credentials.APIToken.Value(fixtures.AnchorTokenPrefix, fixtures.AnchorTokenSecret)
}

// gate stops the first write that reaches it until it is opened.
type gate struct {
	taken         atomic.Bool
	reached, open chan struct{}
}

func newGate() *gate { return &gate{reached: make(chan struct{}), open: make(chan struct{})} }

func (g *gate) stop() {
	if g.taken.CompareAndSwap(false, true) {
		close(g.reached)
		<-g.open
	}
}

// finishing runs a batch that stops at g and answers once g has been reached. The returned function
// opens g and waits for the batch's answer.
func finishing(t *testing.T, g *gate, send func() error) (finish func()) {
	t.Helper()
	answer := make(chan error, 1)
	go func() { answer <- send() }()
	select {
	case <-g.reached:
	case err := <-answer:
		require.FailNow(t, "the batch answered before it was stopped", "%v", err)
	case <-time.After(30 * time.Second):
		require.FailNow(t, "the batch never reached its write")
	}
	release := sync.OnceFunc(func() { close(g.open) })
	t.Cleanup(release)
	return func() {
		release()
		require.NoError(t, <-answer)
	}
}

// atAttempt is a gate at the Live Events attempt of the Event with the client event id.
func atAttempt(env *testhelper.TestEnv, clientEventID string) *gate {
	g := newGate()
	env.Unscoped.TrackingAttempt.Use(func(next ent.Mutator) ent.Mutator {
		return hook.TrackingAttemptFunc(func(ctx context.Context, m *ent.TrackingAttemptMutation) (ent.Value, error) {
			if id, _ := m.ClientEventID(); id == clientEventID {
				g.stop()
			}
			return next.Mutate(ctx, m)
		})
	})
	return g
}

// atContact runs do before the Contact with subjectID is written; its error fails the write.
func atContact(env *testhelper.TestEnv, subjectID string, do func() error) {
	env.Unscoped.Contact.Use(func(next ent.Mutator) ent.Mutator {
		return hook.ContactFunc(func(ctx context.Context, m *ent.ContactMutation) (ent.Value, error) {
			if id, _ := m.SubjectID(); id == subjectID {
				if err := do(); err != nil {
					return nil, err
				}
			}
			return next.Mutate(ctx, m)
		})
	})
}

func historyEvents(subjects ...string) *externalapi.RecordEventsInput {
	in := subjectEvents(subjects...)
	in.Backfill = externalapi.NewOptBool(true)
	// A backfilled Event says when it happened.
	past := externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().Add(-time.Hour)))
	for i := range in.Events {
		in.Events[i].OccurredAt = past
	}
	return in
}

func historyContacts(subjects ...string) *externalapi.UpsertContactsInput {
	in := subjectContacts(subjects...)
	in.Backfill = externalapi.NewOptBool(true)
	return in
}

// sendEvents sends in, and fails unless every Event of it is accepted.
func sendEvents(t *testing.T, c *externalapi.Client, in *externalapi.RecordEventsInput) func() error {
	t.Helper()
	return func() error {
		// test writes: sending the batch is the operation under test: each caller checks its answer
		res, err := c.EventsCreate(t.Context(), in, externalapi.EventsCreateParams{})
		if err != nil {
			return err
		}
		for i := range res.Results {
			if r := &res.Results[i]; r.Status != externalapi.EventResultStatusAccepted {
				return fmt.Errorf("event %d is %s: %s", r.Index, r.Status, r.Error.Value.Detail.Or(""))
			}
		}
		return nil
	}
}

// sendContacts sends in, and fails unless every Contact of it is written.
func sendContacts(t *testing.T, c *externalapi.Client, in *externalapi.UpsertContactsInput) func() error {
	t.Helper()
	return func() error {
		// test writes: sending the batch is the operation under test: each caller checks its answer
		res, err := c.ContactsBatchUpsert(t.Context(), in, externalapi.ContactsBatchUpsertParams{})
		if err != nil {
			return err
		}
		for i := range res.Results {
			if r := &res.Results[i]; r.Status == externalapi.ContactBatchStatusFailed {
				return fmt.Errorf("contact %d failed: %s", r.Index, r.Error.Value.Detail.Or(""))
			}
		}
		return nil
	}
}

// waitsItsTurn checks that err is the refusal of a batch of history while another one runs.
func waitsItsTurn(t *testing.T, err error, headers *http.Header) {
	t.Helper()
	problem := testhelper.ExternalRefusal(t, err, http.StatusTooManyRequests)
	assert.Equal(t, externalapi.ProblemCodeBackfillInProgress, problem.Code)
	assert.Equal(t, "one batch of history runs at a time: send batches one after another", problem.Detail.Or(""))
	assert.Equal(t, int32(5), problem.RetryAfter.Or(0))
	wait := headers.Get("Retry-After")
	assert.Equal(t, "5", wait)
	quota, policy := headers.Get("Ratelimit"), headers.Get("Ratelimit-Policy")
	assert.Empty(t, quota)
	assert.Empty(t, policy)
}

// refusedHistory is a batch of history under its own action, so that what it recorded can be read.
func refusedHistory() *externalapi.RecordEventsInput {
	in := historyEvents("refused")
	in.Events[0].Action = "refused_history"
	return in
}

// request sequence: one batch of history holds the place while the request under test is sent.
func TestASecondBatchOfHistoryWaitsForTheOneThatRuns(t *testing.T) {
	for name, under := range map[string]func(t *testing.T, env *testhelper.TestEnv){
		// A refused batch records nothing, leaves no attempts in Live Events and keeps no key, so that it
		// runs when sent again.
		"events history is refused": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			second, headers := loader(t, env, acmeBearer())

			_, err := second.EventsCreate(t.Context(), refusedHistory(), externalapi.EventsCreateParams{IdempotencyKey: externalapi.NewOptString("history-2")})

			waitsItsTurn(t, err, headers)
			stored := env.StoredEvents(t, "refused_history")
			assert.Empty(t, stored)
			attempts := outcomes(t, env, "id-refused")
			assert.Empty(t, attempts)
			kept := keysNamed(t, env, "history-2")
			assert.Empty(t, kept)
		},
		"contacts history is refused": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			second, headers := loader(t, env, acmeBearer())

			_, err := second.ContactsBatchUpsert(t.Context(), historyContacts("refused-contact"), externalapi.ContactsBatchUpsertParams{})

			waitsItsTurn(t, err, headers)
			written := env.Unscoped.Contact.Query().Where(contact.SubjectID("refused-contact")).ExistX(t.Context())
			assert.False(t, written)
		},
		"live events go through": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			second, _ := loader(t, env, acmeBearer())

			err := sendEvents(t, second, subjectEvents("live"))()

			require.NoError(t, err)
		},
		"live contacts go through": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			second, _ := loader(t, env, acmeBearer())

			err := sendContacts(t, second, subjectContacts("live-contact"))()

			require.NoError(t, err)
		},
		"another Workspace's history goes through": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			elsewhere, _ := loader(t, env, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeEventsWrite))

			err := sendEvents(t, elsewhere, historyEvents("elsewhere"))()

			require.NoError(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := backfillLimited(t, 1)
			first, _ := loader(t, env, acmeBearer())
			finish := finishing(t, atAttempt(env, "id-running"), sendEvents(t, first, historyEvents("running")))

			under(t, env)

			finish()
		})
	}
}

// request sequence: the batch that holds or held the place, then the one under test.
func TestABatchOfContactsHistoryHoldsTheSamePlace(t *testing.T) {
	env := backfillLimited(t, 1)
	first, _ := loader(t, env, acmeBearer())
	second, headers := loader(t, env, acmeBearer())
	g := newGate()
	atContact(env, "running", func() error {
		g.stop()
		return nil
	})
	finish := finishing(t, g, sendContacts(t, first, historyContacts("running")))

	_, err := second.EventsCreate(t.Context(), historyEvents("refused"), externalapi.EventsCreateParams{})
	waitsItsTurn(t, err, headers)

	finish()
}

// request sequence: the batch that holds or held the place, then the one under test.
func TestALiveBatchHoldsNoPlaceOfHistory(t *testing.T) {
	env := backfillLimited(t, 1)
	first, _ := loader(t, env, acmeBearer())
	second, _ := loader(t, env, acmeBearer())
	finish := finishing(t, atAttempt(env, "id-running"), sendEvents(t, first, subjectEvents("running")))

	history := sendEvents(t, second, historyEvents("history"))
	require.NoError(t, history())

	finish()
}

// request sequence: the batch that holds or held the place, then the one under test.
func TestWithNoLimitTwoBatchesOfHistoryRunAtOnce(t *testing.T) {
	env := backfillLimited(t, 0)
	first, _ := loader(t, env, acmeBearer())
	second, _ := loader(t, env, acmeBearer())
	finish := finishing(t, atAttempt(env, "id-running"), sendEvents(t, first, historyEvents("running")))

	beside := sendEvents(t, second, historyEvents("beside"))
	require.NoError(t, beside())

	finish()
}

// request sequence: the batch that holds or held the place, then the one under test.
func TestABatchOfHistoryThatSucceedsFreesItsPlace(t *testing.T) {
	env := backfillLimited(t, 1)
	first, _ := loader(t, env, acmeBearer())
	second, _ := loader(t, env, acmeBearer())
	loaded := sendEvents(t, first, historyEvents("loaded"))
	require.NoError(t, loaded())

	next := sendEvents(t, second, historyEvents("next"))

	require.NoError(t, next())
}

// request sequence: the batch that holds or held the place, then the one under test.
func TestABatchOfHistoryThatEndsBadlyFreesItsPlace(t *testing.T) {
	for name, end := range map[string]func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client){
		"failed items": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) {
			t.Helper()
			atContact(env, "broken", func() error { return errors.New("the database is gone") })
			res, err := c.ContactsBatchUpsert(t.Context(), historyContacts("broken"), externalapi.ContactsBatchUpsertParams{})
			require.NoError(t, err)
			statuses := contactStatuses(res)
			require.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusFailed}, statuses)
		},
		"a panic": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) {
			t.Helper()
			atContact(env, "broken", func() error { panic("a bug in the write") })
			_, err := c.ContactsBatchUpsert(t.Context(), historyContacts("broken"), externalapi.ContactsBatchUpsertParams{})
			testhelper.ExternalRefusal(t, err, http.StatusInternalServerError)
		},
		"the end of its time": func(t *testing.T, _ *testhelper.TestEnv, c *externalapi.Client) {
			t.Helper()
			// Less than batch.Reserve, so no item has any time.
			short, cancel := context.WithTimeout(t.Context(), 4*time.Second)
			defer cancel()
			res, err := c.ContactsBatchUpsert(short, historyContacts("broken"), externalapi.ContactsBatchUpsertParams{})
			require.NoError(t, err)
			statuses := contactStatuses(res)
			require.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusFailed}, statuses)
		},
		"a client that went away": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) {
			t.Helper()
			res, err := c.ContactsBatchUpsert(endsAtContact(t, env, "broken"), historyContacts("broken", "left"), externalapi.ContactsBatchUpsertParams{})
			require.NoError(t, err)
			codes := lo.Map(res.Results[1:], func(r externalapi.ContactBatchItemResult, _ int) externalapi.ProblemCode { return r.Error.Value.Code })
			require.Equal(t, []externalapi.ProblemCode{externalapi.ProblemCodeNotProcessed}, codes)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := backfillLimited(t, 1)
			c, _ := loader(t, env, acmeBearer())
			end(t, env, c)

			next := sendEvents(t, c, historyEvents("next"))
			require.NoError(t, next())
		})
	}
}
