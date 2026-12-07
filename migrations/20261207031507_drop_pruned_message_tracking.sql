-- +goose Up
-- No Outbound message is deleted by age any more (ADR 0215), so no machine open needs a copy of
-- its deleted message's tracking.
ALTER TABLE "events" DROP COLUMN "pruned_message_tracking";

-- +goose Down
-- reverse: modify "events" table
ALTER TABLE "events" ADD COLUMN "pruned_message_tracking" character varying NULL;
