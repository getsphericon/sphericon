-- +goose NO TRANSACTION
-- +goose Up
-- create index "event_workspace_id_email" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_email" ON "events" ("workspace_id", "email") WHERE ((action)::text = ANY ((ARRAY['marketing.confirmed'::character varying, 'sms.confirmed'::character varying, 'email.unsubscribed'::character varying, 'sms.unsubscribed'::character varying, 'telegram.unsubscribed'::character varying, 'email.resubscribed'::character varying, 'telegram.resubscribed'::character varying, 'email.engagement_tracking_granted'::character varying, 'email.engagement_tracking_denied'::character varying, 'sms.engagement_tracking_granted'::character varying, 'sms.engagement_tracking_denied'::character varying, 'telegram.engagement_tracking_granted'::character varying, 'telegram.engagement_tracking_denied'::character varying, 'contact.consent_superseded'::character varying])::text[]));
-- create index "event_workspace_id_phone" to table: "events"
CREATE INDEX CONCURRENTLY "event_workspace_id_phone" ON "events" ("workspace_id", "phone") WHERE ((action)::text = ANY ((ARRAY['marketing.confirmed'::character varying, 'sms.confirmed'::character varying, 'email.unsubscribed'::character varying, 'sms.unsubscribed'::character varying, 'telegram.unsubscribed'::character varying, 'email.resubscribed'::character varying, 'telegram.resubscribed'::character varying, 'email.engagement_tracking_granted'::character varying, 'email.engagement_tracking_denied'::character varying, 'sms.engagement_tracking_granted'::character varying, 'sms.engagement_tracking_denied'::character varying, 'telegram.engagement_tracking_granted'::character varying, 'telegram.engagement_tracking_denied'::character varying, 'contact.consent_superseded'::character varying])::text[]));

-- +goose Down
-- reverse: create index "event_workspace_id_phone" to table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_phone";
-- reverse: create index "event_workspace_id_email" to table: "events"
DROP INDEX CONCURRENTLY "event_workspace_id_email";
