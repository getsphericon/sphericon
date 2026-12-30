package site_test

import (
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// renumberedEmail is keyedEmail in the release that numbers its settings version and reads no
// other, its fields as they were.
type renumberedEmail struct {
	keyedEmail

	version uint32
}

func (p renumberedEmail) Provider() providerexec.Provider {
	provider := p.keyedEmail.Provider()
	provider.Manifest = p.Manifest()
	return provider
}

func (p renumberedEmail) Manifest() *v1.ProviderManifest {
	manifest := p.keyedEmail.Manifest()
	manifest.SettingsVersion, manifest.SettingsVersionsRead = p.version, []uint32{p.version}
	return manifest
}

// A send through an account whose settings cannot be used waits for a new authorization, before any
// background pass has judged the account (ADR 0349).
func TestSendThroughUnusableSettingsIsHeldBeforeTheyAreJudged(t *testing.T) {
	const providerID = "fixture-unjudged-email"
	const senderSchema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`
	cases := map[string]func(*testing.T, *testhelper.TestEnv, siteapi.EntityID, func(uint32)){
		"unreadable": func(t *testing.T, env *testhelper.TestEnv, account siteapi.EntityID, _ func(uint32)) {
			t.Helper()
			// test writes: stored settings no key opens are the state under test.
			require.NoError(t, env.Unscoped.Connection.UpdateOneID(testhelper.Key(account)).
				SetAuthorizationEncrypted("not a ciphertext").Exec(t.Context()))
		},
		"of a version not read": func(_ *testing.T, _ *testhelper.TestEnv, _ siteapi.EntityID, release func(uint32)) {
			release(2)
		},
	}
	for _, execution := range []string{providerexecutor.Embedded, "remote"} {
		for name, spoil := range cases {
			t.Run(execution+" "+name, func(t *testing.T) {
				ctx := t.Context()
				adapter := keyedEmail{Email: integrationstest.NewEmail(providerID, senderSchema, false), mu: &sync.Mutex{}, to: &[]string{}}
				active := &switchingRouter{}
				release := func(version uint32) {
					registry := integrationexecutor.NewRegistry()
					require.NoError(t, registry.Register(renumberedEmail{keyedEmail: adapter, version: version}.Provider()))
					local, remotes, policy := registry, map[string]providerexec.Executor{}, providerexecutor.Policy{Now: time.Now}
					if execution != providerexecutor.Embedded {
						local, remotes = integrationexecutor.NewRegistry(), map[string]providerexec.Executor{execution: integrationstest.Remote(t, registry)}
						policy.Routes = map[string]string{providerID: execution}
					}
					router, err := providerexecutor.New(local, remotes, policy)
					require.NoError(t, err)
					_, err = router.ListProviders(ctx)
					require.NoError(t, err)
					active.Router = router
				}
				release(1)
				env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(active), testhelper.WorkspaceMailThroughExecutor())
				owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
				input := firstSenderOf(providerID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"mailbox": "news@mail.acme.com", "byline": "News"})
				input.Value.IsDefault = siteapi.NewOptBool(true)
				// test writes: the account and default sender the Broadcast goes through.
				account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
					ProviderID: providerID, Name: "News", Authorization: siteapi.ConnectionSettings{"key": "first"}, Sender: input,
				}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
				require.NoError(t, err)

				spoil(t, env, account.ID, release)

				mod := testhelper.Module[*outboundmessages.Module](env)
				broadcast := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme(), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledID)}
				// test writes: the send of a Broadcast through the account is what waits.
				err = env.SendBroadcastThrough(t, mod, fixtures.BroadcastScheduledID)
				require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
				held, err := owner.SiteEmailBroadcastsGet(ctx, broadcast)
				require.NoError(t, err)
				assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonSettingsUnusable), held.HoldReason)
				waiting := adapter.sent()
				assert.Empty(t, waiting, "held, not sent")

				// test writes: the new authorization is what releases the held sends.
				_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
					Name: "News", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"key": "second"}),
				}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: account.ID})
				require.NoError(t, err)

				released := env.DeliverQueuedBroadcastsThrough(t, mod)
				require.NoError(t, released)
				sent, err := owner.SiteEmailBroadcastsGet(ctx, broadcast)
				require.NoError(t, err)
				assert.Equal(t, siteapi.BroadcastSendStateSent, sent.SendState)
				delivered := adapter.sent()
				assert.NotEmpty(t, delivered)
			})
		}
	}
}
