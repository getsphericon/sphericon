package events

import "context"

// ChangeSource is what made the change an event tells of, as far as a Webhook endpoint chooses by it
// (ADR 0420): the API token whose request published the event. It is empty for every other change, and
// for an envelope queued before the mark existed. It says who made the change, never what the event
// means: no consumer but the Webhook endpoints' reads it.
type ChangeSource struct {
	// APITokenID is the Workspace's API token of the request, 0 for none. A Personal token, an Agent
	// connection and an Organization token leave it 0.
	APITokenID int64 `json:"apiTokenId,omitempty"`
}

type changeSourceKey struct{}

// WithChangeSource returns ctx for a request made by source: every event published in it carries the
// mark on its envelope (Envelope.ChangeSource), one that a subscriber publishes in the same transaction
// included. Like SendLocked, it is not carried into the jobs the request queues, so what a Rule or an
// Automation does in answer is a change of its own.
func WithChangeSource(ctx context.Context, source ChangeSource) context.Context {
	return context.WithValue(ctx, changeSourceKey{}, source)
}

// changeSourceIn is the ChangeSource ctx carries, empty outside WithChangeSource.
func changeSourceIn(ctx context.Context) ChangeSource {
	source, _ := ctx.Value(changeSourceKey{}).(ChangeSource)
	return source
}
