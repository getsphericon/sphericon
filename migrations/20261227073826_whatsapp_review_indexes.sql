-- +goose NO TRANSACTION
-- +goose Up
-- A run that stopped half way is run again from the top: a build first drops what is left of itself,
-- an invalid index included.
-- create index "templatehold_workspace_id_integration_id" to table: "template_holds"
DROP INDEX CONCURRENTLY IF EXISTS "templatehold_workspace_id_integration_id";
CREATE INDEX CONCURRENTLY "templatehold_workspace_id_integration_id" ON "template_holds" ("workspace_id", "integration_id");
-- create index "whatsappuserkey_workspace_id_contact_id" to table: "whatsapp_user_keys"
DROP INDEX CONCURRENTLY IF EXISTS "whatsappuserkey_workspace_id_contact_id";
CREATE INDEX CONCURRENTLY "whatsappuserkey_workspace_id_contact_id" ON "whatsapp_user_keys" ("workspace_id", "contact_id");

-- +goose Down
-- reverse: create index "whatsappuserkey_workspace_id_contact_id" to table: "whatsapp_user_keys"
DROP INDEX CONCURRENTLY IF EXISTS "whatsappuserkey_workspace_id_contact_id";
-- reverse: create index "templatehold_workspace_id_integration_id" to table: "template_holds"
DROP INDEX CONCURRENTLY IF EXISTS "templatehold_workspace_id_integration_id";
