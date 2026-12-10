-- +goose Up
-- modify "contacts" table
ALTER TABLE "contacts" ADD COLUMN "activity_user_id" bigint NULL;

-- +goose Down
-- reverse: modify "contacts" table
ALTER TABLE "contacts" DROP COLUMN "activity_user_id";
