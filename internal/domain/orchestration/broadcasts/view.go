package broadcasts

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// View is a Broadcast as the author's screens show it, built once below their contracts (ADR 0111):
// the row and its delivery figures, which are derived from its recipients and their Outbound
// messages rather than stored on it (Stats). The view of one Broadcast (Get, Send) adds its Progress
// while it is sending (ADR 0023); a list leaves it out, as it costs a query per sending row. The
// view a save returns (Create, Update) adds the lint warnings of its email content (ADR 0040),
// advice for the author that never blocks the save. The view Schedule returns adds the Recipients
// the Broadcast would take at that moment (ADR 0149), and the one Cancel returns the Recipients it
// left unsent (ADR 0150). Get alone adds the machine opens (ADR 0189), what the Broadcast earned
// (Earned: its revenue and its Revenue per recipient, ADR 0191) and the split of its messages by
// Mailbox provider (ADR 0185), which no list reads.
type View struct {
	MachineOpens MachineOpens
	// MailboxProviders is the split of the messages by Mailbox provider (Report.MailboxProviders),
	// which Get alone reads.
	MailboxProviders []mailboxproviders.Figures
	Earned           Earned
	Broadcast        *ent.Broadcast
	Stats            Stats
	Progress         *Progress
	Warnings         []emailrender.Finding
	Recipients       *int
	Unsent           *int
}

// DetailFigures are the figures of a Broadcast's own read: its Figures, and beside them the machine
// count (ADR 0189), the Orders credited to it with their net revenue in the Reporting currency (ADR
// 0064) and its Revenue per recipient, which no list reads (ADR 0191).
type DetailFigures struct {
	Figures
	MachineOpens
	Earned

	// MailboxProviders is the split of the messages by Mailbox provider (ADR 0185).
	MailboxProviders []mailboxproviders.Figures
}

// DetailFigures are the View's figures as its Get answers them.
func (v View) DetailFigures() DetailFigures {
	return DetailFigures{Figures: v.Stats.Figures(), MachineOpens: v.MachineOpens, Earned: v.Earned, MailboxProviders: v.MailboxProviders}
}

// Views are the Module's operations answered with the View: the figures, the Progress and the lint
// cost queries the row alone does not, so only a surface whose contract shows them calls Views, and
// one that shows the row calls the Module.
type Views struct {
	m *Module
}

// NewViews builds the views over the operations of m.
func NewViews(m *Module) *Views {
	return &Views{m: m}
}

