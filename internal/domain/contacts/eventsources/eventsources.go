// Package eventsources owns a Workspace's platform Event sources, their inputs and Keys (ADR 0300).
package eventsources

import (
	"context"
	"errors"
	"time"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/eventsourcekey"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

var (
	ErrNotFound      = validation.NotFound("eventsources: event source input not found", i18n.ErrorsEventSourceNotFound)
	ErrKeyInvalid    = validation.Unauthorized("eventsources: invalid key", i18n.ErrorsEventSourceNotFound)
	errInputDisabled = validation.Denied("eventsources: input is disabled", i18n.ErrorsEventSourceInputDisabled)
	errArchived      = validation.Conflict("eventsources: input is archived", i18n.ErrorsEventSourceInputArchived).Coded(validation.CodeArchived)
	ErrKeyExists     = validation.Conflict("eventsources: input already holds an active key", i18n.ErrorsEventSourceKeyExists)
)

var constraints = db.Declare(
	db.Fault("event_source_identifies_input_message_key", "Identify intake claims the message ID with ON CONFLICT DO NOTHING"),
	db.Fault("eventsource_workspace_id_platform", "platform setup reuses the Event source with ON CONFLICT DO NOTHING"),
	db.Fault("eventsourceinput_workspace_id_event_source_id_is_default", "new inputs never use the historical Default namespace"),
	db.Fault("event_source_keys_prefix_key", "the prefix is drawn at random (credentials.EventSourceKey.Generate)"),
)

type Platform = string

const (
	quietAfter  = 24 * time.Hour
	quietMemory = 7 * 24 * time.Hour
	// Limit metadata writes for high-traffic Keys.
	activityGranularity = time.Minute
)

// InputView is a source and the safe metadata of one of its inputs.
type InputView struct {
	ID              int64
	Platform        Platform
	CreatedAt       time.Time
	InputID         int64
	InputName       string
	ServerOnly      bool
	Enabled         bool
	ArchivedAt      *time.Time
	LastDeliveredAt *time.Time
	KeyPrefix       *string
	KeyIssuedAt     *time.Time
	KeyExpiresAt    *time.Time
	KeyLastUsedAt   *time.Time
	PreviousKey     *PreviousKey
}

// InputState is where an input is in its life. The values are the contract's
// `SiteEventSourceInputState`.
type InputState string

// The members of InputState.
const (
	// InputActive takes deliveries.
	InputActive InputState = "active"
	// InputDisabled refuses deliveries and keeps its Keys.
	InputDisabled InputState = "disabled"
	// InputArchived is out of use with no Key until it is restored.
	InputArchived InputState = "archived"
)

// State is the one state of the two facts stored: an archived input that was disabled is disabled
// again once restored.
func (v InputView) State() InputState {
	switch {
	case v.ArchivedAt != nil:
		return InputArchived
	case !v.Enabled:
		return InputDisabled
	default:
		return InputActive
	}
}

// Issued contains safe metadata and, when a Key was issued, its one-time secret.
type Issued struct {
	Source InputView
	Key    string
}

type Module struct {
	unscoped      *scoped.Unscoped
	bus           *events.Bus
	now           func() time.Time
	checkPlatform func(context.Context, Platform) error
}

func New(unscoped *scoped.Unscoped, bus *events.Bus, now func() time.Time, checkPlatform func(context.Context, Platform) error) *Module {
	return &Module{unscoped: unscoped, bus: bus, now: now, checkPlatform: checkPlatform}
}

func view(source *ent.EventSource, input *ent.EventSourceInput, key *ent.EventSourceKey) InputView {
	out := InputView{ID: source.ID, Platform: source.Platform, CreatedAt: source.CreatedAt,
		InputID: input.ID, InputName: input.Name, ServerOnly: ServerOnly(input), Enabled: input.Enabled, ArchivedAt: input.ArchivedAt, LastDeliveredAt: input.LastDeliveredAt}
	if key != nil {
		out.KeyPrefix, out.KeyIssuedAt = &key.Prefix, &key.IssuedAt
		out.KeyExpiresAt, out.KeyLastUsedAt = key.ExpiresAt, key.LastUsedAt
	}
	return out
}

func validKey(now time.Time) predicate.EventSourceKey {
	return eventsourcekey.Or(eventsourcekey.ExpiresAtIsNil(), eventsourcekey.ExpiresAtGT(now))
}

func newestKey(q *ent.EventSourceKeyQuery, now time.Time) {
	q.Where(validKey(now)).Order(
		eventsourcekey.ByExpiresAt(entsql.OrderDesc(), entsql.OrderNullsFirst()),
		eventsourcekey.ByID(entsql.OrderDesc()),
	)
}

func inputView(input *ent.EventSourceInput) InputView {
	var key *ent.EventSourceKey
	if len(input.Edges.Keys) != 0 {
		key = input.Edges.Keys[0]
	}
	out := view(input.Edges.EventSource, input, key)
	out.PreviousKey = previousKey(input)
	return out
}

func (m *Module) List(ctx context.Context, s *scoped.Scoped) ([]InputView, error) {
	now := m.now()
	rows, err := s.EventSourceInput().QueryWithArchived().
		WithEventSource().WithKeys(func(q *ent.EventSourceKeyQuery) { newestKey(q, now) }).
		Order(ent.Asc(eventsourceinput.FieldEventSourceID, eventsourceinput.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]InputView, 0, len(rows))
	for _, row := range rows {
		out = append(out, inputView(row))
	}
	return out, nil
}

func findInput(ctx context.Context, s *scoped.Scoped, inputID int64, now time.Time) (*ent.EventSourceInput, error) {
	input, err := s.EventSourceInput().QueryWithArchived().Where(
		eventsourceinput.ID(inputID),
	).WithEventSource().WithKeys(func(q *ent.EventSourceKeyQuery) { newestKey(q, now) }).Only(ctx)
	if err == nil && input.ArchivedAt != nil {
		return nil, errArchived
	}
	return input, db.NotFoundAs(err, ErrNotFound)
}

// ReissueKey restores an input's access when no valid Key remains.
func (m *Module) ReissueKey(ctx context.Context, s *scoped.Scoped, inputID int64) (Issued, error) {
	var out Issued
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		return constraints.Write(ctx, ts, func() error {
			now := m.now()
			input, err := findInput(ctx, ts, inputID, now)
			if err != nil {
				return err
			}
			if len(input.Edges.Keys) != 0 {
				return ErrKeyExists
			}
			out, err = issueIn(ctx, ts, input, now)
			return err
		})
	})
	return out, err
}

