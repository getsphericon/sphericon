-- +goose Up
-- Leave room on each new page of messages, so that a delivery or an open is written beside its message
-- and touches no index. The pages already written stay as they are.
ALTER TABLE "outbound_messages" SET (fillfactor = 85);

-- +goose Down
ALTER TABLE "outbound_messages" RESET (fillfactor);
