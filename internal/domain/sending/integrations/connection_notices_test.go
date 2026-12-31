package integrations_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The Owners of a Workspace are told when sending through a Connection stops, when its provider puts
// it on probation and when sending resumes without them (ADR 0327). The Notices are read as their
// recipients get them. Acme has one Owner beside an admin and a member; Doomed has two Owners.

// acmeSes is Acme's SES account, with a live Integration.
func acmeSes(t *testing.T, s *ent.Scoped) int64 {
	t.Helper()
	return accountOf(t, s, fixtures.IntegrationAcmeSesLiveID)
}

// reads stores what the provider of the Connection id said of the account.
func reads(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, id int64, quota messaging.Quota) {
	t.Helper()
	began := authorizationOf(t, s, id)
	// test writes: the reading is the operation under test: every caller asserts what it tells
	err := testhelper.Module[*connections.Module](env).RecordQuota(t.Context(), s, id, connections.RecordQuotaInput{Quota: quota, At: env.FixturesNow(), Authorization: began})
	require.NoError(t, err)
}

var (
	shutdown  = messaging.Quota{Enforcement: providers.EnforcementShutdown}
	probation = messaging.Quota{Enforcement: providers.EnforcementProbation}
	healthy   = messaging.Quota{}
)

// refused records that the provider refused the credentials the Integration id was just sent with.
func refused(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, id int64) {
	t.Helper()
	sentWith := reload(t, s, id)
	// test writes: the refusal of a send is the operation under test
	require.NoError(t, standing(env).RecordRefused(t.Context(), s, sentWith))
}

// senderRefused records that the provider refused the Integration id alone.
func senderRefused(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, id int64) {
	t.Helper()
	sentWith := reload(t, s, id)
	// test writes: the refusal of a send is the operation under test
	require.NoError(t, standing(env).RecordSenderRefused(t.Context(), s, sentWith))
}

// judged records what a manifest makes of the stored settings of the Connection id.
func judged(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, id int64, judgment connections.AccountJudgment) {
	t.Helper()
	err := env.Bus.WithinScopedTx(t.Context(), s, func(ts *ent.Scoped) error {
		// test writes: the judgment of the settings is the operation under test
		return testhelper.Module[*connections.Module](env).RecordJudgment(t.Context(), ts, id, judgment)
	})
	require.NoError(t, err)
}

var (
	unreadable = connections.StoppedBy(providers.SettingsUnreadable)
	invalid    = connections.StoppedBy(providers.SettingsInvalid)
	usable     = connections.AccountJudgment{}
)

func subjects(msgs []messaging.EmailMessage) []string {
	return lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.Subject })
}

func connectionName(t *testing.T, s *ent.Scoped, integrationID int64) string {
	t.Helper()
	return reload(t, s, integrationID).Edges.Connection.Name
}

func TestAStoppedAccountIsToldOnceToTheOwners(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	env.SES.SetQuota(shutdown)
	module := testhelper.Module[*integrations.EmailProvider](env)

	for range 11 {
		refreshQuota(t, module, s, fixtures.IntegrationAcmeSesLiveID)
	}

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(msgs))
	name := connectionName(t, s, fixtures.IntegrationAcmeSesLiveID)
	assert.Equal(t, "Action required: "+name+" stopped sending in Acme", msgs[0].Subject)
	assert.Contains(t, msgs[0].Text, "The provider has paused sending from this account")
	assert.Contains(t, msgs[0].Text, "Resolve the issue with the provider")
	assert.Contains(t, msgs[0].Text, env.AppURL+"/workspaces/1/settings/sending-providers/ses/accounts/")
}

func TestARefusalOfTheCredentialsIsToldOnce(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)

	for range 11 {
		refused(t, env, s, fixtures.IntegrationAcmeDefaultID)
	}

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Text, "The provider refused the connection's credentials or account")
	assert.Contains(t, msgs[0].Text, "Save working credentials")
}

