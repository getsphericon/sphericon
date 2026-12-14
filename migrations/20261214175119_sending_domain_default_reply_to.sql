-- +goose Up
-- modify "sending_domains" table
ALTER TABLE "sending_domains" ADD COLUMN "default_reply_to" character varying NULL;

-- +goose Down
-- reverse: modify "sending_domains" table
ALTER TABLE "sending_domains" DROP COLUMN "default_reply_to";
