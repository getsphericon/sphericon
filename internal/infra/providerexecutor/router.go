// Package providerexecutor routes every operation of a Provider to the same executor.
package providerexecutor

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Embedded names the executor built into the app.
const Embedded = "embedded"

// Status is why the selected executor cannot run a Provider; the zero Status runs it.
type Status string

const (
	Unavailable     Status = "executorUnavailable"
	Restricted      Status = "restricted"
	Retired         Status = "retired"
	Unrouted        Status = "executorUnconfigured"
	UpgradeRequired Status = "upgradeRequired"
)

const (
	refreshTimeout  = 3 * time.Second
	refreshInterval = time.Minute
)

var errUnavailable = errors.New("provider executor unavailable")

// ErrNotOffered is a call to a Provider this Instance does not run, or not in this version: waiting
// does not help.
var ErrNotOffered = fmt.Errorf("%w: this Instance does not offer the provider", errUnavailable)

// Policy selects the named executor for each Provider. Unlisted Providers run embedded.
// A nil allowlist allows every Provider. An empty allowlist allows none.
type Policy struct {
	Routes             map[string]string
	Allowed            []string
	Experimental       []string
	CachePath          string
	CheckCompatibility CompatibilityCheck
	// SharePercent is the share of a queue's workers one Provider takes; 0 is DefaultSharePercent.
	SharePercent int
	// Now is the clock the pauses of the breakers run on. It is required.
	Now func() time.Time
}

// Allows reports whether the allowlist takes the Provider id.
func (p Policy) Allows(id string) bool {
	return p.Allowed == nil || slices.Contains(p.Allowed, id)
}

// OptedIn reports whether the Provider of the manifest needs no opt-in or has it: an experimental one
// runs only when Experimental lists it.
func (p Policy) OptedIn(manifest *integrationv1.ProviderManifest) bool {
	return manifest.GetMaturity() != integrationv1.Maturity_MATURITY_EXPERIMENTAL ||
		slices.Contains(p.Experimental, manifest.GetProviderId())
}

// permits is the whole rule of what an Instance runs.
func (p Policy) permits(id string, manifest *integrationv1.ProviderManifest) bool {
	return p.Allows(id) && p.OptedIn(manifest)
}

// CompatibilityCheck returns a catalog status when a selected candidate cannot be activated. It
// judges the manifest itself: activating one reads and changes no stored settings (ADR 0349).
type CompatibilityCheck func(candidate *integrationv1.ProviderManifest) Status

// Observation pairs a manifest with its current execution restriction, if any.
type Observation struct {
	Manifest *integrationv1.ProviderManifest
	Status   Status
}

type entry struct {
	manifest *integrationv1.ProviderManifest
	source   string
	status   Status
}

// Providers are the Providers an Instance runs: their operations, and what is known of each of them.
// It is a Router; a test stands in for one to change what a running Instance runs.
type Providers interface {
	providerexec.Executor

	// Manifest is what the selected executor lists for the Provider id, nil when it does not list it,
	// and why it cannot run it: the zero Status for one it runs.
	Manifest(ctx context.Context, id string) (*integrationv1.ProviderManifest, Status)
	// Observations are every Provider's Manifest, from one snapshot.
	Observations(ctx context.Context) []Observation
	// ResolutionStatus is why the selected executor cannot run a Provider, listed or not.
	ResolutionStatus(ctx context.Context, providerID providers.ID) Status
	// ForwardedSettingsVersion is the settings version of a source whose events are forwarded, 0 when
	// the Provider is none or cannot be run.
	ForwardedSettingsVersion(ctx context.Context, id string) uint32
	// Refresh lists the Providers anew. It fails only when ctx ends.
	Refresh(ctx context.Context) ([]*integrationv1.ProviderManifest, error)
	// Poll refreshes them until ctx ends, and announces a manifest not run before.
	Poll(ctx context.Context, announce func(context.Context) bool)
}

