-- +goose Up
-- modify "confirmations" table
ALTER TABLE "confirmations" ADD COLUMN "captured" boolean NOT NULL DEFAULT false;
-- modify "engagement_tracking_consents" table
ALTER TABLE "engagement_tracking_consents" ADD COLUMN "captured_grant" boolean NOT NULL DEFAULT false;
-- modify "unsubscribes" table
ALTER TABLE "unsubscribes" ADD COLUMN "returned_by_capture" boolean NOT NULL DEFAULT false;

-- +goose Down
-- reverse: modify "unsubscribes" table
ALTER TABLE "unsubscribes" DROP COLUMN "returned_by_capture";
-- reverse: modify "engagement_tracking_consents" table
ALTER TABLE "engagement_tracking_consents" DROP COLUMN "captured_grant";
-- reverse: modify "confirmations" table
ALTER TABLE "confirmations" DROP COLUMN "captured";
