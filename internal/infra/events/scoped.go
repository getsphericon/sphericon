package events

import (
	"context"
	"maps"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// WithinScopedTx is WithinTx for a caller that holds a Workspace-scoped client: fn
// receives a scoped client over the same Workspace but bound to the transaction, so
// a module can write through it without ever naming the Workspace as an int64. The
// scope keeps its actor, and an audited write through it joins this transaction (its
// entry is published here) instead of opening another one (ADR 0022).
func (b *Bus) WithinScopedTx(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error { return fn(s.InTx(tx, pub)) })
}

// WithinScopesTx is one transaction over several Workspaces that takes none of their locks, for a
// use case that only reads them together: fn gets the scopes bound to it, in the order given, and
// the transaction itself for the ...In functions of the modules it composes. A change takes the
// locks instead: WithinWorkspaceLocksScopedTx.
func (b *Bus) WithinScopesTx(ctx context.Context, scopes []*scoped.Scoped, fn func(in InTx, joined []*scoped.Scoped) error) error {
	return b.WithinTx(ctx, func(tx *ent.Client) error {
		joined, err := b.joinAllIn(tx, scopes)
		if err != nil {
			return err
		}
		return fn(tx, joined)
	})
}

func (b *Bus) joinAllIn(in InTx, scopes []*scoped.Scoped) ([]*scoped.Scoped, error) {
	joined := make([]*scoped.Scoped, len(scopes))
	for i, s := range scopes {
		ts, err := b.JoinIn(in, s)
		if err != nil {
			return nil, err
		}
		joined[i] = ts
	}
	return joined, nil
}

// WithinOneEntryTx is WithinScopedTx for one action on an audited row part of whose content lives in
// rows that are not audited: the entries fn's writes through ts record are held until fn returns, and
// the change fn returns of that content joins the diff of the entry of the same target, so the action
// records one. With no such entry (the write changed no audited field) the change is the entry. A nil
// change adds nothing.
func (b *Bus) WithinOneEntryTx(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) (*scoped.AuditChange, error)) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		held := &heldAudit{}
		content, err := fn(s.InTx(tx, held))
		if err != nil {
			return err
		}
		return held.publish(ctx, pub, s, content)
	})
}

// heldAudit keeps the scoped client's audit changes until the action is over (WithinOneEntryTx).
type heldAudit struct{ changes []scoped.AuditChange }

// publish records the held changes through pub, with content, when there is any, joined to them.
func (h *heldAudit) publish(ctx context.Context, pub *txPublisher, s *scoped.Scoped, content *scoped.AuditChange) error {
	if content != nil {
		h.join(s.Actor(), *content)
	}
	for i := range h.changes {
		if err := pub.PublishAudit(ctx, s.WorkspaceID(), h.changes[i]); err != nil {
			return err
		}
	}
	return nil
}

// PublishAudit holds c (scoped.AuditPublisher).
func (h *heldAudit) PublishAudit(_ context.Context, _ int64, c scoped.AuditChange) error {
	h.changes = append(h.changes, c)
	return nil
}

// join adds c's diff to the held change of its target, or holds c as actor's change.
func (h *heldAudit) join(actor Actor, c scoped.AuditChange) {
	for i := range h.changes {
		if held := &h.changes[i]; held.TargetType == c.TargetType && held.TargetID == c.TargetID {
			maps.Copy(held.Diff, c.Diff)
			return
		}
	}
	c.Actor = actor
	h.changes = append(h.changes, c)
}

// WithinHandOverTx is WithinScopedTx for a hand-over between two Workspaces (a Join
// domain moving to the Workspace that now proves it): fn receives to, the caller's scope
// bound to the transaction, and from, a scope over the Workspace named by fromID acting as
// the system, in the same transaction, so both sides commit or neither does. The
// hand-over is the one place a transaction is scoped to a Workspace other than the caller's.
func (b *Bus) WithinHandOverTx(ctx context.Context, s *scoped.Scoped, fromID int64, fn func(to, from *scoped.Scoped) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		from := scoped.New(tx, fromID).As(Actor{Kind: ActorSystem}, b).InTx(tx, pub)
		return fn(s.InTx(tx, pub), from)
	})
}

// WithinAuditTx makes the Bus the transaction opener of an audited scope
// (scoped.AuditOpener): the wrapper of an audited entity runs its mutation in a
// transaction opened here and publishes the entry in it.
func (b *Bus) WithinAuditTx(ctx context.Context, s *scoped.Scoped, fn func(ts *scoped.Scoped) error) error {
	return b.WithinScopedTx(ctx, s, fn)
}

// Act returns the scope with the actor of its writes (ADR 0022). Every construction
// point of a scope sets it; a scope without an actor, or with ActorIngest, is never
// audited.
func (b *Bus) Act(s *scoped.Scoped, actor Actor) *scoped.Scoped { return s.As(actor, b) }

// Ingest returns the scope of a secret-built caller (collect key, provider hook,
// signed link, bootstrap token): its writes are never audited.
func Ingest(s *scoped.Scoped) *scoped.Scoped { return s.As(Actor{Kind: ActorIngest}, nil) }

// Unaudited returns the scope with its writes left out of the Audit log, for a write that
// is not a configuration change by the actor: a bulk import records one entry for the
// whole import (the Contact intake, contacts.Module.UpsertBatch), and applying a Tag to a
// Contact is a data-plane edge, not a field of the Contact.
func Unaudited(s *scoped.Scoped) *scoped.Scoped { return s.As(Actor{Kind: ActorIngest}, nil) }

// PublishAudit publishes the scoped client's audit changes through the seam, in the publisher's
// transaction (scoped.AuditPublisher).
func (p *txPublisher) PublishAudit(ctx context.Context, workspaceID int64, c scoped.AuditChange) error {
	return p.recordAudit(ctx, &AuditEntry{
		WorkspaceID: workspaceID,
		Actor:       c.Actor,
		Action:      c.Action,
		TargetType:  c.TargetType,
		TargetID:    c.TargetID,
		TargetName:  c.TargetName,
		Diff:        c.Diff,
	})
}
