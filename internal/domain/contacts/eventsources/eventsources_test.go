package eventsources_test

import (
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestIssuingAKeyMakesThePlatformsEventSourceOnceAndResolvesTheKeyToTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()

	first, err := sources.IssueKey(ctx, s, eventsources.Platform("segment"))
	require.NoError(t, err)
	second, err := sources.IssueKey(ctx, s, eventsources.Platform("segment"))
	require.NoError(t, err)

	assert.Equal(t, first.Source.ID, second.Source.ID, "a regeneration keeps the Event source")
	assert.NotEqual(t, first.Key, second.Key)
	_, err = sources.Resolve(ctx, first.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid, "the Key it replaced stops working")
	got, err := sources.Resolve(ctx, second.Key)
	require.NoError(t, err)
	assert.Equal(t, second.Source.ID, got.ID)
	assert.Equal(t, int64(fixtures.AcmeID), got.WorkspaceID)
	require.NotNil(t, got.Edges.Workspace)
	_, err = sources.Resolve(ctx, "omes_notakey")
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
}

func TestARevokedKeyResolvesToNoOneAndANewKeyReopensTheSameEventSource(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	issued, err := sources.IssueKey(ctx, s, eventsources.Platform("segment"))
	require.NoError(t, err)

	require.NoError(t, sources.RevokeKey(ctx, s, eventsources.Platform("segment")))
	require.NoError(t, sources.RevokeKey(ctx, s, eventsources.Platform("segment")), "revoking a Key that is not held is a no-op")

	_, err = sources.Resolve(ctx, issued.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
	listed, err := sources.List(ctx, s)
	require.NoError(t, err)
	segments := lo.Filter(listed, func(row *ent.EventSource, _ int) bool { return row.Platform == "segment" })
	assert.Equal(t, []int64{issued.Source.ID}, lo.Map(segments, func(row *ent.EventSource, _ int) int64 { return row.ID }), "the Event source stays in the list")
	assert.Equal(t, []*string{nil}, lo.Map(segments, func(row *ent.EventSource, _ int) *string { return row.KeyPrefix }), "a disconnected Event source shows no Key")
	assert.Equal(t, []*time.Time{nil}, lo.Map(segments, func(row *ent.EventSource, _ int) *time.Time { return row.KeyIssuedAt }))

	again, err := sources.IssueKey(ctx, s, eventsources.Platform("segment"))
	require.NoError(t, err)
	assert.Equal(t, issued.Source.ID, again.Source.ID)
	_, err = sources.Resolve(ctx, again.Key)
	require.NoError(t, err)
}

func TestAPlatformThatNeverConnectedHasNothingToRevokeOrDeclare(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)

	require.ErrorIs(t, sources.RevokeKey(t.Context(), s, eventsources.Platform("segment")), eventsources.ErrNotFound)
	_, err := sources.SetServerOnly(t.Context(), s, eventsources.Platform("segment"), true)
	require.ErrorIs(t, err, eventsources.ErrNotFound)
}

// Two first connects of one platform at the same moment both succeed: one claims the row, the other
// takes the Key over by an update, so one Event source stays and the Key that works is one of the two
// answered.
func TestTwoFirstConnectsAtOnceLeaveOneEventSourceHoldingAnAnsweredKey(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()

	var wg sync.WaitGroup
	issued := make([]eventsources.Issued, 2)
	errs := make([]error, 2)
	for i := range issued {
		wg.Go(func() { issued[i], errs[i] = sources.IssueKey(ctx, s, eventsources.Platform("segment")) })
	}
	wg.Wait()

	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	listed, err := sources.List(ctx, s)
	require.NoError(t, err)
	segments := lo.Filter(listed, func(row *ent.EventSource, _ int) bool { return row.Platform == "segment" })
	require.Equal(t, issued[0].Source.ID, issued[1].Source.ID, "both connects answer the one Event source")
	assert.Equal(t, []int64{issued[0].Source.ID}, lo.Map(segments, func(row *ent.EventSource, _ int) int64 { return row.ID }), "one Event source for the platform")
	resolves := lo.Map(issued, func(i eventsources.Issued, _ int) bool {
		got, err := sources.Resolve(ctx, i.Key)
		return err == nil && got.ID == segments[0].ID
	})
	assert.ElementsMatch(t, []bool{true, false}, resolves, "the Key the Event source holds is one of those answered, the other stopped working")
}
