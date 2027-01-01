// Package segments is the Segment domain module: named Conditions on Contacts, with the rows they
// select and the live work that uses them.
package segments

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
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
	// ErrUnknownReference: an event test's filter names a Broadcast, an Automation or an On-site form
	// the Workspace does not have (ADR 0153). It is reported at the test that names it.
	ErrUnknownReference = validation.InvalidReference("segments: unknown reference", i18n.ErrorsSegmentReferenceUnknown).Coded(validation.CodeInvalidReference)
)

// Refuse is the refusal r of a Segment's Condition in this module's words, reported at the test it is
// about: the use cases that save and preview a Segment check it with conditioncheck, a module above
// this one.
func Refuse(r *condition.RefusalError) error {
	return r.In(condition.Words{Invalid: ErrInvalidCondition, UnknownReference: ErrUnknownReference}, fieldname.Condition)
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
// The conditions module compiles a rule, and reads the Event and Order tests of a Preview, a Count and
// the pages of a Segment's Contacts (Contacts, ContactsList) from the sets it was made to read
// (condition.NewReadingSets, ADR 0347).
func New(bus *events.Bus, conditions *condition.Module, now func() time.Time) *Module {
	return &Module{bus: bus, now: now, conditions: conditions}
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
// field catalogue, and against the bound on its size. A condition with no tests is valid. A save
// (segmentsunchecked) runs it under the Workspace's lock.
func (s *Module) Validate(ctx context.Context, ws *scoped.Scoped, cond conditiontree.Segment) error {
	r, err := s.conditions.CheckSegment(ctx, ws, cond)
	if err != nil {
		return err
	}
	if r != nil {
		return Refuse(r)
	}
	return nil
}

// refused is ErrInvalidCondition for a Condition that does not compile (condition.ErrInvalid), with
// its refusal; a failure to read stays what it is.
func refused(err error) error {
	if r, ok := errors.AsType[*condition.RefusalError](err); ok {
		return Refuse(r)
	}
	return err
}

// Get returns one Segment, archived or not, with its authors (ADR 0132). An unknown id is
// ErrNotFound.
func (s *Module) Get(ctx context.Context, ws *scoped.Scoped, id int64) (*ent.Segment, error) {
	seg, err := ws.Segment().QueryWithArchived().Where(segment.ID(id)).WithAuthors(ent.SegmentAuthorsEarliestFirst).Only(ctx)
	return seg, db.NotFoundAs(err, ErrNotFound)
}

// ByIDs returns the Workspace's Segments of the ids as the uses name them, archived or not, keyed by
// id, in one read: an id the Workspace has no Segment of is not a key.
func (s *Module) ByIDs(ctx context.Context, ws *scoped.Scoped, ids []int64) (map[int64]Ref, error) {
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
// a Channel only the match is counted. Sample is how many of the matching Contacts to read, 0 for
// none.
type PreviewInput struct {
	Condition     *conditiontree.Segment
	Channel       *channels.Channel
	IntegrationID int64
	TopicID       int64
	Sample        int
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
	// Contacts is the first of the matching ones, ascending by id, as many as the preview's Sample.
	Contacts []*ent.Contact
}

// Preview counts the Contacts in the Workspace that match an unsaved Condition, the ones it leaves
// out for unknown engagement, and the recipients of a Broadcast on the Channel the input names. A
// Condition that does not compile is ErrInvalidCondition.
func (s *Module) Preview(ctx context.Context, ws *scoped.Scoped, in PreviewInput) (Counts, error) {
	// One transaction, so the sets the port answers (ADR 0347) live in it, and the counts read one
	// snapshot.
	var res Counts
	err := s.readingSets(ctx, ws, func(ts *scoped.Scoped) error {
		var err error
		res, err = s.preview(ctx, ts, in)
		return err
	})
	return res, err
}

// preview is Preview in the transaction of ws.
func (s *Module) preview(ctx context.Context, ws *scoped.Scoped, in PreviewInput) (Counts, error) {
	cond := conditiontree.Segment{Group: conditiontree.Empty()}
	if in.Condition != nil {
		cond = *in.Condition
	}
	conditions, err := s.setsOf(ctx, ws, cond)
	if err != nil {
		return Counts{}, err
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
	if in.Sample > 0 {
		res.Contacts, err = ws.Contact().Query().Where(pred).Order(ent.Asc(contact.FieldID)).Limit(in.Sample).
			WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldName)) }).WithSources().All(ctx)
		if err != nil {
			return Counts{}, err
		}
	}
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
	reached, err := eligibility.BroadcastAudience(*in.Channel, in.IntegrationID, in.TopicID, false)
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
func (s *Module) Count(ctx context.Context, ws *scoped.Scoped, id int64) (Counts, error) {
	seg, err := ws.Segment().Get(ctx, id)
	if err != nil {
		return Counts{}, db.NotFoundAs(err, ErrNotFound)
	}
	return s.Preview(ctx, ws, PreviewInput{Condition: &seg.Condition})
}

// ContactsListInput names a page of a stored Segment's Contacts by number, every Contact without one,
// narrowed by Filter.
type ContactsListInput struct {
	SegmentID *int64
	Filter    contacts.Filter
	Page      pagination.Params
}

// ContactsList is one page of the Contacts in names by number, ascending by id, with their count as
// its total (ADR 0342). Membership is evaluated live, so a
// Contact that joins or leaves while the pages are read can shift a page; Members, whose keyset
// does not, is the full and stable read. An unknown Segment is ErrNotFound.
func (s *Module) ContactsList(ctx context.Context, ws *scoped.Scoped, in ContactsListInput) (pagination.Page[*ent.Contact], error) {
	var res pagination.Page[*ent.Contact]
	err := s.readingSets(ctx, ws, func(ts *scoped.Scoped) error {
		pred, err := s.matchingSets(ctx, ts, in.SegmentID)
		if err != nil {
			return err
		}
		res, err = pagination.List(ctx, in.Page, in.Filter.Query(ts).Where(pred))
		return err
	})
	return res, err
}

// MembersInput names the Contacts Members reads: a stored Segment's, every Contact without one,
// narrowed by Where, a page of PageSize at a time (the contract's default page size when below 1),
// with their Tags when WithTags.
type MembersInput struct {
	SegmentID *int64
	// Version reads the Condition of that version of the Segment, archived or not, instead of the
	// stored one: what a use that pinned it reads (ADR 0316). It needs SegmentID.
	Version  *int64
	Where    []predicate.Contact
	PageSize int
	WithTags bool
	// WithSources loads their first and last Sources (ADR 0425).
	WithSources bool
}

// CountMembers counts the Contacts Members reads for in, now: an unknown Segment is ErrNotFound and
// a Condition that does not compile ErrInvalidCondition.
func (s *Module) CountMembers(ctx context.Context, ws *scoped.Scoped, in MembersInput) (int, error) {
	pred, err := s.membersMatching(ctx, ws, in)
	if err != nil {
		return 0, err
	}
	return ws.Contact().Query().Where(pred).Where(in.Where...).Count(ctx)
}

// Members reads every page of the Contacts a stored Segment matches, evaluated live, or of every
// Contact without a Segment, narrowed by in.Where, ascending by id after a keyset cursor (ADR 0138): a
// Contact that becomes a member while the pages are read neither shifts the next page nor is read
// twice. The Segment is read and its Condition compiled once, before the first page, so every page
// is judged by one Condition at one moment. It is the full and stable read, which the export and
// the sends use. An unknown Segment is ErrNotFound and a Condition that does not compile
// ErrInvalidCondition, both before any page.
func (s *Module) Members(ctx context.Context, ws *scoped.Scoped, in MembersInput) (iter.Seq2[[]*ent.Contact, error], error) {
	pred, err := s.membersMatching(ctx, ws, in)
	if err != nil {
		return nil, err
	}
	pred = contact.And(append([]predicate.Contact{pred}, in.Where...)...)
	return func(yield func([]*ent.Contact, error) bool) {
		var after int64
		for {
			p, err := page(ctx, ws, pred, after, in)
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

// membersMatching is the Condition Members reads for in, compiled.
func (s *Module) membersMatching(ctx context.Context, ws *scoped.Scoped, in MembersInput) (predicate.Contact, error) {
	if in.Version == nil || in.SegmentID == nil {
		return s.matching(ctx, ws, in.SegmentID)
	}
	cond, err := NewVersions().ConditionOf(ctx, ws, *in.SegmentID, in.Version)
	if err != nil {
		return nil, err
	}
	return s.MatchingCondition(ctx, ws, cond)
}

// matching is the Condition of the stored Segment segmentID, compiled, every Contact for nil.
func (s *Module) matching(ctx context.Context, ws *scoped.Scoped, segmentID *int64) (predicate.Contact, error) {
	cond, err := s.conditionOf(ctx, ws, segmentID)
	if err != nil {
		return nil, err
	}
	return s.MatchingCondition(ctx, ws, cond)
}

// matchingSets is matching with the Event and Order tests read from the sets the port answers
// (ADR 0347): ws must be the scope readingSets gives, and the predicate is read through it.
func (s *Module) matchingSets(ctx context.Context, ws *scoped.Scoped, segmentID *int64) (predicate.Contact, error) {
	cond, err := s.conditionOf(ctx, ws, segmentID)
	if err != nil {
		return nil, err
	}
	conditions, err := s.setsOf(ctx, ws, cond)
	if err != nil {
		return nil, err
	}
	pred, err := conditions.Compile(ctx, ws, cond)
	return pred, refused(err)
}

// setsOf is the conditions module that reads the Event and Order tests of cond from the sets the port
// answers, copied into the transaction ws runs in.
func (s *Module) setsOf(ctx context.Context, ws *scoped.Scoped, cond conditiontree.Segment) (*condition.Module, error) {
	conditions, err := s.conditions.WithSetsOf(ctx, ws, cond)
	if err != nil {
		return nil, refused(err)
	}
	return conditions, nil
}

// readingSets runs fn, which reads Contacts through matchingSets, in one transaction: the temporary
// tables holding the sets live in it, and a count and its page read one snapshot, the store or
// Postgres throughout. ws already in a transaction is read in it.
func (s *Module) readingSets(ctx context.Context, ws *scoped.Scoped, fn func(ts *scoped.Scoped) error) error {
	if _, ok := ws.Underlying(); ok {
		return fn(ws)
	}
	return s.bus.WithinSnapshotTx(ctx, ws, fn)
}

// conditionOf is the Condition of the stored Segment segmentID, the empty one for nil.
func (s *Module) conditionOf(ctx context.Context, ws *scoped.Scoped, segmentID *int64) (conditiontree.Segment, error) {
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
func (s *Module) MatchingCondition(ctx context.Context, ws *scoped.Scoped, cond conditiontree.Segment) (predicate.Contact, error) {
	pred, err := s.conditions.Compile(ctx, ws, cond)
	return pred, refused(err)
}

// OfContact returns the kept Segments the Contact is a member of now, by name: every Condition is read
// in one statement (Memberships). A Segment whose Condition does not compile has no members and is
// left out. The caller has read the Contact.
func (s *Module) OfContact(ctx context.Context, ws *scoped.Scoped, contactID int64) ([]*ent.Segment, error) {
	kept, err := ws.Segment().Query().Order(ent.Asc(segment.FieldName), ent.Asc(segment.FieldID)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the segments: %w", err)
	}
	memberships, err := s.Memberships(ctx, ws, contactID, lo.Map(kept, func(seg *ent.Segment, _ int) conditiontree.Segment { return seg.Condition }))
	if err != nil {
		return nil, err
	}
	return lo.Filter(kept, func(_ *ent.Segment, i int) bool { return memberships[i].Member && !memberships[i].Invalid }), nil
}

// Membership is whether one Contact is a member by one Condition (Memberships). Invalid is a Condition
// that does not compile, which has no members to speak of.
type Membership struct{ Member, Invalid bool }

// Memberships reads whether the Contact is a member by each of conds, in their order, as
// MatchingCondition finds its members, in one statement whatever their number.
func (s *Module) Memberships(ctx context.Context, ws *scoped.Scoped, contactID int64, conds []conditiontree.Segment) ([]Membership, error) {
	held, err := s.conditions.SegmentsHold(ctx, ws, contactID, conds)
	if err != nil {
		return nil, err
	}
	return lo.Map(held, func(h condition.SegmentHeld, _ int) Membership {
		return Membership{Member: h.Held, Invalid: h.Err != nil}
	}), nil
}

// page is the page of the Contacts pred matches after the id after, ascending, of the size and with
// what in asks for.
func page(ctx context.Context, ws *scoped.Scoped, pred predicate.Contact, after int64, in MembersInput) (pagination.IDPage[*ent.Contact], error) {
	limit := in.PageSize
	if limit < 1 {
		limit = pagination.DefaultPageSize
	}
	q := ws.Contact().Query().Where(pred, contact.IDGT(after)).Order(ent.Asc(contact.FieldID)).Limit(limit + 1)
	if in.WithTags {
		q.WithTags(func(q *ent.TagQuery) { q.Order(ent.Asc(tag.FieldName)) })
	}
	if in.WithSources {
		q.WithSources()
	}
	rows, err := q.All(ctx)
	if err != nil {
		return pagination.IDPage[*ent.Contact]{}, err
	}
	return pagination.ByID(rows, limit, func(c *ent.Contact) int64 { return c.ID }), nil
}

// Sort is what the Segment list is ordered by.
type Sort string

const (
	// SortUpdatedAt orders by the last change.
	SortUpdatedAt Sort = "updatedAt"
	// SortName orders by name.
	SortName Sort = "name"
)

// ListFilter narrows and orders the Segment list; the zero value is every kept Segment, ascending by
// id (ADR 0342).
type ListFilter struct {
	Archived bool
	Search   string
	// Sort is what the list is ordered by; empty is the id, the catalogue's order.
	Sort Sort
	// Direction of the order; empty is ascending by id, the newest first by a time, A to Z by name.
	Direction pagination.Direction
}

// terms is the ORDER BY of the filter. The id breaks every tie in the same direction, so a page is
// stable.
func (f ListFilter) terms() []segment.OrderOption {
	dir := f.Direction
	if dir == "" {
		dir = pagination.Asc
		if f.Sort == SortUpdatedAt {
			dir = pagination.Desc
		}
	}
	term := sql.OrderAsc()
	if dir == pagination.Desc {
		term = sql.OrderDesc()
	}
	switch f.Sort {
	case SortName:
		return []segment.OrderOption{segment.ByName(term), segment.ByID(term)}
	case SortUpdatedAt:
		return []segment.OrderOption{segment.ByUpdatedAt(term), segment.ByID(term)}
	}
	return []segment.OrderOption{segment.ByID(term)}
}

// List returns one page of the Workspace's Segments with their authors, in the filter's order: the
// kept ones, or with archived the archived ones: the one list /ui and /api both read (ADR 0342).
func (s *Module) List(ctx context.Context, ws *scoped.Scoped, p pagination.Params, filter ListFilter) (pagination.Page[*ent.Segment], error) {
	return pagination.List(ctx, p, listQuery(ws, filter).Order(filter.terms()...))
}

// listQuery is the Segments filter lets through, with their authors.
func listQuery(ws *scoped.Scoped, filter ListFilter) *ent.SegmentQuery {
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
func (s *Module) Archive(ctx context.Context, ws *scoped.Scoped, id int64) (*ent.Segment, error) {
	err := s.bus.WithinWorkspaceLockTx(ctx, ws, func(wl *scoped.WorkspaceLocked) error {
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
func (s *Module) Unarchive(ctx context.Context, ws *scoped.Scoped, id int64) (*ent.Segment, error) {
	err := ws.Segment().Unarchive(ctx, id)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	return s.Get(ctx, ws, id)
}
