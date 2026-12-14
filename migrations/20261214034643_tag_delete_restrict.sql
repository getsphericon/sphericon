-- +goose Up
-- modify "contact_tags" table
ALTER TABLE "contact_tags" DROP CONSTRAINT "contact_tags_tag_id", ADD CONSTRAINT "contact_tags_tag_id" FOREIGN KEY ("workspace_id", "tag_id") REFERENCES "tags" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
-- reverse: modify "contact_tags" table
ALTER TABLE "contact_tags" DROP CONSTRAINT "contact_tags_tag_id", ADD CONSTRAINT "contact_tags_tag_id" FOREIGN KEY ("workspace_id", "tag_id") REFERENCES "tags" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE CASCADE;
