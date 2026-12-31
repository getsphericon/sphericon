// Package contactsources keeps the first and the last Source of every Contact (GLOSSARY: Source, ADR
// 0425). They are never moved on from one Event to the next: each time they may have changed, both are
// found again from the Contact's Events (Find), so the order the Events, an Identify and the jobs come
// in changes nothing. What a visit or a lead is a Source of is the rule of visitsource.
//
// What may change them, and asks for them to be found again: a visit or a lead of the Contact
// (FromEvents, a consumer of the bus), an Identify that brings a Visitor's earlier Events, a Merge
// that brings another Contact's (MergeIn), a refusal of tracking that deletes the clicks a visit was tied to a message by, an Erasure that takes a former
// address of the Contact from its Events (AnewIn), and a change of the hosts the Workspace leaves out
// (LaterForAllIn). A click on a message asks for nothing: it is committed before the
// person is sent on, so the visit it opens is recorded, and its Sources found, after it.
package contactsources

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/contactsource"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourceposition"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Module finds and keeps the Sources of the Contacts.
type Module struct {
	bus   *events.Bus
	locks *contactlock.Module
	now   func() time.Time
}

// New builds the module; now is the clock a FindAll is timed by.
func New(bus *events.Bus, locks *contactlock.Module, now func() time.Time) *Module {
	return &Module{bus: bus, locks: locks, now: now}
}

// The unique constraint of the table (ADR 0106): one row per Contact and position.
var _ = db.Declare(
	db.Fault("contact_sources_contact_position", "Find alone writes a Contact's rows, under a lock of the Contact's Sources, and deletes them before it writes others"),
)

// FindArgs is the job that finds the Sources of some Contacts again. It is not unique: an Event
// recorded while one runs may be one it did not see.
type FindArgs struct {
	jobkind.Workspace

	ContactIDs []int64 `json:"contactIds"`
}

func (FindArgs) Kind() string { return "contact_sources_find" }

// InsertOpts puts the job with the consumers of the Events.
func (FindArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: events.QueueEvents} }

// QueueAll isolates the jobs over all the Contacts of a Workspace, which read the whole history, from
// the jobs of the Events of the moment.
const QueueAll = "contact_sources_all"

// FindAllArgs is the job that finds the Sources of all the Contacts of the Workspace again after a change
// of the hosts it leaves out. A try goes on after the Contact After and queues the next one. The change
// queues it in its transaction. An erase of the Workspace deletes it, as every job of a Workspace.
type FindAllArgs struct {
	jobkind.Workspace

	// LeftOut are the hosts of the change (LeftOut). Once the Workspace leaves out others, a later change
	// has queued a job of its own, and this one ends.
	LeftOut []string `json:"leftOut"`
	After   int64    `json:"after"`
}

func (FindAllArgs) Kind() string { return "contact_sources_find_all" }

func (FindAllArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{Queue: QueueAll} }

// sourceActions are the actions of the Events a Source is read from.
var sourceActions = []string{systemevent.VisitStarted, visitsource.ActionLead}

// Tells reports whether the published Event may change its Contact's Sources, loaded history included.
func Tells(p events.Published) bool {
	return p.EventRowID != 0 && p.Projection.ContactID != 0 && lo.Contains(sourceActions, p.Projection.Action)
}

// FromEvents is the one job for the published events of one Workspace, each of which Tells wants.
func FromEvents(ps []events.Published) (river.JobArgs, error) {
	return FindArgs{
		WorkspaceID: ps[0].Envelope.WorkspaceID,
		ContactIDs:  lo.Uniq(lo.Map(ps, func(p events.Published, _ int) int64 { return p.Projection.ContactID })),
	}, nil
}

// LaterIn queues, in the transaction ts is bound to, the job that finds the Sources of the Contacts
// again. An id of 0 is no Contact.
func (m *Module) LaterIn(ctx context.Context, ts *ent.Scoped, contactIDs ...int64) error {
	ids := lo.Uniq(lo.Compact(contactIDs))
	if len(ids) == 0 {
		return nil
	}
	if err := m.bus.EnqueueIn(ctx, ts, FindArgs{WorkspaceID: ts.WorkspaceID(), ContactIDs: ids}, nil); err != nil {
		return fmt.Errorf("queue the job of the Contacts' Sources: %w", err)
	}
	return nil
}

