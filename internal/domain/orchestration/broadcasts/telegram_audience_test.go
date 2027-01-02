package broadcasts_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Binding owned by a Visitor reaches no Contact, not even the one the Visitor belongs to (ADR 0171).
func TestATelegramBroadcastDoesNotReachAContactThroughItsVisitorsBinding(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	b := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastTelegramDraftID)
	// The version the Broadcast pins once armed: its Segment's latest, all contacts here.
	b.SegmentVersion = &env.Unscoped.Segment.GetX(ctx, lo.FromPtr(b.SegmentID)).Version

	size, err := testhelper.Module[*broadcasts.Module](env).AudienceSize(ctx, s, b)

	require.NoError(t, err)
	assert.Equal(t, 1, size, "Liam by his own Binding; not Emma, whose only chat is her phone Visitor's")
}
