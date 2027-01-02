package app

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/samber/do/v2"
	"gocloud.dev/blob"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	apicollect "github.com/getsphericon/sphericon/internal/api/collect"
	apiexternal "github.com/getsphericon/sphericon/internal/api/external"
	externalresources "github.com/getsphericon/sphericon/internal/api/external/resources"
	apihooks "github.com/getsphericon/sphericon/internal/api/hooks"
	apimedia "github.com/getsphericon/sphericon/internal/api/media"
	"github.com/getsphericon/sphericon/internal/api/oauth"
	apisite "github.com/getsphericon/sphericon/internal/api/site"
	siteresources "github.com/getsphericon/sphericon/internal/api/site/resources"
	apisources "github.com/getsphericon/sphericon/internal/api/sources"
	apistaff "github.com/getsphericon/sphericon/internal/api/staff"
	apisurface "github.com/getsphericon/sphericon/internal/api/surface"
	"github.com/getsphericon/sphericon/internal/api/tlsask"
	apitracking "github.com/getsphericon/sphericon/internal/api/tracking"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsourceintake"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/identitytokens"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/accountlink"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/botcheck"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/downloadlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationpeople"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupsurveyresponses"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/userlogin"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/insights/attentionobservation"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/dataexport"
	"github.com/getsphericon/sphericon/internal/domain/insights/setupchecklist"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	inboundhandler "github.com/getsphericon/sphericon/internal/domain/sending/inbound/handler"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferenceactions"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/blobstore"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/feedreader"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/infra/jobqueue"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/infra/releasehost"
	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/mcpserver"
	"github.com/getsphericon/sphericon/internal/server"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/usecase/brandkitsaving"
	"github.com/getsphericon/sphericon/internal/usecase/connectioncallback"
	"github.com/getsphericon/sphericon/internal/usecase/connectionchecking"
	"github.com/getsphericon/sphericon/internal/usecase/connectionresuming"
	"github.com/getsphericon/sphericon/internal/usecase/connectionview"
	"github.com/getsphericon/sphericon/internal/usecase/consentview"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/contactmemberships"
	"github.com/getsphericon/sphericon/internal/usecase/contactmerge"
	"github.com/getsphericon/sphericon/internal/usecase/customfieldretyping"
	"github.com/getsphericon/sphericon/internal/usecase/datasources"
	"github.com/getsphericon/sphericon/internal/usecase/deliverabilitywarning"
	"github.com/getsphericon/sphericon/internal/usecase/eventlog"
	"github.com/getsphericon/sphericon/internal/usecase/grantexchange"
	"github.com/getsphericon/sphericon/internal/usecase/imageupload"
	"github.com/getsphericon/sphericon/internal/usecase/instanceactivity"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/marketingarmingupgrade"
	"github.com/getsphericon/sphericon/internal/usecase/messageobservation"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/usecase/organizationaccess"
	"github.com/getsphericon/sphericon/internal/usecase/organizationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/organizationprovisioning"
	"github.com/getsphericon/sphericon/internal/usecase/profilechange"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/usecase/segmentuses"
	"github.com/getsphericon/sphericon/internal/usecase/senderattention"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
	"github.com/getsphericon/sphericon/internal/usecase/tagdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/templateediting"
	"github.com/getsphericon/sphericon/internal/usecase/topicarchiving"
	"github.com/getsphericon/sphericon/internal/usecase/topicreading"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
	"github.com/getsphericon/sphericon/internal/usecase/visitorretention"
	"github.com/getsphericon/sphericon/internal/usecase/webhookendpointediting"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Container is the dependency container of an Instance over cfg: every singleton registered,
// none built yet (providers are lazy, so a process builds only what it invokes). It is the one
// composition root: the server, the commands and the test harness all build from it.
//
// The seams below are the services a test harness replaces with do.Override or
// do.OverrideValue before it invokes anything (an override does not reach a dependent that is
// already built): Clock, buildinfo.Info, Database, SystemSender, SigninEndpoints, TurnstileVerifyURL,
// OAuthFetcher, *JobsUI, and the plain types
// *credentials.Hasher, outboundmessages.Senders, domainname.TXTLookup, privaterelayranges.Source,
// integrations.Confirmer, *db.SchemaWatch and
// apisite.Migrations. Every other
// difference from production is configuration.
//
// A provider takes what it needs with do.MustInvoke while it builds and keeps no injector: a
// lookup made later adds an edge the container did not see at build time, and a cycle of such
// edges both fails the lookup and undoes the shutdown order. Two services that need each other
// are a design to change, not a lookup to defer.
func Container(cfg *config.Config) *do.RootScope {
	injector := do.New(
		infraPackage,
		editionPackage,
		identityPackage,
		contactsPackage,
		contentPackage,
		sendingPackage,
		orchestrationPackage,
		insightsPackage,
		instancePackage,
		usecasePackage,
		surfacesPackage,
	)
	do.ProvideValue(injector, cfg)
	do.ProvideValue(injector, Clock(time.Now))
	do.ProvideValue(injector, buildinfo.Current())
	do.ProvideValue(injector, SigninEndpoints{})
	do.ProvideValue(injector, TurnstileVerifyURL(botcheck.TurnstileVerifyURL))
	do.ProvideValue(injector, EmbeddedProviders(func(r *integrationexecutor.Registry) providerexec.Executor { return r }))
	do.ProvideValue[integrations.Confirmer](injector, integrations.NewWebConfirmer())
	return injector
}

// EmbeddedProviders is what the Instance runs its embedded Providers through. The default is the
// registry itself; a test wraps it so that a check of fixture credentials reaches no Provider's
// network.
//
// It stays a seam because the wrapper has to sit inside the Provider router, on its embedded
// side: overriding the Executor itself, as WithProviderExecutor does, drops the router's catalog
// and compatibility handling that every default test runs through, and rebuilding the embedded
// registry in the harness would restate newProviderExecutor's registrations.
type EmbeddedProviders func(*integrationexecutor.Registry) providerexec.Executor

// Clock is the one clock of the Instance: every module that reads the time reads this one.
type Clock func() time.Time

// SecretReencryption stores every secret in the database again under the primary key of the
// Encryption key (ADR 0102), so a key an operator rotated away from can be retired: it sweeps the
// columns each owner holds as secrets, in order, and returns what it did per column. It fails at
// the first value the cipher cannot read, which means a key is missing from the keyset; what was
// already rewritten stays valid, and the counts are those of the columns it finished.
type SecretReencryption func(ctx context.Context) ([]secrets.Count, error)

// SecretSweeps are the columns of stored secrets the core's owners hold, on the raw client and the Unscoped, in the
// order SecretReencryption sweeps them before the Edition's.
func SecretSweeps(client *ent.Client, u *scoped.Unscoped) []secrets.Sweep {
	return slices.Concat(
		connections.SecretSweeps(u), integrations.SecretSweeps(u), webhookendpoints.SecretSweeps(u), sendingdomains.SecretSweeps(u),
		secondfactors.SecretSweeps(client), staffmembers.SecretSweeps(client), automations.SecretSweeps(u), rules.SecretSweeps(u),
		joinlinks.SecretSweeps(u), instancestates.SecretSweeps(u), businesseventdeliveries.SecretSweeps(u),
	)
}

// Database is the main database/sql pool, which the ent client and the event bus
// share (the job queue has a pool of its own).
type Database struct {
	*sql.DB
}

// Shutdown closes the pool, after everything built on it.
func (d Database) Shutdown() error {
	return d.Close()
}

// SigninEndpoints replace where the Sign-in providers (ADR 0048) are reached, by name: a test's
// fake; none in production.
type SigninEndpoints map[string]signinprovider.Endpoints

// TurnstileVerifyURL is where the bot check's tokens are verified (ADR 0237): Cloudflare's
// `siteverify`, replaced by a test's fake.
type TurnstileVerifyURL string

// Storage is the bucket of the image library's files (SPHERICON_BLOB_URL, ADR 0078), nil when the
// Instance has none. The test harness puts the fixture Images' files in its own.
type Storage struct {
	Bucket *blob.Bucket
}

// Shutdown closes the bucket, when the Instance has one.
func (s Storage) Shutdown() error {
	if s.Bucket == nil {
		return nil
	}
	return s.Bucket.Close()
}

// OAuthFetcher downloads OAuth Client ID Metadata Documents (ADR 0016).
type OAuthFetcher struct {
	webhook.Doer
}

// Handler is the public listener's handler, every surface mounted on it.
type Handler struct {
	http.Handler
}

// InternalHandler is the internal listener's handler: the TLS ask always, /service with the
// `staff` license (ADR 0026, ADR 0038).
type InternalHandler struct {
	http.Handler
}

// riverPool is the database/sql pool river runs on (separate from the one the ent client and
// pubsub use, so job workers cannot starve the API).
// listener is the one connection river LISTENs on for job notifications (db.OpenRiverListener).
type riverPool struct {
	*sql.DB

	listener          *pgxpool.Pool
	unregisterMetrics func() error
}

func (p *riverPool) Shutdown() {
	cleanup.Report("unregister the pool metrics", p.unregisterMetrics())
	p.listener.Close()
	cleanup.Close(p, "the job queue pool")
}

// JobRegistrations is every job the Instance works: the core's, the Instance's ticks, the
// Visitor retention's and the Edition's.
type JobRegistrations []jobextension.Registration

// addedJobs are the jobs the runner is handed beside the core's.
func addedJobs(i do.Injector) []jobextension.Registration {
	return slices.Concat(
		jobs.InstanceRegistrations(do.MustInvoke[*instancestates.Releases](i), do.MustInvoke[*instancestates.Telemetry](i)),
		jobs.VisitorRetentionRegistrations(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*workspaces.Module](i), do.MustInvoke[*visitorretention.UseCase](i), do.MustInvoke[Clock](i)),
		do.MustInvoke[EditionParts](i).Jobs)
}

// jobsClient is the river client that works the jobs; work is queued through the insert-only client.
type jobsClient struct {
	*jobs.Client
}

// Shutdown stops the client: running jobs get jobs.SoftStopTimeout to finish and are cancelled
// after it; jobs.StopTimeout bounds the wait for the cancelled ones to be recorded. It takes the
// container's shutdown context (do.ShutdownerWithContextAndError), so the wait never outlasts the
// budget App.Close was given.
func (j *jobsClient) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, jobs.StopTimeout)
	defer cancel()
	return j.Stop(ctx)
}

// gauges are callbacks registered on the global meter, read on scrape; Shutdown takes them off it
// before what they read closes.
type gauges []func() error

func (g gauges) Shutdown() error {
	errs := make([]error, 0, len(g))
	for _, unregister := range g {
		errs = append(errs, unregister())
	}
	return errors.Join(errs...)
}

// queueDepthGauge is the job queue's operational gauge (queue depth and lag), over its pool.
type queueDepthGauge struct{ gauges }

// instanceGauges are the Instance's: the newer release the Release check cached, and whether the
// License has lapsed.
type instanceGauges struct{ gauges }

// consentBus is the domain-event bus with the modules its subscribers run in, built together: a
// subscriber is registered on the bus and its module writes through it, so neither can be built
// before the other. The consent modules the Channel stops react in and the Workspaces the Setup
// checklist reads are these.
type consentBus struct {
	bus           *events.Bus
	workspaces    *workspaces.Module
	unsubscribes  *unsubscribes.Module
	confirmations *confirmations.Module
	stops         *channelstop.Module
}

// DeliveryClient is the outbound HTTP client of a Webhook endpoint's deliveries and test
// deliveries, a Rule's HTTP action and an Automation's HTTP step: one, so all of them reuse the
// same connections to a host.
type DeliveryClient struct{ webhook.Doer }

// JobsUI is the job queue's UI (River UI) the Staff console links to; Shutdown stops its
// background queries.
type JobsUI struct {
	http.Handler

	stop context.CancelFunc
}

func (u *JobsUI) Shutdown() {
	if u.stop != nil {
		u.stop()
	}
}

