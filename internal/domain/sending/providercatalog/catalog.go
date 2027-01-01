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

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/tidwall/sjson"

	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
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

// unavailable is errCatalogUnavailable with its cause, nil when an answer came and could not be used.
// The cause tells a service that failed from a client that left, whose request cut the call, and from
// a call put off.
func unavailable(cause error) error {
	return errors.Join(errCatalogUnavailable, cause)
}

type Module struct {
	logos     atomic.Pointer[map[string][]byte]
	executor  providerexecutor.Providers
	oauthApps map[providers.ID]OAuthApp
}

func New(executor providerexecutor.Providers) *Module {
	return &Module{executor: executor}
}

// PeriodicQuotaProviders uses the selected adapters' current snapshot. A cached
// manifest remains visible during an outage, but cannot authorize background work.
func (m *Module) PeriodicQuotaProviders(ctx context.Context) []providers.ID {
	var result []providers.ID
	for _, manifest := range m.current(ctx) {
		if manifest.GetPeriodicSendQuota() {
			result = append(result, ManifestID(manifest))
		}
	}
	return result
}

// MailFromProviders are the Providers whose accounts keep a Sending domain's envelope (the
// manifest's reads_mail_from), each with the permission its account needs to read it (the
// manifest's mail_from_permission), on the same current snapshot.
func (m *Module) MailFromProviders(ctx context.Context) map[providers.ID]string {
	result := map[providers.ID]string{}
	for _, manifest := range m.current(ctx) {
		if manifest.GetReadsMailFrom() {
			result[ManifestID(manifest)] = manifest.GetMailFromPermission()
		}
	}
	return result
}

// current is the manifests of the selected adapters' current snapshot.
func (m *Module) current(ctx context.Context) []*integrationv1.ProviderManifest {
	var result []*integrationv1.ProviderManifest
	for _, item := range m.executor.Observations(ctx) {
		if item.Status == "" {
			result = append(result, item.Manifest)
		}
	}
	return result
}

// SetupSection is one piece of an installed Provider's setup guide.
type SetupSection struct {
	Title string
	Body  string
}

// Entry describes a Provider's installed implementation and the setup this app understands.
type Entry struct {
	LogoHash          string
	ProviderID        providers.ID
	DisplayName       string
	Description       string
	DocumentationURL  string
	IconURL           string
	SetupInstructions string
	DataSource        *integrationv1.DataSourceDefinition
	// AdAudiences is what an Ad platform declares (ADR 0402), nil for every other Provider.
	AdAudiences *AdAudiences
	// AdSpend is what a Provider that tells its accounts' ad spend declares (ADR 0427), nil for every other.
	AdSpend                *AdSpend
	BuiltIn                bool
	CanAddEventSourceInput bool
	CanAuthorizeAccount    bool
	CanCreateConnection    bool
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
	SendingChannels []channels.Channel
	// Sends is a Provider that sends messages, whether or not the app can send through it: one is among
	// the Sending providers, and any other among the integrations (ADR 0422).
	Sends bool
	// TakesConnections is a Provider used through a Connection for what it does besides sending,
	// whatever holds its setup back now (ADR 0422): the operator's OAuth app, an upgrade, a Role.
	// Whether an account can be connected on this Instance is CanConnectAccount.
	TakesConnections  bool
	SendersPerAccount SendersPerAccount
	AccountNoun       string
	AccountNounPlural string
	// SendQuotaPermission is what an account needs for its send quota to be read, in the Provider's own
	// words; empty when it names none.
	SendQuotaPermission string
	InboundAdapters     []InboundAdapter
	// SendPerSecond is the Provider's own send rate for one sender; nil when it names none.
	SendPerSecond *int
	// SetupSteps are the parts of an account's setup after its credentials, in the order the page
	// shows them.
	SetupSteps []SetupStep
	settings   *Setup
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
	capabilities := capabilitiesOf(manifest)
	email := slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_EMAIL_SEND)
	steps := []SetupStep{}
	if email {
		steps = append(steps, StepSendingDomain)
	}
	if len(manifest.GetInboundAdapters()) > 0 || slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_HOOK_SETUP) {
		steps = append(steps, StepDeliveryNotifications)
	}
	if email {
		steps = append(steps, StepBusinessDetails)
	}
	return steps
}

