package integrations

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// View is an Integration as its Workspace's members and agents read it, built once for every
// surface (ADR 0111): the row, the provider config, the Inbound adapter's settings without a secret, the hook URL
// its provider posts callbacks to. Each
// surface maps it to its own resource.
type View struct {
	Row        *ent.Integration
	ProviderID providers.ID
	// ConnectionHold is why the Connection the Integration sends through holds it (ADR 0327): its
	// provider stopped the account or refused its credentials; or, for a sender of a Provider that is
	// not a Built-in provider with no Connection, holdreason.NoConnection. "" when nothing holds it.
	ConnectionHold holdreason.Reason
	// Config is the provider config with its secrets left out.
	Config RedactedConfig
	// Warnings are what is wrong with the Integration's settings, by code and property.
	Warnings []connections.CheckWarning
	// Inbound is the Inbound adapter the Integration reads its callbacks with, nil when it names none.
	Inbound *InboundView
	// InboundAdapters are the Inbound adapters the Integration's provider lets a caller choose
	// among: none where its adapter is fixed or it takes none.
	InboundAdapters []providercatalog.InboundAdapter
	// HookURL is where the provider posts the Integration's callbacks.
	HookURL string
	// LastDeliveryNoticeAt is the receipt time of the latest accepted Delivery notice, if any.
	LastDeliveryNoticeAt *time.Time
	// BuiltIn is the Provider's own flag: a sender of a Built-in provider has no Connection.
	BuiltIn bool
	// NeedsAttention says a Member should look at the sender (ADR 0305): its Provider refused the
	// authorization, its settings or its Provider limit carry a warning, or the delivery
	// notifications it takes are not set up. The server decides it, and so does it for a setup step
	// that needs the Workspace (outboundmessages.Module.MarkSetupAttention); the console shows it.
	NeedsAttention bool
}