// infraPackage provides the infrastructure every module runs on: the database and its ent clients, the
// email providers, the cipher and the senders, the domain-event bus, the job queue and its gauges, the
// request budgets and the shared clients.
var infraPackage = do.Package(
	do.Lazy(func(i do.Injector) (Database, error) {
		cfg := do.MustInvoke[*config.Config](i)
		database, err := db.OpenSQLDB(cfg.DatabaseURL, cfg.DBPool)
		if err != nil {
			return Database{}, err
		}
		return Database{DB: database}, nil
	}),
	// The one builder of the Instance's ent client, with the core's hooks and the Edition's
	// (ADR 0107): the long-lived client, whose transactions the event bus opens, and the test
	// harness's clients are all built through it. It needs only the EditionGrant, so
	// the bus, which the Edition is built over, can take it.
	do.Lazy(func(i do.Injector) (entclient.Clients, error) {
		grant, err := do.Invoke[EditionGrant](i)
		if err != nil {
			return entclient.Clients{}, err
		}
		return entclient.WithEdition(grant.Hooks...), nil
	}),
	// Closing the long-lived client would close the pool under Database, which shuts down after
	// it, so it needs no Shutdown of its own.
	do.Lazy(func(i do.Injector) (*ent.Client, error) {
		return do.MustInvoke[entclient.Clients](i).New(do.MustInvoke[Database](i).DB), nil
	}),
	// The same client reaching every entity with no Workspace up front: what the secret sweeps, the
	// expiry and due jobs and the lookups by a key take (ADR 0242).
	do.Lazy(func(i do.Injector) (*scoped.Unscoped, error) {
		return scoped.NewUnscoped(do.MustInvoke[*ent.Client](i)), nil
	}),
	// The development schema guard's view of the migrations the database has not run (ADR 0033):
	// one per process, so a migration run from the error page clears what SchemaGuard cached.
	do.Lazy(func(i do.Injector) (*db.SchemaWatch, error) {
		return db.NewSchemaWatch(do.MustInvoke[Database](i).DB, do.MustInvoke[Clock](i)), nil
	}),
	// The Tink cipher (credential encryption); fails fast at boot on a bad key.
	do.Lazy(func(i do.Injector) (*secrets.Cipher, error) {
		return secrets.NewCipher(do.MustInvoke[*config.Config](i).EncryptionKey)
	}),
	do.Lazy(func(i do.Injector) (providerexecutor.Providers, error) {
		return newProviderExecutor(do.MustInvoke[*config.Config](i), connections.CheckManifest, do.MustInvoke[EmbeddedProviders](i), do.MustInvoke[Clock](i))
	}),
	// The workspace→sender resolver.
	do.Lazy(func(i do.Injector) (*messaging.Resolver, error) {
		captured := do.MustInvoke[*capturedmessages.Module](i)
		accounts := do.MustInvoke[*connections.Module](i)
		cfg := do.MustInvoke[*config.Config](i)
		return messaging.NewResolver(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[providerexecutor.Providers](i), integrations.SendAuthorization(accounts.AuthorizeToSend),
			messaging.WithFeedback(messaging.NewFeedback(cfg.FeedbackSenderID, cfg.JWTSecret)),
			messaging.WithBuiltIn(func(s *scoped.Scoped, id int64, config messaging.GenericSenderConfig) (messaging.EmailSender, error) {
				return inbox.NewSender(config, captured.Capturer(s, id))
			}),
			messaging.WithSealedConfig(do.MustInvoke[*integrations.Module](i).SealedConfig)), nil
	}),
	do.Lazy(func(i do.Injector) (SystemSender, error) {
		return newSystemSender(context.Background(), do.MustInvoke[*config.Config](i), do.MustInvoke[EmbeddedProviders](i), do.MustInvoke[Clock](i))
	}),
	// The DKIM DNS resolver of Sending domain and Join domain verification (ADR 0010): published
	// DNS records on every Instance; a development stack points the resolver at its own DNS
	// server (SPHERICON_DNS_ADDR) that publishes the Brightpath demo records.
	do.Lazy(func(i do.Injector) (domainname.TXTLookup, error) {
		return dnsResolver(do.MustInvoke[*config.Config](i).DNSAddr).LookupTXT, nil
	}),
	do.Lazy(func(i do.Injector) (domainname.MXLookup, error) {
		return dnsResolver(do.MustInvoke[*config.Config](i).DNSAddr).LookupMX, nil
	}),
	// The DNS the Contact intake reads an address's domain from (ADR 0117): the host's resolver,
	// not SPHERICON_DNS_ADDR, whose server publishes only the Instance's own proof records.
	do.Lazy(func(do.Injector) (addresscheck.Resolver, error) {
		return net.DefaultResolver, nil
	}),
	// The registry of every domain event type, the one the bus and every reader of the types are
	// built with (ADR 0263), the same list the tests build.
	do.Lazy(func(do.Injector) (*events.Registry, error) {
		return EventRegistry(), nil
	}),
	// The domain-event bus over the main pool: a publish stores the Event and queues its jobs. The
	// Channel stops and the Setup checklist react over this bus, so the modules their reactions run
	// in are built with it, here, and the container hands out these same ones.
	do.Lazy(func(i do.Injector) (*consentBus, error) {
		clock := do.MustInvoke[Clock](i)
		bus := events.New(do.MustInvoke[*ent.Client](i), clock, do.MustInvoke[*events.Registry](i))
		bus.UseJobs(do.MustInvoke[*river.Client[*sql.Tx]](i))
		unsubs := unsubscribes.New(bus)
		confs := confirmations.New(bus, unsubs, clock)
		stops := channelstop.New(bus, confs, unsubs, do.MustInvoke[*topics.Module](i), clock)
		bus.UseSubscribers(stops.Subscribers()...)
		bus.UseSubscribers(suppressions.Subscribers(bus)...)
		spaces := workspaces.New(do.MustInvoke[*ent.Client](i), bus, clock)
		bus.UseSubscribers(setupchecklist.Subscribers(spaces)...)
		bus.UseSubscribers(broadcasts.ContentHoldSubscriber())
		bus.UseSubscribers(automations.ScopedEmailExitSubscriber(bus))
		bus.UseSubscribers(broadcasts.RefusedTemplateSubscriber(), automations.RefusedTemplateSubscriber())
		bus.UseSubscribers(onsiteforms.ConfirmationReportSubscriber(bus))
		// The consumers of the domain events: a publish inserts a job for each that wants it.
		bus.UseConsumers(append(jobs.EventConsumers(), do.MustInvoke[EditionGrant](i).Consumers...)...)
		// A provider's bounce or complaint counts on the send-outcome counter once it is stored.
		bus.OnStored(jobs.RecordSendOutcome)
		return &consentBus{bus: bus, workspaces: spaces, unsubscribes: unsubs, confirmations: confs, stops: stops}, nil
	}),
	do.Lazy(func(i do.Injector) (*events.Bus, error) { return do.MustInvoke[*consentBus](i).bus, nil }),
	do.Lazy(func(i do.Injector) (*riverPool, error) {
		cfg := do.MustInvoke[*config.Config](i)
		database := do.MustInvoke[Database](i)
		pool, err := db.OpenRiverDB(cfg.DatabaseURL, cfg.DBPool)
		if err != nil {
			return nil, err
		}
		listener, err := db.OpenRiverListener(context.Background(), cfg.DatabaseURL)
		if err != nil {
			cleanup.Close(pool, "the job queue pool")
			return nil, err
		}
		unregisterMetrics, err := db.RegisterPoolMetrics(database.DB, pool)
		if err != nil {
			listener.Close()
			cleanup.Close(pool, "the job queue pool")
			return nil, err
		}
		return &riverPool{DB: pool, listener: listener, unregisterMetrics: unregisterMetrics}, nil
	}),
	// The queue depth gauge reads on scrape through the job queue's pool.
	do.Lazy(func(i do.Injector) (*queueDepthGauge, error) {
		unregister, err := jobs.RegisterQueueMetrics(do.MustInvoke[*riverPool](i).DB)
		if err != nil {
			return nil, err
		}
		return &queueDepthGauge{gauges{unregister}}, nil
	}),
	do.Lazy(func(i do.Injector) (*instanceGauges, error) {
		release, err := telemetry.ObserveReleaseAvailable(do.MustInvoke[*instancestates.Releases](i).LatestRelease)
		if err != nil {
			return nil, err
		}
		// A License lapses only at load, so whether it has is read once.
		lapsed := !do.MustInvoke[EditionGrant](i).LapsedAt.IsZero()
		license, err := telemetry.ObserveLicenseExpired(func() bool { return lapsed })
		if err != nil {
			cleanup.Report("unregister the release gauge", release())
			return nil, err
		}
		return &instanceGauges{gauges{release, license}}, nil
	}),
	// What the workers drive, and every job they work (jobs.Registrations), which the job client
	// and the test harness both read.
	do.Lazy(func(i do.Injector) (*jobs.Deps, error) {
		cfg := do.MustInvoke[*config.Config](i)
		audit := do.MustInvoke[*auditlog.Log](i)
		return &jobs.Deps{
			Ent:                   do.MustInvoke[*ent.Client](i),
			Unscoped:              do.MustInvoke[*scoped.Unscoped](i),
			Broadcasts:            do.MustInvoke[*broadcasts.Module](i),
			BroadcastDelivery:     do.MustInvoke[*broadcasts.Delivery](i),
			ConfirmationRequests:  do.MustInvoke[*confirmationrequests.Module](i),
			PreferenceRequests:    do.MustInvoke[*preferencerequests.Module](i),
			Images:                do.MustInvoke[*images.Module](i),
			Notices:               do.MustInvoke[*noticedelivery.Module](i),
			Organizations:         do.MustInvoke[*organizations.Module](i),
			Staff:                 do.MustInvoke[*staffmembers.Module](i),
			Callbacks:             do.MustInvoke[*callbackinterpretation.Module](i),
			BusinessEvents:        do.MustInvoke[*businesseventintake.Module](i),
			EventDeliveries:       do.MustInvoke[*businesseventdeliveries.Module](i),
			Connections:           do.MustInvoke[*connections.Module](i),
			ConnectionSubscribers: do.MustInvoke[*connectionsubscribers.Module](i),
			AdAudiences:           do.MustInvoke[*adaudiences.Module](i),
			WarehouseFeeds:        do.MustInvoke[*warehousefeeds.Module](i),
			AdSpendReadings:       do.MustInvoke[*adspendreadings.Module](i),
			ConnectionResuming:    do.MustInvoke[*connectionresuming.UseCase](i),
			Rules:                 do.MustInvoke[*rules.Module](i),
			RuleHTTPExecution:     do.MustInvoke[*rules.HTTPExecution](i),
			Unsubscribes:          do.MustInvoke[*unsubscriberecording.Hand](i),
			Users:                 do.MustInvoke[*users.Module](i),
			UnverifiedPrune:       do.MustInvoke[*unverifieduserprune.UseCase](i),
			SecondFactor:          do.MustInvoke[*secondfactors.WorkspaceFactors](i),
			Passkeys:              do.MustInvoke[*passkeys.Module](i),
			Idempotency:           do.MustInvoke[*idempotencykeys.Module](i),
			Orders:                do.MustInvoke[*orderrecording.UseCase](i),
			Results:               do.MustInvoke[*workspaceresults.Module](i),
			ContactSources:        do.MustInvoke[*contactsources.Module](i),
			MessageObservations:   do.MustInvoke[*messageobservation.UseCase](i),
			Bus:                   do.MustInvoke[*events.Bus](i),
			InstanceActivity:      do.MustInvoke[*instanceactivity.UseCase](i),
			Contacts:              do.MustInvoke[*contacts.Module](i),
			ContactImports:        do.MustInvoke[*contactimports.Module](i),
			BulkErasure:           do.MustInvoke[*bulkerasure.Module](i),
			ContactErasure:        do.MustInvoke[*contacterasure.UseCase](i),
			CapturedMessages:      do.MustInvoke[*capturedmessages.Module](i),
			EventSources:          do.MustInvoke[*eventsources.Module](i),
			Deletion:              do.MustInvoke[*workspacedeletion.UseCase](i),
			Workspaces:            do.MustInvoke[*workspaces.Module](i),
			Attention:             do.MustInvoke[*needsattentionreport.UseCase](i),
			DeliverabilityWarning: do.MustInvoke[*deliverabilitywarning.UseCase](i),
			Endpoints:             do.MustInvoke[*webhookendpoints.Module](i),
			TrackingWithdrawal:    do.MustInvoke[*trackingwithdrawal.UseCase](i),
			SendingDomains:        do.MustInvoke[*sendingdomains.Module](i),
			SendingDomainRechecks: do.MustInvoke[*sendingdomains.RecheckSchedule](i),
			StepExecution:         do.MustInvoke[*automations.StepExecution](i),
			HTTPStepExecution:     do.MustInvoke[*automations.HTTPStepExecution](i),
			Automations:           do.MustInvoke[*automations.Module](i),
			Series:                do.MustInvoke[*series.Module](i),
			FrequencyCaps:         do.MustInvoke[*frequencycap.Module](i),
			AnalyticsStore:        do.MustInvoke[*analyticsstore.Pruner](i),
			JoinDomains:           do.MustInvoke[*joindomains.Module](i),
			Integrations:          do.MustInvoke[*integrations.Module](i),
			EmailProvider:         do.MustInvoke[*integrations.EmailProvider](i),
			Chats:                 do.MustInvoke[*bindings.Chats](i),
			TrackingDomains:       do.MustInvoke[*trackingdomains.Module](i),
			Machine:               do.MustInvoke[*privaterelayranges.Detector](i),
			MailboxProviders:      do.MustInvoke[*mailboxproviders.Module](i),
			Clock:                 do.MustInvoke[Clock](i),
			Retention:             jobs.Retention{UnverifiedUsers: cfg.UnverifiedUserRetention, CapturedMessages: cfg.TestInboxRetention},
			Webhooks:              func(next events.WebhookDispatcher) events.WebhookDispatcher { return auditlog.Forwarder(next, audit) },
		}, nil
	}),
	do.Lazy(func(i do.Injector) (JobRegistrations, error) {
		return jobs.Registrations(do.MustInvoke[*jobs.Deps](i), addedJobs(i)...), nil
	}),
	do.Lazy(func(i do.Injector) (*jobsClient, error) {
		pool := do.MustInvoke[*riverPool](i)
		jc, err := jobs.NewClient(riverdatabasesql.NewWithPgxListener(pool.DB, pool.listener), do.MustInvoke[*jobs.Deps](i), addedJobs(i)...)
		if err != nil {
			return nil, err
		}
		return &jobsClient{Client: jc}, nil
	}),
	// The insert-only river client the bus queues every job through. It inserts over the main pool
	// and works nothing, so what queues work never depends on the job client or on what its workers
	// drive.
	do.Lazy(func(i do.Injector) (*river.Client[*sql.Tx], error) {
		return jobs.NewInserter(do.MustInvoke[Database](i).DB)
	}),
	// The request budgets of the process (ADR 0025): one limiter for both listeners, so a
	// client's budget is the same whichever one it reaches.
	do.Lazy(func(i do.Injector) (*ratelimit.Limiter, error) {
		return ratelimit.New(do.MustInvoke[*config.Config](i).RateLimits), nil
	}),
	// One password hasher for every password a User or a Staff member sets.
	do.Lazy(func(do.Injector) (*credentials.Hasher, error) {
		return credentials.NewHasher(), nil
	}),
	// The Login throttle and the mail budgets of an address (ADR 0025), over the raw client.
	do.Lazy(func(i do.Injector) (*throttle.Attempts, error) {
		return throttle.NewAttempts(do.MustInvoke[*ent.Client](i),
			do.MustInvoke[Clock](i),
			throttle.WithRateLimits(do.MustInvoke[*config.Config](i).RateLimits)), nil
	}),
	do.Lazy(func(i do.Injector) (DeliveryClient, error) {
		return DeliveryClient{webhook.NewClientAllowing(webhook.DeliveryTimeout, do.MustInvoke[*config.Config](i).OutboundAllow)}, nil
	}),
	// `sphericon encryption-key reencrypt`: the cipher sweeps each owner's columns of stored secrets
	// on the raw client, in this order, under its primary key.
	do.Lazy(func(i do.Injector) (SecretReencryption, error) {
		sweeps := SecretSweeps(do.MustInvoke[*ent.Client](i), do.MustInvoke[*scoped.Unscoped](i))
		cipher := do.MustInvoke[*secrets.Cipher](i)
		return func(ctx context.Context) ([]secrets.Count, error) { return cipher.Reencrypt(ctx, sweeps...) }, nil
	}),
	do.Lazy(func(i do.Injector) (*authtoken.Signer, error) {
		return authtoken.New(do.MustInvoke[*config.Config](i).JWTSecret, do.MustInvoke[Clock](i)), nil
	}),
)

