package site_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/rule"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A frontend write names no revision (ADR 0205): a body that is the resource as a form read it
// carries the revision read (ADR 0206), and the server compares none of it, so the write goes over
// whatever revision the resource is at and the last write wins. Each test below moves the stored
// revision past the one read with a first write, then writes with the revision read: the second
// write goes through and is what the resource holds.

// asRead is a revision as a body that is the resource as read carries it.
func asRead[R ~int | ~int64](revision R) jx.Raw {
	return jx.Raw(strconv.FormatInt(int64(revision), 10))
}

// A Workspace setting, edited on the scope's own row (Scoped.EditWorkspaceAt).
func TestSiteWorkspaceSettingOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	read := acmeRevision(t, env)
	// test writes: this write moves the Workspace past the revision already read: the stale write that follows is the test
	_, err := testhelper.SetTimezone(t, c, acme, "Europe/Berlin")
	require.NoError(t, err)

	body := testhelper.WorkspaceAsRead(t, c, acme)
	body.Revision = asRead(read)
	body.Timezone = siteapi.NewOptTimeZoneName("Asia/Tokyo")
	_, err = c.SiteWorkspacesUpdate(ctx, &body, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: acme})

	require.NoError(t, err)
	stored := env.DB.Workspace.GetX(ctx, fixtures.AcmeID)
	assert.Equal(t, "Asia/Tokyo", *stored.Timezone)
	assert.Equal(t, int64(read)+2, stored.Revision)
}

// A setting of the Workspace, one of its singletons.
func TestSiteVerifiedAddressRuleOnAnOldRevisionSwitchesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := acmeRevision(t, env)
	_, err := setUpConfirmationEmail(t, owner, siteapi.SiteUpdateConfirmationEmailInput{FromEmail: verifiedFrom, Subject: siteapi.NewOptString("Please confirm")})
	require.NoError(t, err)

	_, err = owner.SiteWorkspacesSetVerifiedAddressRule(t.Context(), &siteapi.SiteSetVerifiedAddressRuleInput{Revision: asRead(read), RequireVerifiedAddress: false},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	require.NoError(t, err)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.False(t, stored.RequireVerifiedAddress)
	assert.Greater(t, stored.Revision, int64(read)+1)
}

// An edit of a Custom field, one of an entity (EditAt).
func TestSiteCustomFieldUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	field := fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "plan")
	first, err := updateField(c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), field.ID, &siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("First")})
	require.NoError(t, err)

	second, err := updateField(c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), field.ID, &siteapi.SiteUpdateCustomFieldInput{
		Revision: asRead(field.Revision), Name: siteapi.NewOptName("Second"),
	})

	require.NoError(t, err)
	stored := env.Unscoped.CustomField.GetX(t.Context(), testhelper.Key(field.ID))
	assert.Equal(t, "Second", stored.Name)
	assert.Equal(t, first.Revision+1, second.Revision)
	assert.EqualValues(t, second.Revision, stored.Revision)
}

// An edit of a Webhook that turns it off too, which the endpoint's health machine moves.
func TestSiteWebhookUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)}
	read, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams(params))
	require.NoError(t, err)
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString("https://hooks.example.com/first")}, params)
	require.NoError(t, err)

	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{
		Revision: asRead(read.Revision), URL: siteapi.NewOptString("https://hooks.example.com/second"), Enabled: siteapi.NewOptBool(false),
	}, params)

	require.NoError(t, err)
	stored := env.Unscoped.WebhookEndpoint.GetX(ctx, fixtures.WebhookCodebasicsID)
	assert.Equal(t, "https://hooks.example.com/second", stored.URL)
	assert.NotNil(t, stored.DisabledAt, "the endpoint is off")
}

// An edit of an Integration, which asks the provider about the new settings.
func TestSiteIntegrationUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: idStr(fixtures.IntegrationAcmeSesID)}
	read, err := c.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams(params))
	require.NoError(t, err)
	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Name: siteapi.NewOptName("First")}, params)
	require.NoError(t, err)

	_, err = c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Revision: asRead(read.Revision), Name: siteapi.NewOptName("Second")}, params)

	require.NoError(t, err)
	stored := env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeSesID)
	assert.Equal(t, "Second", stored.Name)
}

