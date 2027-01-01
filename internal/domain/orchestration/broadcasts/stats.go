package broadcasts

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/zonejudgment"
)

// Stats is a Broadcast's delivery figures. They are read from its rows: the audience is its
// recipient rows, how each send ended is its Outbound message (ADR 0015), and engagement is the
// stamps on the message, so the figures cannot drift from what the rows say and are live while the
// Broadcast is still sending. The rows are kept at any age (ADR 0215), so a finished Broadcast's
// figures are read from them too.
type Stats struct {
	// Channel is the Channel of the Broadcast: it decides which figures are reported (Figures).
	// StatsOf leaves it empty; StatsFor sets it.
	Channel channels.Channel
	// Recipients counts the Broadcast's recipient rows.
	Recipients int
	// Sent, Skipped and Failed count the recipients whose message ended that way.
	Sent, Skipped, Failed int
	// Unconfirmed counts the recipients whose message was handed to the provider and never
	// answered (ADR 0245): final, never resent, in no other count.
	Unconfirmed int
	// SkippedBy counts the Skipped ones by their Skipped reason (ADR 0178): they add up to
	// Skipped. A reason none was Skipped for has no entry.
	SkippedBy map[skipreason.Reason]int
	// SingleZone counts the sent messages a Sending window judged by a single zone (ADR 0134): the
	// recipient could be in one zone only.
	SingleZone int
	// Waiting counts the pending recipients whose send waits now, by the cause of its latest
	// Deferral (ADR 0178), while the Broadcast is sending: a finished one has none waiting. A
	// cause none waits for has no entry.
	Waiting map[deferralcause.Cause]int
	// Cancelled counts the recipients of a cancelled Broadcast that have no message (ADR 0150):
	// Cancel left them unsent, and none is created for them afterwards. It is zero on any other
	// Broadcast, and no row is written for them.
	Cancelled int
	// Pending counts the recipients whose send has not ended: no message yet, or one still
	// claimed. It is Recipients less the four above, so a cancelled Broadcast's are only its
	// claims still in flight.
	Pending int
	// Opened and Clicked count the tracked messages with that engagement (ADR 0120): a message
	// sent untracked or whose tracking was withdrawn counts in neither, whatever it still holds.
	// Unsubscribed counts the recipients who unsubscribed through the Broadcast.
	Opened, Clicked, Unsubscribed int
	// Untracked counts the sent messages that are not tracked: sent untracked, or whose tracking
	// was withdrawn since. Sent less Untracked is the tracked messages, the rates' denominator.
	Untracked int
	// LastTrackedSentAt is when the last of the tracked messages was sent, nil while none is: the
	// Revenue per recipient's credit closes an Attribution window after it (ADR 0191).
	LastTrackedSentAt *time.Time
	// Delivered, Undelivered, Bounced and Complained count the messages whose delivery result is
	// stamped (ADR 0053, ADR 0079). They are read from the stamps, never from Events.
	Delivered, Undelivered, Bounced, Complained int
	// Read counts the messages the person read, on a Channel whose provider reports it (WhatsApp,
	// ADR 0079). It is no open, and it may be missing: a person can switch read receipts off.
	Read int
	// HardBounced counts the messages whose bounce was a hard one (ADR 0269): Bounced counts every
	// kind, a Soft bounce and a Sender rejection included, and the Broadcast's hold is judged by this.
	HardBounced int
	// ContentRefused counts SMS texts refused for their content at send time or in a final report.
	ContentRefused int
	// Captured counts the messages that went through a sender delivering nowhere outside (a
	// Test inbox): captured, not delivered. They are stamped delivered too, so a reader
	// can tell them apart from a real delivery.
	Captured int
}

