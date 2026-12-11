-- +goose Up
ALTER INDEX "contacts_subject_id_workspace_id_full" RENAME TO "contacts_subject_id_workspace_id";
ALTER TABLE "contacts" DROP COLUMN "activity_user_id";

-- +goose Down
ALTER TABLE "contacts" ADD COLUMN "activity_user_id" bigint NULL;
ALTER INDEX "contacts_subject_id_workspace_id" RENAME TO "contacts_subject_id_workspace_id_full";
