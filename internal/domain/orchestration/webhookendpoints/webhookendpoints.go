// Package webhookendpoints is the one place a Workspace's Webhook endpoints are created,
// updated, read, listed and deleted. It owns the URL rule, the signing secret
// (generated server-side, stored sealed, returned decrypted) and the Enterprise
// rule that selecting audit.entry needs a license (ADR 0022). The site and external
// handlers only map DTOs and the sentinels below to a 400. The endpoint is an audited
// entity, so the scoped client records its changes (a rotated secret included); the
// one thing the module records itself is a test delivery, which writes no row.
//
// Order: a catalogue, ascending by id (see package pagination).
package webhookendpoints

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/ent/webhookendpointhealth"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/secretoverlap"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// Domain errors. Callers match with errors.Is.
var (
	// ErrInvalidURL: the URL is not an absolute http(s) URL (a 400 on `url`).
	ErrInvalidURL = validation.RefuseField(fieldname.URL, "webhooks: url must be an absolute http or https URL", i18n.ErrorsWebhookUrlInvalid)
	// ErrAuditNeedsLicense: audit.entry was selected without an Enterprise license
	// (a 400 on `eventTypes`).
	ErrAuditNeedsLicense = validation.RefuseField(fieldname.EventTypes, "webhooks: audit.entry needs an Enterprise license", i18n.ErrorsWebhookAuditNeedsLicense)
	// ErrUnguarded: a write that may begin a subscription was made without its Guard, a caller's mistake.
	ErrUnguarded = errors.New("webhooks: a create or an update needs a Guard")
	// ErrNotFound: no such endpoint in this Workspace.
	ErrNotFound = validation.NotFound("webhooks: webhook not found", i18n.ErrorsWebhookNotFound)
	// ErrAttemptNotFound: no such attempt in this Workspace, or one past its retention.
	ErrAttemptNotFound = validation.NotFound("webhooks: webhook attempt not found", i18n.ErrorsWebhookAttemptNotFound)
	// ErrRevisionChanged: the update was made on a revision the endpoint has moved past (ADR 0119):
	// someone wrote it since the client read it, or the delivery worker turned it off. Nothing is
	// written.
	ErrRevisionChanged = validation.Conflict("webhooks: webhook changed since it was read", i18n.ErrorsWebhookRevisionChanged).Coded(validation.CodeRevisionChanged)
)

// Licensing reports whether the Enterprise license is active. A nil Licensing
// means unlicensed.
type Licensing interface{ Licensed() bool }

// Endpoint is a Webhook endpoint with its signing secret decrypted. The endpoint is a field, not
// embedded: an embedded entity would promote its client's operations onto this value.
type Endpoint struct {
	WebhookEndpoint *ent.WebhookEndpoint
	Secret          string
	// PreviousSecret is the secret a Key rotation replaced, while its overlap runs; empty otherwise.
	PreviousSecret string
}

// CreateInput is a new endpoint. A nil Enabled keeps the default (enabled).
type CreateInput struct {
	URL        string
	EventTypes []string
	Enabled    *bool
	Authority  Authority
	// Guard runs under the Workspace lock before the write; a nil one is ErrUnguarded.
	Guard Guard
}

// Authority is what the caller may receive of the events that need more than managing endpoints: each
// check is made only when the endpoint selects such an event, and a nil one refuses it.
type Authority struct {
	// Suppressions allows the Suppression events.
	Suppressions func() error
	// Audit allows audit.entry, which carries the Audit log.
	Audit func() error
}

// UpdateInput is a patch of an endpoint: a field that keeps is left alone. None of the fields can
// be cleared; an empty EventTypes receives ordinary live Events.
type UpdateInput struct {
	// Revision is the endpoint's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision   *int64
	URL        patch.Field[string]
	EventTypes patch.Field[[]string]
	Enabled    patch.Field[bool]
	// Authority is checked against the filter of the updated endpoint, inside the update transaction,
	// including when the filter is kept.
	Authority Authority
	// Guard runs under the Workspace lock before the write; a nil one is ErrUnguarded.
	Guard Guard
}

// Guard is what a caller does under the Workspace lock, in the transaction of a create or an update,
// before the write: the module knows no rule of what hangs on a subscription (the Needs attention
// observation, ADR 0187), so the caller states it here and a gap the write closes or opens cannot
// fall between the caller's check and the write. Create and Update refuse an input with no Guard, so a new
// path to them cannot skip it.
type Guard func(ctx context.Context, l *ent.WorkspaceLocked) error

