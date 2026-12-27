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
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	providerexec "github.com/getsphericon/integrations"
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
		if !r.permitted(id, observed.manifest) {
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
	if !r.permitted(id, manifest) {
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
	if selected == "" || selected == old.Source || old.Manifest == nil || !r.permitted(id, old.Manifest) {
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

func (r *Router) permitted(id string, manifest *integrationv1.ProviderManifest) bool {
	if r.policy.Allowed != nil && !slices.Contains(r.policy.Allowed, id) {
		return false
	}
	return manifest.GetMaturity() != integrationv1.Maturity_MATURITY_EXPERIMENTAL ||
		slices.Contains(r.policy.Experimental, id)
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
			case errors.Is(err, providerexec.ErrIncompatibleProtocol):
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

func (r *Router) SendSMS(ctx context.Context, request *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	executor, status := r.resolve(ctx, request.GetProviderId())
	if executor != nil {
		var account any = request.GetCredentials()
		if len(request.GetCredentials()) == 0 {
			account = request.GetApiKey()
		}
		out, err := execute(ctx, &r.guard, sending(request.GetProviderId(), account), executor.SendSMS, request)
		if diagnostic, held := heldBack(err); held {
			return &integrationv1.SendSMSResponse{
				Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic,
				FailureKind: integrationv1.FailureKind_FAILURE_KIND_THROTTLED,
			}, nil
		}
		return out, err
	}
	diagnostic, kind := notHandedOver(status)
	return &integrationv1.SendSMSResponse{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic, FailureKind: kind}, nil
}

// SendWhatsApp uses the configured provider executor without falling back during an outage.
func (r *Router) SendWhatsApp(ctx context.Context, request *integrationv1.SendWhatsAppRequest) (*integrationv1.SendWhatsAppResponse, error) {
	selected, status := r.resolve(ctx, request.GetProviderId())
	if executor, ok := selected.(providerexec.WhatsAppExecutor); ok {
		out, err := execute(ctx, &r.guard, sending(request.GetProviderId(), request.GetCredentials()), executor.SendWhatsApp, request)
		if diagnostic, held := heldBack(err); held {
			return &integrationv1.SendWhatsAppResponse{
				Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic,
				FailureKind: integrationv1.FailureKind_FAILURE_KIND_THROTTLED,
			}, nil
		}
		return out, err
	}
	diagnostic, kind := notHandedOver(status)
	return &integrationv1.SendWhatsAppResponse{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic, FailureKind: kind}, nil
}

// ListWhatsAppTemplates reads a Messaging account's templates through the selected executor.
func (r *Router) ListWhatsAppTemplates(ctx context.Context, req *integrationv1.ListWhatsAppTemplatesRequest) (*integrationv1.ListWhatsAppTemplatesResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.WhatsAppTemplateLister); ok {
		return execute(ctx, &r.guard, asking(req.GetProviderId(), req.GetCredentials()), executor.ListWhatsAppTemplates, req)
	}
	return nil, errUnavailable
}

// SendEmail uses the configured provider executor without falling back during an outage.
func (r *Router) SendEmail(ctx context.Context, request *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	selected, status := r.resolve(ctx, request.GetProviderId())
	if executor, ok := selected.(providerexec.EmailExecutor); ok {
		return sendEmail(ctx, &r.guard, executor, request)
	}
	diagnostic, kind := notHandedOver(status)
	return &integrationv1.SendEmailResponse{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic, FailureKind: kind}, nil
}

func sendEmail(ctx context.Context, g *guard, executor providerexec.EmailExecutor, request *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	out, err := execute(ctx, g, sending(request.GetProviderId(), request.GetCredentials()), executor.SendEmail, request)
	if diagnostic, held := heldBack(err); held {
		return &integrationv1.SendEmailResponse{
			Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic,
			FailureKind: integrationv1.FailureKind_FAILURE_KIND_THROTTLED,
		}, nil
	}
	return out, err
}

func (r *Router) SendTelegram(ctx context.Context, request *integrationv1.SendTelegramRequest) (*integrationv1.SendTelegramResponse, error) {
	selected, status := r.resolve(ctx, request.GetProviderId())
	if executor, ok := selected.(providerexec.TelegramExecutor); ok {
		out, err := execute(ctx, &r.guard, sending(request.GetProviderId(), request.GetCredentials()), executor.SendTelegram, request)
		if diagnostic, held := heldBack(err); held {
			return &integrationv1.SendTelegramResponse{
				Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, ErrorCode: http.StatusTooManyRequests,
				Diagnostic: diagnostic,
			}, nil
		}
		return out, err
	}
	diagnostic, kind := notHandedOver(status)
	return &integrationv1.SendTelegramResponse{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, ErrorCode: telegramCode(kind), Diagnostic: diagnostic}, nil
}

func (r *Router) AcknowledgeTelegram(ctx context.Context, request *integrationv1.AcknowledgeTelegramRequest) (*integrationv1.AcknowledgeTelegramResponse, error) {
	selected, status := r.resolve(ctx, request.GetProviderId())
	if executor, ok := selected.(providerexec.TelegramExecutor); ok {
		out, err := execute(ctx, &r.guard, acknowledging(request.GetProviderId(), request.GetCredentials()), executor.AcknowledgeTelegram, request)
		if diagnostic, held := heldBack(err); held {
			return &integrationv1.AcknowledgeTelegramResponse{
				Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, ErrorCode: http.StatusTooManyRequests,
				Diagnostic: diagnostic,
			}, nil
		}
		return out, err
	}
	diagnostic, kind := notHandedOver(status)
	return &integrationv1.AcknowledgeTelegramResponse{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, ErrorCode: telegramCode(kind), Diagnostic: diagnostic}, nil
}

// notHandedOver is the refusal of a send that no executor takes, not handed to the Provider: one to
// try again while the executor is unavailable, else one this Instance does not support.
func notHandedOver(status Status) (integrationv1.Diagnostic, integrationv1.FailureKind) {
	if status == Unavailable {
		return integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE, integrationv1.FailureKind_FAILURE_KIND_THROTTLED
	}
	return integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_UNAVAILABLE, integrationv1.FailureKind_FAILURE_KIND_UNSUPPORTED
}

// telegramCode is the error code of a Telegram refusal of that kind: 429 for a throttled one.
func telegramCode(kind integrationv1.FailureKind) int32 {
	if kind == integrationv1.FailureKind_FAILURE_KIND_THROTTLED {
		return http.StatusTooManyRequests
	}
	return 0
}

func (r *Router) VerifyCallback(ctx context.Context, request *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	if executor := r.executor(ctx, request.GetProviderId()); executor != nil {
		if callbacks, ok := executor.(providerexec.CallbackExecutor); ok {
			account := credentialsUnlessOAuth(request.GetCredentials(), request.GetOauth())
			// A report is checked where it arrived: the service is not called, and it just spoke.
			return execute(ctx, &r.guard, call{provider: request.GetProviderId(), account: account}, callbacks.VerifyCallback, request)
		}
	}
	// An unavailable verifier is retryable by the callback sender.
	return nil, errUnavailable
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

// heldBack is what a send the router did not hand over is refused with.
func heldBack(err error) (integrationv1.Diagnostic, bool) {
	if errors.Is(err, errSaturated) {
		return integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED, true
	}
	_, paused := errors.AsType[*PausedError](err)
	return integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE, paused || errors.Is(err, errNeverSent)
}

// ValidName checks an operator-assigned executor name.
func ValidName(name string) bool {
	return name != "" && name != Embedded && strings.TrimSpace(name) == name
}

// MigrateSettings translates stored settings to the version the selected executor writes.
func (r *Router) MigrateSettings(ctx context.Context, req *integrationv1.MigrateSettingsRequest) (*integrationv1.MigrateSettingsResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.SettingsMigrator); ok {
		return execute(ctx, &r.guard, call{provider: req.GetProviderId(), account: req.GetSettings()}, executor.MigrateSettings, req)
	}
	return nil, errUnavailable
}

// ListOptions reads resources through the same executor selected for the provider's uses.
func (r *Router) ListOptions(ctx context.Context, request *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	if executor, ok := r.executor(ctx, request.GetProviderId()).(providerexec.OptionLister); ok {
		return execute(ctx, &r.guard, asking(request.GetProviderId(), request.GetCredentials()), executor.ListOptions, request)
	}
	return nil, errUnavailable
}

// ListConsentForms reads the forms of a Provider account through the selected executor.
func (r *Router) ListConsentForms(ctx context.Context, req *integrationv1.ListConsentFormsRequest) (*integrationv1.ListConsentFormsResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.ConsentFormLister); ok {
		return execute(ctx, &r.guard, namedCall(req), executor.ListConsentForms, req)
	}
	return nil, errUnavailable
}

// CheckConnection uses the selected executor and its current routing policy.
func checkConnection(ctx context.Context, g *guard, checker providerexec.ConnectionChecker, request *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	operation := asking(request.GetProviderId(), credentialsUnlessOAuth(request.GetCredentials(), request.GetOauth()))
	operation.check = true
	return execute(ctx, g, operation, checker.CheckConnection, request)
}

func (r *Router) CheckConnection(ctx context.Context, request *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if executor := r.executor(ctx, request.GetProviderId()); executor != nil {
		if checker, ok := executor.(providerexec.ConnectionChecker); ok {
			return checkConnection(ctx, &r.guard, checker, request)
		}
	}
	return nil, errUnavailable
}

func (r *Router) OAuth(ctx context.Context, req *integrationv1.OAuthRequest) (*integrationv1.OAuthResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.OAuthExecutor); ok {
		operation := asking(req.GetProviderId(), req.GetAccount())
		if req.GetBegin() != nil || req.GetVerifyCallback() != nil {
			// The address to authorize at is built, and a callback verified, without calling the service.
			operation.judge = nil
		}
		return execute(ctx, &r.guard, operation, executor.OAuth, req)
	}
	return nil, errUnavailable
}

func (r *Router) InspectHook(ctx context.Context, req *integrationv1.InspectHookRequest) (*integrationv1.InspectHookResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.HookConfigurer); ok {
		return execute(ctx, &r.guard, asking(req.GetProviderId(), req.GetCredentials()), executor.InspectHook, req)
	}
	return nil, errUnavailable
}

