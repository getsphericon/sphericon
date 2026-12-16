-- +goose Up
-- the keys with the Topic take the names of the keys they replace
ALTER INDEX "consent_stamps_ws_channel_dest_source_topic" RENAME TO "consent_stamps_ws_channel_dest_source";
ALTER INDEX "unsubscribes_ws_channel_dest_source_topic" RENAME TO "unsubscribes_ws_channel_dest_source";

-- +goose Down
ALTER INDEX "unsubscribes_ws_channel_dest_source" RENAME TO "unsubscribes_ws_channel_dest_source_topic";
ALTER INDEX "consent_stamps_ws_channel_dest_source" RENAME TO "consent_stamps_ws_channel_dest_source_topic";
