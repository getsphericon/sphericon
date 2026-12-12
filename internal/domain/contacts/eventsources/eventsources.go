// Package eventsources owns a Workspace's Event sources (ADR 0236): its door, per customer data
// platform, for the Events and Identify calls the platform forwards. An Event source has a Key,
// which the platform sends as a bearer and which is kept as a prefix and a hash like an API token's
// (credentials.EventSourceKey, VerifySecret). Creating an Event source and regenerating its Key
// answer the Key once. Removing an Event source archives it (ADR 0100), and creating the platform's Event
// source again brings the same row back with a new Key.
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
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	// ErrAlreadyExists means the Workspace already has a live Event source of the platform.
	ErrAlreadyExists = validation.ConflictField(fieldname.Platform, "eventsources: the platform already has an event source", i18n.ErrorsEventSourceExists)
	// ErrNotFound means the Workspace has no live Event source with that id.
	ErrNotFound = validation.NotFound("eventsources: event source not found", i18n.ErrorsEventSourceNotFound)
	// ErrKeyInvalid means the presented Key names no live Event source of a live Workspace.
	ErrKeyInvalid = validation.Unauthorized("eventsources: invalid key", i18n.ErrorsEventSourceNotFound)
)

// The unique constraints of the table this package writes (ADR 0106).
var constraints = db.Declare(
	db.Refusal("eventsource_workspace_id_platform", ErrAlreadyExists),
	db.Fault("event_sources_key_prefix_key", "the prefix is drawn at random (credentials.EventSourceKey.Generate)"),
)

// Platform is a customer data platform an Event source receives from.
type Platform = eventsource.Platform

// Issued is an Event source with its Key, shown to the caller once: only the prefix and a hash of
// the Key are stored.
type Issued struct {
	Source *ent.EventSource
	Key    string
}

// Module holds the shared collaborators; it is stateless otherwise.
type Module struct {
	client *ent.Client
	bus    *events.Bus
	now    func() time.Time
}

// New builds the module.
func New(client *ent.Client, bus *events.Bus, now func() time.Time) *Module {
	return &Module{client: client, bus: bus, now: now}
}

// List returns the Workspace's live Event sources, oldest first.
func (m *Module) List(ctx context.Context, s *ent.Scoped) ([]*ent.EventSource, error) {
	return s.EventSource().Query().Order(ent.Asc(eventsource.FieldID)).All(ctx)
}

// Create makes the Event source of the platform and returns it with its Key. One the Workspace
// removed before is brought back, the same row with a new Key. A platform that has a live one is
// ErrAlreadyExists.
func (m *Module) Create(ctx context.Context, s *ent.Scoped, platform Platform) (Issued, error) {
	var out Issued
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return constraints.Write(ctx, ts, func() error {
			// A removed Event source of the platform comes back; a live one trips the unique index of
			// (Workspace, platform), which is ErrAlreadyExists.
			row, err := ts.EventSource().QueryArchived().Where(eventsource.PlatformEQ(platform)).Only(ctx)
			if err != nil && !ent.IsNotFound(err) {
				return err
			}
			issued := credentials.EventSourceKey.Generate()
			if err == nil {
				if err := ts.EventSource().Unarchive(ctx, row.ID); err != nil {
					return err
				}
				row, err = m.replaceKey(ctx, ts, row.ID, issued)
				out = Issued{Source: row, Key: issued.Value}
				return err
			}
			row, err = ts.EventSource().Create().
				SetPlatform(platform).
				SetKeyPrefix(issued.Prefix).
				SetKeyHash(credentials.HashSecret(issued.Secret)).
				Save(ctx)
			out = Issued{Source: row, Key: issued.Value}
			return err
		})
	})
	if err != nil {
		return Issued{}, err
	}
	return out, nil
}

// Regenerate replaces the Key of the live Event source with the id and returns the new one; the
// old Key stops working at once. An unknown, foreign or removed Event source is ErrNotFound.
func (m *Module) Regenerate(ctx context.Context, s *ent.Scoped, id int64) (Issued, error) {
	var out Issued
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		issued := credentials.EventSourceKey.Generate()
		row, err := m.replaceKey(ctx, ts, id, issued)
		if err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		out = Issued{Source: row, Key: issued.Value}
		return nil
	})
	if err != nil {
		return Issued{}, err
	}
	return out, nil
}

// SetServerOnly sets whether the live Event source with the id receives only from server-side
// sources: its Identify calls are then proven (ADR 0236). An unknown, foreign or removed Event
// source is ErrNotFound.
func (m *Module) SetServerOnly(ctx context.Context, s *ent.Scoped, id int64, serverOnly bool) (*ent.EventSource, error) {
	var out *ent.EventSource
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		row, err := ts.EventSource().UpdateOneID(id).Where(eventsource.ArchivedAtIsNil()).SetServerOnly(serverOnly).Save(ctx)
		out = row
		return db.NotFoundAs(err, ErrNotFound)
	})
	return out, err
}

// Archive archives the live Event source with the id and returns it (ADR 0100): its Key stops
// working, and creating the platform's Event source again brings it back with a new Key. An unknown,
// foreign or already archived one is ErrNotFound.
func (m *Module) Archive(ctx context.Context, s *ent.Scoped, id int64) (*ent.EventSource, error) {
	var out *ent.EventSource
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		if err := db.NotFoundAs(ts.EventSource().Archive(ctx, id, m.now()), ErrNotFound); err != nil {
			return err
		}
		row, err := ts.EventSource().QueryArchived().Where(eventsource.ID(id)).Only(ctx)
		out = row
		return err
	})
	return out, err
}

// Resolve is the live Event source a presented Key names, with its Workspace loaded
// (Edges.Workspace; WorkspaceID names it): the intake's way in, before any scope exists. A value
// that is no Key, one that matches no Event source, a removed Event source and a Workspace that is
// not live are all ErrKeyInvalid.
func (m *Module) Resolve(ctx context.Context, presented string) (*ent.EventSource, error) {
	parsed := credentials.EventSourceKey.Parse(presented)
	if parsed == nil {
		return nil, ErrKeyInvalid
	}
	row, err := m.client.EventSource.Query().
		Where(eventsource.KeyPrefix(parsed.Prefix), eventsource.ArchivedAtIsNil(), eventsource.HasWorkspaceWith(workspaces.Live())).
		WithWorkspace().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrKeyInvalid
	}
	if err != nil {
		return nil, err
	}
	if !credentials.VerifySecret(parsed.Secret, row.KeyHash) {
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

// replaceKey sets the new Key on the live Event source with the id.
func (m *Module) replaceKey(ctx context.Context, ts *ent.Scoped, id int64, issued credentials.Issued) (*ent.EventSource, error) {
	return ts.EventSource().UpdateOneID(id).Where(eventsource.ArchivedAtIsNil()).
		SetKeyPrefix(issued.Prefix).
		SetKeyHash(credentials.HashSecret(issued.Secret)).
		SetRegeneratedAt(m.now()).
		Save(ctx)
}