func (r *Router) ConfigureHook(ctx context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.HookConfigurer); ok {
		return execute(ctx, &r.guard, asking(req.GetProviderId(), req.GetCredentials()), executor.ConfigureHook, req)
	}
	return nil, errUnavailable
}

func (r *Router) SetTopicSubscription(ctx context.Context, req *integrationv1.TopicSubscriptionRequest) (*integrationv1.TopicSubscriptionResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.TopicSubscriber); ok {
		return execute(ctx, &r.guard, namedCall(req), executor.SetTopicSubscription, req)
	}
	return nil, errUnavailable
}

// ResolveNotification reads a verified reference through the Provider's selected executor.
func (r *Router) ResolveNotification(ctx context.Context, req *integrationv1.ResolveNotificationRequest) (*integrationv1.ResolveNotificationResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.NotificationResolver); ok {
		return execute(ctx, &r.guard, namedCall(req), executor.ResolveNotification, req)
	}
	return nil, errUnavailable
}

// ReadImportPage reads through the executor selected for the Provider account.
func (r *Router) ReadImportPage(ctx context.Context, request *integrationv1.ReadImportPageRequest) (*integrationv1.ReadImportPageResponse, error) {
	if executor, ok := r.executor(ctx, request.GetProviderId()).(providerexec.ImportStreamReader); ok {
		return execute(ctx, &r.guard, namedCall(request), executor.ReadImportPage, request)
	}
	return nil, errUnavailable
}

