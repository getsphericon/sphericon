package site_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// enters is a visit of the Contact that started that long ago, by an address with the campaign, and the Sources found
// after it.
func (d *feedDriver) enters(contactID int64, ago time.Duration, campaign map[string]any) {
	d.t.Helper()
	// test writes: the visit that changes the Sources is the subject
	require.NoError(d.t, d.env.Bus.Publish(d.t.Context(), &contactevents.VisitStarted{
		WorkspaceID: fixtures.InitechID, ContactID: contactID, OccurredAt: time.Now().Add(-ago),
		Properties: lo.Assign(map[string]any{"url": "https://initech.test/"}, campaign),
	}))
	d.findSources()
}

func (d *feedDriver) findSources() {
	d.t.Helper()
	d.env.PerformEnqueuedJobs(d.t, contactsources.FindArgs{})
}

// sourceKinds are the kinds of the first and the last Source in the person's row, nil for one that is not known.
func (d *feedDriver) sourceKinds(contactID int64) []any {
	person := d.contacts()[contactID]
	return []any{person["first_source_kind"], person["last_source_kind"]}
}

// shownContact is the Contact as its page has it.
func (d *feedDriver) shownContact(contactID int64) *siteapi.SiteContactResource {
	d.t.Helper()
	person, err := d.owner.SiteContactsGet(d.t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceID: d.initech, ContactID: testhelper.EID[siteapi.EntityID](contactID),
	})
	require.NoError(d.t, err)
	return person
}

func byAnAd() map[string]any {
	return map[string]any{"utm_source": "google", "utm_medium": "cpc", "utm_id": "120", "utm_campaign": "Spring", "utm_term": "{keyword}"}
}

func TestSiteWarehouseFeedFollowsTheSourcesOfAContact(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	unknown := d.sourceKinds(fixtures.ContactBystanderID)
	require.Equal(t, []any{nil, nil}, unknown)

	d.enters(fixtures.ContactBystanderID, 2*time.Hour, nil)
	d.nextLoad()
	direct := d.sourceKinds(fixtures.ContactBystanderID)
	assert.Equal(t, []any{"direct", "direct"}, direct, "which is not unknown")

	d.enters(fixtures.ContactBystanderID, time.Hour, byAnAd())
	d.nextLoad()

	person := d.contacts()[fixtures.ContactBystanderID]
	source := lo.PickByKeys(person, []string{
		"first_source_kind", "last_source_kind", "last_source_campaign_id", "last_source_campaign_name",
		"last_source_utm_source", "last_source_utm_medium", "last_source_utm_term",
	})
	assert.Equal(t, map[string]any{
		"first_source_kind": "direct", "last_source_kind": "paid_search", "last_source_campaign_id": "120",
		"last_source_campaign_name": "Spring", "last_source_utm_source": "google", "last_source_utm_medium": "cpc",
		"last_source_utm_term": nil,
	}, source)
}

// A Contact is sent again for its Sources, and nobody edited it: an editor that has it open saves over no change, and
// a sync by updated_at has nothing to take.
func TestAChangeOfTheSourcesIsNoEditOfTheContact(t *testing.T) {
	d := newFeedDriver(t)
	d.started()
	before, stored := d.shownContact(fixtures.ContactBystanderID), d.contact(fixtures.ContactBystanderID)

	d.enters(fixtures.ContactBystanderID, time.Hour, byAnAd())
	found, stamped := d.shownContact(fixtures.ContactBystanderID), d.contact(fixtures.ContactBystanderID)
	d.enters(fixtures.ContactBystanderID, 30*time.Minute, nil)
	again := d.contact(fixtures.ContactBystanderID)

	assert.Equal(t, before.Revision, found.Revision)
	assert.Equal(t, before.UpdatedAt, found.UpdatedAt)
	assert.Greater(t, stamped.WrittenXid, stored.WrittenXid, "the feed sends the person again")
	assert.Equal(t, stamped.WrittenXid, again.WrittenXid, "a direct visit after an ad changes no Source")
}

