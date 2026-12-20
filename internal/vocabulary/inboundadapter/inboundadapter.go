// Package inboundadapter names the Inbound adapter an Integration reads its provider's callbacks
// with (ADR 0254): the name its Provider's manifest gives it (ADR 0319). It is a leaf, so the ent
// schema types that column with it.
package inboundadapter

// Adapter is the name of an Inbound adapter as the manifest of the Integration's Provider lists it.
// The app knows no adapter: the manifest's list is its set, so the type is open, and no switch over
// it is exhaustive.
type Adapter string

// The adapters whose name the outbound side of an Email send acts on, to have the provider echo
// a message's origin in its callbacks (internal/infra/messaging/mime.go). They are names a manifest
// gives, kept here only until a Provider's own echo moves into its adapter.
const (
	// SNS is SES's events in an SNS notification.
	SNS Adapter = "sns"
	// EventPublishing is SES's event publishing posted over HTTP.
	EventPublishing Adapter = "eventPublishing"
	// Postmark is Postmark's webhook.
	Postmark Adapter = "postmark"
	// Mailgun is Mailgun's webhook.
	Mailgun Adapter = "mailgun"
)
