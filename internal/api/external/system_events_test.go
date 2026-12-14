package external_test

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The System events a Contact's Tags record (#897): one only when the Tag set changed.
// Fixtures: Bob has no Tags.
func TestTagChangesRecordSystemEvents(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	ctx := t.Context()
	bob := entityIDString(fixtures.ContactBobID)
	vip := map[string]any{"contactId": fixtures.ContactBobID, "tag": "vip"}
	apply := func() {
		t.Helper()
		_, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "vip"}, externalapi.TagsApplyParams{ContactId: bob})
		require.NoError(t, err)
	}
	remove := func() {
		t.Helper()
		err := c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: bob, TagId: tagIDNamed(ctx, t, c, "vip")})
		require.NoError(t, err)
	}

	envelopeIDs := func(queued []testhelper.QueuedMessage) []string {
		return lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.ID })
	}

	apply()
	// Applying a Tag the Contact lacks records contact.tagged.
	tagged := env.QueuedOne(t, systemevent.ContactTagged, vip)
	apply()
	taggedAgain := env.QueuedMatching(t, systemevent.ContactTagged, vip)
	assert.Equal(t, []string{tagged.Envelope.ID}, envelopeIDs(taggedAgain), "applying it again records nothing")
	remove()
	// Removing it records contact.untagged.
	untagged := env.QueuedOne(t, systemevent.ContactUntagged, vip)
	remove()
	untaggedAgain := env.QueuedMatching(t, systemevent.ContactUntagged, vip)
	assert.Equal(t, []string{untagged.Envelope.ID}, envelopeIDs(untaggedAgain), "removing a Tag the Contact lacks records nothing")
}

// A Contact's update replaces its Custom fields: a field it drops is cleared, one it changes is
// set, one it repeats (a number written another way included) records nothing.
func TestContactUpdateRecordsFieldChanges(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	ctx := t.Context()
	bob := entityIDString(fixtures.ContactBobID)
	update := func(fields externalapi.JsonObject) {
		t.Helper()
		_, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{
			CustomFields: externalapi.NewOptNilJsonObject(fields),
		}, externalapi.ContactsUpdateParams{ID: bob, IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(bob)))})
		require.NoError(t, err)
	}

	update(externalapi.JsonObject{"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`4`)})
	update(externalapi.JsonObject{"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`4.0`)})
	update(externalapi.JsonObject{"seats": jx.Raw(`5`)})
	changes := env.FieldChanges(t)

	assert.ElementsMatch(t, []map[string]any{
		{"key": "plan", "value": "pro"},
		{"key": "seats", "value": json.Number("4")},
		{"key": "plan", "value": nil},
		{"key": "seats", "value": json.Number("5")},
	}, changes)
}

// An import brings earlier state: it records no Custom field change (#897), only the Contacts it
// creates.
func TestBatchImportRecordsNoFieldChanges(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{
			Email:        externalapi.NewOptNilEmailAddress("imported@example.org"),
			CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{"plan": jx.Raw(`"pro"`)}),
		},
		{
			Email:        externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
			CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{"plan": jx.Raw(`"team"`)}),
		},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	changes := env.FieldChanges(t)
	created := env.QueuedMessages(t, systemevent.ContactCreated)
	createdEmails := lo.Map(created, func(m testhelper.QueuedMessage, _ int) any { return m.Data["email"] })

	assert.Empty(t, changes)
	assert.Equal(t, []any{"imported@example.org"}, createdEmails, "the import still records the Contact it creates")
}
