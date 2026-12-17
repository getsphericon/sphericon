-- +goose Up
ALTER TABLE "integrations" ADD CONSTRAINT "integrations_connections_integrations" FOREIGN KEY ("workspace_id", "connection_id") REFERENCES "connections" ("workspace_id", "id") ON UPDATE NO ACTION ON DELETE RESTRICT NOT VALID;

-- +goose Down
ALTER TABLE "integrations" DROP CONSTRAINT "integrations_connections_integrations";
