package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A /site update takes the resource as read (ADR 0206): the console sends what it read with its
// edit, and the members it does not edit (the id, the revision, the timestamps, what the server
// derives) are taken and ignored. Each test reads a resource, sends that read back through the
// wire with one field changed (testhelper.Resend), and finds that field alone changed.

func TestSiteContactUpdateTakesTheContactAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactAliceID)}
	read, err := c.SiteContactsGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateContactInput](t, read)
	body.FirstName = "Renamed"

	updated, err := c.SiteContactsUpdate(ctx, &body, siteapi.SiteContactsUpdateParams(get))
	require.NoError(t, err)

	want := *read
	want.FirstName, want.Revision, want.UpdatedAt = "Renamed", updated.Revision, updated.UpdatedAt
	assert.Equal(t, want, *updated)
	assert.Equal(t, read.Revision+1, updated.Revision)
}

// A member the resource does not have is still refused, by its path, and nothing is written.
func TestSiteContactUpdateRefusesAMemberTheContactDoesNotHave(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["nickname"] = "Al"
	})))
	ctx := t.Context()
	get := siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactAliceID)}
	read, err := c.SiteContactsGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateContactInput](t, read)
	body.FirstName = "Renamed"

	_, err = edited.SiteContactsUpdate(ctx, &body, siteapi.SiteContactsUpdateParams(get))
	after, getErr := c.SiteContactsGet(ctx, get)

	require.NoError(t, getErr)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, unknownProperty, map[string]string(refused.Fields)["nickname"])
	assert.Equal(t, *read, *after, "a refused update writes nothing")
}

func TestSiteWebhookUpdateTakesTheWebhookAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteWebhooksGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)}
	read, err := c.SiteWebhooksGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateWebhookInput](t, read)
	body.URL = siteapi.NewOptString("https://hooks.example.com/as-read")

	_, err = c.SiteWebhooksUpdate(ctx, &body, siteapi.SiteWebhooksUpdateParams(get))
	require.NoError(t, err)
	after, err := c.SiteWebhooksGet(ctx, get)
	require.NoError(t, err)

	want := *read
	want.URL, want.Revision, want.UpdatedAt = "https://hooks.example.com/as-read", after.Revision, after.UpdatedAt
	assert.Equal(t, want, *after)
}

func TestSiteRuleUpdateTakesTheRuleAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteRulesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), RuleID: idStr(fixtures.RuleTagClickedID)}
	read, err := c.SiteRulesGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateRuleInput](t, read)
	body.Name = "Renamed"

	_, err = c.SiteRulesUpdate(ctx, &body, siteapi.SiteRulesUpdateParams(get))
	require.NoError(t, err)
	after, err := c.SiteRulesGet(ctx, get)
	require.NoError(t, err)

	want := *read
	want.Name, want.Revision, want.UpdatedAt = "Renamed", after.Revision, after.UpdatedAt
	assert.Equal(t, want, *after)
}

func TestSiteAutomationUpdateTakesTheAutomationAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteAutomationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: idStr(fixtures.AutomationWelcomeSeriesID)}
	read, err := c.SiteAutomationsGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateAutomationInput](t, read)
	body.Name = siteapi.NewOptName("Renamed")

	_, err = c.SiteAutomationsUpdate(ctx, &body, siteapi.SiteAutomationsUpdateParams(get))
	require.NoError(t, err)
	after, err := c.SiteAutomationsGet(ctx, get)
	require.NoError(t, err)

	want := *read
	want.Name, want.Revision, want.UpdatedAt = "Renamed", after.Revision, after.UpdatedAt
	assert.Equal(t, want, *after)
}

