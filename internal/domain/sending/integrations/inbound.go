package integrations

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationkeyrotation"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The inbound side of an Integration (ADR 0254): its own hook key, and, in adapter.go, the Inbound
// adapter its provider callbacks are read with. The Callback interpretation
// (internal/domain/sending/callbackinterpretation) opens an Integration by its key (ByIngestKey),
// then asks this module for the adapter's settings; everything an API reads or writes goes through
// here.

// ByIngestKey is the Integration whose hook URL ends in key, of a live Workspace: a Workspace in
// its deletion window takes no new data (ADR 0043), so its keys name nothing. An archived
// Integration is found, since it still reads the callbacks of mail sent through it (ADR 0049). The
// key names the Workspace before any scope exists, so this reads on the raw client and uses it for
// nothing else (docs/architecture/workspace-scoping.md, Workspace scoping). An unknown key is ErrNotFound.
func (m *Ingest) ByIngestKey(ctx context.Context, c *ent.Unscoped, key string) (*ent.Integration, error) {
	row, err := c.Integration.Query().
		Where(
			integration.Or(
				integration.IngestKey(key),
				// The key a rotation replaced reads callbacks until its overlap ends (ADR 0344).
				integration.HasKeyRotationsWith(
					integrationkeyrotation.PreviousIngestKey(key),
					integrationkeyrotation.PreviousKeyExpiresAtGT(m.now()),
				),
			),
			integration.HasWorkspaceWith(workspaces.Live()),
		).
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return row, nil
}

// Get finds the Integration of a callback replayed after it was received.
func (m *Ingest) Get(ctx context.Context, s *ent.Scoped, id int64) (*ent.Integration, error) {
	return get(ctx, s, id)
}

// HookURL is where the provider posts this Integration's callbacks.
func (m *Module) HookURL(row *ent.Integration) string { return m.hookURL(row.IngestKey) }

// HookURL is the public address of an Integration's Ingest hook.
func (m *Ingest) HookURL(row *ent.Integration) string { return hookURL(m.ingestURL, row.IngestKey) }

func (m *Module) hookURL(key string) string { return hookURL(m.ingestURL, key) }

// hookURL is the hook URL of an ingest key.
func hookURL(ingestURL origin.Origin, key string) string {
	return paths.HookEndpoint.Link(key).On(ingestURL)
}

// inboundSide is what an Integration write leaves behind on the inbound side: the Inbound adapter
// with its sealed settings. apply is false when the write does not touch it (the row keeps what it
// has stored); true with everything nil clears it.
type inboundSide struct {
	apply   bool
	adapter *inboundadapter.Adapter
	sealed  *string
}

// inboundChange is the inbound part of a write: the Inbound adapter with its settings, and
// whether the retiring secret of every rotating pair is dropped.
type inboundChange struct {
	adapter       patch.Field[inbound.Input]
	retireSecrets bool
	// provider is the Provider of the Integration, whose manifest lists the adapters it takes.
	provider providers.ID
}

// sealInbound validates a write's Inbound adapter against the stored one and returns what to store.
// Changing the adapter carries nothing over: no secret of the old one is valid for the new, so its
// settings must be given in full. Within one a secret that is blank keeps its stored value, and a new
// value rotates it: the old current value stays accepted, as the retiring one, until retired.
func (m *Module) sealInbound(ctx context.Context, row *ent.Integration, in inboundChange) (inboundSide, error) {
	if input, set := in.adapter.Get(); set {
		sealed, err := m.sealAdapter(ctx, in.provider, row, input, in.retireSecrets)
		if err != nil {
			return inboundSide{}, err
		}
		adapter := input.Adapter
		return inboundSide{apply: true, adapter: &adapter, sealed: &sealed}, nil
	}
	if row == nil || row.InboundAdapter == nil {
		return inboundSide{}, nil
	}
	if in.adapter.IsClear() {
		return inboundSide{apply: true}, nil
	}
	if in.retireSecrets {
		sealed, ok, err := m.retireAdapter(row)
		if err != nil || !ok {
			return inboundSide{}, err
		}
		return inboundSide{apply: true, adapter: row.InboundAdapter, sealed: &sealed}, nil
	}
	return inboundSide{}, nil
}

// keyRotationOverlap is how long the hook URL a rotation replaced keeps reading callbacks (ADR 0344).
const keyRotationOverlap = 24 * time.Hour

var errKeyRotationInProgress = validation.Conflict("integrations: a key rotation is in its overlap", i18n.ErrorsIntegrationKeyRotationInProgress)

// KeyRotation is a rotation of an Integration's hook key and its overlap.
type KeyRotation struct {
	// ID is the rotation's record.
	ID int64
	// View is the Integration after the rotation.
	View View
	// StartedAt is when the new key took over.
	StartedAt time.Time
	// PreviousKeyExpiresAt is when the previous hook URL stops reading callbacks.
	PreviousKeyExpiresAt time.Time
}

