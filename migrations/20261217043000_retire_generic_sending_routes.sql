-- +goose Up
-- Keep references from historical messages while preventing new work on the retired SMS routes.
UPDATE integrations
SET discarded_at = COALESCE(discarded_at, CURRENT_TIMESTAMP),
    enabled = FALSE,
    is_default = FALSE
WHERE provider = 'smsHttp';

-- Existing SMTP senders can keep delivering without feedback until their operator sets up a provider hook.
UPDATE integrations
SET inbound_adapter = NULL,
    inbound_form = NULL,
    inbound_settings_encrypted = NULL
WHERE inbound_adapter = 'generic';
