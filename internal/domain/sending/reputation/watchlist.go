package reputation

import (
	"context"
	"slices"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The limits of a Mailbox provider's rejection of a Sending domain (ADR 0267): the domain has at
// least MinRejections Sender rejections from recipient domains at the provider, and they are at
// least MinRejectionShare of what it sent there. Our choice, not a provider's figure, and not a
// setting. The Needs attention item and the Staff list read the same limits.
const (
	MinRejections     = 20
	MinRejectionShare = 0.10
)

// RejectsMail reports whether rejected Sender rejections of sent mails sent to one Mailbox provider
// are a rejection of the Sending domain (ADR 0267).
func RejectsMail(rejected, sent int) bool {
	return rejected >= MinRejections && float64(rejected) >= MinRejectionShare*float64(sent)
}

// The jump in a Sending domain's volume (ADR 0272, ADR 0273): more than JumpFloor messages, and more
// than JumpFactor times the domain's busiest day over the BusiestDayDays Report days before. The
// Broadcast's review judges its Recipients by them, the Staff list the messages sent in 24 hours. The
// numbers are the decision's, with no configuration.
const (
	JumpFloor      = 1000
	JumpFactor     = 2
	BusiestDayDays = 90
)

// burstSpanDays is how many Report days before today a Burst's 24-hour windows can begin on: the
// WarningWindow's seven days and the day each 24 hours begins on, one more on a day's edge. A jump is
// judged against BusiestDayDays before the earliest of them, so the history read reaches that far.
const burstSpanDays = 9

// hourGroup is a row of the reads over every Workspace: a Workspace, the Sending domain an Event
// names, the Mailbox provider of its recipient domain (nil for none), the hour and how many Events
// happened in it, and when the last one did.
type hourGroup struct {
	WorkspaceID int64                      `sql:"workspace_id"`
	Domain      *string                    `sql:"domain"`
	Provider    *mailboxproviders.Provider `sql:"provider"`
	Hour        time.Time                  `sql:"hour"`
	Count       int                        `sql:"count"`
	Last        time.Time                  `sql:"last"`
}

// realMail selects the Events of the window that are about mail that went out: not a captured
// send, not a Test send, and in a Workspace of ids (every Workspace when ids is nil).
func realMail(w Window, ids []int64) predicate.Event {
	preds := []predicate.Event{inWindow(w), events.NotCaptured(), notTestSend()}
	if ids != nil {
		preds = append(preds, event.WorkspaceIDIn(ids...))
	}
	return event.And(preds...)
}

// hourOf is the hour an Event of the statement happened in.
func hourOf(sel *sql.Selector) string {
	// raw sql: ent has no date_trunc; the column is the selector's own and nothing is concatenated from input
	return "date_trunc('hour', " + sel.C(event.FieldOccurredAt) + ")"
}

// RejectionsSince is, for each Workspace of ids (every one when ids is nil) whose Sending domain a
// Mailbox provider rejects by RejectsMail, when that last happened within the window w (ADR 0273).
// A rejection happened at the last moment the limits were met over the span before that moment:
// the Sender rejections of the domain's mail to recipient domains at the provider in the WarningWindow up to
// the moment, against the mail it sent there in it. A Workspace is listed for as long as the window
// is, so it leaves the list a window after that moment, not a span after its rejections stop
// counting together. It is Rejections' reading across Workspaces, in two queries and one for the
// domains kept: a recipient domain at no provider counts nowhere, and an archived Sending domain is
// left out. The counts are read by the hour, so the span begins at the hour of its start.
func (m *Module) RejectionsSince(ctx context.Context, u *ent.Unscoped, w Window, ids []int64) (map[int64]time.Time, error) {
	where := realMail(Window{Since: w.Since.Add(-WarningWindow), Until: w.Until}, ids)
	sent, err := groupByWorkspaceDomainProviderHour(ctx, u, event.And(event.Action(systemevent.MessageSent), events.OnChannel(channels.Email), where))
	if err != nil {
		return nil, err
	}
	rejected, err := groupByWorkspaceDomainProviderHour(ctx, u, event.And(event.Action(systemevent.EmailBounced), senderRejection(), where))
	if err != nil {
		return nil, err
	}
	type key struct {
		workspace int64
		domain    string
		provider  mailboxproviders.Provider
	}
	byKey := func(rows []hourGroup) map[key][]hourGroup {
		out := map[key][]hourGroup{}
		for _, g := range rows {
			if g.Domain != nil && g.Provider != nil {
				k := key{g.WorkspaceID, *g.Domain, *g.Provider}
				out[k] = append(out[k], g)
			}
		}
		return out
	}
	sentThere, rejectedThere := byKey(sent), byKey(rejected)
	// within totals the hours of the WarningWindow that ends with the hour of at.
	within := func(rows []hourGroup, at hourGroup) int {
		from := at.Last.Add(-WarningWindow).Truncate(time.Hour)
		return lo.SumBy(rows, func(g hourGroup) int {
			if g.Hour.Before(from) || g.Hour.After(at.Hour) {
				return 0
			}
			return g.Count
		})
	}
	over := map[key]time.Time{}
	for k, hours := range rejectedThere {
		// The latest hour of rejections whose WarningWindow meets the limits, if any does.
		slices.SortFunc(hours, func(a, b hourGroup) int { return b.Last.Compare(a.Last) })
		for _, at := range hours {
			if at.Last.Before(w.Since) {
				break
			}
			if RejectsMail(within(hours, at), within(sentThere[k], at)) {
				over[k] = at.Last
				break
			}
		}
	}
	if len(over) == 0 {
		return nil, nil
	}
	domains, err := u.SendingDomain.Query().
		Where(sendingdomain.WorkspaceIDIn(lo.Uniq(lo.Map(lo.Keys(over), func(k key, _ int) int64 { return k.workspace }))...), sendingdomain.DiscardedAtIsNil()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	kept := lo.SliceToMap(domains, func(d *ent.SendingDomain) (workspaceDomain, bool) {
		return workspaceDomain{d.WorkspaceID, d.Domain}, true
	})
	out := map[int64]time.Time{}
	for k, at := range over {
		if kept[workspaceDomain{k.workspace, k.domain}] {
			out[k.workspace] = latest(out[k.workspace], at)
		}
	}
	return out, nil
}

// workspaceDomain is a Sending domain of a Workspace.
type workspaceDomain struct {
	workspace int64
	domain    string
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// groupByWorkspaceDomainProviderHour counts the Events where selects by the Workspace, the Sending
// domain each names, the Mailbox provider of its recipient domain and the hour, with the time of
// the last of each.
func groupByWorkspaceDomainProviderHour(ctx context.Context, u *ent.Unscoped, where predicate.Event) ([]hourGroup, error) {
	var rows []hourGroup
	err := u.Event.Query().Where(where).Modify(func(sel *sql.Selector) {
		workspace := sel.C(event.FieldWorkspaceID)
		domain := sendingDomainOf(sel)
		provider := mailboxproviders.JoinProvider(sel, sel.C(event.FieldEmail))
		hour := hourOf(sel)
		sel.Select(sql.As(workspace, "workspace_id"), sql.As(domain, "domain"), sql.As(provider, "provider"), sql.As(hour, "hour"), sql.As(sql.Count("*"), "count"), sql.As(sql.Max(sel.C(event.FieldOccurredAt)), "last")).
			GroupBy(workspace, domain, provider, hour)
	}).Scan(ctx, &rows)
	return rows, err
}

// A SendWindow is 24 hours of one Sending domain's sends that passed the floor of a jump in volume.
type SendWindow struct {
	// Start is when the 24 hours began, Sent how many messages were sent in them and Last when the
	// latest of them was sent.
	Start, Last time.Time
	Sent        int
}

// A Burst is the 24-hour windows of one Sending domain over the last days that passed JumpFloor,
// the latest first: the candidates of a jump in volume, which JumpedAt judges against the domain's
// history.
type Burst struct {
	WorkspaceID int64
	Domain      string
	Windows     []SendWindow
}

// Bursts reads, across Workspaces and in one query, the Sending domains that sent more than
// JumpFloor messages in some 24 hours ending in the days before now, in hourly steps, and which of
// those windows ended with a send in them (ADR 0273). It judges no history: JumpedAt does. ids
// narrows it to those Workspaces; nil is every one.
func (m *Module) Bursts(ctx context.Context, u *ent.Unscoped, days int, ids []int64) ([]Burst, error) {
	now := m.now()
	first := now.Add(-time.Duration(days)*24*time.Hour - 24*time.Hour).Truncate(time.Hour)
	var rows []struct {
		WorkspaceID int64     `sql:"workspace_id"`
		Domain      *string   `sql:"domain"`
		Hour        time.Time `sql:"hour"`
		Count       int       `sql:"count"`
		Last        time.Time `sql:"last"`
	}
	err := u.Event.Query().
		Where(event.Action(systemevent.MessageSent), events.OnChannel(channels.Email), realMail(Window{Since: first, Until: now.Add(time.Nanosecond)}, ids)).
		Modify(func(sel *sql.Selector) {
			workspace := sel.C(event.FieldWorkspaceID)
			domain := sendingDomainOf(sel)
			hour := hourOf(sel)
			sel.Select(sql.As(workspace, "workspace_id"), sql.As(domain, "domain"), sql.As(hour, "hour"), sql.As(sql.Count("*"), "count"), sql.As(sql.Max(sel.C(event.FieldOccurredAt)), "last")).
				GroupBy(workspace, domain, hour)
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	type hourly struct {
		count int
		last  time.Time
	}
	byPair := map[workspaceDomain]map[time.Time]hourly{}
	for _, r := range rows {
		if r.Domain == nil {
			continue
		}
		p := workspaceDomain{r.WorkspaceID, *r.Domain}
		if byPair[p] == nil {
			byPair[p] = map[time.Time]hourly{}
		}
		byPair[p][r.Hour.UTC()] = hourly{r.Count, r.Last}
	}
	// The windows end at the hours from the one after now back through the last days: window k is
	// the 24 hours before the end hour k hours before it.
	end0 := now.Truncate(time.Hour).Add(time.Hour)
	since := now.Add(-time.Duration(days) * 24 * time.Hour)
	var out []Burst
	for p, hours := range byPair {
		b := Burst{WorkspaceID: p.workspace, Domain: p.domain}
		for k := 0; k <= days*24; k++ {
			end := end0.Add(-time.Duration(k) * time.Hour)
			w := SendWindow{Start: end.Add(-24 * time.Hour)}
			for h := range 24 {
				if at, ok := hours[w.Start.Add(time.Duration(h)*time.Hour)]; ok {
					w.Sent += at.count
					w.Last = latest(w.Last, at.last)
				}
			}
			if w.Sent > JumpFloor && !w.Last.Before(since) {
				b.Windows = append(b.Windows, w)
			}
		}
		if len(b.Windows) > 0 {
			out = append(out, b)
		}
	}
	slices.SortFunc(out, func(a, b Burst) int {
		if a.WorkspaceID != b.WorkspaceID {
			return int(a.WorkspaceID - b.WorkspaceID)
		}
		return strings.Compare(a.Domain, b.Domain)
	})
	return out, nil
}

// JumpedAt is when the burst's domain last jumped in volume: the time of the latest send of the
// latest 24 hours that were more than JumpFactor times its busiest day of the BusiestDayDays Report
// days before them, in the Workspace's time zone loc (ADR 0273); the zero time when none was. A domain with
// no history counts as zero. The history is the domain's daily sends, read once in the one
// measure of BusiestDay.
func (m *Module) JumpedAt(ctx context.Context, s *ent.Scoped, loc *time.Location, b Burst) (time.Time, error) {
	now := m.now()
	history := reportday.Trailing(now, loc, BusiestDayDays+burstSpanDays)
	daily, err := m.DailySends(ctx, s, b.Domain, history)
	if err != nil {
		return time.Time{}, err
	}
	for _, w := range b.Windows {
		// The Report days before the one the 24 hours began on.
		before := reportday.Trailing(w.Start, loc, BusiestDayDays+1).Dates[:BusiestDayDays]
		if w.Sent > JumpFactor*Busiest(daily, before) {
			return w.Last, nil
		}
	}
	return time.Time{}, nil
}
