package external_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func whatsAppBroadcastToken(t *testing.T, env whatsAppEnv) string {
	t.Helper()
	sent := env.send(t, "first", env.first, plainTemplate())
	require.Equal(t, outboundmessages.Sent, sent.Outcome)
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{WorkspaceID: fixtures.AcmeID, Channel: channels.WhatsApp, Destination: whatsAppRecipient, Source: sendingsource.Broadcasts(), ContactID: fixtures.ContactTexterID, OutboundMessageID: sent.MessageID})
	require.NoError(t, err)
	_, token, ok := strings.Cut(link, "/e/u/")
	require.True(t, ok)
	return token
}

func leaveWhatsAppBroadcasts(t *testing.T, env whatsAppEnv) string {
	t.Helper()
	token := whatsAppBroadcastToken(t, env)
	// test writes: the source opt-out is the one the person returns from.
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	return token
}

func TestWhatsAppBroadcastsResumeFromARecentLink(t *testing.T) {
	env := confirmedWhatsApp(t)
	token := leaveWhatsAppBroadcasts(t, env)
	visitor := env.SiteAnonymous(t)
	page, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	require.Equal(t, siteapi.SitePreferenceGrantDirect, page.Widening)
	// test writes: the page returns the person to Broadcasts alone.
	_, err = visitor.SitePublicPreferencesCreateReturn(t.Context(), &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	require.NoError(t, err)
	env.QueuedOne(t, systemevent.WhatsappResubscribed, map[string]any{"phone": whatsAppRecipient, "source": "broadcasts", "via": "page"})
	sent := env.send(t, "again", env.first, plainTemplate())
	require.Equal(t, outboundmessages.Sent, sent.Outcome)
}

func TestWhatsAppAnOldLinkOffersNoReturn(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := confirmedWhatsApp(t, testhelper.WithClock(clock.Now))
	token := leaveWhatsAppBroadcasts(t, env)
	clock.Advance(8 * 24 * time.Hour)
	visitor := env.SiteAnonymous(t)
	page, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	require.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening)
	// test writes: an old link cannot restore a source, even with a direct request.
	_, err = visitor.SitePublicPreferencesCreateReturn(t.Context(), &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestWhatsAppStartLiftsEachSourceButResumeOnlyLiftsTheChannel(t *testing.T) {
	env := confirmedWhatsApp(t)
	token := leaveWhatsAppBroadcasts(t, env)
	stop := env.deliverToApp(t, preferenceChange(firstWhatsAppNumber, "stop", inMinutes(1)))
	require.Equal(t, http.StatusOK, stop)
	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	require.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening)
	// test writes: a direct request cannot bypass the Channel stop.
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateReturn(t.Context(), &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	require.Equal(t, siteapi.SiteErrorCodeInvalidReference, refusal.Code.Value)
	restored := whatsAppReturns(t, env)
	require.Empty(t, restored)
	resume := env.deliverToApp(t, preferenceChange(firstWhatsAppNumber, "resume", inMinutes(2)))
	require.Equal(t, http.StatusOK, resume)
	stillStopped := env.optedOut(t)
	require.True(t, stillStopped)
	restored = whatsAppReturns(t, env)
	require.Equal(t, []string{"everything"}, restored)
	stop = env.deliver(t, textWebhook("wamid.stop", "STOP", inMinutes(3)))
	require.Equal(t, http.StatusOK, stop)
	start := env.deliver(t, textWebhook("wamid.start", "START", inMinutes(4)))
	require.Equal(t, http.StatusOK, start)
	again := env.deliver(t, textWebhook("wamid.again", "UNSTOP", inMinutes(5)))
	require.Equal(t, http.StatusOK, again)
	restored = whatsAppReturns(t, env)
	require.ElementsMatch(t, []string{"everything", "everything", "broadcasts"}, restored)
}

func TestWhatsAppStartBeforeTheOptOutKeepsTheSourceOff(t *testing.T) {
	env := confirmedWhatsApp(t)
	leaveWhatsAppBroadcasts(t, env)
	code := env.deliver(t, textWebhook("wamid.older", "START", inMinutes(-1)))
	require.Equal(t, http.StatusOK, code)
	restored := whatsAppReturns(t, env)
	require.Empty(t, restored)
	sent := env.send(t, "again", env.first, plainTemplate())
	require.Equal(t, outboundmessages.Skipped, sent.Outcome)
}

func whatsAppReturns(t *testing.T, env whatsAppEnv) []string {
	t.Helper()
	return lo.Map(env.StoredEvents(t, systemevent.WhatsappResubscribed), func(e *ent.Event, _ int) string {
		source, ok := e.Properties["source"].(string)
		require.True(t, ok)
		return source
	})
}

func TestWhatsAppStartBeforeAnEarlierLinkStopCommits(t *testing.T) {
	env := confirmedWhatsApp(t)
	var token string
	env.Earlier(3*time.Minute, func() { token = whatsAppBroadcastToken(t, env) })
	code := env.deliver(t, textWebhook("wamid.later", "START", inMinutes(-1)))
	require.Equal(t, http.StatusOK, code)
	// The click occurred before START but reaches the consent writer second.
	env.Earlier(2*time.Minute, func() {
		// test writes: replay the delayed link refusal.
		_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
		require.NoError(t, err)
	})
	stopped := env.optedOut(t)
	require.False(t, stopped)
}
