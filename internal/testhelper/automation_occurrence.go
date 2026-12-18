package testhelper

import (
	"context"
	"testing"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// PublishedAutomationOccurrence records the live Event that a test's trigger evaluation receives.
// test writes: the occurrence is part of the entry, exit or timing the caller verifies.
func PublishedAutomationOccurrence(ctx context.Context, t *testing.T, env *TestEnv, workspaceID int64, in automations.OnEventInput) automations.OnEventInput {
	t.Helper()
	if in.Event.SendLocked {
		ctx = events.SendLocked(ctx)
	}
	id := ulid.Make().String()
	// test writes: publication records the occurrence whose effect its caller asserts.
	require.NoError(t, env.Publisher().Publish(ctx, &events.CollectedEvent{
		WorkspaceID: workspaceID, ContactID: in.ContactID, Action: in.Event.Action,
		OccurredAt: in.Event.OccurredAt, DedupID: id,
	}))
	in.Event.SourceID = (events.Envelope{Name: events.NameCollected, DedupKey: id}).SourceID()
	return in
}
