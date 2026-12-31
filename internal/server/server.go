// Package server composes the HTTP handler: the ogen servers of every surface, the public endpoints
// (tracking links, hooks, health), the SPA and the middleware around them.
package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/oklog/ulid/v2"
	"github.com/rs/cors"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	apicollect "github.com/getsphericon/sphericon/internal/api/collect"
	"github.com/getsphericon/sphericon/internal/api/collect/collecterror"
	apiexternal "github.com/getsphericon/sphericon/internal/api/external"
	apiforms "github.com/getsphericon/sphericon/internal/api/forms"
	"github.com/getsphericon/sphericon/internal/api/intakerecord"
	"github.com/getsphericon/sphericon/internal/api/oauth"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	apisite "github.com/getsphericon/sphericon/internal/api/site"
	"github.com/getsphericon/sphericon/internal/api/site/siteerror"
	apistaff "github.com/getsphericon/sphericon/internal/api/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/accountlink"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/server/spa"
)

// Surfaces are the handlers the container builds for NewPublicRoutes to mount beside the site
// and collect servers.
type Surfaces struct {
	// Workspaces resolves the collect key of the Collect API and the On-site form endpoints.
	Workspaces *workspaces.Module
	// Links serves the tracked links (`/e/`, `/c/`, internal/api/tracking).
	Links http.Handler
	// Hooks serves the Ingest hook (`/hooks/`, internal/api/hooks).
	Hooks http.Handler
	// Sources serves the Event sources' intake (`/sources/`, internal/api/sources).
	Sources http.Handler
	// Media serves the pictures of the Workspaces' image libraries (`/media/`, internal/api/media).
	Media http.Handler
	// External is the external API (`/api`, NewExternalAPI).
	External *ExternalAPI
	// MCP is the MCP surface (`/mcp`).
	MCP http.Handler
	// Staff is the Staff member API (`/ui-staff`, NewStaffAPI); nil without the Staff sign-in.
	Staff http.Handler
	// Frontend is the built SPA an Edition serves in place of the embedded one; nil leaves that.
	Frontend fs.FS
}

// PublicRoutes holds the public listener's mounted routes and the request policies that
// depend on them: upload limits, timeout deadlines, and tracked links on alternate hosts.
type PublicRoutes struct {
	mux   *http.ServeMux
	files Uploads
	// unrouted counts the intake calls refused before the router.
	unrouted intakerecord.Unrouted
	now      func() time.Time
	links    http.Handler
}

