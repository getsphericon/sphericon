package eventsourceintake

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// The actions of a page and a screen view. `page.view` is the one the tracker records for a page
// (packages/analytics trackPageView); `screen.view` is its twin for an app screen.
const (
	actionPageView   = "page.view"
	actionScreenView = "screen.view"
)

// The properties of a page's Event, as the tracker records them.
var pageProperties = []string{"url", "path", "title", "referrer"}

// page records `page.view` with the URL, path, title and referrer of the page, as the tracker does.
func (u *UseCase) page(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	props := map[string]any{}
	for _, key := range pageProperties {
		if v, ok := in.Message.Properties[key]; ok {
			props[key] = v
		}
	}
	return u.view(ctx, s, in, actionPageView, props)
}

// screen records `screen.view` with the name of the screen.
func (u *UseCase) screen(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	props := map[string]any{}
	name := in.Message.Name
	if name == "" {
		name, _ = in.Message.Properties["name"].(string)
	}
	if name != "" {
		props["name"] = name
	}
	return u.view(ctx, s, in, actionScreenView, props)
}

// ignore answers a call type the Event source takes and deliberately never records.
func ignore(reason string) call {
	return func(context.Context, *ent.Scoped, Input) (Result, error) {
		return Result{Outcome: Ignored, Reason: reason}, nil
	}
}

// view records a view of a Contact the userId names. A message of a userId the Workspace does not
// know, or with an anonymousId alone, is ignored until the tickets that create the Contact and the
// Visitor land.
func (u *UseCase) view(ctx context.Context, s *ent.Scoped, in Input, action string, props map[string]any) (Result, error) {
	m := in.Message
	if m.UserID == "" {
		return Result{Outcome: Ignored, Reason: "the message has an anonymousId only"}, nil
	}
	known, err := u.contacts.Resolve(ctx, s, contacts.AliasKeys{SubjectID: &m.UserID})
	if err != nil {
		return Result{}, err
	}
	if known == nil {
		return Result{Outcome: Ignored, Reason: "the Workspace has no Contact with this userId"}, nil
	}
	err = u.recording.Record(ctx, s, []eventrecording.Input{{
		SubjectID:     m.UserID,
		Action:        action,
		OccurredAt:    m.At(),
		Properties:    props,
		ClientEventID: m.MessageID,
		Door:          &eventrecording.Door{Namespace: events.EventSourceNamespace(in.SourceID), LateAsBackfill: true},
	}})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Stored}, nil
}
