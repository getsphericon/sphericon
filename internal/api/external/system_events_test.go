package external_test

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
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
		_, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "vip"}, externalapi.TagsApplyParams{ContactID: bob})
		require.NoError(t, err)
	}
	remove := func() {
		t.Helper()
		err := c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: bob, TagID: tagIDNamed(ctx, t, c, "vip")})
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
	update := func(fields externalapi.JSONObject) {
		t.Helper()
		_, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{
			CustomFields: externalapi.NewOptNilJSONObject(fields),
		}, externalapi.ContactsUpdateParams{ContactID: bob, IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(bob)))})
		require.NoError(t, err)
	}

	update(externalapi.JSONObject{"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`4`)})
	update(externalapi.JSONObject{"plan": jx.Raw(`"pro"`), "seats": jx.Raw(`4.0`)})
	update(externalapi.JSONObject{"seats": jx.Raw(`5`)})
	changes := env.FieldChanges(t)

	assert.ElementsMatch(t, []map[string]any{
		{"key": "plan", "value": "pro"},
		{"key": "seats", "value": json.Number("4")},
		{"key": "plan", "value": nil},
		{"key": "seats", "value": json.Number("5")},
	}, changes)
}

func TestContactProfileEventsShowSourceAndChangedFields(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase)
	ctx := t.Context()
	created, err := c.ContactsCreate(ctx, &externalapi.CreateContactInput{
		Email:        externalapi.NewOptNilEmailAddress("profile-events@example.com"),
		FirstName:    externalapi.NewOptNilContactName("Taylor"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"pro"`)}),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	id := testhelper.Key(created.Response.ID)
	update := func(in *externalapi.UpdateContactInput) {
		t.Helper()
		_, err := c.ContactsUpdate(ctx, in, externalapi.ContactsUpdateParams{
			ContactID: created.Response.ID,
			IfMatch:   testhelper.ETag(env.ContactRevision(ctx, t, id)),
		})
		require.NoError(t, err)
	}
	change := &externalapi.UpdateContactInput{
		FirstName:    externalapi.NewOptNilContactName("Jordan"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"team"`)}),
	}
	update(change)
	update(change)
	update(&externalapi.UpdateContactInput{Email: externalapi.NewOptNilEmailAddress("profile-new-address@example.com")})
	update(&externalapi.UpdateContactInput{FirstName: externalapi.OptNilContactName{Set: true, Null: true}})

	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	page, err := owner.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		ContactID:   siteapi.NewOptEntityID(siteapi.EntityID(created.Response.ID)),
	})
	require.NoError(t, err)
	history := lo.Map(page.Items, func(item siteapi.SiteEventResource, _ int) map[string]any {
		t.Helper()
		system, ok := item.System.Get()
		require.True(t, ok, item.Action)
		raw, err := system.MarshalJSON()
		require.NoError(t, err)
		var fact map[string]any
		require.NoError(t, json.Unmarshal(raw, &fact))
		return fact
	})
	assert.ElementsMatch(t, []map[string]any{
		{"action": systemevent.ContactCreated, "channel": nil, "properties": map[string]any{"createdVia": "api"}},
		{"action": systemevent.ContactFieldChanged, "channel": nil, "properties": map[string]any{"fieldKind": "custom", "customFieldKey": "plan", "operation": "set", "newValue": "pro"}},
		{"action": systemevent.ContactFieldChanged, "channel": nil, "properties": map[string]any{"fieldKind": "core", "coreField": "firstName", "operation": "set", "newValue": "Jordan"}},
		{"action": systemevent.ContactFieldChanged, "channel": nil, "properties": map[string]any{"fieldKind": "custom", "customFieldKey": "plan", "operation": "set", "newValue": "team"}},
		{"action": systemevent.ContactFieldChanged, "channel": nil, "properties": map[string]any{"fieldKind": "core", "coreField": "firstName", "operation": "cleared"}},
	}, history)

	require.NoError(t, c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactID: created.Response.ID}))
	activity, err := owner.SiteEventsList(ctx, siteapi.SiteEventsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		Action:      siteapi.NewOptString(systemevent.ContactFieldChanged),
		PageSize:    siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	remaining := lo.Map(activity.Items, func(item siteapi.SiteEventResource, _ int) siteapi.EntityID { return item.ID })
	for _, item := range lo.Filter(page.Items, func(item siteapi.SiteEventResource, _ int) bool {
		return item.Action == systemevent.ContactFieldChanged
	}) {
		assert.NotContains(t, remaining, item.ID)
	}
}

// An import brings earlier state: it records no Custom field change (#897), only the Contacts it
// creates.
func TestBatchImportRecordsNoFieldChanges(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)

	_, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{
			Email:        externalapi.NewOptNilEmailAddress("imported@example.org"),
			CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"pro"`)}),
		},
		{
			Email:        externalapi.NewOptNilEmailAddress(fixtures.ContactBobEmail),
			CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"team"`)}),
		},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	changes := env.FieldChanges(t)
	created := env.QueuedMessages(t, systemevent.ContactCreated)
	createdEmails := lo.Map(created, func(m testhelper.QueuedMessage, _ int) any { return m.Data["email"] })

	assert.Empty(t, changes)
	assert.Equal(t, []any{"imported@example.org"}, createdEmails, "the import still records the Contact it creates")
}