// NewPublicRoutes mounts the public API surfaces, OAuth endpoints, probes and SPA.
func NewPublicRoutes(cfg *config.Config, db *sql.DB, site *apisite.Deps, collect *apicollect.Handlers, surfaces Surfaces, oauthServer *oauth.Server) (*PublicRoutes, error) {
	mux := http.NewServeMux()

	// Login and logout are /ui operations (ADR 0020), and the login operation is
	// the one route that mints a session, through site.Sessions. The library's
	// /auth/ and /avatar/ routes are gone and must not fall through to the SPA shell.
	mux.Handle("/auth/", http.NotFoundHandler())
	mux.Handle("/avatar/", http.NotFoundHandler())

	// Site API — /ui (JWT cookie via generated SecurityHandler; sign up, login
	// and logout are public per the spec).
	// Access (ADR 0061) resolves the Workspace of every operation that names one and checks the
	// Permissions the contract declares for it before the handler runs.
	siteHandlers := apisite.NewHandlers(site)
	siteSrv, err := siteapi.NewServer(
		siteHandlers,
		apisite.Security{Sessions: apiauth.NewSiteSecurityHandler(cfg.JWTSecret, site.Users, site.Clock, cfg.JWTVerifySecrets()...)},
		siteapi.WithPathPrefix(paths.Site),
		siteapi.WithMiddleware(siteHandlers.Access),
		siteapi.WithErrorHandler(siteerror.ErrorHandler),
		siteapi.WithNotFound(func(w http.ResponseWriter, r *http.Request) {
			siteerror.Write(r.Context(), w, response.Body(http.StatusNotFound, ""))
		}),
		siteapi.WithMethodNotAllowed(func(w http.ResponseWriter, r *http.Request, allowed string) {
			w.Header().Set("Allow", allowed)
			siteerror.Write(r.Context(), w, response.Body(http.StatusMethodNotAllowed, ""))
		}),
	)
	if err != nil {
		return nil, err
	}
	mux.Handle(paths.Site+"/", response.Middleware[siteapi.Handler](apisite.Responses(httptelemetry.APIRoute(paths.Site, siteSrv))))

	// The Account link's public key set: published only when the link is configured.
	if site.AccountLink != nil {
		mux.Handle("GET "+accountlink.JWKSPath, jwksHandler(site.AccountLink.JWKS()))
	}

	// Staff member API — /ui-staff (ADR 0026, ADR 0063): the platform staff surface, its own
	// cookie and secret, on every Instance. Without the Staff member secret there is no
	// handler and the whole prefix answers 404, so it never falls through to the SPA shell
	// below.
	staff := surfaces.Staff
	if staff == nil {
		staff = http.NotFoundHandler()
	}
	mux.Handle(paths.Staff+"/", staff)

	// The service endpoints of the Staff surface are served only by the internal
	// listener (ADR 0026). The public port has no route for them: the prefix is a 404
	// here, so it never falls through to the SPA shell below either.
	mux.Handle(paths.Service+"/", http.NotFoundHandler())

	// External API — /api (Bearer token auth via ogen SecurityHandler); built by
	// NewExternalAPI so the MCP surface dispatches through the same server. A path it does not
	// route is a 404 of its own, never the SPA shell below (ADR 0222).
	mux.Handle(paths.API+"/", surfaces.External)

	// MCP — /mcp (ADR 0016): tools projected from the external contract and
	// dispatched in-process through the handler above with the caller's own token.
	mux.Handle(paths.MCP, httptelemetry.EntryRoute(surfaces.MCP))

	// OAuth 2.1 for MCP connectors (ADR 0016): discovery, dynamic client
	// registration, authorize (hands off to the SPA consent screen) and token.
	oauthServer.Mount(mux)

	// Collect API — /collect (x-collect-key via generated SecurityHandler).
	record := intakerecord.New(site.Clock)
	collectKeys := apiauth.NewCollectSecurityHandler(surfaces.Workspaces)
	colSrv, err := collectapi.NewServer(
		collectErrors{Handler: collect, record: record},
		apicollect.Security{Keys: collectKeys},
		collectapi.WithPathPrefix(paths.Collect),
		collectapi.WithMiddleware(record.Observe),
		collectapi.WithErrorHandler(collecterror.ErrorHandler),
	)
	if err != nil {
		return nil, err
	}
	mux.Handle(paths.Collect+"/", response.Middleware[collectapi.Handler](httptelemetry.APIRoute(paths.Collect, colSrv)))

	// Liveness/readiness probes (no auth) for orchestrators and load balancers.
	mux.Handle(paths.Healthz, healthzHandler())
	mux.Handle(paths.Readyz, readyzHandler(db))

	// Public browser SDK (no auth) on the Form host — embedded IIFE bundle.
	mux.Handle(trackerScriptPath, browserScriptHandler(trackerScript))
	mux.Handle("GET "+paths.Forms+"/display.js", browserScriptHandler(formDisplayScript))
	mux.Handle("GET "+paths.Forms+"/solver.js", browserScriptHandler(formSolverScript))
	formAPI, err := apiforms.New(collectKeys, site.OnsiteForms, site.FormSubmissions)
	if err != nil {
		return nil, err
	}
	mux.Handle(paths.Forms+"/", formAPI)

	// Public engagement endpoints (open pixel, click redirect, unsubscribe, a short tracked link).
	mux.Handle(paths.Links, surfaces.Links)
	mux.Handle(paths.ShortLink, surfaces.Links)

	// Inbound provider callbacks (ADR 0254): /hooks/{key} names one
	// Integration, whose Inbound adapter verifies the request.
	mux.Handle(paths.Hooks, surfaces.Hooks)

	// The Event sources' intake (ADR 0236): POST /sources/{platform}, the Key of one Event source as
	// a bearer. The tracking host gate serves none of it: it is the API host's door.
	mux.Handle(paths.Sources, surfaces.Sources)

	// The image route (ADR 0078): GET /media/{key}, the pictures Members uploaded, public as a mail
	// client loads them.
	mux.Handle(paths.Media, surfaces.Media)

	// Catch-all: the SPA, an Edition's or the embedded one (release builds with -tags embed_spa). Most
	// specific pattern wins, so this never shadows the API prefixes above.
	mux.Handle("/", spaHandler(surfaces.Frontend, spa.Settings{Locale: cfg.Locale, RequireEmailVerification: cfg.RequireEmailVerification, SentryDSN: cfg.SentryDSN}))

	return &PublicRoutes{mux: mux, files: NewUploads(siteSrv, surfaces.External.routes, cfg.BodyLimits),
		unrouted: intakerecord.NewUnrouted(colSrv, surfaces.External.routes), now: site.Clock, links: surfaces.Links}, nil
}

