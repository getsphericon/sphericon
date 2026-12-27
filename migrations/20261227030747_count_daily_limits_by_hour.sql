-- +goose Up
-- modify "connection_limiters" table
ALTER TABLE "connection_limiters" ADD COLUMN "sent_by_hour" jsonb NULL;
-- modify "send_cap_limiters" table
ALTER TABLE "send_cap_limiters" ALTER COLUMN "refilled_at" DROP NOT NULL, ADD COLUMN "sent_by_hour" jsonb NULL;

-- +goose Down
-- reverse: modify "send_cap_limiters" table
ALTER TABLE "send_cap_limiters" DROP COLUMN "sent_by_hour", ALTER COLUMN "refilled_at" SET NOT NULL;
-- reverse: modify "connection_limiters" table
ALTER TABLE "connection_limiters" DROP COLUMN "sent_by_hour";
