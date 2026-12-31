package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Marketing email is armed only with a postal address for its footer (ADR 0156).

// setPostalAddress saves the Workspace's postal address as its member c does in the settings.
func setPostalAddress(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, address *siteapi.PostalAddressInput) (*siteapi.SiteWorkspaceUpdateResult, error) {
	t.Helper()
	ws, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	var input siteapi.OptNilPostalAddressInput
	if address == nil {
		input.SetToNull()
	} else {
		input.SetTo(*address)
	}
	// test writes: the postal address update is the operation under test: every caller asserts what it stores, clears or refuses
	return c.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{
		Name: siteapi.Name(ws.Name), PostalAddress: input,
	}, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: workspaceID})
}

// usedByIDs is the id of every row a 409 names as what holds the subject.
func usedByIDs(p siteapi.SiteError) []siteapi.EntityID {
	return lo.Map(p.UsedBy, func(u siteapi.SiteErrorUsedBy, _ int) siteapi.EntityID { return u.ID })
}

func TestSiteSchedulingAnEmailBroadcastNeedsAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.PostlessID), BroadcastID: idStr(fixtures.BroadcastPostlessDraftID)}
	at := testhelper.SiteMoment(time.Now().Add(time.Hour))

	_, refusedErr := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(fixtures.BroadcastPostlessDraftID))), Schedule: at}, params)
	_, err := setPostalAddress(t, c, testhelper.EID[siteapi.EntityID](fixtures.PostlessID), &siteapi.PostalAddressInput{Country: siteapi.NewOptString("DE"), Line1: siteapi.NewOptString("  Markt 1  "), Locality: siteapi.NewOptString("Berlin"), PostalCode: siteapi.NewOptString("10115")})
	require.NoError(t, err)
	_, err = stateConsent(t, c, fixtures.PostlessID) // a saas Instance also asks for the Consent statement (ADR 0268)
	require.NoError(t, err)
	scheduled, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(fixtures.BroadcastPostlessDraftID))), Schedule: at}, params)

	refused := testhelper.SiteRefusal(t, refusedErr, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodePostalAddressRequired, refused.Code.Value)
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	stored, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.PostlessID)})
	require.NoError(t, err)
	// The frontend reads every field of the layout, a blank one as '' (ADR 0206); /api leaves it out.
	storedJSON := testhelper.JSONOf(t, &stored.PostalAddress)
	assert.JSONEq(t, `{"country":"DE","line1":"Markt 1","line2":"","line3":"","sublocality":"","locality":"Berlin","region":"","postalCode":"10115"}`, storedJSON)
	external, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeContactsRead)).WorkspaceGet(t.Context())
	require.NoError(t, err)
	externalJSON := testhelper.JSONOf(t, &external.Response.PostalAddress)
	assert.JSONEq(t, `{"country":"DE","line1":"Markt 1","locality":"Berlin","postalCode":"10115"}`, externalJSON)
}

func TestSitePublishingAnEmailAutomationNeedsAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.PostlessOwnerEmail)

	_, err := c.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(t.Context(), t, int64(fixtures.AutomationPostlessWinBackID)))},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.PostlessID), AutomationID: idStr(fixtures.AutomationPostlessWinBackID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodePostalAddressRequired, refused.Code.Value)
}

// Acme's BroadcastScheduled is an email Broadcast still to send: clearing the address would send it
// without one, so the save is refused, names it, and the address stays.
func TestSiteClearingThePostalAddressIsRefusedWhileMarketingEmailIsArmed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	before, err := c.SiteWorkspacesGet(t.Context(), params)
	require.NoError(t, err)

	_, err = setPostalAddress(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), nil)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	named := usedByIDs(refused)
	assert.Contains(t, named, idStr(fixtures.BroadcastScheduledID))
	after, err := c.SiteWorkspacesGet(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, before.PostalAddress, after.PostalAddress)
}

// Globex has no email Broadcast to send and no active Automation: its address may be cleared.
func TestSiteThePostalAddressIsClearedWithNothingArmed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	saved, err := setPostalAddress(t, c, testhelper.EID[siteapi.EntityID](fixtures.GlobexID), nil)

	require.NoError(t, err)
	assert.True(t, saved.Workspace.PostalAddress.Null)
	read, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID)})
	require.NoError(t, err)
	assert.True(t, read.PostalAddress.Null)
}

// A Test send goes to the sender, not to recipients (ADR 0132): it needs no address.
func TestSiteTestSendGoesOutWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.PostlessBareOwnerEmail)

	_, err := c.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.PostlessBareOwnerEmail},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.PostlessBareID), BroadcastID: idStr(fixtures.BroadcastPostlessBareDraftID)})

	require.NoError(t, err)
	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, []string{fixtures.PostlessBareOwnerEmail}, recipients)
}

