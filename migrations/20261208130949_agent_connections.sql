-- +goose Up
-- A Connection is an Agent connection (GLOSSARY): the foreign keys of its edges take the edges' new
-- names, a rename that keeps each key as it is, and the credential and author kind stored as
-- `connection` reads `agent_connection`.
ALTER TABLE "api_tokens" RENAME CONSTRAINT "api_tokens_memberships_connections" TO "api_tokens_memberships_agent_connections";
ALTER TABLE "api_tokens" RENAME CONSTRAINT "api_tokens_oauth_clients_connections" TO "api_tokens_oauth_clients_agent_connections";
UPDATE "audit_entries" SET "credential_kind" = 'agent_connection' WHERE "credential_kind" = 'connection';
UPDATE "automation_authors" SET "kind" = 'agent_connection' WHERE "kind" = 'connection';
UPDATE "broadcast_authors" SET "kind" = 'agent_connection' WHERE "kind" = 'connection';
UPDATE "email_template_authors" SET "kind" = 'agent_connection' WHERE "kind" = 'connection';
UPDATE "rule_authors" SET "kind" = 'agent_connection' WHERE "kind" = 'connection';
UPDATE "segment_authors" SET "kind" = 'agent_connection' WHERE "kind" = 'connection';

-- +goose Down
UPDATE "segment_authors" SET "kind" = 'connection' WHERE "kind" = 'agent_connection';
UPDATE "rule_authors" SET "kind" = 'connection' WHERE "kind" = 'agent_connection';
UPDATE "email_template_authors" SET "kind" = 'connection' WHERE "kind" = 'agent_connection';
UPDATE "broadcast_authors" SET "kind" = 'connection' WHERE "kind" = 'agent_connection';
UPDATE "automation_authors" SET "kind" = 'connection' WHERE "kind" = 'agent_connection';
UPDATE "audit_entries" SET "credential_kind" = 'connection' WHERE "credential_kind" = 'agent_connection';
ALTER TABLE "api_tokens" RENAME CONSTRAINT "api_tokens_oauth_clients_agent_connections" TO "api_tokens_oauth_clients_connections";
ALTER TABLE "api_tokens" RENAME CONSTRAINT "api_tokens_memberships_agent_connections" TO "api_tokens_memberships_connections";
