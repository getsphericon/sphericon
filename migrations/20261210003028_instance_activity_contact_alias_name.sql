-- +goose Up
ALTER INDEX "contacts_subject_id_workspace_id_partial" RENAME TO "contacts_subject_id_workspace_id";

-- +goose Down
ALTER INDEX "contacts_subject_id_workspace_id" RENAME TO "contacts_subject_id_workspace_id_partial";
