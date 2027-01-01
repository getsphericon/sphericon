package contacts_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestACreatedContactKeepsTheDoorItCameThrough(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)

	// test writes: Create is the door under test
	byHand, err := m.Create(t.Context(), acme, createdvia.Manual, contacts.CreateInput{Email: new("door-hand@example.com")})
	require.NoError(t, err)
	viaAPI, err := m.Upsert(t.Context(), acme, createdvia.API, contacts.UpsertInput{Email: new("door-api@example.com")})
	require.NoError(t, err)
	batch, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, createdvia.API, []contacts.IntakeInput{{Email: new("door-batch@example.com")}})
	require.NoError(t, err)
	require.NoError(t, batch.Items[0].Err)

	assert.Equal(t, createdvia.Manual, byHand.Contact.CreatedVia)
	assert.Equal(t, createdvia.API, viaAPI.Contact.CreatedVia)
	assert.Equal(t, createdvia.API, batch.Items[0].Value.Contact.CreatedVia)
}

func TestALaterUpsertLeavesCreatedViaUnchanged(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	again, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.StarkID), createdvia.Tracker, contacts.UpsertInput{Email: new(fixtures.ContactStarkManualEmail), FirstName: patch.Set("Sam")})
	require.NoError(t, err)

	assert.False(t, again.Created)
	assert.EqualValues(t, fixtures.ContactStarkManualID, again.Contact.ID)
	assert.Equal(t, createdvia.Manual, again.Contact.CreatedVia)
}

func TestRolledBackContactUpdatePublishesNoProfileFacts(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	m := testhelper.Module[*contacts.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()
	before, err := m.Get(ctx, acme, fixtures.ContactAliceID)
	require.NoError(t, err)
	rollback := errors.New("roll back profile change")
	err = env.Bus.WithinScopedTx(ctx, acme, func(scope *scoped.Scoped) error {
		_, err := m.UpsertIn(ctx, scope, createdvia.API, contacts.UpsertInput{
			Email:     new(fixtures.ContactAliceEmail),
			FirstName: patch.Set("Rolled Back"),
		})
		require.NoError(t, err)
		return rollback
	})
	require.ErrorIs(t, err, rollback)
	after, err := m.Get(ctx, acme, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, before.FirstName, after.FirstName)
	queued := env.QueuedMessages(t, systemevent.ContactFieldChanged)
	assert.Empty(t, queued)
}
