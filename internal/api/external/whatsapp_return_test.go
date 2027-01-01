package external_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// linkOf is the unsubscribe link of a Broadcast's message to the Chatline Contact.
func linkOf(t *testing.T, env whatsAppEnv, contactID, messageID int64, number string) string {
	t.Helper()
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		WorkspaceID: fixtures.ChatlineID, Channel: channels.WhatsApp, Destination: number,
		Source: sendingsource.Broadcasts(), ContactID: contactID, OutboundMessageID: messageID,
	})
	require.NoError(t, err)
	_, token, ok := strings.Cut(link, "/e/u/")
	require.True(t, ok)
	return token
}

// optedOutSources are the sources an opt-out on WhatsApp stands on for the Destination.
func (e whatsAppEnv) optedOutSources(t *testing.T, destination string) []string {
	t.Helper()
	rows, err := e.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.WorkspaceID(e.workspace), unsubscribe.ChannelEQ(channels.WhatsApp), unsubscribe.Destination(destination)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(u *ent.Unsubscribe, _ int) string { return fmt.Sprint(u.SendingSource) })
}

// whatsAppReturns are the sources the recorded returns name.
func whatsAppReturns(t *testing.T, env whatsAppEnv) []string {
	t.Helper()
	return lo.Map(env.StoredEvents(t, systemevent.WhatsappResubscribed), func(e *ent.Event, _ int) string {
		source, ok := e.Properties["source"].(string)
		require.True(t, ok)
		return source
	})
}

// The preference page offers a return from a recent link alone, and none past a stop of the Channel.
func TestWhatsAppPreferencePageOffersAReturn(t *testing.T) {
	for name, tc := range map[string]struct {
		contactID, messageID int64
		number               string
		want                 siteapi.SitePreferenceGrant
	}{
		"a recent link": {
			fixtures.ContactChatlineLeftID, fixtures.OutboundMessageChatlineLeftID, fixtures.ContactChatlineLeftPhone,
			siteapi.SitePreferenceGrantDirect,
		},
		"an old link": {
			fixtures.ContactChatlineLeftLongID, fixtures.OutboundMessageChatlineLeftLongID, fixtures.ContactChatlineLeftLongPhone,
			siteapi.SitePreferenceGrantUnavailable,
		},
		"past a stop of the Channel": {
			fixtures.ContactChatlineLeftBothID, fixtures.OutboundMessageChatlineLeftBothID, fixtures.ContactChatlineLeftBothPhone,
			siteapi.SitePreferenceGrantUnavailable,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			token := linkOf(t, env, tc.contactID, tc.messageID, tc.number)

			page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

			require.NoError(t, err)
			assert.Equal(t, tc.want, page.Widening)
		})
	}
}

// returnWhatsApp asks the preference page to lift the opt-out of Broadcasts.
func returnWhatsApp(t *testing.T, env whatsAppEnv, token string) error {
	t.Helper()
	// test writes: the return is the operation under test.
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateReturn(t.Context(),
		&siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}},
		siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	return err
}

func TestWhatsAppBroadcastsResumeFromARecentLink(t *testing.T) {
	env := chatline(t)
	token := linkOf(t, env, fixtures.ContactChatlineLeftID, fixtures.OutboundMessageChatlineLeftID, fixtures.ContactChatlineLeftPhone)

	err := returnWhatsApp(t, env, token)

	require.NoError(t, err)
	env.QueuedOne(t, systemevent.WhatsappResubscribed, map[string]any{
		"phone": fixtures.ContactChatlineLeftPhone, "source": "broadcasts", "via": "page",
	})
	left := env.optedOutSources(t, fixtures.ContactChatlineLeftPhone)
	assert.Empty(t, left)
}