// AccountCapabilities are the Capabilities of the Provider that a check of an account answers for.
// Callbacks an Inbound adapter reads are set up on each sender, not on the account (ADR 0254), so
// the check of a Provider that lists adapters says nothing of its delivery callbacks.
func AccountCapabilities(manifest *integrationv1.ProviderManifest) []integrationv1.Capability {
	capabilities := capabilitiesOf(manifest)
	if len(manifest.GetInboundAdapters()) == 0 {
		return capabilities
	}
	return slices.DeleteFunc(capabilities, func(capability integrationv1.Capability) bool {
		return capability == integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK
	})
}

// WarehouseFeedAlone says whether the Provider offers a Warehouse feed and nothing else, so that whoever connects an
// account of it wants a feed.
func WarehouseFeedAlone(manifest *integrationv1.ProviderManifest) bool {
	return slices.Equal(manifest.GetCapabilities(), []integrationv1.Capability{integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED}) &&
		manifest.GetDataSource() == nil && !advertises(manifest)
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
	integrationv1.Capability_CAPABILITY_WHATSAPP_SEND,
}

func useSchemas(manifest *integrationv1.ProviderManifest) map[Capability]string {
	schemas := make(map[Capability]string)
	for _, capability := range sendingCapabilities {
		if !slices.Contains(capabilitiesOf(manifest), capability) {
			continue
		}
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

// accountNouns are the Provider's words for an account, and the app's when it names none.
func accountNouns(manifest *integrationv1.ProviderManifest) (singular, plural string) {
	singular = cmp.Or(manifest.GetAccountNoun(), i18n.T(i18n.ReasonsProviderAccount, nil))
	plural = manifest.GetAccountNounPlural()
	if plural == "" {
		plural = singular + "s"
		if manifest.GetAccountNoun() == "" {
			plural = i18n.T(i18n.ReasonsProviderAccounts, nil)
		}
	}
	return singular, plural
}

// Entries reads only the chosen executor. It never falls back to embedded metadata for
// remote providers, since the compatibility decision must describe the configured adapter.
func (m *Module) Entries(ctx context.Context) ([]Entry, error) {
	return m.entries(ctx, true)
}

// ObservedEntries is Entries as the executor last showed them, asking it nothing: what a read of
// Connections judges them by.
func (m *Module) ObservedEntries(ctx context.Context) ([]Entry, error) {
	return m.entries(ctx, false)
}

// TakesAdAudiences reports an Ad platform whose accounts the app can set up (ADR 0402).
func (e Entry) TakesAdAudiences() bool {
	return e.AdAudiences != nil && (e.Setup == SetupOAuth || e.Setup == SetupAccountSchema)
}

// TellsAdSpend reports a Provider whose accounts the app can set up and read the ad spend of (ADR 0427).
func (e Entry) TellsAdSpend() bool {
	return e.AdSpend != nil && (e.Setup == SetupOAuth || e.Setup == SetupAccountSchema)
}

// TakesWarehouseFeed reports a Provider whose accounts are databases a Warehouse feed writes into (ADR 0417).
func (e Entry) TakesWarehouseFeed() bool {
	return slices.Contains(e.Capabilities, CapabilityWarehouseFeed)
}

// CanConnectAccount reports a Provider whose account a Member can connect on this Instance: one that
// is authorized by OAuth, or whose account schema connectsAccount takes.
func (e Entry) CanConnectAccount() bool {
	return e.Setup == SetupOAuth || e.Setup == SetupAccountSchema && e.settings.ConnectsAccount
}

// EventSourceAvailable reports whether this app can accept the source's forwarded events.
func (e Entry) EventSourceAvailable() bool {
	return e.EventSourceSetup != nil && *e.EventSourceSetup == SetupEventSource
}

// SetupEntries keeps the manifest's field order and annotations for the frontend,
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
		entry.CanAddEventSourceInput = canAddInput && entry.EventSourceAvailable()
		entry.CanAuthorizeAccount = canAuthorize && entry.CanConnectAccount()
		entry.CanCreateConnection = canAuthorize && entry.Setup == SetupAccountSchema && entry.settings.AccountFree
		if entry.settings.Account == nil || entry.AccountSchema == "" {
			continue
		}
		for name, field := range entry.settings.Account.Properties {
			if field.WriteOnly {
				entry.AccountSchema, err = sjson.Delete(entry.AccountSchema, "properties."+name+".default")
				if err != nil {
					return nil, unavailable(err)
				}
			}
		}
	}
	return entries, nil
}

