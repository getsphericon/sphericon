// Package providercatalog interprets installed adapter manifests for Workspace setup.
package providercatalog

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/url"
	"slices"
	"sync/atomic"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/tidwall/sjson"

	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerfeatures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// ErrSetupUnsupported is a Provider that is not installed, cannot be set up this way or has no use
// schema for what is asked: a refusal, where a manifest the app cannot read is a fault.
var ErrSetupUnsupported = validation.Refuse("provider setup unsupported", i18n.ErrorsProviderSetupUnsupported)

var (
	errCatalogUnavailable = validation.Unavailable("provider catalog unavailable", i18n.ErrorsProviderCatalogUnavailable)
	errEventSourceUnknown = validation.InvalidReference("unknown event source platform", i18n.ErrorsProviderSetupUnsupported)
)

type Module struct {
	logos     atomic.Pointer[map[string][]byte]
	executor  providerexec.Executor
	oauthApps map[providers.ID]OAuthApp
}

func New(executor providerexec.Executor) *Module {
	return &Module{executor: executor}
}

// PeriodicQuotaProviders uses the selected adapters' current snapshot. A cached
// manifest remains visible during an outage, but cannot authorize background work.
func (m *Module) PeriodicQuotaProviders(ctx context.Context) ([]providers.ID, error) {
	return m.providersWhere(ctx, func(manifest *integrationv1.ProviderManifest) bool { return manifest.GetPeriodicSendQuota() })
}

// MailFromProviders are the Providers whose accounts keep a Sending domain's envelope (the
// manifest's reads_mail_from), each with the permission its account needs to read it (the
// manifest's mail_from_permission), on the same current snapshot.
func (m *Module) MailFromProviders(ctx context.Context) (map[providers.ID]string, error) {
	manifests, err := m.current(ctx)
	if err != nil {
		return nil, err
	}
	result := map[providers.ID]string{}
	for _, manifest := range manifests {
		if manifest.GetReadsMailFrom() {
			result[ManifestID(manifest)] = manifest.GetMailFromPermission()
		}
	}
	return result, nil
}

func (m *Module) providersWhere(ctx context.Context, opted func(*integrationv1.ProviderManifest) bool) ([]providers.ID, error) {
	manifests, err := m.current(ctx)
	if err != nil {
		return nil, err
	}
	var result []providers.ID
	for _, manifest := range manifests {
		if opted(manifest) {
			result = append(result, ManifestID(manifest))
		}
	}
	return result, nil
}

// current is the manifests of the selected adapters' current snapshot.
func (m *Module) current(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	observations, err := m.observations(ctx, false)
	if err != nil {
		return nil, errCatalogUnavailable
	}
	var result []*integrationv1.ProviderManifest
	for _, item := range observations {
		if item.Status == "" {
			result = append(result, item.Manifest)
		}
	}
	return result, nil
}

// SetupSection is one piece of an installed Provider's setup guide.
type SetupSection struct {
	Title string
	Body  string
}

// Entry describes a Provider's installed implementation and the setup this app understands.
type Entry struct {
	LogoHash               string
	ProviderID             providers.ID
	DisplayName            string
	Description            string
	DocumentationURL       string
	IconURL                string
	SetupInstructions      string
	EventSourceAvailable   bool
	StoreProvider          bool
	CanAddEventSourceInput bool
	CanAuthorizeAccount    bool
	EventSourceSetup       *SetupStatus
	SetupSections          []SetupSection
	Maturity               *Maturity
	Categories             []Category
	Capabilities           []Capability
	Setup                  SetupStatus
	// Unsupported is why Setup is SetupUnsupportedProvider, when a setup schema is the cause.
	Unsupported   *Unsupported
	AccountSchema string
	// UseSchemas are the sender schemas of the sending Capabilities, keyed by Capability.
	UseSchemas map[Capability]string
	// SendingChannels are the Channels the Provider sends on, in the Channels' order: the ones its use
	// schemas are for.
	SendingChannels   []channels.Channel
	SendersPerAccount SendersPerAccount
	AccountNoun       string
	AccountNounPlural string
	BuiltIn           bool
	InboundAdapters   []InboundAdapter
	// SendPerSecond is the Provider's own send rate for one sender; nil when it names none.
	SendPerSecond *int
	// SetupSteps are the parts of an account's setup after its credentials, in the order the page
	// shows them.
	SetupSteps []SetupStep
	settings   Setup
}

