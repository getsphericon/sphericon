package connections

import (
	"context"
	"errors"
	"strconv"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
)

type orderSubscriptionInput struct {
	Active bool
	Origin origin.Origin
}

// SubscribeOrders registers the exact callback owned by this Connection, at the app's origin.
func (m *Module) SubscribeOrders(ctx context.Context, s *ent.Scoped, id int64, appOrigin origin.Origin) (*ent.Connection, error) {
	return m.setOrderSubscription(ctx, s, id, orderSubscriptionInput{Active: true, Origin: appOrigin})
}

// UnsubscribeOrders releases the exact callback owned by this Connection, at the app's origin.
func (m *Module) UnsubscribeOrders(ctx context.Context, s *ent.Scoped, id int64, appOrigin origin.Origin) (*ent.Connection, error) {
	return m.setOrderSubscription(ctx, s, id, orderSubscriptionInput{Origin: appOrigin})
}

func (m *Module) setOrderSubscription(ctx context.Context, s *ent.Scoped, id int64, input orderSubscriptionInput) (*ent.Connection, error) {
	pending, complete := ordersubscription.Releasing, ordersubscription.Inactive
	if input.Active {
		pending, complete = ordersubscription.Registering, ordersubscription.Active
		current, err := readOAuthAccount(ctx, s, id)
		if err != nil {
			return nil, err
		}
		if err := checkOrderSubscription(current, true); err != nil {
			return nil, err
		}
		if current.OrderSubscriptionState != complete {
			if err := m.requireStoreCapability(ctx, s, id, v1.Capability_CAPABILITY_BUSINESS_EVENTS, ""); err != nil {
				return nil, err
			}
		}
	}
	row, err := m.prepareSubscription(ctx, s, id, input, pending, complete)
	if err != nil {
		return nil, err
	}
	if row.OrderSubscriptionState == complete {
		return row, nil
	}

	// Refresh through the shared offline authorization flow before taking the Workspace lock.
	if _, _, err := m.currentOAuth(ctx, s, id, input.Active); err != nil {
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
	if !row.CanSetPause {
		return errManagedAction
	}
	if active && (row.Paused || row.AuthorizationEncrypted == "") {
		return errOAuthRequired
	}
	return nil
}

// OrderCallbackSetup checks the selected adapter before changing a subscription or verifying a delivery.
func (m *Module) OrderCallbackSetup(ctx context.Context, store *ent.Connection) (providercatalog.OAuthSettings, error) {
	return m.storeSetup(ctx, store, v1.Capability_CAPABILITY_BUSINESS_EVENTS)
}

func (m *Module) prepareSubscription(
	ctx context.Context, s *ent.Scoped, id int64, input orderSubscriptionInput,
	pending, complete ordersubscription.State,
) (*ent.Connection, error) {
	var row *ent.Connection
	// Commit the intended change and exact URL before calling the adapter. A retry can then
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
		if _, err := m.OrderCallbackSetup(ctx, row); err != nil {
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
	ctx context.Context, s *ent.Scoped, row *ent.Connection, next ordersubscription.State,
	target string, since time.Time,
) (*ent.Connection, error) {
	var saved *ent.Connection
	machine := lifecycle.New(lifecycle.Storage[ordersubscription.State]{
		Read: func(context.Context) (ordersubscription.State, error) {
			return row.OrderSubscriptionState, nil
		},
		Write: func(ctx context.Context, from, to ordersubscription.State) (bool, error) {
			update := s.Connection().UpdateOneID(row.ID).Where(connection.OrderSubscriptionStateEQ(from)).
				SetOrderSubscriptionState(to)
			if target != "" {
				update.SetOrderSubscriptionURL(target).SetOrderSubscriptionSince(since)
			}
			if to == ordersubscription.Active && row.OrderReconcileFrom == nil && row.OrderSubscriptionSince != nil {
				update.SetOrderReconcileFrom(*row.OrderSubscriptionSince)
			}
			if to == ordersubscription.Inactive {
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
	machine.Configure(ordersubscription.Inactive).
		Permit(ordersubscription.Registering, ordersubscription.Registering)
	machine.Configure(ordersubscription.Registering).
		Permit(ordersubscription.Active, ordersubscription.Active).
		Permit(ordersubscription.Releasing, ordersubscription.Releasing)
	machine.Configure(ordersubscription.Active).
		Permit(ordersubscription.Releasing, ordersubscription.Releasing)
	machine.Configure(ordersubscription.Releasing).
		Permit(ordersubscription.Inactive, ordersubscription.Inactive).
		Permit(ordersubscription.Registering, ordersubscription.Registering)
	if err := machine.FireCtx(ctx, next); err != nil {
		return nil, err
	}
	return saved, nil
}
