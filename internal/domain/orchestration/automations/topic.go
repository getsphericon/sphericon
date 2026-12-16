package automations

import (
	"context"
	"errors"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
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
	ErrOfArchivedTopic = validation.Conflict("automations: the automation's topic is archived", i18n.ErrorsAutomationOfArchivedTopic)
)

// checkAssignable refuses a Topic an Automation cannot be given: one the Workspace does not have
// (ErrUnknownTopic) or an archived one (ErrTopicArchived).
func (m *Module) checkAssignable(ctx context.Context, s *ent.Scoped, topicID int64) error {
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
// the Workspace's lock. It locks the Automation's row first, so a send that landed before is seen
// by the check of what the Automation has sent, and holds it to the end. Giving an Automation a
// Topic it has none of is always allowed; changing or removing one is refused once it has sent
// (ErrTopicFixed). A Topic equal to the stored one writes nothing.
func (m *Module) writeTopic(ctx context.Context, l *ent.WorkspaceLocked, id int64, change patch.Field[int64]) error {
	if !change.Changes() {
		return nil
	}
	ts := l.Scope()
	row, err := ts.Automation().QueryWithArchived().Where(automation.ID(id)).
		ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).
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
func (m *Module) hasSentMarketing(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	return s.OutboundMessage().Query().
		Where(
			outboundmessage.AutomationID(id),
			outboundmessage.KindEQ(outboundmessage.KindAutomation),
			outboundmessage.DeliveryStateIn(handedover.With(outboundmessage.DeliveryStatePending)...),
		).
		Exist(ctx)
}

// refuseOfArchivedTopic is ErrOfArchivedTopic for an Automation whose Topic is archived, read under
// the Workspace's lock: the check of a Publish, which makes the Automation active.
func (m *Module) refuseOfArchivedTopic(ctx context.Context, s *ent.Scoped, id int64) error {
	row, err := s.Automation().QueryWithArchived().Where(automation.ID(id)).Select(automation.FieldTopicID).Only(ctx)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	if row.TopicID == nil {
		return nil
	}
	t, err := m.topics.Get(ctx, s, *row.TopicID)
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
func (m *Module) InTopics(ctx context.Context, s *ent.Scoped, topicIDs []int64) (map[int64][]*ent.Automation, error) {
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

// TopicOptOutSubscriber ends the Contact's active Enrollments in the Automations of a Topic the
// Contact left, whatever route recorded the opt-out (ADR 0276): the publication of an opt-out's Event
// is the one place every route passes, the link, the one click, the API, a Contact's page, a Rule's
// or a Step's Action, a CSV import and the carry to a changed address (email.unsubscribed and
// contact.opt_outs_carried), and the reaction runs in that transaction, after the opt-out wrote and
// locked its Contact, so the Contact is locked before any Enrollment. An Enrollment that begins later
// is not ended (ADR 0127). Telegram and SMS opt-outs name no Topic. Registered on the bus at
// composition time, with the bus it reacts over.
func TopicOptOutSubscriber(bus *events.Bus, now func() time.Time) events.Subscriber {
	m := &Module{bus: bus, now: now}
	return events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			return len(leftTopics(ev)) > 0
		},
		Handle: func(ctx context.Context, s *ent.Scoped, _ events.Publisher, _ events.Envelope, ev events.DomainEvent) error {
			for _, left := range leftTopics(ev) {
				if _, err := m.ExitTopic(ctx, s, left.topicID, left.contactID); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

type leftTopic struct{ topicID, contactID int64 }

// leftTopics are the Topics the Event says a Contact left, none for an Event that is not one.
func leftTopics(ev events.DomainEvent) []leftTopic {
	switch e := ev.(type) {
	case *contactevents.EmailUnsubscribed:
		if e.TopicID != 0 && e.ContactID != 0 {
			return []leftTopic{{topicID: e.TopicID, contactID: e.ContactID}}
		}
	case *contactevents.OptOutsCarried:
		var out []leftTopic
		for _, src := range e.Sources {
			if src.TopicID != 0 && e.ContactID != 0 {
				out = append(out, leftTopic{topicID: src.TopicID, contactID: e.ContactID})
			}
		}
		return out
	}
	return nil
}