// SetupStep is a part of an account's setup that follows its credentials.
type SetupStep string

const (
	StepSendingDomain         SetupStep = "sendingDomain"
	StepDeliveryNotifications SetupStep = "deliveryNotifications"
	StepBusinessDetails       SetupStep = "businessDetails"
)

// setupSteps are the steps of an account of the Provider: a Sending domain and business details
// for what sends email, delivery notifications when the Provider takes callbacks. They come from
// the Channel, the Capabilities and the Inbound adapters, never from the Provider's id (ADR 0319).
// A Built-in provider sends nothing outside, so it has none.
func setupSteps(manifest *integrationv1.ProviderManifest) []SetupStep {
	if manifest.GetBuiltIn() {
		return []SetupStep{}
	}
	capabilities := manifest.GetCapabilities()
	email := slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_EMAIL_SEND)
	steps := []SetupStep{}
	if email {
		steps = append(steps, StepSendingDomain)
	}
	if len(manifest.GetInboundAdapters()) > 0 || slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_SMS_CALLBACK_SETUP) {
		steps = append(steps, StepDeliveryNotifications)
	}
	if email {
		steps = append(steps, StepBusinessDetails)
	}
	return steps
}

// sendingChannels are the Channels the use schemas are for, in the Channels' order: what the
// Provider can send, whether or not any sender of it exists yet.
func sendingChannels(uses map[Capability]string) []channels.Channel {
	out := []channels.Channel{}
	for _, channel := range channels.All() {
		if capability, ok := SenderCapability(channel); ok && uses[capability] != "" {
			out = append(out, channel)
		}
	}
	return out
}

// SendersPerAccount is how many senders one account of a Provider takes.
type SendersPerAccount string

const (
	SendersOne  SendersPerAccount = "one"
	SendersMany SendersPerAccount = "many"
)

// InboundAdapter is an inbound callback adapter a Provider accepts.
type InboundAdapter struct {
	Name          string
	SigningScheme string
	SecretSchema  string
}

// sendingCapabilities are the Capabilities whose use schema is a sender's fields.
var sendingCapabilities = []integrationv1.Capability{
	integrationv1.Capability_CAPABILITY_EMAIL_SEND,
	integrationv1.Capability_CAPABILITY_SMS_SEND,
	integrationv1.Capability_CAPABILITY_TELEGRAM_BOT,
}

func useSchemas(manifest *integrationv1.ProviderManifest) map[Capability]string {
	schemas := make(map[Capability]string)
	for _, capability := range sendingCapabilities {
		if schema := manifest.GetUseSchemasJson()[capability.String()]; schema != "" {
			schemas[capabilityNames[capability]] = schema
		}
	}
	return schemas
}

func sendersPerAccountOf(manifest *integrationv1.ProviderManifest) SendersPerAccount {
	if manifest.GetSendersPerAccount() == integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_ONE {
		return SendersOne
	}
	return SendersMany
}

func sendPerSecond(manifest *integrationv1.ProviderManifest) *int {
	if rate := int(manifest.GetSendPerSecond()); rate > 0 {
		return &rate
	}
	return nil
}

func inboundAdapters(manifest *integrationv1.ProviderManifest) []InboundAdapter {
	adapters := make([]InboundAdapter, 0, len(manifest.GetInboundAdapters()))
	for _, adapter := range manifest.GetInboundAdapters() {
		adapters = append(adapters, InboundAdapter{
			Name: adapter.GetName(), SigningScheme: adapter.GetSigningScheme(), SecretSchema: adapter.GetSecretSchemaJson(),
		})
	}
	return adapters
}

// accountNouns are the Provider's words for an account, "account" and "accounts" when it names none.
func accountNouns(manifest *integrationv1.ProviderManifest) (singular, plural string) {
	singular = cmp.Or(manifest.GetAccountNoun(), "account")
	plural = manifest.GetAccountNounPlural()
	if plural == "" {
		plural = singular + "s"
		if manifest.GetAccountNoun() == "" {
			plural = "accounts"
		}
	}
	return singular, plural
}

