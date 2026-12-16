-- +goose Up
-- modify "automations" table
ALTER TABLE "automations" ADD CONSTRAINT "automations_topics_topic" FOREIGN KEY ("workspace_id", "topic_id") REFERENCES "topics" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
-- reverse: modify "automations" table
ALTER TABLE "automations" DROP CONSTRAINT "automations_topics_topic";
