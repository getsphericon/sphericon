package topics_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A name another Topic that is not archived has is refused on create and on rename; the name of an
// archived Topic is free.
func TestANameIsUniqueAmongTheTopicsThatAreNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*topics.Module](env)
	ws := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()

	// test writes: the refused Create is the operation under test
	_, err := m.Create(ctx, ws, topics.CreateInput{Name: fixtures.TopicPromotionsName})
	require.ErrorIs(t, err, topics.ErrNameTaken)

	// test writes: the Create of the name of an archived Topic is the operation under test
	_, err = m.Create(ctx, ws, topics.CreateInput{Name: fixtures.TopicArchivedName})
	require.NoError(t, err)
}

// Restoring a Topic whose name has been taken since is refused.
func TestRestoreRefusesATakenName(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*topics.Module](env)
	ws := env.DB.Scoped(fixtures.AcmeID)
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
	ws := env.DB.Scoped(fixtures.AcmeID)

	// test writes: the refused rename is the operation under test
	_, err := m.Update(t.Context(), ws, fixtures.TopicProductUpdatesID, topics.UpdateInput{Name: patch.Set(fixtures.TopicPromotionsName)})
	require.ErrorIs(t, err, topics.ErrNameTaken)
}
