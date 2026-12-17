// Package providercatalog interprets installed adapter manifests for Workspace setup.
package providercatalog

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/shopify"
	"github.com/getsphericon/integrations/smtp"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

const upgradeRequired = providerexecutor.UpgradeRequired

var (
	errCatalogUnavailable = validation.Unavailable("provider catalog unavailable", i18n.ErrorsProviderCatalogUnavailable)
	errEventSourceUnknown = validation.InvalidReference("unknown event source platform", i18n.ErrorsProviderSetupUnsupported)
	errSetupUnsupported   = validation.Refuse("provider setup unsupported", i18n.ErrorsProviderSetupUnsupported)
)

type Module struct {
	logos     atomic.Pointer[map[string][]byte]
	executor  providerexec.Executor
	oauthApps map[string]OAuthApp
}

func New(executor providerexec.Executor) *Module {
	return &Module{executor: executor}
}

// PeriodicQuotaProviders uses the selected adapters' current snapshot. A cached
// manifest remains visible during an outage, but cannot authorize background work.
func (m *Module) PeriodicQuotaProviders(ctx context.Context) ([]providers.Provider, error) {
	observations, err := m.observations(ctx, false)
	if err != nil {
		return nil, errCatalogUnavailable
	}
	var result []providers.Provider
	for _, item := range observations {
		if item.Status == "" && item.Manifest.GetPeriodicSendQuota() {
			result = append(result, providers.Provider(item.Manifest.GetProviderId()))
		}
	}
	return result, nil
}

// Entry describes a Provider's installed implementation and the setup this app understands.
type Entry struct {
	LogoHash             string
	ProviderID           string
	DisplayName          string
	Description          string
	DocumentationURL     string
	IconURL              string
	SetupInstructions    string
	EventSourceAvailable bool
	Maturity             string
	Categories           []string
	Capabilities         []string
	Setup                string
	AccountSchema        string
	SmsSendSchema        string
	settings             Setup
}

// Entries reads only the chosen executor. It never falls back to embedded metadata for
// remote providers, since the compatibility decision must describe the configured adapter.
func (m *Module) Entries(ctx context.Context) ([]Entry, error) {
	return m.entries(ctx, true)
}

func (m *Module) entries(ctx context.Context, refresh bool) ([]Entry, error) {
	observations, err := m.observations(ctx, refresh)
	if err != nil {
		return nil, errCatalogUnavailable
	}
	entries := make([]Entry, 0, len(observations))
	seen := make(map[string]struct{}, len(observations))
	logos := make(map[string][]byte)
	for _, observation := range observations {
		manifest := observation.Manifest
		isEventSource := slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_EVENT_SOURCE)
		id := manifest.GetProviderId()
		if id == "" || manifest.GetDisplayName() == "" {
			return nil, errCatalogUnavailable
		}
		if _, duplicate := seen[id]; duplicate {
			return nil, errCatalogUnavailable
		}
		seen[id] = struct{}{}
		accountJSON := manifest.GetAccountSchemaJson()
		smsJSON := manifest.GetUseSchemasJson()[integrationv1.Capability_CAPABILITY_SMS_SEND.String()]
		settings, status := ManifestSetup(manifest)
		if status == "oauth" {
			if app := m.oauthApps[id]; app.ClientID == "" || app.ClientSecret == "" {
				status = "oauthNotConfigured"
			}
		} else if !UsesAccountSettings(status) {
			accountJSON, smsJSON = "", ""
		}
		if observation.Status != "" {
			status = observation.Status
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
			categories = append(categories, "eventSources")
		}
		entries = append(entries, Entry{
			LogoHash:             hash,
			ProviderID:           id,
			DisplayName:          manifest.GetDisplayName(),
			Description:          manifest.GetDescription(),
			DocumentationURL:     documentationURL(manifest.GetDocumentationUrl()),
			Maturity:             maturityNames[manifest.GetMaturity()],
			Categories:           categories,
			IconURL:              documentationURL(manifest.GetIconUrl()),
			SetupInstructions:    manifest.GetSetupInstructions(),
			EventSourceAvailable: observation.Status == "" && supportsEventSource(manifest),
			Capabilities:         knownNames(manifest.GetCapabilities(), capabilityNames),
			Setup:                status,
			AccountSchema:        accountJSON,
			SmsSendSchema:        smsJSON,
			settings:             settings,
		})
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		return strings.Compare(a.ProviderID, b.ProviderID)
	})
	if refresh {
		m.logos.Store(&logos)
	}
	return entries, nil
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
func (m *Module) RequireEventSource(ctx context.Context, platform string) error {
	entries, err := m.entries(ctx, false)
	if err != nil {
		return err
	}
	for i := range entries {
		entry := &entries[i]
		if entry.ProviderID != platform {
			continue
		}
		if !slices.Contains(entry.Capabilities, "eventSource") {
			return errEventSourceUnknown
		}
		if entry.EventSourceAvailable {
			return nil
		}
		return errCatalogUnavailable
	}
	if router, ok := m.executor.(*providerexecutor.Router); ok && router.ResolutionStatus(ctx, platform) == providerexecutor.Unavailable {
		return errCatalogUnavailable
	}
	return errEventSourceUnknown
}

