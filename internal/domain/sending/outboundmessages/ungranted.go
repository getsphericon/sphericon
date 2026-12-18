package outboundmessages

import (
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The withdrawal by the default (ADR 0120): a Workspace's Engagement tracking default turned to
// dont_track withdraws the tracking of every message already sent to a Destination without a
// granted, and deletes nothing: their Events, stamps and credits stay, the credits marked
// (internal/usecase/trackingwithdrawal, which runs outboundmessagesunchecked's batches).

// UngrantedBatch is how many messages one transaction of the withdrawal by the default takes;
// UngrantedBudget is how many batches one run of its job works, so a run fits the job's timeout
// and the next run continues after the last message it reached.
const (
	UngrantedBatch  = 1000
	UngrantedBudget = 50
)

// WithdrawUngrantedArgs is the job of the withdrawal by the default: every message of the
// Workspace created up to Before, the moment the default was turned to dont_track, to a
// Destination without a granted. A run continues after the message id After. The turn queues it
// in its transaction; each turn queues its own, and running one over messages another withdrew
// withdraws nothing more.
type WithdrawUngrantedArgs struct {
	jobkind.Workspace

	Before time.Time `json:"before"`
	After  int64     `json:"after"`
}

func (WithdrawUngrantedArgs) Kind() string { return "tracking_withdrawal_ungranted" }

// Ungranted selects the messages with a Destination that has no granted on their Channel: the
// effective consent under a dont_track default (engagementtracking.UntrackedWhere), whatever the
// default is now. A Destination that refused has no granted either. A message rendered once for
// several Destinations (a Telegram message to a Contact's chats) is selected when any of them has
// none, as the recorder records its hits only while every one consents.
func (m *Module) Ungranted() predicate.OutboundMessage {
	chs := lo.Keys(m.channels)
	slices.Sort(chs)
	return outboundmessage.Or(lo.Map(chs, func(ch channels.Channel, _ int) predicate.OutboundMessage {
		return outboundmessage.And(outboundmessage.ChannelEQ(ch), outboundmessage.Or(
			predicate.OutboundMessage(engagementtracking.UntrackedWhere(ch, engagementtracking.DontTrack, outboundmessage.FieldDestination)),
			predicate.OutboundMessage(engagementtracking.UntrackedAmongWhere(ch, engagementtracking.DontTrack, outboundmessage.FieldDestinations)),
		))
	})...)
}