type Router struct {
	sources map[string]providerexec.Executor
	policy  Policy
	history map[string]cachedEntry

	refreshMu  sync.Mutex
	blocked    map[string]Status // the last compatibility status logged per Provider, under refreshMu
	current    atomic.Pointer[map[string]entry]
	cacheDirty bool
	guard      guard
	// changed holds one word that what the executors run has changed, until Poll passes it on.
	changed chan struct{}
}

var _ Providers = (*Router)(nil)

func New(embedded providerexec.Executor, remote map[string]providerexec.Executor, policy Policy) (*Router, error) {
	sources := make(map[string]providerexec.Executor, len(remote)+1)
	maps.Copy(sources, remote)
	sources[Embedded] = embedded
	for id, source := range policy.Routes {
		if id == "" || sources[source] == nil {
			return nil, fmt.Errorf("invalid executor route for Provider %q", id)
		}
	}
	if policy.Now == nil {
		return nil, errors.New("provider executor router needs a clock")
	}
	return &Router{
		sources: sources, policy: policy, history: readCache(policy.CachePath), blocked: make(map[string]Status),
		guard:   newGuard(policy.Now, cmp.Or(policy.SharePercent, DefaultSharePercent), maxCallsPerAccount),
		changed: make(chan struct{}, 1),
	}, nil
}

// Shutdown closes the installed executor connections.
func (r *Router) Shutdown() error {
	var errs []error
	for _, source := range r.sources {
		if closer, ok := source.(io.Closer); ok {
			errs = append(errs, closer.Close())
		}
	}
	return errors.Join(errs...)
}

// Poll refreshes the catalog until the process stops. It calls announce when an executor runs a
// manifest it did not run before, whoever's refresh found it, and again on the next refresh while
// announce answers false.
func (r *Router) Poll(ctx context.Context, announce func(context.Context) bool) {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()
	waiting := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.changed:
			waiting = true
		case <-ticker.C:
			_, err := r.Refresh(ctx)
			cleanup.Report("refresh provider catalog", err)
		}
		if waiting {
			waiting = !announce(ctx)
		}
	}
}

// Refresh discovers the current catalog. The returned manifests are suitable for inspection;
// execution also requires positive discovery from the exact selected executor.
func (r *Router) Refresh(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	r.refreshMu.Lock()
	defer r.refreshMu.Unlock()

	discoveryCtx, cancel := context.WithTimeout(ctx, refreshTimeout)
	discovered := r.discover(discoveryCtx)
	cancel()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	next := make(map[string]entry, len(r.history))
	for id, old := range r.history {
		source := r.selected(id)
		status := Retired
		if source != "" && discovered[source].status != "" {
			status = discovered[source].status
		}
		next[id] = entry{manifest: old.Manifest, source: old.Source, status: status}
	}

	for _, source := range slices.Sorted(maps.Keys(discovered)) {
		for id, manifest := range discovered[source].providers {
			if r.selected(id) != source {
				// Keep known effective installations ahead of entries found on
				// unselected services. Show those other entries for inspection.
				if _, exists := next[id]; !exists && r.policy.Routes[id] == "" {
					next[id] = entry{manifest: manifest, source: source, status: Unrouted}
				}
				continue
			}
			next[id] = r.activate(ctx, source, manifest)
		}
	}
	for id, observed := range next {
		if previous, ok := r.keepWorkingRoute(id, observed, discovered); ok {
			observed = previous
			next[id] = observed
		}
		if !r.policy.permits(id, observed.manifest) {
			observed.status = Restricted
			next[id] = observed
		}
	}

	if previous := r.current.Swap(&next); previous == nil || runsNew(*previous, next) {
		select {
		case r.changed <- struct{}{}:
		default:
		}
	}
	if r.cacheDirty {
		if err := writeCache(r.policy.CachePath, r.history); err != nil {
			slog.WarnContext(ctx, "cannot persist the provider catalog", "err", err)
		} else {
			r.cacheDirty = false
		}
	}
	return manifests(next), nil
}