// New wraps the public routes with the public listener's middleware. Schema answers the
// development schema guard. The limiter shares the process's request budgets with the internal
// listener. The Tracking host gate reads the Instance-wide domain index (ADR 0038).
func New(cfg *config.Config, schema PendingMigrations, routes *PublicRoutes, domains *trackingdomains.Module, limiter *ratelimit.Limiter) (http.Handler, error) {
	guard, err := crossOriginGuard(cfg.AppURL.String())
	if err != nil {
		return nil, err
	}

	// Order (ADR 0025): recoverer, requestID, access log, CORS, client address, rate limit,
	// timeout. The access log sees the status every inner layer produced, including the
	// timeout's; CORS precedes the limiter so a 429 still reaches the browser; guard
	// sits inside CORS so preflights are answered before the check. The instrumentation
	// (ADR 0204) wraps them all, so it measures what the client got, a recovered panic too.
	failures := requestFailures{}
	outer := chi.Middlewares{requestLanguage, failures.recoverer, requestID, accessLog, corsMiddleware()}
	if cfg.IsDev {
		// Development only: a 500 carries what failed, for the page to show (devdebug.go).
		outer = append(chi.Middlewares{response.DevDebug}, outer...)
	}
	outer = append(chi.Middlewares{instrument(cfg.AppURL, true)}, outer...)
	if cfg.MigratesFromThePage() && !cfg.AutoMigrate {
		// Development only (ADR 0033): a database that is behind, because the process started on
		// it or because it was reset under the running process, is named, with the error page's
		// button that runs the migrations, instead of answering bare 500s. A production Instance
		// (and a release build) never answers 503 on a check of its own; the start guard is its
		// whole protection.
		outer = append(outer, SchemaGuard(schema))
	}
	inner := chi.Middlewares{
		clientip.New(cfg.TrustedProxyCIDRs).Middleware,
		failures.limitRequests(limiter),
		Timeouts(routes.files, routes.now),
		bodyLimit(cfg.BodyLimits, routes.files),
		failures.noNUL(routes.files, routes.unrouted),
		guard,
		changeSource,
	}
	return chi.Chain(append(outer, inner...)...).Handler(trackingHostGate(cfg, domains, otelhttp.RouteMiddleware(routes.mux), otelhttp.RouteMiddleware(routes.links))), nil
}

// ExternalSecurity is the Bearer-token handler of /api and of /mcp, which rides the same token
// auth: built from the external API's Deps, whose tokens module accepts a token, so both meet the
// same Two-factor requirement and the same clock.
func ExternalSecurity(unscoped *ent.Unscoped, deps *apiexternal.Deps) *apiauth.ExternalSecurityHandler {
	return apiauth.NewExternalSecurityHandler(apiauth.ExternalSecurityDeps{
		Ent: unscoped, Bus: deps.Bus, Tokens: deps.Tokens, OrganizationTokens: deps.OfOrganization.Tokens,
	})
}

// ExternalAPI is the external API's handler and the router of its operations.
type ExternalAPI struct {
	http.Handler

	routes externalRoutes
}

