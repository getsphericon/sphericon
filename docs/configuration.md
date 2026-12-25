---
title: "Configuration reference"
---

Every environment variable Sphericon reads, with its default. The process environment is the only
source: the binary reads no `.env` file. Only the two keys it can make itself also come from files, in
`SPHERICON_DATA_DIR`. Set the variables where the process starts: a Kubernetes
`env`/`envFrom` (a Secret through `secretKeyRef` or `secretRef`), a compose `environment`/`env_file`,
a systemd `Environment`/`EnvironmentFile`. A value that does not parse as its type, and a missing
required variable, stop the start.

Two variables are read apart from the list below:

- `SPHERICON_ENV`: the environment the process runs as. `production` (also when unset), or
  `development` and `test` for a checkout's dev stack and the test suites.
  It changes no default; `development` and `test` relax production-only behaviour such as the
  development License key, and the release image sets `production`.
- `OTEL_CONFIG_FILE` points to an OpenTelemetry declarative configuration file (YAML) for exporting
  traces and metrics. The [example configuration](otel.example.yaml) sends both over OTLP/HTTP to a
  local collector at `http://localhost:4318`. To use a different collector, set
  `OTEL_EXPORTER_OTLP_ENDPOINT` to its base URL without a trailing slash. OTLP export is off when
  `OTEL_CONFIG_FILE` is unset. Logs go to stdout. The metrics the Instance exports are listed in
  [metrics](metrics.md).

## Provider executors

A default installation runs the installed adapters in the app. To run Vonage and Telegram on an
authenticated integrations service, set `SPHERICON_PROVIDER_EXECUTION` to a JSON object such as:

```json
{
  "services": {
    "messaging": {
      "address": "executor.example.com:8443",
      "caFile": "/run/provider-tls/ca.pem",
      "certFile": "/run/provider-tls/client.pem",
      "keyFile": "/run/provider-tls/client-key.pem"
    }
  },
  "routes": { "vonage": "messaging", "telegram": "messaging" },
  "allowed": ["vonage", "telegram"]
}
```

The same service handles each operation for a routed Provider. A route explicitly set to
`"embedded"` selects the installed adapter. Experimental adapters require their Provider ID in
`experimental` in addition to passing the allowlist. Catalog metadata is refreshed on startup,
every minute, and each time the catalog is fetched. Give each app replica a persistent
`SPHERICON_PROVIDER_CATALOG_CACHE` file in a writable directory. An outage leaves the last
known metadata visible. Sends, bot operations and callback verification stay bound to the selected executor.

### Several copies of a service

