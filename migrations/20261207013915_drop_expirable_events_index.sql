-- +goose NO TRANSACTION
-- +goose Up
-- No Event is deleted by age any more (ADR 0215), so the index of the Events that expired goes.
DROP INDEX CONCURRENTLY "events_created_at_analytical_idx";

-- +goose Down
-- reverse: drop index "events_created_at_analytical_idx" from table: "events"
CREATE INDEX CONCURRENTLY "events_created_at_analytical_idx" ON "events" ("created_at") WHERE (((action)::text <> ALL ((ARRAY['marketing.confirmed'::character varying, 'sms.confirmed'::character varying, 'email.complained'::character varying, 'email.unsubscribed'::character varying, 'email.resubscribed'::character varying, 'sms.unsubscribed'::character varying, 'telegram.unsubscribed'::character varying, 'telegram.bound'::character varying, 'telegram.resubscribed'::character varying, 'email.engagement_tracking_granted'::character varying, 'email.engagement_tracking_denied'::character varying, 'sms.engagement_tracking_granted'::character varying, 'sms.engagement_tracking_denied'::character varying, 'telegram.engagement_tracking_granted'::character varying, 'telegram.engagement_tracking_denied'::character varying])::text[])) AND (NOT (((action)::text = 'email.bounced'::text) AND (COALESCE((properties ->> 'bounceKind'::text), ''::text) = 'hard'::text))));
