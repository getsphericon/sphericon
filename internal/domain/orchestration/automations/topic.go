package automations

import (
	"context"
	"errors"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// The Topic of an Automation (ADR 0276): an optional reference of the Automation's own row, outside
// its versions, so setting it needs no Publish and acts at once. It is fixed once a marketing
// message of the Automation was sent.

var (
	// ErrTopicFixed: the Automation has sent a marketing message, so its Topic is neither changed nor
	// removed: moving it would bring its mail back to a person who left the first Topic, and only the
	// person lifts a refusal (ADR 0121). A Topic can still be added to an Automation that has none.
	ErrTopicFixed = validation.Conflict("automations: the topic is fixed once the automation has sent", i18n.ErrorsAutomationTopicFixed).Coded(validation.CodeTopicFixed)
	// ErrUnknownTopic: the Topic the request names is none of the Workspace's.
	ErrUnknownTopic = validation.RefuseField(fieldname.TopicID, "automations: unknown topic", i18n.ErrorsAutomationTopicUnknown)
	// ErrTopicArchived: the Topic the request names is archived, which takes no new sender (ADR 0276).
	ErrTopicArchived = validation.RefuseField(fieldname.TopicID, "automations: the topic is archived", i18n.ErrorsAutomationTopicArchived)
	// ErrOfArchivedTopic: the Automation's Topic is archived, so it is neither published nor made
	// active again until the Topic is restored or the Automation has another.
	ErrOfArchivedTopic = validation.Conflict("automations: the automation's topic is archived", i18n.ErrorsAutomationOfArchivedTopic).Coded(validation.CodeTopicArchived)
)

// checkAssignable refuses a Topic an Automation cannot be given: one the Workspace does not have
// (ErrUnknownTopic) or an archived one (ErrTopicArchived).
func (m *Module) checkAssignable(ctx context.Context, s *scoped.Scoped, topicID int64) error {
	t, err := m.topics.Get(ctx, s, topicID)
	if errors.Is(err, topics.ErrNotFound) {
		return ErrUnknownTopic
	}
	if err != nil {
		return err
	}
	if t.ArchivedAt != nil {
		return ErrTopicArchived
	}
	return nil
}

// writeTopic is the edit's write of the Automation's Topic, in the transaction of the edit under
// the Workspace's lock. It locks the Automation's row FOR UPDATE first and holds it to the end: that
// strength conflicts with the key-share lock a send's claim takes on the row (outboundmessages'
// holdSender), which FOR NO KEY UPDATE does not, so the claim of a send in flight is waited for and
// seen by the check of what the Automation has sent, and a claim that begins after waits for this
// write and reads the new Topic, refusing itself when it is not the one it was checked under. The
// lock joins no lock order with the Enrollments: it is taken after the Workspace's, as every edit
// does, and nothing that waits for it waits for the Workspace's lock or an Enrollment's row.
// Giving an Automation a Topic it has none of is always allowed; changing or removing one is
// refused once it has sent (ErrTopicFixed). A Topic equal to the stored one writes nothing.
func (m *Module) writeTopic(ctx context.Context, l *scoped.WorkspaceLocked, id int64, change patch.Field[int64]) error {
	if !change.Changes() {
		return nil
	}
	ts := l.Scope()
	row, err := ts.Automation().QueryWithArchived().Where(automation.ID(id)).
		ForUpdate().
		Only(ctx)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	next := change.Ptr()
	if lo.FromPtr(row.TopicID) == lo.FromPtr(next) {
		return nil
	}
	if row.TopicID != nil {
		sent, err := m.hasSentMarketing(ctx, ts, id)
		if err != nil {
			return err
		}
		if sent {
			return ErrTopicFixed
		}
	}
	update := ts.Automation().UpdateOneID(id)
	if next == nil {
		update.ClearTopicID()
	} else {
		if err := m.checkAssignable(ctx, ts, *next); err != nil {
			return err
		}
		update.SetTopicID(*next)
	}
	return update.Exec(ctx)
}

// hasSentMarketing reports whether the Automation has sent a marketing message: an Outbound message
// of one of its Steps that was claimed or handed to a provider. A Skipped or a failed one did not go
// out, and a Test send leaves no Outbound message (GLOSSARY "Test send").
func (m *Module) hasSentMarketing(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	return s.OutboundMessage().Query().
		Where(
			outboundmessage.AutomationID(id),
			outboundmessage.KindEQ(messagekind.Automation),
			outboundmessage.DeliveryStateIn(handedover.With(deliverystate.Pending)...),
		).
		Exist(ctx)
}

// refuseOfArchivedTopic is ErrOfArchivedTopic for the Automation a, read under the Workspace's lock,
// whose Topic is archived: the check of a Publish, which makes the Automation active.
func (m *Module) refuseOfArchivedTopic(ctx context.Context, s *scoped.Scoped, a *ent.Automation) error {
	if a.TopicID == nil {
		return nil
	}
	t, err := m.topics.Get(ctx, s, *a.TopicID)
	if err != nil {
		return err
	}
	if t.ArchivedAt != nil {
		return ErrOfArchivedTopic
	}
	return nil
}

// InTopics returns the kept Automations of each of the Topics, keyed by the Topic's id, in id order:
// what a Topic's page lists. A Topic with none is not a key. Only the id, name, activity state and
// Topic are read.
func (m *Module) InTopics(ctx context.Context, s *scoped.Scoped, topicIDs []int64) (map[int64][]*ent.Automation, error) {
	if len(topicIDs) == 0 {
		return map[int64][]*ent.Automation{}, nil
	}
	rows, err := s.Automation().Query().
		Where(automation.TopicIDIn(topicIDs...)).
		Select(automation.FieldID, automation.FieldName, automation.FieldActivityState, automation.FieldTopicID).
		Order(ent.Asc(automation.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.GroupBy(rows, func(a *ent.Automation) int64 { return *a.TopicID }), nil
}
