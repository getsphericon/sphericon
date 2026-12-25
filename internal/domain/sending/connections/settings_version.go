package connections

import (
	"cmp"
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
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
// manifest writes, of the fields it names that are not secrets. A read never fails for it, so values the adapter cannot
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
		present, err := m.TranslateSettings(ctx, TranslateSettingsInput{
			Target: SettingsTarget{Manifest: manifest, setup: setup}, From: from, Capability: capability, Values: values,
		})
		switch {
		case err == nil && present.Fault == "":
			values = present.Values
		case from == accountVersion:
			return values
		}
	}
	if schema == nil {
		return values
	}
	return schema.Visible(values)
}

// judgedFields are what a judgment reads of a Connection, beside its provider state.
var judgedFields = []string{
	connection.FieldID, connection.FieldWorkspaceID, connection.FieldProviderID, connection.FieldSettingsVersion,
	connection.FieldAuthorizationEncrypted,
}

// OutdatedAccount is an account of another version than the manifest writes, with what brings it there.
type OutdatedAccount struct {
	Row    *ent.Connection
	Target SettingsTarget
}

// OutdatedAccount reads the account id to be rewritten before a sender is saved through it; nil for an
// account of the written version already, a stopped one and one whose Provider the executor does not
// offer, which all stay as they are.
func (m *Module) OutdatedAccount(ctx context.Context, s *ent.Scoped, id int64) (*OutdatedAccount, error) {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.DiscardedAtIsNil()).
		WithProviderState().Select(judgedFields...).Only(ctx)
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
	return &OutdatedAccount{Row: row, Target: manifestTarget(manifest)}, nil
}

// manifestTarget is the account setup the manifest declares.
func manifestTarget(manifest *v1.ProviderManifest) SettingsTarget {
	setup, kind := providercatalog.ManifestSetup(manifest)
	return SettingsTarget{Manifest: manifest, setup: setup, kind: kind}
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

// CallbackContract is what a Provider's manifest says of a callback read with settings no Connection stores,
// those of an Inbound adapter.
type CallbackContract struct {
	// SettingsVersion is the version the manifest writes, 0 when the selected executor offers none.
	SettingsVersion uint32
	// Headers are the request headers it declares.
	Headers []string
}

// CallbackContractOf reads the Provider's CallbackContract.
func (m *Module) CallbackContractOf(ctx context.Context, provider providers.ID) (CallbackContract, error) {
	manifest, err := m.manifestOf(ctx, provider)
	return CallbackContract{SettingsVersion: manifest.GetSettingsVersion(), Headers: manifest.GetRequestHeaders()}, err
}
