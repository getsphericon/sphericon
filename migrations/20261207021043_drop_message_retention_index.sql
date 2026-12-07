-- +goose NO TRANSACTION
-- +goose Up
-- Drops, concurrently, the index message retention read each kind's oldest messages by: messages
-- are kept at any age (ADR 0215), and nothing else reads them across Workspaces by age.
DROP INDEX CONCURRENTLY "outbound_messages_kind_created_at";

-- +goose Down
CREATE INDEX CONCURRENTLY "outbound_messages_kind_created_at" ON "outbound_messages" ("kind", "created_at");
