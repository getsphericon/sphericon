-- +goose Up
ALTER TABLE "visitors" VALIDATE CONSTRAINT "visitors_event_sources_visitors";
ALTER TABLE "events" VALIDATE CONSTRAINT "events_event_sources_event_source";
ALTER TABLE "tracking_attempts" VALIDATE CONSTRAINT "tracking_attempts_event_sources_event_source";

-- +goose Down
SELECT 1;
