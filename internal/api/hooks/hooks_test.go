package hooks_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/kernel/origin"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integrationkeyrotation"
	"github.com/getsphericon/sphericon/ent/suppression"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// hookClock is the instant the hook believes it is, and the one requests are signed at.
var hookClock = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

const (
	secretA = "secret-A0123456789"
	secretB = "secret-B0123456789"
)

func setupHooks(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }))
}

func postFeedback(t *testing.T, env *testhelper.TestEnv, key, secret, body string) *httptest.ResponseRecorder {
	t.Helper()
	return postEvent(t, env, key, "hook", secret, body)
}

// wireJSON is v as the JSON a Provider sends.
func wireJSON(v any) string { return string(lo.Must(json.Marshal(v))) }

func failureBody(id, destination string, hard bool) string {
	return feedbackBounce(id, destination, "", "", hard)
}

func suppressed(t *testing.T, env *testhelper.TestEnv, email string) bool {
	t.Helper()
	ok, err := env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.AcmeID), suppression.Destination(email), suppression.LiftedAtIsNil()).
		Exist(t.Context())
	require.NoError(t, err)
	return ok
}

func TestHookOfAnUnknownKeyIsNotFound(t *testing.T) {
	env := setupHooks(t)

	rec := postFeedback(t, env, "omik_does_not_exist", secretA, failureBody("evt_1", "a@example.com", true))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	failures := failuresFor(t, env, "a@example.com")
	assert.Empty(t, failures)
}

// A Workspace in its deletion window takes no new data (ADR 0043): its hook answers 404 and
// publishes nothing.
func TestHookOfADeletedWorkspaceIsNotFound(t *testing.T) {
	env := setupHooks(t)
	body := failureBody("evt_1", fixtures.ContactDoomedEmail, true)

	rec := postFeedback(t, env, fixtures.IntegrationDoomedGenericIngestKey, secretA, body)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	failures := failuresFor(t, env, fixtures.ContactDoomedEmail)
	assert.Empty(t, failures)
}

// A restored Workspace's hook answers again.
func TestHookOfARestoredWorkspaceAnswersAgain(t *testing.T) {
	env := setupHooks(t)
	env.RestoreDoomed(t) // test writes: the restore is what lifts the refusal, and that is what the test checks

	rec := postFeedback(t, env, fixtures.IntegrationDoomedGenericIngestKey, secretA, failureBody("evt_1", fixtures.ContactDoomedEmail, true))

	assert.Equal(t, http.StatusOK, rec.Code)
	failures := failuresFor(t, env, fixtures.ContactDoomedEmail)
	actions := deliveryActions(failures)
	assert.Equal(t, []string{systemevent.EmailBounced}, actions)
}

// An Integration accepts only its own secret: a callback signed for one Integration of the
// Workspace is refused at the other's URL, and changes nothing.
func TestAnIntegrationRefusesTheSecretOfAnother(t *testing.T) {
	for _, tc := range []struct{ name, key, secret string }{
		{"A's at B", fixtures.IntegrationAcmeGenericBIngestKey, secretA},
		{"B's at A", fixtures.IntegrationAcmeGenericAIngestKey, secretB},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			body := failureBody("evt_1", strings.ToUpper(fixtures.ContactAliceEmail), true)

			rec := postFeedback(t, env, tc.key, tc.secret, body)

			assert.Equal(t, http.StatusForbidden, rec.Code)
			failures := failuresFor(t, env, fixtures.ContactAliceEmail)
			assert.Empty(t, failures)
		})
	}
}

// Independent Integrations can receive the same provider event id: what is recorded is told apart
// by the Integration.
func TestAnIntegrationRecordsABounceUnderItsOwnIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, key, secret string
		integrationID     int64
	}{
		{"A", fixtures.IntegrationAcmeGenericAIngestKey, secretA, fixtures.IntegrationAcmeGenericAID},
		{"B", fixtures.IntegrationAcmeGenericBIngestKey, secretB, fixtures.IntegrationAcmeGenericBID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)
			body := failureBody("evt_1", strings.ToUpper(fixtures.ContactAliceEmail), true)

			rec := postFeedback(t, env, tc.key, tc.secret, body)

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, fixtures.ContactAliceEmail)
			dedupIDs := lo.Map(got, func(event sendingevents.MessageDelivery, _ int) string { return event.DedupID })
			require.Equal(t, []string{fmt.Sprintf("email:%d:evt_1/%s", tc.integrationID, events.RecipientKey(fixtures.ContactAliceEmail))}, dedupIDs)
			assert.Equal(t, systemevent.EmailBounced, got[0].Action)
			assert.Equal(t, systemevent.BounceKindHard, got[0].BounceKind)
			assert.EqualValues(t, fixtures.ContactAliceID, got[0].ContactID)
			assert.Equal(t, "ses", got[0].Provider, "the Provider the Integration sends through")
			assert.Equal(t, "codebasics.dev", got[0].SendingDomain)
		})
	}
}