func (m *Module) entries(ctx context.Context, refresh bool) ([]Entry, error) {
	if refresh {
		if _, err := m.executor.Refresh(ctx); err != nil {
			return nil, unavailable(err)
		}
	}
	observations := m.executor.Observations(ctx)
	entries := make([]Entry, 0, len(observations))
	logos := make(map[string][]byte)
	for _, observation := range observations {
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

// entryOf is the entry entries builds of one Provider, building no other's: a Provider that is not
// installed is ErrSetupUnsupported.
func (m *Module) entryOf(ctx context.Context, provider providers.ID) (Entry, error) {
	observation, err := m.observationOf(ctx, provider)
	if err != nil {
		return Entry{}, err
	}
	return m.entry(ctx, observation, false, nil), nil
}

// entry describes one observed Provider; the caller has already checked its identity.
func (m *Module) entry(ctx context.Context, observation providerexecutor.Observation, refresh bool, logos map[string][]byte) Entry {
	manifest := observation.Manifest
	isEventSource := manifest.GetDataSource().GetReceiveEvents().GetMode() == integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_FORWARDED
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
	} else if status != SetupAccountSchema {
		accountJSON = ""
	}
	uses := useSchemas(manifest)
	if status != SetupOAuth && status != SetupAccountSchema && !manifest.GetBuiltIn() {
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
	return Entry{
		LogoHash:            hash,
		ProviderID:          id,
		DisplayName:         manifest.GetDisplayName(),
		Description:         manifest.GetDescription(),
		DocumentationURL:    docslinks.ProviderGuide(manifest.GetDocumentationUrl()),
		Maturity:            maturityOf(manifest.GetMaturity()),
		Categories:          categoriesOf(manifest),
		IconURL:             httpsURL(manifest.GetIconUrl()),
		SetupInstructions:   manifest.GetSetupInstructions(),
		EventSourceSetup:    eventSetup,
		DataSource:          manifest.GetDataSource(),
		AdAudiences:         adAudiencesOf(manifest),
		AdSpend:             adSpendOf(manifest),
		SetupSections:       setupSections(manifest),
		Capabilities:        knownNames(capabilitiesOf(manifest), capabilityNames),
		Setup:               status,
		Unsupported:         unsupported,
		AccountSchema:       accountJSON,
		UseSchemas:          uses,
		SendingChannels:     sendingChannels(uses),
		Sends:               sends(manifest),
		TakesConnections:    takesConnections(manifest),
		SendersPerAccount:   sendersPerAccount,
		AccountNoun:         noun,
		AccountNounPlural:   nounPlural,
		SendQuotaPermission: manifest.GetSendQuotaPermission(),
		BuiltIn:             manifest.GetBuiltIn(),
		InboundAdapters:     inboundAdapters(manifest),
		SendPerSecond:       sendPerSecond(manifest),
		SetupSteps:          setupSteps(manifest),
		settings:            &settings,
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

// observationOf is what the executor shows of one Provider, so that a lookup of it reads no other's
// manifest.
func (m *Module) observationOf(ctx context.Context, provider providers.ID) (providerexecutor.Observation, error) {
	for _, observation := range m.executor.Observations(ctx) {
		if ManifestID(observation.Manifest) == provider {
			return observation, nil
		}
	}
	return providerexecutor.Observation{}, ErrSetupUnsupported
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
		if entry.EventSourceSetup == nil {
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
	if m.executor.ResolutionStatus(ctx, platform) == providerexecutor.Unavailable {
		return errCatalogUnavailable
	}
	return errEventSourceUnknown
}

// AccountSetup is the setup of an account whose credentials follow the manifest schema.
func (m *Module) AccountSetup(ctx context.Context, provider providers.ID) (Setup, error) {
	observation, err := m.observationOf(ctx, provider)
	if err != nil {
		return Setup{}, err
	}
	return m.entry(ctx, observation, false, nil).accountSetup()
}

// accountSetup is what AccountSetup answers of the Provider of the entry.
func (e Entry) accountSetup() (Setup, error) {
	if e.Setup == SetupExecutorUnavailable {
		return Setup{}, errCatalogUnavailable
	}
	if e.Setup != SetupAccountSchema {
		return Setup{}, ErrSetupUnsupported
	}
	return *e.settings, nil
}

// RequireAccountCheck is the refusal the check of an account holding settings of the entry's Provider
// meets, by AccountSetup and Setup.RequireAccountCheck, without asking the executor. The zero Entry, of
// a Provider whose manifest cannot be read, is refused as unsupported too.
func (e Entry) RequireAccountCheck() error {
	setup, err := e.accountSetup()
	if err != nil {
		return err
	}
	return setup.RequireAccountCheck()
}

// Maturity is how far an adapter is along, as the catalog names it.
type Maturity string

const (
	MaturityStable       Maturity = "stable"
	MaturityBeta         Maturity = "beta"
	MaturityExperimental Maturity = "experimental"
	MaturityDeprecated   Maturity = "deprecated"
)

// Category is what a Provider is for, as its manifest names it: a stable id, and the English title a
// reader that does not know the id shows.
type Category struct {
	ID    string
	Title string
}

func categoriesOf(manifest *integrationv1.ProviderManifest) []Category {
	return lo.Map(manifest.GetCategories(), func(c *integrationv1.Category, _ int) Category {
		return Category{ID: c.GetId(), Title: c.GetTitle()}
	})
}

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

// Capability is a capability of an installed adapter, as the catalog names it.
type Capability string

const (
	CapabilitySMSSend           Capability = "smsSend"
	CapabilityDeliveryCallbacks Capability = "deliveryCallbacks"
	CapabilityHookSetup         Capability = "hookSetup"
	CapabilityTelegramBot       Capability = "telegramBot"
	CapabilityEmailSend         Capability = "emailSend"
	CapabilityWhatsAppSend      Capability = "whatsappSend"
	// CapabilityWarehouseFeed is a database of the customer's own that takes a Warehouse feed (ADR 0417).
	CapabilityWarehouseFeed Capability = "warehouseFeed"
)

var capabilityNames = map[integrationv1.Capability]Capability{
	integrationv1.Capability_CAPABILITY_SMS_SEND:          CapabilitySMSSend,
	integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK: CapabilityDeliveryCallbacks,
	integrationv1.Capability_CAPABILITY_HOOK_SETUP:        CapabilityHookSetup,
	integrationv1.Capability_CAPABILITY_TELEGRAM_BOT:      CapabilityTelegramBot,
	integrationv1.Capability_CAPABILITY_EMAIL_SEND:        CapabilityEmailSend,
	integrationv1.Capability_CAPABILITY_WHATSAPP_SEND:     CapabilityWhatsAppSend,
	integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED:    CapabilityWarehouseFeed,
}

// CapabilityName is the public name of a Capability the app understands.
func CapabilityName(capability integrationv1.Capability) Capability {
	return capabilityNames[capability]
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
		if _, err := parseSenderSchema(manifest.GetUseSchemasJson()[capability.String()]); err != nil {
			useErrs = append(useErrs, err)
		}
	}
	for _, topic := range manifest.GetDataSource().GetSubscriptionTopics() {
		if _, err := parseTopicSchema(topic.GetParametersSchemaJson()); err != nil {
			useErrs = append(useErrs, err)
		}
	}
	smsErr = errors.Join(append(useErrs, smsErr)...)
	settings := Setup{
		ProviderID:          ManifestID(manifest),
		Account:             account,
		DataSource:          manifest.GetDataSource(),
		ConnectsAccount:     connectsAccount(manifest),
		AccountFree:         connectionDataSource(manifest) && !sends(manifest) && manifest.GetOauth() == nil && manifest.GetAccountSchemaJson() == "",
		Keyed:               keyedAccount(manifest),
		SMS:                 sms,
		Version:             manifest.GetSettingsVersion(),
		VersionsRead:        manifest.GetSettingsVersionsRead(),
		DeliveryCallbacks:   slices.Contains(capabilitiesOf(manifest), integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK),
		AccountCapabilities: AccountCapabilities(manifest),
		WarehouseFeedAlone:  WarehouseFeedAlone(manifest),
		// WhatsApp alone has such callbacks: a number takes an address of its own for its messages only.
		SenderCallbacksByAccount: offersWhatsApp(manifest) && slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK),
		DisplayName:              manifest.GetDisplayName(),
		SendersPerAccount:        sendersPerAccountOf(manifest),
		RequestHeaders:           manifest.GetRequestHeaders(),
		HookSetup:                slices.Contains(capabilitiesOf(manifest), integrationv1.Capability_CAPABILITY_HOOK_SETUP),
	}
	status := setupStatus(manifest)
	// The options of a field are read by the credentials of the account, and the keys of a keyed one are
	// none.
	if settings.Keyed && status == SetupAccountSchema && account != nil && lo.SomeBy(lo.Values(account.Properties), func(f Field) bool { return f.Options != nil }) {
		status = SetupUnsupportedProvider
	}
	// A schema the app cannot compile or take is no setup flow: the Provider is shown as one that
	// cannot be set up, and nothing of the schema is dropped silently.
	if (accountErr != nil || smsErr != nil) && (status == SetupOAuth || status == SetupAccountSchema) {
		return manifestReading{
			settings: Setup{ProviderID: settings.ProviderID, Version: settings.Version, VersionsRead: settings.VersionsRead},
			status:   SetupUnsupportedProvider,
			problem:  errors.Join(accountErr, smsErr),
		}
	}
	if status == SetupOAuth && oauthAccountField(settings.Account) == "" {
		return manifestReading{settings: settings, status: SetupUnsupportedProvider}
	}
	if status == SetupAccountSchema && (settings.Account == nil && !settings.AccountFree ||
		(slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_SMS_SEND) && !settings.compatibleSMS())) {
		return manifestReading{settings: settings, status: SetupUpgradeRequired}
	}
	return manifestReading{settings: settings, status: status}
}

// The account schema names the stable, non-secret identifier of an OAuth grant.
func oauthAccountField(schema *Schema) string {
	if schema == nil {
		return ""
	}
	candidates := schema.Identity
	if len(candidates) == 0 && len(schema.Required) == 1 {
		candidates = schema.Required
	}
	if len(candidates) != 1 {
		return ""
	}
	name := candidates[0]
	property, ok := schema.Properties[name]
	if !ok || property.WriteOnly || property.ReadOnly || !slices.Contains(schema.Required, name) {
		return ""
	}
	return name
}

func manifestStatus(manifest *integrationv1.ProviderManifest) SetupStatus {
	for _, capability := range manifest.GetRequiredCapabilities() {
		if capabilityNames[capability] == "" || !slices.Contains(capabilitiesOf(manifest), capability) {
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
	if manifest.GetSettingsVersion() != 0 &&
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
	if manifest.GetOauth() != nil {
		return oauthSetup(manifest)
	}
	if connectionDataSource(manifest) && !sends(manifest) && manifest.GetSettingsVersion() != 0 {
		return SetupAccountSchema
	}
	if connectsAccount(manifest) && manifest.GetSettingsVersion() != 0 {
		return SetupAccountSchema
	}
	if sends(manifest) {
		if manifest.GetSettingsVersion() != 0 && manifest.GetAccountSchemaJson() != "" {
			return SetupAccountSchema
		}
		// A Provider that sends email or messages through a bot has an account schema of its own.
		if slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_EMAIL_SEND) ||
			slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_TELEGRAM_BOT) {
			return SetupUpgradeRequired
		}
	}
	if manifest.GetDataSource().GetReceiveEvents().GetMode() == integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_FORWARDED {
		return eventSourceSetup(manifest)
	}
	if manifest.GetDataSource() != nil {
		return SetupGuideOnly
	}
	return SetupUnsupportedProvider
}

// The settings of a keyed account that hold its keys, as the contract names them.
const (
	ClientIDSetting     = "clientId"
	ClientSecretSetting = "clientSecret"
)

func keyedAccount(manifest *integrationv1.ProviderManifest) bool {
	return manifest.GetOauth().GetGrant() == integrationv1.OAuthGrant_O_AUTH_GRANT_CLIENT_CREDENTIALS
}

// AdAudiences is what an Ad platform says of the lists it takes (ADR 0402).
type AdAudiences struct {
	// MinimumMembers is the smallest list the platform shows ads to.
	MinimumMembers int
}

func adAudiencesOf(manifest *integrationv1.ProviderManifest) *AdAudiences {
	definition := manifest.GetAdAudiences()
	if definition == nil {
		return nil
	}
	return &AdAudiences{MinimumMembers: int(definition.GetMinimumMembers())}
}

// AdSpend is what a Provider says of the ad spend it tells (ADR 0427).
type AdSpend struct {
	// HistoryDays is how many days back it tells its figures, 0 when it names no limit.
	HistoryDays int
	// Permission is the right the account needs, as the Provider's own console names it.
	Permission string
}

func adSpendOf(manifest *integrationv1.ProviderManifest) *AdSpend {
	definition := manifest.GetAdSpend()
	if definition == nil {
		return nil
	}
	return &AdSpend{HistoryDays: int(definition.GetHistoryDays()), Permission: definition.GetPermission()}
}

// advertises is whether the Provider is an Ad platform: it takes audiences or tells spend.
func advertises(manifest *integrationv1.ProviderManifest) bool {
	return manifest.GetAdAudiences() != nil || manifest.GetAdSpend() != nil
}

// oauthSetup is how an account is set up whose operations take a token: a Member authorizes it on the
// Provider's site, or enters its own keys as the settings of any account. An account with keys
// takes no events and no topic subscriptions: nothing there replaces a token the Provider ends early (ADR 0401).
func oauthSetup(manifest *integrationv1.ProviderManifest) SetupStatus {
	switch {
	case manifest.GetSettingsVersion() == 0:
		return SetupUnsupportedProvider
	case manifest.GetOauth().GetGrant() == integrationv1.OAuthGrant_O_AUTH_GRANT_UNSPECIFIED:
		return SetupOAuth
	case !keyedAccount(manifest):
		return SetupUpgradeRequired
	case sends(manifest) || !connectsAccount(manifest) ||
		len(manifest.GetDataSource().GetSubscriptionTopics()) != 0 || manifest.GetDataSource().GetReceiveEvents() != nil:
		return SetupUnsupportedProvider
	default:
		return SetupAccountSchema
	}
}

func connectionDataSource(manifest *integrationv1.ProviderManifest) bool {
	if manifest.GetBuiltIn() {
		return false
	}
	definition := manifest.GetDataSource()
	return definition.GetReceiveEvents().GetMode() == integrationv1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT ||
		len(definition.GetImportStreams()) != 0 || len(definition.GetSubscriptionTopics()) != 0
}

// connectsAccount is the one rule that says whether an account of the Provider is connected and
// checked (ADR 0422): the Provider authorizes by OAuth or has an account schema, and does not send.
// One that sends and also gives data, takes Ad audiences or tells ad spend is connected and checked for those too.
func connectsAccount(manifest *integrationv1.ProviderManifest) bool {
	authorizes := manifest.GetOauth() != nil || manifest.GetAccountSchemaJson() != ""
	onlySends := sends(manifest) && manifest.GetDataSource() == nil && !advertises(manifest)
	return authorizes && !onlySends
}

// takesConnections is what Entry.TakesConnections says of the manifest: its account is connected, or
// its Data source works through a Connection that needs no account.
func takesConnections(manifest *integrationv1.ProviderManifest) bool {
	return connectsAccount(manifest) || connectionDataSource(manifest)
}

// sends is whether the Provider declares a sending Capability: what it sends is its Capabilities', not
// its id's.
func sends(manifest *integrationv1.ProviderManifest) bool {
	return slices.ContainsFunc(manifest.GetCapabilities(), isSending)
}

// isSending is whether the Capability sends messages. A Channel the app does not send on counts too,
// since its Provider is no outside service that only gives or takes data. The switch names every
// Capability of the contract (review rule 19), so one a later release adds is placed by whoever takes it.
func isSending(capability integrationv1.Capability) bool {
	switch capability {
	case integrationv1.Capability_CAPABILITY_EMAIL_SEND, integrationv1.Capability_CAPABILITY_SMS_SEND,
		integrationv1.Capability_CAPABILITY_TELEGRAM_BOT, integrationv1.Capability_CAPABILITY_WHATSAPP_SEND,
		integrationv1.Capability_CAPABILITY_MOBILE_PUSH_SEND:
		return true
	case integrationv1.Capability_CAPABILITY_UNSPECIFIED, integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK,
		integrationv1.Capability_CAPABILITY_HOOK_SETUP, integrationv1.Capability_CAPABILITY_WHATSAPP_TEMPLATES,
		integrationv1.Capability_CAPABILITY_WAREHOUSE_FEED:
		return false
	}
	// A number of a later contract, which this release cannot read.
	return false
}

func httpsURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil {
		return ""
	}
	return parsed.String()
}

// CheckAccount is the report of InspectConnection.
func (m *Module) CheckAccount(ctx context.Context, request *integrationv1.CheckConnectionRequest) *integrationv1.CheckConnectionResponse {
	return m.InspectConnection(ctx, request).Report
}

// ManifestID is the id a manifest names its adapter by.
func ManifestID(manifest *integrationv1.ProviderManifest) providers.ID {
	return providers.ID(manifest.GetProviderId())
}
