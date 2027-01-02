// Package config reads the Instance's configuration from the process environment into Config.
//
// The environment is the only source: the binary reads no `.env` file and no `_FILE` sibling. The
// one exception is the two keys the Instance can make itself (keys.go, ADR 0376). The defaults do
// not depend on SPHERICON_ENV. A developer's checkout gets its variables from mise, a deployment
// from its orchestrator. caarlos0/env parses the variables by the `env` tags of Config, and envdoc
// writes the configuration reference (docs/configuration.md) from the same tags and the fields' doc
// comments, which are written for the operator who sets the variable.
package config

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"slices"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

//go:generate go tool envdoc -types Environment -output ../docs/configuration.md -edit

// Config is every setting of the Instance: the variables of its Environment, and what Load
// derives from them or a test sets. envdoc prints Environment's doc comments in the reference, so
// each one is written for the operator who sets the variable.
type Config struct {
	Environment
	Fixed

	// BodyLimits and RateLimits join the limits of the Environment (Uploads, Traffic) with those that
	// have no variable (ADR 0392).
	BodyLimits BodyLimits
	RateLimits RateLimits

	// IsDev is true in the development and test environments (SPHERICON_ENV): it relaxes
	// production-only behaviour locally.
	IsDev bool

	// Telemetry is false in the saas Mode, which sends no Telemetry report and locks the setting
	// off (ADR 0032, 0060). Nil in selfhosted leaves the decision to a Staff member.
	Telemetry *bool
	// ReleaseCheck is the Mode's default for the daily Release check (ADR 0032): on in
	// selfhosted and off in saas (ADR 0060). SPHERICON_DO_NOT_TRACK overrides it.
	ReleaseCheck bool
	// GitHubAPIURL is the API root the Release check asks; empty is api.github.com. It has
	// no environment variable: tests point it at a server of their own.
	GitHubAPIURL string
	// RequireEmailVerification is the email verification gate (ADR 0030): on in saas, not
	// required in selfhosted (ADR 0060).
	RequireEmailVerification bool
	// SignupSurvey asks a User who signed up the Sign-up survey once: on in saas, off in
	// selfhosted (ADR 0055, 0060).
	SignupSurvey bool
}

// Fixed are the bounds of the product that no variable sets (ADR 0392): Load gives every Instance the
// same ones (fixed), and a test changes them to reach a bound with a handful of rows.
type Fixed struct {
	// StaffSessionTTL is the lifetime of a Staff member session: no refresh and no "remember me".
	StaffSessionTTL time.Duration

	// ComplaintRateFloor is the fewest deliveries in a window, per Sending domain, to the mailbox
	// providers that report complaints for the Complaint rate to be defined (ADR 0185); below it the
	// rate is undefined everywhere, and the abuse detector (`staff` license) does not judge it.
	ComplaintRateFloor int

	// MailstreamAdviceFloor is the emails a Sending domain may send in 30 days before one that carries
	// both marketing and Transactional email is advised to separate them (ADR 0280).
	MailstreamAdviceFloor int

	// UnverifiedUserRetention is the age past which an Unverified User with no Membership is deleted by
	// a daily job, freeing the address (ADR 0030); 0 deletes none.
	UnverifiedUserRetention time.Duration
	// EventLiveWindow is the age past which the external API refuses a live Event as history that
	// belongs in a Backfill. A Backfill and /collect are not limited.
	EventLiveWindow time.Duration
	// TestInboxRetention is how long a Test inbox keeps a Captured message, and TestInboxMaxMessages
	// how many a Workspace's keeps, the newest ones (ADR 0058).
	TestInboxRetention   time.Duration
	TestInboxMaxMessages int
}

// fixed are the values of Fixed in every Instance.
func fixed() Fixed {
	return Fixed{
		StaffSessionTTL:         4 * time.Hour,
		ComplaintRateFloor:      1000,
		MailstreamAdviceFloor:   50_000,
		UnverifiedUserRetention: 7 * 24 * time.Hour,
		EventLiveWindow:         72 * time.Hour,
		TestInboxRetention:      7 * 24 * time.Hour,
		TestInboxMaxMessages:    200,
	}
}

