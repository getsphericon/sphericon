package site_test

import (
	"context"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// translatingMail is the VersionedMail adapter with a test's hand in its translations: before answers
// in place of the adapter when it returns anything.
type translatingMail struct {
	*integrationstest.VersionedMail

	before func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error)
}

func (p *translatingMail) Provider() providerexec.Provider {
	provider := p.VersionedMail.Provider()
	provider.Settings = p
	return provider
}

func (p *translatingMail) MigrateSettings(ctx context.Context, req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	if p.before != nil {
		if out, err := p.before(req); out != nil || err != nil {
			return out, err
		}
	}
	return p.VersionedMail.MigrateSettings(ctx, req)
}

// translating makes the app that writes version 2 the one the apps reach, its translations in the
// test's hand.
func (a *versionedApps) translating() *translatingMail {
	adapter := &translatingMail{VersionedMail: integrationstest.NewVersionedMail(2)}
	a.run(adapter.Provider())
	return adapter
}

// sweep runs the background job over the stored settings.
func (a *versionedApps) sweep() {
	a.t.Helper()
	a.env.EnqueueJob(a.t, jobs.SweepConnectionSettingsArgs{})
	a.env.PerformEnqueuedJobs(a.t, jobs.SweepConnectionSettingsArgs{})
}

// judged is what the frontend shows of an account's stored settings: their version and what is wrong with them.
type judged struct {
	version int32
	fault   siteapi.ConnectionSettingsFault
}

// judgedAccounts are the accounts the frontend lists as they are judged, by their key.
func judgedAccounts(accounts []siteapi.ConnectionResource) map[siteapi.EntityID]judged {
	return lo.SliceToMap(accounts, func(row siteapi.ConnectionResource) (siteapi.EntityID, judged) {
		return row.ID, judged{row.SettingsVersion, row.Standing.SettingsFault.Or("")}
	})
}

func TestActivatingAManifestChangesNoConnection(t *testing.T) {
	for name, adapter := range map[string]providerexec.Provider{
		"that reads the older version": integrationstest.NewVersionedMail(2).Provider(),
		"that reads the newest alone":  readsOnlyNewest{integrationstest.NewVersionedMail(2)}.Provider(),
	} {
		t.Run(name, func(t *testing.T) {
			apps := newVersionedApps(t, false)
			apps.declare(adapter)
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteID)}

			read, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), read.SettingsVersion)
			assertSettingsFault(t, "", read.Standing)
			assert.Empty(t, apps.active.Availability(integrationstest.VersionedMailProviderID))
		})
	}
}

func TestSettingsSweepRewritesEveryOlderAccount(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			adapter := apps.app(2)
			apps.sweep()
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.GazetteID)}

			accounts, err := owner.SiteConnectionsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, map[siteapi.EntityID]judged{
				eid(fixtures.ConnectionGazetteID): {2, ""}, eid(fixtures.ConnectionGazetteOffersID): {2, ""}, eid(fixtures.ConnectionGazetteStoppedID): {2, ""},
			}, judgedAccounts(accounts))
			sender := apps.sender(fixtures.GazetteID, fixtures.IntegrationGazetteOffersID)
			assert.Equal(t, map[string]string{"mailbox": "offers@mail.acme.com", "byline": "Acme Offers", "pool": "shared"}, sender.Config.Generic.Values)
			deliveries := adapter.Deliveries()
			assert.Empty(t, deliveries, "the job sends nothing")
		})
	}
}

// A message that goes out while the job translates its account is sent with the settings of before.
func TestSettingsSweepLetsTheAccountSendMeanwhile(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			apps := newVersionedApps(t, route == "remote")
			adapter := apps.translating()
			api, form := receiptOf(t, apps.env, fixtures.GazetteID)

			var sent *externalapi.MessageResource
			var err error
			adapter.before = func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
				adapter.before = nil
				// test writes: the send is the operation under test.
				sent, err = api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})
				return nil, nil
			}
			apps.sweep()

			require.NoError(t, err)
			require.NotNil(t, sent, "the job translated the account")
			assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
			deliveries, version := adapter.Deliveries(), apps.storedVersion(fixtures.ConnectionGazetteID)
			assert.Equal(t, []integrationstest.VersionedDelivery{versionedDelivery(1, "first-key")}, deliveries)
			assert.Equal(t, uint32(2), version)
		})
	}
}

