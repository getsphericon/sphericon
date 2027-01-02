package site_test

import (
	"path/filepath"
	"sync"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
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

const unjudgedProviderID = "fixture-unjudged-email"

// unjudged is an account whose settings cannot be used, which no background pass has judged yet, in a
// Workspace with a Broadcast to send through it.
type unjudged struct {
	// version is the settings version of the release that runs, the only one it reads.
	version                       uint32
	email                         string
	workspace, account, broadcast int64
	reader                        string
}

var unjudgedAccounts = map[string]unjudged{
	"unreadable": {
		1, fixtures.GarbledOwnerEmail, fixtures.GarbledID, fixtures.ConnectionGarbledID, fixtures.BroadcastGarbledDraftID, fixtures.ContactGarbledReaderEmail,
	},
	"of a version not read": {
		2, fixtures.UnnumberedOwnerEmail, fixtures.UnnumberedID, fixtures.ConnectionUnnumberedID, fixtures.BroadcastUnnumberedDraftID, fixtures.ContactUnnumberedReaderEmail,
	},
}

// holdBroadcast runs the release and sends the Broadcast through the account: it waits.
func (u unjudged) holdBroadcast(t *testing.T, execution string) (*testhelper.TestEnv, keyedEmail) {
	t.Helper()
	adapter := keyedEmail{Email: integrationstest.NewEmail(unjudgedProviderID, mailboxSchema, false), mu: &sync.Mutex{}, to: &[]string{}}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(renumberedEmail{keyedEmail: adapter, version: u.version}.Provider()))
	router := releasedRouter(t, registry, execution, unjudgedProviderID, filepath.Join(t.TempDir(), "catalog.json"))
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(router), testhelper.WorkspaceMailThroughExecutor())
	// test writes: a sequence under test, a Broadcast sent through the account waits.
	waits := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), u.broadcast)
	require.ErrorIs(t, waits, testhelper.ErrBroadcastWaits)
	return env, adapter
}

// A send through an account whose settings cannot be used waits for a new authorization, before any
// background pass has judged the account (ADR 0349).
func TestSendThroughUnusableSettingsIsHeldBeforeTheyAreJudged(t *testing.T) {
	for _, execution := range executions {
		for name, u := range unjudgedAccounts {
			t.Run(execution+" "+name, func(t *testing.T) {
				env, adapter := u.holdBroadcast(t, execution)
				owner := env.SiteActor(t, u.email)
				params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(u.workspace), BroadcastID: eid(u.broadcast)}

				held, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

				require.NoError(t, err)
				assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonSettingsUnusable), held.HoldReason)
				waiting := adapter.sent()
				assert.Empty(t, waiting, "held, not sent")
			})
		}
	}
}

func TestSiteConnectionsUpdateReleasesWhatUnusableSettingsHeld(t *testing.T) {
	for _, execution := range executions {
		for name, u := range unjudgedAccounts {
			t.Run(execution+" "+name, func(t *testing.T) {
				env, adapter := u.holdBroadcast(t, execution)
				owner := env.SiteActor(t, u.email)
				params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(u.workspace), ConnectionID: eid(u.account)}
				form := fakeConnectionForm(gofakeit.New(1))
				form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"key": "second"}))

				_, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

				require.NoError(t, err)
				released := env.DeliverQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](env))
				require.NoError(t, released)
				broadcast, delivered := env.Unscoped.Broadcast.GetX(t.Context(), u.broadcast), adapter.sent()
				assert.Equal(t, sendstate.Sent, broadcast.SendState)
				assert.Equal(t, []string{u.reader}, delivered)
			})
		}
	}
}
