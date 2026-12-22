-- +goose Up
-- modify "onsite_form_daily_figures" table
ALTER TABLE "onsite_form_daily_figures" ADD COLUMN "spam" bigint NOT NULL DEFAULT 0;

-- +goose Down
-- reverse: modify "onsite_form_daily_figures" table
ALTER TABLE "onsite_form_daily_figures" DROP COLUMN "spam";
