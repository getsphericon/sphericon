package contacts_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAnUpsertClearsAnAttributeItIsGivenNullFor(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	res, err := m.Upsert(t.Context(), env.DB.Scoped(fixtures.AcmeID), contact.SourceAPI, contacts.UpsertInput{
		Email:    new(fixtures.ContactAliceEmail),
		LastName: patch.Clear[string](),
	})
	require.NoError(t, err)

	assert.Nil(t, res.Contact.LastName, "null clears")
	assert.Equal(t, "Alice", lo.FromPtr(res.Contact.FirstName), "an absent attribute keeps")
}

func TestAnUpsertNeverOverwritesAnAliasKey(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	stark := env.DB.Scoped(fixtures.StarkID)

	res, err := m.Upsert(ctx, stark, contact.SourceAPI, contacts.UpsertInput{Email: new(fixtures.ContactStarkAliasedEmail), Phone: new("+14155550114")})
	require.NoError(t, err)

	assert.EqualValues(t, fixtures.ContactStarkAliasedID, res.Contact.ID)
	assert.Equal(t, fixtures.ContactStarkAliasedPhone, lo.FromPtr(res.Contact.Phone), "an alias key fills only a Contact that has none")
}

func TestTheBrowsersGuessesFillOnlyAnEmptyAttributeAndLoseToATrait(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)

	created, err := m.Upsert(ctx, acme, contact.SourceTracker, contacts.UpsertInput{
		Email: new("guessed@example.com"), GuessedTimeZone: new("Europe/Berlin"), GuessedLocale: new("de-de"),
	})
	require.NoError(t, err)
	assert.Equal(t, "Europe/Berlin", lo.FromPtr(created.Contact.TimeZone), "a guess fills an empty time zone")
	assert.Equal(t, "de-DE", lo.FromPtr(created.Contact.Locale), "and an empty locale, canonical")

	moved, err := m.Upsert(ctx, acme, contact.SourceTracker, contacts.UpsertInput{
		Email: new("guessed@example.com"), GuessedTimeZone: new("Asia/Tokyo"), GuessedLocale: new("ja"),
	})
	require.NoError(t, err)
	assert.Equal(t, "Europe/Berlin", lo.FromPtr(moved.Contact.TimeZone), "a guess never replaces a stored value")
	assert.Equal(t, "de-DE", lo.FromPtr(moved.Contact.Locale))

	asserted, err := m.Upsert(ctx, acme, contact.SourceTracker, contacts.UpsertInput{
		Email: new("guessed@example.com"), TimeZone: patch.Set("Asia/Tokyo"),
		GuessedTimeZone: new("America/New_York"),
	})
	require.NoError(t, err)
	assert.Equal(t, "Asia/Tokyo", lo.FromPtr(asserted.Contact.TimeZone), "a trait wins over the guess")
}

func TestAnInvalidGuessIsIgnored(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	res, err := m.Upsert(t.Context(), env.DB.Scoped(fixtures.AcmeID), contact.SourceTracker, contacts.UpsertInput{
		Email: new("bad.guess@example.com"), GuessedTimeZone: new("Mars/Olympus"), GuessedLocale: new("not a tag"),
	})
	require.NoError(t, err)
	assert.Nil(t, res.Contact.TimeZone)
	assert.Nil(t, res.Contact.Locale)
}

func TestNoCustomFieldTakesTheKeyOfACoreAttribute(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	// test writes: the refused Create is the operation under test
	_, err := m.Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), contact.SourceManual, contacts.CreateInput{
		Email: new("reserved@example.com"), CustomFields: map[string]any{"country": "DE"}})
	assert.ErrorIs(t, err, contacts.ErrReservedKey)
}

func TestAnUpsertOfTraitsDeclaresAnUnknownCustomFieldOnlyForServerContent(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	traits := map[string]any{"firstName": "Zed", "plan_tier": "gold"}

	browser, err := m.Upsert(ctx, acme, contact.SourceTracker, contacts.UpsertInput{Email: new("traits-browser@example.com"), Traits: traits})
	require.NoError(t, err)
	assert.Equal(t, "Zed", lo.FromPtr(browser.Contact.FirstName), "a core attribute is written whoever sends it")
	assert.NotContains(t, browser.Contact.CustomFields, "plan_tier", "a trait of an undefined Custom field is dropped")
	has, err := m.HasCustomField(ctx, acme, "plan_tier")
	require.NoError(t, err)
	assert.False(t, has, "and declares nothing")

	server, err := m.Upsert(ctx, acme, contact.SourceTracker, contacts.UpsertInput{Email: new("traits-server@example.com"), Traits: traits, ServerContent: true, Claimed: true})
	require.NoError(t, err)
	assert.Equal(t, "gold", server.Contact.CustomFields["plan_tier"], "server content declares it, claimed or not")
	has, err = m.HasCustomField(ctx, acme, "plan_tier")
	require.NoError(t, err)
	assert.True(t, has)

	again, err := m.Upsert(ctx, acme, contact.SourceTracker, contacts.UpsertInput{Email: new("traits-browser@example.com"), Traits: traits})
	require.NoError(t, err)
	assert.Equal(t, "gold", again.Contact.CustomFields["plan_tier"], "a defined Custom field is written by anyone")
}
