// Package providers names the sending providers an Integration uses and what a provider reports it
// is doing about an account: the lists an Integration stores and the contract's provider enum
// carries. It is a leaf, so the ent schema types those columns with it.
package providers

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// Provider identifies a concrete provider implementation.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new Provider is added by
// adding its constant, then following the lint errors, which name order and channelOf below among
// the tables and switches that do not list it.
type Provider string

const (
	SMTP Provider = "smtp"
	SES  Provider = "ses"
	// Telegram is a Workspace's own Telegram bot, reached through the Bot API.
	Telegram Provider = "telegram"
	// SMS is an SMS route that sends through a Workspace Connection. The Connection's own provider
	// (its adapter's manifest) says which service sends, what a sender must look like and how its
	// callbacks are verified: the route keeps none of that.
	SMS Provider = "sms"
	// Generic is a sender of any Provider, stored as its Channel, its Connection and the values of
	// the Provider's use schema (ADR 0319): the app names no Provider for it. It sends on whatever
	// Channel its row says, so it has no Channel of its own.
	Generic Provider = "generic"
)

// order is every Provider, in the order the enum lists them.
var order = closedset.Order[Provider]{SMTP: 0, SES: 1, Telegram: 2, SMS: 3, Generic: 4}

// channelOf is the Channel each Provider sends on. A Provider belongs to exactly one Channel: an
// Integration's channel is read from here.
var channelOf = map[Provider]channels.Channel{
	SMTP:     channels.Email,
	SES:      channels.Email,
	Telegram: channels.Telegram,
	SMS:      channels.SMS,
	// Generic sends on its row's Channel.
	Generic: "",
}

// Channel is the Channel the Provider sends on, "" for a value that names no Provider and for
// Generic, whose Channel is its row's.
func (p Provider) Channel() channels.Channel { return channelOf[p] }

// BuiltIn reports whether a sender stored with this Provider and Connection is a Built-in
// provider's: a generic sender with no Connection (ADR 0319). Nothing else is stored without one.
func BuiltIn(p Provider, connectionID *int64) bool { return p == Generic && connectionID == nil }

// OnChannel is every Provider of the Channel, in enum order.
func OnChannel(ch channels.Channel) []Provider {
	return lo.Filter(order.Members(), func(p Provider, _ int) bool { return channelOf[p] == ch })
}

// Values is every Provider as a string, for the ent enum column typed with it.
func (Provider) Values() []string { return order.Values() }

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

// KeepsEnvelope reports whether the Provider keeps a Sending domain's envelope (its MAIL FROM) as a
// setting of its own the app can read (SES's custom MAIL FROM, ADR 0184). An SMTP relay's envelope
// is set at a provider the app does not know; a Built-in provider sends nowhere.
func (p Provider) KeepsEnvelope() bool { return p == SES }

// MailFromStatus is what a provider last said of a custom MAIL FROM domain it was told to use for a
// Sending domain (SES MailFromDomainStatus, ADR 0184): whether it found the domain's MX record.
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
// record fails (SES BehaviorOnMxFailure).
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
// not an enum; the Providers this app names are members, and ID yields theirs.
type ID string

// Named is the Provider an id names; false for an adapter this app does not name.
func (id ID) Named() (Provider, bool) {
	return order.Parse(string(id))
}

// ID is the Provider's id in the provider catalog.
func (p Provider) ID() ID { return ID(p) }

// SMSSenderSetting is the key of the sender in the settings an SMS use schema describes (ADR 0307):
// the number or name a message goes out from, which the other settings of the schema may select.
const SMSSenderSetting = "from"

// Parse reads s as a Provider, the one way a stored or received string becomes one: ok is false
// for a value that names none.
func Parse(s string) (Provider, bool) { return order.Parse(s) }
