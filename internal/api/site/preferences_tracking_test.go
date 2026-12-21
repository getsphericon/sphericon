package site_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestTrackingGrantFromSMSRequiresAMessageSentInTheLastSevenDays(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	env.LacunaTwilio(t)
	ctx := t.Context()

	sentAt := clock.Now()
	// test writes: the delivered SMS carries the link whose age determines whether the grant applies.
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsStopID)
	require.NoError(t, sendErr)
	sms, found := lo.Find(env.Twilio.Messages(), func(message twiliotest.Message) bool {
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
