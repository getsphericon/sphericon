package site_test

import (
	"encoding/json"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Content and audience entities emit entries with a diff, a name snapshot and the User.
func TestSiteContentChangesAreAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteTemplatesCreate(ctx,
		&siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: "Audited template", Subject: siteapi.NewOptString("Hi")},
		siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	tmplID := created.ID

	_, err = c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("Hello")},
		siteapi.SiteTemplatesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: tmplID})
	require.NoError(t, err)
	err = c.SiteTemplatesDelete(ctx, siteapi.SiteTemplatesDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: tmplID})
	require.NoError(t, err)

	_, err = c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{Name: "Audited segment", Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`)},
		siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	byAction := map[auditaction.Action]*events.AuditEntry{}
	for _, e := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		byAction[e.Action] = e
	}
	require.Contains(t, byAction, auditaction.Action("template.create"))
	assert.Equal(t, "Audited template", byAction["template.create"].TargetName)
	assert.Equal(t, events.ActorUser, byAction["template.create"].Actor.Kind)
	require.Contains(t, byAction, auditaction.Action("template.update"))
	assert.Equal(t, map[string]any{"subject": map[string]any{"from": "Hi", "to": "Hello"}}, byAction["template.update"].Diff)
	require.Contains(t, byAction, auditaction.Action("template.delete"))
	require.Contains(t, byAction, auditaction.Action("segment.create"))
	assert.Equal(t, "Audited segment", byAction["segment.create"].TargetName)
}

// A Contact entry holds the id and the names of changed fields, never a value.
func TestSiteContactChangesCarryNamesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	const email, first, secret = "leak.check@example.org", "Leakyname", "custom-secret-value"
	created, err := c.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString(email), FirstName: siteapi.NewOptString(first)}, siteapi.SiteContactsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	id := created.ID

	body := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(id), func(in *siteapi.SiteUpdateContactInput) {
		in.LastName = "Lastleak"
	})
	_, err = c.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: id})
	require.NoError(t, err)
	// The site API writes no custom fields (ADR 0203): the external API does.
	// test writes: the external API's custom-field update is the change whose audit entry carries names only
	_, err = env.ExternalAnchor(t).ContactsUpdate(ctx, &externalapi.UpdateContactInput{

		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"` + secret + `"`)}),
	}, externalapi.ContactsUpdateParams{ContactID: externalapi.EntityID(id), IfMatch: testhelper.ETag(env.ContactRevision(ctx, t, testhelper.Key(id)))})
	require.NoError(t, err)
	err = c.SiteContactsDelete(ctx, siteapi.SiteContactsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: id})
	require.NoError(t, err)

	contactEntries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.TargetType == "contact"
	})
	contactActions := auditActions(contactEntries)
	require.Equal(t, []auditaction.Action{"contact.create", "contact.update", "contact.update", "contact.delete"}, contactActions)
	assert.Equal(t, "changed", contactEntries[0].Diff["email"])
	assert.Equal(t, "changed", contactEntries[0].Diff["first_name"])
	assert.Equal(t, map[string]any{"last_name": "changed"}, contactEntries[1].Diff)
	assert.Equal(t, map[string]any{"custom_fields": "changed"}, contactEntries[2].Diff)

	for _, e := range contactEntries {
		assert.Equal(t, string(id), e.TargetID)
		assert.Empty(t, e.TargetName)
		raw, err := json.Marshal(e)
		require.NoError(t, err)
		for _, leak := range []string{email, first, "Lastleak", secret, "example.org"} {
			assert.NotContains(t, string(raw), leak)
		}
		for _, v := range e.Diff {
			assert.Equal(t, "changed", v, "a Contact diff names fields and carries no value")
		}
	}
}
