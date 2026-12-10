-- +goose NO TRANSACTION
-- +goose Up
-- A failed concurrent build can leave an invalid index. Stop on a pre-existing staging index
-- so a retry cannot drop the old index until the staging index has been checked.
CREATE UNIQUE INDEX CONCURRENTLY "contacts_subject_id_workspace_id_partial" ON "contacts" ("subject_id", "workspace_id") WHERE (activity_user_id IS NULL);
DROP INDEX CONCURRENTLY IF EXISTS "contacts_subject_id_workspace_id";
ALTER INDEX "contacts_subject_id_workspace_id_partial" RENAME TO "contacts_subject_id_workspace_id";

-- +goose Down
-- Build the old index before removing ordinary alias protection. This requires distinct subjects
-- across both namespaces, so a database containing collisions must resolve them before downgrading.
CREATE UNIQUE INDEX CONCURRENTLY "contacts_subject_id_workspace_id_all" ON "contacts" ("subject_id", "workspace_id");
DROP INDEX CONCURRENTLY IF EXISTS "contacts_subject_id_workspace_id";
ALTER INDEX "contacts_subject_id_workspace_id_all" RENAME TO "contacts_subject_id_workspace_id";