// runsNew is whether next runs a manifest previous did not: another one, or one that was out of reach.
func runsNew(previous, next map[string]entry) bool {
	for id, now := range next {
		was, known := previous[id]
		if now.status == "" && (!known || was.status != "" || !proto.Equal(was.manifest, now.manifest)) {
			return true
		}
	}
	return false
}

func (r *Router) activate(ctx context.Context, source string, manifest *integrationv1.ProviderManifest) entry {
	id := manifest.GetProviderId()
	candidate := entry{manifest: manifest, source: source}
	if !r.policy.permits(id, manifest) {
		candidate.status = Restricted
		return candidate
	}
	old := r.history[id]
	if check := r.policy.CheckCompatibility; check != nil {
		candidate.status = check(manifest)
		r.logCompatibility(ctx, manifest, candidate.status)
		if candidate.status != "" {
			if old.Manifest != nil {
				candidate.manifest = old.Manifest
			}
			return candidate
		}
	}
	if old.Source != source || !proto.Equal(old.Manifest, manifest) {
		r.history[id] = cachedEntry{Source: source, Manifest: manifest}
		r.cacheDirty = true
	}
	return candidate
}

// logCompatibility logs a Provider the compatibility check keeps off once per status, not on every
// refresh. One that asks for what this version of the app does not have yet waits for an upgrade and
// is no problem to report, so it is debug.
func (r *Router) logCompatibility(ctx context.Context, manifest *integrationv1.ProviderManifest, status Status) {
	id := manifest.GetProviderId()
	if r.blocked[id] == status {
		return
	}
	r.blocked[id] = status
	if status == "" {
		return
	}
	level := slog.LevelWarn
	if status == UpgradeRequired {
		level = slog.LevelDebug
	}
	slog.Log(ctx, level, "provider executor compatibility check blocked activation",
		"provider", id, "settingsVersion", manifest.GetSettingsVersion(), "status", status)
}

// keepWorkingRoute retains a positively discovered installation after a refused
// operator switch. A selected executor's outage or missing provider cannot do this.
func (r *Router) keepWorkingRoute(id string, candidate entry, discovered map[string]discovery) (entry, bool) {
	if candidate.status != UpgradeRequired {
		return entry{}, false
	}
	selected := r.policy.Routes[id]
	old := r.history[id]
	if selected == "" || selected == old.Source || old.Manifest == nil || !r.policy.permits(id, old.Manifest) {
		return entry{}, false
	}
	if !proto.Equal(discovered[old.Source].providers[id], old.Manifest) {
		return entry{}, false
	}
	slog.Warn("provider executor switch refused", "provider", id, "selected", selected, "active", old.Source, "status", candidate.status)
	return entry{manifest: old.Manifest, source: old.Source}, true
}

func (r *Router) selected(id string) string {
	if source, explicit := r.policy.Routes[id]; explicit {
		return source
	}
	// Removing a remote route never moves stored accounts to the embedded adapter.
	if former := r.history[id]; former.Source != "" && former.Source != Embedded {
		return ""
	}
	return Embedded
}

type discovery struct {
	providers map[string]*integrationv1.ProviderManifest
	status    Status
}

func (r *Router) discover(ctx context.Context) map[string]discovery {
	type result struct {
		discovery

		source string
	}
	results := make(chan result, len(r.sources))
	for name, executor := range r.sources {
		go func() {
			items, err := executor.ListProviders(ctx)
			observation := result{source: name}
			switch {
			case errors.Is(err, integrationexecutor.ErrIncompatibleProtocol):
				observation.status = UpgradeRequired
				slog.WarnContext(ctx, "incompatible Provider executor RPC protocol", "executor", name)
			case err == nil:
				observation.providers = indexed(items)
				if observation.providers == nil {
					observation.status = Unavailable
				}
			default:
				observation.status = Unavailable
			}
			results <- observation
		}()
	}
	discovered := make(map[string]discovery, len(r.sources))
	for range r.sources {
		result := <-results
		discovered[result.source] = result.discovery
	}
	return discovered
}

