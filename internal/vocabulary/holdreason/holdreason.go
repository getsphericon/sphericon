// Package holdreason names why a send is Held (GLOSSARY: Hold, ADR 0015): the one list of reasons
// Outbound send holds a send for, which a held Broadcast stores and the contract's HoldReason
// carries. It is a leaf, so the ent schema types its column with it. The holds package declares the
// Workspace-level reasons and Outbound send the source-level ones, each from this list.
package holdreason

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// Reason is why a send is Held.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new reason is added by adding
// its constant, then following the lint errors, which name order and source below among the tables
// and switches that do not list it.
type Reason string

// The Workspace-level reasons: they describe the Workspace, not one send, and the layout's banner
// shows them.
const (
	WorkspaceSuspended       Reason = "workspace_suspended"
	WorkspacePendingDeletion Reason = "workspace_pending_deletion"
	StaffHold                Reason = "staff_hold"
)

// The source-level reasons: a member fixes them on what sends, its Integration or its Sending
// domain.
const (
	// NoIntegration: no Integration can send it; the one named is disabled or archived, or the
	// Workspace has no default.
	NoIntegration Reason = "no_integration"
	// NoConnection: a sender of a Provider that is not a Built-in provider has no Connection, so no
	// account to send through (ADR 0327); it lifts when a Member attaches a Connection to it.
	NoConnection Reason = "no_connection"
	// UnverifiedDomain: an email's From is on no verified Sending domain of the Workspace.
	UnverifiedDomain Reason = "unverified_domain"
	// SettingsUnusable: the app cannot use the stored settings of the sender's Connection (ADR 0349);
	// it lifts when the Connection gets a new authorization.
	SettingsUnusable Reason = "settings_unusable"
	// ProviderStopped: the provider has stopped the account behind the Integration (ADR 0067); it
	// lifts when a quota read finds it sending again.
	ProviderStopped Reason = "provider_stopped"
	// ProviderRefused: the provider refused the Integration's credentials or account at send time
	// (Telegram's 401, a revoked bot token; an SMS account's refused key, a suspended account, a sender the
	// account cannot use); it lifts when the Integration is saved again or its Connection's
	// credentials are replaced.
	ProviderRefused Reason = "provider_refused"
	// TemplateUnavailable: Meta does not let the WhatsApp template of one Broadcast or one send Step be
	// sent (ADR 0079). The source retries one message about hourly after reading the template; once
	// Meta withdrew it for good, it lifts when the author picks another.
	TemplateUnavailable Reason = "template_unavailable"
	// HighBounces: an email Broadcast's hard bounces reached the core's limits (ADR 0269); only a
	// person lifts it, by continuing the Broadcast in the frontend or cancelling it. Only a Broadcast
	// is held for it.
	HighBounces Reason = "high_bounces"
	// ContentRefused is an SMS Broadcast waiting for a Member to review repeated content refusals (ADR 0290).
	ContentRefused Reason = "content_refused"
)

// order is every reason, Workspace-level first.
var order = closedset.Order[Reason]{
	WorkspaceSuspended: 0, WorkspacePendingDeletion: 1, StaffHold: 2,
	NoIntegration: 3, NoConnection: 4, UnverifiedDomain: 5, SettingsUnusable: 6, ProviderStopped: 7, ProviderRefused: 8, TemplateUnavailable: 9, HighBounces: 10, ContentRefused: 11,
}

// source says of every reason whether it is source-level (a member fixes it on what sends) rather
// than Workspace-level.
var source = map[Reason]bool{
	WorkspaceSuspended: false, WorkspacePendingDeletion: false, StaffHold: false,
	NoIntegration: true, NoConnection: true, UnverifiedDomain: true, SettingsUnusable: true, ProviderStopped: true, ProviderRefused: true, TemplateUnavailable: true, HighBounces: true, ContentRefused: true,
}

// review says of every reason whether it holds a Broadcast until a person reviews it, continuing or
// cancelling it, rather than until a check passes again.
var review = map[Reason]bool{
	WorkspaceSuspended: false, WorkspacePendingDeletion: false, StaffHold: false,
	NoIntegration: false, NoConnection: false, UnverifiedDomain: false, SettingsUnusable: false, ProviderStopped: false, ProviderRefused: false, TemplateUnavailable: false, HighBounces: true, ContentRefused: true,
}

// Values is every reason, as an ent enum column takes them.
func (Reason) Values() []string { return order.Values() }

// Source is the source-level reasons, in order.
func Source() []Reason {
	return lo.Filter(order.Members(), func(r Reason, _ int) bool { return source[r] })
}

// Review is the reasons that ask for a review, in order.
func Review() []Reason {
	return lo.Filter(order.Members(), func(r Reason, _ int) bool { return review[r] })
}

// IsReview is whether a Broadcast held for r waits for a review.
func IsReview(r Reason) bool { return review[r] }

// HeldForNoConnection is whether a sender is held with NoConnection (ADR 0327): only a Built-in
// provider's sender, whose manifest says it is the app's own, goes without a Connection. It is the one
// place the rule is written; the manifest is where builtIn comes from.
func HeldForNoConnection(hasConnection, builtIn bool) bool {
	return !hasConnection && !builtIn
}