// Entries reads only the chosen executor. It never falls back to embedded metadata for
// remote providers, since the compatibility decision must describe the configured adapter.
func (m *Module) Entries(ctx context.Context) ([]Entry, error) {
	return m.entries(ctx, true)
}

// SetupEntries keeps the manifest's field order and annotations for the console,
// but a write-only credential must never arrive as a form default. Schema property
// names are plain identifiers (checkAppRules), so each is one path component.
func (m *Module) SetupEntries(ctx context.Context, role memberrole.Role) ([]Entry, error) {
	entries, err := m.Entries(ctx)
	if err != nil {
		return nil, err
	}
	canAddInput := memberships.Require(role, memberships.PermEventSourcesManage) == nil
	canAuthorize := memberships.Require(role, memberships.PermIntegrationsManage) == nil
	for i := range entries {
		entry := &entries[i]
		entry.CanAddEventSourceInput = canAddInput && entry.EventSourceAvailable
		entry.CanAuthorizeAccount = canAuthorize && entry.Setup == SetupOAuth
		if entry.settings.Account == nil || entry.AccountSchema == "" {
			continue
		}
		for name, field := range entry.settings.Account.Properties {
			if field.WriteOnly {
				entry.AccountSchema, err = sjson.Delete(entry.AccountSchema, "properties."+name+".default")
				if err != nil {
					return nil, errCatalogUnavailable
				}
			}
		}
	}
	return entries, nil
}

func (m *Module) entries(ctx context.Context, refresh bool) ([]Entry, error) {
	observations, err := m.observations(ctx, refresh)
	if err != nil {
		return nil, errCatalogUnavailable
	}
	entries := make([]Entry, 0, len(observations))
	seen := make(map[providers.ID]struct{}, len(observations))
	logos := make(map[string][]byte)
	for _, observation := range observations {
		id := ManifestID(observation.Manifest)
		if id == "" || observation.Manifest.GetDisplayName() == "" {
			return nil, errCatalogUnavailable
		}
		if _, duplicate := seen[id]; duplicate {
			return nil, errCatalogUnavailable
		}
		seen[id] = struct{}{}
		entries = append(entries, m.entry(ctx, observation, refresh, logos))
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(a.ProviderID, b.ProviderID)
	})
	if refresh {
		m.logos.Store(&logos)
	}
	return entries, nil
}

