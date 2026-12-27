package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A run over the past walks up to an Event whose live credit is under way: both hold what they read
// and write the same credit, which is kept once.
func TestARunAndTheLiveCreditOfOneEventCreditItOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	addResultFor(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID, "Trial started", trialStarted)
	// test writes: the Event whose live credit races the run; its job is not worked
	env.ShopEvent(t, fixtures.LumenID, beaPhone, trialStarted)
	s := env.DB.Scoped(fixtures.LumenID)
	ev := s.Event().Query().
		Where(event.ContactID(fixtures.ContactLumenBeaID), event.Action(trialStarted)).
		OnlyIDX(t.Context())
	run := s.ResultRecount().Query().OnlyIDX(t.Context())
	results := testhelper.Module[*workspaceresults.Module](env)
	release := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		_, err := ts.Event().Query().Where(event.ID(ev)).ForUpdate().Only(t.Context())
		return err
	})

	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "live", Run: func() error {
			// test writes: the live credit is the write under test: it must race the run
			return results.Credit(t.Context(), s, []int64{ev})
		}},
		testhelper.Writer{Name: "run", Run: func() error {
			// test writes: the run over the past is the write under test: it must race the live credit
			return results.Recount(t.Context(), s, workspaceresults.RecountInput{RecountID: run}).Err
		}},
	)

	for name, err := range errs {
		require.NoError(t, err, name)
	}
	followed := textFigures(t, env, fixtures.BroadcastLumenSmsFollowedID)
	assert.Equal(t, []int32{1}, resultCounts(followed))
	counted := counting(t, env, fixtures.LumenOwnerLuxEmail, fixtures.LumenID)
	assert.Equal(t, []float32{-1}, counted, "the run ended")
}
