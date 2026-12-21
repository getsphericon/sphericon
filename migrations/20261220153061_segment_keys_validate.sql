-- +goose NO TRANSACTION
-- +goose Up
-- validate the keys the previous migration added NOT VALID
ALTER TABLE "onsite_form_versions" VALIDATE CONSTRAINT "onsite_form_versions_segments_segment";
ALTER TABLE "segment_erasures" VALIDATE CONSTRAINT "segment_erasures_segments_segment";
-- drop the indexes the Workspace-led unique key makes redundant
DROP INDEX CONCURRENTLY "segment_versions_by_number";
DROP INDEX CONCURRENTLY "segmentversion_workspace_id_segment_id";

-- +goose Down
-- reverse: drop the redundant indexes
CREATE INDEX CONCURRENTLY "segmentversion_workspace_id_segment_id" ON "segment_versions" ("workspace_id", "segment_id");
CREATE UNIQUE INDEX CONCURRENTLY "segment_versions_by_number" ON "segment_versions" ("segment_id", "number");
-- validation has no reverse
SELECT 1;
