-- +goose Up
ALTER TABLE "visitors" VALIDATE CONSTRAINT "visitors_event_sources_visitors";

-- +goose Down
SELECT 1;