// Another fault of settings already unusable is the same reason.
func TestUnusableSettingsAreToldOnce(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeDefaultID)

	for range 5 {
		judged(t, env, s, id, unreadable)
		judged(t, env, s, id, invalid)
	}

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Text, "cannot use the stored settings")
	assert.Contains(t, msgs[0].Text, "Enter the authorization again")
}

func TestARefusalOfOneIntegrationNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)

	for range 11 {
		senderRefused(t, env, s, fixtures.IntegrationAcmeDefaultID)
	}

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(msgs))
	name := reload(t, s, fixtures.IntegrationAcmeDefaultID).Name
	assert.Equal(t, "Action required: the sender "+name+" stopped sending in Acme", msgs[0].Subject)
	assert.Contains(t, msgs[0].Text, "refused the sender "+name+" of the connection")
}

func TestEveryOwnerIsTold(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.DoomedID)

	refused(t, env, s, fixtures.IntegrationDoomedDefaultID)

	to := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.ElementsMatch(t, []string{fixtures.DoomedOwnerEmail, fixtures.DoomedCoOwnerEmail}, to)
}

// Needs attention shows nothing of a paused Connection, so nothing of it is told.
func TestAPausedConnectionIsNotToldOf(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.DoomedID)
	id := int64(fixtures.ConnectionDoomedPausedID)

	reads(t, env, s, id, probation)
	reads(t, env, s, id, shutdown)
	refused(t, env, s, fixtures.IntegrationDoomedPausedID)
	senderRefused(t, env, s, fixtures.IntegrationDoomedPausedID)
	judged(t, env, s, id, unreadable)

	assert.Empty(t, env.SystemMail.Messages())
}

// A Connection with no enabled Integration is told of only for unusable settings (ADR 0349).
func TestAConnectionWithNoEnabledIntegrationIsToldOfUnusableSettingsOnly(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeSesNoAdapterID)

	reads(t, env, s, id, probation)
	reads(t, env, s, id, shutdown)
	reads(t, env, s, id, healthy)
	refused(t, env, s, fixtures.IntegrationAcmeSesNoAdapterID)
	senderRefused(t, env, s, fixtures.IntegrationAcmeSesNoAdapterID)
	before := env.SystemMail.Messages()
	judged(t, env, s, id, unreadable)

	assert.Empty(t, before)
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(env.SystemMail.Messages()))
}

func TestProbationIsToldOnceAndTheSandboxNot(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)

	reads(t, env, s, id, messaging.Quota{Sandbox: true})
	sandbox := env.SystemMail.Messages()
	reads(t, env, s, id, probation)
	reads(t, env, s, id, probation)

	assert.Empty(t, sandbox)
	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Subject, "under review")
	assert.Contains(t, msgs[0].Text, "Messages still go out")
}

func TestAStopTheProviderLiftsIsTold(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	name := connectionName(t, s, fixtures.IntegrationAcmeSesLiveID)
	reads(t, env, s, id, shutdown)
	env.SystemMail.Messages()

	reads(t, env, s, id, probation)
	reads(t, env, s, id, probation)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{
		"Action required: " + name + " stopped sending in Acme",
		name + " is sending again in Acme",
	}, subjects(msgs))
	assert.Contains(t, msgs[1].Text, "What was on hold for the connection goes out now")
	assert.Contains(t, msgs[1].Text, "has the account under review")
}

// A Connection that sent again and stops again is told of again.
func TestAStopAfterAResumptionIsToldAgain(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	name := connectionName(t, s, fixtures.IntegrationAcmeSesLiveID)

	reads(t, env, s, id, shutdown)
	env.SystemMail.Messages()
	reads(t, env, s, id, healthy)
	env.SystemMail.Messages()
	reads(t, env, s, id, shutdown)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{
		"Action required: " + name + " stopped sending in Acme",
		name + " is sending again in Acme",
		"Action required: " + name + " stopped sending in Acme",
	}, subjects(msgs))
	assert.NotContains(t, msgs[1].Text, "under review")
}

