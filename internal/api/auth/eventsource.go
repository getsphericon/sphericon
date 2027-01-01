package auth

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
)

// EventSourceAuth is an authenticated request of an Event source (ADR 0236): the Event source its
// Key names and the scope of its Workspace.
type EventSourceAuth struct {
	Source *ent.EventSource
	Input  *ent.EventSourceInput
	key    *ent.EventSourceKey
	Scoped *scoped.Scoped
}

// EventSourceSecurity authenticates the Key an Event source's platform sends as a bearer. The
// intake is a hand-written handler, not an ogen server, so it calls Authenticate itself.
type EventSourceSecurity struct {
	ent     *ent.Client
	sources *eventsources.Module
}

// NewEventSourceSecurity builds the handler over the Event sources, which resolve a Key, and the
// client the Workspace's scope is built from.
func NewEventSourceSecurity(client *ent.Client, sources *eventsources.Module) *EventSourceSecurity {
	return &EventSourceSecurity{ent: client, sources: sources}
}

// Authenticate reads the Key from the Authorization header and applies the sequence of the other
// surfaces (ADR 0025): a client address that spent its failed-authentication budget is refused
// before the Key is looked at, a Key that does not match counts against that budget and is 401, and
// a match charges the Workspace's budget of the Event sources. A refusal of the budget is a
// *ratelimit.LimitedError. Only live delivery records Key use.
func (h *EventSourceSecurity) Authenticate(ctx context.Context, platform eventsources.Platform, authorization string, recordUse bool) (*EventSourceAuth, error) {
	authed, err := guardedAuth(ctx,
		func() (*EventSourceAuth, error) { return h.authenticate(ctx, platform, authorization) },
		func(limits *ratelimit.Exchange, authed *EventSourceAuth) error {
			return limits.ChargeEventSource(authed.Source.WorkspaceID)
		})
	if err != nil || !recordUse {
		return authed, err
	}
	if err := h.sources.RecordKeyUse(ctx, authed.Scoped, authed.key); err != nil {
		slog.WarnContext(ctx, "could not record use of an Event source Key", "key_id", authed.key.ID, "error", err)
	}
	return authed, nil
}

func (h *EventSourceSecurity) authenticate(ctx context.Context, platform eventsources.Platform, authorization string) (*EventSourceAuth, error) {
	// A header without a Key resolves nothing, like a Key that does not match.
	key, err := h.sources.ResolveOn(ctx, platform, Bearer(authorization))
	if errors.Is(err, eventsources.ErrKeyInvalid) {
		// Counted as a failed authentication, and answered as the refusal the module declares: 401.
		return nil, errors.Join(err, ErrUnauthorized)
	}
	if err != nil {
		return nil, err
	}
	input := key.Edges.EventSourceInput
	source := input.Edges.EventSource
	return &EventSourceAuth{Source: source, Input: input, key: key, Scoped: events.Ingest(scoped.New(h.ent, source.WorkspaceID))}, nil
}

// KeyID identifies the credential to recheck before a live write.
func (a *EventSourceAuth) KeyID() int64 { return a.key.ID }

// Bearer is the credential an Authorization header carries under the Bearer scheme, "" when it has
// another scheme or none.
func Bearer(authorization string) string {
	scheme, credential, found := strings.Cut(authorization, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(credential)
}
