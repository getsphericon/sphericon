package external_test

import (
	"context"
	"errors"
	"net/http"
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
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// oneBackfill is an Instance that runs running batches of history of a Workspace at once, over a
// database of its own, so that two requests meet.
func oneBackfill(t *testing.T, running int) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.Committed(), testhelper.WithRateLimits(config.RateLimits{Backfills: running}))
}

// loader is a client of a Workspace that writes both its Events and its Contacts, and keeps the
// headers of its last answer.
func loader(t *testing.T, env *testhelper.TestEnv, workspaceID int64) (*externalapi.Client, *http.Header) {
	t.Helper()
	headers := &http.Header{}
	bearer := env.ScopedBearerFor(t, workspaceID, apitokens.ScopeEventsWrite, apitokens.ScopeContactsWrite)
	return env.ExternalVia(t, bearer, answered(headers)), headers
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
	var opened atomic.Bool
	release := func() {
		if opened.CompareAndSwap(false, true) {
			close(g.open)
		}
	}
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

// atContact runs do before the Contact with subjectID is written.
func atContact(env *testhelper.TestEnv, subjectID string, do func()) {
	env.Unscoped.Contact.Use(func(next ent.Mutator) ent.Mutator {
		return hook.ContactFunc(func(ctx context.Context, m *ent.ContactMutation) (ent.Value, error) {
			if id, _ := m.SubjectID(); id == subjectID {
				do()
			}
			return next.Mutate(ctx, m)
		})
	})
}

func historyEvents(subjects ...string) *externalapi.RecordEventsInput {
	in := subjectEvents(subjects...)
	in.Backfill = externalapi.NewOptBool(true)
	return in
}

func historyContacts(subjects ...string) *externalapi.UpsertContactsInput {
	in := subjectContacts(subjects...)
	in.Backfill = externalapi.NewOptBool(true)
	return in
}

func sendEvents(t *testing.T, c *externalapi.Client, in *externalapi.RecordEventsInput) func() error {
	t.Helper()
	return func() error {
		_, err := c.EventsCreate(t.Context(), in, externalapi.EventsCreateParams{})
		return err
	}
}

func sendContacts(t *testing.T, c *externalapi.Client, in *externalapi.UpsertContactsInput) func() error {
	t.Helper()
	return func() error {
		_, err := c.ContactsBatchUpsert(t.Context(), in, externalapi.ContactsBatchUpsertParams{})
		return err
	}
}

// waitsItsTurn checks that err is the refusal of a batch of history while another one runs.
func waitsItsTurn(t *testing.T, err error, headers *http.Header) {
	t.Helper()
	problem := testhelper.ExternalRefusal(t, err, http.StatusTooManyRequests)
	assert.Equal(t, externalapi.ProblemCodeBackfillInProgress, problem.Code)
	assert.Equal(t, "one batch of history runs at a time: send batches one after another", problem.Detail.Or(""))
	assert.EqualValues(t, 5, problem.RetryAfter.Or(0))
	wait := headers.Get("Retry-After")
	assert.Equal(t, "5", wait)
	quota, policy := headers.Get("Ratelimit"), headers.Get("Ratelimit-Policy")
	assert.Empty(t, quota)
	assert.Empty(t, policy)
}

func TestASecondBatchOfHistoryWaitsForTheOneThatRuns(t *testing.T) {
	env := oneBackfill(t, 1)
	first, _ := loader(t, env, fixtures.AcmeID)
	second, headers := loader(t, env, fixtures.AcmeID)
	elsewhere, _ := loader(t, env, fixtures.GlobexID)
	finish := finishing(t, atAttempt(env, "id-running"), sendEvents(t, first, historyEvents("running")))

	refused := historyEvents("refused")
	refused.Events[0].Action = "refused_history"
	params := externalapi.EventsCreateParams{IdempotencyKey: externalapi.NewOptString("history-2")}
	_, err := second.EventsCreate(t.Context(), refused, params)
	waitsItsTurn(t, err, headers)
	stored := env.StoredEvents(t, "refused_history")
	assert.Empty(t, stored, "a refused batch records nothing")
	attempts := outcomes(t, env, "id-refused")
	assert.Empty(t, attempts, "a refused batch leaves no attempts in Live Events")

	_, err = second.ContactsBatchUpsert(t.Context(), historyContacts("refused-contact"), externalapi.ContactsBatchUpsertParams{})
	waitsItsTurn(t, err, headers)
	written, err := env.Unscoped.Contact.Query().Where(contact.SubjectID("refused-contact")).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, written)

	liveEvents := sendEvents(t, second, subjectEvents("live"))
	require.NoError(t, liveEvents())
	liveContacts := sendContacts(t, second, subjectContacts("live-contact"))
	require.NoError(t, liveContacts())
	other := sendEvents(t, elsewhere, historyEvents("elsewhere"))
	require.NoError(t, other())

	finish()

	accepted, err := second.EventsCreate(t.Context(), refused, params)
	require.NoError(t, err)
	replayed := headers.Get("Idempotent-Replayed")
	assert.Empty(t, replayed)
	statuses := eventStatuses(accepted)
	assert.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses)
}