// AnewIn is LaterIn for the Contacts whose Events the transaction ts is bound to takes a value from: what
// was found of them may repeat the value, so it goes at once. A Find of one of them ends before, or waits
// for the transaction and reads the Events it leaves.
func (m *Module) AnewIn(ctx context.Context, ts *ent.Scoped, contactIDs ...int64) error {
	ids := slices.Sorted(slices.Values(contactIDs))
	for _, id := range ids {
		if err := m.lock(ctx, ts, id); err != nil {
			return err
		}
	}
	if _, err := ts.ContactSource().Delete().Where(contactsource.ContactIDIn(ids...)).Exec(ctx); err != nil {
		return fmt.Errorf("delete the Sources to find anew: %w", err)
	}
	return m.LaterIn(ctx, ts, ids...)
}

// MergeIn is LaterIn for the Contact to, which a Merge has given the Events of from (ADR 0128). The rows of
// from go with it. It takes no lock of the Sources: the Merge holds both Contacts, and a Find that holds
// that lock may be waiting for one of them. Such a Find writes what it read before the Merge, and the job
// queued here writes after it.
func (m *Module) MergeIn(ctx context.Context, ts *ent.Scoped, _, to int64) error {
	return m.LaterIn(ctx, ts, to)
}

// lock makes the writers of the Contact's Sources take turns until the transaction ts is bound to ends.
func (m *Module) lock(ctx context.Context, ts *ent.Scoped, contactID int64) error {
	return m.bus.LockIn(ctx, ts, postgres.WorkspaceKey("contact-sources", contactID))
}

// LeftOut are the hosts of the Workspace's own that are never a Source, beside the built-in ones: its
// sites, which its Link identity tokens go to, and those it lists as excluded referrers. They are in
// order and each is there once, so two lists that leave out the same hosts are equal.
func LeftOut(ws *ent.Workspace) []string {
	return slices.Compact(slices.Sorted(slices.Values(slices.Concat(ws.LinkIdentityHosts, ws.ExcludedReferrers))))
}

// LaterForAllIn is LaterIn for every Contact of the Workspace, after the change that made ws.
func (m *Module) LaterForAllIn(ctx context.Context, ts *ent.Scoped, ws *ent.Workspace) error {
	return m.goOnIn(ctx, ts, FindAllArgs{WorkspaceID: ts.WorkspaceID(), LeftOut: LeftOut(ws)})
}

func (m *Module) goOnIn(ctx context.Context, ts *ent.Scoped, args FindAllArgs) error {
	if err := m.bus.EnqueueIn(ctx, ts, args, nil); err != nil {
		return fmt.Errorf("queue the job of all the Contacts' Sources: %w", err)
	}
	return nil
}

const (
	// contactsPage is how many Contacts are read at once.
	contactsPage = 200
	// contactTimeout is how long one Contact of a FindAll may take before it is left to its own job.
	contactTimeout = time.Minute
)

// FindAll finds the Sources of the Contacts after args.After, one after the other, until none is left or
// the time until is past, when it queues the job that goes on after the last one it did. So every try
// that ends moves on by a Contact at least.
func (m *Module) FindAll(ctx context.Context, s *ent.Scoped, args FindAllArgs, until time.Time) error {
	for {
		ws, err := s.Workspace(ctx)
		if err != nil {
			return fmt.Errorf("read the hosts the Workspace leaves out: %w", err)
		}
		if !slices.Equal(LeftOut(ws), args.LeftOut) {
			return nil
		}
		ids, err := s.Contact().Query().Where(contact.IDGT(args.After)).
			Order(ent.Asc(contact.FieldID)).Limit(contactsPage).IDs(ctx)
		if err != nil {
			return fmt.Errorf("read a page of Contacts: %w", err)
		}
		// Most Contacts of an imported list have never been on the site.
		var seen []int64
		if err := s.Event().Query().Where(event.ContactIDIn(ids...), event.ActionIn(sourceActions...)).
			Unique(true).Select(event.FieldContactID).Scan(ctx, &seen); err != nil {
			return fmt.Errorf("find the Contacts with a visit: %w", err)
		}
		slices.Sort(seen)
		for _, id := range seen {
			if err := m.findOrLeave(ctx, s, id); err != nil {
				return err
			}
			args.After = id
			if !m.now().Before(until) {
				return m.goOn(ctx, s, args)
			}
		}
		if len(ids) < contactsPage {
			return nil
		}
		args.After = ids[len(ids)-1]
		if !m.now().Before(until) {
			return m.goOn(ctx, s, args)
		}
	}
}

