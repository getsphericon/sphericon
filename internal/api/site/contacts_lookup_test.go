package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func lookup(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID, address string) *siteapi.SiteContactHoldings {
	t.Helper()
	// test writes: the lookup is a POST that stores nothing: its answer is what every caller checks
	res, err := c.SitePrivacyLookupsCreate(t.Context(), &siteapi.SitePrivacyLookupInput{Address: address}, siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return inUTC(*res)
}

// inUTC is held with its times in UTC, the zone the expected times are written in: the decoded
// ones carry the zone the answer was read in.
func inUTC(held siteapi.SiteContactHoldings) *siteapi.SiteContactHoldings {
	utc := func(at siteapi.Timestamp) siteapi.Timestamp { return siteapi.Timestamp(time.Time(at).UTC()) }
	held.StandingOptOuts = lo.Map(held.StandingOptOuts, func(o siteapi.SiteHeldOptOut, _ int) siteapi.SiteHeldOptOut {
		o.OptedOutAt = utc(o.OptedOutAt)
		return o
	})
	held.ActiveSuppressions = lo.Map(held.ActiveSuppressions, func(s siteapi.SiteHeldSuppression, _ int) siteapi.SiteHeldSuppression {
		s.SuppressedAt = utc(s.SuppressedAt)
		return s
	})
	return &held
}

// heldOnEmail is the answer of an email address lookup that holds the counts, and no refusal
// stands for it.
func heldOnEmail(counts siteapi.SiteContactHoldings) siteapi.SiteContactHoldings {
	counts.AddressKind = siteapi.SiteHoldingsAddressKindEmailAddress
	counts.StandingOptOuts = []siteapi.SiteHeldOptOut{}
	counts.ActiveSuppressions = []siteapi.SiteHeldSuppression{}
	counts.TrackingRefusals = []siteapi.SiteHeldTrackingRefusal{}
	return counts
}

// A Contact's address answers with what the Workspace holds for it, as counts.
func TestSiteContactsLookupCountsWhatIsHeldForAContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactExportSubjectEmail}

	holdings, err := john.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, holdings.ContactHeld)
	assert.Equal(t, int32(3), holdings.Events)
	assert.Equal(t, int32(2), holdings.DeliveryRecords)
	assert.Equal(t, int32(1), holdings.CapturedMessages)
	assert.Equal(t, int32(1), holdings.Unsubscribes)
	assert.Equal(t, int32(1), holdings.Suppressions)
}

// An address with delivery records and no Contact is held by those records alone.
func TestSiteContactsLookupAddressWithoutContact(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.OutboundMessageStrangerDestination}

	holdings, err := olga.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, holdings.ContactHeld)
	assert.Equal(t, int32(1), holdings.DeliveryRecords)
	assert.Equal(t, int32(0), holdings.Events)
}

// Nothing held is a valid answer: zeros, not 404.
func TestSiteContactsLookupUnknownAddressIsZeros(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyLookupInput{Address: "nobody@nowhere.test"}

	holdings, err := john.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, heldOnEmail(siteapi.SiteContactHoldings{}), *holdings)
}

// Another Workspace's data is never matched.
func TestSiteContactsLookupNeverMatchesAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactGlobexEmail}

	holdings, err := john.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, heldOnEmail(siteapi.SiteContactHoldings{}), *holdings)
}

func TestSiteContactsLookupIsForAdminsToo(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.InitechAdminAdaEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactErasableEmail}

	holdings, err := ada.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, holdings.ContactHeld)
}

func TestSiteContactsLookupIsRefusedForMembers(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactExportSubjectEmail}

	_, err := mary.SitePrivacyLookupsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// A padded, mixed-case address is trimmed and lowercased, not refused by the
// generated format check (Privacy request, story 20).
func TestSiteContactsLookupAcceptsAPaddedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SitePrivacyLookupInput{Address: " Export.Subject@Example.com "}

	holdings, err := john.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, holdings.ContactHeld)
}