// Environment is every variable the Instance reads, with its default.
type Environment struct {
	Listener
	Keyset
	Database

	// The directory an Instance of one replica keeps its own files in, such as `/var/lib/sphericon`; it
	// is made when it does not exist. With it, a start needs only `SPHERICON_DATABASE_URL` besides: the
	// directory completes the variables below where they are empty. `SPHERICON_ENCRYPTION_KEY` and
	// `SPHERICON_JWT_SECRET` are made in `keys/` by the first start on a new database and read there by
	// every later one; back them up with `sphericon keys`. On a database a server has already started
	// on, no key is made and the start is refused. `SPHERICON_BLOB_URL` is `uploads/`, and
	// `SPHERICON_DB_AUTO_MIGRATE` is `true`. Empty completes nothing, and both keys are then required.
	DataDir string `env:"SPHERICON_DATA_DIR"`
	// The public origin of the Instance, `https://` in production: sessions and mailed links are built
	// on it, and every other public origin defaults to it. An `https://` origin makes the session cookie
	// Secure, and its host is the Passkey relying party id (ADR 0052), so changing the host
	// invalidates every registered Passkey. An Instance served on an IP address cannot use Passkeys.
	// A value with a path, a query or no http(s) scheme stops the start.
	AppURL origin.Origin `env:"SPHERICON_APP_URL" envDefault:"http://localhost:3000"`
	// The public origin of a dedicated host of the external API, such as `https://api.example.com`,
	// whose proxy passes a request for `/contacts` to this Instance as `/api/contacts`. The app's
	// code samples name it. Empty names `/api` on `SPHERICON_APP_URL`, which goes on serving the API
	// either way; a value that is not an origin stops the start.
	APIURL origin.Origin `env:"SPHERICON_API_URL"`
	// The public origin of a dedicated MCP host, such as `https://mcp.example.com`: the MCP resource
	// is then served there while the OAuth issuer and consent screen stay on `SPHERICON_APP_URL`.
	// Empty serves MCP on `SPHERICON_APP_URL`; a value that is not an origin stops the start.
	MCPURL origin.Origin `env:"SPHERICON_MCP_URL"`
	// The public origin for `/collect` when a Workspace has no serving Tracking domain, such as
	// `https://t.example.com`. Route this host to the same Instance.
	// Empty uses `SPHERICON_APP_URL`; a value that is not an origin stops the start.
	TrackerURL origin.Origin `env:"SPHERICON_TRACKER_URL"`
	// The public Form origin for the browser SDK at `/t.js`, such as `https://forms.example.com`.
	// Route this host to the same Instance. Empty uses `SPHERICON_APP_URL`; a value that is not an
	// origin stops the start.
	FormURL origin.Origin `env:"SPHERICON_FORM_URL"`
	// The public origin of the links the Instance puts in messages of a Workspace with no serving
	// Tracking domain (opens, clicks, unsubscribe, confirm, short links) and of its uploaded pictures,
	// such as `https://links.example.com`. Route this host to the same Instance: it serves the links,
	// the pictures and a root page that says where to report abuse, and nothing else. Give it a domain
	// other than the app's, since one sender's links can get a whole domain blocked or suspended. Its
	// pages open on `SPHERICON_APP_URL`, which recipients must reach. A message keeps the origin it was
	// sent with, so an origin once used goes on serving. Empty uses `SPHERICON_APP_URL`; a value that
	// is not an origin stops the start.
	LinkURL origin.Origin `env:"SPHERICON_LINK_URL"`
	// The public origin of the addresses given to providers, stores and data platforms (`/hooks/` and
	// `/sources/`), such as `https://ingest.example.com`. Route this host to the same Instance: it
	// serves these paths and nothing else. An address already given to a service keeps working on
	// `SPHERICON_APP_URL`. Empty uses `SPHERICON_APP_URL`; a value that is not an origin stops the
	// start.
	IngestURL origin.Origin `env:"SPHERICON_INGEST_URL"`
	// Where the pictures Members upload to a Workspace's image library are stored, a
	// `gocloud.dev/blob` URL of one of four kinds. A directory, such as a persistent volume:
	// `file:///var/lib/sphericon/uploads?no_tmp_dir=true` (`no_tmp_dir` writes an upload's temporary
	// file beside it rather than in `/tmp`, which may be another device; `create_dir=true` creates
	// the directory); only the process that mounts it sees it, so it serves one replica only
	// (`SPHERICON_REPLICAS`). S3: `s3://bucket?region=eu-west-1`, credentials from the AWS SDK's own
	// environment (`AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`, a profile or a role); an
	// S3-compatible store such as MinIO adds its address and path-style requests,
	// `s3://bucket?endpoint=https://minio.example.com&use_path_style=true&region=us-east-1`. Google
	// Cloud Storage: `gs://bucket`, with Application Default Credentials
	// (`GOOGLE_APPLICATION_CREDENTIALS` or the workload's service account). Azure Blob Storage:
	// `azblob://container`, the account from `AZURE_STORAGE_ACCOUNT` and the credential from
	// `AZURE_STORAGE_KEY` or Azure's default credential chain. `mem://` keeps the files in the
	// process's memory, for tests. A file's key is part of its public address, and so of mail
	// already sent: when the storage moves, copy every object under its key as it is, never renamed.
	// Empty is `uploads/` in `SPHERICON_DATA_DIR`. Without that directory it turns upload off, and the
	// editor and the Brand kit say so; inserting a picture by its URL keeps working. A value that
	// cannot be opened stops the start.
	BlobURL string `env:"SPHERICON_BLOB_URL"`
	// The public origin of a domain of your own that serves the stored pictures at their keys, such
	// as `https://media.example.com`: a CDN or a public bucket domain over `SPHERICON_BLOB_URL`, whose
	// root answers `/<key>` with the stored file (a CDN whose origin is the Instance maps it to the
	// Instance's `/media/<key>`). New uploads' addresses are built on it; empty builds them on the
	// Workspace's Tracking domain while it serves, else on `SPHERICON_LINK_URL`. An address is kept as
	// it was built, so a change applies to new uploads only, and mail already sent keeps the old
	// host: pick the domain once and never change it. The Instance's `/media/<key>` keeps serving
	// every key. A value that is not an origin stops the start.
	MediaURL origin.Origin `env:"SPHERICON_MEDIA_URL"`
	// How many replicas of the Instance run, each its own process (the Helm chart sets it from
	// `replicaCount`). With more than one, the start is refused unless `SPHERICON_BLOB_URL` names
	// storage every replica shares (`s3://`, `gs://` or `azblob://`): with `file://`, `mem://` or
	// none, a picture one replica stored would be missing on the others.
	Replicas int `env:"SPHERICON_REPLICAS" envDefault:"1"`

	// The token the external API's bootstrap operation takes in `X-Bootstrap-Token` to mint an API
	// token of the oldest Workspace without a caller token. It works once: after it has minted, every
	// call is refused. Empty refuses every bootstrap.
	BootstrapToken string `env:"SPHERICON_BOOTSTRAP_TOKEN"`
	// Signs sessions and open and click tracking links. The start is refused without it, unless
	// `SPHERICON_DATA_DIR` holds one. Generate one with `openssl rand -hex 32`.
	JWTSecret string `env:"SPHERICON_JWT_SECRET,required,notEmpty"`
	// The second secret of a JWT secret rotation. It verifies sessions and tracking links signed
	// before the rotation. Empty outside a rotation.
	JWTSecretSecondary string `env:"SPHERICON_JWT_SECRET_SECONDARY"`
	// The lifetime of a site session, a Go duration such as `12h`: both the token's expiry and the
	// cookie's, with no refresh (ADR 0020).
	SessionTTL time.Duration `env:"SPHERICON_SESSION_TTL" envDefault:"24h"`

	// The address of an external account page. With `SPHERICON_ACCOUNT_LINK_SIGNING_KEY`, a
	// Organization Owner or Billing member sees a Billing page that opens it with a signed token
	// naming the user, the Organization and the role in it. The app never calls this address.
	AccountLinkURL string `env:"SPHERICON_ACCOUNT_LINK_URL"`
	// The base64 Ed25519 seed that signs the Account link token (`openssl rand -base64 32`). The
	// matching public key is published at `/.well-known/jwks.json`, so the receiver needs no secret.
	AccountLinkSigningKey string `env:"SPHERICON_ACCOUNT_LINK_SIGNING_KEY"`

	// Signs the Staff member session and login challenge (ADR 0026, ADR 0063). Empty turns the Staff
	// sign-in off; set, it must differ from `SPHERICON_JWT_SECRET`. The `staff` license feature
	// requires it. Generate one with `openssl rand -hex 32`.
	StaffJWTSecret string `env:"SPHERICON_STAFF_JWT_SECRET"`

	// How many Notifies (a Rule's or an Automation's mail to chosen Members about a Contact) a
	// Workspace may queue in an hour; one over is skipped, and Needs attention shows it while it
	// lasts. A safety valve: two Notifies at once may pass it by a few.
	NotifyCapPerHour int `env:"SPHERICON_NOTIFY_CAP_PER_HOUR" envDefault:"100"`
	// How many addresses all of an Organization's Workspaces together may invite in 24 hours: every
	// Invitation created or renewed counts, a Resend too, those of a Workspace deleted since
	// included. An invite that would pass it is refused whole and says how many remain (ADR 0317,
	// ADR 0411). Every Invitation mails a stranger from the Instance's System sender, so the limit is
	// the Instance's and an Organization cannot raise it.
	InvitationsPerOrganizationPerDay int `env:"SPHERICON_INVITATIONS_PER_ORGANIZATION_PER_DAY" envDefault:"100"`

	// The support address shown to a Workspace's Owners with a suspension (banner and notice email),
	// where they appeal, and on the root page of the `SPHERICON_LINK_URL` host, where a recipient
	// reports abuse. Empty shows none.
	SupportEmail string `env:"SPHERICON_SUPPORT_EMAIL"`
	// Applies the embedded migrations at start, convenient for a single replica. Empty is `true` with
	// `SPHERICON_DATA_DIR`, and `false` without it.
	AutoMigrate bool `env:"SPHERICON_DB_AUTO_MIGRATE"`
	// With `SPHERICON_DB_AUTO_MIGRATE` on, the longest a start waits for the migration lock and
	// the run before it fails, a Go duration; `0` is no limit. `sphericon migrate` has no limit.
	MigrateTimeout time.Duration `env:"SPHERICON_DB_MIGRATE_TIMEOUT" envDefault:"10m"`

	// The limits of an uploaded file.
	Uploads UploadLimits
	// `false` turns every rate limit off, those without a variable of their own too (failed logins,
	// Sign-ups, password recovery), for a load test or a test suite. Leave it on in production.
	RateLimitsOn bool `env:"SPHERICON_RATE_LIMITS" envDefault:"true"`
	// The rate limits of traffic (ADR 0025); `0` disables a limit.
	Traffic TrafficLimits

	// The Postgres connection pools of one replica.
	DBPool DBPool

	// Comma-separated `host:port` pairs (a name or an IP address, one port each, no wildcards) that
	// an outbound call to a third-party URL, such as a Webhook endpoint delivery, may reach although
	// the address is private or loopback, such as `n8n:5678` (ADR 0039). Redirects are still never
	// followed; a malformed value stops the start. The fetch of an OAuth client's metadata document
	// does not take it, and the serving check of a Tracking domain takes it in a development build only. Leave it
	// empty on a multi-tenant host.
	OutboundAllow webhook.Allowlist `env:"SPHERICON_OUTBOUND_ALLOW"`
	// The Instance's language, for the app's pages and its own mail: `en`, `ru` or `es`, and
	// any other value is `en`. The external API and MCP answer in English whatever it is.
	Locale string `env:"SPHERICON_APP_LOCALE" envDefault:"en"`
	// `true` (or `1`) turns off the Telemetry report and automatic Release checks. It also
	// locks the Telemetry setting in the Staff console (ADR 0032).
	// When upgrading a deployment that sets `DO_NOT_TRACK`, rename it to `SPHERICON_DO_NOT_TRACK`.
	DoNotTrack bool `env:"SPHERICON_DO_NOT_TRACK"`
	// The kind of deployment, `selfhosted` or `saas` (ADR 0060). It sets the defaults for the
	// Release check and the Telemetry report, and decides the email verification gate, the
	// Sign-up survey and whether sign-up starts open or closed, which a Staff member's switch in
	// the Staff console overrides (ADR 0237). Any other value stops the start.
	Mode Mode `env:"SPHERICON_MODE" envDefault:"selfhosted"`

	// The Sign-in providers' OAuth clients (ADR 0048).
	Signin SigninProviders

	// The Cloudflare Turnstile keys of the bot check (ADR 0237).
	Turnstile Turnstile

	// The log level: `debug`, `info`, `warn` or `error`, in any case; a value that names no level
	// stops the start.
	LogLevel slog.Level `env:"SPHERICON_LOG_LEVEL" envDefault:"info"`
	// The log format: `json`, or `text` for coloured human-readable lines; any other value stops the
	// start.
	LogFormat LogFormat `env:"SPHERICON_LOG_FORMAT" envDefault:"json"`
	// The `service.name` reported on OpenTelemetry traces and metrics. The export destinations come
	// from the declarative configuration file `OTEL_CONFIG_FILE` names.
	OtelServiceName string `env:"OTEL_SERVICE_NAME" envDefault:"sphericon"`
	// The `host:port` of the opt-in Prometheus listener (ADR 0018). Leave it empty to disable
	// the listener. Give it a port other than `PORT`.
	MetricsAddr string `env:"SPHERICON_METRICS_ADDR"`
	// The `host:port` of a DNS server that verifies Sending domains and Join domains instead of the
	// host's resolver, for a development stack that publishes its own records. Leave it empty in
	// production.
	DNSAddr string `env:"SPHERICON_DNS_ADDR"`
	// The `host:port` of the opt-in internal listener: the edge's on-demand TLS `ask` and, with the
	// `staff` license, the service endpoints of the Staff surface (ADR 0026, ADR 0038). Empty runs
	// none. Give it a port other than `PORT` and `SPHERICON_METRICS_ADDR`'s.
	InternalAddr string `env:"SPHERICON_INTERNAL_ADDR"`
	// JSON object of deployment options by Provider ID for the embedded catalog. The installed
	// adapters define the available options and validate them at startup.
	ProviderOptions string `env:"SPHERICON_PROVIDER_OPTIONS"`
	// JSON object for Provider execution. The "services" map gives each named remote its
	// "address", "caFile", "certFile" and "keyFile". The "routes" map selects a service name
	// or "embedded" per Provider ID. The optional "allowed" and "experimental" arrays list
	// Provider IDs. Omit "allowed" to allow all Providers, or use [] to allow none.
	ProviderExecution ProviderExecution `env:"SPHERICON_PROVIDER_EXECUTION"`
	// The percent of the workers that call Providers which one Provider's calls may take at once, so
	// that a service that hangs leaves room for the others: of the workers of each job queue (Broadcast
	// sends, Automation sends, other jobs, imports and reconciliations) on each replica, rounded down
	// and at least one.
	// Work over the share waits and is done later. A send whose account has no call free waits up to a
	// second in its worker, only while that account is answering. `100` lets one
	// Provider take them all, for an Instance that has only one. A call a person waits for, such as a
	// connection check, takes none of this share, and one account still makes two calls at once. A
	// value outside 1 to 100 stops the start.
	ProviderWorkerSharePercent int `env:"SPHERICON_PROVIDER_WORKER_SHARE_PERCENT" envDefault:"50"`

	// JSON object of OAuth applications by Provider ID. Each entry has "clientId" and
	// "clientSecret". Register <SPHERICON_APP_URL>/oauth/provider as the redirect URL.
	ProviderOAuthApps ProviderOAuthApps `env:"SPHERICON_PROVIDER_OAUTH_APPS"`

	// Path to a writable, persistent catalog cache. Required with SPHERICON_PROVIDER_EXECUTION
	// when configuring remote services. Give each app replica its own file.
	ProviderCatalogCache string `env:"SPHERICON_PROVIDER_CATALOG_CACHE"`

	// The edge host a Workspace's Tracking domain (e.g. `t.example.com`) is a CNAME to, such as
	// `edge.example.com`, in lowercase and without a trailing dot (ADR 0038, ADR 0071). Empty turns
	// Tracking domains off: the section is hidden on Settings, Domains and no host is set or
	// checked.
	TrackingCNAMETarget string `env:"SPHERICON_TRACKING_CNAME_TARGET"`
	// The request header the edge sets to the customer's host, such as `X-Forwarded-Host` (ADR
	// 0038), believed only from a peer inside `SPHERICON_TRACKING_EDGE_CIDRS`. Empty uses the
	// connection's `Host`. Have the proxy of the Instance's own host drop this header.
	TrackingHostHeader string `env:"SPHERICON_TRACKING_HOST_HEADER"`
	// Comma-separated CIDRs the edge connects from: the only peers whose
	// `SPHERICON_TRACKING_HOST_HEADER` is believed. A proxy on another machine must be listed.
	TrackingEdgeCIDRs []netip.Prefix `env:"SPHERICON_TRACKING_EDGE_CIDRS" envSeparator:"," envDefault:"127.0.0.0/8,::1/128"`
	// Comma-separated CIDRs of the reverse proxies in front of the Instance (ADR 0175): a request's
	// `X-Forwarded-For` is read only when it comes from one of them, and its rightmost address
	// outside them is the client's, the one the rate limits key on and consent records keep. The
	// default trusts loopback and the private networks, where a proxy on the same host, in a
	// container network or in a cluster connects from; list a proxy on a public address. Empty trusts
	// none: the connection's own address is the client's.
	TrustedProxyCIDRs []netip.Prefix `env:"SPHERICON_TRUSTED_PROXY_CIDRS" envSeparator:"," envDefault:"127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7"`

	// The SMTP server of the Instance's own mail (verification, password reset, invitations), such as
	// `smtp://user:password@smtp.example.com:587`. Its scheme is the ID of a catalog
	// Provider, and the port is required: usually 587, and 465 for TLS from the start. Leave the user and password out for a server that needs no login, and
	// percent-encode a character with a meaning in a URL, such as `%2F` for `/`. A server on a private
	// or loopback address also needs `SPHERICON_PROVIDER_OPTIONS='{"smtp":{"allowPrivateHosts":true}}'`.
	// To send through a Provider's API instead, leave this empty and set
	// `SPHERICON_SYSTEM_EMAIL_PROVIDER`; both set stop the start. Both empty disable system mail.
	SystemEmailURL AccountURL `env:"SPHERICON_SYSTEM_EMAIL_URL"`
	// SenderId for the signed Feedback-ID header. Use 5 to 15 letters, digits, underscores or hyphens.
	// Invalid values omit the header. A Provider that builds its own header chooses its own SenderId.
	FeedbackSenderID string `env:"SPHERICON_FEEDBACK_SENDER_ID" envDefault:"sphericon"`
	// Catalog Provider ID for the Instance's own mail when it goes through a Provider other than an
	// SMTP server, such as `ses`, with its account in `SPHERICON_SYSTEM_EMAIL_CREDENTIALS`.
	SystemEmailProvider providers.ID `env:"SPHERICON_SYSTEM_EMAIL_PROVIDER"`
	// Executor for system mail. Empty or "embedded" uses the app's own catalog. A service name from
	// SPHERICON_PROVIDER_EXECUTION requires that service to be available for system mail.
	SystemEmailExecutor string `env:"SPHERICON_SYSTEM_EMAIL_EXECUTOR"`
	// JSON object of string values for the Provider's account schema. Supply operator credentials.
	SystemEmailCredentials string `env:"SPHERICON_SYSTEM_EMAIL_CREDENTIALS"`
	// JSON object of additional string values for the Provider's email sending schema.
	SystemEmailSettings string `env:"SPHERICON_SYSTEM_EMAIL_SETTINGS"`
	// The bare From address of the Instance's own mail, such as `noreply@example.com`.
	SystemEmailFrom string `env:"SPHERICON_SYSTEM_EMAIL_FROM" envDefault:"noreply@sphericon.localhost"`
	// The display name of the From of the Instance's own mail; empty uses "sphericon".
	SystemEmailFromName string `env:"SPHERICON_SYSTEM_EMAIL_FROM_NAME"`
	// The System sender's own `Reply-To`: one bare address, such as `replies@example.com`, set on the
	// Instance's own mail (verification, reset, invitations, notices). Empty sets no header. Not an
	// Integration setting and never taken from a Workspace's Sending domain.
	SystemEmailReplyTo string `env:"SPHERICON_SYSTEM_EMAIL_REPLY_TO"`
}

