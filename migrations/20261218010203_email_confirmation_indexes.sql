-- +goose NO TRANSACTION
-- +goose Up
-- drop index "event_workspace_id_email" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email";
-- drop index "event_workspace_id_phone" from table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_phone";
-- create index "event_workspace_id_email" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_email" ON "events" ("workspace_id", "email") WHERE (action IN ('email.confirmed', 'sms.confirmed', 'email.unsubscribed', 'sms.unsubscribed', 'telegram.unsubscribed', 'email.resubscribed', 'telegram.resubscribed', 'email.engagement_tracking_granted', 'email.engagement_tracking_denied', 'sms.engagement_tracking_granted', 'sms.engagement_tracking_denied', 'telegram.engagement_tracking_granted', 'telegram.engagement_tracking_denied', 'contact.consent_superseded'));
-- create index "event_workspace_id_phone" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_phone" ON "events" ("workspace_id", "phone") WHERE (action IN ('email.confirmed', 'sms.confirmed', 'email.unsubscribed', 'sms.unsubscribed', 'telegram.unsubscribed', 'email.resubscribed', 'telegram.resubscribed', 'email.engagement_tracking_granted', 'email.engagement_tracking_denied', 'sms.engagement_tracking_granted', 'sms.engagement_tracking_denied', 'telegram.engagement_tracking_granted', 'telegram.engagement_tracking_denied', 'contact.consent_superseded'));

-- +goose Down
-- reverse: create index "event_workspace_id_phone" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_phone";
-- reverse: create index "event_workspace_id_email" to table: "events"
DROP INDEX CONCURRENTLY IF EXISTS "event_workspace_id_email";
-- reverse: drop index "event_workspace_id_phone" from table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_phone" ON "events" ("workspace_id", "phone") WHERE (action IN ('marketing.confirmed', 'sms.confirmed', 'email.unsubscribed', 'sms.unsubscribed', 'telegram.unsubscribed', 'email.resubscribed', 'telegram.resubscribed', 'email.engagement_tracking_granted', 'email.engagement_tracking_denied', 'sms.engagement_tracking_granted', 'sms.engagement_tracking_denied', 'telegram.engagement_tracking_granted', 'telegram.engagement_tracking_denied', 'contact.consent_superseded'));
-- reverse: drop index "event_workspace_id_email" from table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_email" ON "events" ("workspace_id", "email") WHERE (action IN ('marketing.confirmed', 'sms.confirmed', 'email.unsubscribed', 'sms.unsubscribed', 'telegram.unsubscribed', 'email.resubscribed', 'telegram.resubscribed', 'email.engagement_tracking_granted', 'email.engagement_tracking_denied', 'sms.engagement_tracking_granted', 'sms.engagement_tracking_denied', 'telegram.engagement_tracking_granted', 'telegram.engagement_tracking_denied', 'contact.consent_superseded'));
