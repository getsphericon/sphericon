package events

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

const activityActionPrefix = systemevent.InstanceActivityPrefix
const nameActivityRecorded = activityActionPrefix + "recorded"

// ActivityKind is a fact that the Instance activity projection records (ADR 0225).
type ActivityKind string

const (
	ActivitySignupStarted           ActivityKind = activityActionPrefix + "signup_started"
	ActivityEmailConfirmed          ActivityKind = activityActionPrefix + "email_confirmed"
	ActivityWorkspaceCreated        ActivityKind = activityActionPrefix + "workspace_created"
	ActivitySendingDomainVerified   ActivityKind = activityActionPrefix + "sending_domain_verified"
	ActivityAutomationCreated       ActivityKind = activityActionPrefix + "automation_created"
	ActivityAutomationPublished     ActivityKind = activityActionPrefix + "automation_published"
	ActivityBroadcastCreated        ActivityKind = activityActionPrefix + "broadcast_created"
	ActivityBroadcastSendingStarted ActivityKind = activityActionPrefix + "broadcast_sending_started"
)

// Activity is an occurrence recorded in the same transaction as its successful source change.
// ObjectID is the Sending domain, Automation or Broadcast according to Kind. WasActive applies
// to an Automation Publish. A zero UserID is a Workspace or Instance action without a User.
type Activity struct {
	Kind        ActivityKind
	OccurredAt  time.Time
	WorkspaceID int64
	ObjectID    int64
	UserID      int64
	WasActive   bool

	actorID string
}

// WithActor identifies the User behind a scoped action, when the scope acts as a User.
func (a Activity) WithActor(actor Actor) Activity {
	if actor.Kind == ActorUser {
		a.actorID = actor.ID
	}
	return a
}

// ActivityDestination supplies the Instance setting to the source transaction.
type ActivityDestination interface {
	ReadActivityDestinationIn(ctx context.Context, tx *ent.Client) (*int64, error)
	HoldActivityDestinationIn(ctx context.Context, tx *ent.Client) (*int64, error)
}

// UseActivityDestination installs the Instance setting reader. Register during composition.
func (b *Bus) UseActivityDestination(setting ActivityDestination) {
	b.activityDestination = setting
}

// UseActivityContact installs the owner of the projected Contact. Its result is zero when the
// User no longer exists or the alias belongs to an ordinary Contact. Register during composition.
func (b *Bus) UseActivityContact(resolve func(context.Context, *ent.Client, *ent.Scoped, int64) (int64, error)) {
	b.activityContact = resolve
}

// ActivityDestinationIn reads the selection for a Workspace deletion. The caller holds the
// Workspace row against a concurrent selection of that Workspace.
func (b *Bus) ActivityDestinationIn(ctx context.Context, in InTx) (*int64, error) {
	p, err := b.publisherOf(in)
	if err != nil || b.activityDestination == nil {
		return nil, err
	}
	return b.activityDestination.ReadActivityDestinationIn(ctx, p.client)
}

// RecordActivityIn materializes the occurrence in the destination chosen now, inside the source
// transaction. A rolled-back source change has no Event. A retried source operation calls this
// only after a new successful transition. There is no later materialization that could reroute it.
func (b *Bus) RecordActivityIn(ctx context.Context, in InTx, fact Activity) error {
	p, err := b.publisherOf(in)
	if err != nil || b.activityDestination == nil {
		return err
	}
	destination, err := b.activityDestination.HoldActivityDestinationIn(ctx, p.client)
	if err != nil || destination == nil {
		return err
	}
	properties := activityProperties(fact)
	ev := &activityRecorded{
		WorkspaceID: *destination,
		Kind:        fact.Kind,
		OccurredAt:  fact.OccurredAt,
		Properties:  properties,
	}
	userID := fact.UserID
	if fact.actorID != "" {
		userID, err = strconv.ParseInt(fact.actorID, 10, 64)
		if err != nil {
			return fmt.Errorf("read activity User actor: %w", err)
		}
	}
	if userID != 0 && b.activityContact != nil {
		ev.ContactID, err = b.activityContact(ctx, p.client, Unaudited(p.client.Scoped(*destination)), userID)
		if err != nil {
			return err
		}
		if ev.ContactID != 0 {
			ev.SubjectID = strconv.FormatInt(userID, 10)
		}
	}
	return p.Publish(ctx, ev)
}

func activityProperties(fact Activity) map[string]any {
	properties := make(map[string]any)
	if fact.WorkspaceID != 0 {
		properties["sourceWorkspaceId"] = strconv.FormatInt(fact.WorkspaceID, 10)
	}
	objectID := strconv.FormatInt(fact.ObjectID, 10)
	switch fact.Kind {
	case ActivitySignupStarted, ActivityEmailConfirmed, ActivityWorkspaceCreated:
	case ActivitySendingDomainVerified:
		properties["sendingDomainId"] = objectID
	case ActivityAutomationCreated, ActivityAutomationPublished:
		properties["automationId"] = objectID
		if fact.Kind == ActivityAutomationPublished {
			properties["wasActive"] = fact.WasActive
		}
	case ActivityBroadcastCreated, ActivityBroadcastSendingStarted:
		properties["broadcastId"] = objectID
	}
	return properties
}

// activityRecorded is scoped to its destination, while its projection carries the allowlisted
// ids of its source. It is kept for Event reads, without outgoing jobs that would copy the
// projected data beyond the destination's Event Permissions.
type activityRecorded struct {
	WorkspaceID int64          `json:"workspaceId"`
	Kind        ActivityKind   `json:"kind"`
	OccurredAt  time.Time      `json:"occurredAt"`
	Properties  map[string]any `json:"properties"`
	SubjectID   string         `json:"subjectId,omitempty"`
	ContactID   int64          `json:"contactId,omitempty"`
}

func (*activityRecorded) EventName() string  { return nameActivityRecorded }
func (*activityRecorded) EventVersion() int  { return 1 }
func (e *activityRecorded) Workspace() int64 { return e.WorkspaceID }
func (e *activityRecorded) Project() Projection {
	return Projection{
		Subject:    e.SubjectID,
		ContactID:  e.ContactID,
		Action:     string(e.Kind),
		Properties: e.Properties,
		OccurredAt: e.OccurredAt,
	}
}

// IsInstanceActivity reports whether action belongs to the Instance activity projection.
func IsInstanceActivity(action string) bool { return strings.HasPrefix(action, activityActionPrefix) }

// EraseActivityIdentityIn clears identifying snapshots in every destination of the deleted Users,
// even if their Contacts were already erased. Their facts and source IDs remain readable.
func EraseActivityIdentityIn(ctx context.Context, tx *ent.Client, userIDs []int64) error {
	subjects := make([]string, len(userIDs))
	for i, id := range userIDs {
		subjects[i] = strconv.FormatInt(id, 10)
	}
	_, err := tx.Event.Update().
		Where(event.SubjectIDIn(subjects...), func(s *sql.Selector) {
			// raw sql: match the partial index predicate, including in generic query plans.
			s.Where(sql.P(func(b *sql.Builder) { b.WriteString(schema.InstanceActivityEventPredicate) }))
		}).
		ClearContactID().ClearSubjectID().ClearEmail().ClearPhone().ClearVisitorID().Save(ctx)
	return err
}