func indexed(manifests []*integrationv1.ProviderManifest) map[string]*integrationv1.ProviderManifest {
	byID := make(map[string]*integrationv1.ProviderManifest, len(manifests))
	for _, manifest := range manifests {
		id := manifest.GetProviderId()
		if id == "" || manifest.GetDisplayName() == "" || byID[id] != nil {
			return nil
		}
		byID[id] = proto.CloneOf(manifest)
	}
	return byID
}

func (r *Router) snapshot(ctx context.Context) map[string]entry {
	if r.current.Load() == nil {
		_, err := r.Refresh(ctx)
		cleanup.Report("discover providers", err)
	}
	if snapshot := r.current.Load(); snapshot != nil {
		return *snapshot
	}
	return nil
}

// Observations returns catalog entries from one snapshot.
func (r *Router) Observations(ctx context.Context) []Observation {
	snapshot := r.snapshot(ctx)
	out := make([]Observation, 0, len(snapshot))
	for _, id := range slices.Sorted(maps.Keys(snapshot)) {
		item := snapshot[id]
		out = append(out, Observation{Manifest: proto.CloneOf(item.manifest), Status: item.status})
	}
	return out
}

func (r *Router) ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	return manifests(r.snapshot(ctx)), nil
}

func manifests(snapshot map[string]entry) []*integrationv1.ProviderManifest {
	out := make([]*integrationv1.ProviderManifest, 0, len(snapshot))
	for _, id := range slices.Sorted(maps.Keys(snapshot)) {
		out = append(out, proto.CloneOf(snapshot[id].manifest))
	}
	return out
}

func (r *Router) Availability(id string) Status {
	if snapshot := r.current.Load(); snapshot != nil {
		if item, ok := (*snapshot)[id]; ok {
			return item.status
		}
	}
	return Unavailable
}

// ResolutionStatus reports why the selected executor cannot run a Provider, if known.
func (r *Router) ResolutionStatus(ctx context.Context, providerID providers.ID) Status {
	_, status := r.resolve(ctx, string(providerID))
	return status
}

func (r *Router) resolve(ctx context.Context, providerID string) (executor providerexec.Executor, status Status) {
	item, known := r.snapshot(ctx)[providerID]
	if !known {
		// An explicitly routed remote Provider may be down on first discovery, before
		// there is a cached manifest.
		source := r.policy.Routes[providerID]
		if source != "" && source != Embedded {
			return nil, Unavailable
		}
	}
	if item.status != "" {
		return nil, item.status
	}
	return r.sources[item.source], ""
}

func (r *Router) executor(ctx context.Context, providerID string) providerexec.Executor {
	executor, _ := r.resolve(ctx, providerID)
	return executor
}

// ask calls an operation of the executor selected for the Provider. Without one, nothing was asked, and
// a call that reached no executor is an error NotHandedOver tells apart, a send's too.
func ask[Request, Response any](
	ctx context.Context, r *Router, c call, operation func(providerexec.Executor, context.Context, *Request) (*Response, error), req *Request,
) (*Response, error) {
	executor, status := r.resolve(ctx, c.provider)
	switch {
	case executor != nil:
	case status == Unavailable:
		return nil, errUnavailable
	default:
		return nil, ErrNotOffered
	}
	c.ownServer = r.onOwnServers(ctx, c.provider)
	return execute(ctx, &r.guard, c, func(ctx context.Context, req *Request) (*Response, error) { return operation(executor, ctx, req) }, req)
}

