-- +goose Up
-- modify "rule_firings" table: the Event's properties and the Actions' results are jsonb. The text
-- default goes first, since it cannot be cast; the rows hold JSON text, which casts as it is.
ALTER TABLE "rule_firings" ALTER COLUMN "results" DROP DEFAULT, ALTER COLUMN "properties" TYPE jsonb USING "properties"::jsonb, ALTER COLUMN "results" TYPE jsonb USING "results"::jsonb;

-- +goose Down
-- reverse: modify "rule_firings" table
ALTER TABLE "rule_firings" ALTER COLUMN "results" TYPE character varying USING "results"::text, ALTER COLUMN "results" SET DEFAULT '[]', ALTER COLUMN "properties" TYPE character varying USING "properties"::text;