// RemoteExecutor is one named remote of SPHERICON_PROVIDER_EXECUTION: the app's private, mutually
// authenticated gRPC connection to an integrations daemon.
type RemoteExecutor struct {
	// Private gRPC endpoint as `host:port`, such as `executor.example.com:8443`. The server
	// certificate must match the host.
	Address string `json:"address"`
	// Path to the PEM trust bundle for the executor's server certificate.
	CAFile string `json:"caFile"`
	// Path to the app's PEM client certificate chain.
	CertFile string `json:"certFile"`
	// Path to the PEM private key for the app's client certificate.
	KeyFile string `json:"keyFile"`
}

// Listener is the public listener's variables, which the container health check reads on its own
// (PublicListener).
type Listener struct {
	// The port the public HTTP server listens on.
	Port string `env:"PORT" envDefault:"3000"`
	// The address the public HTTP server listens on, such as `127.0.0.1` behind a reverse proxy on the
	// same host, so that nothing reaches the server past the proxy. Empty listens on every interface,
	// which a container needs.
	BindAddress string `env:"SPHERICON_BIND_ADDRESS"`
}

// Addr is the `host:port` the public server listens on.
func (l Listener) Addr() string { return net.JoinHostPort(l.BindAddress, l.Port) }

// LocalAddr is the `host:port` a process on the same host reaches the public server at: the loopback
// address when it listens on every interface.
func (l Listener) LocalAddr() string {
	host := l.BindAddress
	if ip := net.ParseIP(host); host == "" || ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, l.Port)
}