// Module is the webhooks module. Every call receives the Workspace-scoped client.
type Module struct {
	bus    *events.Bus
	cipher *secrets.Cipher
	lic    Licensing
	client webhook.Doer
	// now is the Instance clock a test event and a disabled endpoint are dated by.
	now func() time.Time
}

// New builds the module. lic may be nil (unlicensed). client is the one hardened
// outbound client, which a queued delivery (Deliver) and a test delivery (TestSend) both send
// through. now is the Instance clock.
func New(bus *events.Bus, cipher *secrets.Cipher, lic Licensing, client webhook.Doer, now func() time.Time) *Module {
	return &Module{bus: bus, cipher: cipher, lic: lic, client: client, now: now}
}

// licensed reports whether the Enterprise license is active.
func (m *Module) licensed() bool { return m.lic != nil && m.lic.Licensed() }

// TestResult is the outcome of one test delivery: Delivered with the receiver's Status
// on a 2xx, otherwise the closed error Kind (and the Status of an http_status failure).
type TestResult struct {
	Delivered bool
	Status    int
	Kind      webhookerror.Kind
}

// ErrInvalidEventType means a sample selection is invalid.
var ErrInvalidEventType = validation.RefuseField(fieldname.EventType, "webhooks: invalid event selection", i18n.ErrorsWebhookEventTypeInvalid)

var errInvalidEventTypes = validation.RefuseField(fieldname.EventTypes, "webhooks: invalid event selection", i18n.ErrorsWebhookEventTypeInvalid)

// ErrRotationInProgress is the refusal of a rotation while the overlap of the last one runs: a 409.
var ErrRotationInProgress = validation.Conflict("webhooks: a secret rotation is in its overlap", i18n.ErrorsWebhookSecretRotationInProgress)

// SecretRotation is a rotation of an endpoint's signing secret and its overlap.
type SecretRotation struct {
	// Endpoint is the endpoint after the rotation; its Secret is the new one, shown once.
	Endpoint Endpoint
	// StartedAt is when the new secret began to sign.
	StartedAt time.Time
	// PreviousSecretExpiresAt is when the previous secret stops signing.
	PreviousSecretExpiresAt time.Time
}

// RotateSecret gives the endpoint a new signing secret (ADR 0345): it signs at once, and the
// previous one signs beside it for the overlap (secretoverlap), so a receiver verifies with either
// while it is updated. The rotation is one write, conditioned on the overlap of the last one being
// over and on the secret being the one it replaces; a miss is a rotation during an overlap, which
// is ErrRotationInProgress. The row update is audited by the scoped client
// (the secrets are sensitive fields, so the entry only says they changed).
func (m *Module) RotateSecret(ctx context.Context, s *ent.Scoped, id int64) (SecretRotation, error) {
	sealed, err := m.cipher.Encrypt([]byte(generateSecret()))
	if err != nil {
		return SecretRotation{}, err
	}
	now := m.now().Truncate(time.Microsecond)
	rotation := SecretRotation{StartedAt: now, PreviousSecretExpiresAt: secretoverlap.End(now)}
	var row *ent.WebhookEndpoint
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		current, err := ts.WebhookEndpoint().Get(ctx, id)
		if err != nil {
			return err
		}
		row, err = ts.WebhookEndpoint().UpdateOneID(id).
			Where(
				webhookendpoint.SecretEncrypted(current.SecretEncrypted),
				webhookendpoint.Or(webhookendpoint.PreviousSecretExpiresAtIsNil(), webhookendpoint.PreviousSecretExpiresAtLTE(now)),
			).
			SetSecretEncrypted(sealed).
			SetPreviousSecretEncrypted(current.SecretEncrypted).
			SetSecretRotatedAt(rotation.StartedAt).
			SetPreviousSecretExpiresAt(rotation.PreviousSecretExpiresAt).
			Save(ctx)
		if ent.IsNotFound(err) {
			return m.rotationRefusal(ctx, ts, id)
		}
		return err
	})
	if err != nil {
		return SecretRotation{}, db.NotFoundAs(err, ErrNotFound)
	}
	rotation.Endpoint, err = m.open(ctx, s, row)
	return rotation, err
}

// rotationRefusal is why the conditional write of a rotation changed nothing: the endpoint is gone,
// or the overlap of a rotation runs.
func (m *Module) rotationRefusal(ctx context.Context, s *ent.Scoped, id int64) error {
	if _, err := s.WebhookEndpoint().Get(ctx, id); err != nil {
		return err
	}
	return ErrRotationInProgress
}