Run several copies of a service to add capacity and to restart them one by one. Each replica of the
app spreads its calls over every address the host of `address` resolves to, so that name has to
resolve to all the copies: a Kubernetes
[headless Service](https://kubernetes.io/docs/concepts/services-networking/service/#headless-services)
(`clusterIP: None`), or a DNS name with one A or AAAA record per copy. A Service with a cluster IP
hides the copies behind one address, and each replica stays with one of them. Every copy needs a
server certificate for that name. One host that resolves to one address works too.

A copy gets calls while the standard gRPC health service reports it `SERVING` (a service without
health checks counts as serving). With no serving copy, its Providers are unavailable. The
[integrations service](https://github.com/getsphericon/integrations#several-copies) reports
`NOT_SERVING` when told to stop and finishes the calls it has, within 35 seconds. The app never
retries a call that a copy may have processed.

The app resolves the name again when a connection closes, at most once in 30 seconds. The
integrations service closes each connection after a minute, so a copy added to the name gets calls
within about a minute, plus the time DNS takes to publish it. A service that never closes
connections is not asked again until a copy stops. A copy that comes back at the same address is
reconnected within about 5 seconds.

Restart copies one at a time. When a restarted copy comes up at a new address, as a Kubernetes Pod
does, leave two minutes before the next one (`minReadySeconds: 120` on a Deployment), so that every
replica has found it, and set `terminationGracePeriodSeconds: 40`.

Run `sphericon providers affected vonage` before removing a Provider from the allowlist or
withdrawing its route. The command lists every affected Workspace and Connection so you can
prepare for the change. Removing a previously discovered remote route preserves its cached
catalog entry as withdrawn. The Connection and delivery history remain available.

Before changing an executor or a Provider's settings version, pause traffic and stop the app's
other replicas. Start one app replica with the selected executor and check the catalog before
resuming traffic. Sphericon discovers the executor through the `ExecutorV3Service` RPC service and checks the
stored settings version separately. It checks the Connections and sending uses for each affected
Provider before admitting calls. It saves any translated settings together only after all of them
pass validation. Update all app and executor replicas to the same route and settings version
before bringing them back into service.

An authorization prompt during migration means the executor could not translate the stored
authorization. Restore the previous compatible executor and repair the affected Connection before
retrying. An unsupported settings version leaves the Provider unavailable. After settings have changed, roll back only to an executor that accepts the
stored version. If activation is refused, restore the last compatible executor.

Set `SPHERICON_PROVIDER_OPTIONS` on the app to override settings of embedded adapters. This
development setting allows the local SMTP relay.

```sh
SPHERICON_PROVIDER_OPTIONS='{"smtp":{"allowPrivateHosts":true}}'
```

Set `-provider-options` on a remote executor to configure the adapters it runs. Both take the same
JSON object, with the keys and defaults defined by the
[integrations catalog](https://github.com/getsphericon/integrations#standalone-use). Store Workspace
credentials on their Connections and configure the System sender separately.

## System sender

Select an email Provider with `SPHERICON_SYSTEM_EMAIL_PROVIDER` and supply its account schema
values through `SPHERICON_SYSTEM_EMAIL_CREDENTIALS`. Set the operator's From and optional
Reply-To. Supply any additional fields required by the Provider's email sending schema through
`SPHERICON_SYSTEM_EMAIL_SETTINGS`. The app fills a single declared email identity and the declared
sender display name from the operator's From settings.

For example, a development instance can deliver through a local SMTP relay:

```sh
SPHERICON_SYSTEM_EMAIL_PROVIDER=smtp
SPHERICON_SYSTEM_EMAIL_CREDENTIALS='{"host":"127.0.0.1","port":"1025"}'
SPHERICON_PROVIDER_OPTIONS='{"smtp":{"allowPrivateHosts":true}}'
SPHERICON_SYSTEM_EMAIL_FROM=notices@example.com
SPHERICON_SYSTEM_EMAIL_REPLY_TO=support@example.com
```

Supply credentials through the deployment's secret store. An empty Provider setting disables
system mail. The embedded catalog is the default and follows the catalog allowlist and experimental
opt-in. Set `SPHERICON_SYSTEM_EMAIL_EXECUTOR` to a named service only when you want system mail to
depend on that service. Even when Workspace routes share the same Provider, the System sender uses
its own configured executor and account. Remote discovery must succeed at startup. An outage
interrupts system mail, including invitations and password resets, and sends stay bound to the
chosen executor. The Test inbox continues to capture mail locally.

## Provider authorization

Register the public app URL followed by `/oauth/provider` as the redirect URL for each OAuth
application. Set `SPHERICON_PROVIDER_OAUTH_APPS` on every replica to a JSON object keyed by
Provider ID, such as `{"shopify":{"clientId":"example-client","clientSecret":"example-secret"}}`.
Store this value alongside other Instance credentials.

The Shopify adapter requests the fixed `read_customers` and `read_orders` scope set.
Historical order import and live order delivery both use `read_orders`. A store can use
the saved authorization for either without another consent request. Live order delivery
starts only when a Workspace member enables it. A Workspace member
completes authorization in the console for each store. An API token cannot complete a browser
authorization started by a member. See [Shopify setup and coverage](https://getsphericon.com/docs/integrations/shopify)
for import scope and recovery.

<!-- The list between the envdoc markers is generated from the `env` tags and doc comments of
config.Environment: change the code and run `mise run generate:configdoc`, never edit it by hand. -->

<!--envdoc:begin-->

## Environment

Environment is every variable the Instance reads, with its default.

 - `PORT` (default: `3000`) - The port the public HTTP server listens on, on every interface.
 - `SPHERICON_ENCRYPTION_KEY` (**required**, non-empty) - The base64 Tink keyset that encrypts stored credentials and seals unsubscribe and confirmation
links. The start is refused without it, unless `SPHERICON_DATA_DIR` holds one, and with a key
other than the one the database was first started with. Generate it with `sphericon genkey`, back it up, and change it only with
`sphericon encryption-key rotate`.
 - `SPHERICON_DATABASE_URL` (**required**, non-empty) - The PostgreSQL connection string, such as `postgres://user:pass@host:5432/db?sslmode=require`;
`sslmode=verify-full` with `sslrootcert` also verifies the server's certificate. The job queue
LISTENs for new jobs on a session of its own: behind PgBouncer, it must reach Postgres directly
or a pool in session mode, never transaction mode.
 - `SPHERICON_DATA_DIR` - The directory an Instance of one replica keeps its own files in, such as `/var/lib/sphericon`; it
is made when it does not exist. With it, a start needs only `SPHERICON_DATABASE_URL` besides: the
directory completes the variables below where they are empty. `SPHERICON_ENCRYPTION_KEY` and
`SPHERICON_JWT_SECRET` are made in `keys/` by the first start on a new database and read there by
every later one; back them up with `sphericon keys`. On a database a server has already started
on, no key is made and the start is refused. `SPHERICON_BLOB_URL` is `uploads/`, and
`SPHERICON_DB_AUTO_MIGRATE` is `true`. Empty completes nothing, and both keys are then required.
 - `SPHERICON_APP_URL` (default: `http://localhost:3000`) - The public origin of the Instance, `https://` in production: sessions and mailed links are built
on it, and every other public origin defaults to it. An `https://` origin makes the session cookie
Secure, and its host is the Passkey relying party id (ADR 0052), so changing the host
invalidates every registered Passkey. An Instance served on an IP address cannot use Passkeys.
A value with a path, a query or no http(s) scheme stops the start.
 - `SPHERICON_API_URL` - The public origin of a dedicated host of the external API, such as `https://api.example.com`,
whose proxy passes a request for `/contacts` to this Instance as `/api/contacts`. The console's
code samples name it. Empty names `/api` on `SPHERICON_APP_URL`, which goes on serving the API
either way; a value that is not an origin stops the start.
 - `SPHERICON_MCP_URL` - The public origin of a dedicated MCP host, such as `https://mcp.example.com`: the MCP resource
is then served there while the OAuth issuer and consent screen stay on `SPHERICON_APP_URL`.
Empty serves MCP on `SPHERICON_APP_URL`; a value that is not an origin stops the start.
 - `SPHERICON_TRACKER_URL` - The public origin for `/collect` when a Workspace has no serving Tracking domain, such as
`https://t.example.com`. Route this host to the same Instance.
Empty uses `SPHERICON_APP_URL`; a value that is not an origin stops the start.
 - `SPHERICON_FORM_URL` - The public Form origin for the browser SDK at `/t.js`, such as `https://forms.example.com`.
Route this host to the same Instance. Empty uses `SPHERICON_APP_URL`; a value that is not an
origin stops the start.
 - `SPHERICON_LINK_URL` - The public origin of the links the Instance puts in messages of a Workspace with no serving
Tracking domain (opens, clicks, unsubscribe, confirm, short links) and of its uploaded pictures,
such as `https://links.example.com`. Route this host to the same Instance: it serves the links,
the pictures and a root page that says where to report abuse, and nothing else. Give it a domain
other than the app's, since one sender's links can get a whole domain blocked or suspended. Its
pages open on `SPHERICON_APP_URL`, which recipients must reach. A message keeps the origin it was
sent with, so an origin once used goes on serving. Empty uses `SPHERICON_APP_URL`; a value that
is not an origin stops the start.
 - `SPHERICON_INGEST_URL` - The public origin of the addresses given to providers, stores and data platforms (`/hooks/` and
`/sources/`), such as `https://ingest.example.com`. Route this host to the same Instance: it
serves these paths and nothing else. An address already given to a service keeps working on
`SPHERICON_APP_URL`. Empty uses `SPHERICON_APP_URL`; a value that is not an origin stops the
start.
 - `SPHERICON_BLOB_URL` - Where the pictures Members upload to a Workspace's image library are stored, a
`gocloud.dev/blob` URL of one of four kinds. A directory, such as a persistent volume:
`file:///var/lib/sphericon/uploads?no_tmp_dir=true` (`no_tmp_dir` writes an upload's temporary
file beside it rather than in `/tmp`, which may be another device; `create_dir=true` creates
the directory); only the process that mounts it sees it, so it serves one replica only
(`SPHERICON_REPLICAS`). S3: `s3://bucket?region=eu-west-1`, credentials from the AWS SDK's own
environment (`AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`, a profile or a role); an
S3-compatible store such as MinIO adds its address and path-style requests,
`s3://bucket?endpoint=https://minio.example.com&use_path_style=true&region=us-east-1`. Google
Cloud Storage: `gs://bucket`, with Application Default Credentials
(`GOOGLE_APPLICATION_CREDENTIALS` or the workload's service account). Azure Blob Storage:
`azblob://container`, the account from `AZURE_STORAGE_ACCOUNT` and the credential from
`AZURE_STORAGE_KEY` or Azure's default credential chain. `mem://` keeps the files in the
process's memory, for tests. A file's key is part of its public address, and so of mail
already sent: when the storage moves, copy every object under its key as it is, never renamed.
Empty is `uploads/` in `SPHERICON_DATA_DIR`. Without that directory it turns upload off, and the
editor and the Brand kit say so; inserting a picture by its URL keeps working. A value that
cannot be opened stops the start.
 - `SPHERICON_MEDIA_URL` - The public origin of a domain of your own that serves the stored pictures at their keys, such
as `https://media.example.com`: a CDN or a public bucket domain over `SPHERICON_BLOB_URL`, whose
root answers `/<key>` with the stored file (a CDN whose origin is the Instance maps it to the
Instance's `/media/<key>`). New uploads' addresses are built on it; empty builds them on the
Workspace's Tracking domain while it serves, else on `SPHERICON_LINK_URL`. An address is kept as
it was built, so a change applies to new uploads only, and mail already sent keeps the old
host: pick the domain once and never change it. The Instance's `/media/<key>` keeps serving
every key. A value that is not an origin stops the start.
 - `SPHERICON_REPLICAS` (default: `1`) - How many replicas of the Instance run, each its own process (the Helm chart sets it from
`replicaCount`). With more than one, the start is refused unless `SPHERICON_BLOB_URL` names
storage every replica shares (`s3://`, `gs://` or `azblob://`): with `file://`, `mem://` or
none, a picture one replica stored would be missing on the others.
 - `SPHERICON_BOOTSTRAP_TOKEN` - The token the external API's bootstrap operation takes in `X-Bootstrap-Token` to mint an API
token of the oldest Workspace without a caller token. It works once: after it has minted, every
call is refused. Empty refuses every bootstrap.
 - `SPHERICON_CORS_ORIGINS` - Comma-separated origins allowed credentialed CORS on the cookie-authenticated surfaces
(`/site`, `/staff`). Empty is same-origin only, which the bundled app needs; the bearer-token
surfaces answer any origin without credentials either way.
 - `SPHERICON_JWT_SECRET` (**required**, non-empty) - Signs sessions and open and click tracking links. The start is refused without it, unless
`SPHERICON_DATA_DIR` holds one. Generate one with `openssl rand -hex 32`.
 - `SPHERICON_JWT_SECRET_SECONDARY` - The second secret of a JWT secret rotation. It verifies sessions and tracking links signed
before the rotation. Empty outside a rotation.
 - `SPHERICON_SESSION_TTL` (default: `24h`) - The lifetime of a site session, a Go duration such as `12h`: both the token's expiry and the
cookie's, with no refresh (ADR 0020).
 - `SPHERICON_LICENSE_KEY` - The Enterprise Edition license key (ADR 0014), a JWT signed with Ed25519. Empty runs the free
core. An expired key also runs the free core and logs a warning (ADR 0035); a malformed key or
one whose signature does not verify stops the start.
 - `SPHERICON_ANALYTICS_STORE_URL` - The address of the Analytics store (ADR 0347), such as `http://analytics-store:8090`. With the
`analytics_store` license feature, Segment previews and counts read their Event tests from it;
empty, or without the feature, Postgres answers them.
 - `SPHERICON_ANALYTICS_STORE_TOKEN` - The shared token the app sends the Analytics store, which must be the store's own
`SPHERICON_ANALYTICS_STORE_TOKEN`.
 - `SPHERICON_ANALYTICS_STORE_LAG` (default: `15m`) - How far behind the Events the Analytics store may be for the app to read from it, a Go duration;
a store further behind is skipped and Postgres answers.
 - `SPHERICON_ANALYTICS_STORE_TIMEOUT` (default: `3s`) - How long the app waits for the Analytics store before it falls back to Postgres, a Go duration.
 - `SPHERICON_ACCOUNT_LINK_URL` - The address of an external account page. With `SPHERICON_ACCOUNT_LINK_SIGNING_KEY`, a
Workspace Owner sees an Account link that opens it with a signed token. The app never calls
this address.
 - `SPHERICON_ACCOUNT_LINK_SIGNING_KEY` - The base64 Ed25519 seed that signs the Account link token (`openssl rand -base64 32`). The
matching public key is published at `/.well-known/jwks.json`, so the receiver needs no secret.
 - `SPHERICON_STAFF_JWT_SECRET` - Signs the Staff member session and login challenge (ADR 0026, ADR 0063). Empty turns the Staff
sign-in off; set, it must differ from `SPHERICON_JWT_SECRET`. The `staff` license feature
requires it. Generate one with `openssl rand -hex 32`.
 - `SPHERICON_STAFF_SESSION_TTL` (default: `4h`) - The lifetime of a Staff member session, a Go duration: no refresh and no "remember me".
 - `SPHERICON_STAFF_HOLD_MAX_EXPIRY` (default: `720h`) - How far ahead a service may set a Staff hold's expiry, a Go duration; a later expiry is
refused.
 - `SPHERICON_COMPLAINT_RATE_FLOOR` (default: `1000`) - The fewest deliveries in a window, per Sending domain, to the mailbox providers that report
complaints for the Complaint rate to be defined (ADR 0185); below it the rate is shown as
undefined everywhere, and the abuse detector (`staff` license) does not judge it.
 - `SPHERICON_NOTIFY_CAP_PER_HOUR` (default: `100`) - How many Notifies (a Rule's or an Automation's mail to chosen Members about a Contact) a
Workspace may queue in an hour; one over is skipped, and Needs attention shows it while it
lasts. A safety valve: two Notifies at once may pass it by a few.
 - `SPHERICON_INVITATIONS_PER_WORKSPACE_PER_DAY` (default: `100`) - How many addresses a Workspace may invite in 24 hours: every Invitation created or renewed
counts, a Resend too. An invite that would pass it is refused whole and says how many remain
(ADR 0317). Every Invitation mails a stranger from the Instance's System sender, so the limit is
the Instance's and a Workspace cannot raise it.
 - `SPHERICON_ABUSE_VOLUME_FLOOR` (default: `1000`) - The fewest sends in the trailing 24 hours, per Sending domain, for the abuse detector (`staff`
license, ADR 0026) to judge its Bounce rate; below it nothing is frozen on bounces.
The Complaint rate has its own floor, SPHERICON_COMPLAINT_RATE_FLOOR.
 - `SPHERICON_ABUSE_FREEZE_COMPLAINT_PERCENT` (default: `0.3`) - The complaint rate, in percent, at which the abuse detector suspends the whole Workspace and
tells its Owners.
 - `SPHERICON_ABUSE_FREEZE_BOUNCE_PERCENT` (default: `10`) - The bounce rate, in percent, at which the abuse detector suspends the whole Workspace.
 - `SPHERICON_SUPPORT_EMAIL` - The support address shown to a Workspace's Owners with a suspension (banner and notice email),
where they appeal, and on the root page of the `SPHERICON_LINK_URL` host, where a recipient
reports abuse. Empty shows none.
 - `SPHERICON_DB_AUTO_MIGRATE` - Applies the embedded migrations at start, convenient for a single replica. Empty is `true` with
`SPHERICON_DATA_DIR`, and `false` without it.
 - `SPHERICON_DB_MIGRATE_TIMEOUT` (default: `10m`) - With `SPHERICON_DB_AUTO_MIGRATE` on, the longest a start waits for the migration lock and
the run before it fails, a Go duration; `0` is no limit. `sphericon migrate` has no limit.
 - The request body limits.
   - `SPHERICON_MAX_BODY_BYTES` (default: `1048576`) - The largest request body, in bytes, accepted on every surface but `/collect`; a larger one is
answered `413`.
   - `SPHERICON_COLLECT_MAX_BODY_BYTES` (default: `512000`) - The largest `/collect` batch (`POST /collect/events`), in bytes; a larger one is answered `413`.
   - `SPHERICON_COLLECT_MAX_EVENT_BYTES` (default: `32768`) - The largest single `/collect` event, in bytes: an identify body, or each event of a batch. A
larger identify is answered `413`; a larger event is refused alone, in its result of the batch.
   - `SPHERICON_CSV_IMPORT_MAX_BYTES` (default: `52428800`) - The largest CSV file of Contacts a Member uploads to import, in bytes (50 MiB by default); a
larger one is answered `413` with the limit. Raise it for a large migration.
   - `SPHERICON_IMAGE_MAX_BYTES` (default: `5242880`) - The largest picture a Member uploads to a Workspace's image library, in bytes (5 MiB by
default); a larger one is refused before it is stored, answered `413` with the limit.
 - The per-policy rate limits (ADR 0025); `0` disables a limit.
   - `SPHERICON_RATE_LIMIT_HUMAN_PER_MINUTE` (default: `60`) - Requests per minute per client IP and endpoint on the public human-facing endpoints
(password reset, Invitation lookup and accept, consent confirm); over it `429` with `Retry-After`.
   - `SPHERICON_RATE_LIMIT_API_BURST_PER_SECOND` (default: `20`) - Requests per second per Workspace on `/api` and `/mcp` (one shared budget); over it `429`
with `Retry-After`.
   - `SPHERICON_RATE_LIMIT_API_PER_MINUTE` (default: `600`) - Requests per minute per Workspace on `/api` and `/mcp`, stacked on the burst limit.
   - `SPHERICON_RATE_LIMIT_FAILED_AUTH_PER_MINUTE` (default: `30`) - Failed credential checks (bearer token, collect key) per minute per client IP; successful
ones are not counted.
   - `SPHERICON_RATE_LIMIT_TRACKING_PER_MINUTE` (default: `600`) - Opens and clicks recorded per minute per client IP. It never refuses a recipient: over it the
redirect or pixel is still served and the event is not recorded.
   - `SPHERICON_RATE_LIMIT_LOGIN_FAILURES` (default: `5`) - Failed logins one account may have within 15 minutes before login answers `429` with an
exponentially growing delay, even for a correct password (no lockout).
   - `SPHERICON_RATE_LIMIT_LOGIN_IP_PER_MINUTE` (default: `20`) - Login requests per minute per client IP.
   - `SPHERICON_RATE_LIMIT_COLLECT_PER_MINUTE` (default: `6000`) - Requests per minute per Workspace on `/collect`, a budget of its own apart from `/api` and
`/mcp`.
   - `SPHERICON_RATE_LIMIT_EVENT_SOURCE_PER_MINUTE` (default: `600`) - Requests per minute per Workspace on the Event sources (`/sources/`), a budget of its own
apart from `/api`, `/mcp` and `/collect`.
   - `SPHERICON_RATE_LIMIT_COLLECT_IP_PER_MINUTE` (default: `300`) - Requests per minute per client IP on `/collect`.
   - `SPHERICON_RATE_LIMIT_SERVICE_PER_MINUTE` (default: `600`) - Requests per minute per Service credential on the internal listener's service endpoints.
   - `SPHERICON_RATE_LIMIT_FORGOT_PASSWORD_PER_ADDRESS_PER_HOUR` (default: `3`) - Verification, password recovery and email change each have a separate hourly address budget
of this size. An exhausted Sign-up and verification resend budget answers 429 with the next
available time (ADR 0223). Password recovery and email change keep the silent 202 (ADR 0031).
   - `SPHERICON_RATE_LIMIT_FORGOT_PASSWORD_IP_PER_HOUR` (default: `10`) - Forgot-password requests per client IP per hour; over it `429`.
   - `SPHERICON_RATE_LIMIT_SIGNUP_IP_PER_HOUR` (default: `5`) - Sign-up requests per client IP per hour; over it `429` with `Retry-After` (ADR 0237).
 - `SPHERICON_UNVERIFIED_USER_RETENTION` (default: `168h`) - The age past which an Unverified User with no Membership is deleted by a daily job, freeing
the address, a Go duration; `0` disables it (ADR 0030).
 - `SPHERICON_EVENT_LIVE_WINDOW` (default: `72h`) - The age past which the external API refuses a live Event as history that belongs in a
Backfill, a Go duration. A Backfill and `/collect` are not limited.
 - `SPHERICON_TEST_INBOX_RETENTION` (default: `168h`) - How long a Test inbox keeps a Captured message, a Go duration (ADR 0058).
 - `SPHERICON_TEST_INBOX_MAX_MESSAGES` (default: `200`) - How many Captured messages a Workspace's Test inbox keeps, the newest ones (ADR 0058).
 - The Postgres connection pools of one replica.
   - `SPHERICON_DB_MAX_OPEN_CONNS` (default: `15`) - The most open connections of one replica's `database/sql` pool (ent, the event bus, job
workers). The defaults fit two replicas under Postgres' `max_connections=100`.
   - `SPHERICON_DB_MAX_IDLE_CONNS` (expand, default: `${SPHERICON_DB_MAX_OPEN_CONNS}`) - The most idle connections that pool keeps. Empty is `SPHERICON_DB_MAX_OPEN_CONNS`.
It is declared after MaxOpenConns: the expansion reads that field's parsed value.
   - `SPHERICON_DB_CONN_MAX_LIFETIME` (default: `30m`) - The longest a pooled connection lives, a Go duration.
   - `SPHERICON_RIVER_DB_MAX_CONNS` (default: `25`) - The most connections of the job queue's own pool (fetch, completion, leader election), plus
one LISTEN connection outside it. Job workers use the `database/sql` pool, so it need not
match their number.
 - `SPHERICON_OUTBOUND_ALLOW` - Comma-separated `host:port` pairs (a name or an IP address, one port each, no wildcards) that
an outbound call to a third-party URL, such as a Webhook endpoint delivery, may reach although
the address is private or loopback, such as `n8n:5678` (ADR 0039). Redirects are still never
followed; a malformed value stops the start. The fetch of an OAuth client's metadata document
does not take it. Leave it empty on a multi-tenant host.
 - `SPHERICON_APP_LOCALE` (default: `en`) - The Instance's language, for the console and the app's own mail: `en`, `ru` or `es`, and
any other value is `en`. The external API and MCP answer in English whatever it is.
 - `SPHERICON_DO_NOT_TRACK` - `true` (or `1`) turns off the Telemetry report and automatic Release checks. It also
locks the Telemetry setting in the Staff console (ADR 0032).
When upgrading a deployment that sets `DO_NOT_TRACK`, rename it to `SPHERICON_DO_NOT_TRACK`.
 - `SPHERICON_MODE` (default: `selfhosted`) - The kind of deployment, `selfhosted` or `saas` (ADR 0060). It sets the defaults for the
Release check and the Telemetry report, and decides the email verification gate, the
Sign-up survey and whether sign-up starts open or closed, which a Staff member's switch in
the console overrides (ADR 0237). Any other value stops the start.
 - `SPHERICON_SENTRY_DSN` - The Sentry-compatible DSN the browser app reports its errors to, handed to the page when it is
served. Empty leaves the browser reporting off.
 - The Sign-in providers' OAuth clients (ADR 0048).
   - Google enables "Continue with Google". Register
`<SPHERICON_APP_URL>/site/sign-in-providers/google/callback` as the redirect URI of the Instance's
Google Cloud app.
     - `SPHERICON_SIGNIN_GOOGLE_CLIENT_ID` - The OAuth client id of the provider's app; set, it enables the provider.
     - `SPHERICON_SIGNIN_GOOGLE_CLIENT_SECRET` - The OAuth client secret of the provider's app.
   - GitHub enables "Continue with GitHub". Set `<SPHERICON_APP_URL>/site/sign-in-providers/github/callback`
as the callback URL of the Instance's GitHub OAuth app.
     - `SPHERICON_SIGNIN_GITHUB_CLIENT_ID` - The OAuth client id of the provider's app; set, it enables the provider.
     - `SPHERICON_SIGNIN_GITHUB_CLIENT_SECRET` - The OAuth client secret of the provider's app.
 - The Cloudflare Turnstile keys of the bot check (ADR 0237).
   - `SPHERICON_TURNSTILE_SITE_KEY` - The site key of the Turnstile widget, public: the sign-up, verification and password recovery
pages render the widget with it. Set together with `SPHERICON_TURNSTILE_SECRET_KEY`; both
empty turns the bot check off.
   - `SPHERICON_TURNSTILE_SECRET_KEY` - The secret key of the Turnstile widget, with which the server verifies each token with
Cloudflare before the request does anything. Set together with `SPHERICON_TURNSTILE_SITE_KEY`.
 - `SPHERICON_LOG_LEVEL` (default: `info`) - The log level: `debug`, `info`, `warn` or `error`, in any case; a value that names no level
stops the start.
 - `SPHERICON_LOG_FORMAT` (default: `json`) - The log format: `json`, or `text` for coloured human-readable lines; any other value stops the
start.
 - `OTEL_SERVICE_NAME` (default: `sphericon`) - The `service.name` reported on OpenTelemetry traces and metrics. The export destinations come
from the declarative configuration file `OTEL_CONFIG_FILE` names.
 - `SPHERICON_METRICS_ADDR` - The `host:port` of the opt-in Prometheus listener (ADR 0018). Leave it empty to disable
the listener. Give it a port other than `PORT`.
 - `SPHERICON_DNS_ADDR` - The `host:port` of a DNS server that verifies Sending domains and Join domains instead of the
host's resolver, for a development stack that publishes its own records. Leave it empty in
production.
 - `SPHERICON_INTERNAL_ADDR` - The `host:port` of the opt-in internal listener: the edge's on-demand TLS `ask` and, with the
`staff` license, the service endpoints of the Staff surface (ADR 0026, ADR 0038). Empty runs
none. Give it a port other than `PORT` and `SPHERICON_METRICS_ADDR`'s.
 - `SPHERICON_PROVIDER_OPTIONS` - JSON object of deployment options by Provider ID for the embedded catalog. The installed
adapters define the available options and validate them at startup.
 - `SPHERICON_PROVIDER_EXECUTION` - JSON object for Provider execution. The "services" map gives each named remote its
"address", "caFile", "certFile" and "keyFile". The "routes" map selects a service name
or "embedded" per Provider ID. The optional "allowed" and "experimental" arrays list
Provider IDs. Omit "allowed" to allow all Providers, or use [] to allow none.
 - `SPHERICON_PROVIDER_WORKER_SHARE_PERCENT` (default: `50`) - The percent of the workers that call Providers which one Provider may take, so that a service
that hangs leaves room for the others: of the workers of each job queue (Broadcast sends, other
jobs, imports and reconciliations) on each replica, rounded down and at least one. Work over the
share waits and is done later. `100` lets one Provider take them all, for an Instance that has
only one. A call a person waits for, such as a connection check, takes none of this share, and
one account still makes two calls at once. A value outside 1 to 100 stops the start.
 - `SPHERICON_PROVIDER_OAUTH_SECRETS` - JSON object of OAuth applications by Provider ID. Each entry has "clientId" and
"clientSecret". Register <SPHERICON_APP_URL>/oauth/provider as the redirect URL.
 - `SPHERICON_PROVIDER_CATALOG_CACHE` - Path to a writable, persistent catalog cache. Required with SPHERICON_PROVIDER_EXECUTION
when configuring remote services. Give each app replica its own file.
 - `SPHERICON_TRACKING_CNAME_TARGET` - The edge host a Workspace's Tracking domain (e.g. `t.example.com`) is a CNAME to, such as
`edge.example.com`, in lowercase and without a trailing dot (ADR 0038, ADR 0071). Empty turns
Tracking domains off: the section is hidden on Settings, Domains and no host is set or
checked.
 - `SPHERICON_TRACKING_HOST_HEADER` - The request header the edge sets to the customer's host, such as `X-Forwarded-Host` (ADR
0038), believed only from a peer inside `SPHERICON_TRACKING_EDGE_CIDRS`. Empty uses the
connection's `Host`. Have the proxy of the Instance's own host drop this header.
 - `SPHERICON_TRACKING_EDGE_CIDRS` (default: `127.0.0.0/8,::1/128`) - Comma-separated CIDRs the edge connects from: the only peers whose
`SPHERICON_TRACKING_HOST_HEADER` is believed. A proxy on another machine must be listed.
 - `SPHERICON_TRUSTED_PROXY_CIDRS` (default: `127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7`) - Comma-separated CIDRs of the reverse proxies in front of the Instance (ADR 0175): a request's
`X-Forwarded-For` is read only when it comes from one of them, and its rightmost address
outside them is the client's, the one the rate limits key on and consent records keep. The
default trusts loopback and the private networks, where a proxy on the same host, in a
container network or in a cluster connects from; list a proxy on a public address. Empty trusts
none: the connection's own address is the client's.
 - `SPHERICON_SYSTEM_EMAIL_PROVIDER` - Catalog Provider ID for the Instance's own mail (verification, password reset, invitations).
Leave empty to disable outbound system mail.
 - `SPHERICON_SYSTEM_EMAIL_EXECUTOR` - Executor for system mail. Empty or "embedded" uses the app's own catalog. A service name from
SPHERICON_PROVIDER_EXECUTION requires that service to be available for system mail.
 - `SPHERICON_SYSTEM_EMAIL_CREDENTIALS` - JSON object of string values for the Provider's account schema. Supply operator credentials.
 - `SPHERICON_SYSTEM_EMAIL_SETTINGS` - JSON object of additional string values for the Provider's email sending schema.
 - `SPHERICON_SYSTEM_EMAIL_FROM` (default: `noreply@sphericon.localhost`) - The bare From address of the Instance's own mail, such as `noreply@example.com`.
 - `SPHERICON_SYSTEM_EMAIL_FROM_NAME` - The display name of the From of the Instance's own mail; empty uses "sphericon".
 - `SPHERICON_SYSTEM_EMAIL_REPLY_TO` - The System sender's own `Reply-To`: one bare address, such as `replies@example.com`, set on the
Instance's own mail (verification, reset, invitations, notices). Empty sets no header. Not an
Integration setting and never taken from a Workspace's Sending domain.

<!--envdoc:end-->
