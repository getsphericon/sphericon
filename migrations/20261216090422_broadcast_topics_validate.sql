-- +goose NO TRANSACTION
-- +goose Up
-- validate the Topic key the previous migration added NOT VALID
ALTER TABLE "broadcasts" VALIDATE CONSTRAINT "broadcasts_topics_topic";

-- +goose Down
-- validation has no reverse