// entry describes one observed Provider; the caller has already checked its identity.
func (m *Module) entry(ctx context.Context, observation providerexecutor.Observation, refresh bool, logos map[string][]byte) Entry {
	manifest := observation.Manifest
	isEventSource := slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_EVENT_SOURCE)
	id := ManifestID(manifest)
	accountJSON := manifest.GetAccountSchemaJson()
	reading := readManifest(manifest)
	settings, status := reading.settings, reading.status
	var unsupported *Unsupported
	if status == SetupUnsupportedProvider {
		if cause, ok := errors.AsType[*schemaError](reading.problem); ok {
			unsupported = &cause.reason
		}
	}
	if reading.problem != nil && refresh {
		// The contract carries the reason; the log keeps the validator's own text for the operator.
		slog.WarnContext(ctx, "provider setup schema is unsupported", "provider", id, "error", reading.problem)
	}
	if status == SetupOAuth {
		if !m.oauthApps[id].ready() {
			status = SetupOAuthNotConfigured
		}
	} else if !UsesAccountSettings(status) {
		accountJSON = ""
	}
	uses := useSchemas(manifest)
	if status != SetupOAuth && !UsesAccountSettings(status) && !manifest.GetBuiltIn() {
		// A Built-in provider has no account, and its use schemas are what its senders take.
		uses = map[Capability]string{}
	}
	sendersPerAccount := sendersPerAccountOf(manifest)
	noun, nounPlural := accountNouns(manifest)
	var eventSetup *SetupStatus
	if isEventSource {
		eventStatus := eventSourceSetup(manifest)
		if observation.Status != "" {
			eventStatus = setupOf(observation.Status)
		}
		eventSetup = &eventStatus
	}
	if observation.Status != "" {
		status = setupOf(observation.Status)
	}
	var hash string
	if refresh {
		hash = logoHash(manifest.GetLogoPng())
		if hash != "" {
			logos[hash] = manifest.GetLogoPng()
		}
	}
	categories := knownNames(manifest.GetCategories(), categoryNames)
	if isEventSource {
		categories = append(categories, CategoryEventSources)
	}
	return Entry{
		LogoHash:             hash,
		ProviderID:           id,
		DisplayName:          manifest.GetDisplayName(),
		Description:          manifest.GetDescription(),
		DocumentationURL:     documentationURL(manifest.GetDocumentationUrl()),
		Maturity:             maturityOf(manifest.GetMaturity()),
		Categories:           categories,
		IconURL:              documentationURL(manifest.GetIconUrl()),
		SetupInstructions:    manifest.GetSetupInstructions(),
		EventSourceAvailable: eventSetup != nil && *eventSetup == SetupEventSource,
		EventSourceSetup:     eventSetup,
		StoreProvider:        providerfeatures.StoreAccount(manifest.GetCapabilities()),
		SetupSections:        setupSections(manifest),
		Capabilities:         knownNames(manifest.GetCapabilities(), capabilityNames),
		Setup:                status,
		Unsupported:          unsupported,
		AccountSchema:        accountJSON,
		UseSchemas:           uses,
		SendingChannels:      sendingChannels(uses),
		SendersPerAccount:    sendersPerAccount,
		AccountNoun:          noun,
		AccountNounPlural:    nounPlural,
		BuiltIn:              manifest.GetBuiltIn(),
		InboundAdapters:      inboundAdapters(manifest),
		SendPerSecond:        sendPerSecond(manifest),
		SetupSteps:           setupSteps(manifest),
		settings:             settings,
	}
}

func setupSections(manifest *integrationv1.ProviderManifest) []SetupSection {
	var sections []SetupSection
	for _, section := range manifest.GetSetupSections() {
		item := SetupSection{Title: section.GetTitle(), Body: section.GetBody()}
		if item.Title != "" && item.Body != "" && !slices.Contains(sections, item) {
			sections = append(sections, item)
		}
	}
	return sections
}

func (m *Module) observations(ctx context.Context, refresh bool) ([]providerexecutor.Observation, error) {
	if router, ok := m.executor.(*providerexecutor.Router); ok {
		if refresh {
			if _, err := router.Refresh(ctx); err != nil {
				return nil, err
			}
		}
		return router.Observations(ctx)
	}
	// The router owns its discovery deadline so it can publish a cached
	// snapshot after a timeout. Only standalone executors need a deadline here.
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	manifests, err := m.executor.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	observations := make([]providerexecutor.Observation, 0, len(manifests))
	for _, manifest := range manifests {
		item := providerexecutor.Observation{Manifest: manifest}
		if manifest.GetMaturity() == integrationv1.Maturity_MATURITY_EXPERIMENTAL {
			item.Status = providerexecutor.Restricted
		}
		observations = append(observations, item)
	}
	return observations, nil
}

// RequireEventSource checks that the selected adapter supports Event source setup.
func (m *Module) RequireEventSource(ctx context.Context, platform providers.ID) error {
	entries, err := m.entries(ctx, false)
	if err != nil {
		return err
	}
	for i := range entries {
		entry := &entries[i]
		if entry.ProviderID != platform {
			continue
		}
		if !slices.Contains(entry.Capabilities, CapabilityEventSource) {
			return errEventSourceUnknown
		}
		switch *entry.EventSourceSetup {
		case SetupEventSource:
			return nil
		case SetupExecutorUnavailable:
			return errCatalogUnavailable
		default:
			return ErrSetupUnsupported
		}
	}
	if router, ok := m.executor.(*providerexecutor.Router); ok && router.ResolutionStatus(ctx, platform) == providerexecutor.Unavailable {
		return errCatalogUnavailable
	}
	return errEventSourceUnknown
}

// SMSSetup is the setup of an account whose Provider describes SMS senders.
func (m *Module) SMSSetup(ctx context.Context, provider providers.ID) (Setup, error) {
	setup, err := m.accountSetup(ctx, provider, SetupAccountSchema)
	if err != nil {
		return Setup{}, err
	}
	if setup.SMS == nil {
		return Setup{}, ErrSetupUnsupported
	}
	return setup, nil
}

