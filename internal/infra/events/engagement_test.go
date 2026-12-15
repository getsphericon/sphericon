package events_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The send path stamps EmailEngagement with a deterministic DedupID; the publisher
// must surface it as the envelope DedupKey (via the identifiable interface), which
// is what makes persist idempotent under a job retry. Open/click leave DedupID
// empty and must keep falling back to the ULID — unchanged behavior.
func TestEmailEngagementDedupIDBecomesDedupKey(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	require.NoError(t, env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		if err := pub.Publish(ctx, &sendingevents.EmailEngagement{
			Action: systemevent.EmailSent, WorkspaceID: fixtures.AcmeID,
			Email: "sent@example.com", BroadcastID: fixtures.BroadcastDraftID, DedupID: "email.sent:42",
		}); err != nil {
			return err
		}
		return pub.Publish(ctx, &sendingevents.EmailEngagement{
			Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID,
			Email: "sent@example.com", BroadcastID: fixtures.BroadcastDraftID,
		})
	}))

	envelopes := env.QueuedEnvelopes(t, systemevent.EmailSent, systemevent.EmailOpened)
	type identity struct{ name, dedup string }
	actual := make([]identity, 0, len(envelopes))
	for _, envelope := range envelopes {
		actual = append(actual, identity{envelope.Name, envelope.DedupKey})
	}
	assert.Equal(t, []identity{{systemevent.EmailSent, "email.sent:42"}, {systemevent.EmailOpened, ""}}, actual)
}
