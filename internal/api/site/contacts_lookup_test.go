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
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got := lookup(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.ContactExportSubjectEmail)
	assert.True(t, got.ContactHeld)
	assert.Equal(t, int32(3), got.Events)
	assert.Equal(t, int32(2), got.DeliveryRecords)
	assert.Equal(t, int32(1), got.Unsubscribes)
	assert.Equal(t, int32(1), got.Suppressions)
}

// The address is lowercased, like the External API does.
func TestSiteContactsLookupNormalizesTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got := lookup(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "Export.Subject@Example.com")
	assert.True(t, got.ContactHeld)
}

// An address with delivery records and no Contact is held by those records alone.
func TestSiteContactsLookupAddressWithoutContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	got := lookup(t, c, testhelper.EID[siteapi.EntityID](fixtures.InitechID), fixtures.OutboundMessageStrangerDestination)
	assert.False(t, got.ContactHeld)
	assert.Equal(t, int32(1), got.DeliveryRecords)
	assert.Equal(t, int32(0), got.Events)
}

// Nothing held is a valid answer: zeros, not 404.
func TestSiteContactsLookupUnknownAddressIsZeros(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got := lookup(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "nobody@nowhere.test")
	assert.Equal(t, heldOnEmail(siteapi.SiteContactHoldings{}), *got)
}

// Another Workspace's data is never matched.
func TestSiteContactsLookupNeverMatchesAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got := lookup(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.ContactGlobexEmail)
	assert.Equal(t, heldOnEmail(siteapi.SiteContactHoldings{}), *got)
}

// An admin may look up; a plain member is refused.
func TestSiteContactsLookupIsOwnerAndAdminOnly(t *testing.T) {
	env := testhelper.Setup(t)

	admin := env.SiteActor(t, fixtures.InitechAdminAdaEmail)
	lookup(t, admin, testhelper.EID[siteapi.EntityID](fixtures.InitechID), fixtures.ContactErasableEmail)

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err := member.SitePrivacyLookupsCreate(t.Context(), &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactExportSubjectEmail}, siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// An invalid address is rejected before any lookup.
func TestSiteContactsLookupRejectsAnInvalidAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SitePrivacyLookupsCreate(t.Context(), &siteapi.SitePrivacyLookupInput{Address: "not an address"}, siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// A padded, mixed-case address is trimmed and lowercased, not refused by the
// generated format check (Privacy request, story 20).
func TestSiteContactsLookupAcceptsAPaddedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	got := lookup(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), " Export.Subject@Example.com ")
	assert.True(t, got.ContactHeld)
}
