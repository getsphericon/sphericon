package hooks_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/suppression"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The hook over HTTP, on the committed Integrations of Acme that read their callbacks with
// the generic adapter (ADR 0254). Every case posts a signed request to a hook URL and asserts
// what it left behind: the response, the published events, Suppression.

// hookClock is the instant the hook believes it is, and the one requests are signed at.
var hookClock = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// The secrets of the two generic Integrations in fixtures/integrations.yml: whsec_ and the
// base64 of a plain string, which is how the fixture spells them.
var (
	secretA = testhelper.SigningSecret("secret-A0123456789")
	secretB = testhelper.SigningSecret("secret-B0123456789")
)

func setupHooks(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }))
}

// signedPost posts body to the hook of key, signed with secret as Standard Webhooks does.
func signedPost(t *testing.T, env *testhelper.TestEnv, key, secret, id, body string) *httptest.ResponseRecorder {
	t.Helper()
	return signedPostAt(t, env, hookClock, key, secret, id, body)
}

func signedPostAt(t *testing.T, env *testhelper.TestEnv, at time.Time, key, secret, id, body string) *httptest.ResponseRecorder {
	t.Helper()
	wh, err := standardwebhooks.NewWebhook(secret)
	require.NoError(t, err)
	sig, err := wh.Sign(id, at, []byte(body))
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hooks/"+key, strings.NewReader(body))
	req.Header.Set("Webhook-Id", id)
	req.Header.Set("Webhook-Timestamp", strconv.FormatInt(at.Unix(), 10))
	req.Header.Set("Webhook-Signature", sig)
	return env.Serve(req)
}

func failureBody(id, destination string, hard bool) string {
	return `{"id":"` + id + `","destination":"` + destination + `","kind":"bounce","hard":` + strconv.FormatBool(hard) + `,"sending_domain":"Codebasics.dev"}`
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

	rec := signedPost(t, env, "omik_does_not_exist", secretA, "msg_1", failureBody("evt_1", "a@example.com", true))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	failures := failuresFor(t, env, "a@example.com")
	assert.Empty(t, failures)
}

// A Workspace in its deletion window takes no new data (ADR 0043): its hook answers 404 and
// publishes nothing, and answers again once the Workspace is restored.
func TestHookOfADeletedWorkspaceIsNotFound(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationDoomedGenericIngestKey
	body := `{"id":"evt_1","destination":"` + fixtures.ContactDoomedEmail + `","kind":"bounce","hard":true,"sending_domain":"` + fixtures.SendingDomainDoomedDomain + `"}`

	deleted := signedPost(t, env, key, secretA, "msg_1", body)
	assert.Equal(t, http.StatusNotFound, deleted.Code)
	failures := failuresFor(t, env, fixtures.ContactDoomedEmail)
	assert.Empty(t, failures)

	env.RestoreDoomed(t) // test writes: the restore is what lifts the refusal, and that is what the test checks
	restored := signedPost(t, env, key, secretA, "msg_1", body)
	assert.Equal(t, http.StatusOK, restored.Code)
}

// An Integration accepts only its own secret: a callback signed for one Integration of the
// Workspace is refused at the other's URL, and changes nothing.
func TestTwoIntegrationsOfAWorkspaceEachAcceptOnlyTheirOwnSecret(t *testing.T) {
	env := setupHooks(t)
	body := failureBody("evt_1", strings.ToUpper(fixtures.ContactAliceEmail), true)

	aAtB := signedPost(t, env, fixtures.IntegrationAcmeGenericBIngestKey, secretA, "msg_1", body)
	assert.Equal(t, http.StatusForbidden, aAtB.Code)
	bAtA := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretB, "msg_1", body)
	assert.Equal(t, http.StatusForbidden, bAtA.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)

	acceptedA := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg_1", body)
	require.Equal(t, http.StatusOK, acceptedA.Code)
	// Independent Integrations can receive the same provider event id.
	acceptedB := signedPost(t, env, fixtures.IntegrationAcmeGenericBIngestKey, secretB, "msg_2", body)
	require.Equal(t, http.StatusOK, acceptedB.Code)
	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	dedupIDs := lo.Map(got, func(event sendingevents.EmailDelivery, _ int) string { return event.DedupID })
	require.ElementsMatch(t, []string{
		fmt.Sprintf("email:%d:evt_1/%s", fixtures.IntegrationAcmeGenericAID, fixtures.ContactAliceEmail),
		fmt.Sprintf("email:%d:evt_1/%s", fixtures.IntegrationAcmeGenericBID, fixtures.ContactAliceEmail),
	}, dedupIDs)
	for _, f := range got {
		assert.Equal(t, systemevent.EmailBounced, f.Action)
		assert.Equal(t, systemevent.BounceKindHard, f.BounceKind)
		assert.EqualValues(t, fixtures.ContactAliceID, f.ContactID)
		assert.Equal(t, "generic", f.Provider, "the adapter's name is the provider")
		assert.Equal(t, "codebasics.dev", f.SendingDomain)
	}
}

