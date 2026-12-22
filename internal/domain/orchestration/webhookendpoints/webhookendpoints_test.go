package webhookendpoints_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type license bool

func (l license) Licensed() bool { return bool(l) }

func module(env *testhelper.TestEnv, lic webhookendpoints.Licensing) *webhookendpoints.Module {
	return webhookendpoints.New(env.Bus, env.Cipher, lic, webhook.NewClient(2*time.Second), time.Now)
}

// aimedAtHeader is the header on which redirecting names the URL the delivery was aimed at, which the
// receiver keeps as delivery.aimedAt: a delivery that reached the receiver went to the URL the endpoint holds.
const aimedAtHeader = "X-Test-Aimed-At"

// noRedirects is the client redirecting sends with: as the module's own (webhook.NewClient), it never follows
// a redirect.
var noRedirects = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// redirecting is a client that sends every request to the receiver in place of the host the endpoint
// names, so a test delivers to a fixture endpoint without writing its URL, and names that URL on the
// request (aimedAtHeader) for the test to assert.
type redirecting struct{ to *url.URL }

func (r redirecting) Do(req *http.Request) (*http.Response, error) {
	moved := req.Clone(req.Context())
	moved.Header.Set(aimedAtHeader, req.URL.String())
	moved.URL.Scheme, moved.URL.Host, moved.Host = r.to.Scheme, r.to.Host, r.to.Host
	return noRedirects.Do(moved) //nolint:gosec // the host is the test's own receiver
}

// moduleAllowing is the module whose deliveries reach rcv, whatever URL the endpoint holds.
func moduleAllowing(t *testing.T, env *testhelper.TestEnv, rcv *receiver) *webhookendpoints.Module {
	t.Helper()
	u, err := url.Parse(rcv.srv.URL)
	require.NoError(t, err)
	return webhookendpoints.New(env.Bus, env.Cipher, nil, redirecting{to: u}, time.Now)
}

// Fixtures (workspace 1): endpoint 100 (codebasics, filtered, secret whsec_Mf...)
// and 101 (disabled). Workspace 2 owns endpoint 900.
func TestCreateReturnsTheEndpointWithItsDecryptedStandardWebhooksSecret(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()

	// test writes: the Create under test: it returns the endpoint with its decrypted Standard Webhooks secret
	got, err := module(env, license(true)).Create(ctx, acme, webhookendpoints.CreateInput{
		URL: "https://example.com/hook", EventTypes: []string{systemevent.ContactCreated},
		Guard: noGuard,
	})
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/hook", got.WebhookEndpoint.URL)
	assert.Nil(t, got.WebhookEndpoint.DisabledAt)
	require.Regexp(t, "^whsec_[A-Za-z0-9+/]{32}$", got.Secret)

	stored, err := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(got.WebhookEndpoint.ID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.NotContains(t, stored.SecretEncrypted, got.Secret, "stored sealed")

	again, err := module(env, license(true)).Get(ctx, acme, got.WebhookEndpoint.ID)
	require.NoError(t, err)
	assert.Equal(t, got.Secret, again.Secret)
}

func TestCreateHonoursEnabledFalse(t *testing.T) {
	env := testhelper.Setup(t)
	off := false
	// test writes: the Create under test: it honours enabled false
	got, err := module(env, nil).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		webhookendpoints.CreateInput{URL: "https://example.com/off", Enabled: &off, Guard: noGuard})
	require.NoError(t, err)
	assert.NotNil(t, got.WebhookEndpoint.DisabledAt)
	require.NotNil(t, got.WebhookEndpoint.DisabledReason)
	assert.Equal(t, webhookdisabled.ReasonOwner, *got.WebhookEndpoint.DisabledReason)
}

func TestDisablingAnEndpointThatIsOffKeepsItsMomentAndReason(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := module(env, nil)
	before, err := m.Get(t.Context(), acme, fixtures.WebhookCodebasicsGoneID)
	require.NoError(t, err)

	off := false
	got, err := m.Update(t.Context(), acme, fixtures.WebhookCodebasicsGoneID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(t.Context(), t, acme, fixtures.WebhookCodebasicsGoneID)), Enabled: patch.Set(off), Guard: noGuard})

	require.NoError(t, err)
	assert.Equal(t, before.WebhookEndpoint.DisabledAt, got.WebhookEndpoint.DisabledAt)
	assert.Equal(t, before.WebhookEndpoint.DisabledReason, got.WebhookEndpoint.DisabledReason)
}