// onOwnServers is whether an account of the Provider is a server its customer runs or rents, as the
// databases a Warehouse feed writes into are (ADR 0417): there is no one service behind the Provider
// whose silence its breaker could hear.
func (r *Router) onOwnServers(ctx context.Context, provider string) bool {
	return slices.Contains(r.snapshot(ctx)[provider].manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED)
}

func (r *Router) SendSMS(ctx context.Context, request *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	return ask(ctx, r, sending(request.GetProviderId(), request.GetCredentials()), providerexec.Executor.SendSMS, request)
}

// SendWhatsApp uses the configured provider executor without falling back during an outage.
func (r *Router) SendWhatsApp(ctx context.Context, request *integrationv1.SendWhatsAppRequest) (*integrationv1.SendWhatsAppResponse, error) {
	return ask(ctx, r, sending(request.GetProviderId(), request.GetCredentials()), providerexec.Executor.SendWhatsApp, request)
}

// SendMobilePush uses the configured provider executor without falling back during an outage.
func (r *Router) SendMobilePush(ctx context.Context, request *integrationv1.SendMobilePushRequest) (*integrationv1.SendMobilePushResponse, error) {
	return ask(ctx, r, sending(request.GetProviderId(), request.GetCredentials()), providerexec.Executor.SendMobilePush, request)
}

// ListWhatsAppTemplates reads a Messaging account's templates through the selected executor.
func (r *Router) ListWhatsAppTemplates(ctx context.Context, req *integrationv1.ListWhatsAppTemplatesRequest) (*integrationv1.ListWhatsAppTemplatesResponse, error) {
	return ask(ctx, r, asking(req.GetProviderId(), req.GetCredentials()), providerexec.Executor.ListWhatsAppTemplates, req)
}

// SendEmail uses the configured provider executor without falling back during an outage.
func (r *Router) SendEmail(ctx context.Context, request *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	return ask(ctx, r, sending(request.GetProviderId(), request.GetCredentials()), providerexec.Executor.SendEmail, request)
}

func (r *Router) SendTelegram(ctx context.Context, request *integrationv1.SendTelegramRequest) (*integrationv1.SendTelegramResponse, error) {
	return ask(ctx, r, sending(request.GetProviderId(), request.GetCredentials()), providerexec.Executor.SendTelegram, request)
}

func (r *Router) AcknowledgeTelegram(ctx context.Context, request *integrationv1.AcknowledgeTelegramRequest) (*integrationv1.AcknowledgeTelegramResponse, error) {
	return ask(ctx, r, acknowledging(request.GetProviderId(), request.GetCredentials()), providerexec.Executor.AcknowledgeTelegram, request)
}

func (r *Router) VerifyCallback(ctx context.Context, request *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	account := credentialsUnlessOAuth(request.GetCredentials(), request.GetOauth())
	// A report is checked where it arrived: the service is not called, and it just spoke. An unavailable
	// verifier is retryable by the callback sender.
	return ask(ctx, r, call{provider: request.GetProviderId(), account: account}, providerexec.Executor.VerifyCallback, request)
}

// sending and asking are calls that count the account by one value: the first a send, whose lost
// answer counts against the service.
func sending(provider string, account any) call {
	return call{provider: provider, account: account, identity: account, judge: sent, waits: true}
}

// acknowledging is the answer to a press of a Telegram button: it is judged as a send and, being no
// message of a queue, waits for no place (ADR 0351).
func acknowledging(provider string, account any) call {
	return call{provider: provider, account: account, identity: account, judge: sent}
}

func asking(provider string, account any) call {
	return call{provider: provider, account: account, identity: account, judge: replied}
}

// accountRequest is a request that names its account beside its credentials.
type accountRequest interface {
	GetProviderId() string
	GetAccountId() string
	GetCredentials() map[string]string
	GetOauth() *integrationv1.OAuthConnection
}

// namedCall is the call of a request that names its account.
func namedCall(req accountRequest) call {
	return call{provider: req.GetProviderId(), account: req.GetAccountId(), identity: identityOf(req), judge: replied}
}

