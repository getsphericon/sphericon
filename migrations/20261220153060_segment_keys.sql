-- +goose Up
-- modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" ADD CONSTRAINT "onsite_form_versions_segments_segment" FOREIGN KEY ("workspace_id", "segment_id") REFERENCES "segments" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;
-- modify "segment_erasures" table
ALTER TABLE "segment_erasures" ADD CONSTRAINT "segment_erasures_segments_segment" FOREIGN KEY ("workspace_id", "segment_id") REFERENCES "segments" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
-- reverse: modify "segment_erasures" table
ALTER TABLE "segment_erasures" DROP CONSTRAINT "segment_erasures_segments_segment";
-- reverse: modify "onsite_form_versions" table
ALTER TABLE "onsite_form_versions" DROP CONSTRAINT "onsite_form_versions_segments_segment";
