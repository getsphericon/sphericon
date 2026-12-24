// Package auditentries owns the Audit entries of the Enterprise Audit log (ADR 0022): the consumer that persists
// `audit.entry` domain events into the append-only audit_entries table, and the read
// side behind the /site page. It runs only under a license that includes the audit
// feature; without one nothing is stored and nothing is readable.
//
// Governed by ee/LICENSE.
package auditentries

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// The unique constraint of the Audit entries table (ADR 0106): one entry per audit Event.
var _ = db.Declare(
	db.Fault("audit_entries_workspace_id_entry_key", "an entry is inserted ON CONFLICT (workspace_id, entry_key), the Event's envelope id"),
)

// Forwarder wraps the webhook dispatcher so `audit.entry` reaches Webhook endpoints
// only under a license that includes the audit feature (ADR 0022); without one nothing
// is delivered, whatever an endpoint's free-form event types list. Customer events pass
// through untouched.
func Forwarder(next events.WebhookDispatcher, lic *licensekey.License) events.WebhookDispatcher {
	return forwarder{next: next, lic: lic}
}

type forwarder struct {
	next events.WebhookDispatcher
	lic  *licensekey.License
}

func (f forwarder) Dispatch(ctx context.Context, s *ent.Scoped, d events.WebhookDelivery) error {
	if d.Name == events.NameAuditEntry && !f.lic.Has(licensekey.FeatureAudit) {
		return nil
	}
	return f.next.Dispatch(ctx, s, d)
}

func persist(ctx context.Context, client *ent.Unscoped, env events.Envelope, e *events.AuditEntry) error {
	kind, ok := closedset.ParseValid(e.Actor.Kind, auditentry.ActorKindValidator)
	if !ok {
		return fmt.Errorf("audit entry %s: %q is no actor kind", env.ID, e.Actor.Kind)
	}
	create := client.Scoped(env.WorkspaceID).AuditEntry().Create().
		SetEntryKey(env.ID).
		SetOccurredAt(env.OccurredAt).
		SetActorKind(kind).
		SetAction(e.Action).
		SetTargetType(e.TargetType).
		SetNillableActorID(lo.EmptyableToPtr(e.Actor.ID)).
		SetNillableActorName(lo.EmptyableToPtr(e.Actor.Name)).
		SetNillableTargetID(lo.EmptyableToPtr(e.TargetID)).
		SetNillableTargetName(lo.EmptyableToPtr(e.TargetName)).
		SetNillableRequestID(lo.EmptyableToPtr(e.RequestID)).
		SetNillableIP(lo.EmptyableToPtr(e.IP)).
		SetNillableUserAgent(lo.EmptyableToPtr(e.UserAgent))
	if c := e.Actor.Credential; c.Kind != "" {
		create.SetCredentialKind(c.Kind).
			SetNillableCredentialTokenID(lo.EmptyableToPtr(c.TokenID)).
			SetNillableCredentialTokenName(lo.EmptyableToPtr(c.TokenName)).
			SetNillableCredentialClientName(lo.EmptyableToPtr(c.ClientName)).
			SetNillableCredentialClientHost(lo.EmptyableToPtr(c.ClientHost))
	}
	if len(e.Diff) > 0 {
		create.SetDiff(e.Diff)
	}
	if err := create.
		OnConflictColumns(auditentry.FieldWorkspaceID, auditentry.FieldEntryKey).
		Ignore().
		Exec(ctx); err != nil {
		return fmt.Errorf("persist audit entry %q: %w", env.ID, err)
	}
	return nil
}

// Log is the Audit log: the consumer that stores an entry, the read side, the export, which
// records itself through the bus, and the Retention's prune. Its zero value is unlicensed.
type Log struct {
	client *ent.Unscoped
	lic    *licensekey.License
	bus    *events.Bus
}

// NewLog builds the log under a license over the raw client its consumer stores an entry with,
// recording an export through bus.
func NewLog(client *ent.Unscoped, lic *licensekey.License, bus *events.Bus) *Log {
	return &Log{client: client, lic: lic, bus: bus}
}