// identityPackage provides the identity context (ADR 0102): Users, Workspaces, Memberships, the
// Sign-up and Login, the Staff members, and what sphericon tells them.
var identityPackage = do.Package(
	// The Staff member (ADR 0026, ADR 0063): its store, sign-in and sessions, on every
	// Instance; the sign-in is off without SPHERICON_STAFF_JWT_SECRET.
	do.Lazy(func(i do.Injector) (*staffmembers.Module, error) {
		cfg := do.MustInvoke[*config.Config](i)
		members := staffmembers.Config{
			Secret: cfg.StaffJWTSecret, SessionTTL: cfg.StaffSessionTTL, SecureCookies: cfg.SecureCookies(), Clock: do.MustInvoke[Clock](i),
			Attempts: do.MustInvoke[*throttle.Attempts](i), Passwords: do.MustInvoke[*credentials.Hasher](i),
			InvitationURL: func(token string) string { return pagelinks.ConsoleActivate().WithFragment(token).On(cfg.AppURL) },
			RecordAudit:   do.MustInvoke[*instanceauditentries.Log](i).RecordStaffAccess,
			AccessBus:     do.MustInvoke[*events.Bus](i),
			// Nil without outbound mail: the inviter copies the link.
			InvitationSender: do.MustInvoke[SystemSender](i).EmailSender,
		}
		if err := members.Validate(cfg.JWTSecret, cfg.JWTVerifySecrets()...); err != nil {
			return nil, err
		}
		return staffmembers.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*secrets.Cipher](i), members), nil
	}),
	// The Sign-up items (ADR 0062), on every Instance.
	do.Lazy(func(i do.Injector) (*signupitems.Module, error) {
		return signupitems.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i), do.MustInvoke[*instanceauditentries.Log](i).RecordSignupItem), nil
	}),
	// The Users' Consent records on those items (ADR 0062).
	do.Lazy(func(i do.Injector) (*consentrecords.Module, error) {
		return consentrecords.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*signupitems.Module](i)), nil
	}),
	// The one operation that suspends a Workspace (ADR 0007): the command line, the Staff
	// console and the abuse detector all suspend through it, and its event tells the owners.
	do.Lazy(func(i do.Injector) (*suspension.Suspender, error) {
		return suspension.NewSuspender(do.MustInvoke[*events.Bus](i), do.MustInvoke[*workspaces.Module](i)), nil
	}),
	// The sign-up switch (ADR 0237): open by default in the saas Mode only.
	do.Lazy(func(i do.Injector) (*signupswitch.Module, error) {
		return signupswitch.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*config.Config](i).Mode.SaaS()), nil
	}),
	// The default Send cap a new Workspace starts with (ADR 0146), suspension's, given whether the
	// Instance has Send caps: identity sits below sending, so it takes the flag as a plain bool.
	do.Lazy(func(i do.Injector) (*suspension.DefaultSendCap, error) {
		return suspension.NewDefaultSendCap(do.MustInvoke[*ent.Client](i), bool(do.MustInvoke[providerlimit.SendCaps](i))), nil
	}),
	// The Workspace with its settings (ADR 0102), over the raw client: the tenant row has no scoped
	// wrapper. The Setup checklist's subscribers read it, so it is the bus's (consentBus).
	do.Lazy(func(i do.Injector) (*workspaces.Module, error) {
		return do.MustInvoke[*consentBus](i).workspaces, nil
	}),
	// The Memberships (ADR 0102): the lookup of a Workspace's scope and the changes of a Role, and
	// the creation of a Workspace with its Owner, with the Send cap its caller hands it.
	do.Lazy(func(i do.Injector) (*memberships.Module, error) {
		return memberships.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*workspaces.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Organizations (ADR 0411): the one a new Workspace goes to, and the step that places those
	// that have none.
	do.Lazy(func(i do.Injector) (*organizationpeople.Module, error) {
		return organizationpeople.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*organizations.Module, error) {
		return organizations.New(do.MustInvoke[*config.Config](i).Mode, do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), organizations.Modules{
			Keys:       do.MustInvoke[*idempotencykeys.Module](i),
			Workspaces: do.MustInvoke[*workspaces.Module](i), Memberships: do.MustInvoke[*memberships.Module](i),
			DefaultSendCap: do.MustInvoke[*suspension.DefaultSendCap](i),
		}), nil
	}),
	// The Workspace an Organization token creates, with its first API token.
	do.Lazy(func(i do.Injector) (*organizationprovisioning.UseCase, error) {
		return organizationprovisioning.New(do.MustInvoke[*organizations.Module](i), do.MustInvoke[*apitokens.Module](i)), nil
	}),
	// The token endpoint's exchanges of a grant of a Workspace or an Organization (ADR 0412).
	do.Lazy(func(i do.Injector) (*grantexchange.UseCase, error) {
		return grantexchange.New(grantexchange.Modules{
			APITokens: do.MustInvoke[*apitokens.Module](i), OrganizationTokens: do.MustInvoke[*organizationtokens.Module](i),
			Invitations: do.MustInvoke[*invitations.Module](i),
		}), nil
	}),
	// The ends of access to an Organization, with what stands only as long as it (ADR 0412).
	do.Lazy(func(i do.Injector) (*organizationaccess.UseCase, error) {
		return organizationaccess.New(do.MustInvoke[*events.Bus](i), organizationaccess.Modules{
			Organizations: do.MustInvoke[*organizations.Module](i), Invitations: do.MustInvoke[*invitations.Module](i),
			Tokens: do.MustInvoke[*organizationtokens.Module](i), APITokens: do.MustInvoke[*apitokens.Module](i),
		}), nil
	}),
	// The Organization tokens (ADR 0412).
	do.Lazy(func(i do.Injector) (*organizationtokens.Module, error) {
		return organizationtokens.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*organizations.Module](i), do.MustInvoke[*oauthclients.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Users (ADR 0102), over the raw client. A step that asks for the current password proves it
	// through the login module's prove path, over the Users' Login throttle (ADR 0025).
	do.Lazy(func(i do.Injector) (*users.Module, error) {
		return users.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*credentials.Hasher](i), do.MustInvoke[*consentrecords.Module](i), do.MustInvoke[*users.Joining](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*users.Profile, error) {
		passwords := do.MustInvoke[*credentials.Hasher](i)
		prover := login.New(login.Config[*ent.User]{Throttle: do.MustInvoke[*throttle.Attempts](i).For(throttle.KindLogin), Passwords: passwords})
		return users.NewProfile(do.MustInvoke[*users.Module](i), prover), nil
	}),
	do.Lazy(func(i do.Injector) (*users.Joining, error) {
		return users.NewJoining(do.MustInvoke[*events.Bus](i), do.MustInvoke[*memberships.Module](i), do.MustInvoke[*joindomains.Module](i), do.MustInvoke[*joinlinks.Module](i), do.MustInvoke[*invitations.Module](i), do.MustInvoke[*signupswitch.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*users.InvitedAccounts, error) {
		return users.NewInvitedAccounts(do.MustInvoke[*users.Module](i), do.MustInvoke[*invitations.Module](i), do.MustInvoke[*memberships.Module](i)), nil
	}),
	// The Sign-up, the steps that make a User Verified and the naming of a first Organization (a domain module
	// of identity, ADR 0102), and the sign-in through a Sign-in provider (ADR 0111).
	// The links the self-service account flows mail, which the Sign-up, Notice delivery and User
	// deletion mint and read.
	do.Lazy(func(i do.Injector) (*users.Links, error) {
		return users.NewLinks(do.MustInvoke[*users.Module](i), do.MustInvoke[*authtoken.Signer](i)), nil
	}),
	// The bot check of the Sign-up, the verification resend and the password recovery request
	// (ADR 0237): off without the operator's Turnstile keys.
	do.Lazy(func(i do.Injector) (*botcheck.Guard, error) {
		cfg := do.MustInvoke[*config.Config](i)
		if !cfg.Turnstile.Enabled() {
			return botcheck.New(nil, ""), nil
		}
		verifier := botcheck.NewTurnstile(string(do.MustInvoke[TurnstileVerifyURL](i)), cfg.Turnstile.SecretKey, cfg.AppURL.Host(),
			httptelemetry.New(httptelemetry.WithTimeout(botcheck.TurnstileTimeout)))
		return botcheck.New(verifier, cfg.Turnstile.SiteKey), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.Enrollment, error) {
		return signup.NewEnrollment(do.MustInvoke[*events.Bus](i), signup.EnrollmentModules{
			Users:        do.MustInvoke[*users.Module](i),
			SignUpSwitch: do.MustInvoke[*signupswitch.Module](i),
		}, do.MustInvoke[*signupsurveyresponses.Module](i).Enabled), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.Registration, error) {
		return signup.NewRegistration(do.MustInvoke[*events.Bus](i), do.MustInvoke[*users.Module](i),
			do.MustInvoke[*consentrecords.Module](i), do.MustInvoke[*credentials.Hasher](i), do.MustInvoke[*signup.Enrollment](i),
			signup.SignUpConfig{
				Links:               do.MustInvoke[*users.Links](i),
				Budget:              do.MustInvoke[*throttle.Attempts](i),
				RequireVerification: do.MustInvoke[*config.Config](i).RequireEmailVerification,
				Mail:                do.MustInvoke[addresscheck.Resolver](i),
				SystemSender:        do.MustInvoke[SystemSender](i).EmailSender != nil,
				BotCheck:            do.MustInvoke[*botcheck.Guard](i),
				JoinLinks:           do.MustInvoke[*joinlinks.Module](i),
			},
		), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.FirstProof, error) {
		return signup.NewFirstProof(do.MustInvoke[*events.Bus](i), signup.FirstProofModules{
			Users: do.MustInvoke[*users.Module](i), Memberships: do.MustInvoke[*memberships.Module](i),
			Tokens: do.MustInvoke[*apitokens.Module](i), Factors: do.MustInvoke[*secondfactors.Module](i),
			Organizations: do.MustInvoke[*organizationtokens.Module](i), Invitations: do.MustInvoke[*invitations.Module](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.Verification, error) {
		return signup.NewVerification(do.MustInvoke[*events.Bus](i), do.MustInvoke[*users.Module](i), do.MustInvoke[*users.Links](i),
			do.MustInvoke[*signup.Enrollment](i), do.MustInvoke[*signup.FirstProof](i),
			do.MustInvoke[*consentrecords.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.Naming, error) {
		return signup.NewNaming(do.MustInvoke[*events.Bus](i), signup.NamingModules{
			Users:          do.MustInvoke[*users.Module](i),
			Memberships:    do.MustInvoke[*memberships.Module](i),
			Organizations:  do.MustInvoke[*organizations.Module](i),
			DefaultSendCap: do.MustInvoke[*suspension.DefaultSendCap](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.OwnerCreation, error) {
		return signup.NewOwnerCreation(do.MustInvoke[*users.Module](i), do.MustInvoke[*credentials.Hasher](i), do.MustInvoke[*signup.Enrollment](i),
			do.MustInvoke[*signup.Naming](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.PendingSignup, error) {
		return signup.NewPendingSignup(do.MustInvoke[*users.Module](i), do.MustInvoke[*users.InvitedAccounts](i), do.MustInvoke[*users.Links](i),
			do.MustInvoke[*consentrecords.Module](i), do.MustInvoke[*signup.Enrollment](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*users.Requests, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return users.NewRequests(do.MustInvoke[*users.Module](i), do.MustInvoke[*users.Profile](i), do.MustInvoke[*throttle.Attempts](i),
			cfg.RequireEmailVerification, do.MustInvoke[SystemSender](i).EmailSender != nil, do.MustInvoke[*botcheck.Guard](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.ProviderSignIn, error) {
		return signup.NewProviderSignIn(signup.ProviderSignInDeps{
			Users: do.MustInvoke[*users.Module](i), Enrollment: do.MustInvoke[*signup.Enrollment](i),
			Proof: do.MustInvoke[*signup.FirstProof](i), Factors: do.MustInvoke[*secondfactors.Module](i),
			Entry: do.MustInvoke[*signup.ProviderEntry](i), Requests: do.MustInvoke[*users.Requests](i),
			Links: do.MustInvoke[*users.Links](i), Now: do.MustInvoke[Clock](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*signup.ProviderEntry, error) {
		return signup.NewProviderEntry(do.MustInvoke[*users.Profile](i), do.MustInvoke[*users.InvitedAccounts](i),
			do.MustInvoke[*signinprovider.Providers](i), do.MustInvoke[*invitations.Module](i),
			do.MustInvoke[*joinlinks.Module](i), do.MustInvoke[*signupitems.Module](i)), nil
	}),
	// Notice delivery (ADR 0105, a domain module of identity): what sphericon tells a User, a Member
	// or a Workspace's Owners on its own behalf when a domain event calls for it, and its send through
	// the System sender. It lies below the Contacts, which answer whether one it names is still there.
	do.Lazy(func(i do.Injector) (*noticedelivery.AccountNotices, error) {
		return noticedelivery.NewAccountNotices(do.MustInvoke[*ent.Client](i), do.MustInvoke[*users.Links](i), do.MustInvoke[*signinprovider.Providers](i), do.MustInvoke[*config.Config](i).AppURL), nil
	}),
	do.Lazy(func(i do.Injector) (*noticedelivery.Module, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return noticedelivery.New(noticedelivery.Deps{
			Bus:    do.MustInvoke[*events.Bus](i),
			Sender: do.MustInvoke[SystemSender](i).EmailSender, Contacts: noticeContacts{do.MustInvoke[*contacts.Module](i)}, Now: do.MustInvoke[Clock](i),
			Connections: noticeConnections{do.MustInvoke[*integrations.ConnectionNotices](i)},
			Client:      do.MustInvoke[*ent.Client](i), Accounts: do.MustInvoke[*noticedelivery.AccountNotices](i),
			Factors: do.MustInvoke[*secondfactors.Module](i), Tokens: do.MustInvoke[*apitokens.Module](i),
			Organizations: do.MustInvoke[*organizationtokens.Module](i),
			Workspaces:    do.MustInvoke[*workspaces.Module](i), Owners: do.MustInvoke[*memberships.Module](i),
			Invitations: do.MustInvoke[*invitations.Module](i),
			Config: noticedelivery.Config{
				AppURL:         cfg.AppURL,
				Support:        cfg.SupportEmail,
				TrackingTarget: do.MustInvoke[*trackingdomains.Module](i).Target(),
			},
		}), nil
	}),
	// The Sign-up survey is on only with an explicit switch and the `staff` license; the warning for
	// a switch without the license is logged here, once, at start.
	do.Lazy(func(i do.Injector) (*signupsurveyresponses.Module, error) {
		cfg := do.MustInvoke[*config.Config](i)
		enabled := signupsurveyresponses.Enabled(cfg.SignupSurvey, do.MustInvoke[EditionGrant](i).Has(instancestates.LicenseStaff), slog.Default())
		return signupsurveyresponses.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*users.Module](i), enabled), nil
	}),
	// The Join link (ADR 0317): its lookup by token takes the Unscoped, its token the cipher.
	do.Lazy(func(i do.Injector) (*joinlinks.Module, error) {
		return joinlinks.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*memberships.Module](i), do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Invitations (ADR 0102): their lookup by token takes the Unscoped.
	do.Lazy(func(i do.Injector) (*invitations.Module, error) {
		return invitations.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), invitations.Modules{
			Members:       do.MustInvoke[*memberships.Module](i),
			Organizations: do.MustInvoke[*organizations.Module](i),
			Keys:          do.MustInvoke[*idempotencykeys.Module](i),
		}, do.MustInvoke[Clock](i), do.MustInvoke[*config.Config](i).InvitationsPerOrganizationPerDay), nil
	}),
	do.Lazy(func(i do.Injector) (*secondfactors.Module, error) {
		return secondfactors.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[*users.Module](i),
			do.MustInvoke[*passkeys.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*secondfactors.SelfService, error) {
		return secondfactors.NewSelfService(do.MustInvoke[*secondfactors.Module](i), do.MustInvoke[*users.Profile](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*secondfactors.WorkspaceFactors, error) {
		return secondfactors.NewWorkspaceFactors(do.MustInvoke[*secondfactors.Module](i), do.MustInvoke[*memberships.Module](i)), nil
	}),
	// The admission of a request made on a User's session (ADR 0061): /ui's Access and the OAuth
	// consent's decision.
	do.Lazy(func(i do.Injector) (*admission.Module, error) {
		return admission.New(do.MustInvoke[*memberships.Module](i), do.MustInvoke[*secondfactors.Module](i)), nil
	}),
	// The User's Login (ADR 0020): the login module over the Users, their Second factors and
	// Passkeys, on the Users' Login throttle.
	do.Lazy(func(i do.Injector) (*userlogin.Module, error) {
		return userlogin.New(userlogin.Config{
			Users:               do.MustInvoke[*users.Module](i),
			SecondFactors:       do.MustInvoke[*secondfactors.Module](i),
			Passkeys:            do.MustInvoke[*passkeys.Module](i),
			Throttle:            do.MustInvoke[*throttle.Attempts](i).For(throttle.KindLogin),
			Links:               do.MustInvoke[*users.Links](i),
			Passwords:           do.MustInvoke[*credentials.Hasher](i),
			Challenges:          do.MustInvoke[*authtoken.Signer](i),
			Now:                 do.MustInvoke[Clock](i),
			RequireVerification: do.MustInvoke[*config.Config](i).RequireEmailVerification,
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*passkeys.Module, error) {
		cfg := do.MustInvoke[*config.Config](i)
		party, err := passkeys.NewRelyingParty(cfg.AppURL.String(), cfg.JWTSecret)
		if err != nil {
			return nil, err
		}
		return passkeys.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*users.Module](i), do.MustInvoke[*users.Profile](i), party, do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*downloadlinks.Module, error) {
		return downloadlinks.New(do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*eventsources.Module, error) {
		catalog := do.MustInvoke[*providercatalog.Module](i)
		return eventsources.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i), func(ctx context.Context, platform eventsources.Platform) error {
			return catalog.RequireEventSource(ctx, providers.ID(platform))
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*joindomains.Module, error) {
		return joindomains.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[domainname.TXTLookup](i), do.MustInvoke[Clock](i)), nil
	}),
	// OAuth 2.1 for MCP connectors (ADR 0016).
	do.Lazy(func(i do.Injector) (*oauthclients.Module, error) {
		return oauthclients.New(oauthclients.Deps{
			Client: do.MustInvoke[*ent.Client](i), Bus: do.MustInvoke[*events.Bus](i), Fetcher: do.MustInvoke[OAuthFetcher](i).Doer,
			Admit: do.MustInvoke[*admission.Module](i), Profile: do.MustInvoke[*users.Profile](i),
			Issuer: do.MustInvoke[*config.Config](i).AppURL, Now: do.MustInvoke[Clock](i),
			Organizations: do.MustInvoke[*organizations.Module](i),
		}), nil
	}),
	// The tokens whose request names no Workspace yet: an Agent connection the token endpoint exchanges a
	// code or a refresh token for.
	do.Lazy(func(i do.Injector) (*apitokens.Module, error) {
		return apitokens.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*oauthclients.Module](i),
			do.MustInvoke[*admission.Module](i), do.MustInvoke[*users.Profile](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Instance's first token, minted by its bootstrap token (ADR 0373).
	do.Lazy(func(i do.Injector) (*apitokens.Bootstrap, error) {
		return apitokens.NewBootstrap(do.MustInvoke[*events.Bus](i), do.MustInvoke[*workspaces.Module](i), do.MustInvoke[*config.Config](i).BootstrapToken), nil
	}),
	// The Idempotency-Keys of the external API (ADR 0222).
	do.Lazy(func(i do.Injector) (*idempotencykeys.Module, error) {
		return idempotencykeys.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Sign-in providers the Instance enabled (ADR 0048).
	do.Lazy(func(i do.Injector) (*signinprovider.Providers, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return signinprovider.New(
			signinprovider.Config{Credentials: cfg.Signin, AppURL: cfg.AppURL, Endpoints: do.MustInvoke[SigninEndpoints](i)},
			httptelemetry.New(httptelemetry.WithTimeout(signinprovider.ProviderTimeout)),
			signinprovider.NewFlowCodec(cfg.JWTSecret, do.MustInvoke[Clock](i)),
		), nil
	}),
)

// contactsPackage provides the contacts context: the audience, its consent and its Orders.
var contactsPackage = do.Package(
	// The chats' side of the Bindings: Outbound send unbinds a chat Telegram no longer reaches, the
	// Ingest hook binds and reads them, the erasure of a Contact reads them, and the jobs prune their
	// Start tokens.
	do.Lazy(func(i do.Injector) (*bindings.Chats, error) {
		return bindings.NewChats(do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	// The owners' side of the Bindings, on every Channel: the identification of a Contact hands a
	// Visitor's Bindings over to it.
	do.Lazy(func(i do.Injector) (*bindings.Owners, error) {
		return bindings.NewOwners(do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*orders.Module, error) {
		return orders.New(do.MustInvoke[*workspaces.Module](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*orders.Revenues, error) {
		return orders.NewRevenues(do.MustInvoke[*events.Bus](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*segments.Module, error) {
		return segments.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*condition.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*workspaceresults.Module, error) {
		return workspaceresults.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*condition.Module](i),
			do.MustInvoke[*orders.Module](i), do.MustInvoke[*orders.Revenues](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*adspend.Module, error) {
		return adspend.New(do.MustInvoke[*events.Bus](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*adspendreadings.Module, error) {
		return adspendreadings.New(adspendreadings.Deps{
			Bus: do.MustInvoke[*events.Bus](i), Now: do.MustInvoke[Clock](i), Connections: do.MustInvoke[*connections.Module](i),
			Catalog: do.MustInvoke[*providercatalog.Module](i), Spend: do.MustInvoke[*adspend.Module](i),
			Executor: do.MustInvoke[providerexecutor.Providers](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*topics.Module, error) {
		return topics.New(do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contactsexport.Module, error) {
		return contactsexport.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*segments.Module](i), eligibility.New(),
			do.MustInvoke[*downloadlinks.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contacts.Module, error) {
		return contacts.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*tags.Module](i),
			do.MustInvoke[*confirmations.Module](i), do.MustInvoke[*unsubscribes.Module](i), do.MustInvoke[addresscheck.Resolver](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contacts.Intake, error) {
		return contacts.NewIntake(do.MustInvoke[*contacts.Module](i), do.MustInvoke[*engagementtracking.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contactimports.Reports, error) {
		return contactimports.NewReports(do.MustInvoke[*contactimports.Module](i), do.MustInvoke[*downloadlinks.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*bulkerasure.Module, error) {
		return bulkerasure.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*segments.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contactimports.Module, error) {
		return contactimports.New(do.MustInvoke[*events.Bus](i), contactimports.ImportOwners{
			Contacts:     do.MustInvoke[*contacts.Intake](i),
			Members:      do.MustInvoke[*memberships.Module](i),
			Stops:        do.MustInvoke[*channelstop.Module](i),
			Topics:       do.MustInvoke[*topics.Module](i),
			Suppressions: do.MustInvoke[*suppressions.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
	// The storage of the image library (SPHERICON_BLOB_URL), a seam of the tests.
	do.Lazy(func(i do.Injector) (Storage, error) {
		cfg := do.MustInvoke[*config.Config](i)
		bucket, err := blobstore.Open(context.Background(), cfg.BlobURL, cfg.Replicas)
		return Storage{Bucket: bucket}, err
	}),
	do.Lazy(func(i do.Injector) (*images.Module, error) {
		return images.New(do.MustInvoke[Storage](i).Bucket, do.MustInvoke[*config.Config](i).BodyLimits.Image), nil
	}),
	do.Lazy(func(i do.Injector) (*imageupload.UseCase, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return imageupload.New(do.MustInvoke[*images.Module](i), do.MustInvoke[*trackingdomains.Module](i), cfg.LinkOrigin(), cfg.MediaURL), nil
	}),
	do.Lazy(func(i do.Injector) (*visitors.Module, error) {
		return visitors.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*orders.Module](i), do.MustInvoke[*contactsources.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contactsources.Module, error) {
		return contactsources.New(do.MustInvoke[*events.Bus](i), contactlock.New(), do.MustInvoke[Clock](i)), nil
	}),
	// The consent of the Destinations: the opt-outs, the Suppressions, the Confirmations, the
	// Engagement tracking consent and the Channel stops, which write their rows (ADR 0102). The
	// opt-outs, the Confirmations and the Channel stops are the bus's (consentBus).
	do.Lazy(func(i do.Injector) (*unsubscribes.Module, error) {
		return do.MustInvoke[*consentBus](i).unsubscribes, nil
	}),
	do.Lazy(func(i do.Injector) (*unsubscribes.Returns, error) {
		return unsubscribes.NewReturns(do.MustInvoke[*unsubscribes.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*suppressions.Module, error) {
		return suppressions.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*confirmations.Module, error) {
		return do.MustInvoke[*consentBus](i).confirmations, nil
	}),
	do.Lazy(func(i do.Injector) (*engagementtracking.Module, error) {
		return engagementtracking.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contactconsent.Module, error) {
		return contactconsent.New(eligibility.New(), do.MustInvoke[*engagementtracking.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*channelstop.Module, error) {
		return do.MustInvoke[*consentBus](i).stops, nil
	}),
	do.Lazy(func(do.Injector) (*tags.Module, error) {
		return tags.New(), nil
	}),
	// The Identity secret and the check of an Identity token (ADR 0171).
	do.Lazy(func(i do.Injector) (*identitytokens.Module, error) {
		return identitytokens.New(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*eventrecording.Module, error) {
		policy := eventrecording.LivePolicy{Window: do.MustInvoke[*config.Config](i).EventLiveWindow, Now: do.MustInvoke[Clock](i)}
		return eventrecording.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[*orders.Module](i), do.MustInvoke[*visitors.Module](i), policy), nil
	}),
)

// contentPackage provides the content context: Templates and Brand kits.
var contentPackage = do.Package(
	do.Lazy(func(do.Injector) (*emailtemplates.Module, error) {
		return emailtemplates.New(), nil
	}),
	// The views answer a save with its lint, for the surfaces whose contract shows it.
	do.Lazy(func(i do.Injector) (*emailtemplates.Views, error) {
		return emailtemplates.NewViews(do.MustInvoke[*emailtemplates.Module](i)), nil
	}),
)

// sendingPackage provides the sending context: Integrations, Outbound send, the domains it
// sends and tracks on, and its limits.
var sendingPackage = do.Package(
	// The handler that passes a callback to its adapter's VerifyCallback (ADR 0254, ADR 0319).
	do.Lazy(func(i do.Injector) (*inboundhandler.Handler, error) {
		return inboundhandler.New(do.MustInvoke[providerexecutor.Providers](i)), nil
	}),
	// The Test inbox keeps its messages here; the resolver binds it to a Workspace and an
	// Integration, and the site API reads it.
	do.Lazy(func(i do.Injector) (*capturedmessages.Module, error) {
		return capturedmessages.New(do.MustInvoke[*config.Config](i).TestInboxMaxMessages, do.MustInvoke[Clock](i)), nil
	}),
	// The count of the Link clicks the Broadcast and Automation reports and the Clicks by link
	// report share.
	do.Lazy(func(do.Injector) (*linkclick.Module, error) {
		return linkclick.New(), nil
	}),
	// What Outbound send sends a Workspace's mail through.
	do.Lazy(func(i do.Injector) (outboundmessages.Senders, error) {
		return do.MustInvoke[*messaging.Resolver](i), nil
	}),
	// A Workspace's freezes on the send chokepoint (ADR 0009, 0015): one module for the send path and
	// every read of a hold. Staff holds count only with the `staff` license: without one, or once it
	// has expired at a restart (ADR 0035), the rows stay and freeze nothing. Deletion and suspension
	// always count.
	do.Lazy(func(i do.Injector) (*holds.Holds, error) {
		staff := do.MustInvoke[EditionGrant](i).Has(instancestates.LicenseStaff)
		return holds.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*organizations.Module](i), func() bool { return staff }, do.MustInvoke[Clock](i)), nil
	}),
	// The Workspaces' Tracking domains (ADR 0071): their CNAMEs are checked against the configured
	// edge host, and the feature is off while SPHERICON_TRACKING_CNAME_TARGET is unset (ADR 0038).
	do.Lazy(func(i do.Injector) (*trackingdomains.Module, error) {
		cfg := do.MustInvoke[*config.Config](i)
		client := do.MustInvoke[*scoped.Unscoped](i)
		var checker *trackingdomains.Checker
		if cfg.TrackingCNAMETarget != "" {
			checker = &trackingdomains.Checker{
				Lookup: dnsResolver(cfg.DNSAddr).LookupCNAME,
				// The same TXT lookup as the other domain proofs, and its seam.
				TXT:    do.MustInvoke[domainname.TXTLookup](i),
				Target: cfg.TrackingCNAMETarget,
				// The SSRF-guarded client: a customer's DNS names the host the probe dials.
				HTTP:   webhook.NewClientAllowing(trackingProbeTimeout, cfg.TrackingProbeAllow()),
				Secret: cfg.JWTSecret,
			}
		}
		return trackingdomains.New(client, do.MustInvoke[*events.Bus](i), trackingdomains.Config{
			Checker:  checker,
			OwnHosts: cfg.OwnHosts(),
			Now:      do.MustInvoke[Clock](i),
		}), nil
	}),
	// The Instance’s token authority shares signing secrets and the Tink keyset across surfaces.
	do.Lazy(func(i do.Injector) (*messagetoken.Tracker, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return messagetoken.New(do.MustInvoke[*secrets.Cipher](i), cfg.JWTSecret, cfg.LinkOrigin(), do.MustInvoke[Clock](i), cfg.JWTVerifySecrets()...), nil
	}),
	// Apple's published Private Relay list, which the refresh job reads.
	do.Lazy(func(do.Injector) (privaterelayranges.Source, error) {
		return privaterelayranges.NewHTTPSource(privaterelayranges.RangesURL, httptelemetry.New(httptelemetry.WithTimeout(privaterelayranges.FetchTimeout))), nil
	}),
	// Machine engagement (ADR 0053): the detector tracking judges hits by and the refresh job
	// keeps current.
	do.Lazy(func(i do.Injector) (*privaterelayranges.Detector, error) {
		return privaterelayranges.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[privaterelayranges.Source](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Mailbox providers of the recipient domains (ADR 0185), looked up by their jobs through the
	// host's resolver, the one the Contact intake's address check reads.
	do.Lazy(func(i do.Injector) (*mailboxproviders.Module, error) {
		return mailboxproviders.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[addresscheck.Resolver](i).LookupMX,
			do.MustInvoke[Clock](i)), nil
	}),
	// The split of the email messages by the Mailbox provider of their recipient domain (ADR 0185),
	// which the Deliverability report reads.
	do.Lazy(func(do.Injector) (*mailboxproviders.Split, error) {
		return mailboxproviders.NewSplit(), nil
	}),
	// Whether the Instance has Send caps (ADR 0067): the saas Mode has them. It is decided here,
	// once, and every module that enforces, shows or sets a Send cap takes this one value.
	do.Lazy(func(i do.Injector) (providerlimit.SendCaps, error) {
		return providerlimit.SendCaps(do.MustInvoke[*config.Config](i).Mode.SaaS()), nil
	}),
	// Whether the Instance asks a Workspace for a Consent statement before its marketing email is
	// armed (ADR 0268): the saas Mode does. It is decided here, once, and every module that decides
	// whether the statement is required takes this one value.
	do.Lazy(func(i do.Injector) (workspaces.ConsentAsked, error) {
		return workspaces.ConsentAsked(do.MustInvoke[*config.Config](i).Mode.SaaS()), nil
	}),
	// The Provider limit's reads (ADR 0067): an Integration's 24-hour usage and what its
	// limits count, at the Instance clock.
	do.Lazy(func(i do.Injector) (*providerlimit.Module, error) {
		return providerlimit.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Frequency cap (ADR 0137, ADR 0178): the lock and the count every marketing claim is written
	// under.
	do.Lazy(func(i do.Injector) (*frequencycap.Module, error) {
		return frequencycap.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Workspace's sending rules (ADR 0134, ADR 0137), the caps and windows of their owners read
	// and replaced as one setting on the Workspace's revision.
	do.Lazy(func(i do.Injector) (*sendingrules.Module, error) {
		return sendingrules.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*workspaces.Module](i),
			do.MustInvoke[*frequencycap.Module](i), sendingwindow.New()), nil
	}),
	// The Workspace's Control group as a setting (ADR 0163).
	do.Lazy(func(i do.Injector) (*eligibility.ControlGroups, error) {
		return eligibility.NewControlGroups(do.MustInvoke[*events.Bus](i), do.MustInvoke[*workspaces.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*outboundmessages.Routing, error) {
		resolver := do.MustInvoke[*messaging.Resolver](i)
		return outboundmessages.NewRouting(do.MustInvoke[outboundmessages.Senders](i), resolver, resolver,
			do.MustInvoke[*integrations.Module](i), do.MustInvoke[*sendingdomains.Module](i), do.MustInvoke[*integrations.Standing](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*outboundmessages.Links, error) {
		return outboundmessages.NewLinks(do.MustInvoke[*messagetoken.Tracker](i), do.MustInvoke[*trackingdomains.Module](i), do.MustInvoke[*integrations.StartLinks](i)), nil
	}),
	// A send waits for its slot on the process's clock (nil); the tests, whose clock stands, do not.
	do.Lazy(func(do.Injector) (outboundmessages.SlotWait, error) {
		return nil, nil
	}),
	do.Lazy(func(i do.Injector) (*outboundmessages.Claims, error) {
		return outboundmessages.NewClaims(do.MustInvoke[*events.Bus](i), do.MustInvoke[*frequencycap.Module](i),
			do.MustInvoke[*providerlimit.Module](i), outboundmessages.Config{SendCaps: do.MustInvoke[providerlimit.SendCaps](i), Wait: do.MustInvoke[outboundmessages.SlotWait](i)},
			do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*outboundmessages.Recipients, error) {
		return outboundmessages.NewRecipients(do.MustInvoke[*contacts.Module](i), do.MustInvoke[*bindings.Chats](i),
			do.MustInvoke[*engagementtracking.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*outboundmessages.TestDelivery, error) {
		return outboundmessages.NewTestDelivery(do.MustInvoke[SystemSender](i).EmailSender, do.MustInvoke[*throttle.Attempts](i),
			do.MustInvoke[*users.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*outboundmessages.WorkspacePolicy, error) {
		return outboundmessages.NewWorkspacePolicy(do.MustInvoke[*holds.Holds](i), do.MustInvoke[*workspaces.Module](i),
			do.MustInvoke[workspaces.ConsentAsked](i), do.MustInvoke[*config.Config](i).Mode.SaaS()), nil
	}),
	// The Outbound send module (ADR 0015): one place a message leaves sphericon on a Workspace's
	// behalf, for every send surface.
	do.Lazy(func(i do.Injector) (*outboundmessages.Module, error) {
		return outboundmessages.New(do.MustInvoke[*outboundmessages.Routing](i), do.MustInvoke[*outboundmessages.Links](i),
			do.MustInvoke[*outboundmessages.Claims](i), do.MustInvoke[*outboundmessages.Recipients](i),
			do.MustInvoke[*outboundmessages.TestDelivery](i), do.MustInvoke[*outboundmessages.WorkspacePolicy](i)), nil
	}),
	// The Confirmation requests (ADR 0013): their limit is the throttle's, their emails the
	// Outbound send's.
	do.Lazy(func(i do.Injector) (*preferencerequests.Module, error) {
		return preferencerequests.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*throttle.Attempts](i),
			do.MustInvoke[*outboundmessages.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*confirmationrequests.Module, error) {
		return confirmationrequests.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*throttle.Attempts](i),
			do.MustInvoke[*outboundmessages.Module](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[*unsubscribes.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*preferenceactions.Module, error) {
		return preferenceactions.New(do.MustInvoke[*integrations.Module](i), do.MustInvoke[*engagementtracking.Module](i),
			do.MustInvoke[*preferencerequests.Module](i), do.MustInvoke[*confirmationrequests.Module](i), do.MustInvoke[*unsubscribes.Returns](i), do.MustInvoke[*outboundmessages.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*providercatalog.Module, error) {
		catalog := providercatalog.New(do.MustInvoke[providerexecutor.Providers](i))
		cfg := do.MustInvoke[*config.Config](i)
		apps := make(map[providers.ID]providercatalog.OAuthApp, len(cfg.ProviderOAuthApps))
		for providerID, app := range cfg.ProviderOAuthApps {
			apps[providerID] = providercatalog.OAuthApp{
				ClientID: app.ClientID, ClientSecret: app.ClientSecret,
				RedirectURI: pagelinks.OauthProvider().On(cfg.AppURL),
			}
		}
		catalog.ConfigureOAuth(apps)
		return catalog, nil
	}),
	do.Lazy(func(i do.Injector) (*connections.Withdrawal, error) {
		return connections.NewWithdrawal(do.MustInvoke[*scoped.Unscoped](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*connectionsubscribers.Module, error) {
		return connectionsubscribers.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*connections.Module, error) {
		return connections.New(connections.Deps{
			Cipher: do.MustInvoke[*secrets.Cipher](i), Catalog: do.MustInvoke[*providercatalog.Module](i),
			Bus: do.MustInvoke[*events.Bus](i), Now: do.MustInvoke[Clock](i), IngestURL: do.MustInvoke[*config.Config](i).IngestOrigin(),
			Executor: do.MustInvoke[providerexecutor.Providers](i), Limits: do.MustInvoke[*providerlimit.Module](i),
			Records: syncedrecords.New(do.MustInvoke[*contacts.Intake](i), do.MustInvoke[*eventrecording.Module](i),
				do.MustInvoke[*channelstop.Module](i), do.MustInvoke[*connectionsubscribers.Module](i), do.MustInvoke[Clock](i)),
			Deliveries: do.MustInvoke[*businesseventdeliveries.Module](i), Orders: do.MustInvoke[*orders.Module](i),
			Subscribers: do.MustInvoke[*connectionsubscribers.Module](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*integrations.Module, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return integrations.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*secrets.Cipher](i),
			do.MustInvoke[*connections.Module](i), do.MustInvoke[*providercatalog.Module](i), do.MustInvoke[Clock](i),
			integrations.Config{Hooks: do.MustInvoke[providerexecutor.Providers](i), IngestURL: cfg.IngestOrigin()}), nil
	}),
	do.Lazy(func(i do.Injector) (*integrations.Ingest, error) {
		return integrations.NewIngest(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[*inboundhandler.Handler](i),
			do.MustInvoke[*connections.Module](i), do.MustInvoke[providerexecutor.Providers](i), do.MustInvoke[Clock](i),
			integrations.IngestConfig{Confirm: do.MustInvoke[integrations.Confirmer](i), IngestURL: do.MustInvoke[*config.Config](i).IngestOrigin()}), nil
	}),
	do.Lazy(func(i do.Injector) (*integrations.EmailProvider, error) {
		return integrations.NewEmailProvider(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[*messaging.Resolver](i),
			do.MustInvoke[*connections.Module](i), do.MustInvoke[*providercatalog.Module](i),
			do.MustInvoke[*integrations.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*integrations.Attention, error) {
		return integrations.NewAttention(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[*providercatalog.Module](i),
			do.MustInvoke[*providerlimit.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*integrations.StartLinks, error) {
		return integrations.NewStartLinks(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[*bindings.Chats](i)), nil
	}),
	// The record of a provider's refusal of a Connection's credentials, which Outbound send
	// writes.
	do.Lazy(func(i do.Injector) (*integrations.Standing, error) {
		return integrations.NewStanding(do.MustInvoke[*connections.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*integrations.ConnectionNotices, error) {
		return integrations.NewConnectionNotices(do.MustInvoke[*connections.Module](i), do.MustInvoke[*integrations.Attention](i), do.MustInvoke[*providercatalog.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*sendingdomains.RecheckSchedule, error) {
		return sendingdomains.NewRecheckSchedule(do.MustInvoke[*scoped.Unscoped](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*sendingdomains.Module, error) {
		return sendingdomains.New(sendingdomains.Deps{
			Bus: do.MustInvoke[*events.Bus](i), Cipher: do.MustInvoke[*secrets.Cipher](i),
			LookupTXT: do.MustInvoke[domainname.TXTLookup](i), LookupMX: do.MustInvoke[domainname.MXLookup](i),
			Integrations: do.MustInvoke[*integrations.EmailProvider](i),
			AdviceFloor:  do.MustInvoke[*config.Config](i).MailstreamAdviceFloor, Now: do.MustInvoke[Clock](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*callbackinterpretation.Module, error) {
		return callbackinterpretation.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*integrations.Ingest](i),
			do.MustInvoke[*outboundmessages.Module](i), do.MustInvoke[*bindings.Chats](i),
			do.MustInvoke[*contacts.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Callback interpretation behind the Ingest hook, a sending module (ADR 0112): it resolves
	// an ingest key to its Integration and Workspace before any scope exists, so it holds the raw
	// client.
	do.Lazy(func(i do.Injector) (*callbackinterpretation.Receiver, error) {
		return callbackinterpretation.NewReceiver(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*integrations.Ingest](i),
			do.MustInvoke[*callbackinterpretation.Module](i), do.MustInvoke[Clock](i), do.MustInvoke[providerexecutor.Providers](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*businesseventdeliveries.Module, error) {
		return businesseventdeliveries.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i), do.MustInvoke[*secrets.Cipher](i)), nil
	}),
	// The intake of Business events finds the Connection a callback names before any scope exists, so it
	// holds the raw client as well.
	do.Lazy(func(i do.Injector) (*businesseventintake.Module, error) {
		return businesseventintake.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*businesseventdeliveries.Module](i),
			do.MustInvoke[*connections.Module](i), do.MustInvoke[*eventrecording.Module](i), do.MustInvoke[providerexecutor.Providers](i)), nil
	}),
	// The opens and clicks of the Outbound messages (ADR 0053): a token names a message before any
	// scope exists, so it holds the Unscoped.
	do.Lazy(func(i do.Injector) (*engagement.Recorder, error) {
		return engagement.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*messagetoken.Tracker](i), do.MustInvoke[*engagement.Recording](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*engagement.Recording, error) {
		return engagement.NewRecording(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[*engagementtracking.Module](i),
			do.MustInvoke[*privaterelayranges.Detector](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*reputation.Module, error) {
		return reputation.New(do.MustInvoke[*config.Config](i).ComplaintRateFloor, do.MustInvoke[Clock](i)), nil
	}),
)

// orchestrationPackage provides the orchestration context: Broadcasts, Automations, Rules and
// Webhooks.
var orchestrationPackage = do.Package(
	// The Removal check every removal of a row others may hold runs first (ADR 0049, ADR 0099); it
	// reads the From an Integration sends with from the resolver a send builds its sender with, and
	// the one an Integration keeps from the Integrations while its account cannot send.
	do.Lazy(func(i do.Injector) (*removalcheck.Module, error) {
		return removalcheck.New(do.MustInvoke[*messaging.Resolver](i), do.MustInvoke[*integrations.Module](i)), nil
	}),
	// The Needs attention observation: the items the webhooks diff.
	do.Lazy(func(i do.Injector) (*attentionobservation.Module, error) {
		return attentionobservation.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	// One gate for the jobs that call a customer's receiver, so that a refusal heard by one of them
	// holds back the others (ADR 0416).
	do.Lazy(func(i do.Injector) (*httpcall.Receivers, error) {
		return httpcall.NewReceivers(do.MustInvoke[Clock](i)), nil
	}),
	// Webhooks, the one module of the test sends and of the delivery worker: the audit.entry rule
	// asks the Edition whether the license is active.
	// The creation and the edit of an endpoint, which drop the Needs attention observation of a Workspace
	// nobody subscribes to before they may begin a subscription (ADR 0187).
	do.Lazy(func(i do.Injector) (*webhookendpointediting.UseCase, error) {
		return webhookendpointediting.New(do.MustInvoke[*webhookendpoints.Module](i), do.MustInvoke[*attentionobservation.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*webhookendpoints.Module, error) {
		return webhookendpoints.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[EditionParts](i).Audit, do.MustInvoke[DeliveryClient](i).Doer,
			do.MustInvoke[*httpcall.Receivers](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Known hosts (ADR 0132): every Workspace knows the Instance's host, the host of its links and
	// pictures, and the media host, when the operator set one.
	do.Lazy(func(i do.Injector) (*knownhosts.Module, error) {
		cfg := do.MustInvoke[*config.Config](i)
		own := []origin.Origin{cfg.AppURL, cfg.LinkOrigin()}
		if cfg.MediaURL != "" {
			own = append(own, cfg.MediaURL)
		}
		return knownhosts.New(own...), nil
	}),
	do.Lazy(func(i do.Injector) (*onsiteforms.Module, error) {
		return onsiteforms.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*knownhosts.Module](i), do.MustInvoke[*segments.Module](i), do.MustInvoke[*orders.Revenues](i), do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*onsiteforms.SubmissionConfirmations, error) {
		return onsiteforms.NewSubmissionConfirmations(do.MustInvoke[*confirmations.Module](i), do.MustInvoke[*confirmationrequests.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*onsiteforms.Submissions, error) {
		return onsiteforms.NewSubmissions(do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[*visitors.Module](i), do.MustInvoke[*onsiteforms.SubmissionConfirmations](i), do.MustInvoke[*config.Config](i).JWTSecret, do.MustInvoke[Clock](i)), nil
	}),
	// A series' feed is read through the client that calls a Member's Webhooks, which reaches no private
	// address (ADR 0135).
	do.Lazy(func(i do.Injector) (*series.Module, error) {
		return series.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*broadcasts.Module](i), do.MustInvoke[*knownhosts.Module](i),
			do.MustInvoke[*segments.Module](i), feedreader.New(do.MustInvoke[DeliveryClient](i).Doer), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*series.Occurrences, error) {
		return series.NewOccurrences(do.MustInvoke[*broadcasts.Views](i)), nil
	}),
	// Publish asks the Send route of Outbound send whether the email steps can send.
	do.Lazy(func(i do.Injector) (*automations.Module, error) {
		return automations.New(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*outboundmessages.Module](i),
			do.MustInvoke[*automations.DefinitionChecks](i), do.MustInvoke[*knownhosts.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*condition.Module, error) {
		sets := do.MustInvoke[EditionParts](i).EventSets
		if sets == nil {
			sets = condition.CoreSets
		}
		return condition.NewReadingSets(do.MustInvoke[Clock](i), sets), nil
	}),
	do.Lazy(func(i do.Injector) (*automations.DefinitionChecks, error) {
		return automations.NewDefinitionChecks(do.MustInvoke[*rules.Module](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[*notifies.Module](i), do.MustInvoke[*condition.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*automations.Reports, error) {
		return automations.NewReports(automations.ReportSources{
			Clicks:   do.MustInvoke[*linkclick.Module](i),
			Revenues: do.MustInvoke[*orders.Revenues](i),
			Results:  do.MustInvoke[*workspaceresults.Module](i),
		}, do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	// The views answer with the lint of an Automation's email steps, for the surfaces whose contract
	// shows it; they lint through the Templates' lint of a message without a save.
	do.Lazy(func(i do.Injector) (*automations.Views, error) {
		return automations.NewViews(do.MustInvoke[*automations.Module](i)), nil
	}),
	// The Notify of a Rule's Action and, later, an Automation's Step: it asks whether the Instance
	// has a System sender and how many Notifies a Workspace may queue in an hour.
	do.Lazy(func(i do.Injector) (*notifies.Module, error) {
		return notifies.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*memberships.Module](i), do.MustInvoke[Clock](i), do.MustInvoke[*config.Config](i).NotifyCapPerHour,
			do.MustInvoke[SystemSender](i).EmailSender != nil), nil
	}),
	do.Lazy(func(i do.Injector) (*rules.Module, error) {
		return rules.New(do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i),
			do.MustInvoke[*knownhosts.Module](i), do.MustInvoke[*notifies.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*rules.HTTPExecution, error) {
		return rules.NewHTTPExecution(do.MustInvoke[*rules.Module](i), do.MustInvoke[DeliveryClient](i).Doer, do.MustInvoke[*httpcall.Receivers](i)), nil
	}),
	// The steps of the Enrollments (the run_step and http_step jobs): a send is fenced against an
	// exit of its Enrollment on the Unscoped.
	do.Lazy(func(i do.Injector) (*automations.StepExecution, error) {
		return automations.NewStepExecution(do.MustInvoke[*events.Bus](i), do.MustInvoke[*outboundmessages.Module](i), do.MustInvoke[*automations.StepEffects](i),
			automations.FenceOn(do.MustInvoke[*scoped.Unscoped](i)), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*automations.StepEffects, error) {
		return automations.NewStepEffects(do.MustInvoke[*contacts.Module](i), do.MustInvoke[*notifies.Module](i),
			jobs.RuleOptOuter(do.MustInvoke[*unsubscriberecording.Hand](i))), nil
	}),
	do.Lazy(func(i do.Injector) (*automations.HTTPStepExecution, error) {
		return automations.NewHTTPStepExecution(do.MustInvoke[*automations.StepExecution](i), do.MustInvoke[*secrets.Cipher](i), do.MustInvoke[DeliveryClient](i).Doer,
			do.MustInvoke[*httpcall.Receivers](i)), nil
	}),
	// The broadcasts module claims a Broadcast and queues its send job on the bus's transaction;
	// Schedule and the progress estimate ask the Send route of Outbound send.
	do.Lazy(func(i do.Injector) (*broadcasts.Module, error) {
		return broadcasts.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*outboundmessages.Module](i), do.MustInvoke[*condition.Module](i),
			broadcasts.ArmingOwners{Hosts: do.MustInvoke[*knownhosts.Module](i), Rates: do.MustInvoke[*reputation.Module](i), Segments: do.MustInvoke[*segments.Module](i)}, do.MustInvoke[Clock](i)), nil
	}),
	// The views answer with a Broadcast's figures, Progress and lint, for the surfaces whose contract
	// shows them.
	do.Lazy(func(i do.Injector) (*broadcasts.Views, error) {
		return broadcasts.NewViews(do.MustInvoke[*broadcasts.Module](i), do.MustInvoke[*linkclick.Module](i), do.MustInvoke[*orders.Revenues](i),
			do.MustInvoke[*workspaceresults.Module](i)), nil
	}),
	// The delivery plans, paces and sends a Broadcast through Outbound send; it queues a few recipient jobs of
	// each sending account at a time (ADR 0398).
	do.Lazy(func(i do.Injector) (*broadcasts.Delivery, error) {
		return broadcasts.NewDelivery(do.MustInvoke[*events.Bus](i), do.MustInvoke[*outboundmessages.Module](i), do.MustInvoke[*condition.Module](i), do.MustInvoke[*segments.Module](i), do.MustInvoke[Clock](i)), nil
	}),
)

// insightsPackage provides the insights context: the reports and the Audit log.
var insightsPackage = do.Package(
	do.Lazy(func(i do.Injector) (*setupchecklist.Module, error) {
		return setupchecklist.New(do.MustInvoke[*workspaces.Module](i), do.MustInvoke[*outboundmessages.Module](i)), nil
	}),
	// The Audit log the surfaces read (ADR 0022), over the Edition's reader: refused as
	// unlicensed when the License lacks it.
	do.Lazy(func(i do.Injector) (*auditlog.Log, error) {
		return auditlog.New(do.MustInvoke[EditionParts](i).Audit, do.MustInvoke[*workspaces.Module](i)), nil
	}),
	// The Analytics store's removals and their pruning (ADR 0347).
	do.Lazy(func(i do.Injector) (*analyticsstore.Pruner, error) {
		return analyticsstore.NewPruner(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*warehousefeeds.Module, error) {
		return warehousefeeds.New(warehousefeeds.Deps{
			Bus: do.MustInvoke[*events.Bus](i), Now: do.MustInvoke[Clock](i), Connections: do.MustInvoke[*connections.Module](i),
			Catalog: do.MustInvoke[*providercatalog.Module](i), Removals: analyticsstore.NewRemovals(do.MustInvoke[*scoped.Unscoped](i)),
			Executor: do.MustInvoke[providerexecutor.Providers](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*analyticsstore.Module, error) {
		return analyticsstore.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
)

// instancePackage provides the instance context: the Instance state and its audit log.
var instancePackage = do.Package(
	// The Instance audit log (ADR 0070), over the raw client: the Staff member's changes of the
	// Instance's own settings and of the Sign-up items.
	do.Lazy(func(i do.Injector) (*instanceauditentries.Log, error) {
		return instanceauditentries.New(do.MustInvoke[*ent.Client](i)), nil
	}),
	// The Instance state (ADR 0032), set by a Staff member in the Staff console (ADR 0063), over the raw
	// client, with its Release check (a daily job, the line at start and the banner of an owner)
	// and its Telemetry report (previewed in the Staff console and sent by a periodic job).
	do.Lazy(func(i do.Injector) (instancestates.Environment, error) {
		cfg := do.MustInvoke[*config.Config](i)
		grant := do.MustInvoke[EditionGrant](i)
		return instancestates.EnvironmentOf(cfg, do.MustInvoke[buildinfo.Info](i), grant.LapsedAt, grant.Features), nil
	}),
	do.Lazy(func(i do.Injector) (*instancestates.Settings, error) {
		return instancestates.NewSettings(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[instancestates.Environment](i), do.MustInvoke[Clock](i),
			do.MustInvoke[*suspension.DefaultSendCap](i), do.MustInvoke[*signupswitch.Module](i), do.MustInvoke[*instanceauditentries.Log](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*instancestates.EncryptionKey, error) {
		return instancestates.NewEncryptionKey(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*secrets.Cipher](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*instancestates.Releases, error) {
		source, err := releasehost.NewGitHub(do.MustInvoke[*config.Config](i).GitHubAPIURL)
		if err != nil {
			return nil, err
		}
		return instancestates.NewReleases(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[instancestates.Environment](i),
			do.MustInvoke[Clock](i), source, slog.Default()), nil
	}),
	do.Lazy(func(i do.Injector) (*instancestates.Telemetry, error) {
		receiver, err := instancestates.NewTelemetryReceiver(config.TelemetryReceiverURL, httptelemetry.New())
		if err != nil {
			return nil, err
		}
		host := instancestates.HostOf(do.MustInvoke[buildinfo.Info](i).Version, do.MustInvoke[EditionGrant](i).Licensed)
		return instancestates.NewTelemetry(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[instancestates.Environment](i),
			do.MustInvoke[Clock](i), host, receiver, slog.Default()), nil
	}),
	do.Lazy(func(i do.Injector) (*instancestates.Activity, error) {
		return instancestates.NewActivity(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[Clock](i), do.MustInvoke[*instanceauditentries.Log](i)), nil
	}),
)

// usecasePackage provides the use cases (ADR 0111), each over the modules it coordinates.
var usecasePackage = do.Package(
	do.Lazy(func(i do.Injector) (*connectioncallback.UseCase, error) {
		return connectioncallback.New(do.MustInvoke[*callbackinterpretation.Receiver](i), do.MustInvoke[*businesseventintake.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*messageobservation.UseCase, error) {
		return messageobservation.New(do.MustInvoke[*broadcasts.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*orderrecording.UseCase, error) {
		return orderrecording.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*orders.Module](i)), nil
	}),
	// The Instance activity (ADR 0231): the one consumer that records the facts of adoption.
	do.Lazy(func(i do.Injector) (*instanceactivity.UseCase, error) {
		return instanceactivity.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*instancestates.Activity](i),
			do.MustInvoke[*contacts.Module](i), do.MustInvoke[*eventrecording.Module](i),
			instanceactivity.ConsentOwners{
				Records:       do.MustInvoke[*consentrecords.Module](i),
				Confirmations: do.MustInvoke[*confirmations.Module](i),
				Stops:         do.MustInvoke[*channelstop.Module](i),
				Returns:       do.MustInvoke[*unsubscribes.Returns](i),
				OptOuts:       do.MustInvoke[*unsubscribes.Module](i),
			}), nil
	}),
	// The withdrawals of tracking (ADR 0120): a refusal's reach-back and the withdrawal by the
	// default.
	do.Lazy(func(i do.Injector) (*trackingwithdrawal.UseCase, error) {
		return trackingwithdrawal.New(do.MustInvoke[*events.Bus](i), trackingwithdrawal.Owners{
			OutboundMessages: do.MustInvoke[*outboundmessages.Module](i),
			Automations:      do.MustInvoke[*automations.Module](i),
			Orders:           do.MustInvoke[*orders.Module](i),
			Results:          do.MustInvoke[*workspaceresults.Module](i),
			Sources:          do.MustInvoke[*contactsources.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
	// The use case of the Workspace deletion cycle's erase (ADR 0043, ADR 0102), over the raw
	// client; it removes every Workspace-owned table's rows itself, the Edition's too
	// (ADR 0110), and the image library's stored files.
	do.Lazy(func(i do.Injector) (*workspacedeletion.UseCase, error) {
		return workspacedeletion.New(do.MustInvoke[*ent.Client](i), do.MustInvoke[*events.Bus](i), workspacedeletion.Modules{
			Workspaces: do.MustInvoke[*workspaces.Module](i), Images: do.MustInvoke[*images.Module](i),
			Invitations: do.MustInvoke[*invitations.Module](i), Analytics: do.MustInvoke[*analyticsstore.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
	// The deletion of an Organization (a use case, ADR 0411).
	do.Lazy(func(i do.Injector) (*organizationdeletion.UseCase, error) {
		return organizationdeletion.New(do.MustInvoke[*events.Bus](i), organizationdeletion.Modules{
			Organizations: do.MustInvoke[*organizations.Module](i),
			Invitations:   do.MustInvoke[*invitations.Module](i),
			Holds:         do.MustInvoke[*holds.Holds](i),
			Tokens:        do.MustInvoke[*organizationtokens.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
	// User deletion (a use case, ADR 0050, ADR 0111): the proof feeds the Users' Login throttle.
	do.Lazy(func(i do.Injector) (*userdeletion.UseCase, error) {
		return userdeletion.New(do.MustInvoke[*events.Bus](i), userdeletion.DeletionOwners{
			Organizations:      do.MustInvoke[*organizations.Module](i),
			OrganizationTokens: do.MustInvoke[*organizationtokens.Module](i),
			Users:              do.MustInvoke[*users.Module](i),
			Memberships:        do.MustInvoke[*memberships.Module](i),
			Invitations:        do.MustInvoke[*invitations.Module](i),
			JoinLinks:          do.MustInvoke[*joinlinks.Module](i),
			Links:              do.MustInvoke[*users.Links](i),
			SecondFactors:      do.MustInvoke[*secondfactors.Module](i),
			Workspaces:         do.MustInvoke[*workspaces.Module](i),
			Erasure:            do.MustInvoke[*contacterasure.UseCase](i),
		}, do.MustInvoke[*throttle.Attempts](i).For(throttle.KindLogin), do.MustInvoke[*credentials.Hasher](i), do.MustInvoke[Clock](i)), nil
	}),
	// The deletion of the Visitors nobody identified (a use case, ADR 0215): the daily job runs it.
	do.Lazy(func(i do.Injector) (*visitorretention.UseCase, error) {
		return visitorretention.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*workspaces.Module](i), visitorretention.DefaultBatch, do.MustInvoke[Clock](i)), nil
	}),
	// The prune of Unverified Users (a use case, ADR 0030, ADR 0231): the daily job deletes them
	// after their Contacts' Erasure.
	do.Lazy(func(i do.Injector) (*unverifieduserprune.UseCase, error) {
		return unverifieduserprune.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*users.Module](i), do.MustInvoke[*contacterasure.UseCase](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contactmerge.UseCase, error) {
		return contactmerge.New(do.MustInvoke[*events.Bus](i), contactmerge.Owners{
			Orders:      do.MustInvoke[*orders.Module](i),
			Results:     do.MustInvoke[*workspaceresults.Module](i),
			Contacts:    do.MustInvoke[*contacts.Module](i),
			Users:       do.MustInvoke[*users.Module](i),
			Sources:     do.MustInvoke[*contactsources.Module](i),
			OptOuts:     do.MustInvoke[*unsubscribes.Module](i),
			Tracking:    do.MustInvoke[*engagementtracking.Module](i),
			Automations: do.MustInvoke[*automations.Module](i),
			Messages:    do.MustInvoke[*outboundmessages.Module](i),
			Deliveries:  do.MustInvoke[*businesseventdeliveries.Module](i),
			Analytics:   do.MustInvoke[*analyticsstore.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*contacterasure.UseCase, error) {
		return contacterasure.New(do.MustInvoke[*events.Bus](i), contacterasure.ErasureOwners{
			Contacts:           do.MustInvoke[*contacts.Module](i),
			Unsubscribes:       do.MustInvoke[*unsubscribes.Module](i),
			Chats:              do.MustInvoke[*bindings.Chats](i),
			EngagementTracking: do.MustInvoke[*engagementtracking.Module](i),
			OutboundMessages:   do.MustInvoke[*outboundmessages.Module](i),
			Orders:             do.MustInvoke[*orders.Module](i),
			Automations:        do.MustInvoke[*automations.Module](i),
			Bulk:               do.MustInvoke[*bulkerasure.Module](i),
			Topics:             do.MustInvoke[*topics.Module](i),
			Analytics:          do.MustInvoke[*analyticsstore.Module](i),
			Deliveries:         do.MustInvoke[*businesseventdeliveries.Module](i),
			Results:            do.MustInvoke[*workspaceresults.Module](i),
			Sources:            do.MustInvoke[*contactsources.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*connectionresuming.UseCase, error) {
		return connectionresuming.New(do.MustInvoke[*warehousefeeds.Module](i), do.MustInvoke[*adspendreadings.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*senderattention.UseCase, error) {
		return senderattention.New(do.MustInvoke[*integrations.Module](i), do.MustInvoke[*outboundmessages.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*integrationdeletion.UseCase, error) {
		return integrationdeletion.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*removalcheck.Module](i), do.MustInvoke[Clock](i), do.MustInvoke[*integrations.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*sendingdomaindeletion.UseCase, error) {
		return sendingdomaindeletion.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*removalcheck.Module](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*brandkitsaving.UseCase, error) {
		return brandkitsaving.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*emailtemplates.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*templateediting.UseCase, error) {
		return templateediting.New(do.MustInvoke[*emailtemplates.Module](i), templateuse.New()), nil
	}),
	do.Lazy(func(i do.Injector) (*segmentpreview.UseCase, error) {
		return segmentpreview.New(do.MustInvoke[*segments.Module](i), do.MustInvoke[*condition.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*adaudiences.Module, error) {
		return adaudiences.New(adaudiences.Deps{
			Bus: do.MustInvoke[*events.Bus](i), Now: do.MustInvoke[Clock](i), Connections: do.MustInvoke[*connections.Module](i),
			Catalog: do.MustInvoke[*providercatalog.Module](i), Segments: do.MustInvoke[*segments.Module](i),
			Users: do.MustInvoke[*users.Module](i), Executor: do.MustInvoke[providerexecutor.Providers](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*contactmemberships.UseCase, error) {
		return contactmemberships.New(do.MustInvoke[*contacts.Module](i), do.MustInvoke[*segments.Module](i), do.MustInvoke[*automations.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*segmentuses.UseCase, error) {
		return segmentuses.New(do.MustInvoke[*segments.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*segmentsaving.UseCase, error) {
		return segmentsaving.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*segments.Module](i), do.MustInvoke[*condition.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*eventsourceintake.Messages, error) {
		return eventsourceintake.NewMessages(do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[*eventrecording.Module](i), do.MustInvoke[*visitors.Module](i), do.MustInvoke[*eventsources.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*eventsourceintake.Module, error) {
		return eventsourceintake.New(do.MustInvoke[*eventsourceintake.Messages](i), do.MustInvoke[providerexecutor.Providers](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*teammembers.UseCase, error) {
		return teammembers.New(do.MustInvoke[*events.Bus](i), teammembers.Modules{
			Memberships:   do.MustInvoke[*memberships.Module](i),
			Tokens:        do.MustInvoke[*apitokens.Module](i),
			Invitations:   do.MustInvoke[*invitations.Module](i),
			JoinLinks:     do.MustInvoke[*joinlinks.Module](i),
			Organizations: do.MustInvoke[*organizations.Module](i),
			Users:         do.MustInvoke[*users.Module](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*tagdeletion.UseCase, error) {
		return tagdeletion.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*removalcheck.Module](i), do.MustInvoke[*tags.Module](i), do.MustInvoke[*contacts.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*topicarchiving.UseCase, error) {
		return topicarchiving.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*removalcheck.Module](i), do.MustInvoke[*topics.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*topicreading.UseCase, error) {
		return topicreading.New(do.MustInvoke[*topics.Module](i), do.MustInvoke[*automations.Module](i), do.MustInvoke[*broadcasts.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*customfieldretyping.UseCase, error) {
		return customfieldretyping.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*removalcheck.Module](i), do.MustInvoke[*contacts.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*visitoridentification.UseCase, error) {
		return visitoridentification.New(do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i), do.MustInvoke[*visitors.Module](i),
			do.MustInvoke[*identitytokens.Module](i), do.MustInvoke[*bindings.Owners](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*visitoridentification.LinkIdentity, error) {
		return visitoridentification.NewLinkIdentity(do.MustInvoke[*events.Bus](i), do.MustInvoke[*contacts.Module](i),
			do.MustInvoke[*visitors.Module](i), do.MustInvoke[*messagetoken.Tracker](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*visitoridentification.StartLinks, error) {
		return visitoridentification.NewStartLinks(do.MustInvoke[*contacts.Module](i), do.MustInvoke[*visitors.Module](i),
			do.MustInvoke[*identitytokens.Module](i), do.MustInvoke[*integrations.StartLinks](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*consentview.UseCase, error) {
		return consentview.New(do.MustInvoke[*contactconsent.Module](i), do.MustInvoke[*automations.Module](i), do.MustInvoke[*broadcasts.Module](i), do.MustInvoke[*topics.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*unsubscriberecording.Hand, error) {
		return unsubscriberecording.NewHand(do.MustInvoke[*channelstop.Module](i), do.MustInvoke[*unsubscribes.Module](i),
			do.MustInvoke[*unsubscribes.Returns](i), do.MustInvoke[*contactconsent.Module](i), do.MustInvoke[*automations.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*unsubscriberecording.Link, error) {
		return unsubscriberecording.NewLink(do.MustInvoke[*events.Bus](i),
			do.MustInvoke[*automations.Module](i), do.MustInvoke[*channelstop.Module](i), do.MustInvoke[*messagetoken.Tracker](i), do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*unsubscriberecording.PreferencePage, error) {
		return unsubscriberecording.NewPreferencePage(do.MustInvoke[*unsubscriberecording.Link](i), do.MustInvoke[*outboundmessages.Module](i),
			do.MustInvoke[*automations.Module](i), do.MustInvoke[*contactconsent.Module](i), do.MustInvoke[*topics.Module](i), do.MustInvoke[*preferenceactions.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*marketingarmingupgrade.UseCase, error) {
		cfg := do.MustInvoke[*config.Config](i)
		evidence := marketingarmingupgrade.NewArmingEvidence(do.MustInvoke[*automations.Module](i),
			do.MustInvoke[*broadcasts.Module](i), do.MustInvoke[EditionParts](i).Audit)
		return marketingarmingupgrade.New(cfg.Mode, do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i),
			do.MustInvoke[*workspaces.Module](i), evidence), nil
	}),
	do.Lazy(func(i do.Injector) (*deliverabilitywarning.UseCase, error) {
		return deliverabilitywarning.New(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[*reputation.Module](i), do.MustInvoke[*workspaces.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*connectionview.UseCase, error) {
		return connectionview.New(do.MustInvoke[*connections.Module](i), do.MustInvoke[*integrations.Module](i), do.MustInvoke[*warehousefeeds.Module](i), do.MustInvoke[*adspendreadings.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*connectionchecking.UseCase, error) {
		return connectionchecking.New(do.MustInvoke[*integrations.Module](i), do.MustInvoke[*warehousefeeds.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*datasources.UseCase, error) {
		return datasources.New(datasources.Deps{
			Catalog: do.MustInvoke[*providercatalog.Module](i), Inputs: do.MustInvoke[*eventsources.Module](i), Connections: do.MustInvoke[*connections.Module](i),
			Feeds: do.MustInvoke[*warehousefeeds.Module](i), AdSpend: do.MustInvoke[*adspendreadings.Module](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*needsattentionreport.UseCase, error) {
		return needsattentionreport.New(needsattentionreport.AttentionReaders{
			Reputation:       do.MustInvoke[*reputation.Module](i),
			OutboundMessages: do.MustInvoke[*outboundmessages.Module](i),
			Broadcasts:       do.MustInvoke[*broadcasts.Module](i),
			Series:           do.MustInvoke[*series.Module](i),
			Automations:      do.MustInvoke[*automations.Module](i),
			SendingDomains:   do.MustInvoke[*sendingdomains.Module](i),
			Integrations:     do.MustInvoke[*integrations.Attention](i),
			Connections:      do.MustInvoke[*connections.Module](i),
			Holds:            do.MustInvoke[*holds.Holds](i),
			WebhookEndpoints: do.MustInvoke[*webhookendpoints.Module](i),
			Notifies:         do.MustInvoke[*notifies.Module](i),
			EventSources:     do.MustInvoke[*eventsources.Module](i),
			WarehouseFeeds:   do.MustInvoke[*warehousefeeds.Module](i),
			AdSpendReadings:  do.MustInvoke[*adspendreadings.Module](i),
		}, do.MustInvoke[*attentionobservation.Module](i), do.MustInvoke[*events.Bus](i), do.MustInvoke[Clock](i)), nil
	}),
	// The Workspace view: the Workspace summary and the operations of a member that answer with it
	// (a use case, ADR 0111), creating a Verified User's Workspace among them: on an Instance that
	// has Send caps (ADR 0067) a new Workspace starts with the Instance's default; elsewhere it has
	// none.
	do.Lazy(func(i do.Injector) (*profilechange.UseCase, error) {
		return profilechange.New(do.MustInvoke[*users.Profile](i), do.MustInvoke[*organizations.Module](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*workspaceview.UseCase, error) {
		return workspaceview.New(do.MustInvoke[*events.Bus](i), workspaceview.Modules{
			Users: do.MustInvoke[*users.Module](i), Workspaces: do.MustInvoke[*workspaces.Module](i), Memberships: do.MustInvoke[*memberships.Module](i),
			Organizations: do.MustInvoke[*organizations.Module](i),
			Instance:      do.MustInvoke[*instancestates.Activity](i),
			SecondFactors: do.MustInvoke[*secondfactors.Module](i), Holds: do.MustInvoke[*holds.Holds](i),
			Outbound: do.MustInvoke[*outboundmessages.Module](i), TrackingDomains: do.MustInvoke[*trackingdomains.Module](i),
			RemovalCheck:   do.MustInvoke[*removalcheck.Module](i),
			OnsiteForms:    do.MustInvoke[*onsiteforms.Module](i),
			ContactSources: do.MustInvoke[*contactsources.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
	do.Lazy(func(i do.Injector) (*eventlog.UseCase, error) {
		return eventlog.New(eventlog.Modules{
			Tags: do.MustInvoke[*tags.Module](i), Contacts: do.MustInvoke[*contacts.Module](i),
			Automations: do.MustInvoke[*automations.Module](i), Broadcasts: do.MustInvoke[*broadcasts.Module](i),
			Topics: do.MustInvoke[*topics.Module](i),
		}), nil
	}),
	do.Lazy(func(i do.Injector) (*analyticsreport.UseCase, error) {
		return analyticsreport.New(analyticsreport.Modules{
			Clicks: do.MustInvoke[*linkclick.Module](i), Rates: do.MustInvoke[*reputation.Module](i), Split: do.MustInvoke[*mailboxproviders.Split](i),
			Broadcasts: do.MustInvoke[*broadcasts.Module](i), Automations: do.MustInvoke[*automations.Module](i),
			Revenues: do.MustInvoke[*orders.Revenues](i), Results: do.MustInvoke[*workspaceresults.Module](i),
			Bus: do.MustInvoke[*events.Bus](i), Spend: do.MustInvoke[*adspend.Module](i), Sources: do.MustInvoke[*contactsources.Module](i),
			Workspaces: do.MustInvoke[*workspaces.Module](i),
		}, do.MustInvoke[Clock](i)), nil
	}),
)

// surfacesPackage provides the API surfaces, their Deps and the handlers they are mounted on.
var surfacesPackage = do.Package(
	// The site session cookie's issuer (ADR 0020): the login operation is the one route that
	// mints a session.
	do.Lazy(func(i do.Injector) (*apiauth.Sessions, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return apiauth.NewSessions(cfg.JWTSecret, cfg.SessionTTL, cfg.SecureCookies(), do.MustInvoke[Clock](i), cfg.JWTVerifySecrets()...), nil
	}),
	do.Lazy(func(do.Injector) (OAuthFetcher, error) {
		return OAuthFetcher{oauthclients.NewFetcher()}, nil
	}),
	// The OAuth server's protocol endpoints (internal/api/oauth), which the router mounts.
	do.Lazy(func(i do.Injector) (*oauth.Server, error) {
		cfg := do.MustInvoke[*config.Config](i)
		return oauth.New(do.MustInvoke[*grantexchange.UseCase](i), do.MustInvoke[*oauthclients.Module](i), cfg.AppURL, cfg.MCPOrigin()), nil
	}),
	// The error page's button that runs the migrations: a development build only (ADR 0033), nil
	// elsewhere.
	do.Lazy(func(i do.Injector) (apisite.Migrations, error) {
		cfg := do.MustInvoke[*config.Config](i)
		if !cfg.MigratesFromThePage() {
			return nil, nil
		}
		return db.NewPageMigrations(cfg.DatabaseURL, cfg.MigrateTimeout, do.MustInvoke[*db.SchemaWatch](i)), nil
	}),
	do.Lazy(sharedDeps),
	do.Lazy(externalDeps),
	do.Lazy(siteDeps),
	// The Bearer-token handler of /api and of /mcp, which rides the same token auth: one, so
	// both meet the same Two-factor requirement and the same clock.
	do.Lazy(func(i do.Injector) (*apiauth.ExternalSecurityHandler, error) {
		return server.ExternalSecurity(do.MustInvoke[*scoped.Unscoped](i), do.MustInvoke[*apiexternal.Deps](i)), nil
	}),
	// The external (/api) ogen server; the MCP surface dispatches through it.
	do.Lazy(func(i do.Injector) (*server.ExternalAPI, error) {
		return server.NewExternalAPI(do.MustInvoke[*apiexternal.Deps](i), do.MustInvoke[*apiauth.ExternalSecurityHandler](i))
	}),
	// The job queue's UI (River UI) for the Staff console, running its background queries until
	// shutdown.
	do.Lazy(func(i do.Injector) (*JobsUI, error) {
		h, err := server.NewJobsUI(do.MustInvoke[*riverPool](i).DB)
		if err != nil {
			return nil, err
		}
		ctx, stop := context.WithCancel(context.Background())
		if err := h.Start(ctx); err != nil {
			stop()
			return nil, err
		}
		return &JobsUI{Handler: h, stop: stop}, nil
	}),
	// The handlers of the Collect API, over the Visitor identification use case (ADR 0111).
	do.Lazy(func(i do.Injector) (*apicollect.Handlers, error) {
		return apicollect.NewHandlers(do.MustInvoke[*visitors.Module](i), do.MustInvoke[*visitoridentification.UseCase](i),
			do.MustInvoke[*visitoridentification.LinkIdentity](i), do.MustInvoke[*visitoridentification.StartLinks](i), do.MustInvoke[*onsiteforms.Submissions](i),
			do.MustInvoke[*config.Config](i).BodyLimits.CollectEvent), nil
	}),
	// The handler of the internal listener (ADR 0026): the service endpoints of the
	// Staff surface (with the `staff` license) and the edge's TLS ask (always).
	do.Lazy(func(i do.Injector) (InternalHandler, error) {
		// The edge's on-demand TLS question (ADR 0038, internal/api/tlsask).
		ask := tlsask.New(do.MustInvoke[*trackingdomains.Module](i))
		h, err := server.NewInternal(do.MustInvoke[*config.Config](i), ask, do.MustInvoke[*ratelimit.Limiter](i), do.MustInvoke[EditionParts](i).Service)
		if err != nil {
			return InternalHandler{}, err
		}
		return InternalHandler{h}, nil
	}),
	// The routes mounted on the public listener.
	do.Lazy(func(i do.Injector) (*server.PublicRoutes, error) {
		mcp, err := mcpSurface(i)
		if err != nil {
			return nil, err
		}
		staff, err := staffSurface(i)
		if err != nil {
			return nil, err
		}
		cfg := do.MustInvoke[*config.Config](i)
		return server.NewPublicRoutes(cfg, do.MustInvoke[Database](i).DB, do.MustInvoke[*apisite.Deps](i),
			do.MustInvoke[*apicollect.Handlers](i), server.Surfaces{
				Workspaces: do.MustInvoke[*workspaces.Module](i),
				Links:      linksSurface(i),
				Hooks:      apihooks.New(do.MustInvoke[*callbackinterpretation.Receiver](i), do.MustInvoke[*connectioncallback.UseCase](i), cfg.IngestOrigin(), cfg.AppURL),
				Sources:    eventSourcesSurface(i),
				Media:      apimedia.New(do.MustInvoke[*images.Module](i), do.MustInvoke[*workspaces.Module](i)),
				External:   do.MustInvoke[*server.ExternalAPI](i),
				MCP:        mcp,
				Staff:      staff,
				Frontend:   do.MustInvoke[EditionParts](i).Frontend,
			}, do.MustInvoke[*oauth.Server](i))
	}),
	// The public listener's middleware.
	do.Lazy(func(i do.Injector) (Handler, error) {
		routes, err := do.Invoke[*server.PublicRoutes](i)
		if err != nil {
			return Handler{}, err
		}
		h, err := server.New(do.MustInvoke[*config.Config](i), do.MustInvoke[*db.SchemaWatch](i), routes,
			do.MustInvoke[*trackingdomains.Module](i), do.MustInvoke[*ratelimit.Limiter](i))
		if err != nil {
			return Handler{}, err
		}
		return Handler{h}, nil
	}),
)

// trackingProbeTimeout bounds one HTTPS probe of a Tracking domain.
const trackingProbeTimeout = 10 * time.Second

// externalTools is the /mcp tool surface of the external contract, projected once per process:
// parsing the document and building the tool schemas costs each Instance (each test's Setup) about
// 55 ms and 11 MB, and the projection depends on the document alone.
var externalTools = sync.OnceValues(func() (*mcpserver.Projection, error) {
	return mcpserver.Project(externalapi.SpecJSON())
})

// mcpSurface is the /mcp surface (ADR 0016), projected from the external contract.
func mcpSurface(i do.Injector) (http.Handler, error) {
	cfg := do.MustInvoke[*config.Config](i)
	tools, err := externalTools()
	if err != nil {
		return nil, err
	}
	return mcpserver.New(tools, do.MustInvoke[*server.ExternalAPI](i), do.MustInvoke[*apiauth.ExternalSecurityHandler](i),
		oauth.ResourceMetadataURL(cfg.MCPOrigin()),
		mcpserver.Approvals{Organization: mcpserver.Organization{
			Organizations: do.MustInvoke[*organizations.Module](i), Invitations: do.MustInvoke[*invitations.Module](i),
			Changes: organizationChanges{members: do.MustInvoke[*teammembers.UseCase](i), workspaces: do.MustInvoke[*workspaceview.UseCase](i)},
		}, Sealer: do.MustInvoke[*secrets.Cipher](i), Hosts: do.MustInvoke[*knownhosts.Module](i), AppURL: cfg.AppURL, Now: do.MustInvoke[Clock](i)})
}

// staffSurface is the /ui-staff surface (ADR 0026, ADR 0063); nil while the Staff sign-in is off,
// which server.New mounts as a 404. The job queue's UI is built only where a Staff member can sign
// in to reach it.
func staffSurface(i do.Injector) (http.Handler, error) {
	members := do.MustInvoke[*staffmembers.Module](i)
	core := apistaff.NewSurface(members, do.MustInvoke[*signupitems.Module](i), do.MustInvoke[*instancestates.Settings](i),
		do.MustInvoke[*instancestates.Telemetry](i), do.MustInvoke[*instancestates.Activity](i), jobqueue.New(do.MustInvoke[*river.Client[*sql.Tx]](i)))
	var jobsUI http.Handler
	if core != nil {
		jobsUI = do.MustInvoke[*JobsUI](i)
	}
	return server.NewStaffAPI(core, members.Sessions(), do.MustInvoke[EditionParts](i).StaffSections, jobsUI)
}

// linksSurface serves the tracked links of the messages sent (`/e/`, `/c/`, internal/api/tracking).
func linksSurface(i do.Injector) http.Handler {
	return apitracking.New(apitracking.Deps{
		Engagement:  do.MustInvoke[*engagement.Recorder](i),
		Unsubscribe: do.MustInvoke[*unsubscriberecording.Link](i),
		Workspaces:  do.MustInvoke[*workspaces.Module](i),
		Limiter:     do.MustInvoke[*ratelimit.Limiter](i),
		AppURL:      do.MustInvoke[*config.Config](i).AppURL,
	})
}

// eventSourcesSurface serves the Event sources' intake (`/sources/`, internal/api/sources).
func eventSourcesSurface(i do.Injector) http.Handler {
	keys := apiauth.NewEventSourceSecurity(do.MustInvoke[*ent.Client](i), do.MustInvoke[*eventsources.Module](i))
	return apisources.New(keys, do.MustInvoke[*eventsourceintake.Module](i))
}

// sharedDeps is what the /api and the /ui handlers are both built from.
func sharedDeps(i do.Injector) (apisurface.Shared, error) {
	return apisurface.Shared{
		EventDeliveries:      do.MustInvoke[*businesseventdeliveries.Module](i),
		Connections:          do.MustInvoke[*connections.Module](i),
		ProviderCatalog:      do.MustInvoke[*providercatalog.Module](i),
		AppURL:               do.MustInvoke[*config.Config](i).AppURL,
		IngestURL:            do.MustInvoke[*config.Config](i).IngestOrigin(),
		Attention:            do.MustInvoke[*needsattentionreport.UseCase](i),
		Clock:                do.MustInvoke[Clock](i),
		Audit:                do.MustInvoke[*auditlog.Log](i),
		WorkspaceView:        do.MustInvoke[*workspaceview.UseCase](i),
		SendingRules:         do.MustInvoke[*sendingrules.Module](i),
		Contacts:             do.MustInvoke[*contacts.Module](i),
		Erasure:              do.MustInvoke[*contacterasure.UseCase](i),
		Segments:             do.MustInvoke[*segments.Module](i),
		SegmentSaving:        do.MustInvoke[*segmentsaving.UseCase](i),
		SegmentPreview:       do.MustInvoke[*segmentpreview.UseCase](i),
		SegmentUses:          do.MustInvoke[*segmentuses.UseCase](i),
		AdAudiences:          do.MustInvoke[*adaudiences.Module](i),
		WarehouseFeeds:       do.MustInvoke[*warehousefeeds.Module](i),
		ConnectionView:       do.MustInvoke[*connectionview.UseCase](i),
		ConnectionChecking:   do.MustInvoke[*connectionchecking.UseCase](i),
		AdSpend:              do.MustInvoke[*adspend.Module](i),
		AdSpendReadings:      do.MustInvoke[*adspendreadings.Module](i),
		Topics:               do.MustInvoke[*topics.Module](i),
		WorkspaceResults:     do.MustInvoke[*workspaceresults.Module](i),
		TopicArchiving:       do.MustInvoke[*topicarchiving.UseCase](i),
		Tags:                 do.MustInvoke[*tags.Module](i),
		TagDeletion:          do.MustInvoke[*tagdeletion.UseCase](i),
		CustomFieldRetyping:  do.MustInvoke[*customfieldretyping.UseCase](i),
		Unsubscribe:          do.MustInvoke[*unsubscriberecording.Hand](i),
		Suppressions:         do.MustInvoke[*suppressions.Module](i),
		Confirmations:        do.MustInvoke[*confirmations.Module](i),
		ConfirmationRequests: do.MustInvoke[*confirmationrequests.Module](i),
		Tracking:             do.MustInvoke[*engagementtracking.Module](i),
		Consent:              do.MustInvoke[*consentview.UseCase](i),
		Templates:            do.MustInvoke[*emailtemplates.Module](i),
		ImageUpload:          do.MustInvoke[*imageupload.UseCase](i),
		Images:               do.MustInvoke[*images.Module](i),
		Webhooks:             do.MustInvoke[*webhookendpoints.Module](i),
		WebhookEditing:       do.MustInvoke[*webhookendpointediting.UseCase](i),
		Outbound:             do.MustInvoke[*outboundmessages.Module](i),
		Messages:             outboundmessages.NewMessages(),

		Integrations:          do.MustInvoke[*integrations.Module](i),
		StartLinks:            do.MustInvoke[*integrations.StartLinks](i),
		IntegrationDeletion:   do.MustInvoke[*integrationdeletion.UseCase](i),
		SendingDomains:        do.MustInvoke[*sendingdomains.Module](i),
		SendingDomainDeletion: do.MustInvoke[*sendingdomaindeletion.UseCase](i),
		TrackingDomains:       do.MustInvoke[*trackingdomains.Module](i),
		CapturedMessages:      do.MustInvoke[*capturedmessages.Module](i),
		Automations:           do.MustInvoke[*automations.Module](i),
		AutomationReports:     do.MustInvoke[*automations.Reports](i),
		Analytics:             do.MustInvoke[*analyticsreport.UseCase](i),
		Rules:                 do.MustInvoke[*rules.Module](i),
		Broadcasts:            do.MustInvoke[*broadcasts.Module](i),
		BroadcastViews:        do.MustInvoke[*broadcasts.Views](i),
		Series:                do.MustInvoke[*series.Module](i),
		SeriesOccurrences:     do.MustInvoke[*series.Occurrences](i),
	}, nil
}

// externalDeps is what the /api handlers are built from.
func externalDeps(i do.Injector) (*apiexternal.Deps, error) {
	return &apiexternal.Deps{
		ContactIntake: do.MustInvoke[*contacts.Intake](i),
		OfOrganization: &apiexternal.OrganizationModules{
			People:        do.MustInvoke[*organizationpeople.Module](i),
			Invitations:   do.MustInvoke[*invitations.Module](i),
			TeamMembers:   do.MustInvoke[*teammembers.UseCase](i),
			Organizations: do.MustInvoke[*organizations.Module](i),
			Provisioning:  do.MustInvoke[*organizationprovisioning.UseCase](i),
			Tokens:        do.MustInvoke[*organizationtokens.Module](i),
		},
		Shared:          do.MustInvoke[apisurface.Shared](i),
		EventRecording:  do.MustInvoke[*eventrecording.Module](i),
		Idempotency:     do.MustInvoke[*idempotencykeys.Module](i),
		Reputation:      do.MustInvoke[*reputation.Module](i),
		Tokens:          do.MustInvoke[*apitokens.Module](i),
		Bootstrap:       do.MustInvoke[*apitokens.Bootstrap](i),
		Unsubscribes:    do.MustInvoke[*unsubscribes.Module](i),
		Destinations:    do.MustInvoke[*contactconsent.Module](i),
		TemplateEditing: do.MustInvoke[*templateediting.UseCase](i),
		Bus:             do.MustInvoke[*events.Bus](i),
		Exports:         dataexport.New(externalresources.ExportMapper{Converter: &externalresources.ConverterImpl{}}, do.MustInvoke[*events.Bus](i)),
	}, nil
}

// siteDeps is what the /ui handlers are built from.
func siteDeps(i do.Injector) (*apisite.Deps, error) {
	cfg := do.MustInvoke[*config.Config](i)
	bus := do.MustInvoke[*events.Bus](i)
	accountLink, _, err := accountlink.FromConfig(cfg)
	if err != nil {
		return nil, err
	}
	return &apisite.Deps{
		OnsiteForms:     do.MustInvoke[*onsiteforms.Module](i),
		FormSubmissions: do.MustInvoke[*onsiteforms.Submissions](i),

		Shared:               do.MustInvoke[apisurface.Shared](i),
		PreferencePage:       do.MustInvoke[*unsubscriberecording.PreferencePage](i),
		VisitorRetention:     do.MustInvoke[*visitorretention.UseCase](i),
		Links:                do.MustInvoke[*users.Links](i),
		SignupSurvey:         do.MustInvoke[*signupsurveyresponses.Module](i),
		Holds:                do.MustInvoke[*holds.Holds](i),
		Organizations:        do.MustInvoke[*organizations.Module](i),
		OrganizationTokens:   do.MustInvoke[*organizationtokens.Module](i),
		SignupItems:          do.MustInvoke[*signupitems.Module](i),
		ConsentRecords:       do.MustInvoke[*consentrecords.Module](i),
		Releases:             do.MustInvoke[*instancestates.Releases](i),
		SignUpSwitch:         do.MustInvoke[*signupswitch.Module](i),
		AccountLink:          accountLink,
		SetupChecklist:       do.MustInvoke[*setupchecklist.Module](i),
		SupportEmail:         cfg.SupportEmail,
		Locale:               cfg.Locale,
		Origins:              apisite.Origins{API: cfg.APIBaseURL(), MCP: cfg.MCPOrigin(), Tracker: cfg.TrackerOrigin(), Form: cfg.FormOrigin()},
		Users:                do.MustInvoke[*users.Module](i),
		Profile:              do.MustInvoke[*users.Profile](i),
		ProfileChange:        do.MustInvoke[*profilechange.UseCase](i),
		InvitedAccounts:      do.MustInvoke[*users.InvitedAccounts](i),
		Invitations:          do.MustInvoke[*invitations.Module](i),
		JoinLinks:            do.MustInvoke[*joinlinks.Module](i),
		Memberships:          do.MustInvoke[*memberships.Module](i),
		Requests:             do.MustInvoke[*users.Requests](i),
		OAuth:                do.MustInvoke[*oauthclients.Module](i),
		APITokens:            do.MustInvoke[*apitokens.Module](i),
		IdentityTokens:       do.MustInvoke[*identitytokens.Module](i),
		ContactsExport:       do.MustInvoke[*contactsexport.Module](i),
		Exports:              dataexport.New(siteresources.ExportMapper{Converter: &siteresources.ConverterImpl{}}, bus),
		BulkErasure:          do.MustInvoke[*bulkerasure.Module](i),
		ContactMerge:         do.MustInvoke[*contactmerge.UseCase](i),
		ContactMemberships:   do.MustInvoke[*contactmemberships.UseCase](i),
		ContactImports:       do.MustInvoke[*contactimports.Module](i),
		ContactImportReports: do.MustInvoke[*contactimports.Reports](i),
		TemplateViews:        do.MustInvoke[*emailtemplates.Views](i),
		AutomationViews:      do.MustInvoke[*automations.Views](i),
		JoinDomains:          do.MustInvoke[*joindomains.Module](i),
		EventSources:         do.MustInvoke[*eventsources.Module](i),
		DataSources:          do.MustInvoke[*datasources.UseCase](i),
		Sessions:             do.MustInvoke[*apiauth.Sessions](i),
		Tracker:              do.MustInvoke[*messagetoken.Tracker](i),
		SecondFactor:         do.MustInvoke[*secondfactors.Module](i),
		WorkspaceFactors:     do.MustInvoke[*secondfactors.WorkspaceFactors](i),
		FactorSelfService:    do.MustInvoke[*secondfactors.SelfService](i),
		Admission:            do.MustInvoke[*admission.Module](i),
		UserLogin:            do.MustInvoke[*userlogin.Module](i),
		SignUp:               do.MustInvoke[*signup.Registration](i),
		Naming:               do.MustInvoke[*signup.Naming](i),
		Verification:         do.MustInvoke[*signup.Verification](i),
		ProviderSignIn:       do.MustInvoke[*signup.ProviderSignIn](i),
		ProviderEntry:        do.MustInvoke[*signup.ProviderEntry](i),
		PendingSignup:        do.MustInvoke[*signup.PendingSignup](i),
		UserDeletion:         do.MustInvoke[*userdeletion.UseCase](i),
		Passkeys:             do.MustInvoke[*passkeys.Module](i),
		EventLog:             do.MustInvoke[*eventlog.UseCase](i),
		TopicReading:         do.MustInvoke[*topicreading.UseCase](i),
		Workspaces:           do.MustInvoke[*workspaces.Module](i),
		ControlGroups:        do.MustInvoke[*eligibility.ControlGroups](i),
		TeamMembers:          do.MustInvoke[*teammembers.UseCase](i),
		OrganizationDeletion: do.MustInvoke[*organizationdeletion.UseCase](i),
		OrganizationAccess:   do.MustInvoke[*organizationaccess.UseCase](i),
		OrganizationPeople:   do.MustInvoke[*organizationpeople.Module](i),
		BrandKitSaving:       do.MustInvoke[*brandkitsaving.UseCase](i),
		SenderAttention:      do.MustInvoke[*senderattention.UseCase](i),
		Signin:               do.MustInvoke[*signinprovider.Providers](i),
		BotCheck:             do.MustInvoke[*botcheck.Guard](i),
		Migrations:           do.MustInvoke[apisite.Migrations](i),
	}, nil
}

// dnsResolver is the resolver of Sending domain, Join domain and Tracking domain verification: the
// host's own when addr is empty, otherwise the DNS server at addr (host:port), which a development
// stack runs for its demo records.
func dnsResolver(addr string) *net.Resolver {
	if addr == "" {
		return net.DefaultResolver
	}
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, addr)
		},
	}
}