func TestHookRefusesAnUnsignedOrUnreadableRequest(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeGenericAIngestKey

	unsigned := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hooks/"+key, strings.NewReader(failureBody("evt_1", "a@example.com", true)))
	rec := env.Serve(unsigned)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	// Correctly signed, but not JSON: the provider's to fix, not retried.
	malformed := signedPost(t, env, key, secretA, "msg_1", "not json")
	assert.Equal(t, http.StatusBadRequest, malformed.Code)

	failures := failuresFor(t, env, "a@example.com")
	assert.Empty(t, failures)
}

// A valid request with nothing the adapter handles is accepted, so the provider does not
// disable the endpoint, and publishes nothing.
func TestHookAcceptsAValidRequestWithNothingToHandle(t *testing.T) {
	env := setupHooks(t)

	rec := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg_1", `[]`)

	assert.Equal(t, http.StatusOK, rec.Code)
	queued := env.QueuedEvents(t, deliveryNames...)
	assert.Empty(t, queued)
}

// A Delivery notice its adapter says is about a message of another Channel is the adapter's mistake
// on an email Integration: it is accepted and records nothing, while the email notice beside it
// still counts.
func TestAnEmailIntegrationRecordsNothingOfADeliveryNoticeOnAnotherChannel(t *testing.T) {
	env := setupHooks(t)
	body := `[{"id":"evt_1","channel":"sms","destination":"+14155552671","kind":"bounce","hard":true,"status":"undelivered","error_code":"30003"},` +
		failureBody("evt_2", fixtures.ContactAliceEmail, true) + `]`

	rec := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg_1", body)

	assert.Equal(t, http.StatusOK, rec.Code)
	deliveries := testhelper.Queued[*sendingevents.EmailDelivery](t, env, deliveryNames...)
	recipients := lo.Map(deliveries, func(event *sendingevents.EmailDelivery, _ int) string { return event.Email })
	require.Equal(t, []string{fixtures.ContactAliceEmail}, recipients)
	assert.Equal(t, systemevent.EmailBounced, deliveries[0].Action)
}

// A malformed Delivery notice fails the adapter: the request is verified, so the fault is the
// adapter's, and nothing of it is recorded.
func TestAMalformedDeliveryNoticeIsRefusedAndRecordsNothing(t *testing.T) {
	env := setupHooks(t)
	bodies := map[string]string{
		"an invalid enhanced status code":         `[{"id":"evt_1","destination":"a@example.com","kind":"bounce","status_code":"452"}]`,
		"a Delivery notice that names no address": `[{"id":"evt_1","destination":"not an address","kind":"bounce"}]`,
		"a valid notice beside a malformed one":   `[{"id":"evt_4","destination":"a@example.com","kind":"bounce"},{"id":"evt_5","destination":"","kind":"bounce"}]`,
	}
	for name, body := range bodies {
		rec := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg_"+name, body)

		assert.Equal(t, http.StatusInternalServerError, rec.Code, name)
	}
	queued := env.QueuedEvents(t)
	assert.Empty(t, queued)
}