// TestSendInput is the sample event of a TestSend: the event type to deliver and the caller's
// authority to receive it.
type TestSendInput struct {
	EventType string
	// Authority allows the event type, as for Create and Update.
	Authority Authority
}

// TestSend delivers a sample event of the given type to the endpoint, shaped and signed as a real
// delivery of that type (events.SampleWebhook), and returns what the receiver answered. It is synchronous, works on a
// disabled endpoint and never touches the failure state. Its delivery is also
// recorded as an explicit Audit entry (webhook_endpoint.test). A Suppression event type and audit.entry
// are sent only when in.Authority allows them, as for Create and Update.
func (m *Module) TestSend(ctx context.Context, s *ent.Scoped, id int64, in TestSendInput) (TestResult, error) {
	eventType := in.EventType
	selection := SelectionOf(eventType)
	if !selection.valid() || len(selection.Channels) > 1 {
		return TestResult{}, ErrInvalidEventType
	}
	if err := in.Authority.over([]string{eventType}); err != nil {
		return TestResult{}, err
	}
	if selection.Action == events.NameAuditEntry && !m.licensed() {
		return TestResult{}, validation.RefuseField(fieldname.EventType, "webhooks: audit.entry needs an Enterprise license", i18n.ErrorsWebhookAuditNeedsLicense)
	}
	e, err := m.Get(ctx, s, id)
	if err != nil {
		return TestResult{}, err
	}
	deliveryID := "evt_test_" + strings.ToLower(rand.Text())
	var channel channels.Channel
	if len(selection.Channels) == 1 {
		channel = selection.Channels[0]
	}
	sample, err := m.bus.Registry().SampleWebhook(s.WorkspaceID(), deliveryID, selection.Action, channel, m.now().UTC())
	eventType = selection.Action
	if err != nil {
		return TestResult{}, err
	}
	body, err := sample.Body(ctx)
	if err != nil {
		return TestResult{}, err
	}
	res, err := m.send(ctx, e.WebhookEndpoint, e.Secret, e.PreviousSecret, deliveryID, body)
	if err != nil && res.Kind == "" {
		return TestResult{}, err
	}
	sendErr := err
	var attemptID int64
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		var err error
		attemptID, err = m.saveAttempt(ctx, ts, saved{endpoint: id, deliveryID: deliveryID, eventType: eventType, origin: webhookattemptorigin.Test, result: res})
		if err != nil {
			return err
		}
		return m.recordTest(ctx, ts, e, eventType, res)
	})
	if err != nil {
		return res, err
	}
	logFailure(ctx, sendErr, attemptID, deliveryID)
	return res, nil
}

// saved is an attempt to record: the endpoint it was made to, the delivery it sent and that
// delivery's event type, how it was made and what the receiver answered.
type saved struct {
	endpoint              int64
	deliveryID, eventType string
	origin                webhookattemptorigin.Origin
	result                TestResult
}

// saveAttempt records the attempt and returns its id.
func (m *Module) saveAttempt(ctx context.Context, s *ent.Scoped, a saved) (int64, error) {
	create := s.WebhookAttempt().Create().SetWebhookEndpointID(a.endpoint).SetDeliveryID(a.deliveryID).
		SetEventType(a.eventType).SetOrigin(a.origin).SetCreatedAt(m.now())
	if a.result.Status != 0 {
		create.SetHTTPStatus(a.result.Status)
	}
	if a.result.Kind != "" {
		create.SetErrorKind(a.result.Kind)
	}
	row, err := create.Save(ctx)
	if err != nil {
		return 0, err
	}
	return row.ID, nil
}

// logFailure logs why the recorded attempt of the id got no answer.
func logFailure(ctx context.Context, sendErr error, attemptID int64, deliveryID string) {
	webhook.LogFailure(ctx, sendErr, slog.Int64("webhook_attempt_id", attemptID), slog.String("delivery_id", deliveryID))
}

// send delivers body to the endpoint, naming the API version the endpoint pins in Sphericon-Version
// (ADR 0222). Only one version exists, so the payload is not shaped by it yet.
func (m *Module) send(ctx context.Context, e *ent.WebhookEndpoint, secret, previous, deliveryID string, body []byte) (TestResult, error) {
	answer, err := webhook.Exchange(ctx, m.client, webhook.Call{
		URL: e.URL, Secret: secret, PreviousSecret: previous, ID: deliveryID, Body: body, At: m.now(),
		Headers: map[string]string{apiversion.Header: string(e.APIVersion)},
	})
	if err == nil {
		return TestResult{Delivered: true, Status: answer.Status}, nil
	}
	if delivery, ok := errors.AsType[*webhook.DeliveryError](err); ok {
		return TestResult{Kind: delivery.Kind, Status: delivery.Status}, err
	}
	return TestResult{}, err
}