// Figures is the Stats as the Broadcast's Channel reports them (ADR 0080): every Channel reports
// recipients, sent, skipped, failed, pending, clicked, unsubscribed and untracked; opened,
// delivered, undelivered, bounced, complained, captured and single zone, and the rates built on
// them, are nil on a Channel that does not report them, never zero. Only email has an open rate and
// a delivery rate (sent over recipients); only SMS and WhatsApp have a delivered rate (delivered over
// sent), and only WhatsApp counts reads.
type Figures struct {
	Recipients, Sent, Skipped, Failed, Unconfirmed, Cancelled, Pending, Clicked, Unsubscribed, Untracked int

	// SkippedByReason and WaitingByCause name every reason and cause of the closed lists, in
	// their order, one the Stats have none of at zero.
	SkippedByReason []closedset.Count[skipreason.Reason]
	WaitingByCause  []closedset.Count[deferralcause.Cause]

	Opened, Delivered, Undelivered, Bounced, HardBounced, Complained, Captured, SingleZone *int

	ContentRefused, Read *int

	DeliveryRate, DeliveredRate, OpenRate, ClickToOpenRate *float32
	ClickRate, UnsubscribeRate, FailureRate                float32
}

// Figures reads the Stats as the Channel of the Broadcast reports them.
func (st Stats) Figures() Figures {
	f := Figures{
		Recipients: st.Recipients, Sent: st.Sent, Skipped: st.Skipped, Failed: st.Failed, Unconfirmed: st.Unconfirmed,
		Cancelled: st.Cancelled, Pending: st.Pending,
		SkippedByReason: closedset.Counts(skipreason.All(), st.SkippedBy), WaitingByCause: closedset.Counts(deferralcause.All(), st.Waiting),
		Clicked: st.Clicked, Unsubscribed: st.Unsubscribed, Untracked: st.Untracked,
		ClickRate: st.ClickRate(), UnsubscribeRate: st.UnsubscribeRate(), FailureRate: st.FailureRate(),
	}
	// Which figures a Channel reports is decided here, once per Channel.
	switch st.Channel {
	case channels.Email, "": // "": StatsOf, which reads the figures as email's
		// Email reports opens, delivery with bounces and complaints and the delivery rate built
		// on them, and has a Test inbox that captures its messages.
		f.Opened, f.OpenRate, f.ClickToOpenRate = &st.Opened, new(st.OpenRate()), new(st.ClickToOpenRate())
		f.Delivered = &st.Delivered
		f.Bounced, f.HardBounced, f.Complained, f.DeliveryRate = &st.Bounced, &st.HardBounced, &st.Complained, new(st.DeliveryRate())
		f.Captured = &st.Captured
	case channels.SMS:
		// SMS's provider reports a delivery and a message it could not deliver (ADR 0079), and the
		// share of the sent texts delivered is its rate; it reports no opens.
		f.Delivered, f.Undelivered, f.DeliveredRate = &st.Delivered, &st.Undelivered, new(st.DeliveredRate())
		f.ContentRefused = &st.ContentRefused
	case channels.WhatsApp:
		// Meta reports a delivery, a read and a message it did not deliver; a read is not an open.
		f.Delivered, f.Read, f.Undelivered, f.DeliveredRate = &st.Delivered, &st.Read, &st.Undelivered, new(st.DeliveredRate())
	case channels.Telegram: // Telegram gives only the acceptance (Sent), and cannot tell an open.
	}
	// A Sending window holds the Channel's messages, so it reports the sends judged by a single
	// zone (channels.Channel.HasSendingWindow).
	if st.Channel.HasSendingWindow() {
		f.SingleZone = &st.SingleZone
	}
	return f
}

// Processed counts the recipients whose send has ended.
func (st Stats) Processed() int { return st.Recipients - st.Pending }

// Tracked counts the sent messages that are tracked: the denominator of the open and click rates.
func (st Stats) Tracked() int { return st.Sent - st.Untracked }

// OpenRate is the share of tracked messages that were opened, in [0,1].
func (st Stats) OpenRate() float32 { return ratio.Of(st.Opened, st.Tracked()) }

