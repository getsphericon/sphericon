package connections

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ReleaseAccountCallbackArgs is the job that lets the Provider of a deleted Connection go of the
// account's own callback address (ADR 0309), queued in the deletion's transaction. The deletion
// clears the Connection's authorization, so the job carries it, sealed as the row held it.
type ReleaseAccountCallbackArgs struct {
	jobkind.Workspace

	ProviderID      providers.ID `json:"provider_id"`
	SettingsVersion int32        `json:"settings_version"`
	Authorization   string       `json:"authorization"`
	URL             string       `json:"url"`
}

// Kind is the job's kind in the queue.
func (ReleaseAccountCallbackArgs) Kind() string { return "connection_account_callback_release" }

// Released opens the account of the deleted Connection a release is of.
func (m *Module) Released(ctx context.Context, args ReleaseAccountCallbackArgs) (SMSAccount, error) {
	row := &ent.Connection{ProviderID: args.ProviderID, SettingsVersion: args.SettingsVersion, AuthorizationEncrypted: args.Authorization}
	return m.openAccount(ctx, row, m.catalog.AccountSetup)
}

// KeptAuthorizations are the sealed authorizations of the kept Connections of a Provider in the whole
// Instance: one Provider app can serve Connections of several Workspaces.
func (*Module) KeptAuthorizations(ctx context.Context, u *ent.Unscoped, provider providers.ID) ([]string, error) {
	kept, err := u.Connection.Query().
		Where(connection.ProviderID(provider), connection.DiscardedAtIsNil()).
		Select(connection.FieldAuthorizationEncrypted).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the kept connections of the provider: %w", err)
	}
	return kept, nil
}

// queueCallbackRelease queues the release of the account's own callback address of the Connection id,
// which is about to be deleted. Only one the app has set up, or told a person to paste, has one.
func (m *Module) queueCallbackRelease(ctx context.Context, l *ent.WorkspaceLocked, id int64) error {
	scope := l.Scope()
	asked, err := scope.ConnectionProviderState().Query().
		Where(connectionproviderstate.ConnectionID(id), connectionproviderstate.AccountCallbackNotNil()).Exist(ctx)
	if err != nil || !asked {
		return err
	}
	row, err := readConnection(ctx, scope, id, []string{connection.FieldProviderID, connection.FieldSettingsVersion, connection.FieldAuthorizationEncrypted})
	if err != nil {
		return err
	}
	address, err := m.DirectAddress(ctx, scope, id, m.ingestURL)
	if err != nil || address == "" {
		return err
	}
	return m.bus.EnqueueIn(ctx, l, ReleaseAccountCallbackArgs{
		WorkspaceID: scope.WorkspaceID(),
		ProviderID:  row.ProviderID, SettingsVersion: row.SettingsVersion, Authorization: row.AuthorizationEncrypted, URL: address,
	}, nil)
}