func (m *Module) goOn(ctx context.Context, s *ent.Scoped, args FindAllArgs) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error { return m.goOnIn(ctx, ts, args) })
}

// findOrLeave is Find for one of many Contacts: a failure is logged and leaves the Contact to a job of its
// own, which river tries again, so that it stops none of the others.
func (m *Module) findOrLeave(ctx context.Context, s *ent.Scoped, contactID int64) error {
	bounded, cancel := context.WithTimeout(ctx, contactTimeout)
	defer cancel()
	err := m.Find(bounded, s, contactID)
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		_, err = jobrun.Interrupted(ctx, err)
		return err
	}
	slog.WarnContext(ctx, "contact sources: a contact is left to a job of its own", "workspace_id", s.WorkspaceID(), "contact_id", contactID, "error", err)
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error { return m.LaterIn(ctx, ts, contactID) })
}

// FindEach finds the Sources of each of the Contacts again, one transaction for each. One that fails
// stops none of the others, and the failures are returned together.
func (m *Module) FindEach(ctx context.Context, s *ent.Scoped, contactIDs []int64) error {
	return errors.Join(lo.Map(contactIDs, func(id int64, _ int) error { return m.Find(ctx, s, id) })...)
}

// Find reads the Contact's Events and keeps the Sources they say, and none when they say none. Two of
// them for one Contact run one after the other, so the later one, which sees more Events, writes last.
// Neither the Contact nor its Events are locked while they are read: only the Contact's row is held,
// shared, once there is something to write. A Contact that is gone is nothing to write.
func (m *Module) Find(ctx context.Context, s *ent.Scoped, contactID int64) error {
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		if err := m.lock(ctx, ts, contactID); err != nil {
			return err
		}
		ws, err := ts.Workspace(ctx)
		if err != nil {
			return err
		}
		h := history{scope: ts, contactID: contactID, excluded: LeftOut(ws)}
		found, err := h.sources(ctx)
		if err != nil {
			return err
		}
		return m.keep(ctx, ts, contactID, found)
	})
	if err != nil {
		return fmt.Errorf("find the Sources of the Contact %d: %w", contactID, err)
	}
	return nil
}

// FindBeforeReading is Find for Conditions about to be judged for the Contact once, as a Rule's and a
// step's of an Automation are: the job of the Event that asks for the evaluation and the job that finds
// the Sources run in no order, so the Sources may still be those from before the Event (ADR 0425). A
// Condition that reads none costs nothing. It runs outside a transaction of the caller's, as Find locks.
func (m *Module) FindBeforeReading(ctx context.Context, s *ent.Scoped, contactID int64, conditions ...conditiontree.Group) error {
	if !slices.ContainsFunc(conditions, condition.ReadsSources) {
		return nil
	}
	return m.Find(ctx, s, contactID)
}

