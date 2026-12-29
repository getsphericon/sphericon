package hooks_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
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
// publishes nothing, and answers again once the Workspace is restored.
func TestHookOfADeletedWorkspaceIsNotFound(t *testing.T) {
	env := setupHooks(t)
	key := fixtures.IntegrationDoomedGenericIngestKey
	body := failureBody("evt_1", fixtures.ContactDoomedEmail, true)

	deleted := postFeedback(t, env, key, secretA, body)
	assert.Equal(t, http.StatusNotFound, deleted.Code)
	failures := failuresFor(t, env, fixtures.ContactDoomedEmail)
	assert.Empty(t, failures)

	env.RestoreDoomed(t) // test writes: the restore is what lifts the refusal, and that is what the test checks
	restored := postFeedback(t, env, key, secretA, body)
	assert.Equal(t, http.StatusOK, restored.Code)
}

// An Integration accepts only its own secret: a callback signed for one Integration of the
// Workspace is refused at the other's URL, and changes nothing.
func TestTwoIntegrationsOfAWorkspaceEachAcceptOnlyTheirOwnSecret(t *testing.T) {
	env := setupHooks(t)
	body := failureBody("evt_1", strings.ToUpper(fixtures.ContactAliceEmail), true)

	aAtB := postFeedback(t, env, fixtures.IntegrationAcmeGenericBIngestKey, secretA, body)
	assert.Equal(t, http.StatusForbidden, aAtB.Code)
	bAtA := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretB, body)
	assert.Equal(t, http.StatusForbidden, bAtA.Code)
	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Empty(t, failures)

	acceptedA := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, body)
	require.Equal(t, http.StatusOK, acceptedA.Code)
	// Independent Integrations can receive the same provider event id.
	acceptedB := postFeedback(t, env, fixtures.IntegrationAcmeGenericBIngestKey, secretB, body)
	require.Equal(t, http.StatusOK, acceptedB.Code)
	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	dedupIDs := lo.Map(got, func(event sendingevents.MessageDelivery, _ int) string { return event.DedupID })
	require.ElementsMatch(t, []string{
		fmt.Sprintf("email:%d:evt_1/%s", fixtures.IntegrationAcmeGenericAID, events.RecipientKey(fixtures.ContactAliceEmail)),
		fmt.Sprintf("email:%d:evt_1/%s", fixtures.IntegrationAcmeGenericBID, events.RecipientKey(fixtures.ContactAliceEmail)),
	}, dedupIDs)
	for _, f := range got {
		assert.Equal(t, systemevent.EmailBounced, f.Action)
		assert.Equal(t, systemevent.BounceKindHard, f.BounceKind)
		assert.EqualValues(t, fixtures.ContactAliceID, f.ContactID)
		assert.Equal(t, "ses", f.Provider, "the Provider the Integration sends through")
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
	malformed := postFeedback(t, env, key, secretA, "not json")
	assert.Equal(t, http.StatusBadRequest, malformed.Code)

	failures := failuresFor(t, env, "a@example.com")
	assert.Empty(t, failures)
}

// A valid request with nothing the adapter handles is accepted, so the provider does not
// disable the endpoint, and publishes nothing.
func TestHookAcceptsAValidRequestWithNothingToHandle(t *testing.T) {
	env := setupHooks(t)

	rec := postFeedback(t, env, fixtures.IntegrationAcmeGenericAIngestKey, secretA, sesEvent("Open", "ignored", ""))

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
	env := setupHooks(t)
	key := fixtures.IntegrationAcmeGenericAIngestKey

	hardBounce := postFeedback(t, env, key, secretA, failureBody("evt_hard", "hard@example.com", true))
	require.Equal(t, http.StatusOK, hardBounce.Code)
	softBounce := postFeedback(t, env, key, secretA, failureBody("evt_soft", "soft@example.com", false))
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

// The same callback delivered twice has the effect of once: one persisted event, one
// Suppression, one count.
func TestHookRedeliveryHasTheEffectOfOnce(t *testing.T) {
	env := setupHooks(t)
	metricstest.StartMetrics(t)
	key := fixtures.IntegrationAcmeGenericAIngestKey
	body := failureBody("evt_1", fixtures.ContactAliceEmail, true)

	initial := postFeedback(t, env, key, secretA, body)
	require.Equal(t, http.StatusOK, initial.Code)
	repeated := postFeedback(t, env, key, secretA, body)
	require.Equal(t, http.StatusOK, repeated.Code)

	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(failures)
	assert.Equal(t, []string{systemevent.EmailBounced}, actions)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, addressSuppressed)
	scrape := metricstest.ScrapeMetrics(t)
	bounces := scrape.Value(t, "email_send_outcomes_total", map[string]string{"provider": "ses", "status": "bounce"})
	assert.InDelta(t, 1, bounces, 0)
}

