-- +goose Up
-- modify "staff_members" table
ALTER TABLE "staff_members" ADD COLUMN "permissions" jsonb NULL;

-- Preserve the authority of Staff members created before grants existed (ADR 0226).
UPDATE "staff_members"
SET "permissions" = '[
  "instance_settings.read",
  "instance_settings.write",
  "signup_items.read",
  "signup_items.write",
  "instance_audit_log.read",
  "instance_activity_destination.write",
  "signup_survey.read",
  "jobs.read",
  "jobs.retry",
  "jobs.cancel",
  "jobs.delete",
  "queues.write",
  "workspaces.read",
  "workspace_sending.suspend",
  "workspace_sending.resume",
  "workspace_holds.write",
  "workspace_send_caps.write",
  "workspace_abuse.write",
  "workspace_audit_log.read",
  "staff_invitations.read",
  "staff_invitations.create",
  "staff_invitations.cancel",
  "staff_members.read",
  "staff_members.disable",
  "staff_grants.grant",
  "staff_grants.revoke"
]'::jsonb;

-- +goose Down
-- reverse: modify "staff_members" table
ALTER TABLE "staff_members" DROP COLUMN "permissions";
