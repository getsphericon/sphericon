package connections

import (
	"context"
	"errors"
	"strconv"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

type OrderSubscriptionInput struct {
	Active bool
	Origin origin.Origin
}

// SetOrderSubscription registers or releases the exact callback owned by this Connection.
func (m *Module) SetOrderSubscription(ctx context.Context, s *ent.Scoped, id int64, input OrderSubscriptionInput) (*ent.Connection, error) {
	pending, complete := connection.OrderSubscriptionStateReleasing, connection.OrderSubscriptionStateInactive
	if input.Active {
		pending, complete = connection.OrderSubscriptionStateRegistering, connection.OrderSubscriptionStateActive
	}
	row, err := m.prepareSubscription(ctx, s, id, input, pending, complete)
	if err != nil {
		return nil, err
	}
	if row.OrderSubscriptionState == complete {
		return row, nil
	}

	// Refresh through the shared offline authorization flow before taking the Workspace lock.
	if input.Active {
		if _, err := m.AuthorizeShopify(ctx, s, id); err != nil {
			return nil, err
		}
	} else if _, _, err := m.currentOAuth(ctx, s, id, false); err != nil {
		return nil, err
	}
	var providerFailure bool
	var issue v1.CheckIssue
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, pub events.Publisher) error {
		ts := l.Scope()
		if err := m.lockOAuthAccount(ctx, ts, id); err != nil {
			return err
		}
		var err error
		row, err = readOAuthAccount(ctx, ts, id)
		if err != nil {
			return err
		}
		if err := checkOrderSubscription(row, input.Active); err != nil {
			return err
		}
		if row.OrderSubscriptionState == complete {
			return nil
		}
		if row.OrderSubscriptionState != pending || row.OrderSubscriptionURL == nil {
			return errSettingsChanged
		}
		authorization, err := m.openOAuth(row.AuthorizationEncrypted)
		if err != nil {
			return err
		}
		version := row.SettingsVersion
		if version <= 0 {
			return errSettingsChanged
		}
		result, err := m.catalog.SetOrderSubscription(ctx, &v1.OrderSubscriptionRequest{
			ProviderId: string(row.ProviderID), SettingsVersion: narrow.Uint32(int64(version)), Account: *row.ExternalAccount,
			AccessToken: authorization.AccessToken, Url: *row.OrderSubscriptionURL, Active: input.Active,
		})
		if err != nil {
			providerFailure = true
			return err
		}
		issue = result.GetIssue()
		if err := oauthIssue(issue); err != nil {
			providerFailure = true
			return err
		}
		previous := row.OrderSubscriptionState
		row, err = moveSubscription(ctx, ts, row, complete, "", time.Time{})
		if err != nil {
			return err
		}
		return recordConnectionActivity(ctx, ts, pub, id, events.ActionConnectionConfigure,
			map[string]any{connection.FieldOrderSubscriptionState: events.Change(previous, complete)})
	})
	if providerFailure {
		return row, errors.Join(err, m.recordSetupFailure(ctx, s, id, "paidOrderSubscription", issue))
	}
	return row, err
}

func checkOrderSubscription(row *ent.Connection, active bool) error {
	if row.ProviderID != shopify.ID {
		return ErrNotFound
	}
	if !row.CanSetPause {
		return errManagedAction
	}
	if active && (row.Paused || row.AuthorizationEncrypted == "") {
		return errOAuthRequired
	}
	return nil
}

// ShopifyCallbackSetup reads the operator credentials without refreshing the Connection's access token.
func (m *Module) ShopifyCallbackSetup(ctx context.Context, store *ent.Connection) (providercatalog.OAuthApp, error) {
	config, err := m.catalog.OAuthSetup(ctx, store.ProviderID)
	manifest, app := config.Manifest, config.App
	if err != nil {
		return providercatalog.OAuthApp{}, err
	}
	if narrow.Uint32(int64(store.SettingsVersion)) != manifest.GetSettingsVersion() {
		return providercatalog.OAuthApp{}, errSettingsChanged
	}
	return app, nil
}

func (m *Module) prepareSubscription(
	ctx context.Context, s *ent.Scoped, id int64, input OrderSubscriptionInput,
	pending, complete connection.OrderSubscriptionState,
) (*ent.Connection, error) {
	var row *ent.Connection
	// Commit the intended change and exact URL before calling Shopify. A retry can then
	// find and finish a registration or release whose response was lost.
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		if err := m.lockOAuthAccount(ctx, ts, id); err != nil {
			return err
		}
		var err error
		row, err = readOAuthAccount(ctx, ts, id)
		if err != nil {
			return err
		}
		if err := checkOrderSubscription(row, input.Active); err != nil {
			return err
		}
		if row.OrderSubscriptionState == pending || row.OrderSubscriptionState == complete {
			return nil
		}
		var target string
		if input.Active && row.OrderSubscriptionURL == nil {
			key := credentials.GenerateIngestKey()
			target = paths.OrderHookEndpoint.Link(strconv.FormatInt(id, 10), key).On(input.Origin)
		}
		row, err = moveSubscription(ctx, ts, row, pending, target, m.now().UTC().Truncate(time.Second))
		return err
	})
	return row, err
}

func moveSubscription(
	ctx context.Context, s *ent.Scoped, row *ent.Connection, next connection.OrderSubscriptionState,
	target string, since time.Time,
) (*ent.Connection, error) {
	var saved *ent.Connection
	machine := lifecycle.New(lifecycle.Storage[connection.OrderSubscriptionState]{
		Read: func(context.Context) (connection.OrderSubscriptionState, error) {
			return row.OrderSubscriptionState, nil
		},
		Write: func(ctx context.Context, from, to connection.OrderSubscriptionState) (bool, error) {
			update := s.Connection().UpdateOneID(row.ID).Where(connection.OrderSubscriptionStateEQ(from)).
				SetOrderSubscriptionState(to)
			if target != "" {
				update.SetOrderSubscriptionURL(target).SetOrderSubscriptionSince(since)
			}
			if to == connection.OrderSubscriptionStateActive && row.OrderReconcileFrom == nil && row.OrderSubscriptionSince != nil {
				update.SetOrderReconcileFrom(*row.OrderSubscriptionSince)
			}
			if to == connection.OrderSubscriptionStateInactive {
				update.ClearOrderSubscriptionURL().ClearOrderSubscriptionSince().
					ClearOrderReconcileFrom().ClearOrderReconcileUntil().ClearOrderReconcileCursor()
			}
			var err error
			saved, err = update.Save(ctx)
			if ent.IsNotFound(err) {
				return false, nil
			}
			return err == nil, err
		},
	})
	machine.Configure(connection.OrderSubscriptionStateInactive).
		Permit(connection.OrderSubscriptionStateRegistering, connection.OrderSubscriptionStateRegistering)
	machine.Configure(connection.OrderSubscriptionStateRegistering).
		Permit(connection.OrderSubscriptionStateActive, connection.OrderSubscriptionStateActive).
		Permit(connection.OrderSubscriptionStateReleasing, connection.OrderSubscriptionStateReleasing)
	machine.Configure(connection.OrderSubscriptionStateActive).
		Permit(connection.OrderSubscriptionStateReleasing, connection.OrderSubscriptionStateReleasing)
	machine.Configure(connection.OrderSubscriptionStateReleasing).
		Permit(connection.OrderSubscriptionStateInactive, connection.OrderSubscriptionStateInactive).
		Permit(connection.OrderSubscriptionStateRegistering, connection.OrderSubscriptionStateRegistering)
	if err := machine.FireCtx(ctx, next); err != nil {
		return nil, err
	}
	return saved, nil
}
