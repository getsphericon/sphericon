package events

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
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

func (e *AttentionChange) webhookData() (json.RawMessage, error) {
	type object struct {
		Type AttentionObjectType `json:"type"`
		ID   string              `json:"id"`
	}
	return json.Marshal(struct {
		Kind       AttentionKind `json:"kind"`
		Object     object        `json:"object"`
		StartedAt  time.Time     `json:"startedAt"`
		ResolvedAt *time.Time    `json:"resolvedAt,omitempty"`
	}{Kind: e.Kind, Object: object{Type: e.ObjectType, ID: e.ObjectID}, StartedAt: e.StartedAt, ResolvedAt: e.ResolvedAt})
}
