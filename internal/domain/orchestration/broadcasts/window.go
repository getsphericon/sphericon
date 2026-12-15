package broadcasts

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
)

// windowPage is how many of an audience's Contacts the share outside the Sending window reads at a
// time, so a large audience is never held in memory whole.
const windowPage = 1000

// WindowInput is the audience of a Broadcast being written and the moment it would be scheduled
// at: the Contacts Condition matches (the empty one: every Contact) that a Broadcast on Channel, routed
// through the Integration IntegrationID names (nil: the Channel's default), would take, as the
// audience count of ADR 0149 counts them.
type WindowInput struct {
	Condition     conditiontree.Segment
	Channel       channels.Channel
	IntegrationID *int64
	// ScheduledAt is the moment as the console's Schedule names it, a local date and time on the
	// Workspace's clock (ADR 0206); empty for now.
	ScheduledAt string
	// WorkspaceZone is the Workspace time zone ScheduledAt is read in (ADR 0057), as the caller
	// already holds it with the Workspace; nil while none is set.
	WorkspaceZone *string
	// LocalTime is the Local-time schedule (ADR 0157) the Broadcast would be scheduled by, in place
	// of ScheduledAt: each of the audience is judged at its own due moment, the time on its date in
	// the Contact's zone, else WorkspaceZone's. Nil for a moment.
	LocalTime *LocalTime
}

// OutsideWindow is the share of an audience the Sending window would hold at a moment (ADR 0134).
type OutsideWindow struct {
	// Held is how many of the audience would wait for their window to open.
	Held int
	// ReachedAt is when the last of them is reached: the latest moment their windows open. Nil when
	// none is held.
	ReachedAt *time.Time
}

// OutsideWindow says how many of the audience the input names the Sending window of its Channel
// would hold if the Broadcast were sent at the input's moment, and when the last of them is
// reached, each judged as Outbound send judges a text: by every zone its number may be in and the
// Contact's own time zone. A Recipient whose zones share no open moment is Skipped (no_local_time),
// not held, so it counts in neither. A Channel no window holds (email, Telegram) holds none. A
// Condition that does not compile is ErrAudienceUncountable.
func (m *Module) OutsideWindow(ctx context.Context, s *ent.Scoped, in WindowInput) (OutsideWindow, error) {
	// The moment is read before the Channel is weighed: a value that names no moment is refused on
	// every Channel, one no window holds too.
	at := m.out.Now()
	if in.ScheduledAt != "" {
		var err error
		if at, err = onWorkspaceClock(fieldname.ScheduledAt, in.ScheduledAt, in.WorkspaceZone); err != nil {
			return OutsideWindow{}, err
		}
	}
	if in.LocalTime != nil {
		if _, err := in.LocalTime.Span(); err != nil {
			return OutsideWindow{}, err
		}
	}
	var out OutsideWindow
	if !workspaces.HasSendingWindow(in.Channel) {
		return out, nil
	}
	audience, err := m.audiences.matching(ctx, s, in.Channel, in.IntegrationID, in.Condition)
	if errors.Is(err, ErrNoAudience) {
		return OutsideWindow{}, ErrAudienceUncountable.With(err.Error())
	}
	if err != nil {
		return OutsideWindow{}, err
	}
	rule, err := m.windows.Rule(ctx, s, in.Channel)
	if err != nil {
		return OutsideWindow{}, err
	}
	var after int64
	for {
		page, err := audience.Clone().
			Where(contact.IDGT(after), contact.PhoneNotNil()).
			Order(ent.Asc(contact.FieldID)).
			Limit(windowPage).
			Select(contact.FieldID, contact.FieldPhone, contact.FieldTimeZone).
			All(ctx)
		if err != nil {
			return OutsideWindow{}, err
		}
		for _, c := range page {
			when, err := in.dueAt(c.TimeZone, at)
			if err != nil {
				return OutsideWindow{}, err
			}
			j, err := rule.Judge(*c.Phone, c.TimeZone, when)
			if err != nil {
				return OutsideWindow{}, err
			}
			if j.Open || j.NoLocalTime {
				continue
			}
			out.Held++
			if out.ReachedAt == nil || j.Opens.After(*out.ReachedAt) {
				opens := j.Opens
				out.ReachedAt = &opens
			}
		}
		if len(page) < windowPage {
			return out, nil
		}
		after = page[len(page)-1].ID
	}
}

// dueAt is when a Contact in zone is sent: at, or under a Local-time schedule the time on its date in
// the Contact's zone, else the Workspace's, as the plan freezes it.
func (in WindowInput) dueAt(zone *string, at time.Time) (time.Time, error) {
	if in.LocalTime == nil {
		return at, nil
	}
	loc, err := localcalendar.Zone(zone, in.WorkspaceZone)
	if err != nil {
		return time.Time{}, err
	}
	due, err := localcalendar.Moment(in.LocalTime.Date.String()+"T"+in.LocalTime.Time, loc)
	if err != nil {
		return time.Time{}, err
	}
	return due.UTC(), nil
}