// A hard bounce suppresses; a soft one is still published (the deliverability rates read
// it) and never suppresses.
func TestHookSuppressesAHardBounceAndOnlyRecordsASoftOne(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeGenericAIngestKey

	hardBounce := signedPost(t, env, key, secretA, "msg_1", failureBody("evt_hard", "hard@example.com", true))
	require.Equal(t, http.StatusOK, hardBounce.Code)
	softBounce := signedPost(t, env, key, secretA, "msg_2", failureBody("evt_soft", "soft@example.com", false))
	require.Equal(t, http.StatusOK, softBounce.Code)

	soft := failuresFor(t, env, "soft@example.com")
	actions := deliveryActions(soft)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	assert.Equal(t, systemevent.BounceKindSoft, soft[0].BounceKind)

	hardSuppressed := suppressed(t, env, "hard@example.com")
	assert.True(t, hardSuppressed)
	softSuppressed := suppressed(t, env, "soft@example.com")
	assert.False(t, softSuppressed)
}

func TestGenericBounceUsesFirstEnhancedStatusCodeUnlessTheAdapterSuppliesOne(t *testing.T) {
	env := setupHooks(t)
	body := `[
        {"id":"first","kind":"bounce","destination":"first@example.com","reason":"host [4.2.2.1]: 452 4.7.10 then 4.2.2"},
        {"id":"explicit","kind":"bounce","destination":"explicit@example.com","status_code":"4.1.0","reason":"452 4.2.2"}
    ]`
	rec := signedPost(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, "msg_codes", body)
	require.Equal(t, http.StatusOK, rec.Code)
	for address, want := range map[string]string{"first@example.com": "4.7.10", "explicit@example.com": "4.1.0"} {
		got := failuresFor(t, env, address)
		actions := deliveryActions(got)
		require.Equal(t, []string{systemevent.EmailBounced}, actions)
		assert.Equal(t, want, got[0].StatusCode)
	}
}

// A hard bounce for a destination whose Suppression was lifted suppresses it anew.
func TestHookSuppressesALiftedDestinationAgain(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeGenericAIngestKey

	bounce := signedPost(t, env, key, secretA, "msg_1", failureBody("evt_again", fixtures.ContactLiftedEmail, true))
	require.Equal(t, http.StatusOK, bounce.Code)

	active, err := env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.AcmeID), suppression.Destination(fixtures.ContactLiftedEmail), suppression.LiftedAtIsNil()).
		Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactLiftedEmail, active.Destination)
	assert.Nil(t, active.LiftedAt)
}

// The same callback delivered twice has the effect of once: one persisted event, one
// Suppression, one count.
func TestHookRedeliveryHasTheEffectOfOnce(t *testing.T) {
	env := setupHooks(t)
	metricstest.StartMetrics(t)
	key := fixtures.IntegrationAcmeGenericAIngestKey
	body := failureBody("evt_1", fixtures.ContactAliceEmail, true)

	initial := signedPost(t, env, key, secretA, "msg_1", body)
	require.Equal(t, http.StatusOK, initial.Code)
	repeated := signedPost(t, env, key, secretA, "msg_1", body)
	require.Equal(t, http.StatusOK, repeated.Code)

	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(failures)
	assert.Equal(t, []string{systemevent.EmailBounced}, actions)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, addressSuppressed)
	scrape := metricstest.ScrapeMetrics(t)
	bounces := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "generic", "status": "bounce"})
	assert.InDelta(t, 1, bounces, 0)
}

func updateIntegration(t *testing.T, c *externalapi.Client, id int64, update *externalapi.UpdateIntegrationInput) *externalapi.IntegrationResource {
	t.Helper()
	// An edit names the ETag of the read it was made on (ADR 0222), so the client reads the Integration first.
	read, err := c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{ID: testhelper.EID[externalapi.EntityId](id)})
	require.NoError(t, err)
	// test writes: callers assert its response, the hook's answer, or its Audit entry
	out, err := c.IntegrationsUpdate(t.Context(), update, externalapi.IntegrationsUpdateParams{ID: testhelper.EID[externalapi.EntityId](id), IfMatch: read.ETag})
	require.NoError(t, err)
	return &out.Response
}

