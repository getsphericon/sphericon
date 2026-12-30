-- +goose NO TRANSACTION

-- +goose Up
-- create index "broadcast_variants_workspace_id_id" to table: "broadcast_variants"
-- The key of the composite foreign key of broadcast_recipients (ADR 0017), built without blocking writes.
CREATE UNIQUE INDEX CONCURRENTLY "broadcast_variants_workspace_id_id" ON "broadcast_variants" ("workspace_id", "id");
-- create index "broadcast_variants_workspace_id_broadcast_id_id" to table: "broadcast_variants"
-- The key of the owner key of broadcast_recipients (ADR 0250): a Variant is of the Broadcast its row names.
CREATE UNIQUE INDEX CONCURRENTLY "broadcast_variants_workspace_id_broadcast_id_id" ON "broadcast_variants" ("workspace_id", "broadcast_id", "id");
-- create index "broadcast_recipients_workspace_id_variant_id" to table: "broadcast_recipients"
CREATE INDEX CONCURRENTLY "broadcast_recipients_workspace_id_variant_id" ON "broadcast_recipients" ("workspace_id", "variant_id");

-- +goose Down
-- reverse: create index "broadcast_recipients_workspace_id_variant_id" to table: "broadcast_recipients"
DROP INDEX CONCURRENTLY IF EXISTS "broadcast_recipients_workspace_id_variant_id";
-- reverse: create index "broadcast_variants_workspace_id_broadcast_id_id" to table: "broadcast_variants"
DROP INDEX CONCURRENTLY IF EXISTS "broadcast_variants_workspace_id_broadcast_id_id";
-- reverse: create index "broadcast_variants_workspace_id_id" to table: "broadcast_variants"
DROP INDEX CONCURRENTLY IF EXISTS "broadcast_variants_workspace_id_id";