func (m *Module) recordTest(ctx context.Context, s *ent.Scoped, e Endpoint, eventType string, res TestResult) error {
	if k := s.Actor().Kind; k == "" || k == events.ActorIngest {
		return nil
	}
	diff := map[string]any{"eventType": eventType, "delivered": res.Delivered}
	if res.Status != 0 {
		diff["status"] = res.Status
	}
	if res.Kind != "" {
		diff["kind"] = string(res.Kind)
	}
	return m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
		WorkspaceID: s.WorkspaceID(),
		Actor:       s.Actor(),
		Action:      events.ActionWebhookEndpointTest,
		TargetType:  webhookendpoint.Label,
		TargetID:    strconv.FormatInt(e.WebhookEndpoint.ID, 10),
		TargetName:  urlName(e.WebhookEndpoint.URL),
		Diff:        diff,
	})
}

// urlName is the origin of the endpoint's URL, the form the Audit log names it by: its path, its query
// and its userinfo may hold a secret.
func urlName(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// open is the Endpoint of e with its secret and its health (HealthOf), read from s when e was read
// without it.
func (m *Module) open(ctx context.Context, s *ent.Scoped, e *ent.WebhookEndpoint) (Endpoint, error) {
	if e.Edges.Health == nil {
		health, err := s.WebhookEndpointHealth().Query().Where(webhookendpointhealth.WebhookEndpointID(e.ID)).Only(ctx)
		if err != nil {
			return Endpoint{}, err
		}
		e.Edges.Health = health
	}
	secret, previous, err := m.secretsOf(e)
	if err != nil {
		return Endpoint{}, err
	}
	return Endpoint{WebhookEndpoint: e, Secret: secret, PreviousSecret: previous}, nil
}

// secretsOf opens the endpoint's signing secret and, while a rotation's overlap runs by the
// Instance clock, the previous one: every live secret signs a delivery.
func (m *Module) secretsOf(e *ent.WebhookEndpoint) (secret, previous string, err error) {
	opened, err := m.cipher.Decrypt(e.SecretEncrypted)
	if err != nil {
		return "", "", err
	}
	if e.PreviousSecretEncrypted == nil || !secretoverlap.Runs(e.PreviousSecretExpiresAt, m.now()) {
		return string(opened), "", nil
	}
	old, err := m.cipher.Decrypt(*e.PreviousSecretEncrypted)
	if err != nil {
		return "", "", err
	}
	return string(opened), string(old), nil
}

func (m *Module) checkTypes(types []string) error {
	for _, name := range types {
		if !SelectionOf(name).valid() {
			return errInvalidEventTypes
		}
	}
	if slices.Contains(types, events.NameAuditEntry) && !m.licensed() {
		return ErrAuditNeedsLicense
	}
	return nil
}

// The unique constraint of an endpoint's health (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault("webhook_endpoint_health_webhook_endpoint_id_key", "a health row is made once, with its endpoint (Create)"),
)

// Create validates the URL, trimmed, and the event filter, generates the signing secret and
// stores it sealed, with the endpoint's health beside it (ADR 0168). The guard runs first in the
// write's transaction.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, in CreateInput) (Endpoint, error) {
	if in.Guard == nil {
		return Endpoint{}, ErrUnguarded
	}
	in.URL = strings.TrimSpace(in.URL)
	if !httpcall.ValidURL(in.URL) {
		return Endpoint{}, ErrInvalidURL
	}
	if err := m.checkTypes(in.EventTypes); err != nil {
		return Endpoint{}, err
	}
	if err := in.Authority.over(in.EventTypes); err != nil {
		return Endpoint{}, err
	}
	sealed, err := m.cipher.Encrypt([]byte(generateSecret()))
	if err != nil {
		return Endpoint{}, err
	}
	var e *ent.WebhookEndpoint
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(ts *ent.WorkspaceLocked) error {
		if err := in.Guard(ctx, ts); err != nil {
			return err
		}
		create := ts.WebhookEndpoint().Create().
			SetURL(in.URL).
			SetSecretEncrypted(sealed).
			SetEventTypes(in.EventTypes).
			SetAPIVersion(apiversion.Current)
		if in.Enabled != nil && !*in.Enabled {
			create = create.SetDisabledAt(m.now()).SetDisabledReason(webhookdisabled.ReasonOwner)
		}
		var err error
		if e, err = create.Save(ctx); err != nil {
			return err
		}
		e.Edges.Health, err = ts.WebhookEndpointHealth().Create().SetWebhookEndpointID(e.ID).Save(ctx)
		return err
	})
	if err != nil {
		return Endpoint{}, err
	}
	return m.open(ctx, s, e)
}

