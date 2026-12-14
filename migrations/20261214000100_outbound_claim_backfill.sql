-- +goose Up
-- Before the lease columns, claimed_at was the lease's start (the moment of the claim or its last
-- takeover) and the epoch meant a released claim. A pending claim in flight at deploy gets the lease
-- its claimed_at stood for (the 5 minutes of outboundmessages.DefaultLease), so it is not read as
-- released and taken over at once; a released one keeps none.
UPDATE "outbound_messages" SET "lease_ends_at" = "claimed_at" + interval '5 minutes'
WHERE "delivery_state" = 'pending' AND "lease_ends_at" IS NULL AND "claimed_at" > 'epoch'::timestamptz;
-- claimed_at is now when the message was first claimed, which created_at already holds for a row
-- still pending: its old value was a lease start, or the epoch.
UPDATE "outbound_messages" SET "claimed_at" = "created_at" WHERE "delivery_state" = 'pending';

-- +goose Down
-- The old values are not kept: nothing to reverse.
