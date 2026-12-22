// Package segments is the Segment domain module: named Conditions on Contacts, with the rows they
// select and the live work that uses them.
package segments

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// Domain errors returned by Module. Callers match with errors.Is.
var (
	// ErrInvalidCondition: the condition does not parse or does not fit the
	// Contact schema. The wrapped message is safe to show to the author.
	ErrInvalidCondition = validation.Refuse("segments: invalid condition", i18n.ErrorsSegmentConditionInvalid)
	// ErrNotFound: no such Segment in this Workspace.
	ErrNotFound = validation.NotFound("segments: segment not found", i18n.ErrorsSegmentNotFound)
	// ErrArchived: the Segment is archived, so it is read-only until it is unarchived (ADR 0100).
	ErrArchived = validation.Conflict("segments: segment is archived", i18n.ErrorsSegmentArchived).Coded(validation.CodeArchived)
	// ErrRevisionChanged: the update was made on a revision the Segment has moved past (ADR 0119):
	// someone wrote it since the client read it. Nothing is written.
	ErrRevisionChanged = validation.Conflict("segments: segment changed since it was read", i18n.ErrorsSegmentRevisionChanged).Coded(validation.CodeRevisionChanged)
	// ErrUnknownSender: an event test's filter names a Broadcast or an Automation the Workspace does
	// not have (ADR 0153), an unknown reference. The message names the test's path and the id.
	ErrUnknownSender = validation.InvalidReference("segments: unknown sender", i18n.ErrorsSegmentSenderUnknown)
)

// RefuseUnknownSender is the refusal of a Condition whose event test's filter names the sender n,
// which the Workspace does not have: the segment saving use case asks messagesenders, a module
// above this one, and refuses in this module's words.
func RefuseUnknownSender(n condition.NamedSender) error {
	return ErrUnknownSender.With(n.Missing())
}

// Module is the one place a Segment is validated, previewed, counted and archived (ADR 0016). Its
// save is segmentsunchecked's (ADR 0110): a Condition may name a Broadcast or an Automation, which
// only the segment saving use case can ask about, so create and update run there, over the one
// validation rule set here. Membership is the rule alone — Send-eligibility
// is subtracted only at send, never folded into a count (ADR 0001).
type Module struct {
	bus *events.Bus
	// now is the Instance clock an archive is dated by.
	now func() time.Time
	// conditions compiles a rule over the same clock, which a relative date counts back from.
	conditions *condition.Module
}

// New builds the Segments module. It holds no client: every call takes the
// Workspace's scoped client (ADR 0017); the bus runs a save and the archive each in one
// transaction under the Workspace's lock (ADR 0099). now is the Instance clock.
func New(bus *events.Bus, now func() time.Time) *Module {
	return &Module{bus: bus, now: now, conditions: condition.New(now)}
}

// UseEventSets makes the module read the Event and Order tests of a Preview, a Count and the pages of
// a Segment's Contacts (Contacts, ContactsList) from src (ADR 0347); without it every test is read
// from Postgres. It returns the module.
func (s *Module) UseEventSets(src condition.EventSets) *Module {
	s.conditions = s.conditions.UseSets(src)
	return s
}

// CreateInput is a new Segment. A nil Condition is the empty group: no tests yet, every Contact.
type CreateInput struct {
	Name      string
	Condition *conditiontree.Segment
}

// UpdateInput is a patch of a Segment: a field that keeps leaves the stored value. Neither field
// can be cleared; a Condition with no tests matches all contacts.
type UpdateInput struct {
	// Revision is the Segment's revision the edit was made on (ADR 0119); nil names none, and
	// the last write wins (ADR 0205).
	Revision  *int64
	Name      patch.Field[string]
	Condition patch.Field[conditiontree.Segment]
}

// Validate checks a condition against the Contact attributes and the Workspace's Custom
// field catalogue. A condition with no tests is valid. This is the single rule set behind
// a save (segmentsunchecked), Preview and Count.
func (s *Module) Validate(ctx context.Context, ws *ent.Scoped, cond conditiontree.Segment) error {
	_, err := s.conditions.Compile(ctx, ws, cond)
	return refused(err)
}