func TestSiteSegmentUpdateTakesTheSegmentAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteSegmentsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentAllContactsAcmeID)}
	read, err := c.SiteSegmentsGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateSegmentInput](t, read)
	body.Name = siteapi.NewOptName("Renamed")

	_, err = c.SiteSegmentsUpdate(ctx, &body, siteapi.SiteSegmentsUpdateParams(get))
	require.NoError(t, err)
	after, err := c.SiteSegmentsGet(ctx, get)
	require.NoError(t, err)

	// The rename makes its actor an author of the segment (ADR 0132).
	want := *read
	want.Name, want.Revision, want.UpdatedAt, want.Authors = "Renamed", after.Revision, after.UpdatedAt, after.Authors
	assert.Equal(t, want, *after)
}

func TestSiteCustomFieldUpdateTakesTheFieldAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read := fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "plan")
	body := testhelper.Resend[siteapi.SiteUpdateCustomFieldInput](t, &read)
	body.Name = siteapi.NewOptName("Renamed")

	updated, err := updateField(c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), read.ID, &body)
	require.NoError(t, err)

	want := read
	want.Name, want.Revision, want.UpdatedAt = "Renamed", updated.Revision, updated.UpdatedAt
	assert.Equal(t, want, *updated)
}

func TestSiteIntegrationUpdateTakesTheIntegrationAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteIntegrationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: idStr(fixtures.IntegrationAcmeSmtpLoginID)}
	read, err := c.SiteIntegrationsGet(ctx, get)
	require.NoError(t, err)
	stored, err := env.Cipher.Decrypt(env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeSmtpLoginID).ConfigEncrypted)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateIntegrationInput](t, read)
	body.Name = siteapi.NewOptName("Renamed")

	_, err = c.SiteIntegrationsUpdate(ctx, &body, siteapi.SiteIntegrationsUpdateParams(get))
	require.NoError(t, err)
	after, err := c.SiteIntegrationsGet(ctx, get)
	require.NoError(t, err)

	want := *read
	want.Name, want.Revision, want.UpdatedAt = "Renamed", after.Revision, after.UpdatedAt
	assert.Equal(t, want, *after)
	kept, err := env.Cipher.Decrypt(env.Unscoped.Integration.GetX(ctx, fixtures.IntegrationAcmeSmtpLoginID).ConfigEncrypted)
	require.NoError(t, err)
	assert.JSONEq(t, string(stored), string(kept), "the redacted secret the read shows keeps the stored one")
}

func TestSiteConnectionUpdateTakesTheConnectionAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteConnectionsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: idStr(fixtures.ConnectionAcmeSesID)}
	read, err := c.SiteConnectionsGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateConnectionInput](t, read)
	body.Name = "Renamed"

	_, err = c.SiteConnectionsUpdate(ctx, &body, siteapi.SiteConnectionsUpdateParams(get))
	require.NoError(t, err)
	after, err := c.SiteConnectionsGet(ctx, get)
	require.NoError(t, err)

	want := *read
	want.Name, want.Revision, want.SettingsVersion = "Renamed", after.Revision, after.SettingsVersion
	assert.Equal(t, want, *after)
}

// The draft's document is saved again and rendered as the fixture's body was, so the body reads
// back unchanged.
func TestSiteEmailBroadcastUpdateTakesTheBroadcastAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)}
	read, err := c.SiteEmailBroadcastsGet(ctx, get)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateEmailBroadcastInput](t, read)
	body.Name = "Renamed"

	_, err = c.SiteEmailBroadcastsUpdate(ctx, &body, siteapi.SiteEmailBroadcastsUpdateParams(get))
	require.NoError(t, err)
	after, err := c.SiteEmailBroadcastsGet(ctx, get)
	require.NoError(t, err)

	want := *read
	want.Name, want.Revision, want.UpdatedAt = "Renamed", after.Revision, after.UpdatedAt
	assert.Equal(t, want, *after)
}

