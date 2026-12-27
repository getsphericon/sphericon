-- +goose Up
-- A Broadcast made before v0.25.0 has no Variant, and its report does not open (ADR 0152). Each gets the
-- one Variant a new Broadcast with nothing written has: on email in the Brand kit's style, or the default
-- one while the Workspace has saved none. What it said went with the columns v0.26.0 dropped.
-- A scheduled or sending Broadcast is left as it is: with an empty Variant it would go out empty.
INSERT INTO "broadcast_variants" ("workspace_id", "broadcast_id", "position", "subject", "preview_text", "style", "body", "text", "link_preview", "link_tracking")
SELECT
  "broadcast"."workspace_id",
  "broadcast"."id",
  0,
  CASE WHEN "broadcast"."channel" = 'email' THEN '' END,
  CASE WHEN "broadcast"."channel" = 'email' THEN '' END,
  CASE WHEN "broadcast"."channel" = 'email' THEN jsonb_build_object(
    'backgroundColor', COALESCE("kit"."background_color", '#ffffff'),
    'textColor', COALESCE("kit"."text_color", '#111827'),
    'accentColor', COALESCE("kit"."accent_color", '#2563eb'),
    'buttonTextColor', COALESCE("kit"."button_text_color", '#ffffff'),
    'headingFont', COALESCE("kit"."heading_font", 'Arial, Helvetica, sans-serif'),
    'bodyFont', COALESCE("kit"."body_font", 'Arial, Helvetica, sans-serif'),
    'buttonRadius', COALESCE("kit"."button_radius", 4)
  ) END,
  CASE WHEN "broadcast"."channel" = 'email' THEN '' END,
  CASE WHEN "broadcast"."channel" IN ('sms', 'telegram') THEN '' END,
  true,
  true
FROM "broadcasts" AS "broadcast"
LEFT JOIN "brand_kits" AS "kit" ON "kit"."workspace_id" = "broadcast"."workspace_id"
WHERE "broadcast"."send_state" NOT IN ('scheduled', 'sending')
  AND NOT EXISTS (
    SELECT 1 FROM "broadcast_variants" AS "variant"
    WHERE "variant"."workspace_id" = "broadcast"."workspace_id" AND "variant"."broadcast_id" = "broadcast"."id"
  );

-- +goose Down
-- The Variants stay: an empty one is not told from one a Member left empty.
