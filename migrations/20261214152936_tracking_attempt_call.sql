-- +goose Up
-- modify "tracking_attempts" table
ALTER TABLE "tracking_attempts" ADD COLUMN "call" character varying NOT NULL DEFAULT 'event';
-- The call of the attempts that exist: an Identify wrote the action "Identify" (an Event source's
-- identify carries its type in the payload, the tracker's has none; a track of an event named
-- "Identify" is an Event), and an Event source's group and alias are told by the payload's type.
UPDATE "tracking_attempts" SET "call" = 'group' WHERE "payload" ->> 'type' = 'group';
UPDATE "tracking_attempts" SET "call" = 'alias' WHERE "payload" ->> 'type' = 'alias';
UPDATE "tracking_attempts" SET "call" = 'identify', "action" = NULL
WHERE "call" = 'event' AND "action" = 'Identify' AND coalesce("payload" ->> 'type', 'identify') = 'identify';
UPDATE "tracking_attempts" SET "action" = NULL WHERE "call" IN ('group', 'alias');
ALTER TABLE "tracking_attempts" ALTER COLUMN "call" DROP DEFAULT;

-- +goose Down
-- reverse: modify "tracking_attempts" table
ALTER TABLE "tracking_attempts" DROP COLUMN "call";
