package broadcasts

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// InTopics returns the kept Broadcasts of each of the Topics (ADR 0276), keyed by the Topic's id, in id
// order: what a Topic's page lists. A Topic with none is not a key. Only the id, name, Channel, send
// state and Topic are read.
func (m *Module) InTopics(ctx context.Context, s *scoped.Scoped, topicIDs []int64) (map[int64][]*ent.Broadcast, error) {
	if len(topicIDs) == 0 {
		return map[int64][]*ent.Broadcast{}, nil
	}
	rows, err := s.Broadcast().Query().
		Where(broadcast.TopicIDIn(topicIDs...)).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldChannel, broadcast.FieldSendState, broadcast.FieldTopicID).
		Order(ent.Asc(broadcast.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.GroupBy(rows, func(b *ent.Broadcast) int64 { return *b.TopicID }), nil
}