// UsesAccountSettings identifies setup flows whose credentials follow the manifest schema.
func UsesAccountSettings(kind SetupStatus) bool {
	return slices.Contains(accountKinds, kind)
}

var accountKinds = []SetupStatus{SetupAccountSchema}

func (m *Module) AccountSetup(ctx context.Context, provider providers.ID) (Setup, error) {
	return m.accountSetup(ctx, provider, accountKinds...)
}

func (m *Module) accountSetup(ctx context.Context, provider providers.ID, supported ...SetupStatus) (Setup, error) {
	entries, err := m.entries(ctx, false)
	if err != nil {
		return Setup{}, err
	}
	for i := range entries {
		entry := &entries[i]
		if entry.ProviderID == provider && entry.Setup == SetupExecutorUnavailable {
			return Setup{}, errCatalogUnavailable
		}
		if entry.ProviderID == provider && slices.Contains(supported, entry.Setup) {
			return entry.settings, nil
		}
	}
	return Setup{}, ErrSetupUnsupported
}

// Maturity is how far an adapter is along, as the catalog names it.
type Maturity string

const (
	MaturityStable       Maturity = "stable"
	MaturityBeta         Maturity = "beta"
	MaturityExperimental Maturity = "experimental"
	MaturityDeprecated   Maturity = "deprecated"
)

// Category is what a Provider serves, as the catalog groups it.
type Category string

const (
	CategoryMessaging Category = "messaging"
	CategorySMS       Category = "sms"
	CategoryEmail     Category = "email"
	CategoryChat      Category = "chat"
	CategoryCommerce  Category = "commerce"
	// CategoryEventSources groups the adapters that are Event sources, which no manifest category names.
	CategoryEventSources Category = "eventSources"
)

// maturityOf is the catalog's name of a manifest's maturity, nil when the manifest names none.
func maturityOf(m integrationv1.Maturity) *Maturity {
	name, ok := maturityNames[m]
	if !ok {
		return nil
	}
	return &name
}

var maturityNames = map[integrationv1.Maturity]Maturity{
	integrationv1.Maturity_MATURITY_STABLE:       MaturityStable,
	integrationv1.Maturity_MATURITY_BETA:         MaturityBeta,
	integrationv1.Maturity_MATURITY_EXPERIMENTAL: MaturityExperimental,
	integrationv1.Maturity_MATURITY_DEPRECATED:   MaturityDeprecated,
}

var categoryNames = map[integrationv1.Category]Category{
	integrationv1.Category_CATEGORY_MESSAGING: CategoryMessaging,
	integrationv1.Category_CATEGORY_SMS:       CategorySMS,
	integrationv1.Category_CATEGORY_EMAIL:     CategoryEmail,
	integrationv1.Category_CATEGORY_CHAT:      CategoryChat,
	integrationv1.Category_CATEGORY_COMMERCE:  CategoryCommerce,
}

// Capability is a capability of an installed adapter, as the catalog names it.
type Capability string

const (
	CapabilityEventSource       Capability = "eventSource"
	CapabilityCommerceSync      Capability = "commerceSync"
	CapabilityBusinessEvents    Capability = "businessEvents"
	CapabilitySMSSend           Capability = "smsSend"
	CapabilityDeliveryCallbacks Capability = "deliveryCallbacks"
	CapabilitySMSCallbackSetup  Capability = "smsCallbackSetup"
	CapabilityTelegramBot       Capability = "telegramBot"
	CapabilityEmailSend         Capability = "emailSend"
	CapabilityHTTPAPIGuide      Capability = "httpApiGuide"
)

