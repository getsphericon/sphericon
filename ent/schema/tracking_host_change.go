package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
)

// TrackingHostChange is one entry of the change log behind the service read of Tracking
// domain hosts (ADR 0038, ADR 0071): a host entering dns_verified or serving, or leaving them
// (back to pending, or its Tracking domain gone).
// The id is the position in the log. An ent hook on TrackingDomain
// (internal/trackinghostlog) writes it in the transaction of the change, so no write
// path can forget it, and takes an advisory lock held to the end of the transaction so
// positions commit in the order they are taken: a reader that passed a position cannot
// miss an entry committed below it. Only that hook writes the table; ee/staff reads it.
// It has no Workspace edge: an entry must outlive the Workspace row it reports, because
// the removal of a host is what a platform service reads it for.
type TrackingHostChange struct {
	ent.Schema
}

func (TrackingHostChange) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tracking_host_changes"},
	}
}

func (TrackingHostChange) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The Workspace that held the host at this change.
		field.Int64(WorkspaceColumn).
			Immutable().
			Annotations(NotWorkspaceOwned{
				Reason: "the entry outlives the Workspace row it reports, read by a platform service across Workspaces",
			}, NoKey{
				Reason: "tombstone of the Workspace that held the host: the entry outlives the Workspace row, because the removal of a host is what the platform service reads the log for",
			}),
		// The Tracking domain's host.
		field.String("host").
			NotEmpty().
			Immutable(),
		// The state the host entered, or removed when it left dns_verified and serving.
		field.Enum("state").
			Annotations(Attribute(reasonFact)).
			GoType(trackinghost.ChangeState("")).
			Immutable(),
	}
}

// Mixin gives the change a creation time: when the change was recorded.
func (TrackingHostChange) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (TrackingHostChange) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("host"),
	}
}