// ClickRate is the share of tracked messages that were clicked, in [0,1].
func (st Stats) ClickRate() float32 { return ratio.Of(st.Clicked, st.Tracked()) }

// DeliveryRate is the share of recipients whose message was sent, in [0,1].
func (st Stats) DeliveryRate() float32 { return ratio.Of(st.Sent, st.Recipients) }

// DeliveredRate is the share of sent messages the provider reported delivered, in [0,1].
func (st Stats) DeliveredRate() float32 { return ratio.Of(st.Delivered, st.Sent) }

// ClickToOpenRate is the share of opened messages that were clicked, in [0,1].
func (st Stats) ClickToOpenRate() float32 { return ratio.Of(st.Clicked, st.Opened) }

// UnsubscribeRate is the share of sent messages whose recipient unsubscribed, in [0,1].
func (st Stats) UnsubscribeRate() float32 { return ratio.Of(st.Unsubscribed, st.Sent) }

// FailureRate is the share of recipients whose send failed, in [0,1].
func (st Stats) FailureRate() float32 { return ratio.Of(st.Failed, st.Recipients) }

// unclaimed matches the recipients no Outbound message was created for: nothing was claimed or
// recorded for them. On a cancelled Broadcast they are the ones Cancel left unsent (ADR 0150).
func unclaimed() predicate.BroadcastRecipient { return withoutMessage("claimed", nil) }

// withoutMessage matches the recipients that have no Outbound message meeting the predicates also
// returns, or none at all when also is nil. alias names the messages in the statement.
func withoutMessage(alias string, also func(m *sql.SelectTable) []*sql.Predicate) predicate.BroadcastRecipient {
	return func(sel *sql.Selector) {
		m := sql.Table(outboundmessage.Table).As(alias)
		// The Workspace leads the index of the messages by recipient.
		where := []*sql.Predicate{
			sql.ColumnsEQ(m.C(outboundmessage.FieldWorkspaceID), sel.C(broadcastrecipient.FieldWorkspaceID)),
			sql.ColumnsEQ(m.C(outboundmessage.FieldBroadcastRecipientID), sel.C(broadcastrecipient.FieldID)),
		}
		if also != nil {
			where = append(where, also(m)...)
		}
		sel.Where(sql.NotExists(sql.Select(m.C(outboundmessage.FieldID)).From(m).Where(sql.And(where...))))
	}
}

// leftUnsent counts unclaimed Recipients and claims a review Hold froze before hand-over.
func leftUnsent() predicate.BroadcastRecipient {
	return broadcastrecipient.Or(unclaimed(), broadcastrecipient.And(
		Pending(), notHandedOver(), broadcastrecipient.HasBroadcastWith(broadcast.Or(broadcast.ContentHeldAtNotNil(), broadcast.BounceHeldAtNotNil())),
	))
}

// Pending matches the recipients whose send has not ended: no Outbound message of theirs has
// left pending. It is the one reading of "this recipient is still to be sent".
func Pending() predicate.BroadcastRecipient {
	return withoutMessage("ended", func(m *sql.SelectTable) []*sql.Predicate {
		return []*sql.Predicate{sql.NEQ(m.C(outboundmessage.FieldDeliveryState), string(deliverystate.Pending))}
	})
}

// StatsFor is StatsOf for the given Broadcasts, each figure set carrying its Broadcast's Channel.
func (m *Module) StatsFor(ctx context.Context, s *scoped.Scoped, bs ...*ent.Broadcast) (map[int64]Stats, error) {
	ids := lo.Map(bs, func(b *ent.Broadcast, _ int) int64 { return b.ID })
	out, err := m.StatsOf(ctx, s, ids...)
	if err != nil {
		return nil, err
	}
	for _, b := range bs {
		st := out[b.ID]
		st.Channel = b.Channel
		out[b.ID] = st
	}
	return out, nil
}

