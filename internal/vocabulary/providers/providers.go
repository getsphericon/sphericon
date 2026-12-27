// Package providers names the sending providers an Integration uses and what a provider reports it
// is doing about an account: the lists an Integration stores. It is a leaf, so the ent schema types
// those columns with it. It names no Provider (ADR 0319): a Provider is an ID from the catalog.
package providers

// Enforcement is a provider's measure against an account for the mail it sent (SES
// EnforcementStatus).
type Enforcement string

const (
	// EnforcementNone: the account sends normally. An Integration stores it as no value.
	EnforcementNone Enforcement = ""
	// EnforcementProbation: the provider has put the account under review; it still sends.
	EnforcementProbation Enforcement = "probation"
	// EnforcementShutdown: the provider has stopped the account's sending until it is resumed.
	EnforcementShutdown Enforcement = "shutdown"
)

// Values is every measure an Integration stores (EnforcementNone is stored as no value), for the
// ent enum column typed with it.
func (Enforcement) Values() []string {
	return []string{string(EnforcementProbation), string(EnforcementShutdown)}
}

// SettingsFault is why the app cannot use the stored settings of a Connection (ADR 0349): the
// standing that stops that Connection alone.
type SettingsFault string

const (
	// SettingsUnreadable: the stored settings, the account's or a sender's, do not open.
	SettingsUnreadable SettingsFault = "unreadable"
	// SettingsUnsupportedVersion: the settings are of a version the adapter does not read.
	SettingsUnsupportedVersion SettingsFault = "unsupportedVersion"
	// SettingsInvalid: the settings fail the adapter's schema or name another account.
	SettingsInvalid SettingsFault = "invalid"
)

// Values is every fault, for the ent enum column typed with it.
func (SettingsFault) Values() []string {
	return []string{string(SettingsUnreadable), string(SettingsUnsupportedVersion), string(SettingsInvalid)}
}

// AccountCallback is how the callbacks a Provider sends to an account's own address, not to a
// sender's, reach the Connection's endpoint (ADR 0309).
type AccountCallback string

const (
	// AccountCallbackRegistered: the app set the address at the Provider.
	AccountCallbackRegistered AccountCallback = "registered"
	// AccountCallbackManual: the Provider would not take the address, or it holds another system's,
	// so the endpoint is shown to paste.
	AccountCallbackManual AccountCallback = "manual"
)

// Values is every setup, for the ent enum column typed with it.
func (AccountCallback) Values() []string {
	return []string{string(AccountCallbackRegistered), string(AccountCallbackManual)}
}

// MailFromStatus is what a provider last said of a custom MAIL FROM domain it was told to use for a
// Sending domain (ADR 0184): whether it found the domain's MX record.
type MailFromStatus string

const (
	// MailFromPending: the provider has not looked for the MX record yet.
	MailFromPending MailFromStatus = "pending"
	// MailFromSuccess: the provider found the MX record and sends with the custom domain.
	MailFromSuccess MailFromStatus = "success"
	// MailFromFailed: the provider cannot find the MX record, or it no longer exists.
	MailFromFailed MailFromStatus = "failed"
	// MailFromTemporaryFailure: a passing issue kept the provider from telling.
	MailFromTemporaryFailure MailFromStatus = "temporary_failure"
)

// Values is every status, for the ent enum column typed with it.
func (MailFromStatus) Values() []string {
	return []string{string(MailFromPending), string(MailFromSuccess), string(MailFromFailed), string(MailFromTemporaryFailure)}
}

// MXFailureBehavior is what a provider does with a send while the custom MAIL FROM domain's MX
// record fails.
type MXFailureBehavior string

const (
	// MXFailureFallBack: the provider sends with its own MAIL FROM domain instead.
	MXFailureFallBack MXFailureBehavior = "fall_back"
	// MXFailureReject: the provider refuses the send.
	MXFailureReject MXFailureBehavior = "reject"
)

// Values is every behaviour, for the ent enum column typed with it.
func (MXFailureBehavior) Values() []string {
	return []string{string(MXFailureFallBack), string(MXFailureReject)}
}

// ID is an adapter's id in the provider catalog: what a Connection, a catalog Entry and a Setup name
// their adapter by. It is an open set (an executor adds adapters this app does not name), so it is
// not an enum, and the app names no member: an id is read from a manifest (ADR 0319).
type ID string
