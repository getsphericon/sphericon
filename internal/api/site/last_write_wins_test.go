package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A console write may name no revision (ADR 0205): it then writes over whatever revision the
// resource is at, and the last write wins. Each test below moves the stored revision past the one
// the console read with a write that names it, then writes without one: the second write goes
// through and is what the resource holds.

// A Workspace setting, edited on the scope's own row (Scoped.EditWorkspaceAt).
func TestSiteWorkspaceSettingWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: fixtures.AcmeID}
	read := acmeRevision(t, env)
	_, err := c.SiteWorkspacesSetTimezone(ctx, &siteapi.SiteWorkspaceTimezoneInput{
		Revision: siteapi.NewOptRevision(read), Timezone: "Europe/Berlin",
	}, params)
	require.NoError(t, err)

	_, err = c.SiteWorkspacesSetTimezone(ctx, &siteapi.SiteWorkspaceTimezoneInput{Timezone: "Asia/Tokyo"}, params)

	require.NoError(t, err)
	stored := env.DB.Workspace.GetX(ctx, fixtures.AcmeID)
	assert.Equal(t, "Asia/Tokyo", *stored.Timezone)
	assert.Equal(t, int64(read)+2, stored.Revision)
}

// A switch of confirmed opt-in, which compares the revision before it records any Confirmation.
func TestSiteConfirmedOptInWithoutARevisionSwitchesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := acmeRevision(t, env)
	_, err := setUpConfirmationEmail(t, env, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom})
	require.NoError(t, err)

	_, err = owner.SiteWorkspacesSetConfirmedOptIn(t.Context(), &siteapi.SiteSetConfirmedOptInInput{Enabled: true},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceId: fixtures.AcmeID})

	require.NoError(t, err)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.True(t, stored.RequireConfirmedOptIn)
	assert.Greater(t, stored.Revision, int64(read)+1)
}

// An edit of a Custom field, one of an entity (EditAt).
func TestSiteCustomFieldUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	field := fieldByKey(t, c, fixtures.AcmeID, "plan")
	first, err := updateField(c, fixtures.AcmeID, field.ID, &siteapi.SiteUpdateCustomFieldInput{
		Revision: siteapi.NewOptRevision(field.Revision), Name: siteapi.NewOptName("First"),
	})
	require.NoError(t, err)

	second, err := updateField(c, fixtures.AcmeID, field.ID, &siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("Second")})

	require.NoError(t, err)
	stored := env.DB.CustomField.GetX(t.Context(), int64(field.ID))
	assert.Equal(t, "Second", stored.Name)
	assert.Equal(t, first.Revision+1, second.Revision)
	assert.EqualValues(t, second.Revision, stored.Revision)
}

// An edit of a Webhook that turns it off too, which the endpoint's health machine moves after it
// compares the revision.
func TestSiteWebhookUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.WebhookCodebasicsID)}
	read, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{
		Revision: siteapi.NewOptRevision(read.Revision), URL: siteapi.NewOptString("https://hooks.example.com/first"),
	}, params)
	require.NoError(t, err)

	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{
		URL: siteapi.NewOptString("https://hooks.example.com/second"), Enabled: siteapi.NewOptBool(false),
	}, params)

	require.NoError(t, err)
	stored := env.DB.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)
	assert.Equal(t, "https://hooks.example.com/second", stored.URL)
	assert.NotNil(t, stored.DisabledAt, "the endpoint is off")
}

// An edit of an Integration, which compares the revision before it asks the provider anything.
func TestSiteIntegrationUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.IntegrationAcmeSesID)}
	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams(params))
	require.NoError(t, err)
	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Revision: siteapi.NewOptRevision(read.Revision), Name: siteapi.NewOptName("First"),
	}, params)
	require.NoError(t, err)

	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("Second")}, params)

	require.NoError(t, err)
	stored := env.DB.Integration.GetX(ctx, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, "Second", stored.Name)
}