// Earned is what a Broadcast earned: the Orders credited to it and their net revenue in the
// Reporting currency (ADR 0064), and that revenue over its tracked messages (ADR 0191). Only a
// Broadcast's own reads show it (View, Report): no list reads its Orders.
type Earned struct {
	Revenue             orders.Revenue
	RevenuePerRecipient orders.PerRecipient
}

// earned reads what the Broadcast id earned, over the tracked messages its Stats st count.
func (v *Views) earned(ctx context.Context, s *scoped.Scoped, id int64, st Stats) (Earned, error) {
	revenue, err := v.revenues.CreditedToBroadcasts(ctx, s, id)
	if err != nil {
		return Earned{}, err
	}
	tracked := orders.Tracked{Messages: st.Tracked(), LastSentAt: st.LastTrackedSentAt}
	return Earned{Revenue: revenue.Of(id), RevenuePerRecipient: revenue.PerRecipient(tracked, id)}, nil
}

// earnedNothing is earned for a Broadcast that has no credited Orders yet, a draft: no Movement
// is read, only the Reporting currency its empty figures are in.
func (v *Views) earnedNothing(ctx context.Context, s *scoped.Scoped, id int64) (Earned, error) {
	revenue, err := v.revenues.CreditedToBroadcasts(ctx, s)
	if err != nil {
		return Earned{}, err
	}
	return Earned{Revenue: revenue.Of(id), RevenuePerRecipient: revenue.PerRecipient(orders.Tracked{}, id)}, nil
}

// StatsOf reads the figures of the given Broadcasts from their rows, whatever their number and
// their age (ADR 0215). A Broadcast with no rows yet has zero figures. Its revenue is not a figure
// of these: only its own reads show it (Earned, ADR 0191).
func (m *Module) StatsOf(ctx context.Context, s *scoped.Scoped, ids ...int64) (map[int64]Stats, error) {
	return statsOf(ctx, s, narrowed{}, ids)
}

// narrowed restricts the rows the figures are counted over: nothing for a whole Broadcast, the rows
// of one Variant for a Split test's (ADR 0152), so both are counted the same way.
type narrowed struct {
	recipients []predicate.BroadcastRecipient
	messages   []predicate.OutboundMessage
}

// ofVariant narrows the figures to the recipients of the Variant id and their messages.
func ofVariant(id int64) narrowed {
	return narrowed{
		recipients: []predicate.BroadcastRecipient{broadcastrecipient.VariantID(id)},
		messages:   []predicate.OutboundMessage{outboundmessage.HasBroadcastRecipientWith(broadcastrecipient.VariantID(id))},
	}
}

func (n narrowed) recipientsOf(where ...predicate.BroadcastRecipient) []predicate.BroadcastRecipient {
	return append(where, n.recipients...)
}

func (n narrowed) messagesOf(where ...predicate.OutboundMessage) []predicate.OutboundMessage {
	return append(where, n.messages...)
}