// Keyset is the encryption key's variable, which the key commands read on its own (EncryptionKey):
// they need no database.
type Keyset struct {
	// The base64 Tink keyset that encrypts stored credentials and seals unsubscribe and confirmation
	// links. The start is refused without it, unless `SPHERICON_DATA_DIR` holds one, and with a key
	// other than the one the database was first started with. Generate it with `sphericon genkey`, back it up, and change it only with
	// `sphericon encryption-key rotate`.
	EncryptionKey string `env:"SPHERICON_ENCRYPTION_KEY,required,notEmpty"`
}

// Database is the address of the database, which `sphericon migrate` and the making of the keys read
// on its own (DatabaseURL): both run before there is a key.
type Database struct {
	// The PostgreSQL connection string, such as `postgres://user:pass@host:5432/db?sslmode=require`;
	// `sslmode=verify-full` with `sslrootcert` also verifies the server's certificate. The job queue
	// LISTENs for new jobs on a session of its own: behind PgBouncer, it must reach Postgres directly
	// or a pool in session mode, never transaction mode.
	DatabaseURL string `env:"SPHERICON_DATABASE_URL,required,notEmpty"`
}

// UploadLimits bound the files uploaded to the Instance.
type UploadLimits struct {
	// The largest CSV file of Contacts or of ad spend a Member uploads to import, in bytes (50 MiB by
	// default); a larger one is answered `413` with the limit. Raise it for a large migration.
	CSVImport int64 `env:"SPHERICON_CSV_IMPORT_MAX_BYTES" envDefault:"52428800"`
	// The largest picture uploaded to a Workspace's image library, by a Member or through the API, in
	// bytes (5 MiB by default); a larger one is refused before it is stored, answered `413` with the limit.
	Image int64 `env:"SPHERICON_IMAGE_MAX_BYTES" envDefault:"5242880"`
}

