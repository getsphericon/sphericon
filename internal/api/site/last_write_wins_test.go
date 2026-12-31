package site_test

import (
	"strconv"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A frontend write names no revision (ADR 0205): a body that is the resource as a form read it
// carries the revision read (ADR 0206), and the server compares none of it, so the write goes over
// whatever revision the resource is at and the last write wins. The body of each test below carries a
// revision before the stored one, as a form read before somebody else's save, and its write goes through.

// asRead is a revision as a body that is the resource as read carries it.
func asRead[R ~int | ~int64](revision R) jx.Raw {
	return jx.Raw(strconv.FormatInt(int64(revision), 10))
}

// A Workspace setting, edited on the scope's own row (Scoped.EditWorkspaceAt).
func TestSiteWorkspacesUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID) - 1
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteUpdateWorkspaceInput{Name: "Acme", Timezone: siteapi.NewOptTimeZoneName("Asia/Tokyo"), Revision: asRead(read)}

	updated, err := john.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TimeZoneName("Asia/Tokyo"), updated.Workspace.Timezone)
}

// A setting of the Workspace, one of its singletons.
func TestSiteWorkspacesSetVerifiedAddressRuleOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.OptinOwnerOlgaEmail)
	read := env.WorkspaceRevision(t.Context(), t, fixtures.OptinID) - 1
	params := siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.OptinID)}
	form := &siteapi.SiteSetVerifiedAddressRuleInput{Revision: asRead(read), RequireVerifiedAddress: true}

	rule, err := olga.SiteWorkspacesSetVerifiedAddressRule(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, rule.RequireVerifiedAddress)
}

// An edit of a Custom field, one of an entity (EditAt).
func TestSiteCustomFieldsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	plan := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldAcmePlanID)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), CustomFieldID: eid(fixtures.CustomFieldAcmePlanID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Revision: asRead(plan.Revision - 1), Name: siteapi.NewOptName("Second")}

	updated, err := john.SiteCustomFieldsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second", updated.Name)
	assert.Equal(t, siteapi.Revision(plan.Revision+1), updated.Revision)
}

// An edit of a Webhook that turns it off too, which the endpoint's health machine moves.
func TestSiteWebhooksUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := env.WebhookRevision(t.Context(), t, fixtures.WebhookCodebasicsID) - 1
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.AcmeID), WebhookID: eid(fixtures.WebhookCodebasicsID)}
	form := &siteapi.SiteUpdateWebhookInput{
		Revision: asRead(read), URL: siteapi.NewOptString("https://hooks.example.com/second"), Enabled: siteapi.NewOptBool(false),
	}

	updated, err := john.SiteWebhooksUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "https://hooks.example.com/second", updated.URL)
	assert.True(t, updated.DisabledAt.Set, "the endpoint is off")
}

// An edit of an Integration, which asks the provider about the new settings.
func TestSiteIntegrationsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := env.IntegrationRevision(t.Context(), t, fixtures.IntegrationAcmeSesID) - 1
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), IntegrationID: eid(fixtures.IntegrationAcmeSesID)}
	form := &siteapi.SiteUpdateIntegrationInput{Revision: asRead(read), Name: siteapi.NewOptName("Second")}

	updated, err := john.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second", updated.Name)
}

// An edit of a Contact, written under the Contact's lock.
func TestSiteContactsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := env.ContactRevision(t.Context(), t, fixtures.ContactAliceID) - 1
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}
	form := fakeContactForm(gofakeit.New(1))
	form.City = "Second City"
	form.Revision = asRead(read)

	updated, err := john.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second City", updated.City)
}

// An edit of a draft Broadcast, conditioned on its being a draft.
func TestSiteEmailBroadcastsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID) - 1
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.Name = "Second"
	form.Revision = asRead(read)

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Second"), updated.Name)
}

// An edit of a Rule's draft, the move of a Versioned definition.
func TestSiteRulesUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := env.RuleRevision(t.Context(), t, fixtures.RuleTagClickedID) - 1
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID)}
	form := &siteapi.SiteUpdateRuleInput{
		Name:          "Second",
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_click", "rule_tap"),
		Condition:     testhelper.ConditionInput[siteapi.RuleConditionInput](t, vipCondition),
		Actions:       []siteapi.SiteRuleActionEdit{actionEdit(tagAction(siteapi.RuleActionTypeApplyTag, "clicker"))},
		Revision:      asRead(read),
	}

	updated, err := john.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Second"), updated.Name)
	events := testhelper.RuleTriggerActions(t, updated.Draft.Value.TriggerEvents)
	assert.Equal(t, []string{"rule_click", "rule_tap"}, events, "the edit is the draft")
}

// A Revert names no revision: it drops the draft the Rule has.
func TestSiteRulesRevertNeedsNoRevision(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteRulesRevertParams{WorkspaceID: eid(fixtures.AcmeID), RuleID: eid(fixtures.RuleTagClickedID)}

	reverted, err := john.SiteRulesRevert(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, reverted.Draft.Null)
}

// An edit of an Automation, a Versioned definition too.
func TestSiteAutomationsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := env.AutomationRevision(t.Context(), t, fixtures.AutomationWelcomeSeriesID) - 1
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}
	form := &siteapi.SiteUpdateAutomationInput{Revision: asRead(read), Name: siteapi.NewOptName("Second")}

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second", updated.Name)
}

// The first save of a Brand kit carries the revision of the defaults it read.
func TestSiteBrandKitSaveOnTheRevisionOfTheDefaultsSavesTheKit(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := brandKitInput()
	form.Revision = asRead(0)

	kit, err := art.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, kit.Saved)
}

// A save made on an old read writes over the kit saved since: Initech's is at its second revision.
func TestSiteBrandKitSaveOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.InitechID)}
	form := brandKitInput()
	form.AccentColor = "#222222"
	form.Revision = asRead(1)

	kit, err := olga.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "#222222", kit.AccentColor)
}
