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
// whatever revision the resource is at and the last write wins. The rows of the Workspace Reread are at their
// second revision, and each body below carries the first, as a form read before somebody else's save.

// asRead is a revision as a body that is the resource as read carries it.
func asRead[R ~int | ~int64](revision R) jx.Raw {
	return jx.Raw(strconv.FormatInt(int64(revision), 10))
}

// A Workspace setting, edited on the scope's own row (Scoped.EditWorkspaceAt).
func TestSiteWorkspacesUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.RereadID)}
	form := &siteapi.SiteUpdateWorkspaceInput{Name: fixtures.RereadName, Timezone: siteapi.NewOptTimeZoneName("Asia/Tokyo"), Revision: asRead(1)}

	updated, err := rita.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TimeZoneName("Asia/Tokyo"), updated.Workspace.Timezone)
}

// A setting of the Workspace, one of its singletons.
func TestSiteWorkspacesSetVerifiedAddressRuleOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: eid(fixtures.RereadID)}
	form := &siteapi.SiteSetVerifiedAddressRuleInput{Revision: asRead(1), RequireVerifiedAddress: true}

	rule, err := rita.SiteWorkspacesSetVerifiedAddressRule(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, rule.RequireVerifiedAddress)
}

// An edit of a Custom field, one of an entity (EditAt).
func TestSiteCustomFieldsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.RereadID), CustomFieldID: eid(fixtures.CustomFieldRereadID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Revision: asRead(1), Name: siteapi.NewOptName("Second")}

	updated, err := rita.SiteCustomFieldsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second", updated.Name)
	assert.Equal(t, siteapi.Revision(3), updated.Revision)
}

// An edit of a Webhook that turns it off too, which the endpoint's health machine moves.
func TestSiteWebhooksUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteWebhooksUpdateParams{WorkspaceID: eid(fixtures.RereadID), WebhookID: eid(fixtures.WebhookRereadID)}
	form := &siteapi.SiteUpdateWebhookInput{
		Revision: asRead(1), URL: siteapi.NewOptString("https://hooks.example.com/second"), Enabled: siteapi.NewOptBool(false),
	}

	updated, err := rita.SiteWebhooksUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "https://hooks.example.com/second", updated.URL)
	assert.True(t, updated.DisabledAt.Set, "the endpoint is off")
}

// An edit of an Integration, which asks the provider about the new settings.
func TestSiteIntegrationsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.RereadID), IntegrationID: eid(fixtures.IntegrationRereadID)}
	form := &siteapi.SiteUpdateIntegrationInput{Revision: asRead(1), Name: siteapi.NewOptName("Second")}

	updated, err := rita.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second", updated.Name)
}

// An edit of a Contact, written under the Contact's lock.
func TestSiteContactsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.RereadID), ContactID: eid(fixtures.ContactRereadID)}
	form := fakeContactForm(gofakeit.New(1))
	form.City = "Second City"
	form.Revision = asRead(1)

	updated, err := rita.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second City", updated.City)
}

// An edit of a draft Broadcast, conditioned on its being a draft.
func TestSiteEmailBroadcastsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.RereadID), BroadcastID: eid(fixtures.BroadcastRereadID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.Name = "Second"
	form.SegmentID = siteapi.NilEntityID{Null: true}
	form.IntegrationID = siteapi.NilEntityID{Null: true}
	form.FromEmail = "hello@reread.test"
	form.Revision = asRead(1)

	updated, err := rita.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Second"), updated.Name)
}

// An edit of a Rule's draft, the move of a Versioned definition.
func TestSiteRulesUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RereadID), RuleID: eid(fixtures.RuleRereadID)}
	form := &siteapi.SiteUpdateRuleInput{
		Name:          "Second",
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "rule_click", "rule_tap"),
		Condition:     testhelper.ConditionInput[siteapi.RuleConditionInput](t, vipCondition),
		Actions:       []siteapi.SiteRuleActionEdit{actionEdit(tagAction(siteapi.RuleActionTypeApplyTag, "clicker"))},
		Revision:      asRead(1),
	}

	updated, err := rita.SiteRulesUpdate(t.Context(), form, params)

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
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.RereadID), AutomationID: eid(fixtures.AutomationRereadID)}
	form := &siteapi.SiteUpdateAutomationInput{Revision: asRead(1), Name: siteapi.NewOptName("Second")}

	updated, err := rita.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Second", updated.Name)
}

// The first save of a Brand kit carries the revision of the defaults it read, the first.
func TestSiteBrandKitSaveOnTheRevisionOfTheDefaultsSavesTheKit(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.VandelayID)}
	form := brandKitInput()
	form.Revision = asRead(1)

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
