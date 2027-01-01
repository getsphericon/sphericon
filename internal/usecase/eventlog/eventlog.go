// Package eventlog lists the Event log as the app shows it (GLOSSARY): a page of the Workspace's
// Events, each with what its row names resolved by the owner of that record, the subject of the
// email it is about, the Tag or the Custom field it changed and the Automation or the Broadcast it
// is about. The owners sit in several contexts (contacts, sending, orchestration), so the
// composition is a use case (ADR 0102), and every kind is read once per page, never per Event.
package eventlog

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Reference is a record an Event names, as the Workspace has it now: its id, nil once the record
// is gone, and its name.
type Reference struct {
	ID   *int64
	Name string
}

// BroadcastReference is the Broadcast an Event names while the Workspace has it, with the Channel
// it sends on.
type BroadcastReference struct {
	ID      int64
	Name    string
	Channel channels.Channel
}

// Entry is an Event of the log with what its row names. EmailSubject is the subject its email's
// Outbound message kept, nil for an Event about no email or a message that kept none. Tag and
// CustomField are the Tag or the Custom field a change recorded, by the name or the key the Event
// kept when the record is gone; Automation, Broadcast and Topic are those the Event is about while
// the Workspace has them. Each is nil on an Event that names none.
type Entry struct {
	Event        *ent.Event
	EmailSubject *string
	Tag          *Reference
	CustomField  *Reference
	Automation   *Reference
	Broadcast    *BroadcastReference
	Topic        *Reference
}

// UseCase lists the Event log. Every call receives the Workspace-scoped client (ADR 0017) built
// by the entry point.
type UseCase struct {
	messages    *outboundmessages.Messages
	tags        *tags.Module
	contacts    *contacts.Module
	automations *automations.Module
	broadcasts  *broadcasts.Module
	topics      *topics.Module
}

// Modules are the owners of what an Event names, which the Event log reads.
type Modules struct {
	Tags        *tags.Module
	Contacts    *contacts.Module
	Automations *automations.Module
	Broadcasts  *broadcasts.Module
	Topics      *topics.Module
}

// New builds the Event log use case over the owners of what an Event names.
func New(m Modules) *UseCase {
	return &UseCase{messages: outboundmessages.NewMessages(), tags: m.Tags, contacts: m.Contacts, automations: m.Automations, broadcasts: m.Broadcasts, topics: m.Topics}
}

// List returns one page of the Workspace's Events matching f, in the order of eventlogpage.ListLog, each
// with what its row names.
func (u *UseCase) List(ctx context.Context, s *scoped.Scoped, f eventlogpage.LogFilter, p pagination.Params) (pagination.Page[Entry], error) {
	page, err := eventlogpage.ListLog(ctx, s, f, p)
	if err != nil {
		return pagination.Page[Entry]{}, err
	}
	named, err := u.named(ctx, s, page.Items)
	if err != nil {
		return pagination.Page[Entry]{}, err
	}
	return page.Map(named.entry), nil
}

// names is what the Events of a page name, as their owners have it.
type names struct {
	subjects    map[int64]string
	tags        map[string]*ent.Tag
	fields      map[string]*ent.CustomField
	automations map[int64]*ent.Automation
	broadcasts  map[int64]*ent.Broadcast
	topics      map[int64]*ent.Topic
}

// named reads what the Events name, one read per owner.
func (u *UseCase) named(ctx context.Context, s *scoped.Scoped, evs []*ent.Event) (names, error) {
	var (
		tagNames, fieldKeys         []string
		automationIDs, broadcastIDs []int64
		topicIDs                    []int64
	)
	for _, e := range evs {
		if name, ok := events.TagNameOf(e); ok {
			tagNames = append(tagNames, name)
		}
		if key, ok := events.FieldKeyOf(e); ok {
			fieldKeys = append(fieldKeys, key)
		}
		if e.AutomationID != nil {
			automationIDs = append(automationIDs, *e.AutomationID)
		}
		if e.BroadcastID != nil {
			broadcastIDs = append(broadcastIDs, *e.BroadcastID)
		}
		if id, ok := events.TopicOf(e); ok {
			topicIDs = append(topicIDs, id)
		}
	}
	var (
		n   names
		err error
	)
	if n.subjects, err = u.messages.SubjectsOf(ctx, s, evs); err != nil {
		return names{}, err
	}
	if n.tags, err = u.tags.ByNames(ctx, s, tagNames); err != nil {
		return names{}, err
	}
	if n.fields, err = u.contacts.CustomFieldsByKey(ctx, s, fieldKeys); err != nil {
		return names{}, err
	}
	if n.automations, err = u.automations.ByIDs(ctx, s, automationIDs); err != nil {
		return names{}, err
	}
	if n.broadcasts, err = u.broadcasts.ByIDs(ctx, s, broadcastIDs); err != nil {
		return names{}, err
	}
	if n.topics, err = u.topics.ByIDs(ctx, s, topicIDs); err != nil {
		return names{}, err
	}
	return n, nil
}

// entry is the Event with what it names.
func (n names) entry(e *ent.Event) Entry {
	entry := Entry{Event: e}
	if id, ok := events.OutboundMessageID(e); ok {
		if subject, kept := n.subjects[id]; kept {
			entry.EmailSubject = &subject
		}
	}
	if name, ok := events.TagNameOf(e); ok {
		entry.Tag = &Reference{Name: name}
		if t, found := n.tags[name]; found {
			entry.Tag = &Reference{ID: &t.ID, Name: t.Name}
		}
	}
	if key, ok := events.FieldKeyOf(e); ok {
		entry.CustomField = &Reference{Name: key}
		if f, found := n.fields[key]; found {
			entry.CustomField = &Reference{ID: &f.ID, Name: f.Name}
		}
	}
	if e.AutomationID != nil {
		if a, found := n.automations[*e.AutomationID]; found {
			entry.Automation = &Reference{ID: &a.ID, Name: a.Name}
		}
	}
	if e.BroadcastID != nil {
		if b, found := n.broadcasts[*e.BroadcastID]; found {
			entry.Broadcast = &BroadcastReference{ID: b.ID, Name: b.Name, Channel: b.Channel}
		}
	}
	if id, ok := events.TopicOf(e); ok {
		if t, found := n.topics[id]; found {
			entry.Topic = &Reference{ID: &t.ID, Name: t.Name}
		}
	}
	return entry
}