func TestSettingsReadAgainAreTold(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeDefaultID)
	name := connectionName(t, s, fixtures.IntegrationAcmeDefaultID)
	judged(t, env, s, id, unreadable)
	env.SystemMail.Messages()

	judged(t, env, s, id, usable)
	judged(t, env, s, id, usable)

	assert.Equal(t, []string{
		"Action required: " + name + " stopped sending in Acme",
		name + " is sending again in Acme",
	}, subjects(env.SystemMail.Messages()))
}

func TestASaveOfNewCredentialsIsNotTold(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeDefaultID)
	stopped := "Action required: " + connectionName(t, s, fixtures.IntegrationAcmeDefaultID) + " stopped sending in Acme"
	reads(t, env, s, id, shutdown)
	refused(t, env, s, fixtures.IntegrationAcmeDefaultID)
	judged(t, env, s, id, unreadable)
	told := subjects(env.SystemMail.Messages())

	newCredentials(t, env, s, id)

	// One Notice for each reason added, none for the end.
	assert.Equal(t, []string{stopped, stopped, stopped}, told)
	assert.Equal(t, told, subjects(env.SystemMail.Messages()))
}

func TestTheEndOfOneReasonWhileAnotherStandsIsNotTold(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	reads(t, env, s, id, shutdown)
	refused(t, env, s, fixtures.IntegrationAcmeSesLiveID)
	told := subjects(env.SystemMail.Messages())

	reads(t, env, s, id, healthy)

	assert.Equal(t, told, subjects(env.SystemMail.Messages()))
}

func TestAStopUndoneBeforeItIsSentIsNotSent(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeDefaultID)

	refused(t, env, s, fixtures.IntegrationAcmeDefaultID)
	newCredentials(t, env, s, id)

	assert.Empty(t, env.SystemMail.Messages())
}

func TestAFailedReadOfTheQuotaTellsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	env.SES.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))

	refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), s, fixtures.IntegrationAcmeSesLiveID)

	assert.Empty(t, env.SystemMail.Messages())
}

func TestEachStopIsCountedByProviderAndReason(t *testing.T) {
	metricstest.StartMetrics(t)
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)

	for range 3 {
		reads(t, env, s, acmeSes(t, s), shutdown)
		senderRefused(t, env, s, fixtures.IntegrationAcmeDefaultID)
	}

	scrape := metricstest.ScrapeMetrics(t)
	value := scrape.Reader(t)
	assert.InDelta(t, 1, value("connection_stops_total", map[string]string{"provider": "ses", "reason": string(holdreason.ProviderStopped)}), 0)
	assert.InDelta(t, 1, value("connection_stops_total", map[string]string{"provider": "smtp", "reason": string(holdreason.ProviderRefused)}), 0)
	workspaces := scrape.LabelValues(t, "workspace_id")
	assert.Empty(t, workspaces)
}

// Two readings at once find the same stop: the account's state is locked for each, so the second
// sees what the first stored, and one change is published.
func TestTwoReadingsAtOncePublishTheStopOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	began := authorizationOf(t, s, id)
	reading := func(name string) testhelper.Writer {
		return testhelper.Writer{Name: name, Run: func() error {
			// test writes: two readings at once are the operation under test
			return testhelper.Module[*connections.Module](env).RecordQuota(context.WithoutCancel(t.Context()), s, id,
				connections.RecordQuotaInput{Quota: shutdown, At: env.FixturesNow(), Authorization: began})
		}}
	}

	errs := env.QueueBehind(t, holdState(t, env, id), reading("first"), reading("second"))

	require.NoError(t, errs["first"])
	require.NoError(t, errs["second"])
	stops := testhelper.Queued[*sendingevents.ConnectionSendingStopped](t, env, sendingevents.NameConnectionSendingStopped)
	published := lo.Map(stops, func(e *sendingevents.ConnectionSendingStopped, _ int) int64 { return e.ConnectionID })
	assert.Equal(t, []int64{id}, published)
}

