-- One Workspace of 1M Contacts. Every random value is a hash of the row's number, so two runs make the
-- same data. Foreign keys are not checked while loading (session_replication_role).
SET session_replication_role = replica;

CREATE SCHEMA IF NOT EXISTS gen;
-- u is a uniform number in [0, 1) of the row g for the column "seed".
CREATE OR REPLACE FUNCTION gen.u(g bigint, seed bigint) RETURNS double precision LANGUAGE sql IMMUTABLE PARALLEL SAFE
  AS $$ SELECT (hashint8extended(g, seed) & 9007199254740991)::double precision / 9007199254740992 $$;
-- pick is one of the values of a, by u.
CREATE OR REPLACE FUNCTION gen.pick(a text[], u double precision) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE
  AS $$ SELECT a[1 + floor(u * array_length(a, 1))::int] $$;
-- The fixed "now" of the whole prototype, which the Instance clock of the measured code reads too.
CREATE OR REPLACE FUNCTION gen.now() RETURNS timestamptz LANGUAGE sql IMMUTABLE PARALLEL SAFE
  AS $$ SELECT timestamptz '2027-01-02 12:00:00+00' $$;
-- contact_of is the Contact of an Event: 12% of the Contacts have none, and the busiest have thousands.
CREATE OR REPLACE FUNCTION gen.contact_of(u double precision) RETURNS bigint LANGUAGE sql IMMUTABLE PARALLEL SAFE
  AS $$ SELECT (floor(880000 * power(u, 1.6))::bigint * 387421) % 1000000 + 1 $$;
-- at is when the Event g of n happened, over three years and denser towards now.
CREATE OR REPLACE FUNCTION gen.at(g bigint, n bigint) RETURNS timestamptz LANGUAGE sql IMMUTABLE PARALLEL SAFE
  AS $$ SELECT timestamptz '2027-01-02 12:00:00+00' - make_interval(secs =>
         1095 * 86400.0 * power(1 - (g::double precision - 1) / n, 1.4) + 21600 * ((hashint8extended(g, 99) & 1048575)::double precision / 1048576)) $$;

INSERT INTO workspaces (id, revision, name, collect_key, engagement_tracking_default, attribution_window_days, timezone, reporting_currency)
VALUES (1, 1, 'Prototype', 'omck_prototype', 'track', 5, 'America/New_York', 'USD');

INSERT INTO custom_fields (created_at, updated_at, key, name, type, workspace_id, revision)
SELECT gen.now(), gen.now(), v.key, v.name, v.type, 1, 1 FROM (VALUES ('plan', 'Plan', 'string'), ('score', 'Score', 'number')) v(key, name, type);

INSERT INTO contacts (id, created_at, updated_at, revision, subject_id, email, phone, first_name, last_name, country, city, source, custom_fields, workspace_id)
SELECT g, t, t, 1,
  CASE WHEN gen.u(g, 1) < 0.6 THEN 'user-' || g END,
  CASE WHEN gen.u(g, 2) < 0.92 THEN 'person' || g || '@example.com' END,
  CASE WHEN gen.u(g, 3) < 0.3 THEN '+1' || (2000000000 + g) END,
  gen.pick('{Ann,Bob,Cara,Dan,Erin,Fay,Gus,Hal,Ida,Jon}', gen.u(g, 4)),
  gen.pick('{Smith,Jones,Brown,Davis,Moore,Clark,Hall,Young,King,Lee}', gen.u(g, 5)),
  CASE WHEN gen.u(g, 6) < 0.9 THEN 'US' ELSE 'CA' END,
  gen.pick('{Springfield,Austin,Denver,Boston,Seattle,Chicago,Miami,Portland}', gen.u(g, 7)),
  'api',
  jsonb_build_object('plan', gen.pick('{free,free,free,starter,pro}', gen.u(g, 8)), 'score', floor(100 * gen.u(g, 9))::int),
  1
FROM generate_series(1, 1000000) g, LATERAL (SELECT gen.now() - make_interval(secs => 1095 * 86400.0 * (1 - g / 1000001.0)) AS t) c;
