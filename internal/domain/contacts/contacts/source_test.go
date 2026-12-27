package contacts_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestACreatedContactKeepsTheDoorItCameThrough(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	acme := env.DB.Scoped(fixtures.AcmeID)

	// test writes: Create is the door under test
	byHand, err := m.Create(t.Context(), acme, contactsource.Manual, contacts.CreateInput{Email: new("door-hand@example.com")})
	require.NoError(t, err)
	viaAPI, err := m.Upsert(t.Context(), acme, contactsource.API, contacts.UpsertInput{Email: new("door-api@example.com")})
	require.NoError(t, err)
	batch, err := testhelper.Module[*contacts.Intake](env).UpsertBatch(t.Context(), acme, contactsource.API, []contacts.IntakeInput{{Email: new("door-batch@example.com")}})
	require.NoError(t, err)
	require.NoError(t, batch.Items[0].Err)

	assert.Equal(t, contactsource.Manual, byHand.Contact.Source)
	assert.Equal(t, contactsource.API, viaAPI.Contact.Source)
	assert.Equal(t, contactsource.API, batch.Items[0].Value.Contact.Source)
}

func TestALaterUpsertLeavesTheSourceUnchanged(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	again, err := m.Upsert(t.Context(), env.DB.Scoped(fixtures.StarkID), contactsource.Tracker, contacts.UpsertInput{Email: new(fixtures.ContactStarkManualEmail), FirstName: patch.Set("Sam")})
	require.NoError(t, err)

	assert.False(t, again.Created)
	assert.EqualValues(t, fixtures.ContactStarkManualID, again.Contact.ID)
	assert.Equal(t, contactsource.Manual, again.Contact.Source)
}

func TestRolledBackContactUpdatePublishesNoProfileFacts(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	m := testhelper.Module[*contacts.Module](env)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	before, err := m.Get(ctx, acme, fixtures.ContactAliceID)
	require.NoError(t, err)
	rollback := errors.New("roll back profile change")
	err = env.Bus.WithinScopedTx(ctx, acme, func(scope *ent.Scoped, _ events.Publisher) error {
		_, err := m.UpsertIn(ctx, scope, contactsource.API, contacts.UpsertInput{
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