// Two reasons that end at once: the writer that comes second sees the first one gone, so the
// resumption is published, once.
func TestTwoReasonsEndingAtOncePublishTheResumption(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	reads(t, env, s, id, shutdown)
	judged(t, env, s, id, unreadable)
	require.NotEmpty(t, env.SystemMail.Messages(), "the Owners are told of the stops, so their end is published")
	ctx := context.WithoutCancel(t.Context())
	module := testhelper.Module[*connections.Module](env)

	began := authorizationOf(t, s, id)
	errs := env.QueueBehind(t, holdState(t, env, id),
		testhelper.Writer{Name: "reading", Run: func() error {
			// test writes: two ends at once are the operation under test
			return module.RecordQuota(ctx, s, id, connections.RecordQuotaInput{Quota: healthy, At: env.FixturesNow(), Authorization: began})
		}},
		testhelper.Writer{Name: "judgment", Run: func() error {
			return env.Bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
				// test writes: two ends at once are the operation under test
				return module.RecordJudgment(ctx, ts, id, usable)
			})
		}})

	require.NoError(t, errs["reading"])
	require.NoError(t, errs["judgment"])
	resumed := testhelper.Queued[*sendingevents.ConnectionSendingResumed](t, env, sendingevents.NameConnectionSendingResumed)
	published := lo.Map(resumed, func(e *sendingevents.ConnectionSendingResumed, _ int) int64 { return e.ConnectionID })
	assert.Equal(t, []int64{id}, published)
}

// authorizationOf is the sealed authorization of the Connection id, as a read of it begins with.
func authorizationOf(t *testing.T, s *ent.Scoped, id int64) string {
	t.Helper()
	row, err := s.Connection().Get(t.Context(), id)
	require.NoError(t, err)
	return row.AuthorizationEncrypted
}

func stateOfAccount(t *testing.T, s *ent.Scoped, id int64) *ent.ConnectionProviderState {
	t.Helper()
	state, err := s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionID(id)).Only(t.Context())
	require.NoError(t, err)
	return state
}

// holdState holds the provider state of the Connection id in a transaction until release.
func holdState(t *testing.T, env *testhelper.TestEnv, id int64) (release func()) {
	t.Helper()
	tx, err := env.DB.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	_, err = testhelper.UnscopedOf(tx.Client()).ConnectionProviderState.Query().Where(connectionproviderstate.ConnectionID(id)).ForUpdate().Only(t.Context())
	require.NoError(t, err)
	return func() { require.NoError(t, tx.Rollback()) }
}

// The Notice leads where the frontend's Needs attention does: an account that sends nothing is looked
// after among the integrations, whatever it is for.
func TestTheLinkOfADataSourceIsToItsPageAmongTheIntegrations(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)

	judged(t, env, s, fixtures.ConnectionAcmeShopifyID, unreadable)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Text, env.AppURL+"/workspaces/1/settings/integrations/shopify/connections/985002\n")
}

func TestTheLinkOfAnAdPlatformIsToItsPageAmongTheIntegrations(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider((&integrationstest.AdPlatform{}).Provider()))
	s := env.DB.Scoped(fixtures.DoomedID)

	judged(t, env, s, fixtures.ConnectionDoomedAdsID, unreadable)

	msgs := env.SystemMail.Messages()
	to := testhelper.MailRecipients(msgs)
	require.ElementsMatch(t, []string{fixtures.DoomedOwnerEmail, fixtures.DoomedCoOwnerEmail}, to)
	assert.Contains(t, msgs[0].Text, env.AppURL+"/workspaces/902100/settings/integrations/fixture-ad-platform/connections/4062001\n")
}

// roleless lists the Ad platform with no role at all, as one whose only Capability the app does not
// know yet.
type roleless struct{ *integrationexecutor.Registry }