// identityOf is the account of such a request by what reaches it: the credentials, the
// OAuth account where there are none, and else the account's id.
func identityOf(req accountRequest) any {
	if len(req.GetCredentials()) != 0 {
		return req.GetCredentials()
	}
	if oauth := req.GetOauth(); oauth != nil {
		return oauth.GetAccount()
	}
	return req.GetAccountId()
}

// credentialsUnlessOAuth is the account of a request: its OAuth account, else its credentials.
func credentialsUnlessOAuth[O interface {
	comparable
	GetAccount() string
}](credentials map[string]string, oauth O) any {
	var none O
	if oauth != none {
		return oauth.GetAccount()
	}
	return credentials
}

// ValidName checks an operator-assigned executor name.
func ValidName(name string) bool {
	return name != "" && name != Embedded && strings.TrimSpace(name) == name
}

// MigrateSettings translates stored settings to the version the selected executor writes.
func (r *Router) MigrateSettings(ctx context.Context, req *integrationv1.MigrateSettingsRequest) (*integrationv1.MigrateSettingsResponse, error) {
	return ask(ctx, r, call{provider: req.GetProviderId(), account: req.GetSettings()}, providerexec.Executor.MigrateSettings, req)
}

// ListOptions reads resources through the same executor selected for the provider's uses.
func (r *Router) ListOptions(ctx context.Context, request *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	return ask(ctx, r, asking(request.GetProviderId(), request.GetCredentials()), providerexec.Executor.ListOptions, request)
}

// ListConsentForms reads the forms of a Provider account through the selected executor.
func (r *Router) ListConsentForms(ctx context.Context, req *integrationv1.ListConsentFormsRequest) (*integrationv1.ListConsentFormsResponse, error) {
	return ask(ctx, r, namedCall(req), providerexec.Executor.ListConsentForms, req)
}

// checking is the check of an account, which is also the test call of a paused one.
func checking(request *integrationv1.CheckConnectionRequest) call {
	operation := asking(request.GetProviderId(), credentialsUnlessOAuth(request.GetCredentials(), request.GetOauth()))
	operation.check = true
	if request.GetWarehouseFeed() != "" {
		operation.timeout = feedCheckTimeout
	}
	return operation
}

// CheckConnection uses the selected executor and its current routing policy.
func (r *Router) CheckConnection(ctx context.Context, request *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return ask(ctx, r, checking(request), providerexec.Executor.CheckConnection, request)
}

func (r *Router) OAuth(ctx context.Context, req *integrationv1.OAuthRequest) (*integrationv1.OAuthResponse, error) {
	operation := asking(req.GetProviderId(), req.GetAccount())
	if req.GetBegin() != nil || req.GetVerifyCallback() != nil {
		// The address to authorize at is built, and a callback verified, without calling the service.
		operation.judge = nil
	}
	return ask(ctx, r, operation, providerexec.Executor.OAuth, req)
}

func (r *Router) InspectHook(ctx context.Context, req *integrationv1.InspectHookRequest) (*integrationv1.InspectHookResponse, error) {
	return ask(ctx, r, asking(req.GetProviderId(), req.GetCredentials()), providerexec.Executor.InspectHook, req)
}

func (r *Router) ConfigureHook(ctx context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	return ask(ctx, r, asking(req.GetProviderId(), req.GetCredentials()), providerexec.Executor.ConfigureHook, req)
}

func (r *Router) SetTopicSubscription(ctx context.Context, req *integrationv1.TopicSubscriptionRequest) (*integrationv1.TopicSubscriptionResponse, error) {
	return ask(ctx, r, namedCall(req), providerexec.Executor.SetTopicSubscription, req)
}

// ResolveNotification reads a verified reference through the Provider's selected executor.
func (r *Router) ResolveNotification(ctx context.Context, req *integrationv1.ResolveNotificationRequest) (*integrationv1.ResolveNotificationResponse, error) {
	return ask(ctx, r, namedCall(req), providerexec.Executor.ResolveNotification, req)
}