// refused is ErrInvalidCondition for a Condition that does not compile (condition.ErrInvalid), with
// its refusal; a failure to read stays what it is.
func refused(err error) error {
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return fields.Under(fieldname.Condition)
	}
	if errors.Is(err, condition.ErrInvalid) {
		return ErrInvalidCondition.With(err.Error())
	}
	return err
}

// Get returns one Segment, archived or not, with its authors (ADR 0132). An unknown id is
// ErrNotFound.
func (s *Module) Get(ctx context.Context, ws *ent.Scoped, id int64) (*ent.Segment, error) {
	seg, err := ws.Segment().QueryWithArchived().Where(segment.ID(id)).WithAuthors(ent.SegmentAuthorsEarliestFirst).Only(ctx)
	return seg, db.NotFoundAs(err, ErrNotFound)
}

// ByIDs returns the Workspace's Segments of the ids as the uses name them, archived or not, keyed by
// id, in one read: an id the Workspace has no Segment of is not a key.
func (s *Module) ByIDs(ctx context.Context, ws *ent.Scoped, ids []int64) (map[int64]Ref, error) {
	if len(ids) == 0 {
		return map[int64]Ref{}, nil
	}
	q := ws.Segment().QueryWithArchived().Where(segment.IDIn(ids...))
	SelectRef(q)
	found, err := q.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("look up segments: %w", err)
	}
	return lo.SliceToMap(found, func(seg *ent.Segment) (int64, Ref) { return seg.ID, RefOf(seg) }), nil
}

// RefuseArchived is ErrArchived for an archived Segment, which is read-only until it is unarchived:
// the refusal of an update conditioned on its not being archived (segmentsunchecked, Archive).
func RefuseArchived(s *ent.Segment) error {
	if s.ArchivedAt != nil {
		return ErrArchived
	}
	return nil
}

// PreviewInput is an unsaved Condition to preview, nil for every Contact, and the Channel of a
// Broadcast with its already resolved Integration id (0 for none) and its Topic (0 for none). Without
// a Channel only the match is counted.
type PreviewInput struct {
	Condition     *conditiontree.Segment
	Channel       *channels.Channel
	IntegrationID int64
	TopicID       int64
}

// Counts is what a Segment's Condition counts, previewed or stored: the Contacts it matches, the
// ones it leaves out because their engagement is unknown (ADR 0123), and, when a Channel was asked
// for, how many of the matching ones a Broadcast there would take now
// (eligibility.BroadcastAudience).
type Counts struct {
	Count int
	// UnknownEngagement is the Contacts left out because a count of their opens or clicks is
	// unknown: their Destination on its Channel is not tracked now (condition.Module.LeftOut).
	UnknownEngagement int
	Recipients        *int
}

// Preview counts the Contacts in the Workspace that match an unsaved Condition, the ones it leaves
// out for unknown engagement, and the recipients of a Broadcast on the Channel the input names. A
// Condition that does not compile is ErrInvalidCondition.
func (s *Module) Preview(ctx context.Context, ws *ent.Scoped, in PreviewInput) (Counts, error) {
	// One transaction, so the sets the port answers (ADR 0347) live in it, and the counts read one
	// snapshot.
	var res Counts
	err := s.bus.WithinSnapshotTx(ctx, ws, func(ts *ent.Scoped) error {
		var err error
		res, err = s.preview(ctx, ts, in)
		return err
	})
	return res, err
}