func TestInvalidURLIsRefusedOnCreateAndUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := module(env, nil)
	ctx := t.Context()

	for _, url := range []string{"ftp://example.com/hook", "example.com/hook", "https://", "/relative", "", "http://%zz", "not-a-url"} {
		// test writes: the Create under test: it refuses an invalid URL
		_, err := m.Create(ctx, acme, webhookendpoints.CreateInput{URL: url, Guard: noGuard})
		require.ErrorIs(t, err, webhookendpoints.ErrInvalidURL, url)

		bad := url
		_, err = m.Update(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookCodebasicsID)), URL: patch.Set(bad), Guard: noGuard})
		require.ErrorIs(t, err, webhookendpoints.ErrInvalidURL, url)
	}
	ok := "http://example.com:8080/x"
	got, err := m.Update(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookCodebasicsID)), URL: patch.Set(ok), Guard: noGuard})
	require.NoError(t, err)
	assert.Equal(t, ok, got.WebhookEndpoint.URL)
}

func TestUpdateChangesOnlyTheGivenFieldsAndKeepsTheSecret(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := module(env, nil)
	ctx := t.Context()

	before, err := m.Get(ctx, acme, fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	assert.Equal(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", before.Secret)

	off := false
	got, err := m.Update(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookCodebasicsID)), Enabled: patch.Set(off), Guard: noGuard})
	require.NoError(t, err)
	assert.NotNil(t, got.WebhookEndpoint.DisabledAt)
	assert.Equal(t, before.WebhookEndpoint.URL, got.WebhookEndpoint.URL)
	assert.Equal(t, before.WebhookEndpoint.EventTypes, got.WebhookEndpoint.EventTypes, "nil event types leave the filter alone")
	assert.Equal(t, before.Secret, got.Secret)

	got, err = m.Update(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookCodebasicsID)), EventTypes: patch.Set([]string{systemevent.EmailOpened}), Guard: noGuard})
	require.NoError(t, err)
	assert.Equal(t, []string{systemevent.EmailOpened}, got.WebhookEndpoint.EventTypes)
}

func TestAuditEntryNeedsALicenseOnCreateAndUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	audit := []string{events.NameAuditEntry}

	for name, lic := range map[string]webhookendpoints.Licensing{"nil": nil, "unlicensed": license(false)} {
		m := module(env, lic)
		// test writes: the Create under test: an Audit entry type needs a license
		_, err := m.Create(ctx, acme, webhookendpoints.CreateInput{URL: "https://example.com/a", EventTypes: audit, Guard: noGuard})
		require.ErrorIs(t, err, webhookendpoints.ErrAuditNeedsLicense, name)
		_, err = m.Update(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookCodebasicsID)), EventTypes: patch.Set(audit), Guard: noGuard})
		require.ErrorIs(t, err, webhookendpoints.ErrAuditNeedsLicense, name)
	}

	m := module(env, license(true))
	// test writes: the Create under test: with a license it accepts an Audit entry type
	_, err := m.Create(ctx, acme, webhookendpoints.CreateInput{URL: "https://example.com/a", EventTypes: audit, Guard: noGuard})
	require.NoError(t, err)
	_, err = m.Update(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookCodebasicsID)), EventTypes: patch.Set(audit), Guard: noGuard})
	require.NoError(t, err)
}

// OrWebhookList holds exactly two endpoints, the enabled one first by id.
func TestListPagesTheWorkspaceAscendingByID(t *testing.T) {
	env := testhelper.Setup(t)
	m := module(env, nil)
	ctx := t.Context()
	listed := env.DB.Scoped(fixtures.OrWebhookListID)

	page, err := m.List(ctx, listed, pagination.Params{Page: 1, PageSize: 1}, "")
	require.NoError(t, err)
	assert.Equal(t, 2, page.TotalItems)
	assert.Equal(t, 2, page.TotalPages, "one Endpoint a page")
	endpointID := func(e webhookendpoints.Endpoint, _ int) int64 { return e.WebhookEndpoint.ID }
	firstIDs := lo.Map(page.Items, endpointID)
	require.Equal(t, []int64{fixtures.WebhookOrWebhookListEnabledID}, firstIDs)
	assert.Equal(t, "whsec_b3J3ZWJob29rbGlzdGVuYWJsZWRzZWNyZXQ=", page.Items[0].Secret)

	second, err := m.List(ctx, listed, pagination.Params{Page: 2, PageSize: 1}, "")
	require.NoError(t, err)
	secondIDs := lo.Map(second.Items, endpointID)
	assert.Equal(t, []int64{fixtures.WebhookOrWebhookListDisabledID}, secondIDs)
}

