-- +goose Up
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ALTER COLUMN "channel" DROP DEFAULT;

-- +goose Down
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" ALTER COLUMN "channel" SET DEFAULT 'email';