// statsOf is StatsOf over the rows of within.
func statsOf(ctx context.Context, s *scoped.Scoped, within narrowed, ids []int64) (map[int64]Stats, error) {
	if len(ids) == 0 {
		return map[int64]Stats{}, nil
	}
	// Each figure is counted into the Broadcast's own Stats, held by pointer so a count is one write.
	out := make(map[int64]*Stats, len(ids))
	for _, id := range ids {
		out[id] = &Stats{}
	}

	var recipients []struct {
		BroadcastID  int64 `json:"broadcast_id"`
		Total        int   `json:"total"`
		Unsubscribed int   `json:"unsubscribed"`
	}
	if err := s.BroadcastRecipient().Query().
		Where(within.recipientsOf(broadcastrecipient.BroadcastIDIn(ids...))...).
		GroupBy(broadcastrecipient.FieldBroadcastID).
		Aggregate(
			ent.As(ent.Count(), "total"),
			aggregates.CountSet(broadcastrecipient.FieldUnsubscribedAt, "unsubscribed"),
		).
		Scan(ctx, &recipients); err != nil {
		return nil, err
	}
	for _, r := range recipients {
		st := out[r.BroadcastID]
		st.Recipients, st.Unsubscribed = r.Total, r.Unsubscribed
	}

	var messages []struct {
		BroadcastID    int64               `json:"broadcast_id"`
		DeliveryState  deliverystate.State `json:"delivery_state"`
		SkippedReason  skipreason.Reason   `json:"skipped_reason"`
		Count          int                 `json:"count"`
		Delivered      int                 `json:"delivered"`
		Undelivered    int                 `json:"undelivered"`
		Bounced        int                 `json:"bounced"`
		ContentRefused int                 `json:"content_refused"`
		HardBounced    int                 `json:"hard_bounced"`
		Complained     int                 `json:"complained"`
		Captured       int                 `json:"captured"`
		SingleZone     int                 `json:"single_zone"`
	}
	if err := s.OutboundMessage().Query().
		Where(within.messagesOf(outboundmessage.BroadcastIDIn(ids...))...).
		GroupBy(outboundmessage.FieldBroadcastID, outboundmessage.FieldDeliveryState, outboundmessage.FieldSkippedReason).
		Aggregate(
			ent.As(ent.Count(), "count"),
			aggregates.CountSet(outboundmessage.FieldDeliveredAt, "delivered"),
			aggregates.CountSet(outboundmessage.FieldUndeliveredAt, "undelivered"),
			aggregates.CountSet(outboundmessage.FieldBouncedAt, "bounced"),
			aggregates.CountSet(outboundmessage.FieldHardBouncedAt, "hard_bounced"),
			aggregates.CountSet(outboundmessage.FieldContentRefusedAt, "content_refused"),
			aggregates.CountSet(outboundmessage.FieldComplainedAt, "complained"),
			aggregates.CountTrue(outboundmessage.FieldCaptured, "captured"),
			aggregates.CountEQ(outboundmessage.FieldWindowZones, string(zonejudgment.OneZone), "single_zone"),
		).
		Scan(ctx, &messages); err != nil {
		return nil, err
	}
	// A state has a row per Skipped reason (ADR 0178), so each figure is a sum over its rows.
	for _, row := range messages {
		st := out[row.BroadcastID]
		st.Delivered += row.Delivered
		st.Undelivered += row.Undelivered
		st.Bounced += row.Bounced
		st.HardBounced += row.HardBounced
		st.ContentRefused += row.ContentRefused
		st.Complained += row.Complained
		st.Captured += row.Captured
		switch row.DeliveryState {
		case deliverystate.Sent:
			st.Sent += row.Count
			st.SingleZone += row.SingleZone
		case deliverystate.Skipped:
			st.Skipped += row.Count
			if st.SkippedBy == nil {
				st.SkippedBy = map[skipreason.Reason]int{}
			}
			st.SkippedBy[row.SkippedReason] += row.Count
		case deliverystate.Failed:
			st.Failed += row.Count
		case deliverystate.Unconfirmed:
			st.Unconfirmed += row.Count
		case deliverystate.Pending:
			// still claimed: not ended, so it stays in Pending
		}
	}
	if err := engagementOf(ctx, s, within, ids, out); err != nil {
		return nil, err
	}
	if err := readsOf(ctx, s, within, ids, out); err != nil {
		return nil, err
	}
	if err := waitingOf(ctx, s, within, ids, out); err != nil {
		return nil, err
	}
	var cancelled []struct {
		BroadcastID int64 `json:"broadcast_id"`
		Count       int   `json:"count"`
	}
	if err := s.BroadcastRecipient().Query().
		Where(within.recipientsOf(
			broadcastrecipient.BroadcastIDIn(ids...),
			broadcastrecipient.HasBroadcastWith(broadcast.SendStateEQ(sendstate.Cancelled)),
			leftUnsent(),
		)...).
		GroupBy(broadcastrecipient.FieldBroadcastID).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &cancelled); err != nil {
		return nil, err
	}
	for _, c := range cancelled {
		st := out[c.BroadcastID]
		st.Cancelled = c.Count
	}
	for _, st := range out {
		st.Pending = max(0, st.Recipients-st.Sent-st.Skipped-st.Failed-st.Unconfirmed-st.Cancelled)
	}
	return lo.MapValues(out, func(st *Stats, _ int64) Stats { return *st }), nil
}