// NewExternalAPI builds the external API (/api) ogen server: Bearer API-token
// auth through security (ExternalSecurity, which /mcp shares), RFC 7807 errors, the Deprecation and
// Sunset headers of a deprecated operation, mounted under the /api prefix.
func NewExternalAPI(deps *apiexternal.Deps, tokens *apiauth.ExternalSecurityHandler) (*ExternalAPI, error) {
	security := apiexternal.Security{Tokens: tokens}
	record := intakerecord.New(deps.Clock)
	srv, err := externalapi.NewServer(
		externalErrors{Handler: apiexternal.NewHandlers(deps), record: record},
		security,
		externalapi.WithPathPrefix(paths.API),
		externalapi.WithMiddleware(apiexternal.BackfillPlace, record.Observe, apiexternal.OrganizationAccess),
		externalapi.WithErrorHandler(externalproblem.ErrorHandler),
	)
	if err != nil {
		return nil, err
	}
	// The Idempotency-Key is answered before the server runs the operation, and inside the
	// deprecation headers and the version header so a replay carries them too.
	keyed := apiexternal.Idempotency{Server: srv, Security: security, Keys: deps.Idempotency}
	return &ExternalAPI{
		Handler: DeprecationHeaders(srv, externalDeprecations, response.Middleware[externalapi.Handler](APIVersionHeader(keyed.Handler(httptelemetry.APIRoute(paths.API, srv))))),
		routes:  srv,
	}, nil
}

// StaffSections is an Edition's part of the Staff member API, served under the same prefix behind the
// core one.
type StaffSections interface {
	Handler() (http.Handler, error)
}

// NewStaffAPI builds the /ui-staff handler with RFC 7807 errors: the core ogen server
// (internal/api/staff) over the Staff member module, the Sign-up items and the Instance state with
// its Telemetry report, whose not-found handler is the Edition's sections, so each contract routes
// its own paths and none is restated here. While the Staff sign-in is off (no Staff member secret) there is
// no handler, which New mounts as a 404; nil sections (no `staff` license) leave every path the
// core does not route a 404.
//
// jobs is the job queue's UI (River UI), served under paths.StaffJobs behind the Staff session
// and permissions. Nil leaves that path to the contract's server (a 404).
func NewStaffAPI(core *apistaff.Surface, sessions *staffmembers.Sessions, sections StaffSections,
	jobs http.Handler,
) (http.Handler, error) {
	if core == nil {
		return nil, nil
	}
	rest := http.NotFoundHandler()
	if sections != nil {
		h, err := sections.Handler()
		if err != nil {
			return nil, err
		}
		rest = h
	}
	srv, err := core.Server(staffapi.WithNotFound(rest.ServeHTTP))
	if err != nil {
		return nil, err
	}
	api := response.Middleware[staffapi.Handler](httptelemetry.APIRoute(paths.Staff, srv))
	if jobs == nil {
		return api, nil
	}
	mux := http.NewServeMux()
	jobsHandler := staffJobsHandler(sessions, jobs)
	mux.Handle(paths.StaffJobs, jobsHandler)
	mux.Handle(paths.StaffJobsRoot, jobsHandler)
	mux.Handle(paths.Staff+"/", api)
	return mux, nil
}

// ServiceSurface is the service endpoints of an Edition, and how a failure outside its own handler is
// rendered in their contract.
type ServiceSurface interface {
	Handler() (http.Handler, error)
	WriteFailure(ctx context.Context, w http.ResponseWriter, failure response.Failure)
}

