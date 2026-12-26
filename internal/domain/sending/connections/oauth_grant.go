package connections

import (
	"context"
	"crypto/rand"
	"log/slog"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/jpillora/backoff"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionsystemstate"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// A change of a Connection's OAuth grant (an authorization, a refresh, a revocation) asks the
// Provider with no transaction open: a slow one would hold a connection of the pool. A lease on the
// Connection, kept in its system state, keeps the changes apart instead, since a refresh token may
// work only once.

const (
	// grantLease outlasts the Provider's calls, two at most, and the record of the answer, so a change
	// that still runs is never raced, and one whose process stopped frees the grant.
	grantLease = time.Minute
	// grantCallTimeout bounds the Provider's call, which outlives the request that needed it.
	grantCallTimeout = 20 * time.Second
	// grantWait is how long a change waits for the one in flight.
	grantWait = 20 * time.Second

	grantPollFirst = 50 * time.Millisecond
	grantPollMax   = 500 * time.Millisecond
)

// grantInFlight tells whether a change of the grant still waits for the Provider.
func (m *Module) grantInFlight(row *ent.Connection) bool {
	state := row.Edges.SystemState
	return state != nil && state.GrantLeaseEndsAt != nil && m.now().Before(*state.GrantLeaseEndsAt)
}

// grantOperationOf names the change of the grant of row in flight, blank when none is.
func grantOperationOf(row *ent.Connection) string {
	if state := row.Edges.SystemState; state != nil {
		return state.GrantOperation
	}
	return ""
}

// lockConnection is readConnection with its system state, holding the row to the end of the
// transaction of s.
func lockConnection(ctx context.Context, s *ent.Scoped, id int64) (*ent.Connection, error) {
	row, err := s.Connection().Query().Where(connection.ID(id)).WithSystemState().ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	return row, err
}

// needsGrant judges, on the transaction of s, whether a change of the locked row's grant is needed.
type needsGrant func(ctx context.Context, s *ent.Scoped, row *ent.Connection) (bool, error)

// leaseGrant leases the grant of an account to a change that needs it, once no other is in
// flight. leased is false when the change is not needed, with the row as it was then read.
func (m *Module) leaseGrant(ctx context.Context, s *ent.Scoped, id int64, needs needsGrant) (row *ent.Connection, leased bool, err error) {
	pauses := backoff.Backoff{Min: grantPollFirst, Max: grantPollMax, Factor: 2}
	expired := time.After(grantWait)
	for {
		busy := false
		err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
			row, err = lockConnection(ctx, ts, id)
			if err != nil {
				return err
			}
			if busy = m.grantInFlight(row); busy {
				return nil
			}
			leased, err = needs(ctx, ts, row)
			if err != nil || !leased {
				return err
			}
			operation, until := rand.Text(), m.now().Add(grantLease)
			if err := writeSystemState(ctx, ts, id,
				func(c *ent.ConnectionSystemStateScopedCreate) {
					c.SetGrantOperation(operation).SetGrantLeaseEndsAt(until)
				},
				func(u *ent.ConnectionSystemStateScopedUpsert) { u.UpdateGrantOperation().UpdateGrantLeaseEndsAt() },
			); err != nil {
				return err
			}
			row, err = lockConnection(ctx, ts, id)
			return err
		})
		if err != nil {
			return nil, false, err
		}
		if !busy {
			return row, leased, nil
		}
		select {
		case <-ctx.Done():
			return nil, false, ctx.Err()
		case <-expired:
			return nil, false, ErrVerificationUnavailable
		case <-time.After(pauses.Duration()):
		}
	}
}

// askGrant asks the Provider for a change of a grant. The call outlives a request that ends: the
// Provider may have replaced the tokens by then, and only its answer has the new ones.
func (m *Module) askGrant(ctx context.Context, request *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grantCallTimeout)
	defer cancel()
	response, err := m.catalog.OAuth(ctx, request)
	if err != nil {
		return nil, err
	}
	return response, oauthIssue(response.GetIssue())
}

// recordGrant writes the Provider's answer on the transaction of s, current being the locked row.
type recordGrant func(ctx context.Context, s *ent.Scoped, pub events.Publisher, current *ent.Connection, response *v1.OAuthResponse) error

// changeGrant asks the Provider for the change the lease was taken for, records its answer and ends
// the lease. A refusal or a failure ends the lease too and leaves the grant as it is.
func (m *Module) changeGrant(ctx context.Context, s *ent.Scoped, leased *ent.Connection, request *v1.OAuthRequest, record recordGrant) (*ent.Connection, error) {
	ask := func(ctx context.Context) (*v1.OAuthResponse, error) { return m.askGrant(ctx, request) }
	return m.changeGrantBy(ctx, s, leased, ask, record)
}

// changeGrantBy is changeGrant for a change that may ask the Provider twice.
func (m *Module) changeGrantBy(ctx context.Context, s *ent.Scoped, leased *ent.Connection, ask func(context.Context) (*v1.OAuthResponse, error), record recordGrant) (*ent.Connection, error) {
	response, err := ask(ctx)
	var row *ent.Connection
	if err == nil {
		row, err = m.settleGrant(ctx, s, leased, func(ctx context.Context, ts *ent.Scoped, pub events.Publisher, current *ent.Connection) error {
			return record(ctx, ts, pub, current, response)
		})
	}
	if err == nil {
		return row, nil
	}
	_, released := m.settleGrant(ctx, s, leased, func(context.Context, *ent.Scoped, events.Publisher, *ent.Connection) error { return nil })
	if released != nil {
		// The lease ends on its own.
		slog.WarnContext(ctx, "could not free the OAuth grant of a connection", "connection", leased.ID, "err", released)
	}
	return nil, err
}

// settleGrant runs record on the leased row, locked, and ends the lease, also for a request that has
// ended. A change that another took over after its lease, or whose Connection is deleted, records
// nothing.
func (m *Module) settleGrant(ctx context.Context, s *ent.Scoped, leased *ent.Connection,
	record func(ctx context.Context, s *ent.Scoped, pub events.Publisher, current *ent.Connection) error,
) (*ent.Connection, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), answerRecordTimeout)
	defer cancel()
	var row *ent.Connection
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, pub events.Publisher) error {
		current, err := lockConnection(ctx, ts, leased.ID)
		if err != nil {
			return err
		}
		if grantOperationOf(current) != grantOperationOf(leased) {
			return ErrVerificationUnavailable
		}
		if err := record(ctx, ts, pub, current); err != nil {
			return err
		}
		if _, err := ts.ConnectionSystemState().Update().Where(connectionsystemstate.ConnectionID(leased.ID)).
			ClearGrantOperation().ClearGrantLeaseEndsAt().Save(ctx); err != nil {
			return err
		}
		row, err = lockConnection(ctx, ts, leased.ID)
		return err
	})
	return row, err
}
