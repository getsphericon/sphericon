-- +goose Up
-- The origin a message's links were built on is the link origin, no longer always the app's.
ALTER TABLE "outbound_messages" RENAME COLUMN "app_origin" TO "link_origin";

-- +goose Down
ALTER TABLE "outbound_messages" RENAME COLUMN "link_origin" TO "app_origin";