func (r roleless) ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	manifests, err := r.Registry.ListProviders(ctx)
	for _, manifest := range manifests {
		manifest.AdAudiences = nil
	}
	return manifests, err
}

func TestTheLinkOfAnAccountWithNoRoleIsToItsPageAmongTheIntegrations(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register((&integrationstest.AdPlatform{}).Provider()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(roleless{registry}))
	s := env.DB.Scoped(fixtures.DoomedID)

	judged(t, env, s, fixtures.ConnectionDoomedAdsID, unreadable)

	msgs := env.SystemMail.Messages()
	require.NotEmpty(t, msgs)
	assert.Contains(t, msgs[0].Text, env.AppURL+"/workspaces/902100/settings/integrations/fixture-ad-platform/connections/4062001\n")
}

// The catalog says nothing of a Provider it no longer lists, so the page is by the Connection's own
// senders, one turned off included.
func TestTheLinkOfAnAccountWhoseProviderIsNotListedIsByItsSenders(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(integrationexecutor.NewRegistry()))
	acme, doomed := env.DB.Scoped(fixtures.AcmeID), env.DB.Scoped(fixtures.DoomedID)
	sending := accountOf(t, acme, fixtures.IntegrationAcmeSesNoAdapterID)

	judged(t, env, acme, sending, unreadable)
	judged(t, env, doomed, fixtures.ConnectionDoomedAdsID, unreadable)

	texts := strings.Join(lo.Map(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.Text }), "\n")
	assert.Contains(t, texts, fmt.Sprintf("%s/workspaces/1/settings/sending-providers/ses/accounts/%d\n", env.AppURL, sending))
	assert.Contains(t, texts, env.AppURL+"/workspaces/902100/settings/integrations/fixture-ad-platform/connections/4062001\n")
}

func TestAConnectionThatSendsNothingIsNotSaidToHaveStoppedSending(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)

	judged(t, env, s, fixtures.ConnectionAcmeShopifyID, unreadable)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{"Action required: Acme Shopify store needs attention in Acme"}, subjects(msgs))
	assert.NotContains(t, msgs[0].Text, "Sending")
	assert.NotContains(t, msgs[0].Text, "on hold")
}

func TestARefusalOfOneIntegrationIsWordedOfTheIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	name := reload(t, s, fixtures.IntegrationAcmeDefaultID).Name

	senderRefused(t, env, s, fixtures.IntegrationAcmeDefaultID)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{"Action required: the sender " + name + " stopped sending in Acme"}, subjects(msgs))
	assert.True(t, strings.HasPrefix(msgs[0].Text, "The provider refused the sender "+name+" of the connection "))
	assert.NotContains(t, msgs[0].Text, "not affected")
	assert.NotContains(t, msgs[0].Text, "ail ")
}

// A Workspace cannot save the credentials of a Managed Connection the operator keeps to themselves.
func TestAManagedConnectionsOwnersAreSentToTheOperator(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.GlobexID)

	judged(t, env, s, fixtures.ConnectionGlobexVonageID, unreadable)

	msgs := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(msgs))
	assert.Contains(t, msgs[0].Text, "operator-managed: ask your instance operator")
	assert.NotContains(t, msgs[0].Text, "Enter the authorization again")
}

// An answer about the account the credentials before named says nothing of the new ones.
func TestAnAnswerReadBeforeNewCredentialsIsDropped(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	before := stateOfAccount(t, s, id)
	require.Nil(t, before.ProviderQuotaCheckedAt, "no quota is stored yet")
	env.SES.SetQuota(shutdown)
	replaceCredentialsDuringTheRead(t, env, s, id)

	refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), s, fixtures.IntegrationAcmeSesLiveID)

	assert.Empty(t, env.SystemMail.Messages())
	after := stateOfAccount(t, s, id)
	assert.Nil(t, after.ProviderEnforcement)
}