// Get returns the view of one Broadcast of the Workspace, its Progress included, and the lint
// warnings of a draft's content: what its editor and Schedule show before anything is saved.
func (v *Views) Get(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
	b, err := v.m.Get(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}

// GetOn returns the view of one Broadcast of the Workspace on its Channel, as Get does: a
// Channel's own pages read it so (ADR 0210). A Broadcast of another Channel is ErrNotFound.
func (v *Views) GetOn(ctx context.Context, s *ent.Scoped, on OnChannel) (View, error) {
	b, err := v.m.GetOn(ctx, s, on)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}

// UpdateOn applies a patch to a draft on its Channel (Module.UpdateOn) and returns its view as
// GetOn reads it: a Channel's own contract answers its save with its read (ADR 0210).
func (v *Views) UpdateOn(ctx context.Context, s *ent.Scoped, on OnChannel, f UpdateInput) (View, error) {
	b, err := v.m.UpdateOn(ctx, s, on, f)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}

// CreateRead makes a draft Broadcast (Module.Create) and returns its view as Get reads it: a
// Channel's own contract answers its create with its read (ADR 0210).
func (v *Views) CreateRead(ctx context.Context, s *ent.Scoped, f CreateInput) (View, error) {
	b, err := v.m.Create(ctx, s, f)
	if err != nil {
		return View{}, err
	}
	return v.read(ctx, s, b)
}

// read builds the view of the one Broadcast b as its own read shows it: its figures, its Progress,
// its machine opens, what it earned, its split by Mailbox provider and, on a draft, its lint.
func (v *Views) read(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (View, error) {
	view, err := v.detailed(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	view.MachineOpens, err = v.m.machineOpens(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	view.Earned, err = v.m.earned(ctx, s, b.ID, view.Stats)
	if err != nil {
		return View{}, err
	}
	view.MailboxProviders, err = v.m.mailboxProviders(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	if b.Status != broadcast.StatusDraft {
		return view, nil
	}
	return v.linted(ctx, s, view)
}

// List returns one page of the Workspace's Broadcasts that f lets through, in its order, with their
// figures: two grouped queries for the whole page, and no Progress.
func (v *Views) List(ctx context.Context, s *ent.Scoped, p pagination.Params, f ListFilter) (pagination.Page[View], error) {
	page, err := v.m.List(ctx, s, p, f)
	if err != nil {
		return pagination.Page[View]{}, err
	}
	figures, err := v.m.StatsFor(ctx, s, page.Items...)
	if err != nil {
		return pagination.Page[View]{}, err
	}
	return page.Map(func(b *ent.Broadcast) View {
		return View{Broadcast: b, Stats: figures[b.ID]}
	}), nil
}

// Create makes a draft Broadcast (Module.Create) and returns its view, with the lint warnings of
// its content.
func (v *Views) Create(ctx context.Context, s *ent.Scoped, f CreateInput) (View, error) {
	b, err := v.m.Create(ctx, s, f)
	if err != nil {
		return View{}, err
	}
	return v.saved(ctx, s, b)
}

// Update applies a patch to a draft (Module.Update) and returns its view, with the lint warnings of
// its content.
func (v *Views) Update(ctx context.Context, s *ent.Scoped, id int64, f UpdateInput) (View, error) {
	b, err := v.m.Update(ctx, s, id, f)
	if err != nil {
		return View{}, err
	}
	return v.saved(ctx, s, b)
}

// Send moves a draft or scheduled Broadcast to sending (Module.Send) and returns its view, its
// Progress included.
func (v *Views) Send(ctx context.Context, s *ent.Scoped, id, revision int64) (View, error) {
	b, err := v.m.Send(ctx, s, id, revision)
	if err != nil {
		return View{}, err
	}
	return v.detailed(ctx, s, b)
}

// LocalScheduleInput is Schedule's input as the console writes it (ADR 0206): the revision of what
// the person scheduling was shown (ADR 0119), and the local date and time (YYYY-MM-DDTHH:MM) it is
// scheduled at on the Workspace's clock.
type LocalScheduleInput struct {
	Revision    int64
	ScheduledAt string
	// WorkspaceZone is the Workspace time zone (ADR 0057) as the caller already holds it with the
	// Workspace, nil while none is set, so the schedule costs no read of the Workspace.
	WorkspaceZone *string
}

// Schedule schedules a draft or scheduled Broadcast at the moment its local date and time names on
// the Workspace's clock (Module.Schedule) and returns its view, with the Recipients it would take at
// that moment.
func (v *Views) Schedule(ctx context.Context, s *ent.Scoped, id int64, in LocalScheduleInput) (View, error) {
	at, err := onWorkspaceClock(in.ScheduledAt, in.WorkspaceZone)
	if err != nil {
		return View{}, err
	}
	scheduled, err := v.m.Schedule(ctx, s, id, ScheduleInput{Revision: in.Revision, ScheduledAt: at})
	if err != nil {
		return View{}, err
	}
	view, err := v.figured(ctx, s, scheduled.Broadcast)
	if err != nil {
		return View{}, err
	}
	view.Recipients = &scheduled.Recipients
	return view, nil
}

// Cancel ends a sending Broadcast (Module.Cancel) and returns its view, with the Recipients it left
// unsent.
func (v *Views) Cancel(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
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

// Archive puts a draft, sent, failed or cancelled Broadcast aside (Module.Archive) and returns its view: its
// figures stay.
func (v *Views) Archive(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
	b, err := v.m.Archive(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// Unarchive brings an archived Broadcast back to the lists (Module.Unarchive) and returns its view.
func (v *Views) Unarchive(ctx context.Context, s *ent.Scoped, id int64) (View, error) {
	b, err := v.m.Unarchive(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	return v.figured(ctx, s, b)
}

// figured builds the view of b with its figures.
func (v *Views) figured(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (View, error) {
	figures, err := v.m.StatsFor(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	return View{Broadcast: b, Stats: figures[b.ID]}, nil
}

// detailed builds the view of the one Broadcast b with its figures and, while it is sending, its
// Progress at the Instance's now.
func (v *Views) detailed(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (View, error) {
	d, err := v.m.Detail(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	return View{Broadcast: b, Stats: d.Stats, Progress: d.Progress}, nil
}

// saved builds the view of a Broadcast a save stored, with its figures and the lint warnings of its
// content. A message that cannot render was refused by the save.
func (v *Views) saved(ctx context.Context, s *ent.Scoped, b *ent.Broadcast) (View, error) {
	view, err := v.figured(ctx, s, b)
	if err != nil {
		return View{}, err
	}
	return v.linted(ctx, s, view)
}

// linted adds to a Broadcast's view the lint warnings of its content as it goes out (Outbound
// send's LintEmail). Only email is linted, its stored body: as it was written, or a document's
// rendered HTML.
func (v *Views) linted(ctx context.Context, s *ent.Scoped, view View) (View, error) {
	b := view.Broadcast
	switch b.Channel {
	case channels.Email:
		content := outboundmessages.EmailContent{Subject: lo.FromPtr(b.Subject), Body: lo.FromPtr(b.Body), FromEmail: lo.FromPtr(b.FromEmail)}
		report, err := v.m.out.LintEmail(ctx, s, content, b.IntegrationID)
		if err != nil {
			return View{}, err
		}
		view.Warnings = report.Warnings
	case channels.SMS, channels.Telegram: // Only email content has lint warnings.
	}
	return view, nil
}
