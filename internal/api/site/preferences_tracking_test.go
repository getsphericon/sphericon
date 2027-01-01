package site_test

import (
	"net/http"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
)

func TestTrackingGrantFromSMSRequiresAMessageSentInTheLastSevenDays(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()

	sentAt := clock.Now()
	// test writes: the delivered SMS carries the link whose age determines whether the grant applies.
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsStopID)
	require.NoError(t, sendErr)
	sms, found := lo.Find(env.SMS.Texts(), func(message testhelper.Text) bool {
		return message.To == fixtures.ContactLacunaBeaPhone
	})
	require.True(t, found, "the recipient received a text")
	_, link, found := strings.Cut(sms.Body, "/e/u/")
	require.True(t, found, "the text carries an unsubscribe link")
	token, _, _ := strings.Cut(link, " ")
	visitor := env.SiteAnonymous(t)

	clock.Set(sentAt.Add(7*24*time.Hour - time.Minute))
	// test writes: this refusal is the consent the recent link can lift and the older one cannot.
	_, refuseErr := visitor.SitePublicPreferencesCreateEngagementTrackingRefusal(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams{Token: token})
	require.NoError(t, refuseErr)
	clock.Set(sentAt.Add(7 * 24 * time.Hour))
	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	require.True(t, page.Tracking.IsSet())
	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, page.Tracking.Value.State)
	assert.Equal(t, siteapi.SitePreferenceGrantDirect, page.Tracking.Value.Grant)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening, "a recent link can change tracking without enabling a marketing return")

	clock.Advance(time.Second)
	page, err = visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	require.True(t, page.Tracking.IsSet())
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Tracking.Value.Grant)
	grant := siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: token}
	_, grantErr := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, grant)
	testhelper.SiteRefusal(t, grantErr, http.StatusForbidden)

	clock.Set(sentAt.Add(7 * 24 * time.Hour))
	// test writes: only the grant at the seven-day boundary should replace the refusal.
	_, grantErr2 := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, grant)
	require.NoError(t, grantErr2)
	page, err = visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingReadingGranted, page.Tracking.Value.State)
	env.QueuedOne(t, systemevent.SmsEngagementTrackingGranted, map[string]any{
		"destination": fixtures.ContactLacunaBeaPhone, "contactId": fixtures.ContactLacunaBeaID, "provenance": "page",
	})
}

// The page of someone who refused tracking offers the grant on the spot from a recent email link, and
// through a fresh link from an older one.
func TestHowTheTrackingGrantIsOfferedDependsOnTheAgeOfTheEmailLink(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageSqConfirmerRefusedTrackingID)
	token := env.UnsubscribeToken(t, linktarget.Unsubscribe{
		WorkspaceID: msg.WorkspaceID, Channel: msg.Channel, Destination: msg.Destination,
		Source: sendingsource.Broadcasts(), OutboundMessageID: msg.ID,
	})
	visitor := env.SiteAnonymous(t)

	clock.Set(msg.SentAt.Add(7 * 24 * time.Hour))
	recent, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	clock.Advance(time.Second)
	older, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)

	assert.Equal(t, siteapi.SitePreferenceGrantDirect, recent.Tracking.Value.Grant)
	assert.Equal(t, siteapi.SitePreferenceGrantFreshLink, older.Tracking.Value.Grant)
}

// An older email link still refuses tracking, and grants it only through the fresh link mailed to the
// address.
func TestTrackingGrantFromAnOlderEmailGoesThroughAFreshLink(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	msg := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageWelcomeID)
	clock.Set(msg.SentAt.Add(7*24*time.Hour + time.Second))
	older := env.UnsubscribeToken(t, linktarget.Unsubscribe{
		WorkspaceID: msg.WorkspaceID, Channel: msg.Channel, Destination: msg.Destination,
		Source: sendingsource.Broadcasts(), OutboundMessageID: msg.ID,
	})
	visitor := env.SiteAnonymous(t)

	// test writes: an older link must still refuse tracking.
	_, err := visitor.SitePublicPreferencesCreateEngagementTrackingRefusal(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams{Token: older})
	require.NoError(t, err)
	refused := trackingConsentOf(t, env, msg)
	assert.Equal(t, trackingconsent.Denied, refused)
	_, err = visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: older})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// test writes: the fresh link is the proof the grant below needs.
	_, err = visitor.SitePublicPreferencesCreateFreshLink(ctx, siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: older})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	require.Equal(t, []string{msg.Destination}, testhelper.MailRecipients(mail))
	fresh := path.Base(testhelper.LinkTo(t, mail[0].HTML, paths.UnsubscribeEndpoint.Link("")).Path)
	clock.Advance(time.Minute)
	// test writes: the grant through the fresh link is the operation under test.
	_, err = visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: fresh})
	require.NoError(t, err)

	granted := trackingConsentOf(t, env, msg)
	assert.Equal(t, trackingconsent.Granted, granted)
}

// trackingConsentOf is the Engagement tracking consent recorded for the destination of msg.
func trackingConsentOf(t *testing.T, env *testhelper.TestEnv, msg *ent.OutboundMessage) trackingconsent.State {
	t.Helper()
	return env.DB.Scoped(msg.WorkspaceID).EngagementTrackingConsent().Query().
		Where(engagementtrackingconsent.Destination(msg.Destination)).OnlyX(t.Context()).State
}