// waitingOf counts into out the given Broadcasts' recipients that wait now, by the cause of their
// latest Deferral (ADR 0178): pending, on a Broadcast still sending. The cause is cleared once a
// recipient's send is decided, and a recipient of a Broadcast that ended waits for nothing, whatever
// its row still holds.
func waitingOf(ctx context.Context, s *scoped.Scoped, within narrowed, ids []int64, out map[int64]*Stats) error {
	var rows []struct {
		BroadcastID int64               `json:"broadcast_id"`
		Cause       deferralcause.Cause `json:"deferral_cause"`
		Count       int                 `json:"count"`
	}
	if err := s.BroadcastRecipient().Query().
		Where(within.recipientsOf(
			broadcastrecipient.BroadcastIDIn(ids...),
			broadcastrecipient.DeferralCauseNotNil(),
			broadcastrecipient.HasBroadcastWith(broadcast.SendStateEQ(sendstate.Sending)),
			Pending(),
		)...).
		GroupBy(broadcastrecipient.FieldBroadcastID, broadcastrecipient.FieldDeferralCause).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &rows); err != nil {
		return err
	}
	for _, row := range rows {
		st := out[row.BroadcastID]
		if st.Waiting == nil {
			st.Waiting = map[deferralcause.Cause]int{}
		}
		st.Waiting[row.Cause] = row.Count
	}
	return nil
}

// readsOf counts into out the given Broadcasts' read messages, and adds to their delivered ones
// those read with no delivery report before the read.
func readsOf(ctx context.Context, s *scoped.Scoped, within narrowed, ids []int64, out map[int64]*Stats) error {
	var rows []struct {
		BroadcastID int64 `sql:"broadcast_id"`
		Read        int   `sql:"read"`
		Unreported  int   `sql:"unreported"`
	}
	if err := s.OutboundMessage().Query().
		Where(within.messagesOf(outboundmessage.BroadcastIDIn(ids...), outboundmessage.ReadAtNotNil())...).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(outboundmessage.FieldBroadcastID))
			sel.AppendSelectAs(sql.Count("*"), "read").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessages.ReadWithoutDeliveryReport()), "unreported").
				GroupBy(sel.C(outboundmessage.FieldBroadcastID))
		}).
		Scan(ctx, &rows); err != nil {
		return err
	}
	for _, row := range rows {
		st := out[row.BroadcastID]
		st.Read = row.Read
		st.Delivered += row.Unreported
	}
	return nil
}

