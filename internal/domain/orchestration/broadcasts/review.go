package broadcasts

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastauthor"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// Review is what a Schedule or a Send of a Broadcast would approve (ADR 0132): every author of a
// change to it since it was last scheduled or sent, earliest first, the hosts its messages reach
// with the new ones marked, and the revision that was read on. It warns and never blocks: neither
// Schedule nor Send needs it read.
type Review struct {
	Revision int64
	Authors  []ent.AuthorRecord
	Hosts    []knownhosts.Reviewed
}

// Review reads the review of the Broadcast id; ErrNotFound for an unknown id. The Broadcast is read
// before its authors, so a write that commits in between can only add an author the revision does
// not hold yet, never hide one it does.
func (m *Module) Review(ctx context.Context, s *ent.Scoped, id int64) (Review, error) {
	b, err := m.Get(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	rows, err := s.BroadcastAuthor().Query().
		Where(broadcastauthor.BroadcastID(id), broadcastauthor.ApprovedAtIsNil()).
		Order(ent.Asc(broadcastauthor.FieldCreatedAt), ent.Asc(broadcastauthor.FieldID)).
		All(ctx)
	if err != nil {
		return Review{}, err
	}
	authors := lo.Map(rows, func(r *ent.BroadcastAuthor, _ int) ent.AuthorRecord { return r.Record() })
	hosts, err := m.hosts.Review(ctx, s, hostsOf(b))
	if err != nil {
		return Review{}, err
	}
	return Review{Revision: b.Revision, Authors: authors, Hosts: hosts}, nil
}

// approve stamps the Broadcast's unapproved authors approved, in the transaction of the Schedule or
// Send that approves them (ADR 0132), so its next review lists only who writes after it. A
// Broadcast nobody wrote since its last approval has no row to stamp, which is no lost race: the
// latch holds for every row the approval sees.
func (m *Module) approve(ctx context.Context, ts *ent.Scoped, id int64) error {
	at := m.out.Now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		_, err := ts.BroadcastAuthor().Update().
			Where(broadcastauthor.BroadcastID(id), broadcastauthor.ApprovedAtIsNil()).
			SetApprovedAt(at).
			Save(ctx)
		return true, err
	})
}

// The unique constraint of the Broadcast's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(schema.AuthorsUnapprovedIndex("Broadcast"),
		"the scoped client records an author with ON CONFLICT on it: a later write of the same author moves its row"),
)