// View reads the Integration of the id as a View. An unknown id is ErrNotFound.
func (m *Module) View(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
	row, err := m.Get(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return m.viewOf(ctx, s, row)
}

// externalIntegrations selects kept senders for real messages, excluding those of a Built-in
// provider (a generic sender with no Connection).
func externalIntegrations(s *ent.Scoped) *ent.IntegrationQuery {
	return s.Integration().Query().Where(integration.ConnectionIDNotNil()).
		Order(ent.Asc(integration.FieldID))
}

// ExternalSenders lists the Workspace's real senders for setup, including disabled ones.
func (m *Module) ExternalSenders(ctx context.Context, s *ent.Scoped) ([]*ent.Integration, error) {
	return externalIntegrations(s).All(ctx)
}

// All reads every kept Integration of the Workspace as a View, ascending by id.
func (m *Module) All(ctx context.Context, s *ent.Scoped) ([]View, error) {
	rows, err := withState(s).Order(ent.Asc(integration.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return m.views(ctx, s, rows)
}

// OfConnection reads the kept senders that send through the Connection as Views, ascending by id.
func (m *Module) OfConnection(ctx context.Context, s *ent.Scoped, connectionID int64) ([]View, error) {
	rows, err := withState(s).Where(integration.ConnectionIDEQ(connectionID)).Order(ent.Asc(integration.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return m.views(ctx, s, rows)
}

// List reads one page of the Workspace's kept Integrations as Views, ascending by id.
func (m *Module) List(ctx context.Context, s *ent.Scoped, p pagination.Params) (pagination.Page[View], error) {
	page, err := pagination.List(ctx, p, withState(s).Order(ent.Asc(integration.FieldID)))
	if err != nil {
		return pagination.Page[View]{}, err
	}
	views, err := m.views(ctx, s, page.Items)
	if err != nil {
		return pagination.Page[View]{}, err
	}
	return pagination.Page[View]{
		Items: views, Page: page.Page, PageSize: page.PageSize, TotalItems: page.TotalItems, TotalPages: page.TotalPages,
	}, nil
}

// Page reads one page of the Workspace's kept Integrations as Views, newest first with the id as the
// tiebreaker (ADR 0222). A cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) Page(ctx context.Context, s *ent.Scoped, p pagination.NewestParams) (pagination.NewestPage[View], error) {
	page, err := pagination.ReadNewest(ctx, withState(s), p, func(r *ent.Integration) pagination.Newest { return pagination.NewestOf(r.CreatedAt, r.ID) })
	if err != nil {
		return pagination.NewestPage[View]{}, err
	}
	views, err := m.views(ctx, s, page.Items)
	if err != nil {
		return pagination.NewestPage[View]{}, err
	}
	return pagination.NewestPage[View]{Items: views, Next: page.Next}, nil
}

// viewOf is the View of one row, the answer of a read or of a write of it.
func (m *Module) viewOf(ctx context.Context, s *ent.Scoped, row *ent.Integration) (View, error) {
	views, err := m.views(ctx, s, []*ent.Integration{row})
	if err != nil {
		return View{}, err
	}
	return views[0], nil
}

// views builds the View of each row, .
func (m *Module) views(ctx context.Context, s *ent.Scoped, rows []*ent.Integration) ([]View, error) {
	if err := loadStates(ctx, s, rows); err != nil {
		return nil, err
	}
	takes, err := m.providerCatalog.InboundAdapters(ctx)
	if err != nil {
		return nil, err
	}
	hooked, err := m.providerCatalog.HookProviders(ctx)
	if err != nil {
		return nil, err
	}
	builtIn, err := m.providerCatalog.BuiltInProviders(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(rows))
	for i, row := range rows {
		cfg, err := m.Redact(row)
		if err != nil {
			return nil, err
		}
		inb, err := m.inboundView(row)
		if err != nil {
			return nil, err
		}
		// The Provider whose manifest lists the adapters.
		providerID := cfg.Generic.ProviderID
		var rule adapterRule
		if hooked[providerID] {
			if rule, err = hookedAdapterRule(takes[providerID]); err != nil {
				return nil, err
			}
		}
		adapters := rule.choices(takes[providerID])
		hold := providerlimit.StandingOfSender(row).Hold()
		if holdreason.HeldForNoConnection(row.ConnectionID != nil, builtIn[providerID]) {
			hold = holdreason.NoConnection
		}
		out[i] = View{
			Warnings:        warningsOf(cfg),
			ProviderID:      providerID,
			ConnectionHold:  hold,
			Row:             row,
			Inbound:         inb,
			InboundAdapters: adapters,
			Config:          cfg,
			HookURL:         m.HookURL(row),
			BuiltIn:         builtIn[providerID],
		}
		out[i].NeedsAttention = needsAttention(out[i])
		if state := row.Edges.ProviderState; state != nil {
			out[i].LastDeliveryNoticeAt = state.LastDeliveryNoticeAt
		}
	}
	return out, nil
}

// loadStates reads, in one query each, the provider state (ADR 0168) of each row read without it
// and the Connection of each with the state of its own (ADR 0327): the row a write returns carries
// none. A Connection deleted since is read too, as a deleted Integration still names it.
func loadStates(ctx context.Context, s *ent.Scoped, rows []*ent.Integration) error {
	unstated := make(map[int64]*ent.Integration, len(rows))
	unconnected := make(map[int64][]*ent.Integration, len(rows))
	for _, row := range rows {
		if row.Edges.ProviderState == nil {
			unstated[row.ID] = row
		}
		if row.ConnectionID != nil && row.Edges.Connection == nil {
			unconnected[*row.ConnectionID] = append(unconnected[*row.ConnectionID], row)
		}
	}
	if len(unstated) > 0 {
		states, err := s.IntegrationProviderState().Query().
			Where(integrationproviderstate.IntegrationIDIn(slices.Collect(maps.Keys(unstated))...)).
			All(ctx)
		if err != nil {
			return err
		}
		for _, state := range states {
			unstated[state.IntegrationID].Edges.ProviderState = state
		}
	}
	if len(unconnected) == 0 {
		return nil
	}
	accounts, err := s.Connection().QueryWithDiscarded().
		Where(entconnection.IDIn(slices.Collect(maps.Keys(unconnected))...)).
		WithProviderState().
		Select(entconnection.FieldID).
		All(ctx)
	if err != nil {
		return err
	}
	for _, account := range accounts {
		for _, row := range unconnected[account.ID] {
			row.Edges.Connection = account
		}
	}
	return nil
}

// warningsOf is what a save found wrong with the config, as the closed codes say it: the Provider's
// answer about the settings it checks, recorded when the sender was saved.
func warningsOf(cfg RedactedConfig) []connections.CheckWarning {
	if cfg.Generic == nil {
		return nil
	}
	return cfg.Generic.Warnings
}

// needsAttention is what of a sender's own state needs a Member: its Connection holds it, its settings
// carry a warning, or an enabled sender lacks the
// delivery notifications its Provider takes (an email sender with no Inbound adapter, an SMS sender
// whose callbacks the app could not set).
func needsAttention(v View) bool {
	if v.ConnectionHold != "" || len(v.Warnings) > 0 {
		return true
	}
	if !v.Row.Enabled || v.BuiltIn {
		return false
	}
	return v.Config.Generic.CallbackSetup == smsroute.CallbacksManual || (v.Row.Channel == channels.Email && v.Inbound == nil)
}
