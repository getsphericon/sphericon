package broadcasts

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatestanding"
)

// View is a Broadcast as the author's screens show it, built once below their contracts (ADR 0111):
// the row and its delivery figures, which are derived from its recipients and their Outbound
// messages rather than stored on it (Stats). The read of one Broadcast on its Channel (GetOn,
// CreateRead, UpdateOn) adds its Progress while it is sending (ADR 0023), the lint warnings of a
// draft's email content (ADR 0040), advice for the author that never blocks a save, the machine
// opens (ADR 0189), what the Broadcast earned (Earned: its revenue and its Revenue per recipient,
// ADR 0191) and the split of its messages by Mailbox provider (ADR 0185), which no list reads. The
// view Schedule returns adds the Recipients the Broadcast would take at that moment (ADR 0149), and
// the one Cancel returns the Recipients it left unsent (ADR 0150).
type View struct {
	MachineOpens MachineOpens
	// MailboxProviders is the split of the messages by Mailbox provider (Report.MailboxProviders),
	// which Get alone reads.
	MailboxProviders []mailboxproviders.Figures
	Earned           Earned
	// Variants are the figures of each Variant of a Split test (ADR 0152), which its own reads show.
	Variants []VariantFigures
	// Results is the figure of every Result of the list over the Broadcast's messages (ADR 0404),
	// which its own reads show.
	Results    []workspaceresults.ResultFigure
	Broadcast  *ent.Broadcast
	Stats      Stats
	Progress   *Progress
	Due        Due
	Warnings   []emailrender.Finding
	Recipients *int
	// TestRecipients is how many of Recipients a Split test's test share would take.
	TestRecipients *int
	Unsent         *int
	// Segment is the Segment the Broadcast goes to as it is now, read live (ADR 0316): nil while the
	// audience is not chosen.
	Segment *segments.Ref
	// TemplateHold is where a Broadcast held for its template stands (ADR 0079), nil for any other.
	TemplateHold *templatestanding.Standing
}

// DetailFigures are the figures of a Broadcast's own read: its Figures, and beside them the machine
// count (ADR 0189), the Orders credited to it with their net revenue in the Reporting currency (ADR
// 0064) and its Revenue per recipient, which no list reads (ADR 0191).
type DetailFigures struct {
	Figures
	MachineOpens
	Earned
	// Due is how a Local-time schedule spread the sending (ADR 0157).
	Due

	// MailboxProviders is the split of the messages by Mailbox provider (ADR 0185).
	MailboxProviders []mailboxproviders.Figures
	// Variants are the figures of each Variant of a Split test (ADR 0152).
	Variants []VariantFigures
	// Results are the Results after a click of the Broadcast (ADR 0404).
	Results []workspaceresults.ResultFigure
}

// DetailFigures are the View's figures as a Channel's own read answers them.
func (v View) DetailFigures() DetailFigures {
	return DetailFigures{Figures: v.Stats.Figures(), MachineOpens: v.MachineOpens, Earned: v.Earned, MailboxProviders: v.MailboxProviders, Due: v.Due, Variants: v.Variants, Results: v.Results}
}

// Views are the Module's operations answered with the View: the figures, the Progress and the lint
// cost queries the row alone does not, so only a surface whose contract shows them calls Views, and
// one that shows the row calls the Module.
type Views struct {
	m        *Module
	clicks   *linkclick.Module
	revenues *orders.Revenues
	split    *mailboxproviders.Split
	results  *workspaceresults.Module
}

// NewViews builds the views and reports over the Broadcast operations and their reporting data.
func NewViews(m *Module, clicks *linkclick.Module, revenues *orders.Revenues, results *workspaceresults.Module) *Views {
	return &Views{m: m, clicks: clicks, revenues: revenues, split: mailboxproviders.NewSplit(), results: results}
}

