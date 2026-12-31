package messaging

import (
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// GenericSenderConfig is the sealed settings of a catalog sender. Address and
// FromName are saved from the schema so reads and sends need no catalog lookup.
type GenericSenderConfig struct {
	ProviderID providers.ID      `json:"providerId"`
	Channel    channels.Channel  `json:"channel"`
	Values     map[string]string `json:"values"`
	// Secrets are the names of the Values the use schema marked `writeOnly` when they were saved: no
	// read shows them, also while the Provider's manifest cannot be read.
	Secrets       []string               `json:"secrets,omitempty"`
	Address       string                 `json:"address"`
	DisplayName   string                 `json:"displayName,omitempty"`
	Warnings      []StoredSettingWarning `json:"warnings,omitempty"`
	FromName      string                 `json:"fromName,omitempty"`
	CallbackSetup CallbackSetup          `json:"callbackSetup,omitempty"`
	Claimed       bool                   `json:"claimed,omitempty"`
	// VerifyToken is what the Provider shows back when it checks a number's own callback address
	// (a WhatsApp number's): the app generates it and shows it to paste where it could not set the
	// address itself.
	VerifyToken string `json:"verifyToken,omitempty"`
	// SettingsVersion is the settings version Values are in (ADR 0349): a sender whose account is in
	// another one is not sent through. 0 names none, as for a sender with no account.
	SettingsVersion uint32 `json:"settingsVersion,omitempty"`
}

// AccountAuthorization is the account a sender of any Channel sends through.
type AccountAuthorization struct {
	// Account is what the executor is asked with, credentials included: it is never logged or returned by an API.
	Account *integrationv1.Account
	// DeliveryReports says whether the account's Provider reports deliveries back.
	DeliveryReports bool
}

func (a AccountAuthorization) provider() providers.ID { return providers.ID(a.Account.GetProviderId()) }

// StoredSettingWarning is a provider setting warning recorded when a sender is saved.
type StoredSettingWarning struct {
	Code     string `json:"code"`
	Property string `json:"property"`
}

// CallbackSetup is how a sender's callbacks reach the Integration's hook (ADR 0308).
type CallbackSetup string

const (
	// CallbacksRegistered: the app set the address at the Provider.
	CallbacksRegistered CallbackSetup = "registered"
	// CallbacksManual: the app has not confirmed that it set the address (the adapter cannot, the
	// Provider would not let it or did not answer), so the hook URL is shown to paste.
	CallbacksManual CallbackSetup = "manual"
	// CallbacksNone: the sender has no callback, as an alphanumeric sender ID has none.
	CallbacksNone CallbackSetup = "none"
)