func TestHookRefusesAnUnsignedRequest(t *testing.T) {
	env := setupHooks(t)
	unsigned := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(fixtures.IntegrationAcmeGenericAIngestKey).String(), strings.NewReader(failureBody("evt_1", "a@example.com", true)))

	rec := env.Serve(unsigned)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	failures := failuresFor(t, env, "a@example.com")
	assert.Empty(t, failures)
}

// Correctly signed, but not JSON: the provider's to fix, not retried.
func TestHookRefusesAnUnreadableRequest(t *testing.T) {
	env := setupHooks(t)

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "not json")

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
}

// A valid request with nothing the adapter handles is accepted, so the provider does not
// disable the endpoint, and publishes nothing.
func TestHookAcceptsAValidRequestWithNothingToHandle(t *testing.T) {
	env := setupHooks(t)

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, sesEvent("Open", "ignored", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
}

// A Delivery notice its adapter says is about a message of another Channel is the adapter's mistake
// on an email Integration: it is accepted and records nothing, while the email notice beside it
// still counts.
// A malformed Delivery notice fails the adapter: the request is verified, so the fault is the
// adapter's, and nothing of it is recorded.
// A hard bounce suppresses; a soft one is still published (the deliverability rates read
// it) and never suppresses.
func TestHookSuppressesAHardBounceAndOnlyRecordsASoftOne(t *testing.T) {
	for _, tc := range []struct {
		name       string
		hard       bool
		kind       string
		suppressed bool
	}{{"hard", true, "hard", true}, {"soft", false, "soft", false}} {
		t.Run(tc.name, func(t *testing.T) {
			env := setupHooks(t)

			rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, failureBody("evt_1", "a@example.com", tc.hard))

			require.Equal(t, http.StatusOK, rec.Code)
			got := failuresFor(t, env, "a@example.com")
			actions := deliveryActions(got)
			isSuppressed := suppressed(t, env, "a@example.com")
			require.Equal(t, []string{systemevent.EmailBounced}, actions)
			assert.Equal(t, tc.kind, string(got[0].BounceKind))
			assert.Equal(t, tc.suppressed, isSuppressed)
		})
	}
}

// A hard bounce for a destination whose Suppression was lifted suppresses it anew.
func TestHookSuppressesALiftedDestinationAgain(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeGenericAIngestKey

	bounce := postFeedback(t, env, key, secretA, failureBody("evt_again", fixtures.ContactLiftedEmail, true))
	require.Equal(t, http.StatusOK, bounce.Code)

	active, err := env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.AcmeID), suppression.Destination(fixtures.ContactLiftedEmail), suppression.LiftedAtIsNil()).
		Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactLiftedEmail, active.Destination)
	assert.Nil(t, active.LiftedAt)
}

// A callback whose fact was already taken (a receipt of fixtures/event_receipts.yml) has no effect:
// no Event, no Suppression, no count.
func TestHookRedeliveryHasTheEffectOfOnce(t *testing.T) {
	env := setupHooks(t)
	metricstest.StartMetrics(t)
	body := failureBody("evt_taken", fixtures.ContactAliceEmail, true)

	repeated := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)

	require.Equal(t, http.StatusOK, repeated.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	scrape := metricstest.ScrapeMetrics(t)
	assert.Empty(t, failures)
	assert.False(t, addressSuppressed)
	assert.NotContains(t, string(scrape), "email_send_outcomes_total{")
}

// updateParams are an edit of the Integration on its current ETag (ADR 0222).
func updateParams(t *testing.T, env *testhelper.TestEnv, id int64) externalapi.IntegrationsUpdateParams {
	t.Helper()
	return externalapi.IntegrationsUpdateParams{
		IntegrationID: testhelper.EID[externalapi.EntityID](id), IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, id)),
	}
}

