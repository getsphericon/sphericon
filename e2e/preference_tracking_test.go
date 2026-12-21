//go:build e2e

package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Advances the application's clock shared by the suite, so runs before the parallel scenarios.
func TestTrackingConsentFromOlderRecentAndFreshPreferenceLinks(t *testing.T) {
	t.Cleanup(func() { env.clockOffset.Store(0) })
	w := env.NewWorkspace(t).Ready()
	preferenceSubject := "Your link " + uniq()
	w.setConfirmationEmail(preferenceSubject)
	to := w.NewRecipient()
	ids := w.ImportContacts(to)
	const destinationURL = "https://example.com/news"
	news := ParagraphWithLink("Read our news ", "Read more", destinationURL)
	first := "Before refusing tracking " + uniq()
	originalDraft := w.createBroadcast(Broadcast{Subject: first, Doc: news})
	second := "After refusing tracking " + uniq()
	draft := w.createBroadcast(Broadcast{Subject: second, Doc: news})
	segment := w.SaveSegment(`{"kind":"group","combinator":"and","entries":[]}`)
	env.clockOffset.Store(int64(-8 * 24 * time.Hour))
	w.activate(originalDraft, externalapi.EntityID(segment.ID))
	original := w.Inbox.Wait(Match{To: to, Subject: first})
	require.NotEmpty(t, original.Image("/e/o/"))
	require.NotEmpty(t, original.Link("/e/c/"))

	env.clockOffset.Store(0)
	older := w.linkedPageToken(original, "/e/u/", "/preferences")
	visitor := w.anonymousSite()
	ctx := t.Context()
	// test writes: the older link records the refusal and disables tracking on the next Broadcast.
	_, refuseErr := visitor.SitePublicPreferencesCreateEngagementTrackingRefusal(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams{Token: older})
	require.NoError(t, refuseErr)

	readConsent := func(state siteapi.EngagementTrackingReading, effective siteapi.EngagementTrackingDecision) {
		t.Helper()
		read, err := w.site.SiteContactConsentsGet(ctx, siteapi.SiteContactConsentsGetParams{WorkspaceID: w.workspaceID, ContactID: siteapi.EntityID(ids[0])})
		require.NoError(t, err)
		consent := []siteapi.EngagementTrackingConsent{}
		for _, channel := range read.Channels {
			consent = append(consent, channel.EngagementTracking...)
		}
		recorded, found := lo.Find(consent, func(c siteapi.EngagementTrackingConsent) bool {
			return c.Channel == siteapi.EngagementTrackingChannelEmail && c.Destination == to
		})
		require.True(t, found, "the Contact's email consent is recorded")
		assert.Equal(t, state, recorded.State)
		assert.Equal(t, effective, recorded.Effective)
		assert.Equal(t, siteapi.EngagementTrackingProvenancePage, recorded.Provenance.Value)
	}
	readConsent(siteapi.EngagementTrackingReadingDenied, siteapi.EngagementTrackingDecisionDontTrack)

	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: older})
	require.NoError(t, err)
	require.True(t, page.Tracking.IsSet())
	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, page.Tracking.Value.State)
	assert.Equal(t, siteapi.SitePreferenceGrantFreshLink, page.Tracking.Value.Grant)
	// test writes: the older link must refuse the grant until there is fresh proof.
	_, grantErr := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: older})
	testhelper.SiteRefusal(t, grantErr, http.StatusForbidden)

	w.activate(draft, externalapi.EntityID(segment.ID))
	untracked := w.Inbox.Wait(Match{To: to, Subject: second})
	assert.Empty(t, untracked.Image("/e/o/"))
	assert.Empty(t, untracked.Link("/e/c/"))
	assert.Contains(t, untracked.HTML, `href="https://example.com/news"`)

	recent := w.linkedPageToken(untracked, "/e/u/", "/preferences")
	// Mailpit can receive the email before the sender records it as sent. Wait for the
	// Preference page to recognize the recent delivery as proof before asking it to grant.
	eventually(t, func() (bool, error) {
		read, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: recent})
		if err != nil {
			return false, err
		}
		tracking, known := read.Tracking.Get()
		return known && tracking.Grant == siteapi.SitePreferenceGrantDirect, nil
	}, "the recent message never became usable as proof")
	// test writes: the recent message proves the Destination and restores tracking.
	_, grantErr2 := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: recent})
	require.NoError(t, grantErr2)
	readConsent(siteapi.EngagementTrackingReadingGranted, siteapi.EngagementTrackingDecisionTrack)

	// test writes: the older link records a second refusal before the recipient requests a fresh link.
	_, refuseErr2 := visitor.SitePublicPreferencesCreateEngagementTrackingRefusal(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams{Token: older})
	require.NoError(t, refuseErr2)
	// test writes: the older link queues a fresh link to the same Destination.
	_, freshLinkErr := visitor.SitePublicPreferencesCreateFreshLink(ctx, siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: older})
	require.NoError(t, freshLinkErr)
	fresh := w.Inbox.Wait(Match{To: to, Subject: preferenceSubject})
	token := w.linkedPageToken(fresh, "/e/u/", "/preferences")
	// test writes: the new link proves the Destination and lifts the refusal.
	_, grantErr3 := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: token})
	require.NoError(t, grantErr3)
	readConsent(siteapi.EngagementTrackingReadingGranted, siteapi.EngagementTrackingDecisionTrack)
}