// BodyLimits are the largest request bodies the server accepts, in bytes.
type BodyLimits struct {
	// Default is the largest request body, in bytes, accepted on every surface but /collect; a larger
	// one is answered 413.
	Default int64
	// Email is the largest POST /api/emails, in bytes: 2 MiB of files (ADR 0397) as base64, and the
	// variables. A larger one is answered 413.
	Email int64
	// Collect is the largest /collect batch (POST /collect/events), in bytes; a larger one is answered 413.
	Collect int64
	// CollectEvent is the largest single /collect event, in bytes: an identify body, or each event of a
	// batch. A larger identify is answered 413; a larger event is refused alone, in its result of the batch.
	CollectEvent int64
	// CSVImport and Image are the UploadLimits, described there.
	CSVImport, Image int64
}

// bodyLimits are the limits of an Instance with this environment.
func (e *Environment) bodyLimits() BodyLimits {
	return BodyLimits{
		Default:      1 << 20,
		Email:        4 << 20,
		Collect:      512_000,
		CollectEvent: 32 << 10,
		CSVImport:    e.Uploads.CSVImport,
		Image:        e.Uploads.Image,
	}
}

// TrafficLimits are the request budgets an Instance may outgrow, the rate limits that have a variable.
type TrafficLimits struct {
	// Requests per second per Workspace on `/api` and `/mcp` (one shared budget); over it `429`
	// with `Retry-After`.
	APIBurst int `env:"SPHERICON_RATE_LIMIT_API_BURST_PER_SECOND" envDefault:"20"`
	// Requests per minute per Workspace on `/api` and `/mcp`, stacked on the burst limit.
	APIPerMinute int `env:"SPHERICON_RATE_LIMIT_API_PER_MINUTE" envDefault:"600"`
	// Opens and clicks recorded per minute per client IP. It never refuses a recipient: over it the
	// redirect or pixel is still served and the event is not recorded.
	Tracking int `env:"SPHERICON_RATE_LIMIT_TRACKING_PER_MINUTE" envDefault:"600"`
	// Requests per minute per Workspace on `/collect`, a budget of its own apart from `/api` and
	// `/mcp`.
	Collect int `env:"SPHERICON_RATE_LIMIT_COLLECT_PER_MINUTE" envDefault:"6000"`
	// Requests per minute per client IP on `/collect`.
	CollectIP int `env:"SPHERICON_RATE_LIMIT_COLLECT_IP_PER_MINUTE" envDefault:"300"`
	// Requests per minute per Workspace on the Event sources (`/sources/`), a budget of its own
	// apart from `/api`, `/mcp` and `/collect`.
	EventSource int `env:"SPHERICON_RATE_LIMIT_EVENT_SOURCE_PER_MINUTE" envDefault:"600"`
	// Batches of history (`backfill: true` on `POST /events` and `POST /contacts/batch`) of a
	// Workspace that run at once; one more is answered `429` with `Retry-After`. Each process counts
	// its own.
	Backfills int `env:"SPHERICON_RATE_LIMIT_BACKFILL_BATCHES" envDefault:"1"`
}

