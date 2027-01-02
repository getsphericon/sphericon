package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The postal address a Workspace saves, by its country's layout, and what may be armed without one
// (ADR 0156).

// storedPostalAddress is the Workspace's Postal address as stored: country, the lines, sublocality,
// locality, region and postal code, a blank one empty.
func storedPostalAddress(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	w, err := env.Unscoped.Workspace.Get(t.Context(), workspaceID)
	require.NoError(t, err)
	return lo.Map([]*string{
		w.PostalCountry, w.PostalLine1, w.PostalLine2, w.PostalLine3, w.PostalSublocality, w.PostalLocality, w.PostalRegion, w.PostalPostalCode,
	}, func(part *string, _ int) string { return lo.FromPtr(part) })
}

// marketStreet is the Postal address Acme and Marlow have in the fixtures, as storedPostalAddress gives it.
var marketStreet = []string{"US", "100 Market Street", "", "", "", "Springfield", "IL", "62701"}

// fakeAddressForm is a form of a Workspace's settings with the Postal address.
func fakeAddressForm(address siteapi.PostalAddressInput) *siteapi.SiteUpdateWorkspaceInput {
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.PostalAddress = siteapi.NewOptNilPostalAddressInput(address)
	return form
}

func inAnHour(revision siteapi.Revision) *siteapi.SiteScheduleBroadcastInput {
	return &siteapi.SiteScheduleBroadcastInput{Revision: revision, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}
}

// Marketing email is armed only with a postal address for its footer.
func TestSiteSchedulingAnEmailBroadcastNeedsAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.PostlessID), BroadcastID: eid(fixtures.BroadcastPostlessDraftID)}
	form := inAnHour(1)

	_, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.NewOptSiteErrorCode(siteapi.SiteErrorCodePostalAddressRequired), refused.Code)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
	queued := env.JobRowsOf(t, broadcasts.SendArgs{}.Kind())
	assert.Empty(t, queued)
}

// Send arms the Broadcast at once, so it is refused the same way.
func TestSiteSendingAnEmailBroadcastNeedsAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.PostlessID), BroadcastID: eid(fixtures.BroadcastPostlessDraftID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := owner.SiteBroadcastsSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.NewOptSiteErrorCode(siteapi.SiteErrorCodePostalAddressRequired), refused.Code)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastPostlessDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	queued := env.JobRowsOf(t, broadcasts.SendArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestSitePublishingAnEmailAutomationNeedsAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.PostlessID), AutomationID: eid(fixtures.AutomationPostlessWinBackID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := owner.SiteAutomationsPublish(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.NewOptSiteErrorCode(siteapi.SiteErrorCodePostalAddressRequired), refused.Code)
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationPostlessWinBackID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

// Marlow's email Broadcast still to send and its active Automation would go out without the address: the
// save is refused, names both, and changes nothing.
func TestSiteClearingThePostalAddressIsRefusedWhileMarketingEmailIsArmed(t *testing.T) {
	env := testhelper.Setup(t)
	maxim := env.SiteActor(t, fixtures.MarlowOwnerMaxEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.MarlowID)}
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.PostalAddress.SetToNull()

	_, err := maxim.SiteWorkspacesUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, []siteapi.SiteErrorUsedBy{
		{Kind: siteapi.SiteErrorUsedByKindBroadcast, ID: eid(fixtures.BroadcastMarlowScheduledID), Name: fixtures.BroadcastMarlowScheduledName},
		{Kind: siteapi.SiteErrorUsedByKindAutomation, ID: eid(fixtures.AutomationMarlowWelcomeID), Name: fixtures.AutomationMarlowWelcomeName},
	}, refused.UsedBy)
	address := storedPostalAddress(t, env, fixtures.MarlowID)
	assert.Equal(t, marketStreet, address)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.MarlowID)
	assert.Equal(t, fixtures.MarlowName, stored.Name)
}

// Globex has no email Broadcast to send and no active Automation: its address may be cleared.
func TestSiteThePostalAddressIsClearedWithNothingArmed(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.PostalAddress.SetToNull()

	saved, err := jane.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, saved.Workspace.PostalAddress.Null)
	address := storedPostalAddress(t, env, fixtures.GlobexID)
	assert.Equal(t, []string{"", "", "", "", "", "", "", ""}, address)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.GlobexID)
	assert.Equal(t, string(form.Name), stored.Name)
}