func TestABatchOfContactsHistoryHoldsTheSamePlace(t *testing.T) {
	env := oneBackfill(t, 1)
	first, _ := loader(t, env, fixtures.AcmeID)
	second, headers := loader(t, env, fixtures.AcmeID)
	g := newGate()
	atContact(env, "running", g.stop)
	finish := finishing(t, g, sendContacts(t, first, historyContacts("running")))

	_, err := second.EventsCreate(t.Context(), historyEvents("refused"), externalapi.EventsCreateParams{})
	waitsItsTurn(t, err, headers)

	finish()
	next := sendEvents(t, second, historyEvents("next"))
	require.NoError(t, next())
}

func TestALiveBatchHoldsNoPlaceOfHistory(t *testing.T) {
	env := oneBackfill(t, 1)
	first, _ := loader(t, env, fixtures.AcmeID)
	second, _ := loader(t, env, fixtures.AcmeID)
	finish := finishing(t, atAttempt(env, "id-running"), sendEvents(t, first, subjectEvents("running")))

	history := sendEvents(t, second, historyEvents("history"))
	require.NoError(t, history())

	finish()
}

func TestWithNoLimitTwoBatchesOfHistoryRunAtOnce(t *testing.T) {
	env := oneBackfill(t, 0)
	first, _ := loader(t, env, fixtures.AcmeID)
	second, _ := loader(t, env, fixtures.AcmeID)
	finish := finishing(t, atAttempt(env, "id-running"), sendEvents(t, first, historyEvents("running")))

	beside := sendEvents(t, second, historyEvents("beside"))
	require.NoError(t, beside())

	finish()
}

func TestABatchOfHistoryThatEndsBadlyFreesItsPlace(t *testing.T) {
	for name, end := range map[string]func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client){
		"an error": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) {
			t.Helper()
			var broken atomic.Bool
			broken.Store(true)
			env.Unscoped.Contact.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
				return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
					if broken.CompareAndSwap(true, false) {
						return nil, errors.New("the database is gone")
					}
					return next.Query(ctx, q)
				})
			}))
			_, err := c.EventsCreate(t.Context(), historyEvents("broken"), externalapi.EventsCreateParams{})
			testhelper.ExternalRefusal(t, err, http.StatusInternalServerError)
		},
		"a panic": func(t *testing.T, env *testhelper.TestEnv, c *externalapi.Client) {
			t.Helper()
			atContact(env, "broken", func() { panic("a bug in the write") })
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
			env := oneBackfill(t, 1)
			c, _ := loader(t, env, fixtures.AcmeID)
			end(t, env, c)

			next := sendEvents(t, c, historyEvents("next"))
			require.NoError(t, next())
		})
	}
}
