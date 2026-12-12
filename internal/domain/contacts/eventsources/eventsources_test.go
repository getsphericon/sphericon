package eventsources_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAPlatformTakesOneLiveEventSourceAndResolvesItsKeyToTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()

	issued, err := sources.Create(ctx, s, eventsources.Platform("segment"))
	require.NoError(t, err)

	_, err = sources.Create(ctx, s, eventsources.Platform("segment"))
	require.ErrorIs(t, err, eventsources.ErrAlreadyExists)

	got, err := sources.Resolve(ctx, issued.Key)
	require.NoError(t, err)
	assert.Equal(t, issued.Source.ID, got.ID)
	assert.Equal(t, int64(fixtures.AcmeID), got.WorkspaceID)
	require.NotNil(t, got.Edges.Workspace)

	_, err = sources.Resolve(ctx, "omes_notakey")
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
}

func TestAnArchivedEventSourceTakesNoNewKeyAndNoDeclaration(t *testing.T) {
	env := testhelper.Setup(t)
	sources := testhelper.Module[*eventsources.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	issued, err := sources.Create(ctx, s, eventsources.Platform("segment"))
	require.NoError(t, err)
	_, err = sources.Archive(ctx, s, issued.Source.ID)
	require.NoError(t, err)

	_, err = sources.Regenerate(ctx, s, issued.Source.ID)
	require.ErrorIs(t, err, eventsources.ErrNotFound)
	_, err = sources.SetServerOnly(ctx, s, issued.Source.ID, true)
	require.ErrorIs(t, err, eventsources.ErrNotFound)
	_, err = sources.Archive(ctx, s, issued.Source.ID)
	require.ErrorIs(t, err, eventsources.ErrNotFound)
}