// engagementOf counts into out the given Broadcasts' opened and clicked over their tracked
// messages, their sent messages that are not tracked (ADR 0120) and when the last tracked one was
// sent. "Tracked" is the Outbound message's one definition (outboundmessages.TrackedMessages).
func engagementOf(ctx context.Context, s *scoped.Scoped, within narrowed, ids []int64, out map[int64]*Stats) error {
	var engaged []struct {
		BroadcastID int64 `json:"broadcast_id"`
		Opened      int   `json:"opened"`
		Clicked     int   `json:"clicked"`
	}
	if err := s.OutboundMessage().Query().
		Where(within.messagesOf(outboundmessage.BroadcastIDIn(ids...), outboundmessages.TrackedMessages())...).
		GroupBy(outboundmessage.FieldBroadcastID).
		Aggregate(
			aggregates.CountSet(outboundmessage.FieldOpenedAt, "opened"),
			aggregates.CountSet(outboundmessage.FieldClickedAt, "clicked"),
		).
		Scan(ctx, &engaged); err != nil {
		return err
	}
	for _, row := range engaged {
		st := out[row.BroadcastID]
		st.Opened, st.Clicked = row.Opened, row.Clicked
	}
	var untracked []struct {
		BroadcastID int64 `json:"broadcast_id"`
		Count       int   `json:"count"`
	}
	if err := s.OutboundMessage().Query().
		Where(within.messagesOf(
			outboundmessage.BroadcastIDIn(ids...),
			outboundmessage.DeliveryStateEQ(deliverystate.Sent),
			outboundmessages.UntrackedMessages(),
		)...).
		GroupBy(outboundmessage.FieldBroadcastID).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &untracked); err != nil {
		return err
	}
	for _, row := range untracked {
		st := out[row.BroadcastID]
		st.Untracked = row.Count
	}
	var last []struct {
		BroadcastID int64     `json:"broadcast_id"`
		SentAt      time.Time `json:"sent_at"`
	}
	err := s.OutboundMessage().Query().
		Where(within.messagesOf(
			outboundmessage.BroadcastIDIn(ids...),
			outboundmessage.SentAtNotNil(),
			outboundmessages.SentTracked(),
		)...).
		GroupBy(outboundmessage.FieldBroadcastID).
		Aggregate(ent.As(ent.Max(outboundmessage.FieldSentAt), "sent_at")).
		Scan(ctx, &last)
	if err != nil {
		return err
	}
	for _, row := range last {
		out[row.BroadcastID].LastTrackedSentAt = &row.SentAt
	}
	return nil
}

// VariantFigures are what one Variant of a Split test did (ADR 0152), counted as the Broadcast's
// own figures are: its recipients, their messages and the Orders and Results credited to clicks of
// them. A recipient of the rest that still waits for the Winner is in no Variant's.
type VariantFigures struct {
	Figures
	Earned

	VariantID int64
	// Results is the figure of every Result of the list over the Variant's messages (ADR 0404). No
	// Winner is picked by one and no difference in one is judged: the Split test's verdict reads the
	// winner metric alone.
	Results []workspaceresults.ResultFigure
}

// variantFigures reads the figures of each Variant of b, in their order: none for a Broadcast that
// is no Split test. b is loaded with its Variants.
func (v *Views) variantFigures(ctx context.Context, s *scoped.Scoped, b *ent.Broadcast) ([]VariantFigures, error) {
	if !isSplitTest(b) {
		return []VariantFigures{}, nil
	}
	out := make([]VariantFigures, len(b.Edges.Variants))
	for i, variant := range b.Edges.Variants {
		counted, err := statsOf(ctx, s, ofVariant(variant.ID), []int64{b.ID})
		if err != nil {
			return nil, err
		}
		st := counted[b.ID]
		st.Channel = b.Channel
		revenue, err := v.revenues.CreditedThrough(ctx, s, b.ID, creditedToVariant(s.WorkspaceID(), variant.ID))
		if err != nil {
			return nil, err
		}
		tracked := orders.Tracked{Messages: st.Tracked(), LastSentAt: st.LastTrackedSentAt}
		results, err := v.results.BroadcastFigures(ctx, s, b.ID,
			workspaceresults.BroadcastFiguresInput{Tracked: st.Tracked(), Within: ofVariant(variant.ID).messages})
		if err != nil {
			return nil, err
		}
		out[i] = VariantFigures{
			VariantID: variant.ID, Figures: st.Figures(), Results: results,
			Revenue: revenue.Of(b.ID), RevenuePerRecipient: revenue.PerRecipient(tracked, b.ID),
		}
	}
	return out, nil
}