// inboundSettingsOf is the stored settings the hook checks a callback of the Integration against.
func inboundSettingsOf(t *testing.T, env *testhelper.TestEnv, id int64) string {
	t.Helper()
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	settings, err := env.Cipher.Decrypt(row.InboundSettingsEncrypted)
	require.NoError(t, err)
	return string(settings)
}

func feedbackInput(secret string) externalapi.OptNilInboundInput {
	return externalapi.NewOptNilInboundInput(externalapi.InboundInput{
		Adapter: "eventPublishing", Values: externalapi.InboundValues{"user": "hook"},
		Secrets: testhelper.ExternalSecrets(map[string]string{"password": secret}),
	})
}

func retiringOf(t *testing.T, r *externalapi.IntegrationResource) []string {
	t.Helper()
	require.False(t, r.Inbound.Null)
	return r.Inbound.Value.SecretsRetiring
}

// Rotating a secret keeps the old value valid until it is retired, and no read returns either
// value.
func TestRotatingASecretKeepsTheOldOneValidUntilItIsRetired(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	rotated := "rotated-0123456789"
	form := &externalapi.UpdateIntegrationInput{Inbound: feedbackInput(rotated)}
	params := updateParams(t, env, id)

	// test writes: saving the inbound settings is the operation under test
	res, err := c.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	retiring := retiringOf(t, &res.Response)
	answered := wireJSON(res.Response)
	stored := inboundSettingsOf(t, env, id)
	assert.Equal(t, []string{"password"}, retiring)
	assert.NotContains(t, answered, rotated)
	assert.NotContains(t, answered, secretA)
	assert.JSONEq(t, `{"values":{"user":"hook"},"secrets":{"password":{"current":"rotated-0123456789","retiring":"secret-A0123456789"}}}`, stored)
}

// A Key rotation moves the Integration to a new hook URL at once and keeps the previous one for 24
// hours (ADR 0344).
func TestRotatingTheKeyMovesTheHookURL(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	old := fixtures.IntegrationAcmeGenericAIngestKey
	params := externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeGenericAID)}

	// test writes: the Key rotation is the operation under test
	got, err := c.IntegrationKeyRotationsCreate(t.Context(), params)

	require.NoError(t, err)
	hookURL := got.Integration.HookURL
	require.Contains(t, hookURL, "/hooks/omik_", hookURL)
	assert.NotContains(t, hookURL, old, hookURL)
	assert.NotEmpty(t, got.ID)
	assert.True(t, hookClock.Equal(time.Time(got.StartedAt)))
	assert.True(t, hookClock.Add(24*time.Hour).Equal(time.Time(got.PreviousKeyExpiresAt)))
	key := ingestKeyOf(t, env, fixtures.IntegrationAcmeGenericAID)
	previous := previousKeysOf(t, env, fixtures.IntegrationAcmeGenericAID)
	assert.True(t, strings.HasSuffix(hookURL, "/"+key), "the stored key is the one of the answered URL")
	assert.Equal(t, []string{old}, previous)
}

// Relayworks' Integration rotated its key at the hooks' clock: a second rotation during the
// overlap is refused.
func TestARotationInsideTheOverlapIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock.Add(time.Hour) }))
	owner := env.SiteActor(t, fixtures.RelayworksOwnerEmail)
	params := siteapi.SiteIntegrationsCreateKeyRotationParams{
		WorkspaceID:   testhelper.EID[siteapi.EntityID](fixtures.RelayworksID),
		IntegrationID: testhelper.EID[siteapi.EntityID](fixtures.IntegrationRelayworksRotatingID),
	}

	// test writes: the Key rotation is the operation under test
	_, err := owner.SiteIntegrationsCreateKeyRotation(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	key := ingestKeyOf(t, env, fixtures.IntegrationRelayworksRotatingID)
	previous := previousKeysOf(t, env, fixtures.IntegrationRelayworksRotatingID)
	assert.Equal(t, fixtures.IntegrationRelayworksRotatingIngestKey, key)
	assert.Equal(t, []string{"omik_test_rotated_integrationrelayworks"}, previous)
}

