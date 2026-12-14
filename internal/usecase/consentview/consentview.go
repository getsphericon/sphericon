// Package consentview is the use case that reads a Contact's consent as the Contact's page and the
// API answer it (ADR 0141, ADR 0213): the Contacts' consent read (contactconsent) with the
// Automations and Broadcasts it names, which sit above the contacts' context, so a reader names each
// without reading it on its own.
package consentview

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// UseCase reads a Contact's consent with the names of what it names.
type UseCase struct {
	consent     *contactconsent.Module
	automations *automations.Module
	broadcasts  *broadcasts.Module
}

// New builds the consent view over the consent read and the Automations and Broadcasts it names.
func New(consent *contactconsent.Module, automationsModule *automations.Module, broadcastsModule *broadcasts.Module) *UseCase {
	return &UseCase{consent: consent, automations: automationsModule, broadcasts: broadcastsModule}
}

// View is a Contact's consent with every Automation a Sending source or a message of it names and
// every Broadcast a message names, archived or not, each by id with its name (a Broadcast with its
// Channel), in the order of their ids.
type View struct {
	Consent     contactconsent.Consent
	Automations []*ent.Automation
	Broadcasts  []*ent.Broadcast
}

// Read reads the consent of a Contact of the Workspace (contactconsent.Module.Read) and the
// Automations and Broadcasts it names; contactconsent.ErrContactNotFound for a Contact the
// Workspace does not have. An id whose Automation or Broadcast is gone names nothing.
func (u *UseCase) Read(ctx context.Context, s *ent.Scoped, contactID int64) (View, error) {
	consent, err := u.consent.Read(ctx, s, contactID)
	if err != nil {
		return View{}, err
	}
	automationIDs, broadcastIDs := namedBy(consent)
	foundAutomations, err := u.automations.ByIDs(ctx, s, automationIDs)
	if err != nil {
		return View{}, err
	}
	foundBroadcasts, err := u.broadcasts.ByIDs(ctx, s, broadcastIDs)
	if err != nil {
		return View{}, err
	}
	return View{
		Consent:     consent,
		Automations: byID(foundAutomations, func(a *ent.Automation) int64 { return a.ID }),
		Broadcasts:  byID(foundBroadcasts, func(b *ent.Broadcast) int64 { return b.ID }),
	}, nil
}

// namedBy is the ids of the Automations and the Broadcasts the consent's opt-outs and Consent
// history name, once each.
func namedBy(consent contactconsent.Consent) (automationIDs, broadcastIDs []int64) {
	automationSet, broadcastSet := map[int64]bool{}, map[int64]bool{}
	source := func(src *sendingsource.Source) {
		if src == nil {
			return
		}
		if id, ok := src.AutomationID(); ok {
			automationSet[id] = true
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
			for _, e := range h.Entries {
				source(e.SendingSource)
				message(e.Message)
			}
		}
	}
	return slices.Sorted(maps.Keys(automationSet)), slices.Sorted(maps.Keys(broadcastSet))
}

// byID is the values of found in the order of their ids.
func byID[T any](found map[int64]T, id func(T) int64) []T {
	return slices.SortedFunc(maps.Values(found), func(a, b T) int { return cmp.Compare(id(a), id(b)) })
}
