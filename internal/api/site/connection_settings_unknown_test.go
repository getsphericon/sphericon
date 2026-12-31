package site_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// extendedMail is the VersionedMail adapter of one settings version, in the release that knows the
// optional fields added without raising it, or in the one before. It keeps what each call was given.
type extendedMail struct {
	*integrationstest.VersionedMail

	extended bool
	mu       sync.Mutex
	sends    []*v1.SendEmailRequest
	checks   []*v1.CheckConnectionRequest
}

func (p *extendedMail) Provider() providerexec.Provider {
	provider := p.VersionedMail.Provider()
	provider.Manifest = p.Manifest()
	provider.Connection, provider.Email = p, p
	return provider
}

func (p *extendedMail) Manifest() *v1.ProviderManifest {
	manifest := p.VersionedMail.Manifest()
	if p.extended {
		add := func(schema, field string) string {
			return strings.Replace(schema, `"properties":{`, `"properties":{"`+field+`":{"type":"string"},`, 1)
		}
		manifest.AccountSchemaJson = add(manifest.GetAccountSchemaJson(), "region")
		use := v1.Capability_CAPABILITY_EMAIL_SEND.String()
		manifest.UseSchemasJson[use] = add(manifest.GetUseSchemasJson()[use], "footer")
	}
	return manifest
}

func (p *extendedMail) SendEmail(ctx context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	p.mu.Lock()
	p.sends = append(p.sends, req)
	p.mu.Unlock()
	return p.VersionedMail.SendEmail(ctx, req)
}

func (p *extendedMail) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	p.mu.Lock()
	p.checks = append(p.checks, req)
	p.mu.Unlock()
	return p.VersionedMail.CheckConnection(ctx, req)
}

// release makes the app of one settings version that knows the optional fields, or not, the one reached.
func (a *versionedApps) release(extended bool) *extendedMail {
	a.t.Helper()
	adapter := &extendedMail{VersionedMail: integrationstest.NewVersionedMail(1), extended: extended}
	a.run(adapter.Provider())
	return adapter
}

// send sends one message and returns what the adapter was given to deliver it with.
func (a *versionedApps) send(adapter *extendedMail) *v1.SendEmailRequest {
	a.t.Helper()
	a.assertSends(adapter.VersionedMail, versionedDelivery(1, a.sentKey))
	return adapter.sends[len(adapter.sends)-1]
}

// Replicas of two releases, and a rollback by one, serve the same account: an optional field one of
// them added raises no version, and the other neither stops the account over it nor loses it (ADR 0349).
func TestAnOlderReleaseKeepsAFieldItDoesNotKnow(t *testing.T) {
	for _, route := range []string{"embedded", "remote"} {
		t.Run(route, func(t *testing.T) {
			ctx := t.Context()
			apps := newVersionedApps(t, route == "remote")
			apps.release(true)
			input := firstSenderOf(integrationstest.VersionedMailProviderID, siteapi.IntegrationChannelEmail,
				siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared", "footer": "Acme Inc"})
			input.Value.IsDefault = siteapi.NewOptBool(true)
			// test writes: the account the newer release saves with its optional fields.
			account, err := apps.owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
				ProviderID: integrationstest.VersionedMailProviderID, Name: "Gazette account",
				Authorization: siteapi.ConnectionSettings{"server": "eu", "key": "first-key", "region": "north"}, Sender: input,
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
			require.NoError(t, err)

			older := apps.release(false)
			apps.sweep()
			apps.assertStored(account.ID, 1, "")

			apps.sentKey = "first-key"
			sent := apps.send(older)
			assert.Equal(t, "north", sent.GetAccount().GetCredentials().GetValues()["region"], "stored settings pass through as they are")
			assert.Equal(t, "Acme Inc", sent.GetSettings()["footer"])

			report, err := apps.owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: account.ID})
			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			checked := older.checks[len(older.checks)-1]
			assert.Equal(t, "north", checked.GetAccount().GetCredentials().GetValues()["region"])

			_, config := apps.sender(account.ID)
			assert.Equal(t, siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Gazette", "pool": "shared"},
				config.Values, "the form shows the fields its release knows")
			apps.saveSender(account.ID, siteapi.SiteSenderValues{"byline": "Acme Weekly"})
			// test writes: the authorization the older release saves over the newer one's.
			_, err = apps.owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
				Name: "Gazette account", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"key": "second-key"}),
			}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: account.ID})
			require.NoError(t, err)

			// What a Member submits is checked against the release that takes it.
			// test writes: the refused edits are the operation under test.
			_, err = apps.owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
				Name: "Gazette account", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"region": "south"}),
			}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: account.ID})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			row, config := apps.sender(account.ID)
			values := siteapi.SiteSenderValues{"from": versionedSenderAddress, "byline": "Acme Weekly", "pool": "shared", "footer": "Other"}
			edit := genericEmailSender(integrationstest.VersionedMailProviderID, account.ID, "")
			edit.Values = values
			// test writes: the refused edit is the operation under test.
			_, err = apps.owner.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
				Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(edit)},
			}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: acme(), IntegrationID: row.ID})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)

			newer := apps.release(true)
			apps.sweep()
			apps.assertStored(account.ID, 1, "")
			apps.sentKey = "second-key"
			sent = apps.send(newer)
			assert.Equal(t, "north", sent.GetAccount().GetCredentials().GetValues()["region"])
			assert.Equal(t, "Acme Inc", sent.GetSettings()["footer"])
			_, config = apps.sender(account.ID)
			assert.Equal(t, "Acme Inc", config.Values["footer"])
			assert.Equal(t, "Acme Weekly", config.Values["byline"])
		})
	}
}

// A subscription's parameters are stored settings too: one an older release does not know is no fault.
func TestAnOlderReleaseDoesNotStopASubscriptionParameterItDoesNotKnow(t *testing.T) {
	d := newSubscriptionDesk(t, "embedded", testhelper.Committed())
	d.subscribe("ticket-closed")
	older := d.desk.Manifest()
	older.DataSource.SubscriptionTopics[0].ParametersSchemaJson = `{"type":"object","additionalProperties":false,"properties":{}}`

	// test writes: the background job of the older release is the operation under test.
	review(t.Context(), t, d.env, d.env.Cipher, testhelper.RunningOnly(t, older))

	read, err := d.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
	assertSettingsFault(t, "", read.Standing)
}

func TestAnOlderReleaseEditsASubscriptionAroundAParameterItDoesNotKnow(t *testing.T) {
	ctx := t.Context()
	d := newSubscriptionDesk(t, "embedded", testhelper.Committed())
	d.subscribe("ticket-closed")
	saved := d.env.Unscoped.ConnectionTopicSubscription.Query().
		Where(connectiontopicsubscription.TopicID("ticket-closed")).OnlyX(ctx)
	// test writes: the parameter a release of the same version saved is the state under test.
	require.NoError(t, d.env.Unscoped.ConnectionTopicSubscription.UpdateOne(saved).
		SetParameters(map[string]string{"queue": "general", "tier": "gold"}).Exec(ctx))

	// test writes: the older release's edit of the subscription is the operation under test.
	changed, err := d.owner.SiteConnectionsPutTopicSubscription(ctx,
		&siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "priority"}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: d.connection, TopicID: "ticket-closed"})
	require.NoError(t, err)

	assert.Equal(t, siteapi.TopicSubscriptionStateActive, changed.State)
	kept := d.env.Unscoped.ConnectionTopicSubscription.GetX(ctx, saved.ID)
	assert.Equal(t, map[string]string{"queue": "priority", "tier": "gold"}, kept.Parameters)
}
