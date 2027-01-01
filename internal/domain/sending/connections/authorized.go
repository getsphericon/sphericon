package connections

import (
	"context"
	"errors"
	"fmt"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// AuthorizedArgs is the job that says a Connection was authorized again: a module above this one that
// stopped at a refusal of the old authorization goes on.
type AuthorizedArgs struct {
	jobkind.Workspace

	ConnectionID int64 `json:"connectionId"`
}

func (AuthorizedArgs) Kind() string { return "connection_authorized" }
func (AuthorizedArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

func (m *Module) announceAuthorized(ctx context.Context, s *scoped.Scoped, id int64) error {
	args := AuthorizedArgs{WorkspaceID: s.WorkspaceID(), ConnectionID: id}
	if err := m.bus.EnqueueIn(ctx, s, args, nil); err != nil {
		return fmt.Errorf("queue the job of the new authorization: %w", err)
	}
	return nil
}

// SealedAuthorization is the authorization of the Connection as it is stored, for a caller to ask later
// whether it still stands (StillCalled).
func (m *Module) SealedAuthorization(ctx context.Context, s *scoped.Scoped, id int64) (string, error) {
	row, err := readConnection(ctx, s, id, bindingFields)
	if err != nil {
		return "", err
	}
	return row.AuthorizationEncrypted, nil
}

// StillCalled says whether the Connection takes calls, and under the same authorization as when sealed was
// read. A failure heard of any other says nothing of how it stands now. The row is held to the end of the
// transaction of s, so a new authorization is either seen or comes after what the caller writes.
func (m *Module) StillCalled(ctx context.Context, s *scoped.Scoped, id int64, sealed string) (bool, error) {
	row, err := lockConnection(ctx, s, id)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil || row.AuthorizationEncrypted != sealed {
		return false, err
	}
	return takesCalls(ctx, s, id)
}

// TakesCalls are the Connections the app calls by itself: kept, not paused, with settings the app can use (ADR 0349)
// and credentials the Provider did not refuse (ADR 0327). The streams go by streamsHeld.
func TakesCalls() predicate.Connection {
	return connection.And(
		connection.DiscardedAtIsNil(), connection.Paused(false),
		connection.HasProviderStateWith(connectionproviderstate.SettingsStoppedAtIsNil(), connectionproviderstate.ProviderRefusedAtIsNil()),
	)
}

// takesCalls says whether the Connection id is one of TakesCalls.
func takesCalls(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	return s.Connection().Query().Where(connection.ID(id), TakesCalls()).Exist(ctx)
}