// preview is Preview in the transaction of ws.
func (s *Module) preview(ctx context.Context, ws *ent.Scoped, in PreviewInput) (Counts, error) {
	cond := conditiontree.Segment{Group: conditiontree.Empty()}
	if in.Condition != nil {
		cond = *in.Condition
	}
	conditions, err := s.conditions.WithSetsOf(ctx, ws, cond)
	if err != nil {
		return Counts{}, refused(err)
	}
	pred, err := conditions.Compile(ctx, ws, cond)
	if err != nil {
		return Counts{}, refused(err)
	}
	count, err := ws.Contact().Query().Where(pred).Count(ctx)
	if err != nil {
		return Counts{}, err
	}
	res := Counts{Count: count}
	if condition.CanBeUnknown(cond.Group) {
		leftOut, err := conditions.LeftOut(ctx, ws, cond)
		if err != nil {
			return Counts{}, refused(err)
		}
		res.UnknownEngagement, err = ws.Contact().Query().Where(leftOut).Count(ctx)
		if err != nil {
			return Counts{}, err
		}
	}
	if in.Channel == nil {
		return res, nil
	}
	reached, err := eligibility.BroadcastAudience(*in.Channel, in.IntegrationID, in.TopicID)
	if err != nil {
		return Counts{}, err
	}
	recipients, err := ws.Contact().Query().Where(reached, pred).Count(ctx)
	if err != nil {
		return Counts{}, err
	}
	res.Recipients = &recipients
	return res, nil
}

// Count counts the Contacts matching a stored Segment, evaluated live, and the ones it leaves out
// because their engagement is unknown, as Preview does.
func (s *Module) Count(ctx context.Context, ws *ent.Scoped, id int64) (Counts, error) {
	seg, err := ws.Segment().Get(ctx, id)
	if err != nil {
		return Counts{}, db.NotFoundAs(err, ErrNotFound)
	}
	return s.Preview(ctx, ws, PreviewInput{Condition: &seg.Condition})
}

// ContactsInput names a page of Contacts to read by cursor: a stored Segment's, or every Contact of
// the Workspace when SegmentID is nil.
type ContactsInput struct {
	Search    string
	SegmentID *int64
	// After is the id of the last Contact of the page before, 0 for the first page.
	After int64
	// Limit is the most Contacts on the page, the contract's default page size when below 1. It is
	// not held to the contract's maximum: an export reads larger pages.
	Limit int
}

// ContactsListInput names a page of a stored Segment's Contacts by number: those whose name or
// email contains Search, when it is not empty.
type ContactsListInput struct {
	SegmentID int64
	Search    string
	Page      pagination.Params
}

// ContactsList is one page of the Contacts a stored Segment matches by number, ascending by id,
// with the Segment's member count as its total (ADR 0342). Membership is evaluated live, so a
// Contact that joins or leaves while the pages are read can shift a page; Contacts, whose keyset
// does not, is the full and stable read. An unknown Segment is ErrNotFound.
func (s *Module) ContactsList(ctx context.Context, ws *ent.Scoped, in ContactsListInput) (pagination.Page[*ent.Contact], error) {
	var res pagination.Page[*ent.Contact]
	err := s.readingSets(ctx, ws, func(ts *ent.Scoped) error {
		pred, err := s.matchingSets(ctx, ts, &in.SegmentID)
		if err != nil {
			return err
		}
		if in.Search != "" {
			pred = contact.And(append(contacts.Filter{Search: in.Search}.Where(), pred)...)
		}
		q := ts.Contact().Query().Where(pred).Order(ent.Asc(contact.FieldID)).
			WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldName)) })
		res, err = pagination.List(ctx, in.Page, q)
		return err
	})
	return res, err
}

// Contacts returns one page of the Contacts a stored Segment matches, evaluated live, or of every
// Contact without a Segment, ascending by id after the cursor in.After (a keyset cursor, ADR 0138):
// a Contact that becomes a member while the pages are read neither shifts the next page nor is read
// twice, and one whose id the cursor has not passed yet is read when it does. The page's Next is
// the cursor of the page after it, 0 on the last. An unknown Segment is ErrNotFound.
func (s *Module) Contacts(ctx context.Context, ws *ent.Scoped, in ContactsInput) (pagination.IDPage[*ent.Contact], error) {
	var res pagination.IDPage[*ent.Contact]
	err := s.readingSets(ctx, ws, func(ts *ent.Scoped) error {
		pred, err := s.matchingSets(ctx, ts, in.SegmentID)
		if err != nil {
			return err
		}
		if in.Search != "" {
			pred = contact.And(append(contacts.Filter{Search: in.Search}.Where(), pred)...)
		}
		res, err = page(ctx, ts, pred, in.After, in.Limit, true)
		return err
	})
	return res, err
}

