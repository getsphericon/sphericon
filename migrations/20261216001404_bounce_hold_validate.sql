-- +goose NO TRANSACTION
-- +goose Up
-- create index "broadcast_bounces_accepted_by" to table: "broadcasts"
CREATE INDEX CONCURRENTLY "broadcast_bounces_accepted_by" ON "broadcasts" ("bounces_accepted_by");
-- validate the key the previous migration added NOT VALID
ALTER TABLE "broadcasts" VALIDATE CONSTRAINT "broadcasts_users_bounces_accepter";

-- +goose Down
-- validation has no reverse
SELECT 1;
-- reverse: create index "broadcast_bounces_accepted_by" to table: "broadcasts"
DROP INDEX CONCURRENTLY "broadcast_bounces_accepted_by";
