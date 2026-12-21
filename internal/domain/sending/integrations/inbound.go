package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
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
		Where(integration.IngestKey(key), integration.HasWorkspaceWith(workspaces.Live())).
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
func (m *Ingest) HookURL(row *ent.Integration) string { return hookURL(m.appURL, row.IngestKey) }

func (m *Module) hookURL(key string) string { return hookURL(m.appURL, key) }

// hookURL is the hook URL of an ingest key.
func hookURL(appURL origin.Origin, key string) string {
	return paths.HookEndpoint.Link(key).On(appURL)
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

// RegenerateKey gives the Integration a new hook key and answers its View: the old hook URL
// stops working at once. The write is audited like any other edit of the Integration; the key
// itself never reaches the entry.
//
// A provider the app points at the hook (a Telegram bot that holds its webhook, an SMS sender whose
// callbacks the app registered) is pointed at the new URL first; its refusal refuses the
// regeneration and the old key stays. A deleted Integration keeps its key: it is ErrNotFound, as an unknown id is.
func (m *Module) RegenerateKey(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
	key := credentials.GenerateIngestKey()
	var row *ent.Integration
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		current, err := m.editable(ctx, ts, id)
		if err != nil {
			return err
		}
		kind, err := m.kindOfRow(ctx, current)
		if err != nil {
			return err
		}
		var sealed *string
		if kind.repoint != nil {
			if sealed, err = kind.repoint(m, ctx, ts, current, key); err != nil {
				return err
			}
		}
		upd := ts.Integration().UpdateOneID(id).Where(integration.DiscardedAtIsNil()).SetIngestKey(key)
		if sealed != nil {
			upd.SetConfigEncrypted(*sealed)
		}
		row, err = upd.Save(ctx)
		return err
	})
	if err != nil {
		return View{}, db.NotFoundAs(err, ErrNotFound)
	}
	return m.viewOf(ctx, s, row)
}
