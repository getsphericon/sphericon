-- +goose NO TRANSACTION
-- +goose Up
-- create index "invitation_token_hash" to table: "invitations"
CREATE UNIQUE INDEX CONCURRENTLY "invitation_token_hash" ON "invitations" ("token_hash");

-- +goose Down
-- reverse: create index "invitation_token_hash" to table: "invitations"
DROP INDEX CONCURRENTLY "invitation_token_hash";