func (m *Module) VonageSetup(ctx context.Context) (Setup, error) {
	return m.SMSSetup(ctx, string(providers.Vonage))
}

func (m *Module) SMSSetup(ctx context.Context, provider string) (Setup, error) {
	return m.accountSetup(ctx, provider, "vonage", "sms")
}

// UsesAccountSettings identifies setup flows whose credentials follow the manifest schema.
func UsesAccountSettings(kind string) bool {
	return slices.Contains(accountKinds, kind)
}

var accountKinds = []string{string(providers.Vonage), "sms", string(providers.SES), string(providers.SMTP), string(providers.Telegram)}

func (m *Module) AccountSetup(ctx context.Context, provider string) (Setup, error) {
	return m.accountSetup(ctx, provider, accountKinds...)
}

func (m *Module) accountSetup(ctx context.Context, provider string, supported ...string) (Setup, error) {
	entries, err := m.entries(ctx, false)
	if err != nil {
		return Setup{}, err
	}
	for i := range entries {
		entry := &entries[i]
		if entry.ProviderID == provider && entry.Setup == providerexecutor.Unavailable {
			return Setup{}, errCatalogUnavailable
		}
		if entry.ProviderID == provider && slices.Contains(supported, entry.Setup) {
			return entry.settings, nil
		}
	}
	return Setup{}, errSetupUnsupported
}

var maturityNames = map[integrationv1.Maturity]string{
	integrationv1.Maturity_MATURITY_STABLE:       "stable",
	integrationv1.Maturity_MATURITY_BETA:         "beta",
	integrationv1.Maturity_MATURITY_EXPERIMENTAL: "experimental",
	integrationv1.Maturity_MATURITY_DEPRECATED:   "deprecated",
}

var categoryNames = map[integrationv1.Category]string{
	integrationv1.Category_CATEGORY_MESSAGING: "messaging",
	integrationv1.Category_CATEGORY_SMS:       "sms",
	integrationv1.Category_CATEGORY_EMAIL:     "email",
	integrationv1.Category_CATEGORY_CHAT:      "chat",
	integrationv1.Category_CATEGORY_COMMERCE:  "commerce",
}

var capabilityNames = map[integrationv1.Capability]string{
	integrationv1.Capability_CAPABILITY_EVENT_SOURCE:      "eventSource",
	integrationv1.Capability_CAPABILITY_COMMERCE_SYNC:     "commerceSync",
	integrationv1.Capability_CAPABILITY_BUSINESS_EVENTS:   "businessEvents",
	integrationv1.Capability_CAPABILITY_SMS_SEND:          "smsSend",
	integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK: "deliveryCallbacks",
	integrationv1.Capability_CAPABILITY_TELEGRAM_BOT:      "telegramBot",
	integrationv1.Capability_CAPABILITY_EMAIL_SEND:        "emailSend",
}

