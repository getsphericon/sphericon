package broadcasts

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastfigure"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/closedset"
	"github.com/getsphericon/sphericon/internal/kernel/deferralcause"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
)

// Stats is a Broadcast's delivery figures. They are read from its rows: the audience is its
// recipient rows, how each send ended is its Outbound message (ADR 0015), and engagement is the
// stamps on the message, so the figures cannot drift from what the rows say and are live while the
// Broadcast is still sending. Once message retention freezes a finished Broadcast (ADR 0143), they
// are its BroadcastFigure, written once before its rows go.
type Stats struct {
	// Channel is the Channel of the Broadcast: it decides which figures are reported (Figures).
	// StatsOf leaves it empty; StatsFor sets it.
	Channel channels.Channel
	// Recipients counts the Broadcast's recipient rows.
	Recipients int
	// Sent, Skipped and Failed count the recipients whose message ended that way.
	Sent, Skipped, Failed int
	// SkippedBy counts the Skipped ones by their Skipped reason (ADR 0178): they add up to
	// Skipped. A reason none was Skipped for has no entry.
	SkippedBy map[skipreason.Reason]int
	// SingleZone counts the sent messages a Sending window judged by a single zone (ADR 0134): the
	// recipient could be in one zone only.
	SingleZone int
	// Waiting counts the pending recipients whose send waits now, by the cause of its latest
	// Deferral (ADR 0178), while the Broadcast is sending: a finished one has none waiting, so
	// nothing of it is frozen. A cause none waits for has no entry.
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
	// stamped (ADR 0053, ADR 0079). They are read from the stamps, never from Events, so they
	// outlive retention.
	Delivered, Undelivered, Bounced, Complained int
	// Captured counts the messages that went through a sender delivering nowhere outside (a
	// Test inbox): captured, not delivered. They are stamped delivered too, so a reader
	// can tell them apart from a real delivery.
	Captured int
}

// Figures is the Stats as the Broadcast's Channel reports them (ADR 0080): every Channel reports
// recipients, sent, skipped, failed, pending, clicked, unsubscribed and untracked; opened,
// delivered, undelivered, bounced, complained, captured and single zone, and the rates built on
// them, are nil on a Channel that does not report them, never zero. Only email has an open rate and
// a delivery rate (sent over recipients); only SMS has a delivered rate (delivered over sent).
type Figures struct {
	Recipients, Sent, Skipped, Failed, Cancelled, Pending, Clicked, Unsubscribed, Untracked int

	// SkippedByReason and WaitingByCause name every reason and cause of the closed lists, in
	// their order, one the Stats have none of at zero.
	SkippedByReason []closedset.Count[skipreason.Reason]
	WaitingByCause  []closedset.Count[deferralcause.Cause]

	Opened, Delivered, Undelivered, Bounced, Complained, Captured, SingleZone *int

	DeliveryRate, DeliveredRate, OpenRate, ClickToOpenRate *float32
	ClickRate, UnsubscribeRate, FailureRate                float32
}

