package automations

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationauthor"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Review is what a Publish of an Automation would approve (ADR 0132): every author of a change to
// its draft since it was last published, earliest first, every host its messages reach and the host
// of every HTTP step URL its draft adds, and the revision that was read on. It warns and never
// blocks: Publish does not need it read.
type Review struct {
	Revision int64
	Authors  []ent.AuthorRecord
	// Hosts are the hosts a Publish would confirm, each marked new unless the Workspace knows it
	// (hostsOf).
	Hosts []knownhosts.Reviewed
}

// Review reads the review of the Automation id's draft; ErrNotFound for an unknown id. An
// Automation with no draft has no unapproved author. The Automation is read before its authors, so
// a write that commits in between can only add an author the revision does not hold yet, never
// hide one it does.
func (m *Module) Review(ctx context.Context, s *ent.Scoped, id int64) (Review, error) {
	a, err := m.Get(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	rows, err := s.AutomationAuthor().Query().
		Where(automationauthor.AutomationID(id), automationauthor.ApprovedAtIsNil()).
		Order(ent.Asc(automationauthor.FieldCreatedAt), ent.Asc(automationauthor.FieldID)).
		All(ctx)
	if err != nil {
		return Review{}, err
	}
	authors := lo.Map(rows, func(r *ent.AutomationAuthor, _ int) ent.AuthorRecord { return r.Record() })
	live, draft := LiveAndDraft(a)
	found, err := m.hostsOf(live, lo.CoalesceOrEmpty(draft, live))
	if err != nil {
		return Review{}, err
	}
	hosts, err := m.hosts.Review(ctx, s, found)
	if err != nil {
		return Review{}, err
	}
	return Review{Revision: a.Revision, Authors: authors, Hosts: hosts}, nil
}

// Approve confirms the hosts version reaches against live (hostsOf), which makes them known when a
// User in the app publishes (knownhosts.Confirm), and stamps the Automation's unapproved authors approved,
// in the transaction of the Publish that approves them (ADR 0132), so the review of its next draft
// lists only who writes after it.
// An Automation nobody wrote since its last Publish has no row to stamp, which is no lost race: the
// latch holds for every row the approval sees.
func (v versioned) Approve(ctx context.Context, ts *ent.Scoped, id int64, live, version *ent.AutomationVersion) error {
	hosts, err := v.m.hostsOf(live, version)
	if err != nil {
		return err
	}
	if err := v.m.hosts.Confirm(ctx, ts, hosts); err != nil {
		return err
	}
	at := v.m.now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		_, err := ts.AutomationAuthor().Update().
			Where(automationauthor.AutomationID(id), automationauthor.ApprovedAtIsNil()).
			SetApprovedAt(at).
			Save(ctx)
		return true, err
	})
}

// Disown deletes the Automation's unapproved authors, in the transaction of the Revert that drops
// its draft (ADR 0132): the live version is again the latest, and nobody wrote it since it was
// approved.
func (versioned) Disown(ctx context.Context, ts *ent.Scoped, id int64) error {
	_, err := ts.AutomationAuthor().Delete().
		Where(automationauthor.AutomationID(id), automationauthor.ApprovedAtIsNil()).
		Exec(ctx)
	return err
}

// The unique constraint of the Automation's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(schema.AuthorsUnapprovedIndex("Automation"),
		"the scoped client records an author with ON CONFLICT on it: a later write of the same author moves its row"),
)
