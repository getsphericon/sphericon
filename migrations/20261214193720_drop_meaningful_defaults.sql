-- +goose Up
-- modify "api_tokens" table
ALTER TABLE "api_tokens" ALTER COLUMN "api_version" DROP DEFAULT;
-- modify "automation_runs" table
ALTER TABLE "automation_runs" ALTER COLUMN "progress_state" DROP DEFAULT;
-- modify "automation_versions" table
ALTER TABLE "automation_versions" ALTER COLUMN "publication_state" DROP DEFAULT, ALTER COLUMN "entry_policy" DROP DEFAULT, ALTER COLUMN "cooldown_seconds" DROP DEFAULT;
-- modify "automations" table
ALTER TABLE "automations" ALTER COLUMN "activity_state" DROP DEFAULT;
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ALTER COLUMN "link_preview" DROP DEFAULT, ALTER COLUMN "link_tracking" DROP DEFAULT, ALTER COLUMN "send_state" DROP DEFAULT;
-- modify "confirmations" table
ALTER TABLE "confirmations" ALTER COLUMN "channel" DROP DEFAULT;
-- modify "contact_imports" table
ALTER TABLE "contact_imports" ALTER COLUMN "progress_state" DROP DEFAULT;
-- modify "custom_fields" table
ALTER TABLE "custom_fields" ALTER COLUMN "type" DROP DEFAULT;
-- modify "instance_state" table
ALTER TABLE "instance_state" ALTER COLUMN "telemetry_enabled" DROP DEFAULT;
-- modify "integrations" table
ALTER TABLE "integrations" ALTER COLUMN "enabled" DROP DEFAULT;
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ALTER COLUMN "delivery_state" DROP DEFAULT;
-- modify "rule_versions" table
ALTER TABLE "rule_versions" ALTER COLUMN "publication_state" DROP DEFAULT;
-- modify "rules" table
ALTER TABLE "rules" ALTER COLUMN "activity_state" DROP DEFAULT;
-- modify "staff_invitations" table
ALTER TABLE "staff_invitations" ALTER COLUMN "delivery_state" DROP DEFAULT;
-- modify "suppressions" table
ALTER TABLE "suppressions" ALTER COLUMN "channel" DROP DEFAULT, ALTER COLUMN "reason" DROP DEFAULT;
-- modify "tracking_domains" table
ALTER TABLE "tracking_domains" ALTER COLUMN "serving_state" DROP DEFAULT;
-- modify "unsubscribes" table
ALTER TABLE "unsubscribes" ALTER COLUMN "channel" DROP DEFAULT;
-- modify "webhook_endpoints" table
ALTER TABLE "webhook_endpoints" ALTER COLUMN "api_version" DROP DEFAULT;
-- modify "workspaces" table
ALTER TABLE "workspaces" ALTER COLUMN "engagement_tracking_default" DROP DEFAULT, ALTER COLUMN "attribution_window_days" DROP DEFAULT;

-- +goose Down
-- reverse: modify "workspaces" table
ALTER TABLE "workspaces" ALTER COLUMN "attribution_window_days" SET DEFAULT 5, ALTER COLUMN "engagement_tracking_default" SET DEFAULT 'track';
-- reverse: modify "webhook_endpoints" table
ALTER TABLE "webhook_endpoints" ALTER COLUMN "api_version" SET DEFAULT '2026-12-10';
-- reverse: modify "unsubscribes" table
ALTER TABLE "unsubscribes" ALTER COLUMN "channel" SET DEFAULT 'email';
-- reverse: modify "tracking_domains" table
ALTER TABLE "tracking_domains" ALTER COLUMN "serving_state" SET DEFAULT 'pending';
-- reverse: modify "suppressions" table
ALTER TABLE "suppressions" ALTER COLUMN "reason" SET DEFAULT 'manual', ALTER COLUMN "channel" SET DEFAULT 'email';
-- reverse: modify "staff_invitations" table
ALTER TABLE "staff_invitations" ALTER COLUMN "delivery_state" SET DEFAULT 'copy';
-- reverse: modify "rules" table
ALTER TABLE "rules" ALTER COLUMN "activity_state" SET DEFAULT 'inactive';
-- reverse: modify "rule_versions" table
ALTER TABLE "rule_versions" ALTER COLUMN "publication_state" SET DEFAULT 'draft';
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" ALTER COLUMN "delivery_state" SET DEFAULT 'pending';
-- reverse: modify "integrations" table
ALTER TABLE "integrations" ALTER COLUMN "enabled" SET DEFAULT true;
-- reverse: modify "instance_state" table
ALTER TABLE "instance_state" ALTER COLUMN "telemetry_enabled" SET DEFAULT true;
-- reverse: modify "custom_fields" table
ALTER TABLE "custom_fields" ALTER COLUMN "type" SET DEFAULT 'string';
-- reverse: modify "contact_imports" table
ALTER TABLE "contact_imports" ALTER COLUMN "progress_state" SET DEFAULT 'uploaded';
-- reverse: modify "confirmations" table
ALTER TABLE "confirmations" ALTER COLUMN "channel" SET DEFAULT 'email';
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" ALTER COLUMN "send_state" SET DEFAULT 'draft', ALTER COLUMN "link_tracking" SET DEFAULT true, ALTER COLUMN "link_preview" SET DEFAULT true;
-- reverse: modify "automations" table
ALTER TABLE "automations" ALTER COLUMN "activity_state" SET DEFAULT 'inactive';
-- reverse: modify "automation_versions" table
ALTER TABLE "automation_versions" ALTER COLUMN "cooldown_seconds" SET DEFAULT 3600, ALTER COLUMN "entry_policy" SET DEFAULT 'once', ALTER COLUMN "publication_state" SET DEFAULT 'draft';
-- reverse: modify "automation_runs" table
ALTER TABLE "automation_runs" ALTER COLUMN "progress_state" SET DEFAULT 'active';
-- reverse: modify "api_tokens" table
ALTER TABLE "api_tokens" ALTER COLUMN "api_version" SET DEFAULT '2026-12-10';