// Get returns the view of one Broadcast of the Workspace with its figures, as a list shows it: what
// its summary answers, whatever its Channel (ADR 0210).
func (v *Views) Get(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	b, err := v.m.Get(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// GetOn returns the view of one Broadcast of the Workspace on its Channel, its Progress, figures and
// draft lint included: a Channel's own pages read it so (ADR 0210). A Broadcast of another Channel is ErrNotFound.
func (v *Views) GetOn(ctx context.Context, s *scoped.Scoped, on OnChannel) (View, error) {
	b, err := v.m.GetOn(ctx, s, on)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}

// UpdateOn applies a patch to a draft on its Channel (Module.UpdateOn) and returns its view as
// GetOn reads it: a Channel's own contract answers its save with its read (ADR 0210).
func (v *Views) UpdateOn(ctx context.Context, s *scoped.Scoped, on OnChannel, f UpdateInput) (View, error) {
	b, err := v.m.UpdateOn(ctx, s, on, f)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}

// CreateRead makes a draft Broadcast (Module.Create) and returns its view as GetOn reads it: a
// Channel's own contract answers its create with its read (ADR 0210).
func (v *Views) CreateRead(ctx context.Context, s *scoped.Scoped, f CreateInput) (View, error) {
	b, err := v.m.Create(ctx, s, f)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}

// read builds the view of the one Broadcast b as its own read shows it: its figures, its Progress,
// its machine opens, what it earned, its split by Mailbox provider and, on a draft, its lint.
func (v *Views) read(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (View, error) {
	if b.SendState == sendstate.Draft {
		return v.draft(ctx, s, b)
	}
	view, err := v.detailed(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	view.MachineOpens, err = v.m.machineOpens(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	view.Earned, err = v.earned(ctx, s, b.ID, view.Stats)
	if err != nil {
		return View{}, err
	}
	view.MailboxProviders, err = v.mailboxProviders(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	view.Results, err = v.results.BroadcastFigures(ctx, s, b.ID, workspaceresults.BroadcastFiguresInput{Tracked: view.Stats.Tracked()})
	if err != nil {
		return View{}, err
	}
	view.Variants, err = v.variantFigures(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	return view, nil
}

// draft builds the view of the draft b as its own read shows it: a draft has no recipients, no
// messages and no credited Orders, so its figures, Progress, revenue and Mailbox provider split are
// empty without a read of them: its revenue is read only for the Reporting currency it is empty in,
// and its lint is read.
func (v *Views) draft(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (View, error) {
	view := View{Broadcast: b, Stats: Stats{Channel: b.Channel}, Variants: []VariantFigures{}}
	segment, err := v.m.segmentRef(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	view.Segment = segment
	view.Earned, err = v.earnedNothing(ctx, s, b.ID)
	if err != nil {
		return View{}, err
	}
	view.MachineOpens, err = v.m.machineOpens(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	view.Results, err = v.results.BroadcastFigures(ctx, s, b.ID, workspaceresults.BroadcastFiguresInput{})
	if err != nil {
		return View{}, err
	}
	return v.linted(ctx, s, view)
}

// List returns one page of the Workspace's Broadcasts that f lets through, in its order, with their
// figures: two grouped queries for the whole page, and no Progress.
func (v *Views) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, f ListFilter) (pagination.Page[View], error) {
	page, err := v.m.List(ctx, s, p, f)
	if err != nil {
		return pagination.Page[View]{}, err
	}
	views, err := v.listed(ctx, s, page.Items)
	if err != nil {
		return pagination.Page[View]{}, err
	}
	return pagination.NewPage(views, p, page.TotalItems), nil
}

// ByIDs returns the views of the Broadcasts ids names as List shows them, by id: the issues of a
// Broadcast series (ADR 0135).
func (v *Views) ByIDs(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]View, error) {
	if len(ids) == 0 {
		return map[int64]View{}, nil
	}
	rows, err := withVariants(s, s.Broadcast().QueryWithArchived().Where(broadcast.IDIn(ids...))).All(ctx)
	if err != nil {
		return nil, err
	}
	views, err := v.listed(ctx, s, rows)
	if err != nil {
		return nil, err
	}
	return lo.KeyBy(views, func(view View) int64 { return view.Broadcast.ID }), nil
}

// listed are the views of the rows as a list shows them, in their order.
func (v *Views) listed(ctx context.Context, s *scoped.Scoped, rows []*ent.Broadcast) ([]View, error) {
	figures, err := v.m.StatsFor(ctx, s, rows...)
	if err != nil {
		return nil, err
	}
	named, err := v.m.segmentRefs(ctx, s, rows...)
	if err != nil {
		return nil, err
	}
	held, err := v.m.TemplateHolds(ctx, s, rows...)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(b *ent.Broadcast, _ int) View {
		return View{Broadcast: b, Stats: figures[b.ID], Segment: named[lo.FromPtr(b.SegmentID)], TemplateHold: standingOf(held, b.ID)}
	}), nil
}

// Send moves a draft or scheduled Broadcast to sending (Module.Send) and returns its view.
func (v *Views) Send(ctx context.Context, s *scoped.Scoped, id, revision int64) (View, error) {
	b, err := v.m.Send(ctx, s, id, revision)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// LocalScheduleInput is Schedule's input as the frontend writes it (ADR 0206): the revision of what
// the person scheduling was shown (ADR 0119), and what it is scheduled by: a local date and time
// (YYYY-MM-DDTHH:MM) on the Workspace's clock, or a local time in each Recipient's zone.
type LocalScheduleInput struct {
	Revision int64
	Schedule LocalSchedule
	// WorkspaceZone is the Workspace time zone (ADR 0057) as the caller already holds it with the
	// Workspace, nil while none is set, so the schedule costs no read of the Workspace.
	WorkspaceZone *string
}

// Schedule schedules a draft or scheduled Broadcast by what the frontend names (Module.Schedule), read
// on the Workspace's clock, and returns its view, with the Recipients it would take at that moment.
func (v *Views) Schedule(ctx context.Context, s *scoped.Scoped, id int64, in LocalScheduleInput) (View, error) {
	schedule, err := in.Schedule.resolve(in.WorkspaceZone)
	if err != nil {
		return View{}, err
	}
	return v.ScheduleAt(ctx, s, id, ScheduleInput{Revision: in.Revision, Schedule: schedule})
}

// ScheduleAt schedules a draft or scheduled Broadcast at a moment (Module.Schedule) and returns its
// view, with the Recipients it would take at that moment.
func (v *Views) ScheduleAt(ctx context.Context, s *scoped.Scoped, id int64, in ScheduleInput) (View, error) {
	scheduled, err := v.m.Schedule(ctx, s, id, in)
	if err != nil {
		return View{}, err
	}
	view, err := v.figured(ctx, s, scheduled.Broadcast)
	if err != nil {
		return View{}, err
	}
	view.Recipients = &scheduled.Recipients
	view.TestRecipients = scheduled.TestRecipients
	return view, nil
}

// Unschedule returns a scheduled Broadcast to draft (Module.Unschedule) and returns its view.
func (v *Views) Unschedule(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	b, err := v.m.Unschedule(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// SetSegment sets the Segment of a draft (Module.SetSegment) and returns its view.
func (v *Views) SetSegment(ctx context.Context, s *scoped.Scoped, id int64, in SetSegmentInput) (View, error) {
	b, err := v.m.SetSegment(ctx, s, id, in)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// Cancel ends a sending Broadcast (Module.Cancel) and returns its view, with the Recipients it left
// unsent.
func (v *Views) Cancel(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	cancelled, err := v.m.Cancel(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	view, err := v.figured(ctx, s, cancelled.Broadcast)
	if err != nil {
		return View{}, err
	}
	view.Unsent = &cancelled.Unsent
	return view, nil
}

// Continue lifts a Broadcast's review Hold (Module.Continue) and returns its view.
func (v *Views) Continue(ctx context.Context, s *scoped.Scoped, id, revision int64) (View, error) {
	b, err := v.m.Continue(ctx, s, id, revision)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// PickWinner picks the Winner of a Split test by hand (Module.PickWinner) and returns its view.
func (v *Views) PickWinner(ctx context.Context, s *scoped.Scoped, id, variantID int64) (View, error) {
	b, err := v.m.PickWinner(ctx, s, id, variantID)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// Archive puts a draft, sent, failed or cancelled Broadcast aside (Module.Archive) and returns its view: its
// figures stay.
func (v *Views) Archive(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	b, err := v.m.Archive(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// Unarchive brings an archived Broadcast back to the lists (Module.Unarchive) and returns its view.
func (v *Views) Unarchive(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	b, err := v.m.Unarchive(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// figured builds the view of b with its figures.
func (v *Views) figured(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (View, error) {
	figures, err := v.m.StatsFor(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	segment, err := v.m.segmentRef(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	held, err := v.m.TemplateHolds(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	return View{Broadcast: b, Stats: figures[b.ID], Segment: segment, TemplateHold: standingOf(held, b.ID)}, nil
}

// detailed builds the view of the one Broadcast b with its figures and, while it is sending, its
// Progress at the Instance's now.
func (v *Views) detailed(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (View, error) {
	d, err := v.m.Detail(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	segment, err := v.m.segmentRef(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	held, err := v.m.TemplateHolds(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	return View{Broadcast: b, Stats: d.Stats, Progress: d.Progress, Due: d.Due, Segment: segment, TemplateHold: standingOf(held, b.ID)}, nil
}

// linted adds to a Broadcast's view the lint warnings of its content as it goes out (lintEmail). Only
// email is linted, its stored body: its document's rendered HTML.
func (v *Views) linted(ctx context.Context, s *scoped.Scoped, view View) (View, error) {
	b := view.Broadcast
	switch b.Channel {
	case channels.Email:
		report, err := v.m.lintEmail(ctx, s, b)
		if err != nil {
			return View{}, err
		}
		view.Warnings = report.Warnings
	case channels.SMS, channels.WhatsApp, channels.Telegram: // Only email content has lint warnings.
	}
	return view, nil
}

// segmentRefs names the Segments the Broadcasts bs go to, keyed by Segment id, in one read for all of
// them (ADR 0316): a Broadcast without an audience adds no key.
func (m *Module) segmentRefs(ctx context.Context, s *scoped.Scoped, bs ...*ent.Broadcast) (map[int64]*segments.Ref, error) {
	ids := lo.Uniq(lo.FilterMap(bs, func(b *ent.Broadcast, _ int) (int64, bool) {
		return lo.FromPtr(b.SegmentID), b.SegmentID != nil
	}))
	found, err := m.segments.ByIDs(ctx, s, ids)
	if err != nil {
		return nil, err
	}
	return lo.MapValues(found, func(ref segments.Ref, _ int64) *segments.Ref { return &ref }), nil
}

// segmentRef names the Segment the Broadcast b goes to (segmentRefs), nil while its audience is not
// chosen.
func (m *Module) segmentRef(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) (*segments.Ref, error) {
	named, err := m.segmentRefs(ctx, s, b)
	return named[lo.FromPtr(b.SegmentID)], err
}

// Report is a Broadcast's delivery report: its status, why it is held and its Figures, the Stats
// as its Channel reports them. The rates are ratios in [0,1] where a zero denominator yields 0.
type Report struct {
	MachineOpens
	Figures
	Earned
	// Due is how a Local-time schedule spread the sending (ADR 0157).
	Due

	// Variants are the figures of each Variant of a Split test (ADR 0152).
	Variants []VariantFigures
	// Results are the Results after a click of the Broadcast (ADR 0404).
	Results []workspaceresults.ResultFigure

	SendState  sendstate.State
	HoldReason *holdreason.Reason
	// ResumesAt is about when sending goes on while the Broadcasts have used their part of a maximum
	// per 24 hours (Progress.ResumesAt); nil while none is waited for.
	ResumesAt *time.Time
	// MailboxProviders is the messages sent, split by the Mailbox provider of their recipient
	// domain (ADR 0185); nil off email (mailboxProviders).
	MailboxProviders []mailboxproviders.Figures
}

// Report reads the Broadcast's delivery figures (see Stats).
func (v *Views) Report(ctx context.Context, s *scoped.Scoped, id int64) (Report, error) {
	b, err := v.m.Get(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	detail, err := v.m.Detail(ctx, s, b)
	if err != nil {
		return Report{}, err
	}
	machine, err := v.m.machineOpens(ctx, s, b)
	if err != nil {
		return Report{}, err
	}
	providers, err := v.mailboxProviders(ctx, s, b)
	if err != nil {
		return Report{}, err
	}
	earned, err := v.earned(ctx, s, id, detail.Stats)
	if err != nil {
		return Report{}, err
	}
	results, err := v.results.BroadcastFigures(ctx, s, id, workspaceresults.BroadcastFiguresInput{Tracked: detail.Stats.Tracked()})
	if err != nil {
		return Report{}, err
	}
	variants, err := v.variantFigures(ctx, s, b)
	if err != nil {
		return Report{}, err
	}
	return Report{
		Variants: variants, Results: results, MachineOpens: machine, SendState: b.SendState, HoldReason: b.HoldReason, Figures: detail.Stats.Figures(), Earned: earned,
		MailboxProviders: providers, Due: detail.Due, ResumesAt: lo.FromPtr(detail.Progress).ResumesAt,
	}, nil
}

// standingOf is the standing of Broadcast id among held, nil when it is not held for its template.
func standingOf(held map[int64]templatestanding.Standing, id int64) *templatestanding.Standing {
	standing, ok := held[id]
	if !ok {
		return nil
	}
	return &standing
}

// ReplaceTemplate picks another template for a held Broadcast (Module.ReplaceTemplate) and returns
// its view as GetOn reads it.
func (v *Views) ReplaceTemplate(ctx context.Context, s *scoped.Scoped, id int64, in ReplaceTemplateInput) (View, error) {
	b, err := v.m.ReplaceTemplate(ctx, s, id, in)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}
