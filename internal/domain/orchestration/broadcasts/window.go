package broadcasts

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/localdue"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// windowPage is how many of an audience's Contacts the share outside the Sending window reads at a
// time, so a large audience is never held in memory whole.
const windowPage = 1000

// WindowInput is the audience of a Broadcast being written and the moment it would be scheduled
// at: the Contacts the Segment's Condition matches (the empty one: every Contact) that a Broadcast on Channel, routed
// through the Integration IntegrationID names (nil: the Channel's default), would take, as the
// audience count of ADR 0149 counts them.
type WindowInput struct {
	// SegmentID is the Segment the audience is; SegmentVersion the version of it to read, nil for the
	// latest, which a draft follows (ADR 0316). A Broadcast already armed names the one it pinned.
	SegmentID      int64
	SegmentVersion *int64
	Channel        channels.Channel
	IntegrationID  *int64
	// Schedule is what the Broadcast would be scheduled by, as the console's Schedule names it (ADR
	// 0206, ADR 0157); none is now. Under a Local-time schedule each of the audience is judged at its
	// own due moment.
	Schedule LocalSchedule
	// WorkspaceZone is the Workspace time zone Schedule is read in (ADR 0057), as the caller
	// already holds it with the Workspace; nil while none is set.
	WorkspaceZone *string
}

// OutsideWindow is the share of an audience the Sending window would hold at a moment (ADR 0134).
type OutsideWindow struct {
	// Held is how many of the audience would wait for their window to open.
	Held int
	// ReachedAt is when the last of them is reached: the latest moment their windows open. Nil when
	// none is held.
	ReachedAt *time.Time
	// Schedule is the schedule the question named, as it would be armed: nil for now. A Local-time
	// schedule's span is read from it on any Channel, whoever is held.
	Schedule Schedule
}

// OutsideWindow says how many of the audience the input names the Sending window of its Channel
// would hold if the Broadcast were sent at the input's moment, and when the last of them is
// reached, each judged as Outbound send judges a text: by every zone its number may be in and the
// Contact's own time zone. A Recipient whose zones share no open moment is Skipped (no_local_time),
// not held, so it counts in neither. A Channel no window holds (email, Telegram) holds none. A
// Condition that does not compile is ErrAudienceUncountable, a Segment or version that is not there
// the refusal of the Segments module.
func (m *Module) OutsideWindow(ctx context.Context, s *ent.Scoped, in WindowInput) (OutsideWindow, error) {
	// The schedule is read before the Channel is weighed: a value that names no moment is refused on
	// every Channel, one no window holds too.
	at := m.now()
	var schedule Schedule
	if !in.Schedule.None() {
		var err error
		if schedule, err = in.Schedule.resolve(in.WorkspaceZone); err != nil {
			return OutsideWindow{}, err
		}
		if moment, ok := schedule.(Moment); ok {
			at = moment.At
		}
	}
	out := OutsideWindow{Schedule: schedule}
	if !in.Channel.HasSendingWindow() {
		return out, nil
	}
	cond, err := segments.NewVersions().ConditionOf(ctx, s, in.SegmentID, in.SegmentVersion)
	if err != nil {
		return OutsideWindow{}, err
	}
	audience, err := m.audiences.matching(ctx, s, in.Channel, in.IntegrationID, 0, cond) // only an SMS has a window, which no Topic changes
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
			when, err := dueAt(schedule, c.TimeZone, in.WorkspaceZone, at)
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

// dueAt is when a Contact in zone is sent: at, or under a Local-time schedule the moment the plan
// freezes on its Recipient (localdue.For).
func dueAt(schedule Schedule, zone, workspaceZone *string, at time.Time) (time.Time, error) {
	if l, ok := schedule.(LocalTime); ok {
		return localdue.For(l.Date, l.Time, zone, workspaceZone)
	}
	return at, nil
}