func TestDeleteAndWorkspaceIsolation(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := module(env, nil)
	ctx := t.Context()

	_, err := m.Get(ctx, acme, fixtures.WebhookGlobexID)
	require.ErrorIs(t, err, webhookendpoints.ErrNotFound)
	_, err = m.Update(ctx, acme, fixtures.WebhookGlobexID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookGlobexID)), Guard: noGuard})
	require.ErrorIs(t, err, webhookendpoints.ErrNotFound)
	require.ErrorIs(t, m.Delete(ctx, acme, fixtures.WebhookGlobexID), webhookendpoints.ErrNotFound)

	require.NoError(t, m.Delete(ctx, acme, fixtures.WebhookCodebasicsDisabledID))
	_, err = m.Get(ctx, acme, fixtures.WebhookCodebasicsDisabledID)
	require.ErrorIs(t, err, webhookendpoints.ErrNotFound)
}

// receiver is a webhook receiver that verifies the signature of every request with the
// secret it was built for and answers with a fixed status.
type receiver struct {
	srv *httptest.Server
	mu  sync.Mutex
	got []delivery
}

// delivery is one request the receiver got: its body, the event type the body names, its headers,
// the URL it was aimed at (aimedAtHeader) and whether its signature verified.
type delivery struct {
	body     []byte
	event    string
	header   http.Header
	aimedAt  string
	verified error
}

func newReceiver(t *testing.T, secret string, status int) *receiver {
	t.Helper()
	r := &receiver{}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		wh, err := standardwebhooks.NewWebhook(secret)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var payload struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		r.mu.Lock()
		r.got = append(r.got, delivery{body: body, event: payload.Type, header: req.Header.Clone(), aimedAt: req.Header.Get(aimedAtHeader), verified: wh.Verify(body, req.Header)})
		r.mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func deliveryEvent(d delivery, _ int) string { return d.event }

func deliveryAimedAt(d delivery, _ int) string { return d.aimedAt }

func (r *receiver) deliveries() []delivery {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]delivery(nil), r.got...)
}

// moduleAllowingAt is moduleAllowing with the Instance clock in the test's hand.
func moduleAllowingAt(t *testing.T, env *testhelper.TestEnv, rcv *receiver, now func() time.Time) *webhookendpoints.Module {
	t.Helper()
	u, err := url.Parse(rcv.srv.URL)
	require.NoError(t, err)
	return webhookendpoints.New(env.Bus, env.Cipher, nil, redirecting{to: u}, now)
}

const codebasicsSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

