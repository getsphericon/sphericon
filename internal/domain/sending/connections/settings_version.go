package connections

import (
	"cmp"
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// An account and its senders are saved in one settings version, which every operation carries to the
// adapter as it is (ADR 0349). A form shows them in the version the manifest writes, and a save of a
// sender brings them there.

// manifestOf is what the selected executor declares for the Provider, nil when it offers none.
func (m *Module) manifestOf(ctx context.Context, provider providers.ID) (*v1.ProviderManifest, error) {
	manifest, _, err := providerexecutor.Manifest(ctx, m.executor, string(provider))
	return manifest, err
}

// PresentSettingsInput is the saved values of one sender and the account it sends through.
type PresentSettingsInput struct {
	Account *ent.Connection
	Channel channels.Channel
	Values  map[string]string
	// Version is the settings version of Values, 0 the account's.
	Version uint32
}

// PresentSettings is what the form of a sender of the account shows: its values in the version the
// manifest writes, of the fields it names. A read never fails for it, so values the adapter cannot
// translate show as saved, but for those of another version than the account's, which the form is to
// replace.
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
	accountVersion := narrow.Uint32(int64(account.SettingsVersion))
	if from := cmp.Or(in.Version, accountVersion); from != manifest.GetSettingsVersion() {
		setup, _ := providercatalog.ManifestSetup(manifest)
		check := m.candidate(manifest, setup)
		present, fault, issue := check.translate(ctx, from, capability, values)
		switch {
		case fault == "" && issue == "":
			values = present
		case from == accountVersion:
			return values
		}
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
	row, err := withJudged(s.Connection().Query().Where(connection.ID(id), connection.DiscardedAtIsNil())).Only(ctx)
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
	check := m.manifestCandidate(manifest)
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
	recorded, err := m.recordJudgment(ctx, s, row, found, check.setup.Version, save)
	if !recorded {
		rewritten = nil
	}
	return rewritten, err
}

// withJudged loads what a judgment reads of a Connection beside its row: its kept senders and its
// provider state.
func withJudged(query *ent.ConnectionQuery) *ent.ConnectionQuery {
	return query.WithIntegrations(func(q *ent.IntegrationQuery) {
		q.Where(integration.DiscardedAtIsNil()).Select(senderFields...)
	}).WithProviderState()
}

// manifestCandidate judges stored settings against the account setup the manifest declares.
func (m *Module) manifestCandidate(manifest *v1.ProviderManifest) candidateSettings {
	setup, kind := providercatalog.ManifestSetup(manifest)
	check := m.candidate(manifest, setup)
	check.kind = kind
	return check
}

// recordJudgment records the judgment of the row (judgment.record) in a transaction of its own and
// says whether it did.
func (m *Module) recordJudgment(ctx context.Context, s *ent.Scoped, row *ent.Connection, found judgment, version uint32, save SaveSenderSettings) (recorded bool, err error) {
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) (err error) {
		recorded, err = found.record(ctx, ts, row, version, m.now(), save)
		return err
	})
	return recorded, err
}

// RequireSettingsVersion refuses, on the transaction s that saves a sender of the account id, values
// of a version the account is no longer in: a rewrite committed since they were encoded. The read
// holds the account as it is until the transaction ends. A stopped account is in the version its
// settings stopped at, and takes the sender as it is.
func (m *Module) RequireSettingsVersion(ctx context.Context, s *ent.Scoped, id int64, version uint32) error {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.DiscardedAtIsNil()).
		Select(connection.FieldID, connection.FieldSettingsVersion).ForShare().Only(ctx)
	if ent.IsNotFound(err) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if narrow.Uint32(int64(row.SettingsVersion)) == version {
		return nil
	}
	state, err := readState(ctx, s, id)
	if err != nil || state.SettingsStoppedAt != nil {
		return err
	}
	return errSettingsChanged
}

// WrittenSettingsVersion is the settings version the Provider's manifest writes, 0 when the selected
// executor offers none: what a call with settings no Connection stores, those of an Inbound adapter,
// names.
func (m *Module) WrittenSettingsVersion(ctx context.Context, provider providers.ID) (uint32, error) {
	manifest, err := m.manifestOf(ctx, provider)
	return manifest.GetSettingsVersion(), err
}