// An edit of a Contact, written under the Contact's lock: the form read before the first edit sends
// the Contact as it read it, its revision among it.
func TestSiteContactUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactAliceID)}
	stale := testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.City = "Second City"
	})
	_, err := c.SiteContactsUpdate(ctx, testhelper.SiteContactEdit(ctx, t, c, fixtures.AcmeID, fixtures.ContactAliceID, func(in *siteapi.SiteUpdateContactInput) {
		in.City = "First City"
	}), params)
	require.NoError(t, err)

	_, err = c.SiteContactsUpdate(ctx, stale, params)

	require.NoError(t, err)
	stored := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	assert.Equal(t, "Second City", *stored.City)
}

// An edit of a draft Broadcast, conditioned on its being a draft: the editor read before the first
// edit sends the Broadcast as it read it, its revision among it.
func TestSiteBroadcastUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)}
	stale := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Second"
	})
	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "First"
	}), params)
	require.NoError(t, err)

	_, err = c.SiteEmailBroadcastsUpdate(ctx, stale, params)

	require.NoError(t, err)
	stored := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, "Second", stored.Name)
}

// An edit of a Rule's draft, the move of a Versioned definition, on an old revision; then its
// Revert, which names no revision, drops the draft whatever was written since.
func TestSiteRuleEditOnAnOldRevisionWritesOverANewerOneAndRevertDropsTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](id)}
	read := env.RuleRevision(ctx, t, id)
	first := ruleEdit(t, c, testhelper.EID[siteapi.EntityID](id))
	second := first
	first.Name = "First"
	_, err := c.SiteRulesUpdate(ctx, &first, params)
	require.NoError(t, err)

	second.Revision, second.Name, second.TriggerEvents = asRead(read), "Second", testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_click", "rule_tap")
	_, edited := c.SiteRulesUpdate(ctx, &second, params)
	drafted := env.Unscoped.Rule.Query().Where(rule.ID(id)).WithLiveAndDraftVersions().OnlyX(ctx)
	_, reverted := c.SiteRulesRevert(ctx, siteapi.SiteRulesRevertParams(params))

	require.NoError(t, edited)
	require.NoError(t, reverted)
	assert.Equal(t, "Second", drafted.Name)
	assert.NotNil(t, drafted.DraftVersion(), "the edit wrote a draft")
	stored := env.Unscoped.Rule.Query().Where(rule.ID(id)).WithLiveAndDraftVersions().OnlyX(ctx)
	assert.Nil(t, stored.DraftVersion(), "the Revert dropped it")
}

// An edit of an Automation, a Versioned definition too.
func TestSiteAutomationUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.AutomationWelcomeSeriesID)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)}
	read := env.AutomationRevision(ctx, t, id)
	_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("First")}, params)
	require.NoError(t, err)

	_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Revision: asRead(read), Name: siteapi.NewOptName("Second")}, params)

	require.NoError(t, err)
	stored := env.Unscoped.Automation.GetX(ctx, id)
	assert.Equal(t, "Second", stored.Name)
}

// A save of the Brand kit: the first save may carry the revision of the defaults it read, and a
// later one made on that read writes over the saved kit.
func TestSiteBrandKitSaveOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	ctx := t.Context()
	saveParams := siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)}
	read := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	first, second := brandKitInput(), brandKitInput()
	first.Revision, first.AccentColor = asRead(read.Revision), "#111111"
	second.Revision, second.AccentColor = asRead(read.Revision), "#222222"

	_, firstErr := c.SiteBrandKitSave(ctx, first, saveParams)
	_, secondErr := c.SiteBrandKitSave(ctx, second, saveParams)

	require.NoError(t, firstErr, "the first save")
	require.NoError(t, secondErr, "the next one writes over it")
	kit := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	assert.True(t, kit.Saved)
	assert.Equal(t, "#222222", kit.AccentColor)
}

// Publish names the revision its review approved (ADR 0132), on /ui too: one that names none is
// refused by the contract, and nothing goes live.
func TestSiteRulePublishWithoutARevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.DropField("revision")))
	ctx := t.Context()
	id := int64(fixtures.RuleTagClickedID)
	before := env.Unscoped.Rule.GetX(ctx, id)

	_, err := c.SiteRulesPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(before.Revision)},
		siteapi.SiteRulesPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: testhelper.EID[siteapi.EntityID](id)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	after := env.Unscoped.Rule.GetX(ctx, id)
	assert.Equal(t, before.Revision, after.Revision)
}
