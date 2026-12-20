-- +goose NO TRANSACTION
-- +goose Up
-- create index "membership_deactivated_by" to table: "memberships"
CREATE INDEX CONCURRENTLY "membership_deactivated_by" ON "memberships" ("deactivated_by");
-- validate the key the previous migration added NOT VALID
ALTER TABLE "memberships" VALIDATE CONSTRAINT "memberships_users_deactivator";

-- +goose Down
-- reverse: create index "membership_deactivated_by" to table: "memberships"
DROP INDEX CONCURRENTLY "membership_deactivated_by";
-- validation has no reverse
SELECT 1;