func TestSiteWorkspaceUpdateTakesTheWorkspaceAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	read, err := c.SiteWorkspacesGet(ctx, siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateWorkspaceInput](t, read)
	body.Name = "Renamed"

	_, err = c.SiteWorkspacesUpdate(ctx, &body, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	after, err := c.SiteWorkspacesGet(ctx, siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	want := *read
	want.Name, want.Revision = "Renamed", after.Revision
	assert.Equal(t, want, *after)
}

// The address a rename sends back as read is kept and not checked again, though its country's
// layout refuses it now (an address saved without the postal code its layout now requires): the
// fixture Workspace PostalGap holds one.
func TestSiteWorkspaceRenameKeepsTheAddressAsReadUnchecked(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.PostalGapOwnerPatEmail)
	ctx := t.Context()
	read, err := c.SiteWorkspacesGet(ctx, siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.PostalGapID)})
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateWorkspaceInput](t, read)
	body.Name = "Renamed"

	saved, err := c.SiteWorkspacesUpdate(ctx, &body, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.PostalGapID)})

	require.NoError(t, err)
	assert.Equal(t, "Renamed", saved.Workspace.Name)
	assert.Equal(t, read.PostalAddress, saved.Workspace.PostalAddress)
}

// A changed address is checked against its country's layout.
func TestSiteWorkspaceUpdateChecksAnAddressThatChanged(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	read, err := c.SiteWorkspacesGet(ctx, siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateWorkspaceInput](t, read)
	address, ok := body.PostalAddress.Get()
	require.True(t, ok, "a fixture Workspace has an address")
	address.PostalCode = siteapi.NewOptString("")
	body.PostalAddress = siteapi.NewOptNilPostalAddressInput(address)

	_, err = c.SiteWorkspacesUpdate(ctx, &body, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "postalAddress.postalCode")
}

func TestSiteConfirmationEmailUpdateTakesTheEmailAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesGetConfirmedOptInParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	read, err := c.SiteWorkspacesGetConfirmedOptIn(ctx, params)
	require.NoError(t, err)
	email := testhelper.Resend[siteapi.SiteUpdateConfirmationEmailInput](t, &read.ConfirmationEmail)
	email.FromEmail = testhelper.AcmeConfirmationFrom
	body := siteapi.SiteSetConfirmedOptInInput{Enabled: read.Enabled, ConfirmationEmail: siteapi.NewOptSiteUpdateConfirmationEmailInput(email)}

	updated, err := c.SiteWorkspacesSetConfirmedOptIn(ctx, &body, siteapi.SiteWorkspacesSetConfirmedOptInParams(params))
	require.NoError(t, err)

	// The name, the subject and the intro read blank stay blank: each goes out as its default.
	want := read.ConfirmationEmail
	want.FromEmail = testhelper.AcmeConfirmationFrom
	assert.Equal(t, want, updated.ConfirmationEmail)
}

func TestSiteRevenueSettingsUpdateTakesTheSettingsAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesGetRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	read, err := c.SiteWorkspacesGetRevenueSettings(ctx, params)
	require.NoError(t, err)
	require.True(t, read.ReportingCurrency.Null, "no Reporting currency chosen yet")
	body := testhelper.Resend[siteapi.SiteUpdateRevenueSettingsInput](t, read)
	body.AttributionWindowDays = siteapi.NewOptAttributionWindowDays(14)

	updated, err := c.SiteWorkspacesUpdateRevenueSettings(ctx, &body, siteapi.SiteWorkspacesUpdateRevenueSettingsParams(params))
	require.NoError(t, err)

	// The currency read as null stays unchosen.
	want := *read
	want.AttributionWindowDays, want.Revision = 14, updated.Revision
	assert.Equal(t, want, *updated)
}

// A null Reporting currency keeps the one chosen: it is how a read before the choice gives it.
func TestSiteRevenueSettingsUpdateKeepsAChosenCurrencyOnANull(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	_, err := c.SiteWorkspacesUpdateRevenueSettings(ctx, &siteapi.SiteUpdateRevenueSettingsInput{
		ReportingCurrency: siteapi.NewOptNilCurrencyCode("EUR"),
	}, params)
	require.NoError(t, err)

	var unchosen siteapi.OptNilCurrencyCode
	unchosen.SetToNull()
	updated, err := c.SiteWorkspacesUpdateRevenueSettings(ctx, &siteapi.SiteUpdateRevenueSettingsInput{
		ReportingCurrency: unchosen,
	}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilCurrencyCode("EUR"), updated.ReportingCurrency)
}