// NewInternal builds the handler of the internal listener (ADR 0026): the service
// endpoints under /service and nothing else, behind the middleware the public server
// uses where it applies (instrumentation, recoverer, request id, client address, rate limit,
// timeout, body limit). The edge's on-demand TLS question (paths.TLSAsk, ADR 0038) is core and
// always served (tlsAsk, internal/api/tlsask); the service endpoints exist only with a surface, so
// a nil one (no `staff` license) leaves /service unrouted (404). limiter is the one the public
// server uses.
func NewInternal(cfg *config.Config, tlsAsk http.Handler, limiter *ratelimit.Limiter, surface ServiceSurface) (http.Handler, error) {
	mux := http.NewServeMux()
	mux.Handle("GET "+paths.TLSAsk, tlsAsk)
	if surface != nil {
		h, err := surface.Handler()
		if err != nil {
			return nil, err
		}
		mux.Handle(paths.Service+"/", h)
	}
	failures := requestFailures{service: surface}
	return chi.Chain(instrument(cfg.AppURL, false), failures.recoverer, requestID, accessLog, clientip.New(cfg.TrustedProxyCIDRs).Middleware, failures.limitRequests(limiter), middleware.Timeout(requestTimeout), bodyLimit(cfg.BodyLimits, Uploads{}), failures.noNUL(Uploads{}, intakerecord.Unrouted{}), changeSource).Handler(otelhttp.RouteMiddleware(mux)), nil
}

// --- cross-cutting net/http middleware ---
//
// chi supplies the chain and the timeout. recoverer and requestID stay ours:
// chi's Recoverer answers a bare 500 (we render RFC 7807 and log through slog),
// and chi's RequestID generates host-counter ids from a package-level generator
// that cannot be replaced (we keep ULIDs, and put the id in the context the logger tags every
// line from).

// PendingMigrations is what SchemaGuard asks: how many migrations the database has not run.
type PendingMigrations interface {
	Pending(ctx context.Context) (int, error)
}

// applyMigrationsPath is the error page's button that runs the migrations (SiteSchema in the
// contract), which SchemaGuard lets through.
const applyMigrationsPath = paths.Site + "/schema/migrations"

// SchemaGuard answers 503 with a problem (code migrations_pending) that names the migrate
// command while the database lacks migrations this binary needs, instead of letting every
// query fail with a bare 500. The probe paths pass: /healthz is liveness only, and /readyz
// reports on the database itself. So does the error page's button that runs the migrations.
// A failed lookup lets the request through: an unreachable database fails it on its own.
func SchemaGuard(watch PendingMigrations) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == paths.Healthz || r.URL.Path == paths.Readyz ||
				(r.Method == http.MethodPost && r.URL.Path == applyMigrationsPath) {
				next.ServeHTTP(w, r)
				return
			}
			pending, err := watch.Pending(r.Context())
			if err != nil || pending == 0 {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("Retry-After", "5")
			failure := response.Body(http.StatusServiceUnavailable, fmt.Sprintf(
				"The database is %d migration(s) behind this build. Run `sphericon migrate` (in development `mise run db:migrate`), then reload.",
				pending))
			failure.Code = validation.CodeMigrationsPending
			requestFailures{}.write(r.Context(), w, r, failure)
		})
	}
}

func (failures requestFailures) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func(ctx context.Context) {
			if rec := recover(); rec != nil {
				// recoverer is outermost, so requestID has only put the id on the
				// shared response headers, not in this request's context.
				if id := w.Header().Get("X-Request-ID"); id != "" {
					ctx = logging.WithRequestID(ctx, id)
				}
				stack := string(debug.Stack())
				slog.ErrorContext(ctx, "panic recovered",
					"err", rec,
					"method", r.Method,
					"path", logging.RedactedPath(r.URL.Path),
					"stack", stack,
				)
				message := fmt.Sprint(rec)
				span := trace.SpanFromContext(ctx)
				span.SetStatus(codes.Error, "")
				span.AddEvent(semconv.ExceptionEventName, trace.WithAttributes(
					semconv.ExceptionMessage(message),
					semconv.ExceptionStacktrace(stack),
				))
				failure := response.Body(http.StatusInternalServerError, faultDetail(ctx, "internal server error"))
				failure.Debug = response.Debug(r, w, message, stack)
				failures.write(ctx, w, r, failure)
			}
		}(r.Context())
		next.ServeHTTP(w, r)
	})
}

// isCollectPath is the public tracking ingestion, cut off from the rest of the app by its own
// CORS policy, auth scheme and body cap.
func isCollectPath(path string) bool { return strings.HasPrefix(path, paths.Collect+"/") }

