-- +goose Up
-- modify "outbound_messages" table
ALTER TABLE "outbound_messages" ADD COLUMN "hard_bounced_at" timestamptz NULL;
-- modify "broadcasts" table
ALTER TABLE "broadcasts" ADD COLUMN "bounce_held_at" timestamptz NULL, ADD COLUMN "bounces_accepted_at" timestamptz NULL, ADD COLUMN "bounces_accepted_by" bigint NULL, ADD CONSTRAINT "broadcasts_users_bounces_accepter" FOREIGN KEY ("bounces_accepted_by") REFERENCES "users" ("id") ON UPDATE NO ACTION ON DELETE SET NULL NOT VALID;

-- +goose Down
-- reverse: modify "broadcasts" table
ALTER TABLE "broadcasts" DROP CONSTRAINT "broadcasts_users_bounces_accepter", DROP COLUMN "bounces_accepted_by", DROP COLUMN "bounces_accepted_at", DROP COLUMN "bounce_held_at";
-- reverse: modify "outbound_messages" table
ALTER TABLE "outbound_messages" DROP COLUMN "hard_bounced_at";
