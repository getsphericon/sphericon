-- +goose Up
-- modify "ad_audiences" table
ALTER TABLE "ad_audiences" ADD COLUMN "progress" text NULL;

-- +goose Down
-- reverse: modify "ad_audiences" table
ALTER TABLE "ad_audiences" DROP COLUMN "progress";