// A rotation is allowed again once the overlap of Relayworks' earlier one has ended.
func TestARotationAfterTheOverlapIsAllowed(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock.Add(25 * time.Hour) }))
	owner := env.SiteActor(t, fixtures.RelayworksOwnerEmail)
	params := siteapi.SiteIntegrationsCreateKeyRotationParams{
		WorkspaceID:   testhelper.EID[siteapi.EntityID](fixtures.RelayworksID),
		IntegrationID: testhelper.EID[siteapi.EntityID](fixtures.IntegrationRelayworksRotatingID),
	}

	// test writes: the Key rotation is the operation under test
	_, err := owner.SiteIntegrationsCreateKeyRotation(t.Context(), params)

	require.NoError(t, err)
	key := ingestKeyOf(t, env, fixtures.IntegrationRelayworksRotatingID)
	previous := previousKeysOf(t, env, fixtures.IntegrationRelayworksRotatingID)
	assert.NotEqual(t, fixtures.IntegrationRelayworksRotatingIngestKey, key)
	assert.Contains(t, previous, fixtures.IntegrationRelayworksRotatingIngestKey)
}

// Both URLs read callbacks during the overlap, only the new one after it.
func TestTheKeyBeforeARotationReadsCallbacksForTheOverlapOnly(t *testing.T) {
	end := hookClock.Add(24 * time.Hour)
	for _, tc := range []struct {
		name, key string
		at        time.Time
		status    int
		recorded  []string
	}{
		{"the previous key inside the overlap", "omik_test_rotated_integrationrelayworks", end.Add(-time.Millisecond), http.StatusOK, []string{systemevent.EmailBounced}},
		{"the new key inside the overlap", fixtures.IntegrationRelayworksRotatingIngestKey, end.Add(-time.Millisecond), http.StatusOK, []string{systemevent.EmailBounced}},
		{"the previous key after it", "omik_test_rotated_integrationrelayworks", end, http.StatusNotFound, nil},
		{"the new key after it", fixtures.IntegrationRelayworksRotatingIngestKey, end, http.StatusOK, []string{systemevent.EmailBounced}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return tc.at }))

			rec := postFeedback(t, env, tc.key, secretA, failureBody("evt_1", "a@example.com", true))

			assert.Equal(t, tc.status, rec.Code)
			failures := failuresFor(t, env, "a@example.com")
			actions := deliveryActions(failures)
			assert.ElementsMatch(t, tc.recorded, actions)
		})
	}
}

// Settings the adapter does not accept are refused, and so is an adapter the provider does not take.
func TestIntegrationInboundSettingsAreValidatedByTheAdapter(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	form := &externalapi.UpdateIntegrationInput{Inbound: externalapi.NewOptNilInboundInput(externalapi.InboundInput{Adapter: "telegram", Values: externalapi.InboundValues{}})}
	params := updateParams(t, env, id)
	before := inboundSettingsOf(t, env, id)

	// test writes: saving the inbound settings is the operation under test
	_, err := c.IntegrationsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := inboundSettingsOf(t, env, id)
	assert.Equal(t, before, after)
}

// adapterChanges are what the Audit log says happened to Integrations' Inbound adapters, and holds
// no secret of.
func adapterChanges(t *testing.T, env *testhelper.TestEnv) []any {
	t.Helper()
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.NotContains(t, wireJSON(entries), secretA)
	return lo.FilterMap(entries, func(e *events.AuditEntry, _ int) (any, bool) {
		return e.Diff["inbound_adapter"], e.Diff["inbound_adapter"] != nil
	})
}

// Removing the adapter keeps nothing of its settings, so choosing it again carries nothing over.
func TestRemovingAnAdapterDropsItsSettings(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	form := &externalapi.UpdateIntegrationInput{Inbound: externalapi.OptNilInboundInput{Set: true, Null: true}}
	params := updateParams(t, env, id)

	// test writes: saving the inbound settings is the operation under test
	res, err := c.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, res.Response.Inbound.Null)
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	changes := adapterChanges(t, env)
	assert.Empty(t, row.InboundSettingsEncrypted)
	assert.Equal(t, []any{map[string]any{"from": "eventPublishing", "to": nil}}, changes)
}

