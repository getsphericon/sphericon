package auditentries

import (
	"context"
	"strconv"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// PreviouslyScheduledBroadcasts returns Broadcast IDs with retained scheduling or
// unscheduling evidence. Startup uses historical evidence even if the license has changed.
func (l *Log) PreviouslyScheduledBroadcasts(ctx context.Context, s *ent.Scoped) ([]int64, error) {
	// Unscheduling returns a Broadcast to draft and clears its schedule. When the Audit log
	// retained either side of that transition it can still prove the Broadcast was scheduled.
	targets, err := s.AuditEntry().Query().
		Where(auditentry.TargetType(broadcast.Label), auditentry.ActionEQ("broadcast.update"), auditentry.TargetIDNotNil(), func(sel *sql.Selector) {
			sel.Where(sql.Or(
				sqljson.ValueEQ(auditentry.FieldDiff, string(sendstate.SendStateScheduled), sqljson.Path(broadcast.FieldSendState, events.DiffTo)),
				sqljson.ValueEQ(auditentry.FieldDiff, string(sendstate.SendStateScheduled), sqljson.Path(broadcast.FieldSendState, events.DiffFrom)),
			))
		}).
		Unique(true).Select(auditentry.FieldTargetID).Strings(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(targets))
	for _, target := range targets {
		if id, err := strconv.ParseInt(target, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}