var capabilityNames = map[integrationv1.Capability]Capability{
	integrationv1.Capability_CAPABILITY_EVENT_SOURCE:       CapabilityEventSource,
	integrationv1.Capability_CAPABILITY_COMMERCE_SYNC:      CapabilityCommerceSync,
	integrationv1.Capability_CAPABILITY_BUSINESS_EVENTS:    CapabilityBusinessEvents,
	integrationv1.Capability_CAPABILITY_SMS_SEND:           CapabilitySMSSend,
	integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK:  CapabilityDeliveryCallbacks,
	integrationv1.Capability_CAPABILITY_SMS_CALLBACK_SETUP: CapabilitySMSCallbackSetup,
	integrationv1.Capability_CAPABILITY_TELEGRAM_BOT:       CapabilityTelegramBot,
	integrationv1.Capability_CAPABILITY_EMAIL_SEND:         CapabilityEmailSend,
	integrationv1.Capability_CAPABILITY_HTTP_API_GUIDE:     CapabilityHTTPAPIGuide,
}

func knownNames[T comparable, N ~string](values []T, names map[T]N) []N {
	out := make([]N, 0, len(values))
	for _, value := range values {
		if name := names[value]; name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// ManifestSetup interprets an offered manifest without activating its executor.
func ManifestSetup(manifest *integrationv1.ProviderManifest) (Setup, SetupStatus) {
	read := readManifest(manifest)
	return read.settings, read.status
}

// manifestReading is what ManifestSetup says of a manifest and, for a schema the app cannot take,
// the reason, which the catalog logs.
type manifestReading struct {
	settings Setup
	status   SetupStatus
	problem  error // a *schemaError for the account schema or the SMS use schema, joined
}

func readManifest(manifest *integrationv1.ProviderManifest) manifestReading {
	account, accountErr := parseSchema(manifest.GetAccountSchemaJson())
	sms, smsErr := parseSchema(manifest.GetUseSchemasJson()[integrationv1.Capability_CAPABILITY_SMS_SEND.String()])
	var useErrs []error
	for _, capability := range sendingCapabilities {
		if capability == integrationv1.Capability_CAPABILITY_SMS_SEND {
			continue
		}
		if _, err := parseUseSchema(manifest.GetUseSchemasJson()[capability.String()]); err != nil {
			useErrs = append(useErrs, err)
		}
	}
	smsErr = errors.Join(append(useErrs, smsErr)...)
	settings := Setup{
		ProviderID:        ManifestID(manifest),
		Account:           account,
		SMS:               sms,
		Version:           manifest.GetSettingsVersion(),
		DeliveryCallbacks: slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK),
		DisplayName:       manifest.GetDisplayName(),
		CallbackSetup:     slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_SMS_CALLBACK_SETUP),
		SendersPerAccount: sendersPerAccountOf(manifest),
		HookSetup: slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_HOOK_SETUP) ||
			slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_SMS_CALLBACK_SETUP),
	}
	status := setupStatus(manifest)
	// A schema the app cannot compile or take is no setup flow: the Provider is shown as one that
	// cannot be set up, and nothing of the schema is dropped silently.
	if (accountErr != nil || smsErr != nil) && (status == SetupOAuth || UsesAccountSettings(status)) {
		return manifestReading{
			settings: Setup{ProviderID: settings.ProviderID, Version: settings.Version},
			status:   SetupUnsupportedProvider,
			problem:  errors.Join(accountErr, smsErr),
		}
	}
	if status == SetupOAuth && !oauthAccountSupported(settings.Account) {
		return manifestReading{settings: settings, status: SetupUnsupportedProvider}
	}
	if status == SetupAccountSchema && (settings.Account == nil ||
		(slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_SMS_SEND) && !settings.compatibleSMS())) {
		return manifestReading{settings: settings, status: SetupUpgradeRequired}
	}
	return manifestReading{settings: settings, status: status}
}

// The OAuth operation takes one account identifier.
func oauthAccountSupported(schema *Schema) bool {
	return schema != nil && len(schema.Properties) == 1 && len(schema.Required) == 1 &&
		!schema.Properties[schema.Required[0]].WriteOnly
}

func manifestStatus(manifest *integrationv1.ProviderManifest) SetupStatus {
	for _, capability := range manifest.GetRequiredCapabilities() {
		if capabilityNames[capability] == "" || !slices.Contains(manifest.GetCapabilities(), capability) {
			return SetupUpgradeRequired
		}
	}
	switch manifest.GetMaturity() {
	case integrationv1.Maturity_MATURITY_DEPRECATED:
		return SetupUnavailable
	case integrationv1.Maturity_MATURITY_STABLE, integrationv1.Maturity_MATURITY_BETA,
		integrationv1.Maturity_MATURITY_EXPERIMENTAL,
		integrationv1.Maturity_MATURITY_UNSPECIFIED:
		return ""
	default:
		return SetupUpgradeRequired
	}
}