// keep makes found the Contact's Sources. It writes nothing when they are already.
func (m *Module) keep(ctx context.Context, ts *ent.Scoped, contactID int64, found map[sourceposition.Position]moment) error {
	rows, err := ts.ContactSource().Query().Where(contactsource.ContactID(contactID)).All(ctx)
	if err != nil {
		return err
	}
	kept := lo.SliceToMap(rows, func(r *ent.ContactSource) (sourceposition.Position, moment) { return r.Position, keptMoment(r) })
	if len(kept) == len(found) && lo.EveryBy(sourceposition.Positions.Members(), func(p sourceposition.Position) bool { return kept[p].equal(found[p]) }) {
		return nil
	}
	if id, err := m.locks.Referenced(ctx, ts, contactID); err != nil || id == 0 {
		return err
	}
	if _, err := ts.ContactSource().Delete().Where(contactsource.ContactID(contactID)).Exec(ctx); err != nil {
		return err
	}
	return ts.ContactSource().CreateBulk(lo.MapToSlice(found, func(p sourceposition.Position, at moment) *ent.ContactSourceScopedCreate {
		return ts.ContactSource().Create().
			SetContactID(contactID).
			SetPosition(p).
			SetKind(at.Kind).
			SetOccurredAt(at.at).
			SetCampaignID(at.CampaignID).
			SetCampaignName(at.CampaignName).
			SetUtmSource(at.UTMSource).
			SetUtmMedium(at.UTMMedium).
			SetUtmTerm(at.UTMTerm).
			SetUtmContent(at.UTMContent).
			SetReferrer(at.Referrer).
			SetNillableBroadcastID(lo.EmptyableToPtr(at.BroadcastID)).
			SetNillableAutomationID(lo.EmptyableToPtr(at.AutomationID))
	})...).Exec(ctx)
}

// moment is a Source and when it brought the person.
type moment struct {
	visitsource.Source

	at time.Time
}

func (m moment) equal(o moment) bool { return m.Source == o.Source && m.at.Equal(o.at) }

func keptMoment(r *ent.ContactSource) moment {
	return moment{
		at: r.OccurredAt, Kind: r.Kind, CampaignID: r.CampaignID, CampaignName: r.CampaignName, UTMSource: r.UtmSource, UTMMedium: r.UtmMedium,
		UTMTerm: r.UtmTerm, UTMContent: r.UtmContent, Referrer: r.Referrer,
		BroadcastID: lo.FromPtr(r.BroadcastID), AutomationID: lo.FromPtr(r.AutomationID),
	}
}

// First is the Contact's first Source, nil when it is unknown. c must be read with its Sources
// (WithSources).
func First(c *ent.Contact) *ent.ContactSource { return at(c, sourceposition.First) }

// Last is First for the last Source.
func Last(c *ent.Contact) *ent.ContactSource { return at(c, sourceposition.Last) }

func at(c *ent.Contact, p sourceposition.Position) *ent.ContactSource {
	sources, err := c.Edges.SourcesOrErr()
	if err != nil {
		// Read as none, a Contact somebody forgot to read them with would be shown as unknown.
		panic(fmt.Errorf("the Sources of the Contact %d: %w", c.ID, err))
	}
	source, _ := lo.Find(sources, func(r *ent.ContactSource) bool { return r.Position == p })
	return source
}

// history is the visits and the leads of one Contact.
type history struct {
	scope     *ent.Scoped
	contactID int64
	excluded  []string
}

// sources are the first and the last Source, neither when no Event says one. The first is the
// earliest. The last is read from the newest back to the first that is not direct, so however long
// the history is, a Contact who came by an ad or a link lately is a page to read.
func (h history) sources(ctx context.Context) (map[sourceposition.Position]moment, error) {
	found := map[sourceposition.Position]moment{}
	err := h.walk(ctx, oldestFirst, func(at moment) bool {
		found[sourceposition.First] = at
		return false
	})
	if err != nil || len(found) == 0 {
		return found, err
	}
	err = h.walk(ctx, newestFirst, func(at moment) bool {
		if _, seen := found[sourceposition.Last]; !seen || at.Kind != sourcekind.Direct {
			found[sourceposition.Last] = at
		}
		return at.Kind == sourcekind.Direct
	})
	return found, err
}

type direction bool

const (
	oldestFirst direction = false
	newestFirst direction = true
)

// eventsPage is how many Events a walk reads at a time.
const eventsPage = 200

