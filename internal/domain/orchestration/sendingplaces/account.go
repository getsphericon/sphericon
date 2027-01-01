// Package sendingplaces is what the queues of the sends share of a sending account and its places
// (ADR 0398, ADR 0419): the account a route goes through, the jobs that hold its places, the lock
// under which they are counted and what its calls were seen to carry. A Broadcast's recipients
// (broadcasts) and an Automation's Steps that send (automations) keep a backlog of their own each and
// queue from it by the rule of stateless/places.
package sendingplaces

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Route is what a send names to go through: its Channel and an Integration of it, zero for the
// Channel's default.
type Route struct {
	Channel     channels.Channel
	Integration int64
}

// RouteOf is the route of a send on ch that names the Integration integrationID, nil for the
// Channel's default.
func RouteOf(ch channels.Channel, integrationID *int64) Route {
	return Route{Channel: ch, Integration: lo.FromPtr(integrationID)}
}

// Account is what sends go through, as the places are counted: the Connection, which owns the
// account and its Provider limit (ADR 0327), else the Integration. An Integration paced by its own
// per-second limit is an account of its own (ADR 0403).
type Account struct {
	Name        string
	Integration *ent.Integration
	// Connection is the Integration's Connection, whose maximum per 24 hours its accounts share; zero
	// with none.
	Connection int64
	// PerDay is the Connection's maximum per 24 hours, nil with none.
	PerDay *int
	// PerSecond is the rate the account sends at, nil with no limit.
	PerSecond *int
	// Window is how many jobs the account queues (places.Window).
	Window int
}

// shared reports whether the account is a Connection's, whose Integrations go through it together.
func (account Account) shared() bool {
	return account.Connection != 0 && account.Name == connectionName(account.Connection)
}

func connectionName(id int64) string { return fmt.Sprintf("connection/%d", id) }

// Accounts reads the sending account of each route once.
type Accounts struct {
	seen map[Route]Account
}

// NewAccounts builds a reader for the routes of one Workspace, in one operation: an account read
// before may have changed since.
func NewAccounts() *Accounts { return &Accounts{seen: map[Route]Account{}} }

// Of is the sending account r goes through. A route with none that sends has a name of its own: its
// sends are held.
func (a *Accounts) Of(ctx context.Context, s *scoped.Scoped, r Route) (Account, error) {
	if found, ok := a.seen[r]; ok {
		return found, nil
	}
	found, err := accountOf(ctx, s, r)
	if err != nil {
		return Account{}, err
	}
	a.seen[r] = found
	return found, nil
}

// RoutesOf is every route that goes through account: each of its Integrations by its id, and as
// the default of its Channel where it is that. None for an account of no Integration, whose routes name
// ones that do not send.
func (a *Accounts) RoutesOf(ctx context.Context, s *scoped.Scoped, account Account) ([]Route, error) {
	if account.Integration == nil {
		return nil, nil
	}
	through := []*ent.Integration{account.Integration}
	if account.shared() {
		beside, err := s.Integration().Query().
			Where(integration.ConnectionID(account.Connection), integration.Enabled(true)).
			WithProviderState().
			All(ctx)
		if err != nil {
			return nil, fmt.Errorf("sendingplaces: the integrations of the account: %w", err)
		}
		through = lo.Filter(beside, func(integ *ent.Integration, _ int) bool {
			integ.Edges.Connection = account.Integration.Edges.Connection
			return accountThrough(integ).Name == account.Name
		})
	}
	return lo.FlatMap(through, func(integ *ent.Integration, _ int) []Route {
		routes := []Route{{Channel: integ.Channel, Integration: integ.ID}}
		if integ.IsDefault {
			routes = append(routes, Route{Channel: integ.Channel})
		}
		return routes
	}), nil
}

func accountOf(ctx context.Context, s *scoped.Scoped, r Route) (Account, error) {
	integ, err := integrations.NewRoutes().ForSend(ctx, s, r.Channel, lo.EmptyableToPtr(r.Integration))
	if errors.Is(err, messaging.ErrNoProvider) {
		return Account{Name: fmt.Sprintf("channel/%s", r.Channel), Window: places.PerAccount}, nil
	}
	if err != nil {
		return Account{}, fmt.Errorf("sendingplaces: sending account: %w", err)
	}
	return accountThrough(integ), nil
}

// accountThrough is the account of an Integration that sends, read with its provider state and its
// Connection.
func accountThrough(integ *ent.Integration) Account {
	limits := providerlimit.EffectiveOf(integ).Limits()
	account := Account{
		Name: fmt.Sprintf("integration/%d", integ.ID), Integration: integ, Connection: lo.FromPtr(integ.ConnectionID),
		PerDay: limits.PerDay, PerSecond: limits.Rate(), Window: places.Window(lo.FromPtr(limits.Rate())),
	}
	if account.Connection != 0 && !limits.OwnRate() {
		account.Name = connectionName(account.Connection)
	}
	return account
}
