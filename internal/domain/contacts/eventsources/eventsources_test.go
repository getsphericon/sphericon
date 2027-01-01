package eventsources_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestIssuingAKeyMakesThePlatformsEventSourceOnceAndResolvesTheKeyToTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()

	first, err := sources.AddInput(ctx, s, eventsources.NewInput{Platform: "segment", Name: "Website"})
	require.NoError(t, err)

	assert.Equal(t, "Website", first.Source.InputName)
	key, err := sources.ResolveOn(ctx, "segment", first.Key)
	require.NoError(t, err)
	got := key.Edges.EventSourceInput.Edges.EventSource
	assert.Equal(t, first.Source.ID, got.ID)
	assert.Equal(t, int64(fixtures.AcmeID), got.WorkspaceID)
	require.NotNil(t, got.Edges.Workspace)
	_, err = sources.ResolveOn(ctx, "segment", "omes_notakey")
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
}

func TestARevokedKeyResolvesToNoOneAndANewKeyReopensTheSameEventSource(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()
	issued, err := sources.AddInput(ctx, s, eventsources.NewInput{Platform: "segment", Name: "Website"})
	require.NoError(t, err)

	require.NoError(t, sources.RevokeKey(ctx, s, issued.Source.InputID))
	require.NoError(t, sources.RevokeKey(ctx, s, issued.Source.InputID), "revoking a Key that is not held is a no-op")

	_, err = sources.ResolveOn(ctx, "segment", issued.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
	listed, err := sources.List(ctx, s)
	require.NoError(t, err)
	segments := lo.Filter(listed, func(row eventsources.InputView, _ int) bool { return row.Platform == "segment" })
	assert.Equal(t, []int64{issued.Source.ID}, lo.Map(segments, func(row eventsources.InputView, _ int) int64 { return row.ID }), "the Event source stays in the list")
	assert.Equal(t, []*string{nil}, lo.Map(segments, func(row eventsources.InputView, _ int) *string { return row.KeyPrefix }), "a disconnected Event source shows no Key")
	assert.Equal(t, []*time.Time{nil}, lo.Map(segments, func(row eventsources.InputView, _ int) *time.Time { return row.KeyIssuedAt }))

	again, err := sources.ReissueKey(ctx, s, issued.Source.InputID)
	require.NoError(t, err)
	assert.Equal(t, issued.Source.ID, again.Source.ID)
	_, err = sources.ResolveOn(ctx, "segment", again.Key)
	require.NoError(t, err)
}

func TestAPlatformThatNeverConnectedHasNothingToRevokeOrDeclare(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)

	require.ErrorIs(t, sources.RevokeKey(t.Context(), s, 1), eventsources.ErrNotFound)
	_, err := sources.Update(t.Context(), s, eventsources.UpdateInput{InputID: 1, Name: "Backend", ServerOnly: true})
	require.ErrorIs(t, err, eventsources.ErrNotFound)
}