// genericInput is the generic adapter with this signing secret, declaring no extra kind of notice.
func genericInput(secret string) externalapi.OptNilInboundInput {
	return externalapi.NewOptNilInboundInput(externalapi.InboundInput{OneOf: externalapi.NewGenericInboundInputInboundInputSum(externalapi.GenericInboundInput{
		Adapter: externalapi.GenericInboundInputAdapterGeneric, Secret: externalapi.KeptSecret(secret), Reports: []externalapi.GenericReport{},
	})})
}

// retiringOf is the secrets of the Integration's generic adapter that are rotating.
func retiringOf(t *testing.T, r *externalapi.IntegrationResource) []externalapi.GenericSecret {
	t.Helper()
	generic, ok := r.Inbound.Value.OneOf.GetGenericInboundResource()
	require.True(t, ok, "the Integration reads with the generic adapter")
	return generic.SecretsRetiring
}

// Rotating a secret keeps the old value valid until it is retired, then refuses it; no read
// returns either value.
func TestRotatingASecretKeepsTheOldOneValidUntilItIsRetired(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	key := fixtures.IntegrationAcmeGenericAIngestKey
	rotated := testhelper.SigningSecret("rotated-0123456789")

	read := updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{Inbound: genericInput(rotated)})
	retiring := retiringOf(t, read)
	assert.Equal(t, []externalapi.GenericSecret{externalapi.GenericSecretSecret}, retiring)
	raw, err := json.Marshal(read)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), rotated)
	assert.NotContains(t, string(raw), secretA)

	newSecret := signedPost(t, env, key, rotated, "msg_1", failureBody("evt_new", "new@example.com", true))
	assert.Equal(t, http.StatusOK, newSecret.Code)
	oldSecret := signedPost(t, env, key, secretA, "msg_2", failureBody("evt_old", "old@example.com", true))
	assert.Equal(t, http.StatusOK, oldSecret.Code)

	retired := updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{RetireSecrets: externalapi.NewOptBool(true)})
	retiringAfter := retiringOf(t, retired)
	assert.Empty(t, retiringAfter)
	current := signedPost(t, env, key, rotated, "msg_3", failureBody("evt_new2", "new2@example.com", true))
	assert.Equal(t, http.StatusOK, current.Code)
	expired := signedPost(t, env, key, secretA, "msg_4", failureBody("evt_old2", "old2@example.com", true))
	assert.Equal(t, http.StatusForbidden, expired.Code)
	failures := failuresFor(t, env, "old2@example.com")
	assert.Empty(t, failures)
}

// Regenerating the key invalidates the old URL; the new one works, with the same secret.
func TestRegeneratingTheKeyInvalidatesTheOldURL(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	old := fixtures.IntegrationAcmeGenericAIngestKey

	// test writes: regenerating the key is the operation under test: the old URL stops working
	got, err := c.IntegrationsRegenerateKey(t.Context(), externalapi.IntegrationsRegenerateKeyParams{ID: testhelper.EID[externalapi.EntityId](fixtures.IntegrationAcmeGenericAID)})
	require.NoError(t, err)
	hookURL := got.Response.HookUrl
	require.Contains(t, hookURL, "/hooks/omik_", hookURL)
	require.NotContains(t, hookURL, old)
	newKey := hookURL[strings.LastIndex(hookURL, "/")+1:]

	body := failureBody("evt_1", "a@example.com", true)
	oldURL := signedPost(t, env, old, secretA, "msg_1", body)
	assert.Equal(t, http.StatusNotFound, oldURL.Code)
	newURL := signedPost(t, env, newKey, secretA, "msg_1", body)
	assert.Equal(t, http.StatusOK, newURL.Code)
}