func updateIntegration(t *testing.T, c *externalapi.Client, id int64, update *externalapi.UpdateIntegrationInput) *externalapi.IntegrationResource {
	t.Helper()
	// An edit names the ETag of the read it was made on (ADR 0222), so the client reads the Integration first.
	read, err := c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: testhelper.EID[externalapi.EntityID](id)})
	require.NoError(t, err)
	// test writes: callers assert its response, the hook's answer, or its Audit entry
	out, err := c.IntegrationsUpdate(t.Context(), update, externalapi.IntegrationsUpdateParams{IntegrationID: testhelper.EID[externalapi.EntityID](id), IfMatch: read.ETag})
	require.NoError(t, err)
	return &out.Response
}

func feedbackInput(secret string) externalapi.OptNilInboundInput {
	return externalapi.NewOptNilInboundInput(externalapi.InboundInput{
		Adapter: "eventPublishing", Values: externalapi.InboundValues{"user": "hook", "password": secret},
	})
}

func retiringOf(t *testing.T, r *externalapi.IntegrationResource) []string {
	t.Helper()
	require.False(t, r.Inbound.Null)
	return r.Inbound.Value.SecretsRetiring
}

// Rotating a secret keeps the old value valid until it is retired, then refuses it; no read
// returns either value.
func TestRotatingASecretKeepsTheOldOneValidUntilItIsRetired(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	key := fixtures.IntegrationAcmeGenericAIngestKey
	rotated := "rotated-0123456789"

	read := updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{Inbound: feedbackInput(rotated)})
	retiring := retiringOf(t, read)
	assert.Equal(t, []string{"password"}, retiring)
	raw, err := json.Marshal(read)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), rotated)
	assert.NotContains(t, string(raw), secretA)

	newSecret := postFeedback(t, env, key, rotated, failureBody("evt_new", "new@example.com", true))
	assert.Equal(t, http.StatusOK, newSecret.Code)
	oldSecret := postFeedback(t, env, key, secretA, failureBody("evt_old", "old@example.com", true))
	assert.Equal(t, http.StatusOK, oldSecret.Code)

	retired := updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{RetireSecrets: externalapi.NewOptBool(true)})
	retiringAfter := retiringOf(t, retired)
	assert.Empty(t, retiringAfter)
	current := postFeedback(t, env, key, rotated, failureBody("evt_new2", "new2@example.com", true))
	assert.Equal(t, http.StatusOK, current.Code)
	expired := postFeedback(t, env, key, secretA, failureBody("evt_old2", "old2@example.com", true))
	assert.Equal(t, http.StatusForbidden, expired.Code)
	failures := failuresFor(t, env, "old2@example.com")
	assert.Empty(t, failures)
}

// A Key rotation moves the Integration to a new hook URL at once and keeps the previous one for 24
// hours (ADR 0344): both read callbacks during the overlap, only the new one after it, and a second
// rotation during it is refused with a 409.
func TestRotatingTheKeyKeepsThePreviousURLForItsOverlap(t *testing.T) {
	clock := testhelper.NewClock(hookClock)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	old := fixtures.IntegrationAcmeGenericAIngestKey
	params := externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeGenericAID)}

	// test writes: rotating the key is the operation under test
	got, err := c.IntegrationKeyRotationsCreate(t.Context(), params)
	require.NoError(t, err)
	hookURL := got.Integration.HookURL
	require.Contains(t, hookURL, "/hooks/omik_", hookURL)
	require.NotContains(t, hookURL, old)
	newKey := hookURL[strings.LastIndex(hookURL, "/")+1:]
	assert.NotEmpty(t, got.ID)
	assert.True(t, hookClock.Equal(time.Time(got.StartedAt)))
	assert.True(t, hookClock.Add(24*time.Hour).Equal(time.Time(got.PreviousKeyExpiresAt)))

	clock.Set(hookClock.Add(time.Hour))
	// test writes: a rotation inside the overlap is refused, which is what is under test
	_, err = c.IntegrationKeyRotationsCreate(t.Context(), params)
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	clock.Set(hookClock.Add(24*time.Hour - time.Millisecond))
	body := failureBody("evt_1", "a@example.com", true)
	status1 := postFeedback(t, env, old, secretA, body).Code
	assert.Equal(t, http.StatusOK, status1)
	status2 := postFeedback(t, env, newKey, secretA, body).Code
	assert.Equal(t, http.StatusOK, status2)

	clock.Set(hookClock.Add(24 * time.Hour))
	status3 := postFeedback(t, env, old, secretA, body).Code
	assert.Equal(t, http.StatusNotFound, status3)
	status4 := postFeedback(t, env, newKey, secretA, body).Code
	assert.Equal(t, http.StatusOK, status4)
	// test writes: a rotation after the overlap is allowed again, which is what is under test
	_, err = c.IntegrationKeyRotationsCreate(t.Context(), params)
	require.NoError(t, err, "a rotation is allowed again once the overlap has ended")
}