// Figures reads the Stats as the Channel of the Broadcast reports them.
func (st Stats) Figures() Figures {
	f := Figures{
		Recipients: st.Recipients, Sent: st.Sent, Skipped: st.Skipped, Failed: st.Failed,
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
		f.Bounced, f.Complained, f.DeliveryRate = &st.Bounced, &st.Complained, new(st.DeliveryRate())
		f.Captured = &st.Captured
	case channels.SMS:
		// SMS's provider reports a delivery and a message it could not deliver (ADR 0079), and the
		// share of the sent texts delivered is its rate; it reports no opens.
		f.Delivered, f.Undelivered, f.DeliveredRate = &st.Delivered, &st.Undelivered, new(st.DeliveredRate())
	case channels.Telegram: // Telegram gives only the acceptance (Sent), and cannot tell an open.
	}
	// A Sending window holds the Channel's messages, so it reports the sends judged by a single
	// zone (workspaces.HasSendingWindow).
	if workspaces.HasSendingWindow(st.Channel) {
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
func unclaimed() predicate.BroadcastRecipient {
	return func(sel *sql.Selector) {
		m := sql.Table(outboundmessage.Table).As("claimed")
		sel.Where(sql.NotExists(
			sql.Select(m.C(outboundmessage.FieldID)).From(m).Where(
				sql.ColumnsEQ(m.C(outboundmessage.FieldBroadcastRecipientID), sel.C(broadcastrecipient.FieldID)),
			),
		))
	}
}

// Pending matches the recipients whose send has not ended: no Outbound message of theirs has
// left pending. It is the one reading of "this recipient is still to be sent".
func Pending() predicate.BroadcastRecipient {
	return func(sel *sql.Selector) {
		m := sql.Table(outboundmessage.Table).As("ended")
		sel.Where(sql.NotExists(
			sql.Select(m.C(outboundmessage.FieldID)).From(m).Where(sql.And(
				sql.ColumnsEQ(m.C(outboundmessage.FieldBroadcastRecipientID), sel.C(broadcastrecipient.FieldID)),
				sql.NEQ(m.C(outboundmessage.FieldStatus), string(outboundmessage.StatusPending)),
			)),
		))
	}
}

// pendingOfSending counts the recipients the Workspace's sending Broadcasts, held ones aside, still
// have to send: what they draw from the Send cap bucket before a Broadcast that has yet to start.
func (m *Module) pendingOfSending(ctx context.Context, s *ent.Scoped) (int, error) {
	return s.BroadcastRecipient().Query().
		Where(Pending(), broadcastrecipient.HasBroadcastWith(broadcast.StatusEQ(broadcast.StatusSending), broadcast.HoldReasonIsNil())).
		Count(ctx)
}

// StatsFor is StatsOf for the given Broadcasts, each figure set carrying its Broadcast's Channel.
func (m *Module) StatsFor(ctx context.Context, s *ent.Scoped, bs ...*ent.Broadcast) (map[int64]Stats, error) {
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

// StatsOf reads the figures of the given Broadcasts, whatever their number: a frozen Broadcast's
// from its BroadcastFigure and nothing live, the others' in two grouped queries over their rows.
// A Broadcast with no rows yet has zero figures. Its revenue is not a figure of these: only its own
// reads show it (Earned, ADR 0191).
func (m *Module) StatsOf(ctx context.Context, s *ent.Scoped, ids ...int64) (map[int64]Stats, error) {
	if len(ids) == 0 {
		return map[int64]Stats{}, nil
	}
	frozen, err := s.BroadcastFigure().Query().Where(broadcastfigure.BroadcastIDIn(ids...)).WithSkips().All(ctx)
	if err != nil {
		return nil, err
	}
	isFrozen := lo.SliceToMap(frozen, func(f *ent.BroadcastFigure) (int64, bool) { return f.BroadcastID, true })
	live := lo.Reject(ids, func(id int64, _ int) bool { return isFrozen[id] })
	out, err := m.RowStatsOf(ctx, s, live...)
	if err != nil {
		return nil, err
	}
	for _, f := range frozen {
		out[f.BroadcastID] = frozenStats(f)
	}
	return out, nil
}

// Earned is what a Broadcast earned: the Orders credited to it and their net revenue in the
// Reporting currency (ADR 0064), and that revenue over its tracked messages (ADR 0191), live or
// frozen alike. Only a Broadcast's own reads show it (View, Report): no list reads its Orders.
type Earned struct {
	Revenue             orders.Revenue
	RevenuePerRecipient orders.PerRecipient
}

// earned reads what the Broadcast id earned, over the tracked messages its Stats st count.
func (m *Module) earned(ctx context.Context, s *ent.Scoped, id int64, st Stats) (Earned, error) {
	revenue, err := m.revenues.CreditedToBroadcasts(ctx, s, id)
	if err != nil {
		return Earned{}, err
	}
	tracked := orders.Tracked{Messages: st.Tracked(), LastSentAt: st.LastTrackedSentAt}
	return Earned{Revenue: revenue.Of(id), RevenuePerRecipient: revenue.PerRecipient(tracked, id)}, nil
}

// Frozen sets every count of the Stats on the create of a Broadcast's frozen figures row (ADR
// 0143), and Skips makes the rows of its skips by reason, for the figures row written: Channel is
// not stored. frozenStats reads them back; the three are the one mapping between Stats and
// BroadcastFigure, kept side by side.
func (st Stats) Frozen(c *ent.BroadcastFigureScopedCreate) *ent.BroadcastFigureScopedCreate {
	return c.
		SetRecipients(st.Recipients).SetUnsubscribed(st.Unsubscribed).
		SetSent(st.Sent).SetSkipped(st.Skipped).SetFailed(st.Failed).SetCancelled(st.Cancelled).SetPending(st.Pending).
		SetDelivered(st.Delivered).SetUndelivered(st.Undelivered).
		SetBounced(st.Bounced).SetComplained(st.Complained).
		SetOpened(st.Opened).SetClicked(st.Clicked).SetUntracked(st.Untracked).SetCaptured(st.Captured).
		SetSingleZone(st.SingleZone).SetNillableLastTrackedSentAt(st.LastTrackedSentAt)
}

// Skips is the create of a row per reason the Stats skipped any for, of the figures row figureID.
func (st Stats) Skips(s *ent.Scoped, figureID int64) *ent.BroadcastFigureSkipScopedCreateBulk {
	return s.BroadcastFigureSkip().CreateBulk(lo.FilterMap(skipreason.All(), func(r skipreason.Reason, _ int) (*ent.BroadcastFigureSkipScopedCreate, bool) {
		return s.BroadcastFigureSkip().Create().SetFigureID(figureID).SetReason(r).SetCount(st.SkippedBy[r]), st.SkippedBy[r] > 0
	})...)
}

// frozenStats is the Stats a frozen figures row keeps, Frozen and Skips read back.
func frozenStats(f *ent.BroadcastFigure) Stats {
	skippedBy := lo.SliceToMap(f.Edges.Skips, func(k *ent.BroadcastFigureSkip) (skipreason.Reason, int) { return k.Reason, k.Count })
	return Stats{
		Recipients: f.Recipients, Unsubscribed: f.Unsubscribed,
		Sent: f.Sent, Skipped: f.Skipped, Failed: f.Failed, Cancelled: f.Cancelled, Pending: f.Pending,
		Delivered: f.Delivered, Undelivered: f.Undelivered, Bounced: f.Bounced, Complained: f.Complained,
		Opened: f.Opened, Clicked: f.Clicked, Untracked: f.Untracked, Captured: f.Captured,
		SingleZone: f.SingleZone, LastTrackedSentAt: f.LastTrackedSentAt,
		SkippedBy: counted(skippedBy),
	}
}

// counted is the counts of by above zero, nil when none is: what the grouped count of the rows
// gives, so a frozen row reads back the Stats it was frozen from.
func counted[K comparable](by map[K]int) map[K]int {
	out := lo.OmitByValues(by, []int{0})
	if len(out) == 0 {
		return nil
	}
	return out
}

// RowStatsOf counts the given Broadcasts' figures from their rows, whether or not
// they are frozen: what message retention freezes (ADR 0143).
func (m *Module) RowStatsOf(ctx context.Context, s *ent.Scoped, ids ...int64) (map[int64]Stats, error) {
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
		Where(broadcastrecipient.BroadcastIDIn(ids...)).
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
		BroadcastID int64                  `json:"broadcast_id"`
		Status      outboundmessage.Status `json:"status"`
		Count       int                    `json:"count"`
		Delivered   int                    `json:"delivered"`
		Undelivered int                    `json:"undelivered"`
		Bounced     int                    `json:"bounced"`
		Complained  int                    `json:"complained"`
		Captured    int                    `json:"captured"`
		SingleZone  int                    `json:"single_zone"`
	}
	if err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastIDIn(ids...)).
		GroupBy(outboundmessage.FieldBroadcastID, outboundmessage.FieldStatus).
		Aggregate(
			ent.As(ent.Count(), "count"),
			aggregates.CountSet(outboundmessage.FieldDeliveredAt, "delivered"),
			aggregates.CountSet(outboundmessage.FieldUndeliveredAt, "undelivered"),
			aggregates.CountSet(outboundmessage.FieldBouncedAt, "bounced"),
			aggregates.CountSet(outboundmessage.FieldComplainedAt, "complained"),
			aggregates.CountTrue(outboundmessage.FieldCaptured, "captured"),
			aggregates.CountEQ(outboundmessage.FieldWindowZones, string(outboundmessage.WindowZonesOneZone), "single_zone"),
		).
		Scan(ctx, &messages); err != nil {
		return nil, err
	}
	for _, row := range messages {
		st := out[row.BroadcastID]
		st.Delivered += row.Delivered
		st.Undelivered += row.Undelivered
		st.Bounced += row.Bounced
		st.Complained += row.Complained
		st.Captured += row.Captured
		switch row.Status {
		case outboundmessage.StatusSent:
			st.Sent, st.SingleZone = row.Count, row.SingleZone
		case outboundmessage.StatusSkipped:
			st.Skipped = row.Count
		case outboundmessage.StatusFailed:
			st.Failed = row.Count
		case outboundmessage.StatusPending:
			// still claimed: not ended, so it stays in Pending
		}
	}
	if err := engagementOf(ctx, s, ids, out); err != nil {
		return nil, err
	}
	if err := skippedByReasonOf(ctx, s, ids, out); err != nil {
		return nil, err
	}
	if err := waitingOf(ctx, s, ids, out); err != nil {
		return nil, err
	}
	var cancelled []struct {
		BroadcastID int64 `json:"broadcast_id"`
		Count       int   `json:"count"`
	}
	if err := s.BroadcastRecipient().Query().
		Where(
			broadcastrecipient.BroadcastIDIn(ids...),
			broadcastrecipient.HasBroadcastWith(broadcast.StatusEQ(broadcast.StatusCancelled)),
			unclaimed(),
		).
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
		st.Pending = max(0, st.Recipients-st.Sent-st.Skipped-st.Failed-st.Cancelled)
	}
	return lo.MapValues(out, func(st *Stats, _ int64) Stats { return *st }), nil
}

