package callbackinterpretation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// ErrNotAccountHook says the address takes no callback of a sender: it is not the address of a
// Connection whose Provider posts such callbacks there.
var ErrNotAccountHook = errors.New("callbackinterpretation: not an address for the callbacks of senders")

// ReceiveAccount reads one callback at a Connection's address, where a Provider posts what it sends
// to no sender's own (ADR 0309). The account verifies it, and each item is handed to the
// Integration of the Connection that holds the business phone number it names, which reads it as if
// its own Ingest hook had received it. An item naming no number of the Connection is dropped, and
// the request is accepted all the same. The refusals are Receive's.
func (m *Receiver) ReceiveAccount(ctx context.Context, in inboundfacts.Callback) (Answer, error) {
	receivedAt := m.now()
	// The Workspace comes from the key of the address, a secret of the Connection's (list item 6 of
	// docs/architecture/workspace-scoping.md, Workspace scoping).
	row, err := m.client.Connection.Query().
		Where(connection.ReceptionKey(in.Key), connection.DiscardedAtIsNil(), connection.HasWorkspaceWith(workspaces.Live())).
		Only(ctx)
	if ent.IsNotFound(err) {
		return Answer{}, ErrNotAccountHook
	}
	if err != nil {
		return Answer{}, fmt.Errorf("connection lookup: %w", err)
	}
	s := events.Ingest(m.client.Scoped(row.WorkspaceID))
	setup, err := m.integ.AccountCallbackVerification(ctx, s, row)
	if err != nil {
		return Answer{}, fmt.Errorf("open the account of connection %d: %w", row.ID, err)
	}
	if setup.Provider == "" {
		return Answer{}, ErrNotAccountHook
	}
	if len(setup.Credentials) == 0 {
		return Answer{}, inboundfacts.ErrUnauthentic
	}
	if in.Method == "" {
		in.Method = http.MethodPost
	}
	callback, err := m.whatsapp.HandleAccount(ctx, smscallback.Provider{
		ID: string(setup.Provider), Version: setup.Version, Credentials: setup.Credentials, Headers: setup.Headers,
	}, inbound.Request{URL: in.URL, Method: in.Method, Header: in.Header, Body: in.Body})
	if err != nil {
		if errors.Is(err, inboundfacts.ErrUnauthentic) {
			slog.WarnContext(ctx, "connection hook: refused a request that is not authentic", "connection_id", row.ID)
		}
		return Answer{}, err
	}
	if callback.Incomplete {
		slog.ErrorContext(ctx, "connection hook: part of a verified callback could not be read and is lost",
			"workspace_id", row.WorkspaceID, "connection_id", row.ID)
	}
	// One number that fails keeps none of the others from being written; the Provider sends the whole
	// again, and what was written is not written twice.
	var failed []error
	for _, number := range slices.Sorted(maps.Keys(callback.Numbers)) {
		sender, err := m.integ.ByNumber(ctx, s, row.ID, number)
		if errors.Is(err, integrations.ErrNotFound) {
			slog.InfoContext(ctx, "connection hook: a change of a number no Integration of the Connection holds is dropped",
				"connection_id", row.ID, "number", number)
			continue
		}
		if err == nil {
			err = m.interpretation.interpret(ctx, s, InterpretInput{Integration: sender, Result: callback.Numbers[number], Body: in.Body}, receivedAt, 0)
		}
		failed = append(failed, err)
	}
	return lo.FromPtr(callback.Answer), errors.Join(failed...)
}
