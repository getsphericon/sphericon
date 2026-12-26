-- +goose NO TRANSACTION
-- +goose Up
-- The index that replaces the others is built first, so no read is without one, and no build or drop
-- blocks a write. A run that stopped half way is run again from the top: a build first drops what is
-- left of itself, an invalid index included.
-- create index "event_workspace_id_email_action" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email_action";
CREATE INDEX CONCURRENTLY "event_workspace_id_email_action" ON "events" ("workspace_id", "email", "action") WHERE (email IS NOT NULL);
-- drop index "event_workspace_id_email" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email";
-- drop index "event_workspace_id_email_action_email_run_at" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email_action_email_run_at";
-- drop index "event_workspace_id_email_erasure" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email_erasure";
-- drop index "event_workspace_id_phone" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_phone";

-- +goose Down
-- reverse: drop index "event_workspace_id_phone" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_phone";
CREATE INDEX CONCURRENTLY "event_workspace_id_phone" ON "events" ("workspace_id", "phone") WHERE ((action)::text = ANY ((ARRAY['email.confirmed'::character varying, 'sms.confirmed'::character varying, 'email.unsubscribed'::character varying, 'sms.unsubscribed'::character varying, 'telegram.unsubscribed'::character varying, 'email.resubscribed'::character varying, 'telegram.resubscribed'::character varying, 'email.engagement_tracking_granted'::character varying, 'email.engagement_tracking_denied'::character varying, 'sms.engagement_tracking_granted'::character varying, 'sms.engagement_tracking_denied'::character varying, 'telegram.engagement_tracking_granted'::character varying, 'telegram.engagement_tracking_denied'::character varying, 'contact.consent_superseded'::character varying])::text[]));
-- reverse: drop index "event_workspace_id_email_erasure" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email_erasure";
CREATE INDEX CONCURRENTLY "event_workspace_id_email_erasure" ON "events" ("workspace_id", "email") WHERE (email IS NOT NULL);
-- reverse: drop index "event_workspace_id_email_action_email_run_at" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email_action_email_run_at";
CREATE INDEX CONCURRENTLY "event_workspace_id_email_action_email_run_at" ON "events" ("workspace_id", "email", "action", "email_run_at") WHERE (email_run_at IS NOT NULL);
-- reverse: drop index "event_workspace_id_email" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email";
CREATE INDEX CONCURRENTLY "event_workspace_id_email" ON "events" ("workspace_id", "email") WHERE ((action)::text = ANY ((ARRAY['email.confirmed'::character varying, 'sms.confirmed'::character varying, 'email.unsubscribed'::character varying, 'sms.unsubscribed'::character varying, 'telegram.unsubscribed'::character varying, 'email.resubscribed'::character varying, 'telegram.resubscribed'::character varying, 'email.engagement_tracking_granted'::character varying, 'email.engagement_tracking_denied'::character varying, 'sms.engagement_tracking_granted'::character varying, 'sms.engagement_tracking_denied'::character varying, 'telegram.engagement_tracking_granted'::character varying, 'telegram.engagement_tracking_denied'::character varying, 'contact.consent_superseded'::character varying])::text[]));
-- reverse: create index "event_workspace_id_email_action" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email_action";