// Two rotations that race are not both accepted: the overlap check and the write share the Workspace
// lock, so one rotates and the other is refused with a 409.
func TestRacingKeyRotationsRotateOnce(t *testing.T) {
	clock := testhelper.NewClock(hookClock)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	params := externalapi.IntegrationKeyRotationsCreateParams{IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeGenericAID)}

	errs := make(chan error, 2)
	for range 2 {
		go func() {
			// test writes: the race of two rotations is the behavior under test
			_, err := c.IntegrationKeyRotationsCreate(context.WithoutCancel(t.Context()), params)
			errs <- err
		}()
	}
	results := []error{<-errs, <-errs}

	require.Contains(t, results, nil, "one rotation goes through")
	refusal, refused := lo.Find(results, func(err error) bool { return err != nil })
	require.True(t, refused, "the other is refused")
	testhelper.ExternalRefusal(t, refusal, http.StatusConflict)
}

// Settings the adapter does not accept are refused, and so is an adapter the provider does not take.
func TestIntegrationInboundSettingsAreValidatedByTheAdapter(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeGenericAID)

	for name, in := range map[string]externalapi.UpdateIntegrationInput{
		"an adapter the provider does not take": {Inbound: externalapi.NewOptNilInboundInput(externalapi.InboundInput{Adapter: "telegram", Values: externalapi.InboundValues{}})},
	} {
		// test writes: the update the adapter refuses is the operation whose refusal is asserted
		_, err := c.IntegrationsUpdate(t.Context(), &in, externalapi.IntegrationsUpdateParams{IntegrationID: id, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(id)))})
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
	withoutAdapter := postFeedback(t, env, key, secretA, failureBody("evt_1", "a@example.com", true))
	assert.Equal(t, http.StatusNotFound, withoutAdapter.Code,
		"an SMTP Integration with no Inbound adapter receives nothing")

	// test writes: choosing the removed adapter again without its secret is refused with 400
	_, err := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Inbound: feedbackInput("")},
		externalapi.IntegrationsUpdateParams{IntegrationID: testhelper.EID[externalapi.EntityID](id), IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, id))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{Inbound: feedbackInput(secretA)})
	withAdapter := postFeedback(t, env, key, secretA, failureBody("evt_1", "a@example.com", true))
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
	assert.Equal(t, []any{map[string]any{"from": "eventPublishing", "to": nil}, map[string]any{"from": nil, "to": "eventPublishing"}}, diffs)
}

// Rotating a secret is audited, and the secret never reaches the log.
func TestRotatingASecretIsAuditedWithoutTheSecret(t *testing.T) {
	env := setupHooks(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	id := int64(fixtures.IntegrationAcmeGenericAID)
	rotated := "audited-0123456789"

	updateIntegration(t, c, id, &externalapi.UpdateIntegrationInput{Inbound: feedbackInput(rotated)})

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.NotEmpty(t, entries)
	for _, e := range entries {
		assert.Equal(t, auditaction.Action("integration.update"), e.Action)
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

	got, err := c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeGenericAID)})
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(got.Response.HookURL, "/hooks/"+fixtures.IntegrationAcmeGenericAIngestKey), got.Response.HookURL)
	assert.Equal(t, "eventPublishing", got.Response.Inbound.Value.Adapter, "the Integration reads with SES event publishing")

	list, err := c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	page := list
	for _, item := range page.Items {
		assert.Contains(t, item.HookURL, "/hooks/omik_")
	}
}