// Choosing an adapter needs its settings in full, secret included.
func TestChoosingAnAdapterWithoutItsSecretIsRefused(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeSesNoAdapterID)
	form := &externalapi.UpdateIntegrationInput{Inbound: feedbackInput("")}
	params := updateParams(t, env, id)

	// test writes: saving the inbound settings is the operation under test
	_, err := c.IntegrationsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Nil(t, row.InboundAdapter)
}

func TestChoosingAnAdapterStoresItsSettingsAndIsAudited(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeSesNoAdapterID)
	form := &externalapi.UpdateIntegrationInput{Inbound: feedbackInput(secretA)}
	params := updateParams(t, env, id)

	// test writes: saving the inbound settings is the operation under test
	res, err := c.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "eventPublishing", res.Response.Inbound.Value.Adapter)
	stored := inboundSettingsOf(t, env, id)
	changes := adapterChanges(t, env)
	assert.JSONEq(t, `{"values":{"user":"hook"},"secrets":{"password":{"current":"secret-A0123456789"}}}`, stored)
	assert.Equal(t, []any{map[string]any{"from": nil, "to": "eventPublishing"}}, changes)
}

// An SMTP Integration with no Inbound adapter receives nothing.
func TestAnIntegrationWithNoAdapterTakesNoCallback(t *testing.T) {
	env := setupHooks(t)

	rec := postFeedback(t, env, fixtures.IntegrationAcmeDefaultIngestKey, secretA, failureBody("evt_1", "a@example.com", true))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
}

// Rotating a secret is audited, and the secret never reaches the log.
func TestRotatingASecretIsAuditedWithoutTheSecret(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	rotated := "audited-0123456789"
	form := &externalapi.UpdateIntegrationInput{Inbound: feedbackInput(rotated)}
	params := updateParams(t, env, fixtures.IntegrationAcmeGenericAID)

	// test writes: saving the inbound settings is the operation under test
	_, err := c.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	logged := wireJSON(entries)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	diffs := lo.Map(entries, func(e *events.AuditEntry, _ int) any { return e.Diff["inbound_settings_encrypted"] })
	assert.Equal(t, []auditaction.Action{"integration.update"}, actions)
	assert.Equal(t, []any{"changed"}, diffs, "the entry says only that the settings changed")
	assert.NotContains(t, logged, rotated)
	assert.NotContains(t, logged, secretA)
}

// The hook URL rides the read of an Integration.
func TestAReadOfAnIntegrationCarriesItsHookURL(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	params := externalapi.IntegrationsGetParams{IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeGenericAID)}

	got, err := c.IntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(got.Response.HookURL, paths.HookEndpoint.Link(fixtures.IntegrationAcmeGenericAIngestKey).String()), got.Response.HookURL)
	assert.Equal(t, "eventPublishing", got.Response.Inbound.Value.Adapter, "the Integration reads with SES event publishing")
}

func TestTheListOfIntegrationsCarriesEachHookURL(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)

	list, err := c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{})

	require.NoError(t, err)
	rows, err := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(fixtures.AcmeID), integration.DiscardedAtIsNil()).All(t.Context())
	require.NoError(t, err)
	want := lo.SliceToMap(rows, func(r *ent.Integration) (externalapi.EntityID, string) {
		return testhelper.EID[externalapi.EntityID](r.ID), paths.HookEndpoint.Link(r.IngestKey).On(origin.Origin(env.AppURL))
	})
	got := lo.SliceToMap(list.Items, func(item externalapi.IntegrationResource) (externalapi.EntityID, string) {
		return item.ID, item.HookURL
	})
	require.Contains(t, got, testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeGenericAID))
	assert.Equal(t, want, got)
}

func ingestKeyOf(t *testing.T, env *testhelper.TestEnv, id int64) string {
	t.Helper()
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	return row.IngestKey
}

// previousKeysOf are the keys the Integration's rotations replaced, oldest rotation first.
func previousKeysOf(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	rows, err := env.Unscoped.IntegrationKeyRotation.Query().
		Where(integrationkeyrotation.IntegrationID(id)).Order(ent.Asc(integrationkeyrotation.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.IntegrationKeyRotation, _ int) string { return r.PreviousIngestKey })
}

// queuedNames are the names of every Event the requests of the test queued.
func queuedNames(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(env.QueuedEvents(t), func(e events.DomainEvent, _ int) string { return e.EventName() })
}
