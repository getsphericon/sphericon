-- +goose Up
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD CONSTRAINT "broadcasts_topics_topic" FOREIGN KEY ("workspace_id", "topic_id") REFERENCES "topics" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP CONSTRAINT "broadcasts_topics_topic";
