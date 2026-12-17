// Package eventsources owns a Workspace's Event sources (ADR 0236): its door, per customer data
// platform, for the Events and Identify calls the platform forwards. The Event source is made on the
// platform's first connect and stays for its Visitors; what is managed is its Key, which the platform
// sends as a bearer and which is kept as a prefix and a hash like an API token's
// (credentials.EventSourceKey, VerifySecret). IssueKey makes the Event source if there is none, and
// answers a new Key once, as the first connect and a regeneration alike; RevokeKey takes the Key away
// (the disconnect) and leaves the Event source, so its Visitors and its dedup namespace continue when
// a Key is issued again. An Event source without a Key resolves for no one. RecordDelivery keeps when an
// Event source last delivered, and Quiet reads the ones that stopped.
//
// It holds the raw *ent.Client for Resolve alone: a presented Key names its Event source, and with
// it the Workspace, before any scope exists. Every other function takes a *ent.Scoped.
package eventsources

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	// ErrNotFound means the Workspace has no Event source of the platform: it never connected.
	ErrNotFound = validation.NotFound("eventsources: event source not found", i18n.ErrorsEventSourceNotFound)
	// ErrKeyInvalid means the presented Key names no connected Event source of a live Workspace.
	ErrKeyInvalid = validation.Unauthorized("eventsources: invalid key", i18n.ErrorsEventSourceNotFound)
)

// The unique constraints of the table this package writes (ADR 0106).
var constraints = db.Declare(
	db.Fault("event_source_identifies_source_message_key", "Identify intake claims the message ID with ON CONFLICT DO NOTHING"),
	db.Fault("eventsource_workspace_id_platform", "the first connect claims the row with ON CONFLICT DO NOTHING (IssueKey), and the row that holds the platform is updated"),
	db.Fault("event_sources_key_prefix_key", "the prefix is drawn at random (credentials.EventSourceKey.Generate)"),
)

// Platform is a customer data platform an Event source receives from.
type Platform = string

// A Quiet Event source (GLOSSARY) delivered within quietMemory and has delivered nothing for
// quietAfter.
const (
	quietAfter  = 24 * time.Hour
	quietMemory = 7 * 24 * time.Hour
)

// deliveryGranularity is how old the recorded delivery gets before the next one is recorded, so that a
// platform that sends many messages a second does not queue them behind the one row.
const deliveryGranularity = time.Minute

// Issued is an Event source with its Key, shown to the caller once: only the prefix and a hash of
// the Key are stored.
type Issued struct {
	Source *ent.EventSource
	Key    string
}

// Module holds the shared collaborators; it is stateless otherwise.
type Module struct {
	unscoped      *ent.Unscoped
	bus           *events.Bus
	now           func() time.Time
	checkPlatform func(context.Context, Platform) error
}

// New builds the module.
func New(unscoped *ent.Unscoped, bus *events.Bus, now func() time.Time, checkPlatform func(context.Context, Platform) error) *Module {
	return &Module{unscoped: unscoped, bus: bus, now: now, checkPlatform: checkPlatform}
}

// List returns the Workspace's Event sources, oldest first: every platform that was connected,
// one that was disconnected since included (its Key is nil).
func (m *Module) List(ctx context.Context, s *ent.Scoped) ([]*ent.EventSource, error) {
	return s.EventSource().Query().Order(ent.Asc(eventsource.FieldID)).All(ctx)
}

// IssueKey issues the platform's Key and returns it with its Event source: the first connect makes
// the Event source, a later call replaces the Key it holds (the old one stops working at once) or
// gives a disconnected one a Key again, the same row with its Visitors.
func (m *Module) IssueKey(ctx context.Context, s *ent.Scoped, platform Platform) (Issued, error) {
	platformErr := m.checkPlatform(ctx, platform)
	var out Issued
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return constraints.Write(ctx, ts, func() error {
			issued := credentials.EventSourceKey.Generate()
			hash := credentials.HashSecret(issued.Secret)
			if platformErr == nil {
				// The first connect claims the platform's row with its Key; a row already there (an earlier
				// connect, a concurrent one that won the claim) takes the Key by an update, so two
				// concurrent connects are two regenerations in a row and the later Key holds.
				id, err := ts.EventSource().Create().
					SetPlatform(platform).
					SetKeyPrefix(issued.Prefix).
					SetKeyHash(hash).
					SetKeyIssuedAt(m.now()).
					OnConflictColumns(eventsource.FieldWorkspaceID, eventsource.FieldPlatform).
					DoNothing().
					ID(ctx)
				claimed, err := db.Inserted(err)
				if err != nil {
					return err
				}
				if claimed {
					row, err := ts.EventSource().Get(ctx, id)
					out = Issued{Source: row, Key: issued.Value}
					return err
				}
			}
			row, err := ts.EventSource().Query().Where(eventsource.PlatformEQ(platform)).Only(ctx)
			if ent.IsNotFound(err) && platformErr != nil {
				return platformErr
			}
			if err != nil {
				return err
			}
			update := ts.EventSource().UpdateOneID(row.ID)
			// Rotation of a connected source is local. A new connection needs an available adapter.
			if platformErr != nil {
				update.Where(eventsource.KeyPrefixNotNil())
			}
			row, err = update.
				SetKeyPrefix(issued.Prefix).
				SetKeyHash(hash).
				SetKeyIssuedAt(m.now()).
				Save(ctx)
			if ent.IsNotFound(err) && platformErr != nil {
				return platformErr
			}
			out = Issued{Source: row, Key: issued.Value}
			return err
		})
	})
	if err != nil {
		return Issued{}, err
	}
	return out, nil
}

