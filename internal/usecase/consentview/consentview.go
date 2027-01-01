// Package consentview is the use case that reads a Contact's consent as the Contact's page and the
// API answer it (ADR 0141, ADR 0213): the Contacts' consent read (contactconsent) with the
// Automations, Broadcasts and Topics it names, which sit above the contacts' context or beside it, so
// a reader names each without reading it on its own.
package consentview

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// UseCase reads a Contact's consent with the names of what it names.
type UseCase struct {
	consent     *contactconsent.Module
	automations *automations.Module
	broadcasts  *broadcasts.Module
	topics      *topics.Module
}

// New builds the consent view over the consent read and the Automations, Broadcasts and Topics it names.
func New(consent *contactconsent.Module, automationsModule *automations.Module, broadcastsModule *broadcasts.Module, topicsModule *topics.Module) *UseCase {
	return &UseCase{consent: consent, automations: automationsModule, broadcasts: broadcastsModule, topics: topicsModule}
}

// View is a Contact's consent with every Automation a Sending source or a message of it names,
// every Topic a Sending source names and every Broadcast a message names, archived or not, each by
// id with its name (a Broadcast with its Channel), in the order of their ids.
type View struct {
	Consent     contactconsent.Consent
	Automations []*ent.Automation
	Broadcasts  []*ent.Broadcast
	Topics      []*ent.Topic
	// EmailVerifiedThrough is the Connection the Contact's verified address rests on, deleted or not (ADR
	// 0428), nil when it rests on none.
	EmailVerifiedThrough *ent.Connection
}

// Read reads the consent of a Contact of the Workspace (contactconsent.Module.Read) and the
// Automations, Broadcasts and Topics it names; contactconsent.ErrContactNotFound for a Contact the
// Workspace does not have. An id whose Automation, Broadcast or Topic is gone names nothing.
func (u *UseCase) Read(ctx context.Context, s *scoped.Scoped, contactID int64) (View, error) {
	consent, err := u.consent.Read(ctx, s, contactID)
	if err != nil {
		return View{}, err
	}
	automationIDs, broadcastIDs, topicIDs := namedBy(consent)
	foundAutomations, err := u.automations.ByIDs(ctx, s, automationIDs)
	if err != nil {
		return View{}, err
	}
	foundBroadcasts, err := u.broadcasts.ByIDs(ctx, s, broadcastIDs)
	if err != nil {
		return View{}, err
	}
	foundTopics, err := u.topics.ByIDs(ctx, s, topicIDs)
	if err != nil {
		return View{}, err
	}
	through, err := verifiedThrough(ctx, s, contactID)
	if err != nil {
		return View{}, err
	}
	return View{
		EmailVerifiedThrough: through,

		Consent:     consent,
		Automations: byID(foundAutomations, func(a *ent.Automation) int64 { return a.ID }),
		Broadcasts:  byID(foundBroadcasts, func(b *ent.Broadcast) int64 { return b.ID }),
		Topics:      byID(foundTopics, func(t *ent.Topic) int64 { return t.ID }),
	}, nil
}

// verifiedThrough is the Connection the Contact's verified address rests on, nil when it rests on none.
func verifiedThrough(ctx context.Context, s *scoped.Scoped, contactID int64) (*ent.Connection, error) {
	// The release before this one writes another way and leaves the id (ADR 0368).
	c, err := s.Contact().Query().Where(
		contact.ID(contactID), contact.EmailVerifiedViaEQ(emailverifiedvia.Connection), contact.EmailVerifiedConnectionIDNotNil(),
	).Select(contact.FieldEmailVerifiedConnectionID).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.Connection().QueryWithDiscarded().Where(connection.ID(*c.EmailVerifiedConnectionID)).
		Select(connection.FieldID, connection.FieldName).Only(ctx)
}

// namedBy is the ids of the Automations, the Broadcasts and the Topics the consent's opt-outs and
// Consent history name, once each.
func namedBy(consent contactconsent.Consent) (automationIDs, broadcastIDs, topicIDs []int64) {
	automationSet, broadcastSet, topicSet := map[int64]bool{}, map[int64]bool{}, map[int64]bool{}
	source := func(src *sendingsource.Source) {
		if src == nil {
			return
		}
		if id, ok := src.AutomationID(); ok {
			automationSet[id] = true
		}
		if id, ok := src.TopicID(); ok {
			topicSet[id] = true
		}
	}
	message := func(m *contactconsent.Message) {
		if m == nil {
			return
		}
		if m.AutomationID != nil {
			automationSet[*m.AutomationID] = true
		}
		if m.BroadcastID != nil {
			broadcastSet[*m.BroadcastID] = true
		}
	}
	for i := range consent.Channels {
		ch := &consent.Channels[i]
		for _, o := range ch.OptOuts {
			source(&o.Source)
			message(o.Message)
		}
		for _, h := range ch.History {
			for i := range h.Entries {
				e := &h.Entries[i]
				source(e.SendingSource)
				message(e.Message)
			}
		}
	}
	return slices.Sorted(maps.Keys(automationSet)), slices.Sorted(maps.Keys(broadcastSet)), slices.Sorted(maps.Keys(topicSet))
}

// byID is the values of found in the order of their ids.
func byID[T any](found map[int64]T, id func(T) int64) []T {
	return slices.SortedFunc(maps.Values(found), func(a, b T) int { return cmp.Compare(id(a), id(b)) })
}
