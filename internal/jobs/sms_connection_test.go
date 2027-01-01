package jobs_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSMSConnectionClaimsSenderAndAppliesSTOP(t *testing.T) {
	for mode, opts := range map[string][]testhelper.Option{"embedded": nil, "grpc": {testhelper.RemoteProviderExecution()}} {
		t.Run(mode, func(t *testing.T) {
			const sender = "+12025550102"
			const number = fixtures.ContactLacunaBeaPhone
			env := testhelper.Setup(t, opts...)
			ctx := t.Context()
			createConnection := func(actor *siteapi.Client, scope siteapi.EntityID) (siteapi.EntityID, error) {
				t.Helper()
				// test writes: authorize the account of the route under test, saved with its first sender.
				row, err := actor.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
					Name: "SMS fixture", ProviderID: testhelper.SMSProviderID, Authorization: testhelper.SiteAccess(testhelper.SMSAccount()),
					Sender: firstSenderOf(testhelper.SMSProviderID, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": sender, "senderKind": "number"}),
				}, siteapi.SiteConnectionsCreateParams{WorkspaceID: scope})
				if err != nil {
					return "", err
				}
				return row.ID, nil
			}
			actor := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.LacunaID)
			account, err := createConnection(actor, workspace)
			require.NoError(t, err)
			route := senderOfAccount(ctx, t, actor, workspace, account)
			registered := env.SMS.HookURLs()
			require.Equal(t, []string{route.HookURL}, registered)

			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			_, err = createConnection(other, testhelper.EID[siteapi.EntityID](fixtures.GlobexID))
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			assert.NotContains(t, err.Error(), route.Name)

			id := int64(fixtures.BroadcastLacunaSmsLinksID)
			draft := testhelper.SiteSMSEdit(ctx, t, actor, fixtures.LacunaID, id, func(in *siteapi.SiteUpdateSMSBroadcastInput) {
				in.IntegrationID = siteapi.NewNilEntityID(route.ID)
			})
			// test writes: select the route whose accepted SMS will match the delivery callback.
			_, err = actor.SiteSMSBroadcastsUpdate(ctx, draft, siteapi.SiteSMSBroadcastsUpdateParams{
				WorkspaceID: workspace, BroadcastID: testhelper.EID[siteapi.EntityID](id),
			})
			require.NoError(t, err)
			// test writes: send through the selected route so the test can reconcile its delivery webhook.
			err = env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), id)
			require.NoError(t, err)
			sent := env.SMS.Texts()
			routes := lo.Map(sent, func(text testhelper.Text, _ int) [3]string { return [3]string{text.From, text.To, text.HookURL} })
			require.Equal(t, [][3]string{{sender, number, route.HookURL}}, routes)
			reportStatus(t, env, sent[0], testhelper.TextDelivered)
			env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"integrationId": testhelper.Key(route.ID)})

			reply := func(hookURL, messageID, body string) bool {
				t.Helper()
				response := env.PostText(t, hookURL, messageID, number, body)
				require.Equal(t, http.StatusOK, response.Code, response.Body.String())
				return canSendMarketingSMS(t, env, number)
			}
			beforeStop := canSendMarketingSMS(t, env, number)
			require.True(t, beforeStop)
			afterStop := reply(route.HookURL, "text-1", "STOP")
			assert.False(t, afterStop)
			// test writes: assert that the rotated callback URL, and the previous one through its overlap, apply a reply.
			rotation, err := actor.SiteIntegrationsCreateKeyRotation(ctx, siteapi.SiteIntegrationsCreateKeyRotationParams{
				WorkspaceID: workspace, IntegrationID: route.ID,
			})
			require.NoError(t, err)
			rotated := rotation.Integration
			registered = env.SMS.HookURLs()
			require.Equal(t, []string{route.HookURL, rotated.HookURL}, registered)
			// The previous hook URL keeps reading callbacks through the overlap (ADR 0344); its expiry is
			// the hooks suite's.
			afterOldHook := reply(route.HookURL, "text-2", "START")
			assert.True(t, afterOldHook)
			afterRotatedStop := reply(rotated.HookURL, "text-3", "STOP")
			assert.False(t, afterRotatedStop)
			afterStart := reply(rotated.HookURL, "text-4", "START")
			assert.True(t, afterStart)
		})
	}
}

func canSendMarketingSMS(t *testing.T, env *testhelper.TestEnv, number string) bool {
	t.Helper()
	state, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.LacunaID), eligibility.CheckInput{
		Channel: channels.SMS, Destination: number, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
	})
	require.NoError(t, err)
	return state.Eligible
}
