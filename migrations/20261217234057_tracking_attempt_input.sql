-- +goose Up
ALTER TABLE "tracking_attempts" ADD COLUMN "event_source_input_id" bigint NULL;
ALTER TABLE "tracking_attempts" ADD CONSTRAINT "tracking_attempts_event_source_inputs_event_source_input" FOREIGN KEY ("workspace_id", "event_source_input_id") REFERENCES "event_source_inputs" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE NO ACTION NOT VALID;

-- +goose Down
ALTER TABLE "tracking_attempts" DROP CONSTRAINT "tracking_attempts_event_source_inputs_event_source_input", DROP COLUMN "event_source_input_id";
