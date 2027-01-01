package broadcasts

import (
	"context"
	"errors"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Review is what a Schedule or a Send of a Broadcast would approve and answer (ADR 0132, ADR 0272):
// every author of a change to it since it was last scheduled or sent, earliest first, the hosts its
// messages reach with the new ones marked, the revision that was read on, who decided who receives
// it (the author of its Segment with the latest write, nil when it goes to every Contact or nobody
// wrote the Segment), the Recipients it would take now (nil while its audience is not chosen or
// cannot be counted), every refusal Schedule would answer it with, all at once, and what it warns of:
// the Content checks, the Send cap and a jump in volume, none of which blocks. Neither Schedule
// nor Send needs it read, and a Broadcast that cannot be sent is still reviewed.
type Review struct {
	Revision      int64
	Authors       []ent.AuthorRecord
	SegmentAuthor *ent.AuthorRecord
	// SegmentID is the Segment of the Broadcast as this review read it, the one Recipients and
	// LeftOutUnverified are of; nil while none is chosen.
	SegmentID *int64
	// SegmentVersion is the version of the Segment Recipients counts, the one Schedule would pin (ADR
	// 0316); nil while there is no audience to count.
	SegmentVersion *int64
	Hosts          []knownhosts.Reviewed
	Recipients     *int
	// TestRecipients is how many of Recipients a Split test's test share would take.
	TestRecipients *int
	// LeftOutUnverified is how many Contacts of the audience are left out of Recipients because their
	// email address alone is not a Verified address (ADR 0428); nil while none is.
	LeftOutUnverified *int
	// SampleSize sets a Split test's groups against the size a comparison needs; nil without one.
	SampleSize *SampleSize
	Refusals   []Refusal
	// Warnings are what the Broadcast would go out with that deserves a look and blocks nothing.
	Warnings []Warning
}

// Refusal is one reason Schedule would refuse a Broadcast: the refusal itself, which the surface
// words, codes and places on its field as it does the answer of Schedule.
type Refusal struct{ Err error }

// ReviewInput is what a review is asked about. Its zero value names no planned start.
type ReviewInput struct {
	// Planned is what the caller means to schedule the Broadcast by, nil for none. Nothing is stored.
	Planned Schedule
}

// LocalReviewInput is ReviewInput as the frontend writes it (ADR 0206).
type LocalReviewInput struct {
	Planned LocalSchedule
	// WorkspaceZone is the Workspace time zone Planned is read in (ADR 0057), nil while none is set.
	WorkspaceZone *string
}

// Review reads the review of the Broadcast id; ErrNotFound for an unknown id, and no other refusal:
// what Schedule would refuse the Broadcast for is listed in Refusals. The Broadcast is read before
// its authors, so a write that commits in between can only add an author the revision does not hold
// yet, never hide one it does.
//
// The warnings of the maximums per 24 hours are judged at the planned start of in (ADR 0272).
func (m *Module) Review(ctx context.Context, s *scoped.Scoped, id int64, in ReviewInput) (Review, error) {
	b, err := m.Get(ctx, s, id)
	if err != nil {
		return Review{}, err
	}
	refusals, audience, err := m.refusalsAndCount(ctx, s, b)
	if err != nil {
		return Review{}, err
	}
	warnings, err := m.warningsOf(ctx, s, b, audience.recipients, in.Planned)
	if err != nil {
		return Review{}, err
	}
	authors, err := s.BroadcastAuthor().Unapproved(ctx, id)
	if err != nil {
		return Review{}, err
	}
	segmentAuthor, err := lastSegmentAuthor(ctx, m.segments, s, b.SegmentID)
	if err != nil {
		return Review{}, err
	}
	size, err := m.sampleSizeOf(ctx, s, b, audience.testRecipients)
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
	return Review{Revision: b.Revision, Authors: authors, SegmentAuthor: segmentAuthor, SegmentID: b.SegmentID, SegmentVersion: audience.segmentVersion, Hosts: hosts, Recipients: audience.recipients, TestRecipients: audience.testRecipients, LeftOutUnverified: audience.leftOutUnverified, SampleSize: size, Refusals: refusals, Warnings: warnings}, nil
}

// ReviewLocal is Review for a planned start as the frontend names it, read on the Workspace's clock.
func (m *Module) ReviewLocal(ctx context.Context, s *scoped.Scoped, id int64, in LocalReviewInput) (Review, error) {
	var planned Schedule
	if !in.Planned.None() {
		var err error
		if planned, err = in.Planned.resolve(in.WorkspaceZone); err != nil {
			return Review{}, err
		}
	}
	return m.Review(ctx, s, id, ReviewInput{Planned: planned})
}

// countedAudience is the Recipients a review counts and the version of the Segment it counted them on;
// each nil while there is none.
type countedAudience struct {
	segmentVersion *int64
	recipients     *int
	testRecipients *int
	// leftOutUnverified is nil while nobody is left out as unverified.
	leftOutUnverified *int
}

// refusalsAndCount gathers what Schedule would stop at: the rules it and Send ask, each deciding its
// own refusal (keptAudience, armingRules), and the Recipients Schedule would answer. A rule that
// fails for any reason but a refusal is the review's error.
func (m *Module) refusalsAndCount(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) ([]Refusal, countedAudience, error) {
	var refusals []Refusal
	refuse := func(err error) error {
		if err == nil {
			return nil
		}
		if !validation.IsRefusal(err) {
			return err
		}
		refusals = append(refusals, Refusal{Err: err})
		return nil
	}
	if err := refuse(canTransition(ctx, b, change{trigger: triggerSchedule})); err != nil {
		return nil, countedAudience{}, err
	}
	// A draft and a scheduled Broadcast are counted on their Segment's latest version, the one Schedule
	// would pin (a scheduled one adopts it, ADR 0316); a Broadcast past them holds the version it pinned.
	counted := *b
	var recipients, testRecipients, leftOutUnverified *int
	if b.SegmentVersion == nil || b.SendState == sendstate.Scheduled {
		seg, err := keptAudience(ctx, m.segments, s, b)
		if err := refuse(err); err != nil {
			return nil, countedAudience{}, err
		}
		if seg != nil {
			counted.SegmentVersion = &seg.Version
		}
	}
	if counted.SegmentVersion != nil {
		n, err := m.audienceCount(ctx, s, &counted, true)
		err = uncountable(err)
		if err := refuse(err); err != nil {
			return nil, countedAudience{}, err
		}
		if err == nil {
			recipients, testRecipients, leftOutUnverified = &n.Recipients, n.TestRecipients, lo.EmptyableToPtr(n.LeftOutUnverified)
		}
	}
	// The template is read from Meta, which the claim does outside its transaction (checkTemplate).
	template := func() error { return m.templateRefusal(ctx, s, b) }
	for _, check := range append(m.armingRules(ctx, s, b, func(in outboundmessages.ArmingChecksInput) []func() error { return m.out.ReviewChecks(ctx, s, in) }), template) {
		if err := refuse(check()); err != nil {
			return nil, countedAudience{}, err
		}
	}
	return refusals, countedAudience{segmentVersion: counted.SegmentVersion, recipients: recipients, testRecipients: testRecipients, leftOutUnverified: leftOutUnverified}, nil
}

// lastSegmentAuthor is the author of the Segment id with the latest write: nil without a Segment
// or when nobody wrote it (a Segment is never approved, so every author since it was made counts).
func lastSegmentAuthor(ctx context.Context, owner *segments.Module, s *scoped.Scoped, id *int64) (*ent.AuthorRecord, error) {
	if id == nil {
		return nil, nil
	}
	seg, err := owner.Get(ctx, s, *id)
	if errors.Is(err, segments.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var last *ent.AuthorRecord
	for _, a := range seg.Edges.Authors {
		r := a.Record()
		if last == nil || !r.LastWriteAt.Before(last.LastWriteAt) {
			last = &r
		}
	}
	return last, nil
}

// approve stamps the Broadcast's unapproved authors approved, in the transaction of the Schedule or
// Send that approves them (ADR 0132), so its next review lists only who writes after it. A
// Broadcast nobody wrote since its last approval has no row to stamp, which is no lost race: the
// latch holds for every row the approval sees.
func (m *Module) approve(ctx context.Context, ts *scoped.Scoped, id int64) error {
	at := m.now()
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		return true, ts.BroadcastAuthor().Approve(ctx, id, at)
	})
}

// The unique constraint of the Broadcast's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("Broadcast"),
		authortable.UnapprovedFault),
)