// ReadImportPage reads through the executor selected for the Provider account.
func (r *Router) ReadImportPage(ctx context.Context, request *integrationv1.ReadImportPageRequest) (*integrationv1.ReadImportPageResponse, error) {
	return ask(ctx, r, namedCall(request), providerexec.Executor.ReadImportPage, request)
}

// ReplaceAdAudience sends a list through the executor selected for the Provider. The call reads the
// list while it runs, so it has the time the contract gives the longest call, not the usual one. That
// long, it is never the test call of a paused Provider: a list held back by a pause has the account
// checked, which is the test once one is due, so that a Provider whose only calls are lists leaves it.
func (r *Router) ReplaceAdAudience(ctx context.Context, target *integrationv1.AdAudienceTarget, members providerexec.AdAudienceList) (*integrationv1.ReplaceAdAudienceResponse, error) {
	executor := r.executor(ctx, target.GetProviderId())
	if executor == nil {
		return nil, errUnavailable
	}
	operation := namedCall(target)
	operation.timeout, operation.long = providerexec.MaxCallDuration, true
	response, err := execute(ctx, &r.guard, operation, func(ctx context.Context, target *integrationv1.AdAudienceTarget) (*integrationv1.ReplaceAdAudienceResponse, error) {
		return executor.ReplaceAdAudience(ctx, target, members)
	}, target)
	if _, paused := errors.AsType[*PausedError](err); paused {
		request := &integrationv1.CheckConnectionRequest{
			ProviderId: target.GetProviderId(), SettingsVersion: target.GetSettingsVersion(),
			Credentials: target.GetCredentials(), Oauth: target.GetOauth(),
		}
		// A grant names its account itself.
		if request.GetOauth() == nil {
			request.AccountId = target.GetAccountId()
		}
		r.checkAccount(ctx, executor, namedCall(target), request)
	}
	return response, err
}

// LoadWarehouseTable loads a table through the executor selected for the Provider. It reads its rows
// while it runs, so it has the time of the longest call and is never the test call of a paused
// Provider, as ReplaceAdAudience. The feeds have a queue of their own, so the Provider's share of the
// workers does not hold: with one database in use it would only leave half of them idle.
func (r *Router) LoadWarehouseTable(ctx context.Context, target *integrationv1.WarehouseTableTarget, removals providerexec.WarehouseRemovalList, rows providerexec.WarehouseRowList) (*integrationv1.LoadWarehouseTableResponse, error) {
	return warehouse(ctx, r, target, func(executor providerexec.Executor, ctx context.Context) (*integrationv1.LoadWarehouseTableResponse, error) {
		return executor.LoadWarehouseTable(ctx, target, removals, rows)
	})
}

// SwapWarehouseTable puts a table that was loaded anew in the place of the present one through the
// executor selected for the Provider, admitted as a load: how long the customer's database takes over it
// is as little known.
func (r *Router) SwapWarehouseTable(ctx context.Context, target *integrationv1.WarehouseTableTarget) (*integrationv1.SwapWarehouseTableResponse, error) {
	return warehouse(ctx, r, target, func(executor providerexec.Executor, ctx context.Context) (*integrationv1.SwapWarehouseTableResponse, error) {
		return executor.SwapWarehouseTable(ctx, target)
	})
}