func TestSiteControlGroupUpdateTakesTheControlGroupAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesGetControlGroupParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	read, err := c.SiteWorkspacesGetControlGroup(ctx, params)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateControlGroupInput](t, read)
	body.Enabled = siteapi.NewOptBool(true)

	updated, err := c.SiteWorkspacesUpdateControlGroup(ctx, &body, siteapi.SiteWorkspacesUpdateControlGroupParams(params))
	require.NoError(t, err)

	// The group turns on with the share it read, and its period starts.
	want := *read
	want.Enabled, want.Revision, want.StartedAt = true, updated.Revision, updated.StartedAt
	assert.Equal(t, want, *updated)
}

func TestSiteSendingRulesReplaceTakesTheRulesAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteWorkspacesGetSendingRulesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	read, err := c.SiteWorkspacesGetSendingRules(ctx, params)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteReplaceSendingRulesInput](t, read)
	body.SendingWindows = body.SendingWindows[1:]

	updated, err := c.SiteWorkspacesReplaceSendingRules(ctx, &body, siteapi.SiteWorkspacesReplaceSendingRulesParams(params))
	require.NoError(t, err)

	// A window left out is lifted, not given its Channel's default: it reads as the SMS window open
	// all day, which is the one the Workspace had.
	want := *read
	want.Revision = updated.Revision
	assert.Equal(t, want, *updated)
}

func TestSiteBrandKitSaveTakesTheBrandKitAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	read := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	body := testhelper.Resend[siteapi.SiteSaveBrandKitInput](t, read)
	body.AccentColor = "#123456"

	saved, err := c.SiteBrandKitSave(ctx, &body, siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)

	want := *read
	want.AccentColor, want.Revision, want.UpdatedAt = "#123456", saved.Revision, saved.UpdatedAt
	assert.Equal(t, want, *saved)
}

// A Template written in the editor goes back with its document and the body built from it: the
// body beside the document is not read, so the read sent back keeps both, and an edit of the
// document builds a new body.
func TestSiteTemplateUpdateTakesATemplateWrittenInTheEditorAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Authored", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("First")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	get := siteapi.SiteTemplatesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: created.ID}
	read, err := c.SiteTemplatesGet(ctx, get)
	require.NoError(t, err)

	body := testhelper.Resend[siteapi.SiteUpdateTemplateInput](t, read)
	unchanged, err := c.SiteTemplatesUpdate(ctx, &body, siteapi.SiteTemplatesUpdateParams(get))
	require.NoError(t, err)
	assert.Equal(t, read.Body, unchanged.Body)
	readDoc, keptDoc := testhelper.JSONOfEach(t, read.Doc), testhelper.JSONOfEach(t, unchanged.Doc)
	assert.JSONEq(t, readDoc, keptDoc)

	body.Doc = testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Second"))
	updated, err := c.SiteTemplatesUpdate(ctx, &body, siteapi.SiteTemplatesUpdateParams(get))
	require.NoError(t, err)
	assert.Contains(t, updated.Body, "Second")
	assert.NotContains(t, updated.Body, "First")
	assert.Equal(t, read.Name, updated.Name)
	assert.Equal(t, read.Subject, updated.Subject)
}

// A Template with nothing written yet reads a null document, which its update takes: the null
// keeps it empty, and the edit of the subject is saved.
func TestSiteTemplateUpdateTakesATemplateWithNoDocumentAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Unwritten", Subject: siteapi.NewOptString("Hi"),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	get := siteapi.SiteTemplatesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: created.ID}
	read, err := c.SiteTemplatesGet(ctx, get)
	require.NoError(t, err)
	require.Nil(t, read.Doc)
	body := testhelper.Resend[siteapi.SiteUpdateTemplateInput](t, read)
	body.Subject = siteapi.NewOptString("Hello")

	updated, err := c.SiteTemplatesUpdate(ctx, &body, siteapi.SiteTemplatesUpdateParams(get))
	require.NoError(t, err)

	assert.Empty(t, updated.Body)
	assert.Nil(t, updated.Doc)
	assert.Equal(t, "Unwritten", updated.Name)
	assert.Equal(t, "Hello", updated.Subject)
}