// ReplaceAdAudience sends a list through the executor selected for the Provider. The call reads the
// list while it runs, so it has the time the contract gives the longest call, not the usual one. That
// long, it is never the test call of a paused Provider: a list held back by a pause has the account
// checked, which is the test once one is due, so that a Provider whose only calls are lists leaves it.
func (r *Router) ReplaceAdAudience(ctx context.Context, target *integrationv1.AdAudienceTarget, members providerexec.AdAudienceList) (*integrationv1.ReplaceAdAudienceResponse, error) {
	selected := r.executor(ctx, target.GetProviderId())
	executor, ok := selected.(providerexec.AdAudienceExecutor)
	if !ok {
		return nil, errUnavailable
	}
	checker, checks := selected.(providerexec.ConnectionChecker)
	operation := namedCall(target)
	// An executor that checks no account has no shorter call to test with.
	operation.timeout, operation.long = providerexec.MaxCallDuration, checks
	response, err := execute(ctx, &r.guard, operation, func(ctx context.Context, target *integrationv1.AdAudienceTarget) (*integrationv1.ReplaceAdAudienceResponse, error) {
		return executor.ReplaceAdAudience(ctx, target, members)
	}, target)
	if _, paused := errors.AsType[*PausedError](err); paused && checks {
		r.checkAccount(ctx, checker, target)
	}
	return response, err
}

