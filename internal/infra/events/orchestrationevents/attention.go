package orchestrationevents

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Needs attention changes are opt-in webhook events (ADR 0187).
const (
	NameAttentionOpened   = "needs_attention.opened"
	NameAttentionResolved = "needs_attention.resolved"
)

// AttentionChange identifies one opening of a blocked item, and optionally its resolution.
// ObjectID is the public id, including the Workspace's own address for a standing change.
type AttentionChange struct {
	WorkspaceID int64               `json:"workspaceId"`
	Kind        AttentionKind       `json:"kind"`
	ObjectType  AttentionObjectType `json:"objectType"`
	ObjectID    string              `json:"objectId"`
	StartedAt   time.Time           `json:"startedAt"`
	ResolvedAt  *time.Time          `json:"resolvedAt,omitempty"`
	// Bounces are the hard bounces of a Broadcast held for them (ADR 0269) as they stood when the item
	// opened; nil on any other item and on a resolution, which no row keeps them for.
	Bounces *AttentionBounces `json:"bounces,omitempty"`
}

// AttentionBounces is the hard bounces, the messages sent and the Recipients left of a Broadcast held
// for its bounces.
type AttentionBounces struct {
	HardBounces int `json:"hardBounces"`
	Sent        int `json:"sent"`
	Left        int `json:"left"`
}

// EventNames are the names the type answers to: an opening and a resolution (events.SharedNames).
func (*AttentionChange) EventNames() []string {
	return []string{NameAttentionOpened, NameAttentionResolved}
}

func (e *AttentionChange) EventName() string {
	if e.ResolvedAt != nil {
		return NameAttentionResolved
	}
	return NameAttentionOpened
}

func (*AttentionChange) EventVersion() int  { return 1 }
func (e *AttentionChange) Workspace() int64 { return e.WorkspaceID }

// EventID identifies the opening independently of the observation or delivery time.
// Envelope.SourceID includes the event name, so a resolution has its own delivery id.
func (e *AttentionChange) EventID() string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s:%s:%s:%s", e.WorkspaceID, e.Kind, e.ObjectType, e.ObjectID, e.StartedAt.UTC().Format(time.RFC3339Nano)))
	return hex.EncodeToString(sum[:])
}

// WebhookOptIn marks the change as an event an endpoint receives only when its filter names it.
func (*AttentionChange) WebhookOptIn() {}

type attentionObjectData struct {
	Type AttentionObjectType `json:"type"`
	ID   string              `json:"id"`
}

type attentionData struct {
	Kind       AttentionKind       `json:"kind"`
	Object     attentionObjectData `json:"object"`
	StartedAt  time.Time           `json:"startedAt"`
	ResolvedAt *time.Time          `json:"resolvedAt"`
	Bounces    *AttentionBounces   `json:"bounces"`
}

// WebhookShape is the `data` of the Needs attention webhook payload (events.WebhookShaped).
func (e *AttentionChange) WebhookShape() any {
	return attentionData{
		Kind: e.Kind, Object: attentionObjectData{Type: e.ObjectType, ID: e.ObjectID},
		StartedAt: e.StartedAt, ResolvedAt: e.ResolvedAt, Bounces: e.Bounces,
	}
}

// WebhookSample is a sample event of the type s.Name, a test delivery's (events.WebhookSampled).
func (*AttentionChange) WebhookSample(s events.Sample) events.DomainEvent {
	ev := &AttentionChange{
		WorkspaceID: s.WorkspaceID, Kind: AttentionBroadcastHeld, ObjectType: AttentionObjectBroadcast,
		ObjectID: "2001", StartedAt: s.At.Add(-time.Hour),
	}
	if s.Name == NameAttentionResolved {
		ev.ResolvedAt = &s.At
	}
	return ev
}
