package providercatalog

import "github.com/getsphericon/sphericon/internal/infra/providerexecutor"

// SetupStatus is how a Workspace sets a Provider up from the catalog, or why it cannot: a setup flow
// this app understands, or the reason its manifest or its executor holds it back.
type SetupStatus string

const (
	SetupOAuth              SetupStatus = "oauth"
	SetupOAuthNotConfigured SetupStatus = "oauthNotConfigured"
	// SetupAccountSchema is a Provider that sends and whose account is the manifest's account
	// schema: the same flow for every Provider, whatever it sends (ADR 0319).
	SetupAccountSchema       SetupStatus = "accountSchema"
	SetupEventSource         SetupStatus = "eventSource"
	SetupGuideOnly           SetupStatus = "guideOnly"
	SetupUnsupportedProvider SetupStatus = "unsupportedProvider"
	// SetupUnavailable is a deprecated adapter.
	SetupUnavailable SetupStatus = "unavailable"
)

// The reasons of the executor router, which an observation carries: each is the router's own text
// (setupOf maps a providerexecutor.Status to its SetupStatus).
const (
	SetupUpgradeRequired       SetupStatus = "upgradeRequired"
	SetupExecutorUnavailable   SetupStatus = "executorUnavailable"
	SetupExecutorUnconfigured  SetupStatus = "executorUnconfigured"
	SetupRestricted            SetupStatus = "restricted"
	SetupRetired               SetupStatus = "retired"
	SetupAuthorizationRequired SetupStatus = "authorizationRequired"
	SetupSettingsIncompatible  SetupStatus = "settingsIncompatible"
)

// setupOf is the setup status an executor router's reason s gives a Provider.
func setupOf(s providerexecutor.Status) SetupStatus {
	switch s {
	case providerexecutor.UpgradeRequired:
		return SetupUpgradeRequired
	case providerexecutor.Unavailable:
		return SetupExecutorUnavailable
	case providerexecutor.Unrouted:
		return SetupExecutorUnconfigured
	case providerexecutor.Restricted:
		return SetupRestricted
	case providerexecutor.Retired:
		return SetupRetired
	case providerexecutor.AuthorizationRequired:
		return SetupAuthorizationRequired
	case providerexecutor.SettingsIncompatible:
		return SetupSettingsIncompatible
	}
	panic("providercatalog: unknown executor status " + string(s))
}

// SetupKind is how an account of a Provider is set up, whatever the Provider is.
type SetupKind string

const (
	KindAccountSchema SetupKind = "accountSchema"
	KindOAuth         SetupKind = "oauth"
	KindGuideOnly     SetupKind = "guideOnly"
	KindEventSource   SetupKind = "eventSource"
	KindUnsupported   SetupKind = "unsupported"
	KindUnavailable   SetupKind = "unavailable"
)

// Kind is the generic setup of the entry: the per-Provider flows share one account schema.
func (e Entry) Kind() SetupKind {
	switch {
	case UsesAccountSettings(e.Setup):
		return KindAccountSchema
	case e.Setup == SetupOAuth:
		return KindOAuth
	case e.Setup == SetupGuideOnly:
		return KindGuideOnly
	case e.Setup == SetupEventSource:
		return KindEventSource
	case e.Setup == SetupUnsupportedProvider, e.Setup == SetupUpgradeRequired, e.Setup == SetupSettingsIncompatible:
		return KindUnsupported
	default:
		return KindUnavailable
	}
}
