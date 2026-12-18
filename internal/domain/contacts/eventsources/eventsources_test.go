package eventsources_test

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	_, err = sources.IssueKey(ctx, s, eventsources.Platform("segment"))
	require.ErrorIs(t, err, eventsources.ErrKeyExists)

	assert.Equal(t, "Default", first.Source.InputName)
	got, err := sources.Resolve(ctx, first.Key)
	require.NoError(t, err)
	assert.Equal(t, first.Source.ID, got.ID)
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

	require.NoError(t, sources.RevokeKey(ctx, s, eventsources.Platform("segment"), issued.Source.InputID))
	require.NoError(t, sources.RevokeKey(ctx, s, eventsources.Platform("segment"), issued.Source.InputID), "revoking a Key that is not held is a no-op")

	_, err = sources.Resolve(ctx, issued.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
	listed, err := sources.List(ctx, s)
	require.NoError(t, err)
	segments := lo.Filter(listed, func(row eventsources.InputView, _ int) bool { return row.Platform == "segment" })
	assert.Equal(t, []int64{issued.Source.ID}, lo.Map(segments, func(row eventsources.InputView, _ int) int64 { return row.ID }), "the Event source stays in the list")
	assert.Equal(t, []*string{nil}, lo.Map(segments, func(row eventsources.InputView, _ int) *string { return row.KeyPrefix }), "a disconnected Event source shows no Key")
	assert.Equal(t, []*time.Time{nil}, lo.Map(segments, func(row eventsources.InputView, _ int) *time.Time { return row.KeyIssuedAt }))

	again, err := sources.ReissueKey(ctx, s, eventsources.Platform("segment"), issued.Source.InputID)
	require.NoError(t, err)
	assert.Equal(t, issued.Source.ID, again.Source.ID)
	_, err = sources.Resolve(ctx, again.Key)
	require.NoError(t, err)
}

func TestAPlatformThatNeverConnectedHasNothingToRevokeOrDeclare(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)

	require.ErrorIs(t, sources.RevokeKey(t.Context(), s, eventsources.Platform("segment"), 1), eventsources.ErrNotFound)
	_, err := sources.SetServerOnly(t.Context(), s, eventsources.SetServerOnlyInput{Platform: "segment", InputID: 1, ServerOnly: true})
	require.ErrorIs(t, err, eventsources.ErrNotFound)
}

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

	winner := slices.Index(errs, nil)
	require.GreaterOrEqual(t, winner, 0, "one first connect succeeds")
	require.ErrorIs(t, errs[1-winner], eventsources.ErrKeyExists)
	listed, err := sources.List(ctx, s)
	require.NoError(t, err)
	segments := lo.Filter(listed, func(row eventsources.InputView, _ int) bool { return row.Platform == "segment" })
	inputIDs := lo.Map(segments, func(row eventsources.InputView, _ int) int64 { return row.InputID })
	require.Equal(t, []int64{issued[winner].Source.InputID}, inputIDs)
	got, err := sources.Resolve(ctx, issued[winner].Key)
	require.NoError(t, err)
	assert.Equal(t, segments[0].ID, got.ID)
}