// After the job, and after a rollback whose own job leaves the newer rows as they are, the account sends.
func TestSettingsSweepLeavesAnAccountThatSends(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		for name, releases := range map[string][]uint32{"the newer release": {2}, "the older one, rolled back to": {2, 1}} {
			t.Run(route+" "+name, func(t *testing.T) {
				apps := newVersionedApps(t, route == "remote")
				var adapter *integrationstest.VersionedMail
				for _, release := range releases {
					adapter = apps.app(release)
					apps.sweep()
				}
				api, form := receiptOf(t, apps.env, fixtures.GazetteID)

				// test writes: the send is the operation under test.
				sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

				require.NoError(t, err)
				assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
				deliveries, version := adapter.Deliveries(), apps.storedVersion(fixtures.ConnectionGazetteID)
				assert.Equal(t, []integrationstest.VersionedDelivery{versionedDelivery(2, "first-key")}, deliveries)
				assert.Equal(t, uint32(2), version)
			})
		}
	}
}

func TestSettingsSweepKeepsAnEditSavedMeanwhile(t *testing.T) {
	for name, tc := range map[string]struct {
		edit        func(*versionedApps) error
		key, byline string
	}{
		"authorization": {func(a *versionedApps) error {
			// test writes: a sequence under test, an edit in the middle of the job's rewrite.
			_, err := testhelper.Module[*integrations.Module](a.env).UpdateConnection(a.t.Context(), scoped.New(a.env.DB, fixtures.GazetteID), fixtures.ConnectionGazetteID,
				connections.UpdateInput{Name: "Gazette account", Authorization: providercatalog.Fields{Secrets: map[string]string{"apiKey": "second-key"}}})
			return err
		}, "second-key", "Acme Gazette"},
		"sender": {func(a *versionedApps) error {
			account := int64(fixtures.ConnectionGazetteID)
			// test writes: a sequence under test, an edit in the middle of the job's rewrite.
			_, err := testhelper.Module[*integrations.Module](a.env).Update(a.t.Context(), scoped.New(a.env.DB, fixtures.GazetteID), fixtures.IntegrationGazetteID,
				integrations.UpdateInput{Config: patch.Set(integrations.ConfigInput{Generic: &integrations.GenericConfig{
					ProviderID: integrationstest.VersionedMailProviderID, ConnectionID: &account, Channel: channels.Email,
					Values: map[string]string{"mailbox": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared"},
				}})})
			return err
		}, "first-key", "Acme Weekly"},
	} {
		t.Run(name, func(t *testing.T) {
			apps := newVersionedApps(t, false)
			adapter := apps.translating()
			var edited error
			adapter.before = func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
				adapter.before = nil
				edited = tc.edit(apps)
				return nil, nil
			}
			apps.sweep()
			require.NoError(t, edited)
			api, form := receiptOf(t, apps.env, fixtures.GazetteID)

			// test writes: the send is the operation under test.
			sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
			deliveries, version := adapter.Deliveries(), apps.storedVersion(fixtures.ConnectionGazetteID)
			assert.Equal(t, []integrationstest.VersionedDelivery{versionedDelivery(2, tc.key)}, deliveries)
			assert.Equal(t, uint32(2), version)
			sender := apps.sender(fixtures.GazetteID, fixtures.IntegrationGazetteID)
			assert.Equal(t, tc.byline, sender.Config.Generic.Values["byline"])
		})
	}
}

func TestSettingsSweepStopsOnlyTheAccountItCannotTranslate(t *testing.T) {
	apps := newVersionedApps(t, false)
	apps.translating().before = refusesKey("other-key")
	apps.sweep()
	owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
	params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.GazetteID)}

	accounts, err := owner.SiteConnectionsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, map[siteapi.EntityID]judged{
		eid(fixtures.ConnectionGazetteID):        {2, ""},
		eid(fixtures.ConnectionGazetteOffersID):  {1, siteapi.ConnectionSettingsFaultInvalid},
		eid(fixtures.ConnectionGazetteStoppedID): {2, ""},
	}, judgedAccounts(accounts))
}

// refusesKey is an adapter that cannot translate the settings with the key.
func refusesKey(key string) func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	return func(req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
		if req.GetSettings()["key"] == key {
			return &v1.MigrateSettingsResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}}, nil
		}
		return nil, nil
	}
}

// deafExecutor declares its manifests and answers no translation, as one that went away does.
type deafExecutor struct{ providerexec.Executor }

func (deafExecutor) MigrateSettings(context.Context, *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	return nil, status.Error(codes.Unavailable, "no connection")
}

