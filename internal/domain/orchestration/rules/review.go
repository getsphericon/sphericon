package rules

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/ruleauthor"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Review is what a Publish of a Rule would approve (ADR 0132): every author of a change to
// its draft since it was last published, earliest first, and the revision that was read on. It
// warns and never blocks: Publish does not need it read.
type Review struct {
	Revision int64
	Authors  []ent.AuthorRecord
}

// Review reads the review of the Rule id's draft; ErrNotFound for an unknown id. A
// Rule with no draft has no unapproved author. The Rule is read before its authors, so
// a write that commits in between can only add an author the revision does not hold yet, never
// hide one it does.
func (m *Module) Review(ctx context.Context, s *ent.Scoped, id int64) (Review, error) {
	r, err := m.Get(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	rows, err := s.RuleAuthor().Query().
		Where(ruleauthor.RuleID(id), ruleauthor.ApprovedAtIsNil()).
		Order(ent.Asc(ruleauthor.FieldCreatedAt), ent.Asc(ruleauthor.FieldID)).
		All(ctx)
	if err != nil {
		return Review{}, err
	}
	authors := lo.Map(rows, func(r *ent.RuleAuthor, _ int) ent.AuthorRecord { return r.Record() })
	return Review{Revision: r.Revision, Authors: authors}, nil
}

// Approve stamps the Rule's unapproved authors approved, in the transaction of the Publish
// that approves them (ADR 0132), so the review of its next draft lists only who writes after it.
// A Rule nobody wrote since its last Publish has no row to stamp, which is no lost race: the
// latch holds for every row the approval sees.
func (v versioned) Approve(ctx context.Context, ts *ent.Scoped, id int64) error {
	at := v.m.now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		_, err := ts.RuleAuthor().Update().
			Where(ruleauthor.RuleID(id), ruleauthor.ApprovedAtIsNil()).
			SetApprovedAt(at).
			Save(ctx)
		return true, err
	})
}

// Disown deletes the Rule's unapproved authors, in the transaction of the Revert that drops
// its draft (ADR 0132): the live version is again the latest, and nobody wrote it since it was
// approved.
func (versioned) Disown(ctx context.Context, ts *ent.Scoped, id int64) error {
	_, err := ts.RuleAuthor().Delete().
		Where(ruleauthor.RuleID(id), ruleauthor.ApprovedAtIsNil()).
		Exec(ctx)
	return err
}

// The unique constraint of the Rule's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(schema.AuthorsUnapprovedIndex("Rule"),
		"the scoped client records an author with ON CONFLICT on it: a later write of the same author moves its row"),
)
