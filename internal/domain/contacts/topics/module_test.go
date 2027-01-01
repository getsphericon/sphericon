package topics_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Restoring a Topic whose name has been taken since is refused.
func TestRestoreRefusesATakenName(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*topics.Module](env)
	ws := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()

	// test writes: the Create of the archived Topic's name sets up the taken name
	_, err := m.Create(ctx, ws, topics.CreateInput{Name: fixtures.TopicArchivedName})
	require.NoError(t, err)

	// test writes: the refused restore is the operation under test
	_, err = m.Unarchive(ctx, ws, fixtures.TopicArchivedID)
	require.ErrorIs(t, err, topics.ErrRestoreNameTaken)
}

// A rename to the name of another kept Topic is refused.
func TestRenameRefusesATakenName(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*topics.Module](env)
	ws := scoped.New(env.DB, fixtures.AcmeID)

	// test writes: the refused rename is the operation under test
	_, err := m.Update(t.Context(), ws, fixtures.TopicProductUpdatesID, topics.UpdateInput{Name: patch.Set(fixtures.TopicPromotionsName)})
	require.ErrorIs(t, err, topics.ErrNameTaken)
}