// Record stores the Audit entry an event carries, once: deduplicated by the envelope id, so a
// redelivered event writes one row. It is a raw-client entry (an envelope carries only a Workspace
// id, ADR 0017), run by the Audit log's consumer of the domain events (ADR 0101). Unlicensed, it
// consumes and discards.
func (l *Log) Record(ctx context.Context, env events.Envelope) error {
	if !l.Licensed() {
		return nil
	}
	ev, err := l.bus.Registry().Decode(env)
	if err != nil {
		return err
	}
	entry, ok := ev.(*events.AuditEntry)
	if !ok {
		return nil
	}
	return persist(ctx, l.client, env, entry)
}

// PruneBefore deletes the scoped Workspace's Audit entries that occurred before cutoff and returns
// how many it removed: the advanced-retention control's prune (ee/usecase/auditlogretention), the one remover of
// entries besides the erasure of a deleted Workspace.
func (l *Log) PruneBefore(ctx context.Context, s *ent.Scoped, cutoff time.Time) (int, error) {
	return s.AuditEntry().Delete().Where(auditentry.OccurredAtLT(cutoff)).Exec(ctx)
}

// ForgetClientsBefore clears the client's address and user agent of the scoped Workspace's Audit
// entries that occurred before cutoff and returns how many it changed: the one change an entry
// takes (ADR 0050), made by ee/usecase/auditlogretention.
func (l *Log) ForgetClientsBefore(ctx context.Context, s *ent.Scoped, cutoff time.Time) (int, error) {
	return s.AuditEntry().Update().
		Where(auditentry.OccurredAtLT(cutoff), auditentry.Or(auditentry.IPNotNil(), auditentry.UserAgentNotNil())).
		ClearIP().ClearUserAgent().
		Save(ctx)
}

// Licensed reports whether this instance may show an Audit log.
func (l *Log) Licensed() bool { return l != nil && l.lic.Has(licensekey.FeatureAudit) }

// RetentionLicensed reports whether this instance may set an Audit log retention window.
func (l *Log) RetentionLicensed() bool { return l != nil && l.lic.Has(licensekey.FeatureRetention) }

// Entries is a page of the scoped Workspace's entries matching in.Filter, newest first: up to
// in.Limit entries that precede in.Cursor (an entry id; 0 starts from the newest), and the cursor
// of the next page (0 on the last page). The caller has already checked Licensed and the
// reader's role.
func (l *Log) Entries(ctx context.Context, s *ent.Scoped, in auditlog.EntriesInput) (pagination.IDPage[*ent.AuditEntry], error) {
	q := s.AuditEntry().Query().Where(predicates(in.Filter)...).Order(ent.Desc(auditentry.FieldID)).Limit(in.Limit + 1)
	if in.Cursor > 0 {
		q = q.Where(auditentry.IDLT(in.Cursor))
	}
	rows, err := q.All(ctx)
	if err != nil {
		return pagination.IDPage[*ent.AuditEntry]{}, err
	}
	return pagination.ByID(rows, in.Limit, func(e *ent.AuditEntry) int64 { return e.ID }), nil
}

// List is one page of the scoped Workspace's entries matching f, newest first by id, with the exact
// count of the entries that match (ADR 0342). The caller has already checked Licensed and the
// reader's role.
func (l *Log) List(ctx context.Context, s *ent.Scoped, f events.AuditFilter, p pagination.Params) (pagination.Page[*ent.AuditEntry], error) {
	return pagination.List(ctx, p, s.AuditEntry().Query().Where(predicates(f)...).Order(ent.Desc(auditentry.FieldID)))
}