// isFormHostPath is what the Form host serves: the browser SDK and the On-site forms.
func isFormHostPath(path string) bool {
	return path == trackerScriptPath || strings.HasPrefix(path, paths.Forms+"/")
}

// bodyLimit caps every request body before a handler or the ogen decoder reads it:
// collect gets its own (smaller) caps (a batch of events, or a single event), the uploads their own
// (Uploads), a Transactional send its own for the files it carries, everything else the default. An
// oversized body surfaces as *http.MaxBytesError, which problem.ErrorHandler renders as 413 with the cap.
func bodyLimit(limits config.BodyLimits, files Uploads) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limit := limits.Default
			upload, isUpload := files.of(r)
			switch {
			case isUpload:
				limit = upload.limit
			case files.isEmail(r):
				limit = limits.Email // a message with its files
			case r.URL.Path == paths.Collect+"/events":
				limit = limits.Collect // a batch
			case isCollectPath(r.URL.Path):
				limit = limits.CollectEvent // one event
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			next.ServeHTTP(w, r)
		})
	}
}

// siteRoutes finds the /ui operation a request is for: the site ogen server's router, built from
// the contract.
type siteRoutes interface {
	FindPath(method string, u *url.URL) (siteapi.Route, bool)
}

// externalRoutes finds the /api operation a request is for, as siteRoutes does the /ui one.
type externalRoutes interface {
	FindPath(method string, u *url.URL) (externalapi.Route, bool)
}

// fileBody is what an operation whose body is a file does differently from the rest: the cap of its
// body, read from the limits. noNUL leaves such a body unread.
type fileBody struct {
	limit func(config.BodyLimits) int64
}

// fileBodies are the /ui operations whose body is a file, by the contract's operation name: the
// upload of a CSV import's file (ADR 0138), of a file of ad spend (ADR 0427) and of a picture to a
// Workspace's image library (ADR 0078). Each has its own cap and a timeout that fits it (Timeouts).
var fileBodies = map[siteapi.OperationName]fileBody{
	siteapi.SiteContactImportsCreateOperation: {limit: func(l config.BodyLimits) int64 { return l.CSVImport }},
	siteapi.SiteAdSpendPreviewFileOperation:   {limit: func(l config.BodyLimits) int64 { return l.CSVImport }},
	siteapi.SiteAdSpendLoadFileOperation:      {limit: func(l config.BodyLimits) int64 { return l.CSVImport }},
	siteapi.SiteImagesCreateOperation:         {limit: func(l config.BodyLimits) int64 { return l.Image }},
}

// externalFileBodies are the /api ones: the upload of a picture to the image library (ADR 0078),
// under the same cap as the frontend's.
var externalFileBodies = map[externalapi.OperationName]fileBody{
	externalapi.ImagesCreateOperation: {limit: func(l config.BodyLimits) int64 { return l.Image }},
}

// Uploads tells which operation of fileBodies or externalFileBodies a request is, through the router
// of its surface, and what its cap and timeout are under the Instance's limits. The zero value knows
// none: a listener that serves neither surface (the internal one) has no upload.
type Uploads struct {
	site     siteRoutes
	external externalRoutes
	limits   config.BodyLimits
}

// NewUploads is the uploads of the operations site and external find, under limits.
func NewUploads(site siteRoutes, external externalRoutes, limits config.BodyLimits) Uploads {
	return Uploads{site: site, external: external, limits: limits}
}

// upload is a request whose body is a file: its cap and its timeout.
type upload struct {
	limit   int64
	timeout time.Duration
}

// of is the upload r is, if it is one.
func (u Uploads) of(r *http.Request) (upload, bool) {
	body, ok := externalFileBodies[u.externalOperation(r)]
	if !ok && u.site != nil {
		if route, found := u.site.FindPath(r.Method, r.URL); found {
			body, ok = fileBodies[route.Name()]
		}
	}
	if !ok {
		return upload{}, false
	}
	limit := body.limit(u.limits)
	return upload{limit: limit, timeout: uploadTimeout(limit)}, true
}

// isEmail reports the external API's Transactional send, whose JSON body carries files.
func (u Uploads) isEmail(r *http.Request) bool {
	return u.externalOperation(r) == externalapi.EmailsSendOperation
}