// RateLimits are the per-policy request budgets (ADR 0025); 0 disables one. Load takes those of
// TrafficLimits from the environment; those that guard credentials and mail to strangers have no
// variable (ADR 0392). They are core, never gated by the EE licence.
type RateLimits struct {
	// The budgets of TrafficLimits, each described there.
	APIBurst, APIPerMinute, Tracking, Collect, CollectIP, EventSource, Backfills int

	// Human is requests per minute per client IP and endpoint on the public human-facing endpoints
	// (password reset, Invitation lookup and accept, consent confirm); over it 429 with Retry-After.
	Human int
	// FailedAuth is failed credential checks (bearer token, collect key) per minute per client IP;
	// successful ones are not counted.
	FailedAuth int
	// LoginFailures is failed logins one account may have within 15 minutes before login answers 429
	// with an exponentially growing delay, even for a correct password (no lockout).
	LoginFailures int
	// LoginIP is login requests per minute per client IP.
	LoginIP int
	// ServicePerMinute is requests per minute per Service credential on the internal listener's
	// service endpoints.
	ServicePerMinute int
	// ForgotAddress is the hourly budget of an address: verification, password recovery and email
	// change each have a separate one of this size. An exhausted Sign-up and verification resend budget
	// answers 429 with the next available time (ADR 0223). Password recovery and email change keep the
	// silent 202 (ADR 0031).
	ForgotAddress int
	// ForgotIP is forgot-password requests per client IP per hour; over it 429.
	ForgotIP int
	// SignupIP is Sign-up requests per client IP per hour; over it 429 with Retry-After (ADR 0237).
	SignupIP int
}

