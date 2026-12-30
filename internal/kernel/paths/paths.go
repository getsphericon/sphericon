// Package paths names the URL prefixes more than one package must agree on: the
// composition root mounts a surface under its prefix, the surface's own server strips
// it, and the cookie and rate-limit rules of that surface key on it.
package paths

import "github.com/getsphericon/sphericon/internal/kernel/applink"

// Site is the prefix of the app's API, /ui.
const Site = "/ui"

// API is the prefix of the external API, /api. The path names no version: a request names it in
// the Sphericon-Version header and a credential pins it (ADR 0222).
const API = "/api"

// Collect is the prefix of the tracker's ingest API, /collect.
const Collect = "/collect"

// Forms is the prefix of the On-site forms API and of the scripts that show the forms, /forms.
const Forms = "/forms"

// Staff member is the prefix of the platform Staff member API (ADR 0026).
const Staff = "/ui-staff"

// The operational endpoints, never authenticated nor limited: the liveness and readiness probes
// and the metrics.
const (
	Healthz = "/healthz"
	Readyz  = "/readyz"
	Metrics = "/metrics"
)

// StaffJobs is where the job queue's UI (River UI) is served to a signed-in Staff member: under
// Staff, so the Staff member cookie reaches it.
const StaffJobs = Staff + "/jobs"

// StaffJobsRoot is the entry URL of the mounted job queue UI.
const StaffJobsRoot = StaffJobs + "/"

// Service is the prefix of the service endpoints of the Staff surface, served only
// by the internal listener (ADR 0026).
const Service = "/service"

// TLSAsk is the path of the edge's on-demand TLS question (ADR 0038), served only by the
// internal listener.
const TLSAsk = "/tls/ask"

// The link surface: the signed links a message carries, each its prefix and then its token. The
// message tokens build them, the links' handler routes them, the tracking host serves only them
// and the access log keeps their token out.
const (
	// Links is the prefix of the email links, mounted as one handler.
	Links = "/e/"
	// LinkOpen is the open pixel of an email.
	LinkOpen = Links + "o/"
	// LinkClick is a tracked link of an email.
	LinkClick = Links + "c/"
	// LinkUnsubscribe is the unsubscribe link of an email (and its one-click POST).
	LinkUnsubscribe = Links + "u/"
	// LinkConfirm is the confirmation link of a double opt-in.
	LinkConfirm = Links + "confirm/"
	// ShortLink is the short tracked link of a Telegram message or a text (ADR 0083).
	ShortLink = "/c/"
)

// LinkPrefixes is every prefix of the link surface.
var LinkPrefixes = []string{LinkOpen, LinkClick, LinkUnsubscribe, LinkConfirm, ShortLink}

// The endpoints of the link surface, each its prefix and then its token: the message tokens build
// their links, and the links' handler registers them.
var (
	OpenEndpoint        = applink.NewEndpoint(LinkOpen + "{token}")
	ClickEndpoint       = applink.NewEndpoint(LinkClick + "{token}")
	UnsubscribeEndpoint = applink.NewEndpoint(LinkUnsubscribe + "{token}")
	ConfirmEndpoint     = applink.NewEndpoint(LinkConfirm + "{token}")
	ShortLinkEndpoint   = applink.NewEndpoint(ShortLink + "{token}")
)

// Hooks is the prefix of an Integration's inbound hook, followed by its ingest key (ADR 0254).
const Hooks = "/hooks/"

// HookEndpoint is an Integration's inbound hook: the Integrations build its URL, and the hooks'
// handler registers it.
var HookEndpoint = applink.NewEndpoint(Hooks + "{key}")

// ConnectionHookEndpoint is the address of one Connection, or of one of its topic subscriptions: the key names it.
var ConnectionHookEndpoint = applink.NewEndpoint(Hooks + "connections/{key}")

// Sources is the prefix of the Event sources' intake, each platform at its own path: Sources plus the platform's name (ADR 0236).
const Sources = "/sources/"

// Event source endpoints share their patterns between routing and setup.
var (
	EventSourceDelivery     = applink.NewEndpoint(Sources + "{platform}")
	EventSourceTestAuth     = applink.NewEndpoint(Sources + "{platform}/test-auth")
	EventSourceTestDelivery = applink.NewEndpoint(Sources + "{platform}/test")
)

// OAuth is the prefix of the authorization server's endpoints, for MCP connectors (ADR 0016).
const OAuth = "/oauth/"

// WellKnown is the prefix of the documents a client discovers by a fixed address (RFC 8615).
const WellKnown = "/.well-known/"

// MCP is where the MCP resource is served, and the path of its canonical URI (RFC 8707).
const MCP = "/mcp"

// Media is the prefix of the image route: the pictures of a Workspace's image library (ADR 0078),
// each served at its object key, public and without a session. An Image's address is built on it.
const Media = "/media/"

// MediaEndpoint is an Image's public address on the Instance: the images module builds the address
// at upload, and the image route's handler registers it.
var MediaEndpoint = applink.NewEndpoint(Media + "{key}")
