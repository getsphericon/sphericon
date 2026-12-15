package events_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func auditEntry(actorKind string) *events.AuditEntry {
	return &events.AuditEntry{
		WorkspaceID: fixtures.AcmeID,
		Actor:       events.Actor{Kind: actorKind, ID: "1", Name: "John"},
		Action:      "membership.update",
		TargetType:  membership.Label,
		TargetID:    "3",
	}
}

// An Audit entry is administrative history, not a data-plane fact: publishing it
// writes no Event row, so no segment or trigger can ever see it.
func TestAuditEntryIsNotProjectedToAnEvent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before, err := env.Unscoped.Event.Query().IDs(ctx)
	require.NoError(t, err)

	require.NoError(t, env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		return events.RecordAudit(ctx, pub, auditEntry(events.ActorUser))
	}))
	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	expected := auditEntry(events.ActorUser)
	require.Equal(t, []*events.AuditEntry{expected}, published)

	after, err := env.Unscoped.Event.Query().IDs(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, before, after)
	assert.True(t, registry.IsUnprojected(events.NameAuditEntry))
	assert.False(t, registry.IsUnprojected(systemevent.ContactCreated))
}

// The seam records only human, token, staff member and system actors: ingest (and no
// actor) never reaches the log.
func TestRecordAuditSkipsIngestAndAnonymousActors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	require.NoError(t, env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		require.NoError(t, events.RecordAudit(ctx, pub, auditEntry(events.ActorIngest)))
		return events.RecordAudit(ctx, pub, auditEntry(""))
	}))
	published := env.QueuedEnvelopes(t, events.NameAuditEntry)
	assert.Empty(t, published)
}

// A rolled-back mutation leaves no Audit entry.
func TestRecordAuditRollsBackWithTheMutation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	boom := errors.New("mutation failed")

	err := env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		require.NoError(t, events.RecordAudit(ctx, pub, auditEntry(events.ActorUser)))
		return boom
	})
	require.ErrorIs(t, err, boom)
	published := env.QueuedEnvelopes(t, events.NameAuditEntry)
	assert.Empty(t, published)
}