// RotateKey gives the Integration a new hook key and answers the rotation with its View: the new key
// takes over at once, and the previous hook URL keeps reading callbacks for 24 hours (ADR 0344). It
// follows the Event source's Key rotation: the replaced key is kept in a rotation record with its
// start and the end of its overlap, and a rotation while the overlap of the last one runs is a
// conflict. The check and the write are under the Workspace lock, so two rotations cannot both pass
// it. The writes are audited like any other; the keys themselves never reach an entry.
//
// A provider the app points at the hook (a Telegram bot that holds its webhook, an SMS sender whose
// callbacks the app registered) is pointed at the new URL first, before the lock is taken; its
// refusal refuses the rotation and the old key stays. A WhatsApp number is pointed after the save,
// since Meta checks the new URL first, and its refusal takes the rotation back (moveNumberCallback). A sender or an account that changed while the
// Provider was asked is ErrRevisionChanged, and a rotation that is not saved points the Provider back
// (undoHook). A deleted Integration keeps its key: it is ErrNotFound, as an unknown id is.
func (m *Module) RotateKey(ctx context.Context, s *ent.Scoped, id int64) (KeyRotation, error) {
	key := credentials.GenerateIngestKey()
	asked, err := m.askToRepoint(ctx, s, id, key)
	if err != nil {
		return KeyRotation{}, err
	}
	var row *ent.Integration
	var rotation KeyRotation
	var previousKey string
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		return constraints.Write(ctx, ts, func() error {
			current, err := m.editable(ctx, ts, id)
			if err != nil {
				return err
			}
			now := m.now().Truncate(time.Microsecond)
			if err := refuseRunningRotation(ctx, ts, id, now); err != nil {
				return err
			}
			if err := m.requireStillAsked(ctx, ts, asked, current); err != nil {
				return err
			}
			// A completed rotation's record is dropped, as the Event source's expired Key is: the
			// records stay bounded across rotations.
			if _, err := ts.IntegrationKeyRotation().Delete().
				Where(integrationkeyrotation.IntegrationID(id), integrationkeyrotation.PreviousKeyExpiresAtLTE(now)).Exec(ctx); err != nil {
				return err
			}
			previousKey = current.IngestKey
			started, err := ts.IntegrationKeyRotation().Create().
				SetIntegrationID(id).
				SetPreviousIngestKey(current.IngestKey).
				SetStartedAt(now).
				SetPreviousKeyExpiresAt(now.Add(keyRotationOverlap)).
				Save(ctx)
			if err != nil {
				return err
			}
			rotation = KeyRotation{ID: started.ID, StartedAt: started.StartedAt, PreviousKeyExpiresAt: started.PreviousKeyExpiresAt}
			upd := ts.Integration().UpdateOneID(id).Where(integration.DiscardedAtIsNil()).SetIngestKey(key)
			if asked.sealed != nil {
				upd.SetConfigEncrypted(*asked.sealed)
			}
			row, err = upd.Save(ctx)
			return err
		})
	})
	if err != nil {
		m.undoHook(ctx, s, id, asked.hook)
		return KeyRotation{}, db.NotFoundAs(err, ErrNotFound)
	}
	switch row.Channel {
	case channels.WhatsApp:
		if err := m.moveNumberCallback(ctx, s, row, rotation.ID, previousKey); err != nil {
			return KeyRotation{}, err
		}
	case channels.Email, channels.SMS, channels.Telegram:
	}
	rotation.View, err = m.viewOf(ctx, s, row)
	return rotation, err
}

// askToRepoint points the Provider of the Integration id at the hook of key, before the rotation
// takes the Workspace lock. It names no sender as read for one the app never points a Provider at,
// which no change meanwhile can refuse.
func (m *Module) askToRepoint(ctx context.Context, s *ent.Scoped, id int64, key string) (askedEdit, error) {
	row, err := m.editable(ctx, s, id)
	if err != nil {
		return askedEdit{}, err
	}
	// A rotation during an overlap asks the Provider nothing.
	if err := refuseRunningRotation(ctx, s, id, m.now()); err != nil {
		return askedEdit{}, err
	}
	kind, err := m.kindOfRow(ctx, row)
	if err != nil || (kind.hooked == nil && !row.Channel.KeepsCallbackSetup()) {
		return askedEdit{}, err
	}
	basis, err := m.accountBasis(ctx, s, row.ConnectionID)
	if err != nil {
		return askedEdit{}, err
	}
	asked := askedEdit{read: row, basis: basis}
	if kind.hooked != nil {
		asked.hook, err = kind.hooked.repoint(ctx, m, s, row, key)
	} else {
		asked.sealed, asked.hook, err = m.repointGeneric(ctx, s, row, key)
	}
	return asked, err
}

// refuseRunningRotation is errKeyRotationInProgress while the overlap of the last rotation runs.
func refuseRunningRotation(ctx context.Context, s *ent.Scoped, id int64, now time.Time) error {
	running, err := s.IntegrationKeyRotation().Query().
		Where(integrationkeyrotation.IntegrationID(id), integrationkeyrotation.PreviousKeyExpiresAtGT(now)).
		Exist(ctx)
	if err == nil && running {
		return errKeyRotationInProgress
	}
	return err
}