func (d *feedDriver) contact(id int64) *ent.Contact {
	d.t.Helper()
	person, err := d.scope().Contact().Get(d.t.Context(), id)
	require.NoError(d.t, err)
	return person
}

// The person who is merged into another is in no row any more, or their address would outlive an Erasure.
func TestSiteWarehouseFeedHasTheSourcesOfBothAfterAMerge(t *testing.T) {
	d := newCampaignFeedDriver(t)
	d.started()
	before := d.sourceKinds(fixtures.ContactRefuserID)
	require.Equal(t, []any{"email", "email"}, before)

	d.mergeBystanderIntoRefuser()
	d.findSources()
	d.nextLoad()

	assert.Equal(t, []any{"paid_search", "email"}, d.sourceKinds(fixtures.ContactRefuserID))
	assert.NotContains(t, d.contacts(), int64(fixtures.ContactBystanderID))
	d.assertInStep()
	visited := d.rowsByID("visit_started")[fixtures.EventFeedBenVisitedID]
	assert.EqualValues(t, fixtures.ContactRefuserID, visited["contact_id"], "their visit is the other's")
}

// Erin's own visit, one of her browser before she said who she is, and Ben's in that browser, which stays his.
func TestSiteWarehouseFeedNamesNobodyInAVisitAfterAnErasure(t *testing.T) {
	d := newCampaignFeedDriver(t)
	named := d.namesOf(fixtures.ContactErasableID)
	d.started()
	shown := d.rowsByID("visit_started")
	require.Equal(t, named[0], shown[fixtures.EventFeedErinVisitedID]["utm_content"])
	require.Equal(t, named[0], shown[fixtures.EventFeedBrowserVisitedID]["utm_content"])
	require.Equal(t, named[0], d.contacts()[fixtures.ContactErasableID]["first_source_utm_content"])

	d.erase(fixtures.ContactErasableID)
	d.findSources()
	d.nextLoad()

	d.assertInStep()
	d.assertNobodyNamed(fixtures.ContactErasableID, append(named, fixtures.VisitorErasableVisitorID))
	kept := d.rowsByID("visit_started")[fixtures.EventFeedBenVisitedID]
	assert.EqualValues(t, fixtures.ContactBystanderID, kept["contact_id"])
}

// The person keeps their row, and neither it nor their visits have the address they once had.
func TestSiteWarehouseFeedNamesNobodyByAFormerAddressAfterItsErasure(t *testing.T) {
	const former = "rita.before@initech.test"
	d := newCampaignFeedDriver(t)
	d.started()
	require.Equal(t, former, d.contacts()[fixtures.ContactRefuserID]["last_source_utm_content"])

	// test writes: the Erasure of an address its Contact no longer has is the subject
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](d.env).Erase(t.Context(), d.scope(),
		contacterasure.Identifier{Address: new(former)}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1}))
	d.findSources()
	d.nextLoad()

	// The Contact 0 is nobody's: the person stays, and only the address goes.
	d.assertNobodyNamed(0, []string{former})
	assert.Contains(t, d.rowsByID("visit_started"), int64(fixtures.EventFeedRitaVisitedID))
	person := d.contacts()[fixtures.ContactRefuserID]
	assert.Equal(t, []any{"email", nil}, []any{person["last_source_kind"], person["last_source_utm_content"]})
}

// The Event keeps what the platform sent, and the view reads it as the app does (ADR 0427).
func TestSiteWarehouseFeedLeavesAnUnfilledPlaceholderOutOfTheVisits(t *testing.T) {
	d := newCampaignFeedDriver(t)

	d.started()

	shown := lo.PickByKeys(d.rowsByID("visit_started")[fixtures.EventFeedUnfilledVisitedID], []string{"utm_source", "utm_campaign", "utm_term", "utm_content"})
	assert.Equal(t, map[string]any{"utm_source": "tiktok", "utm_campaign": nil, "utm_term": nil, "utm_content": nil}, shown)
	raw, _ := d.byID("events")[fixtures.EventFeedUnfilledVisitedID]["properties"].(json.RawMessage)
	assert.Contains(t, string(raw), "__CAMPAIGN_NAME__")
}
