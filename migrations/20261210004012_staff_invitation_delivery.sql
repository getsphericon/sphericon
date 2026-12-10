-- +goose Up
-- modify "staff_invitations" table
ALTER TABLE "staff_invitations" ADD COLUMN "activation_url_encrypted" character varying NULL, ADD COLUMN "delivery_status" character varying NOT NULL DEFAULT 'copy';

-- +goose Down
-- reverse: modify "staff_invitations" table
ALTER TABLE "staff_invitations" DROP COLUMN "delivery_status", DROP COLUMN "activation_url_encrypted";
