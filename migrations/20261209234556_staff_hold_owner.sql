-- +goose Up
-- modify "holds" table
ALTER TABLE "holds" ADD COLUMN "staff_member_id" bigint NULL;

-- +goose Down
-- reverse: modify "holds" table
ALTER TABLE "holds" DROP COLUMN "staff_member_id";
