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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/volumejump"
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

// burstSpanDays is how many Report days before today a Burst's 24-hour windows can begin on: the
// WarningWindow's seven days and the day each 24 hours begins on, one more on a day's edge. A jump is
// judged against volumejump.BusiestDayDays before the earliest of them, so the history read reaches
// that far.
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
// counting together. It is Rejections' reading across Workspaces, in two queries (the second, for
// the sends, only over the Workspaces with MinRejections somewhere) and one for the domains kept: a
// recipient domain at no provider counts nowhere, and an archived Sending domain is left out. The
// counts are read by the hour, so the span begins at the hour of its start.
func (m *Module) RejectionsSince(ctx context.Context, u *scoped.Unscoped, w Window, ids []int64) (map[int64]time.Time, error) {
	span := Window{Since: w.Since.Add(-WarningWindow), Until: w.Until}
	byKey := func(rows []hourGroup) map[providerDomain][]hourGroup {
		out := map[providerDomain][]hourGroup{}
		for _, g := range rows {
			if g.Domain != nil && g.Provider != nil {
				k := providerDomain{g.WorkspaceID, *g.Domain, *g.Provider}
				out[k] = append(out[k], g)
			}
		}
		return out
	}
	rejected, err := groupByHour(ctx, u, event.And(event.Action(systemevent.EmailBounced), senderRejection(), realMail(span, ids)), true)
	if err != nil {
		return nil, err
	}
	// Only rejections that number MinRejections over the whole read can meet the limits in a part
	// of it.
	rejectedThere := lo.PickBy(byKey(rejected), func(_ providerDomain, hours []hourGroup) bool {
		return lo.SumBy(hours, func(g hourGroup) int { return g.Count }) >= MinRejections
	})
	// Returning here also keeps the list of Workspaces below from being empty.
	if len(rejectedThere) == 0 {
		return nil, nil
	}
	sent, err := groupByHour(ctx, u, event.And(event.Action(systemevent.MessageSent), events.OnChannel(channels.Email), realMail(span, workspacesOf(rejectedThere))), true)
	if err != nil {
		return nil, err
	}
	sentThere := byKey(sent)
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
	over := map[providerDomain]time.Time{}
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
		Where(sendingdomain.WorkspaceIDIn(workspacesOf(over)...), sendingdomain.DiscardedAtIsNil()).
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
			out[k.workspace] = lo.Latest(out[k.workspace], at)
		}
	}
	return out, nil
}

// workspaceDomain is a Sending domain of a Workspace.
type workspaceDomain struct {
	workspace int64
	domain    string
}

// providerDomain is a Sending domain of a Workspace and the Mailbox provider of the recipient
// domains.
type providerDomain struct {
	workspace int64
	domain    string
	provider  mailboxproviders.Provider
}

// workspacesOf is the Workspaces the keys of m name, each once.
func workspacesOf[V any](m map[providerDomain]V) []int64 {
	return lo.Uniq(lo.Map(lo.Keys(m), func(k providerDomain, _ int) int64 { return k.workspace }))
}

// groupByHour counts the Events where selects by the Workspace, the Sending domain each names and
// the hour, with the time of the last of each; byProvider splits the groups by the Mailbox provider
// of the recipient domain as well.
func groupByHour(ctx context.Context, u *scoped.Unscoped, where predicate.Event, byProvider bool) ([]hourGroup, error) {
	var rows []hourGroup
	err := u.Event.Query().Where(where).Modify(func(sel *sql.Selector) {
		workspace := sel.C(event.FieldWorkspaceID)
		domain := sendingDomainOf(sel)
		columns := []string{sql.As(workspace, "workspace_id"), sql.As(domain, "domain")}
		groups := []string{workspace, domain}
		if byProvider {
			provider := mailboxproviders.JoinProvider(sel, sel.C(event.FieldEmail))
			columns = append(columns, sql.As(provider, "provider"))
			groups = append(groups, provider)
		}
		hour := hourOf(sel)
		sel.Select(append(columns, sql.As(hour, "hour"), sql.As(sql.Count("*"), "count"), sql.As(sql.Max(sel.C(event.FieldOccurredAt)), "last"))...).
			GroupBy(append(groups, hour)...)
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

// A Burst is the 24-hour windows of one Sending domain over the last days that passed
// volumejump.Floor, the latest first: the candidates of a jump in volume, which JumpedAt judges
// against the domain's history.
type Burst struct {
	WorkspaceID int64
	Domain      string
	Windows     []SendWindow
}

// Bursts reads, across Workspaces and in one query, the Sending domains that sent more than
// volumejump.Floor messages in some 24 hours ending in the days before now, in hourly steps, and
// which of those windows ended with a send in them (ADR 0273). It judges no history: JumpedAt does.
// ids narrows it to those Workspaces; nil is every one.
func (m *Module) Bursts(ctx context.Context, u *scoped.Unscoped, days int, ids []int64) ([]Burst, error) {
	now := m.now()
	first := now.Add(-time.Duration(days)*24*time.Hour - 24*time.Hour).Truncate(time.Hour)
	rows, err := groupByHour(ctx, u, event.And(event.Action(systemevent.MessageSent), events.OnChannel(channels.Email), realMail(Window{Since: first, Until: now.Add(time.Nanosecond)}, ids)), false)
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
					w.Last = lo.Latest(w.Last, at.last)
				}
			}
			if w.Sent > volumejump.Floor && !w.Last.Before(since) {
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
// latest 24 hours that were a jump (volumejump.Jumped) over its busiest day of the
// volumejump.BusiestDayDays Report days before them, in the Workspace's time zone loc (ADR 0273);
// the zero time when none was. A domain with no history counts as zero. The history is the domain's
// daily sends, read once in the one measure of BusiestDay.
func (m *Module) JumpedAt(ctx context.Context, s *scoped.Scoped, loc *time.Location, b Burst) (time.Time, error) {
	now := m.now()
	history := reportday.Trailing(now, loc, volumejump.BusiestDayDays+burstSpanDays)
	daily, err := m.DailySends(ctx, s, b.Domain, history)
	if err != nil {
		return time.Time{}, err
	}
	for _, w := range b.Windows {
		// The Report days before the one the 24 hours began on.
		before := reportday.Trailing(w.Start, loc, volumejump.BusiestDayDays+1).Dates[:volumejump.BusiestDayDays]
		if volumejump.Jumped(w.Sent, Busiest(daily, before)) {
			return w.Last, nil
		}
	}
	return time.Time{}, nil
}
