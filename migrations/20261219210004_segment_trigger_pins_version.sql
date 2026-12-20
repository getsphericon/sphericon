-- +goose Up
-- pre-1.0 with no production data (ADR 0200): the table lock is no cost
-- modify "automation_versions" table
ALTER TABLE "automation_versions" ADD COLUMN "trigger_segment_version" bigint NULL, ADD COLUMN "trigger_segment_id" bigint NULL, ADD CONSTRAINT "automation_versions_segments_trigger_segment" FOREIGN KEY ("workspace_id", "trigger_segment_id") REFERENCES "segments" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- a Segment entry Trigger names its Segment; every version that was live pins version 1, the one every Segment has now (ADR 0316)
UPDATE "automation_versions" SET "trigger_segment_id" = ("trigger_segment" ->> 'segmentId')::bigint, "trigger_segment_version" = CASE WHEN "publication_state" = 'draft' THEN NULL ELSE 1 END WHERE "trigger_segment" IS NOT NULL;
ALTER TABLE "automation_versions" DROP COLUMN "trigger_segment";
-- an entry records the version it was observed on instead of the Segment's Revision
UPDATE "automation_runs" SET "segment_entry" = jsonb_build_object('version', 1, 'observedAt', "segment_entry" -> 'observedAt') WHERE "segment_entry" IS NOT NULL;
UPDATE "automation_skipped_entries" SET "segment_entry" = jsonb_build_object('version', 1, 'observedAt', "segment_entry" -> 'observedAt') WHERE "segment_entry" IS NOT NULL;

-- +goose Down
-- reverse: modify "automation_versions" table
ALTER TABLE "automation_versions" DROP CONSTRAINT "automation_versions_segments_trigger_segment", DROP COLUMN "trigger_segment_id", DROP COLUMN "trigger_segment_version", ADD COLUMN "trigger_segment" jsonb NULL;
