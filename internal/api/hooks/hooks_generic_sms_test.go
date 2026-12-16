package hooks_test

import (
	"fmt"
	"net/http"
	"path"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSignedGenericSMSRepliesApplyExistingChannelConsent(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	clock.Set(env.FixturesNow())
	workspace := testhelper.EID[siteapi.EntityId](fixtures.KrustyID)
	owner := env.SiteActor(t, fixtures.KrustyOwnerKentEmail)
	cfg := siteapi.SiteCreateSmsHttpConfigInput{
		Kind: siteapi.SiteCreateSmsHttpConfigInputKindSmsHttp, Endpoint: "https://sms.example.com/send",
		AccountId: "account", Secret: siteapi.NewSecret("key"), From: "Sphericon",
	}
	// test writes: an SMS over HTTP Integration declaring its reply capability is the source under test.
	integration, err := owner.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewSiteCreateSmsHttpConfigInputSiteCreateIntegrationConfigInputSum(cfg),
		},
		Inbound: siteapi.NewOptNilSiteCreateInboundInput(siteapi.SiteCreateInboundInput{
			OneOf: siteapi.NewSiteCreateGenericInboundInputSiteCreateInboundInputSum(siteapi.SiteCreateGenericInboundInput{
				Adapter: siteapi.SiteCreateGenericInboundInputAdapterGeneric, Secret: siteapi.NewSecret(secretA),
				Reports: []siteapi.GenericReport{siteapi.GenericReportDelivery}, ReceivesReplies: siteapi.NewOptBool(true),
			}),
		}),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	inbound, ok := integration.Inbound.Value.OneOf.GetSiteGenericInbound()
	require.True(t, ok)
	assert.True(t, inbound.ReceivesReplies)
	assert.Equal(t, []siteapi.GenericReport{siteapi.GenericReportDelivery}, inbound.Reports)

	scope := env.DB.Scoped(fixtures.KrustyID)
	known := fixtures.ContactKrustyConfirmedPhone
	const unknown = "+14155550199"
	body := func(event, number, text string) string {
		return fmt.Sprintf(`{"id":%q,"kind":"inbound_message","channel":"sms","destination":%q,"text":%q,"message_id":%q}`, event, number, text, "sms-"+event)
	}
	key := path.Base(integration.HookUrl)
	post := func(envelope, payload string) {
		t.Helper()
		clock.Advance(time.Second)
		rec := signedPostAt(t, env, clock.Now(), key, secretA, envelope, payload)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	consent := func() bool {
		t.Helper()
		confirmed, err := scope.Confirmation().Query().Where(confirmation.ChannelEQ(channels.SMS), confirmation.DestinationEQ(known)).Exist(t.Context())
		require.NoError(t, err)
		return confirmed
	}
	stop := body("stop", known, "STOP")
	unsigned := signedPostAt(t, env, clock.Now(), key, secretB, "forged", stop)
	require.Equal(t, http.StatusForbidden, unsigned.Code)
	before := consent()
	require.True(t, before)
	missingID := signedPostAt(t, env, clock.Now(), key, secretA, "incomplete", fmt.Sprintf(`{"id":"incomplete","kind":"inbound_message","channel":"sms","destination":%q,"text":"STOP"}`, known))
	assert.Equal(t, http.StatusInternalServerError, missingID.Code)

	post("first", stop)
	afterStop := consent()
	assert.False(t, afterStop, "STOP withdraws consent before acknowledgement")
	post("second", body("start", known, "START"))
	afterStart := consent()
	require.True(t, afterStart)
	post("third", stop)
	afterReplay := consent()
	assert.True(t, afterReplay)
	post("fourth", body("later-stop", known, "STOP"))
	afterLaterStop := consent()
	require.False(t, afterLaterStop)
	post("fifth", body("unstop", known, "UNSTOP"))
	afterUnstop := consent()
	assert.True(t, afterUnstop)

	post("sixth", fmt.Sprintf("[%s,%s]", body("known-reply", known, "Tell me more"), body("unknown-reply", unknown, "Who is this?")))
	env.QueuedOne(t, systemevent.SmsReceived, map[string]any{"contactId": fixtures.ContactKrustyConfirmedID, "text": "Tell me more"})
	unknownReplies := env.QueuedMatching(t, systemevent.SmsReceived, map[string]any{"phone": unknown})
	assert.Empty(t, unknownReplies)
	post("seventh", body("unknown-stop", unknown, "STOP"))
	optOut, err := scope.Unsubscribe().Query().Where(unsubscribe.ChannelEQ(channels.SMS), unsubscribe.DestinationEQ(unknown)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, sendingsource.KindEverything, optOut.SendingSource)
	assert.Nil(t, optOut.ContactID)

	// test writes: disabling replies prevents a later STOP from being interpreted.
	_, err = owner.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Inbound: siteapi.NewOptNilSiteInboundInput(siteapi.SiteInboundInput{
			OneOf: siteapi.NewSiteGenericInboundInputSiteInboundInputSum(siteapi.SiteGenericInboundInput{
				Adapter: siteapi.SiteGenericInboundInputAdapterGeneric, Reports: []siteapi.GenericReport{siteapi.GenericReportDelivery},
			}),
		}),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, ID: integration.ID})
	require.NoError(t, err)
	post("eighth", body("disabled-stop", known, "STOP"))
	afterDisable := consent()
	assert.True(t, afterDisable)
}