// A Test send goes to the sender, not to recipients (ADR 0132): it needs no address.
func TestSiteTestSendGoesOutWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessBareOwnerEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.PostlessBareID), BroadcastID: eid(fixtures.BroadcastPostlessBareDraftID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.PostlessBareOwnerEmail}

	_, err := owner.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, []string{fixtures.PostlessBareOwnerEmail}, recipients)
}

// A Test send through the Workspace's own Integration builds the marketing footer, and goes out
// without the address all the same.
func TestSiteTestSendThroughTheWorkspacesIntegrationGoesOutWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.PostlessID), BroadcastID: eid(fixtures.BroadcastPostlessDraftID)}
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "anyone@example.com"}

	_, err := owner.SiteEmailBroadcastsTestSend(t.Context(), form, params)

	require.NoError(t, err)
	sent := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, []string{"anyone@example.com"}, recipients, "through the Workspace's Integration")
}

// A refused address names its field, and saves neither itself nor the name beside it.
func TestSitePostalAddressRefusalsNameTheField(t *testing.T) {
	for name, tc := range map[string]struct {
		address siteapi.PostalAddressInput
		refused string
	}{
		"DE requires the first line": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("DE"), Locality: siteapi.NewOptString("Berlin"), PostalCode: siteapi.NewOptString("10115"),
		}, "postalAddress.line1"},
		"US requires a listed region": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("US"), Line1: siteapi.NewOptString("PO Box 123"), Locality: siteapi.NewOptString("Austin"),
			Region: siteapi.NewOptString("XX"), PostalCode: siteapi.NewOptString("78701"),
		}, "postalAddress.region"},
		"US requires the postal code": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("US"), Line1: siteapi.NewOptString("PO Box 123"), Locality: siteapi.NewOptString("Austin"),
			Region: siteapi.NewOptString("TX"), PostalCode: siteapi.NewOptString(""),
		}, "postalAddress.postalCode"},
		"IS requires the first line": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("IS"), Locality: siteapi.NewOptString("Reykjavik"),
		}, "postalAddress.line1"},
		"HK has no postal code": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("HK"), Line1: siteapi.NewOptString("1 Main"), PostalCode: siteapi.NewOptString("12345"),
		}, "postalAddress.postalCode"},
		"an unknown country": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("ZZ"), Line1: siteapi.NewOptString("1 Main"),
		}, "postalAddress.country"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeAddressForm(tc.address)

			_, err := john.SiteWorkspacesUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, lo.Keys(refused.Fields), tc.refused)
			address := storedPostalAddress(t, env, fixtures.AcmeID)
			assert.Equal(t, marketStreet, address)
			stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
			assert.Equal(t, fixtures.AcmeName, stored.Name)
		})
	}
}

// A saved address holds the fields of its country's layout, without the spaces around what was typed. The
// frontend reads every field of it back, a blank one as an empty string (ADR 0206).
func TestSitePostalAddressFollowsItsCountry(t *testing.T) {
	for name, tc := range map[string]struct {
		address siteapi.PostalAddressInput
		saved   siteapi.SitePostalAddress
		stored  []string
	}{
		"a DE address typed with spaces": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("DE"), Line1: siteapi.NewOptString("  Markt 1  "), Locality: siteapi.NewOptString("Berlin"), PostalCode: siteapi.NewOptString("10115"),
		}, siteapi.SitePostalAddress{Country: "DE", Line1: "Markt 1", Locality: "Berlin", PostalCode: "10115"}, []string{"DE", "Markt 1", "", "", "", "Berlin", "", "10115"}},
		"a GB postal code of its pattern": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("GB"), Line1: siteapi.NewOptString("10 High Street"), Locality: siteapi.NewOptString("London"), PostalCode: siteapi.NewOptString("SW1A 1AA"),
		}, siteapi.SitePostalAddress{Country: "GB", Line1: "10 High Street", Locality: "London", PostalCode: "SW1A 1AA"}, []string{"GB", "10 High Street", "", "", "", "London", "", "SW1A 1AA"}},
		"a PO box in the US": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("US"), Line1: siteapi.NewOptString("PO Box 123"), Locality: siteapi.NewOptString("Austin"),
			Region: siteapi.NewOptString("TX"), PostalCode: siteapi.NewOptString("78701"),
		}, siteapi.SitePostalAddress{Country: "US", Line1: "PO Box 123", Locality: "Austin", Region: "TX", PostalCode: "78701"}, []string{"US", "PO Box 123", "", "", "", "Austin", "TX", "78701"}},
		"AO by the default layout": {siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("AO"), Line1: siteapi.NewOptString("Rua 1"), Locality: siteapi.NewOptString("Luanda"),
		}, siteapi.SitePostalAddress{Country: "AO", Line1: "Rua 1", Locality: "Luanda"}, []string{"AO", "Rua 1", "", "", "", "Luanda", "", ""}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeAddressForm(tc.address)

			saved, err := john.SiteWorkspacesUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewNilSitePostalAddress(tc.saved), saved.Workspace.PostalAddress)
			assert.Empty(t, saved.Warnings)
			stored := storedPostalAddress(t, env, fixtures.AcmeID)
			assert.Equal(t, tc.stored, stored)
			workspace := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
			assert.Equal(t, string(form.Name), workspace.Name)
		})
	}
}

