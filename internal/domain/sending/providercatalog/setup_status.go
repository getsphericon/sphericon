package providercatalog

import "github.com/getsphericon/sphericon/internal/infra/providerexecutor"

// SetupStatus is how a Workspace sets a Provider up from the catalog, or why it cannot: a setup flow
// this app understands, or the reason its manifest or its executor holds it back.
type SetupStatus string

const (
	SetupOAuth               SetupStatus = "oauth"
	SetupOAuthNotConfigured  SetupStatus = "oauthNotConfigured"
	SetupTelegram            SetupStatus = "telegram"
	SetupSMTP                SetupStatus = "smtp"
	SetupSES                 SetupStatus = "ses"
	SetupSMS                 SetupStatus = "sms"
	SetupVonage              SetupStatus = "vonage"
	SetupEventSource         SetupStatus = "eventSource"
	SetupUnsupportedProvider SetupStatus = "unsupportedProvider"
	// SetupUnavailable is a deprecated adapter.
	SetupUnavailable SetupStatus = "unavailable"
)

// The reasons of the executor router, which an observation carries, under the router's own values.
const (
	SetupUpgradeRequired       = SetupStatus(providerexecutor.UpgradeRequired)
	SetupExecutorUnavailable   = SetupStatus(providerexecutor.Unavailable)
	SetupExecutorUnconfigured  = SetupStatus(providerexecutor.Unrouted)
	SetupRestricted            = SetupStatus(providerexecutor.Restricted)
	SetupRetired               = SetupStatus(providerexecutor.Retired)
	SetupAuthorizationRequired = SetupStatus(providerexecutor.AuthorizationRequired)
	SetupSettingsIncompatible  = SetupStatus(providerexecutor.SettingsIncompatible)
)

// routerStatus is the SetupStatus of the router's reason, empty for a Provider the router runs.
func routerStatus(status providerexecutor.Status) SetupStatus {
	switch status {
	case providerexecutor.Unavailable:
		return SetupExecutorUnavailable
	case providerexecutor.Restricted:
		return SetupRestricted
	case providerexecutor.Retired:
		return SetupRetired
	case providerexecutor.Unrouted:
		return SetupExecutorUnconfigured
	case providerexecutor.UpgradeRequired:
		return SetupUpgradeRequired
	case providerexecutor.AuthorizationRequired:
		return SetupAuthorizationRequired
	case providerexecutor.SettingsIncompatible:
		return SetupSettingsIncompatible
	}
	return ""
}
