-- +goose Up
-- modify "holds" table
ALTER TABLE "holds" ADD COLUMN "reactivated_at" timestamptz NULL;

-- +goose Down
-- reverse: modify "holds" table
ALTER TABLE "holds" DROP COLUMN "reactivated_at";
