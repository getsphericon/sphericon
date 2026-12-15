package broadcasts

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/segmentauthor"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
)

// Review is what a Schedule or a Send of a Broadcast would approve (ADR 0132): every author of a
// change to it since it was last scheduled or sent, earliest first, the hosts its messages reach
// with the new ones marked, the revision that was read on, and who decided who receives it: the
// author of its Segment with the latest write, nil when it goes to every Contact or nobody wrote
// the Segment. Neither Schedule nor Send needs it read, but it refuses what they would refuse for
// the audience, the From and the text: a draft whose audience is not chosen has no review
// (ErrAudienceNotChosen), nor has an email Broadcast whose From is on no verified Sending domain
// (ErrFromNotVerified, ADR 0233), nor one whose text its Channel cannot send (ErrTextBlank,
// ErrTextTooLong).
type Review struct {
	Revision      int64
	Authors       []ent.AuthorRecord
	SegmentAuthor *ent.AuthorRecord
	Hosts         []knownhosts.Reviewed
}

// Review reads the review of the Broadcast id; ErrNotFound for an unknown id, and
// ErrAudienceNotChosen for a draft with no Segment, ErrFromNotVerified for a From on no verified
// Sending domain, ErrTextBlank or ErrTextTooLong for a text its Channel cannot send. The Broadcast is read
// before its authors, so a write that commits in between can only add an author the revision does
// not hold yet, never hide one it does.
func (m *Module) Review(ctx context.Context, s *ent.Scoped, id int64) (Review, error) {
	b, err := m.Get(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	// The review is what Send and Schedule are confirmed on: a draft they would refuse for its
	// audience is refused here, before the confirmation opens (ADR 0203).
	if b.SegmentID == nil {
		return Review{}, ErrAudienceNotChosen
	}
	// The From is refused with the review too, so the console learns it before the confirmation
	// opens and places it on the From field (ADR 0233).
	if err := m.requireVerifiedFrom(ctx, s, b); err != nil {
		return Review{}, err
	}
	// So is a text its Channel cannot send, placed on the text input (ADR 0203).
	if err := checkWritten(b); err != nil {
		return Review{}, err
	}
	authors, err := s.BroadcastAuthor().Unapproved(ctx, id)
	if err != nil {
		return Review{}, err
	}
	segmentAuthor, err := lastSegmentAuthor(ctx, s, b.SegmentID)
	if err != nil {
		return Review{}, err
	}
	found, err := hostsOf(b)
	if err != nil {
		return Review{}, err
	}
	hosts, err := m.hosts.Review(ctx, s, found)
	if err != nil {
		return Review{}, err
	}
	return Review{Revision: b.Revision, Authors: authors, SegmentAuthor: segmentAuthor, Hosts: hosts}, nil
}

// lastSegmentAuthor is the author of the Segment id with the latest write: nil without a Segment
// or when nobody wrote it (a Segment is never approved, so every author since it was made counts).
func lastSegmentAuthor(ctx context.Context, s *ent.Scoped, id *int64) (*ent.AuthorRecord, error) {
	if id == nil {
		return nil, nil
	}
	row, err := s.SegmentAuthor().Query().
		Where(segmentauthor.SegmentID(*id)).
		Order(ent.Desc(segmentauthor.FieldUpdatedAt), ent.Desc(segmentauthor.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r := row.Record()
	return &r, nil
}

// approve stamps the Broadcast's unapproved authors approved, in the transaction of the Schedule or
// Send that approves them (ADR 0132), so its next review lists only who writes after it. A
// Broadcast nobody wrote since its last approval has no row to stamp, which is no lost race: the
// latch holds for every row the approval sees.
func (m *Module) approve(ctx context.Context, ts *ent.Scoped, id int64) error {
	at := m.out.Now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		return true, ts.BroadcastAuthor().Approve(ctx, id, at)
	})
}

// The unique constraint of the Broadcast's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("Broadcast"),
		authortable.UnapprovedFault),
)