// Neither an old link nor a stop of the Channel lets a direct request restore the source.
func TestWhatsAppAReturnIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		contactID, messageID int64
		number               string
		status               int
		code                 siteapi.SiteErrorCode
		stands               []string
	}{
		"from an old link": {
			fixtures.ContactChatlineLeftLongID, fixtures.OutboundMessageChatlineLeftLongID, fixtures.ContactChatlineLeftLongPhone,
			http.StatusForbidden, "", []string{"broadcasts"},
		},
		"past a stop of the Channel": {
			fixtures.ContactChatlineLeftBothID, fixtures.OutboundMessageChatlineLeftBothID, fixtures.ContactChatlineLeftBothPhone,
			http.StatusBadRequest, siteapi.SiteErrorCodeInvalidReference, []string{"broadcasts", "everything"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			token := linkOf(t, env, tc.contactID, tc.messageID, tc.number)

			err := returnWhatsApp(t, env, token)

			refusal := testhelper.SiteRefusal(t, err, tc.status)
			assert.Equal(t, tc.code, refusal.Code.Or(""))
			stands, restored := env.optedOutSources(t, tc.number), whatsAppReturns(t, env)
			assert.ElementsMatch(t, tc.stands, stands)
			assert.Empty(t, restored)
		})
	}
}

// A resume at WhatsApp lifts the stop of the Channel alone, and a START each source's too.
func TestWhatsAppResumeAndStartLift(t *testing.T) {
	both, one := fixtures.ContactChatlineLeftBothPhone, fixtures.ContactChatlineLeftPhone
	start := func(number string) string {
		return messageFrom(map[string]any{
			"from": number[1:], "id": "wamid.start", "timestamp": inMinutes(4), "type": "text", "text": map[string]any{"body": "START"},
		})
	}
	for name, tc := range map[string]struct {
		number           string
		send             func(t *testing.T, env whatsAppEnv) int
		restored, stands []string
	}{
		"resume": {
			number: both,
			send: func(t *testing.T, env whatsAppEnv) int {
				t.Helper()
				return env.postToApp(t, userPreferences(chatFirstNumber, map[string]any{"wa_id": both[1:]}, "resume", inMinutes(2)))
			},
			restored: []string{"everything"}, stands: []string{"broadcasts"},
		},
		"START past a stop of the Channel": {
			number:   both,
			send:     func(t *testing.T, env whatsAppEnv) int { t.Helper(); return env.post(t, start(both)) },
			restored: []string{"everything", "broadcasts"}, stands: []string{},
		},
		"START": {
			number:   one,
			send:     func(t *testing.T, env whatsAppEnv) int { t.Helper(); return env.post(t, start(one)) },
			restored: []string{"broadcasts"}, stands: []string{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := tc.send(t, env)

			restored, stands := whatsAppReturns(t, env), env.optedOutSources(t, tc.number)
			assert.Equal(t, http.StatusOK, code)
			assert.ElementsMatch(t, tc.restored, restored)
			assert.ElementsMatch(t, tc.stands, stands)
		})
	}
}

// A START older than the opt-out keeps the source off.
func TestWhatsAppStartBeforeTheOptOutKeepsTheSourceOff(t *testing.T) {
	env := chatline(t)
	body := messageFrom(map[string]any{
		"from": fixtures.ContactChatlineLeftPhone[1:], "id": "wamid.older", "timestamp": inMinutes(-3 * 24 * 60), "type": "text",
		"text": map[string]any{"body": "START"},
	})

	code := env.post(t, body)

	restored, stands := whatsAppReturns(t, env), env.optedOutSources(t, fixtures.ContactChatlineLeftPhone)
	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, restored)
	assert.Equal(t, []string{"broadcasts"}, stands)
}

// A click that happened before a START but reaches the consent writer after it opts nothing out.
func TestWhatsAppAStopClickedBeforeAStartOptsNothingOut(t *testing.T) {
	env := chatline(t)
	token := linkOf(t, env, fixtures.ContactChatlineRestartedID, fixtures.OutboundMessageChatlineRestartedID, fixtures.ContactChatlineRestartedPhone)

	env.Earlier(48*time.Hour, func() {
		// test writes: the delayed link refusal is the operation under test.
		_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
		require.NoError(t, err)
	})

	stands := env.optedOutSources(t, fixtures.ContactChatlineRestartedPhone)
	assert.Empty(t, stands)
}
