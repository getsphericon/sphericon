// Package intakemetrics counts the intake where each fact happens (ADR 0260): the Events and
// Identify calls read off a call, stored and refused, and the writes of Contacts. The counters are
// OpenTelemetry's, on the global meter provider (a no-op when telemetry is disabled):
//
//	ingest.events.received  {event}    channel, platform
//	ingest.events.written   {event}    channel, platform
//	ingest.refusals         {event}    channel, platform, reason
//	contacts.writes         {contact}  op, origin
//
// No label names a Workspace, an Event source or a Contact (ADR 0018): the labels are the closed
// enums declared here, so the series stay bounded however many customers an Instance has. The door
// an Event came through (channel and platform) travels in the context (WithDoor), set by the
// module that owns the door, so the code that stores an Event counts it without knowing the door.
// A repeat of a client event id is a no-op and counts neither as written nor as refused, nor
// does a call an Event source's door deliberately leaves unrecorded, so received can exceed
// written and refused together.
package intakemetrics

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

const otelScope = "github.com/getsphericon/sphericon/internal/infra/intakemetrics"

// Channel is the door an Event or Identify comes in at.
type Channel string

const (
	// ChannelSource is an Event source (ADR 0236).
	ChannelSource Channel = "source"
	// ChannelAPI is the external API.
	ChannelAPI Channel = "api"
	// ChannelTracker is the first-party tracker.
	ChannelTracker Channel = "tracker"
)

// Channels is every channel.
var Channels = closedset.Order[Channel]{ChannelSource: 0, ChannelAPI: 1, ChannelTracker: 2}

// Platform is the platform of the Event source an Event came through, or PlatformNone on the other
// channels. The others are the Event source platforms (ent's eventsource.Platform), which a test
// holds to this list.
type Platform string

const (
	PlatformNone        Platform = "none"
	PlatformSegment     Platform = "segment"
	PlatformRudderstack Platform = "rudderstack"
)

// Platforms is every platform label.
var Platforms = closedset.Order[Platform]{PlatformNone: 0, PlatformSegment: 1, PlatformRudderstack: 2}

// Reason is why an Event or Identify was refused.
type Reason string

const (
	// ReasonReservedAction: the Event claims an action reserved for the system.
	ReasonReservedAction Reason = "reserved_action"
	// ReasonRejected: the platform refuses the Event itself (no action, a time outside the live
	// window, a backfill without a time, an order Event that conflicts).
	ReasonRejected Reason = "rejected"
	// ReasonInvalid: the call or its fields are outside the contract's bounds or shape.
	ReasonInvalid Reason = "invalid"
	// ReasonFailed: the Instance failed to store it, which is no fault of the call.
	ReasonFailed Reason = "failed"
)

// Reasons is every refusal reason.
var Reasons = closedset.Order[Reason]{ReasonReservedAction: 0, ReasonRejected: 1, ReasonInvalid: 2, ReasonFailed: 3}

// Op is what was done to a Contact.
type Op string

const (
	OpCreated Op = "created"
	OpUpdated Op = "updated"
	OpMerged  Op = "merged"
	OpErased  Op = "erased"
)

// Ops is every operation.
var Ops = closedset.Order[Op]{OpCreated: 0, OpUpdated: 1, OpMerged: 2, OpErased: 3}

// Origin is the door a Contact write came through: the Contact sources of the schema
// (ent's contact.Source), which a test holds to this list.
type Origin string

const (
	OriginManual      Origin = "manual"
	OriginAPI         Origin = "api"
	OriginTracker     Origin = "tracker"
	OriginImport      Origin = "import"
	OriginInstance    Origin = "instance"
	OriginEventSource Origin = "event_source"
)

// Origins is every origin.
var Origins = closedset.Order[Origin]{
	OriginManual: 0, OriginAPI: 1, OriginTracker: 2, OriginImport: 3, OriginInstance: 4, OriginEventSource: 5,
}

// Door is the channel an Event came in at and, for an Event source, its platform.
type Door struct {
	Channel  Channel
	Platform Platform
}

// SourceDoor is the door of an Event source of the platform.
func SourceDoor(platform string) Door {
	return Door{Channel: ChannelSource, Platform: Platform(platform)}
}

// APIDoor is the door of the external API.
var APIDoor = Door{Channel: ChannelAPI, Platform: PlatformNone}

// TrackerDoor is the door of the first-party tracker.
var TrackerDoor = Door{Channel: ChannelTracker, Platform: PlatformNone}

// Doors is every valid door: each platform's Event source, the API and the tracker.
func Doors() []Door {
	doors := []Door{APIDoor, TrackerDoor}
	for _, p := range Platforms.Members() {
		if p != PlatformNone {
			doors = append(doors, Door{Channel: ChannelSource, Platform: p})
		}
	}
	return doors
}