// silentExecutors are the ways an executor gives no translation for now.
var silentExecutors = map[string]func(*versionedApps){
	"temporarily unavailable": func(a *versionedApps) {
		a.translating().before = func(*v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
			return &v1.MigrateSettingsResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
		}
	},
	"unreachable": func(a *versionedApps) {
		registry := integrationexecutor.NewRegistry()
		require.NoError(a.t, registry.Register(integrationstest.NewVersionedMail(2).Provider()))
		router, err := providerexecutor.New(integrationexecutor.NewRegistry(),
			map[string]providerexec.Executor{"remote": deafExecutor{integrationstest.Remote(a.t, registry)}},
			providerexecutor.Policy{Now: time.Now, Routes: map[string]string{integrationstest.VersionedMailProviderID: "remote"}})
		require.NoError(a.t, err)
		a.active.Router = router
	},
}

func TestSettingsSweepSaysNothingOfARowItsExecutorDoesNotAnswerFor(t *testing.T) {
	for name, answer := range silentExecutors {
		t.Run(name, func(t *testing.T) {
			apps := newVersionedApps(t, false)
			answer(apps)
			apps.sweep()
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteID)}

			read, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), read.SettingsVersion)
			assertSettingsFault(t, "", read.Standing)
		})
	}
}

func TestSettingsSweepRewritesTheRowOnceItsExecutorAnswers(t *testing.T) {
	for name, answer := range silentExecutors {
		t.Run(name, func(t *testing.T) {
			apps := newVersionedApps(t, false)
			answer(apps)
			apps.sweep()
			apps.app(2)
			apps.sweep()
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.GazetteID), ConnectionID: eid(fixtures.ConnectionGazetteID)}

			read, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, int32(2), read.SettingsVersion)
			assertSettingsFault(t, "", read.Standing)
		})
	}
}

// stopSweep cancels the job between two accounts, as a stop of the app cancels it.
func (a *versionedApps) stopSweep(adapter *translatingMail, key string) error {
	a.t.Helper()
	ctx, stop := context.WithCancel(a.t.Context())
	defer stop()
	adapter.before = func(req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
		if req.GetSettings()["key"] == key {
			stop()
		}
		return nil, nil
	}
	// test writes: a sequence under test, the job stopped in the middle and then run again.
	return settingsJudge(a.env, a.env.Cipher, a.active).ReviewSettings(ctx, a.env.Unscoped)
}

func TestSettingsSweepStoppedInTheMiddleGoesOnWithWhatIsLeft(t *testing.T) {
	for name, tc := range map[string]struct {
		goOn int
		want map[siteapi.EntityID]judged
	}{
		"stopped": {0, map[siteapi.EntityID]judged{
			eid(fixtures.ConnectionGazetteID):        {2, ""},
			eid(fixtures.ConnectionGazetteOffersID):  {1, ""},
			eid(fixtures.ConnectionGazetteStoppedID): {1, siteapi.ConnectionSettingsFaultUnsupportedVersion},
		}},
		"run again": {1, map[siteapi.EntityID]judged{
			eid(fixtures.ConnectionGazetteID): {2, ""}, eid(fixtures.ConnectionGazetteOffersID): {2, ""}, eid(fixtures.ConnectionGazetteStoppedID): {2, ""},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			apps := newVersionedApps(t, false)
			adapter := apps.translating()
			stopped := apps.stopSweep(adapter, "other-key")
			require.ErrorIs(t, stopped, context.Canceled)
			adapter.before = nil
			for range tc.goOn {
				apps.sweep()
			}
			owner := apps.env.SiteActor(t, fixtures.GazetteOwnerEmail)
			params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.GazetteID)}

			accounts, err := owner.SiteConnectionsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, judgedAccounts(accounts))
		})
	}
}

// A pass over rows it has nothing to write to opens no transaction: it would take one of the
// Instance for every Connection, and the module here has none to give.
func TestSettingsSweepOpensNoTransactionWhenNothingChanged(t *testing.T) {
	s := newSwitched(t)
	catalog := testhelper.Module[*providercatalog.Module](s.env)
	accounts := connections.New(connections.Deps{Cipher: s.env.Cipher, Catalog: catalog, Now: time.Now, Executor: s.active})
	senders := integrations.New(nil, s.env.Cipher, accounts, catalog, time.Now, integrations.Config{})

	// test writes: the background job over settings already judged is the operation under test.
	err := senders.ReviewSettings(t.Context(), s.env.Unscoped)

	require.NoError(t, err)
	after := storedSenders(t, s.env, fixtures.SwitchedID, fixtures.ConnectionSwitchedID)
	assert.Equal(t, s.before, after)
}