// An edit of a Contact, which compares the revision under the Contact's lock.
func TestSiteContactUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteContactsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.ContactAliceID)}
	stale := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.Revision, in.City = siteapi.OptRevision{}, "Second City"
	})
	_, err := c.SiteContactsUpdate(ctx, testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.City = "First City"
	}), params)
	require.NoError(t, err)

	_, err = c.SiteContactsUpdate(ctx, stale, params)

	require.NoError(t, err)
	stored := env.DB.Contact.GetX(ctx, fixtures.ContactAliceID)
	assert.Equal(t, "Second City", *stored.City)
}

// An edit of a draft Broadcast, conditioned on its being a draft.
func TestSiteBroadcastUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastDraftID)}
	stale := testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateBroadcastInput) {
		in.Revision, in.Name = siteapi.OptRevision{}, "Second"
	})
	_, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateBroadcastInput) {
		in.Name = "First"
	}), params)
	require.NoError(t, err)

	_, err = c.SiteBroadcastsUpdate(ctx, stale, params)

	require.NoError(t, err)
	stored := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, "Second", stored.Name)
}

// An edit of a Rule's draft and its Revert, the moves of a Versioned definition.
func TestSiteRuleEditAndRevertWithoutARevisionWriteOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	params := siteapi.SiteRulesUpdateParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)}
	_, err := c.SiteRulesUpdate(ctx, &siteapi.SiteUpdateRuleInput{
		Revision: siteapi.NewOptRevision(siteapi.Revision(env.RuleRevision(ctx, t, id))), Name: siteapi.NewOptName("First"),
	}, params)
	require.NoError(t, err)

	_, edited := c.SiteRulesUpdate(ctx, &siteapi.SiteUpdateRuleInput{
		Name: siteapi.NewOptName("Second"), TriggerEvents: []string{"rule_click", "rule_tap"},
	}, params)
	drafted := env.DB.Rule.GetX(ctx, id)
	_, reverted := c.SiteRulesRevert(ctx, &siteapi.SiteRevisionInput{}, siteapi.SiteRulesRevertParams(params))

	require.NoError(t, edited)
	require.NoError(t, reverted)
	assert.Equal(t, "Second", drafted.Name)
	assert.NotNil(t, drafted.DraftVersionID, "the edit wrote a draft")
	stored := env.DB.Rule.GetX(ctx, id)
	assert.Nil(t, stored.DraftVersionID, "the Revert dropped it")
}

// An edit of an Automation, a Versioned definition too.
func TestSiteAutomationUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)}
	_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, id))), Name: siteapi.NewOptName("First"),
	}, params)
	require.NoError(t, err)

	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Second")}, params)

	require.NoError(t, err)
	stored := env.DB.Automation.GetX(ctx, id)
	assert.Equal(t, "Second", stored.Name)
}

// A save of the Brand kit: one that names no revision may be the first save, and a later one writes
// over the saved kit.
func TestSiteBrandKitSaveWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	ctx := t.Context()
	saveParams := siteapi.SiteBrandKitSaveParams{WorkspaceId: fixtures.VandelayID}
	first, second := brandKitInput(), brandKitInput()
	first.Revision, first.AccentColor = siteapi.OptRevision{}, "#111111"
	second.Revision, second.AccentColor = siteapi.OptRevision{}, "#222222"

	_, firstErr := c.SiteBrandKitSave(ctx, first, saveParams)
	_, secondErr := c.SiteBrandKitSave(ctx, second, saveParams)

	require.NoError(t, firstErr, "the first save names no revision")
	require.NoError(t, secondErr, "the next one writes over it")
	kit := getBrandKit(t, c, fixtures.VandelayID)
	assert.True(t, kit.Saved)
	assert.Equal(t, "#222222", kit.AccentColor)
}

// Publish names the revision its review approved (ADR 0132), on /site too: one that names none is
// refused by the contract, and nothing goes live.
func TestSiteRulePublishWithoutARevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, testhelper.DropField("revision"))
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	before := env.DB.Rule.GetX(ctx, id)

	_, err := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(before.Revision)},
		siteapi.SiteRulesPublishParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(id)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	after := env.DB.Rule.GetX(ctx, id)
	assert.Equal(t, before.Revision, after.Revision)
}