// walk hands take the Sources of the history in the direction d until it wants no more. An Event that
// is no Source is passed over.
func (h history) walk(ctx context.Context, d direction, take func(moment) bool) error {
	var last *ent.Event
	for {
		page, err := h.page(ctx, d, last)
		if err != nil {
			return err
		}
		clicks, err := h.clicksBefore(ctx, page)
		if err != nil {
			return err
		}
		for _, ev := range page {
			at, ok, err := h.momentOf(ctx, ev, clicks)
			if err != nil {
				return err
			}
			if ok && !take(at) {
				return nil
			}
		}
		if len(page) < eventsPage {
			return nil
		}
		last = page[len(page)-1]
	}
}

// page is the Events after last in the direction d. Two Events of one moment are in the order of
// their ids, so the walk both ways agrees on which of them is earlier.
func (h history) page(ctx context.Context, d direction, last *ent.Event) ([]*ent.Event, error) {
	q := h.scope.Event().Query().Where(event.ContactID(h.contactID), event.ActionIn(sourceActions...)).Limit(eventsPage)
	if d == newestFirst {
		q.Order(ent.Desc(event.FieldOccurredAt, event.FieldID))
	} else {
		q.Order(ent.Asc(event.FieldOccurredAt, event.FieldID))
	}
	switch {
	case last == nil:
	case d == newestFirst:
		q.Where(before(last))
	default:
		q.Where(event.Or(event.OccurredAtGT(last.OccurredAt), event.And(event.OccurredAt(last.OccurredAt), event.IDGT(last.ID))))
	}
	rows, err := q.Select(event.FieldID, event.FieldAction, event.FieldOccurredAt, event.FieldProperties).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the visits: %w", err)
	}
	return rows, nil
}

// before is an Event earlier in the history than ev.
func before(ev *ent.Event) predicate.Event {
	return event.Or(event.OccurredAtLT(ev.OccurredAt), event.And(event.OccurredAt(ev.OccurredAt), event.IDLT(ev.ID)))
}

// clicksBefore are the clicks of a person (events.HumanOnly) on messages of the Contact that one of the visits of page may be of.
func (h history) clicksBefore(ctx context.Context, page []*ent.Event) ([]visitsource.Click, error) {
	if len(page) == 0 {
		return nil, nil
	}
	from, to := page[0].OccurredAt, page[len(page)-1].OccurredAt
	if to.Before(from) {
		from, to = to, from
	}
	rows, err := h.scope.Event().Query().Where(
		event.ContactID(h.contactID), event.Action(systemevent.MessageClicked), events.HumanOnly(),
		event.OccurredAtGTE(from.Add(-visitsource.ClickWindow)), event.OccurredAtLTE(to),
		event.Or(event.BroadcastIDNotNil(), event.AutomationIDNotNil()),
	).Select(event.FieldID, event.FieldOccurredAt, event.FieldURL, event.FieldBroadcastID, event.FieldAutomationID).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the clicks before the visits: %w", err)
	}
	return lo.Map(rows, func(r *ent.Event, _ int) visitsource.Click {
		return visitsource.Click{ID: r.ID, At: r.OccurredAt, URL: lo.FromPtr(r.URL), BroadcastID: lo.FromPtr(r.BroadcastID), AutomationID: lo.FromPtr(r.AutomationID)}
	}), nil
}

// momentOf is the Source ev says; false when it says none.
func (h history) momentOf(ctx context.Context, ev *ent.Event, clicks []visitsource.Click) (moment, bool, error) {
	if ev.Action == visitsource.ActionLead {
		source, ok := visitsource.OfLead(ev.Properties)
		return moment{Source: source, at: ev.OccurredAt}, ok, nil
	}
	entry := visitstart.Kept(ev.Properties)
	click := visitsource.MessageBefore(entry, ev.OccurredAt, clicks)
	if click != nil {
		// A click opens one page: the visit after that one came another way.
		used, err := h.scope.Event().Query().Where(
			event.ContactID(h.contactID), event.Action(systemevent.VisitStarted),
			event.OccurredAtGTE(click.At), before(ev),
		).Exist(ctx)
		if err != nil {
			return moment{}, false, fmt.Errorf("look for a visit between a click and a visit: %w", err)
		}
		if used {
			click = nil
		}
	}
	source, ok := visitsource.OfVisit(entry, click, h.excluded)
	return moment{Source: source, at: ev.OccurredAt}, ok, nil
}
