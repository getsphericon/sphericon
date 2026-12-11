-- +goose Up
-- modify "instance_audit_entries" table
ALTER TABLE "instance_audit_entries" ALTER COLUMN "staff_member_id" DROP NOT NULL;

-- +goose Down
-- reverse: modify "instance_audit_entries" table
ALTER TABLE "instance_audit_entries" ALTER COLUMN "staff_member_id" SET NOT NULL;
