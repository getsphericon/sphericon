package outboundmessages

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// SubjectsOf is the subject each of the Events' emails kept, by Outbound message id: the one the
// recipient received, merge tags filled. An Event that names no message (events.OutboundMessageID),
// or whose message kept no subject (erased with the Contact), has no entry.
func (m *Messages) SubjectsOf(ctx context.Context, s *scoped.Scoped, evs []*ent.Event) (map[int64]string, error) {
	ids := lo.FilterMap(evs, func(e *ent.Event, _ int) (int64, bool) { return events.OutboundMessageID(e) })
	subjects := map[int64]string{}
	if len(ids) == 0 {
		return subjects, nil
	}
	rows, err := s.OutboundMessage().Query().
		Where(outboundmessage.IDIn(ids...), outboundmessage.SubjectNotNil()).
		Select(outboundmessage.FieldID, outboundmessage.FieldSubject).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		subjects[r.ID] = *r.Subject
	}
	return subjects, nil
}