// A Test send through the Workspace's own Integration builds the marketing footer, and goes out
// without the address all the same.
func TestSiteTestSendThroughTheWorkspacesIntegrationGoesOutWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.PostlessOwnerEmail)

	_, err := c.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: "anyone@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.PostlessID), BroadcastID: idStr(fixtures.BroadcastPostlessDraftID)})

	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, []string{"anyone@example.com"}, recipients, "through the Workspace's Integration")
}

func savePostalAddressJSON(t *testing.T, c *siteapi.Client, address string) (*siteapi.SiteWorkspaceUpdateResult, error) {
	t.Helper()
	var in siteapi.PostalAddressInput
	require.NoError(t, in.UnmarshalJSON([]byte(address)))
	return setPostalAddress(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), &in)
}

func TestSitePostalAddressRefusalsNameTheField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for _, tt := range []struct{ name, address, refused string }{
		{"DE requires first line", `{"country":"DE","locality":"Berlin","postalCode":"10115"}`, "postalAddress.line1"},
		{"US requires a listed region", `{"country":"US","line1":"PO Box 123","locality":"Austin","region":"XX","postalCode":"78701"}`, "postalAddress.region"},
		{"IS requires first line", `{"country":"IS","locality":"Reykjavik"}`, "postalAddress.line1"},
		{"HK has no postal code", `{"country":"HK","line1":"1 Main","postalCode":"12345"}`, "postalAddress.postalCode"},
		{"unknown country", `{"country":"ZZ","line1":"1 Main"}`, "postalAddress.country"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := savePostalAddressJSON(t, c, tt.address)
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields), tt.refused)
		})
	}
}

func TestSitePostalAddressFollowsItsCountry(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// The frontend reads every field of the layout back, a blank one as '' (ADR 0206).
	for _, tt := range []struct{ name, address, saved string }{
		{
			"matching GB postal code",
			`{"country":"GB","line1":"10 High Street","locality":"London","postalCode":"SW1A 1AA"}`,
			`{"country":"GB","line1":"10 High Street","line2":"","line3":"","sublocality":"","locality":"London","region":"","postalCode":"SW1A 1AA"}`,
		},
		{
			"US accepts a PO box",
			`{"country":"US","line1":"PO Box 123","locality":"Austin","region":"TX","postalCode":"78701"}`,
			`{"country":"US","line1":"PO Box 123","line2":"","line3":"","sublocality":"","locality":"Austin","region":"TX","postalCode":"78701"}`,
		},
		{
			"AO uses the default layout",
			`{"country":"AO","line1":"Rua 1","locality":"Luanda"}`,
			`{"country":"AO","line1":"Rua 1","line2":"","line3":"","sublocality":"","locality":"Luanda","region":"","postalCode":""}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			saved, err := savePostalAddressJSON(t, c, tt.address)
			require.NoError(t, err)
			savedJSON := testhelper.JSONOf(t, &saved.Workspace.PostalAddress)
			assert.JSONEq(t, tt.saved, savedJSON)
			assert.Empty(t, saved.Warnings)
		})
	}
}

// A change to the accepted region codes must not disarm a Workspace that already saved its address.
func TestSiteSchedulesWithAStoredRegionTheFormatWouldNowRefuse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OddregionOwnerEmail)
	renamed, err := c.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{Name: "Oddregion Renamed"}, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.OddregionID)})
	require.NoError(t, err)
	assert.Equal(t, "XX", renamed.Workspace.PostalAddress.Value.Region)
	scheduled, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(fixtures.BroadcastOddregionDraftID))), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.OddregionID), BroadcastID: idStr(fixtures.BroadcastOddregionDraftID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
}

func TestSiteSavesAnOffPatternPostalCodeAndSchedulesMarketingEmail(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const address = `{"country":"GB","line1":"10 High Street","locality":"London","postalCode":"12345"}`
	saved, err := savePostalAddressJSON(t, c, address)
	require.NoError(t, err)
	assert.NotEmpty(t, saved.Warnings["postalAddress.postalCode"])
	read, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	readJSON := testhelper.JSONOf(t, &read.PostalAddress)
	assert.JSONEq(t, `{"country":"GB","line1":"10 High Street","line2":"","line3":"","sublocality":"","locality":"London","region":"","postalCode":"12345"}`, readJSON)
	scheduled, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(fixtures.BroadcastDraftID))),
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
}