// The credentials before failed to read the quota, which says nothing of the new ones.
func TestAFailedReadBeforeNewCredentialsIsDropped(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	env.SES.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))
	replaceCredentialsDuringTheRead(t, env, s, id)

	refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), s, fixtures.IntegrationAcmeSesLiveID)

	after := stateOfAccount(t, s, id)
	assert.Nil(t, after.ProviderQuotaFailedAt)
	assert.Nil(t, after.ProviderQuotaCheckedAt)
}

// replaceCredentialsDuringTheRead saves new credentials of the Connection id while the next read of
// its account waits for its answer.
func replaceCredentialsDuringTheRead(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, id int64) {
	t.Helper()
	env.SES.OnAccountCheck(func() {
		env.SES.OnAccountCheck(nil) // The save checks the account itself.
		conn, err := s.Connection().Get(t.Context(), id)
		require.NoError(t, err)
		// test writes: the save of new credentials while the old ones are read is the operation under test
		_, err = testhelper.Module[*integrations.Module](env).UpdateConnection(t.Context(), s, id,
			connections.UpdateInput{Name: conn.Name, Authorization: map[string]string{"secretAccessKey": "replaced"}})
		require.NoError(t, err)
	})
}

// Other writes of the Connection's state land beside a read, such as the setup of the account's
// callback address after a save: the answer is of the same credentials and is stored.
func TestAnAnswerIsStoredBesideAnotherWriteOfTheState(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	env.SES.SetQuota(messaging.Quota{PerDay: new(500)})
	env.SES.OnAccountCheck(func() {
		// test writes: the write beside the read is the operation under test
		err := testhelper.Module[*connections.Module](env).RecordAccountCallback(t.Context(), s, id, providers.AccountCallbackRegistered)
		require.NoError(t, err)
	})

	refreshQuota(t, testhelper.Module[*integrations.EmailProvider](env), s, fixtures.IntegrationAcmeSesLiveID)

	stored := stateOfAccount(t, s, id)
	assert.Equal(t, new(500), stored.ProviderMaxPerDay)
}

// A Notice handled late tells of its own stop only, not of the one that took its place.
func TestAStopDelayedPastAnotherRefusalIsSentOnce(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := accountOf(t, s, fixtures.IntegrationAcmeDefaultID)

	refused(t, env, s, fixtures.IntegrationAcmeDefaultID)
	newCredentials(t, env, s, id)
	refused(t, env, s, fixtures.IntegrationAcmeDefaultID)

	to := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, to)
}

// The resumption is true of settings read again on an account the provider only reviews, and of a
// Connection one of whose Integrations is still refused.
func TestTheResumptionPromisesNoMoreThanIsTrue(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := acmeSes(t, s)
	reads(t, env, s, id, probation)
	judged(t, env, s, id, unreadable)
	senderRefused(t, env, s, fixtures.IntegrationAcmeSesLiveID)
	env.SystemMail.Messages()

	judged(t, env, s, id, usable)

	msgs := env.SystemMail.Messages()
	resumed := msgs[len(msgs)-1]
	assert.Contains(t, resumed.Text, "A sender the provider refused on its own stays on hold")
	assert.Contains(t, resumed.Text, "the provider may stop the account.")
}

func TestADeletedConnectionIsNotToldOf(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.ConnectionAcmeDeletedID)

	reads(t, env, s, id, shutdown)
	judged(t, env, s, id, unreadable)

	assert.Empty(t, env.SystemMail.Messages())
}

func TestAFailedReadDuringAStopNeitherEndsNorRepeatsIt(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	env.SES.SetQuota(shutdown)
	module := testhelper.Module[*integrations.EmailProvider](env)
	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesLiveID)
	told := subjects(env.SystemMail.Messages())
	env.SES.SetQuotaErr(errors.New("AccessDenied: ses:GetSendQuota"))

	refreshQuota(t, module, s, fixtures.IntegrationAcmeSesLiveID)

	assert.Equal(t, told, subjects(env.SystemMail.Messages()))
}
