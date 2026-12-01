-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE "orders" VALIDATE CONSTRAINT "orders_credited_step_check";

-- +goose Down