// Update applies the set fields, a URL trimmed, conditional on the revision the edit was made on
// (ADR 0119): an endpoint that moved past it is ErrRevisionChanged. An unknown id is ErrNotFound.
// A set Enabled adds the owner's move of the endpoint's health to the edit (toggle). The guard runs
// first in the write's transaction.
func (m *Module) Update(ctx context.Context, s *ent.Scoped, id int64, in UpdateInput) (Endpoint, error) {
	if in.Guard == nil {
		return Endpoint{}, ErrUnguarded
	}
	if u, ok := in.URL.Get(); ok {
		u = strings.TrimSpace(u)
		if !httpcall.ValidURL(u) {
			return Endpoint{}, ErrInvalidURL
		}
		in.URL = patch.Set(u)
	}
	types, _ := in.EventTypes.Get()
	if err := m.checkTypes(types); err != nil {
		return Endpoint{}, err
	}
	enabled, toggles := in.Enabled.Get()
	var e *ent.WebhookEndpoint
	err := retryHealth(ctx, func() error {
		return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked) error {
			if err := in.Guard(ctx, l); err != nil {
				return err
			}
			edit := l.WebhookEndpoint().EditAt(id, in.Revision)
			in.URL.ApplySet(edit.SetURL)
			in.EventTypes.ApplySet(edit.SetEventTypes)
			var err error
			if toggles {
				e, err = m.toggle(ctx, l.Scope(), edit, id, in.Revision, enabled)
			} else {
				e, err = edit.Refusing(ErrNotFound, ErrRevisionChanged).Save(ctx)
			}
			if err != nil {
				return err
			}
			return in.Authority.over(e.EventTypes)
		})
	})
	if err != nil {
		return Endpoint{}, db.NotFoundAs(err, ErrNotFound)
	}
	return m.open(ctx, s, e)
}

// over is nil when the caller may receive every type of the endpoint's resulting filter.
func (a Authority) over(types []string) error {
	if SelectsSuppression(types) {
		if err := allowed(a.Suppressions, memberships.PermSuppressionsManage); err != nil {
			return err
		}
	}
	if slices.Contains(types, events.NameAuditEntry) {
		return allowed(a.Audit, memberships.PermAuditRead)
	}
	return nil
}

// needsAuthority reports whether an endpoint selects the action only under a check of Authority.
func needsAuthority(action string) bool {
	return IsSuppressionAction(action) || action == events.NameAuditEntry
}

// allowed runs the check, or refuses for want of the Permission when the caller gave none.
func allowed(check func() error, needs memberships.Permission) error {
	if check == nil {
		return memberships.Refusal(needs)
	}
	return check()
}

// Delete removes the endpoint. An unknown id is ErrNotFound.
func (m *Module) Delete(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked) error {
		if err := l.WebhookEndpoint().DeleteOneID(id).Exec(ctx); err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		return nil
	})
}

// Get returns one endpoint. An unknown id is ErrNotFound.
func (m *Module) Get(ctx context.Context, s *ent.Scoped, id int64) (Endpoint, error) {
	e, err := withHealth(ctx, s, id)
	if err != nil {
		return Endpoint{}, db.NotFoundAs(err, ErrNotFound)
	}
	return m.open(ctx, s, e)
}

// List returns one page of the Workspace's endpoints, ascending by id.
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params, search string) (pagination.Page[Endpoint], error) {
	page, err := pagination.List(ctx, p, listQuery(s, search).Order(ent.Asc(webhookendpoint.FieldID)))
	if err != nil {
		return pagination.Page[Endpoint]{}, err
	}
	return page.MapErr(func(e *ent.WebhookEndpoint) (Endpoint, error) { return m.open(ctx, s, e) })
}

// listQuery is the endpoints a search lets through, with their health.
func listQuery(s *ent.Scoped, search string) *ent.WebhookEndpointQuery {
	q := s.WebhookEndpoint().Query().WithHealth()
	if search != "" {
		q.Where(webhookendpoint.URLContainsFold(search))
	}
	return q
}

// generateSecret returns a Standard Webhooks signing secret: the "whsec_" prefix
// plus base64 random bytes, the format the standard-webhooks library expects. It returns no
// error: crypto/rand.Read never fails (the runtime aborts if the system source does).
func generateSecret() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return "whsec_" + base64.StdEncoding.EncodeToString(b)
}