type doorKey struct{}

type originKey struct{}

// WithOrigin is ctx marked as the door a Contact write made under it comes through, for the writes
// that take no Contact source of their own (a Contact's edit).
func WithOrigin(ctx context.Context, o Origin) context.Context {
	return context.WithValue(ctx, originKey{}, o)
}

// OriginOf is the origin ctx carries (WithOrigin), OriginInstance for a write that names none: the
// Instance's own work.
func OriginOf(ctx context.Context) Origin {
	if o, ok := ctx.Value(originKey{}).(Origin); ok {
		return o
	}
	return OriginInstance
}

// WithDoor is ctx marked as the door the Events counted under it came through. The Events of a
// context without one are none of the intake's (the Instance's own, a job's) and count nothing.
func WithDoor(ctx context.Context, d Door) context.Context {
	return context.WithValue(ctx, doorKey{}, d)
}

func doorOf(ctx context.Context) (Door, bool) {
	d, ok := ctx.Value(doorKey{}).(Door)
	return d, ok
}

func (d Door) attrs() []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("channel", string(d.Channel)), attribute.String("platform", string(d.Platform))}
}

const (
	nameReceived = "ingest.events.received"
	nameWritten  = "ingest.events.written"
	nameRefusals = "ingest.refusals"
	nameWrites   = "contacts.writes"
)

func counter(name, unit, description string) (metric.Int64Counter, bool) {
	c, err := otel.Meter(otelScope).Int64Counter(name, metric.WithUnit(unit), metric.WithDescription(description))
	if err != nil {
		otel.Handle(err)
		return nil, false
	}
	return c, true
}

func receivedCounter() (metric.Int64Counter, bool) {
	return counter(nameReceived, "{event}", "Events and Identify calls read off a call, before any check, by channel and platform.")
}

func writtenCounter() (metric.Int64Counter, bool) {
	return counter(nameWritten, "{event}", "Events and Identify calls stored (a Backfill included), by channel and platform.")
}

func refusalsCounter() (metric.Int64Counter, bool) {
	return counter(nameRefusals, "{event}", "Events and Identify calls refused, by channel, platform and reason.")
}

func writesCounter() (metric.Int64Counter, bool) {
	return counter(nameWrites, "{contact}", "Contacts created, updated, merged or erased, by operation and origin.")
}

// Received counts n Events or Identify calls read off a call through the door ctx carries.
func Received(ctx context.Context, n int) {
	if d, ok := doorOf(ctx); ok && n > 0 {
		if c, ok := receivedCounter(); ok {
			c.Add(ctx, int64(n), metric.WithAttributes(d.attrs()...))
		}
	}
}

// Written counts one Event or Identify call stored through the door ctx carries.
func Written(ctx context.Context) {
	if d, ok := doorOf(ctx); ok {
		if c, ok := writtenCounter(); ok {
			c.Add(ctx, 1, metric.WithAttributes(d.attrs()...))
		}
	}
}

// Refused counts n Events or Identify calls refused for reason through the door ctx carries.
func Refused(ctx context.Context, n int, reason Reason) {
	if d, ok := doorOf(ctx); ok && n > 0 {
		if c, ok := refusalsCounter(); ok {
			c.Add(ctx, int64(n), metric.WithAttributes(append(d.attrs(), attribute.String("reason", string(reason)))...))
		}
	}
}

// ContactWrite counts one operation on a Contact that came through origin.
func ContactWrite(ctx context.Context, op Op, origin Origin) {
	if c, ok := writesCounter(); ok {
		c.Add(ctx, 1, metric.WithAttributes(attribute.String("op", string(op)), attribute.String("origin", string(origin))))
	}
}

// Register makes every series of the four counters report 0 from the start, so an Instance that has
// received nothing reports zeros rather than no series, and an alarm tells a quiet Instance from a
// broken exporter. Call it once the meter provider is installed.
func Register(ctx context.Context) {
	received, rok := receivedCounter()
	written, wok := writtenCounter()
	refused, fok := refusalsCounter()
	writes, cok := writesCounter()
	for _, d := range Doors() {
		attrs := metric.WithAttributes(d.attrs()...)
		if rok {
			received.Add(ctx, 0, attrs)
		}
		if wok {
			written.Add(ctx, 0, attrs)
		}
		for _, reason := range Reasons.Members() {
			if fok {
				refused.Add(ctx, 0, metric.WithAttributes(append(d.attrs(), attribute.String("reason", string(reason)))...))
			}
		}
	}
	if !cok {
		return
	}
	for _, op := range Ops.Members() {
		for _, origin := range Origins.Members() {
			writes.Add(ctx, 0, metric.WithAttributes(attribute.String("op", string(op)), attribute.String("origin", string(origin))))
		}
	}
}
