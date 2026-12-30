package events

import (
	"context"

	"github.com/getsphericon/sphericon/internal/vocabulary/auditcredential"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
)

// ChangeSource is what made the change an event tells of, as a webhook delivery says it (ADR 0421), and
// the API token by which a Webhook endpoint leaves changes out (ADR 0420). It says who made the change,
// never what the event means: no consumer but the Webhook endpoints' reads it.
type ChangeSource struct {
	// Kind is empty for the app itself (a job, a Rule, an Automation) and for what a provider reports, which
	// no request marks, and on an envelope queued before the kinds existed: a delivery says `system` for it.
	Kind changesource.Kind `json:"kind,omitempty"`
	// APITokenID is the Workspace's API token of the request, 0 for every kind but changesource.APIToken.
	APITokenID int64 `json:"apiTokenId,omitempty"`
}

// TokenSource is the source of a request made with the token of the id, a credential of the kind. Only
// the Workspace's API token is named.
func TokenSource(kind auditcredential.Kind, tokenID int64) ChangeSource {
	switch kind {
	case auditcredential.APIToken:
		return ChangeSource{Kind: changesource.APIToken, APITokenID: tokenID}
	case auditcredential.OrganizationToken:
		return ChangeSource{Kind: changesource.OrganizationToken}
	case auditcredential.PersonalToken:
		return ChangeSource{Kind: changesource.PersonalToken}
	case auditcredential.AgentConnection:
		return ChangeSource{Kind: changesource.AgentConnection}
	case auditcredential.Session:
		return ChangeSource{Kind: changesource.User}
	}
	return ChangeSource{}
}

type changeSourceKey struct{}

// WithChangeSource returns ctx for a request made by source: every event published in it carries the
// mark on its envelope (Envelope.ChangeSource), one that a subscriber publishes in the same transaction
// included. Like SendLocked, it is not carried into the jobs the request queues, so what a Rule or an
// Automation does in answer is a change of its own.
func WithChangeSource(ctx context.Context, source ChangeSource) context.Context {
	return context.WithValue(ctx, changeSourceKey{}, source)
}

// ByContact is WithChangeSource for what the person did themselves.
func ByContact(ctx context.Context) context.Context {
	return WithChangeSource(ctx, ChangeSource{Kind: changesource.Contact})
}

// changeSourceIn is the ChangeSource ctx carries, empty outside WithChangeSource.
func changeSourceIn(ctx context.Context) ChangeSource {
	source, _ := ctx.Value(changeSourceKey{}).(ChangeSource)
	return source
}

// changeSourceData is the public form of a ChangeSource, the contract's WebhookChangeSource.
type changeSourceData struct {
	Kind       changesource.Kind `json:"kind"`
	APITokenID *string           `json:"apiTokenId"`
}

func (s ChangeSource) data() changeSourceData {
	kind := s.Kind
	switch {
	case s.APITokenID != 0:
		// An envelope queued before the kinds existed carries the token alone.
		kind = changesource.APIToken
	case kind == "":
		kind = changesource.System
	}
	return changeSourceData{Kind: kind, APITokenID: PublicIDOrNull(s.APITokenID)}
}
