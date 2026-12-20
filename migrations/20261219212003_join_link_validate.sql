-- +goose NO TRANSACTION
-- +goose Up
-- create index "pendingsignup_join_link_id" to table: "pending_signups"
CREATE INDEX CONCURRENTLY "pendingsignup_join_link_id" ON "pending_signups" ("join_link_id");
-- create index "user_pending_join_link_id" to table: "users"
CREATE INDEX CONCURRENTLY "user_pending_join_link_id" ON "users" ("pending_join_link_id");
-- validate the keys the previous migration added NOT VALID
ALTER TABLE "pending_signups" VALIDATE CONSTRAINT "pending_signups_join_links_pending_signups";
ALTER TABLE "users" VALIDATE CONSTRAINT "users_join_links_pending_users";

-- +goose Down
-- reverse: create index "user_pending_join_link_id" to table: "users"
DROP INDEX CONCURRENTLY "user_pending_join_link_id";
-- reverse: create index "pendingsignup_join_link_id" to table: "pending_signups"
DROP INDEX CONCURRENTLY "pendingsignup_join_link_id";
-- validation has no reverse
SELECT 1;