// RevokeKey takes the platform's Key away: it stops working at once. The Event source stays with its
// Visitors, its dedup namespace and its server-only declaration. Revoking a Key that is not held is
// a no-op; a platform that never connected is ErrNotFound.
func (m *Module) RevokeKey(ctx context.Context, s *ent.Scoped, platform Platform) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		row, err := ts.EventSource().Query().Where(eventsource.PlatformEQ(platform)).Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		if row.KeyPrefix == nil {
			return nil
		}
		return ts.EventSource().UpdateOneID(row.ID).ClearKeyPrefix().ClearKeyHash().ClearKeyIssuedAt().Exec(ctx)
	})
}

// SetServerOnly sets whether the platform's Event source receives only from server-side sources:
// its Identify calls are then proven (ADR 0236). A platform that never connected is ErrNotFound.
func (m *Module) SetServerOnly(ctx context.Context, s *ent.Scoped, platform Platform, serverOnly bool) (*ent.EventSource, error) {
	var out *ent.EventSource
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		row, err := ts.EventSource().Query().Where(eventsource.PlatformEQ(platform)).Only(ctx)
		if err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		out, err = ts.EventSource().UpdateOneID(row.ID).SetServerOnly(serverOnly).Save(ctx)
		return err
	})
	return out, err
}

// RecordDelivery records that the Event source delivered now: the intake calls it for an Event or an
// Identify it took. A delivery within a minute of the recorded one changes nothing.
func (m *Module) RecordDelivery(ctx context.Context, s *ent.Scoped, id int64) error {
	now := m.now()
	return s.EventSource().Update().
		Where(eventsource.ID(id), eventsource.Or(
			eventsource.LastDeliveredAtIsNil(),
			eventsource.LastDeliveredAtLTE(now.Add(-deliveryGranularity)),
		)).
		SetLastDeliveredAt(now).
		Exec(ctx)
}

// Quiet returns the Workspace's Quiet Event sources, oldest first: connected, with a last delivery in
// the last 7 days and none for 24 hours. One without a Key is disconnected by a member's choice, and
// one that never delivered has not stopped, so neither is quiet.
func (m *Module) Quiet(ctx context.Context, s *ent.Scoped) ([]*ent.EventSource, error) {
	now := m.now()
	return s.EventSource().Query().
		Where(
			eventsource.KeyPrefixNotNil(),
			eventsource.LastDeliveredAtLTE(now.Add(-quietAfter)),
			eventsource.LastDeliveredAtGTE(now.Add(-quietMemory)),
		).
		Order(ent.Asc(eventsource.FieldID)).
		All(ctx)
}

// Resolve is the connected Event source a presented Key names, with its Workspace loaded
// (Edges.Workspace; WorkspaceID names it): the intake's way in, before any scope exists. A value
// that is no Key, one that matches no Event source (a revoked Key is held by none) and a Workspace
// that is not live are all ErrKeyInvalid.
func (m *Module) Resolve(ctx context.Context, presented string) (*ent.EventSource, error) {
	parsed := credentials.EventSourceKey.Parse(presented)
	if parsed == nil {
		return nil, ErrKeyInvalid
	}
	row, err := m.unscoped.EventSource.Query().
		Where(eventsource.KeyPrefix(parsed.Prefix), eventsource.HasWorkspaceWith(workspaces.Live())).
		WithWorkspace().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrKeyInvalid
	}
	if err != nil {
		return nil, err
	}
	if row.KeyHash == nil || !credentials.VerifySecret(parsed.Secret, *row.KeyHash) {
		return nil, ErrKeyInvalid
	}
	return row, nil
}

// ResolveOn is Resolve for the intake of one platform: a Key of an Event source of another platform
// names no Event source there, and is ErrKeyInvalid.
func (m *Module) ResolveOn(ctx context.Context, platform Platform, presented string) (*ent.EventSource, error) {
	row, err := m.Resolve(ctx, presented)
	if err != nil {
		return nil, err
	}
	if row.Platform != platform {
		return nil, ErrKeyInvalid
	}
	return row, nil
}
