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

// The profile reads both Sources, the Broadcast of one by its id.
func TestAContactShowsItsFirstAndLastSource(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactLiamID),
	})

	require.NoError(t, err)
	assert.Equal(t, siteapi.ContactSourceKindPaidSocial, got.FirstSource.Value.Kind)
	assert.Equal(t, "120210000000000001", got.FirstSource.Value.CampaignID.Value)
	assert.Equal(t, "Spring courses", got.FirstSource.Value.CampaignName.Value)
	assert.Equal(t, siteapi.ContactSourceKindMessage, got.LastSource.Value.Kind)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentUntrackedID), got.LastSource.Value.BroadcastID.Value)
}

// The file says unknown, and not direct, of a Contact with no Source.
func TestContactCsvExportHasTheSources(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteWithToken(t, env.SiteToken(t, fixtures.OwnerJohnEmail, nil))

	token := csvExportLink(t, owner, siteapi.SiteContactCsvExportInput{
		Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail, siteapi.ContactCsvColumnFirstSource, siteapi.ContactCsvColumnLastSource},
	})
	res, err := followCSVExport(t, owner, token)
	require.NoError(t, err)
	rows := csvExportRows(t, res)

	liam, alice := byEmail(t, rows, fixtures.ContactLiamEmail), byEmail(t, rows, fixtures.ContactAliceEmail)
	assert.Equal(t, "paid_social", liam["firstSource.kind"])
	assert.Equal(t, "Spring courses", liam["firstSource.campaignName"])
	assert.Equal(t, "video-1", liam["firstSource.utmContent"])
	assert.Equal(t, "message", liam["lastSource.kind"])
	assert.Equal(t, testhelper.ID(fixtures.BroadcastSentUntrackedID), liam["lastSource.broadcastId"])
	assert.Equal(t, "unknown", alice["firstSource.kind"])
	assert.Empty(t, alice["lastSource.occurredAt"])
}

func setExcludedReferrers(t *testing.T, c *siteapi.Client, hosts ...string) (*siteapi.SiteExcludedReferrersResource, error) {
	t.Helper()
	// test writes: the list is the operation under test: every caller asserts what it sets or refuses
	return c.SiteWorkspacesSetExcludedReferrers(t.Context(), &siteapi.SiteSetExcludedReferrersInput{
		ExcludedReferrers: lo.Map(hosts, func(h string, _ int) siteapi.ListedHostname { return siteapi.ListedHostname(h) }),
	}, siteapi.SiteWorkspacesSetExcludedReferrersParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}

func TestAnOwnerListsTheReferrersThatAreNeverASource(t *testing.T) {
	env := testhelper.Setup(t)

	set, err := setExcludedReferrers(t, env.SiteActor(t, fixtures.OwnerJohnEmail), " Pay.Example.COM. ", "bank.example", "pay.example.com")

	require.NoError(t, err)
	assert.Equal(t, []string{"pay.example.com", "bank.example"}, set.ExcludedReferrers)
	read, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteWorkspacesGetExcludedReferrers(t.Context(),
		siteapi.SiteWorkspacesGetExcludedReferrersParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"pay.example.com", "bank.example"}, read.ExcludedReferrers)
}

func TestAnExcludedReferrerIsADomainName(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := setExcludedReferrers(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "https://pay.example.com/3ds")

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestAMemberCannotSetTheExcludedReferrers(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := setExcludedReferrers(t, env.SiteActor(t, fixtures.MemberMaryEmail), "bank.example")

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}
