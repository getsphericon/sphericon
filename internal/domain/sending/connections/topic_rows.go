package connections

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// What the app keeps of each topic subscription of a Connection (ADR 0350) lives in the
// subscription's own row. A row is made and deleted under the Workspace lock.

var _ = db.Declare(
	db.Fault("connectiontopicsubscription_workspace_id_connection_id_topic_id", "a subscription's row is read and made under the Workspace lock"),
	db.Fault("connection_topic_subscriptions_callback_key_key", "a callback key is random (credentials.GenerateIngestKey)"),
	db.Fault("connections_reception_key_key", "a reception key is random (credentials.GenerateIngestKey)"),
)

// topicRow is the stored row of a Connection's subscription of topic, nil when there is none.
func topicRow(ctx context.Context, s *scoped.Scoped, connectionID int64, topic string) (*ent.ConnectionTopicSubscription, error) {
	row, err := s.ConnectionTopicSubscription().Query().
		Where(connectiontopicsubscription.ConnectionID(connectionID), connectiontopicsubscription.TopicID(topic)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return row, err
}

// topicRows are the Connection's subscriptions, by topic.
func topicRows(ctx context.Context, s *scoped.Scoped, connectionID int64) (map[string]*ent.ConnectionTopicSubscription, error) {
	rows, err := s.ConnectionTopicSubscription().Query().Where(connectiontopicsubscription.ConnectionID(connectionID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.KeyBy(rows, func(row *ent.ConnectionTopicSubscription) string { return row.TopicID }), nil
}

// topicSubscriptionsInUse tells whether the Provider holds, or may hold, a registration of any
// topic of the Connection.
func topicSubscriptionsInUse(ctx context.Context, s *scoped.Scoped, connectionID int64) (bool, error) {
	return s.ConnectionTopicSubscription().Query().Where(connectiontopicsubscription.ConnectionID(connectionID)).Exist(ctx)
}