// rateLimits are the limits of an Instance with this environment: none when they are turned off.
func (e *Environment) rateLimits() RateLimits {
	if !e.RateLimitsOn {
		return RateLimits{}
	}
	return RateLimits{
		APIBurst:     e.Traffic.APIBurst,
		APIPerMinute: e.Traffic.APIPerMinute,
		Tracking:     e.Traffic.Tracking,
		Collect:      e.Traffic.Collect,
		CollectIP:    e.Traffic.CollectIP,
		EventSource:  e.Traffic.EventSource,
		Backfills:    e.Traffic.Backfills,

		Human:            60,
		FailedAuth:       30,
		LoginFailures:    5,
		LoginIP:          20,
		ServicePerMinute: 600,
		ForgotAddress:    3,
		ForgotIP:         10,
		SignupIP:         5,
	}
}

// DBPool bounds the Postgres connections one replica may open: the
// database/sql pool (ent, pubsub) and the pgx pool river runs on. Defaults
// assume at most two replicas against max_connections=100:
// (15+25+1 for LISTEN) x 2 x 1.15 = 95 <= 97.
type DBPool struct {
	// The most open connections of one replica's `database/sql` pool (ent, the event bus, job
	// workers); one idle for a minute is closed. The defaults fit two replicas under Postgres'
	// `max_connections=100`. Keep it at 14 or more: eight Automation sends and five HTTP calls can
	// each hold one at once, and a send needs a second to finish.
	MaxOpenConns int `env:"SPHERICON_DB_MAX_OPEN_CONNS" envDefault:"15"`
	// The longest a pooled connection lives, a Go duration.
	ConnMaxLifetime time.Duration `env:"SPHERICON_DB_CONN_MAX_LIFETIME" envDefault:"30m"`
	// The most connections of the job queue's own pool (fetch, completion, leader election), plus
	// one LISTEN connection outside it. Job workers use the `database/sql` pool, so it need not
	// match their number.
	QueueMaxConns int `env:"SPHERICON_DB_QUEUE_MAX_CONNS" envDefault:"25"`
}

// TelemetryReceiverURL is where the daily Telemetry report goes, fixed in the binary with no
// environment variable (ADR 0032).
const TelemetryReceiverURL = "https://telemetry.getsphericon.com"

// Load reads the configuration from the process environment, with the keys in the files of
// SPHERICON_DATA_DIR that stand in for theirs (keys.go). envName is the environment the
// process runs as (SPHERICON_ENV, read by the caller); it only sets IsDev.
func Load(envName string) (*Config, error) {
	parsed, err := parse[Environment]()
	if err != nil {
		return nil, err
	}
	cfg := &Config{
		Environment: parsed,
		Fixed:       fixed(),
		BodyLimits:  parsed.bodyLimits(),
		RateLimits:  parsed.rateLimits(),
		IsDev:       envName == EnvDevelopment || envName == EnvTest,
	}
	if err := cfg.Turnstile.validate(); err != nil {
		return nil, err
	}
	if share := cfg.ProviderWorkerSharePercent; share < 1 || share > 100 {
		return nil, fmt.Errorf("SPHERICON_PROVIDER_WORKER_SHARE_PERCENT must be from 1 to 100, not %d", share)
	}
	if err := cfg.useSystemEmailURL(); err != nil {
		return nil, err
	}
	cfg.ApplyMode(cfg.Mode)
	return cfg, nil
}

// PublicListener is the public listener as the process sees it, without loading the rest of the
// config: the container health check needs no database and no secrets.
func PublicListener() (Listener, error) {
	l, err := env.ParseAs[Listener]()
	if err != nil {
		return Listener{}, fmt.Errorf("read the environment: %w", err)
	}
	return l, nil
}

// DatabaseURL is SPHERICON_DATABASE_URL as the process sees it, without loading the rest of the
// config, which needs the keys.
func DatabaseURL() (string, error) {
	d, err := env.ParseAs[Database]()
	if err != nil {
		return "", fmt.Errorf("read the environment: %w", err)
	}
	return d.DatabaseURL, nil
}

// EncryptionKey is the Encryption key as the process has it, without loading the rest of the
// config: the key commands need no database.
func EncryptionKey() (string, error) {
	k, err := parse[Keyset]()
	return k.EncryptionKey, err
}

// Variables are the names of every environment variable Load reads.
func Variables() []string {
	params, err := env.GetFieldParams(&Environment{})
	if err != nil {
		// The struct's tags are fixed at compile time; a malformed one fails every Load too.
		panic("config: read the env tags: " + err.Error())
	}
	names := make([]string, 0, len(params))
	for _, p := range params {
		names = append(names, p.Key)
	}
	return names
}

// JWTVerifySecrets are the secrets a session or a mailed link is also accepted under besides
// JWTSecret: the secondary key of a rotation, none outside one.
func (c *Config) JWTVerifySecrets() []string {
	if c.JWTSecretSecondary == "" {
		return nil
	}
	return []string{c.JWTSecretSecondary}
}

// SecureCookies reports whether the session cookie is Secure: the public origin is https.
func (c *Config) SecureCookies() bool { return c.AppURL.Secure() }

// SystemMailConfigured reports whether the operator selected a System sender (ADR 0041).
func (c *Config) SystemMailConfigured() bool { return c.SystemEmailProvider != "" }