// MembersInput names the Contacts Members reads: a stored Segment's, every Contact without one,
// narrowed by Where, a page of PageSize at a time (the contract's default page size when below 1),
// with their Tags when WithTags.
type MembersInput struct {
	SegmentID *int64
	Where     []predicate.Contact
	PageSize  int
	WithTags  bool
}

// CountMembers counts the Contacts Members reads for in, now: an unknown Segment is ErrNotFound and
// a Condition that does not compile ErrInvalidCondition.
func (s *Module) CountMembers(ctx context.Context, ws *ent.Scoped, in MembersInput) (int, error) {
	pred, err := s.matching(ctx, ws, in.SegmentID)
	if err != nil {
		return 0, err
	}
	return ws.Contact().Query().Where(pred).Where(in.Where...).Count(ctx)
}

// Members reads every page of the Contacts that Contacts reads, in ascending id: the Segment is
// read and its Condition compiled once, before the first page, so every page is judged by one
// Condition at one moment. An unknown Segment is ErrNotFound and a Condition that does not compile
// ErrInvalidCondition, both before any page.
func (s *Module) Members(ctx context.Context, ws *ent.Scoped, in MembersInput) (iter.Seq2[[]*ent.Contact, error], error) {
	pred, err := s.matching(ctx, ws, in.SegmentID)
	if err != nil {
		return nil, err
	}
	pred = contact.And(append([]predicate.Contact{pred}, in.Where...)...)
	return func(yield func([]*ent.Contact, error) bool) {
		var after int64
		for {
			p, err := page(ctx, ws, pred, after, in.PageSize, in.WithTags)
			if err != nil {
				yield(nil, err)
				return
			}
			if !yield(p.Items, nil) || p.Next == 0 {
				return
			}
			after = p.Next
		}
	}, nil
}

// matching is the Condition of the stored Segment segmentID, compiled, every Contact for nil.
func (s *Module) matching(ctx context.Context, ws *ent.Scoped, segmentID *int64) (predicate.Contact, error) {
	cond, err := s.conditionOf(ctx, ws, segmentID)
	if err != nil {
		return nil, err
	}
	return s.MatchingCondition(ctx, ws, cond)
}

// matchingSets is matching with the Event and Order tests read from the sets the port answers
// (ADR 0347): ws must be the scope readingSets gives, and the predicate is read through it.
func (s *Module) matchingSets(ctx context.Context, ws *ent.Scoped, segmentID *int64) (predicate.Contact, error) {
	cond, err := s.conditionOf(ctx, ws, segmentID)
	if err != nil {
		return nil, err
	}
	conditions, err := s.conditions.WithSetsOf(ctx, ws, cond)
	if err != nil {
		return nil, refused(err)
	}
	pred, err := conditions.Compile(ctx, ws, cond)
	return pred, refused(err)
}

// readingSets runs fn, which reads Contacts through matchingSets, in one transaction: the temporary
// tables holding the sets live in it, and a count and its page read one snapshot, the store or
// Postgres throughout. ws already in a transaction is read in it.
func (s *Module) readingSets(ctx context.Context, ws *ent.Scoped, fn func(ts *ent.Scoped) error) error {
	if _, ok := ws.Underlying(); ok {
		return fn(ws)
	}
	return s.bus.WithinSnapshotTx(ctx, ws, fn)
}

// conditionOf is the Condition of the stored Segment segmentID, the empty one for nil.
func (s *Module) conditionOf(ctx context.Context, ws *ent.Scoped, segmentID *int64) (conditiontree.Segment, error) {
	if segmentID == nil {
		return conditiontree.Segment{Group: conditiontree.Empty()}, nil
	}
	seg, err := ws.Segment().Get(ctx, *segmentID)
	if err != nil {
		return conditiontree.Segment{}, db.NotFoundAs(err, ErrNotFound)
	}
	return seg.Condition, nil
}

