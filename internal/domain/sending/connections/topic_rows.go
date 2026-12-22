package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// What the app keeps of each topic subscription of a Connection (ADR 0350) lives in the
// subscription's own row. A row is made and deleted under the Workspace lock.

var _ = db.Declare(
	db.Fault("connectiontopicsubscription_workspace_id_connection_id_topic_id", "a subscription's row is read and made under the Workspace lock"),
)

// topicCallback is the sealed part of a subscription: its key and the address built over it.
type topicCallback struct {
	Key string
	URL string
}

func openTopicCallback(cipher *secrets.Cipher, row *ent.ConnectionTopicSubscription) (topicCallback, error) {
	return secrets.OpenJSON[topicCallback](cipher, row.CallbackEncrypted)
}

// topicRow is the stored row of a Connection's subscription of topic, nil when there is none.
func topicRow(ctx context.Context, s *ent.Scoped, connectionID int64, topic string) (*ent.ConnectionTopicSubscription, error) {
	row, err := s.ConnectionTopicSubscription().Query().
		Where(connectiontopicsubscription.ConnectionID(connectionID), connectiontopicsubscription.TopicID(topic)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return row, err
}

// topicRows are the Connection's subscriptions, by topic.
func topicRows(ctx context.Context, s *ent.Scoped, connectionID int64) (map[string]*ent.ConnectionTopicSubscription, error) {
	rows, err := s.ConnectionTopicSubscription().Query().Where(connectiontopicsubscription.ConnectionID(connectionID)).All(ctx)
	if err != nil {
		return nil, err
	}
	byTopic := make(map[string]*ent.ConnectionTopicSubscription, len(rows))
	for _, row := range rows {
		byTopic[row.TopicID] = row
	}
	return byTopic, nil
}

// topicSubscriptionsInUse tells whether the Provider holds, or may hold, a registration of any
// topic of the Connection.
func topicSubscriptionsInUse(ctx context.Context, s *ent.Scoped, connectionID int64) (bool, error) {
	return s.ConnectionTopicSubscription().Query().Where(connectiontopicsubscription.ConnectionID(connectionID)).Exist(ctx)
}