// externalOperation is the /api operation r is for, empty when it is none.
func (u Uploads) externalOperation(r *http.Request) externalapi.OperationName {
	if u.external == nil {
		return ""
	}
	route, ok := u.external.FindPath(r.Method, r.URL)
	if !ok {
		return ""
	}
	return route.Name()
}

// requestID names every request with an id of the server's own, whatever X-Request-ID the client
// sent: the id is stored as evidence (the Audit log) and correlates an event chain. The client's
// value is only logged (accessLog).
func requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := ulid.Make().String()
		w.Header().Set("X-Request-ID", id)
		// Carry the id in context so every line logged with it (slog.*Context) correlates
		// back to this request.
		next.ServeHTTP(w, r.WithContext(logging.WithRequestID(r.Context(), id)))
	})
}

// corsMiddleware applies one of three CORS policies by path:
//   - /collect/: echoes any origin without credentials (the collect key is
//     public, cookies are first-party on the customer's own domain);
//   - /ui/ and /ui-staff/ (cookie auth): no CORS headers at all, since their pages are
//     served from the same origin;
//   - everything else (external API, MCP, OAuth: bearer tokens): echoes any origin
//     without credentials.
func corsMiddleware() func(http.Handler) http.Handler {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions}
	// "*" reflects whatever request headers the client asks for, which avoids a brittle exact match of
	// comma-joined header lists.
	anyHeaders := []string{"*"}
	open := cors.New(cors.Options{
		AllowedMethods:  methods,
		AllowedHeaders:  anyHeaders,
		AllowOriginFunc: func(string) bool { return true },
	})
	collect := cors.New(cors.Options{
		AllowedMethods:  []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowedHeaders:  anyHeaders,
		AllowOriginFunc: func(string) bool { return true },
		// The tracker waits as long as a 429 or a 503 says, which a page reads only when it is exposed.
		ExposedHeaders: []string{"Retry-After"},
		// The collect key is a header, so every call has a preflight: a browser keeps its answer this
		// long, and Chromium no longer than two hours.
		MaxAge: int((2 * time.Hour).Seconds()),
	})

	return func(next http.Handler) http.Handler {
		openH := open.Handler(next)
		collectH := collect.Handler(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch SurfaceOf(r.URL.Path) {
			case SurfaceCollect:
				collectH.ServeHTTP(w, r)
			case SurfaceSite, SurfaceStaff:
				next.ServeHTTP(w, r)
			case SurfaceExternal, SurfaceService, SurfaceForms, SurfaceTracker, SurfaceLinks, SurfaceHooks,
				SurfaceSources, SurfaceMCP, SurfaceOAuth, SurfaceMedia, SurfaceProbe, SurfaceTLSAsk, SurfaceApp:
				openH.ServeHTTP(w, r)
			}
		})
	}
}

// crossOriginGuard rejects cross-site unsafe requests (Sec-Fetch-Site, falling back
// to Origin vs Host) on the cookie-authenticated paths with the stdlib's
// http.CrossOriginProtection. This is why the session carries no XSRF
// double-submit token: it would need a token round-trip in the generated client
// for the same protection. A safe request that joins a Workspace is refused the same way
// (crossSiteJoin). Bearer and secret-key surfaces (collect, API, MCP, OAuth, hooks,
// tracking) are cross-origin by design and pass through untouched.
//
// The app origin (SPHERICON_APP_URL) is trusted, whatever Host a proxy in front passes on.
func crossOriginGuard(appURL string) (func(http.Handler) http.Handler, error) {
	cop := http.NewCrossOriginProtection()
	u, err := url.Parse(appURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("trusted origin %q: want scheme://host", appURL)
	}
	if err := cop.AddTrustedOrigin(u.Scheme + "://" + u.Host); err != nil {
		return nil, fmt.Errorf("trusted origin %q: %w", appURL, err)
	}
	return func(next http.Handler) http.Handler {
		guarded := cop.Handler(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch SurfaceOf(r.URL.Path) {
			case SurfaceSite:
				if err := cop.Check(r); err != nil || crossSiteJoin(r) {
					siteerror.Write(r.Context(), w, response.Body(http.StatusForbidden, i18n.TIn(i18n.Of(r.Context()), i18n.ProblemCrossOrigin, nil)))
					return
				}
				next.ServeHTTP(w, r)
			case SurfaceStaff:
				guarded.ServeHTTP(w, r)
			case SurfaceExternal, SurfaceService, SurfaceCollect, SurfaceForms, SurfaceTracker, SurfaceLinks,
				SurfaceHooks, SurfaceSources, SurfaceMCP, SurfaceOAuth, SurfaceMedia, SurfaceProbe, SurfaceTLSAsk,
				SurfaceApp:
				next.ServeHTTP(w, r)
			}
		})
	}, nil
}

