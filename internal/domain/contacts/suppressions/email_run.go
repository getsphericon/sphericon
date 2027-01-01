package suppressions

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func recordEmailSuppression(ctx context.Context, bus *events.Bus, s *scoped.Scoped, observedAt time.Time, e *sendingevents.MessageDelivery) error {
	// A recipient that is no address cannot be suppressed: nothing was sent to it.
	address, err := emailaddress.Parse(e.Email)
	if err != nil {
		return nil //nolint:nilerr // nothing to suppress
	}
	reason, immediate := ForEvent(e.Action, e.BounceKind)
	if !immediate {
		if e.EmailRunAt.IsZero() {
			return nil
		}
		qualifies, err := softBounceRun(ctx, s, address)
		if err != nil || !qualifies {
			return err
		}
		reason = suppressionfact.SoftBounceRun
	}
	_, changed, err := add(ctx, bus, s, Entry{Origin: suppressionfact.OriginProvider, Channel: channels.Email, Destination: address.String(), ContactID: e.ContactID, Reason: reason}, observedAt)
	if err != nil || !changed {
		return err
	}
	return bus.PublishIn(ctx, s, &contactevents.EmailSuppressionRecorded{WorkspaceID: s.WorkspaceID(), Email: address.String(), Reason: string(reason), ObservedAt: observedAt})
}

// softBounceRun reads only the recipient's marked Events, ordered by the send time captured at
// intake. A delivery or lift at the very same instant takes precedence over a bounce.
func softBounceRun(ctx context.Context, s *scoped.Scoped, address emailaddress.Address) (bool, error) {
	history := s.Event().Query().Where(event.EmailEQ(address), event.EmailRunAtNotNil())
	latest, err := history.Clone().Where(event.ActionEQ(systemevent.MessageDelivered), events.OnChannel(channels.Email)).
		Order(ent.Desc(event.FieldEmailRunAt)).Select(event.FieldEmailRunAt).First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return false, err
	}
	bounces := history.Where(event.ActionEQ(systemevent.EmailBounced))
	if latest != nil {
		bounces.Where(event.EmailRunAtGT(*latest.EmailRunAt))
	}
	lift, err := s.Suppression().Query().Where(entsuppression.ChannelEQ(channels.Email), entsuppression.DestinationEQ(address.String()), entsuppression.LiftedAtNotNil()).
		Order(ent.Desc(entsuppression.FieldLiftedAt)).Select(entsuppression.FieldLiftedAt).First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return false, err
	}
	if lift != nil {
		bounces.Where(event.EmailRunAtGT(*lift.LiftedAt))
	}

	// Grouping produces no row for an empty run, and computes the span without transferring
	// every delivery fact or imposing a lookback window.
	var runs []struct {
		Action string
		Count  int
		First  time.Time
		Latest time.Time
	}
	err = bounces.GroupBy(event.FieldAction).
		Aggregate(ent.As(ent.Count(), "count"),
			ent.As(ent.Min(event.FieldEmailRunAt), "first"),
			ent.As(ent.Max(event.FieldEmailRunAt), "latest")).
		Scan(ctx, &runs)
	if err != nil || len(runs) == 0 {
		return false, err
	}
	run := runs[0]
	return run.Count >= 5 && run.Latest.Sub(run.First) >= 7*24*time.Hour, nil
}