// warehouse makes a call to the customer's own database.
func warehouse[Response any](
	ctx context.Context, r *Router, target *integrationv1.WarehouseTableTarget, send func(providerexec.Executor, context.Context) (*Response, error),
) (*Response, error) {
	executor := r.executor(ctx, target.GetProviderId())
	if executor == nil {
		return nil, errUnavailable
	}
	account := asking(target.GetProviderId(), credentialsUnlessOAuth(target.GetCredentials(), target.GetOauth()))
	account.ownServer, account.ownQueue = true, true
	operation := account
	operation.timeout, operation.long = providerexec.MaxCallDuration, true
	response, err := execute(ctx, &r.guard, operation, func(ctx context.Context, _ *integrationv1.WarehouseTableTarget) (*Response, error) {
		return send(executor, ctx)
	}, target)
	if _, paused := errors.AsType[*PausedError](err); paused {
		r.checkAccount(ctx, executor, account, &integrationv1.CheckConnectionRequest{
			ProviderId: target.GetProviderId(), SettingsVersion: target.GetSettingsVersion(),
			Credentials: target.GetCredentials(), Oauth: target.GetOauth(),
		})
	}
	return response, err
}

// checkAccount checks the account of a call held back by a pause, as the breakers' test call. What it
// answers is heard by the breakers alone.
func (r *Router) checkAccount(ctx context.Context, executor providerexec.ConnectionChecker, operation call, request *integrationv1.CheckConnectionRequest) {
	operation.check = true
	if _, err := execute(ctx, &r.guard, operation, executor.CheckConnection, request); err != nil {
		slog.DebugContext(ctx, "the check of a paused account said nothing", "provider", request.GetProviderId(), "error", err)
	}
}

// ReadAdAudience reads a list's state through the executor selected for the Provider.
func (r *Router) ReadAdAudience(ctx context.Context, req *integrationv1.ReadAdAudienceRequest) (*integrationv1.ReadAdAudienceResponse, error) {
	return ask(ctx, r, namedCall(req), providerexec.Executor.ReadAdAudience, req)
}

// DeleteAdAudience deletes a list through the executor selected for the Provider.
func (r *Router) DeleteAdAudience(ctx context.Context, req *integrationv1.DeleteAdAudienceRequest) (*integrationv1.DeleteAdAudienceResponse, error) {
	return ask(ctx, r, namedCall(req), providerexec.Executor.DeleteAdAudience, req)
}

// ReadAdSpend reads a page of what an ad account spent through the executor selected for the Provider.
func (r *Router) ReadAdSpend(ctx context.Context, req *integrationv1.ReadAdSpendRequest) (*integrationv1.ReadAdSpendResponse, error) {
	return ask(ctx, r, namedCall(req), providerexec.Executor.ReadAdSpend, req)
}

// Manifest is what the selected executor lists for the Provider id, nil when it does not list it, and
// why it cannot run it: the zero Status for one it runs.
func (r *Router) Manifest(ctx context.Context, id string) (*integrationv1.ProviderManifest, Status) {
	item := r.snapshot(ctx)[id]
	return proto.CloneOf(item.manifest), item.status
}

// ForwardedSettingsVersion returns the declared settings version of an available forwarded source.
func (r *Router) ForwardedSettingsVersion(ctx context.Context, id string) uint32 {
	manifest, status := r.Manifest(ctx, id)
	if status != "" {
		return 0
	}
	return forwardedSettingsVersion(manifest)
}

func forwardedSettingsVersion(manifest *integrationv1.ProviderManifest) uint32 {
	if manifest.GetDataSource().GetReceiveEvents().GetMode() != integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_FORWARDED {
		return 0
	}
	return manifest.GetSettingsVersion()
}

// NormalizeEventSource sends an authenticated body through the selected executor.
func (r *Router) NormalizeEventSource(ctx context.Context, req *integrationv1.NormalizeEventSourceRequest) (*integrationv1.NormalizeEventSourceResponse, error) {
	selected := r.snapshot(ctx)[req.GetProviderId()]
	if selected.status != "" || req.GetSettingsVersion() == 0 ||
		forwardedSettingsVersion(selected.manifest) != req.GetSettingsVersion() {
		return nil, errUnavailable
	}
	executor := r.sources[selected.source]
	if executor == nil {
		return nil, errUnavailable
	}
	return executor.NormalizeEventSource(ctx, req)
}
