-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "suppressions" VALIDATE CONSTRAINT "suppressions_reason_check";
CREATE INDEX CONCURRENTLY "event_workspace_id_email_action_email_run_at" ON "events" ("workspace_id", "email", "action", "email_run_at") WHERE (email_run_at IS NOT NULL);

-- +goose Down
DROP INDEX CONCURRENTLY "event_workspace_id_email_action_email_run_at";
