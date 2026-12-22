package connections

import (
	"context"
	"slices"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// An account and its senders are saved in one settings version, which every operation carries to the
// adapter as it is (ADR 0349). A form shows them in the version the manifest writes, and a save of a
// sender brings them there.

// manifestOf is what the selected executor declares for the Provider, nil when it offers none.
func (m *Module) manifestOf(ctx context.Context, provider providers.ID) (*v1.ProviderManifest, error) {
	manifests, err := m.executor.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(manifests, func(manifest *v1.ProviderManifest) bool {
		return providercatalog.ManifestID(manifest) == provider
	})
	if i < 0 {
		return nil, nil
	}
	return manifests[i], nil
}

// PresentSettingsInput is the saved values of one sender and the account it sends through.
type PresentSettingsInput struct {
	Account *ent.Connection
	Channel channels.Channel
	Values  map[string]string
}

// PresentSettings is what the form of a sender of the account shows: its values in the version the
// manifest writes, of the fields it names. A read never fails for it, so values the adapter cannot
// translate show as saved.
func (m *Module) PresentSettings(ctx context.Context, in PresentSettingsInput) map[string]string {
	account, values := in.Account, in.Values
	if m.executor == nil {
		return values
	}
	manifest, err := m.manifestOf(ctx, account.ProviderID)
	if err != nil || manifest == nil {
		return values
	}
	schema, capability := providercatalog.ManifestSenderSchema(manifest, in.Channel)
	if from := narrow.Uint32(int64(account.SettingsVersion)); from != manifest.GetSettingsVersion() {
		setup, _ := providercatalog.ManifestSetup(manifest)
		check := candidateSettings{executor: m.executor, cipher: m.cipher, manifest: manifest, setup: setup}
		present, fault, issue := check.translate(ctx, from, capability, values)
		if fault != "" || issue != "" {
			return values
		}
		values = present
	}
	if schema == nil {
		return values
	}
	return schema.Known(values)
}

// RewriteSettings brings the account id and its senders to the version the manifest writes, so that
// a sender saved in it has an account beside it that reads the same. The Provider is asked only to
// translate. An account of that version already, a stopped one and one without account settings stay
// as they are. It names the senders it rewrote, whose revision the rewrite moved.
func (m *Module) RewriteSettings(ctx context.Context, s *ent.Scoped, id int64, save SaveSenderSettings) ([]int64, error) {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.DiscardedAtIsNil()).
		WithImportStreams().
		WithIntegrations(func(q *ent.IntegrationQuery) {
			q.Where(integration.DiscardedAtIsNil()).Select(senderFields...)
		}).WithProviderState().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	manifest, err := m.manifestOf(ctx, row.ProviderID)
	if err != nil {
		return nil, err
	}
	if manifest == nil || narrow.Uint32(int64(row.SettingsVersion)) == manifest.GetSettingsVersion() {
		return nil, nil
	}
	state, err := row.Edges.ProviderStateOrErr()
	if err != nil || state.SettingsStoppedAt != nil {
		return nil, err
	}
	setup, kind := providercatalog.ManifestSetup(manifest)
	check := candidateSettings{executor: m.executor, cipher: m.cipher, manifest: manifest, setup: setup, kind: kind}
	found, issue := check.connection(ctx, row)
	switch {
	case issue != "":
		return nil, errVerificationUnavailable
	case found.fault != "":
		return nil, errSettingsUnusable
	}
	rewritten := make([]int64, len(found.senders))
	for i, sender := range found.senders {
		rewritten[i] = sender.row.ID
	}
	return rewritten, m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return found.record(ctx, ts, row, setup.Version, m.now(), save)
	})
}

// WrittenSettingsVersion is the settings version the Provider's manifest writes, 0 when the selected
// executor offers none: what a call with settings no Connection stores, those of an Inbound adapter,
// names.
func (m *Module) WrittenSettingsVersion(ctx context.Context, provider providers.ID) (uint32, error) {
	manifest, err := m.manifestOf(ctx, provider)
	return manifest.GetSettingsVersion(), err
}
