-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY "connection_topic_subscriptions_callback_key_key" ON "connection_topic_subscriptions" ("callback_key");
CREATE UNIQUE INDEX CONCURRENTLY "connections_reception_key_key" ON "connections" ("reception_key");

-- +goose Down
DROP INDEX CONCURRENTLY "connections_reception_key_key";
DROP INDEX CONCURRENTLY "connection_topic_subscriptions_callback_key_key";