func TestSiteMembershipUpdateTakesTheMembershipAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	read := membershipByID(t, c, idStr(fixtures.AcmeMemberMembershipID))
	body := testhelper.Resend[siteapi.SiteUpdateMembershipInput](t, &read)
	body.Role = siteapi.SiteMembershipRoleAdmin

	updated, err := c.SiteMembershipsUpdate(ctx, &body,
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), MembershipID: read.ID})
	require.NoError(t, err)

	want := read
	want.Role = siteapi.SiteMembershipRoleAdmin
	assert.Equal(t, want, *updated)
}

func TestSiteTokenUpdateTakesTheTokenAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	read := tokenByID(t, c, testhelper.EID[siteapi.EntityID](fixtures.ProductionTokenID))
	body := testhelper.Resend[siteapi.SiteUpdateTokenInput](t, &read)
	body.Name = "Renamed"

	updated, err := c.SiteTokensUpdate(ctx, &body,
		siteapi.SiteTokensUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TokenID: testhelper.EID[siteapi.EntityID](fixtures.ProductionTokenID)})
	require.NoError(t, err)

	want := read
	want.Name = "Renamed"
	assert.Equal(t, want, *updated)
}

func TestSiteMeUpdateTakesTheUserAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	read, err := c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteUpdateMeInput](t, read)
	body.Name = siteapi.NewOptUserName("Maria")

	updated, err := c.SiteUserUpdateMe(ctx, &body)
	require.NoError(t, err)

	want := *read
	want.Name = "Maria"
	assert.Equal(t, want, updated.Response)
}

func TestSiteDomainJoinSetTakesTheSettingAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteDomainJoinGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	read, err := c.SiteDomainJoinGet(ctx, params)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteSetDomainJoinInput](t, read)
	body.Enabled = !read.Enabled

	updated, err := c.SiteDomainJoinSet(ctx, &body, siteapi.SiteDomainJoinSetParams(params))
	require.NoError(t, err)

	want := *read
	want.Enabled, want.Revision = !read.Enabled, updated.Revision
	assert.Equal(t, want, *updated)
}

func TestSiteAuditRetentionSetTakesTheRetentionAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteAuditGetRetentionParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	read, err := c.SiteAuditGetRetention(ctx, params)
	require.NoError(t, err)
	body := testhelper.Resend[siteapi.SiteAuditRetentionInput](t, read)
	body.RetentionDays = siteapi.NewNilRetentionDays(400)

	updated, err := c.SiteAuditSetRetention(ctx, &body, siteapi.SiteAuditSetRetentionParams(params))
	require.NoError(t, err)

	want := *read
	want.RetentionDays, want.Revision = siteapi.NewNilRetentionDays(400), updated.Revision
	assert.Equal(t, want, *updated)
}

// membershipByID is the Membership of Acme with the id, as its list reads it.
func membershipByID(t *testing.T, c *siteapi.Client, id siteapi.EntityID) siteapi.SiteMembershipResource {
	t.Helper()
	members, err := c.SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	member, found := lo.Find(members, func(m siteapi.SiteMembershipResource) bool { return m.ID == id })
	require.True(t, found)
	return member
}

// tokenByID is the API token of Acme with the id, as its list reads it.
func tokenByID(t *testing.T, c *siteapi.Client, id siteapi.EntityID) siteapi.SiteAPITokenResource {
	t.Helper()
	tokens, err := c.SiteTokensList(t.Context(), siteapi.SiteTokensListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	token, found := lo.Find(tokens, func(m siteapi.SiteAPITokenResource) bool { return m.ID == id })
	require.True(t, found)
	return token
}
