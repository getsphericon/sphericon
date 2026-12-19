// Package trackinghostchanges writes the Tracking host changes, the change log behind the service read of Tracking
// domain hosts (ADR 0038, ADR 0071). A Tracking domain is a verified host while its state is
// dns_verified or serving, whatever its role: a retired host is still served (Serving and Serves, the one
// definition the host gate shares). Each change of that (a host entering a state, or leaving
// both because its record stopped resolving or its row was deleted) is one row of
// tracking_host_changes, so a removal is never silence.
//
// An ent hook keeps it so no write path can forget it, as in internal/domain/identity/workspacefeed
// (Hook, on the application's client: internal/app/entclient). In a transaction, the change and its
// log row commit together, in the order the positions were taken. Outside one it refuses the change
// to a host, where the log row would be a separate statement that a crash loses.
// The hook reads the Tracking domains a change touches by id, across Workspaces for a bulk
// write, which is why this package is on the closed list of raw-client packages in
// docs/architecture/workspace-scoping.md.
package trackinghostchanges

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"entgo.io/ent"

	entclient "github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/trackingdomain"
	"github.com/getsphericon/sphericon/ent/trackinghostchange"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// lockKey is the advisory lock that makes log ids commit in the order they are taken:
// it is held to the end of the transaction, so a reader that passed an id cannot miss
// an entry committed below it.
const lockKey = 7_204_002

// ErrNeedsTransaction is what Hook returns for a change to a host made outside a transaction.
var ErrNeedsTransaction = errors.New("tracking host change outside a transaction")

// changesHosts reports whether m can change what the log reports, before looking at
// any row: Hook narrows it to the rows whose host actually changes. The host and the
// Workspace of a row are immutable, so only its state and its existence matter.
func changesHosts(m ent.Mutation) bool {
	mu, ok := m.(*entclient.TrackingDomainMutation)
	if !ok {
		return false
	}
	switch {
	case mu.Op().Is(ent.OpCreate):
		state, set := mu.ServingState()
		return set && active(state)
	case mu.Op().Is(ent.OpUpdate | ent.OpUpdateOne):
		_, state := mu.ServingState()
		return state
	}
	return mu.Op().Is(ent.OpDelete | ent.OpDeleteOne)
}

// Hook is the ent hook of the application's client (Client.Use): it logs a change to a host in the
// transaction the change runs in, and refuses the change outside a transaction. It is a no-op for
// every mutation that cannot change what the log reports.
func Hook(next ent.Mutator) ent.Mutator {
	return db.RecordInTx(changesHosts, ErrNeedsTransaction, logChange)(next)
}

// logChange logs a change to a host, in the transaction the change runs in.
func logChange(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		mu, ok := m.(*entclient.TrackingDomainMutation)
		if !ok || !changesHosts(m) {
			return next.Mutate(ctx, m)
		}
		c := mu.Client()
		u := entclient.NewUnscoped(c)
		if mu.Op().Is(ent.OpCreate) {
			v, err := next.Mutate(ctx, m)
			if err != nil {
				return v, err
			}
			workspaceID, _ := mu.WorkspaceID()
			host, _ := mu.Host()
			serving, _ := mu.ServingState()
			state, ok := enteredState(serving)
			if !ok {
				return v, nil
			}
			return v, record(ctx, c, change{workspaceID: workspaceID, host: host, state: state})
		}

		ids, err := mu.IDs(ctx)
		if err != nil {
			return nil, err
		}
		before, err := u.TrackingDomain.Query().Where(trackingdomain.IDIn(ids...)).All(ctx)
		if err != nil {
			return nil, err
		}
		v, err := next.Mutate(ctx, m)
		if err != nil {
			return v, err
		}
		after := map[int64]*entclient.TrackingDomain{}
		if !mu.Op().Is(ent.OpDelete | ent.OpDeleteOne) {
			rows, err := u.TrackingDomain.Query().Where(trackingdomain.IDIn(ids...)).All(ctx)
			if err != nil {
				return nil, err
			}
			for _, r := range rows {
				after[r.ID] = r
			}
		}
		var changes []change
		for _, old := range before {
			changes = append(changes, diff(old, after[old.ID])...)
		}
		return v, record(ctx, c, changes...)
	})
}

type change struct {
	workspaceID int64
	host        string
	state       trackinghostchange.State
}

// servingStates are the states in which a Tracking domain's host is verified.
var servingStates = []trackingdomain.ServingState{
	trackingdomain.ServingStateDNSVerified,
	trackingdomain.ServingStateServing,
}

func active(s trackingdomain.ServingState) bool {
	return slices.Contains(servingStates, s)
}

// Serving selects the Tracking domains whose host is served: a verified state, in any role.
// It is the query form of Serves; the host gate and the recheck job use it, so there is one
// definition.
func Serving() predicate.TrackingDomain {
	return trackingdomain.ServingStateIn(servingStates...)
}

// Serves reports whether the row is a verified host: the row form of Serving.
func Serves(d *entclient.TrackingDomain) bool {
	return d != nil && active(d.ServingState)
}

// enteredState is the log's state for a host that entered serving state s; false for pending, which
// the log does not record.
func enteredState(s trackingdomain.ServingState) (trackinghostchange.State, bool) {
	switch s {
	case trackingdomain.ServingStateDNSVerified:
		return trackinghostchange.StateDNSVerified, true
	case trackingdomain.ServingStateServing:
		return trackinghostchange.StateServing, true
	case trackingdomain.ServingStatePending:
		return "", false
	}
	return "", false
}

// diff is the log entries one row's change produces; now is nil when the row is gone.
func diff(old, now *entclient.TrackingDomain) []change {
	var out []change
	if Serves(old) && !Serves(now) {
		out = append(out, change{workspaceID: old.WorkspaceID, host: old.Host, state: trackinghostchange.StateRemoved})
	}
	if Serves(now) && (!Serves(old) || now.ServingState != old.ServingState) {
		if state, ok := enteredState(now.ServingState); ok {
			out = append(out, change{workspaceID: now.WorkspaceID, host: now.Host, state: state})
		}
	}
	return out
}

// record appends the entries, taking the lock first, held to the end of the
// surrounding transaction.
func record(ctx context.Context, c *entclient.Client, changes ...change) error {
	if len(changes) == 0 {
		return nil
	}
	if err := postgres.LockTx(ctx, c, lockKey); err != nil {
		return fmt.Errorf("tracking host log lock: %w", err)
	}
	for _, ch := range changes {
		if err := c.TrackingHostChange.Create().
			SetWorkspaceID(ch.workspaceID).
			SetHost(ch.host).
			SetState(ch.state).
			Exec(ctx); err != nil {
			return fmt.Errorf("tracking host log: %w", err)
		}
	}
	return nil
}