// Facets returns the values that occur in the scoped Workspace's Audit log, sorted, for its
// filter. Each actor carries the name of its newest entry. A staff identity is never exposed
// (ADR 0022): staff entries collapse into one id-less staff actor. The caller has already
// checked Licensed and the reader's role.
func (l *Log) Facets(ctx context.Context, s *ent.Scoped) (auditlog.Facets, error) {
	var rows []struct {
		Kind   string  `json:"actor_kind"`
		ID     *string `json:"actor_id"`
		Name   *string `json:"actor_name"`
		Newest int64   `json:"newest"`
	}
	err := s.AuditEntry().Query().
		Where(auditentry.ActorKindNotIn(events.StaffKinds()...)).
		GroupBy(auditentry.FieldActorKind, auditentry.FieldActorID, auditentry.FieldActorName).
		Aggregate(ent.As(ent.Max(auditentry.FieldID), "newest")).
		Scan(ctx, &rows)
	if err != nil {
		return auditlog.Facets{}, fmt.Errorf("audit facets actors: %w", err)
	}
	staff, err := s.AuditEntry().Query().
		Where(auditentry.ActorKindIn(events.StaffKinds()...)).
		Exist(ctx)
	if err != nil {
		return auditlog.Facets{}, fmt.Errorf("audit facets staff: %w", err)
	}
	actions, err := s.AuditEntry().Query().Unique(true).Select(auditentry.FieldAction).Strings(ctx)
	if err != nil {
		return auditlog.Facets{}, fmt.Errorf("audit facets actions: %w", err)
	}
	targetTypes, err := s.AuditEntry().Query().Unique(true).Select(auditentry.FieldTargetType).Strings(ctx)
	if err != nil {
		return auditlog.Facets{}, fmt.Errorf("audit facets target types: %w", err)
	}

	// One row per name an actor has had: keep the name of its newest entry.
	type key struct{ kind, id string }
	newest := map[key]int64{}
	byKey := map[key]auditlog.Actor{}
	for _, r := range rows {
		k := key{r.Kind, lo.FromPtr(r.ID)}
		if r.Newest > newest[k] {
			newest[k] = r.Newest
			byKey[k] = auditlog.Actor{Kind: r.Kind, ID: r.ID, Name: r.Name}
		}
	}
	actors := make([]auditlog.Actor, 0, len(byKey)+1)
	for _, a := range byKey {
		actors = append(actors, a)
	}
	if staff {
		actors = append(actors, auditlog.StaffActor())
	}
	slices.SortFunc(actors, func(a, b auditlog.Actor) int {
		return cmp.Or(
			cmp.Compare(a.Kind, b.Kind),
			cmp.Compare(lo.FromPtr(a.Name), lo.FromPtr(b.Name)),
			cmp.Compare(lo.FromPtr(a.ID), lo.FromPtr(b.ID)),
		)
	})
	slices.Sort(actions)
	slices.Sort(targetTypes)
	return auditlog.Facets{Actors: actors, Actions: actions, TargetTypes: targetTypes}, nil
}

// predicates turns the filter into query predicates; an unset field adds none.
func predicates(f events.AuditFilter) []predicate.AuditEntry {
	var ps []predicate.AuditEntry
	if !f.From.IsZero() {
		ps = append(ps, auditentry.OccurredAtGTE(f.From))
	}
	if !f.To.IsZero() {
		ps = append(ps, auditentry.OccurredAtLT(f.To))
	}
	// The staff member kind covers every staff identity (a Service credential reads as an
	// Staff member to a customer), so the filter matches both.
	if f.ActorKind == events.ActorStaff {
		ps = append(ps, auditentry.ActorKindIn(events.StaffKinds()...))
	} else if f.ActorKind != "" {
		// A kind outside the enum names no entry.
		var kinds []auditactor.Kind
		if kind, ok := closedset.ParseValid(f.ActorKind, auditentry.ActorKindValidator); ok {
			kinds = append(kinds, kind)
		}
		ps = append(ps, auditentry.ActorKindIn(kinds...))
	}
	// A staff id is never exposed, so it must not be probeable either: with the
	// staff member kind the id filter is ignored, and without a kind an id filter never
	// matches a staff entry (ADR 0022).
	if f.ActorID != "" && f.ActorKind != events.ActorStaff {
		ps = append(ps, auditentry.ActorID(f.ActorID), auditentry.ActorKindNotIn(events.StaffKinds()...))
	}
	if f.Action != "" {
		ps = append(ps, auditentry.Action(f.Action))
	}
	if f.TargetType != "" {
		ps = append(ps, auditentry.TargetType(f.TargetType))
	}
	if f.TargetID != "" {
		ps = append(ps, auditentry.TargetID(f.TargetID))
	}
	if f.IP != "" {
		// A staff member's address is not shown either, so an address never matches their entries.
		ps = append(ps, auditentry.IP(f.IP), auditentry.ActorKindNotIn(events.StaffKinds()...))
	}
	if f.RequestID != "" {
		ps = append(ps, auditentry.RequestID(f.RequestID))
	}
	return ps
}