func issueIn(ctx context.Context, s *scoped.Scoped, input *ent.EventSourceInput, now time.Time) (Issued, error) {
	issued := credentials.EventSourceKey.Generate()
	row, err := s.EventSourceKey().Create().SetEventSourceInputID(input.ID).
		SetPrefix(issued.Prefix).SetHash(credentials.HashSecret(issued.Secret)).SetIssuedAt(now).Save(ctx)
	if err != nil {
		return Issued{}, err
	}
	return Issued{Source: view(input.Edges.EventSource, input, row), Key: issued.Value}, nil
}

func revokeIn(ctx context.Context, s *scoped.Scoped, inputID int64) error {
	_, err := s.EventSourceKey().Delete().Where(eventsourcekey.EventSourceInputID(inputID)).Exec(ctx)
	return err
}

// RevokeKey removes all access while preserving the input and Visitor namespace.
func (m *Module) RevokeKey(ctx context.Context, s *scoped.Scoped, inputID int64) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		input, err := findInput(ctx, ts, inputID, m.now())
		if err != nil {
			return err
		}
		return revokeIn(ctx, ts, input.ID)
	})
}

// ServerOnly reports whether an input can vouch for asserted identity.
func ServerOnly(input *ent.EventSourceInput) bool {
	return input.TrustState == inputtrust.ServerOnly
}

// UpdateInput is the replacement of an input's name and trust declaration.
type UpdateInput struct {
	InputID    int64
	Name       string
	ServerOnly bool
}

// Update replaces the input's name and trust declaration in one transaction. Elevation revokes all
// credentials and issues a fresh one. Lowering trust preserves them.
func (m *Module) Update(ctx context.Context, s *scoped.Scoped, change UpdateInput) (Issued, error) {
	name, err := validation.Name(change.Name)
	if err != nil {
		return Issued{}, err
	}
	var out Issued
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		return constraints.Write(ctx, ts, func() error {
			now := m.now()
			input, err := findInput(ctx, ts, change.InputID, now)
			if err != nil {
				return err
			}
			if input.Name != name {
				if err := ts.EventSourceInput().UpdateOneID(input.ID).Where(eventsourceinput.ArchivedAtIsNil()).SetName(name).Exec(ctx); err != nil {
					return db.NotFoundAs(err, errArchived)
				}
				input.Name = name
			}
			state := inputTrust(change.ServerOnly)
			if input.TrustState == state {
				out.Source = inputView(input)
				return nil
			}
			if err := changeTrustIn(ctx, ts, input, state); err != nil {
				return err
			}
			input.TrustState = state
			if !change.ServerOnly {
				out.Source = inputView(input)
				return nil
			}
			if err := revokeIn(ctx, ts, input.ID); err != nil {
				return err
			}
			out, err = issueIn(ctx, ts, input, now)
			return err
		})
	})
	return out, err
}

// RecordDelivery writes the input's last delivery only when the stored moment is older than
// activityGranularity, as RecordKeyUse does for a Key (ADR 0326): a busy feed does not rewrite the row per item.
// A write that succeeds sets input.LastDeliveredAt too, for the next item of the same request.
func (m *Module) RecordDelivery(ctx context.Context, s *scoped.Scoped, input *ent.EventSourceInput) error {
	now := m.now()
	if input.LastDeliveredAt != nil && input.LastDeliveredAt.After(now.Add(-activityGranularity)) {
		return nil
	}
	err := s.EventSourceInput().Update().
		Where(eventsourceinput.ID(input.ID), eventsourceinput.Or(
			eventsourceinput.LastDeliveredAtIsNil(), eventsourceinput.LastDeliveredAtLTE(now.Add(-activityGranularity)),
		)).SetLastDeliveredAt(now).Exec(ctx)
	if err == nil {
		input.LastDeliveredAt = &now
	}
	return err
}