// Settings the adapter does not accept are refused, and so is an adapter the provider does not take.
func TestIntegrationInboundSettingsAreValidatedByTheAdapter(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := testhelper.EID[externalapi.EntityId](fixtures.IntegrationAcmeGenericAID)

	for name, in := range map[string]externalapi.UpdateIntegrationInput{
		"a secret that is not a signing secret": {Inbound: genericInput("not-a-signing-secret")},
		"an adapter the provider does not take": {Inbound: externalapi.NewOptNilInboundInput(externalapi.InboundInput{OneOf: externalapi.NewTwilioInboundInputInboundInputSum(externalapi.TwilioInboundInput{
			Adapter: externalapi.TwilioInboundInputAdapterTwilio, AuthToken: externalapi.KeptSecret("mine"),
		})})},
	} {
		// test writes: the update the adapter refuses is the operation whose refusal is asserted
		_, err := c.IntegrationsUpdate(t.Context(), &in, externalapi.IntegrationsUpdateParams{ID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(id)))})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest, name)
	}
}

// Choosing an adapter carries nothing over from the last one: after the adapter is removed,
// choosing it again needs its settings in full, secret included, and the old URL goes quiet.
func TestChoosingAnAdapterAgainNeedsItsSettingsInFull(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	key := fixtures.IntegrationAcmeGenericAIngestKey

	removed := updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{Inbound: externalapi.OptNilInboundInput{Set: true, Null: true}})
	assert.True(t, removed.Inbound.Null)
	withoutAdapter := signedPost(t, env, key, secretA, "msg_1", failureBody("evt_1", "a@example.com", true))
	assert.Equal(t, http.StatusNotFound, withoutAdapter.Code,
		"an SMTP Integration with no Inbound adapter receives nothing")

	// test writes: choosing the removed adapter again without its secret is refused with 400
	_, err := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Inbound: genericInput("")},
		externalapi.IntegrationsUpdateParams{ID: testhelper.EID[externalapi.EntityId](id), IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, id))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{Inbound: genericInput(secretA)})
	withAdapter := signedPost(t, env, key, secretA, "msg_2", failureBody("evt_1", "a@example.com", true))
	assert.Equal(t, http.StatusOK, withAdapter.Code)

	// Both changes of the adapter are in the Audit log, the secret in neither.
	audit := lo.Map(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) *events.AuditEntry {
		raw, err := json.Marshal(e)
		require.NoError(t, err)
		assert.NotContains(t, string(raw), secretA)
		return e
	})
	adapterChanges := lo.Filter(audit, func(e *events.AuditEntry, _ int) bool { return e.Diff["inbound_adapter"] != nil })
	diffs := lo.Map(adapterChanges, func(e *events.AuditEntry, _ int) any { return e.Diff["inbound_adapter"] })
	assert.Equal(t, []any{map[string]any{"from": "generic", "to": nil}, map[string]any{"from": nil, "to": "generic"}}, diffs)
}

// Rotating a secret is audited, and the secret never reaches the log.
func TestRotatingASecretIsAuditedWithoutTheSecret(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	rotated := testhelper.SigningSecret("audited-0123456789")

	updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{Inbound: genericInput(rotated)})

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.NotEmpty(t, entries)
	for _, e := range entries {
		assert.Equal(t, "integration.update", e.Action)
		assert.Equal(t, "changed", e.Diff["inbound_settings_encrypted"], "the entry says only that the settings changed")
		raw, err := json.Marshal(e)
		require.NoError(t, err)
		assert.NotContains(t, string(raw), rotated)
		assert.NotContains(t, string(raw), secretA)
	}
}

// The hook URL rides every read of an Integration.
func TestEveryReadOfAnIntegrationCarriesItsHookURL(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)

	got, err := c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{ID: testhelper.EID[externalapi.EntityId](fixtures.IntegrationAcmeGenericAID)})
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(got.Response.HookUrl, "/hooks/"+fixtures.IntegrationAcmeGenericAIngestKey), got.Response.HookUrl)
	_, generic := got.Response.Inbound.Value.OneOf.GetGenericInboundResource()
	assert.True(t, generic, "the Integration reads with the generic adapter")

	list, err := c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	page := list
	for _, item := range page.Items {
		assert.Contains(t, item.HookUrl, "/hooks/omik_")
	}
}
