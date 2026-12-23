-- +goose Up
-- modify "connection_import_streams" table
ALTER TABLE "connection_import_streams" ADD COLUMN "display_name" character varying NOT NULL DEFAULT '';
ALTER TABLE "connection_import_streams" ALTER COLUMN "display_name" DROP DEFAULT;
-- modify "connection_topic_subscriptions" table
ALTER TABLE "connection_topic_subscriptions" ADD COLUMN "display_name" character varying NOT NULL DEFAULT '';
ALTER TABLE "connection_topic_subscriptions" ALTER COLUMN "display_name" DROP DEFAULT;

-- +goose Down
-- reverse: modify "connection_topic_subscriptions" table
ALTER TABLE "connection_topic_subscriptions" DROP COLUMN "display_name";
-- reverse: modify "connection_import_streams" table
ALTER TABLE "connection_import_streams" DROP COLUMN "display_name";