// A postal code off its country's pattern is saved with a warning: the pattern may be wrong, not the address.
func TestSiteSavesAnOffPatternPostalCodeWithAWarning(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeAddressForm(siteapi.PostalAddressInput{
		Country: siteapi.NewOptString("GB"), Line1: siteapi.NewOptString("10 High Street"), Locality: siteapi.NewOptString("London"), PostalCode: siteapi.NewOptString("12345"),
	})

	saved, err := john.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []string{"postalAddress.postalCode"}, lo.Keys(saved.Warnings))
	assert.Equal(t, "12345", saved.Workspace.PostalAddress.Value.PostalCode)
	address := storedPostalAddress(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"GB", "10 High Street", "", "", "", "London", "", "12345"}, address)
}

// Larkspur stores such an address. /ui reads every field of the layout, /api leaves a blank one out.
func TestSiteWorkspaceReadsEveryFieldOfItsPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LarkspurOwnerLenaEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.LarkspurID)}

	workspace, err := lena.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	address := siteapi.SitePostalAddress{Country: "GB", Line1: "10 High Street", Locality: "London", PostalCode: "12345"}
	assert.Equal(t, siteapi.NewNilSitePostalAddress(address), workspace.PostalAddress)
}

func TestExternalWorkspaceLeavesTheBlankFieldsOfItsPostalAddressOut(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LarkspurID, apitokens.ScopeContactsRead))

	workspace, err := server.WorkspaceGet(t.Context())

	require.NoError(t, err)
	address := externalapi.PostalAddress{
		Country: "GB", Line1: "10 High Street", Locality: externalapi.NewOptString("London"), PostalCode: externalapi.NewOptString("12345"),
	}
	assert.Equal(t, externalapi.NewNilPostalAddress(address), workspace.Response.PostalAddress)
}

func TestSiteSchedulesMarketingEmailWithAnOffPatternPostalCode(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LarkspurOwnerLenaEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.LarkspurID), BroadcastID: eid(fixtures.BroadcastLarkspurDraftID)}
	form := inAnHour(1)

	scheduled, err := lena.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastLarkspurDraftID)
	assert.Equal(t, sendstate.Scheduled, stored.SendState)
	assert.NotNil(t, stored.ScheduledAt)
}

// A change to the accepted region codes must not disarm a Workspace that already saved its address:
// Oddregion stores a region its country's format would refuse now.
func TestSiteRenamesAWorkspaceWithAStoredRegionTheFormatWouldNowRefuse(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OddregionOwnerEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.OddregionID)}
	form := &siteapi.SiteUpdateWorkspaceInput{Name: "Oddregion Renamed"}

	renamed, err := owner.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Oddregion Renamed", renamed.Workspace.Name)
	assert.Equal(t, "XX", renamed.Workspace.PostalAddress.Value.Region)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.OddregionID)
	assert.Equal(t, "Oddregion Renamed", stored.Name)
	assert.Equal(t, new("XX"), stored.PostalRegion, "the address the form left out is kept")
}

func TestSiteSchedulesWithAStoredRegionTheFormatWouldNowRefuse(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OddregionOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.OddregionID), BroadcastID: eid(fixtures.BroadcastOddregionDraftID)}
	form := inAnHour(1)

	scheduled, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastOddregionDraftID)
	assert.Equal(t, sendstate.Scheduled, stored.SendState)
	assert.NotNil(t, stored.ScheduledAt)
}
