-- +goose NO TRANSACTION
-- +goose Up
-- Drops, concurrently, the indexes the prunes by age read: Rule Firings, Skipped entries, Erasures
-- stream rows and Test send receipts are kept at any age (ADR 0215), and nothing else reads them
-- across Workspaces by age.
DROP INDEX CONCURRENTLY "automationskippedentry_created_at";
DROP INDEX CONCURRENTLY "erasure_erased_at";
DROP INDEX CONCURRENTLY "rulefiring_created_at";
DROP INDEX CONCURRENTLY "testsendreceipt_created_at";

-- +goose Down
CREATE INDEX CONCURRENTLY "testsendreceipt_created_at" ON "test_send_receipts" ("created_at");
CREATE INDEX CONCURRENTLY "rulefiring_created_at" ON "rule_firings" ("created_at");
CREATE INDEX CONCURRENTLY "erasure_erased_at" ON "erasures" ("erased_at");
CREATE INDEX CONCURRENTLY "automationskippedentry_created_at" ON "automation_skipped_entries" ("created_at");
