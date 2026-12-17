// Package eventsourceintake applies normalized Event source messages using the
// Contacts, Visitors and Event recording modules.
package eventsourceintake

import (
	"context"
	"log/slog"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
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
	Message    Message
}

// Kind is the operation an Event source adapter found.
type Kind uint8

const (
	Track Kind = iota + 1
	Identify
	Ignore
	Refusal
)

// Message contains the normalized input. Identity and trust are applied during intake.
type Message struct {
	Kind                Kind
	MessageID           string
	UserID, AnonymousID string
	Email, Phone        string
	Action              string
	Properties, Traits  map[string]any
	OccurredAt          time.Time
	Reason              string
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
}

// New builds the use case over the Contacts, the Event recording and the Visitors, in the
// transaction the bus opens; sources keeps when each Event source last delivered.
func New(bus *events.Bus, people *contacts.Module, recording *eventrecording.Module, visits *visitors.Module, sources *eventsources.Module) *UseCase {
	return &UseCase{bus: bus, contacts: people, recording: recording, visitors: visits, sources: sources}
}

// receive applies the normalized operation and validates it against app rules.
// Every message is counted as it is read, and as stored or refused where that happens (ADR 0260), under
// the platform of the Event source; an ignored one is received and neither.
//
// A stored message is a delivery of the Event source, recorded after the message's own transaction so
// that the messages of one source do not wait for each other. A failure to record it is logged and
// never fails the message, which is stored already: the next delivery records itself.
func (u *UseCase) receive(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	var res Result
	err := eventintake.Intake(ctx, intakemetrics.SourceEntry(intakemetrics.Platform(in.Platform)), 1, func(ctx context.Context) error {
		if in.Message.Kind == Ignore {
			res = Result{Outcome: Ignored, Reason: in.Message.Reason}
			return nil
		}
		if in.Message.Kind == Refusal {
			return eventintake.Reject(in.Message.Reason)
		}
		if err := eventintake.CheckSourceMessageID(in.Message.MessageID); err != nil {
			return err
		}
		var err error
		switch in.Message.Kind {
		case Track:
			res, err = u.track(ctx, s, in)
		case Identify:
			res, err = u.identify(ctx, s, in)
		default:
			return eventintake.Reject("the message has no operation")
		}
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
// received, and refused as invalid. The request has no message to receive.
func (*UseCase) CountUnreadable(ctx context.Context, platform eventsources.Platform) {
	eventintake.Unread(ctx, intakemetrics.SourceEntry(intakemetrics.Platform(platform)), 1)
}

// track records the Event on the Contact the userId names or on the Event source's
// Visitor when the message supplies an anonymousId alone.
func (u *UseCase) track(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	m := in.Message
	if m.Action == "" {
		return Result{}, eventintake.Reject("a track needs the name of its event")
	}
	if err := eventintake.CheckAction(m.Action); err != nil {
		return Result{}, err
	}
	if m.UserID == "" {
		return u.recordAnonymous(ctx, s, in)
	}
	err := u.recording.RecordFromSource(ctx, s, in.SourceID, eventrecording.Input{
		SubjectID:     m.UserID,
		Email:         lo.EmptyableToPtr(m.Email),
		Phone:         lo.EmptyableToPtr(m.Phone),
		Action:        m.Action,
		OccurredAt:    m.OccurredAt,
		Properties:    m.Properties,
		ClientEventID: m.MessageID,
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Stored}, nil
}

// recordAnonymous records the Event of a message with an anonymousId alone on the Event source's
// Visitor of that id.
func (u *UseCase) recordAnonymous(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	m := in.Message
	err := u.recording.RecordAnonymous(ctx, s, eventrecording.AnonymousInput{
		EventSourceID: in.SourceID,
		VisitorID:     m.AnonymousID,
		Action:        m.Action,
		OccurredAt:    m.OccurredAt,
		Properties:    m.Properties,
		ClientEventID: m.MessageID,
	})
	if err != nil {
		return Result{}, err
	}
	return Result{Outcome: Stored}, nil
}
