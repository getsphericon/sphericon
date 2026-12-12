-- +goose Up
-- modify "erasures" table: a visitor id comes with its namespace (ADR 0236). The earlier ids carried none
-- and are dropped with the column; a row keeps an empty list.
ALTER TABLE "erasures" DROP COLUMN "visitor_ids", ADD COLUMN "visitors" jsonb NOT NULL DEFAULT '[]';
ALTER TABLE "erasures" ALTER COLUMN "visitors" DROP DEFAULT;

-- +goose Down
-- reverse: modify "erasures" table
ALTER TABLE "erasures" DROP COLUMN "visitors", ADD COLUMN "visitor_ids" jsonb NOT NULL DEFAULT '[]';
ALTER TABLE "erasures" ALTER COLUMN "visitor_ids" DROP DEFAULT;
