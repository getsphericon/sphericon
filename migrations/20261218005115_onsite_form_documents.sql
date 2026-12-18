-- +goose Up

-- Preserve the wording and control order of fixed-field forms in the editor's document format.
UPDATE onsite_form_versions AS version
SET content = jsonb_build_object(
  'root', jsonb_build_object('props', jsonb_build_object(
    'theme', '{"background":"#ffffff","text":"#172b4d","accent":"#1459c7","accentText":"#ffffff"}'::jsonb,
    'capture', (
      SELECT jsonb_agg(block ORDER BY position)
      FROM (VALUES
        (1, jsonb_build_object('type', 'Heading', 'props', jsonb_build_object('id', 'heading', 'text', version.content->>'title'))),
        (2, CASE WHEN nullif(version.content->>'description', '') IS NOT NULL THEN
          jsonb_build_object('type', 'Text', 'props', jsonb_build_object('id', 'description', 'text', version.content->>'description')) END),
        (3, CASE WHEN version.content->'firstName' = 'true'::jsonb THEN
          '{"type":"FirstName","props":{"id":"first-name","label":"First name"}}'::jsonb END),
        (4, CASE WHEN version.content->'email' = 'true'::jsonb THEN
          '{"type":"Email","props":{"id":"email","label":"Email"}}'::jsonb END),
        (5, CASE WHEN nullif(version.content->>'permissionStatement', '') IS NOT NULL THEN
          jsonb_build_object('type', 'Permission', 'props', jsonb_build_object('id', 'permission', 'label', version.content->>'permissionStatement')) END),
        (6, CASE WHEN version.content->'email' = 'true'::jsonb THEN
          '{"type":"Button","props":{"id":"submit","label":"Submit","action":"submit"}}'::jsonb END)
      ) AS capture(position, block)
      WHERE block IS NOT NULL
    ),
    'success', CASE WHEN version.content->'email' = 'true'::jsonb THEN
      '[{"type":"Text","props":{"id":"success","text":"Thank you."}}]'::jsonb ELSE '[]'::jsonb END
  )),
  'content', '[]'::jsonb
)
WHERE version.content ? 'title' AND NOT version.content ? 'root';
