package site_test

import (
	"net/http"
	"path"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
)

// The link of an SMS lifts a refusal of Engagement tracking for seven days after the send (ADR 0121): it
// carries no proof of who holds the number beyond that. Tess of Larkspur refuses it, and was texted two days ago.

// readTessPreferences opens the Preference page by the link of the SMS Tess got, at the moment given from the link's deadline.
func readTessPreferences(t *testing.T, late time.Duration) *siteapi.SitePreferencePage {
	t.Helper()
	link := linkOf(t, fixtures.OutboundLarkspurSmsTessID)
	visitor := link.env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesReadParams{Token: link.env.UnsubscribeToken(t, link.target)}
	link.clock.Set(link.deadline.Add(late))

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	require.True(t, page.Tracking.IsSet())
	return page
}

func TestThePreferencePageOfARecentSMSOffersTheTrackingGrant(t *testing.T) {
	page := readTessPreferences(t, 0)

	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, page.Tracking.Value.State)
	assert.Equal(t, siteapi.SitePreferenceGrantDirect, page.Tracking.Value.Grant)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening, "a recent link can change tracking without enabling a marketing return")
}

func TestThePreferencePageOfAnSMSOlderThanSevenDaysOffersNoTrackingGrant(t *testing.T) {
	page := readTessPreferences(t, time.Second)

	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, page.Tracking.Value.State)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Tracking.Value.Grant)
}

func TestTheLinkOfARecentSMSGrantsTracking(t *testing.T) {
	link := linkOf(t, fixtures.OutboundLarkspurSmsTessID)
	visitor := link.env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: link.env.UnsubscribeToken(t, link.target)}
	link.clock.Set(link.deadline)

	_, err := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(t.Context(), params)

	require.NoError(t, err)
	stored := link.env.Unscoped.EngagementTrackingConsent.GetX(t.Context(), fixtures.TrackingRefuserLarkspurTessID)
	assert.Equal(t, trackingconsent.Granted, stored.State)
	link.env.QueuedOne(t, systemevent.SmsEngagementTrackingGranted, map[string]any{
		"destination": fixtures.ContactLarkspurTessPhone, "contactId": fixtures.ContactLarkspurTessID, "provenance": "page",
	})
}

func TestTheLinkOfAnSMSOlderThanSevenDaysGrantsNoTracking(t *testing.T) {
	link := linkOf(t, fixtures.OutboundLarkspurSmsTessID)
	visitor := link.env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: link.env.UnsubscribeToken(t, link.target)}
	link.clock.Set(link.deadline.Add(time.Second))

	_, err := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := link.env.Unscoped.EngagementTrackingConsent.GetX(t.Context(), fixtures.TrackingRefuserLarkspurTessID)
	assert.Equal(t, trackingconsent.Denied, stored.State)
}

// Rita of SqConfirmer refused tracking and was emailed two days ago. Her Workspace mails confirmations, so past the seven
// days the page sends a fresh link instead of none.
func TestThePreferencePageOffersTheTrackingGrantByTheAgeOfTheEmailLink(t *testing.T) {
	for name, tc := range map[string]struct {
		late time.Duration
		want siteapi.SitePreferenceGrant
	}{
		"on the spot until seven days after the send": {want: siteapi.SitePreferenceGrantDirect},
		"through a fresh link after them":             {late: time.Second, want: siteapi.SitePreferenceGrantFreshLink},
	} {
		t.Run(name, func(t *testing.T) {
			link := linkOf(t, fixtures.OutboundMessageSqConfirmerRefusedTrackingID)
			visitor := link.env.SiteAnonymous(t)
			params := siteapi.SitePublicPreferencesReadParams{Token: link.env.UnsubscribeToken(t, link.target)}
			link.clock.Set(link.deadline.Add(tc.late))

			page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.EngagementTrackingReadingDenied, page.Tracking.Value.State)
			assert.Equal(t, tc.want, page.Tracking.Value.Grant)
		})
	}
}

// A refusal needs no proof of a recent message: the link of an old one records it.
func TestTheLinkOfAnOldEmailRefusesTracking(t *testing.T) {
	link := linkOf(t, fixtures.OutboundMessageWelcomeID)
	visitor := link.env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams{Token: link.env.UnsubscribeToken(t, link.target)}
	link.clock.Set(link.deadline.Add(time.Second))

	_, err := visitor.SitePublicPreferencesCreateEngagementTrackingRefusal(t.Context(), params)

	require.NoError(t, err)
	stored := trackingConsentOf(t, link)
	assert.Equal(t, trackingconsent.Denied, stored)
}

func TestTheLinkOfAnOldEmailGrantsNoTracking(t *testing.T) {
	link := linkOf(t, fixtures.OutboundMessageSqConfirmerRefusedTrackingID)
	visitor := link.env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: link.env.UnsubscribeToken(t, link.target)}
	link.clock.Set(link.deadline.Add(time.Second))

	_, err := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := trackingConsentOf(t, link)
	assert.Equal(t, trackingconsent.Denied, stored)
}

// The link that is mailed proves who holds the address.
func TestTheLinkOfAnOldEmailMailsAFreshLinkToItsAddress(t *testing.T) {
	link := linkOf(t, fixtures.OutboundMessageSqConfirmerRefusedTrackingID)
	visitor := link.env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: link.env.UnsubscribeToken(t, link.target)}
	link.clock.Set(link.deadline.Add(time.Second))

	_, err := visitor.SitePublicPreferencesCreateFreshLink(t.Context(), params)

	require.NoError(t, err)
	link.env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	mail := link.env.CustomerMail.Messages()
	require.Equal(t, []string{link.target.Destination}, testhelper.MailRecipients(mail))
	mailed := path.Base(testhelper.LinkTo(t, mail[0].HTML, paths.UnsubscribeEndpoint.Link("")).Path)
	read, err := link.env.Tracker.ReadPreference(mailed)
	require.NoError(t, err)
	proof, err := testhelper.Module[*outboundmessages.Module](link.env).PreferenceProof(t.Context(), scoped.New(link.env.DB, link.target.WorkspaceID), read, link.target.Destination)
	require.NoError(t, err)
	proves := proof.Matches(link.target.WorkspaceID, link.target.Channel, link.target.Destination)
	assert.True(t, proves)
}

func TestAFreshLinkGrantsTracking(t *testing.T) {
	link := linkOf(t, fixtures.OutboundMessageSqConfirmerRefusedTrackingID)
	visitor := link.env.SiteAnonymous(t)
	link.clock.Set(link.deadline.Add(time.Second))
	fresh, err := link.env.Tracker.PreferenceURL(linktarget.Preference{
		WorkspaceID: link.target.WorkspaceID, Channel: link.target.Channel, Destination: link.target.Destination,
	})
	require.NoError(t, err)
	params := siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: path.Base(fresh)}

	_, err = visitor.SitePublicPreferencesCreateEngagementTrackingGrant(t.Context(), params)

	require.NoError(t, err)
	stored := trackingConsentOf(t, link)
	assert.Equal(t, trackingconsent.Granted, stored)
}

// trackingConsentOf is the Engagement tracking consent recorded for the address of the link.
func trackingConsentOf(t *testing.T, link recentLink) trackingconsent.State {
	t.Helper()
	return scoped.New(link.env.DB, link.target.WorkspaceID).EngagementTrackingConsent().Query().
		Where(engagementtrackingconsent.Destination(link.target.Destination)).OnlyX(t.Context()).State
}
