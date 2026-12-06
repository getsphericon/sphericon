-- +goose NO TRANSACTION
-- +goose Up
-- Rebuilds the index of the Events that expire by age (ADR 0019) concurrently: sms.unsubscribed,
-- telegram.unsubscribed, telegram.bound and telegram.resubscribed, the consent Events Subscribed
-- people's flow is read from, never expire (ADR 0211), so they leave its predicate.
DROP INDEX CONCURRENTLY "events_created_at_analytical_idx";
CREATE INDEX CONCURRENTLY "events_created_at_analytical_idx" ON "events" ("created_at") WHERE action NOT IN ('marketing.confirmed', 'sms.confirmed', 'email.complained', 'email.unsubscribed', 'email.resubscribed', 'sms.unsubscribed', 'telegram.unsubscribed', 'telegram.bound', 'telegram.resubscribed', 'email.engagement_tracking_granted', 'email.engagement_tracking_denied', 'sms.engagement_tracking_granted', 'sms.engagement_tracking_denied', 'telegram.engagement_tracking_granted', 'telegram.engagement_tracking_denied') AND NOT (action = 'email.bounced' AND COALESCE(properties->>'bounceKind', '') = 'hard');

-- +goose Down
DROP INDEX CONCURRENTLY "events_created_at_analytical_idx";
CREATE INDEX CONCURRENTLY "events_created_at_analytical_idx" ON "events" ("created_at") WHERE action NOT IN ('marketing.confirmed', 'sms.confirmed', 'email.complained', 'email.unsubscribed', 'email.resubscribed', 'email.engagement_tracking_granted', 'email.engagement_tracking_denied', 'sms.engagement_tracking_granted', 'sms.engagement_tracking_denied', 'telegram.engagement_tracking_granted', 'telegram.engagement_tracking_denied') AND NOT (action = 'email.bounced' AND COALESCE(properties->>'bounceKind', '') = 'hard');
