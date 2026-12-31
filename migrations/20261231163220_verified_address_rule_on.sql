-- +goose Up
-- ADR 0428: marketing email needs a Verified address in every Workspace. A Workspace with a live On-site
-- form that asks for an email and no confirmation email that can go out cannot have the rule on: the form
-- would collect addresses that nothing asks the person to confirm. The rule stays off there, with the mark by
-- which the frontend asks for both. It is onsiteforms.Module.CheckVerifiedAddressRule in SQL: the live
-- version of a form that is active and not archived, with an Email block in its capture step, and no From on a
-- kept Sending domain that is verified now. One UPDATE decides both columns from one read of the forms, so
-- that no Publish falls between the mark and the switch. This
-- runs apart from the migration before, whose ALTER TABLE locks every reader out of "workspaces". Each
-- change moves the revision, as every write of the row does (ADR 0119).
--
-- Two gaps of an Upgrade that runs the release before beside this one, both small and left as they are: a
-- Workspace the old process creates after this migration has the rule off and no mark, and a Publish already
-- in flight, which commits after this has read the forms, is not seen, so the rule can go on over its form. An
-- Owner or Admin sets the switch, or the confirmation email, by hand there.
UPDATE "workspaces" SET
  "require_verified_address" = NOT "decision"."held_back",
  "verified_address_rule_held_back_at" = CASE WHEN "decision"."held_back" THEN now() END,
  "revision" = "workspaces"."revision" + 1,
  "updated_at" = now()
FROM (
  SELECT "workspace"."id",
    NOT EXISTS (
      SELECT FROM "sending_domains" AS "domain"
      WHERE "domain"."workspace_id" = "workspace"."id"
        AND "domain"."domain" = substring("workspace"."confirmation_from_email" FROM '[^@]*$')
        AND "domain"."discarded_at" IS NULL
        AND "domain"."verified_at" IS NOT NULL
        AND "domain"."verification_lost_at" IS NULL
    )
    AND EXISTS (
      SELECT FROM "onsite_form_versions" AS "version"
      JOIN "onsite_forms" AS "form"
        ON "form"."workspace_id" = "version"."workspace_id" AND "form"."id" = "version"."onsite_form_id"
      WHERE "version"."workspace_id" = "workspace"."id"
        AND "version"."publication_state" = 'live'
        AND "version"."published_at" IS NOT NULL
        AND "form"."activity_state" = 'active'
        AND "form"."archived_at" IS NULL
        AND "version"."content" @> '{"root": {"props": {"capture": [{"type": "Email"}]}}}'
    ) AS "held_back"
  FROM "workspaces" AS "workspace"
) AS "decision"
WHERE "decision"."id" = "workspaces"."id"
  AND NOT "workspaces"."require_verified_address";

-- +goose Down
-- The rule stays on. Which Workspace had turned it on itself is not kept, and turning it off everywhere
-- would mail the unverified addresses those Workspaces hold back. A person turns it off in the frontend.