// MatchingCondition compiles a confirmed Condition using the same semantics and clock as Contacts.
func (s *Module) MatchingCondition(ctx context.Context, ws *ent.Scoped, cond conditiontree.Segment) (predicate.Contact, error) {
	pred, err := s.conditions.Compile(ctx, ws, cond)
	return pred, refused(err)
}

// page is the page of the Contacts pred matches after the id after, ascending, of at most limit
// (the contract's default page size when below 1), with their Tags when withTags.
func page(ctx context.Context, ws *ent.Scoped, pred predicate.Contact, after int64, limit int, withTags bool) (pagination.IDPage[*ent.Contact], error) {
	if limit < 1 {
		limit = pagination.DefaultPageSize
	}
	q := ws.Contact().Query().Where(pred, contact.IDGT(after)).Order(ent.Asc(contact.FieldID)).Limit(limit + 1)
	if withTags {
		q.WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldName)) })
	}
	rows, err := q.All(ctx)
	if err != nil {
		return pagination.IDPage[*ent.Contact]{}, err
	}
	return pagination.ByID(rows, limit, func(c *ent.Contact) int64 { return c.ID }), nil
}

type ListFilter struct {
	Archived bool
	Search   string
}

// List returns one page of the Workspace's Segments with their authors, ascending by id: the kept
// ones, or with archived the archived ones: the one list /site and /api both read (ADR 0342).
func (s *Module) List(ctx context.Context, ws *ent.Scoped, p pagination.Params, filter ListFilter) (pagination.Page[*ent.Segment], error) {
	return pagination.List(ctx, p, listQuery(ws, filter).Order(ent.Asc(segment.FieldID)))
}

// listQuery is the Segments filter lets through, with their authors.
func listQuery(ws *ent.Scoped, filter ListFilter) *ent.SegmentQuery {
	q := ws.Segment().Query()
	if filter.Archived {
		q = ws.Segment().QueryArchived()
	}
	if filter.Search != "" {
		q.Where(segment.NameContainsFold(filter.Search))
	}
	return q.WithAuthors(ent.SegmentAuthorsEarliestFirst)
}

// The unique constraint of the Segment's authors (ADR 0106): no client can break it.
var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("Segment"),
		authortable.UnapprovedFault),
	db.Fault("segment_versions_by_workspace_number",
		"a save appends the next number of its Segment under the Workspace's lock, which every save of it holds"),
)

// Archive puts a Segment aside (ADR 0100): it leaves the lists and new work, and Unarchive brings
// it back. Only Live use would refuse it (ADR 0099), and none needs a Segment: a draft Broadcast
// is not Live use (scheduling it is then refused), and a Broadcast past draft holds a pin of a
// Segment version (ADR 0316), not a copy of its Condition. A missing Segment is
// ErrNotFound; archiving an archived one changes nothing. It returns the Segment. The archive
// holds the Workspace's lock (ADR 0099), so a draft being scheduled meanwhile either took its pin
// first or finds the Segment archived.
func (s *Module) Archive(ctx context.Context, ws *ent.Scoped, id int64) (*ent.Segment, error) {
	err := s.bus.WithinWorkspaceLockTx(ctx, ws, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		seg, err := wl.Segment().Get(ctx, id)
		if err != nil {
			return db.NotFoundAs(err, ErrNotFound)
		}
		if seg.ArchivedAt != nil {
			return nil
		}
		return wl.Segment().Archive(ctx, id, s.now())
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, ws, id)
}

// Unarchive brings an archived Segment back to the lists and returns it. Unarchiving one that is not
// archived changes nothing; a missing Segment is ErrNotFound.
func (s *Module) Unarchive(ctx context.Context, ws *ent.Scoped, id int64) (*ent.Segment, error) {
	err := ws.Segment().Unarchive(ctx, id)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return s.Get(ctx, ws, id)
}