func knownNames[T comparable](values []T, names map[T]string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if name := names[value]; name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// ManifestSetup interprets an offered manifest without activating its executor.
func ManifestSetup(manifest *integrationv1.ProviderManifest) (settings Setup, status string) {
	settings = Setup{
		ProviderID:        manifest.GetProviderId(),
		Account:           parseSchema(manifest.GetAccountSchemaJson()),
		SMS:               parseSchema(manifest.GetUseSchemasJson()[integrationv1.Capability_CAPABILITY_SMS_SEND.String()]),
		Version:           manifest.GetSettingsVersion(),
		DeliveryCallbacks: slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK),
	}
	status = setupStatus(manifest)
	if ((status == "ses" || status == "smtp" || status == "telegram") && settings.Account == nil) ||
		((status == "vonage" || status == "sms") && !settings.compatibleSMS()) ||
		(status == "vonage" && !settings.compatibleVonage()) {
		return settings, upgradeRequired
	}
	return settings, status
}

func manifestStatus(manifest *integrationv1.ProviderManifest) string {
	for _, capability := range manifest.GetRequiredCapabilities() {
		if capabilityNames[capability] == "" || !slices.Contains(manifest.GetCapabilities(), capability) {
			return upgradeRequired
		}
	}
	switch manifest.GetMaturity() {
	case integrationv1.Maturity_MATURITY_DEPRECATED:
		return "unavailable"
	case integrationv1.Maturity_MATURITY_STABLE, integrationv1.Maturity_MATURITY_BETA,
		integrationv1.Maturity_MATURITY_EXPERIMENTAL,
		integrationv1.Maturity_MATURITY_UNSPECIFIED:
		return ""
	default:
		return upgradeRequired
	}
}

func supportsEventSource(manifest *integrationv1.ProviderManifest) bool {
	return manifestStatus(manifest) == "" &&
		slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_EVENT_SOURCE) &&
		manifest.GetSettingsVersion() == providerexecutor.EventSourceSettingsVersion &&
		visitornamespace.ValidPlatformID(manifest.GetProviderId())
}

func setupStatus(manifest *integrationv1.ProviderManifest) string {
	if status := manifestStatus(manifest); status != "" {
		return status
	}
	if manifest.GetProviderId() == shopify.ID {
		if manifest.GetSettingsVersion() == shopify.SettingsVersion && manifest.GetOauth() != nil {
			return "oauth"
		}
		return upgradeRequired
	}
	if manifest.GetProviderId() == string(providers.Telegram) {
		if manifest.GetSettingsVersion() != 1 ||
			!slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_TELEGRAM_BOT) {
			return upgradeRequired
		}
		return "telegram"
	}
	if id := manifest.GetProviderId(); id == smtp.ID || id == smtp.PostmarkID || id == smtp.MailgunID || id == string(providers.SES) {
		if manifest.GetSettingsVersion() != 1 ||
			!slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_EMAIL_SEND) {
			return upgradeRequired
		}
		if id == string(providers.SES) {
			return id
		}
		return "smtp"
	}
	if manifest.GetProviderId() != string(providers.Vonage) {
		if manifest.GetSettingsVersion() != 0 && slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_SMS_SEND) && manifest.GetAccountSchemaJson() != "" {
			return "sms"
		}
		if slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_EVENT_SOURCE) {
			if supportsEventSource(manifest) {
				return "eventSource"
			}
			return upgradeRequired
		}
		return "unsupportedProvider"
	}
	if manifest.GetSettingsVersion() == 0 ||
		!slices.Contains(manifest.GetCapabilities(), integrationv1.Capability_CAPABILITY_SMS_SEND) {
		return upgradeRequired
	}
	return "vonage"
}

func documentationURL(raw string) string {
	doc, err := url.Parse(raw)
	if err != nil || doc.Scheme != "https" || doc.Hostname() == "" || doc.User != nil {
		return ""
	}
	return doc.String()
}

// CheckSMS inspects the selected implementation for this account.
func (m *Module) CheckSMS(ctx context.Context, setup Setup, credentials map[string]string) *integrationv1.CheckConnectionResponse {
	checker, ok := m.executor.(providerexec.ConnectionChecker)
	if !ok {
		return &integrationv1.CheckConnectionResponse{Issue: integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED}
	}
	report, err := checker.CheckConnection(ctx, &integrationv1.CheckConnectionRequest{
		ProviderId: setup.ProviderID, SettingsVersion: setup.Version, Credentials: credentials,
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
