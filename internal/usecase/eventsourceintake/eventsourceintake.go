// Package eventsourceintake is the use case that turns a message a customer data platform forwards
// through an Event source into what the external API already performs (ADR 0236): a `track` is an
// Event recorded on the Contact its `userId` names, an `identify` creates or fills a Contact, a
// `page` and a `screen` are views. It composes the Contacts, the Visitors and the Event recording,
// which belong to no one of them, and it is the one place a call type of the Segment spec is
// dispatched: a call type that has no entry in `calls` is answered as ignored.
package eventsourceintake

import (
	"context"
	"log/slog"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
)

// Outcome is what became of a message that was not refused.
type Outcome string

const (
	// Stored means the message changed the Workspace (a repeat of one is stored too: the intake
	// observation tells a duplicate).
	Stored Outcome = "stored"
	// Ignored means the message was taken and deliberately left unrecorded; Result.Reason says why.
	Ignored Outcome = "ignored"
)

// Input is one message, and the Event source it came through.
type Input struct {
	// Platform is the platform of the Event source, the label its messages are counted under
	// (ADR 0260).
	Platform eventsources.Platform
	// SourceID is the id of the Event source, the namespace of the message's client event id.
	SourceID int64
	// ServerOnly is the Event source's declaration that it receives only from server-side sources:
	// its Identify is then proven, not a claim (ADR 0236).
	ServerOnly bool
	Message    segmentspec.Message
}

// Result is the outcome of a message and its reason: why an ignored one was, or what a stored one
// warns of (an Identify that replaced a confirmed phone, ADR 0274).
type Result struct {
	Outcome Outcome
	Reason  string
}

// UseCase receives the messages of the Event sources.
type UseCase struct {
	contacts  *contacts.Module
	recording *eventrecording.Module
	visitors  *visitors.Module
	sources   *eventsources.Module
	bus       *events.Bus
	calls     map[string]call
}

type call func(ctx context.Context, s *ent.Scoped, in Input) (Result, error)

// New builds the use case over the Contacts, the Event recording and the Visitors, in the
// transaction the bus opens; sources keeps when each Event source last delivered.
func New(bus *events.Bus, people *contacts.Module, recording *eventrecording.Module, visits *visitors.Module, sources *eventsources.Module) *UseCase {
	u := &UseCase{bus: bus, contacts: people, recording: recording, visitors: visits, sources: sources}
	u.calls = map[string]call{
		segmentspec.TypeTrack:    u.track,
		segmentspec.TypeIdentify: u.identify,
		segmentspec.TypePage:     u.page,
		segmentspec.TypeScreen:   u.screen,
		segmentspec.TypeGroup:    ignore("a group call is not recorded"),
		segmentspec.TypeAlias:    ignore("an alias call is not recorded"),
	}
	return u
}

// Receive handles the message in.Message as its call type says. A refusal is a message that can never
// be valid (a reserved action, an invalid order Event); a call type without a handler is ignored.
//
// Every message is counted as it is read, and as stored or refused where that happens (ADR 0260), under
// the platform of the Event source; an ignored one is received and neither.
//
// A stored message is a delivery of the Event source, recorded after the message's own transaction so
// that the messages of one source do not wait for each other. A failure to record it is logged and
// never fails the message, which is stored already: the next delivery records itself.
func (u *UseCase) Receive(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	var res Result
	err := eventintake.Intake(ctx, intakemetrics.SourceEntry(intakemetrics.Platform(in.Platform)), 1, func(ctx context.Context) error {
		handle, ok := u.calls[in.Message.Type]
		if !ok {
			res = Result{Outcome: Ignored, Reason: "the call type " + in.Message.Type + " is not recorded"}
			return nil
		}
		var err error
		res, err = handle(ctx, s, in)
		return err
	})
	if err != nil {
		return Result{}, err
	}
	switch res.Outcome {
	case Stored:
		if err := u.sources.RecordDelivery(ctx, s, in.SourceID); err != nil {
			slog.WarnContext(ctx, "could not record the delivery of an Event source", "event_source_id", in.SourceID, "error", err)
		}
	case Ignored:
		// Nothing was taken, so nothing was delivered.
	}
	return res, nil
}

// CountUnreadable counts a request of an Event source whose body could not be read as a message:
// received, and refused as invalid. The request has no message to Receive.
func (*UseCase) CountUnreadable(ctx context.Context, platform eventsources.Platform) {
	eventintake.Unread(ctx, intakemetrics.SourceEntry(intakemetrics.Platform(platform)), 1)
}

// track records the Event on the Contact the userId names, which a userId the Workspace does not
// know creates (ensureContact). A message with an anonymousId alone is the Event of the Event
// source's Visitor.
func (u *UseCase) track(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	m := in.Message
	if m.Event == "" {
		return Result{}, eventintake.Reject("a track needs the name of its event")
	}
	if err := eventintake.CheckAction(m.Event); err != nil {
		return Result{}, err
	}
	return u.record(ctx, s, in, m.Event, m.Properties)
}

// record records the Event action of the message on the Contact its userId names, which a userId the
// Workspace does not know creates (ensureContact). A message with an anonymousId alone is the Event
// of the Event source's Visitor, made on first sight and anonymous until an identify binds it (ADR 0236).
func (u *UseCase) record(ctx context.Context, s *ent.Scoped, in Input, action string, props map[string]any) (Result, error) {
	m := in.Message
	if m.UserID == "" {
		return u.recordAnonymous(ctx, s, in, action, props)
	}
	if err := u.ensureContact(ctx, s, m); err != nil {
		return Result{}, err
	}
	err := u.recording.Record(ctx, s, []eventrecording.Input{{
		SubjectID:     m.UserID,
		Email:         lo.EmptyableToPtr(m.Email),
		Phone:         lo.EmptyableToPtr(m.Phone),
		Action:        action,
		OccurredAt:    m.At(),
		Properties:    props,
		ClientEventID: m.MessageID,
		Door:          eventrecording.EventSourceDoor(in.SourceID),
	}})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Stored}, nil
}

// recordAnonymous records the Event of a message with an anonymousId alone on the Event source's
// Visitor of that id.
func (u *UseCase) recordAnonymous(ctx context.Context, s *ent.Scoped, in Input, action string, props map[string]any) (Result, error) {
	m := in.Message
	err := u.recording.RecordAnonymous(ctx, s, eventrecording.AnonymousInput{
		EventSourceID: in.SourceID,
		VisitorID:     m.AnonymousID,
		Action:        action,
		OccurredAt:    m.At(),
		Properties:    props,
		ClientEventID: m.MessageID,
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Stored}, nil
}
