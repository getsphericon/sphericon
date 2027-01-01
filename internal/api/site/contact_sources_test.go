package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The profile reads both Sources, the Broadcast of one by its id.
func TestSiteContactsGetHoldsTheFirstAndTheLastSource(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}

	liam, err := mary.SiteContactsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ContactSourceKindPaidSocial, liam.FirstSource.Value.Kind)
	assert.Equal(t, "120210000000000001", liam.FirstSource.Value.CampaignID.Value)
	assert.Equal(t, "Spring courses", liam.FirstSource.Value.CampaignName.Value)
	assert.Equal(t, siteapi.ContactSourceKindMessage, liam.LastSource.Value.Kind)
	assert.Equal(t, eid(fixtures.BroadcastSentUntrackedID), liam.LastSource.Value.BroadcastID.Value)
}

// The file says unknown, and not direct, of a Contact with no Source.
func TestSiteContactCsvExportsDownloadHoldsTheSources(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	john := env.SiteWithToken(t, session)
	params := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session,
		Columns: []contactsexport.Column{contactsexport.ColumnEmail, contactsexport.ColumnFirstSource, contactsexport.ColumnLastSource},
	})

	file, err := john.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	rows := csvExportRows(t, file)
	liam, alice := byEmail(t, rows, fixtures.ContactLiamEmail), byEmail(t, rows, fixtures.ContactAliceEmail)
	assert.Equal(t, "paid_social", liam["firstSource.kind"])
	assert.Equal(t, "Spring courses", liam["firstSource.campaignName"])
	assert.Equal(t, "video-1", liam["firstSource.utmContent"])
	assert.Equal(t, "message", liam["lastSource.kind"])
	assert.Equal(t, testhelper.ID(fixtures.BroadcastSentUntrackedID), liam["lastSource.broadcastId"])
	assert.Equal(t, "unknown", alice["firstSource.kind"])
	assert.Empty(t, alice["lastSource.occurredAt"])
}

// The hosts are kept once each, normalized, in the order given.
func TestSiteWorkspacesSetExcludedReferrers(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesSetExcludedReferrersParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetExcludedReferrersInput{ExcludedReferrers: []siteapi.ListedHostname{" Pay.Example.COM. ", "bank.example", "pay.example.com"}}

	set, err := john.SiteWorkspacesSetExcludedReferrers(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []string{"pay.example.com", "bank.example"}, set.ExcludedReferrers)
}

func TestSiteWorkspacesGetExcludedReferrers(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AdstockOwnerEmail)
	params := siteapi.SiteWorkspacesGetExcludedReferrersParams{WorkspaceID: eid(fixtures.AdstockID)}

	set, err := owner.SiteWorkspacesGetExcludedReferrers(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"shop-payments.test"}, set.ExcludedReferrers)
}

// An excluded referrer is a domain name.
func TestSiteWorkspacesSetExcludedReferrersRefusesAnAddressOfAPage(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesSetExcludedReferrersParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetExcludedReferrersInput{ExcludedReferrers: []siteapi.ListedHostname{"https://pay.example.com/3ds"}}

	_, err := john.SiteWorkspacesSetExcludedReferrers(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteWorkspacesSetExcludedReferrersIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesSetExcludedReferrersParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetExcludedReferrersInput{ExcludedReferrers: []siteapi.ListedHostname{"bank.example"}}

	_, err := mary.SiteWorkspacesSetExcludedReferrers(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