// APIBaseURL is the public address of the external API: SPHERICON_API_URL when the API has a host
// of its own, whose paths start at the API's root, otherwise /api on AppURL.
func (c *Config) APIBaseURL() string {
	if c.APIURL != "" {
		return c.APIURL.String()
	}
	return c.AppURL.String() + paths.API
}

// MCPOrigin is the public origin the MCP resource is served from: SPHERICON_MCP_URL when the
// deployment gives MCP its own host, otherwise AppURL.
func (c *Config) MCPOrigin() origin.Origin { return cmp.Or(c.MCPURL, c.AppURL) }

// TrackerOrigin is the public origin of the tracker: SPHERICON_TRACKER_URL when the deployment serves
// /collect on a host of its own, otherwise AppURL.
func (c *Config) TrackerOrigin() origin.Origin { return cmp.Or(c.TrackerURL, c.AppURL) }

// FormOrigin is the public origin of the browser SDK.
func (c *Config) FormOrigin() origin.Origin { return cmp.Or(c.FormURL, c.AppURL) }

// LinkOrigin is the public origin of recipient links and uploaded pictures: SPHERICON_LINK_URL when
// the deployment gives them a host of their own, otherwise AppURL.
func (c *Config) LinkOrigin() origin.Origin { return cmp.Or(c.LinkURL, c.AppURL) }

// IngestOrigin is the public origin of the addresses given to providers: SPHERICON_INGEST_URL when the
// deployment gives them a host of their own, otherwise AppURL.
func (c *Config) IngestOrigin() origin.Origin { return cmp.Or(c.IngestURL, c.AppURL) }

// OwnHosts are the Instance's own hosts, each named once: the host of every public origin, never a
// Tracking domain (ADR 0071).
func (c *Config) OwnHosts() []string {
	origins := []origin.Origin{c.AppURL, c.APIURL, c.MCPURL, c.TrackerURL, c.FormURL, c.LinkURL, c.IngestURL, c.MediaURL}
	hosts := lo.Map(origins, func(o origin.Origin, _ int) string { return o.Host() })
	// An unset origin has no host.
	return lo.Uniq(lo.Compact(hosts))
}

// UseListener points the public URL and the listener's port at a listener the caller opened, so
// links built from AppURL reach that listener. The scheme stays the configured one: a caller that
// serves TLS on the listener configures an https URL.
func (c *Config) UseListener(addr net.Addr) {
	scheme := "http://"
	if c.AppURL.Secure() {
		scheme = "https://"
	}
	c.AppURL = origin.Origin(scheme + addr.String())
	if _, port, err := net.SplitHostPort(addr.String()); err == nil {
		c.Port = port
	}
}

// EnvVar is the variable that names the environment a process runs as; unset is EnvProduction.
const EnvVar = "SPHERICON_ENV"

// Env is the environment this process runs as: the value of EnvVar, EnvProduction when it is unset.
func Env() string { return cmp.Or(os.Getenv(EnvVar), EnvProduction) }

// The environments a process runs as.
const (
	// EnvProduction is a deployed Instance, the environment when EnvVar is unset.
	EnvProduction = "production"
	// EnvDevelopment is a developer's checkout.
	EnvDevelopment = "development"
	// EnvTest is the Go tests'.
	EnvTest = "test"
)

// secretVariable matches the names of the variables that hold a secret, whose values `sphericon
// doctor` redacts. A new secret variable is named to match it.
var secretVariable = regexp.MustCompile(`SECRET|TOKEN|_PASS$|_KEY$|_KEY_ID$|^SPHERICON_(DATABASE_URL|SYSTEM_EMAIL_CREDENTIALS|SYSTEM_EMAIL_SETTINGS|SYSTEM_EMAIL_URL|PROVIDER_OAUTH_APPS)$`)

// SecretValues lists every secret value of the process environment, the variables an Edition reads
// included (edition), and of the key files, including OAuth client secrets and the password inside
// SPHERICON_DATABASE_URL, raw and as the URL spells it. `sphericon doctor` redacts them from
// everything it prints.
func SecretValues(edition ...string) []string {
	vars, err := environment()
	if err != nil {
		// A key file that cannot be read gave the process no value, so there is nothing of it to hide.
		vars = env.ToMap(os.Environ())
	}
	var values []string
	for _, name := range append(Variables(), edition...) {
		if secretVariable.MatchString(name) {
			v := vars[name]
			values = append(append(values, v), secretsWithin(name, v)...)
		}
	}
	return slices.DeleteFunc(values, func(v string) bool { return v == "" })
}

// secretsWithin are the secrets the value of the variable name holds besides being one itself: the
// fields of a JSON object, or the password of a URL.
func secretsWithin(name, value string) []string {
	switch name {
	case "SPHERICON_PROVIDER_OAUTH_APPS":
		var apps ProviderOAuthApps
		if err := apps.UnmarshalText([]byte(value)); err != nil {
			return nil
		}
		return lo.MapToSlice(apps, func(_ providers.ID, app ProviderOAuthApp) string { return app.ClientSecret })
	case "SPHERICON_SYSTEM_EMAIL_CREDENTIALS", "SPHERICON_SYSTEM_EMAIL_SETTINGS":
		var fields map[string]string
		if err := json.Unmarshal([]byte(value), &fields); err != nil {
			return nil
		}
		return lo.Values(fields)
	}
	u, err := url.Parse(value)
	if err != nil {
		return nil
	}
	password, ok := u.User.Password()
	if !ok {
		return nil
	}
	return []string{password, url.QueryEscape(password), url.PathEscape(password)}
}