func (m *Module) RecordKeyUse(ctx context.Context, s *scoped.Scoped, key *ent.EventSourceKey) error {
	now := m.now()
	if key.LastUsedAt != nil && key.LastUsedAt.After(now.Add(-activityGranularity)) {
		return nil
	}
	return s.EventSourceKey().Update().
		Where(eventsourcekey.ID(key.ID), eventsourcekey.Or(
			eventsourcekey.LastUsedAtIsNil(), eventsourcekey.LastUsedAtLTE(now.Add(-activityGranularity)),
		)).SetLastUsedAt(now).Exec(ctx)
}

// Stalled reports every enabled input whose established delivery has stopped, narrowed by extra.
func (m *Module) Stalled(ctx context.Context, s *scoped.Scoped, extra ...predicate.EventSourceInput) ([]InputView, error) {
	now := m.now()
	rows, err := s.EventSourceInput().Query().
		Where(eventsourceinput.Enabled(true),
			eventsourceinput.HasKeysWith(validKey(now)),
			eventsourceinput.LastDeliveredAtLTE(now.Add(-quietAfter))).Where(extra...).
		WithEventSource().Order(ent.Asc(eventsourceinput.FieldEventSourceID, eventsourceinput.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]InputView, 0, len(rows))
	for _, row := range rows {
		out = append(out, inputView(row))
	}
	return out, nil
}

func (m *Module) Quiet(ctx context.Context, s *scoped.Scoped) ([]InputView, error) {
	return m.Stalled(ctx, s, eventsourceinput.LastDeliveredAtGTE(m.now().Add(-quietMemory)))
}

func (m *Module) resolve(ctx context.Context, presented string) (*ent.EventSourceKey, error) {
	parsed := credentials.EventSourceKey.Parse(presented)
	if parsed == nil {
		return nil, ErrKeyInvalid
	}
	row, err := m.unscoped.EventSourceKey.Query().
		Where(eventsourcekey.Prefix(parsed.Prefix), validKey(m.now()),
			eventsourcekey.HasEventSourceInputWith(eventsourceinput.ArchivedAtIsNil(),
				eventsourceinput.HasEventSourceWith(eventsource.HasWorkspaceWith(workspaces.Live())))).
		WithEventSourceInput(func(q *ent.EventSourceInputQuery) {
			q.WithEventSource(func(q *ent.EventSourceQuery) { q.WithWorkspace() })
		}).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrKeyInvalid
	}
	if err != nil {
		return nil, err
	}
	if !credentials.VerifySecret(parsed.Secret, row.Hash) {
		return nil, ErrKeyInvalid
	}
	// Ent loads edges in separate queries. Recheck the Key after loading trust so
	// a Key revoked by elevation cannot inherit its newly granted authority.
	valid, err := m.unscoped.EventSourceKey.Query().Where(eventsourcekey.ID(row.ID), validKey(m.now())).
		Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, ErrKeyInvalid
	}
	return row, nil
}

// ResolveOn authenticates a Key and its input before any payload is sent to the adapter.
func (m *Module) ResolveOn(ctx context.Context, platform Platform, presented string) (*ent.EventSourceKey, error) {
	row, err := m.resolve(ctx, presented)
	if err != nil {
		return nil, err
	}
	if row.Edges.EventSourceInput.Edges.EventSource.Platform != platform {
		return nil, ErrKeyInvalid
	}
	return row, nil
}

// CheckDelivery refuses intake for an authenticated input whose delivery is disabled.
func CheckDelivery(input *ent.EventSourceInput) error {
	if !input.Enabled {
		return errInputDisabled
	}
	return nil
}

// IsAdmissionRefusal reports a request-level refusal, independent of any item outcome.
func IsAdmissionRefusal(err error) bool {
	return errors.Is(err, ErrKeyInvalid) || errors.Is(err, errInputDisabled)
}

// AdmitIn rechecks admission and current trust in the transaction that applies a live item.
// Lock the input before the Key, the order used by archive and trust elevation.
func (m *Module) AdmitIn(ctx context.Context, s *scoped.Scoped, inputID, keyID int64) (*ent.EventSourceInput, error) {
	input, err := s.EventSourceInput().Query().Where(eventsourceinput.ID(inputID),
		eventsourceinput.HasEventSourceWith(eventsource.HasWorkspaceWith(workspaces.Live()))).
		ForShare().Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrKeyInvalid)
	}
	key, err := s.EventSourceKey().Query().Where(eventsourcekey.ID(keyID),
		eventsourcekey.EventSourceInputID(inputID)).ForShare().Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrKeyInvalid)
	}
	// Read expiry after waiting for the lock. A previous Key may expire while it waits.
	if key.ExpiresAt != nil && !key.ExpiresAt.After(m.now()) {
		return nil, ErrKeyInvalid
	}
	return input, CheckDelivery(input)
}