// During the overlap of a rotation both secrets sign one delivery, as two signatures of one header, and
// a receiver that holds either of them verifies it (ADR 0345).
func TestRotateSecretSignsWithBothSecretsDuringTheOverlap(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()

	rotation, err := module(env, nil).RotateSecret(ctx, acme, fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(rotation.Endpoint.Secret, "whsec_"))
	assert.NotEqual(t, codebasicsSecret, rotation.Endpoint.Secret)
	assert.Equal(t, 24*time.Hour, rotation.PreviousSecretExpiresAt.Sub(rotation.StartedAt))

	again, err := module(env, nil).Get(ctx, acme, fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	assert.Equal(t, rotation.Endpoint.Secret, again.Secret)

	withNew := newReceiver(t, rotation.Endpoint.Secret, http.StatusOK)
	_, err = moduleAllowing(t, env, withNew).TestSend(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.TestSendInput{EventType: systemevent.ContactCreated})
	require.NoError(t, err)
	withOld := newReceiver(t, codebasicsSecret, http.StatusOK)
	_, err = moduleAllowing(t, env, withOld).TestSend(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.TestSendInput{EventType: systemevent.ContactCreated})
	require.NoError(t, err)

	current := withNew.deliveries()
	require.Equal(t, []string{systemevent.ContactCreated}, lo.Map(current, deliveryEvent))
	require.NoError(t, current[0].verified, "the new secret verifies")
	previous := withOld.deliveries()
	require.Equal(t, []string{systemevent.ContactCreated}, lo.Map(previous, deliveryEvent))
	require.NoError(t, previous[0].verified, "the previous secret verifies during the overlap")
}

// After the overlap the previous secret signs no more.
func TestRotateSecretSignsWithTheNewSecretOnlyAfterTheOverlap(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	clock := testhelper.NewClock(time.Now().Add(-25 * time.Hour))
	mod := moduleAt(env, clock.Now)

	rotation, err := mod.RotateSecret(ctx, acme, fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	clock.Set(time.Now())

	withNew := newReceiver(t, rotation.Endpoint.Secret, http.StatusOK)
	_, err = moduleAllowingAt(t, env, withNew, clock.Now).TestSend(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.TestSendInput{EventType: systemevent.ContactCreated})
	require.NoError(t, err)
	withOld := newReceiver(t, codebasicsSecret, http.StatusOK)
	_, err = moduleAllowingAt(t, env, withOld, clock.Now).TestSend(ctx, acme, fixtures.WebhookCodebasicsID, webhookendpoints.TestSendInput{EventType: systemevent.ContactCreated})
	require.NoError(t, err)

	current := withNew.deliveries()
	require.Equal(t, []string{systemevent.ContactCreated}, lo.Map(current, deliveryEvent))
	require.NoError(t, current[0].verified, "the new secret verifies")
	previous := withOld.deliveries()
	require.Equal(t, []string{systemevent.ContactCreated}, lo.Map(previous, deliveryEvent))
	require.Error(t, previous[0].verified, "the previous secret no longer verifies")
}

// A rotation during the overlap of the last one is a conflict that names that rotation; once the
// overlap has ended a rotation is allowed again.
func TestRotateSecretIsRefusedDuringAnOverlap(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	clock := testhelper.NewClock(time.Now())
	mod := moduleAt(env, clock.Now)

	first, err := mod.RotateSecret(ctx, acme, fixtures.WebhookCodebasicsID)
	require.NoError(t, err)

	clock.Advance(time.Hour)
	_, err = mod.RotateSecret(ctx, acme, fixtures.WebhookCodebasicsID)
	require.ErrorIs(t, err, webhookendpoints.ErrRotationInProgress)
	overlap, ok := errors.AsType[*validation.OverlapError](err)
	require.True(t, ok)
	assert.True(t, first.StartedAt.Equal(overlap.StartedAt))
	assert.True(t, first.PreviousSecretExpiresAt.Equal(overlap.PreviousKeyExpiresAt))

	clock.Advance(24 * time.Hour)
	_, err = mod.RotateSecret(ctx, acme, fixtures.WebhookCodebasicsID)
	require.NoError(t, err, "a rotation is allowed again once the overlap has ended")
}

func moduleAt(env *testhelper.TestEnv, now func() time.Time) *webhookendpoints.Module {
	return webhookendpoints.New(env.Bus, env.Cipher, nil, webhook.NewClient(2*time.Second), now)
}

func TestTestSendNamesTheVersionTheEndpointPins(t *testing.T) {
	env := testhelper.Setup(t)
	rcv := newReceiver(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", http.StatusOK)
	hooked := env.DB.Scoped(fixtures.HookedID)
	pinned, err := hooked.WebhookEndpoint().Get(t.Context(), fixtures.WebhookHookedPinnedID)
	require.NoError(t, err)
	const older apiversion.Version = "2026-01-01"
	require.Equal(t, older, pinned.APIVersion, "the fixture endpoint pins the version before the current one")

	_, err = moduleAllowing(t, env, rcv).TestSend(t.Context(), hooked, pinned.ID, webhookendpoints.TestSendInput{EventType: systemevent.EmailOpened})
	require.NoError(t, err)

	got := rcv.deliveries()
	versions := lo.Map(got, func(d delivery, _ int) string { return d.header.Get(apiversion.Header) })
	assert.Equal(t, []string{string(older)}, versions, "the delivery names the endpoint's pin, not the current version")
	assert.Equal(t, []string{fixtures.WebhookHookedPinnedURL}, lo.Map(got, deliveryAimedAt), "aimed at the endpoint's URL")
}

func TestRotateSecretOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := module(env, nil).RotateSecret(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.WebhookGlobexID)
	require.ErrorIs(t, err, webhookendpoints.ErrNotFound)
}

func TestTestSendDeliversASignedSampleOfTheChosenTypeAndReportsTheStatus(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	rcv := newReceiver(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", http.StatusAccepted)

	res, err := moduleAllowing(t, env, rcv).TestSend(t.Context(), acme, fixtures.WebhookCodebasicsID, webhookendpoints.TestSendInput{EventType: "email.confirmed"})
	require.NoError(t, err)
	assert.True(t, res.Delivered)
	assert.Equal(t, http.StatusAccepted, res.Status)
	assert.Empty(t, res.Kind)

	got := rcv.deliveries()
	receivedEvents := lo.Map(got, deliveryEvent)
	require.Equal(t, []string{"email.confirmed"}, receivedEvents)
	require.NoError(t, got[0].verified)
	assert.Equal(t, []string{fixtures.WebhookCodebasicsURL}, lo.Map(got, deliveryAimedAt), "aimed at the endpoint's URL")
	assert.NotContains(t, got[0].header, "X-Sphericon-Event", "the payload's type names the event")
	assert.Equal(t, string(apiversion.Current), got[0].header.Get(apiversion.Header), "the delivery names the version of the endpoint, which is the current one (ADR 0222)")
	var sample struct {
		Data struct {
			Email      string `json:"email"`
			Provenance string `json:"provenance"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(got[0].body, &sample))
	assert.Equal(t, "person@example.com", sample.Data.Email, "the sample has the address of an email.confirmed")
	assert.Equal(t, "double_opt_in", sample.Data.Provenance)
}

func TestTestSendReportsTheErrorKindAndLeavesTheFailureStateAlone(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	rcv := newReceiver(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", http.StatusGone)
	before, err := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsFailingID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, before.Edges.Health.ConsecutiveFailures)
	hooked := env.DB.Scoped(fixtures.HookedID)
	blockedBefore, err := hooked.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookHookedLoopbackID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	require.Nil(t, blockedBefore.Edges.Health.ConsecutiveFailures, "the loopback endpoint starts with no failure run")

	res, err := moduleAllowing(t, env, rcv).TestSend(ctx, acme, fixtures.WebhookCodebasicsFailingID, webhookendpoints.TestSendInput{EventType: systemevent.EmailOpened})
	require.NoError(t, err)
	assert.False(t, res.Delivered)
	assert.Equal(t, webhookerror.HTTPStatus, res.Kind)
	assert.Equal(t, http.StatusGone, res.Status)
	assert.Equal(t, []string{fixtures.WebhookCodebasicsFailingURL}, lo.Map(rcv.deliveries(), deliveryAimedAt), "aimed at the endpoint's URL")

	// A loopback address is a blocked one for the hardened client (WebhookHookedLoopback).
	res, err = module(env, nil).TestSend(ctx, hooked, fixtures.WebhookHookedLoopbackID, webhookendpoints.TestSendInput{EventType: systemevent.EmailOpened})
	require.NoError(t, err)
	assert.Equal(t, webhookerror.BlockedAddress, res.Kind)
	assert.Zero(t, res.Status)
	blocked, err := hooked.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookHookedLoopbackID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.Nil(t, blocked.Edges.Health.ConsecutiveFailures, "a blocked test send records no failure")
	assert.Nil(t, blocked.Edges.Health.LastErrorKind)
	assert.Nil(t, blocked.Edges.Health.LastFailureAt)
	assert.Nil(t, blocked.DisabledAt)

	after, err := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsFailingID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, before.Edges.Health.ConsecutiveFailures, after.Edges.Health.ConsecutiveFailures)
	assert.Equal(t, before.Edges.Health.LastErrorKind, after.Edges.Health.LastErrorKind)
	assert.Equal(t, before.Edges.Health.LastErrorStatus, after.Edges.Health.LastErrorStatus)
	assert.True(t, before.Edges.Health.LastFailureAt.Equal(*after.Edges.Health.LastFailureAt))
	assert.Nil(t, after.DisabledAt)
}

func TestTestSendWorksOnADisabledEndpointAndRefusesABlankType(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	rcv := newReceiver(t, "whsec_Y29kZWJhc2ljc19kaXNhYmxlZF9zZWNyZXQ=", http.StatusOK)
	m := moduleAllowing(t, env, rcv)

	res, err := m.TestSend(ctx, acme, fixtures.WebhookCodebasicsDisabledID, webhookendpoints.TestSendInput{EventType: systemevent.ContactCreated})
	require.NoError(t, err)
	assert.True(t, res.Delivered)
	assert.Equal(t, []string{fixtures.WebhookCodebasicsDisabledURL}, lo.Map(rcv.deliveries(), deliveryAimedAt), "aimed at the endpoint's URL")

	_, err = m.TestSend(ctx, acme, fixtures.WebhookCodebasicsDisabledID, webhookendpoints.TestSendInput{EventType: " "})
	require.ErrorIs(t, err, webhookendpoints.ErrInvalidEventType)
	_, err = m.TestSend(ctx, acme, fixtures.WebhookGlobexID, webhookendpoints.TestSendInput{EventType: systemevent.ContactCreated})
	require.ErrorIs(t, err, webhookendpoints.ErrNotFound)
}

func auditTarget(a *events.AuditEntry, _ int) string { return a.TargetID }

func TestTestSendIsAuditedAsAWebhookEndpointTest(t *testing.T) {
	env := testhelper.Setup(t)
	acting := env.Bus.Act(env.DB.Scoped(fixtures.AcmeID), events.Actor{Kind: events.ActorUser, ID: "7", Name: "John"})
	rcv := newReceiver(t, "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", http.StatusOK)

	_, err := moduleAllowing(t, env, rcv).TestSend(t.Context(), acting, fixtures.WebhookCodebasicsID, webhookendpoints.TestSendInput{EventType: systemevent.EmailOpened})
	require.NoError(t, err)

	assert.Equal(t, []string{fixtures.WebhookCodebasicsURL}, lo.Map(rcv.deliveries(), deliveryAimedAt), "aimed at the endpoint's URL")
	all := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entries := lo.Filter(all, func(a *events.AuditEntry, _ int) bool {
		return a.WorkspaceID == fixtures.AcmeID && a.Action == events.ActionWebhookEndpointTest
	})
	targets := lo.Map(entries, auditTarget)
	require.Equal(t, []string{testhelper.ID(fixtures.WebhookCodebasicsID)}, targets)
	e := entries[0]
	assert.Equal(t, events.ActionWebhookEndpointTest, e.Action)
	assert.Equal(t, "webhook_endpoint", e.TargetType)
	assert.Equal(t, "John", e.Actor.Name)
	assert.Equal(t, systemevent.EmailOpened, e.Diff["eventType"])
}

// Enabling an endpoint that turned itself off starts it fresh: the reason and the failure
// state are gone. Disabling it by hand drops the reason too, since the owner decided now.
func TestEnablingClearsTheFailureStateAndTheDisabledReason(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := module(env, nil)
	ctx := t.Context()
	on := true

	before, err := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsGoneID)).WithHealth().Only(ctx)
	require.NoError(t, err)
	require.NotNil(t, before.DisabledReason)
	require.NotNil(t, before.Edges.Health.ConsecutiveFailures)

	got, err := m.Update(ctx, acme, fixtures.WebhookCodebasicsGoneID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, acme, fixtures.WebhookCodebasicsGoneID)), Enabled: patch.Set(on), Guard: noGuard})
	require.NoError(t, err)
	assert.Nil(t, got.WebhookEndpoint.DisabledAt)
	assert.Nil(t, got.WebhookEndpoint.DisabledReason)
	assert.Nil(t, got.WebhookEndpoint.Edges.Health.ConsecutiveFailures)
	assert.Nil(t, got.WebhookEndpoint.Edges.Health.FailingSince)
	assert.Nil(t, got.WebhookEndpoint.Edges.Health.LastErrorKind)
	assert.Nil(t, got.WebhookEndpoint.Edges.Health.LastErrorStatus)
	assert.Nil(t, got.WebhookEndpoint.Edges.Health.LastFailureAt)
}

// recording is the module with the clock the test injects.
type recording struct {
	t   *testing.T
	env *testhelper.TestEnv
	mod *webhookendpoints.Module
	now time.Time
	// workspace and endpointID are the fixture endpoint the test records deliveries of.
	workspace, endpointID int64
}

// newRecording records the deliveries of Acme's healthy endpoint WebhookCodebasics, at the instant the
// fixtures' relative dates count from.
func newRecording(t *testing.T) *recording {
	t.Helper()
	return newRecordingOf(t, fixtures.AcmeID, fixtures.WebhookCodebasicsID)
}

// newRecordingOf records the deliveries of the fixture endpoint, at the instant the fixtures' relative
// dates count from, so the run of failures the endpoint holds began that long before now.
func newRecordingOf(t *testing.T, workspace, endpointID int64) *recording {
	t.Helper()
	env := testhelper.Setup(t)
	r := &recording{t: t, env: env, workspace: workspace, endpointID: endpointID, now: env.FixturesNow()}
	r.mod = webhookendpoints.New(env.Bus, env.Cipher, nil, webhook.NewClient(2*time.Second), func() time.Time { return r.now })
	return r
}

// disabled are the endpoints the delivery turned off, as it published them: what the owners are
// told of.
func (r *recording) disabled() []*orchestrationevents.WebhookEndpointDisabled {
	r.t.Helper()
	return testhelper.Queued[*orchestrationevents.WebhookEndpointDisabled](r.t, r.env, orchestrationevents.NameWebhookEndpointDisabled)
}

func (r *recording) scope() *ent.Scoped { return r.env.DB.Scoped(r.workspace) }

func (r *recording) endpoint() *ent.WebhookEndpoint {
	r.t.Helper()
	e, err := r.scope().WebhookEndpoint().Query().Where(webhookendpoint.ID(r.endpointID)).WithHealth().Only(context.Background())
	require.NoError(r.t, err)
	return e
}

// record reports one delivery outcome for the endpoint as it is stored now.
func (r *recording) record(sendErr error) {
	r.t.Helper()
	// test writes: RecordDelivery is the operation under test: every caller asserts the health, the disabling and the notice that follow
	require.NoError(r.t, r.mod.RecordDelivery(context.Background(), r.scope(), r.endpoint(), sendErr))
}

func status(code int) error {
	return &webhook.DeliveryError{Kind: webhookerror.HTTPStatus, Status: code}
}

// A failed delivery is remembered with a closed error kind, the run keeps its start, and a
// success clears it all. A failure alone never disables.
func TestRecordDeliveryRemembersFailuresAndASuccessClearsThem(t *testing.T) {
	r := newRecording(t)

	r.record(nil)
	healthy := r.endpoint()
	assert.Nil(t, healthy.Edges.Health.ConsecutiveFailures)

	r.record(status(http.StatusServiceUnavailable))
	e := r.endpoint()
	require.NotNil(t, e.Edges.Health.ConsecutiveFailures)
	assert.Equal(t, 1, *e.Edges.Health.ConsecutiveFailures)
	assert.True(t, r.now.Equal(*e.Edges.Health.FailingSince))
	assert.True(t, r.now.Equal(*e.Edges.Health.LastFailureAt))
	assert.Equal(t, webhookerror.HTTPStatus, *e.Edges.Health.LastErrorKind)
	assert.Equal(t, http.StatusServiceUnavailable, *e.Edges.Health.LastErrorStatus)
	assert.Nil(t, e.DisabledAt)

	began := r.now
	r.now = r.now.Add(90 * time.Minute)
	r.record(&webhook.DeliveryError{Kind: webhookerror.BlockedAddress})
	e = r.endpoint()
	assert.Equal(t, 2, *e.Edges.Health.ConsecutiveFailures)
	assert.True(t, began.Equal(*e.Edges.Health.FailingSince))
	assert.True(t, r.now.Equal(*e.Edges.Health.LastFailureAt))
	assert.Equal(t, webhookerror.BlockedAddress, *e.Edges.Health.LastErrorKind)
	assert.Nil(t, e.Edges.Health.LastErrorStatus)

	r.record(nil)
	e = r.endpoint()
	assert.Nil(t, e.Edges.Health.ConsecutiveFailures)
	assert.Nil(t, e.Edges.Health.FailingSince)
	assert.Nil(t, e.Edges.Health.LastErrorKind)
	assert.Nil(t, e.Edges.Health.LastErrorStatus)
	assert.Nil(t, e.Edges.Health.LastFailureAt)
}

// A 429 is the receiver asking us to slow down: the counters stay as they are. So does an
// error that is not a delivery outcome (an unusable secret).
func TestRecordDeliveryLeavesTheCountersAloneOnA429OrANonDeliveryError(t *testing.T) {
	r := newRecordingOf(t, fixtures.OrWebhooksID, fixtures.WebhookOrWebhooksShortRunID) // 3 failures since an hour ago

	r.record(status(http.StatusTooManyRequests))
	r.record(errors.New("unusable secret"))

	e := r.endpoint()
	assert.Equal(t, 3, *e.Edges.Health.ConsecutiveFailures)
	assert.Nil(t, e.DisabledAt)
}

// A 410 retires the endpoint on that delivery, whatever the run so far: with the reason, an
// Audit entry by the system actor (the counter writes are not audited), and one notice to the
// owners that names the endpoint's origin only.
func TestRecordDeliveryDisablesOnGoneAndTellsTheOwnersOnce(t *testing.T) {
	r := newRecording(t)
	r.workspace, r.endpointID = fixtures.HookedID, fixtures.WebhookHookedLeakyID

	r.record(status(http.StatusGone))

	e := r.endpoint()
	assert.NotNil(t, e.DisabledAt)
	require.NotNil(t, e.DisabledReason)
	assert.Equal(t, webhookdisabled.ReasonGone, *e.DisabledReason)

	published := r.disabled()
	endpointIDs := lo.Map(published, func(event *orchestrationevents.WebhookEndpointDisabled, _ int) int64 { return event.EndpointID })
	require.Equal(t, []int64{fixtures.WebhookHookedLeakyID}, endpointIDs)
	assert.EqualValues(t, fixtures.HookedID, published[0].WorkspaceID)
	assert.Equal(t, "https://hooked.example.com", published[0].Origin, "the path and the query may carry a secret")
	assert.Equal(t, orchestrationevents.WebhookDisabledGone, published[0].Reason)
	sent := r.env.SystemMail.Messages()
	recipients := lo.Map(sent, func(mail messaging.EmailMessage, _ int) string { return mail.To })
	require.Equal(t, []string{fixtures.HookedOwnerEmail}, recipients)
	assert.Contains(t, sent[0].Subject, "webhook")
	assert.Contains(t, sent[0].Text, "410")
	assert.Contains(t, sent[0].Text, "https://hooked.example.com")
	assert.NotContains(t, sent[0].Text, "hidden")
	assert.NotContains(t, sent[0].Text, "token=abc")

	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, r.env, events.NameAuditEntry), func(a *events.AuditEntry, _ int) bool {
		return a.Action == "webhook_endpoint.update"
	})
	targets := lo.Map(entries, auditTarget)
	require.Equal(t, []string{testhelper.ID(fixtures.WebhookHookedLeakyID)}, targets)
	assert.Equal(t, events.ActorSystem, entries[0].Actor.Kind)
	assert.Contains(t, entries[0].Diff, "disabled_at")

	// A second failure that lost the race finds it off and tells nobody.
	r.record(status(http.StatusGone))
	after := r.disabled()
	assert.Equal(t, published, after)
}

// A run of failures that has reached the count but not lasted the window does not disable (a restart
// mid-burst). OrWebhooks' endpoint holds DisableFailures-1 failures since an hour ago.
func TestRecordDeliveryDoesNotDisableTheCountInsideTheWindow(t *testing.T) {
	r := newRecordingOf(t, fixtures.OrWebhooksID, fixtures.WebhookOrWebhooksInsideWindowID)

	r.record(status(http.StatusServiceUnavailable))

	e := r.endpoint()
	assert.Equal(t, webhookendpoints.DisableFailures, *e.Edges.Health.ConsecutiveFailures)
	assert.Nil(t, e.DisabledAt, "the count inside the window")
	assert.Empty(t, r.disabled())
}

// A run of failures that has lasted the window but not reached the count does not disable. OrWebhooks'
// endpoint holds DisableFailures-2 failures since four hours ago.
func TestRecordDeliveryDoesNotDisableTheWindowWithoutTheCount(t *testing.T) {
	r := newRecordingOf(t, fixtures.OrWebhooksID, fixtures.WebhookOrWebhooksNeedsTheCountID)

	r.record(status(http.StatusServiceUnavailable))

	e := r.endpoint()
	assert.Equal(t, webhookendpoints.DisableFailures-1, *e.Edges.Health.ConsecutiveFailures)
	assert.Nil(t, e.DisabledAt, "the window without the count")
	assert.Empty(t, r.disabled())
}

// A run of failures disables when it has both reached the count and lasted the window. OrWebhooks'
// endpoint holds DisableFailures-1 failures since two hours ago, the window exactly.
func TestRecordDeliveryDisablesWhenTheRunReachedTheCountAndTheWindow(t *testing.T) {
	r := newRecordingOf(t, fixtures.OrWebhooksID, fixtures.WebhookOrWebhooksAtTheWindowID)

	r.record(status(http.StatusServiceUnavailable))

	e := r.endpoint()
	assert.NotNil(t, e.DisabledAt)
	require.NotNil(t, e.DisabledReason)
	assert.Equal(t, webhookdisabled.ReasonPersistentFailure, *e.DisabledReason)
	published := r.disabled()
	endpointIDs := lo.Map(published, func(event *orchestrationevents.WebhookEndpointDisabled, _ int) int64 { return event.EndpointID })
	require.Equal(t, []int64{fixtures.WebhookOrWebhooksAtTheWindowID}, endpointIDs)
	assert.Equal(t, orchestrationevents.WebhookDisabledPersistentFailure, published[0].Reason)
	assert.Equal(t, webhookendpoints.DisableFailures, published[0].Failures, "the run that disables, as it was then")
	assert.Equal(t, webhookendpoints.DisableWindow, published[0].Window)
}

// Without a System sender the endpoint still disables.
func TestRecordDeliveryDisablesWithoutASystemSender(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())
	mod := webhookendpoints.New(env.Bus, env.Cipher, nil, webhook.NewClient(2*time.Second), time.Now)
	acme := env.DB.Scoped(fixtures.AcmeID)
	e, err := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(t.Context())
	require.NoError(t, err)

	err = mod.RecordDelivery(t.Context(), acme, e, status(http.StatusGone))
	require.NoError(t, err)

	after, err := acme.WebhookEndpoint().Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).WithHealth().Only(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, after.DisabledAt)
}
