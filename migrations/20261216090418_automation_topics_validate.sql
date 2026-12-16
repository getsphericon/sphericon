-- +goose NO TRANSACTION
-- +goose Up
-- validate the Topic key the previous migration added NOT VALID
ALTER TABLE "automations" VALIDATE CONSTRAINT "automations_topics_topic";

-- +goose Down
-- validation has no reverse