// crossSiteJoin reports whether the request starts a sign-in with a provider that joins a Workspace,
// from a page of another origin. It is a GET, which http.CrossOriginProtection lets through, yet the
// sign-in it starts makes a Membership, so only the frontend's own Join and Invitation pages start it.
func crossSiteJoin(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none": // as http.CrossOriginProtection takes the header
		return false
	}
	if !strings.HasPrefix(r.URL.Path, paths.Site+"/sign-in-providers/") {
		return false
	}
	query := r.URL.Query()
	return query.Has("join") || query.Has("invitation")
}

// requestTimeout is how long a request may run before it is answered 504.
const requestTimeout = 30 * time.Second

// slowestUpload is the slowest upstream an upload is given time for: a megabit a second, in bytes.
const slowestUpload = 125_000

// uploadTimeout is the time an upload of at most limit bytes may run: the time its cap takes at
// slowestUpload beside the request timeout.
func uploadTimeout(limit int64) time.Duration {
	return requestTimeout + time.Duration(limit/slowestUpload)*time.Second
}

// Timeouts answers 504 to a request that runs longer than it may: an upload (Uploads) the time its own cap takes, every other request the request timeout. The server's
// ReadTimeout bounds the reading of the body too, so an upload also moves its read deadline, from
// now, the Instance clock; a writer that cannot (a test's recorder) leaves it.
func Timeouts(files Uploads, now func() time.Time) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		standard := middleware.Timeout(requestTimeout)(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			timeout := requestTimeout
			upload, isUpload := files.of(r)
			if isUpload {
				timeout = upload.timeout
				extendRead(w, r, now().Add(timeout))
			}
			switch SurfaceOf(r.URL.Path) {
			case SurfaceSite:
				serveSiteTimeout(w, r, next, timeout)
			case SurfaceStaff, SurfaceExternal, SurfaceService, SurfaceCollect, SurfaceForms, SurfaceTracker,
				SurfaceLinks, SurfaceHooks, SurfaceSources, SurfaceMCP, SurfaceOAuth, SurfaceMedia, SurfaceProbe,
				SurfaceTLSAsk, SurfaceApp:
				if isUpload {
					middleware.Timeout(timeout)(next).ServeHTTP(w, r)
					return
				}
				standard.ServeHTTP(w, r)
			}
		})
	}
}

// Like chi's Timeout, this asks the handler to stop on cancellation. Site's deadline answer also
// carries the validation envelope when no response was written before the deadline.
func serveSiteTimeout(w http.ResponseWriter, r *http.Request, next http.Handler, timeout time.Duration) {
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	tracked := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
	next.ServeHTTP(tracked, r.WithContext(ctx))
	if errors.Is(ctx.Err(), context.DeadlineExceeded) && tracked.Status() == 0 {
		siteerror.Write(ctx, tracked, response.Body(http.StatusGatewayTimeout, faultDetail(ctx, "")))
	}
}

// extendRead moves the read deadline of an upload's connection to until.
func extendRead(w http.ResponseWriter, r *http.Request, until time.Time) {
	err := http.NewResponseController(w).SetReadDeadline(until)
	if err != nil && !errors.Is(err, http.ErrNotSupported) {
		slog.WarnContext(r.Context(), "the upload's read deadline was not moved", "err", err)
	}
}