// checkAccount checks the account of target as the breakers' test call. What it answers is heard by
// the breakers alone.
func (r *Router) checkAccount(ctx context.Context, checker providerexec.ConnectionChecker, target *integrationv1.AdAudienceTarget) {
	request := &integrationv1.CheckConnectionRequest{
		ProviderId: target.GetProviderId(), SettingsVersion: target.GetSettingsVersion(),
		Credentials: target.GetCredentials(), Oauth: target.GetOauth(),
	}
	// A grant names its account itself.
	if request.GetOauth() == nil {
		request.AccountId = target.GetAccountId()
	}
	operation := namedCall(target)
	operation.check = true
	if _, err := execute(ctx, &r.guard, operation, checker.CheckConnection, request); err != nil {
		slog.DebugContext(ctx, "the check of a paused account said nothing", "provider", target.GetProviderId(), "error", err)
	}
}

// ReadAdAudience reads a list's state through the executor selected for the Provider.
func (r *Router) ReadAdAudience(ctx context.Context, req *integrationv1.ReadAdAudienceRequest) (*integrationv1.ReadAdAudienceResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.AdAudienceExecutor); ok {
		return execute(ctx, &r.guard, namedCall(req), executor.ReadAdAudience, req)
	}
	return nil, errUnavailable
}

// DeleteAdAudience deletes a list through the executor selected for the Provider.
func (r *Router) DeleteAdAudience(ctx context.Context, req *integrationv1.DeleteAdAudienceRequest) (*integrationv1.DeleteAdAudienceResponse, error) {
	if executor, ok := r.executor(ctx, req.GetProviderId()).(providerexec.AdAudienceExecutor); ok {
		return execute(ctx, &r.guard, namedCall(req), executor.DeleteAdAudience, req)
	}
	return nil, errUnavailable
}

// Manifest is what executor lists for the Provider id, nil when it does not list it, and why a
// Router cannot run it: the zero Status for one it runs and for any other executor.
func Manifest(ctx context.Context, executor interface {
	ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error)
}, id string,
) (*integrationv1.ProviderManifest, Status, error) {
	if router, ok := executor.(*Router); ok {
		item := router.snapshot(ctx)[id]
		return proto.CloneOf(item.manifest), item.status, nil
	}
	manifests, err := executor.ListProviders(ctx)
	if err != nil {
		return nil, "", err
	}
	for _, manifest := range manifests {
		if manifest.GetProviderId() == id {
			return manifest, "", nil
		}
	}
	return nil, "", nil
}

// ForwardedSettingsVersion returns the declared settings version of an available forwarded source.
func ForwardedSettingsVersion(ctx context.Context, executor interface {
	ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error)
}, id string,
) uint32 {
	manifest, status, err := Manifest(ctx, executor, id)
	if err != nil || status != "" {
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
	if executor, ok := r.sources[selected.source].(providerexec.EventSourceNormalizer); ok {
		return executor.NormalizeEventSource(ctx, req)
	}
	return nil, errUnavailable
}