func eventSourceSetup(manifest *integrationv1.ProviderManifest) SetupStatus {
	if status := manifestStatus(manifest); status != "" {
		return status
	}
	if manifest.GetSettingsVersion() == providerexecutor.EventSourceSettingsVersion &&
		visitornamespace.ValidPlatformID(string(ManifestID(manifest))) {
		return SetupEventSource
	}
	return SetupUpgradeRequired
}

func setupStatus(manifest *integrationv1.ProviderManifest) SetupStatus {
	if status := manifestStatus(manifest); status != "" {
		return status
	}
	capabilities := manifest.GetCapabilities()
	if providerfeatures.StoreAccount(manifest.GetCapabilities()) {
		if manifest.GetSettingsVersion() != 0 && manifest.GetOauth() != nil {
			return SetupOAuth
		}
		return SetupUnsupportedProvider
	}
	// A Built-in provider has no account, so no account schema is not a missing one.
	if sends(manifest) && !manifest.GetBuiltIn() {
		if manifest.GetSettingsVersion() != 0 && manifest.GetAccountSchemaJson() != "" {
			return SetupAccountSchema
		}
		// A Provider that sends email or messages through a bot has an account schema of its own.
		if slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_EMAIL_SEND) ||
			slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_TELEGRAM_BOT) {
			return SetupUpgradeRequired
		}
	}
	if slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_EVENT_SOURCE) {
		return eventSourceSetup(manifest)
	}
	if slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_HTTP_API_GUIDE) {
		return SetupGuideOnly
	}
	return SetupUnsupportedProvider
}

// sends is whether the Provider offers a sending Capability: what it sends is its Capabilities', not its id's.
func sends(manifest *integrationv1.ProviderManifest) bool {
	return slices.ContainsFunc(sendingCapabilities, func(capability integrationv1.Capability) bool {
		return slices.Contains(manifest.GetCapabilities(), capability)
	})
}

func documentationURL(raw string) string {
	doc, err := url.Parse(raw)
	if err != nil || doc.Scheme != "https" || doc.Hostname() == "" || doc.User != nil {
		return ""
	}
	return doc.String()
}

type CheckAccountInput struct {
	Credentials map[string]string
	// ExpectedHookURL is where the account's callbacks should reach the app, blank when none is meant.
	ExpectedHookURL string
	// UseSettings are the values of the sender use the account is checked for, blank for the account alone.
	UseSettings map[string]string
}

// CheckAccount inspects the selected implementation for this account.
func (m *Module) CheckAccount(ctx context.Context, setup Setup, input CheckAccountInput) *integrationv1.CheckConnectionResponse {
	checker, ok := m.executor.(providerexec.ConnectionChecker)
	if !ok {
		return &integrationv1.CheckConnectionResponse{Issue: integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED}
	}
	report, err := checker.CheckConnection(ctx, &integrationv1.CheckConnectionRequest{
		ProviderId: string(setup.ProviderID), SettingsVersion: setup.Version, Credentials: input.Credentials,
		ExpectedHookUrl: input.ExpectedHookURL, UseSettings: input.UseSettings,
	})
	if err != nil || report == nil {
		report = &integrationv1.CheckConnectionResponse{Issue: integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE}
	}
	// Delivery callbacks can be inspected locally even when the balance read fails.
	if setup.DeliveryCallbacks && !slices.ContainsFunc(report.GetFeatures(), func(feature *integrationv1.FeatureCheck) bool {
		return feature.GetCapability() == integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK
	}) {
		report.Features = append(report.Features, &integrationv1.FeatureCheck{
			Capability: integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK,
		})
	}
	return report
}

// ManifestID is the id a manifest names its adapter by.
func ManifestID(manifest *integrationv1.ProviderManifest) providers.ID {
	return providers.ID(manifest.GetProviderId())
}