// skippedByReasonOf counts into out the given Broadcasts' Skipped messages by their Skipped reason
// (ADR 0178).
func skippedByReasonOf(ctx context.Context, s *ent.Scoped, ids []int64, out map[int64]*Stats) error {
	var rows []struct {
		BroadcastID int64             `json:"broadcast_id"`
		Reason      skipreason.Reason `json:"skipped_reason"`
		Count       int               `json:"count"`
	}
	if err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastIDIn(ids...), outboundmessage.StatusEQ(outboundmessage.StatusSkipped)).
		GroupBy(outboundmessage.FieldBroadcastID, outboundmessage.FieldSkippedReason).
		Aggregate(ent.As(ent.Count(), "count")).
		Scan(ctx, &rows); err != nil {
		return err
	}
	for _, row := range rows {
		st := out[row.BroadcastID]
		if st.SkippedBy == nil {
			st.SkippedBy = map[skipreason.Reason]int{}
		}
		st.SkippedBy[row.Reason] = row.Count
	}
	return nil
}

// waitingOf counts into out the given Broadcasts' recipients that wait now, by the cause of their
// latest Deferral (ADR 0178): pending, on a Broadcast still sending. The cause is cleared once a
// recipient's send is decided, and a recipient of a Broadcast that ended waits for nothing, whatever
// its row still holds.
func waitingOf(ctx context.Context, s *ent.Scoped, ids []int64, out map[int64]*Stats) error {
	var rows []struct {
		BroadcastID int64               `json:"broadcast_id"`
		Cause       deferralcause.Cause `json:"deferral_cause"`
		Count       int                 `json:"count"`
	}
	if err := s.BroadcastRecipient().Query().
		Where(
			broadcastrecipient.BroadcastIDIn(ids...),
			broadcastrecipient.DeferralCauseNotNil(),
			broadcastrecipient.HasBroadcastWith(broadcast.StatusEQ(broadcast.StatusSending)),
			Pending(),
		).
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

// engagementOf counts into out the given Broadcasts' opened and clicked over their tracked
// messages, their sent messages that are not tracked (ADR 0120) and when the last tracked one was
// sent. "Tracked" is the Outbound message's one definition (outboundmessages.TrackedMessages).
func engagementOf(ctx context.Context, s *ent.Scoped, ids []int64, out map[int64]*Stats) error {
	var engaged []struct {
		BroadcastID int64 `json:"broadcast_id"`
		Opened      int   `json:"opened"`
		Clicked     int   `json:"clicked"`
	}
	if err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastIDIn(ids...), outboundmessages.TrackedMessages()).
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
		Where(
			outboundmessage.BroadcastIDIn(ids...),
			outboundmessage.StatusEQ(outboundmessage.StatusSent),
			outboundmessages.UntrackedMessages(),
		).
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
		Where(
			outboundmessage.BroadcastIDIn(ids...),
			outboundmessage.SentAtNotNil(),
			outboundmessages.SentTracked(),
		).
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

// The unique constraints of a Broadcast's frozen figures and their skips (ADR 0106): no client can
// break them.
var _ = db.Declare(
	db.Fault("broadcast_figures_workspace_id_broadcast_id",
		"broadcastsunchecked.Module.Freeze writes the one row ON CONFLICT DO NOTHING, so a prune run again keeps the figures it froze first"),
	db.Fault("broadcast_figure_skips_workspace_figure_reason",
		"broadcastsunchecked.Module.Freeze writes a row per reason, once, with the figures row it inserted"),
)
