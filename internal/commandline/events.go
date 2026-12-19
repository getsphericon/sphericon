package commandline

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// EventHistory is what `sphericon events list` and `replay` read and replay through (ADR 0116):
// the journal is the bus's, which imports no domain module; the Workspace an operator names
// by its id (ADR 0043) is read and replayed through workspaces, which checks it and asks the bus.
type EventHistory struct {
	Workspaces *workspaces.Module
	Bus        *events.Bus
}

// JournalOf names whose journal List reads: the Instance's own facts, or one Workspace's by its
// id. Never every Workspace's.
type JournalOf struct {
	Instance    bool
	WorkspaceID int64
}

// List prints, as JSON, the publication metadata of the Instance or of the Workspace the id
// names, whatever its deletion state. An id that names no Workspace, 0 included, is
// workspaces.ErrNotFound: it is never read as the Instance.
func (h EventHistory) List(ctx context.Context, w io.Writer, of JournalOf, q events.JournalQuery) error {
	page, err := h.journal(ctx, of, q)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(page)
}

func (h EventHistory) journal(ctx context.Context, of JournalOf, q events.JournalQuery) (events.JournalPage, error) {
	if of.Instance {
		return h.Bus.InstanceJournal(ctx, q)
	}
	return h.Workspaces.Journal(ctx, of.WorkspaceID, q)
}

// Replay queues one report consumer's jobs again for the events the Workspace workspaceID
// recorded in the request's interval (workspaces.Module.ReplayEvents), and prints what it matched
// and queued.
func (h EventHistory) Replay(ctx context.Context, w io.Writer, workspaceID int64, req events.ReplayRequest) error {
	result, err := h.Workspaces.ReplayEvents(ctx, workspaceID, req)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "matched %d; enqueued %d\n", result.Matched, result.Enqueued)
	return err
}
